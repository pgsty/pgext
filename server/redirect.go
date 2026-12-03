/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"net/http"
	"net/url"
	"strings"
)

// pigSiteURL is where the retired /pig/* CLI handbook lives now.
const pigSiteURL = "https://pig.pgsty.com"

// legacyRedirects maps retired Hugo-era pages onto their dynamic equivalents.
// Each entry is registered with and without a trailing slash and answers with
// a 302 that carries the query string over. Prefix families (/zh, /en, /pig
// and the taxonomy term pages) are wired in registerLegacyRedirects.
var legacyRedirects = map[string]string{
	"/e":          "/",              // full extension table → catalog home
	"/list/ext":   "/",              // ditto (lang/license are native dims already)
	"/list/pkg":   "/list/package",  // package family index
	"/list/cate":  "/list/category", // category index
	"/os":         "/list/os",       // Linux target index; /os/{target} is a live SPA route
	"/os/matrix":  "/matrix",        // global build matrix
	"/categories": "/list/category", // Hugo taxonomy index
	"/tags":       "/list/tag",      // Hugo taxonomy index
	"/repo":       "/list/repo",     // repo doc index; /repo/{value} is a live SPA route
	"/repo/pgsql": "/repo/PIGSTY",   // old Pigsty PGSQL repo doc → its repo page
}

func registerLegacyRedirects(mux *http.ServeMux) {
	// Every retired page exists in both UI languages: English at the root and
	// Chinese under /zh, which keeps its prefix through the redirect.
	for _, lp := range []string{"", "/zh"} {
		registerLanguageRedirects(mux, lp)
	}
	// A defensive /en prefix drops away: English lives at the root.
	mux.HandleFunc("GET /en", redirectStripPrefix("/en"))
	mux.HandleFunc("GET /en/", redirectStripPrefix("/en"))
	// The retired pig CLI handbook now has its own bilingual site. Preserve the
	// old page suffix so bookmarks land on the corresponding new document.
	mux.HandleFunc("GET /pig", redirectTo(pigSiteURL))
	mux.HandleFunc("GET /pig/", redirectPigDocs(false))
	mux.HandleFunc("GET /zh/pig", redirectTo(pigSiteURL+"/zh"))
	mux.HandleFunc("GET /zh/pig/", redirectPigDocs(true))
	mux.HandleFunc("GET /release/pig", redirectTo(pigSiteURL+"/release/"))
	mux.HandleFunc("GET /release/pig/", redirectTo(pigSiteURL+"/release/"))
	mux.HandleFunc("GET /zh/release/pig", redirectTo(pigSiteURL+"/zh/release/"))
	mux.HandleFunc("GET /zh/release/pig/", redirectTo(pigSiteURL+"/zh/release/"))
}

// registerLanguageRedirects wires the legacy routes under one language prefix
// ("" or "/zh"); local targets carry the same prefix.
func registerLanguageRedirects(mux *http.ServeMux, lp string) {
	local := func(target string) string { return langPrefixed(lp, target) }
	// Canonical deep links are /ext/{name}, /pkg/{name} and /cate/{code}; the
	// short legacy forms redirect permanently so old shared URLs keep working.
	// /cat/ and /dim/ were SPA-era aliases the browser migrated in place.
	for _, route := range []struct{ from, to string }{
		{"/e", "/ext/"}, {"/p", "/pkg/"}, {"/c", "/cate/"}, {"/cat", "/cate/"}, {"/dim", "/list/"},
	} {
		mux.HandleFunc("GET "+lp+route.from+"/{name}", redirectPrefix(local(route.to), http.StatusMovedPermanently))
		mux.HandleFunc("GET "+lp+route.from+"/{name}/{$}", redirectPrefix(local(route.to), http.StatusMovedPermanently))
	}
	for from, to := range legacyRedirects {
		mux.HandleFunc("GET "+lp+from, redirectTo(local(to)))
		mux.HandleFunc("GET "+lp+from+"/{$}", redirectTo(local(to)))
	}
	for _, from := range []string{"GET " + lp + "/browse", "GET " + lp + "/browse/{$}"} {
		mux.HandleFunc(from, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, withQuery(local("/list"), r), http.StatusMovedPermanently)
		})
	}
	// Hugo taxonomy term pages: categories have dedicated landing pages while
	// tag terms map onto the catalog tag filter.
	mux.HandleFunc("GET "+lp+"/categories/{name}", redirectPrefix(local("/cate/"), http.StatusFound))
	mux.HandleFunc("GET "+lp+"/categories/{name}/{$}", redirectPrefix(local("/cate/"), http.StatusFound))
	mux.HandleFunc("GET "+lp+"/tags/{name}", redirectTagTerm(lp))
	mux.HandleFunc("GET "+lp+"/tags/{name}/{$}", redirectTagTerm(lp))
}

// langPrefixed places a local path under a language prefix: the home page
// and home queries become "/zh/" and "/zh/?…".
func langPrefixed(lp, target string) string {
	if lp == "" {
		return target
	}
	if target == "/" || strings.HasPrefix(target, "/?") {
		return lp + "/" + target[1:]
	}
	return lp + target
}

// withQuery carries the request's query string over to a redirect target,
// appending with '&' when the target already has one of its own.
func withQuery(target string, r *http.Request) string {
	if q := r.URL.RawQuery; q != "" {
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}
		return target + sep + q
	}
	return target
}

// redirectPrefix maps a one-segment legacy route onto its canonical prefix.
func redirectPrefix(prefix string, code int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, withQuery(prefix+url.PathEscape(r.PathValue("name")), r), code)
	}
}

// redirectTo answers a retired page with a temporary redirect onto its fixed
// replacement.
func redirectTo(target string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, withQuery(target, r), http.StatusFound)
	}
}

// redirectPigDocs maps the retired pgext Hugo handbook onto pig.pgsty.com.
// Old command pages used /pig/cmd/<name>; the dedicated site exposes each
// command at the root. Other handbook pages retain their original slug.
func redirectPigDocs(zh bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/pig/")
		if zh {
			path = strings.TrimPrefix(r.URL.Path, "/zh/pig/")
		}
		commandIndex := path == "cmd" || path == "cmd/"
		if !commandIndex {
			path = strings.TrimPrefix(path, "cmd/")
		}
		target := pigSiteURL
		if zh {
			target += "/zh"
		}
		if commandIndex {
			target += "/cmd"
			if strings.HasSuffix(path, "/") {
				target += "/"
			}
		} else if path != "" {
			target += "/" + path
		}
		http.Redirect(w, r, withQuery(target, r), http.StatusFound)
	}
}

// redirectStripPrefix drops a legacy language prefix and redirects to the same
// path on the default site. The target is always a local absolute path (never
// protocol-relative), and stripping one prefix per hop cannot loop.
func redirectStripPrefix(prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target := strings.TrimPrefix(r.URL.EscapedPath(), prefix)
		for strings.HasPrefix(target, "//") {
			target = target[1:]
		}
		if !strings.HasPrefix(target, "/") {
			target = "/" + target
		}
		http.Redirect(w, r, withQuery(target, r), http.StatusFound)
	}
}

// redirectTagTerm maps a Hugo /tags/{term} taxonomy page onto the catalog tag
// filter of the same language, merging any extra query parameters behind it.
func redirectTagTerm(lp string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, withQuery(langPrefixed(lp, "/?tag="+url.QueryEscape(r.PathValue("name"))), r), http.StatusFound)
	}
}
