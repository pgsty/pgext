/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"bytes"
	"encoding/xml"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

/* ----------------------------------------------------------------
   Server-rendered <head> metadata, real 404s, robots.txt and sitemap.xml.

   classifyPage resolves canonical paths, page metadata and status from the
   same in-memory snapshot used by the body renderers.

   English pages live at the root and Chinese pages under /zh: /ext/vector
   and /zh/ext/vector, / and /zh/.
   ---------------------------------------------------------------- */

const (
	siteName       = "PGEXT.CLOUD"
	titleSuffix    = " · " + siteName
	defaultSiteURL = "https://pgext.cloud"
)

// pageHead is the server-rendered head metadata of one SPA URL.
type pageHead struct {
	Status      int    // 200, or 404 for URLs the SPA renders as "not found"
	Lang        string // "en" or "zh"
	Title       string
	Description string
	Path        string // canonical path; empty when the page must not be indexed
}

// splitLangPath separates the UI language prefix from a request path:
// "/zh/ext/vector" is ("zh", "/ext/vector") and "/zh" is ("zh", "/").
func splitLangPath(path string) (lang, rest string) {
	if path == "/zh" || strings.HasPrefix(path, "/zh/") {
		if rest = path[len("/zh"):]; rest == "" {
			rest = "/"
		}
		return "zh", rest
	}
	return "en", path
}

// langPath is the local URL path of a canonical path in one UI language.
func langPath(path, lang string) string {
	if lang == "zh" {
		return langPrefixed("/zh", path)
	}
	return path
}

// pageURL is the absolute URL of a canonical path in one UI language.
func pageURL(site, path, lang string) string {
	return site + langPath(path, lang)
}

