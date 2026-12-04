/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// Page examples include unstarred extensions and retain snapshot order.
func (c rc) dimValues(dim string) []*dimValue {
	vals, _ := collectDim(c.snap, dim, true)
	order := map[string]int{}
	switch dim {
	case "category":
		for i, cat := range c.snap.Cats {
			order[cat.Name] = i
		}
	case "os":
		for i, os := range c.snap.OSs {
			order[os] = i
		}
	}
	names := collate.New(language.English)
	if dim == "pgrx" {
		names = collate.New(language.English, collate.Numeric)
	}
	sort.Slice(vals, func(i, j int) bool {
		a, b := vals[i], vals[j]
		switch dim {
		case "category", "os":
			if order[a.Value] != order[b.Value] {
				return order[a.Value] < order[b.Value]
			}
		case "pg":
			x, _ := strconv.Atoi(a.Value)
			y, _ := strconv.Atoi(b.Value)
			return x > y
		case "activity":
			if a.Value == "unknown" {
				return false
			}
			if b.Value == "unknown" {
				return true
			}
			return a.Value > b.Value
		case "pgrx":
			return names.CompareString(a.Value, b.Value) > 0
		default:
			if a.Count != b.Count {
				return a.Count > b.Count
			}
		}
		return names.CompareString(a.Value, b.Value) < 0
	})
	return vals
}

func (c rc) dimValueName(dim, v string) string {
	if pair, ok := dict.Values[dim][v]; ok {
		return pick(c.lang, pair)
	}
	switch dim {
	case "pg":
		return "PG " + v
	case "os":
		return osLabel(v)
	}
	return v
}

func (c rc) dimValueHTML(dim, v string) string {
	if dim == "category" {
		return `<span class="dim-category"><code>` + esc(v) + "</code><b>" + esc(c.catName(v)) + "</b></span>"
	}
	name := c.dimValueName(dim, v)
	if name != v && dim != "pg" && dim != "os" && dim != "activity" {
		return `<span class="dim-value-name"><b>` + esc(name) + "</b><code>" + esc(v) + "</code></span>"
	}
	return `<span class="mono">` + esc(name) + "</span>"
}

func dimSeg(dim, v string) string {
	var hue string
	switch dim {
	case "category":
		return "var(--c-" + v + ")"
	case "license":
		hue = licenseHue(v)
	case "lang":
		hue = langHue(v)
	case "repo":
		hue = repoHue(v)
	}
	if hue != "" {
		return "var(--h-" + hue + ")"
	}
	return ""
}

func (c rc) navValueHref(def dimDef, v string) string {
	if prefix := navPrefix[def.Name]; prefix != "" {
		return c.u(prefix + encodeURIComponent(v))
	}
	return c.u("/?" + def.Key + "=" + encodeURIComponent(v))
}

func maxCount(vals []*dimValue) int {
	n := 1
	for _, v := range vals {
		n = max(n, v.Count)
	}
	return n
}

