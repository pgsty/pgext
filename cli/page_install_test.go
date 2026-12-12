package cli

import (
	"database/sql"
	"strings"
	"testing"
)

func TestInstallRepoIncludesBothPackageSuppliers(t *testing.T) {
	nullString := func(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }
	cases := []struct {
		name, repo, rpm, deb, command string
	}{
		{"pgdg", "PGDG", "PGDG", "PGDG", "pig repo add pgdg -u"},
		{"pgexporter_ext", "PGDG", "PGDG", "PIGSTY", "pig repo add pgsql -u"},
		{"pigsty_rpm", "PGDG", "PIGSTY", "PGDG", "pig repo add pgsql -u"},
		{"legacy_pgdg", "PGDG", "", "", "pig repo add pgdg -u"},
		{"mixed", "MIXED", "PGDG", "PIGSTY", "pig repo add pgsql -u"},
		{"pigsty", "PIGSTY", "PIGSTY", "PIGSTY", "pig repo add pgsql -u"},
		{"unknown", "", "", "", "pig repo add pgsql -u"},
	}
	cache := &ExtensionCache{PGVersions: []int{17}}
	generators := map[string]func(*Extension) string{
		"catalog": NewExtensionGenerator(cache, "").generateInstallSection,
		"io":      NewIOPageGenerator(cache, "", "").generateInstall,
		"cc":      NewCCPageGenerator(cache, "", "").generateInstall,
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ext := &Extension{Name: tc.name, Pkg: tc.name, Repo: nullString(tc.repo), RpmRepo: nullString(tc.rpm), DebRepo: nullString(tc.deb)}
			for name, generate := range generators {
				t.Run(name, func(t *testing.T) {
					got := generate(ext)
					if !strings.Contains(got, tc.command) {
						t.Fatalf("missing %q in install instructions: %s", tc.command, got)
					}
					if ext.Repo != nullString(tc.repo) {
						t.Fatal("generation changed curated supplier")
					}
				})
			}
		})
	}
}

func TestGeneratedInstallSyntax(t *testing.T) {
	cache := &ExtensionCache{ExtMap: map[string]*Extension{
		"base": {Name: "base", NeedLoad: true, Extra: JsonMap{"lib": "base_lib", "type": "preload"}},
	}}
	for _, locale := range []DocsLocale{DocsZH, DocsEN} {
		catalog := NewExtensionGenerator(cache, "")
		catalog.Locale = locale
		product := &CCPageGenerator{Cache: cache, Locale: locale}
		for _, render := range []func(*Extension) string{catalog.generateInstallSection, product.generateInstall} {
			got := render(&Extension{Name: "uuid-ossp", Contrib: true, NeedDDL: true})
			if !strings.Contains(got, `CREATE EXTENSION "uuid-ossp";`) {
				t.Errorf("%s contrib DDL: %s", locale, got)
			}
			got = render(&Extension{Name: "select", Pkg: "select", NeedDDL: true, NeedLoad: true,
				Extra: JsonMap{"lib": "plugin", "type": "preload"}, Requires: []string{"base"}})
			for _, want := range []string{`CREATE EXTENSION "select" CASCADE;`, "shared_preload_libraries = 'base_lib, plugin'\n"} {
				if !strings.Contains(got, want) {
					t.Errorf("%s: missing %q in %s", locale, want, got)
				}
			}
		}
	}
}

func TestNonPreloadInstructions(t *testing.T) {
	session := &Extension{Name: "auto_explain", Pkg: "auto_explain", Contrib: true, NeedLoad: true, Extra: JsonMap{"type": "headless"}}
	cache := &ExtensionCache{ExtMap: map[string]*Extension{session.Name: session}}
	for _, render := range []func(*Extension) string{
		NewExtensionGenerator(cache, "").generateInstallSection,
		NewCCPageGenerator(cache, "", "").generateInstall,
		NewIOPageGenerator(cache, "", "").generateInstall,
	} {
		got := render(session)
		if strings.Contains(got, "shared_preload_libraries") || !(strings.Contains(got, "启用") || strings.Contains(got, "enable")) {
			t.Fatalf("unexpected session load advice: %s", got)
		}
		got = render(&Extension{Name: "plugin", Pkg: "plugin", NeedLoad: true, Extra: JsonMap{"type": "preload"}, Requires: []string{session.Name}})
		if !strings.Contains(got, "shared_preload_libraries = 'plugin'") {
			t.Fatalf("session-only dependency was preloaded: %s", got)
		}
	}
}

func TestInstallCommandsMatchPackageSide(t *testing.T) {
	cache := &ExtensionCache{PGVersions: []int{19, 18, 17, 16, 15}}
	ext := &Extension{Name: "member", Pkg: "family", PgVer: []string{"19", "18", "17", "16", "15"},
		RpmPg: []string{"19", "18"}, DebPg: []string{"19"},
		RpmPkg: sql.NullString{String: "kernel-$v", Valid: true}, DebPkg: sql.NullString{String: "kernel-$v", Valid: true}}
	for _, render := range []func(*Extension) string{NewCCPageGenerator(cache, "", "").generateInstall, NewIOPageGenerator(cache, "", "").generateInstall} {
		text := render(ext)
		if !strings.Contains(text, "dnf install -y kernel-18") || !strings.Contains(text, "apt install -y kernel-19") ||
			strings.Contains(text, "apt install -y kernel-18") || strings.Contains(text, "kernel-15") {
			t.Fatalf("install commands ignore package format coverage: %s", text)
		}
	}
}
