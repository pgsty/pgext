package build

import (
	"context"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPerconaManifestByMajorAndPlatform(t *testing.T) {
	root := t.TempDir()
	e := testEngine(t)
	e.Platform.Family = "rpm"
	spec := []byte("%global pgversion 19.0\n%global pgversion 18.7\n%global pgversion 18.6\nSource12: pgtde-%{pgversion}-vector.sources.sha256\n")
	for _, minor := range []string{"18.6", "18.7", "19.0"} {
		name := "pg-" + minor + ".tar.gz"
		put(t, filepath.Join(root, "manifests", "pgtde-"+minor+"-vector.sources.sha256"), Hash([]byte(minor))+"  "+name+"\n")
	}
	for _, tc := range []struct{ os, minor string }{{"el8", "18.6"}, {"el9", "18.7"}} {
		e.Platform.OS = tc.os
		j := &Job{PG: []int{18, 19}}
		if err := e.perconaInputs(j, spec, root); err != nil {
			t.Fatal(err)
		}
		for pg, minor := range map[int]string{18: tc.minor, 19: "19.0"} {
			name := "pg-" + minor + ".tar.gz"
			manifest := "pgtde-" + minor + "-vector.sources.sha256"
			if !slices.Equal(j.InputsByPG[pg], []string{name, manifest}) || j.RecipeInputs[manifest].SHA256 == "" {
				t.Fatal(j)
			}
			path := filepath.Join(root, name)
			put(t, path, minor)
			if err := e.checkJobSource(j, name, path); err != nil {
				t.Fatal(err)
			}
			put(t, path, "wrong")
			if err := e.checkJobSource(j, name, path); err == nil {
				t.Fatal("accepted altered source")
			}
		}
	}
}

func TestDebKernelArchivesTrackRecipe(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "versions.mk"), "PG_MAJOR ?= 18\nifeq ($(PG_MAJOR),18)\nV ?= 3.2\nelse ifeq ($(PG_MAJOR),19)\nV ?= 4.0~alpha2\nelse\n$(error unsupported)\nendif\n")
	j := &Job{PG: []int{18, 19}}
	err := debKernelArchives(j, dir, "include versions.mk\nTARBALL := example-$(PG_MAJOR)-$(V).tar.gz\ncheck-src:\n")
	if err != nil || !slices.Equal(j.InputsByPG[18], []string{"example-18-3.2.tar.gz"}) || !slices.Equal(j.InputsByPG[19], []string{"example-19-4.0~alpha2.tar.gz"}) {
		t.Fatal(j, err)
	}
}

