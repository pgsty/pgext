package build

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"pgext/db"
)

type fakeExecutor struct {
	commands []Command
	run      func(Command) error
	capture  func(Command) (string, error)
}

func (f *fakeExecutor) Run(_ context.Context, c Command, _ io.Writer) error {
	f.commands = append(f.commands, c)
	if f.run != nil {
		return f.run(c)
	}
	return nil
}
func (f *fakeExecutor) Capture(_ context.Context, c Command) (string, error) {
	if f.capture != nil {
		return f.capture(c)
	}
	return "", errors.New("not installed")
}
func put(t *testing.T, p, s string) {
	t.Helper()
	if err := AtomicWrite(p, []byte(s), 0644); err != nil {
		t.Fatal(err)
	}
}
func testEngine(t *testing.T) *Engine {
	t.Helper()
	c, err := ParseCatalog([]byte("name,pkg,lead_ext,source,pg_ver,rpm_pkg,deb_pkg\nvector,pgvector,vector,pgvector-1.0.tar.gz,\"{18,17}\",pgvector_$v,postgresql-$v-pgvector\n"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	return &Engine{Options: Options{Root: filepath.Join(dir, "ext"), SpecDir: filepath.Join(dir, "debbuild"), PG: "18"}, Platform: Platform{OS: "u24", Arch: "arm64", Family: "deb", Codename: "noble"}, Catalog: c, Exec: &fakeExecutor{}, Err: io.Discard}
}

func TestEmbeddedCatalogAndMatrixIndependence(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	c, err := LoadCatalog("")
	if err != nil {
		t.Fatal(err)
	}
	if c.Resolve("vector").Package != "pgvector" || c.Resolve("citus_columnar").Package != "citus" {
		t.Fatal("family resolution")
	}
	for _, extra := range []string{`{}`, `{"matrix":["u24a:18:N:f:0::"]}`} {
		row := "name,pkg,source,extra\nx,x,x-1.tar.gz,\"" + strings.ReplaceAll(extra, `"`, `""`) + "\"\n"
		c, err := ParseCatalog([]byte(row))
		if err != nil || c.Resolve("x") == nil {
			t.Fatalf("matrix must not gate source builds: %v", err)
		}
	}
	for _, b := range []string{"name,pkg,source\nx,x,x\nx,y,y\n", "name,source\nx,x\n", "name,pkg,source\n../x,x,x\n"} {
		if _, err := ParseCatalog([]byte(b)); err == nil {
			t.Fatalf("accepted invalid catalog %q", b)
		}
	}
	dir, _ := ConfigDir()
	put(t, filepath.Join(dir, "extension.csv"), "broken")
	if _, err := LoadCatalog(""); err == nil {
		t.Fatal("invalid local catalog silently fell back")
	}
	if _, err := LoadCatalog(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Fatal("explicit missing catalog fell back")
	}
}

func TestCatalogRejectsAmbiguousPackageLeads(t *testing.T) {
	valid := "name,pkg,lead_ext,lead,source\nalpha,shared,alpha,t,a.tar.gz\nbeta,shared,alpha,f,b.tar.gz\n"
	c, err := ParseCatalog([]byte(valid))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Resolve("shared"); got == nil || got.Name != "alpha" {
		t.Fatalf("Resolve(shared) = %#v, want alpha", got)
	}

	for _, data := range []string{
		"name,pkg,lead_ext,lead,source\nalpha,shared,alpha,t,a.tar.gz\nbeta,shared,beta,t,b.tar.gz\n",
		"name,pkg,lead_ext,lead,source\nalpha,shared,alpha,t,a.tar.gz\nbeta,shared,alpha,t,b.tar.gz\n",
		"name,pkg,lead_ext,lead,source\nalpha,shared,missing,t,a.tar.gz\nbeta,shared,missing,f,b.tar.gz\n",
	} {
		if _, err := ParseCatalog([]byte(data)); err == nil {
			t.Fatalf("accepted ambiguous package catalog %q", data)
		}
	}
}

func TestStageBoundariesAndFamilyDedup(t *testing.T) {
	e := testEngine(t)
	put(t, filepath.Join(e.Options.SpecDir, "pgvector", "Makefile"), "all: setup build move\nPG_VERSIONS := 17 18\nTARBALL := pgvector-1.0.tar.gz\n")
	for action, want := range map[string][]string{"get": {"get"}, "dep": {"dep"}, "make": {"make"}, "pkg": {"get", "dep", "make"}} {
		p, err := e.Prepare(action, []string{"vector", "pgvector"})
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Jobs) != 1 || !reflect.DeepEqual(p.Jobs[0].Stages, want) || !reflect.DeepEqual(p.Jobs[0].PG, []int{18}) {
			t.Fatalf("bad plan: %+v", p)
		}
	}
	e.Options.PG = "16"
	if _, err := e.Prepare("make", []string{"vector"}); err == nil {
		t.Fatal("unsupported target accepted")
	}
	for _, pg := range []string{"20", "14", "13", "18,", "17;touch /tmp/oops"} {
		if _, err := ParsePG(pg); err == nil {
			t.Fatalf("accepted %s", pg)
		}
	}
}

func TestOpenHaloBuildAliases(t *testing.T) {
	aliases := strings.Fields("openhalo aux_mysql openhalodb openhalodb-19")
	for _, family := range []string{"rpm", "deb"} {
		t.Run(family, func(t *testing.T) {
			e := testEngine(t)
			e.Platform.Family = family
			if family == "rpm" {
				e.Platform.OS = "el9"
			}
			e.Options.PG = ""
			old := &Extension{Name: "aux_mysql", Package: "openhalo", Source: "openhalodb-1.0.tar.gz", PG: []int{14}}
			e.Catalog.Extensions[old.Name], e.Catalog.Packages[old.Package] = old, old
			e.Catalog.Extensions["archived_kernel"] = &Extension{Package: "openhalodb-18", Source: old.Source}
			for _, recipe := range []string{"openhalodb", "openhalodb-18", "openhalodb-19"} {
				if family == "rpm" {
					put(t, filepath.Join(e.Options.SpecDir, "SPECS", recipe+".spec"), "Name: "+recipe+"\n")
				} else if recipe != "openhalodb-18" {
					put(t, filepath.Join(e.Options.SpecDir, recipe, "Makefile"), "all:\n")
				}
			}
			for _, pg := range []string{"", "19"} {
				e.Options.PG = pg
				for _, action := range []string{"get", "dep", "make", "pkg"} {
					p, err := e.Prepare(action, aliases)
					if err != nil {
						t.Fatal(err)
					}
					if len(p.Jobs) != 1 {
						t.Fatalf("expected one kernel build, got %d", len(p.Jobs))
					}
					j := p.Jobs[0]
					if j.Package != "openhalodb-19" || !j.standaloneBuild || !reflect.DeepEqual(j.PG, []int{19}) ||
						!reflect.DeepEqual(j.Requested, aliases) || !reflect.DeepEqual(j.Sources, []string{"openhalodb-19.0.0.tar.gz"}) {
						t.Fatalf("%s/--pg=%q: %+v", action, pg, j)
					}
				}
			}
			for _, pg := range []string{"14", "18", "18,19"} {
				e.Options.PG = pg
				if _, err := e.Prepare("pkg", []string{"openhalo"}); err == nil {
					t.Errorf("accepted incompatible --pg %s", pg)
				}
			}
			e.Options.PG = ""
			for _, name := range strings.Fields("openhalo14 openhalo-14 openhalodb-14 openhalo18 openhalo-18 openhalodb-18 openhalo-19 openhalo19 archived_kernel") {
				for _, action := range []string{"get", "dep", "make", "pkg"} {
					if _, err := e.Prepare(action, []string{name}); err == nil {
						t.Errorf("%s accepted retired build name %s", action, name)
					}
				}
			}
			if family == "rpm" {
				e.Platform.OS = "el8"
				if _, err := e.Prepare("pkg", []string{"openhalo"}); err == nil {
					t.Fatal("selected PG19 on EL8")
				}
			}
		})
	}
}

func TestDebianSupportIsNotLimitedByMakeDefault(t *testing.T) {
	for _, tc := range []struct {
		name, versions, makeDefault, requested string
		wantError                              bool
	}{
		{"explicit supported major", "14\n15\n16\n17\n18\n", "18", "15", false},
		{"PG19 with PG18 Make default", "14\n15\n16\n17\n18\n19\n", "18", "19", false},
		{"undeclared PG19", "17\n18\n", "18", "19", true},
		{"unsupported major", "17\n18\n", "14 15 16 17 18", "16", true},
		{"missing file fallback", "", "17 18", "17", false},
		{"fallback still constrains support", "", "17 18", "16", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := testEngine(t)
			e.Options.PG = tc.requested
			root := filepath.Join(e.Options.SpecDir, "pgvector")
			put(t, filepath.Join(root, "Makefile"), "PG_VERSIONS ?= "+tc.makeDefault+"\nTARBALL := pgvector-1.0.tar.gz\n")
			if tc.versions != "" {
				put(t, filepath.Join(root, "debian", "pgversions"), tc.versions)
			}
			p, err := e.Prepare("get", []string{"vector"})
			if (err != nil) != tc.wantError {
				t.Fatalf("Prepare() error = %v, wantError %v", err, tc.wantError)
			}
			if err == nil && (len(p.Jobs) != 1 || fmt.Sprint(p.Jobs[0].PG) != "["+tc.requested+"]") {
				t.Fatalf("requested major was lost: %+v", p.Jobs)
			}
		})
	}
}

