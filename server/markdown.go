/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/text/unicode/norm"
)

/* ----------------------------------------------------------------
   Usage manuals (pgext.doc) rendered with goldmark (GFM), keeping the markup
   of the former browser renderer in web/js/markdown.js:

     - headings get "doc-" anchors and start at h3 inside the Usage section;
     - fenced code is a labelled .md-code block with a copy button and the
       lightweight SQL / shell / config highlighter below;
     - tables are wrapped in .md-table, GitHub alerts (> [!NOTE]) become
       .md-alert boxes;
     - only http(s), mailto, local and fragment links survive; external links
       open in a new tab; images must be http(s);
     - raw HTML is shown as text, never passed through.
   ---------------------------------------------------------------- */

var usageRenderers = map[string]goldmark.Markdown{"en": newUsageMarkdown("en"), "zh": newUsageMarkdown("zh")}

func newUsageMarkdown(lang string) goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(util.Prioritized(usageTransformer{}, 100)),
		),
		goldmark.WithRendererOptions(
			renderer.WithNodeRenderers(util.Prioritized(&usageRenderer{lang: lang}, 100)),
		),
	)
}

// usageHeadingRe matches the leading "## Usage" (or setext) heading that the
// page section title already provides.
var usageHeadingRe = regexp.MustCompile(`(?i)^\s*(?:#{1,2}\s+(?:usage|用法)\s*\n+|(?:usage|用法)\s*\n[-=]{3,}\s*\n+)`)

// renderUsage renders one usage manual into HTML for the page language.
func renderUsage(source, lang string) string {
	src := strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "\r", "\n")
	src = usageHeadingRe.ReplaceAllString(src, "")
	md := usageRenderers[lang]
	if md == nil {
		md = usageRenderers["en"]
	}
	var buf bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(&docIDs{used: map[string]int{}}))
	if err := md.Convert([]byte(src), &buf, parser.WithContext(ctx)); err != nil {
		return `<pre>` + esc(source) + `</pre>`
	}
	return buf.String()
}

/* ---------------- heading anchors ---------------- */

// docIDs mirrors mdSlug(): NFKD-normalized lowercase letters and digits
// joined by '-', prefixed with "doc-" and numbered on repeats.
type docIDs struct{ used map[string]int }

var mdMarkupRe = regexp.MustCompile("[`*_~]")

func (d *docIDs) Generate(value []byte, _ ast.NodeKind) []byte {
	plain := strings.ToLower(norm.NFKD.String(mdMarkupRe.ReplaceAllString(string(value), "")))
	var b strings.Builder
	dash := false
	for _, r := range plain {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else {
			dash = true
		}
	}
	base := b.String()
	if base == "" {
		base = "section"
	}
	d.used[base]++
	if n := d.used[base]; n > 1 {
		return []byte("doc-" + base + "-" + strconv.Itoa(n))
	}
	return []byte("doc-" + base)
}

func (d *docIDs) Put(value []byte) {}

/* ---------------- AST: heading levels & alerts ---------------- */

var alertRe = regexp.MustCompile(`(?i)^\s*\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*`)

var alertMeta = map[string][3]string{
	"NOTE":      {"Note", "提示", "ⓘ"},
	"TIP":       {"Tip", "技巧", "☛"},
	"IMPORTANT": {"Important", "重要", "❢"},
	"WARNING":   {"Warning", "警告", "⚠"},
	"CAUTION":   {"Caution", "当心", "⛒"},
}

// alertAttr marks a blockquote that renders as a GitHub alert.
const alertAttr = "pgext-alert"

type usageTransformer struct{}

func (usageTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var quotes []*ast.Blockquote
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := n.(type) {
		case *ast.Heading:
			// The manual sits under the page's h2 "Usage" section.
			node.Level = min(max(node.Level, 3), 6)
		case *ast.Blockquote:
			quotes = append(quotes, node)
		}
		return ast.WalkContinue, nil
	})
	for _, bq := range quotes {
		markAlert(bq, src)
	}
}

