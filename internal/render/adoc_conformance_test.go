package render

import (
	"flag"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/docs"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

var updateAdoc = flag.Bool("update-adoc", false, "rewrite testdata/adoc/*.html with the local asciidoctor, and testdata/adoc-known.txt")

// TestAdocConformance converts every fixture in testdata/adoc with si and
// compares the page's structure (blocks, their text, inline marks, links,
// pictures) with what Asciidoctor wrote for it (testdata/adoc/NAME.html,
// made by `asciidoctor -s`; -update-adoc remakes them when asciidoctor is
// installed). Wrapper elements and class names do not count. A fixture in
// testdata/adoc-known.txt may differ (the line says why); any other
// difference fails, so the pass rate never drops.
func TestAdocConformance(t *testing.T) {
	files, _ := filepath.Glob("testdata/adoc/*.adoc")
	if len(files) < 50 {
		t.Fatalf("only %d fixtures", len(files))
	}
	known := map[string]string{}
	raw, _ := os.ReadFile("testdata/adoc-known.txt")
	for _, l := range strings.Split(string(raw), "\n") {
		if f := strings.Fields(l); len(f) > 0 && !strings.HasPrefix(l, "#") {
			known[f[0]] = l
		}
	}
	dir := t.TempDir()
	incs, _ := filepath.Glob("testdata/adoc/inc/*.adoc") // the parts fixtures include
	os.MkdirAll(filepath.Join(dir, "inc"), 0o755)
	for _, f := range incs {
		b, _ := os.ReadFile(f)
		os.WriteFile(filepath.Join(dir, "inc", filepath.Base(f)), b, 0o644)
	}
	pass := 0
	var fails []string
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".adoc")
		src, _ := os.ReadFile(f)
		want := strings.TrimSuffix(f, ".adoc") + ".html"
		if *updateAdoc {
			out, err := exec.Command("asciidoctor", "-s", "-a", "experimental", "-a", "stem", "-o", "-", f).Output()
			if err != nil {
				t.Fatalf("asciidoctor %s: %v", f, err)
			}
			os.WriteFile(want, out, 0o644)
		}
		ref, err := os.ReadFile(want)
		if err != nil {
			t.Fatalf("%s: no Asciidoctor output (go test ./internal/render -run TestAdocConformance -update-adoc): %v", name, err)
		}
		p := filepath.Join(dir, name+".adoc")
		os.WriteFile(p, append([]byte(":type: article\n"), src...), 0o644)
		d, err := deck.Parse(p)
		if err != nil {
			t.Fatal(err)
		}
		page := string(Deck(d, Options{}).HTML)
		body := page
		if i := strings.Index(page, `<main class="si-doc-body"`); i >= 0 {
			body = page[i:]
			if j := strings.Index(body, "</main>"); j >= 0 {
				body = body[:j]
			}
		}
		got, exp := skeleton(body), skeleton(string(ref))
		if got == exp {
			pass++
			if _, ok := known[name]; ok {
				t.Logf("%s matches Asciidoctor now: take it out of testdata/adoc-known.txt", name)
			}
			continue
		}
		fails = append(fails, name)
		if _, ok := known[name]; !ok && !*updateAdoc {
			t.Errorf("%s differs from Asciidoctor:\n--- asciidoctor ---\n%s\n--- si ---\n%s", name, exp, got)
		}
	}
	msg := fmt.Sprintf("AsciiDoc fixtures: %d of %d match Asciidoctor (%.1f%%)", pass, len(files), 100*float64(pass)/float64(len(files)))
	t.Log(msg)
	fmt.Println(msg)
	if *updateAdoc {
		var lines []string
		for _, n := range fails {
			why := "differs"
			if l, ok := known[n]; ok {
				if _, r, ok := strings.Cut(l, " "); ok {
					why = strings.TrimSpace(r)
				}
			}
			lines = append(lines, n+"  "+why)
		}
		os.WriteFile("testdata/adoc-known.txt", []byte("# AsciiDoc fixtures whose structure differs from Asciidoctor's, and why\n# (go test ./internal/render -run TestAdocConformance -update-adoc keeps the reasons).\n"+strings.Join(lines, "\n")+"\n"), 0o644)
	}
}

