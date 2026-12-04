/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestCatalogPages(t *testing.T) {
	a := testAPI()
	snap := a.store.Get()
	snap.Cats = []Category{{Name: "RAG", Count: 1}}
	snap.CountPackages, snap.CountBuildSlots = 2, 5
	a.matrixCache = map[string]*matrixCacheEntry{"": {ver: snap.queryVersion(), payload: []byte(`{"pg":[18,17],"os":["el9.x86_64","d12.x86_64"],"rows":[{"p":"pgvector","c":"PMGN","v":["1.2","2.0"],"i":"0.1."}]}`)}}
	mux := newMux(a)
	for _, lang := range []string{"en", "zh"} {
		c := rc{lang, snap}
		for _, tc := range []struct {
			path, kind string
			want       []string
		}{
			{"/", "home", []string{`id="ufield"`, `id="dynamic"`, `<noscript><ul><li><a href="` + c.extHref("postgis") + `"`}},
			{"/list", "list", []string{`class="dimension-group"`, `href="` + c.dimHref("tag") + `"`}},
			{"/list/type", "dim", []string{`data-dim-search`, `<link rel="canonical" href="https://pgext.cloud` + c.dimHref("kind") + `"`, `href="` + c.u("/?kind=standard") + `"`}},
			{"/cate/rag", "nav", []string{`<h1>` + esc(c.catName("RAG")) + `</h1>`, `class="ext-table"`, `href="` + c.extHref("vector") + `"`}},
			{"/lang/c", "nav", []string{`<h1>C</h1>`, `class="ext-table"`}},
			{"/license/PostgreSQL", "nav", []string{`class="ecard packaged"`}},
			{"/repo/pgdg", "nav", []string{`id="repo-matrix" data-repo="PGDG"`}},
			{"/pg/18", "nav", []string{`class="fmx slice-mx"`, `<span class="cellv org-pigsty">1.2`, `href="` + c.u("/os/d12.x86_64") + `"`}},
			{"/os/el9.x86_64", "nav", []string{`class="os-nav"`, `class="cellv st-miss">MISS`, `href="` + c.pkgHref("pgvector") + `"`}},
			{"/pg/14", "nav", []string{`class="ext-table"`, c.extHref("vector")}},
			{"/matrix", "matrix", []string{`id="gmx-root"`, c.t("gmx.title")}},
			{"/about", "about", []string{c.t("about.title"), "pgext pkg pgvector --pg 18", "pig repo set", "pgext env repo\npgext env tool", "install pig cli\npig repo set"}},
			{"/repo/n/a", "notfound", []string{`name="robots" content="noindex"`, "ERROR:  extension"}},
			{"/list/bogus", "notfound", []string{c.t("notfound.hint")}},
			{"/ext/vector", "ext", []string{`data-visit="vector"`}},
			{"/pkg/pgvector", "pkg", []string{`data-visit="vector"`}},
		} {
			t.Run(lang+tc.path, func(t *testing.T) {
				w := get(t, mux, c.u(tc.path))
				body := w.Body.String()
				status := 200
				if tc.kind == "notfound" {
					status = 404
					if w.Header().Get("ETag") != "" || strings.Contains(body, `rel="canonical"`) {
						t.Fatal("conditional or canonical 404")
					}
				}
				if w.Code != status {
					t.Fatalf("status %d, want %d", w.Code, status)
				}
				mustContain(t, tc.path, body, `id="nav-q"`, `class="footer-brand"`, `data-ssr="`+tc.kind+`"`, `href="`+c.u("/list")+`"`)
				mustContain(t, tc.path, body, tc.want...)
			})
		}
		home := c.homeHTML("a \"<b>")
		checkHomeMetrics(t, home, "4", "3", "2", "2", "2", "5")
		mustContain(t, "hero", home, c.t("hero.s4"), c.t("hero.s6.tip"), "<b>3</b>", `value="a &quot;&lt;b&gt;"`)
		about := c.aboutHTML()
		if strings.Count(about, "<b>3</b>") != 2 || strings.Contains(about, "<b>600</b>") || strings.Contains(about, `\n`) {
			t.Errorf("%s about totals or command newlines", lang)
		}
		mustContain(t, "language link", get(t, mux, c.u("/?q=A%26B&lang=C")).Body.String(), `href="`+langPath("/?q=A%26B&amp;lang=C", c.bi("zh", "en"))+`"`)
	}
	delete(a.matrixCache, "")
	for _, path := range []string{"/pg/18", "/os/el9.x86_64"} {
		w := get(t, mux, path)
		if w.Code != http.StatusOK {
			t.Fatal(w.Code)
		}
		mustContain(t, path, w.Body.String(), `id="slice-matrix"><div class="hydrate-err"`)
	}
}

