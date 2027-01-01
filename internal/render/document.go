package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// Document renders a lab (`type: lab`): one readable page with a header, a
// table of contents, the guide and a footer. It reuses the deck pipeline
// (markdown, media modes, .md links, highlighter, Mermaid, theme, user CSS,
// live reload); slide machinery (steps, canvases, layouts) does not apply.
func Document(d *deck.Deck, opt Options) Result {
	if d.IsMindmap() {
		return Mindmap(d, opt)
	}
	if d.IsInfographic() {
		return Infographic(d, opt)
	}
	if d.IsDiagram() {
		return DiagramPage(d, opt)
	}
	if d.IsGreeting() {
		return GreetingPage(d, opt)
	}
	dr := &deckRenderer{d: d, opt: opt, doc: true, lastState: map[string][]string{}, words: map[string]bool{}, files: map[string]string{}}
	dr.md = dr.markdown()
	dr.resolveTheme()
	var body strings.Builder
	var toc []tocEntry
	sl, title := newSlugger(), html.UnescapeString(plain(dr.inline(d.Title())))
	if d.Meta.Type == "screenplay" || d.Meta.Type == "playscript" {
		h, entries := dr.scriptBody()
		body.WriteString(h)
		toc = append(toc, entries...)
	}
	if d.IsStatus() {
		body.WriteString(dr.statusBody(sl))
	}
	if d.Meta.Type == "transcript" && len(d.Slides) > 0 {
		body.WriteString(dr.transcriptPlayer(d.Meta, &slideCtx{s: d.Slides[0]}))
	}
	for _, s := range d.Slides { // one part per run of lines of one file
		if d.IsStatus() || d.Meta.Type == "screenplay" || d.Meta.Type == "playscript" {
			break // statusBody drew the board from d.Status
		}
		if d.Meta.Type == "quiz" {
			q := *s
			q.Body = quizPage(s.Body, d.Meta.Pass)
			s = &q
		}
		if d.Meta.Type == "transcript" || d.Meta.Type == "notes" {
			q := *s
			if d.Meta.Type == "notes" {
				q.Body = dr.notesMarkdown(s.Body)
			} else {
				q.Body = transcriptMarkdown(s.Body)
			}
			s = &q
		}
		if d.Meta.Type == "flashcard" {
			q := *s
			q.Body = flashcardPage(s.Body, d.Meta)
			s = &q
		}
		h, t := dr.docBody(s, sl, &title)
		body.WriteString(h)
		toc = append(toc, t...)
	}
	res := Result{}
	dr.finish(&res)
	res.HTML = dr.docPage(body.String(), toc, res.Problems)
	res.body, res.toc, res.labels = body.String(), toc, dr.labels
	return res
}

type tocEntry struct {
	level int
	id    string
	text  string // escaped plain text
}

var (
	calloutRE = regexp.MustCompile(`(?i)^\[!(note|tip|important|warning|caution)\]$`)
	docHeadRE = regexp.MustCompile(`(?s)<h([23])((?:\s[^>]*)?)>(.*?)</h[23]>`)
	attrIDRE  = regexp.MustCompile(`\sid="([^"]*)"`)
	// customIDRE is a heading's own id: "## Jitter {#jitter}"
	customIDRE = regexp.MustCompile(`\s*\{#([\p{L}][\p{L}\p{M}\p{N}_-]*)\}\s*$`)
)

