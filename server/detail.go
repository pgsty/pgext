/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

/* ----------------------------------------------------------------
   Server-rendered extension (/ext/{name}) and package (/pkg/{pkg}) pages.

   A port of the former web/js/detail.js: the same sections, ids and CSS
   classes, with the data the browser used to fetch after first paint (full
   record, availability matrix, artifacts, changelog, usage manual) loaded
   here through the API's cached queries. Interactive bits stay in the
   browser via delegated handlers: install/file tabs, copy buttons, on-page
   navigation, tooltips, hovercards and the visit counter.
   ---------------------------------------------------------------- */

// detailData is what a detail page needs beyond the snapshot. Each part
// carries its own load error so one failing query degrades one section.
type detailData struct {
	cells     []MatrixCell
	cellsErr  error
	files     []FileRow
	filesErr  error
	changelog []ChangelogRow
	doc       string // usage manual Markdown, possibly empty
	docLang   string // language of doc
	docErr    error
}

// renderDetail fills the body of a classified extension or package page.
func (a *api) renderDetail(ctx context.Context, snap *Snapshot, path string, v *pageView) {
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}
	c := rc{lang: v.Lang, snap: snap}
	switch {
	case strings.HasPrefix(path, "/ext/"):
		name := path[len("/ext/"):]
		v.SSR = "ext"
		e := snap.ByName[name]
		if e == nil {
			v.Body = c.notFoundHTML(name)
			return
		}
		var d detailData
		d.cells, d.cellsErr = a.loadCells(ctx, snap, e, memberScope)
		d.doc, d.docLang, d.docErr = a.loadDoc(ctx, snap, e, v.Lang)
		v.Visit = e.Name
		v.Body = c.extHTML(e, d)
	case strings.HasPrefix(path, "/pkg/"):
		pkg := path[len("/pkg/"):]
		v.SSR = "pkg"
		members := packageMembers(snap, pkg)
		if len(members) == 0 {
			v.Body = c.notFoundHTML(pkg)
			return
		}
		lead := packageLead(snap, members)
		var d detailData
		d.cells, d.cellsErr = a.loadCells(ctx, snap, lead, familyScope)
		d.files, d.filesErr = a.loadFiles(ctx, snap, lead)
		d.changelog = a.loadChangelog(ctx, snap, lead)
		v.Visit = lead.Name
		v.Body = c.pkgHTML(pkg, members, lead, d)
	}
}

// packageMembers lists the extensions a package delivers in browse order.
func packageMembers(snap *Snapshot, pkg string) []*Ext {
	var members []*Ext
	for _, e := range snap.Exts {
		if e.Pkg == pkg {
			members = append(members, e)
		}
	}
	return members
}

func packageLead(snap *Snapshot, members []*Ext) *Ext {
	if len(members) == 0 {
		return nil
	}
	if leadName := members[0].LeadExt; leadName != "" {
		if lead := snap.ByName[leadName]; lead != nil {
			return lead
		}
	}
	for _, member := range members {
		if member.Name == member.LeadExt {
			return member
		}
	}
	return members[0]
}

func (a *api) loadCells(ctx context.Context, snap *Snapshot, e *Ext, scope detailScope) ([]MatrixCell, error) {
	key, load := a.matrixSource(snap, e, scope)
	var out struct {
		Cells []MatrixCell `json:"cells"`
	}
	err := a.decodeCached(ctx, key, load, &out)
	return out.Cells, err
}

func (a *api) loadFiles(ctx context.Context, snap *Snapshot, e *Ext) ([]FileRow, error) {
	key, load := a.filesSource(snap, e, familyScope, 0, "")
	var out struct {
		Files []FileRow `json:"files"`
	}
	err := a.decodeCached(ctx, key, load, &out)
	return out.Files, err
}

// loadChangelog returns the package history; a failure only hides the section.
func (a *api) loadChangelog(ctx context.Context, snap *Snapshot, e *Ext) []ChangelogRow {
	key, load := a.changelogSource(snap, e, familyScope)
	var out struct {
		Entries []ChangelogRow `json:"entries"`
	}
	if err := a.decodeCached(ctx, key, load, &out); err != nil {
		return nil
	}
	return out.Entries
}

// loadDoc returns the usage manual in the page language, falling back to the
// other language when only that one exists.
func (a *api) loadDoc(ctx context.Context, snap *Snapshot, e *Ext, lang string) (string, string, error) {
	order := []string{"en", "zh"}
	if lang == "zh" {
		order = []string{"zh", "en"}
	}
	for _, l := range order {
		if (l == "en" && !e.HasEnDoc) || (l == "zh" && !e.HasZhDoc) {
			continue
		}
		key, load := a.docSource(snap, e, l)
		var out struct {
			Content string `json:"content"`
		}
		err := a.decodeCached(ctx, key, load, &out)
		var nf errNotFound
		if errors.As(err, &nf) {
			continue
		}
		return out.Content, l, err
	}
	return "", "", nil
}

func (a *api) decodeCached(ctx context.Context, key string, load loader, out any) error {
	body, err := a.cachedBytes(ctx, key, load)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, out)
}

/* ---------------- shared hero & table fragments ---------------- */

func (c rc) labeledBadge(label, href, value, hue string) string {
	cls := "badge lbl"
	if hue != "" {
		cls += " hued"
	}
	s := `<a class="` + cls + `" `
	if hue != "" {
		s += hueVar(hue) + " "
	}
	return s + `href="` + esc(href) + `"><span class="bk">` + label + c.colon() + `</span><span class="bv">` + esc(value) + `</span></a>`
}

func (c rc) heroDimBadgesHTML(e *Ext) string {
	s := `<a class="badge cat lbl" href="` + c.catHref(e.Category) + `" ` + catVar(e.Category) + ` data-tip="` + esc(c.catName(e.Category)) + `">` +
		`<span class="bk">` + c.t("spec.category") + c.colon() + `</span><span class="bv">` + esc(e.Category) + `</span></a>`
	if lic := licenseOf(e); lic != "Unknown" {
		s += c.labeledBadge(c.t("spec.license"), c.u("/license/"+encodeURIComponent(lic)), lic, licenseHue(lic))
	}
	if e.Lang != "" {
		s += c.labeledBadge(c.t("spec.language"), c.u("/lang/"+encodeURIComponent(e.Lang)), e.Lang, langHue(e.Lang))
	}
	return s
}

var (
	githubRe       = regexp.MustCompile(`(?i)github\.com`)
	githubPrefixRe = regexp.MustCompile(`(?i)^https?://(www\.)?github\.com/`)
	schemeRe       = regexp.MustCompile(`^https?://`)
)

// bareURL drops the scheme and a trailing slash for display.
func bareURL(u string) string { return strings.TrimSuffix(schemeRe.ReplaceAllString(u, ""), "/") }

func (c rc) ghCardHTML(e *Ext, fallbackName string) string {
	link := mdSafeURL(firstNonEmpty(e.RepoURL, e.HomeURL, e.URL))
	if link == "" {
		return ""
	}
	isGH := githubRe.MatchString(link)
	name := fallbackName
	if isGH {
		name = strings.TrimRight(githubPrefixRe.ReplaceAllString(link, ""), "/")
	}
	stat := func(icon string, value *int, label string) string {
		return `<span data-tip="` + label + `">` + icon + `<b>` + fmtNum(value) + `</b></span>`
	}
	sub := `<span class="gh-stats gh-url">` + esc(bareURL(link)) + `</span>`
	logo := iconLinkLarge
	if isGH {
		sub = `<span class="gh-stats">` + stat(iconStar, e.Stars, "Star") + stat(iconFork, e.Forks, "Fork") + stat(iconEye, e.Watchers, "Watch") + `</span>`
		logo = ghSVGLarge
	}
	return `<a class="gh-card" href="` + esc(link) + `" target="_blank" rel="noopener">` +
		`<span class="gh-logo">` + logo + `</span>` +
		`<span class="gh-main"><b class="gh-name">` + esc(name) + `</b>` + sub + `</span>` +
		`<i class="gh-out">` + iconOut + `</i></a>`
}