func TestDebianDependencyVersionPlaceholders(t *testing.T) {
	e := testEngine(t)
	j := &Job{Package: "pg_pinecone", Recipe: filepath.Join(e.Options.SpecDir, "pg_pinecone", "Makefile"), PG: []int{17, 19}}
	put(t, filepath.Join(filepath.Dir(j.Recipe), "debian", "control.in"), `Source: pg-pinecone
Build-Depends: debhelper-compat (= 13), postgresql-server-dev-PGVERSIONS,
 postgresql-PGVERSIONS-postgis-3 <!nocheck>, postgresql-PGVERSION-foo | libfoo-$v,
 postgresql-@PG_MAJOR@-bar

Package: postgresql-PGVERSION-pg-pinecone
`)
	if err := e.dep(context.Background(), j, io.Discard); err != nil {
		t.Fatal(err)
	}
	cmds := e.Exec.(*fakeExecutor).commands
	if len(cmds) != 3 || cmds[0].Args[1] != "update" {
		t.Fatalf("want one update and two dependency calls, got %v", cmds)
	}
	for i, pg := range []string{"17", "19"} {
		want := strings.ReplaceAll("debhelper-compat (= 13), postgresql-server-dev-#, "+
			"postgresql-#-postgis-3 <!nocheck>, postgresql-#-foo | libfoo-#, postgresql-#-bar", "#", pg)
		if got := cmds[i+1].Args; got[1] != "satisfy" || got[len(got)-1] != want {
			t.Errorf("PG%s dependencies: %v, want %q", pg, got, want)
		}
	}
}

