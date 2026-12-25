package build

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCatalogRecipeAliases(t *testing.T) {
	for _, tc := range []struct{ family, name, pkg, recipe string }{
		{"deb", "h3", "pg_h3", "h3"},
		{"rpm", "h3", "pg_h3", "pg_h3"},
		{"deb", "onesparse", "one_sparse", "onesparse"},
		{"rpm", "onesparse", "one_sparse", "onesparse"},
		{"deb", "address_standardizer", "address_standardizer", "address-standardizer"},
		{"deb", "postgis_tiger_geocoder", "postgis_tiger_geocoder", "postgis-tiger-geocoder"},
	} {
		t.Run(tc.family+"/"+tc.name, func(t *testing.T) {
			e := testEngine(t)
			e.Platform.Family = tc.family
			var err error
			e.Catalog, err = ParseCatalog([]byte("name,pkg,source\n" + tc.name + "," + tc.pkg + ",source.tar.gz\n"))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(e.Options.SpecDir, tc.recipe, "Makefile")
			content := "PG_VERSIONS := 18\n"
			if tc.family == "rpm" {
				path = filepath.Join(e.Options.SpecDir, "SPECS", tc.recipe+".spec")
				content = "%{!?pgmajorversion:%global pgmajorversion 18}\n"
			}
			put(t, path, content)
			p, err := e.Prepare("make", []string{tc.name, tc.pkg, tc.recipe})
			if err != nil {
				t.Fatal(err)
			}
			if len(p.Jobs) != 1 || p.Jobs[0].Recipe != path || p.Jobs[0].Extension == nil {
				t.Fatalf("recipe aliases lost catalog identity or deduplication: %+v", p.Jobs)
			}
		})
	}
}

func TestDebianStagedInputs(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make unavailable")
	}
	e := testEngine(t)
	recipe := filepath.Join(e.Options.SpecDir, "documentdb", "Makefile")
	stale := t.TempDir()
	for _, name := range []string{"old.tar.gz", "new.tar.gz", "intel.tar.gz"} {
		put(t, filepath.Join(stale, name), "stale cache")
	}
	t.Setenv("SOURCE_TARBALL", filepath.Join(stale, "new.tar.gz"))
	put(t, recipe, `PG_VERSIONS := 17 18
ifeq ($(PG_MAJOR),17)
TARBALL := old.tar.gz
else
TARBALL := new.tar.gz
endif
INTEL_TARBALL := intel.tar.gz
SOURCE_TARBALL ?= `+stale+`/$(TARBALL)
INTEL_SOURCE_TARBALL ?= `+stale+`/$(INTEL_TARBALL)
all:
	@cat "$(SOURCE_TARBALL)" "$(INTEL_SOURCE_TARBALL)"
	@cat "$$LIBBSON_SOURCE" "$$PCRE2_SOURCE" "$$UNCRUSTIFY_SOURCE" "$$CITUS_TOOLS_SOURCE"
`)
	p, err := e.Prepare("get", []string{"documentdb"})
	if err != nil {
		t.Fatal(err)
	}
	j := p.Jobs[0]
	wantSources := []string{"old.tar.gz", "new.tar.gz", "intel.tar.gz", "mongo-c-driver-1.28.0.tar.gz", "pcre2-10.49.tar.gz", "uncrustify-uncrustify-0.68.1.tar.gz", "citus-tools-e36e4ea4258989bf527744334f6c633bb67e0686.tar.gz"}
	if !slices.Equal(j.Sources, wantSources) {
		t.Fatalf("incomplete DocumentDB source plan: %v", j.Sources)
	}
	sums := map[string]string{}
	for _, name := range j.Sources {
		put(t, filepath.Join(e.Options.Root, "src", name), name+"\n")
		sums[name] = Hash([]byte(name + "\n"))
	}
	b, _ := json.Marshal(sums)
	e.Options.Checksums = filepath.Join(t.TempDir(), "checksums.json")
	put(t, e.Options.Checksums, string(b))
	e.Exec = NativeExecutor{}
	for _, pg := range []int{17, 18} {
		var output bytes.Buffer
		r := &Result{}
		_, err := e.makeDEB(context.Background(), j, pg, t.TempDir(), t.TempDir(), r, &output)
		if err != nil {
			t.Fatal(err, output.String())
		}
		want := append([]string{map[int]string{17: "old.tar.gz", 18: "new.tar.gz"}[pg], "intel.tar.gz"}, wantSources[3:]...)
		if output.String() != strings.Join(want, "\n")+"\n" || len(r.Sources) != len(j.Sources) {
			t.Fatalf("PG%d did not consume its checksummed inputs: %s", pg, output.String())
		}
	}
}

