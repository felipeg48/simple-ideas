package render

import (
	"os"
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

// TestLabWorkspaceMarkup: check sentences, hints, open/shell markers, tab=
// on a fence and window.SI_LAB on a lab page with the drawer.
func TestLabWorkspaceMarkup(t *testing.T) {
	src := "---\ntype: lab\ntitle: L\nlab-layout: focus\nlab-tabs: shell lab, shell Logs · tail -f x.log, file todo.txt\n---\n\n# L\n\n## One\n\n" +
		"```bash tab=Logs\nls\n```\n\n<!-- check: test -d notes · as \"notes exists\" -->\n<!-- hint: case matters -->\n<!-- open: todo.txt -->\n<!-- shell: Build · make -->\n"
	page, res := renderTypedDocOpts(t, src, Options{Terminal: true, LabServer: true})
	if len(res.Problems) > 0 {
		t.Fatalf("problems: %v", res.Problems)
	}
	for _, want := range []string{`<p class="si-check-how si-check-as">notes exists</p>`, `<details class="si-hint"><summary>Hint</summary><p>case matters</p>`,
		`<span class="si-lab-open" data-arg="todo.txt" data-cmd=""`, `<span class="si-lab-shell" data-arg="Build" data-cmd="make"`, `data-tab="Logs"`,
		`window.SI_LAB = {"lab":true,"layout":"focus","tabs":[{"kind":"shell","name":"lab"},{"kind":"shell","name":"Logs","cmd":"tail -f x.log"},{"kind":"file","name":"todo.txt"}]}`} {
		if !strings.Contains(page, want) {
			t.Errorf("lacks %s", want)
		}
	}
}

func renderTypedDocOpts(t *testing.T, src string, opt Options) (string, Result) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "p.md")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := deck.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	res := Document(d, opt)
	return string(res.HTML), res
}

// TestLabPillsAndPut: [x](tab:…) and [x](file:…#n) are pills; file= line=
// on a fence carries where its code goes. AsciiDoc's link: gives the same.
func TestLabPillsAndPut(t *testing.T) {
	md := "---\ntype: lab\ntitle: L\n---\n\n# L\n\nIn [the terminal](tab:lab), then [app.py](file:app.py#33).\n\n```python file=app.py line=33\nprint(1)\n```\n"
	page, _ := renderTypedDocOpts(t, md, Options{Terminal: true})
	for _, want := range []string{`<a class="si-lab-pill" data-kind="tab" data-target="lab" href="#" role="button">the terminal</a>`,
		`<a class="si-lab-pill" data-kind="file" data-target="app.py#33" href="#" role="button">app.py</a>`, `data-file="app.py" data-line="33"`} {
		if !strings.Contains(page, want) {
			t.Errorf("lacks %s", want)
		}
	}
	p := filepath.Join(t.TempDir(), "l.adoc")
	os.WriteFile(p, []byte("= L\n:type: lab\n\nIn link:tab:SQL[the SQL shell], go.\n"), 0o644)
	d, err := deck.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	if page := string(Document(d, Options{}).HTML); !strings.Contains(page, `data-kind="tab" data-target="SQL"`) {
		t.Error("AsciiDoc link:tab: is a pill")
	}
}
