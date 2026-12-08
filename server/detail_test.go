/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const vectorDocEN = "## Usage\n\nSources:\n\n- [README](https://github.com/pgvector/pgvector)\n\n" +
	"Store embeddings with `vector`.\n\n### Quick Start\n\n```sql\nCREATE EXTENSION vector;\nSELECT 1; -- probe\n```\n\n" +
	"> [!NOTE]\n> Needs PostgreSQL 13 or later.\n\n" +
	"| operator | meaning |\n|---|---|\n| `<->` | L2 distance |\n\n" +
	"Raw <b>html</b>, a [bad link](javascript:alert(1)) and a [local](/ext/halfvec).\n"

// primeVector loads the detail data of the fixture's vector extension into
// the response cache, the way the database queries would.
func primeVector(t *testing.T, a *api) {
	t.Helper()
	snap := a.store.Get()
	vector := snap.ByName["vector"]
	set := func(key string, _ loader, v any) {
		body, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		a.cache.Set(key, body)
	}
	cells := map[string]any{"cells": []MatrixCell{
		{PG: 18, OS: "el9.x86_64", Name: "pgvector_18", State: "AVAIL", Org: "pgdg", Version: "0.8.1", Count: 2},
		{PG: 17, OS: "el9.x86_64", State: "MISS"},
		{PG: 18, OS: "d12.x86_64", Name: "postgresql-18-pgvector", State: "AVAIL", Org: "pigsty", Version: "0.8.1", Count: 1},
	}}
	for _, scope := range []detailScope{memberScope, familyScope} {
		key, load := a.matrixSource(snap, vector, scope)
		set(key, load, cells)
	}
	key, load := a.docSource(snap, vector, "en")
	set(key, load, map[string]any{"content": vectorDocEN})
	key, load = a.docSource(snap, vector, "zh")
	set(key, load, map[string]any{"content": "## 用法\n\n> [!WARNING] 生产前请评估。\n\n用 `vector` 存储向量。\n"})
	key, load = a.filesSource(snap, vector, familyScope, 0, "")
	set(key, load, map[string]any{"files": []FileRow{
		{PG: 18, OS: "el9.x86_64", Name: "pgvector_18", Repo: "pgdg18", Org: "pgdg", Ver: "0.8.1-1PGDG.rhel9", File: "pgvector_18-0.8.1.rpm", SHA256: "abcdef0123456789", Size: 2 << 20, URL: "https://example.test/pgvector_18-0.8.1.rpm"},
		{PG: 18, OS: "el9.x86_64", Name: "pgvector_18", Repo: "pgdg18", Org: "pgdg", Ver: "0.8.0-1PGDG.rhel9", File: "pgvector_18-0.8.0.rpm", URL: "https://example.test/pgvector_18-0.8.0.rpm"},
	}})
	key, load = a.changelogSource(snap, vector, familyScope)
	set(key, load, map[string]any{"entries": []ChangelogRow{{DS: "2026-11-01", Old: "0.8.0", New: "0.8.1", NoteEn: "bump", NoteZh: "升级"}}})
}

func mustContain(t *testing.T, where, body string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Errorf("%s is missing %s", where, want)
		}
	}
}