func TestDebianMissingOrUnverifiedSourceStopsBeforeMake(t *testing.T) {
	for _, tc := range []struct{ name, content, sums, problem string }{
		{"missing", "", "{}", "stage source"},
		{"unlisted", "archive", "{}", "checksum manifest lacks"},
		{"mismatch", "archive", `{"source.tar.gz":"` + Hash([]byte("other")) + `"}`, "checksum mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := testEngine(t)
			j := &Job{Package: "example", Recipe: filepath.Join(e.Options.SpecDir, "example", "Makefile"), Sources: []string{"source.tar.gz"}}
			put(t, j.Recipe, "all:\n\t@true\n")
			if tc.content != "" {
				put(t, filepath.Join(e.Options.Root, "src", "source.tar.gz"), tc.content)
			}
			e.Options.Checksums = filepath.Join(t.TempDir(), "checksums.json")
			put(t, e.Options.Checksums, tc.sums)
			_, err := e.makeDEB(context.Background(), j, 0, t.TempDir(), t.TempDir(), &Result{}, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.problem) || len(e.Exec.(*fakeExecutor).commands) != 0 {
				t.Fatalf("unsafe input reached make: %v", err)
			}
		})
	}
}

func TestPrivateCMakeDependencyAndStaging(t *testing.T) {
	for _, tc := range []struct{ os, pkg, constraint, failure string }{
		{"u22", "graphblas", "3.23", ""},
		{"u22", "lagraph", "3.23", ""},
		{"u22", "pg_mooncake", "3.24", ""},
		{"u24", "graphblas", "3.23", ""},
		{"u22", "other", "3.24", ""},
		{"u22", "graphblas", "3.23", "satisfy"},
		{"u22", "graphblas", "3.23", "helper"},
	} {
		t.Run(tc.os+"/"+tc.pkg+"/"+tc.failure, func(t *testing.T) {
			e := testEngine(t)
			e.Platform.OS = tc.os
			j := &Job{Package: tc.pkg, Recipe: filepath.Join(e.Options.SpecDir, tc.pkg, "Makefile")}
			put(t, j.Recipe, "all:\n\t@../kitware-cmake\n")
			control := "Source: example\nBuild-Depends: cmake (>= " + tc.constraint + "), pkg-config, libgraphblas-dev (>= 10.5.2)\n"
			put(t, filepath.Join(filepath.Dir(j.Recipe), "debian", "control"), control)
			put(t, filepath.Join(e.Options.SpecDir, "kitware-cmake"), "#!/bin/sh\nprintf 'private cmake\\n'\n")
			f := &fakeExecutor{run: func(c Command) error {
				if tc.failure == "satisfy" && c.Args[1] == "satisfy" || tc.failure == "helper" && c.Args[0] == "sh" {
					return errors.New("injected failure")
				}
				return nil
			}}
			e.Exec = f
			err := e.dep(context.Background(), j, io.Discard)
			if (err != nil) != (tc.failure != "") {
				t.Fatal(err)
			}
			wantDeps := "cmake (>= " + tc.constraint + "), pkg-config, libgraphblas-dev (>= 10.5.2)"
			private := tc.os == "u22" && tc.pkg != "other"
			if private {
				wantDeps = "cmake, pkg-config, libgraphblas-dev (>= 10.5.2)"
			}
			if f.commands[1].Args[4] != wantDeps {
				t.Fatal("dependency constraints changed", f.commands[1])
			}
			wantCommands := 2
			if private && tc.failure != "satisfy" {
				wantCommands++
			}
			if len(f.commands) != wantCommands {
				t.Fatal(f.commands)
			}
			if tc.failure != "" || tc.pkg == "other" {
				return
			}
			// Run just the helper from the isolated recipe, never a package build.
			e.Exec = NativeExecutor{}
			var output bytes.Buffer
			_, err = e.makeDEB(context.Background(), j, 0, t.TempDir(), t.TempDir(), &Result{}, &output)
			if err != nil || output.String() != "private cmake\n" {
				t.Fatal(err, output.String())
			}
		})
	}
}

