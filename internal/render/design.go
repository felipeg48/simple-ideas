package render

import (
	"encoding/base64"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/yuin/goldmark/ast"
)

// Design pages (`type: design`, RULES §42): a design spec. The header shows
// status: as a small line over the title, description: as the lead and
// tags: as chips; the first paragraph after a ## is its lead; a code fence
// followed at once by a drawing (any diagram, chart, mind map, scene, flow
// or Mermaid fence) becomes a pair, the source beside what it draws; code is
// dark; ```layers, ```steps, ```tree and ```console are design fences.
// Fonts: Space Grotesk, Inter and JetBrains Mono, shipped with si (OFL),
// unless fonts: says otherwise.

var dotRE = regexp.MustCompile(`\s*·\s*`)

// designFences are the fences only a design page draws.
var designFences = map[string]bool{"layers": true, "steps": true, "tree": true, "console": true}

// drawsPicture reports whether a fence of this language renders a drawing.
func drawsPicture(lang string) bool {
	switch lang {
	case "mindmap", "chart", "scene", "3d", "flow", "stage", "mermaid", "timeline", "infographic":
		return true
	}
	return deck.IsDiagramKind(lang)
}

// design rewrites the top-level blocks of a design page: leads and pairs.
func (dr *deckRenderer) design(doc ast.Node, src []byte) {
	lead := false
	for c := doc.FirstChild(); c != nil; {
		next := c.NextSibling()
		isLead := lead
		lead = false
		switch n := c.(type) {
		case *ast.Heading:
			lead = n.Level == 2
		case *ast.Paragraph:
			if isLead {
				n.SetAttributeString("class", "si-design-lead")
			}
		case *ast.FencedCodeBlock:
			l := fenceLang(n, src)
			if pic, ok := next.(*ast.FencedCodeBlock); ok && !drawsPicture(l) && !designFences[l] && drawsPicture(fenceLang(pic, src)) {
				if dr.designPics == nil {
					dr.designPics = map[ast.Node]bool{}
				}
				dr.designPics[pic] = true // drawn narrower, to fit beside its source
				pair := &divNode{class: "si-design-pair"}
				left, right := &divNode{class: "si-design-src"}, &divNode{class: "si-design-pic"}
				next = pic.NextSibling()
				doc.ReplaceChild(doc, n, pair)
				doc.RemoveChild(doc, pic)
				left.AppendChild(left, n)
				right.AppendChild(right, pic)
				pair.AppendChild(pair, left)
				pair.AppendChild(pair, right)
			}
		}
		c = next
	}
}

// designHead is a design page's header: status, title, lead, chips.
func (dr *deckRenderer) designHead(m deck.Meta, title string) string {
	var b strings.Builder
	if s := strings.TrimSpace(m.Status); s != "" {
		fmt.Fprintf(&b, "<p class=\"si-design-status\">%s</p>\n", dr.inline(s))
	}
	fmt.Fprintf(&b, "<h1 class=\"si-doc-title\">%s</h1>\n", dr.inline(title))
	if d := strings.TrimSpace(firstNonEmpty(m.Description, m.Subtitle)); d != "" {
		fmt.Fprintf(&b, "<p class=\"si-lede\">%s</p>\n", dr.inline(d))
	}
	var chips []string
	for i, t := range strings.Split(m.Tags, ",") {
		if t = strings.TrimSpace(t); t != "" {
			cls := "si-design-chip"
			if i == 0 {
				cls += " si-design-chip-first"
			}
			chips = append(chips, fmt.Sprintf(`<span class="%s">%s</span>`, cls, dr.inline(t)))
		}
	}
	if len(chips) > 0 {
		b.WriteString(`<p class="si-design-chips">` + strings.Join(chips, "") + "</p>\n")
	}
	return b.String()
}