func TestExtensionPageIsServerRendered(t *testing.T) {
	a := testAPI()
	primeVector(t, a)
	mux := newMux(a)

	w := get(t, mux, "/ext/vector")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	body := w.Body.String()
	mustContain(t, "/ext/vector", body,
		`<main id="app" data-ssr="ext" data-visit="vector">`,
		`id="ext-overview"`, `id="ext-relations"`, `id="ext-packages"`, `id="ext-build"`, `id="ext-install"`, `id="ext-usage"`,
		`<h1><a class="title-link" href="/pkg/pgvector"`,
		`<p class="ext-tagline">vector data type and ivfflat and hnsw</p>`,
		`<a class="tg hero-tag" href="/?tag=embedding">embedding</a>`,
		`href="https://github.com/pgvector/pgvector" target="_blank" rel="noopener">`,
		`CREATE EXTENSION vector CASCADE;`, `<code>btree_gist</code>`,
		`<button class="cellv org-pgdg" data-target-ext="vector" data-tip="pgvector_18 · 2 builds">PGDG 0.8.1</button>`,
		`<span class="cellv st-miss">MISS</span>`,
		`<b>2</b> of <b>4</b> build targets carry a binary`,
		`<a href="/pg/18">PG 18</a>`, `<a href="/os/el9.x86_64">`,
		`<details class="extra-meta">`, `&quot;name&quot;: &quot;vector&quot;`,
		// usage manual
		`<article class="prose usage-prose">`,
		`<h3 id="doc-quick-start">Quick Start</h3>`,
		`<div class="md-code"><div class="md-codebar"><span>sql</span><button data-copy="CREATE EXTENSION vector;`+"\n"+`SELECT 1; -- probe">copy</button></div>`,
		`<code class="language-sql"><span class="tok-kw">CREATE</span> <span class="tok-kw">EXTENSION</span> vector;`,
		`<span class="tok-cmt">-- probe</span>`,
		`<div class="md-alert md-alert-note"><p class="md-alert-title"><span>ⓘ</span>Note</p>`,
		`<p>Needs PostgreSQL 13 or later.</p>`,
		`<div class="md-table"><table>`, `<code>&lt;-&gt;</code>`,
		`Raw &lt;b&gt;html&lt;/b&gt;`, `a bad link and`, `<a href="/ext/halfvec">local</a>`,
		`<a href="https://github.com/pgvector/pgvector" target="_blank" rel="noopener">README</a>`,
	)
	for _, bad := range []string{"javascript:", "<b>html</b>", `id="doc-usage"`, `<div class="boot"`, "[!NOTE]"} {
		if strings.Contains(body, bad) {
			t.Errorf("/ext/vector must not contain %q", bad)
		}
	}

	zh := get(t, mux, "/zh/ext/vector").Body.String()
	mustContain(t, "/zh/ext/vector", zh,
		`<html lang="zh-CN">`, `<h2>概览</h2>`,
		`<h1><a class="title-link" href="/zh/pkg/pgvector"`,
		`<a class="tg hero-tag" href="/zh/?tag=embedding">`,
		`<a href="/zh/pg/18">PG 18</a>`,
		`<div class="md-alert md-alert-warning"><p class="md-alert-title"><span>⚠</span>警告</p>`,
		`<p>生产前请评估。</p>`, `用 <code>vector</code> 存储向量。`,
	)
	if strings.Contains(zh, `<h3 id="doc-用法">`) || strings.Contains(zh, "仅英文") {
		t.Error("the zh page must strip the 用法 heading and use the zh manual")
	}
}

func TestPackagePageIsServerRendered(t *testing.T) {
	a := testAPI()
	primeVector(t, a)
	body := get(t, newMux(a), "/pkg/pgvector").Body.String()
	mustContain(t, "/pkg/pgvector", body,
		`<main id="app" data-ssr="pkg" data-visit="vector">`,
		`id="pkg-family"`, `id="pkg-packages"`, `id="pkg-downloads"`, `id="pkg-build"`, `id="pkg-install"`, `id="pkg-changelog"`,
		`<button data-ftab="18" aria-selected="true">PG 18</button>`,
		`<tr><td class="f-os"><a href="/os/el9.x86_64">el9.x86_64</a></td><td>pgvector_18</td><td>0.8.1-1PGDG.rhel9</td>`,
		`<tr class="older">`, `<td class="f-size">2.0 MiB</td>`, `>abcdef0123…</button>`,
		`<button class="chip" data-fall>show all 2 builds</button>`,
		`<span class="chlog-old">0.8.0</span><span class="chlog-arrow">→</span><b class="chlog-new">0.8.1</b>`,
		`data-target-pkg="pgvector"`, `pig install pgvector`,
	)
	if strings.Contains(body, `class="mx-summary"`) {
		t.Error("package matrices omit the per-extension summary line")
	}
}