func TestNativeRecipeAndAliasHaveIdenticalInputs(t *testing.T) {
	for _, pair := range []struct{ family, alias, recipe string }{
		{"rpm", "h3_postgis", "h3-pg"}, {"rpm", "pg_strom", "pg_strom_6"},
		{"deb", "pgbson", "postgresbson"}, {"deb", "pg_tde", "pgtde"}, {"deb", "spock", "pgedge"},
	} {
		t.Run(pair.family+"/"+pair.alias, func(t *testing.T) {
			e := testEngine(t)
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			var err error
			e.Catalog, err = LoadCatalog("")
			if err != nil {
				t.Fatal(err)
			}
			e.Platform.Family = pair.family
			path := filepath.Join(e.Options.SpecDir, pair.recipe, "Makefile")
			if pair.family == "rpm" {
				e.Platform.OS = "el9"
				path = filepath.Join(e.Options.SpecDir, "SPECS", pair.recipe+".spec")
			}
			put(t, path, "# fixture\n")
			var sources []string
			for _, order := range [][]string{{pair.alias, pair.recipe}, {pair.recipe, pair.alias}} {
				p, err := e.Prepare("pkg", order)
				if err != nil {
					t.Fatal(err)
				}
				if len(p.Jobs) != 1 || p.Jobs[0].Recipe != path || p.Jobs[0].Extension == nil || len(p.Jobs[0].Sources) == 0 {
					t.Fatalf("prepare(%v): %+v", order, p.Jobs)
				}
				if sources != nil && !slices.Equal(sources, p.Jobs[0].Sources) {
					t.Fatalf("inputs depend on alias order: %v, %v", sources, p.Jobs[0].Sources)
				}
				sources = p.Jobs[0].Sources
			}
		})
	}
}

func TestKernelMajorSelection(t *testing.T) {
	e := testEngine(t)
	for _, tc := range []struct {
		pkg, os, pg string
		want        []int
	}{
		{"ivorysql", "el8", "", []int{19}}, {"ivorysql", "el8", "18,19", []int{18, 19}},
		{"pgtde", "el9", "", []int{18}}, {"pgtde", "el9", "19", []int{19}}, {"pgtde", "el8", "19", nil},
		{"pgedge", "u24", "", []int{18}}, {"pgedge", "u24", "17,15", []int{17, 15}}, {"pgedge", "u24", "19", []int{19}}, {"pgedge", "el8", "19", nil},
		{"ivorysql", "el9", "15,16,17", []int{15, 16, 17}}, {"polardb", "u24", "", []int{17}}, {"polardb", "u24", "18", nil},
	} {
		e.Options.PG, e.Platform.OS = tc.pg, tc.os
		j, err := e.resolveJob(tc.pkg)
		if tc.want == nil {
			if err == nil {
				t.Errorf("accepted %s/%s --pg %s", tc.pkg, tc.os, tc.pg)
			}
		} else if err != nil || !j.standaloneBuild || !slices.Equal(j.PG, tc.want) {
			t.Errorf("%s/%s --pg %s: job=%+v, err=%v", tc.pkg, tc.os, tc.pg, j, err)
		}
	}
}

func TestRPMConditionalBuildMajors(t *testing.T) {
	e := testEngine(t)
	e.Platform.Family = "rpm"
	e.Options.PG = "19"
	makefile := "./build citus 15 16 17 18 $(if $(filter 9 10,$(shell rpm -E %rhel)),19)\n./build pg_net 15 16 17 18 $(if $(filter 9,$(shell rpm -E %rhel)),19)\n"
	makefile += "./build pgroonga 15 16 17 18 $(if $(filter 9 10,$(shell rpm -E '%{?rhel}')),19) # EL9+\n"
	put(t, filepath.Join(e.Options.SpecDir, "Makefile"), makefile)
	for _, name := range []string{"pg_net", "citus", "pg_duckdb", "pgroonga"} {
		spec := "%{?pgmajorversion}\n"
		if name == "pg_duckdb" {
			spec += "%if 0%{?rhel} && 0%{?rhel} < 9\n%{error:requires EL9}\n%endif\n"
		}
		put(t, filepath.Join(e.Options.SpecDir, "SPECS", name+".spec"), spec)
	}
	for _, tc := range []struct {
		os, name, pg string
		valid        bool
	}{
		{"el8", "pgroonga", "19", false}, {"el9", "pgroonga", "19", true}, {"el10", "pgroonga", "19", true},
		{"el8", "citus", "19", false}, {"el9", "citus", "19", true}, {"el10", "citus", "19", true},
		{"el9", "pg_net", "19", true}, {"el10", "pg_net", "19", false}, {"el8", "pg_duckdb", "18", false},
	} {
		e.Platform.OS, e.Options.PG = tc.os, tc.pg
		_, err := e.Prepare("pkg", []string{tc.name})
		if (err == nil) != tc.valid {
			t.Errorf("%s/%s/PG%s: %v", tc.os, tc.name, tc.pg, err)
		}
	}
}

func TestRPMUnknownConditionalDoesNotDeclarePartialMajors(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "Makefile"), "./build x 15 16 $(EXTRA_MAJORS)\n")
	if got := recipePG(Platform{Family: "rpm", OS: "el9"}, root, "x", nil); got != nil {
		t.Fatalf("partial declaration accepted: %v", got)
	}
}

