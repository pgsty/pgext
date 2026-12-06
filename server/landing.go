/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"context"
	"slices"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

func (c rc) valueNavHTML(def dimDef, value string) string {
	if def.Name == "os" {
		return c.osNavHTML(value)
	}
	vals := c.dimValues(def.Name)
	var strip strings.Builder
	if def.Name == "category" {
		counts := map[string]int{}
		for _, v := range vals {
			counts[v.Value] = v.Count
		}
		vals = nil
		strip.WriteString(`<div class="cat-strip">`)
		for _, cat := range c.snap.Cats {
			vals = append(vals, &dimValue{Value: cat.Name, Count: counts[cat.Name]})
			strip.WriteString(`<a href="` + esc(c.catHref(cat.Name)) + `" style="--seg:var(--c-` + esc(cat.Name) + `);flex:` + strconv.Itoa(max(1, cat.Count)) + ` 1 0" aria-current="` + strconv.FormatBool(cat.Name == value) + `" data-tip="` + esc(cat.Name) + " · " + strconv.Itoa(cat.Count) + `"></a>`)
		}
		strip.WriteString("</div>")
	}
	strip.WriteString(`<nav class="value-nav">`)
	for _, v := range vals {
		seg := dimSeg(def.Name, v.Value)
		cls, style, dot := "", "", ""
		if seg != "" {
			cls = " hued"
			style = ` style="--seg:` + esc(seg) + `"`
			dot = "<i></i>"
		}
		label := esc(v.Value)
		count := "<small>" + fmtInt(v.Count) + "</small>"
		if def.Name == "category" {
			cls = " category"
			label = "<code>" + label + "</code>"
			count = ""
		}
		strip.WriteString(`<a class="facet-btn` + cls + `" href="` + esc(c.navValueHref(def, v.Value)) + `" aria-pressed="` + strconv.FormatBool(v.Value == value) + `"` + style + ">" + dot + "<span>" + label + "</span>" + count + "</a>")
	}
	return strip.String() + "</nav>"
}

func (c rc) featuredHTML(members []*Ext) string {
	var featured []*Ext
	for _, e := range members {
		if e.Packaged {
			featured = append(featured, e)
		}
	}
	sort.SliceStable(featured, func(i, j int) bool {
		a, b := featured[i], featured[j]
		docsA, docsB := a.HasEnDoc || a.HasZhDoc, b.HasEnDoc || b.HasZhDoc
		if docsA != docsB {
			return docsA
		}
		return starOf(a) > starOf(b)
	})
	if len(featured) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<div class="section"><h2>` + c.t("cat.featured") + `</h2><ul class="wall ext-wall">`)
	for _, e := range featured[:min(4, len(featured))] {
		b.WriteString(c.tileHTML(e))
	}
	return b.String() + "</ul></div>"
}

func (a *api) navPageHTML(ctx context.Context, c rc, kind, raw string) string {
	v, match, ok := navMatch(c.snap, kind, raw)
	if !ok {
		return c.notFoundHTML(raw)
	}
	def, _ := dimByName(kind)
	var members []*Ext
	packaged := 0
	for _, e := range c.snap.Exts {
		if match(e) {
			members = append(members, e)
			if e.Packaged {
				packaged++
			}
		}
	}
	title, code, lede := v, c.t(def.Label), c.t("landing."+kind, "v", esc(v))
	switch kind {
	case "category":
		title, code, lede = c.catName(v), esc(v), ""
		for _, cat := range c.snap.Cats {
			if cat.Name == v {
				lede = esc(c.bi(cat.EnDesc, cat.ZhDesc))
				break
			}
		}
	case "pg":
		title = "PostgreSQL " + v
	}
	wide, body := "", ""
	switch {
	case kind == "pg" && !slices.ContainsFunc(c.snap.PGs, func(pg int) bool { return strconv.Itoa(pg) == v }):
		body = `<div class="section"><h2>` + c.t("cat.all", "n", fmtInt(len(members))) + "</h2>" + c.extTableHTML(members) + "</div>"
	case kind == "pg" || kind == "os":
		wide = " page-wide"
		body = `<div class="section"><h2>` + c.t("gmx.title") + `</h2><div id="slice-matrix">` + a.sliceMatrixHTML(ctx, c, kind, v) + "</div></div>"
	case kind == "repo":
		wide = " page-wide"
		body = `<div class="section"><h2>` + c.t("gmx.title") + `</h2><p class="gmx-solo" id="repo-solo" hidden></p><div id="repo-matrix" data-repo="` + esc(v) + `">` + skeleton(6) + "</div></div>"
	default:
		names := collate.New(language.English)
		sort.SliceStable(members, func(i, j int) bool { return names.CompareString(members[i].Name, members[j].Name) < 0 })
		if kind != "lang" {
			body = c.featuredHTML(members)
		}
		body += `<div class="section"><h2>` + c.t("cat.all", "n", fmtInt(len(members))) + "</h2>" + c.extTableHTML(members) + "</div>"
	}
	return `<article class="page wrap` + wide + `"><nav class="crumbs"><a href="` + c.u("/") + `">` + c.t("ext.crumb") + `</a><span class="sep">/</span><a href="` + c.dimHref(kind) + `">` + c.t(def.Label) + `</a><span class="sep">/</span><span class="here">` + esc(v) + "</span></nav>" +
		c.valueNavHTML(def, v) + `<header class="page-head cat-hero" style="--seg:` + esc(firstNonEmpty(dimSeg(kind, v), "var(--accent)")) + `;margin-top:18px"><span class="code">` + code + "</span><h1>" + esc(title) + "</h1>" + ledeHTML(lede) +
		`<p class="cat-count" style="margin-top:8px">` + fmtInt(len(members)) + c.bi(" extensions", " 个扩展") + " · " + fmtInt(packaged) + c.bi(" packaged", " 个已打包") + ` · <a href="` + esc(c.u("/?"+def.Key+"="+encodeURIComponent(v))) + `">` + c.t("cat.open") + "</a></p></header>" + body + "</article>"
}

func ledeHTML(html string) string {
	if html == "" {
		return ""
	}
	return `<p class="lede">` + html + "</p>"
}
