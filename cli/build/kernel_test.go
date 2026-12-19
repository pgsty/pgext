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

func TestIvorySQLContribSourcesByMajor(t *testing.T) {
	rpmSpec := `%{!?pgmajorversion:%global pgmajorversion 18}
%if 0%{?pgmajorversion} == 18
%global ivoryversion 5.7
%elif 0%{?pgmajorversion} == 19
%global ivoryversion 6.0
%endif
%global sname ivorysql-%{pgmajorversion}-contrib
Name: %{sname}
Version: %{ivoryversion}
Source0: %{sname}-%{version}-sources.tar.gz
Source1: ivorysql-contrib-build-5.7-6.0.sh
`
	debVersions := `PG_MAJOR ?= 18
ifeq ($(PG_MAJOR),18)
IVORY_VERSION ?= 5.7
else ifeq ($(PG_MAJOR),19)
IVORY_VERSION ?= 6.0
endif
PACKAGE ?= ivorysql-$(PG_MAJOR)-contrib
TARBALL := $(PACKAGE)-$(IVORY_VERSION)-sources.tar.gz
`
	for _, family := range []string{"rpm", "deb"} {
		t.Run(family, func(t *testing.T) {
			e := testEngine(t)
			e.Platform.Family = family
			if family == "rpm" {
				e.Platform.OS = "el9"
				put(t, filepath.Join(e.Options.SpecDir, "SPECS", "ivorysql-contrib.spec"), rpmSpec)
			} else {
				e.Platform.OS = "u24"
				put(t, filepath.Join(e.Options.SpecDir, "ivorysql-contrib", "Makefile"), "include versions.mk\ncheck-src:\n")
				put(t, filepath.Join(e.Options.SpecDir, "ivorysql-contrib", "versions.mk"), debVersions)
			}
			e.Options.PG = ""
			p, err := e.Prepare("pkg", []string{"ivorysql-contrib", "ivorysql-19-contrib"})
			if err != nil || len(p.Jobs) != 1 || !slices.Equal(p.Jobs[0].PG, []int{19}) || len(p.Jobs[0].Requested) != 2 {
				t.Fatalf("default ivorysql-contrib: %+v, err=%v", p, err)
			}
			if !slices.Contains(p.Jobs[0].InputsByPG[19], "ivorysql-19-contrib-6.0-sources.tar.gz") {
				t.Fatalf("PG19 sources = %v", p.Jobs[0].InputsByPG[19])
			}
			p, err = e.Prepare("pkg", []string{"ivorysql-18-contrib"})
			if err != nil || !slices.Equal(p.Jobs[0].PG, []int{18}) || !slices.Contains(p.Jobs[0].InputsByPG[18], "ivorysql-18-contrib-5.7-sources.tar.gz") {
				t.Fatalf("PG18 ivorysql-18-contrib: %+v, err=%v", p, err)
			}
			e.Options.PG = "18,19"
			p, err = e.Prepare("pkg", []string{"ivorysql-contrib"})
			if err != nil || !slices.Equal(p.Jobs[0].PG, []int{18, 19}) ||
				!slices.Contains(p.Jobs[0].InputsByPG[18], "ivorysql-18-contrib-5.7-sources.tar.gz") ||
				!slices.Contains(p.Jobs[0].InputsByPG[19], "ivorysql-19-contrib-6.0-sources.tar.gz") {
				t.Fatalf("multi-major ivorysql-contrib: %+v, err=%v", p, err)
			}
		})
	}
}

func TestIvorySQLContribRejectsFixedDEBArchive(t *testing.T) {
	e := testEngine(t)
	dir := filepath.Join(e.Options.SpecDir, "ivorysql-contrib")
	put(t, filepath.Join(dir, "Makefile"), "include versions.mk\ncheck-src:\n")
	put(t, filepath.Join(dir, "versions.mk"), "TARBALL := ivorysql-18-contrib-5.6-sources-pgroonga-4.1.1.tar.gz\n")
	e.Options.PG = "18,19"
	if _, err := e.Prepare("pkg", []string{"ivorysql-contrib"}); err == nil || !strings.Contains(err.Error(), "ivorysql-19-contrib") {
		t.Fatalf("expected a PG19 archive mismatch, got %v", err)
	}
}

func TestIvorySQLContribRejectsWrongMajor(t *testing.T) {
	const fixed = `%global sname ivorysql-18-contrib
%global ivoryversion 5.6
%global pgmajorversion 18
Name: %{sname}
Version: %{ivoryversion}
%if 0%{?rhel} == 8
Release: 4
%else
Release: 6
%endif
Source0: %{sname}-%{version}-sources-pgroonga-4.1.1.tar.gz
Source1: ivorysql-contrib-build-%{version}-pgroonga-4.1.1.sh
`
	e := testEngine(t)
	e.Platform.Family, e.Platform.OS = "rpm", "el9"
	spec := filepath.Join(e.Options.SpecDir, "SPECS", "ivorysql-contrib.spec")
	put(t, spec, fixed)
	p, err := e.Prepare("pkg", []string{"ivorysql-18-contrib"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"ivorysql-18-contrib-5.6-sources-pgroonga-4.1.1.tar.gz", "ivorysql-contrib-build-5.6-pgroonga-4.1.1.sh"}
	if !slices.Equal(p.Jobs[0].Sources, want) {
		t.Fatalf("legacy inputs = %v, want %v", p.Jobs[0].Sources, want)
	}
	for _, tc := range []struct{ name, pg string }{
		{"ivorysql-contrib", ""}, {"ivorysql-contrib", "18,19"}, {"ivorysql-19-contrib", ""},
		{"ivorysql-18-contrib", "19"}, {"ivorysql-17-contrib", ""}, {"ivorysql-0-contrib", ""},
	} {
		e.Options.PG = tc.pg
		for _, action := range []string{"get", "dep", "make", "pkg"} {
			if _, err := e.Prepare(action, []string{tc.name}); err == nil {
				t.Errorf("%s accepted %s --pg %q with a fixed PG18 spec", action, tc.name, tc.pg)
			}
		}
	}
}

func TestIvorySQLContribRPMExpansion(t *testing.T) {
	const header = "Name: ivorysql-19-contrib\nVersion: 6.0\nSource0: ivorysql-19-contrib-6.0-sources.tar.gz\n"
	j := &Job{Package: "ivorysql-contrib", PG: []int{19}}
	if err := rpmIvorySQLContribInputs(j, []byte(header)); err != nil {
		t.Fatal(err)
	}
	if err := j.checkIvoryRPM(19, header); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		strings.Replace(header, "19", "18", 1),
		strings.Replace(header, "19-contrib-6.0", "18-contrib-6.0", 1),
		strings.Replace(header, "6.0", "6.1", 1),
		strings.ReplaceAll(header, "6.0", "6.1"),
		strings.Replace(header, "Source0", "Source1", 1),
		header + "Source1: %{unknown}.sh\n",
	} {
		if err := j.checkIvoryRPM(19, bad); err == nil {
			t.Errorf("accepted unexpected native expansion %q", bad)
		}
	}
}