func TestPipelineStopsOnDependencyFailure(t *testing.T) {
	e := testEngine(t)
	put(t, filepath.Join(e.Options.SpecDir, "pgvector", "Makefile"), "PG_VERSIONS := 18\nTARBALL := pgvector-1.0.tar.gz\n")
	put(t, filepath.Join(e.Options.SpecDir, "pgvector", "debian", "control.in"), "Source: pgvector\nBuild-Depends: make (>= 1), gcc | clang\n\nPackage: postgresql-PGVERSION-pgvector\n")
	put(t, filepath.Join(e.Options.Root, "src", "pgvector-1.0.tar.gz"), "already downloaded")
	f := &fakeExecutor{run: func(c Command) error {
		if c.Args[0] != "apt-get" {
			t.Fatalf("unexpected stage: %v", c.Args)
		}
		if c.Args[1] == "update" {
			return nil
		}
		return errors.New("dependency unavailable")
	}}
	e.Exec = f
	p, err := e.Prepare("pkg", []string{"vector"})
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.Run(context.Background(), p)
	if err == nil || r.Success || len(r.Stages) != 2 || r.Stages[1].Stage != "dep" || len(f.commands) != 2 {
		t.Fatalf("failed to stop: %+v %v", r, err)
	}
	if b, err := os.ReadFile(r.Manifest); err != nil || !strings.Contains(string(b), "dependency unavailable") {
		t.Fatalf("failed manifest: %v", err)
	}
}

