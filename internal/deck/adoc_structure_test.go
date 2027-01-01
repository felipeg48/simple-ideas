package deck

import (
	"path/filepath"
	"strings"
	"testing"
)

// What the conformance corpus cannot see (it compares text runs, not rows
// or list boundaries), and the problems an include reports.
func TestAdocStructure(t *testing.T) {
	// a first cell that wraps: two columns, two rows
	md := adocToMarkdown("|===\n|Cell with\ntwo lines |Next\n\n|r2a |r2b\n|===\n")
	if strings.Count(md, "<col ") != 2 || strings.Count(md, "<tr>") != 2 {
		t.Errorf("want 2 columns and 2 rows:\n%s", md)
	}
	// the first row ends where a later line starts with a cell
	md = adocToMarkdown("|===\n|a |b\n|c |d\n\n|1 |2\n|===\n")
	if strings.Count(md, "<col ") != 0 && strings.Count(md, "<col ") != 2 || strings.Contains(md, "| a | b | c |") {
		t.Errorf("want 2 columns:\n%s", md)
	}
	// //- and [] split a list: the next list has the other marker
	md = adocToMarkdown("* one\n\n//-\n\n* two\n\n[]\n* three\n\n. a\n\n//-\n\n. b\n")
	for _, want := range []string{"- one\n\n* two\n\n- three", "1. a\n\n1) b"} {
		if !strings.Contains(md, want) {
			t.Errorf("want %q in:\n%s", want, md)
		}
	}
	// a comment inside a list, with no blank line before it, splits nothing
	if md = adocToMarkdown("* one\n// c\n* two\n"); !strings.Contains(md, "- one\n- two") {
		t.Errorf("one list:\n%s", md)
	}
	// + after blank lines: one level up for each
	md = adocToMarkdown("* x\n** y\n*** z\n\n\n+\nto x\n* next\n")
	if !strings.Contains(md, "\n  to x\n") || !strings.Contains(md, "\n- next") {
		t.Errorf("want the paragraph on x and next as an item:\n%s", md)
	}
	// subs= on a listing: markup in the code, markers and the list as HTML
	md = adocToMarkdown("[source,java,subs=\"+quotes\"]\n----\nint *n*; // <1>\n----\n<1> The sum.\n\n----\nplain *x* // <1>\n----\n<1> Kept.\n")
	for _, want := range []string{`int <strong>n</strong>; // <b class="conum">(1)</b>`, `<div class="colist arabic"><ol><li><p>The sum.</p></li></ol></div>`, "```\nplain *x* // <1>\n```", "<1> Kept."} {
		if !strings.Contains(md, want) {
			t.Errorf("want %q in:\n%s", want, md)
		}
	}
	// escaped directives inside a listing lose only the backslash
	if md = adocToMarkdown("----\n\\ifdef::on[]\n\\include::x.adoc[]\n----\n"); !strings.Contains(md, "```\nifdef::on[]\ninclude::x.adoc[]\n```") {
		t.Errorf("want the lines as written:\n%s", md)
	}
}

func TestAdocIncludePart(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"m.adoc":     "= M\n:type: article\n\ninclude::inc/p.adoc[tag=b]\n\ninclude::inc/p.adoc[lines=1..2;9]\n\ninclude::inc/p.adoc[tags=a;nope]\n\ninclude::inc/p.adoc[tag=b,leveloffset=+1]\n",
		"inc/p.adoc": "// tag::a[]\nPart A.\n// end::a[]\n\n// tag::b[]\n== B\n\nPart B, <<nowhere>>.\nLast line.\n// end::b[]\n",
	})
	d, err := Parse(filepath.Join(dir, "m.adoc"))
	if err != nil {
		t.Fatal(err)
	}
	ps := problemsText(d)
	if len(d.Problems) > 0 || strings.Contains(ps, "not found: inc") {
		t.Errorf("a file that exists is never not found:\n%s", ps)
	}
	for _, want := range []string{`m.adoc:8: include inc/p.adoc: tag "nope" not found`, `inc/p.adoc:8:9: AsciiDoc: xref to "nowhere"`} {
		if !strings.Contains(ps, want) {
			t.Errorf("want %q in:\n%s", want, ps)
		}
	}
	var text []string
	for _, p := range d.Slides {
		text = append(text, p.Body)
	}
	all := strings.Join(text, "\n")
	for _, want := range []string{"## B", "### B", "Part A.", "Last line."} {
		if !strings.Contains(all, want) {
			t.Errorf("want %q in the page:\n%s", want, all)
		}
	}
	if n := strings.Count(all, "Part A."); n != 2 {
		t.Errorf("Part A. %d times, want 2 (lines=1..2 and tags=a)", n)
	}
}
