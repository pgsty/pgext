/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"bytes"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	east "github.com/yuin/goldmark/v2/extension/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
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

var usageParser = parser.New(
	parser.WithExtensions(extension.NewGFMParser()),
	parser.WithAutoHeadingID(),
	parser.WithASTTransformers(util.Prioritized[parser.ASTTransformer](usageTransformer{}, 100)),
)

var usageRenderers = map[string]html.Renderer{"en": newUsageRenderer("en"), "zh": newUsageRenderer("zh")}

func newUsageRenderer(lang string) html.Renderer {
	r := &usageRenderer{lang: lang}
	return html.New(
		html.WithExtensions(extension.NewGFMHTMLRenderer()),
		html.WithNodeRenderers(map[ast.NodeKind]html.NodeRenderer{
			ast.KindCodeBlock:  html.NodeRendererFunc(r.renderCodeBlock),
			ast.KindBlockquote: html.NodeRendererFunc(r.renderBlockquote),
			ast.KindLink:       html.NodeRendererFunc(r.renderLink),
			ast.KindAutoLink:   html.NodeRendererFunc(r.renderAutoLink),
			ast.KindImage:      html.NodeRendererFunc(r.renderImage),
			ast.KindRawHTML:    html.NodeRendererFunc(r.renderRawHTML),
			ast.KindHTMLBlock:  html.NodeRendererFunc(r.renderHTMLBlock),
			east.KindTable:     html.NodeRendererFunc(r.renderTable),
		}),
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
	ctx := parser.NewContext(parser.WithIDGenerator(&docIDs{used: map[string]int{}}))
	data := []byte(src)
	doc := usageParser.Parse(data, parser.WithContext(ctx))
	if err := md.Render(&buf, data, doc); err != nil {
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
		markAlert(bq, src, reader.Decoder())
	}
}

// markAlert turns "> [!KIND] text" into an alert: the marker is cut from the
// first paragraph (dropping the paragraph if nothing else remains on it).
func markAlert(bq *ast.Blockquote, src []byte, decoder text.Decoder) {
	para, ok := bq.FirstChild().(*ast.Paragraph)
	if !ok || len(para.Source()) == 0 {
		return
	}
	first := para.Source()[0]
	m := alertRe.FindSubmatchIndex(first.Bytes(src))
	if m == nil {
		return
	}
	kind := strings.ToUpper(string(first.Bytes(src)[m[2]:m[3]]))
	cut := first.Start + m[1]
	for child := para.FirstChild(); child != nil; {
		next := child.NextSibling()
		t, isText := child.(*ast.Text)
		if !isText {
			break
		}
		span := t.Value.Index()
		if span.Stop <= cut {
			para.RemoveChild(child)
			child = next
			continue
		}
		if span.Start < cut {
			span.Start = cut
			t.Value = text.NewSingleLineValueFromIndex(span, decoder)
		}
		break
	}
	if para.ChildCount() == 0 {
		bq.RemoveChild(para)
	}
	bq.SetAttribute(alertAttr, text.NewMultiLineValueFromString(kind, text.IdentityDecoder))
}

/* ---------------- renderer overrides ---------------- */

type usageRenderer struct{ lang string }

func (r *usageRenderer) renderCodeBlock(w io.Writer, src []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	language := "text"
	block := n.(*ast.CodeBlock)
	if name, ok := block.Language(src); ok {
		language = strings.ToLower(name)
	}
	raw := strings.TrimSuffix(block.Value.Str(src), "\n")
	io.WriteString(w, `<div class="md-code"><div class="md-codebar"><span>`+esc(language)+`</span><button data-copy="`+esc(raw)+`">copy</button></div>`+
		`<pre><code class="language-`+esc(language)+`">`+highlightCode(raw, language)+`</code></pre></div>`+"\n")
	return ast.WalkSkipChildren, nil
}

func (r *usageRenderer) renderBlockquote(w io.Writer, src []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	kind, isAlert := n.Attribute(alertAttr)
	if !isAlert {
		if entering {
			io.WriteString(w, "<blockquote>\n")
		} else {
			io.WriteString(w, "</blockquote>\n")
		}
		return ast.WalkContinue, nil
	}
	if !entering {
		io.WriteString(w, "</div>\n")
		return ast.WalkContinue, nil
	}
	code := kind.Value(src)
	meta := alertMeta[code]
	title := meta[0]
	if r.lang == "zh" {
		title = meta[1]
	}
	io.WriteString(w, `<div class="md-alert md-alert-`+strings.ToLower(code)+`"><p class="md-alert-title"><span>`+meta[2]+`</span>`+title+"</p>\n")
	return ast.WalkContinue, nil
}

// openLink writes the opening tag of a safe link; an unsafe URL renders the
// label as plain text.
func openLink(w io.Writer, dest string) bool {
	u := mdSafeURL(dest)
	if u == "" {
		return false
	}
	io.WriteString(w, `<a href="`+esc(u)+`"`)
	if strings.HasPrefix(strings.ToLower(u), "http://") || strings.HasPrefix(strings.ToLower(u), "https://") {
		io.WriteString(w, ` target="_blank" rel="noopener"`)
	}
	io.WriteString(w, ">")
	return true
}

func (r *usageRenderer) renderLink(w io.Writer, src []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	link := n.(*ast.Link)
	dest := link.Destination.Value(src)
	safe := mdSafeURL(dest) != ""
	if entering && safe {
		openLink(w, dest)
	} else if !entering && safe {
		io.WriteString(w, "</a>")
	}
	return ast.WalkContinue, nil
}

func (r *usageRenderer) renderAutoLink(w io.Writer, src []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	link := n.(*ast.AutoLink)
	label := link.Label.Value(src)
	dest := link.Destination.Value(src)
	if openLink(w, dest) {
		io.WriteString(w, esc(label)+"</a>")
	} else {
		io.WriteString(w, esc(label))
	}
	return ast.WalkSkipChildren, nil
}

func (r *usageRenderer) renderImage(w io.Writer, src []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	img := n.(*ast.Image)
	alt := plainNodeText(img, src)
	u := mdSafeURL(img.Destination.Value(src))
	if u != "" && (strings.HasPrefix(strings.ToLower(u), "http://") || strings.HasPrefix(strings.ToLower(u), "https://")) {
		io.WriteString(w, `<img src="`+esc(u)+`" alt="`+esc(alt)+`" loading="lazy">`)
	} else {
		io.WriteString(w, esc(alt))
	}
	return ast.WalkSkipChildren, nil
}

// plainNodeText concatenates the text below n (image alt text).
func plainNodeText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch node := c.(type) {
			case *ast.Text:
				b.WriteString(node.Value.Str(src))
			case *ast.CodeSpan:
				b.WriteString(node.Value.Str(src))
			}
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

func (r *usageRenderer) renderRawHTML(w io.Writer, src []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	if entering {
		io.WriteString(w, esc(n.(*ast.RawHTML).Value.Str(src)))
	}
	return ast.WalkSkipChildren, nil
}

func (r *usageRenderer) renderHTMLBlock(w io.Writer, src []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	block := n.(*ast.HTMLBlock)
	io.WriteString(w, "<p>"+esc(strings.TrimSpace(block.Value.Str(src)))+"</p>\n")
	return ast.WalkSkipChildren, nil
}

// renderTable wraps the GFM table so wide tables scroll inside .md-table;
// rows and cells keep the extension's own renderer.
func (r *usageRenderer) renderTable(w io.Writer, _ []byte, _ ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	if entering {
		io.WriteString(w, "<div class=\"md-table\"><table>\n")
	} else {
		io.WriteString(w, "</table></div>\n")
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