func TestDebianTargetActuallyReachesRecipe(t *testing.T) {
	for _, special := range []bool{false, true} {
		t.Run(map[bool]string{true: "numbered", false: "pg_buildext"}[special], func(t *testing.T) {
			e := testEngine(t)
			mk := "all: setup build move\nPG_VERSIONS := 17 18\n"
			if special {
				mk += "build18 build17: setup\n"
			}
			p := filepath.Join(e.Options.SpecDir, "pgvector", "Makefile")
			put(t, p, mk)
			put(t, filepath.Join(filepath.Dir(p), "debian", "pgversions"), "17\n18\n")
			out := filepath.Join(t.TempDir(), "output")
			os.MkdirAll(out, 0755)
			f := &fakeExecutor{run: func(c Command) error {
				joined := strings.Join(c.Args, " ")
				if !strings.Contains(joined, "PG_VERSIONS=17") || !strings.Contains(joined, "PG_MAJOR=17") {
					t.Fatalf("PG not passed: %s", joined)
				}
				if special && !strings.Contains(joined, "build17") {
					t.Fatalf("numbered target not selected: %s", joined)
				}
				b, err := os.ReadFile(filepath.Join(c.Dir, "debian", "pgversions"))
				if err != nil || string(b) != "17\n" {
					t.Fatalf("unfiltered pgversions: %s, %v", b, err)
				}
				if !strings.Contains(strings.Join(c.Env, " "), "PG_SUPPORTED_VERSIONS=17") {
					t.Fatal("pg_buildext not constrained")
				}
				return nil
			}}
			e.Exec = f
			_, err := e.makeDEB(context.Background(), &Job{Package: "pgvector", Recipe: p}, 17, t.TempDir(), out, &Result{}, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := os.ReadFile(filepath.Join(filepath.Dir(p), "debian", "pgversions"))
			if string(b) != "17\n18\n" {
				t.Fatal("authoritative recipe changed")
			}
		})
	}
}

func TestDownloadVerifiesCacheAndReplacesAtomically(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "new bytes") }))
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "source.tar.gz")
	put(t, p, "old bytes")
	if _, err := Download(context.Background(), []string{srv.URL}, "source.tar.gz", p, Hash([]byte("new bytes")), false, io.Discard); err == nil {
		t.Fatal("unverified cache accepted")
	}
	if _, err := Download(context.Background(), []string{srv.URL}, "source.tar.gz", p, Hash([]byte("wrong")), true, io.Discard); err == nil {
		t.Fatal("wrong download accepted")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "old bytes" {
		t.Fatal("failed fetch damaged old source")
	}
	f, err := Download(context.Background(), []string{srv.URL}, "source.tar.gz", p, Hash([]byte("new bytes")), true, io.Discard)
	if err != nil || f.SHA256 != Hash([]byte("new bytes")) {
		t.Fatal(f, err)
	}
}

func TestArchiveCannotEscapeOrInjectLinks(t *testing.T) {
	for _, name := range []string{"../outside", "rpmbuild/../../outside", "rpmbuild/link"} {
		var b bytes.Buffer
		gz := gzip.NewWriter(&b)
		tw := tar.NewWriter(gz)
		kind := byte(tar.TypeReg)
		if strings.HasSuffix(name, "link") {
			kind = tar.TypeSymlink
		}
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0644, Typeflag: kind, Linkname: "/etc"})
		tw.Close()
		gz.Close()
		p := filepath.Join(t.TempDir(), "recipes.tar.gz")
		os.WriteFile(p, b.Bytes(), 0600)
		if err := extractRecipes(p, t.TempDir(), "rpmbuild"); err == nil {
			t.Fatalf("unsafe archive accepted %s", name)
		}
	}
}

