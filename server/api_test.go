/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func fixtureSnapshot() *Snapshot {
	stars := func(n int) *int { return &n }
	exts := []*Ext{
		{Name: "postgis", Pkg: "postgis", Category: "GIS", Packaged: true, Repo: "PGDG", TargetIdx: []int{0, 1, 2, 3},
			License: "GPL-2.0", Lang: "C", PG: []PGMajor{"18", "17", "16", "15", "14"}, Stars: stars(9),
			EnDesc: "spatial types and functions", Kind: "standard", Lifecycle: "active", HasLib: true, NeedDDL: true,
			LastCommit: "2026-05-11", LastActive: "2026-05-11"},
		{Name: "timescaledb", Pkg: "timescaledb", Category: "TIME", Packaged: true, Repo: "PIGSTY", TargetIdx: []int{0, 2},
			License: "Timescale", Lang: "C", PG: []PGMajor{"18", "17", "16", "15"}, Stars: stars(22656),
			EnDesc: "time-series database", ZhDesc: "时序数据库扩展插件", Kind: "preload", Lifecycle: "active", HasLib: true, NeedDDL: true, NeedLoad: true,
			RPMBuild: true, DEBBuild: true, HasEnDoc: true, LastCommit: "2026-05-18", LastActive: "2026-05-18"},
		{Name: "vector", Pkg: "pgvector", Category: "RAG", Packaged: true, Repo: "PGDG", Tags: []string{"embedding", "hnsw"}, TargetIdx: []int{0, 1, 2, 3},
			License: "PostgreSQL", Lang: "C", PG: []PGMajor{"18", "17", "16", "15", "14"}, Stars: stars(21351),
			EnDesc: "vector data type and ivfflat and hnsw", Kind: "standard", Lifecycle: "active", HasLib: true, NeedDDL: true, Trusted: true,
			PGRXVer: "0.12.0", RepoURL: "https://github.com/pgvector/pgvector", Requires: []string{"btree_gist"}, HasEnDoc: true, HasZhDoc: true,
			LastCommit: "2026-04-01", LastActive: "2026-04-01"},
		{Name: "aws_s3", Pkg: "aws_s3", Category: "ETL", Repo: "n/a",
			License: "Unknown", Lang: "SQL", Kernel: "aws-rds-pg", Vendor: "AWS",
			EnDesc: "S3 import export for RDS", Kind: "puresql", Lifecycle: "active"},
	}
	snap := &Snapshot{Exts: exts, ByName: map[string]*Ext{}, LoadedAt: time.Now(), PGs: []int{18, 17}, OSs: []string{"el9.x86_64", "d12.x86_64"}, Version: `"fixture"`}
	for _, e := range exts {
		snap.ByName[e.Name] = e
		if e.Packaged {
			snap.CountPackaged++
		}
	}
	return snap
}

func TestSiblingExtensionResponseCaches(t *testing.T) {
	snap := fixtureSnapshot()
	snap.ByName["postgis_raster"] = &Ext{Name: "postgis_raster", Pkg: "postgis"}
	store := NewStore(nil)
	store.snap.Store(snap)
	api := newAPI(store, nil, time.Minute, "", nil)
	handler := newMux(api)

	for _, endpoint := range []struct{ name, suffix, query string }{
		{"matrix", "", ""},
		{"files", "|18|el9.x86_64", "pg=018&os=el9.x86_64&"},
		{"changelog", "", ""},
	} {
		t.Run(endpoint.name, func(t *testing.T) {
			for _, name := range []string{"postgis", "postgis_raster"} {
				key := snap.queryVersion() + "|" + endpoint.name + "|ext|" + name + endpoint.suffix
				body, err := json.Marshal(map[string]string{"ext": name, "pkg": "postgis"})
				if err != nil {
					t.Fatal(err)
				}
				api.cache.Set(key, body)
			}

			for _, name := range []string{"postgis", "postgis_raster"} {
				path := "/api/v1/ext/" + name + "/" + endpoint.name + "?" + endpoint.query + "ignored=1"
				resp := httptest.NewRecorder()
				handler.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, path, nil))
				var record map[string]string
				if err := json.Unmarshal(resp.Body.Bytes(), &record); err != nil ||
					resp.Code != http.StatusOK || record["ext"] != name || record["pkg"] != "postgis" {
					t.Fatalf("%s returned %d %s", path, resp.Code, resp.Body.String())
				}
			}
		})
	}
}

