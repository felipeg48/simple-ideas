package render

import (
	"fmt"
	"html"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// One page of a guide or book, as RenderGuide would answer it, without
// rendering the others again (issue #81: the native preview of a chapter).
// What a page needs from the rest of the guide (cross-reference labels,
// chapter numbers, index term numbers, the search data, the link checks) is
// read from facts remembered per page in a GuideCache; only the page asked
// for is rendered every time. TestRenderGuidePageMatches holds it to
// RenderGuide's bytes and problems.

// GuideCache remembers, per page file, what RenderGuidePage needs from the
// pages it does not answer. A page's facts are used again while its chapter
// number stays the same and Changed has not named a file the guide reads
// since: the caller must report every file that changed (the native session
// does, it owns its snapshot) or Reset.
type GuideCache struct {
	run     sync.Mutex // ponytail: one page at a time per cache (each is a few ms); the facts are shared
	mu      sync.Mutex
	pages   map[string]*pageFacts
	dir     string            // the guide's folder, as of the last render
	text    map[string]string // source text by file, read when reads asks (forgotten with the file)
	renders int
}

// Reset forgets every page.
func (c *GuideCache) Reset() {
	c.mu.Lock()
	c.pages, c.text = map[string]*pageFacts{}, nil
	c.mu.Unlock()
}

// Renders counts the pages rendered so far (a test reads it: a preview
// after an unrelated change renders one page).
func (c *GuideCache) Renders() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.renders
}

// Changed takes the files (absolute) that changed since the last render: a
// page's own file is read again, and so are the pages that include a file.
// Another file the guide reads (reads: the nav, a partial, si.conf, a
// theme, a picture) may change every page, so all are. A file the guide
// does not read (another document, a file elsewhere in the workspace)
// changes nothing (issue #87).
func (c *GuideCache) Changed(files []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, f := range files {
		delete(c.text, f)
		if _, ok := c.pages[f]; ok {
			delete(c.pages, f)
			continue
		}
		included := false
		for k, pf := range c.pages {
			if slices.Contains(pf.includes, f) {
				delete(c.pages, k)
				included = true
			}
		}
		if !included && c.reads(f) {
			c.pages, c.text = map[string]*pageFacts{}, nil
			return
		}
	}
}

var guideDocExts = map[string]bool{".md": true, ".markdown": true, ".adoc": true, ".asciidoc": true}

// reads reports whether the remembered pages may depend on f, which is
// neither a page nor an include of one: a style sheet; si.conf or a _file
// (the nav, the site file, a partial) in the guide's folder or above it; a
// file or folder in the guide's folder that is not a document (a picture, a
// data file, captions found beside a video); a folder holding a page or an
// include; or any file a page, an include, the nav or si.conf names.
// ponytail: "names" is the file's base name found in their text, so a file
// reached only by a pattern or an encoded name outside the guide's folder is
// missed (si_native_invalidate reads everything again); upgrade path: the
// renderer records each file it opens.
func (c *GuideCache) reads(f string) bool {
	if len(c.pages) == 0 {
		return false
	}
	base := filepath.Base(f)
	if strings.HasPrefix(base, ".") { // .DS_Store, an editor's swap file
		return false
	}
	ext := strings.ToLower(filepath.Ext(base))
	if ext == ".css" {
		return true
	}
	under := func(p, dir string) bool { return p == dir || strings.HasPrefix(p, dir+string(filepath.Separator)) }
	in := c.dir != "" && under(f, c.dir)
	if base == "si.conf" || strings.HasPrefix(base, "_") {
		return in || under(c.dir, filepath.Dir(f))
	}
	if in && !guideDocExts[ext] {
		return true
	}
	files := []string{filepath.Join(c.dir, deck.NavFile), filepath.Join(c.dir, deck.SiteFile), filepath.Join(c.dir, "si.conf")}
	for k, pf := range c.pages {
		files = append(append(files, k), pf.includes...)
	}
	if c.text == nil {
		c.text = map[string]string{}
	}
	for _, k := range files {
		if under(k, f) {
			return true
		}
		t, ok := c.text[k]
		if !ok {
			b, _ := os.ReadFile(k)
			t = string(b)
			c.text[k] = t
		}
		if strings.Contains(t, base) {
			return true
		}
	}
	return false
}

