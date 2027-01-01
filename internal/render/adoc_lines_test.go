package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestAdocProblemLines: a missing image is reported at its own line, in a
// deck's slide, a table, an admonition, a list and an included part (#77).
func TestAdocProblemLines(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"d.adoc":       "= Deck\n\n== Slide\n\npara one\n\n* item\n* item two\n\nimage::nope.png[]\n\n== Next\n\ntext\n\n[cols=\"1,1\"]\n|===\n|a |image:nope3.png[]\n|===\n\nNOTE: image:nope4.png[] in note\n",
		"a.adoc":       "= A\n:type: article\n\n== Sec\n\ninclude::parts/p.adoc[]\n",
		"parts/p.adoc": "== Part\n\ntext\n\nmore\n\nimage::nope6.png[]\n",
	})
	want := map[string][]string{
		"d.adoc": {"d.adoc:10: missing file: nope.png", "d.adoc:18: missing file: nope3.png", "d.adoc:21: missing file: nope4.png"},
		"a.adoc": {"p.adoc:7: missing file: nope6.png"},
	}
	for f, ws := range want {
		d, err := deck.Parse(filepath.Join(dir, f))
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, p := range Deck(d, Options{}).Problems {
			got = append(got, p.String())
		}
		all := strings.Join(got, "\n")
		for _, w := range ws {
			if !strings.Contains(all, w) {
				t.Errorf("%s: want %q, got:\n%s", f, w, all)
			}
		}
	}
}

// TestGuideLinkProblemLines: a broken link between .adoc guide pages is
// reported at its line, as written (#77).
func TestGuideLinkProblemLines(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"_nav.md":  "---\ntitle: G\n---\n\n- [One](one.adoc)\n- [Two](two.adoc)\n",
		"one.adoc": "= One\n\nIntro.\n\nSee xref:two.adoc#nope[] and\nxref:three.adoc[] and xref:two.adoc#_second_part[].\n",
		"two.adoc": "= Two\n\n== Second part\n\ntext\n",
	})
	g, err := deck.LoadGuide(dir)
	if err != nil {
		t.Fatal(err)
	}
	pages, probs, _ := RenderGuide(g, Options{})
	var got []string
	for _, p := range probs {
		got = append(got, p.String())
	}
	all := strings.Join(got, "\n")
	for _, w := range []string{"one.adoc:5: link to two.adoc#nope: no such anchor on that page", "one.adoc:6: link to three.adoc: no such page in the guide"} {
		if !strings.Contains(all, w) {
			t.Errorf("want %q, got:\n%s", w, all)
		}
	}
	if len(probs) != 2 {
		t.Errorf("want 2 problems, got:\n%s", all)
	}
	if one := string(pages[0].Result.HTML); !strings.Contains(one, `<a href="two.html#_second_part">Second part</a>`) {
		t.Error("a cross-page xref with no text takes the section's title")
	}
}