func TestParseFilterOperators(t *testing.T) {
	tests := []struct {
		name string
		q    string
		want Filter
	}{
		{"free words", "q=vector+index", Filter{Words: []string{"vector", "index"}}},
		{"cat operator", "q=cat:gis", Filter{Cat: "GIS"}},
		{"mixed", "q=cat:RAG+hnsw", Filter{Cat: "RAG", Words: []string{"hnsw"}}},
		{"pg operator", "q=pg:18", Filter{PG: []PGMajor{"18"}}},
		{"multi pg operator", "q=pg:17,18", Filter{PG: []PGMajor{"18", "17"}}},
		{"is packaged", "q=is:packaged", Filter{Scope: "packaged"}},
		{"is unpacked", "q=is:unpacked", Filter{Scope: "unpacked"}},
		{"vendor", "q=vendor:aws", Filter{Vendor: "aws"}},
		{"kind lifecycle target", "kind=preload&lifecycle=active&os=el9.x86_64", Filter{Kind: "preload", Lifecycle: "active", OS: "el9.x86_64"}},
		{"universe params", "tag=hnsw&pkg=pgvector&capability=trusted&build=pgrx&docs=bilingual&relation=requires&pgrx=0.12.0&active=2026",
			Filter{Tag: "hnsw", Pkg: "pgvector", Capability: "trusted", Build: "pgrx", Docs: "bilingual", Relation: "requires", PGRX: "0.12.0", Active: "2026"}},
		{"universe operators", "q=tag:hnsw+package:pgvector+build:pgrx+doc:bilingual+rel:requires+year:2026",
			Filter{Tag: "hnsw", Pkg: "pgvector", Build: "pgrx", Docs: "bilingual", Relation: "requires", Active: "2026"}},
		{"legacy cloud scope", "scope=cloud", Filter{Scope: "vendor"}},
		{"explicit params", "cat=time&repo=pigsty&pg=17", Filter{Cat: "TIME", Repo: "PIGSTY", PG: []PGMajor{"17"}}},
		{"multi pg params", "pg=14,18,14", Filter{PG: []PGMajor{"18", "14"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, err := url.ParseQuery(tt.q)
			if err != nil {
				t.Fatal(err)
			}
			got := ParseFilter(v)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseFilter(%q) = %+v, want %+v", tt.q, got, tt.want)
			}
		})
	}
}