func (c rc) dimHTML(def dimDef) string {
	vals := c.dimValues(def.Name)
	peak := maxCount(vals)
	var rows strings.Builder
	for _, v := range vals {
		seg := ""
		if color := dimSeg(def.Name, v.Value); color != "" {
			seg = `style="--seg:` + esc(color) + `"`
		}
		rows.WriteString(`<tr ` + seg + ` data-dim-row data-dim-value="` + esc(strings.ToLower(v.Value+" "+c.dimValueName(def.Name, v.Value))) + `"><td class="v"><a href="` + esc(c.navValueHref(def, v.Value)) + `">` + c.dimValueHTML(def.Name, v.Value) + "</a></td>")
		width := max(2, int(math.Round(100*float64(v.Count)/float64(peak))))
		rows.WriteString(`<td class="bar"><i style="width:` + strconv.Itoa(width) + `%"></i></td><td class="n">` + fmtInt(v.Count) + `</td><td class="ex">`)
		for _, name := range v.Samples {
			rows.WriteString(`<a href="` + esc(c.extHref(name)) + `">` + esc(name) + "</a>")
		}
		rows.WriteString("</td></tr>")
	}
	n := fmtInt(len(vals))
	return `<article class="page wrap"><nav class="crumbs"><a href="` + c.u("/list") + `">` + c.t("nav.browse") + `</a><span class="sep">/</span><span class="here">` + c.t(def.Label) + `</span></nav>` +
		`<header class="page-head dimension-head"><span class="dim-source">pgext.universe · <code>` + esc(def.Field) + `</code></span><h1>` + c.t(def.Label) + `</h1><p class="lede">` + c.t(def.Desc) + `</p></header>` +
		`<div class="dim-toolbar"><label><span>⌕</span><input type="search" data-dim-search placeholder="` + esc(c.t("dim.search", "n", n)) + `" autocomplete="off"></label><span data-dim-count>` + c.t("dim.showing", "shown", n, "all", n) + `</span></div>` +
		`<div class="dimtable"><table><thead><tr><th>` + c.t("dim.value") + `</th><th></th><th style="text-align:right">` + c.t("dim.count") + "</th><th>" + c.t("dim.sample") + "</th></tr></thead><tbody>" + rows.String() + "</tbody></table></div></article>"
}

func (c rc) dimCard(def dimDef) string {
	all := c.dimValues(def.Name)
	vals := all[:min(len(all), 16)]
	peak := maxCount(vals)
	var preview strings.Builder
	for _, v := range vals {
		seg := firstNonEmpty(dimSeg(def.Name, v.Value), "var(--accent)")
		opacity := strconv.FormatFloat(0.25+0.7*float64(v.Count)/float64(peak), 'f', 2, 64)
		preview.WriteString(`<i style="--w:` + strconv.Itoa(v.Count) + `;--seg:` + esc(seg) + `;opacity:` + opacity + `"></i>`)
	}
	return `<li><a class="dim-card" href="` + c.dimHref(def.Name) + `"><span class="dim-field">pgext.universe · <code>` + esc(def.Field) + `</code></span><span class="t">` + c.t(def.Label) + `<span class="n">` + fmtInt(len(all)) + `</span></span><span class="d">` + c.t(def.Desc) + `</span><span class="preview">` + preview.String() + "</span></a></li>"
}

func (c rc) browseHTML() string {
	var groups strings.Builder
	header := func(title string, n int) {
		groups.WriteString(`<section class="dimension-group"><header><h2>` + c.t(title) + "</h2><span>" + fmtInt(n) + "</span></header>")
	}
	header("browse.cats", len(c.snap.Cats))
	groups.WriteString(`<ul class="cat-cards">`)
	for _, cat := range c.snap.Cats {
		groups.WriteString(`<li><a class="cat-card" href="` + esc(c.catHref(cat.Name)) + `" ` + catVar(cat.Name) + "><code>" + esc(cat.Name) + "</code><b>" + esc(c.catName(cat.Name)) + "</b><span>" + fmtInt(cat.Count) + "</span></a></li>")
	}
	groups.WriteString("</ul></section>")
	for _, g := range dict.Groups {
		header(g.Title, len(g.Dims))
		groups.WriteString(`<ul class="dims">`)
		for _, d := range g.Dims {
			def, _ := dimByName(d)
			groups.WriteString(c.dimCard(def))
		}
		groups.WriteString("</ul></section>")
	}
	return `<article class="page wrap"><header class="page-head"><p class="eyebrow">` + strings.ToLower(c.t("nav.browse")) + "</p><h1>" + c.t("browse.title") + `</h1><p class="lede">` + c.t("browse.lede") + `</p><div class="browse-stats"><span><b>` + fmtInt(len(dict.Dims)) + "</b>" + c.bi("dimensions", "个维度") + "</span><span><b>" + fmtInt(len(c.snap.Exts)) + "</b>" + c.bi("extensions", "个扩展") + "</span><span><b>" + fmtInt(c.snap.CountProjects) + "</b>" + c.bi("projects", "个项目") + "</span></div></header>" + groups.String() + "</article>"
}