// markAlert turns "> [!KIND] text" into an alert: the marker is cut from the
// first paragraph (dropping the paragraph if nothing else remains on it).
func markAlert(bq *ast.Blockquote, src []byte) {
	para, ok := bq.FirstChild().(*ast.Paragraph)
	if !ok || para.Lines().Len() == 0 {
		return
	}
	first := para.Lines().At(0)
	m := alertRe.FindSubmatchIndex(first.Value(src))
	if m == nil {
		return
	}
	kind := strings.ToUpper(string(first.Value(src)[m[2]:m[3]]))
	cut := first.Start + m[1]
	for child := para.FirstChild(); child != nil; {
		next := child.NextSibling()
		t, isText := child.(*ast.Text)
		if !isText {
			break
		}
		if t.Segment.Stop <= cut {
			para.RemoveChild(para, child)
			child = next
			continue
		}
		if t.Segment.Start < cut {
			t.Segment = t.Segment.WithStart(cut)
		}
		break
	}
	if para.ChildCount() == 0 {
		bq.RemoveChild(bq, para)
	}
	bq.SetAttributeString(alertAttr, []byte(kind))
}

/* ---------------- renderer overrides ---------------- */

type usageRenderer struct{ lang string }

func (r *usageRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.renderCodeBlock)
	reg.Register(ast.KindCodeBlock, r.renderCodeBlock)
	reg.Register(ast.KindBlockquote, r.renderBlockquote)
	reg.Register(ast.KindLink, r.renderLink)
	reg.Register(ast.KindAutoLink, r.renderAutoLink)
	reg.Register(ast.KindImage, r.renderImage)
	reg.Register(ast.KindRawHTML, r.renderRawHTML)
	reg.Register(ast.KindHTMLBlock, r.renderHTMLBlock)
	reg.Register(east.KindTable, r.renderTable)
}

func (r *usageRenderer) renderCodeBlock(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	language := "text"
	if fenced, ok := n.(*ast.FencedCodeBlock); ok {
		if l := fenced.Language(src); len(l) > 0 {
			language = strings.ToLower(string(l))
		}
	}
	var code strings.Builder
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		seg := lines.At(i)
		code.Write(seg.Value(src))
	}
	raw := strings.TrimSuffix(code.String(), "\n")
	w.WriteString(`<div class="md-code"><div class="md-codebar"><span>` + esc(language) + `</span><button data-copy="` + esc(raw) + `">copy</button></div>` +
		`<pre><code class="language-` + esc(language) + `">` + highlightCode(raw, language) + `</code></pre></div>` + "\n")
	return ast.WalkSkipChildren, nil
}

func (r *usageRenderer) renderBlockquote(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	kind, isAlert := n.AttributeString(alertAttr)
	if !isAlert {
		if entering {
			w.WriteString("<blockquote>\n")
		} else {
			w.WriteString("</blockquote>\n")
		}
		return ast.WalkContinue, nil
	}
	if !entering {
		w.WriteString("</div>\n")
		return ast.WalkContinue, nil
	}
	code := string(kind.([]byte))
	meta := alertMeta[code]
	title := meta[0]
	if r.lang == "zh" {
		title = meta[1]
	}
	w.WriteString(`<div class="md-alert md-alert-` + strings.ToLower(code) + `"><p class="md-alert-title"><span>` + meta[2] + `</span>` + title + "</p>\n")
	return ast.WalkContinue, nil
}

// openLink writes the opening tag of a safe link; an unsafe URL renders the
// label as plain text.
func openLink(w util.BufWriter, dest string) bool {
	u := mdSafeURL(dest)
	if u == "" {
		return false
	}
	w.WriteString(`<a href="` + esc(u) + `"`)
	if strings.HasPrefix(strings.ToLower(u), "http://") || strings.HasPrefix(strings.ToLower(u), "https://") {
		w.WriteString(` target="_blank" rel="noopener"`)
	}
	w.WriteString(">")
	return true
}