func TestFilterApply(t *testing.T) {
	snap := fixtureSnapshot()
	tests := []struct {
		name  string
		query string
		sort  string
		want  []string
	}{
		{"all sorted by stars", "", "", []string{"timescaledb", "vector", "postgis", "aws_s3"}},
		{"by name", "", "name", []string{"aws_s3", "postgis", "timescaledb", "vector"}},
		{"by updated", "", "updated", []string{"timescaledb", "postgis", "vector", "aws_s3"}},
		{"category", "cat=GIS", "", []string{"postgis"}},
		{"pg 14 support", "pg=14", "", []string{"vector", "postgis"}},
		{"all selected pg majors", "pg=18,17", "", []string{"timescaledb", "vector", "postgis"}},
		{"all selected including pg14", "pg=18,14", "", []string{"vector", "postgis"}},
		{"packaged only", "scope=packaged", "", []string{"timescaledb", "vector", "postgis"}},
		{"unpacked only", "scope=unpacked", "", []string{"aws_s3"}},
		{"vendor catalog", "scope=cloud", "", []string{"aws_s3"}},
		{"exact name outranks stars", "q=postgis", "", []string{"postgis"}},
		{"desc match", "q=hnsw", "", []string{"vector"}},
		{"tag match", "q=embedding", "", []string{"vector"}},
		{"exact binary target", "pg=18&os=d12.x86_64", "", []string{"vector", "postgis"}},
		{"all selected exact binary targets", "pg=18,17&os=d12.x86_64", "", []string{"vector", "postgis"}},
		{"missing selected binary target", "pg=18,14&os=d12.x86_64", "", []string{}},
		{"zh desc match", "q=时序", "", []string{"timescaledb"}},
		{"operator in q", "q=cat:RAG", "", []string{"vector"}},
		{"exact tag", "tag=hnsw", "", []string{"vector"}},
		{"package family", "pkg=pgvector", "", []string{"vector"}},
		{"runtime capability", "capability=preload", "", []string{"timescaledb"}},
		{"pgrx build", "build=pgrx", "", []string{"vector"}},
		{"bilingual docs", "docs=bilingual", "", []string{"vector"}},
		{"dependency signal", "relation=requires", "", []string{"vector"}},
		{"pgrx version", "pgrx=0.12.0", "", []string{"vector"}},
		{"activity unknown", "active=unknown", "", []string{"aws_s3"}},
		{"no match", "q=nosuchthing", "", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, _ := url.ParseQuery(tt.query)
			got := ParseFilter(v).Apply(snap, tt.sort)
			names := make([]string, len(got))
			for i, e := range got {
				names[i] = e.Name
			}
			if !reflect.DeepEqual(names, tt.want) {
				t.Fatalf("Apply(%q) = %v, want %v", tt.query, names, tt.want)
			}
		})
	}
}

func TestPGTargetAlsoRequiresUniverseCoverage(t *testing.T) {
	snap := &Snapshot{PGs: []int{18, 17}, OSs: []string{"el9.x86_64"}}
	ext := &Ext{Name: "legacy_member", PG: []PGMajor{"18"}, TargetIdx: []int{0, 1}}
	filter := Filter{PG: []PGMajor{"18", "17"}, OS: "el9.x86_64"}
	if _, ok := filter.match(ext, snap); ok {
		t.Fatal("package-family targets must not bypass the extension's pg_ver coverage")
	}
}

func TestLinkFamiliesPopulatesFamilyMembers(t *testing.T) {
	a := &Ext{Name: "postgis_topology", Pkg: "postgis", Schemas: []string{"topology"}, Requires: []string{"postgis"}}
	b := &Ext{Name: "postgis", Pkg: "postgis", Schemas: []string{"public"}}
	snap := &Snapshot{Exts: []*Ext{a, b}, ByName: map[string]*Ext{"postgis": b, "postgis_topology": a}}
	linkFamilies(snap, map[string][]*Ext{"postgis": {a, b}})
	if b.FamilySize != 2 || len(b.Family) != 2 {
		t.Fatalf("expected 2 family members, got size=%d family=%+v", b.FamilySize, b.Family)
	}
	if b.Family[0].Name != "postgis" || b.Family[1].Name != "postgis_topology" || !reflect.DeepEqual(b.Family[1].Requires, []string{"postgis"}) {
		t.Fatalf("unexpected family payload: %+v", b.Family)
	}
}

