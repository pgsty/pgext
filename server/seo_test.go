/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestClassifyPageStatusesAndCanonicals(t *testing.T) {
	snap := fixtureSnapshot()
	cases := []struct {
		path      string
		status    int
		canonical string
	}{
		{"/", 200, "/"},
		{"/ext/vector", 200, "/ext/vector"},
		{"/ext/vector/", 200, "/ext/vector"},
		{"/ext/nope", 404, ""},
		{"/ext", 404, ""},
		{"/pkg/pgvector", 200, "/pkg/pgvector"},
		{"/pkg/vector", 404, ""}, // vector is the extension; its package is pgvector
		{"/cate/rag", 200, "/cate/RAG"},
		{"/cate/FDW", 404, ""}, // category without members
		{"/lang/c", 200, "/lang/C"},
		{"/lang/Rust", 404, ""},
		{"/license/postgresql", 200, "/license/PostgreSQL"},
		{"/license/Unknown", 200, "/license/Unknown"},
		{"/repo/pigsty", 200, "/repo/PIGSTY"},
		{"/repo/n/a", 404, ""},
		{"/pg/18", 200, "/pg/18"},
		{"/pg/14", 200, "/pg/14"},
		{"/pg/12", 404, ""},
		{"/pg/x", 404, ""},
		{"/os/EL9.X86_64", 200, "/os/el9.x86_64"},
		{"/os/d12.x86_64", 200, "/os/d12.x86_64"},
		{"/os/u24.x86_64", 404, ""}, // not an active target
		{"/matrix", 200, "/matrix"},
		{"/list", 200, "/list"},
		{"/list/cate", 200, "/list/category"},
		{"/list/license", 200, "/list/license"},
		{"/list/nope", 404, ""},
		{"/about", 200, "/about"},
		{"/nope", 404, ""},
		{"/index.html", 404, ""},
	}
	for _, tc := range cases {
		for _, lang := range []string{"en", "zh"} {
			h := classifyPage(snap, tc.path, lang)
			if h.Status != tc.status || h.Path != tc.canonical {
				t.Errorf("%s (%s): status=%d canonical=%q, want %d %q", tc.path, lang, h.Status, h.Path, tc.status, tc.canonical)
			}
			if h.Title == "" || !strings.HasSuffix(h.Title, titleSuffix) {
				t.Errorf("%s (%s): title %q lacks the site suffix", tc.path, lang, h.Title)
			}
			if h.Status == 200 && h.Description == "" {
				t.Errorf("%s (%s): empty description", tc.path, lang)
			}
		}
	}
	if h := classifyPage(nil, "/ext/vector", "en"); h.Status != 200 || h.Path != "" {
		t.Errorf("nil snapshot head = %+v, want a generic 200 without canonical", h)
	}
}

func TestPageHeadsAreLocalized(t *testing.T) {
	snap := fixtureSnapshot()
	for _, tc := range []struct{ path, lang, title, desc string }{
		{"/ext/timescaledb", "en", "timescaledb · PostgreSQL Extension · PGEXT.CLOUD", "time-series database"},
		{"/ext/timescaledb", "zh", "timescaledb · PostgreSQL 扩展 · PGEXT.CLOUD", "时序数据库扩展插件"},
		{"/ext/vector", "zh", "vector · PostgreSQL 扩展 · PGEXT.CLOUD", "vector data type and ivfflat and hnsw"}, // no zh_desc
		{"/pkg/pgvector", "en", "pgvector · Extension Package · PGEXT.CLOUD", "vector data type and ivfflat and hnsw"},
		{"/cate/TIME", "en", "TIME · Time-Series & Temporal · PGEXT.CLOUD", "PostgreSQL extensions: 1 catalogued, 1 packaged."},
		{"/os/el9.x86_64", "zh", "el9.x86_64 · 操作系统 · PGEXT.CLOUD", "可在 EL 9 · x86_64（el9.x86_64）上安装的 PostgreSQL 扩展：收录 3 个，其中 3 个已打包。"},
		{"/list/kind", "en", "Extension Kinds · PGEXT.CLOUD", "Extension Kinds: standard, preload, pure-SQL, headless"},
		{"/", "en", "PostgreSQL Extension Catalog · PGEXT.CLOUD", "Explore 4 PostgreSQL extensions, including 3 catalogued as packaged, with package availability across 2 Linux targets."},
	} {
		h := classifyPage(snap, tc.path, tc.lang)
		if h.Title != tc.title || h.Description != tc.desc {
			t.Errorf("%s (%s):\n title %q\n  want %q\n desc  %q\n  want %q", tc.path, tc.lang, h.Title, tc.title, h.Description, tc.desc)
		}
	}
}

