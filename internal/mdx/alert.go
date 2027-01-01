package mdx

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	ghtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Alerts: a blockquote whose first line is GitHub's `[!NOTE]`, `[!TIP]`,
// `[!IMPORTANT]`, `[!WARNING]` or `[!CAUTION]` is a callout. The node stays
// a blockquote (every reader of the AST keeps working) with the marker line
// taken off and its kind in AlertKind; the HTML is si's callout box.

const alertAttr = "data-si-alert"

var alertRE = regexp.MustCompile(`(?i)^\[!(note|tip|important|warning|caution)\]$`)

// AlertIcons are the 24×24 stroke icons of the five alert kinds.
var AlertIcons = map[string]string{
	"note":      `<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><path d="M12 7.5h.01"/>`,
	"tip":       `<path d="M9 18h6"/><path d="M10 21h4"/><path d="M12 3a6 6 0 0 0-3.6 10.8c.6.5 1 1.2 1 2V16h5.2v-.2c0-.8.4-1.5 1-2A6 6 0 0 0 12 3z"/>`,
	"important": `<path d="M4 5h16v11H9l-5 4z"/><path d="M12 8v3.5"/><path d="M12 14h.01"/>`,
	"warning":   `<path d="M12 3.5 2.5 20h19z"/><path d="M12 10v4"/><path d="M12 17h.01"/>`,
	"caution":   `<path d="M8.2 3h7.6L21 8.2v7.6L15.8 21H8.2L3 15.8V8.2z"/><path d="M12 8v4.5"/><path d="M12 16h.01"/>`,
}

// AlertKind is a blockquote's alert kind ("note", "tip", …), or "".
func AlertKind(n ast.Node) string {
	if _, ok := n.(*ast.Blockquote); !ok {
		return ""
	}
	if v, ok := n.AttributeString(alertAttr); ok {
		if b, ok := v.([]byte); ok {
			return string(b)
		}
	}
	return ""
}

type alertTransformer struct{}

func (alertTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	src := reader.Source()
	if !bytes.Contains(src, []byte("[!")) {
		return
	}
	var quotes []*ast.Blockquote
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if q, ok := n.(*ast.Blockquote); ok && entering {
			quotes = append(quotes, q)
		}
		return ast.WalkContinue, nil
	})
	for _, q := range quotes {
		p, ok := q.FirstChild().(*ast.Paragraph)
		if !ok || p.Lines().Len() == 0 {
			continue
		}
		line := p.Lines().At(0)
		m := alertRE.FindStringSubmatch(strings.TrimSpace(string(line.Value(src))))
		if m == nil {
			continue
		}
		for c := p.FirstChild(); c != nil; {
			next := c.NextSibling()
			t, ok := c.(*ast.Text)
			if !ok || t.Segment.Start >= line.Stop {
				break
			}
			p.RemoveChild(p, c)
			c = next
		}
		if p.ChildCount() == 0 {
			q.RemoveChild(q, p)
		}
		q.SetAttributeString(alertAttr, []byte(strings.ToLower(m[1])))
	}
}

type alertRenderer struct{}

func (alertRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindBlockquote, func(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		kind := AlertKind(n)
		switch {
		case kind != "" && entering:
			w.WriteString(`<div class="si-callout" data-kind="` + kind + `">` + "\n" +
				`<p class="si-callout-title"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` +
				AlertIcons[kind] + `</svg>` + strings.ToUpper(kind[:1]) + kind[1:] + "</p>\n")
		case kind != "":
			w.WriteString("</div>\n")
		case entering: // a plain quote: as goldmark writes it
			if n.Attributes() != nil {
				w.WriteString("<blockquote")
				ghtml.RenderAttributes(w, n, ghtml.BlockquoteAttributeFilter)
				w.WriteString(">\n")
			} else {
				w.WriteString("<blockquote>\n")
			}
		default:
			w.WriteString("</blockquote>\n")
		}
		return ast.WalkContinue, nil
	})
}

type alertExt struct{}

func (alertExt) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithASTTransformers(util.Prioritized(alertTransformer{}, 500)))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(alertRenderer{}, 150)))
}