func TestSeparateProjectsSharingPackageHandle(t *testing.T) {
	// Put the unrelated, more popular source project first in browse order.
	a := &Ext{ID: 1, Name: "pgvector", Pkg: "pgvector", LeadExt: "pgvector", RepoURL: "https://example.org/other"}
	b := &Ext{ID: 2, Name: "vector", Pkg: "pgvector", LeadExt: "vector", Packaged: true, RepoURL: "https://example.org/vector"}
	c := &Ext{ID: 3, Name: "companion", Pkg: "pgvector", LeadExt: "vector", Packaged: true, RepoURL: "https://example.org/bundled"}
	snap := &Snapshot{Exts: []*Ext{a, c, b}, ByName: map[string]*Ext{a.Name: a, b.Name: b, c.Name: c}}
	linkFamilies(snap, map[string][]*Ext{"pgvector": snap.Exts})
	if snap.CountProjects != 2 || a.FamilySize != 1 || b.FamilySize != 2 || len(b.Siblings) != 1 || b.Siblings[0] != c.Name {
		t.Fatalf("cross-project family: %+v, %+v", a.Family, b.Family)
	}
	members := packageMembers(snap, "pgvector")
	if len(members) != 2 || projectLead(snap, members) != b || a.otherProject != a.Name || len(historyPackages(snap, a, memberScope)) > 0 {
		t.Fatal("unrelated extension inherited package membership or history")
	}
	site := rc{lang: "en", snap: snap}
	if site.projectHref(a) != site.extHref(a.Name) || site.projectHref(c) != site.pkgHref("pgvector") {
		t.Fatal("incorrect project link")
	}
	payload, _, err := snap.marshalBootstrap()
	var boot struct {
		Leads map[string]string `json:"package_leads"`
		Other map[string]string `json:"other_projects"`
	}
	if err != nil || json.Unmarshal(payload, &boot) != nil || boot.Other[a.Name] != a.Name || len(boot.Other) != 1 || boot.Leads[b.Pkg] != b.Name {
		t.Fatalf("bootstrap missed disambiguation: %+v %v", boot, err)
	}
	// Same upstream, multiple source leads still describe one distribution.
	d := &Ext{ID: 7, Name: "demo", Pkg: "shared", LeadExt: "demo", RepoURL: "https://example.org/shared"}
	e := &Ext{ID: 9, Name: "sample", Pkg: "shared", LeadExt: "sample", RepoURL: d.RepoURL}
	snap = &Snapshot{Exts: []*Ext{e, d}, ByName: map[string]*Ext{d.Name: d, e.Name: e}}
	linkFamilies(snap, map[string][]*Ext{"shared": snap.Exts})
	if snap.CountProjects != 1 || d.FamilySize != 2 || e.FamilySize != 2 || snap.packageLeads[d.Pkg] != d.Name {
		t.Fatal("split a shared distribution")
	}
}

func TestBootstrapIncludesNewUniverseFields(t *testing.T) {
	snap := fixtureSnapshot()
	snap.CountPackaged = 3
	snap.CountProjects = 4
	snap.CountPackages = 3
	snap.CountBuildSlots = 12
	store := NewStore(nil)
	store.snap.Store(snap)
	a := &api{store: store}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/bootstrap", nil)
	w := httptest.NewRecorder()
	a.handleBootstrap(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("bootstrap status = %d", w.Code)
	}
	var body struct {
		Rows   [][]any        `json:"rows"`
		Counts map[string]int `json:"counts"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Rows) != 4 || len(body.Rows[0]) != 34 {
		t.Fatalf("bootstrap shape = %d rows x %d cols", len(body.Rows), len(body.Rows[0]))
	}
	if body.Counts["total"] != 4 || body.Counts["projects"] != 4 || body.Counts["packaged"] != 3 ||
		body.Counts["packages"] != 3 || body.Counts["build_slots"] != 12 {
		t.Fatalf("unexpected counts: %#v", body.Counts)
	}
	meta := httptest.NewRecorder()
	a.handleMeta(meta, httptest.NewRequest(http.MethodGet, "/api/v1/meta", nil))
	var metaBody struct {
		Counts map[string]int `json:"counts"`
	}
	if err := json.Unmarshal(meta.Body.Bytes(), &metaBody); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(metaBody.Counts, body.Counts) {
		t.Fatalf("meta counts differ from bootstrap: %v vs %v", metaBody.Counts, body.Counts)
	}
}

func TestUniverseDimensions(t *testing.T) {
	snap := fixtureSnapshot()
	store := NewStore(nil)
	store.snap.Store(snap)
	a := &api{store: store}

	for _, key := range dimKeys {
		t.Run(key, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/dim/"+key, nil)
			req.SetPathValue("key", key)
			w := httptest.NewRecorder()
			a.handleDim(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("dimension %s status = %d: %s", key, w.Code, w.Body.String())
			}
			var body struct {
				Key    string `json:"key"`
				Values []struct {
					Value string `json:"value"`
					Count int    `json:"count"`
				} `json:"values"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Key != key || len(body.Values) == 0 {
				t.Fatalf("dimension %s returned %#v", key, body)
			}
		})
	}
}

