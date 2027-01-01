package docsite

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/docs"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/render"
)

// Every Markdown example of the rules and the manual, written as AsciiDoc by
// the site, renders the same slides as the Markdown.
func TestAdocExamplesRenderTheSame(t *testing.T) {
	dir := t.TempDir()
	body := regexp.MustCompile(`(?s)<main.*</main>|<section class="si-slide.*`)
	build := func(name, src string) string {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte(src), 0o644)
		d, err := deck.Parse(p)
		if err != nil {
			return "error: " + err.Error()
		}
		out := regexp.MustCompile(` data-src="[^"]*"`).ReplaceAllString(body.FindString(string(render.Deck(d, render.Options{}).HTML)), "")
		// section ids follow each language's own rule (Markdown: the-receipt,
		// AsciiDoc: _the_receipt), and AsciiDoc writes an apostrophe as ’
		out = headIDRE.ReplaceAllString(out, `$1""`)
		out = cardIDRE.ReplaceAllString(out, "") // a flash card's id is a hash of its source text
		out = stemRE.ReplaceAllString(out, "$1") // AsciiDoc display math keeps Asciidoctor's stemblock wrapper
		return strings.ReplaceAll(out, "’", "'")
	}
	n := 0
	srcs := []string{docs.Rules, docs.Manual}
	fs.WalkDir(docs.Site, "site", func(p string, e fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".md") {
			raw, _ := fs.ReadFile(docs.Site, p)
			srcs = append(srcs, string(raw))
		}
		return nil
	})
	for _, src := range srcs {
		for _, ex := range mdExamples(src) {
			n++
			md, ad := build("e.md", ex), strings.ReplaceAll(build("e.adoc", deck.MarkdownToAdoc(ex)), `"e.adoc"`, `"e.md"`)
			if md != ad {
				i := 0
				for i < len(md) && i < len(ad) && md[i] == ad[i] {
					i++
				}
				t.Errorf("example %d renders differently as AsciiDoc:\n%s\n--- adoc ---\n%s\n--- back ---\n%s\n--- md at diff ---\n%s\n--- adoc at diff ---\n%s", n, ex, deck.MarkdownToAdoc(ex), deck.AdocToMarkdown(deck.MarkdownToAdoc(ex)), md[max(i-80, 0):min(i+150, len(md))], ad[max(i-80, 0):min(i+150, len(ad))])
			}
		}
	}
	if n < 40 {
		t.Errorf("only %d examples found", n)
	}
}

var stemRE = regexp.MustCompile(`(?s)<div class="stemblock">\n(<math display="block">.*?</math>\n?)</div>\n?`)

var cardIDRE = regexp.MustCompile(` data-id="[0-9a-f]{10}"`)

var headIDRE = regexp.MustCompile(`(<h[1-6][^>]*\sid=|class="si-anchor" href=|<a href=)"#?[\w.-]*"`)

func TestWithAdocTabs(t *testing.T) {
	got := withAdoc("Intro\n\n  ```markdown\n  ## Hi **there**\n  ```\n", nil)
	for _, w := range []string{"  <!-- tabs -->", "  ```markdown title=Markdown", "  ## Hi **there**", "  ```asciidoc title=AsciiDoc", "  == Hi *there*"} {
		if !strings.Contains(got, w+"\n") {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}
}

func TestDemoScriptHasNoResult(t *testing.T) {
	if !demoScriptRE.MatchString("---\ntype: demo\napp: app\n---\n\n## Pay\n- go /\n") || demoScriptRE.MatchString("---\ntype: article\n---\n# x\n") || !demoScriptRE.MatchString("## Before\n\n- run make seed\n") || demoScriptRE.MatchString("- a list\n- of things\n") {
		t.Error("a demo script is told apart from a page")
	}
}
