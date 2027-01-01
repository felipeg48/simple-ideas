package render

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Issue #72: a math warning points at the formula (line and columns), a
// slide heading keeps its {.class}, and flash cards keep footnote ids apart.
func TestDialectOnSlides(t *testing.T) {
	dir := t.TempDir()
	res := renderMD(t, dir, "# T\n\n---\n\n## Cost {#cost .wide}\n\nSome text.\n\nAnd é $\\nope + 1$ there.\n\n$$\n\\bad{x}\n$$\n")
	if !strings.Contains(string(res.HTML), `<h2 class="si-heading wide" id="cost">Cost</h2>`) {
		t.Error("the slide heading lost its class or id")
	}
	var got []string
	for _, w := range res.Warnings {
		if strings.Contains(w.Msg, "math:") {
			got = append(got, fmt.Sprintf("%s:%d:%d-%d: %s", filepath.Base(w.File), w.Line, w.Col, w.EndCol, w.Msg))
		}
	}
	want := []string{"d.md:9:7-18: math: unknown \\nope (drawn in red; see si rules math)", "d.md:12:1-8: math: unknown \\bad (drawn in red; see si rules math)"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("math warnings:\n got %q\nwant %q", got, want)
	}
	res = renderMD(t, dir, "---\ntype: flashcard\ntitle: F\n---\n\n# F\n\n## One?\n?\n> [!NOTE]\n> A note.\n\nWith a note[^1].\n\n[^1]: First.\n\n## Two?\n?\nAnother[^1].\n\n[^1]: Second.\n")
	if strings.Contains(string(res.HTML), "[!NOTE]") || !strings.Contains(string(res.HTML), `class="si-callout" data-kind="note"`) {
		t.Error("a flash card's alert is not a callout")
	}
	seen := map[string]bool{}
	for _, id := range fnIDRE.FindAllString(string(res.HTML), -1) {
		if seen[id] {
			t.Errorf("footnote id %s twice on the page", id)
		}
		seen[id] = true
	}
}

var fnIDRE = regexp.MustCompile(`id="[^"]*fn:\d+"`)