func TestPreloadLibrariesIncludesDependencies(t *testing.T) {
	deps := map[string]*Ext{
		"dep_a": {Name: "dep_a", Kind: "preload", NeedLoad: true, Libs: []string{"dep_a, shared"}},
		"dep_b": {Name: "dep_b", NeedLoad: false, Libs: []string{"ignored"}},
		"auth":  {Name: "auth", Kind: "headless", NeedLoad: true, Libs: []string{"oauth_validator"}},
	}
	ext := &Ext{Name: "demo", Kind: "preload", NeedLoad: true, Requires: []string{"dep_a", "dep_b", "auth"}, Libs: []string{"shared", "demo_lib"}}
	got := preloadLibraries(ext, deps)
	want := []string{"dep_a", "shared", "demo_lib"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("preloadLibraries = %v, want %v", got, want)
	}
	for _, kind := range []string{"headless", "standard", ""} {
		if got := preloadLibraries(&Ext{Name: "explicit_load", Kind: kind, NeedLoad: true}, deps); got != nil {
			t.Fatalf("%s extension returned preload libraries %v", kind, got)
		}
	}
}

func TestReloadDisabledAndUnauthorized(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  int
	}{
		{"disabled", "", http.StatusNotFound},
		{"wrong token", "secret", http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &api{reloadToken: tt.token}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/reload", strings.NewReader(""))
			w := httptest.NewRecorder()
			a.handleReload(w, req)
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}

func TestPublicMiddlewareIsReadOnlyAndHardened(t *testing.T) {
	h := withSecurityHeaders(withCORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/ext", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d", w.Code)
	}
	if methods := w.Header().Get("Access-Control-Allow-Methods"); strings.Contains(methods, "POST") {
		t.Fatalf("public CORS unexpectedly allows POST: %s", methods)
	}
	if w.Header().Get("Content-Security-Policy") == "" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing security headers: %#v", w.Header())
	}
}

func TestWithGzipSkipsHeadAndIcons(t *testing.T) {
	h := withGzip(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".ico") {
			w.Header().Set("Content-Type", "image/x-icon")
		} else {
			w.Header().Set("Content-Type", "text/plain")
		}
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			w.Write([]byte("payload"))
		}
	}))
	for _, tc := range []struct {
		method, path string
		wantGzip     bool
	}{
		{http.MethodGet, "/api/v1/meta", true},
		{http.MethodHead, "/api/v1/meta", false},
		{http.MethodGet, "/assets/favicon.ico", false},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Accept-Encoding", "gzip")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		gotGzip := w.Header().Get("Content-Encoding") == "gzip"
		if gotGzip != tc.wantGzip {
			t.Fatalf("%s %s gzip=%v, want %v", tc.method, tc.path, gotGzip, tc.wantGzip)
		}
	}
}

func TestEtagMatchesRFC9110(t *testing.T) {
	if !etagMatches(`"abc"`, `"abc"`) {
		t.Fatal("exact match failed")
	}
	if !etagMatches(`W/"abc"`, `"abc"`) {
		t.Fatal("weak etag match failed")
	}
	if !etagMatches(`"other", W/"abc", "tail"`, `"abc"`) {
		t.Fatal("etag list match failed")
	}
	if !etagMatches(`*`, `"abc"`) {
		t.Fatal("wildcard match failed")
	}
	if etagMatches(`"xyz"`, `"abc"`) {
		t.Fatal("mismatched etag unexpectedly matched")
	}
}