// designFence draws one of the design fences.
func (dr *deckRenderer) designFence(lang, body string) string {
	lines := strings.Split(body, "\n")
	var b strings.Builder
	switch lang {
	case "layers": // Name · size · note · ok|accent|dim, top layer first
		b.WriteString(`<div class="si-design-layers">`)
		for _, l := range lines {
			if strings.TrimSpace(l) == "" {
				continue
			}
			f := splitDot(l)
			look := ""
			if n := len(f); n > 1 && (f[n-1] == "ok" || f[n-1] == "accent" || f[n-1] == "dim") {
				look, f = f[n-1], f[:n-1]
			}
			size, note := "", ""
			if len(f) > 1 {
				size = f[1]
			}
			if len(f) > 2 {
				note = strings.Join(f[2:], " · ")
			}
			fmt.Fprintf(&b, `<div class="si-design-layer" data-look="%s"><div><b>%s</b>`, look, dr.inline(f[0]))
			if note != "" {
				fmt.Fprintf(&b, `<small>%s</small>`, dr.inline(note))
			}
			fmt.Fprintf(&b, `</div><span class="si-design-size">%s</span></div>`, dr.inline(size))
		}
		b.WriteString("</div>\n")
	case "steps": // Title · `command` · what happens; "- " first: no number
		b.WriteString(`<ol class="si-design-steps">`)
		for _, l := range lines {
			if strings.TrimSpace(l) == "" {
				continue
			}
			plain := strings.HasPrefix(strings.TrimSpace(l), "- ")
			f := splitDot(strings.TrimPrefix(strings.TrimSpace(l), "- "))
			cls := ""
			if plain {
				cls = ` class="si-design-plain"`
			}
			fmt.Fprintf(&b, `<li%s><div><b>%s</b>`, cls, dr.inline(f[0]))
			if len(f) > 1 && f[1] != "" {
				fmt.Fprintf(&b, `<code>%s</code>`, html.EscapeString(strings.Trim(f[1], "`")))
			}
			b.WriteString("</div>")
			if len(f) > 2 {
				fmt.Fprintf(&b, `<p>%s</p>`, dr.inline(strings.Join(f[2:], " · ")))
			}
			b.WriteString("</li>")
		}
		b.WriteString("</ol>\n")
	case "tree": // indented names; "# note" after two spaces; * + ~ mark a line
		b.WriteString(`<pre class="si-design-tree">`)
		for _, l := range lines {
			ind := len(l) - len(strings.TrimLeft(l, " "))
			rest := l[ind:]
			cls := ""
			switch {
			case strings.HasPrefix(rest, "* "):
				cls, rest = "si-design-hi", rest[2:]
			case strings.HasPrefix(rest, "+ "):
				cls, rest = "si-design-ok", rest[2:]
			case strings.HasPrefix(rest, "~ "):
				cls, rest = "si-design-dim", rest[2:]
			}
			name, note, _ := strings.Cut(rest, "  #")
			b.WriteString(strings.Repeat(" ", ind))
			if cls != "" {
				fmt.Fprintf(&b, `<span class="%s">%s</span>`, cls, html.EscapeString(name))
			} else {
				b.WriteString(html.EscapeString(name))
			}
			if note != "" {
				fmt.Fprintf(&b, `  <span class="si-design-note">%s</span>`, html.EscapeString(strings.TrimSpace(note)))
			}
			b.WriteString("\n")
		}
		b.WriteString("</pre>\n")
	case "console": // $ a command, # a comment, > a good line, ! a bad one, the rest output
		b.WriteString(`<pre class="si-design-console">`)
		for _, l := range lines {
			t := strings.TrimLeft(l, " ")
			switch {
			case strings.HasPrefix(t, "$ ") || t == "$":
				fmt.Fprintf(&b, `<span class="si-design-cmd">%s</span>`, html.EscapeString(l))
			case strings.HasPrefix(t, "# "):
				fmt.Fprintf(&b, `<span class="si-design-dim">%s</span>`, html.EscapeString(l))
			case strings.HasPrefix(t, "> "):
				fmt.Fprintf(&b, `<span class="si-design-ok">%s</span>`, html.EscapeString(strings.Replace(l, "> ", "", 1)))
			case strings.HasPrefix(t, "! "):
				fmt.Fprintf(&b, `<span class="si-design-bad">%s</span>`, html.EscapeString(strings.Replace(l, "! ", "", 1)))
			default:
				b.WriteString(html.EscapeString(l))
			}
			b.WriteString("\n")
		}
		b.WriteString("</pre>\n")
	}
	return b.String()
}

// splitDot splits a line on its · marks, trimmed ("a · · c" has an empty
// middle field).
func splitDot(l string) []string {
	f := dotRE.Split(l, -1)
	for i := range f {
		f[i] = strings.TrimSpace(f[i])
	}
	return f
}

// designFontsCSS are the three faces a design page uses, inlined, in the
// theme layer (fonts: or si.conf fonts: come after it and win).
func designFontsCSS() string {
	face := func(family, weights string, data []byte) string {
		return fmt.Sprintf("@font-face{font-family:\"%s\";font-style:normal;font-weight:%s;font-display:swap;src:url(data:font/woff2;base64,%s) format(\"woff2\")}\n",
			family, weights, base64.StdEncoding.EncodeToString(data))
	}
	return "@layer si.theme{\n" +
		face("Space Grotesk", "500 700", assets.SpaceGrotesk) +
		face("Inter", "400 700", assets.Inter) +
		face("JetBrains Mono", "400 600", assets.JetBrainsMono) +
		`:root,:root:not([data-si-mode]),:root[data-si-mode="dark"]{--si-font-heading:"Space Grotesk",ui-sans-serif,system-ui,sans-serif;--si-font-body:Inter,ui-sans-serif,system-ui,sans-serif;--si-font-mono:"JetBrains Mono",ui-monospace,Menlo,monospace;--si-heading-weight:700;--si-heading-tracking:-.02em}` +
		"\n}\n"
}
