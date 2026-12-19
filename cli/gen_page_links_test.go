package cli

import (
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCatalogRelationshipsLinkOnlyPublishedExtensions(t *testing.T) {
	cache := &ExtensionCache{ExtMap: map[string]*Extension{
		"vector": {Name: "vector"},
		"draft":  {Name: "draft", State: sql.NullString{Valid: true, String: "not-ready"}},
		"empty":  nil,
	}}
	g := NewExtensionGenerator(cache, "")
	for _, name := range []string{"source_only", "draft", "empty"} {
		t.Run(name, func(t *testing.T) {
			ext := &Extension{Requires: []string{"vector", name}, RequireBy: []string{name}, SeeAlso: []string{name}}
			got := g.generateRelationships(ext, []*Extension{{Name: name}})
			if !strings.Contains(got, ExtShortcode("vector", "")) {
				t.Fatalf("published extension must remain linked: %s", got)
			}
			if strings.Contains(got, ExtShortcode(name, "")) || strings.Count(got, "`"+name+"`") != 4 {
				t.Fatalf("all relationship roles must preserve non-page names as text: %s", got)
			}
		})
	}
	if got := g.extensionReference(""); got != "" {
		t.Fatalf("empty relationship = %q", got)
	}
	if got := NewExtensionGenerator(nil, "").extensionReference("source_only"); got != "`source_only`" {
		t.Fatalf("uncached relationship = %q", got)
	}
}

func TestCatalogLicenseNavigationUsesCanonicalTerms(t *testing.T) {
	g := NewListGenerator(&ExtensionCache{}, "")
	for _, locale := range []string{"en", "zh"} {
		t.Run(locale, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "license.md")
			if err := g.GenerateLicenseList(locale, path); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, term := range []string{"0BSD", "BSD-2-Clause", "BSD-3-Clause", "Artistic-1.0", "Artistic-2.0"} {
				if !strings.Contains(string(data), LicenseShortcode(term)) {
					t.Errorf("missing canonical license term %s", term)
				}
			}
			for _, absent := range []string{"BSD 0-Clause", "BSD 2-Clause", "BSD 3-Clause", "Artistic"} {
				if strings.Contains(string(data), LicenseShortcode(absent)) {
					t.Errorf("navigation links absent taxonomy %s", absent)
				}
			}
		})
	}
}

func TestCatalogLicenseTextLinks(t *testing.T) {
	for _, name := range []string{"0BSD", "BSD-2-Clause", "BSD-3-Clause", "Artistic-1.0", "Artistic-2.0", "Elastic-2.0"} {
		if getLicenseInfo(name).URL == "#" {
			t.Errorf("missing license text for %s", name)
		}
	}
	for _, name := range []string{"GPL-3.0-or-later", "AGPL-3.0-only", "LGPL-2.0-only"} {
		want := "https://spdx.org/licenses/" + name + ".html"
		if got := getLicenseInfo(name).URL; got != want {
			t.Errorf("license text for %s = %s, want %s", name, got, want)
		}
	}
}

func TestCatalogInstallLinksPointToCurrentGuides(t *testing.T) {
	g := NewExtensionGenerator(&ExtensionCache{PGVersions: []int{17}}, "")
	got := g.generateInstallSection(&Extension{Name: "sample", Pkg: "sample", NeedLoad: true, NeedDDL: true, Extra: JsonMap{"type": "preload"}})
	for _, action := range []string{"install", "config", "create"} {
		if !strings.Contains(got, "https://pigsty.io/docs/pgsql/ext/"+action+"/") {
			t.Errorf("missing current %s guide: %s", action, got)
		}
	}
	if strings.Contains(got, "ext.pgsty.com/usage/") {
		t.Fatal("removed usage route is still generated")
	}
}

func TestProductOverviewLinksUseCanonicalLicenseAnchors(t *testing.T) {
	cache := &ExtensionCache{}
	for name, generate := range map[string]func(string) error{
		"cc": NewCCListGenerator(cache, "").GenerateOverviewPage,
		"io": NewIOListGenerator(cache, "").GenerateOverviewPage,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "_index.md")
			if err := generate(path); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, anchor := range []string{"0bsd", "bsd2clause", "bsd3clause", "artistic10", "artistic20"} {
				if !strings.Contains(string(data), `href="/ext/license#`+anchor+`"`) {
					t.Errorf("missing canonical license anchor %s", anchor)
				}
			}
			for _, absent := range []string{"bsd0clause", "artistic"} {
				if strings.Contains(string(data), `href="/ext/license#`+absent+`"`) {
					t.Errorf("overview links absent license anchor %s", absent)
				}
			}
		})
	}
}

func TestCatalogPageRequiresChineseSourceBeforeReplacingEnglish(t *testing.T) {
	g := NewExtensionGenerator(&ExtensionCache{}, t.TempDir())
	g.StubDir, g.ChineseStubDir = t.TempDir(), t.TempDir()
	for dir, body := range map[string]string{g.StubDir: "## Usage\n\nEnglish text.\n", g.OutputDir: "Previous page.\n"} {
		if err := os.WriteFile(filepath.Join(dir, "demo.md"), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	err := g.GenerateExtensionPage(t.Context(), &Extension{Name: "demo", Pkg: "demo"})
	if err == nil || !strings.Contains(err.Error(), filepath.Join(g.ChineseStubDir, "demo.md")) {
		t.Fatalf("missing Chinese source: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(g.OutputDir, "demo.md"))
	if err != nil || string(data) != "Previous page.\n" {
		t.Fatalf("previous page = %q, %v", data, err)
	}
}

func TestCatalogSourceLinksKeepIndividualFiles(t *testing.T) {
	g := NewExtensionGenerator(&ExtensionCache{}, "")
	g.Locale = DocsZH
	ext := &Extension{Source: sql.NullString{String: "one.tar.gz https://example.org/notes.pdf", Valid: true}}
	content := g.generateSourceSection(ext)
	for _, link := range []string{"https://repo.pigsty.cc/ext/src/one.tar.gz", "https://example.org/notes.pdf"} {
		if !strings.Contains(content, `link="`+link+`"`) {
			t.Errorf("missing link %s: %s", link, content)
		}
	}
}

func TestOperationalGuideLinksResolve(t *testing.T) {
	for _, name := range []string{"README.md", "AGENTS.md"} {
		path := filepath.Join("..", name)
		body, err := os.ReadFile(path)
		if name == "AGENTS.md" && os.IsNotExist(err) {
			continue // Local instructions are not part of a clean checkout.
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range regexp.MustCompile(`\]\((docs/[^ )#]+)`).FindAllStringSubmatch(string(body), -1) {
			if _, err := os.Stat(filepath.Join("..", match[1])); err != nil {
				t.Errorf("%s links to %s: %v", name, match[1], err)
			}
		}
	}
}
