package build

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const ivoryDEBMakefile = `include versions.mk
check-src:
setup: check-src
ifeq ($(PG_MAJOR),19)
	cp -p ../pg_anon/patches/pgrx.patch \
		../pg_anon/patches/sql-order.patch \
		../zhparser/patches/pg19.patch patches/pg_curl.patch build/
endif
	groonga_version=16.2.0; if [ "$$OS_CODENAME" = bookworm ]; then groonga_version=16.0.5; fi; \
	sed -i "s/@GROONGA_VERSION@/$$groonga_version/g" build/debian/control
`

const ivoryDEBControl = `Source: ivorysql-@PG_MAJOR@-contrib
Build-Depends: ivorysql-@PG_MAJOR@ (>= @IVORY_VERSION@),
 ivorysql-@PG_MAJOR@ (<< @IVORY_NEXT@.0),
 libgroonga-dev (>= @GROONGA_VERSION@), clang | gcc
`

func ivoryDEBFixture(t *testing.T) *Engine {
	t.Helper()
	e := testEngine(t)
	e.Options.PG = "18,19"
	dir := filepath.Join(e.Options.SpecDir, "ivorysql-contrib")
	put(t, filepath.Join(dir, "Makefile"), ivoryDEBMakefile)
	put(t, filepath.Join(dir, "debian", "control"), ivoryDEBControl)
	put(t, filepath.Join(dir, "versions.mk"), `ifeq ($(PG_MAJOR),18)
IVORY_VERSION ?= 5.7
else ifeq ($(PG_MAJOR),19)
IVORY_VERSION ?= 6.0
endif
TARBALL := ivorysql-$(PG_MAJOR)-contrib-$(IVORY_VERSION)-sources.tar.gz
`)
	for _, rel := range []string{"pg_anon/patches/pgrx.patch", "pg_anon/patches/sql-order.patch", "zhparser/patches/pg19.patch", "ivorysql-contrib/patches/pg_curl.patch"} {
		put(t, filepath.Join(e.Options.SpecDir, rel), rel)
	}
	return e
}

func TestIvorySQLContribDEBDepends(t *testing.T) {
	for _, tc := range []struct{ os, suite, groonga string }{
		{"d12", "bookworm", "16.0.5"}, {"u24", "noble", "16.2.0"}, {"u26", "resolute", "16.2.0"},
	} {
		t.Run(tc.suite, func(t *testing.T) {
			e := ivoryDEBFixture(t)
			e.Platform.OS, e.Platform.Codename = tc.os, tc.suite
			p, err := e.Prepare("dep", []string{"ivorysql-contrib"})
			if err != nil {
				t.Fatal(err)
			}
			if err := e.dep(context.Background(), p.Jobs[0], io.Discard); err != nil {
				t.Fatal(err)
			}
			cmds := e.Exec.(*fakeExecutor).commands
			if len(cmds) != 3 || cmds[0].Args[1] != "update" {
				t.Fatal(cmds)
			}
			for i, bounds := range []string{
				"ivorysql-18 (>= 5.7), ivorysql-18 (<< 6.0)",
				"ivorysql-19 (>= 6.0), ivorysql-19 (<< 7.0)",
			} {
				deps := bounds + ", libgroonga-dev (>= " + tc.groonga + "), clang | gcc"
				want := []string{"apt-get", "satisfy", "-y", "--no-install-recommends", deps}
				if got := cmds[i+1].Args; !slices.Equal(got, want) {
					t.Errorf("got %q, want %q", got, want)
				}
			}
		})
	}
}

func TestIvorySQLContribDEBInvalidDepends(t *testing.T) {
	for _, name := range []string{"unknown placeholder", "unknown Groonga version", "missing second archive"} {
		t.Run(name, func(t *testing.T) {
			e := ivoryDEBFixture(t)
			dir := filepath.Join(e.Options.SpecDir, "ivorysql-contrib")
			switch name {
			case "unknown placeholder":
				put(t, filepath.Join(dir, "debian", "control"), strings.ReplaceAll(ivoryDEBControl, "@IVORY_NEXT@", "@UNKNOWN@"))
			case "unknown Groonga version":
				put(t, filepath.Join(dir, "Makefile"), strings.ReplaceAll(ivoryDEBMakefile, "16.2.0", "$(VERSION)"))
			}
			p, err := e.Prepare("dep", []string{"ivorysql-contrib"})
			if err != nil {
				t.Fatal(err)
			}
			j := p.Jobs[0]
			if name == "missing second archive" {
				delete(j.InputsByPG, 19)
			}
			if err := e.dep(context.Background(), j, io.Discard); err == nil || len(e.Exec.(*fakeExecutor).commands) != 0 {
				t.Fatalf("expected failure before APT, got %v, commands %v", err, e.Exec.(*fakeExecutor).commands)
			}
		})
	}
}

func TestIvorySQLContribDEBSharedPatches(t *testing.T) {
	e := ivoryDEBFixture(t)
	p, err := e.Prepare("pkg", []string{"ivorysql-contrib"})
	if err != nil {
		t.Fatal(err)
	}
	j := p.Jobs[0]
	if len(j.RecipeInputs) != 3 || len(j.Sources) != 2 {
		t.Fatalf("shared patches %v, sources %v", j.RecipeInputs, j.Sources)
	}
	for _, pg := range j.PG {
		name := j.InputsByPG[pg][0]
		put(t, filepath.Join(e.Options.Root, "src", name), name)
		recipe, err := e.makeDEB(context.Background(), j, pg, t.TempDir(), t.TempDir(), &Result{}, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		for rel, f := range j.RecipeInputs {
			path := filepath.Join(filepath.Dir(recipe), rel)
			if f.SHA256 != Hash([]byte(rel)) || fileExists(path) != (pg == 19) {
				t.Errorf("unexpected patch %s for PG%d", rel, pg)
			}
		}
		if !fileExists(filepath.Join(recipe, "patches", "pg_curl.patch")) {
			t.Error("local patch missing from recipe")
		}
	}
	put(t, filepath.Join(e.Options.SpecDir, "pg_anon", "patches", "pgrx.patch"), "changed")
	_, err = e.makeDEB(context.Background(), j, 19, t.TempDir(), t.TempDir(), &Result{}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "recipe input changed") || len(e.Exec.(*fakeExecutor).commands) != 2 {
		t.Fatalf("expected changed patch to block make, got %v", err)
	}
}

func TestIvorySQLContribDEBMissingPatch(t *testing.T) {
	e := ivoryDEBFixture(t)
	path := filepath.Join(e.Options.SpecDir, "zhparser", "patches", "pg19.patch")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	e.Options.PG = ""
	p, err := e.Prepare("pkg", []string{"ivorysql-18-contrib"})
	if err != nil || len(p.Jobs[0].RecipeInputs) != 0 {
		t.Fatalf("PG18 depended on PG19 patches: %v, %v", p, err)
	}
	if _, err = e.Prepare("pkg", []string{"ivorysql-19-contrib"}); !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "pg19.patch") {
		t.Fatalf("expected missing PG19 patch error, got %v", err)
	}
	if err := os.Symlink(filepath.Join(e.Options.SpecDir, "ivorysql-contrib", "Makefile"), path); err != nil {
		t.Fatal(err)
	}
	if _, err = e.Prepare("pkg", []string{"ivorysql-19-contrib"}); err == nil {
		t.Fatal("accepted a symlink as a shared patch")
	}
}
