/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import "strings"

func (c rc) cardBadgeHTML(e *Ext) string {
	link := firstNonEmpty(e.RepoURL, e.URL)
	badge := ""
	if e.Stars != nil {
		badge = "<b>" + fmtNum(e.Stars) + "</b>"
	}
	if link == "" {
		if badge == "" {
			return ""
		}
		return `<span class="card-gh plain">` + ghSVG + badge + "</span>"
	}
	icon := externalLinkSVG
	if strings.Contains(strings.ToLower(e.RepoURL), "github.com") {
		icon = ghSVG
	}
	return `<a class="card-gh" href="` + esc(link) + `" target="_blank" rel="noopener" aria-label="` + esc(e.Name) + ` upstream">` + icon + badge + "</a>"
}

func (c rc) licenseTagHref(e *Ext) string {
	return firstNonEmpty(mdSafeURL(e.LicenseURL), c.u("/license/"+encodeURIComponent(licenseOf(e))))
}

func (c rc) cardTagsHTML(e *Ext) string {
	s := `<a class="tg tg-cat" href="` + esc(c.u("/?cate="+encodeURIComponent(e.Category))) + `">` + esc(e.Category) + "</a>"
	if e.Lang != "" {
		s += hueTag(c.u("/lang/"+encodeURIComponent(e.Lang)), e.Lang, langHue(e.Lang), false)
	}
	if lic := licenseOf(e); lic != "Unknown" {
		s += hueTag(c.licenseTagHref(e), lic, licenseHue(lic), mdSafeURL(e.LicenseURL) != "")
	}
	if e.Repo != "" && e.Repo != "n/a" {
		s += hueTag(c.u("/repo/"+encodeURIComponent(e.Repo)), e.Repo, repoHue(e.Repo), false)
	}
	if e.Vendor != "" {
		s += `<a class="tg tg-dim" href="` + esc(c.u("/?vendor="+encodeURIComponent(e.Vendor))) + `">` + esc(e.Vendor) + "</a>"
	}
	if e.Lifecycle != "" && e.Lifecycle != "active" {
		s += `<a class="tg tg-life" href="` + esc(c.u("/?lifecycle="+encodeURIComponent(e.Lifecycle))) + `">` + esc(e.Lifecycle) + "</a>"
	}
	return s
}

func (c rc) tileHTML(e *Ext) string {
	class := "ecard"
	if e.Packaged {
		class += " packaged"
	}
	version := ""
	if e.Version != "" {
		version = `<span class="ver">` + esc(e.Version) + "</span>"
	}
	name, pkg := esc(e.Name), firstNonEmpty(e.Pkg, e.Name)
	return `<li><article class="` + class + `" ` + catVar(e.Category) + ` data-hover-ext="` + name + `"><a class="card-cover" href="` + esc(c.extHref(e.Name)) + `" aria-label="` + name + `"></a>` +
		`<header class="card-head"><h3 class="card-name">` + name + "</h3>" + c.cardBadgeHTML(e) + "</header>" +
		`<p class="card-sub"><a href="` + esc(c.projectHref(e)) + `">` + esc(pkg) + "</a>" + version + "</p>" +
		`<p class="card-desc">` + esc(c.desc(e)) + `</p><footer class="card-tags">` + c.cardTagsHTML(e) + "</footer></article></li>"
}

func licenseCellHTML(e *Ext) string {
	if licenseOf(e) == "Unknown" {
		return "—"
	}
	if link := mdSafeURL(e.LicenseURL); link != "" {
		return `<a href="` + esc(link) + `" target="_blank" rel="noopener">` + esc(e.License) + "</a>"
	}
	return esc(e.License)
}

func (c rc) rowHTML(e *Ext) string {
	stars := ""
	if e.Stars != nil && *e.Stars != 0 {
		stars = fmtNum(e.Stars)
	}
	return `<tr ` + catVar(e.Category) + ` data-hover-ext="` + esc(e.Name) + `"><td class="r-name"><a href="` + esc(c.extHref(e.Name)) + `">` + esc(e.Name) + "</a></td>" +
		`<td class="r-mono r-ver">` + esc(firstNonEmpty(e.Version, "—")) + `</td><td class="r-desc">` + esc(c.desc(e)) + `</td><td class="r-cat">` + esc(e.Category) + "</td>" +
		`<td class="r-mono r-lic" title="` + esc(licenseOf(e)) + `">` + licenseCellHTML(e) + `</td><td class="r-mono">` + esc(e.Lang) + `</td><td class="r-mono">` + pgRange(e.PG) + `</td><td class="r-num">` + stars + "</td></tr>"
}

func (c rc) extTableHTML(members []*Ext) string {
	var b strings.Builder
	b.WriteString(`<div class="rows"><div class="rows-scroll"><table class="ext-table"><thead><tr>`)
	for _, key := range []string{"name", "ver", "desc", "cat", "license", "lang", "pg", "stars"} {
		b.WriteString("<th>" + c.t("rows."+key) + "</th>")
	}
	b.WriteString("</tr></thead><tbody>")
	for _, e := range members {
		b.WriteString(c.rowHTML(e))
	}
	return b.String() + "</tbody></table></div></div>"
}
