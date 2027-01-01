package render

import (
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// pageHref is the link from the page file `from` to the document file `to`,
// relative and with the .html extension the build gives it.
func pageHref(from, to string) string {
	r, err := filepath.Rel(filepath.Dir(from), to)
	if err != nil {
		r = filepath.Base(to)
	}
	return filepath.ToSlash(strings.TrimSuffix(r, filepath.Ext(r)) + ".html")
}

// guideRel is a file's path inside the guide, as built (.html, slashes).
func guideRel(g *deck.Guide, file string) string {
	r, err := filepath.Rel(g.Dir, file)
	if err != nil {
		r = filepath.Base(file)
	}
	return filepath.ToSlash(strings.TrimSuffix(r, filepath.Ext(r)) + ".html")
}

// navTree renders the guide sidebar for the page `page`: sections as headings,
// pages as links (the current one marked), each link carrying its path in the
// guide (data-page) so doc.js can mark the pages already read.
func navTree(g *deck.Guide, page string, toc []tocEntry) string {
	nums := map[string]string{}
	if g.IsBook() {
		nums, _ = g.BookNumbers()
	}
	var b strings.Builder
	var walk func(items []*deck.NavItem, depth int)
	walk = func(items []*deck.NavItem, depth int) {
		b.WriteString("<ul>")
		for _, it := range items {
			switch {
			case it.File != "":
				cur := ""
				if it.File == page {
					cur = ` aria-current="page"`
				}
				mark := `<span class="si-nav-mark" aria-hidden="true"></span>`
				if g.IsBook() {
					mark = `<span class="si-nav-num">` + html.EscapeString(nums[it.File]) + `</span>`
				}
				fmt.Fprintf(&b, `<li><a href="%s" data-page="%s"%s>%s%s</a>`,
					html.EscapeString(pageHref(page, it.File)), html.EscapeString(guideRel(g, it.File)), cur, mark, html.EscapeString(it.Title))
				if g.IsBook() && it.File == page { // the chapter being read lists its sections
					var secs []string
					for _, e := range toc {
						if e.level == 2 {
							num, rest, ok := strings.Cut(e.text, " ")
							if !ok || !strings.Contains(num, ".") {
								num, rest = "", e.text
							}
							secs = append(secs, fmt.Sprintf(`<li><a href="#%s"><span class="si-nav-num">%s</span>%s</a></li>`, e.id, num, rest))
						}
					}
					if len(secs) > 0 {
						b.WriteString(`<ul class="si-nav-secs">` + strings.Join(secs, "") + `</ul>`)
					}
				}
			case it.Href != "":
				fmt.Fprintf(&b, `<li><a href="%s" class="si-nav-ext">%s</a>`, html.EscapeString(it.Href), html.EscapeString(it.Title))
			default:
				fmt.Fprintf(&b, `<li class="si-nav-sec"><span>%s</span>`, html.EscapeString(it.Title))
			}
			if len(it.Children) > 0 {
				walk(it.Children, depth+1)
			}
			b.WriteString("</li>")
		}
		b.WriteString("</ul>")
	}
	walk(g.Items, 0)
	return b.String()
}

// guideCrumb is the breadcrumb of a page: guide › sections › page.
func guideCrumb(g *deck.Guide, page string) string {
	it := g.Item(page)
	if it == nil {
		return ""
	}
	var chain []string
	for p := it.Parent; p != nil; p = p.Parent {
		chain = append([]string{html.EscapeString(p.Title)}, chain...)
	}
	parts := []string{fmt.Sprintf(`<a href="%s">%s</a>`, html.EscapeString(pageHref(page, g.Home())), html.EscapeString(g.Meta.Title))}
	for _, c := range chain {
		parts = append(parts, "<span>"+c+"</span>")
	}
	parts = append(parts, `<span aria-current="page">`+html.EscapeString(it.Title)+"</span>")
	return `<nav class="si-doc-crumb" aria-label="Breadcrumb">` + strings.Join(parts, `<i aria-hidden="true">›</i>`) + "</nav>\n"
}

// guidePager sets dr.opt.Prev / Next from the nav order.
func (dr *deckRenderer) guidePager() {
	g, page := dr.opt.Guide, dr.d.Path
	dr.opt.Prev, dr.opt.Next = DocLink{}, DocLink{}
	for i, p := range g.Pages {
		if p != page {
			continue
		}
		if i > 0 {
			dr.opt.Prev = DocLink{Href: pageHref(page, g.Pages[i-1]), Title: g.Item(g.Pages[i-1]).Title}
		}
		if i < len(g.Pages)-1 {
			dr.opt.Next = DocLink{Href: pageHref(page, g.Pages[i+1]), Title: g.Item(g.Pages[i+1]).Title}
		}
	}
}

var partialRefRE = regexp.MustCompile(`\b(href|src)="([^"]*)"`)

// partial renders the guide's _header.md / _footer.md for this page: markdown
// relative to the guide folder, its relative links and images rebased so they
// resolve from the page (which may sit in a subfolder). "" when absent.
func (dr *deckRenderer) partial(name string) string {
	g := dr.opt.Guide
	path := filepath.Join(g.Dir, name)
	var src []byte
	if dr.opt.partials == nil {
		src, _ = os.ReadFile(path)
	} else if v, ok := dr.opt.partials.Load(path); ok {
		src, _ = v.([]byte)
	} else {
		src, _ = os.ReadFile(path)
		dr.opt.partials.Store(path, src)
	}
	if src == nil {
		return ""
	}
	empty := ""
	h, _ := dr.docBody(&deck.Slide{Body: string(src), Dir: g.Dir, File: path, Line: 1}, newSlugger(), &empty)
	pageDir := filepath.Dir(dr.d.Path)
	return partialRefRE.ReplaceAllStringFunc(h, func(m string) string {
		sm := partialRefRE.FindStringSubmatch(m)
		v := sm[2]
		if v == "" || strings.HasPrefix(v, "#") || strings.HasPrefix(v, "/") || strings.Contains(v, ":") {
			return m
		}
		target := filepath.Join(g.Dir, filepath.FromSlash(html.UnescapeString(v)))
		r, err := filepath.Rel(pageDir, target)
		if err != nil {
			return m
		}
		return fmt.Sprintf(`%s="%s"`, sm[1], html.EscapeString(filepath.ToSlash(r)))
	})
}

// readingTime is the article's reading time in minutes (230 words a minute,
// at least 1), counted on the rendered text outside code blocks.
func readingTime(body string) int {
	words := len(strings.Fields(html.UnescapeString(readingText(body))))
	return int(math.Max(1, math.Ceil(float64(words)/230)))
}

// readingText is body with its <pre> elements, then its tags and the marks
// * _ ` each made a space: what the patterns (?s)<pre.*?</pre> and tagRE
// did, by hand (a book's contents read every chapter twice, issue #87).
func readingText(body string) string {
	var pre strings.Builder
	pre.Grow(len(body))
	for {
		i := strings.Index(body, "<pre")
		if i < 0 {
			break
		}
		j := strings.Index(body[i+4:], "</pre>")
		if j < 0 {
			break
		}
		pre.WriteString(body[:i])
		pre.WriteByte(' ')
		body = body[i+4+j+len("</pre>"):]
	}
	pre.WriteString(body)
	t := pre.String()
	var b strings.Builder
	b.Grow(len(t))
	for i := 0; i < len(t); i++ {
		switch c := t[i]; c {
		case '<':
			if j := strings.IndexByte(t[i+1:], '>'); j > 0 { // <[^>]+>
				b.WriteByte(' ')
				i += j + 1
				continue
			}
			b.WriteByte(c)
		case '*', '_', '`':
			b.WriteByte(' ')
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

var stepRE = regexp.MustCompile(`^(?:Step\s+)?(\d{1,2})[:.]\s+(\S.*)$`)

// stepHeading turns "Step 3: Pay" or "3. Pay" (an h2 of a lab or guide) into a
// numbered step badge followed by the rest of the heading.
func stepHeading(inner string) string {
	m := stepRE.FindStringSubmatch(inner)
	if m == nil {
		return inner
	}
	return `<span class="si-step-num">` + m[1] + `</span>` + m[2]
}

// GuidePage is one rendered page of a guide.
type GuidePage struct {
	File   string // the source file
	Rel    string // its output path inside the guide (.html, slashes)
	Deck   *deck.Deck
	Result Result
}

// RenderGuide renders every page of g in nav order (each page starts from the
// guide's front matter) and checks the links between them: a link to a page
// that is not in the guide, or to an #anchor the target page does not have,
// is a problem. Pages under the folder that _nav.md does not list are
// warnings. opt.Guide is set per page.
func RenderGuide(g *deck.Guide, opt Options) (pages []GuidePage, problems, warnings []deck.Problem) {
	if g.IsCourse() {
		return renderCourse(g, opt)
	}
	problems = append(problems, g.Problems...)
	warnings = append(warnings, g.Warnings...)
	opt.Guide = g
	opt.partials = &sync.Map{}
	nums, kinds := g.BookNumbers()
	// renderPage builds one page of the guide. Listed and unlisted pages both go
	// through it, so an unlisted page gets the identical render as a listed one
	// (for a site: the navigator, _header.md, _footer.md and the si-doc body
	// wrapper); it only stays out of the navigator menu.
	renderPage := func(f string, d *deck.Deck) {
		opt.AssetPrefix = strings.Repeat("../", strings.Count(guideRel(g, f), "/"))
		res := Deck(d, opt)
		problems = append(problems, res.Problems...)
		warnings = append(warnings, res.Warnings...)
		pages = append(pages, GuidePage{File: f, Rel: guideRel(g, f), Deck: d, Result: res})
	}
	for _, f := range g.Pages {
		if opt.stopped() {
			return pages, problems, warnings
		}
		d, err := deck.ParseWith(f, g.Defaults())
		if err != nil {
			problems = append(problems, deck.Problem{File: deck.Rel(f), Msg: err.Error()})
			continue
		}
		opt.Chapter, opt.ChapterKind = "", ""
		if g.IsBook() {
			opt.Chapter, opt.ChapterKind = nums[f], kinds[f]
			if guideRel(g, f) == "index.html" {
				problems = append(problems, deck.Problem{File: deck.Rel(f), Msg: "a book's index.html is its cover: name this page preface.md (or anything but index.md)"})
			}
		}
		renderPage(f, d)
	}
	var terms []ixEntry
	if g.IsBook() {
		opt.Chapter, opt.ChapterKind = "", ""
		pages, terms = finishBook(g, opt, pages, &problems)
	}
	// A page the nav list does not mention is normally an orphan: a warning,
	// not built. One that says `unlisted: true` is built through renderPage, the
	// same path as a listed page, so it carries the full site shell (navigator,
	// _header.md, _footer.md, the si-doc body wrapper and theme); it is only kept
	// out of the navigator menu (g.Items never holds it) and raises no orphan
	// warning. Its cta/footer/body links resolve in si check like any page's.
	opt.Chapter, opt.ChapterKind = "", ""
	included := map[string]bool{} // a part a page includes is built with that page
	for _, p := range pages {
		if p.Deck != nil {
			for _, f := range p.Deck.Includes {
				included[f] = true
			}
		}
	}
	for _, f := range g.Unlisted() {
		if d, err := deck.ParseWith(f, g.Defaults()); err == nil && d.Meta.Unlisted == "true" {
			renderPage(f, d)
			continue
		}
		if included[f] {
			continue
		}
		warnings = append(warnings, deck.Problem{File: deck.Rel(f), Msg: "not listed in " + deck.NavFile + ": it is not built"})
	}
	fillGuideSearch(g, pages, terms)
	problems = append(problems, checkGuideLinks(pages, guideSubs(g))...)
	return pages, problems, warnings
}

var (
	slideHashRE = regexp.MustCompile(`^\d+(?:\.\d+)?$`)
	idAttrRE    = regexp.MustCompile(`\sid="([^"]+)"`)
	hrefRE      = regexp.MustCompile(`<a\b[^>]*\shref="([^"]+)"`)
)

// linkAt is a link where a page's source writes it: the file (an included
// part is its own), the line, and the target as written there, without its
// extension (raw) and cleaned (path; "" is the page itself).
type linkAt struct {
	file            string
	line            int
	raw, path, frag string
}

var (
	linkMdRE  = regexp.MustCompile(`\]\(\s*<?([^)\s>]+)|\bhref="([^"]+)"|^\s{0,3}\[[^\]]+\]:\s*<?([^\s>]+)`)
	linkExtRE = regexp.MustCompile(`\.(?:md|adoc|asciidoc|html)$`)
)

// pageLinks reads the links to pages and anchors out of d's parts, each at
// the file and line that wrote it (an AsciiDoc part's line is its source's:
// Slide.BodyLine). Code blocks are not read.
func pageLinks(d *deck.Deck) []linkAt {
	var out []linkAt
	for _, s := range d.Slides {
		fence := ""
		for i, l := range strings.Split(s.Body, "\n") {
			if t := strings.TrimSpace(l); strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
				if fence == "" {
					fence = t[:3]
				} else if strings.HasPrefix(t, fence) {
					fence = ""
				}
				continue
			}
			if fence != "" || !strings.Contains(l, "](") && !strings.Contains(l, "href=") && !strings.Contains(l, "]:") {
				continue
			}
			for _, m := range linkMdRE.FindAllStringSubmatch(l, -1) {
				t := html.UnescapeString(m[1] + m[2] + m[3])
				if strings.Contains(t, ":") || strings.HasPrefix(t, "/") {
					continue
				}
				path, frag, _ := strings.Cut(t, "#")
				if path != "" && !linkExtRE.MatchString(path) {
					continue
				}
				la := linkAt{file: s.File, line: s.BodyLine(i), raw: linkExtRE.ReplaceAllString(path, ""), frag: frag}
				if la.raw != "" {
					la.path = filepath.ToSlash(filepath.Clean(la.raw))
				}
				out = append(out, la)
			}
		}
	}
	return out
}

// linkSpan finds the nth link to la's target in its source line l: the link
// as written there (x.adoc#id, <<id>>) and the columns of the whole construct
// (xref:x.adoc#id[text]), 1-based, end exclusive. Where the line also names
// the target in plain text, the constructs count, not the mention. Not
// found: "", 0, 0.
func linkSpan(l string, la linkAt, nth int) (written string, col, end int) {
	tgt := ""
	if la.raw != "" {
		tgt = regexp.QuoteMeta(la.raw) + `(?:\.md|\.adoc|\.asciidoc|\.html)?`
	}
	if la.frag != "" {
		tgt += "#" + regexp.QuoteMeta(la.frag)
	}
	pat := `(?:xref:|link:)?(` + tgt + `)(?:\[[^\]]*\])?`
	if la.raw == "" {
		pat = `<<` + regexp.QuoteMeta(la.frag) + `(?:,[^>]*)?>>|` + pat
	}
	re, err := regexp.Compile(pat)
	if err != nil {
		return "", 0, 0
	}
	type hit struct{ a, b, ta, tb int }
	var all, strong []hit
	for _, m := range re.FindAllStringSubmatchIndex(l, -1) {
		h := hit{m[0], m[1], m[0], m[1]}
		macro := strings.HasPrefix(l[m[0]:], "<<")
		if m[2] >= 0 { // a target, not <<id>>: whole, not part of a longer path or id
			h.ta, h.tb = m[2], m[3]
			if h.ta > 0 && (strings.ContainsRune("./-_#", rune(l[h.ta-1])) || isWord(l[h.ta-1])) && h.ta == h.a {
				continue
			}
			if h.tb < len(l) && h.tb == h.b && (isWord(l[h.tb]) || strings.ContainsRune("-#", rune(l[h.tb])) && la.frag != "" || l[h.tb] == '.' && h.tb+1 < len(l) && isWord(l[h.tb+1])) {
				continue
			}
			macro = h.a < h.ta || h.b > h.tb || h.ta > 0 && strings.ContainsRune(`("<'`, rune(l[h.ta-1]))
		}
		all = append(all, h)
		if macro {
			strong = append(strong, h)
		}
	}
	if len(strong) > 0 {
		all = strong
	}
	if len(all) == 0 {
		return "", 0, 0
	}
	h := all[min(nth, len(all)-1)]
	col, end = deck.Cols(l, h.a, h.b)
	return l[h.ta:h.tb], col, end
}

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// checkGuideLinks finds links between the pages of a guide that point at a
// missing page or a missing #anchor. Links that leave the guide folder, and
// links to other files (images, PDFs, outside URLs), are not checked here.
func checkGuideLinks(pages []GuidePage, skip []string) []deck.Problem {
	lps := make([]linkPage, 0, len(pages))
	for _, p := range pages {
		lp := linkPage{rel: p.Rel, file: p.File, ids: map[string]bool{}, isDeck: p.Deck != nil && !p.Deck.IsDoc()}
		if p.Deck != nil {
			lp.links = pageLinks(p.Deck)
			lp.quiet = p.Rel == "book.html" && len(p.Deck.Slides) == 0 // the one-file book: its chapters report their links
		}
		text := outsideText(string(p.Result.HTML))
		attrValues(text, "id", func(v string) { lp.ids[html.UnescapeString(v)] = true })
		for _, m := range hrefRE.FindAllStringSubmatch(text, -1) {
			lp.hrefs = append(lp.hrefs, html.UnescapeString(m[1]))
		}
		lps = append(lps, lp)
	}
	return checkLinkPages(lps, skip)
}

// checkLinkPages is checkGuideLinks on what it reads from each page.
func checkLinkPages(pages []linkPage, skip []string) []deck.Problem {
	byRel := map[string]linkPage{}
	for _, p := range pages {
		byRel[p.rel] = p
	}
	var out []deck.Problem
	memo := map[[2]string]linkFault{} // (the page's folder, href): the problem, none when msg is ""
	src := map[string][]string{}      // the source files read for a problem's line
	srcLine := func(file string, line int) string {
		ls, ok := src[file]
		if !ok {
			b, _ := os.ReadFile(file)
			ls = strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
			src[file] = ls
		}
		if line < 1 || line > len(ls) {
			return ""
		}
		return ls[line-1]
	}
	for _, p := range pages {
		if p.quiet {
			continue
		}
		seen := map[string]bool{}
		told := map[deck.Problem]bool{}
		for _, href := range p.hrefs {
			if seen[href] || strings.Contains(href, ":") || strings.HasPrefix(href, "/") {
				continue
			}
			seen[href] = true
			key := [2]string{filepath.Dir(p.rel), href}
			if href == "" || strings.HasPrefix(href, "#") {
				key[0] = p.rel // an anchor of the page itself
			}
			kind, done := memo[key]
			if !done {
				kind = linkProblem(p.rel, href, byRel, skip)
				memo[key] = kind
			}
			if kind.msg == "" {
				continue
			}
			// every place the page's source writes the link, at its file and line
			want, found := "", false
			if kind.path != "" {
				want = filepath.ToSlash(filepath.Clean(strings.TrimSuffix(kind.path, ".html")))
			}
			nth := map[linkAt]int{}
			for _, la := range p.links {
				if la.path != want || kind.frag != "" && la.frag != kind.frag {
					continue
				}
				found = true
				n := nth[la]
				nth[la]++
				written, col, end := linkSpan(srcLine(la.file, la.line), la, n)
				if written == "" {
					if written = la.raw; written != "" {
						written += filepath.Ext(la.file)
					}
					if la.frag != "" {
						written += "#" + la.frag
					}
				}
				pr := deck.Problem{File: deck.Rel(la.file), Line: la.line, Col: col, EndCol: end, Msg: fmt.Sprintf(kind.msg, written)}
				if !told[pr] {
					told[pr] = true
					out = append(out, pr)
				}
			}
			if !found { // a link si wrote (a navigator, a partial): the page, no line
				out = append(out, deck.Problem{File: deck.Rel(p.file), Msg: fmt.Sprintf(kind.msg, kind.def)})
			}
		}
	}
	return out
}

// linkFault is what is wrong with a link: msg is a format for the link as
// written in the source (def when it is not found there); "" is nothing.
type linkFault struct{ msg, path, frag, def string }

// linkProblem is what is wrong with the link href of the page rel.
func linkProblem(rel, href string, byRel map[string]linkPage, skip []string) linkFault {
	path, frag, _ := strings.Cut(href, "#")
	target := rel
	if path != "" {
		if !strings.HasSuffix(path, ".html") {
			return linkFault{}
		}
		target = filepath.ToSlash(filepath.Clean(filepath.Join(filepath.Dir(rel), path)))
		if strings.HasPrefix(target, "../") {
			return linkFault{} // outside the guide
		}
		for _, sp := range skip {
			if strings.HasPrefix(target, sp) {
				return linkFault{}
			}
		}
	}
	t, ok := byRel[target]
	switch {
	case !ok:
		return linkFault{"link to %s: no such page in the guide", path, "", strings.TrimSuffix(path, ".html") + ".md"}
	case frag != "" && !t.has(frag) && !(t.isDeck && slideHashRE.MatchString(frag)):
		return linkFault{"link to %s: no such anchor on that page", path, frag, strings.TrimSuffix(target, ".html") + ".md#" + frag}
	}
	return linkFault{}
}

// guideSubs are the folders of g's sub-guides, books and sites: links into
// them are checked when that one is built.
func guideSubs(g *deck.Guide) []string {
	var subs []string
	var walk func([]*deck.NavItem)
	walk = func(its []*deck.NavItem) {
		for _, it := range its {
			if it.Sub != "" {
				if r, err := filepath.Rel(g.Dir, it.Sub); err == nil {
					subs = append(subs, filepath.ToSlash(r)+"/")
				}
			}
			walk(it.Children)
		}
	}
	walk(g.Items)
	return subs
}
