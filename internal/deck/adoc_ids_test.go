package deck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFiles writes name -> text under a temp folder and returns it.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func problemsText(d *Deck) string {
	var b strings.Builder
	for _, p := range append(append([]Problem{}, d.Problems...), d.Warnings...) {
		b.WriteString(p.String() + "\n")
	}
	return b.String()
}

// TestAdocIDsFromTheirLine: idprefix, idseparator and sectids act from the
// line where they are set; ids follow Asciidoctor for titles with
// replacements (#76).
func TestAdocIDsFromTheirLine(t *testing.T) {
	md := adocToMarkdown("= T\n\n== One\n\n:idprefix:\n\n== Two\n\nSee <<_one>>.\n\n:sectids!:\n\n== Three\n\n:sectids:\n:idseparator: -\n\n== Four Five\n\n:idprefix: _\n:idseparator: _\n\n== A -- B\n\n== It's \"`quoted`\" and done...\n")
	for _, w := range []string{"## One {#_one}", "## Two {#two}", "[One](#_one)", "## Three\n", "## Four Five {#four-five}", "{#_ab}", "{#_its_quoted_and_done}"} {
		if !strings.Contains(md, w) {
			t.Errorf("missing %q in:\n%s", w, md)
		}
	}
}

// TestAdocXrefText: no xref is an empty link (#76).
func TestAdocXrefText(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"one.adoc": "= One\n:type: article\n\n== Plain Section\n\nSee <<missing>>, <<Plain Section>>,\nxref:two.adoc#_second_part[], xref:two.adoc[] and xref:two.adoc#_nope[].\n\n[bibliography]\n== Refs\n\n* [[[pp]]] A book.\n\nSee <<pp>>. stem:[\\frac{a}{b}] and pass:[{zz}].\n",
		"two.adoc": "= Two\n\n== Second part\n\ntext\n",
	})
	d, err := Parse(filepath.Join(dir, "one.adoc"))
	if err != nil {
		t.Fatal(err)
	}
	var body strings.Builder
	for _, s := range d.Slides {
		body.WriteString(s.Body + "\n")
	}
	for _, w := range []string{"[[missing]](#missing)", "[Plain Section](#_plain_section)", "[Second part](two.adoc#_second_part)", "[Two](two.adoc)", "[two.html](two.adoc#_nope)", "[[pp]](#pp)"} {
		if !strings.Contains(body.String(), w) {
			t.Errorf("missing %q in:\n%s", w, body.String())
		}
	}
	ps := problemsText(d)
	if !strings.Contains(ps, `one.adoc:6:5: AsciiDoc: xref to "missing"`) {
		t.Errorf("want the broken xref at its line:\n%s", ps)
	}
	for _, no := range []string{`"pp"`, "Plain Section", "{a}", "{b}", "{zz}"} {
		if strings.Contains(ps, no) {
			t.Errorf("unexpected problem naming %s:\n%s", no, ps)
		}
	}
}