func (r *usageRenderer) renderLink(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	link := n.(*ast.Link)
	safe := mdSafeURL(string(link.Destination)) != ""
	if entering && safe {
		openLink(w, string(link.Destination))
	} else if !entering && safe {
		w.WriteString("</a>")
	}
	return ast.WalkContinue, nil
}

func (r *usageRenderer) renderAutoLink(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	link := n.(*ast.AutoLink)
	label := string(link.Label(src))
	dest := string(link.URL(src))
	if link.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(strings.ToLower(dest), "mailto:") {
		dest = "mailto:" + dest
	}
	if openLink(w, dest) {
		w.WriteString(esc(label) + "</a>")
	} else {
		w.WriteString(esc(label))
	}
	return ast.WalkSkipChildren, nil
}

func (r *usageRenderer) renderImage(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	img := n.(*ast.Image)
	alt := plainNodeText(img, src)
	u := mdSafeURL(string(img.Destination))
	if u != "" && (strings.HasPrefix(strings.ToLower(u), "http://") || strings.HasPrefix(strings.ToLower(u), "https://")) {
		w.WriteString(`<img src="` + esc(u) + `" alt="` + esc(alt) + `" loading="lazy">`)
	} else {
		w.WriteString(esc(alt))
	}
	return ast.WalkSkipChildren, nil
}

// plainNodeText concatenates the text below n (image alt text).
func plainNodeText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering {
			b.Write(t.Segment.Value(src))
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

func (r *usageRenderer) renderRawHTML(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		segs := n.(*ast.RawHTML).Segments
		for i := 0; i < segs.Len(); i++ {
			seg := segs.At(i)
			w.WriteString(esc(string(seg.Value(src))))
		}
	}
	return ast.WalkSkipChildren, nil
}

func (r *usageRenderer) renderHTMLBlock(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	block := n.(*ast.HTMLBlock)
	var b strings.Builder
	lines := block.Lines()
	for i := 0; i < lines.Len(); i++ {
		seg := lines.At(i)
		b.Write(seg.Value(src))
	}
	if block.HasClosure() {
		b.Write(block.ClosureLine.Value(src))
	}
	w.WriteString("<p>" + esc(strings.TrimSpace(b.String())) + "</p>\n")
	return ast.WalkSkipChildren, nil
}

// renderTable wraps the GFM table so wide tables scroll inside .md-table;
// rows and cells keep the extension's own renderer.
func (r *usageRenderer) renderTable(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		w.WriteString("<div class=\"md-table\"><table>\n")
	} else {
		w.WriteString("</table></div>\n")
	}
	return ast.WalkContinue, nil
}

/* ---------------- code highlighting ---------------- */

// highlightRule is one token class of the lightweight highlighter; keyOnly
// rules match "key =" and color only the key (RE2 has no lookahead).
type highlightRule struct {
	pattern, class string
	keyOnly        bool
}

type highlighter struct {
	re    *regexp.Regexp
	rules []highlightRule
}

func newHighlighter(flags string, rules ...highlightRule) *highlighter {
	parts := make([]string, len(rules))
	for i, r := range rules {
		parts[i] = "(" + r.pattern + ")"
	}
	return &highlighter{re: regexp.MustCompile("(?" + flags + ")" + strings.Join(parts, "|")), rules: rules}
}