// TestAdocDocsCoverCorpus: every fixture names (// doc: …) the syntax it
// shows, and docs/asciidoc.md lists that syntax.
func TestAdocDocsCoverCorpus(t *testing.T) {
	files, _ := filepath.Glob("testdata/adoc/*.adoc")
	for _, f := range files {
		src, _ := os.ReadFile(f)
		first, _, _ := strings.Cut(string(src), "\n")
		doc, ok := strings.CutPrefix(first, "// doc: ")
		if !ok {
			t.Errorf("%s: the first line names its docs/asciidoc.md syntax (// doc: …)", f)
			continue
		}
		if !strings.Contains(docs.AsciiDoc, doc) {
			t.Errorf("%s: docs/asciidoc.md does not list %s", f, doc)
		}
	}
}

var (
	skelTagRE   = regexp.MustCompile(`(?s)<(/?)([a-zA-Z][a-zA-Z0-9]*)((?:[^>"']|"[^"]*"|'[^']*')*)>|<!--.*?-->`)
	skelAttrRE  = func(name string) *regexp.Regexp { return regexp.MustCompile(`\s` + name + `="([^"]*)"`) }
	skelHref    = skelAttrRE("href")
	skelSrc     = skelAttrRE("src")
	skelClass   = skelAttrRE("class")
	skelWS      = regexp.MustCompile(`\s+`)
	skelConumRE = regexp.MustCompile(`(?://|#|--|;)?\s*\*\((\d+)\)\*`)
	skelMathRE  = regexp.MustCompile(`\\\$.*?\\\$|\\\(.*?\\\)|\\\[.*?\\\]`)
	// si's own page furniture, and Asciidoctor's, that is not content
	skelSkip = []string{"si-anchor", "si-code-lang", "si-copy", "si-step-num", "si-callout-icon", "si-sr", "footnote-backref", "si-ico"}
	skelCtx  = map[string]string{"h1": "h1", "h2": "h2", "h3": "h3", "h4": "h4", "h5": "h5", "h6": "h6", "pre": "pre", "li": "li",
		"dt": "dt", "dd": "dd", "td": "cell", "th": "cell", "caption": "title", "figcaption": "title"}
	skelBlock = map[string]bool{"p": true, "div": true, "li": true, "dt": true, "dd": true, "td": true, "th": true, "h1": true, "h2": true,
		"h3": true, "h4": true, "h5": true, "h6": true, "pre": true, "blockquote": true, "tr": true, "table": true, "ul": true, "ol": true,
		"dl": true, "figure": true, "figcaption": true, "caption": true, "section": true, "aside": true, "hr": true}
	skelMark = map[string]string{"strong": "*", "b": "*", "em": "_", "i": "_", "code": "`", "mark": "#", "sup": "^", "sub": "~", "kbd": "+"}
)

