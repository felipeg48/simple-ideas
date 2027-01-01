package render

import (
	"bytes"
	"fmt"
	"github.com/felipeg48/simple-ideas/internal/config"
	"html"
	"math"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/mdx"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// divNode wraps blocks: a build step or a column.
type divNode struct {
	ast.BaseBlock
	class     string
	attrs     [][2]string
	tag       string // "" is div; plugins use details, dialog, section
	open      string // raw HTML written right after the opening tag (a summary, a close button)
	cardSteps int    // -1: ordinary grid; 0: one card per click; positive: first N together
}

// rawNode is pre-rendered HTML: an inlined SVG canvas or a state-only step.
type rawNode struct {
	ast.BaseBlock
	html  string
	media bool
}

var (
	kindDiv = ast.NewNodeKind("SIDiv")
	kindRaw = ast.NewNodeKind("SIRaw")
)

func (n *divNode) Kind() ast.NodeKind         { return kindDiv }
func (n *divNode) Dump(src []byte, level int) { ast.DumpHelper(n, src, level, nil, nil) }
func (n *rawNode) Kind() ast.NodeKind         { return kindRaw }
func (n *rawNode) Dump(src []byte, level int) { ast.DumpHelper(n, src, level, nil, nil) }
func (n *rawNode) IsRaw() bool                { return true }
func (r *nodeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindDiv, r.div)
	reg.Register(kindRaw, r.raw)
	reg.Register(ast.KindFencedCodeBlock, r.fence)
}

// nodeRenderer renders the custom nodes and fenced code (highlighting, mermaid).
type nodeRenderer struct{ dr *deckRenderer }

func (r *nodeRenderer) div(
	w util.BufWriter, _ []byte, node ast.Node, entering bool,
) (ast.WalkStatus, error) {
	n := node.(*divNode)
	tag := n.tag
	if tag == "" {
		tag = "div"
	}
	if entering {
		fmt.Fprintf(w, `<%s class="%s"`, tag, n.class)
		for _, a := range n.attrs {
			if a[1] == "" && (a[0] == "hidden" || a[0] == "open") {
				fmt.Fprintf(w, ` %s`, a[0])
				continue
			}
			fmt.Fprintf(w, ` %s="%s"`, a[0], html.EscapeString(a[1]))
		}
		w.WriteString(">\n" + n.open)
	} else {
		w.WriteString("</" + tag + ">\n")
	}
	return ast.WalkContinue, nil
}

func (r *nodeRenderer) raw(
	w util.BufWriter, _ []byte, node ast.Node, entering bool,
) (ast.WalkStatus, error) {
	if entering {
		w.WriteString(node.(*rawNode).html)
		w.WriteString("\n")
	}
	return ast.WalkSkipChildren, nil
}