func TestDetailPagesDegradeAndNotFound(t *testing.T) {
	mux := testMux() // nothing primed: every live query is unavailable
	w := get(t, mux, "/ext/timescaledb")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	mustContain(t, "/ext/timescaledb", w.Body.String(),
		`<h1><a class="title-link" href="/pkg/timescaledb"`, `shared_preload_libraries = &#39;timescaledb&#39;`,
		`<div class="hydrate-err">failed to load: catalog database unavailable</div>`)

	pkg := get(t, mux, "/pkg/timescaledb").Body.String()
	if strings.Contains(pkg, `id="pkg-changelog"`) || strings.Contains(pkg, `data-scroll="pkg-changelog"`) {
		t.Error("a package without changelog rows must omit the section and its toc entry")
	}

	for path, name := range map[string]string{"/ext/no_such": "no_such", "/zh/pkg/nope": "nope"} {
		w := get(t, mux, path)
		if w.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, w.Code)
		}
		mustContain(t, path, w.Body.String(), `data-ssr=`, `ERROR:  extension "`+name+`" does not exist`)
		if strings.Contains(w.Body.String(), "data-visit") {
			t.Errorf("GET %s must not record a visit", path)
		}
	}
	if body := get(t, mux, "/zh/ext/no_such").Body.String(); !strings.Contains(body, `<a href="/zh/">← 返回目录</a>`) {
		t.Error("the zh not-found page must link back to the zh catalog")
	}
}

func testRC() rc { return rc{lang: "en", snap: fixtureSnapshot()} }

func TestBuildGuide(t *testing.T) {
	for _, lang := range []string{"en", "zh"} {
		c := rc{lang: lang, snap: fixtureSnapshot()}
		html := c.buildHTML(&Ext{Name: "h3_postgis", Pkg: "pg_h3", RPMBuild: true, DEBBuild: true,
			RPMPG: []int{99}, DEBPG: []int{98}, Tarball: "h3-pg.tar.gz h3.tar.gz h3.tar.gz"})
		mustContain(t, "build guide "+lang, html, "pgext pkg pg_h3 --plan\npgext pkg pg_h3", "pgext env repo\npgext env tool\npgext env spec")
		if regexp.MustCompile(`pig build|PG 99|PG 98|%20`).MatchString(html) {
			t.Errorf("%s: build guide leaks published coverage or bad escapes", lang)
		}
		domain := map[string]string{"en": "io", "zh": "cc"}[lang]
		mustContain(t, "build guide "+lang, html, `href="https://repo.pigsty.`+domain+`/ext/src/h3-pg.tar.gz"`)
		if n := len(regexp.MustCompile(`href="[^"]*/h3.tar.gz"`).FindAllString(html, -1)); n != 1 {
			t.Errorf("%s: duplicate source inputs rendered %d times", lang, n)
		}
	}
	c := testRC()
	if !strings.Contains(c.buildHTML(&Ext{Name: "source", Pkg: "source", RPMBuild: true}), "pgext pkg source") {
		t.Error("a recipe flag must produce build guidance for an unpackaged extension")
	}
	if strings.Contains(c.buildHTML(&Ext{Name: "provider", Pkg: "provider"}), "pgext pkg") ||
		strings.Contains(c.buildHTML(&Ext{Name: "pg_stat_statements", Contrib: true, RPMBuild: true}), "pgext pkg") {
		t.Error("no recipe, or contrib, must not produce PGEXT build guidance")
	}
	if !strings.Contains(c.buildHTML(&Ext{Name: "rust", Pkg: "rust", DEBBuild: true, PGRXVer: "0.19.3"}), "pgext env pgrx --pgrx 0.19.3") ||
		strings.Contains(c.buildHTML(&Ext{Name: "rust", Pkg: "rust", DEBBuild: true, PGRXVer: "=0.16.1"}), "--pgrx =") {
		t.Error("pgrx setup must only pin plain version numbers")
	}
}

