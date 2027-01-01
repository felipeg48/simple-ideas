package render

import (
	"fmt"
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
		"d.adoc": {"d.adoc:10:8: missing file: nope.png", "d.adoc:18:11: missing file: nope3.png", "d.adoc:21:13: missing file: nope4.png"},
		"a.adoc": {"p.adoc:7:8: missing file: nope6.png"},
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
	for _, w := range []string{"one.adoc:5:5: link to two.adoc#nope: no such anchor on that page", "one.adoc:6:1: link to three.adoc: no such page in the guide"} {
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

// TestGuideLinkProblemPlaces: a link problem is reported where the link is
// written (not at a plain mention above it), once for every occurrence, with
// its columns, in the included part that wrote it; a book does not repeat it
// for its one-file build; an included part is not an orphan; a short table
// row is reported at its own line (#90).
func TestGuideLinkProblemPlaces(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"_nav.md":      "---\ntitle: B\ntype: book\n---\n\n- [One](one.adoc)\n- [Two](two.adoc)\n",
		"one.adoc":     "= One\n\nPlain text: two.adoc#nope here.\n\n== Section\n\nSee xref:two.adoc#nope[a link] and xref:two.adoc#nope[again],\nand xref:three.adoc[gone] with image:gone.png[] and {unset-attr}.\n\ninclude::parts/p.adoc[]\n\n|===\n|a |b\n\n|1 |2\n|3\n|===\n",
		"parts/p.adoc": "== Part\n\nSee <<localnope>> and xref:two.adoc#partnope[x].\n",
		"two.adoc":     "= Two\n:sectnums:\n\n== Second\n\ntext\n",
	})
	g, err := deck.LoadGuide(dir)
	if err != nil {
		t.Fatal(err)
	}
	pages, probs, warns := RenderGuide(g, Options{})
	for _, p := range pages { // a book numbers its chapters' sections: :sectnums: does not number them again
		if strings.Contains(string(p.Result.HTML), "1. Second") {
			t.Errorf("%s: :sectnums: numbered a book chapter's section", p.Rel)
		}
	}
	var got []string
	for _, p := range append(probs, warns...) {
		got = append(got, fmt.Sprintf("%s [%d,%d)", p.String(), p.Col, p.EndCol))
	}
	all := strings.Join(got, "\n")
	for _, w := range []string{
		"one.adoc:7:5: link to two.adoc#nope: no such anchor on that page [5,31)",
		"one.adoc:7:36: link to two.adoc#nope: no such anchor on that page [36,61)",
		"one.adoc:8:5: link to three.adoc: no such page in the guide [5,26)",
		"one.adoc:8:38: missing file: gone.png [38,46)",
		"one.adoc:8:53: AsciiDoc: attribute {unset-attr} is not set (kept as written) [53,65)",
		"p.adoc:3:5: link to <<localnope>>: no such anchor on that page [5,18)",
		"p.adoc:3:5: AsciiDoc: xref to \"localnope\": no anchor or section has that id [5,18)",
		"p.adoc:3:23: link to two.adoc#partnope: no such anchor on that page [23,48)",
		"one.adoc:16: AsciiDoc: the last row of this table has 1 of 2 cells",
	} {
		if !strings.Contains(all, w) {
			t.Errorf("want %q, got:\n%s", w, all)
		}
	}
	for _, no := range []string{"one.adoc:3", "book.md", ".md#", "not listed"} {
		if strings.Contains(all, no) {
			t.Errorf("unexpected %q in:\n%s", no, all)
		}
	}
	if len(probs) != 6 {
		t.Errorf("want 6 problems, got %d:\n%s", len(probs), all)
	}
}