func (r *nodeRenderer) fence(
	w util.BufWriter, src []byte, node ast.Node, entering bool,
) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)
	lang := fenceLang(n, src)
	var code bytes.Buffer
	for i := 0; i < n.Lines().Len(); i++ {
		seg := n.Lines().At(i)
		code.Write(seg.Value(src))
	}
	body := strings.TrimRight(code.String(), "\n")
	if lang == "mermaid" && r.dr.d.Meta.Mermaid != "off" {
		r.dr.mermaid = true
		fmt.Fprintf(w, "<pre class=\"si-mermaid\">%s</pre>\n", html.EscapeString(body))
		return ast.WalkSkipChildren, nil
	}
	if lang == "chart" {
		group := r.dr.charts[n]
		if group == nil { // a fence the grouping pass did not see (in a list, a quote)
			attrs := map[string]string{}
			if n.Info != nil {
				attrs = fenceAttrs(string(n.Info.Segment.Value(src)))
			}
			group = []chartSrc{{attrs: attrs, body: body}}
		}
		w.WriteString(r.dr.chartFence(group))
		return ast.WalkSkipChildren, nil
	}
	if lang == "3d" {
		attrs := map[string]string{}
		if n.Info != nil {
			attrs = fenceAttrs(string(n.Info.Segment.Value(src)))
		}
		w.WriteString(r.dr.model3dFence(attrs, body, func(p string) { r.dr.problemAt(r.dr.cur, n, src, "%s", p) }))
		return ast.WalkSkipChildren, nil
	}
	if lang == "scene" {
		attrs := map[string]string{}
		if n.Info != nil {
			attrs = fenceAttrs(string(n.Info.Segment.Value(src)))
		}
		w.WriteString(r.dr.sceneFence(attrs, body, func(p string) { r.dr.problemAt(r.dr.cur, n, src, "%s", p) }))
		return ast.WalkSkipChildren, nil
	}
	if deck.IsDiagramKind(lang) {
		attrs := map[string]string{}
		if n.Info != nil {
			attrs = fenceAttrs(string(n.Info.Segment.Value(src)))
		}
		if r.dr.designPics[n] && attrs["width"] == "" { // beside its source on a design page: laid out narrower
			attrs["width"] = "600"
		}
		w.WriteString(r.dr.diagramFence(lang, attrs, body, func(p string) { r.dr.problemAt(r.dr.cur, n, src, "%s", p) }))
		return ast.WalkSkipChildren, nil
	}
	if sh := r.dr.cw[n]; sh != nil {
		w.WriteString(r.dr.cwFence(sh))
		return ast.WalkSkipChildren, nil
	}
	if lang == "mindmap" {
		dir := r.dr.curDir
		if dir == "" {
			dir = filepath.Dir(r.dr.d.Path)
		}
		attrs := map[string]string{}
		if n.Info != nil {
			attrs = fenceAttrs(string(n.Info.Segment.Value(src)))
		}
		w.WriteString(r.dr.mindmapFence(body, attrs, dir))
		return ast.WalkSkipChildren, nil
	}
	if lang == "timeline" {
		dir := r.dr.curDir
		if dir == "" {
			dir = filepath.Dir(r.dr.d.Path)
		}
		attrs := map[string]string{}
		if n.Info != nil {
			attrs = fenceAttrs(string(n.Info.Segment.Value(src)))
		}
		w.WriteString(`<figure class="si-figure si-tl-figure">` + r.dr.timelineFence(body, attrs, dir) + "</figure>\n")
		return ast.WalkSkipChildren, nil
	}
	if lang == "infographic" {
		dir := r.dr.curDir
		if dir == "" {
			dir = filepath.Dir(r.dr.d.Path)
		}
		attrs := map[string]string{}
		if n.Info != nil {
			attrs = fenceAttrs(string(n.Info.Segment.Value(src)))
		}
		w.WriteString(r.dr.infographicFence(body, attrs, dir))
		return ast.WalkSkipChildren, nil
	}
	if lang == "flashcard" {
		attrs := map[string]string{}
		if n.Info != nil {
			attrs = fenceAttrs(string(n.Info.Segment.Value(src)))
		}
		w.WriteString(r.dr.flashcardFence(body, attrs, r.dr.cur))
		return ast.WalkSkipChildren, nil
	}
	if lang == "quiz" && r.dr.doc {
		attrs := map[string]string{}
		if n.Info != nil {
			attrs = fenceAttrs(string(n.Info.Segment.Value(src)))
		}
		w.WriteString(r.dr.quizHTML(body, attrs["pass"]))
		return ast.WalkSkipChildren, nil
	}
	if designFences[lang] && r.dr.doc && r.dr.d.IsDesign() {
		w.WriteString(r.dr.designFence(lang, body))
		return ast.WalkSkipChildren, nil
	}
	if lang == "stage" || (lang == "flow" && (r.dr.d.IsArchitecture() || r.dr.d.IsDesign())) { // architecture and design pages call the stage fence flow
		r.dr.stageN++
		svg, stepOps, err := genStage(body, r.dr.stageN)
		if err != nil {
			r.dr.problems = append(r.dr.problems, deck.Problem{File: r.dr.d.Path, Msg: "stage: " + err.Error()})
			fmt.Fprintf(w, "<figure class=\"si-figure\"><pre class=\"si-code\">stage: %s</pre></figure>\n", html.EscapeString(err.Error()))
			return ast.WalkSkipChildren, nil
		}
		fmt.Fprintf(w, "<figure class=\"si-figure\">%s</figure>\n", svg)
		// emit one state-step span per `step` line, numbered after the slide's
		// existing steps, so deck.js drives the generated canvas's data-state.
		if sc := r.dr.cur; sc != nil && len(stepOps) > 0 {
			for i, ops := range stepOps {
				fmt.Fprintf(w, `<span class="si-step si-state" data-step="%d" data-ops="%s" hidden></span>`+"\n",
					sc.steps+1+i, html.EscapeString(ops))
			}
			sc.steps += len(stepOps)
			sc.ops = append(sc.ops, stepOps...)
		}
		return ast.WalkSkipChildren, nil
	}
	attrs := map[string]string{}
	if n.Info != nil {
		attrs = fenceAttrs(string(n.Info.Segment.Value(src)))
	}
	if r.dr.doc { // a document: a header bar with the title or language and a copy button
		shown := langName(lang)
		if r.dr.d.IsDemo() && (lang == "text" || lang == "output") {
			shown = "expected output" // a demo: what the room should see
		}
		label := `<span class="si-code-lang">` + html.EscapeString(shown) + `</span>`
		if t := attrs["title"]; t != "" {
			label = `<span class="si-code-title">` + html.EscapeString(t) + `</span>` + label
		}
		if u := attrs["src"]; strings.HasPrefix(u, "https://") {
			label += `<a class="si-src" href="` + html.EscapeString(u) + `" title="` + html.EscapeString(u) + `">source</a>`
		}
		fmt.Fprintf(w, `<div class="si-codeblock"><div class="si-code-head">%s<button type="button" class="si-copy" aria-label="Copy code">Copy</button></div>`, label)
		defer w.WriteString("</div>\n")
	}
	if lang != "" {
		tab := ""
		if t := attrs["tab"]; t != "" { // a lab: the shell tab its Run types into
			tab = ` data-tab="` + html.EscapeString(t) + `"`
		}
		for _, k := range []string{"file", "line", "lines", "after"} { // a lab: Put in file at line(s)
			if v := attrs[k]; v != "" {
				tab += ` data-` + k + `="` + html.EscapeString(v) + `"`
			}
		}
		fmt.Fprintf(w, `<pre class="si-code" data-lang="%s"%s><code class="language-%s">`, html.EscapeString(lang), tab, html.EscapeString(lang))
	} else {
		w.WriteString(`<pre class="si-code"><code>`)
	}
	w.WriteString(r.dr.codeHTML(body, lang, attrs, r.dr.callouts[n]))
	w.WriteString("</code></pre>\n")
	return ast.WalkSkipChildren, nil
}

