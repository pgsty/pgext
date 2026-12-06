/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"strconv"
	"strings"
)

const (
	externalLinkSVG = `<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M13.5 5H7a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-6.5"/><path d="M14 3h7v7M21 3l-9.5 9.5"/></svg>`
	iconDice        = `<svg width="17" height="17" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linejoin="round" aria-hidden="true"><path d="M9 1.5 15.6 5.2v7.4L9 16.5 2.4 12.6V5.2L9 1.5Z"/><path d="M2.4 5.2 9 8.9l6.6-3.7M9 8.9v7.6"/><circle cx="9" cy="5.2" r=".85" fill="currentColor" stroke="none"/><circle cx="5" cy="10.1" r=".8" fill="currentColor" stroke="none"/><circle cx="6.7" cy="12.7" r=".8" fill="currentColor" stroke="none"/><circle cx="11.2" cy="12.5" r=".8" fill="currentColor" stroke="none"/><circle cx="12.4" cy="11.2" r=".8" fill="currentColor" stroke="none"/><circle cx="13.6" cy="9.9" r=".8" fill="currentColor" stroke="none"/></svg>`
	iconLang        = `<svg width="17" height="17" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true"><text x="0" y="11.5" font-size="11" font-family="system-ui,sans-serif">文</text><text x="10.5" y="19" font-size="10.5" font-weight="700" font-family="system-ui,sans-serif">A</text></svg>`
	iconAppearance  = `<svg width="18" height="18" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9" fill="none" stroke="currentColor" stroke-width="2"/><path d="M12 3a9 9 0 0 0 0 18z" fill="currentColor"/></svg>`
)

func (c rc) snapshotDate() string { return c.snap.LoadedAt.Format("2006-01-02") }

func (c rc) brandHTML() string {
	return `<a class="brand" href="` + c.u("/") + `"><img src="/assets/pgext-mark.svg" width="22" height="22" alt=""><span class="brand-name">PGEXT.CLOUD</span></a>`
}

func navGlyph(path string) string {
	return `<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="` + path + `"/></svg>`
}

func (c rc) navHTML(active, location string) string {
	var b strings.Builder
	menuLink := func(path, label string) string { return `<a href="` + esc(c.u(path)) + `">` + esc(label) + "</a>" }
	tab := func(path, key, label, icon string) string {
		current := ""
		if active == key {
			current = ` aria-current="page"`
		}
		return `<a class="nav-link" aria-label="` + esc(c.t(label)) + `" href="` + esc(c.u(path)) + `"` + current + `>` + icon + `<span>` + esc(c.t(label)) + `</span></a>`
	}
	toggle := func(id, label string) string {
		return `<button type="button" class="nav-chevron" aria-expanded="false" aria-controls="` + id + `" aria-label="` + esc(label) + `">` + navGlyph("m7 10 5 5 5-5") + `</button>`
	}
	b.WriteString(`<div class="nav-in">` + c.brandHTML() + `<nav class="nav-links" id="site-menu" aria-label="` + c.bi("Main navigation", "主导航") + `"><div class="nav-drop">` +
		tab("/matrix", "matrix", "nav.matrix", navGlyph("M3 4h18v16H3z M3 10h18 M9 4v16 M15 4v16")) +
		toggle("matrix-menu", c.bi("Matrix menu", "构建矩阵菜单")) + `<div class="nav-menu" id="matrix-menu"><a class="nav-menu-all" href="` + c.u("/matrix") + `">` + c.bi("Matrix overview", "矩阵总览") + "</a>")
	for _, os := range c.snap.OSs {
		b.WriteString(menuLink("/os/"+encodeURIComponent(os), os))
	}
	b.WriteString(`<span class="nav-menu-sep"></span><div class="nav-menu-pgs">`)
	for _, pg := range c.snap.PGs {
		n := strconv.Itoa(pg)
		b.WriteString(menuLink("/pg/"+n, "PG"+n))
	}
	b.WriteString(`</div><span class="nav-menu-sep"></span><div class="nav-menu-pgs">`)
	for _, repo := range []string{"PGDG", "PIGSTY", "CONTRIB", "MIXED"} {
		b.WriteString(menuLink("/repo/"+repo, repo))
	}
	b.WriteString(`</div></div></div><div class="nav-drop">` + tab("/list", "list", "nav.browse", navGlyph("M4 5h3v3H4z M10 6.5h10 M4 11h3v3H4z M10 12.5h10 M4 17h3v3H4z M10 18.5h10")) + toggle("index-menu", c.bi("Index menu", "扩展索引菜单")) + `<div class="nav-menu nav-menu-index" id="index-menu"><div class="nav-idx-cats">`)
	for _, cat := range c.snap.Cats {
		b.WriteString(`<a href="` + esc(c.catHref(cat.Name)) + `" ` + catVar(cat.Name) + ` data-tip="` + esc(c.catName(cat.Name)) + `"><i></i>` + esc(cat.Name) + "</a>")
	}
	b.WriteString("</div>")
	for _, g := range dict.Groups {
		b.WriteString(`<div class="nav-idx-col">`)
		for _, d := range g.Dims {
			def, _ := dimByName(d)
			b.WriteString(menuLink("/list/"+d, c.t(def.Label)))
		}
		b.WriteString("</div>")
	}
	other := c.bi("zh", "en")
	language := c.bi("简体中文", "English")
	langHref := esc(langPath(location, other))
	docs := c.bi("https://doc.pgext.cloud/", "https://doc.pgext.cloud/zh/")
	random := c.bi("Random extension", "随机扩展")
	b.WriteString("</div></div>" + tab("/about", "about", "nav.about", navGlyph("M12 11v6 M12 7v.1 M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0")) +
		`<a class="nav-link" aria-label="` + esc(c.t("nav.docs")) + `" href="` + docs + `">` + navGlyph("M3 4c4-1 7 0 9 2 2-2 5-3 9-2v15c-4-1-7 0-9 2-2-2-5-3-9-2z M12 6v15") + `<span>` + c.t("nav.docs") + `</span></a>` +
		`<div class="nav-drawer-tools"><button type="button" data-random-ext>` + iconDice + random + `</button><a href="` + langHref + `" data-lang-set="` + other + `">` + iconLang + language + `</a><a href="https://github.com/pgsty/pgext">GitHub</a></div></nav>`)
	search := c.bi("Search extensions", "搜索扩展")
	b.WriteString(`<div class="nav-actions"><div class="nav-search"><label for="nav-q" aria-hidden="true">` + navGlyph("M16 16l5 5 M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0") + `</label><input id="nav-q" type="search" autocomplete="off" spellcheck="false" placeholder="` +
		search + `" aria-label="` + search + `"><kbd>/</kbd><div class="nav-sugg" id="nav-sugg" hidden></div></div>` +
		`<button class="nav-ico nav-extra" id="random-ext" data-random-ext aria-label="` + random + `" data-tip="` + random + `">` + iconDice + `</button><a class="nav-ico nav-extra" href="` + langHref + `" data-lang-set="` + other + `" aria-label="` + language + `">` + iconLang + `</a>` +
		`<button class="nav-ico" id="theme-toggle" aria-label="` + c.bi("Dark appearance", "深色外观") + `" aria-pressed="false">` + iconAppearance + `</button><a class="nav-ico nav-extra" href="https://github.com/pgsty/pgext" aria-label="GitHub">` +
		strings.Replace(ghSVG, sizeSmall, `width="18" height="18"`, 1) + `</a><button type="button" class="nav-ico nav-opener" aria-label="` + c.bi("Main navigation", "主导航") + `" aria-controls="site-menu" aria-expanded="false">` + navGlyph("M3 6h18 M3 12h18 M3 18h18") + `</button></div></div>`)
	return b.String()
}