func TestAllSupportedToolPlans(t *testing.T) {
	for _, target := range db.SupportedOSPlatforms() {
		code, archName, _ := strings.Cut(target, ".")
		if archName != "x86_64" {
			continue
		}
		for _, arch := range []string{"amd64", "arm64"} {
			p, err := PlanPlatform(code + "." + arch)
			if err != nil {
				t.Fatal(err)
			}
			if code == "el9" {
				p.Version = "9.9"
			}
			if code == "el10" {
				p.Version = "10.3"
			}
			e := testEngine(t)
			e.Platform = p
			e.Options.PG = ""
			e.Options.Plan = true
			cmd, err := e.toolCommand("full")
			if !db.SupportsOSPG(code, db.DefaultPGVersion) {
				if err == nil {
					t.Fatalf("%s.%s unexpectedly accepted default PG%d", code, arch, db.DefaultPGVersion)
				}
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			wantPkg := fmt.Sprintf("postgresql%d-server", db.DefaultPGVersion)
			if p.Family == "deb" {
				wantPkg = fmt.Sprintf("postgresql-%d", db.DefaultPGVersion)
			}
			if !slices.Contains(cmd.Args, wantPkg) {
				t.Fatalf("%s.%s tool installation missing %s: %v", code, arch, wantPkg, cmd.Args)
			}
		}
	}
}

func TestNativeCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := (NativeExecutor{}).Run(ctx, Command{Args: []string{"sh", "-c", "sleep 30 & wait"}}, io.Discard)
	if err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("process tree did not cancel: %v", err)
	}
}

func TestRecipeSourceVariablesAndGroupedTargets(t *testing.T) {
	content := "VERSION := 2.31.0\nTARBALL := timescaledb-$(VERSION).tar.gz\nSOURCE_TARBALL ?= ../SOURCES/$(TARBALL)\nbuild18 build17 build16:\n\ttar -xf $(SOURCE_TARBALL)\n"
	if got := recipeSources(content); !reflect.DeepEqual(got, []string{"timescaledb-2.31.0.tar.gz"}) {
		t.Fatal(got)
	}
	if got := recipePG(Platform{Family: "deb"}, t.TempDir(), "x", []byte(content)); !reflect.DeepEqual(got, []int{16, 17, 18}) {
		t.Fatal(got)
	}
	conditional := "TARBALL_OLD := citus-13.5.0.tar.gz\nTARBALL_NEW := citus-14.3.0.tar.gz\nifeq ($(PG_MAJOR),15)\nTARBALL := $(TARBALL_OLD)\nelse\nTARBALL := $(TARBALL_NEW)\nendif\n"
	if got := recipeSources(conditional); !reflect.DeepEqual(got, []string{"citus-13.5.0.tar.gz", "citus-14.3.0.tar.gz"}) {
		t.Fatal(got)
	}
}

func TestRPMGetIncludesAllRecipeMajorSources(t *testing.T) {
	e := testEngine(t)
	e.Options.PG = ""
	e.Platform = Platform{OS: "el9", Family: "rpm", Arch: "arm64"}
	put(t, filepath.Join(e.Options.SpecDir, "SPECS", "pgvector.spec"), "Name: pgvector_%{pgmajorversion}\n")
	put(t, filepath.Join(e.Options.SpecDir, "Makefile"), "pgvector:\n\t./build pgvector 17 18\n")
	p, err := e.Prepare("get", []string{"pgvector"})
	if err != nil || !reflect.DeepEqual(p.Jobs[0].PG, []int{17, 18}) {
		t.Fatal(p, err)
	}
	put(t, filepath.Join(e.Options.Root, "src", "old.tar.gz"), "old")
	put(t, filepath.Join(e.Options.Root, "src", "new.tar.gz"), "new")
	e.Exec = &fakeExecutor{capture: func(c Command) (string, error) {
		if strings.Contains(strings.Join(c.Args, " "), "pgmajorversion 17") {
			return "Source0: old.tar.gz\n", nil
		}
		return "Source0: new.tar.gz\n", nil
	}}
	r, err := e.Run(context.Background(), p)
	if err != nil || len(r.Sources) != 2 {
		t.Fatal(r, err)
	}
}