func (dr *deckRenderer) markdown() goldmark.Markdown {
	return mdx.New(dr.mdOptions(), goldmark.WithRendererOptions(
		renderer.WithNodeRenderers(util.Prioritized(&nodeRenderer{dr: dr}, 100)),
	))
}

// mdOptions are the page's opt-in Markdown parts: its own typographer: and
// math: first, then si.conf's markdown.typographer / markdown.math.
func (dr *deckRenderer) mdOptions() mdx.Options {
	var o mdx.Options
	if dr.opt.Config != nil {
		o.Typographer, o.NoMath = dr.opt.Config.Typographer, dr.opt.Config.NoMath
	}
	if dr.d != nil {
		if v, ok := boolWord(dr.d.Meta.Typographer); ok {
			o.Typographer = v
		}
		if v, ok := boolWord(dr.d.Meta.Math); ok {
			o.NoMath = !v
		}
	}
	return o
}

// boolWord reads on/off, true/false, yes/no.
func boolWord(v string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "on", "true", "yes":
		return true, true
	case "off", "false", "no":
		return false, true
	}
	return false, false
}

// slideCtx is the per-slide state of the body transform.
type slideCtx struct {
	s        *deck.Slide
	steps    int
	ops      []string // every step's state ops, in order
	canvases []canvasRef
	cols     bool
}