func TestMimusComponentInputsAndABI(t *testing.T) {
	e := testEngine(t)
	e.Options.PG = "19"
	dir := filepath.Join(e.Options.SpecDir, "mimus")
	put(t, filepath.Join(dir, "Makefile"), "all:\n")
	put(t, filepath.Join(dir, "mimus-19.sources.lock"), "kernel "+Hash([]byte("k"))+" core.tgz\nvector "+Hash([]byte("v"))+" vector.tar.gz\n")
	put(t, filepath.Join(dir, "components", "versions"), "vector 1.0.0 vector\n")
	put(t, filepath.Join(dir, "components", "vector.control"), "Source: mimus-19-vector\nBuild-Depends: mimus-19-dev (= @KERNEL_VERSION@)\n\nPackage: mimus-19-vector\n")
	p, err := e.Prepare("pkg", []string{"mimus-19", "mimus-19-vector", "mimus-vector"})
	if err != nil || len(p.Jobs) != 2 {
		t.Fatal(p, err)
	}
	j := p.Jobs[1]
	if len(j.Requested) != 2 || !slices.Equal(j.Sources, []string{"vector.tar.gz"}) || j.InputSHA256["vector.tar.gz"] != Hash([]byte("v")) {
		t.Fatal(j)
	}
	f := &fakeExecutor{capture: func(Command) (string, error) { return "19.0.1-3PGSTY", nil }}
	e.Exec = f
	if err := e.dep(context.Background(), j, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(f.commands[len(f.commands)-1].Args, "mimus-19-dev (= 19.0.1-3PGSTY~noble)") {
		t.Fatal(f.commands)
	}
	versions, err := e.mimusPackages(context.Background(), j, dir)
	if err != nil || versions["mimus-19-vector"] != "1.0.0-3PGSTY~noble" {
		t.Fatal(versions, err)
	}
	e.Options.PG = "18"
	if _, err = e.Prepare("pkg", []string{"mimus-19-vector"}); err == nil {
		t.Fatal("accepted PG18")
	}
}

func TestRPMHashOnlyReferencedPatches(t *testing.T) {
	root := t.TempDir()
	spec := filepath.Join(root, "demo.spec")
	put(t, spec, "%global sname demo\nVersion: 1\nPatch0: %{sname}-%{version}.patch\n")
	patch := filepath.Join(root, "patches", "demo-1.patch")
	put(t, patch, "original")
	hash := func() string {
		t.Helper()
		h, err := recipeTreeHashFor("rpm", spec)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	first := hash()
	put(t, filepath.Join(root, "patches", "unrelated-1.patch"), "extra")
	if hash() != first {
		t.Fatal("unrelated patch changed hash")
	}
	put(t, patch, "changed")
	if hash() == first {
		t.Fatal("changed patch missing from hash")
	}
	put(t, spec, "Patch0: missing.patch\n")
	if _, err := rpmRecipeFiles(spec); err == nil {
		t.Fatal("accepted missing RPM patch")
	}
}

func TestKernelMemberMajorAndMergedControls(t *testing.T) {
	e := testEngine(t)
	c, err := ParseCatalog([]byte("name,pkg,lead_ext,source,pg_ver,need_ddl\nplisql,ivorysql,plisql,x.tgz,\"{19,18,15}\",t\nivorysql_ora,ivorysql,plisql,x.tgz,\"{19,18}\",t\n"))
	if err != nil {
		t.Fatal(err)
	}
	e.Catalog = c
	put(t, filepath.Join(e.Options.SpecDir, "ivorysql", "Makefile"), "# fixture\n")
	p, err := e.Prepare("pkg", []string{"plisql", "ivorysql_ora"})
	if err != nil || len(p.Jobs) != 1 || !slices.Equal(p.Jobs[0].controls, []string{"plisql", "ivorysql_ora"}) {
		t.Fatal(p, err)
	}
	e.Options.PG = "15"
	if _, err = e.Prepare("pkg", []string{"plisql", "ivorysql_ora"}); err == nil || !strings.Contains(err.Error(), "15") {
		t.Fatal(err)
	}
}

func TestGeneratedRPMSymbolPackageUsesParentVersion(t *testing.T) {
	e := testEngine(t)
	e.Platform = Platform{Family: "rpm", OS: "el9", Arch: "arm64"}
	out := t.TempDir()
	const parent = "mimus-19-contrib"
	const evr = "0:19.0.1-1PGSTY.el9"
	put(t, filepath.Join(out, parent+".rpm"), "runtime")
	put(t, filepath.Join(out, parent+"-debuginfo.rpm"), "symbols")
	for _, tc := range []struct {
		symbols string
		valid   bool
	}{{evr, true}, {"0:19.0.0-1PGSTY.el9", false}} {
		e.Exec = &fakeExecutor{capture: func(c Command) (string, error) {
			if c.Args[0] == "rpmspec" {
				return parent + "\t" + evr, nil
			}
			name := strings.TrimSuffix(filepath.Base(c.Args[len(c.Args)-1]), ".rpm")
			version := evr
			if strings.HasSuffix(name, "-debuginfo") {
				version = tc.symbols
			}
			return name + "\t" + version + "\taarch64", nil
		}}
		_, err := e.verify(context.Background(), &Job{Package: "mimus"}, 19, "mimus.spec", out, io.Discard)
		if (err == nil) != tc.valid {
			t.Fatalf("symbols %s: %v", tc.symbols, err)
		}
	}
}

func TestSplitKernelDoesNotUseLegacySources(t *testing.T) {
	root := t.TempDir()
	e := testEngine(t)
	e.Platform.Family = "deb"
	j := &Job{Package: "pgtde", Recipe: filepath.Join(root, "Makefile"), PG: []int{18}}
	put(t, filepath.Join(root, "versions.mk"), "PG_VERSION := 18.7\n")
	put(t, filepath.Join(root, "pgtde-18.7.sources.sha256"), Hash([]byte("archive"))+"  legacy.tar.gz\n")
	if err := e.recipeInputs(j, []byte("include versions.mk\n")); err != nil || !slices.Equal(j.Sources, []string{"legacy.tar.gz"}) {
		t.Fatalf("literal assignment in a legacy recipe: %v, %+v", err, j)
	}
	for _, family := range []string{"deb", "rpm"} {
		e.Platform.Family = family
		raw := "include versions.mk\ninclude ../kernels/kernel.mk\n"
		if family == "rpm" {
			raw = "Source91: pg-sources.json\n"
		}
		for _, pkg := range []string{"pgtde", "babelfish", "orioledb"} {
			j.Package = pkg
			if err := e.recipeInputs(j, []byte(raw)); err == nil || !strings.Contains(err.Error(), "split kernel") {
				t.Fatalf("%s %s: %v", family, pkg, err)
			}
		}
	}
}

func TestDebIvorySQLSnapshotSuffixByMajor(t *testing.T) {
	const versions = `ifeq ($(PG_MAJOR),18)
IVORY_VERSION ?= 5.7
IVORY_SNAPSHOT := -aa3bf9e36825
else ifeq ($(PG_MAJOR),19)
IVORY_VERSION ?= 6.0
endif
TARBALL := ivorysql-$(IVORY_VERSION)$(IVORY_SNAPSHOT).tar.gz
`
	j := &Job{Package: "ivorysql", PG: []int{18, 19}}
	if err := debKernelArchives(j, "", versions); err != nil {
		t.Fatal(err)
	}
	for pg, want := range map[int]string{18: "ivorysql-5.7-aa3bf9e36825.tar.gz", 19: "ivorysql-6.0.tar.gz"} {
		if got := j.InputsByPG[pg]; !slices.Equal(got, []string{want}) {
			t.Errorf("PG%d inputs = %v, want %s", pg, got, want)
		}
	}
	if err := debKernelArchives(j, "", strings.Replace(versions, "$(IVORY_VERSION)", "$(UNKNOWN)", 1)); err == nil {
		t.Error("expected an unresolved required variable to fail")
	}
}
