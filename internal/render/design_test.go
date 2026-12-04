package render

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// TestDesignExamples renders both design examples, Markdown and AsciiDoc:
// the header, the pair, every design fence, the warning and the fonts.
func TestDesignExamples(t *testing.T) {
	for _, f := range []string{"container.md", "container-asciidoc.adoc"} {
		d, err := deck.Parse(filepath.Join("..", "..", "examples", "design", f))
		if err != nil {
			t.Fatal(err)
		}
		if len(d.Problems) > 0 {
			t.Fatalf("%s: %v", f, d.Problems)
		}
		res := Document(d, Options{})
		if len(res.Problems) > 0 {
			t.Fatalf("%s: %v", f, res.Problems)
		}
		page := string(res.HTML)
		for _, want := range []string{`data-si-doc="design"`, `<p class="si-design-status">`, `si-design-chip si-design-chip-first`,
			`<div class="si-design-pair">`, `<div class="si-design-src">`, `<div class="si-design-pic">`,
			`<div class="si-design-layer" data-look="ok">`, `<ol class="si-design-steps">`, `<li class="si-design-plain">`,
			`<pre class="si-design-tree">`, `<span class="si-design-hi">dist-container/</span>`, `<pre class="si-design-console">`,
			`<span class="si-design-cmd">$ si dist`, `data-kind="warning"`, `font-family:"Space Grotesk"`, `si-design-lead`} {
			if !strings.Contains(page, want) {
				t.Errorf("%s lacks %s", f, want)
			}
		}
		if strings.Contains(page, `class="si-doc-toc"`) {
			t.Errorf("%s: a design page has no contents column", f)
		}
	}
}

// TestDesignFencesOnlyOnDesignPages: elsewhere ```tree is plain code, and
// fonts: replaces the design faces.
func TestDesignFencesOnlyOnDesignPages(t *testing.T) {
	page, _ := renderTypedDoc(t, "---\ntype: article\ntitle: T\n---\n\n```tree\na/\n```\n")
	if strings.Contains(page, "si-design-tree") {
		t.Error("an article draws a design fence")
	}
	page, _ = renderTypedDoc(t, "---\ntype: design\ntitle: T\nfonts: off\n---\n\n## A\n\n```steps\nOne · `x` · y\n```\n")
	if !strings.Contains(page, "si-design-steps") || !strings.Contains(page, `font-family:"Space Grotesk"`) {
		t.Error("fonts: off keeps the design faces and the steps")
	}
}