type canvasRef struct {
	path string
	base []string
}

// toHTML converts a slide body: directives become steps, columns and canvases.
func (dr *deckRenderer) toHTML(md string, sc *slideCtx) string {
	src := []byte(md)
	doc := dr.md.Parser().Parse(text.NewReader(src))
	sandboxLinks(doc)
	if sc != nil {
		dr.fnSeq++
		doc.OwnerDocument().AddMeta(mdx.FootnotePrefix, fmt.Sprintf("n%d-", dr.fnSeq)) // footnote ids unique on the page
		dr.slideBlocks(doc, src)
		dr.transform(doc, src, sc)
	}
	defer func(prev *slideCtx) { dr.cur = prev }(dr.cur) // a nested inline() leaves the slide being rendered as it was
	dr.cur = sc                                          // the stage fence reads/updates this slide's step count
	if sc != nil && sc.s != nil {
		dr.curDir = sc.s.Dir
	}
	var buf bytes.Buffer
	if err := dr.md.Renderer().Render(&buf, src, doc); err != nil {
		dr.problem(sc, "render: %v", err)
	}
	return dr.userPost(buf.String())
}

// userPost runs the project's si.conf postprocess.NAME rules (RULES §49)
// on a rendered block of the page: find and replace, never code.
func (dr *deckRenderer) userPost(h string) string {
	if dr.post == nil {
		dr.post = []config.Postprocess{}
		if dr.d != nil && dr.d.Path != "" {
			dr.post = deck.ProjectExtensions(dr.d.Path).Postprocess
		}
	}
	for _, p := range dr.post {
		h = p.Find.ReplaceAllString(h, p.Replace)
	}
	if dr.d != nil && isAdocPath(dr.d.Path) && (dr.opt.Guide == nil || !dr.opt.Guide.IsBook()) { // a book indexes them (finishBook)
		h = plainIndexTerms(h)
	}
	return h
}

func isAdocPath(p string) bool {
	e := strings.ToLower(filepath.Ext(p))
	return e == ".adoc" || e == ".asciidoc"
}

// slideBlocks gives a slide's headings ids (their own {#id}, else a slug
// unique in the deck, so links and xrefs can reach them) and turns GitHub
// alerts into callouts, as documents do.
func (dr *deckRenderer) slideBlocks(doc ast.Node, src []byte) {
	if dr.deckSlugs == nil {
		dr.deckSlugs = newSlugger()
	}
	var quotes []*ast.Blockquote
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Heading:
			if v, ok := n.AttributeString("id"); ok {
				if id, ok := v.([]byte); ok {
					dr.deckSlugs[string(id)] = true
				}
			} else {
				n.SetAttributeString("id", []byte(dr.deckSlugs.slug(textOf(n, src))))
			}
			return ast.WalkSkipChildren, nil
		case *ast.Blockquote:
			quotes = append(quotes, n)
		}
		return ast.WalkContinue, nil
	})
	for _, q := range quotes {
		if cl := callout(q, src); cl != nil && q.Parent() != nil {
			q.Parent().ReplaceChild(q.Parent(), q, cl)
		}
	}
}

// inline renders a single line of inline markdown (a heading).
func (dr *deckRenderer) inline(s string) string {
	h := strings.TrimSpace(dr.toHTML(s, nil))
	h = strings.TrimPrefix(h, "<p>")
	return strings.TrimSuffix(h, "</p>")
}

func blockText(n ast.Node, src []byte) string {
	var b strings.Builder
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		seg := lines.At(i)
		b.Write(seg.Value(src))
	}
	if hb, ok := n.(*ast.HTMLBlock); ok && hb.HasClosure() {
		b.Write(hb.ClosureLine.Value(src))
	}
	return strings.TrimSpace(b.String())
}