func checkHomeMetrics(t *testing.T, html string, want ...string) {
	t.Helper()
	var got []string
	for _, m := range regexp.MustCompile(`<span class="num">([^<]+)</span>`).FindAllStringSubmatch(html, -1) {
		got = append(got, m[1])
	}
	if !slices.Equal(got, want) {
		t.Fatalf("home metrics %v, want %v", got, want)
	}
}

func TestHomeMetricsFollowSnapshot(t *testing.T) {
	for _, lang := range []string{"en", "zh"} {
		snap := fixtureSnapshot()
		c := rc{lang, snap}
		checkHomeMetrics(t, c.homeHTML(""), "4", "3", "0", "2", "2", "0")
		snap.Exts = append(snap.Exts, &Ext{Name: "new", Packaged: true})
		snap.CountPackaged++
		snap.CountPackages, snap.CountBuildSlots = 3, 1234
		snap.PGs = append(snap.PGs, 16)
		snap.OSs = append(snap.OSs, "u24.aarch64")
		checkHomeMetrics(t, c.homeHTML(""), "5", "4", "3", "3", "3", "1,234")
	}
}

func TestPageDimensionExamplesAndOrder(t *testing.T) {
	snap := fixtureSnapshot()
	snap.Exts = []*Ext{
		{Name: "first", Tags: []string{"SQL", "sql", "SQL"}, PG: []pgMajor{"9", "18", "18"}, PGRXVer: "0.9", LastCommit: "2024-02-01"},
		{Name: "second", Tags: []string{"sql"}, PG: []pgMajor{"9"}, PGRXVer: "0.10"},
	}
	c := rc{"en", snap}
	tags := c.dimValues("tag")
	if len(tags) != 2 || tags[0].Value != "sql" || tags[0].Count != 2 || !slices.Equal(tags[0].Samples, []string{"first", "second"}) {
		t.Fatalf("page tags %v", tags)
	}
	pg := c.dimValues("pg")
	if pg[0].Value != "18" || pg[0].Count != 1 || c.dimValues("pgrx")[0].Value != "0.10" || c.dimValues("activity")[0].Value != "2024" {
		t.Fatal("page dimension order")
	}
}

// Run both renderers against the actual positional bootstrap for the same records.
func TestBrowserAndServerCardsMatch(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("card parity requires Node")
	}
	snap := fixtureSnapshot()
	snap.Cats = []Category{{Name: "RAG"}}
	stars := 1150
	snap.Exts = append(snap.Exts, &Ext{Stars: &stars, Name: "a'b&c", Category: "RAG", Repo: "MIXED", License: "MIT", LicenseURL: "https://example.org/a?b=1&c=2", URL: "https://example.org", Lifecycle: "preview", Version: "<1>", ZhDesc: "引号 \"引号\""})
	boot, _, err := snap.marshalBootstrap()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "--input-type=module", "-e", `
  import fs from 'node:fs';
  import {catalog,decodeBoot} from './web/js/state.js';
  import {setLangValue} from './web/js/i18n.js';
  import {tileHTML,rowHTML} from './web/js/components.js';
  decodeBoot(JSON.parse(fs.readFileSync(0,'utf8')));
  console.log(JSON.stringify(['en','zh'].flatMap(lang=>{
    setLangValue(lang);
    return catalog.ext.flatMap(e=>[tileHTML(e),rowHTML(e)]);
  })));`)
	cmd.Stdin = bytes.NewReader(boot)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var js []string
	if err = json.Unmarshal(out, &js); err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, lang := range []string{"en", "zh"} {
		c := rc{lang, snap}
		for _, e := range snap.Exts {
			want = append(want, c.tileHTML(e), c.rowHTML(e))
		}
	}
	if len(js) != len(want) {
		t.Fatalf("got %d fragments, want %d", len(js), len(want))
	}
	for i, html := range js {
		if html != want[i] {
			t.Errorf("fragment %d\nGo: %s\nJS: %s", i, want[i], html)
		}
	}
}
