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
	pigstyLogo      = `<svg class="pigsty-logo" width="21" height="21" viewBox="0 0 24 24" aria-hidden="true"><g stroke="#fff" stroke-width=".67" stroke-linecap="round" stroke-linejoin="round"><path d="M7.67 11.97 9.83 8.22h4.33l2.17 3.75-2.17 3.75H9.83Z" fill="#bbbbbb" fill-opacity=".95"/><path d="M7.67 19.47l2.16-3.75h4.33l2.17 3.75-2.17 3.75H9.83Z" fill="#de372c" fill-opacity=".85"/><path d="M14.16 15.75 16.33 12h4.33l2.16 3.75-2.16 3.75h-4.33Z" fill="#424242" fill-opacity=".9"/><path d="M14.16 8.23l2.17-3.75h4.33l2.16 3.75-2.16 3.75h-4.33Z" fill="#ffa269" fill-opacity=".9"/><path d="M7.67 4.5 9.83.75h4.33l2.17 3.75-2.17 3.75H9.83Z" fill="#419edb" fill-opacity=".9"/><path d="M1.15 8.23l2.16-3.75h4.33l2.17 3.75-2.17 3.75H3.31Z" fill="#2f6793" fill-opacity=".9"/><path d="M1.18 15.74l2.17-3.75h4.33l2.17 3.75-2.17 3.75H3.35Z" fill="#53ac79" fill-opacity=".9"/></g></svg>`
	iconDice        = `<svg width="17" height="17" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linejoin="round" aria-hidden="true"><path d="M9 1.5 15.6 5.2v7.4L9 16.5 2.4 12.6V5.2L9 1.5Z"/><path d="M2.4 5.2 9 8.9l6.6-3.7M9 8.9v7.6"/><circle cx="9" cy="5.2" r=".85" fill="currentColor" stroke="none"/><circle cx="5" cy="10.1" r=".8" fill="currentColor" stroke="none"/><circle cx="6.7" cy="12.7" r=".8" fill="currentColor" stroke="none"/><circle cx="11.2" cy="12.5" r=".8" fill="currentColor" stroke="none"/><circle cx="12.4" cy="11.2" r=".8" fill="currentColor" stroke="none"/><circle cx="13.6" cy="9.9" r=".8" fill="currentColor" stroke="none"/></svg>`
	iconLang        = `<svg width="17" height="17" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true"><text x="0" y="11.5" font-size="11" font-family="system-ui,sans-serif">文</text><text x="10.5" y="19" font-size="10.5" font-weight="700" font-family="system-ui,sans-serif">A</text></svg>`
	iconSun         = `<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><circle cx="12" cy="12" r="4.4"/><path d="M12 2.6v2.1M12 19.3v2.1M2.6 12h2.1M19.3 12h2.1M5.2 5.2l1.5 1.5M17.3 17.3l1.5 1.5M18.8 5.2l-1.5 1.5M6.7 17.3l-1.5 1.5"/></svg>`
)

func (c rc) snapshotDate() string { return c.snap.LoadedAt.Format("2006-01-02") }

func (c rc) brandHTML() string {
	return `<a class="brand" href="` + c.u("/") + `">` + pigstyLogo + `<span class="brand-name">PGEXT<span class="tld">.CLOUD</span></span></a>`
}

func (c rc) navHTML(active, location string) string {
	var b strings.Builder
	menuLink := func(path, label string) string { return `<a href="` + esc(c.u(path)) + `">` + esc(label) + "</a>" }
	tab := func(path, tab, key string) string {
		return `<a href="` + c.u(path) + `" aria-current="` + strconv.FormatBool(active == tab) + `">` + c.t(key) + "</a>"
	}
	b.WriteString(`<div class="wrap nav-in">` + c.brandHTML() + `<nav class="nav-links"><span class="nav-drop">` + tab("/matrix", "matrix", "nav.matrix") + `<div class="nav-menu"><a class="nav-menu-all" href="` + c.u("/matrix") + `">` + c.bi("Overview", "全景总览") + "</a>")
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
	b.WriteString(`</div></div></span><span class="nav-drop">` + tab("/list", "list", "nav.browse") + `<div class="nav-menu nav-menu-index"><div class="nav-idx-cats">`)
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
	b.WriteString("</div></span>" + tab("/about", "about", "nav.about") + `<a href="https://doc.pgext.cloud" target="_blank" rel="noopener">` + c.t("nav.docs") + `</a></nav><span class="nav-spacer"></span><div class="nav-actions"><div class="nav-search"><input id="nav-q" type="search" autocomplete="off" spellcheck="false" placeholder="` +
		esc(c.bi("Press / to search", "按 / 开始搜索")) + `" aria-label="search extensions"><kbd>/</kbd><div class="nav-sugg" id="nav-sugg" hidden></div></div>` +
		`<button class="nav-ico" id="random-ext" aria-label="random extension" data-tip="` + esc(c.bi("Random extension", "随机看一个扩展")) + `">` + iconDice + "</button>")
	other := c.bi("zh", "en")
	b.WriteString(`<a class="nav-ico" href="` + esc(langPath(location, other)) + `" data-lang-set="` + other + `" aria-label="` + c.bi("切换到中文", "switch to English") + `">` + iconLang + "</a>" +
		`<button class="nav-ico" id="theme-toggle" aria-label="switch theme">` + iconSun + `</button><a class="nav-ico nav-github" href="https://github.com/pgsty/pgext" target="_blank" rel="noopener" aria-label="GitHub">` +
		strings.Replace(ghSVG, sizeSmall, `width="16" height="16"`, 1) + "</a></div></div>")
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
		group("Pigsty", true, [][2]string{{"https://pigsty.io", "pigsty.io"}, {"https://pigsty.cc", "pigsty.cc"}, {c.bi("https://pig.pgsty.com", "https://pig.pgsty.com/zh"), "pig.pgsty.com"}, {c.bi("https://ext.pgsty.com/", "https://ext.pgsty.com/zh/"), c.bi("Extension documentation", "扩展文档")}}) +
		`</div><div class="wrap footer-bottom"><span>© 2018-2026 <a href="https://pigsty.io" target="_blank" rel="noopener">Pigsty</a> · <a href="https://vonng.com/en" target="_blank" rel="noopener">Ruohang Feng</a></span><span class="footer-langs">` + langLink("zh", "中文") + "<i>·</i>" + langLink("en", "English") + "</span></div>"
}