type placed struct {
	node ast.Node
	col  int
}

// transform walks the top-level blocks of a slide body and applies the body
// directives: svg (canvas), step / steps (build steps, optionally driving the
// canvas state) and column (column breaks).
func (dr *deckRenderer) transform(doc ast.Node, src []byte, sc *slideCtx) {
	dr.codeFeatures(doc, src, sc)
	var nodes []ast.Node
	for c := doc.FirstChild(); c != nil; c = c.NextSibling() {
		nodes = append(nodes, c)
	}
	type pend struct{ name, val string }
	var pending *pend
	var img *deck.ImageAttrs
	morphID, anim, arrange := "", "", ""
	staggerMS, staggerOrder := 0, 0
	col, explicit := 0, false
	var out []placed
	stateOnly := func() {
		if pending == nil {
			return
		}
		sc.steps++
		ops := pending.val
		sc.ops = append(sc.ops, ops)
		out = append(out, placed{&rawNode{html: fmt.Sprintf(`<span class="si-step si-state" data-step="%d" data-ops="%s" hidden></span>`,
			sc.steps, html.EscapeString(ops))}, col})
		pending = nil
	}
	for _, c := range nodes {
		doc.RemoveChild(doc, c)
		if hb, ok := c.(*ast.HTMLBlock); ok {
			if name, val, ok := deck.ParseDirective(blockText(hb, src)); ok {
				switch name {
				case "column":
					stateOnly()
					col++
					explicit = true
					continue
				case "step", "steps":
					stateOnly()
					pending = &pend{name, val}
					continue
				case "image":
					a, _ := deck.ParseImageAttrs(val) // the parser reports bad options
					img = &a
					continue
				case "id":
					morphID = val // the parser reports a bad name
					continue
				case "animate":
					anim = val // the parser reports a bad name
					continue
				case "arrange":
					arrange = val
					continue
				case "stagger":
					staggerMS = 0
					if val != "off" {
						staggerMS, _ = strconv.Atoi(strings.TrimSuffix(val, "ms")) // the parser reports a bad value
					}
					staggerOrder = 0
					continue
				case "svg":
					c = dr.canvas(val, sc)
				case "badge":
					c = &rawNode{html: dr.badgeHTML(val, sc, true)}
				case "logo":
					c = &rawNode{html: dr.logoHTML(val, sc.s, sc)}
				case "qr":
					c = &rawNode{html: dr.qrHTML(val, sc.s, sc)}
				case "flashcard":
					c = &rawNode{html: dr.flashcardRef(val, sc)}
				case "greeting":
					c = &rawNode{html: dr.greetingRef(val, sc)}
				case "poll":
					c = &rawNode{html: dr.pollHTML(val, sc, true)}
				case "cloud":
					c = &rawNode{html: dr.cloudHTML(val, sc, true)}
				case "slides", "alert", "accordion", "modal", "end", "carousel", "event", "embed":
					dr.problem(sc, "%s: works in documents and sites (articles, guides, books, labs, pages), not on a slide", name)
					continue
				default:
					continue // slide-level directives were consumed by the parser
				}
			}
		}
		if fig := imageFigure(c, src, img); fig != nil {
			c = fig
		} else if img != nil {
			dr.problem(sc, "an image directive must be followed by a paragraph holding one image")
		}
		img = nil
		if morphID != "" {
			c = markBlock(c, "data-si-morph", morphID, "si-morph")
			morphID = ""
		}
		if anim != "" {
			if anim == "explode" || anim == "orbit" {
				if l, ok := c.(*ast.List); ok {
					l.SetAttributeString("class", "si-"+anim)
				} else {
					dr.problem(sc, "animate: %s works on a list (one item per plate or orbit)", anim)
				}
			}
			c = markBlock(c, "data-si-anim", anim, "si-animate")
			anim = ""
		}
		marks := ""
		if arrange != "" {
			marks = dr.arrangeList(c, arrange, sc, true)
			arrange = ""
		}
		if grid, ok := c.(*divNode); ok && grid.cardSteps >= 0 && strings.Contains(grid.class, "si-cards") {
			if pending != nil {
				dr.problem(sc, "cards: steps cannot follow a separate step or steps directive")
				pending = nil
			}
			first := grid.cardSteps
			if first < 1 {
				first = 1
			}
			for card, i := grid.FirstChild(), 0; card != nil; card, i = card.NextSibling(), i+1 {
				if i == 0 || i >= first {
					sc.steps++
				}
				cell := card.(*divNode)
				cell.class += " si-card-step"
				cell.attrs = append(cell.attrs, [2]string{"data-step", strconv.Itoa(sc.steps)})
			}
		}
		if pending != nil {
			c = dr.applyStep(c, pending.name, pending.val, src, sc)
			pending = nil
		}
		if staggerMS > 0 {
			wrap := &divNode{class: "si-stagger-item", attrs: [][2]string{{"style", fmt.Sprintf("--si-stagger-delay:%dms;--si-stagger-order:%d", staggerMS, staggerOrder)}}}
			wrap.AppendChild(wrap, c)
			c = wrap
			staggerOrder++
		}
		out = append(out, placed{c, col})
		if marks != "" {
			out = append(out, placed{&rawNode{html: marks}, col})
		}
	}
	stateOnly()

	layout := sc.s.Layout
	if explicit && (layout == "" || layout == "default") {
		sc.s.Layout = "two-col"
		layout = "two-col"
	}
	if img != nil {
		dr.problem(sc, "an image directive must be followed by a paragraph holding one image")
	}
	if layout != "two-col" && layout != "split" {
		for _, p := range out {
			doc.AppendChild(doc, p.node)
		}
		return
	}
	sc.cols = true
	groups := map[int][]ast.Node{}
	max := 0
	for _, p := range out {
		g := p.col
		if !explicit && isMedia(p.node) {
			g = 1
		}
		groups[g] = append(groups[g], p.node)
		if g > max {
			max = g
		}
	}
	for g := 0; g <= max; g++ {
		d := &divNode{class: "si-col"}
		if !explicit && max == 0 && layout == "two-col" {
			d.class = "si-col si-flow"
		}
		for _, n := range groups[g] {
			d.AppendChild(d, n)
		}
		doc.AppendChild(doc, d)
	}
}