func (c rc) footerHTML(location string) string {
	group := func(title string, external bool, links [][2]string) string {
		var b strings.Builder
		b.WriteString(`<div class="footer-col"><span>` + title + "</span>")
		attrs := ""
		if external {
			attrs = ` target="_blank" rel="noopener"`
		}
		for _, l := range links {
			b.WriteString(`<a href="` + esc(l[0]) + `"` + attrs + ">" + l[1] + "</a>")
		}
		return b.String() + "</div>"
	}
	langLink := func(lang, label string) string {
		return `<a href="` + esc(langPath(location, lang)) + `" data-lang-set="` + lang + `" aria-current="` + strconv.FormatBool(lang == c.lang) + `">` + label + "</a>"
	}
	return `<div class="wrap footer-in"><div class="footer-brand">` + c.brandHTML() + "<p>" + c.bi("PostgreSQL Extension Catalog.", "PostgreSQL 扩展目录") + `</p><span class="footer-snap">snapshot ` + c.snapshotDate() + "</span></div>" +
		group(c.bi("Catalog", "目录"), false, [][2]string{{c.u("/matrix"), c.t("nav.matrix")}, {c.u("/list"), c.t("nav.browse")}, {c.u("/about"), c.t("nav.about")}}) +
		group(c.bi("Resources", "资源"), true, [][2]string{{"/api/v1/meta", "API"}, {"https://github.com/pgsty/pgext", "GitHub"}, {"https://github.com/pgsty/pgext/blob/main/db/universe.csv", c.bi("Raw Data", "原始数据")}, {"https://pg.center/docs/reference/", c.bi("PG Center", "PG 知识图谱")}, {"https://pgsql.cc/docs/", c.bi("PGSQL.CC", "PG 中文文档")}}) +
		group("Pigsty", true, [][2]string{{"https://pigsty.io", "pigsty.io"}, {"https://pigsty.cc", "pigsty.cc"}, {c.bi("https://pig.pgsty.com", "https://pig.pgsty.com/zh"), "pig.pgsty.com"}, {c.bi("https://doc.pgext.cloud/", "https://doc.pgext.cloud/zh/"), c.bi("Extension documentation", "扩展文档")}}) +
		`</div><div class="wrap footer-bottom"><span>© 2018-2026 <a href="https://pigsty.io" target="_blank" rel="noopener">Pigsty</a> · <a href="https://vonng.com/en" target="_blank" rel="noopener">Ruohang Feng</a></span><span class="footer-langs">` + langLink("zh", "中文") + "<i>·</i>" + langLink("en", "English") + "</span></div>"
}