func TestMakeDoesNotInstallRecipeDependencies(t *testing.T) {
	e := testEngine(t)
	p := filepath.Join(e.Options.SpecDir, "pgvector", "Makefile")
	content := "all: pre setup build\npre:\n\tapt-get update -qq\n\tapt-get install -y cmake libicu-dev\n\t./compile-bundled-library\nsetup:\n\ttar -xf ../SOURCES/vector.tar.gz\nbuild18:\n\t./build-native\n"
	put(t, p, content)
	put(t, filepath.Join(e.Options.Root, "src", "vector.tar.gz"), "input archive")
	f := &fakeExecutor{run: func(c Command) error {
		if c.Args[0] != "make" || !strings.Contains(strings.Join(c.Args, " "), "setup build18") {
			t.Fatalf("unexpected build operation: %v", c.Args)
		}
		b, _ := os.ReadFile(filepath.Join(c.Dir, "Makefile"))
		if strings.Contains(string(b), "apt-get") || !strings.Contains(string(b), "./compile-bundled-library") {
			t.Fatalf("bad staged recipe: %s", b)
		}
		return nil
	}}
	e.Exec = f
	_, err := e.makeDEB(context.Background(), &Job{Package: "pgvector", Recipe: p, Sources: []string{"vector.tar.gz"}}, 18, t.TempDir(), t.TempDir(), &Result{}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != content {
		t.Fatal("source recipe changed")
	}
	if got := recipeInstallCommands(content); !reflect.DeepEqual(got, [][]string{{"apt-get", "install", "-y", "cmake", "libicu-dev"}}) {
		t.Fatal(got)
	}
}

func TestVerificationRejectsStandaloneExtensionBitcode(t *testing.T) {
	e := testEngine(t)
	e.Platform = Platform{Family: "rpm", OS: "el9", Arch: "arm64"}
	out := t.TempDir()
	put(t, filepath.Join(out, "misleading-name.rpm"), "test package bytes")
	for _, name := range []string{"vector_18-llvmjit", "custom-llvmjit", "vector_18-llvmjit-debuginfo"} {
		e.Exec = &fakeExecutor{capture: func(command Command) (string, error) {
			if command.Args[0] == "rpmspec" {
				return name + "\t0:1-1PGSTY.el9", nil
			}
			return name + "\t0:1-1PGSTY.el9\taarch64", nil
		}}
		_, err := e.verify(context.Background(), &Job{}, 0, filepath.Join(t.TempDir(), "custom.spec"), out, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "extension llvmjit subpackage is forbidden") {
			t.Fatalf("%s: %v", name, err)
		}
	}
	for _, name := range []string{"postgresql18-llvmjit", "postgresql-llvmjit", "postgresql19-llvmjit-debuginfo", "vector_18"} {
		if extensionLLVMSubpackage("rpm", name) {
			t.Fatal(name)
		}
	}
}

func TestVerificationRequiresBitcodeForSelectedMajor(t *testing.T) {
	const module = "/usr/pgsql-18/lib/bitcode/pgvector/vector.bc"
	const index = "/usr/pgsql-18/lib/bitcode/pgvector.index.bc"
	for _, scenario := range []struct {
		name, payload string
		wantError     bool
	}{
		{"module and index", module + "\n" + index, false},
		{"index only", index, true},
		{"module only", module, true},
		{"module for another major", strings.Replace(module, "pgsql-18", "pgsql-17", 1) + "\n" + index, true},
		{"index for another major", module + "\n" + strings.Replace(index, "pgsql-18", "pgsql-17", 1), true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			engine := testEngine(t)
			engine.Platform = Platform{Family: "rpm", OS: "el9", Arch: "arm64"}
			root := t.TempDir()
			recipe := filepath.Join(root, "SPECS", "pgvector.spec")
			output := filepath.Join(root, "out")
			put(t, recipe, "%{!?llvm:%global llvm 1}")
			put(t, filepath.Join(output, "pgvector.rpm"), "test package bytes")
			engine.Exec = &fakeExecutor{capture: func(command Command) (string, error) {
				switch {
				case command.Args[0] == "rpmspec":
					return "pgvector_18\t0:1-1PGSTY.el9", nil
				case command.Args[1] == "-qpl":
					return scenario.payload, nil
				case command.Args[2] == "--requires":
					return "postgresql18-server", nil
				default:
					return "pgvector_18\t0:1-1PGSTY.el9\taarch64", nil
				}
			}}
			job := &Job{Extension: engine.Catalog.Resolve("vector")}
			_, err := engine.verify(context.Background(), job, 18, recipe, output, io.Discard)
			if scenario.wantError {
				if err == nil || !strings.Contains(err.Error(), "main package lacks LLVM bitcode/index") {
					t.Fatalf("expected bitcode verification error, got %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestVerificationRejectsIncompleteOrWrongPackages(t *testing.T) {
	for _, tc := range []struct {
		name, control, packages, problem string
	}{
		{"missing-companion", "main companion", "main:arm64", "missing expected package"},
		{"wrong-architecture", "main", "main:amd64", "unexpected architecture"},
		{"unrequested-major", "postgresql-18-x postgresql-19-x", "postgresql-18-x:arm64 postgresql-19-x:arm64", "ignored PG18"},
		{"duplicate", "main", "main:arm64 main:arm64", "duplicate binary package"},
		{"unexpected", "main", "foreign:arm64", "unexpected binary package"},
		{"split-bitcode", "postgresql-18-x-llvmjit", "postgresql-18-x-llvmjit:arm64", "extension llvmjit subpackage is forbidden"},
		{"split-bitcode-dbgsym", "postgresql-18-x-llvmjit", "postgresql-18-x-llvmjit-dbgsym:arm64", "extension llvmjit subpackage is forbidden"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := testEngine(t)
			recipe := filepath.Join(t.TempDir(), "debbuild", "test")
			var control strings.Builder
			for _, name := range strings.Fields(tc.control) {
				fmt.Fprintf(&control, "Package: %s\nArchitecture: any\n\n", name)
			}
			put(t, filepath.Join(recipe, "build", "debian", "control"), control.String())
			put(t, filepath.Join(recipe, "build", "debian", "changelog"), "test changelog")
			out := t.TempDir()
			metadata := map[string]string{}
			for i, value := range strings.Fields(tc.packages) {
				name, arch, _ := strings.Cut(value, ":")
				path := filepath.Join(out, fmt.Sprintf("%02d.deb", i))
				put(t, path, "test package bytes")
				metadata[path] = name + "\t1.0-1PGSTY\t" + arch
			}
			e.Exec = &fakeExecutor{capture: func(c Command) (string, error) {
				if c.Args[0] == "dpkg-parsechangelog" {
					return "1.0-1PGSTY", nil
				}
				return metadata[c.Args[len(c.Args)-1]], nil
			}, run: func(c Command) error {
				t.Fatal("invalid package set reached payload verification")
				return nil
			}}
			_, err := e.verify(context.Background(), &Job{}, 18, recipe, out, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.problem) {
				t.Fatalf("wanted %s, got %v", tc.problem, err)
			}
		})
	}
}

func TestRecipeDriftStillSavesFailure(t *testing.T) {
	e := testEngine(t)
	p := filepath.Join(e.Options.SpecDir, "pgvector", "Makefile")
	put(t, p, "PG_VERSIONS := 18\n")
	plan, err := e.Prepare("make", []string{"vector"})
	if err != nil {
		t.Fatal(err)
	}
	put(t, p, "PG_VERSIONS := 17\n")
	r, err := e.Run(context.Background(), plan)
	if err == nil || r.Error == "" || r.Success {
		t.Fatal(r, err)
	}
	if b, err := os.ReadFile(r.Manifest); err != nil || !strings.Contains(string(b), "recipe changed after planning") {
		t.Fatal(string(b), err)
	}
}

func TestKernelPackageResolution(t *testing.T) {
	e := testEngine(t)
	j := &Job{Package: "pgedge", PG: []int{19}}
	want := []string{"postgresql-19.0.tar.gz", "spock-5.0.15.tar.gz", "lolor-1.2.3.tar.gz", "snowflake-2.6.1.tar.gz"}
	if got := e.sourceNames(j, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("pgEdge 19 sources = %v, want %v", got, want)
	}
	ext := &Extension{Package: "pase", RPM: "polardb-$v", DEB: "polardb-$v"}
	for _, family := range []string{"rpm", "deb"} {
		if recipe := ext.nativeRecipe(family); recipe != "polardb" {
			t.Errorf("%s recipe for bundled pase = %q, want polardb", family, recipe)
		}
	}
}

func TestSourceFallbackDoesNotOverrideCatalog(t *testing.T) {
	e := testEngine(t)
	j := &Job{Package: "rdkit", Extension: &Extension{Source: "rdkit-future.tar.gz future-dependency.tar.gz"}}
	for _, family := range []string{"", "rpm", "deb"} {
		e.Platform.Family = family
		if got := e.sourceNames(j, nil); !reflect.DeepEqual(got, strings.Fields(j.Extension.Source)) {
			t.Fatalf("%s: hardcoded sources override catalog: %v", family, got)
		}
	}
	if got := e.sourceNames(j, []byte("TARBALL := rdkit-recipe.tar.gz\n")); !reflect.DeepEqual(got, []string{"rdkit-recipe.tar.gz"}) {
		t.Fatal("local recipe must remain authoritative", got)
	}
	j.Extension = nil
	if got := e.sourceNames(j, nil); !reflect.DeepEqual(got, SpecialSourceMapping["rdkit"]) {
		t.Fatal("missing fallback", got)
	}
}

func TestRecipeCopyPreservesHelpersAndOmitsArtifacts(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "recipes")
	put(t, filepath.Join(src, "build"), "#!/bin/sh\necho build helper\n")
	put(t, filepath.Join(src, "extension", "debian", "rules"), "recipe")
	put(t, filepath.Join(src, "extension", "build-18", "binary"), "old build")
	put(t, filepath.Join(src, "extension", "old.deb"), "old package")
	put(t, filepath.Join(src, "SOURCES", "source.tar.gz"), "archive")
	if err := copyRecipe(src, dst); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"build", "extension/debian/rules"} {
		if !fileExists(filepath.Join(dst, path)) {
			t.Fatalf("missing recipe input: %s", path)
		}
	}
	for _, path := range []string{"extension/build-18", "extension/old.deb", "SOURCES"} {
		if _, err := os.Stat(filepath.Join(dst, path)); !os.IsNotExist(err) {
			t.Fatalf("copied old artifacts: %s", path)
		}
	}
}

func TestNativeCaptureKeepsMetadataSeparate(t *testing.T) {
	s, err := (NativeExecutor{}).Capture(context.Background(), Command{Args: []string{"sh", "-c", "echo warning >&2; printf 'package\\tversion\\tarch'"}})
	if err != nil || s != "package\tversion\tarch" {
		t.Fatal(s, err)
	}
}

func TestNativeToolUsesBuildPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pgext-test-tool")
	put(t, path, "#!/bin/sh\necho selected-toolchain\n")
	if err := os.Chmod(path, 0755); err != nil {
		t.Fatal(err)
	}
	s, err := (NativeExecutor{}).Capture(context.Background(), Command{Args: []string{"pgext-test-tool", "--version"}, Env: []string{"PATH=" + dir}})
	if err != nil || strings.TrimSpace(s) != "selected-toolchain" {
		t.Fatal(s, err)
	}
}