// pageFacts is what the other pages need from one rendered page.
type pageFacts struct {
	includes           []string // the page's included files
	links              []linkAt // the links its source writes (pageLinks)
	key                string
	parseErr           string
	unlisted           bool // front matter `unlisted: true`
	title              string
	isDeck             bool
	problems, warnings []deck.Problem
	labels             map[string]string
	toc                []tocEntry
	body               string
	entries            []ixEntry // index terms, numbered from ix-1
	termsHTML          string    // the page answered: its HTML with those terms (not kept)
	refs               []xref    // its empty links (cross-references), in order
	ids                map[string]bool
	hrefs              []hrefUse
	bodyIDs            map[string]bool // the same in its body (the one-file book reads the bodies)
	bodyHrefs          []hrefUse
	snipKey            string
	snips              map[string]string
}

// pageAt is a page of the guide with its facts, in build order.
type pageAt struct {
	file, rel string
	pf        *pageFacts
	listed    bool
}

type xref struct {
	href, key string // as written; the labels or chapters key
	chapter   bool
}

type hrefUse struct {
	href string
	xref bool // an empty link bookLinks fills (or drops, with no label)
}

// pageKey is what a page's facts depend on besides the files Changed
// reports: its place in the book.
func pageKey(f, chapter, kind, prefix string) string {
	return f + "\x00" + chapter + "\x00" + kind + "\x00" + prefix
}

// factsOf reads a rendered page's facts: listed book pages also get their
// index terms and cross-references.
func factsOf(d *deck.Deck, res Result, rel, loc string, book bool) *pageFacts {
	pf := &pageFacts{includes: d.Includes, links: pageLinks(d), title: plain(d.Title()), isDeck: !d.IsDoc(), problems: res.Problems, warnings: res.Warnings,
		labels: res.labels, toc: res.toc, body: res.body, ids: map[string]bool{}, unlisted: d.Meta.Unlisted == "true"}
	h := string(res.HTML)
	if book {
		n := 0
		pf.termsHTML, pf.entries = indexTerms(h, rel, loc, copyLabels(res.labels), &n)
	}
	read := func(h string) (map[string]bool, []hrefUse) {
		text := outsideText(h)
		ids := map[string]bool{}
		for _, m := range idAttrRE.FindAllStringSubmatch(text, -1) {
			ids[html.UnescapeString(m[1])] = true
		}
		var hrefs []hrefUse
		for _, m := range hrefRE.FindAllStringSubmatchIndex(text, -1) {
			raw := text[m[2]:m[3]]
			href := html.UnescapeString(raw)
			x := book && !strings.Contains(href, ":") && strings.HasPrefix(text[m[0]:], `<a href="`+raw+`"></a>`)
			hrefs = append(hrefs, hrefUse{href, x})
		}
		return ids, hrefs
	}
	pf.ids, pf.hrefs = read(h)
	if book {
		pf.bodyIDs, pf.bodyHrefs = read(res.body)
	}
	if book {
		for _, m := range emptyARE.FindAllStringSubmatch(outsideText(h), -1) {
			href := html.UnescapeString(m[1])
			if strings.Contains(href, ":") {
				continue
			}
			path, frag, _ := strings.Cut(href, "#")
			target := rel
			if path != "" {
				target = filepath.ToSlash(filepath.Clean(filepath.Join(filepath.Dir(rel), path)))
			}
			if frag != "" {
				pf.refs = append(pf.refs, xref{href, target + "#" + frag, false})
			} else {
				pf.refs = append(pf.refs, xref{href, target, true})
			}
		}
	}
	return pf
}

// outsideText is h without its <style> and <script> elements (the text the
// link checks read).
func outsideText(h string) string {
	var b strings.Builder
	scriptParts(h, func(seg string) { b.WriteString(seg); b.WriteByte('\n') }, func(string) {})
	return b.String()
}

func copyLabels(m map[string]string) map[string]string {
	own := map[string]string{}
	for k, v := range m {
		own[k] = v
	}
	return own
}

var (
	ixIDRE   = regexp.MustCompile(`^ix-(\d+)$`)
	ixSpanRE = regexp.MustCompile(`(<span class="si-(?:term|ix)" )id="ix-(\d+)"`)
)

