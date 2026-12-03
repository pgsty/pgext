/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

/* ----------------------------------------------------------------
   Server-side page rendering helpers.

   The page renderers build HTML the way the browser modules did: string
   concatenation over trusted dictionary text with every catalog value passed
   through esc(). Functions keep the names of their web/js counterparts
   (util.js, components.js, detail.js) and emit the same markup and CSS
   classes, so style.css and the delegated event handlers in main.js apply
   unchanged.
   ---------------------------------------------------------------- */

// rc is the render context of one page: UI language plus catalog snapshot.
type rc struct {
	lang string
	snap *Snapshot
}

func (c rc) zh() bool                            { return c.lang == "zh" }
func (c rc) t(key string, vars ...string) string { return uiText(c.lang, key, vars...) }
func (c rc) bi(en, zh string) string             { return bi(c.lang, en, zh) }
func (c rc) catName(code string) string          { return catName(c.lang, code) }
func (c rc) desc(e *Ext) string                  { return extDesc(c.lang, e) }

// colon is the label separator of badges.
func (c rc) colon() string { return c.bi(":", "：") }

// u places a local path under the page language: "/zh/ext/x", "/zh/?tag=x".
func (c rc) u(path string) string { return langPath(path, c.lang) }

func (c rc) extHref(name string) string { return c.u("/ext/" + encodeURIComponent(name)) }
func (c rc) pkgHref(name string) string { return c.u("/pkg/" + encodeURIComponent(name)) }
func (c rc) catHref(code string) string { return c.u("/cate/" + encodeURIComponent(code)) }
func (c rc) dimHref(dim string) string  { return c.u("/list/" + encodeURIComponent(dim)) }

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// esc mirrors esc() in util.js: escape text for element and attribute context.
func esc(s string) string { return htmlEscaper.Replace(s) }