func (c rc) heroDatesHTML(e *Ext) string {
	var rows strings.Builder
	for _, row := range [][2]string{
		{c.bi("Repo Created", "仓库创建"), e.RepoCreatedAt},
		{c.bi("Last Release", "最近发布"), e.LastRelease},
		{c.bi("Last Commit", "最近提交"), e.LastCommit},
		{c.bi("Last Modified", "最近更新"), e.LastActive},
	} {
		if row[1] != "" {
			rows.WriteString(`<div><dt>` + row[0] + `</dt><dd>` + esc(firstRunes(row[1], 10)) + `</dd></div>`)
		}
	}
	if rows.Len() == 0 {
		return ""
	}
	return `<dl class="hero-dates">` + rows.String() + `</dl>`
}

// firstRunes mirrors String.prototype.slice(0, n) for ASCII-dominant values.
func firstRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

func (c rc) heroSideMainHTML(e *Ext, fallbackName string) string {
	return c.ghCardHTML(e, fallbackName) + c.heroDatesHTML(e)
}

func (c rc) heroLinkBadgesHTML(e *Ext) string {
	var b strings.Builder
	for i, tag := range e.Tags {
		if i == 10 {
			break
		}
		b.WriteString(`<a class="tg hero-tag" href="` + c.u("/?tag="+encodeURIComponent(tag)) + `">` + esc(tag) + `</a>`)
	}
	return b.String()
}

func (c rc) boolHTML(v bool) string {
	if v {
		return `<span class="bool yes">✓ ` + c.bi("yes", "是") + `</span>`
	}
	return `<span class="bool no">— ` + c.bi("no", "否") + `</span>`
}

func (c rc) pgBadgesHTML(values []PGMajor) string {
	pgs := slices.Clone(values)
	slices.SortFunc(pgs, func(a, b PGMajor) int { return comparePG(b, a) })
	if len(pgs) == 0 {
		return "—"
	}
	var b strings.Builder
	b.WriteString(`<span class="pg-badges">`)
	for _, pg := range pgs {
		p := string(pg)
		b.WriteString(`<a href="` + c.u("/pg/"+p) + `">PG` + p + `</a>`)
	}
	return b.String() + `</span>`
}

func (c rc) pgMajorsCellHTML(supported []int) string {
	var b strings.Builder
	b.WriteString(`<span class="pgm-cell">`)
	for _, pg := range c.snap.PGs {
		state := "off"
		if slices.Contains(supported, pg) {
			state = "on"
		}
		p := strconv.Itoa(pg)
		b.WriteString(`<a class="pgm ` + state + `" href="` + c.u("/pg/"+p) + `">` + p + `</a>`)
	}
	return b.String() + `</span>`
}

func (c rc) depsCellHTML(values []string, linked bool) string {
	if len(values) == 0 {
		return "—"
	}
	list := make([]string, len(values))
	for i, v := range values {
		if linked && c.snap.ByName[v] != nil {
			list[i] = `<a href="` + c.extHref(v) + `">` + esc(v) + `</a>`
		} else {
			list[i] = esc(v)
		}
	}
	sep := ", "
	if len(list) >= 2 {
		sep = "<br>"
	}
	return strings.Join(list, sep)
}

func (c rc) repoCellHTML(repo string) string {
	if repo == "" || repo == "n/a" {
		return "—"
	}
	upper := strings.ToUpper(repo)
	return hueTag(c.u("/repo/"+encodeURIComponent(upper)), upper, repoHue(upper), false)
}

// buildCellHTML renders a recipe flag; recipe < 0 means "not applicable".
func (c rc) buildCellHTML(recipe int) string {
	switch {
	case recipe < 0:
		return "—"
	case recipe > 0:
		return `<span class="bool yes">✓ ` + c.bi("Yes", "支持") + `</span>`
	}
	return `<span class="bool no">— ` + c.bi("Miss", "暂无") + `</span>`
}

func flag(b bool) int {
	if b {
		return 1
	}
	return 0
}

/* ---------------- install & build ---------------- */

var (
	shellWordRe  = regexp.MustCompile(`^[A-Za-z0-9_.+:*$-]+$`)
	whitespaceRe = regexp.MustCompile(`\s+`)
)

func shellWord(v string) string {
	if shellWordRe.MatchString(v) {
		return v
	}
	return shellArg(v)
}

// alignComments lays out "command;  # note" rows with aligned comments.
func alignComments(rows [][2]string) string {
	w := 0
	for _, r := range rows {
		w = max(w, len(r[0]))
	}
	lines := make([]string, len(rows))
	for i, r := range rows {
		cmd := r[0] + ";"
		lines[i] = cmd + strings.Repeat(" ", max(0, w+4-len(cmd))) + "# " + r[1]
	}
	return strings.Join(lines, "\n")
}

// activeMajors keeps the active PostgreSQL majors of list, deduplicated and descending.
func (c rc) activeMajors(lists ...[]int) []int {
	var out []int
	for _, list := range lists {
		for _, pg := range list {
			if !slices.Contains(out, pg) && (len(c.snap.PGs) == 0 || slices.Contains(c.snap.PGs, pg)) {
				out = append(out, pg)
			}
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(out)))
	return out
}

func (c rc) packageTabsHTML(e *Ext, fallbackPkg string) string {
	pkgName := firstNonEmpty(e.Pkg, fallbackPkg, e.Name)
	pigRows := [][2]string{{"pig install " + shellWord(pkgName), c.bi("for the active PG major", "为当前活跃 PG 大版本安装")}}
	for _, pg := range c.activeMajors(e.RPMPG, e.DEBPG) {
		p := strconv.Itoa(pg)
		pigRows = append(pigRows, [2]string{"pig install " + shellWord(pkgName) + " -v " + p, c.bi("install for PG ", "为 PG ") + p + c.bi("", " 安装")})
	}
	patternLines := func(mgr, pattern string, pgs []int, none string) string {
		if pattern == "" || len(pgs) == 0 {
			return "# " + none
		}
		rows := make([][2]string, len(pgs))
		for i, pg := range pgs {
			p := strconv.Itoa(pg)
			words := whitespaceRe.Split(strings.ReplaceAll(pattern, "$v", p), -1)
			for j, w := range words {
				words[j] = shellWord(w)
			}
			rows[i] = [2]string{mgr + " " + strings.Join(words, " "), "PG " + p}
		}
		return alignComments(rows)
	}
	aptText := patternLines("sudo apt install", e.DEBPkg, c.activeMajors(e.DEBPG), c.bi("no DEB package is recorded for this extension", "该扩展没有 DEB 软件包记录"))
	dnfText := patternLines("sudo dnf install", e.RPMPkg, c.activeMajors(e.RPMPG), c.bi("no RPM package is recorded for this extension", "该扩展没有 RPM 软件包记录"))
	tabs := [][2]string{{"apt", mdCodeHTML("bash", aptText)}, {"dnf", mdCodeHTML("bash", dnfText)}}
	if !e.kernelBundle() {
		tabs = append([][2]string{{"pig", mdCodeHTML("bash", alignComments(pigRows))}}, tabs...)
	}
	var heads, panes strings.Builder
	for i, tab := range tabs {
		idx := strconv.Itoa(i)
		heads.WriteString(`<button role="tab" aria-selected="` + strconv.FormatBool(i == 0) + `" data-itab="` + idx + `">` + esc(tab[0]) + `</button>`)
		hidden := ""
		if i > 0 {
			hidden = " hidden"
		}
		panes.WriteString(`<div data-ipane="` + idx + `"` + hidden + `>` + tab[1] + `</div>`)
	}
	return `<div class="install install-plain"><div class="install-tabs" role="tablist">` + heads.String() + `</div>` + panes.String() + `</div>`
}