func TestServeIndexFingerprintsAssetsAndESModules(t *testing.T) {
	mux := testMux()
	w := get(t, mux, "/")

	if w.Code != http.StatusOK {
		t.Fatalf("index status = %d", w.Code)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("index cache control = %q", got)
	}
	etag := w.Header().Get("ETag")
	if etag == "" {
		t.Fatal("index is missing ETag")
	}
	body := w.Body.String()
	styleVer := strings.Trim(embeddedAssets["style.css"].etag, `"`)
	for _, want := range []string{
		"/assets/style.css?v=" + styleVer,
		"/assets/js/main.js?v=" + jsBundleVer,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("index is missing fingerprinted asset %q", want)
		}
	}

	// Verify relative ESM imports inside js/main.js carry ?v=<jsBundleVer>.
	req := httptest.NewRequest(http.MethodGet, "/assets/js/main.js", nil)
	req.SetPathValue("path", "js/main.js")
	w = httptest.NewRecorder()
	handleAsset(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "./state.js?v="+jsBundleVer) {
		t.Fatalf("js/main.js missing rewritten ESM import version (status=%d)", w.Code)
	}

	// Weak If-None-Match must return 304.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("If-None-Match", "W/"+etag)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotModified {
		t.Fatalf("conditional index status = %d", w.Code)
	}
	if got := w.Header().Get("ETag"); got != etag {
		t.Fatalf("304 ETag = %q, want %q", got, etag)
	}
}

func TestSPAHistoryRoutesServeShell(t *testing.T) {
	mux := testMux()
	for _, path := range []string{"/ext/vector", "/pkg/pgvector", "/cate/RAG", "/matrix", "/list", "/list/license", "/about"} {
		t.Run(path, func(t *testing.T) {
			w := get(t, mux, path)
			if w.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d", path, w.Code)
			}
			if got := w.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
				t.Fatalf("GET %s content type = %q", path, got)
			}
			if got := w.Header().Get("Cache-Control"); got != "no-cache" {
				t.Fatalf("GET %s cache control = %q", path, got)
			}
			if !strings.Contains(w.Body.String(), `id="app"`) {
				t.Fatalf("GET %s did not return the SPA shell", path)
			}
		})
	}
}

func readAllEmbeddedJS(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	err := fs.WalkDir(webFS, "web/js", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".js") {
			return err
		}
		data, err := webFS.ReadFile(p)
		if err != nil {
			return err
		}
		b.Write(data)
		b.WriteByte('\n')
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestEmbeddedGlobalMatrixContract(t *testing.T) {
	js := readAllEmbeddedJS(t)
	for _, want := range []string{
		`/api/v1/matrix`, "setupGlobalMatrix",
		"gmx-sheet", "gmx-canvas", "matrix-row.v2", "gmx-readout", "matrixBlockHTML", "gmxTipHTML", "hydrateRepoMatrix",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("embedded matrix app is missing %q", want)
		}
	}

	style, err := webFS.ReadFile("web/style.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{".mx-card", ".mx-scroll", ".gmx-grid", ".gmx-labels", ".gmx-legend-item.gmx-pgdg", ".gmx-legend-item.gmx-missing", ".gmx-readout", ".os-nav", ".slice-mx", ".nav-menu", ".footer-bottom", ".cat-card"} {
		if !strings.Contains(string(style), want) {
			t.Errorf("embedded matrix styles are missing %q", want)
		}
	}
}

// The browser owns interactive islands and delegated controls on every page.
func TestEmbeddedCatalogContract(t *testing.T) {
	js := readAllEmbeddedJS(t)
	for _, want := range []string{
		"file-browser", "data-ftab", "data-itab", "data-copy", "export const extHref", "export const pkgHref",
		"export function loc", "dataset.ssr", "dataset.visit", "/visit", "pgext.lang",
		"relationbits", "migrateLegacyHash", "data-dim-search", "capabilityMatches", "data-hover-ext",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("embedded app is missing %q", want)
		}
	}
	for _, gone := range []string{`href="#/`, "function navigateTo", "renderMD", "hydrateExt", "packageTabsHTML",
		"homeHTML", "navPageHTML", "NAV_DIMS", "navValueHref", "browseHTML", "dimHTML", "aboutHTML",
		"navHTML", "footerHTML", "notFoundHTML", "function skel", "pageTocHTML", "PIGSTY_LOGO",
		"globalMatrixShellHTML", "osNavHTML", "sliceMatrixHTML", "hydrateSliceMatrix",
		"titleFor", "updateHead", "serverHeadHolds", "document.title =", "app.innerHTML", "nav.innerHTML"} {
		if strings.Contains(js, gone) {
			t.Errorf("embedded app still contains %q", gone)
		}
	}

	style, err := webFS.ReadFile("web/style.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{".page-toc", ".metadata-grid", ".install-steps", ".gh-card", ".hero-dates", ".empty-note", ".pgm-cell", ".usage-prose", ".md-table", ".dimension-group", ".dim-toolbar", ".active-filters"} {
		if !strings.Contains(string(style), want) {
			t.Errorf("embedded detail styles are missing %q", want)
		}
	}
}