// encodeURIComponent mirrors the JavaScript builtin.
func encodeURIComponent(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.IndexByte("-_.!~*'()", c) >= 0 {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}

// toFixed mirrors Number.prototype.toFixed for the non-negative values the
// catalog formats (ties round up).
func toFixed(x float64, digits int) string {
	// Round the actual binary float. Scaling first turns 1.15 into a false decimal tie.
	return new(big.Rat).SetFloat64(x).FloatString(digits)
}

// fmtNum mirrors fmtNum() in util.js: 950, 1.2k, 23k; nil is an em dash.
func fmtNum(n *int) string {
	if n == nil {
		return "—"
	}
	if *n >= 1000 {
		digits := 1
		if *n >= 10000 {
			digits = 0
		}
		return toFixed(float64(*n)/1000, digits) + "k"
	}
	return strconv.Itoa(*n)
}

// fmtSize mirrors fmtSize() in util.js.
func fmtSize(b int) string {
	switch {
	case b == 0:
		return "—"
	case b >= 1048576:
		return toFixed(float64(b)/1048576, 1) + " MiB"
	default:
		return toFixed(float64(b)/1024, 0) + " KiB"
	}
}

// pgRange mirrors pgRange() in util.js: "15–18", "18" or an em dash.
func pgRange(pgs []int) string {
	if len(pgs) == 0 {
		return "—"
	}
	s := append([]int(nil), pgs...)
	sort.Ints(s)
	if len(s) > 1 {
		return strconv.Itoa(s[0]) + "–" + strconv.Itoa(s[len(s)-1])
	}
	return strconv.Itoa(s[0])
}

func catVar(code string) string { return `style="--seg:var(--c-` + esc(code) + `)"` }

func hueVar(hue string) string {
	if hue == "" {
		return ""
	}
	return `style="--seg:var(--h-` + hue + `)"`
}

var (
	licenseCyanRe  = regexp.MustCompile(`^(bsd|0bsd|isc|zlib|unlicense|cc0|wtfpl|public)`)
	licenseTealRe  = regexp.MustCompile(`^(mpl|epl|cddl|osl)`)
	licenseOliveRe = regexp.MustCompile(`^(artistic|eupl|cecill)`)
)

// licenseHue mirrors licenseHue() in util.js.
func licenseHue(v string) string {
	s := strings.ToLower(v)
	switch {
	case s == "" || s == "unknown":
		return ""
	case strings.HasPrefix(s, "postgresql"):
		return "pgblue"
	case strings.HasPrefix(s, "mit"):
		return "blue"
	case licenseCyanRe.MatchString(s):
		return "cyan"
	case strings.HasPrefix(s, "apache"):
		return "green"
	case licenseTealRe.MatchString(s):
		return "teal"
	case licenseOliveRe.MatchString(s):
		return "olive"
	case strings.HasPrefix(s, "lgpl"):
		return "amber"
	case strings.HasPrefix(s, "gpl"):
		return "orange"
	case strings.HasPrefix(s, "agpl"):
		return "red"
	}
	return "violet"
}

var langHues = map[string]string{
	"C": "blue", "C++": "indigo", "SQL": "green", "PL/pgSQL": "teal", "Go": "teal",
	"Rust": "orange", "Python": "amber", "JavaScript": "amber", "TypeScript": "amber",
	"Java": "red", "R": "red", "Ruby": "red", "Shell": "maroon", "Perl": "maroon", "Data": "slate",
}

func langHue(v string) string {
	if h, ok := langHues[v]; ok {
		return h
	}
	if v != "" {
		return "red"
	}
	return ""
}

func repoHue(v string) string {
	return map[string]string{"PGDG": "pgblue", "PIGSTY": "green", "CONTRIB": "pgnavy", "MIXED": "teal"}[v]
}

var sqlIdentRe = regexp.MustCompile(`^[a-z_][a-z0-9_$]*$`)

// sqlIdent mirrors sqlIdent() in util.js.
func sqlIdent(name string) string {
	if sqlIdentRe.MatchString(name) {
		return name
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// shellArg mirrors shellArg() in util.js.
func shellArg(v string) string { return "'" + strings.ReplaceAll(v, "'", `'"'"'`) + "'" }

var safeURLRe = regexp.MustCompile(`(?i)^(https?://|mailto:|/|#)`)

// mdSafeURL mirrors mdSafeURL() in markdown.js: only web, mail and local links.
func mdSafeURL(raw string) string {
	u := strings.TrimSpace(raw)
	u = strings.TrimPrefix(u, "<")
	u = strings.TrimSuffix(u, ">")
	if safeURLRe.MatchString(u) {
		return u
	}
	return ""
}

// firstNonEmpty returns the first non-empty value.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

/* ---------------- icons (components.js) ---------------- */

const (
	ghSVG     = `<svg width="13" height="13" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8Z"/></svg>`
	iconStar  = `<svg width="14" height="14" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M8 .25a.75.75 0 0 1 .673.418l1.882 3.815 4.21.612a.75.75 0 0 1 .416 1.279l-3.046 2.97.719 4.192a.751.751 0 0 1-1.088.791L8 12.347l-3.766 1.98a.75.75 0 0 1-1.088-.79l.72-4.194L.818 6.374a.75.75 0 0 1 .416-1.28l4.21-.611L7.327.668A.75.75 0 0 1 8 .25Zm0 2.445L6.615 5.5a.75.75 0 0 1-.564.41l-3.097.45 2.24 2.184a.75.75 0 0 1 .216.664l-.528 3.084 2.769-1.456a.75.75 0 0 1 .698 0l2.77 1.456-.53-3.084a.75.75 0 0 1 .216-.664l2.24-2.183-3.096-.45a.75.75 0 0 1-.564-.41L8 2.694Z"/></svg>`
	iconFork  = `<svg width="14" height="14" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M5 5.372v.878c0 .414.336.75.75.75h4.5a.75.75 0 0 0 .75-.75v-.878a2.25 2.25 0 1 1 1.5 0v.878a2.25 2.25 0 0 1-2.25 2.25h-1.5v2.128a2.251 2.251 0 1 1-1.5 0V8.5h-1.5A2.25 2.25 0 0 1 3.5 6.25v-.878a2.25 2.25 0 1 1 1.5 0ZM5 3.25a.75.75 0 1 0-1.5 0 .75.75 0 0 0 1.5 0Zm6.75.75a.75.75 0 1 0 0-1.5.75.75 0 0 0 0 1.5Zm-3 8.75a.75.75 0 1 0-1.5 0 .75.75 0 0 0 1.5 0Z"/></svg>`
	iconEye   = `<svg width="14" height="14" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M8 2c1.981 0 3.671.992 4.933 2.078 1.27 1.091 2.187 2.345 2.637 3.023a1.62 1.62 0 0 1 0 1.798c-.45.678-1.367 1.932-2.637 3.023C11.67 13.008 9.981 14 8 14c-1.981 0-3.671-.992-4.933-2.078C1.797 10.831.88 9.577.43 8.899a1.62 1.62 0 0 1 0-1.798c.45-.678 1.367-1.932 2.637-3.023C4.33 2.992 6.019 2 8 2ZM1.679 7.932a.12.12 0 0 0 0 .136c.411.622 1.241 1.75 2.366 2.717C5.176 11.758 6.527 12.5 8 12.5c1.473 0 2.825-.742 3.955-1.715 1.124-.967 1.954-2.096 2.366-2.717a.12.12 0 0 0 0-.136c-.412-.621-1.242-1.75-2.366-2.717C10.824 4.242 9.473 3.5 8 3.5c-1.473 0-2.825.742-3.955 1.715-1.124.967-1.954 2.096-2.366 2.717ZM8 10a2 2 0 1 1-.001-3.999A2 2 0 0 1 8 10Z"/></svg>`
	iconOut   = `<svg class="ext-mark" width="9" height="9" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 2.8H3.4A1.4 1.4 0 0 0 2 4.2v6.4A1.4 1.4 0 0 0 3.4 12h6.4a1.4 1.4 0 0 0 1.4-1.4V8M8.2 2h3.8v3.8M11.7 2.3 6.6 7.4"/></svg>`
	iconLink  = `<svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6.6 9.4 9.4 6.6M5 7.5 3.4 9.1a2.6 2.6 0 0 0 3.7 3.7l1.6-1.6M11 8.5l1.6-1.6a2.6 2.6 0 0 0-3.7-3.7L7.3 4.8"/></svg>`
	sizeSmall = `width="13" height="13"`
)

var (
	ghSVGLarge    = strings.Replace(ghSVG, sizeSmall, `width="26" height="26"`, 1)
	iconLinkLarge = strings.Replace(iconLink, sizeSmall, `width="24" height="24"`, 1)
)

/* ---------------- shared fragments (components.js) ---------------- */

// hueTag mirrors hueTag() in components.js.
func hueTag(href, value, hue string, external bool) string {
	cls := "tg"
	if hue != "" {
		cls += " tg-hue"
	}
	s := `<a class="` + cls + `" `
	if hue != "" {
		s += hueVar(hue) + " "
	}
	s += `href="` + esc(href) + `"`
	if external {
		s += ` target="_blank" rel="noopener"`
	}
	return s + ">" + esc(value) + "</a>"
}

// attrChips mirrors attrChips() in components.js.
func (c rc) attrChips(e *Ext) string {
	var b strings.Builder
	for _, chip := range []struct {
		on        bool
		code, key string
	}{
		{e.NeedDDL, "DDL", "attr.ddl"}, {e.NeedLoad, "LOAD", "attr.load"}, {e.HasLib, "LIB", "attr.lib"},
		{e.HasBin, "BIN", "attr.bin"}, {e.Trusted, "TRUST", "attr.trusted"}, {e.Relocatable, "RELOC", "attr.reloc"},
	} {
		if chip.on {
			b.WriteString(`<span class="attr-chip" data-tip="` + esc(c.t(chip.key)) + `">` + chip.code + `</span>`)
		}
	}
	return b.String()
}

// pageTocHTML mirrors pageTocHTML() in components.js.
func (c rc) pageTocHTML(items [][2]string) string {
	var b strings.Builder
	b.WriteString(`<nav class="page-toc" aria-label="` + esc(c.t("ext.onpage")) + `"><span>` + c.t("ext.onpage") + `</span>`)
	for _, item := range items {
		b.WriteString(`<button data-scroll="` + item[0] + `">` + item[1] + `</button>`)
	}
	return b.String() + `</nav>`
}

// hydrateErr mirrors hydrateErr() in components.js for data that could not
// be loaded while rendering.
func (c rc) hydrateErr(err error) string {
	msg := "unknown"
	if err != nil {
		msg = err.Error()
	}
	return `<div class="hydrate-err">` + esc(c.t("hydrate.err", "msg", msg)) + `</div>`
}

// notFoundHTML mirrors notFoundHTML() in components.js.
func (c rc) notFoundHTML(name string) string {
	return `<div class="page wrap"><div class="section">` +
		`<pre class="mono" style="font-size:14px;line-height:1.8;color:var(--bad)">ERROR:  extension "` + esc(name) + `" does not exist` + "\n" +
		`<span style="color:var(--ink-3)">` + esc(c.t("notfound.hint")) + `</span></pre>` +
		`<p style="margin-top:18px"><a href="` + c.u("/") + `">` + c.t("notfound.back") + `</a></p>` +
		`</div></div>`
}

// mdCodeHTML mirrors mdCodeHTML() in markdown.js: a compact labelled code
// block with a copy button.
func mdCodeHTML(language, value string) string {
	return `<div class="md-code compact"><div class="md-codebar"><span>` + esc(language) + `</span><button data-copy="` + esc(value) + `">copy</button></div>` +
		`<pre><code>` + highlightCode(value, language) + `</code></pre></div>`
}