func (c rc) upstreamNote(e *Ext) string {
	upstream := mdSafeURL(firstNonEmpty(e.RepoURL, e.DocURL, e.URL))
	if upstream == "" {
		return ""
	}
	return ` <a href="` + esc(upstream) + `" target="_blank" rel="noopener">` + esc(schemeRe.ReplaceAllString(upstream, "")) + ` ↗</a>`
}

func (c rc) bundleInstallHTML(e *Ext) string {
	return `<p>` + c.bi("Install the PolarDB 17 kernel package, then connect to a database running that kernel.", "安装 PolarDB 17 内核包，然后连接到由该内核运行的数据库。") + `</p>` + c.packageTabsHTML(e, e.Pkg)
}

func (c rc) installHTML(e *Ext) string {
	cascade := ""
	if len(e.Requires) > 0 {
		cascade = " CASCADE"
	}
	createSQL := ""
	if e.NeedDDL {
		prefix := "CREATE EXTENSION "
		if e.kernelBundle() {
			// Some components are already installed by PolarDB initdb.
			prefix += "IF NOT EXISTS "
		}
		createSQL = prefix + sqlIdent(e.Name) + cascade + ";"
	}
	libs := e.PreloadLibs
	if len(libs) == 0 {
		libs = e.Libs
	}
	if len(libs) == 0 {
		libs = []string{e.Name}
	}
	pgdgOnly := strings.ToUpper(e.Repo) == "PGDG" && strings.ToUpper(e.RPMRepo) != "PIGSTY" && strings.ToUpper(e.DEBRepo) != "PIGSTY"
	repoCmd := ""
	if !e.Contrib && (e.Packaged || e.kernelBundle()) {
		repoCmd = "pig repo add pgsql -u"
		if pgdgOnly {
			repoCmd = "pig repo add pgdg -u"
		}
	}
	sharedPreload := e.NeedLoad && e.Kind == "preload"

	var packageBody, repoBody, loadBody, enableBody string
	switch {
	case e.Contrib:
		packageBody = `<p>` + c.bi("Included with the matching PostgreSQL contrib/server packages — no separate extension package is required.", "随对应版本的 PostgreSQL contrib / 服务端软件包一并交付，无需安装单独的扩展软件包。") + `</p>`
	case e.kernelBundle():
		packageBody = c.bundleInstallHTML(e)
	case e.Packaged:
		packageBody = c.packageTabsHTML(e, firstNonEmpty(e.Pkg, e.Name))
	default:
		packageBody = `<p>` + c.bi("No public binary package is recorded. Follow the upstream build or provider instructions.", "没有公开二进制软件包记录，请遵循上游构建或服务商说明。") + c.upstreamNote(e) + `</p>`
	}
	switch {
	case e.Contrib:
		repoBody = `<p>` + c.bi("Bundled with the matching PostgreSQL distribution; no separate repository setup is required.", "随对应 PostgreSQL 发行包交付，无需单独配置扩展仓库。") + `</p>`
	case repoCmd != "":
		repoBody = `<p>` + c.bi("Enable and refresh the repository selected by the catalog before installing.", "安装前启用并刷新目录所选的软件仓库。") + `</p>` + mdCodeHTML("bash", repoCmd)
	default:
		repoBody = `<p>` + c.bi("No public package repository is recorded. Use the build manual and upstream source instead.", "没有公开软件仓库记录，请改用构建手册与上游源码。") + `</p>`
	}
	switch {
	case sharedPreload:
		loadBody = `<p>` + c.bi("Append these libraries to the existing setting, then restart PostgreSQL. Do not overwrite other preload entries.", "将下列库追加到现有配置并重启 PostgreSQL；不要覆盖已有预加载项。") + `</p>` +
			mdCodeHTML("postgresql.conf", "shared_preload_libraries = '"+strings.Join(libs, ", ")+"'")
	case e.NeedLoad:
		loadBody = `<p>` + c.bi("An explicit loading or enablement step is required. Follow the ", "需要显式加载或启用。请参考") +
			`<a href="#ext-usage">` + c.t("ext.docs") + `</a>` +
			c.bi(" guide for the exact configuration and restart requirements.", "文档中的具体配置与重启要求。") + `</p>`
	default:
		loadBody = `<p class="step-done">✓ ` + c.t("ext.noload") + `</p>`
	}
	if createSQL != "" {
		lede := c.bi("Create the SQL objects in each target database.", "在每一个目标数据库中创建扩展 SQL 对象。")
		if len(e.Requires) > 0 {
			lede = c.bi("CASCADE also creates declared extension dependencies: ", "CASCADE 会同时创建声明的扩展依赖：") + `<code>` + esc(strings.Join(e.Requires, ", ")) + `</code>`
		}
		enableBody = `<p>` + lede + `</p>` + mdCodeHTML("sql", createSQL)
	} else {
		enableBody = `<p class="step-done">✓ ` + c.t("ext.noddl") + `</p>`
	}
	return `<div class="install-steps">` +
		`<section class="install-step"><h3>` + c.t("ext.step.repo") + `</h3>` + repoBody + `</section>` +
		`<section class="install-step package-step"><h3>` + c.t("ext.step.package") + `</h3>` + packageBody + `</section>` +
		`<section class="install-step"><h3>` + c.t("ext.step.load") + `</h3>` + loadBody + `</section>` +
		`<section class="install-step"><h3>` + c.t("ext.step.enable") + `</h3>` + enableBody + `</section></div>`
}

// sourceArchiveURL mirrors sourceArchiveURL() in detail.js.
func (c rc) sourceArchiveURL(source string) string {
	if schemeRe.MatchString(strings.ToLower(source)) {
		return source
	}
	parts := strings.Split(strings.TrimLeft(source, "/"), "/")
	for i, p := range parts {
		parts[i] = encodeURIComponent(p)
	}
	return c.bi("https://repo.pigsty.io/ext/src/", "https://repo.pigsty.cc/ext/src/") + strings.Join(parts, "/")
}