func TestInstallRepositoryAndLoading(t *testing.T) {
	c := testRC()
	repoCmd := regexp.MustCompile(`pig repo add \w+ -u`)
	for _, tc := range []struct {
		name string
		ext  Ext
		want string
	}{
		{"PGDG only", Ext{Repo: "PGDG", RPMRepo: "PGDG", DEBRepo: "PGDG"}, "pig repo add pgdg -u"},
		{"Pigsty DEB", Ext{Repo: "PGDG", RPMRepo: "PGDG", DEBRepo: "PIGSTY"}, "pig repo add pgsql -u"},
		{"Pigsty RPM", Ext{Repo: "PGDG", RPMRepo: "PIGSTY", DEBRepo: "PGDG"}, "pig repo add pgsql -u"},
		{"legacy PGDG", Ext{Repo: "PGDG"}, "pig repo add pgdg -u"},
		{"Pigsty", Ext{Repo: "PIGSTY"}, "pig repo add pgsql -u"},
		{"contrib", Ext{Repo: "CONTRIB", Contrib: true}, ""},
	} {
		e := tc.ext
		e.Name, e.Packaged = "pgexporter_ext", true
		got := repoCmd.FindAllString(c.installHTML(&e), -1)
		if (tc.want == "" && len(got) != 0) || (tc.want != "" && (len(got) != 1 || got[0] != tc.want)) {
			t.Errorf("%s: repo commands = %v, want %q", tc.name, got, tc.want)
		}
	}
	if got := repoCmd.FindAllString(c.installHTML(&Ext{Name: "x"}), -1); len(got) != 0 {
		t.Errorf("source-only entries must not suggest a repository, got %v", got)
	}
	for _, kind := range []string{"headless", "standard", ""} {
		html := c.installHTML(&Ext{Name: "plugin", Kind: kind, NeedLoad: true, Libs: []string{"plugin"}})
		if strings.Contains(html, "shared_preload_libraries =") || !strings.Contains(html, `href="#ext-usage"`) {
			t.Errorf("kind %q: explicit loading must point at the manual, not invent a preload", kind)
		}
	}
	html := c.installHTML(&Ext{Name: "demo", Kind: "preload", NeedLoad: true, PreloadLibs: []string{"dependency", "demo"}})
	mustContain(t, "preload install", html, `data-copy="shared_preload_libraries = &#39;dependency, demo&#39;"`)
}

func TestPackageTabsAlignCommands(t *testing.T) {
	c := testRC() // active PG 18 and 17
	html := c.packageTabsHTML(&Ext{Name: "vector", Pkg: "pgvector", RPMPkg: "pgvector_$v", RPMPG: []int{18, 17, 16}, DEBPkg: "postgresql-$v-pgvector", DEBPG: []int{18}}, "pgvector")
	mustContain(t, "package tabs", html,
		"pig install pgvector;         # for the active PG major\npig install pgvector -v 18;   # install for PG 18",
		"sudo dnf install pgvector_18;   # PG 18\nsudo dnf install pgvector_17;   # PG 17",
		"sudo apt install postgresql-18-pgvector;   # PG 18",
		`<div data-ipane="1" hidden>`)
	if strings.Contains(html, "PG 16") {
		t.Error("inactive majors must not be offered")
	}
}

func TestFilesKeepServerVersionOrder(t *testing.T) {
	files := []FileRow{
		{PG: 18, OS: "el9.x86_64", Name: "example_18", Ver: "1.10-1", File: "1.10-1", URL: "/file"},
		{PG: 18, OS: "el9.x86_64", Name: "example_18", Ver: "1.9-1", File: "1.9-1", URL: "/file"},
	}
	html := testRC().filesHTML(files)
	if !regexp.MustCompile(`<tr><td[^>]*>[\s\S]*?<td>1\.10-1</td>`).MatchString(html) ||
		!regexp.MustCompile(`<tr class="older">[\s\S]*?<td>1\.9-1</td>`).MatchString(html) {
		t.Error("files must keep the server's newest-first order and mark older builds")
	}
}

