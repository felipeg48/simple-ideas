package deck

import (
	"path/filepath"
	"strings"
	"testing"
)

// Issue #91.5: the same written id on two headings is a warning at the
// second one's #id: in an article, on two slides; an id in a fence is text.
func TestDuplicateHeadingIDs(t *testing.T) {
	for _, c := range []struct {
		name, src      string
		line, col, end int
	}{
		{"article", "---\ntype: article\ntitle: T\n---\n\n# T\n\n## One {#same}\n\ntext\n\n```\n## In code {#same}\n```\n\n## Two {.wide #same}\n", 16, 15, 20},
		{"slides", "# T\n\n---\n\n## Cols {#cols}\n\n- a\n\n---\n\n## Étape {#cols}\n\n- b\n", 11, 11, 16},
	} {
		d, err := Parse(filepath.Join(write(t, map[string]string{"a.md": c.src}), "a.md"))
		if err != nil {
			t.Fatal(err)
		}
		var got []Problem
		for _, w := range d.Warnings {
			if strings.Contains(w.Msg, "duplicate id") {
				got = append(got, w)
			}
		}
		if len(got) != 1 || got[0].Line != c.line || got[0].Col != c.col || got[0].EndCol != c.end {
			t.Errorf("%s: %+v (all: %+v)", c.name, got, d.Warnings)
		}
	}
	d, _ := Parse(filepath.Join(write(t, map[string]string{"a.md": "# T\n\n---\n\n## A {#a}\n\n- a\n\n---\n\n## B {#b}\n\n- b\n"}), "a.md"))
	if len(d.Warnings) != 0 {
		t.Errorf("ids that differ: %+v", d.Warnings)
	}
}