// skeleton reduces a page to its structure: one line per run of text,
// prefixed by its block context (heading level, list item, cell, code,
// title), with inline marks, links and pictures written out.
func skeleton(s string) string {
	type frame struct {
		tag, ctx string
		skip     bool
		as       string // the tag it counts as (si's span.hl is a mark)
	}
	var stack []frame
	var runs []string
	var cur strings.Builder
	ctx := func() string {
		for k := len(stack) - 1; k >= 0; k-- {
			if stack[k].ctx != "" {
				return stack[k].ctx
			}
		}
		return "text"
	}
	inAdm := func() bool {
		for _, f := range stack {
			if f.ctx == "text" && f.tag == "div" {
				return true
			}
		}
		return false
	}
	skipping := func() bool {
		for _, f := range stack {
			if f.skip {
				return true
			}
		}
		return false
	}
	flush := func() {
		t := strings.TrimSpace(skelWS.ReplaceAllString(cur.String(), " "))
		t = skelWS.ReplaceAllString(skelConumRE.ReplaceAllString(t, " ($1)"), " ") // Asciidoctor: // <b class="conum">(1)</b>
		t = skelMathRE.ReplaceAllString(t, "math()")                               // Asciidoctor leaves math to MathJax: \$…\$, \(…\)
		t = strings.TrimSpace(strings.Trim(t, "✓❏"))                               // checklist marks (si draws a checkbox)
		if t != "" && t != "&#8203;" {
			runs = append(runs, ctx()+": "+t)
		}
		cur.Reset()
	}
	text := func(t string) {
		if skipping() {
			return
		}
		t = html.UnescapeString(t)
		t = strings.NewReplacer("\u00a0", " ", "\u200b", "", "\u2009", " ", "’", "'").Replace(t)
		cur.WriteString(t)
	}
	pos := 0
	for _, m := range skelTagRE.FindAllStringSubmatchIndex(s, -1) {
		text(s[pos:m[0]])
		pos = m[1]
		if m[4] < 0 { // a comment
			continue
		}
		closing, tag, attrs := s[m[2]:m[3]] == "/", strings.ToLower(s[m[4]:m[5]]), s[m[6]:m[7]]
		void := tag == "br" || tag == "img" || tag == "hr" || tag == "col" || tag == "input" || tag == "meta" || strings.HasSuffix(attrs, "/")
		if closing {
			for k := len(stack) - 1; k >= 0; k-- {
				if stack[k].tag == tag {
					as := stack[k].as
					if skelBlock[tag] || stack[k].ctx == "title" {
						flush()
					} else if mk, ok := skelMark[as]; ok && !skipping() && !(as == "code" && ctx() == "pre") {
						cur.WriteString(mk)
					} else if as == "a" && !skipping() {
						cur.WriteString("]")
					}
					stack = stack[:k]
					break
				}
			}
			continue
		}
		cls := ""
		if c := skelClass.FindStringSubmatch(attrs); c != nil {
			cls = " " + c[1] + " "
		}
		skip := tag == "script" || tag == "style" || tag == "svg" || tag == "button" || tag == "colgroup" || tag == "annotation"
		for _, k := range skelSkip {
			if strings.Contains(cls, " "+k+" ") {
				skip = true
			}
		}
		if skelBlock[tag] {
			flush()
		}
		if tag == "hr" && !skipping() {
			runs = append(runs, "hr")
		}
		if tag == "br" && !skipping() {
			cur.WriteString(" / ")
		}
		if tag == "img" && !skipping() {
			if v := skelSrc.FindStringSubmatch(attrs); v != nil {
				cur.WriteString("img(" + v[1] + ")")
			}
		}
		if tag == "math" && !skipping() {
			cur.WriteString("math()")
			skip = true
		}
		if void {
			continue
		}
		c := skelCtx[tag]
		if strings.Contains(cls, " title ") || strings.Contains(cls, " si-callout-title ") || strings.Contains(cls, " si-code-title ") {
			c = "title"
		}
		if strings.Contains(cls, " admonitionblock ") || strings.Contains(cls, " si-callout ") { // its table only lays out the label and the text; an admonition, in a list item too
			c = "text"
		}
		if tag == "td" && inAdm() {
			c = ""
		}
		if strings.Contains(cls, " si-co ") && ctx() == "pre" && !skipping() { // si's code callout badge
			if v := regexp.MustCompile(`data-co="(\d+)"`).FindStringSubmatch(attrs); v != nil {
				cur.WriteString(" (" + v[1] + ")")
			}
		}
		if tag == "code" && ctx() == "pre" { // code inside a block is the block, not an inline mark
			stack = append(stack, frame{tag, "", skip, tag})
			continue
		}
		as := tag
		if tag == "span" && strings.Contains(cls, " hl ") { // si's ==highlight== is AsciiDoc's #mark#
			as = "mark"
		}
		if tag == "a" && !skelHref.MatchString(attrs) { // <a id="x"></a>: an anchor, not a link
			as = ""
		}
		if c == "title" {
			flush()
		}
		if !skipping() && !skip {
			if mk, ok := skelMark[as]; ok {
				cur.WriteString(mk)
			}
			if as == "a" {
				cur.WriteString("[")
			}
		}
		stack = append(stack, frame{tag, c, skip, as})
	}
	text(s[pos:])
	flush()
	return strings.Join(runs, "\n")
}