func TestShellRendersHeadMetadata(t *testing.T) {
	mux := testMux()
	w := get(t, mux, "/zh/ext/timescaledb")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{
		`<html lang="zh-CN">`,
		`<title>timescaledb · PostgreSQL 扩展 · PGEXT.CLOUD</title>`,
		`<meta name="description" content="时序数据库扩展插件">`,
		`<link rel="canonical" href="https://pgext.cloud/zh/ext/timescaledb">`,
		`<link rel="alternate" hreflang="en" href="https://pgext.cloud/ext/timescaledb">`,
		`<link rel="alternate" hreflang="zh-CN" href="https://pgext.cloud/zh/ext/timescaledb">`,
		`<link rel="alternate" hreflang="x-default" href="https://pgext.cloud/ext/timescaledb">`,
		`<meta property="og:locale" content="zh_CN">`,
		`<meta property="og:url" content="https://pgext.cloud/zh/ext/timescaledb">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("shell is missing %s", want)
		}
	}
	if strings.Contains(body, "noindex") {
		t.Error("a live page must stay indexable")
	}

	// The implementation-language filter is not a UI language switch.
	if body := get(t, mux, "/?lang=C").Body.String(); !strings.Contains(body, `<html lang="en">`) ||
		!strings.Contains(body, `<link rel="canonical" href="https://pgext.cloud/">`) {
		t.Error("/?lang=C must render the English home with a query-free canonical")
	}

	// The Chinese home page sits at /zh/.
	if body := get(t, mux, "/zh").Body.String(); !strings.Contains(body, `<link rel="canonical" href="https://pgext.cloud/zh/">`) {
		t.Error("/zh must render the Chinese home with canonical /zh/")
	}

	// Canonical and alternate URLs follow the configured public origin.
	a := testAPI()
	a.siteURL = "https://staging.example.test"
	if body := get(t, newMux(a), "/zh/cate/GIS").Body.String(); !strings.Contains(body, `href="https://staging.example.test/zh/cate/GIS"`) {
		t.Error("canonical URLs must use the configured site origin")
	}
}

func TestUnknownPagesAnswerRealNotFound(t *testing.T) {
	mux := testMux()
	for _, path := range []string{"/ext/no_such_extension", "/pkg/nope", "/list/nope", "/os/win11", "/%3Cscript%3E"} {
		w := get(t, mux, path)
		if w.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", path, w.Code)
			continue
		}
		body := w.Body.String()
		if !strings.Contains(body, `<meta name="robots" content="noindex">`) || strings.Contains(body, `rel="canonical"`) {
			t.Errorf("GET %s: a 404 shell must be noindex without canonical", path)
		}
		if !strings.Contains(body, `id="app"`) {
			t.Errorf("GET %s: the SPA must still boot to render its not-found view", path)
		}
		if w.Header().Get("ETag") != "" {
			t.Errorf("GET %s: a 404 must not be conditionally cacheable", path)
		}
		if strings.Contains(body, "<script>") && !strings.Contains(body, `<script type="module"`) {
			t.Errorf("GET %s: request path echoed unescaped", path)
		}
	}
	if w := get(t, mux, "/api/v1/nope"); w.Code != http.StatusNotFound || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Errorf("unknown API path = %d %s, want a JSON 404", w.Code, w.Header().Get("Content-Type"))
	}
	if w := get(t, mux, "/favicon.ico"); w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/x-icon" {
		t.Errorf("/favicon.ico = %d %s, want the embedded icon", w.Code, w.Header().Get("Content-Type"))
	}
}

func TestRobotsAndSitemap(t *testing.T) {
	a := testAPI()
	snap := a.store.Get()
	snap.ByName["vector"].MTime = "2026-11-23"
	mux := newMux(a)

	robots := get(t, mux, "/robots.txt")
	if robots.Code != http.StatusOK || !strings.Contains(robots.Body.String(), "Disallow: /api/") ||
		!strings.Contains(robots.Body.String(), "Sitemap: https://pgext.cloud/sitemap.xml") {
		t.Fatalf("robots.txt = %d %q", robots.Code, robots.Body.String())
	}

	w := get(t, mux, "/sitemap.xml")
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/xml") {
		t.Fatalf("sitemap = %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	var set struct {
		URLs []struct {
			Loc     string `xml:"loc"`
			LastMod string `xml:"lastmod"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(w.Body.Bytes(), &set); err != nil {
		t.Fatalf("sitemap is not valid XML: %v", err)
	}
	locs := map[string]string{}
	for _, u := range set.URLs {
		locs[u.Loc] = u.LastMod
	}
	for loc, lastmod := range map[string]string{
		"https://pgext.cloud/":                   "",
		"https://pgext.cloud/zh/":                "",
		"https://pgext.cloud/ext/vector":         "2026-11-23",
		"https://pgext.cloud/zh/ext/vector":      "2026-11-23",
		"https://pgext.cloud/pkg/pgvector":       "2026-11-23",
		"https://pgext.cloud/cate/RAG":           "",
		"https://pgext.cloud/lang/C":             "",
		"https://pgext.cloud/license/PostgreSQL": "",
		"https://pgext.cloud/repo/PIGSTY":        "",
		"https://pgext.cloud/os/el9.x86_64":      "",
		"https://pgext.cloud/pg/18":              "",
		"https://pgext.cloud/list/capability":    "",
		"https://pgext.cloud/zh/ext/aws_s3":      "",
		"https://pgext.cloud/pkg/timescaledb":    "",
		"https://pgext.cloud/zh/matrix":          "",
		"https://pgext.cloud/about":              "",
		"https://pgext.cloud/zh/list":            "",
		"https://pgext.cloud/license/GPL-2.0":    "",
		"https://pgext.cloud/zh/repo/PGDG":       "",
		"https://pgext.cloud/lang/SQL":           "",
		"https://pgext.cloud/zh/cate/ETL":        "",
		"https://pgext.cloud/zh/os/d12.x86_64":   "",
	} {
		got, ok := locs[loc]
		if !ok {
			t.Errorf("sitemap is missing %s", loc)
		} else if got != lastmod {
			t.Errorf("sitemap %s lastmod = %q, want %q", loc, got, lastmod)
		}
	}
	for _, unwanted := range []string{"https://pgext.cloud/license/Unknown", "https://pgext.cloud/repo/N%2FA"} {
		if _, ok := locs[unwanted]; ok {
			t.Errorf("sitemap lists thin page %s", unwanted)
		}
	}

	// Every listed URL must be a live page whose canonical is itself.
	for loc := range locs {
		lang, rest := splitLangPath(strings.TrimPrefix(loc, "https://pgext.cloud"))
		path, err := url.PathUnescape(rest)
		if err != nil {
			t.Fatalf("%s: %v", loc, err)
		}
		h := classifyPage(snap, path, lang)
		if h.Status != http.StatusOK || pageURL("https://pgext.cloud", h.Path, lang) != loc {
			t.Errorf("sitemap URL %s classifies as %d with canonical %q", loc, h.Status, h.Path)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)
	req.Header.Set("If-None-Match", w.Header().Get("ETag"))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Errorf("conditional sitemap status = %d, want 304", rec.Code)
	}
}

func TestSharedDictionary(t *testing.T) {
	if len(dict.Dims) != 19 || len(dict.Cats) != 16 {
		t.Fatalf("dictionary has %d dims and %d categories", len(dict.Dims), len(dict.Cats))
	}
	if def, ok := dimByName("category"); !ok || def.Key != "cate" || def.Label != "dim.category" {
		t.Fatalf("category dimension = %+v", def)
	}
	if got := uiText("zh", "gmx.lede", "pkgs", "3", "combos", "10"); got != "列出 3 个扩展包在 10 个 Linux × PostgreSQL 组合矩阵下的可用性。" {
		t.Fatalf("uiText substitution = %q", got)
	}
	if got := uiText("en", "no.such.key"); got != "no.such.key" {
		t.Fatalf("unknown key = %q", got)
	}
	if _, err := parseDictionary([]byte("export default { 'single': 'quotes' };")); err == nil {
		t.Fatal("a non-JSON dictionary must be rejected")
	}
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 36560: "36,560", 1234567: "1,234,567"} {
		if got := fmtInt(n); got != want {
			t.Errorf("fmtInt(%d) = %q, want %q", n, got, want)
		}
	}
}