var (
	buildNameRe  = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.+-]*$`)
	pgrxNumberRe = regexp.MustCompile(`^\d+(\.\d+)*$`)
)

func (c rc) buildHTML(e *Ext) string {
	if e.Contrib {
		return `<div class="build-note contrib"><b>PostgreSQL contrib</b><p>` + c.t("ext.contribbuild") + `</p>` + c.pgBadgesHTML(e.PG) + `</div>`
	}
	var types []string
	if e.RPMBuild {
		types = append(types, "RPM")
	}
	if e.DEBBuild {
		types = append(types, "DEB")
	}
	var sources []string
	for _, s := range strings.Fields(e.Tarball) {
		if !slices.Contains(sources, s) {
			sources = append(sources, s)
		}
	}
	var links []string
	if upstream := mdSafeURL(firstNonEmpty(e.RepoURL, e.URL)); upstream != "" {
		links = append(links, `<a href="`+esc(upstream)+`" target="_blank" rel="noopener"><span>`+c.bi("Upstream source", "上游源码")+`</span><b>`+esc(schemeRe.ReplaceAllString(upstream, ""))+` ↗</b></a>`)
	}
	for _, source := range sources {
		file := source[strings.LastIndex(source, "/")+1:]
		links = append(links, `<a href="`+esc(c.sourceArchiveURL(source))+`" target="_blank" rel="noopener"><span>`+c.t("ext.sourcearchive")+`</span><b>`+esc(file)+` ↓</b></a>`)
	}
	if docs := mdSafeURL(e.DocURL); docs != "" {
		links = append(links, `<a href="`+esc(docs)+`" target="_blank" rel="noopener"><span>`+c.bi("Upstream build docs", "上游构建文档")+`</span><b>`+esc(schemeRe.ReplaceAllString(docs, ""))+` ↗</b></a>`)
	}
	var guide string
	if len(types) > 0 {
		name := firstNonEmpty(e.Pkg, e.Name)
		if e.kernelBundle() {
			name = "polardb"
		}
		pkg := name
		if !buildNameRe.MatchString(name) {
			pkg = shellArg(name)
		}
		setup := []string{"pgext env repo", "pgext env tool", "pgext env spec"}
		pgrxNote := ""
		if e.PGRXVer != "" {
			setup = append(setup, "pgext env rust")
			if pgrxNumberRe.MatchString(e.PGRXVer) {
				setup = append(setup, "pgext env pgrx --pgrx "+e.PGRXVer)
			}
			pgrxNote = `<p>pgrx · <code>` + esc(e.PGRXVer) + `</code> — ` + c.bi("use the toolchain required by the recipe.", "使用配方要求的工具链。") + `</p>`
		}
		guide = `<div class="build-recipe"><p>` + c.t("ext.buildrecipe", "types", `<b>`+strings.Join(types, " / ")+`</b>`) + `</p>` +
			`<p>` + c.bi("Prepare the builder once (system packages require root or sudo):", "首次准备构建环境（系统包操作需要 root 或 sudo）：") + `</p>` +
			mdCodeHTML("bash", strings.Join(setup, "\n")) + pgrxNote +
			`<p>` + c.bi("Preview, then run get → dep → mak:", "先预览，再执行 get → dep → mak：") + `</p>` +
			mdCodeHTML("bash", "pgext pkg "+pkg+" --plan\npgext pkg "+pkg) +
			`<p>` + c.bi("Targets come from the recipe and installed PostgreSQL versions. Select majors with <code>--pg</code>; published RPM/DEB coverage does not constrain source builds. Packages and debug files are written under <code>~/ext/pkg/</code>, with logs and manifests under <code>~/ext/log/</code>.",
			"构建目标由配方与已安装的 PostgreSQL 版本决定，可用 <code>--pg</code> 指定；已发布 RPM/DEB 的覆盖范围不限制源码构建。软件包与调试文件输出至 <code>~/ext/pkg/</code>，日志与清单位于 <code>~/ext/log/</code>。") + `</p>` +
			`<p><a href="https://github.com/pgsty/pgext/blob/v1.9.1/docs/build-workflow.md" target="_blank" rel="noopener">` + c.bi("PGEXT build workflow", "PGEXT 构建指南") + ` ↗</a></p></div>`
	} else {
		badge := ""
		if e.PGRXVer != "" {
			badge = `<span class="badge">pgrx · ` + esc(e.PGRXVer) + `</span>`
		}
		guide = `<div class="build-note"><b>` + c.bi("Upstream build", "上游构建") + `</b><p>` + c.t("ext.buildnone") + `</p>` + badge + `</div>`
	}
	if len(links) > 0 {
		return `<div class="source-cards">` + strings.Join(links, "") + `</div>` + guide
	}
	return guide
}

/* ---------------- matrices, files & metadata ---------------- */

// fullMatrixHTML renders one package's pg × os availability; pkg is non-empty
// on package pages, where the summary line is omitted.
func (c rc) fullMatrixHTML(cells []MatrixCell, e *Ext, pkg string) string {
	byKey := map[string]MatrixCell{}
	for _, cell := range cells {
		byKey[cell.OS+"|"+strconv.Itoa(cell.PG)] = cell
	}
	famOf := func(os string) string {
		switch {
		case strings.HasPrefix(os, "el"):
			return "EL"
		case strings.HasPrefix(os, "d"):
			return "Debian"
		}
		return "Ubuntu"
	}
	var ths strings.Builder
	for _, pg := range c.snap.PGs {
		p := strconv.Itoa(pg)
		ths.WriteString(`<th><a href="` + c.u("/pg/"+p) + `">PG ` + p + `</a></th>`)
	}
	var pgdg, pigsty, miss, na int
	var rows strings.Builder
	prevFam := ""
	for _, os := range c.snap.OSs {
		fam := famOf(os)
		famStart := fam != prevFam
		prevFam = fam
		osname, arch, _ := strings.Cut(os, ".")
		cls := "arch-x86"
		if arch == "aarch64" || arch == "arm64" {
			cls = "arch-arm"
		}
		if famStart {
			cls += " fam-start"
		}
		rows.WriteString(`<tr class="` + cls + `"><td class="oslab"><a href="` + c.u("/os/"+encodeURIComponent(os)) + `"><b>` + esc(osname) +
			`</b><span class="oslab-dot">.</span><span class="oslab-arch">` + esc(arch) + `</span></a></td>`)
		for _, pg := range c.snap.PGs {
			cell, ok := byKey[os+"|"+strconv.Itoa(pg)]
			switch {
			case ok && cell.State == "MISS":
				miss++
				rows.WriteString(`<td><span class="cellv st-miss">MISS</span></td>`)
			case ok && cell.State == "AVAIL":
				org := strings.ToLower(cell.Org)
				orgCls := "org-other"
				switch org {
				case "pgdg":
					orgCls = "org-pgdg"
					pgdg++
				case "pigsty":
					orgCls = "org-pigsty"
					pigsty++
				default:
					pigsty++
				}
				target := ` data-target-ext="` + esc(e.Name) + `"`
				if pkg != "" {
					target = ` data-target-pkg="` + esc(pkg) + `"`
				}
				label := strings.ToUpper(firstNonEmpty(cell.Org, "✓"))
				rows.WriteString(`<td><button class="cellv ` + orgCls + `"` + target + ` data-tip="` + esc(cell.Name) + ` · ` + strconv.Itoa(cell.Count) + ` builds">` +
					esc(label) + ` ` + esc(cell.Version) + `</button></td>`)
			default:
				na++
				rows.WriteString(`<td><span class="cellv st-na">N/A</span></td>`)
			}
		}
		rows.WriteString(`</tr>`)
	}
	summary := ""
	if pkg == "" {
		total, avail := fmtInt(len(c.snap.PGs)*len(c.snap.OSs)), fmtInt(pgdg+pigsty)
		pkgLink := `<a href="` + c.projectHref(e) + `#pkg-packages">` + c.bi("Package: ", "软件包：") + esc(e.Pkg) + `</a>`
		summary = `<p class="mx-summary">` +
			c.bi(`<b>`+avail+`</b> of <b>`+total+`</b> build targets carry a binary — see the full artifacts at `,
				`共有 <b>`+avail+`</b> / <b>`+total+`</b> 个构建组合可用，完整制品信息请参考 `) + pkgLink + `</p>`
	}
	chip := func(cls, label, key string, n int) string {
		return `<span><span class="cellv ` + cls + `">` + label + `</span> ` + c.t(key) + ` <b>` + fmtInt(n) + `</b></span>`
	}
	legend := `<div class="mx-legend">` + chip("org-pgdg", "PGDG", "mx.legend.pgdg", pgdg) + chip("org-pigsty", "PIGSTY", "mx.legend.pigsty", pigsty) +
		chip("st-miss", "MISS", "mx.legend.miss", miss) + chip("st-na", "N/A", "mx.legend.na", na) + `</div>`
	return summary + `<div class="matrix-scroll"><table class="fmx"><thead><tr><th class="corner">OS / PG</th>` + ths.String() + `</tr></thead><tbody>` +
		rows.String() + `</tbody></table></div>` + legend
}

func (c rc) matrixSectionHTML(cells []MatrixCell, err error, e *Ext, pkg string) string {
	switch {
	case err != nil:
		return c.hydrateErr(err)
	case len(cells) == 0:
		return `<p class="empty-note">` + c.t("files.none") + `</p>`
	}
	return c.fullMatrixHTML(cells, e, pkg)
}

func (c rc) filesHTML(files []FileRow) string {
	if len(files) == 0 {
		return `<p class="empty-note">` + c.t("files.none") + `</p>`
	}
	osIdx := func(os string) int {
		if i := slices.Index(c.snap.OSs, os); i >= 0 {
			return i
		}
		return 99
	}
	var pgs []int
	for _, f := range files {
		if !slices.Contains(pgs, f.PG) {
			pgs = append(pgs, f.PG)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(pgs)))
	var tabs, panes strings.Builder
	for i, pg := range pgs {
		p := strconv.Itoa(pg)
		tabs.WriteString(`<button data-ftab="` + p + `" aria-selected="` + strconv.FormatBool(i == 0) + `">PG ` + p + `</button>`)
		var rows []FileRow
		for _, f := range files {
			if f.PG == pg {
				rows = append(rows, f)
			}
		}
		// Keep the server's newest-first version order within a target.
		sort.SliceStable(rows, func(a, b int) bool {
			if ia, ib := osIdx(rows[a].OS), osIdx(rows[b].OS); ia != ib {
				return ia < ib
			}
			return rows[a].Name < rows[b].Name
		})
		seen := map[string]bool{}
		older := 0
		var trs strings.Builder
		for _, x := range rows {
			key := x.OS + "|" + x.Name
			latest := !seen[key]
			seen[key] = true
			if latest {
				trs.WriteString(`<tr>`)
			} else {
				older++
				trs.WriteString(`<tr class="older">`)
			}
			org := firstNonEmpty(x.Org, x.Repo)
			orgCell := "—"
			if org != "" {
				orgCell = `<a href="` + c.u("/repo/"+encodeURIComponent(strings.ToUpper(org))) + `">` + esc(org) + `</a>`
			}
			sha := "—"
			if x.SHA256 != "" {
				sha = `<button data-copy="` + esc(x.SHA256) + `" data-tip="` + esc(x.SHA256) + `">` + esc(firstRunes(x.SHA256, 10)) + `…</button>`
			}
			trs.WriteString(`<td class="f-os"><a href="` + c.u("/os/"+encodeURIComponent(x.OS)) + `">` + esc(x.OS) + `</a></td>` +
				`<td>` + esc(x.Name) + `</td><td>` + esc(x.Ver) + `</td><td class="f-org">` + orgCell + `</td>` +
				`<td class="f-size">` + fmtSize(x.Size) + `</td><td class="f-sha">` + sha + `</td>` +
				`<td class="f-file"><a href="` + esc(x.URL) + `" target="_blank" rel="noopener" data-tip="` + esc(x.File) + `">` + esc(x.File) + `</a></td></tr>`)
		}
		count := c.t("files.count", "n", strconv.Itoa(len(rows)), "pg", p)
		foot := `<div class="files-foot"><span class="files-note">` + count + `</span></div>`
		if older > 0 {
			foot = `<div class="files-foot"><button class="chip" data-fall>` + c.t("files.showall", "n", strconv.Itoa(len(rows))) + `</button>` +
				`<span class="files-note">` + count + `</span></div>`
		}
		hidden := ""
		if i > 0 {
			hidden = " hidden"
		}
		panes.WriteString(`<div class="files-wrap" data-fpane="` + p + `"` + hidden + `>` +
			`<div class="files"><div class="rows-scroll"><table><thead><tr>` +
			`<th>` + c.t("files.os") + `</th><th>` + c.t("files.pkg") + `</th><th>` + c.t("files.ver") + `</th>` +
			`<th>` + c.t("files.org") + `</th><th style="text-align:right">` + c.t("files.size") + `</th><th>` + c.t("files.sha") + `</th><th>` + c.t("files.file") + `</th>` +
			`</tr></thead><tbody>` + trs.String() + `</tbody></table></div></div>` + foot + `</div>`)
	}
	return `<div class="file-browser"><div class="files-tabs" role="tablist">` + tabs.String() + `</div>` + panes.String() + `</div>`
}

func (c rc) overviewHTML(e *Ext) string {
	quote := ""
	if e.Comment != "" {
		quote = `<blockquote class="catalog-quote">` + esc(e.Comment) + `</blockquote>`
	}
	return c.metadataHTML(e) + quote
}

// extJSON is the record as GET /api/v1/ext/{name} serves it, indented.
func extJSON(e *Ext) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(e); err != nil {
		return "{}"
	}
	return strings.TrimSuffix(buf.String(), "\n")
}

func (c rc) metadataHTML(e *Ext) string {
	row := func(label, value string, mono bool) string {
		cls := ""
		if mono {
			cls = ` class="mono"`
		}
		return `<div class="meta-row"><dt>` + label + `</dt><dd` + cls + `>` + value + `</dd></div>`
	}
	panel := func(title, body, cls string) string {
		if cls != "" {
			cls = " " + cls
		}
		return `<section class="meta-panel` + cls + `"><h3>` + title + `</h3>` + body + `</section>`
	}
	family := ""
	if e.FamilySize > 1 {
		family = " · " + strconv.Itoa(e.FamilySize) + c.bi(" ext", " 扩展")
	}
	lead := firstNonEmpty(e.LeadExt, e.Name)
	kind := ""
	if e.Kind != "" {
		kind = `<span data-tip="` + esc(c.t("type."+e.Kind)) + `">` + esc(e.Kind) + `</span>`
	}
	catalogRows := row("ID", esc(strconv.Itoa(e.ID)), true) +
		row(c.bi("Version", "版本"), esc(e.Version), true) +
		row(c.bi("PG Ver", "PG 版本"), esc(pgRange(e.PG)), true) +
		row(c.bi("Package", "软件包"), `<a href="`+c.projectHref(e)+`">`+esc(e.Pkg)+`</a>`+family, true) +
		row(c.bi("Lead", "主扩展"), `<a href="`+c.extHref(lead)+`">`+esc(lead)+`</a>`, true) +
		row(c.bi("Kind", "形态"), kind, true)
	attrRow := func(en, zh, tipEN, tipZH string, value bool) string {
		return `<div class="meta-row attr-row" data-tip="` + esc(c.bi(tipEN, tipZH)) + `"><dt>` + c.bi(en, zh) + `</dt><dd>` + c.boolHTML(value) + `</dd></div>`
	}
	runtimeRows := attrRow("Has Binary", "带有二进制", "Ships executable command-line tools", "该扩展附带可执行的命令行工具", e.HasBin) +
		attrRow("Has Library", "带有动态库", "Ships a shared library (.so)", "该扩展附带动态链接库（.so 文件）", e.HasLib) +
		attrRow("Explicit Loading", "需显式加载", "Requires LOAD, preload, or another enablement step; see the usage guide", "需要 LOAD、预加载或其他启用步骤，具体方式见用法文档", e.NeedLoad) +
		attrRow("Need CREATE", "用 DDL 创建", "Enabled per database with CREATE EXTENSION", "需执行 CREATE EXTENSION 语句创建后方可使用", e.NeedDDL) +
		attrRow("Need DBSU", "需超级用户", "Only a database superuser can install it", "需要数据库超级用户权限才能安装", !e.Trusted) +
		attrRow("Relocatable", "模式可修改", "Its objects can be installed into a schema of your choice", "扩展对象可以安装到指定的模式（schema）中", e.Relocatable)
	var resources strings.Builder
	shown := 0
	for _, res := range [][2]string{
		{c.bi("Homepage", "主页"), e.HomeURL}, {c.bi("Repository", "仓库"), e.RepoURL}, {c.bi("License", "许可证"), e.LicenseURL},
		{"Control", e.ControlURL}, {c.bi("Docs", "文档"), e.DocURL}, {c.bi("Author", "作者"), e.AuthorURL},
		{"PGXN", e.PGXNURL}, {"Cargo", e.CargoURL},
	} {
		link := mdSafeURL(res[1])
		if link == "" || shown == 6 {
			continue
		}
		shown++
		resources.WriteString(row(res[0], `<a class="res-link" href="`+esc(link)+`" target="_blank" rel="noopener"><span>`+esc(bareURL(link))+`</span>`+iconOut+`</a>`, true))
	}
	for ; shown < 6; shown++ {
		resources.WriteString(`<div class="meta-row"><dt>&nbsp;</dt><dd></dd></div>`)
	}
	record := extJSON(e)
	extra := `<details class="extra-meta"><summary>` + c.t("spec.extra") + `</summary>` +
		`<div class="extra-body"><button class="chip" data-copy="` + esc(record) + `">` + c.bi("copy JSON", "复制 JSON") + `</button>` +
		`<pre>` + esc(record) + `</pre></div></details>`
	return `<div class="metadata-grid tri">` + panel(c.t("ext.catalog"), `<dl>`+catalogRows+`</dl>`, "") +
		panel(c.t("ext.runtime"), `<dl>`+runtimeRows+`</dl>`, "") +
		panel(c.t("ext.projectlinks"), `<dl>`+resources.String()+`</dl>`, "links") + `</div>` + extra
}

func (c rc) versionRow(typ, repo, version string, pgCell, pattern string, deps []string, recipe int, linked bool) string {
	return `<tr><td><b>` + typ + `</b></td><td>` + c.repoCellHTML(repo) + `</td>` +
		`<td class="mono">` + esc(firstNonEmpty(version, "—")) + `</td><td>` + pgCell + `</td><td class="mono">` + esc(firstNonEmpty(pattern, "—")) + `</td>` +
		`<td class="mono r-deps">` + c.depsCellHTML(deps, linked) + `</td><td>` + c.buildCellHTML(recipe) + `</td></tr>`
}

func hasRPM(e *Ext) bool { return e.RPMPkg != "" || e.RPMVer != "" || len(e.RPMPG) > 0 }
func hasDEB(e *Ext) bool { return e.DEBPkg != "" || e.DEBVer != "" || len(e.DEBPG) > 0 }

func (c rc) packageVersionsHTML(e *Ext) string {
	rows := c.versionRow("EXT", e.Repo, e.Version, c.pgBadgesHTML(e.PG), e.Pkg, e.Requires, -1, true)
	if !e.Contrib && hasRPM(e) {
		rows += c.versionRow("RPM", e.RPMRepo, e.RPMVer, c.pgMajorsCellHTML(e.RPMPG), e.RPMPkg, e.RPMDeps, flag(e.RPMBuild), false)
	}
	if !e.Contrib && hasDEB(e) {
		rows += c.versionRow("DEB", e.DEBRepo, e.DEBVer, c.pgMajorsCellHTML(e.DEBPG), e.DEBPkg, e.DEBDeps, flag(e.DEBBuild), false)
	}
	return `<div class="version-table"><div class="rows-scroll"><table><thead><tr><th>` + c.bi("type", "类型") + `</th><th>` + c.bi("repo", "仓库") +
		`</th><th>` + c.bi("version", "版本") + `</th><th>` + c.bi("pg major versions", "PG 大版本") + `</th><th>` + c.bi("package pattern", "包名模式") + `</th><th>` + c.bi("dependencies", "依赖") +
		`</th><th>` + c.bi("build", "构建") + `</th></tr></thead><tbody>` + rows + `</tbody></table></div></div>`
}

func (c rc) pkgDefinitionsHTML(e *Ext) string {
	if e.Contrib {
		return `<p class="empty-note">` + c.t("ext.contribbuild") + `</p>`
	}
	rows := ""
	if hasRPM(e) {
		rows += c.versionRow("RPM", e.RPMRepo, e.RPMVer, c.pgMajorsCellHTML(e.RPMPG), e.RPMPkg, e.RPMDeps, flag(e.RPMBuild), false)
	}
	if hasDEB(e) {
		rows += c.versionRow("DEB", e.DEBRepo, e.DEBVer, c.pgMajorsCellHTML(e.DEBPG), e.DEBPkg, e.DEBDeps, flag(e.DEBBuild), false)
	}
	if rows == "" {
		return `<p class="empty-note">` + c.bi("No prebuilt binary package is available for this extension yet.", "该扩展尚未提供已构建的二进制软件包。") + `</p>`
	}
	return `<div class="version-table pkg-definitions"><div class="rows-scroll"><table><thead><tr><th>` + c.bi("type", "类型") + `</th><th>` + c.bi("repo", "仓库") +
		`</th><th>` + c.bi("version", "版本") + `</th><th>` + c.bi("pg major versions", "PG 大版本") + `</th><th>` + c.bi("package / source", "包名 / 源码") + `</th><th>` + c.bi("system dependencies", "系统依赖") +
		`</th><th>` + c.bi("build", "构建") + `</th></tr></thead><tbody>` + rows + `</tbody></table></div></div>`
}

func (c rc) depGraphHTML(e *Ext) string {
	box := func(name string) string {
		attrs := ""
		if x := c.snap.ByName[name]; x != nil {
			attrs = catVar(x.Category) + ` data-hover-ext="` + esc(x.Name) + `" `
		}
		return `<a class="dep-item" ` + attrs + `href="` + c.extHref(name) + `">` + esc(name) + `</a>`
	}
	col := func(names []string, kind string) string {
		if len(names) == 0 {
			key := "dep.nodown"
			if kind == "up" {
				key = "dep.noup"
			}
			return `<div class="dep-none">` + c.t(key) + `</div>`
		}
		var b strings.Builder
		b.WriteString(`<div class="dep-col dep-` + kind + `">`)
		for i, name := range names {
			if i == 12 {
				b.WriteString(`<span class="dep-item dep-more">+` + strconv.Itoa(len(names)-12) + `</span>`)
				break
			}
			b.WriteString(box(name))
		}
		return b.String() + `</div>`
	}
	cls := "dep-graph"
	if len(e.Requires) > 0 {
		cls += " has-up"
	}
	if len(e.RequiredBy) > 0 {
		cls += " has-down"
	}
	return `<h3 class="section-subhead">` + c.t("ext.deps") + `</h3>` +
		`<div class="` + cls + `">` +
		`<span class="dep-cap dep-cap-up">` + c.bi("Upstream", "上游 Upstream") + `</span>` +
		`<span class="dep-cap dep-cap-down">` + c.bi("Downstream", "下游 Downstream") + `</span>` +
		col(e.Requires, "up") +
		`<div class="dep-mid"><span class="dep-self" ` + catVar(e.Category) + `>` + esc(e.Name) + `</span></div>` +
		col(e.RequiredBy, "down") + `</div>`
}

func (c rc) seeAlsoHTML(e *Ext) string {
	if len(e.SeeAlso) == 0 {
		return ""
	}
	var cards strings.Builder
	for _, name := range e.SeeAlso {
		x := c.snap.ByName[name]
		if x == nil {
			cards.WriteString(`<a href="` + c.extHref(name) + `" ><code>` + esc(name) + `</code><span>` + esc(c.bi("catalog reference", "目录引用")) + `</span></a>`)
			continue
		}
		cards.WriteString(`<a href="` + c.extHref(name) + `" ` + catVar(x.Category) + ` data-hover-ext="` + esc(x.Name) + `"><code>` + esc(name) + `</code>` +
			`<span>` + esc(c.desc(x)) + `</span><small>` + esc(x.Category) + ` · ` + esc(x.Kind) + `</small></a>`)
	}
	return `<h3 class="section-subhead">See Also</h3><div class="relation-grid">` + cards.String() + `</div>`
}

// pkgFamilyTableHTML lists a package's extensions, lead first.
func (c rc) pkgFamilyTableHTML(members []*Ext, lead *Ext, family []FamilyMember) string {
	ordered := []*Ext{lead}
	var rest []*Ext
	for _, m := range members {
		if m.Name != lead.Name {
			rest = append(rest, m)
		}
	}
	sort.Slice(rest, func(i, j int) bool { return rest[i].Name < rest[j].Name })
	ordered = append(ordered, rest...)
	byName := map[string]FamilyMember{}
	for _, m := range family {
		byName[m.Name] = m
	}
	var rows strings.Builder
	for _, e := range ordered {
		full := byName[e.Name]
		leadCls := ""
		if len(ordered) > 1 && e.Name == lead.Name {
			leadCls = ` class="lead-row"`
		}
		schemaSep := ", "
		if len(full.Schemas) >= 2 {
			schemaSep = "<br>"
		}
		schemas := make([]string, len(full.Schemas))
		for i, s := range full.Schemas {
			schemas[i] = esc(s)
		}
		requires := ""
		if len(full.Requires) > 0 {
			requires = c.depsCellHTML(full.Requires, true)
		}
		rows.WriteString(`<tr ` + catVar(e.Category) + leadCls + ` data-hover-ext="` + esc(e.Name) + `">` +
			`<td class="r-name"><a href="` + c.extHref(e.Name) + `">` + esc(e.Name) + `</a></td>` +
			`<td class="r-mono r-ver">` + esc(e.Version) + `</td>` +
			`<td class="r-desc">` + esc(c.desc(e)) + `</td>` +
			`<td class="r-attr">` + c.attrChips(e) + `</td>` +
			`<td class="r-mono">` + strings.Join(schemas, schemaSep) + `</td>` +
			`<td class="r-mono r-req">` + requires + `</td></tr>`)
	}
	return `<div class="rows"><div class="rows-scroll"><table class="ext-table family-table"><thead><tr>` +
		`<th>` + c.t("rows.name") + `</th><th>` + c.t("rows.ver") + `</th><th>` + c.t("rows.desc") + `</th>` +
		`<th>` + c.bi("attribute", "属性") + `</th><th>` + c.bi("schemas", "模式") + `</th><th>` + c.bi("requires", "依赖") + `</th>` +
		`</tr></thead><tbody>` + rows.String() + `</tbody></table></div></div>`
}

func (c rc) relationshipHTML(e *Ext, members []*Ext, lead *Ext) string {
	return `<h3 class="section-subhead sp-head"><a class="sp-pkg" href="` + c.projectHref(e) + `">` + esc(e.Pkg) + `</a></h3>` +
		c.pkgFamilyTableHTML(members, lead, e.Family) + c.depGraphHTML(e) + c.seeAlsoHTML(e)
}

func (c rc) packageInstallHTML(pkg string, e *Ext) string {
	guide := `<p class="install-more">` + c.t("ext.installmore") + ` <a href="` + c.extHref(e.Name) + `#ext-install">` +
		esc(e.Name) + ` · ` + c.t("ext.install") + ` →</a></p>`
	switch {
	case e.Contrib:
		return `<p class="empty-note">` + c.bi("Included with the matching PostgreSQL contrib/server packages — no separate extension package is required.",
			"随对应版本的 PostgreSQL contrib / 服务端软件包一并交付，无需安装单独的扩展软件包。") + `</p>` + guide
	case e.kernelBundle():
		return mdCodeHTML("bash", "pig repo add pgsql -u") + c.bundleInstallHTML(e) + guide
	case !e.Packaged:
		return `<p class="empty-note">` + c.bi("No public binary package is recorded. Follow the upstream build or provider instructions.",
			"没有公开二进制软件包记录，请遵循上游构建或服务商说明。") + c.upstreamNote(e) + `</p>` + guide
	}
	return c.packageTabsHTML(e, pkg) + guide
}

func (c rc) changelogHTML(entries []ChangelogRow) string {
	verCell := func(e ChangelogRow) string {
		switch {
		case e.Old != "" && e.New != "" && e.Old != e.New:
			return `<span class="chlog-old">` + esc(e.Old) + `</span><span class="chlog-arrow">→</span><b class="chlog-new">` + esc(e.New) + `</b>`
		case e.Old == "" && e.New != "":
			return `<span class="chlog-tag">` + c.bi("NEW", "新增") + `</span><b class="chlog-new">` + esc(e.New) + `</b>`
		case e.New != "" || e.Old != "":
			return `<span class="chlog-same">` + esc(firstNonEmpty(e.New, e.Old)) + `</span>`
		}
		return `<span class="chlog-old">—</span>`
	}
	var rows strings.Builder
	for _, e := range entries {
		note := firstNonEmpty(e.NoteEn, e.NoteZh)
		if c.zh() {
			note = firstNonEmpty(e.NoteZh, e.NoteEn)
		}
		rows.WriteString(`<tr><td class="mono chlog-ds">` + esc(e.DS) + `</td><td class="mono">` + esc(e.Pkg) + `</td><td class="mono chlog-ver">` + verCell(e) + `</td><td class="chlog-note">` + esc(note) + `</td></tr>`)
	}
	oldest := entries[len(entries)-1]
	return `<p class="section-lede">` + strconv.Itoa(len(entries)) + c.bi(" release entries since ", " 条发布记录，始于 ") + esc(oldest.DS) +
		c.bi(", distilled from the RPM / DEB release notes.", "，摘自 RPM / DEB 仓库发布说明。") + `</p>` +
		`<div class="version-table chlog-table"><div class="rows-scroll"><table><thead><tr>` +
		`<th>` + c.bi("date", "日期") + `</th><th>` + c.bi("package", "软件包") + `</th><th>` + c.bi("version", "版本变更") + `</th><th>` + c.bi("note", "备注") + `</th>` +
		`</tr></thead><tbody>` + rows.String() + `</tbody></table></div></div>`
}

/* ---------------- pages ---------------- */

func (c rc) stateChip(packaged, bundled bool) string {
	if bundled {
		return `<span class="state-chip ok">● ` + c.bi("Kernel package", "内核包随附") + `</span>`
	}
	if packaged {
		return `<span class="state-chip ok">● ` + c.t("state.avail") + `</span>`
	}
	return `<span class="state-chip">○ ` + c.t("state.na") + `</span>`
}

func (c rc) usageHTML(e *Ext, d detailData) string {
	switch {
	case d.docErr != nil:
		return c.hydrateErr(d.docErr)
	case d.doc == "":
		return `<div class="docs-missing">` + c.t("ext.docsnone") + `</div>`
	}
	note := ""
	if c.zh() && d.docLang == "en" {
		note = `<p class="empty-note" style="margin-bottom:12px">` + c.t("ext.doconlyen") + `</p>`
	}
	return note + `<article class="prose usage-prose">` + renderUsage(d.doc, c.lang) + `</article>`
}

func (c rc) extHTML(e *Ext, d detailData) string {
	providerNote, lifecycleNote := "", ""
	installLede := c.t("ext.installlede")
	if e.kernelBundle() {
		installLede = c.bi("Use the native kernel package for PolarDB 17.", "使用 PolarDB 17 的原生内核包。")
	}
	if (e.Kernel != "" || e.Vendor != "") && !e.Packaged && !e.kernelBundle() {
		var who []string
		for _, v := range []string{e.Vendor, e.Kernel} {
			if v != "" {
				who = append(who, v)
			}
		}
		providerNote = `<div class="notice provider">☁ ` + c.t("ext.providerNote", "provider", esc(strings.Join(who, " · "))) + `</div>`
	}
	if slices.Contains([]string{"deprecated", "archived", "abandoned"}, e.Lifecycle) {
		lifecycleNote = `<div class="notice lifecycle">⚠ ` + c.t("ext.lifecycleNote", "state", `<b>`+esc(e.Lifecycle)+`</b>`) + `</div>`
	}
	badges := c.heroDimBadgesHTML(e)
	if e.Lifecycle != "" && e.Lifecycle != "active" {
		badges += c.labeledBadge(c.t("spec.lifecycle"), c.u("/?lifecycle="+encodeURIComponent(e.Lifecycle)), e.Lifecycle, "")
	}
	if e.Kernel != "" {
		badges += `<span class="badge lbl"><span class="bk">` + c.t("spec.kernel") + c.colon() + `</span><span class="bv">` + esc(e.Kernel) + `</span></span>`
	}
	if e.Vendor != "" {
		badges += `<span class="badge lbl"><span class="bk">` + c.t("spec.vendor") + c.colon() + `</span><span class="bv">` + esc(e.Vendor) + `</span></span>`
	}
	version := ""
	if e.Version != "" {
		version = `<span class="ver">v` + esc(e.Version) + `</span>`
	}
	members := packageMembers(c.snap, e.Pkg)
	if len(members) == 0 {
		members = []*Ext{e}
	}
	lead := c.snap.ByName[e.LeadExt]
	if lead == nil {
		lead = members[0]
	}
	toc := c.pageTocHTML([][2]string{
		{"ext-overview", c.t("ext.overview")}, {"ext-relations", c.t("ext.relations")}, {"ext-packages", c.t("ext.veravail")},
		{"ext-build", c.t("ext.build")}, {"ext-install", c.t("ext.install")}, {"ext-usage", c.t("ext.docs")},
	})
	return `<article class="page wrap manual-page ext-page">` +
		`<nav class="crumbs"><a href="` + c.u("/") + `">` + c.t("ext.crumb") + `</a><span class="sep">/</span>` +
		`<a href="` + c.catHref(e.Category) + `" style="color:var(--c-` + esc(e.Category) + `)">` + esc(e.Category) + `</a><span class="sep">/</span>` +
		`<span class="here">` + esc(e.Name) + `</span></nav>` +
		`<header class="detail-hero ext-detail-hero"><div class="ext-hero-grid"><div class="ext-hero-main">` +
		`<div class="detail-kicker-row"><span class="detail-kicker">EXTENSION</span>` + c.stateChip(e.Packaged, e.kernelBundle()) +
		`<span class="hero-visits" id="d-visits" hidden></span></div>` +
		`<div class="ext-head"><h1><a class="title-link" href="` + c.projectHref(e) + `" data-tip="` + esc(c.bi("package · ", "软件包 · ")+e.Pkg) + `">` + esc(e.Name) + `</a></h1>` +
		version + `</div>` +
		`<p class="ext-tagline">` + esc(c.desc(e)) + `</p>` +
		`<div class="badge-row">` + badges + `</div>` +
		`<div class="badge-row" id="d-links">` + c.heroLinkBadgesHTML(e) + `</div>` +
		lifecycleNote + providerNote + `</div>` +
		`<aside class="ext-hero-side" id="d-side-main">` + c.heroSideMainHTML(e, e.Name) + `</aside>` +
		`</div></header>` +
		toc +
		`<section class="section ext-section" id="ext-overview"><h2>` + c.t("ext.overview") + `</h2><div id="d-overview">` + c.overviewHTML(e) + `</div></section>` +
		`<section class="section ext-section" id="ext-relations"><h2>` + c.t("ext.relations") + `</h2><div id="d-deps">` + c.relationshipHTML(e, members, lead) + `</div></section>` +
		`<section class="section ext-section" id="ext-packages"><h2>` + c.t("ext.veravail") + `</h2>` +
		`<div id="d-versions">` + c.packageVersionsHTML(e) + `</div>` +
		`<div id="d-matrix" style="margin-top:12px">` + c.matrixSectionHTML(d.cells, d.cellsErr, e, "") + `</div></section>` +
		`<section class="section ext-section" id="ext-build"><h2>` + c.t("ext.build") + `</h2><div id="d-build">` + c.buildHTML(e) + `</div></section>` +
		`<section class="section ext-section" id="ext-install"><h2>` + c.t("ext.install") + `</h2><p class="section-lede">` + installLede + `</p><div id="d-install">` + c.installHTML(e) + `</div></section>` +
		`<section class="section ext-section" id="ext-usage"><h2>` + c.t("ext.docs") + `</h2><div id="d-doc">` + c.usageHTML(e, d) + `</div></section>` +
		`</article>`
}

func (c rc) pkgHTML(pkg string, members []*Ext, lead *Ext, d detailData) string {
	packaged := false
	native := *lead
	for _, m := range members {
		packaged = packaged || m.Packaged
		if m.RPMPkg == lead.RPMPkg {
			native.RPMPG = c.activeMajors(native.RPMPG, m.RPMPG)
		}
		if m.DEBPkg == lead.DEBPkg {
			native.DEBPG = c.activeMajors(native.DEBPG, m.DEBPG)
		}
	}
	tocItems := [][2]string{
		{"pkg-family", c.t("ext.family")}, {"pkg-packages", c.t("ext.pkgs")},
		{"pkg-downloads", c.t("ext.downloads")}, {"pkg-build", c.t("ext.build")},
		{"pkg-install", c.t("ext.install")},
	}
	changelog := ""
	if len(d.changelog) > 0 {
		tocItems = append(tocItems, [2]string{"pkg-changelog", c.t("ext.changelog")})
		changelog = `<section class="section pkg-section" id="pkg-changelog"><h2>` + c.t("ext.changelog") + `</h2><div id="p-changelog">` + c.changelogHTML(d.changelog) + `</div></section>`
	}
	files := c.filesHTML(d.files)
	if d.filesErr != nil {
		files = c.hydrateErr(d.filesErr)
	}
	version := ""
	if lead.Version != "" {
		version = `<span class="ver">v` + esc(lead.Version) + `</span>`
	}
	return `<article class="page wrap manual-page pkg-page">` +
		`<nav class="crumbs"><a href="` + c.u("/") + `">` + c.t("ext.crumb") + `</a><span class="sep">/</span><a href="` + c.dimHref("package") + `">` + c.bi("packages", "软件包") + `</a><span class="sep">/</span><span class="here">` + esc(pkg) + `</span></nav>` +
		`<header class="detail-hero pkg-detail-hero"><div class="ext-hero-grid"><div class="ext-hero-main">` +
		`<div class="detail-kicker-row"><span class="detail-kicker">PACKAGE</span>` + c.stateChip(packaged, lead.kernelBundle()) +
		`<span class="hero-visits" id="p-visits" hidden></span></div>` +
		`<div class="ext-head"><h1><a class="title-link" href="` + c.extHref(lead.Name) + `" data-tip="` + esc(c.bi("lead extension · ", "主扩展 · ")+lead.Name) + `">` + esc(pkg) + `</a></h1>` +
		version + `</div>` +
		`<p class="ext-tagline">` + esc(c.desc(lead)) + `</p>` +
		`<div class="badge-row">` + c.heroDimBadgesHTML(lead) + `</div>` +
		`<div class="badge-row" id="p-links">` + c.heroLinkBadgesHTML(lead) + `</div></div>` +
		`<aside class="ext-hero-side pkg-hero-side" id="p-side-main">` + c.heroSideMainHTML(lead, pkg) + `</aside>` +
		`</div></header>` +
		c.pageTocHTML(tocItems) +
		`<section class="section pkg-section" id="pkg-family"><h2>` + c.t("ext.family") + `</h2><p class="section-lede">` +
		strconv.Itoa(len(members)) + c.bi(" extension definitions delivered by this package.", " 个由该软件包交付的扩展定义。") + `</p><div id="p-family">` + c.pkgFamilyTableHTML(members, lead, lead.Family) + `</div></section>` +
		`<section class="section pkg-section" id="pkg-packages"><h2>` + c.t("ext.pkgs") + `</h2>` +
		`<div id="p-definitions">` + c.pkgDefinitionsHTML(&native) + `</div><div id="p-matrix" style="margin-top:12px">` + c.matrixSectionHTML(d.cells, d.cellsErr, lead, pkg) + `</div></section>` +
		`<section class="section pkg-section" id="pkg-downloads"><h2>` + c.t("ext.downloads") + `</h2><div id="p-files">` + files + `</div></section>` +
		`<section class="section pkg-section" id="pkg-build"><h2>` + c.t("ext.build") + `</h2><div id="p-build">` + c.buildHTML(lead) + `</div></section>` +
		`<section class="section pkg-section" id="pkg-install"><h2>` + c.t("ext.install") + `</h2><div id="p-install">` + c.packageInstallHTML(pkg, &native) + `</div></section>` +
		changelog +
		`</article>`
}