// RenderGuidePage renders file, one page of g, as RenderGuide renders it
// (the same bytes, the same problems and warnings, in the same order), from
// the other pages' facts in c. page is nil when file is not a page RenderGuide
// builds (an orphan, the nav file) or g is a course: the caller then renders
// the whole guide.
func RenderGuidePage(g *deck.Guide, opt Options, file string, c *GuideCache) (page *GuidePage, problems, warnings []deck.Problem) {
	if g.IsCourse() {
		return nil, nil, nil
	}
	c.run.Lock()
	defer c.run.Unlock()
	problems = append(problems, g.Problems...)
	warnings = append(warnings, g.Warnings...)
	opt.Guide = g
	opt.partials = &sync.Map{}
	nums, kinds := g.BookNumbers()
	book := g.IsBook()
	c.mu.Lock()
	if c.pages == nil {
		c.pages = map[string]*pageFacts{}
	}
	c.dir = g.Dir
	c.mu.Unlock()
	var target *GuidePage
	// facts parses and renders f (or reads its facts); listed pages of a book
	// are numbered
	facts := func(f string, listed bool) *pageFacts {
		chapter, kind := "", ""
		if book && listed {
			chapter, kind = nums[f], kinds[f]
		}
		rel := guideRel(g, f)
		prefix := strings.Repeat("../", strings.Count(rel, "/"))
		key := pageKey(f, chapter, kind, prefix)
		c.mu.Lock()
		pf := c.pages[f]
		c.mu.Unlock()
		if pf != nil && pf.key == key && f != file {
			return pf
		}
		d, err := deck.ParseWith(f, g.Defaults())
		if err != nil {
			pf = &pageFacts{key: key, parseErr: err.Error()}
		} else {
			o := opt
			o.Chapter, o.ChapterKind, o.AssetPrefix = chapter, kind, prefix
			var res Result
			built := listed || d.Meta.Unlisted == "true"
			if built {
				res = Deck(d, o)
				c.mu.Lock()
				c.renders++
				c.mu.Unlock()
			}
			loc := nums[f]
			if loc == "" {
				loc = plain(d.Title())
			}
			pf = factsOf(d, res, rel, loc, book && listed)
			pf.key = key
			if f != file {
				pf.termsHTML = ""
			}
			if f == file && built {
				target = &GuidePage{File: f, Rel: rel, Deck: d, Result: res}
			}
		}
		c.mu.Lock()
		c.pages[f] = pf
		c.mu.Unlock()
		return pf
	}
	var listed []pageAt
	for _, f := range g.Pages {
		if opt.stopped() {
			return nil, nil, nil
		}
		pf := facts(f, true)
		if pf.parseErr != "" {
			problems = append(problems, deck.Problem{File: deck.Rel(f), Msg: pf.parseErr})
			continue
		}
		if book && guideRel(g, f) == "index.html" {
			problems = append(problems, deck.Problem{File: deck.Rel(f), Msg: "a book's index.html is its cover: name this page preface.md (or anything but index.md)"})
		}
		problems = append(problems, pf.problems...)
		warnings = append(warnings, pf.warnings...)
		listed = append(listed, pageAt{f, guideRel(g, f), pf, true})
	}
	// the whole-book pass (finishBook), for the facts and the one page
	labels, chapters := map[string]string{}, map[string]string{}
	offset := map[string]int{}
	var terms []ixEntry
	if book {
		for _, p := range listed {
			for id, l := range p.pf.labels {
				labels[p.rel+"#"+id] = l
			}
			if n := nums[p.file]; n != "" {
				chapters[p.rel] = kinds[p.file] + " " + n
			}
		}
		n := 0
		for _, p := range listed {
			offset[p.file] = n
			for _, e := range p.pf.entries {
				num, _ := strconv.Atoi(strings.TrimPrefix(e.href[strings.LastIndex(e.href, "#")+1:], "ix-"))
				e.href = fmt.Sprintf("%s#ix-%d", p.rel, num+n)
				terms = append(terms, e)
			}
			n += len(p.pf.entries)
		}
		label := func(x xref) string {
			if x.chapter {
				return chapters[x.key]
			}
			return labels[x.key]
		}
		for _, p := range listed {
			if p.file == file && target != nil {
				h := p.pf.termsHTML
				if k := offset[p.file]; k > 0 { // its terms, numbered after the pages before it
					h = ixSpanRE.ReplaceAllStringFunc(h, func(m string) string {
						sm := ixSpanRE.FindStringSubmatch(m)
						n, _ := strconv.Atoi(sm[2])
						return fmt.Sprintf(`%sid="ix-%d"`, sm[1], n+k)
					})
				}
				p.pf.termsHTML = ""
				target.Result.HTML = []byte(bookLinks(h, p.rel, labels, chapters, p.file, &problems))
				if len(terms) == 0 {
					target.Result.HTML = noIndexLink(target.Result.HTML)
				}
				continue
			}
			for _, x := range p.pf.refs {
				if label(x) == "" {
					problems = append(problems, deck.Problem{File: deck.Rel(p.file), Msg: fmt.Sprintf("cross-reference %s: no numbered section, figure, table or chapter there", x.href)})
				}
			}
			// the snippets of its sections read its finished body
			var key strings.Builder
			for _, x := range p.pf.refs {
				key.WriteString(label(x) + "\x00")
			}
			if p.pf.snips == nil || p.pf.snipKey != key.String() {
				loc := nums[p.file]
				if loc == "" {
					loc = p.pf.title
				}
				k := 0
				body, _ := indexTerms(p.pf.body, p.rel, loc, copyLabels(p.pf.labels), &k)
				p.pf.snips = sectionSnippets(bookLinks(body, p.rel, labels, chapters, p.file, new([]deck.Problem)))
				p.pf.snipKey = key.String()
			}
		}
	}
	all := append([]pageAt{}, listed...)
	if book { // finishBook's generated pages: targets of links and search entries
		for _, gp := range [][2]string{{"index.html", g.Meta.Title}, {"contents.html", "Contents"}, {"book-index.html", "Index"}, {"book.html", g.Meta.Title}} {
			if gp[0] == "book-index.html" && len(terms) == 0 { // no index terms: no Index page
				continue
			}
			t := gp[1]
			if t == "" {
				t = strings.TrimSuffix(gp[0], ".html")
			}
			all = append(all, pageAt{rel: gp[0], file: filepath.Join(g.Dir, strings.TrimSuffix(gp[0], ".html")+".md"), pf: &pageFacts{title: plain(t)}})
		}
	}
	included := map[string]bool{} // a part a page includes is built with that page
	for _, p := range listed {
		for _, f := range p.pf.includes {
			included[f] = true
		}
	}
	for _, f := range g.Unlisted() {
		if opt.stopped() {
			return nil, nil, nil
		}
		if pf := facts(f, false); pf.parseErr == "" && pf.unlisted {
			problems = append(problems, pf.problems...)
			warnings = append(warnings, pf.warnings...)
			all = append(all, pageAt{f, guideRel(g, f), pf, false})
			continue
		}
		if included[f] {
			continue
		}
		warnings = append(warnings, deck.Problem{File: deck.Rel(f), Msg: "not listed in " + deck.NavFile + ": it is not built"})
	}
	if target == nil {
		return nil, nil, nil
	}
	// the search data of the one page (fillGuideSearch)
	if strings.Contains(string(target.Result.HTML), searchSlot) {
		var items []searchItem
		for _, o := range all {
			if o.rel == target.Rel || o.rel == "book.html" {
				continue
			}
			href := relHref(target.Rel, o.rel)
			items = append(items, searchItem{Href: href, Title: o.pf.title, Kind: "page"})
			snips := o.pf.snips
			if snips == nil {
				snips = sectionSnippets(o.pf.body)
				o.pf.snips = snips
			}
			for _, e := range o.pf.toc {
				items = append(items, searchItem{Href: href + "#" + e.id, Title: html.UnescapeString(e.text), Page: o.pf.title, Kind: "section", Text: snips[e.id]})
			}
		}
		for _, t := range terms {
			rel, frag, _ := strings.Cut(t.href, "#")
			label := t.term
			if t.sub != "" {
				label += ", " + t.sub
			}
			items = append(items, searchItem{Href: relHref(target.Rel, rel) + "#" + frag, Title: label, Page: t.loc, Kind: "term"})
		}
		fillSearchSlot(target, items)
	}
	// the link checks (checkGuideLinks), on what each page's finished HTML holds
	// finished drops the cross-references bookLinks showed as text (no label)
	finished := func(p pageAt, hs []hrefUse) []string {
		var out []string
		for _, h := range hs {
			if h.xref && p.listed {
				path, frag, _ := strings.Cut(h.href, "#")
				target := p.rel
				if path != "" {
					target = filepath.ToSlash(filepath.Clean(filepath.Join(filepath.Dir(p.rel), path)))
				}
				if (frag == "" && chapters[target] == "") || (frag != "" && labels[target+"#"+frag] == "") {
					continue
				}
			}
			out = append(out, h.href)
		}
		return out
	}
	var lps []linkPage
	for _, p := range all {
		lp := linkPage{rel: p.rel, file: p.file, links: p.pf.links, ids: p.pf.ids, isDeck: p.pf.isDeck, anyAnchor: p.pf.ids == nil, hrefs: finished(p, p.pf.hrefs)}
		if p.listed && book {
			lp.ixFrom, lp.ixTo = offset[p.file]+1, offset[p.file]+len(p.pf.entries)
		}
		if book && len(terms) == 0 { // the book bar's Index link was taken off the page (noIndexLink)
			for i, h := range lp.hrefs {
				if path.Base(h) == "book-index.html" {
					lp.hrefs = append(append([]string{}, lp.hrefs[:i]...), lp.hrefs[i+1:]...)
					break
				}
			}
		}
		if book && p.rel == "book.html" {
			lp = bookLinkPage(p.file, listed, offset, finished)
			lp.quiet = true // its chapters report their links
		}
		lps = append(lps, lp)
	}
	problems = append(problems, checkLinkPages(lps, guideSubs(g))...)
	return target, problems, warnings
}