func TestRenderUsage(t *testing.T) {
	html := renderUsage("Usage\n-----\n\n# Top\n\n## Top\n\n```\nplain <tag>\n```\n\n"+
		"```postgresql.conf\nshared_preload_libraries = 'timescaledb'  # note\n```\n\n"+
		"> plain quote\n\n> [!TIP] Inline tip.\n\n![logo](https://example.test/x.png) ![local](logo.png) <https://pgext.cloud>\n", "en")
	mustContain(t, "usage manual", html,
		`<h3 id="doc-top">Top</h3>`, `<h3 id="doc-top-2">Top</h3>`,
		`<span>text</span>`, `<code class="language-text">plain &lt;tag&gt;</code>`,
		`<span class="tok-var">shared_preload_libraries</span> = <span class="tok-str">&#39;timescaledb&#39;</span>  <span class="tok-cmt"># note</span>`,
		"<blockquote>\n<p>plain quote</p>\n</blockquote>",
		`<div class="md-alert md-alert-tip"><p class="md-alert-title"><span>☛</span>Tip</p>`, `<p>Inline tip.</p>`,
		`<img src="https://example.test/x.png" alt="logo" loading="lazy">`, ` local `,
		`<a href="https://pgext.cloud" target="_blank" rel="noopener">https://pgext.cloud</a>`,
	)
	if strings.Contains(html, "<h1") || strings.Contains(html, "<h2") || strings.Contains(html, `id="doc-usage"`) || strings.Contains(html, `src="logo.png"`) {
		t.Errorf("usage manual keeps top-level headings or unsafe images:\n%s", html)
	}
	if got := highlightCode("sudo dnf install \"$PKG\" ${V} 18 # done", "sh"); got !=
		`<span class="tok-kw">sudo</span> <span class="tok-kw">dnf</span> <span class="tok-kw">install</span> <span class="tok-str">&quot;$PKG&quot;</span> <span class="tok-var">${V}</span> <span class="tok-num">18</span> <span class="tok-cmt"># done</span>` {
		t.Errorf("bash highlight = %s", got)
	}
	if got := highlightCode("<x>", "rust"); got != "&lt;x&gt;" {
		t.Errorf("unknown languages are escaped only, got %s", got)
	}
}

func TestKernelBundleGuidesAndHistory(t *testing.T) {
	c := testRC()
	pase := &Ext{Name: "pase", Pkg: "pase", Kernel: "polardb", RPMPkg: "polardb-$v", DEBPkg: "polardb-$v",
		RPMPG: []int{17}, DEBPG: []int{17}, RPMBuild: true, RepoURL: "https://example.org/polar"}
	for _, lang := range []string{"en", "zh"} {
		c.lang = lang
		for _, body := range []string{c.installHTML(pase), c.packageInstallHTML("pase", pase)} {
			mustContain(t, lang+" bundle", body, "pig repo add pgsql -u", "sudo dnf install polardb-17", "sudo apt install polardb-17")
			if strings.Contains(body, "pig install pase") {
				t.Error("suggested an unregistered PIG alias")
			}
		}
		mustContain(t, lang+" build", c.buildHTML(pase), "pgext pkg polardb")
	}
	if matchesScope(pase, "source") || matchesScope(pase, "packaged") || !matchesScope(pase, "unpacked") {
		t.Fatal("incorrect distribution classification")
	}
	if got := historyPackages(c.snap, pase, memberScope); !slices.Equal(got, []string{"pase", "polardb-17"}) {
		t.Errorf("PolarDB history keys: %q", got)
	}
	lead := &Ext{Name: "ivorysql_ora", Pkg: "ivorysql", Kernel: "ivorysql", Packaged: true, RPMPkg: "ivorysql-$v", RPMPG: []int{16}}
	member := &Ext{Name: "plisql", Pkg: "ivorysql", Kernel: "ivorysql", Packaged: true, DEBPkg: "ivorysql-$v", DEBPG: []int{15, 16}}
	snap := &Snapshot{Exts: []*Ext{lead, member}}
	if got := historyPackages(snap, lead, memberScope); !slices.Equal(got, []string{"ivorysql", "ivorysql-16"}) {
		t.Errorf("member history keys: %q", got)
	}
	if got := historyPackages(snap, lead, familyScope); !slices.Equal(got, []string{"ivorysql", "ivorysql-15", "ivorysql-16"}) {
		t.Errorf("family history keys: %q", got)
	}
}
