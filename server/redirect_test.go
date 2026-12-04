/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// testMux builds the full route table over the fixture snapshot without a
// database: redirects, the SPA shell, robots.txt and sitemap.xml only read the
// in-memory snapshot.
func testMux() *http.ServeMux { return newMux(testAPI()) }

// testAPI serves the fixture snapshot without a database; detail pages read
// whatever a test primes into its response cache.
func testAPI() *api {
	store := NewStore(nil)
	store.snap.Store(fixtureSnapshot())
	return newAPI(store, nil, time.Minute, "", nil)
}

func get(t *testing.T, mux *http.ServeMux, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestLegacyRedirects(t *testing.T) {
	mux := testMux()
	cases := []struct {
		path     string
		code     int
		location string
	}{
		// Chinese pages live under /zh: legacy routes keep the prefix
		{"/zh/e/postgis", http.StatusMovedPermanently, "/zh/ext/postgis"},
		{"/zh/e/postgis/?pg=18", http.StatusMovedPermanently, "/zh/ext/postgis?pg=18"},
		{"/zh/list/cate", http.StatusFound, "/zh/list/category"},
		{"/zh/os/matrix/", http.StatusFound, "/zh/matrix"},
		{"/zh/e", http.StatusFound, "/zh/"},
		{"/zh/tags/vector", http.StatusFound, "/zh/?tag=vector"},
		{"/zh/categories/time", http.StatusFound, "/zh/cate/time"},
		{"/zh/browse", http.StatusMovedPermanently, "/zh/list"},

		// the SPA-era ?lang= switch moves permanently to the language path
		{"/ext/postgis?lang=zh", http.StatusMovedPermanently, "/zh/ext/postgis"},
		{"/zh/ext/postgis?lang=zh", http.StatusMovedPermanently, "/zh/ext/postgis"},
		{"/zh/ext/postgis?lang=en", http.StatusMovedPermanently, "/ext/postgis"},
		{"/?lang=zh&cate=GIS", http.StatusMovedPermanently, "/zh/?cate=GIS"},
		{"/zh/?lang=en", http.StatusMovedPermanently, "/"},
		{"/lang/PL%2FpgSQL?lang=zh", http.StatusMovedPermanently, "/zh/lang/PL%2FpgSQL"},

		// a defensive /en prefix drops away
		{"/en", http.StatusFound, "/"},
		{"/en/", http.StatusFound, "/"},
		{"/en/e/postgis", http.StatusFound, "/e/postgis"},

		// short deep-link forms stay permanent, now also with trailing slash
		{"/e/postgis", http.StatusMovedPermanently, "/ext/postgis"},
		{"/e/postgis/", http.StatusMovedPermanently, "/ext/postgis"},
		{"/e/postgis?pg=18", http.StatusMovedPermanently, "/ext/postgis?pg=18"},
		{"/p/timescaledb/", http.StatusMovedPermanently, "/pkg/timescaledb"},
		{"/c/TIME/", http.StatusMovedPermanently, "/cate/TIME"},

		// SPA-era aliases the browser used to migrate in place
		{"/cat/GIS", http.StatusMovedPermanently, "/cate/GIS"},
		{"/cat/GIS/", http.StatusMovedPermanently, "/cate/GIS"},
		{"/dim/license", http.StatusMovedPermanently, "/list/license"},
		{"/browse", http.StatusMovedPermanently, "/list"},
		{"/browse/?q=x", http.StatusMovedPermanently, "/list?q=x"},

		// Hugo-era section pages
		{"/e", http.StatusFound, "/"},
		{"/e/", http.StatusFound, "/"},
		{"/list/ext", http.StatusFound, "/"},
		{"/list/ext/", http.StatusFound, "/"},
		{"/list/pkg", http.StatusFound, "/list/package"},
		{"/list/pkg/", http.StatusFound, "/list/package"},
		{"/list/cate", http.StatusFound, "/list/category"},
		{"/list/cate?x=1", http.StatusFound, "/list/category?x=1"},
		{"/os", http.StatusFound, "/list/os"},
		{"/os/", http.StatusFound, "/list/os"},
		{"/os/matrix", http.StatusFound, "/matrix"},
		{"/os/matrix/", http.StatusFound, "/matrix"},
		{"/categories", http.StatusFound, "/list/category"},
		{"/categories/", http.StatusFound, "/list/category"},
		{"/categories/time", http.StatusFound, "/cate/time"},
		{"/categories/time/", http.StatusFound, "/cate/time"},
		{"/tags", http.StatusFound, "/list/tag"},
		{"/tags/", http.StatusFound, "/list/tag"},
		{"/tags/vector", http.StatusFound, "/?tag=vector"},
		{"/tags/vector/", http.StatusFound, "/?tag=vector"},
		{"/tags/vector?lang=zh", http.StatusFound, "/?tag=vector&lang=zh"},
		{"/repo", http.StatusFound, "/list/repo"},
		{"/repo/", http.StatusFound, "/list/repo"},
		{"/repo/pgsql", http.StatusFound, "/repo/PIGSTY"},
		{"/repo/pgsql/", http.StatusFound, "/repo/PIGSTY"},

		// retired pig CLI handbook moved to the dedicated bilingual site
		{"/pig", http.StatusFound, pigSiteURL},
		{"/pig/", http.StatusFound, pigSiteURL},
		{"/pig/install", http.StatusFound, pigSiteURL + "/install"},
		{"/pig/cmd/", http.StatusFound, pigSiteURL + "/cmd/"},
		{"/pig/cmd/repo/", http.StatusFound, pigSiteURL + "/repo/"},
		{"/pig/cmd/ext/?from=old", http.StatusFound, pigSiteURL + "/ext/?from=old"},
		{"/zh/pig", http.StatusFound, pigSiteURL + "/zh"},
		{"/zh/pig/", http.StatusFound, pigSiteURL + "/zh"},
		{"/zh/pig/install/", http.StatusFound, pigSiteURL + "/zh/install/"},
		{"/zh/pig/cmd/", http.StatusFound, pigSiteURL + "/zh/cmd/"},
		{"/zh/pig/cmd/repo/", http.StatusFound, pigSiteURL + "/zh/repo/"},
		{"/release/pig", http.StatusFound, pigSiteURL + "/release/"},
		{"/release/pig/", http.StatusFound, pigSiteURL + "/release/"},
		{"/zh/release/pig", http.StatusFound, pigSiteURL + "/zh/release/"},
		{"/zh/release/pig/", http.StatusFound, pigSiteURL + "/zh/release/"},
	}
	for _, tc := range cases {
		rec := get(t, mux, tc.path)
		if rec.Code != tc.code {
			t.Errorf("GET %s: status = %d, want %d", tc.path, rec.Code, tc.code)
			continue
		}
		if loc := rec.Header().Get("Location"); loc != tc.location {
			t.Errorf("GET %s: Location = %q, want %q", tc.path, loc, tc.location)
		}
	}
}

// Legacy chains (e.g. /tags/vector?lang=zh → /?tag=vector&lang=zh → /zh/?tag=vector) must reach
// a 200 in a handful of hops and never loop.
func TestLegacyRedirectChainsTerminate(t *testing.T) {
	mux := testMux()
	for _, start := range []string{
		"/zh/e/postgis/", "/zh/list/cate/", "/zh/e/", "/zh/os/matrix",
		"/en/tags/vector/", "/zh/categories/time/", "/tags/vector?lang=zh",
		"/e/postgis?lang=zh",
	} {
		path, seen := start, map[string]bool{}
		for hop := 0; ; hop++ {
			if hop > 5 {
				t.Fatalf("%s: more than 5 redirect hops, stuck at %s", start, path)
			}
			if seen[path] {
				t.Fatalf("%s: redirect loop via %s", start, path)
			}
			seen[path] = true
			rec := get(t, mux, path)
			if rec.Code == http.StatusOK {
				break
			}
			if rec.Code < 300 || rec.Code > 399 {
				t.Fatalf("%s: unexpected status %d at %s", start, rec.Code, path)
			}
			loc := rec.Header().Get("Location")
			if loc == "" || !strings.HasPrefix(loc, "/") || strings.HasPrefix(loc, "//") {
				t.Fatalf("%s: non-local redirect %q at %s", start, loc, path)
			}
			path = loc
		}
	}
}

// Live pages in both languages must not be shadowed by the compatibility table.
func TestLegacyRedirectsDoNotShadowLiveRoutes(t *testing.T) {
	mux := testMux()
	for _, path := range []string{
		"/", "/ext/postgis", "/pkg/timescaledb", "/cate/TIME", "/matrix",
		"/list", "/list/lang", "/list/license", "/list/category", "/about",
		"/repo/pgdg", "/repo/PGDG", "/repo/PIGSTY", "/os/el9.x86_64", "/pg/18",
		"/zh", "/zh/", "/zh/ext/postgis", "/zh/pkg/timescaledb", "/zh/cate/TIME", "/zh/matrix",
		"/zh/list", "/zh/list/lang", "/zh/about", "/zh/repo/PGDG", "/zh/os/el9.x86_64", "/zh/pg/18",
	} {
		rec := get(t, mux, path)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s: status = %d, want 200", path, rec.Code)
			continue
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("GET %s: Content-Type = %q, want text/html shell", path, ct)
		}
	}
}