func TestLegacyRoutesRedirectPermanently(t *testing.T) {
	tests := []struct {
		prefix, name, query, want string
	}{
		{"/ext/", "vector", "", "/ext/vector"},
		{"/pkg/", "pgvector", "lang=zh", "/pkg/pgvector?lang=zh"},
		{"/ext/", "uri-template", "", "/ext/uri-template"},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, "/e/"+tt.name, nil)
		if tt.query != "" {
			req = httptest.NewRequest(http.MethodGet, "/e/"+tt.name+"?"+tt.query, nil)
		}
		req.SetPathValue("name", tt.name)
		w := httptest.NewRecorder()
		redirectPrefix(tt.prefix, http.StatusMovedPermanently)(w, req)
		if w.Code != http.StatusMovedPermanently {
			t.Fatalf("redirect status = %d", w.Code)
		}
		if got := w.Header().Get("Location"); got != tt.want {
			t.Fatalf("redirect location = %q, want %q", got, tt.want)
		}
	}
}

func TestCounterStoreCountsInMemory(t *testing.T) {
	s := newCounterStore(nil)
	if v, _ := s.hit("postgis"); v != 1 {
		t.Fatalf("first hit = %d", v)
	}
	s.hit("postgis")
	if v, d := s.hit("timescaledb"); v != 1 || d != 0 {
		t.Fatalf("hit = %d, downloads = %d", v, d)
	}
	if v, _ := s.get("postgis"); v != 2 {
		t.Fatalf("visits = %d, want 2", v)
	}
	if v, _ := s.get("nosuch"); v != 0 {
		t.Fatalf("unknown ext visits = %d, want 0", v)
	}
	s.flush(context.Background())
	s.Wait() // safe no-op when flusher never started
	if v, _ := s.get("postgis"); v != 2 {
		t.Fatalf("visits after no-op flush = %d, want 2", v)
	}
}

func TestCounterStoreTotalsCombineBaseAndDelta(t *testing.T) {
	s := newCounterStore(nil)
	s.base = map[string]counterVal{"postgis": {Visit: 40, Download: 7}}
	if v, d := s.hit("postgis"); v != 41 || d != 7 {
		t.Fatalf("hit totals = %d/%d, want 41/7", v, d)
	}
	if v, d := s.get("postgis"); v != 41 || d != 7 {
		t.Fatalf("get totals = %d/%d, want 41/7", v, d)
	}
}