// bookLinkPage is what the link checks read from the one-file book
// (wholeBook): every listed page's body, its ids and links moved into the
// page's own anchors. ponytail: its chrome, contents and index are generated
// links and not read; their anchors are si-book-contents and si-book-index.
func bookLinkPage(file string, listed []pageAt, offset map[string]int, finished func(pageAt, []hrefUse) []string) linkPage {
	lp := linkPage{rel: "book.html", file: file, ids: map[string]bool{"si-book-contents": true, "si-book-index": true}}
	rels := map[string]bool{}
	for _, p := range listed {
		rels[p.rel] = true
	}
	for _, p := range listed {
		a := chapterAnchor(p.rel)
		lp.ids[a] = true
		for id := range p.pf.bodyIDs {
			lp.ids[a+"-"+id] = true
		}
		for n := offset[p.file] + 1; n <= offset[p.file]+len(p.pf.entries); n++ {
			lp.ids[fmt.Sprintf("%s-ix-%d", a, n)] = true
		}
		for _, h := range finished(p, p.pf.bodyHrefs) {
			if strings.Contains(h, ":") || strings.HasPrefix(h, "/") {
				lp.hrefs = append(lp.hrefs, h)
				continue
			}
			path, frag, _ := strings.Cut(h, "#")
			target := p.rel
			if path != "" {
				target = filepath.ToSlash(filepath.Clean(filepath.Join(filepath.Dir(p.rel), path)))
			}
			switch {
			case target == "contents.html":
				h = "#si-book-contents"
			case target == "book-index.html":
				h = "#si-book-index"
			case !rels[target]:
			case frag == "":
				h = "#" + chapterAnchor(target)
			default:
				h = "#" + chapterAnchor(target) + "-" + frag
			}
			lp.hrefs = append(lp.hrefs, h)
		}
	}
	return lp
}

// linkPage is what the link checks read from one built page: its ids (index
// term anchors ix-ixFrom … ix-ixTo besides), and its links in order.
type linkPage struct {
	rel, file    string
	links        []linkAt // the links its source writes, each at its file and line
	quiet        bool     // its links are another page's too (the one-file book): not reported again
	ids          map[string]bool
	ixFrom, ixTo int
	isDeck       bool
	anyAnchor    bool // a generated page: not read, every anchor taken as there
	hrefs        []string
}

func (lp linkPage) has(frag string) bool {
	if lp.anyAnchor || lp.ids[frag] {
		return true
	}
	if m := ixIDRE.FindStringSubmatch(frag); m != nil && lp.ixTo > 0 {
		n, _ := strconv.Atoi(m[1])
		return n >= lp.ixFrom && n <= lp.ixTo
	}
	return false
}