// docBody renders one part of the lab body (paths relative to the part's
// file): the first H1 equal to *title moves to the page header (title is then
// cleared), GitHub alerts become callouts, a paragraph holding one image a
// figure, h2/h3 get ids from sl (shared by all parts) and anchors, and tables
// scroll inside their own box. Problems point at the line of the failing
// reference.
func (dr *deckRenderer) docBody(s *deck.Slide, sl slugger, title *string) (string, []tocEntry) {
	sc := &slideCtx{s: s}
	np, nw := len(dr.problems), len(dr.warnings)
	defer func() {
		lines := strings.Split(s.Body, "\n")
		for _, ps := range [][]deck.Problem{dr.problems[np:], dr.warnings[nw:]} {
			for i := range ps {
				if n := refLine(lines, ps[i].Msg); n > 0 || ps[i].Line == 0 { // else problemAt set the exact line
					ps[i].Line = s.BodyLine(n)
				}
			}
		}
	}()
	src := []byte(s.Body)
	doc := dr.md.Parser().Parse(text.NewReader(src))
	sandboxLinks(doc)
	dr.codeFeatures(doc, src, sc)
	dr.plugins(doc, src, s, sc)
	var img *deck.ImageAttrs
	anim, list := "", []string(nil) // animate: and steps: focus|deal|reorder|carousel, for the next block
	arrange := ""                   // arrange: for the next list
	for c := doc.FirstChild(); c != nil; {
		next := c.NextSibling()
		if _, isHTML := c.(*ast.HTMLBlock); !isHTML && arrange != "" {
			dr.arrangeList(c, arrange, sc, false)
			arrange = ""
		}
		if _, isHTML := c.(*ast.HTMLBlock); !isHTML && (anim != "" || list != nil) {
			c = dr.docMotion(doc, c, anim, list, src, sc)
			anim, list = "", nil
		}
		switch n := c.(type) {
		case *ast.Heading:
			if *title != "" && n.Level == 1 && strings.TrimSpace(textOf(n, src)) == strings.TrimSpace(*title) {
				doc.RemoveChild(doc, n) // it is the title: the header shows it
				*title = ""
			}
		case *ast.Blockquote:
			if cl := callout(n, src); cl != nil {
				doc.ReplaceChild(doc, n, cl)
			} else if dr.d.IsDemo() {
				if say := sayCallout(n, src); say != nil {
					doc.ReplaceChild(doc, n, say)
				}
			}
		case *ast.Paragraph:
			if fig := imageFigure(n, src, img); fig != nil {
				if im, ok := n.FirstChild().(*ast.Image); ok && string(im.Title) != "" {
					dr.numberFigure(fig.(*rawNode), string(im.Title), sl)
				}
				doc.ReplaceChild(doc, n, fig)
			}
		case *ast.HTMLBlock:
			if name, val, ok := deck.ParseDirective(blockText(n, src)); ok && name == "slides" {
				doc.ReplaceChild(doc, n, &rawNode{html: dr.embedSlides(val, s, sc)})
			} else if ok && name == "arrange" { // played once when scrolled into view (web/arrange.js)
				arrange = val
			} else if ok && name == "animate" { // played once when scrolled into view (web/build.js)
				anim = val
			} else if f := strings.Fields(val); ok && name == "steps" && len(f) > 0 && slices.Contains(deck.StepModes, f[0]) {
				list = f
			} else if ok && name == "image" { // sizes, places (and gives a video its poster=) the next image
				a, _ := deck.ParseImageAttrs(val) // the parser reports bad options
				img = &a
				c = next
				continue
			}
		}
		if _, isHTML := c.(*ast.HTMLBlock); !isHTML {
			img = nil
		}
		c = next
	}
	if dr.d.IsArchitecture() {
		dr.architecture(doc, src, sc)
	}
	if dr.d.IsDesign() {
		dr.design(doc, src)
	}
	var tables, quotes []ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if q, ok := n.(*ast.Blockquote); ok && entering && q.Parent() != doc { // an alert in a list item or a quote
			quotes = append(quotes, q)
		}
		if _, ok := n.(*east.Table); ok && entering {
			tables = append(tables, n)
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	for _, q := range quotes {
		if cl := callout(q.(*ast.Blockquote), src); cl != nil {
			q.Parent().ReplaceChild(q.Parent(), q, cl)
		}
	}
	for _, t := range tables { // a markdown table scrolls inside its own box; "Table: …" after it is its caption
		if p, ok := t.NextSibling().(*ast.Paragraph); ok && t.Parent() == doc {
			if cap, ok := strings.CutPrefix(strings.TrimSpace(textOf(p, src)), "Table:"); ok {
				doc.ReplaceChild(doc, p, &rawNode{html: dr.tableCaption(strings.TrimSpace(cap), sl)})
			}
		}
		if h, ok := t.FirstChild().(*east.TableHeader); ok && emptyRow(h) {
			h.SetAttributeString("hidden", "") // `| | |` header of a pandoc-style key/value table
		}
		w := &divNode{class: "si-table-wrap"}
		t.Parent().ReplaceChild(t.Parent(), t, w)
		w.AppendChild(w, t)
	}
	var buf bytes.Buffer
	dr.curDir = s.Dir
	if err := dr.md.Renderer().Render(&buf, src, doc); err != nil {
		dr.problem(sc, "render: %v", err)
	}
	h := dr.userPost(dr.postprocess(buf.String(), s.Dir, sc))
	var toc []tocEntry
	h = docHeadRE.ReplaceAllStringFunc(h, func(m string) string {
		g := docHeadRE.FindStringSubmatch(m)
		inner, attrs := g[3], g[2]
		if strings.Contains(attrs, `class="si-`) { // si's own heading (an architecture card): not a section
			return m
		}
		var id string
		if a := attrIDRE.FindStringSubmatch(attrs); a != nil { // ## Jitter {#jitter .wide}: goldmark's heading attributes
			id = html.UnescapeString(a[1])
			attrs = strings.Replace(attrs, a[0], "", 1)
			sl[id] = true
		} else if m := customIDRE.FindStringSubmatch(inner); m != nil { // ## Jitter {#jitter}: a fixed id for links and embeds
			inner = strings.TrimSpace(inner[:len(inner)-len(m[0])])
			id = m[1]
			sl[id] = true
		}
		txt := plain(inner)
		if id == "" {
			id = sl.slug(html.UnescapeString(txt))
		}
		toc = append(toc, tocEntry{int(g[1][0] - '0'), id, txt})
		if g[1] == "2" && dr.opt.Chapter != "" { // a book chapter: 3.1, 3.2, …
			dr.sec++
			num := fmt.Sprintf("%s.%d", dr.opt.Chapter, dr.sec)
			inner = `<span class="si-sec-num">` + num + `</span>` + inner
			toc[len(toc)-1].text = num + " " + txt
			dr.label(id, "Section "+num)
		} else if g[1] == "2" && dr.d.IsArchitecture() {
			if n := dr.d.Meta.Number; n != "off" && n != "false" { // a numbered section: 1, 2, 3 …
				dr.sec++
				inner = fmt.Sprintf(`<span class="si-arch-n">%d</span>`, dr.sec) + inner
				toc[len(toc)-1].text = fmt.Sprintf("%d. %s", dr.sec, txt)
			}
		} else if g[1] == "2" && dr.d.Meta.Type != "article" && (dr.opt.Guide == nil || !dr.opt.Guide.IsBook()) {
			inner = stepHeading(inner) // "Step 3: Pay" gets a numbered badge
		}
		return fmt.Sprintf(`<h%s id="%s"%s>%s<a class="si-anchor" href="#%s" aria-label="Link to this section">#</a></h%s>`, g[1], html.EscapeString(id), attrs, inner, html.EscapeString(id), g[1])
	})
	return h, toc
}

// docMotion marks block c of a document page for web/build.js: animate:
// on the block (explode and orbit on a list), a steps: list mode on a list
// (reorder: written in its new order, so the page without its script ends
// there too). It returns the node now in c's place.
func (dr *deckRenderer) docMotion(doc, c ast.Node, anim string, mode []string, src []byte, sc *slideCtx) ast.Node {
	l, isList := c.(*ast.List)
	if mode != nil {
		if !isList {
			dr.problem(sc, "steps: %s works on a list", mode[0])
		} else {
			dr.motion = true
			l.SetAttributeString("class", "si-steps-"+mode[0])
			if mode[0] == "reorder" {
				dr.reorder(l, mode[1:], src, &slideCtx{s: sc.s})
				var items []ast.Node
				for it := l.FirstChild(); it != nil; it = it.NextSibling() {
					items = append(items, it)
				}
				if v, ok := l.AttributeString("data-si-order"); ok {
					for _, o := range strings.Fields(fmt.Sprint(v)) {
						if i, err := strconv.Atoi(o); err == nil && i < len(items) {
							l.AppendChild(l, items[i]) // moves it to the end: the new order
						}
					}
				}
			}
		}
	}
	if anim == "" {
		return c
	}
	if anim == "explode" || anim == "orbit" {
		if !isList {
			dr.problem(sc, "animate: %s works on a list (one item per plate or orbit)", anim)
			return c
		}
		l.SetAttributeString("class", "si-"+anim)
	}
	dr.motion = true
	m := markBlock(c, "data-si-anim", anim, "si-animate")
	if m != c {
		doc.ReplaceChild(doc, c, m)
	}
	return m
}

// emptyRow reports whether every cell of a table row is empty.
func emptyRow(row ast.Node) bool {
	for c := row.FirstChild(); c != nil; c = c.NextSibling() {
		if c.HasChildren() {
			return false
		}
	}
	return true
}

// refLine is the 0-based index of the first line of a part that holds the
// file a problem message names ("missing file: x", "x is 3.1 MB, ..."); 0
// when there is none.
func refLine(lines []string, msg string) int {
	var ref string
	if r, ok := strings.CutPrefix(msg, "missing file: "); ok {
		ref, _, _ = strings.Cut(r, " (")
	} else if r, rest, ok := strings.Cut(msg, " is "); ok && strings.Contains(rest, " MB, inlined") {
		ref = r
	}
	if ref == "" {
		return 0
	}
	for i, l := range lines {
		if strings.Contains(l, ref) {
			return i
		}
	}
	return 0
}

// calloutIcons are the 24×24 stroke icons of the five callout kinds.
var calloutIcons = map[string]string{
	"note":      `<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><path d="M12 7.5h.01"/>`,
	"tip":       `<path d="M9 18h6"/><path d="M10 21h4"/><path d="M12 3a6 6 0 0 0-3.6 10.8c.6.5 1 1.2 1 2V16h5.2v-.2c0-.8.4-1.5 1-2A6 6 0 0 0 12 3z"/>`,
	"important": `<path d="M4 5h16v11H9l-5 4z"/><path d="M12 8v3.5"/><path d="M12 14h.01"/>`,
	"warning":   `<path d="M12 3.5 2.5 20h19z"/><path d="M12 10v4"/><path d="M12 17h.01"/>`,
	"caution":   `<path d="M8.2 3h7.6L21 8.2v7.6L15.8 21H8.2L3 15.8V8.2z"/><path d="M12 8v4.5"/><path d="M12 16h.01"/>`,
}

// callout turns a GitHub alert (a blockquote whose first line is `[!NOTE]`,
// `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` or `[!CAUTION]`) into a callout;
// nil for an ordinary quote.
func callout(bq *ast.Blockquote, src []byte) ast.Node {
	p, ok := bq.FirstChild().(*ast.Paragraph)
	if !ok || p.Lines().Len() == 0 {
		return nil
	}
	line := p.Lines().At(0)
	m := calloutRE.FindStringSubmatch(strings.TrimSpace(string(line.Value(src))))
	if m == nil {
		return nil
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
		bq.RemoveChild(bq, p)
	}
	kind := strings.ToLower(m[1])
	d := &divNode{class: "si-callout", attrs: [][2]string{{"data-kind", kind}}}
	d.AppendChild(d, &rawNode{html: fmt.Sprintf(`<p class="si-callout-title"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">%s</svg>%s</p>`,
		calloutIcons[kind], strings.ToUpper(kind[:1])+kind[1:])})
	for c := bq.FirstChild(); c != nil; {
		next := c.NextSibling()
		bq.RemoveChild(bq, c)
		d.AppendChild(d, c)
		c = next
	}
	return d
}

// slugger makes GitHub-style heading ids: lower case, spaces to hyphens,
// punctuation dropped; a repeated slug gets -2, -3, ...
type slugger map[string]bool

func newSlugger() slugger { return slugger{} }

func (s slugger) slug(t string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(t)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	id := b.String()
	if id == "" {
		id = "section"
	}
	base := id
	for n := 2; s[id]; n++ { // skip ids taken by an earlier heading, even a literal "clone-2"
		id = fmt.Sprintf("%s-%d", base, n)
	}
	s[id] = true
	return id
}

// pager links the previous and next lab of the same build (Options.Prev/Next).
func (dr *deckRenderer) pager() string {
	if dr.opt.Prev.Href == "" && dr.opt.Next.Href == "" {
		return ""
	}
	var b strings.Builder
	b.WriteString("<nav class=\"si-doc-pager\" aria-label=\"Other labs\">")
	for _, l := range []struct {
		DocLink
		rel, label string
	}{{dr.opt.Prev, "prev", "Previous"}, {dr.opt.Next, "next", "Next"}} {
		if l.Href != "" {
			fmt.Fprintf(&b, `<a rel="%s" href="%s"><small>%s</small><span>%s</span></a>`, l.rel, html.EscapeString(l.Href), l.label, html.EscapeString(l.Title))
		}
	}
	b.WriteString("</nav>\n")
	return b.String()
}

const searchIconSVG = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><circle cx="11" cy="11" r="6.5"/><path d="m16 16 4.5 4.5"/></svg>`

const modeIconSVG = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="8.5"/><path d="M12 3.5v17a8.5 8.5 0 0 0 0-17z" fill="currentColor"/></svg>`

func (dr *deckRenderer) docPage(body string, toc []tocEntry, problems []deck.Problem) []byte {
	d, m := dr.d, dr.d.Meta
	g := dr.opt.Guide
	kind := m.Type
	body, shared := shareMedia(body)
	if g != nil {
		dr.guidePager()
	}
	var b bytes.Buffer
	modeAttr := dr.head(&b)
	mmCSS := ""
	if dr.mindmap {
		mmCSS = assets.MindmapCSS
	}
	if g != nil && g.IsCourse() {
		mmCSS += assets.CourseCSS
	}
	if dr.infographic || dr.chart {
		mmCSS += assets.InfographicCSS
	}
	if dr.diagram {
		mmCSS += assets.DiagramCSS
	}
	if dr.scene {
		mmCSS += assets.SceneCSS
	}
	if dr.model3d {
		mmCSS += assets.Model3DCSS
	}
	if dr.arrange {
		mmCSS += assets.ArrangeCSS
	}
	if dr.motion {
		mmCSS += assets.BuildCSS
	}
	if dr.flashcard {
		mmCSS += assets.FlashcardCSS + dr.helperCSS() // a card's canvas: its state rules
	}
	if kind == "screenplay" || kind == "playscript" {
		mmCSS += scriptFontsCSS() + assets.ScriptCSS
	}
	mmCSS += dr.greetingCSS() + dr.adocCSS()
	if kind == "transcript" || kind == "notes" {
		mmCSS += assets.TranscriptCSS
	}
	designFonts := ""
	if dr.designEmbed && !dr.d.IsDesign() { // an embedded design page: its look, the host's fonts
		mmCSS += assets.DesignCSS
	}
	if dr.d.IsDesign() {
		mmCSS += assets.DesignCSS
		if dr.fontsCSS == "" { // fonts: (or si.conf's) wins over the design faces
			designFonts = designFontsCSS()
		}
	}
	b.WriteString(`<style id="si-css">` + "\n" + assets.LayerOrder + assets.DocCSS + dr.themeCSS + designFonts + dr.accentCSS() + mmCSS + "</style>\n")
	dr.codewinCSS(&b)
	dr.videoplayerCSS(&b)
	dr.timelineCSS(&b)
	dr.userAndMode(&b, modeAttr)
	bodyAttrs := fmt.Sprintf(` data-si-doc="%s"`, html.EscapeString(kind))
	if pl := dr.pageLayout(); pl != "" && pl != "classic" {
		bodyAttrs += fmt.Sprintf(` data-si-page="%s"`, html.EscapeString(pl))
	}
	if kind == "playscript" {
		format := m.ScriptFormat
		if format == "" {
			format = "modern"
		}
		bodyAttrs += fmt.Sprintf(` data-si-script-format="%s"`, html.EscapeString(format))
	}
	if g != nil && g.IsBook() {
		bp := dr.opt.bookPage
		if bp == "" {
			bp = "chapter"
		}
		bodyAttrs += fmt.Sprintf(` data-si-book="%s"`, bp)
	}
	if g != nil {
		bodyAttrs += fmt.Sprintf(` data-si-guide="%s" data-si-page="%s"`, html.EscapeString(guideRel(g, g.Home())+"|"+g.Meta.Title), html.EscapeString(guideRel(g, d.Path)))
		if g.IsCourse() {
			bodyAttrs += ` data-si-course`
		}
	}
	if dr.opt.Checks {
		bodyAttrs += ` data-si-checks` // si play: a lab check's ✓ Check runs it (doc.js, POST /_si/check)
	}
	if wm := dr.watermark(nil); wm != "" { // labs, articles, guides, books, demos: one fixed layer, repeated on every printed page
		var decls []string
		if dr.wmImg != "" {
			decls = append(decls, `--si-wm-img:url("`+dr.wmImg+`")`)
		}
		if m.WatermarkOpacity != "" {
			decls = append(decls, "--si-wm-opacity:"+m.WatermarkOpacity)
		}
		if len(decls) > 0 {
			fmt.Fprintf(&b, "<style id=\"si-wm\">.si-doc{%s}</style>\n", strings.Join(decls, ";"))
		}
		fmt.Fprintf(&b, "</head>\n<body class=\"si-doc\"%s>\n%s", bodyAttrs, strings.Replace(wm, `class="si-watermark `, `class="si-watermark si-doc-wm `, 1))
	} else {
		fmt.Fprintf(&b, "</head>\n<body class=\"si-doc\"%s>\n", bodyAttrs)
	}

	var meta []string
	byline := []string{m.Author, m.Date, m.Version}
	if g != nil { // a guide page's byline shows only what the page itself sets
		for i, inherited := range []string{g.Meta.Author, g.Meta.Date, g.Meta.Version} {
			if byline[i] == inherited {
				byline[i] = ""
			}
		}
	}
	for i, v := range byline {
		for _, part := range strings.Split(v, "·") { // "A · B" is two items: CSS draws the separators
			if part = strings.TrimSpace(part); part != "" {
				meta = append(meta, "<span>"+html.EscapeString(part)+"</span>")
			}
		}
		if e := strings.TrimSpace(m.Email); i == 0 && v != "" && e != "" { // after the author it belongs to
			meta = append(meta, `<span class="si-doc-email"><a href="mailto:`+html.EscapeString(e)+`">`+html.EscapeString(e)+`</a></span>`)
		}
	}
	if kind == "article" {
		meta = append(meta, fmt.Sprintf(`<span class="si-reading-time">%d min read</span>`, readingTime(body)))
	}
	if kind == "status" {
		meta = nil // the board's meta row is its pills
	}
	metaHTML := ""
	if len(meta) > 0 {
		metaHTML = fmt.Sprintf("<p class=\"si-doc-meta\">%s</p>\n", strings.Join(meta, ""))
	}
	lede := ""
	if desc := strings.TrimSpace(firstNonEmpty(m.Description, subtitleOf(kind, m.Subtitle))); desc != "" && kind != "lab" {
		lede = "<p class=\"si-lede\">" + dr.inline(desc) + "</p>\n"
	}
	modeBtn := `<button type="button" class="si-doc-search" data-si-action="search" title="Search (/)" aria-label="Search">` + searchIconSVG + `<span>Search</span><kbd>/</kbd></button>` +
		`<button type="button" class="si-doc-mode" data-si-action="mode" title="Light / dark (d)" aria-label="Light / dark">` + modeIconSVG + "</button>\n"
	tocHTML := ""
	h2s := 0
	for _, e := range toc {
		if e.level == 2 {
			h2s++
		}
	}
	if len(toc) > 0 && kind != "status" && kind != "architecture" && kind != "design" && kind != "task" && kind != "flashcard" && kind != "notes" && kind != "screenplay" && kind != "playscript" && (kind != "article" || h2s >= 3) {
		var t strings.Builder
		t.WriteString("<nav class=\"si-doc-toc\" aria-label=\"On this page\"><details open><summary>On this page</summary>\n<ol>\n")
		for _, e := range toc {
			fmt.Fprintf(&t, "<li class=\"si-toc-h%d\"><a href=\"#%s\">%s</a></li>\n", e.level, e.id, e.text)
		}
		t.WriteString("</ol></details></nav>\n")
		tocHTML = t.String()
	}

	if g != nil && g.IsCourse() {
		var sb strings.Builder
		dr.coursePage(&sb, body, lede)
		b.WriteString(sb.String())
	} else if g != nil && g.IsSite() {
		var sb strings.Builder
		dr.sitePage(&sb, body, lede, metaHTML, tocHTML)
		b.WriteString(sb.String())
	} else if g != nil {
		if m.Header != "off" {
			if h := dr.partial("_header.md"); h != "" {
				b.WriteString("<div class=\"si-doc-site\"><div class=\"si-doc-site-in\">" + h + "</div></div>\n")
			}
		}
		home := pageHref(d.Path, g.Home())
		if g.IsBook() {
			home = pageHref(d.Path, filepath.Join(g.Dir, "index.md"))
		}
		fmt.Fprintf(&b, "<div class=\"si-doc-guidebar\"><a class=\"si-doc-guide\" href=\"%s\">%s</a>", html.EscapeString(home), html.EscapeString(g.Meta.Title))
		if v := firstNonEmpty(g.Meta.Edition, g.Meta.Version); v != "" {
			fmt.Fprintf(&b, "<span class=\"si-doc-ver\">%s</span>", html.EscapeString(v))
		}
		if g.IsBook() {
			b.WriteString(`<nav class="si-book-bar" aria-label="Book">`)
			for _, l := range [][3]string{{"index.md", "Cover", "cover"}, {"contents.md", "Contents", "contents"}, {"book-index.md", "Index", "index"}} {
				cur := ""
				if dr.opt.bookPage == l[2] {
					cur = ` aria-current="page"`
				}
				fmt.Fprintf(&b, `<a href="%s"%s>%s</a>`, html.EscapeString(pageHref(d.Path, filepath.Join(g.Dir, l[0]))), cur, l[1])
			}
			if dr.opt.BookPDF != "" {
				r, _ := filepath.Rel(filepath.Dir(d.Path), filepath.Join(g.Dir, dr.opt.BookPDF))
				fmt.Fprintf(&b, `<a class="si-book-pdf" href="%s" download>PDF</a>`, html.EscapeString(filepath.ToSlash(r)))
			}
			b.WriteString(`</nav>`)
		}
		b.WriteString(modeBtn + "</div>\n")
		side := dr.opt.bookPage == ""
		layout := "guide"
		if !side {
			layout = "book-page"
		}
		layoutAttrs, navAttrs := dr.guideNavAttrs(g)
		fmt.Fprintf(&b, "<div class=\"si-doc-layout\" data-layout=\"%s\"%s>\n", layout, layoutAttrs)
		if side {
			fmt.Fprintf(&b, "<nav class=\"si-doc-nav\" aria-label=\"%s\"%s><details open><summary>Contents <small class=\"si-doc-progress\"></small></summary>\n%s\n</details></nav>\n",
				html.EscapeString(g.Meta.Title), navAttrs, navTree(g, d.Path, toc))
		}
		b.WriteString("<main class=\"si-doc-body\">\n" + guideCrumb(g, d.Path))
		if dr.opt.Chapter != "" {
			fmt.Fprintf(&b, "<span class=\"si-book-chap\">%s %s</span>\n", html.EscapeString(dr.opt.ChapterKind), html.EscapeString(dr.opt.Chapter))
		}
		if dr.opt.bookPage != "cover" && dr.opt.bookPage != "book" {
			fmt.Fprintf(&b, "<h1 class=\"si-doc-title\">%s</h1>\n%s%s", dr.inline(d.Title()), lede, metaHTML)
		}
		b.WriteString(body + dr.pager())
		if m.EditURL != "" {
			r, _ := filepath.Rel(g.Dir, d.Path)
			fmt.Fprintf(&b, "<p class=\"si-doc-edit\"><a href=\"%s\">Edit this page</a></p>\n", html.EscapeString(strings.TrimRight(m.EditURL, "/")+"/"+filepath.ToSlash(r)))
		}
		if side {
			b.WriteString("</main>\n" + tocHTML + "</div>\n")
		} else {
			b.WriteString("</main>\n</div>\n")
		}
		if m.FooterPage != "off" {
			if f := dr.partial("_footer.md"); f != "" {
				b.WriteString("<div class=\"si-doc-sitefoot\"><div class=\"si-doc-site-in\">" + f + "</div></div>\n")
			}
		}
	} else {
		b.WriteString("<header class=\"si-doc-head\"><div class=\"si-doc-head-in\">\n")
		if kind == "design" {
			b.WriteString(dr.designHead(m, d.Title()) + metaHTML)
		} else {
			fmt.Fprintf(&b, "<h1 class=\"si-doc-title\">%s</h1>\n%s%s", dr.inline(d.Title()), lede, metaHTML)
		}
		if d.IsDemo() {
			b.WriteString(demoFacts(m))
		}
		b.WriteString(modeBtn + "</div></header>\n<div class=\"si-doc-layout\">\n")
		if kind == "design" {
			b.WriteString("<main class=\"si-doc-body si-design\">\n" + body + dr.pager() + "</main>\n" + tocHTML + "</div>\n")
		} else if kind == "article" || kind == "architecture" || kind == "status" || kind == "task" || kind == "flashcard" || kind == "transcript" || kind == "notes" {
			b.WriteString("<main class=\"si-doc-body\">\n" + body + dr.pager() + "</main>\n" + tocHTML + "</div>\n")
		} else {
			b.WriteString(tocHTML + "<main class=\"si-doc-body\">\n" + body + dr.pager() + "</main>\n</div>\n")
		}
	}
	var foot []string
	if c := copyrightLine(m.Year, m.Copyright); c != "" {
		foot = append(foot, "<span>"+html.EscapeString(c)+"</span>")
	}
	if f := strings.TrimSpace(m.Footer); f != "" && f != "off" {
		foot = append(foot, "<span>"+html.EscapeString(f)+"</span>")
	}
	fmt.Fprintf(&b, "<footer class=\"si-doc-foot\">%s</footer>\n", strings.Join(foot, ""))
	b.WriteString(`<div class="si-doc-find" role="dialog" aria-label="Search" hidden><div class="si-doc-find-box"><input class="si-doc-find-input" type="search" placeholder="Search this page and the others…" aria-label="Search" autocomplete="off" spellcheck="false"><ol class="si-doc-find-list" role="listbox"></ol><p class="si-doc-find-hint">↑ ↓ to choose · Enter to open · Esc to close</p></div></div>` + "\n")
	b.WriteString(dr.searchScript())
	b.WriteString(shared)
	dr.problemsBanner(&b, problems)
	dr.mermaidScript(&b)
	b.WriteString("<script>\n" + assets.DocJS + "</script>\n")
	if m.HasFeature("t2s") {
		b.WriteString(t2sScript(m, dr.opt.VoiceServer))
	}
	if dr.opt.Terminal && (kind == "lab" || m.Sandbox != "") { // si play / a class seat: the drawer beside the lab
		b.WriteString("<script>\nwindow.SI_LAB = " + labConfig(m, dr.opt.LabServer) + ";\n" + docTermJS + labWorkspaceJS + "</script>\n")
	}
	if dr.motion {
		b.WriteString("<script>\n" + assets.BuildJS + "</script>\n")
	}
	if dr.flashcard {
		b.WriteString("<script>\n" + assets.FlashcardJS + "</script>\n")
	}
	if kind == "transcript" {
		b.WriteString("<script>\n" + assets.TranscriptJS + "</script>\n")
	}
	if g != nil && g.IsCourse() {
		if w := dr.webhookConfig(g); w != "" { // before course.js, which reports to it
			b.WriteString("<script>\nwindow.SI_WEBHOOK = " + w + ";\n" + assets.WebhookJS + "</script>\n")
		}
		b.WriteString("<script>\n" + assets.CourseJS + "</script>\n")
	}
	if dr.mindmap {
		b.WriteString(dr.mindmapScripts())
	}
	dr.codewinJS(&b)
	dr.videoplayerJS(&b)
	dr.timelineJS(&b)
	dr.reload(&b)
	b.WriteString("</body>\n</html>\n")
	return b.Bytes()
}

// navValue is a navigator's nav: (from _nav.md, _site.md or _course.md),
// else si.conf nav:.
func (dr *deckRenderer) navValue(g *deck.Guide) deck.NavLayout {
	v := g.Meta.Nav
	if v == "" && dr.opt.Config != nil {
		v = dr.opt.Config.Nav
	}
	n, err := deck.ParseNav(v)
	if err != nil {
		dr.problem(nil, "%v", err)
	}
	return n
}

// guideNavAttrs are the attributes nav: puts on a guide's (or book's) layout
// (position, not sticky) and on its navigation (accordion, collapsed,
// numbered); empty without nav:.
func (dr *deckRenderer) guideNavAttrs(g *deck.Guide) (layout, nav string) {
	n := dr.navValue(g)
	if n.Pos != "" && n.Pos != "left" {
		layout += ` data-nav="` + n.Pos + `"`
	}
	if n.StickySet && !n.Sticky {
		layout += ` data-nav-static`
	}
	for _, f := range []struct {
		on   bool
		name string
	}{{n.Accordion, "accordion"}, {n.Collapsed, "collapsed"}, {n.Numbered, "numbered"}} {
		if f.on {
			nav += " data-" + f.name
		}
	}
	return layout, nav
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

// sayCallout turns a demo's `> Say: "…"` quote into a speech callout: what the
// presenter says to the room, verbatim. nil for any other quote.
func sayCallout(bq *ast.Blockquote, src []byte) ast.Node {
	p, ok := bq.FirstChild().(*ast.Paragraph)
	if !ok || !strings.HasPrefix(strings.TrimSpace(textOf(p, src)), "Say:") {
		return nil
	}
	for c := p.FirstChild(); c != nil; c = c.NextSibling() { // drop the "Say:" lead-in
		if t, ok := c.(*ast.Text); ok {
			v := string(t.Segment.Value(src))
			if i := strings.Index(v, "Say:"); i >= 0 {
				start := t.Segment.Start + i + len("Say:")
				for start < t.Segment.Stop && src[start] == ' ' {
					start++
				}
				t.Segment = t.Segment.WithStart(start)
				break
			}
		}
	}
	d := &divNode{class: "si-say"}
	d.AppendChild(d, &rawNode{html: `<p class="si-say-label">Say</p>`})
	for c := bq.FirstChild(); c != nil; {
		next := c.NextSibling()
		bq.RemoveChild(bq, c)
		d.AppendChild(d, c)
		c = next
	}
	return d
}

// demoFacts is the session / slides / duration block under a demo's title.
func demoFacts(m deck.Meta) string {
	var rows []string
	for _, kv := range [][2]string{{"Session", m.Session}, {"Slides", m.SlidesRef}, {"Duration", m.Duration}} {
		if strings.TrimSpace(kv[1]) != "" {
			rows = append(rows, fmt.Sprintf("<div><dt>%s</dt><dd>%s</dd></div>", kv[0], html.EscapeString(kv[1])))
		}
	}
	if len(rows) == 0 {
		return ""
	}
	return `<dl class="si-demo-facts">` + strings.Join(rows, "") + "</dl>\n"
}

// subtitleOf is the line under the title of an architecture page or a
// status board (subtitle:); other documents show only description:.
func subtitleOf(kind, sub string) string {
	if kind == "architecture" || kind == "status" {
		return sub
	}
	return ""
}

// T2SMark starts a page's feature: t2s settings; si build puts the voiced
// sentences right after it ("audio":[…],).
const T2SMark = "window.SI_T2S = {"

// t2sScript is the Listen bar of feature: t2s: its settings and runtime. In
// si play (server) the page asks /_si/t2s for each sentence's voice.
func t2sScript(m deck.Meta, server bool) string {
	cfg, _ := json.Marshal(map[string]any{"highlight": m.T2SHighlight, "rate": m.T2SRate, "voice": m.T2SVoice, "engine": m.Voice, "server": server})
	return "<script>\n" + T2SMark + string(cfg[1:]) + ";\n" + assets.T2SJS + "</script>\n"
}

// pageLayout is how the page is arranged (RULES §15 page-layout:): the page's
// own page-layout:, else si.conf's, else the one its theme is made for.
func (dr *deckRenderer) pageLayout() string {
	if v := dr.d.Meta.PageLayout; v != "" {
		return v
	}
	if dr.opt.Config != nil && dr.opt.Config.PageLayout != "" {
		return dr.opt.Config.PageLayout
	}
	return assets.Themes[dr.themeName].Page
}