// markBlock sets attr on a block (data-si-morph for transition: morph,
// data-si-anim for animate:): on the block's own tag when it has one, else on
// a wrapper of class wrap.
func markBlock(c ast.Node, attr, val, wrap string) ast.Node {
	switch v := c.(type) {
	case *rawNode:
		if i := strings.IndexAny(v.html, " >"); strings.HasPrefix(v.html, "<") && i > 0 {
			v.html = v.html[:i] + ` ` + attr + `="` + html.EscapeString(val) + `"` + v.html[i:]
			return v
		}
	case *ast.FencedCodeBlock, *ast.HTMLBlock, *divNode:
	default:
		c.SetAttributeString(attr, []byte(val))
		return c
	}
	d := &divNode{class: wrap, attrs: [][2]string{{attr, val}}}
	d.AppendChild(d, c)
	return d
}

func (dr *deckRenderer) applyStep(c ast.Node, name, val string, src []byte, sc *slideCtx) ast.Node {
	if list, ok := c.(*ast.List); ok && name == "steps" {
		tokens := strings.Fields(val)
		mode := ""
		if len(tokens) > 0 && (tokens[0] == "focus" || tokens[0] == "deal" || tokens[0] == "reorder" || tokens[0] == "carousel") {
			mode, tokens = tokens[0], tokens[1:]
			list.SetAttributeString("class", "si-steps-"+mode)
		}
		if mode == "reorder" {
			return dr.reorder(list, tokens, src, sc)
		}
		items := 0
		for it := list.FirstChild(); it != nil; it = it.NextSibling() {
			sc.steps++
			it.SetAttributeString("class", "si-step")
			it.SetAttributeString("data-step", strconv.Itoa(sc.steps))
			if items < len(tokens) && tokens[items] != "." {
				it.SetAttributeString("data-ops", tokens[items])
				sc.ops = append(sc.ops, tokens[items])
			}
			items++
		}
		if len(tokens) > items {
			dr.problem(sc, "steps: %d state tokens for a list of %d items", len(tokens), items)
		}
		return list
	}
	sc.steps++
	d := &divNode{class: "si-step", attrs: [][2]string{{"data-step", strconv.Itoa(sc.steps)}}}
	if val != "" {
		d.attrs = append(d.attrs, [2]string{"data-ops", val})
		sc.ops = append(sc.ops, val)
	}
	d.AppendChild(d, c)
	return d
}