// TestAdocIncludes: opts=optional, ids repeated by a part (_2), xrefs across
// includer and parts, leveloffset (#75, #82).
func TestAdocIncludes(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"main.adoc":       "= Main\n:type: article\n\n[[intro-anchor]]\n== Intro\n\nSee <<_part_heading_2>>.\n\ninclude::parts/p.adoc[]\n\ninclude::parts/p.adoc[]\n\ninclude::parts/missing.adoc[opts=optional]\n\ninclude::parts/chap.adoc[leveloffset=+1]\n\n:leveloffset: +1\n\ninclude::parts/chap.adoc[]\n\n:leveloffset!:\n\n== After\n",
		"parts/p.adoc":    "== Part heading\n\nBack to <<intro-anchor>>.\n\nAnd <<nowhere>>.\n",
		"parts/chap.adoc": "= Chapter\n\ntext\n\n== Chapter sub\n",
	})
	d, err := Parse(filepath.Join(dir, "main.adoc"))
	if err != nil {
		t.Fatal(err)
	}
	var body strings.Builder
	for _, s := range d.Slides {
		body.WriteString(s.Body + "\n")
	}
	for _, w := range []string{"## Part heading {#_part_heading}", "## Part heading {#_part_heading_2}", "[Part heading](#_part_heading_2)", "[Intro](#intro-anchor)",
		"## Chapter {#_chapter}", "### Chapter sub {#_chapter_sub}", "## Chapter {#_chapter_2}", "### Chapter sub {#_chapter_sub_2}", "## After {#_after}"} {
		if !strings.Contains(body.String(), w) {
			t.Errorf("missing %q in:\n%s", w, body.String())
		}
	}
	ps := problemsText(d)
	if len(d.Problems) > 0 || strings.Contains(ps, "leveloffset") || strings.Contains(ps, "intro-anchor") {
		t.Errorf("unexpected problems:\n%s", ps)
	}
	if !strings.Contains(ps, `parts/p.adoc:5:5: AsciiDoc: xref to "nowhere"`) {
		t.Errorf("want the broken xref in the part, at its line:\n%s", ps)
	}
	if strings.Count(ps, `"nowhere"`) != 1 {
		t.Errorf("a part included twice warns once:\n%s", ps)
	}
	// without optional, a missing include stays an error
	dir = writeFiles(t, map[string]string{"m.adoc": "= M\n:type: article\n\ninclude::gone.adoc[]\n"})
	d, _ = Parse(filepath.Join(dir, "m.adoc"))
	if len(d.Problems) != 1 || !strings.Contains(d.Problems[0].String(), "m.adoc:4:10: include not found: gone.adoc") {
		t.Errorf("want the missing include as a problem: %v", d.Problems)
	}
}

// TestAdocCollapsibleAndRoles: [%collapsible] is <details>, a role on an
// admonition is kept (#77).
func TestAdocCollapsibleAndRoles(t *testing.T) {
	md := adocToMarkdown(".Answer\n[%collapsible]\n====\nHidden.\n====\n\n[NOTE.lead]\nA note.\n")
	for _, w := range []string{"<details>\n<summary class=\"title\">Answer</summary>", "</details>", "<div class=\"lead\">\n\n> [!NOTE]\n> A note.\n\n</div>"} {
		if !strings.Contains(md, w) {
			t.Errorf("missing %q in:\n%s", w, md)
		}
	}
}

// TestAdocAttributesFromTheirLine: imagesdir and sectnums act from their
// line, an unset idprefix or idseparator is the default again, a link in a
// title gives the id its text, a span keeps its id (#90).
func TestAdocAttributesFromTheirLine(t *testing.T) {
	md := adocToMarkdown("= T\n\nimage::a.png[]\n\n:imagesdir: img\n\nimage::b.png[]\n\n:sectnums:\n\n== One\n\n:sectnums!:\n\n== Plain\n\n:sectnums:\n\n== Two\n\n[appendix]\n== App\n\n=== App Sub\n\n" +
		":sectnums!:\n:idprefix:\n:idseparator: -\n\n== Five Six\n\n:idprefix!:\n:idseparator!:\n\n== Seven Eight\n\n== Section with `code` and *bold* and https://x.org[link]\n\n" +
		"Some [#anid.r]#text#. A {backslash}{backtick} pair.\n\n[#fig]\n.Floor plan\nimage::c.png[]\n\nSee <<fig>>.\n")
	for _, w := range []string{"](a.png)", "](img/b.png)", `## 1\. One {#_one}`, "## Plain {#_plain}", `## 2\. Two {#_two}`, "### A.1. App Sub {#_app_sub}", "{#five-six}", "{#_seven_eight}",
		"{#_section_with_code_and_bold_and_link}", `<span id="anid" class="r">text</span>`, "A \\\\\\` pair", "[Floor plan](#fig)"} {
		if !strings.Contains(md, w) {
			t.Errorf("missing %q in:\n%s", w, md)
		}
	}
	if md := adocToMarkdown("= T\n:long: first + \\\nsecond \\\nthird\n\n{long}\n"); !strings.Contains(md, "first<br>\nsecond third") {
		t.Errorf("a + \\ in an attribute value is a hard break:\n%s", md)
	}
}