// site returns the public origin used for canonical and sitemap URLs.
func (a *api) site() string {
	if a.siteURL != "" {
		return a.siteURL
	}
	return defaultSiteURL
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

// plainText strips the trusted markup of dictionary strings and collapses
// whitespace so they can serve as meta descriptions.
func plainText(s string) string {
	return strings.Join(strings.Fields(tagRe.ReplaceAllString(s, "")), " ")
}

// extDesc mirrors desc() in web/js/i18n.js.
func extDesc(lang string, e *Ext) string {
	if lang == "zh" && e.ZhDesc != "" {
		return e.ZhDesc
	}
	if e.EnDesc != "" {
		return e.EnDesc
	}
	return e.ZhDesc
}

// licenseOf mirrors the bootstrap decoder, which labels a missing license Unknown.
func licenseOf(e *Ext) string {
	if e.License == "" {
		return "Unknown"
	}
	return e.License
}

func homeDescription(lang string, snap *Snapshot) string {
	return plainText(uiText(lang, "hero.sub",
		"all", fmtInt(len(snap.Exts)), "avail", fmtInt(snap.CountPackaged), "os", fmtInt(len(snap.OSs))))
}

// fmtInt mirrors fmtInt() in web/js/util.js (thousands separators).
func fmtInt(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// osLabel mirrors osLabel() in web/js/util.js.
func osLabel(os string) string {
	base, arch, _ := strings.Cut(os, ".")
	family := base
	switch {
	case strings.HasPrefix(base, "el"):
		family = "EL " + base[2:]
	case strings.HasPrefix(base, "d"):
		family = "Debian " + base[1:]
	case strings.HasPrefix(base, "u"):
		family = "Ubuntu " + base[1:]
	}
	if arch != "" {
		return family + " · " + arch
	}
	return family
}

// dimAliases mirrors DIM_ALIASES in web/js/main.js.
var dimAliases = map[string]string{
	"cate": "category", "cat": "category", "lic": "license",
	"language": "lang", "pkg": "package", "type": "kind",
}

// notFoundHead is the noindex head of URLs the SPA renders as not found.
func notFoundHead(lang string) pageHead {
	return pageHead{
		Status:      http.StatusNotFound,
		Lang:        lang,
		Title:       bi(lang, "Not Found", "页面不存在") + titleSuffix,
		Description: bi(lang, "This page does not exist in the PostgreSQL extension catalog.", "PostgreSQL 扩展目录中不存在该页面。"),
	}
}

// classifyPage computes the head and status of one SPA URL path (decoded,
// without query). A nil snapshot (not loaded yet) yields a generic 200 head.
func classifyPage(snap *Snapshot, path, lang string) pageHead {
	if len(path) > 1 {
		if path = strings.TrimRight(path, "/"); path == "" {
			path = "/"
		}
	}
	if snap == nil {
		return pageHead{Status: http.StatusOK, Lang: lang,
			Title: bi(lang, "PostgreSQL Extension Catalog", "PostgreSQL 扩展目录") + titleSuffix}
	}
	h := pageHead{Status: http.StatusOK, Lang: lang}
	ok := true
	switch {
	case path == "/":
		h.Path = "/"
		h.Title = bi(lang, "PostgreSQL Extension Catalog", "PostgreSQL 扩展目录") + titleSuffix
		h.Description = homeDescription(lang, snap)
	case strings.HasPrefix(path, "/ext/"):
		ok = h.extension(snap, path[len("/ext/"):])
	case strings.HasPrefix(path, "/pkg/"):
		ok = h.pkg(snap, path[len("/pkg/"):])
	case strings.HasPrefix(path, "/cate/"):
		ok = h.navigation(snap, "category", path[len("/cate/"):])
	case strings.HasPrefix(path, "/lang/"):
		ok = h.navigation(snap, "lang", path[len("/lang/"):])
	case strings.HasPrefix(path, "/license/"):
		ok = h.navigation(snap, "license", path[len("/license/"):])
	case strings.HasPrefix(path, "/repo/"):
		ok = h.navigation(snap, "repo", path[len("/repo/"):])
	case strings.HasPrefix(path, "/pg/"):
		ok = h.navigation(snap, "pg", path[len("/pg/"):])
	case strings.HasPrefix(path, "/os/"):
		ok = h.navigation(snap, "os", path[len("/os/"):])
	case path == "/matrix":
		h.Path = path
		h.Title = uiText(lang, "gmx.title") + titleSuffix
		h.Description = bi(lang, "The global build matrix across extension packages, operating systems, and PostgreSQL majors.",
			"跨扩展包、操作系统与 PostgreSQL 大版本的全局构建矩阵。")
	case path == "/list":
		h.Path = path
		h.Title = uiText(lang, "browse.title") + titleSuffix
		h.Description = plainText(uiText(lang, "browse.lede"))
	case strings.HasPrefix(path, "/list/"):
		name := path[len("/list/"):]
		if alias, found := dimAliases[name]; found {
			name = alias
		}
		def, found := dimByName(name)
		if !found {
			ok = false
			break
		}
		label := plainText(uiText(lang, def.Label))
		h.Path = "/list/" + def.Name
		h.Title = label + titleSuffix
		h.Description = label + bi(lang, ": ", "：") + plainText(uiText(lang, def.Desc))
	case path == "/about":
		h.Path = path
		h.Title = uiText(lang, "nav.about") + titleSuffix
		h.Description = bi(lang, "PGEXT.CLOUD is the census of the PostgreSQL extension ecosystem — served live from the pgext catalog database by a single Go binary.",
			"PGEXT.CLOUD 是 PostgreSQL 扩展生态的全量普查——由单个 Go 二进制从 pgext 目录数据库实时供给。")
	default:
		ok = false
	}
	if !ok {
		return notFoundHead(lang)
	}
	return h
}

func (h *pageHead) extension(snap *Snapshot, name string) bool {
	e := snap.ByName[name]
	if e == nil {
		return false
	}
	h.Path = "/ext/" + url.PathEscape(e.Name)
	h.Title = e.Name + " · " + bi(h.Lang, "PostgreSQL Extension", "PostgreSQL 扩展") + titleSuffix
	h.Description = extDesc(h.Lang, e)
	if h.Description == "" {
		h.Description = bi(h.Lang, e.Name+" is a PostgreSQL extension in the PGEXT.CLOUD catalog.", e.Name+" 是 PGEXT.CLOUD 目录收录的 PostgreSQL 扩展。")
	}
	return true
}

func (h *pageHead) pkg(snap *Snapshot, pkg string) bool {
	var lead *Ext
	for _, e := range snap.Exts {
		if e.Pkg == pkg {
			if lead = snap.ByName[e.LeadExt]; lead == nil {
				lead = e
			}
			break
		}
	}
	if lead == nil {
		return false
	}
	h.Path = "/pkg/" + url.PathEscape(pkg)
	h.Title = pkg + " · " + bi(h.Lang, "Extension Package", "扩展软件包") + titleSuffix
	h.Description = extDesc(h.Lang, lead)
	if h.Description == "" {
		h.Description = bi(h.Lang, pkg+" is a PostgreSQL extension package in the PGEXT.CLOUD catalog.", pkg+" 是 PGEXT.CLOUD 目录收录的 PostgreSQL 扩展软件包。")
	}
	return true
}

// navMatch resolves a dimension landing page value the way navPageHTML does:
// canonical spelling, a member predicate, and whether the value exists at all.
func navMatch(snap *Snapshot, kind, raw string) (value string, match func(*Ext) bool, ok bool) {
	switch kind {
	case "category":
		value = strings.ToUpper(raw)
		return value, func(e *Ext) bool { return e.Category == value }, true
	case "lang":
		for _, e := range snap.Exts {
			if strings.EqualFold(e.Lang, raw) && e.Lang != "" {
				value = e.Lang
				return value, func(e *Ext) bool { return strings.EqualFold(e.Lang, value) }, true
			}
		}
	case "license":
		for _, e := range snap.Exts {
			if strings.EqualFold(licenseOf(e), raw) {
				value = licenseOf(e)
				return value, func(e *Ext) bool { return strings.EqualFold(licenseOf(e), value) }, true
			}
		}
	case "repo":
		value = strings.ToUpper(raw)
		if value == "" || value == "N/A" {
			return "", nil, false
		}
		return value, func(e *Ext) bool { return strings.ToUpper(e.Repo) == value }, true
	case "pg":
		pg, err := strconv.Atoi(raw)
		if err != nil || pg <= 0 {
			return "", nil, false
		}
		value = strconv.Itoa(pg)
		return value, func(e *Ext) bool { return slices.Contains(e.PG, pg) }, true
	case "os":
		value = strings.ToLower(raw)
		if !slices.Contains(snap.OSs, value) {
			return "", nil, false
		}
		return value, func(e *Ext) bool { return hasTarget(e, snap, 0, value) }, true
	}
	return "", nil, false
}

var navPrefix = map[string]string{
	"category": "/cate/", "lang": "/lang/", "license": "/license/",
	"repo": "/repo/", "pg": "/pg/", "os": "/os/",
}

func (h *pageHead) navigation(snap *Snapshot, kind, raw string) bool {
	value, match, ok := navMatch(snap, kind, raw)
	if !ok {
		return false
	}
	n, packaged := 0, 0
	for _, e := range snap.Exts {
		if match(e) {
			n++
			if e.Packaged {
				packaged++
			}
		}
	}
	if n == 0 {
		return false
	}
	lang := h.Lang
	h.Path = navPrefix[kind] + url.PathEscape(value)
	counts := bi(lang, fmtInt(n)+" catalogued, "+fmtInt(packaged)+" packaged.", "收录 "+fmtInt(n)+" 个，其中 "+fmtInt(packaged)+" 个已打包。")
	label := func(dim string) string {
		def, _ := dimByName(dim)
		return plainText(uiText(lang, def.Label))
	}
	switch kind {
	case "category":
		h.Title = value + " · " + catName(lang, value) + titleSuffix
		desc := ""
		for _, c := range snap.Cats {
			if c.Name == value {
				desc = bi(lang, c.EnDesc, c.ZhDesc)
			}
		}
		h.Description = strings.TrimSpace(desc + " " + bi(lang, "PostgreSQL extensions: ", "PostgreSQL 扩展：") + counts)
	case "lang":
		h.Title = value + " · " + label("lang") + titleSuffix
		h.Description = bi(lang, "PostgreSQL extensions implemented in "+value+": ", "以 "+value+" 实现的 PostgreSQL 扩展：") + counts
	case "license":
		h.Title = value + " · " + label("license") + titleSuffix
		h.Description = bi(lang, "PostgreSQL extensions released under the "+value+" license: ", "以 "+value+" 许可证发布的 PostgreSQL 扩展：") + counts
	case "repo":
		h.Title = value + " · " + label("repo") + titleSuffix
		if value == "PGDG" || value == "PIGSTY" {
			h.Description = bi(lang, "The standalone "+value+" build matrix: exactly what this repository ships, and how much would go missing without the other one.",
				"假设只剩 "+value+" 仓库时的独立构建矩阵：它实际交付哪些扩展包，又会缺失多少构建槽位。")
		} else {
			h.Description = bi(lang, "PostgreSQL extensions delivered by the "+value+" package source: ", "由 "+value+" 软件源打包分发的 PostgreSQL 扩展：") + counts
		}
	case "pg":
		h.Title = "PostgreSQL " + value + titleSuffix
		h.Description = bi(lang, "PostgreSQL extensions declaring support for PostgreSQL "+value+": ", "声明支持 PostgreSQL "+value+" 的扩展：") + counts
	case "os":
		h.Title = value + " · " + label("os") + titleSuffix
		h.Description = bi(lang, "PostgreSQL extensions installable on "+osLabel(value)+" ("+value+"): ", "可在 "+osLabel(value)+"（"+value+"）上安装的 PostgreSQL 扩展：") + counts
	}
	return true
}

/* ---------------- robots.txt & sitemap.xml ---------------- */

func (a *api) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("User-agent: *\nDisallow: /api/\n\nSitemap: " + a.site() + "/sitemap.xml\n"))
}