func TestCounterStoreImportsLegacyFileOnce(t *testing.T) {
	path := t.TempDir() + "/visits.json"
	if err := os.WriteFile(path, []byte(`{"visits":{"postgis":5},"downloads":{"postgis":2}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newCounterStore(nil)
	s.importLegacy(path)
	if v, d := s.get("postgis"); v != 5 || d != 2 {
		t.Fatalf("imported totals = %d/%d, want 5/2", v, d)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("legacy file should be renamed away, stat err = %v", err)
	}
	again := newCounterStore(nil)
	again.importLegacy(path)
	if v, _ := again.get("postgis"); v != 0 {
		t.Fatalf("second import must be a no-op, got %d visits", v)
	}
}

func TestVisitEndpointCountsAndValidates(t *testing.T) {
	store := NewStore(nil)
	store.snap.Store(fixtureSnapshot())
	a := &api{store: store, counter: newCounterStore(nil)}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ext/postgis/visit", nil)
	req.SetPathValue("name", "postgis")
	w := httptest.NewRecorder()
	a.handleVisit(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("visit status = %d", w.Code)
	}
	var body struct {
		Visits    int64 `json:"visits"`
		Downloads int64 `json:"downloads"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Visits != 1 || body.Downloads != 0 {
		t.Fatalf("visit body = %+v", body)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/ext/postgis/visit", nil)
	req.SetPathValue("name", "postgis")
	w = httptest.NewRecorder()
	a.handleVisit(w, req)
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Visits != 1 {
		t.Fatalf("GET must not increment: %+v", body)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/ext/nosuch/visit", nil)
	req.SetPathValue("name", "nosuch")
	w = httptest.NewRecorder()
	a.handleVisit(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("unknown extension visit status = %d", w.Code)
	}
}

func TestSortOS(t *testing.T) {
	oss := []string{
		"u24.x86_64", "el8.aarch64", "d12.x86_64", "el10.x86_64", "u22.aarch64",
		"el8.x86_64", "d13.aarch64", "el9.x86_64", "u26.x86_64", "d12.aarch64",
	}
	sortOS(oss)
	want := []string{
		"el8.x86_64", "el8.aarch64", "el9.x86_64", "el10.x86_64",
		"d12.x86_64", "d12.aarch64", "d13.aarch64",
		"u22.aarch64", "u24.x86_64", "u26.x86_64",
	}
	if !reflect.DeepEqual(oss, want) {
		t.Fatalf("sortOS = %v, want %v", oss, want)
	}
}

func TestPGMajors(t *testing.T) {
	got := pgMajors([]string{"14", "18", "junk", "16", "", "9.0", "9.6", "14"})
	want := []PGMajor{"18", "16", "14", "9.6", "9.0"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pgMajors = %v, want %v", got, want)
	}
}

func TestTTLCache(t *testing.T) {
	c := newTTLCache(50*time.Millisecond, 2)
	c.Set("a", []byte("1"))
	if v, ok := c.Get("a"); !ok || string(v) != "1" {
		t.Fatal("expected cache hit for a")
	}
	c.Set("b", []byte("2"))
	c.Set("c", []byte("3"))
	if len(c.items) > 2 {
		t.Fatalf("cache exceeded max size: %d", len(c.items))
	}
	time.Sleep(60 * time.Millisecond)
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected ttl expiry for a")
	}
}

func TestHistoricalPGCompatibility(t *testing.T) {
	a := testAPI()
	snap := a.store.Get()
	e := snap.ByName["vector"]
	e.PG = pgMajors([]string{"9.0", "9.1", "9.6", "16", "18"})
	if got := pgRange(e.PG); got != "9.0–9.1, 9.6, 16, 18" {
		t.Fatalf("PG range %q", got)
	}
	var decoded Ext
	body, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body, &decoded); err != nil || !reflect.DeepEqual(decoded.PG, e.PG) {
		t.Fatalf("PG JSON round trip: %v, %v", decoded.PG, err)
	}
	mux := newMux(a)
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/api/v1/ext?pg=9.0,9.6", `"total":1`},
		{"/api/v1/ext?pg=9.6&os=d12.x86_64", `"total":0`},
		{"/api/v1/ext/vector", `"pg_ver":[18,16,"9.6","9.1","9.0"]`},
		{"/api/v1/bootstrap", `[18,16,"9.6","9.1","9.0"]`},
		{"/pg/9.6", `href="/ext/vector"`},
		{"/zh/pg/9.0", `href="/zh/ext/vector"`},
		{"/sitemap.xml", `https://pgext.cloud/pg/9.6`},
	} {
		res := get(t, mux, tc.path)
		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), tc.want) {
			t.Errorf("%s: status %d, missing %q", tc.path, res.Code, tc.want)
		}
	}
}
