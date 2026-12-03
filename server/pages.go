/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"net/http"
	"strconv"
	"strings"
)

func (c rc) homeHTML(query string) string {
	var stats, links strings.Builder
	for i, n := range []int{len(c.snap.Exts), c.snap.CountPackaged, c.snap.CountPackages, len(c.snap.OSs), len(c.snap.PGs), c.snap.CountBuildSlots} {
		key := "hero.s" + strconv.Itoa(i+1)
		stats.WriteString(`<li data-tip="` + esc(c.t(key+".tip")) + `"><span class="num">` + fmtInt(n) + `</span><span class="lbl">` + c.t(key) + "</span></li>")
	}
	for _, e := range c.snap.Exts[:min(24, len(c.snap.Exts))] {
		links.WriteString(`<li><a href="` + esc(c.extHref(e.Name)) + `">` + esc(e.Name) + "</a></li>")
	}
	return `<section class="hero wrap"><p class="eyebrow">` + c.t("hero.eyebrow") + `</p><h1 class="oneline">` + c.t("hero.title") + `</h1><p class="hero-sub oneline">` +
		c.t("hero.sub", "all", fmtInt(len(c.snap.Exts)), "avail", fmtInt(c.snap.CountPackaged), "os", fmtInt(len(c.snap.OSs))) + `</p><ul class="hero-stats">` + stats.String() + `</ul><div class="universe"><canvas id="ufield" height="80" aria-hidden="true" style="width:100%;display:block;cursor:crosshair"></canvas></div>` +
		`<div class="console"><div class="searchbox"><span class="prompt">pgext=#</span><input id="q" type="search" autocomplete="off" spellcheck="false" placeholder="` + esc(c.t("search.ph", "n", fmtInt(len(c.snap.Exts)))) + `" value="` + esc(query) + `" aria-label="search extensions"><kbd>/</kbd></div></div><div id="dynamic"></div><noscript><ul>` +
		links.String() + "</ul></noscript></section>"
}

func (a *api) renderPage(r *http.Request, snap *Snapshot, path string, v *pageView) {
	c := rc{v.Lang, snap}
	active := ""
	path = strings.TrimRight(path, "/")
	route, value, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	switch {
	case v.Status == http.StatusNotFound:
		v.SSR = "notfound"
		v.Body = c.notFoundHTML(firstNonEmpty(value, path))
	case route == "ext" || route == "pkg":
		a.renderDetail(r.Context(), snap, path, v)
	case route == "":
		v.SSR = "home"
		v.Body = c.homeHTML(r.URL.Query().Get("q"))
	case route == "list":
		active = "list"
		if value == "" {
			v.SSR = "list"
			v.Body = c.browseHTML()
		} else {
			def, _ := dimByName(strings.TrimPrefix(v.Path, "/list/"))
			v.SSR = "dim"
			v.Body = c.dimHTML(def)
		}
	case route == "about":
		active = "about"
		v.SSR = "about"
		v.Body = c.aboutHTML()
	case route == "matrix":
		active = "matrix"
		v.SSR = "matrix"
		v.Body = c.globalMatrixShellHTML()
	default:
		kind := route
		if kind == "cate" {
			kind = "category"
		}
		if kind == "pg" || kind == "os" {
			active = "matrix"
		}
		v.SSR = "nav"
		v.Body = a.navPageHTML(r.Context(), c, kind, value)
	}
	_, location := splitLangPath(r.URL.EscapedPath())
	if r.URL.RawQuery != "" {
		location += "?" + r.URL.RawQuery
	}
	v.Nav = c.navHTML(active, location)
	v.Footer = c.footerHTML(location)
}