// highlighters mirror HL_RULES in the former markdown.js.
var highlighters = map[string]*highlighter{
	"sql": newHighlighter("i",
		highlightRule{pattern: `--[^\n]*`, class: "tok-cmt"},
		highlightRule{pattern: `/\*[\s\S]*?\*/`, class: "tok-cmt"},
		highlightRule{pattern: `'(?:[^'\n]|'')*'`, class: "tok-str"},
		highlightRule{pattern: `\b(?:select|insert|update|delete|create|drop|alter|extension|table|index|view|materialized|function|procedure|trigger|schema|database|from|where|join|left|right|inner|outer|full|cross|lateral|on|group|order|by|having|limit|offset|as|and|or|not|null|true|false|is|in|exists|between|like|ilike|cascade|with|values|into|set|returning|union|all|distinct|case|when|then|else|end|grant|revoke|comment|show|explain|analyze|vacuum|begin|commit|rollback|if|replace|to|using|primary|key|foreign|references|unique|default|constraint|add|column|type|language|returns|immutable|stable|volatile|security|definer|partition|of|for|each|row|execute|declare|loop|return|raise|notice|copy|owner)\b`, class: "tok-kw"},
		highlightRule{pattern: `\b\d+(?:\.\d+)?\b`, class: "tok-num"},
	),
	"bash": newHighlighter("m",
		highlightRule{pattern: `#[^\n]*`, class: "tok-cmt"},
		highlightRule{pattern: `'[^'\n]*'`, class: "tok-str"},
		highlightRule{pattern: `"(?:[^"\\\n]|\\.)*"`, class: "tok-str"},
		highlightRule{pattern: `\$\{[^}\n]*\}|\$[A-Za-z_][A-Za-z0-9_]*`, class: "tok-var"},
		highlightRule{pattern: `\b(?:sudo|dnf|yum|apt|apt-get|zypper|pig|pgext|psql|pg_ctl|pg_dump|pg_restore|initdb|systemctl|service|curl|wget|git|make|cmake|cargo|python3?|pip3?|echo|export|source|cd|cp|mv|rm|mkdir|tar|install|tee|cat|grep|sed|awk|docker)\b`, class: "tok-kw"},
		highlightRule{pattern: `\b\d+(?:\.\d+)?\b`, class: "tok-num"},
	),
	"conf": newHighlighter("m",
		highlightRule{pattern: `#[^\n]*`, class: "tok-cmt"},
		highlightRule{pattern: `'[^'\n]*'`, class: "tok-str"},
		highlightRule{pattern: `"[^"\n]*"`, class: "tok-str"},
		highlightRule{pattern: `^[ \t]*[A-Za-z_][\w.-]*[ \t]*[:=]`, class: "tok-var", keyOnly: true},
		highlightRule{pattern: `\b\d+(?:\.\d+)?\b`, class: "tok-num"},
	),
}

var highlightLangs = map[string]string{
	"sql": "sql", "psql": "sql", "postgresql": "sql", "pgsql": "sql", "plpgsql": "sql",
	"bash": "bash", "sh": "bash", "shell": "bash", "zsh": "bash", "console": "bash", "shell-session": "bash", "terminal": "bash",
	"yaml": "conf", "yml": "conf", "ini": "conf", "conf": "conf", "toml": "conf", "properties": "conf", "postgresql.conf": "conf", "env": "conf",
}

// highlightCode mirrors highlightCode() in the former markdown.js: escaped
// source with comments, strings, keywords, variables and numbers in spans.
func highlightCode(source, language string) string {
	h := highlighters[highlightLangs[strings.ToLower(language)]]
	if h == nil {
		return esc(source)
	}
	span := func(class, tok string) string { return `<span class="` + class + `">` + esc(tok) + `</span>` }
	var b strings.Builder
	pos := 0
	for _, m := range h.re.FindAllStringSubmatchIndex(source, -1) {
		start, end := m[0], m[1]
		b.WriteString(esc(source[pos:start]))
		tok := source[start:end]
		for g := 1; g*2 < len(m); g++ {
			if m[g*2] < 0 {
				continue
			}
			rule := h.rules[g-1]
			if rule.keyOnly {
				key := strings.TrimRight(tok, " \t:=")
				b.WriteString(span(rule.class, key) + esc(tok[len(key):]))
			} else {
				b.WriteString(span(rule.class, tok))
			}
			break
		}
		pos = end
	}
	return b.String() + esc(source[pos:])
}