func TestConditionalSourceVersionsAndPgrxVersion(t *testing.T) {
	sources := recipeSources("CITUS_VERSION := 13.6.0\nCITUS_VERSION := 14.4.1\nCITUS_VERSION := 15.0.0\nTARBALL := citus-$(CITUS_VERSION).tar.gz\n")
	slices.Sort(sources)
	if !slices.Equal(sources, []string{"citus-13.6.0.tar.gz", "citus-14.4.1.tar.gz", "citus-15.0.0.tar.gz"}) {
		t.Fatal(sources)
	}
	for _, output := range []string{"cargo-pgrx 0.20.1", "pgrx 0.20.1\n"} {
		if !matchesPgrxVersion(output, "0.20.1") || matchesPgrxVersion(output, "0.19.3") {
			t.Fatal(output)
		}
	}
}

func TestRPMPreviewUsesCurrentSingleSourceSpec(t *testing.T) {
	e := testEngine(t)
	e.Platform.Family = "rpm"
	j := &Job{Package: "pgrdf", Extension: &Extension{Source: "pgrdf-0.6.41.tar.gz"}}
	spec := "%global sname pgrdf\nVersion: 0.6.44\nSource0: %{sname}-%{version}.tar.gz\n"
	if got := e.sourceNames(j, []byte(spec)); !slices.Equal(got, []string{"pgrdf-0.6.44.tar.gz"}) {
		t.Fatal(got)
	}
	if got := previewRPMArchives([]byte(spec + "Source1: extra.tar.gz\n")); !slices.Equal(got, []string{"pgrdf-0.6.44.tar.gz", "extra.tar.gz"}) {
		t.Fatal(got)
	}
}

func TestBundledKernelPlans(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	catalog, err := LoadCatalog("")
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range []string{"deb", "rpm"} {
		e := testEngine(t)
		e.Catalog, e.Platform.Family, e.Options.Plan = catalog, family, true
		if family == "rpm" {
			e.Platform.OS = "el9"
		}
		for _, tc := range []struct{ name, recipe, pg, archive string }{
			{"pase", "polardb", "", "polardb-for-postgresql-17.12.1.0.tar.gz"},
			{"varbitx", "polardb", "17", "polardb-for-postgresql-17.12.1.0.tar.gz"},
			{"polar_worker", "polardb", "17", "polardb-for-postgresql-17.12.1.0.tar.gz"},
			{"plisql", "ivorysql", "15", "ivorysql-2.3.tar.gz"},
			{"ivorysql", "ivorysql", "17", "ivorysql-4.6.tar.gz"},
			{"spock", "pgedge", "19", "postgresql-19.0.tar.gz"},
		} {
			e.Options.PG = tc.pg
			path := filepath.Join(e.Options.SpecDir, tc.recipe, "Makefile")
			if family == "rpm" {
				path = filepath.Join(e.Options.SpecDir, "SPECS", tc.recipe+".spec")
			}
			put(t, path, "# test recipe\n")
			plan, err := e.Prepare("pkg", []string{tc.name, tc.recipe})
			if err != nil {
				t.Fatal(err)
			}
			if j := plan.Jobs[0]; len(plan.Jobs) != 1 || j.Package != tc.recipe || !slices.Contains(j.Sources, tc.archive) {
				t.Fatalf("%s/%s: %+v", family, tc.name, plan.Jobs)
			}
		}
	}
	custom := filepath.Join(t.TempDir(), "extension.csv")
	put(t, custom, "name,pkg,source\npase,local-pase,local.tar.gz\n")
	catalog, err = LoadCatalog(custom)
	if err != nil || catalog.Resolve("pase").Package != "local-pase" || catalog.Resolve("polar_worker") == nil || catalog.Resolve("spat") != nil {
		t.Fatalf("custom catalog precedence and kernel fallback: %v", err)
	}
}

func TestPGStromSourcesByMajor(t *testing.T) {
	e := testEngine(t)
	e.Platform.Family = "rpm"
	for _, tc := range []struct {
		pg   []int
		want []string
	}{
		{[]int{15, 16}, []string{"pg_strom-6.1.0.tar.gz"}},
		{[]int{17, 18, 19}, []string{"pg_strom-6.2.0.tar.gz"}},
		{[]int{19, 16}, []string{"pg_strom-6.2.0.tar.gz", "pg_strom-6.1.0.tar.gz"}},
	} {
		ext := &Extension{Package: "pg_strom", RPM: "pg_strom_$v"}
		j := &Job{Package: ext.nativeRecipe("rpm"), PG: tc.pg, Extension: ext}
		if got := e.sourceNames(j, nil); !slices.Equal(got, tc.want) {
			t.Errorf("PG%v sources = %v, want %v", tc.pg, got, tc.want)
		}
	}
}