func (a *api) handleSitemap(w http.ResponseWriter, r *http.Request) {
	var snap *Snapshot
	if a.store != nil {
		snap = a.store.Get()
	}
	if snap == nil {
		http.Error(w, "catalog snapshot not loaded yet", http.StatusServiceUnavailable)
		return
	}
	site := a.site()
	a.sitemapMu.Lock()
	if a.sitemapSnap != snap || a.sitemapSite != site {
		a.sitemapBody = buildSitemap(snap, site)
		a.sitemapTag = etagOf(a.sitemapBody)
		a.sitemapSnap, a.sitemapSite = snap, site
	}
	body, etag := a.sitemapBody, a.sitemapTag
	a.sitemapMu.Unlock()

	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	if etagMatches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}

// sitemapDate keeps the calendar date of a catalog timestamp, or "" when the
// value is not a YYYY-MM-DD date.
func sitemapDate(s string) string {
	if len(s) >= 10 && s[4] == '-' && s[7] == '-' {
		return s[:10]
	}
	return ""
}

// buildSitemap lists every indexable URL in both UI languages: landing and
// index pages, every dimension value page classifyPage serves, and every
// extension and package detail page with its catalog modification date.
func buildSitemap(snap *Snapshot, site string) []byte {
	var b bytes.Buffer
	b.WriteString(xml.Header)
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	add := func(path, lastmod string) {
		for _, lang := range []string{"en", "zh"} {
			b.WriteString("<url><loc>")
			xml.EscapeText(&b, []byte(pageURL(site, path, lang)))
			b.WriteString("</loc>")
			if lastmod != "" {
				b.WriteString("<lastmod>" + lastmod + "</lastmod>")
			}
			b.WriteString("</url>\n")
		}
	}
	for _, path := range []string{"/", "/matrix", "/list", "/about"} {
		add(path, "")
	}
	for _, def := range dict.Dims {
		add("/list/"+def.Name, "")
	}

	// Dimension landing pages: first spelling in snapshot order wins, which is
	// also the canonical spelling navMatch resolves.
	values := map[string][]string{}
	seen := map[string]bool{}
	note := func(kind, value string) {
		key := kind + "\x00" + strings.ToLower(value)
		if value != "" && !seen[key] {
			seen[key] = true
			values[kind] = append(values[kind], value)
		}
	}
	pkgDate := map[string]string{}
	var pkgs []string
	for _, e := range snap.Exts {
		note("category", e.Category)
		note("lang", e.Lang)
		if lic := licenseOf(e); lic != "Unknown" {
			note("license", lic)
		}
		if repo := strings.ToUpper(e.Repo); repo != "N/A" {
			note("repo", repo)
		}
		for _, pg := range e.PG {
			if slices.Contains(snap.PGs, pg) {
				note("pg", strconv.Itoa(pg))
			}
		}
		if len(snap.OSs) > 0 {
			for _, idx := range e.TargetIdx {
				note("os", snap.OSs[idx%len(snap.OSs)])
			}
		}
		if _, known := pkgDate[e.Pkg]; !known {
			pkgs = append(pkgs, e.Pkg)
			pkgDate[e.Pkg] = ""
		}
		if d := sitemapDate(e.MTime); d > pkgDate[e.Pkg] {
			pkgDate[e.Pkg] = d
		}
	}
	for _, kind := range []string{"category", "repo", "pg", "os", "lang", "license"} {
		list := values[kind]
		sort.Strings(list)
		for _, v := range list {
			add(navPrefix[kind]+url.PathEscape(v), "")
		}
	}

	exts := slices.Clone(snap.Exts)
	sort.Slice(exts, func(i, j int) bool { return exts[i].Name < exts[j].Name })
	for _, e := range exts {
		add("/ext/"+url.PathEscape(e.Name), sitemapDate(e.MTime))
	}
	sort.Strings(pkgs)
	for _, pkg := range pkgs {
		add("/pkg/"+url.PathEscape(pkg), pkgDate[pkg])
	}
	b.WriteString("</urlset>\n")
	return b.Bytes()
}
