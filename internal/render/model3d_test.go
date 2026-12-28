package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

func TestModel3DFence(t *testing.T) {
	res := chartMD(t, "# Layers\n\n```3d spin=slow\nstack OSI · numbers\n  - Application\n  - Transport {note=\"TCP\"}\nstep explode\nstep lift Transport\n```\n\nNotes: One. [CLICK] Two. [CLICK]\n\n---\n\n# Plain\n\nNo models here.\n")
	page := string(res.HTML)
	if len(res.Problems) != 0 {
		t.Fatalf("problems %v", res.Problems)
	}
	if res.Steps != 2 {
		t.Errorf("steps = %d, want 2 (one per 3d step)", res.Steps)
	}
	for _, want := range []string{
		`<figure class="si-figure si-m3d" aria-label="3D model" data-m3d="`,
		`<li>OSI</li><li class="si-m3d-sub">Application</li><li class="si-m3d-sub">Transport (TCP)</li>`,
		`class="si-step si-m3d-mark" data-step="1"`,
		`.si-m3d-stage{`,
		`function Model(fig)`,
		`THREE.OrbitControls`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(page, "data-m3d-nav><div") {
		t.Error("a slide's model follows the builds, it gets no nav")
	}

	plain := string(chartMD(t, "# Plain\n\nNo models.\n").HTML)
	if strings.Contains(plain, "function Model(fig)") || strings.Contains(plain, "THREE.OrbitControls") {
		t.Error("a page without a 3d fence carries three.js")
	}

	doc, dres := renderTypedDoc(t, "---\ntype: article\ntitle: A\n---\n\n# A\n\n```3d\nserver API\ndatabase DB\nAPI -> DB\nstep packet API -> DB\n```\n")
	if len(dres.Problems) != 0 {
		t.Fatalf("doc problems %v", dres.Problems)
	}
	if !strings.Contains(doc, "data-m3d-nav><div") || !strings.Contains(doc, "function Model(fig)") {
		t.Error("a document's model gets the nav and the runtime")
	}

	bad := chartMD(t, "# Bad\n\n```3d\nteapot Tea\n```\n")
	if len(bad.Problems) == 0 || !strings.Contains(bad.Problems[0].Msg, `unknown model "teapot"`) {
		t.Errorf("problems = %v", bad.Problems)
	}
}

func TestArrangeDirective(t *testing.T) {
	page := func(md string) (string, []deck.Problem) {
		p := filepath.Join(t.TempDir(), "a.md")
		if err := os.WriteFile(p, []byte(md), 0o644); err != nil {
			t.Fatal(err)
		}
		d, err := deck.Parse(p)
		if err != nil {
			t.Fatal(err)
		}
		res := Deck(d, Options{})
		return string(res.HTML), res.Problems
	}
	html, probs := page("---\ntitle: T\n---\n# T\n\n---\n\n## A\n\n<!-- arrange: fan · one by one -->\n- One\n- **Two**\n- Three\n\nNotes: a [CLICK] b [CLICK] c [CLICK] d\n")
	if len(probs) > 0 {
		t.Errorf("problems: %v", probs)
	}
	for _, want := range []string{`class="si-arrange"`, `data-arrange="fan"`, `data-arrange-each`, `data-arrange-steps="1 2 3"`, `si-arrange-mark`, `function place(k, i, n)`} {
		if !strings.Contains(html, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if n := strings.Count(html, `class="si-step si-arrange-mark"`); n != 3 {
		t.Errorf("%d marks, want 3", n)
	}
	plain, _ := page("---\ntitle: T\n---\n# T\n\n---\n\n## A\n\n- One\n")
	if strings.Contains(plain, "function place(k, i, n)") {
		t.Error("arrange.js on a page without an arrangement")
	}
	_, probs = page("---\ntitle: T\n---\n# T\n\n---\n\n## A\n\n<!-- arrange: fan -->\nJust words.\n")
	if len(probs) == 0 {
		t.Error("arrange on a paragraph: no problem")
	}
}

func TestCardStyles(t *testing.T) {
	res := chartMD(t, "# T\n\n<!-- cards: 2 · style=ticket -->\n\n### One\nA.\n\n### Two · style=glow · teal\nB.\n\n<!-- cards: 2 · style=teapot -->\n\n### Three\nC.\n")
	page := string(res.HTML)
	for _, want := range []string{`class="si-cell card si-cs-ticket"`, `class="si-cell card teal si-cs-glow"`, `.si-cell.si-cs-ticket`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	found := false
	for _, p := range res.Problems {
		found = found || strings.Contains(p.Msg, "style needs one of")
	}
	if !found {
		t.Errorf("no problem for style=teapot: %v", res.Problems)
	}
}