// reorder makes a list one build step that re-sorts it (steps: reorder):
// to the order given as item numbers, else by each item's last number,
// highest first. The list carries the new order as source indexes.
func (dr *deckRenderer) reorder(list *ast.List, nums []string, src []byte, sc *slideCtx) ast.Node {
	var items []ast.Node
	for it := list.FirstChild(); it != nil; it = it.NextSibling() {
		it.SetAttributeString("data-si-i", strconv.Itoa(len(items)))
		items = append(items, it)
	}
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	if len(nums) > 0 {
		seen := map[int]bool{}
		ok := len(nums) == len(items)
		for i := 0; ok && i < len(nums); i++ {
			n, err := strconv.Atoi(nums[i])
			if err != nil || n < 1 || n > len(items) || seen[n] {
				ok = false
				break
			}
			seen[n] = true
			order[i] = n - 1
		}
		if !ok {
			dr.problem(sc, "steps: reorder needs each of the %d items once, as in <!-- steps: reorder 2 3 1 -->", len(items))
			for i := range order {
				order[i] = i
			}
		}
	} else {
		keys := make([]float64, len(items))
		for i, it := range items {
			keys[i] = math.Inf(-1)
			if m := lastNumRE.FindAllString(strings.ReplaceAll(textOf(it, src), ",", ""), -1); len(m) > 0 {
				keys[i], _ = strconv.ParseFloat(m[len(m)-1], 64)
			}
		}
		sort.SliceStable(order, func(a, b int) bool { return keys[order[a]] > keys[order[b]] })
	}
	idx := make([]string, len(order))
	for i, o := range order {
		idx[i] = strconv.Itoa(o)
	}
	sc.steps++
	list.SetAttributeString("data-step", strconv.Itoa(sc.steps))
	list.SetAttributeString("data-si-order", strings.Join(idx, " "))
	return list
}

var lastNumRE = regexp.MustCompile(`-?\d+(?:\.\d+)?`)

func isMedia(n ast.Node) bool {
	if d, ok := n.(*divNode); ok && d.ChildCount() == 1 {
		n = d.FirstChild()
	}
	switch v := n.(type) {
	case *rawNode:
		return v.media
	case *ast.FencedCodeBlock, *east.Table:
		return true
	case *ast.Paragraph:
		_, img := v.FirstChild().(*ast.Image)
		return v.ChildCount() == 1 && img
	}
	return false
}

// imageFigure turns a paragraph holding a single image into a figure (the
// image title becomes the caption); nil when c is something else.
func imageFigure(c ast.Node, src []byte, a *deck.ImageAttrs) ast.Node {
	p, ok := c.(*ast.Paragraph)
	if !ok || p.ChildCount() != 1 {
		return nil
	}
	im, ok := p.FirstChild().(*ast.Image)
	if !ok {
		return nil
	}
	return &rawNode{html: figure(textOf(im, src), string(im.Destination), string(im.Title), a), media: true}
}

func textOf(n ast.Node, src []byte) string {
	var b strings.Builder
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering {
			b.Write(t.Segment.Value(src))
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}
