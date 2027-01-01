package deck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdocToMarkdown(t *testing.T) {
	src := `= My Talk
:author: Ada
:theme: paper

== Intro

Some *bold* and a https://example.com[link].

* one
* two

[source,go]
----
x := 1
----

NOTE: heads up.

// a comment to drop
=== Sub`
	md := adocToMarkdown(src)
	for _, want := range []string{
		"---\ntitle: My Talk",
		"author: Ada",
		"theme: paper",
		"# My Talk",
		"\n---\n",       // slide break before the section
		"## Intro",      // == -> ##
		"Some **bold**", // inline bold
		"[link](https://example.com)",
		"- one", // list
		"```go", // source block fence
		"x := 1",
		"> [!NOTE]\n> heads up.",
		"### Sub", // === -> ###
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in:\n%s", want, md)
		}
	}
	if strings.Contains(md, "a comment to drop") {
		t.Error("// comment not dropped")
	}
}

func TestAdocDeepFeatures(t *testing.T) {
	src := `== Features

A quote:

[quote]
____
Simplicity is prerequisite for reliability.
____

Options::
Term:: a *bold* definition

[cols="1,1"]
|===
| Name | Role

| Ada | Engineer
| Bob | Designer
|===

include::appendix.adoc[]
`
	md := adocToMarkdown(src)
	for _, want := range []string{
		"> Simplicity is prerequisite",  // quote block -> blockquote
		`<dt class="hdlist1">Term</dt>`, // description list, Asciidoctor's markup
		"a **bold** definition",         // its Markdown body
		"| Name | Role |",               // a plain table stays a Markdown table
		"| --- | --- |",
		"| Ada | Engineer |",
		"<!-- include: appendix.adoc -->", // include::
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in:\n%s", want, md)
		}
	}
}

func TestAdocCallouts(t *testing.T) {
	src := "[source,go]\n----\nfmt.Println(\"hi\") // <1>\n----\n<1> prints a greeting\n<2> and returns\n"
	md := adocToMarkdown(src)
	for _, want := range []string{
		"fmt.Println(\"hi\") // <1>", // marker kept verbatim in the code
		"<1> prints a greeting",      // si's own callout lines
		"<2> and returns",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in:\n%s", want, md)
		}
	}
}

func TestParseAdocDeck(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "talk.adoc")
	os.WriteFile(p, []byte("= T\n:theme: paper\n\n== One\n\n* a\n\n== Two\n\nbody\n"), 0o644)
	d, err := Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "talk" {
		t.Errorf("name=%q", d.Name)
	}
	if d.Meta.Theme != "paper" {
		t.Errorf("theme=%q (attrs not mapped to front matter)", d.Meta.Theme)
	}
	if len(d.Slides) != 3 { // title + One + Two
		t.Errorf("slides=%d, want 3", len(d.Slides))
	}
}

func TestListAcceptsAdoc(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.md", "b.adoc", "c.asciidoc", "_mod.adoc", "README.md"} {
		os.WriteFile(filepath.Join(dir, n), []byte("= x\n"), 0o644)
	}
	got, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 { // a.md, b.adoc, c.asciidoc; _mod and README excluded
		t.Errorf("List=%v, want 3 decks", got)
	}
}

// Each AsciiDoc form si reads, and the Markdown (or Asciidoctor-class HTML)
// it becomes.
func TestAdocForms(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		want     []string
	}{
		{"attributes", ":product: Harbor\n:v: 2\n\n{product} v{v} ships.", []string{"Harbor v2 ships."}},
		{"conditionals", ":beta:\n\nifdef::beta[]\nBeta on.\nendif::[]\nifndef::beta[]\nBeta off.\nendif::[]\nifeval::[{v} > 1]\nNew.\nendif::[]", []string{"Beta on."}},
		{"counters", "{counter:fig} then {counter:fig}.", []string{"1 then 2."}},
		{"xrefs", "[[top]]\n== Top\n\nSee <<top>> and <<top,the top>> and xref:other.adoc#x[there].", []string{"## Top {#top}", "[Top](#top)", "[the top](#top)", "[there](other.adoc#x)"}},
		{"section ids", "== Step 1: Reset", []string{"## Step 1: Reset {#_step_1_reset}"}},
		{"sectnums", ":sectnums:\n\n== One\n\n=== Sub\n\n== Two", []string{`## 1\. One`, "### 1.1. Sub", `## 2\. Two`}},
		{"toc after the header", ":toc:\n\n== A\n\n== B", []string{"<div id=\"toc\" class=\"toc\">\n<div id=\"toctitle\">Table of Contents</div>\n<ul class=\"sectlevel1\">\n<li><a href=\"#_a\">A</a></li>"}},
		{"example and sidebar", "====\nAn example.\n====\n\n.Side\n****\nA sidebar.\n****", []string{`<div class="exampleblock">`, `<div class="sidebarblock">`, `<div class="title">Side</div>`}},
		{"verse", "[verse, Ada, Notes]\n____\nLine one\nLine two\n____", []string{`<pre class="content">Line one`, "&#8212; Ada<br><cite>Notes</cite>"}},
		{"admonitions", "NOTE: Mind the gap.\n\n[WARNING]\n====\nTwo\n\nparas\n====", []string{"> [!NOTE]\n> Mind the gap.", "> [!WARNING]\n>\n> Two\n>\n> paras"}},
		{"nested lists", "* one\n** two\n* three", []string{"- one\n  - two\n- three"}},
		{"reversed list", "[%reversed]\n. x\n. y", []string{`<ol class="arabic" reversed>`}},
		{"checklist", "* [x] done\n* [ ] todo", []string{"- [x] done\n- [ ] todo"}},
		{"inline quotes", "*bold* _em_ `code` #mark# ^sup^ ~sub~ **un**bold \"`curly`\"", []string{"**bold** *em* `code` ==mark== <sup>sup</sup> <sub>sub</sub> **un**bold &#8220;curly&#8221;"}},
		{"replacements", "a -- b (C) ... -> it's", []string{"a&#8201;&#8212;&#8201;b © &#8230;&#8203; &#8594; it&#8217;s"}},
		{"links", "Visit https://a.b/c_d[site^] or mailto:x@y.z[mail] or <https://q.r> or link:t.html[Order, the talk] or a@b.co.", []string{"[a@b.co](mailto:a@b.co)", `<a href="https://a.b/c_d" target="_blank" rel="noopener">site</a>`, "[mail](mailto:x@y.z)", "[https://q.r](https://q.r)", "[Order, the talk](t.html)"}},
		{"keys need experimental", ":experimental:\n\nkbd:[Ctrl+C] btn:[OK] menu:File[Save]", []string{`<span class="keyseq"><kbd>Ctrl</kbd>+<kbd>C</kbd></span>`, `<b class="button">OK</b>`, `<b class="menu">File</b>`}},
		{"inline image", "image:a.png[An icon,20]", []string{`<img src="a.png" alt="An icon" width="20">`}},
		{"block image", ".Six aisles\nimage::floor.svg[Floor plan]", []string{`![Floor plan](floor.svg "Six aisles")`}},
		{"footnotes", "A.footnote:[The note.] B.footnote:n1[Named.] C.footnote:n1[]", []string{"A.[^adoc-1] B.[^n1] C.[^n1]", "[^adoc-1]: The note.", "[^n1]: Named."}},
		{"table with widths", "[cols=\"1,2\",options=header]\n|===\n|A |B\n|1 |2\n|===", []string{`<col style="width: 33.3333%;">`, `<th class="tableblock halign-left valign-top">A</th>`}},
		{"table spans", "[cols=\"2*\"]\n|===\n2+|span\n|a |b\n|===", []string{`colspan="2"`}},
		{"plain table", "|===\n|A |B\n\n|1 |2\n|===", []string{"| A | B |\n| --- | --- |\n| 1 | 2 |"}},
		{"source", "[source,go,linenums,highlight=2..3]\n----\na\nb\nc\n----", []string{"```go hl=\"2-3\" linenos\na\nb\nc\n```"}},
		{"math", "stem:[sqrt(4) = 2] latexmath:[\\frac{a}{b}]\n\n[latexmath]\n++++\nx^2\n++++", []string{`<msqrt>`, `<mfrac>`, "$$\nx^2\n$$"}},
		{"definition list", "Rate:: the day's price", []string{"Rate\n: the day&#8217;s price"}},
		{"hard break", "Hard +\nbreak.", []string{"Hard<br>\nbreak."}},
		{"role paragraph", "[.lead]\nA lead paragraph.", []string{`<div class="paragraph lead">`}},
		{"literal", "....\nliteral  spaced\n....", []string{"    literal  spaced"}},
		// #74, #78
		{"deep ordered list", ". a\n.. b\n... c\n.... d\n..... e", []string{`<ol class="loweralpha" type="a">`, `<ol class="lowerroman" type="i">`, `<ol class="upperalpha" type="A">`, `<ol class="upperroman" type="I">`, "e"}},
		{"nested toc", ":toc:\n\n== A\n\n=== A1\n\n== B", []string{"<li><a href=\"#_a\">A</a>\n<ul class=\"sectlevel2\">\n<li><a href=\"#_a1\">A1</a></li>\n</ul>\n</li>\n<li><a href=\"#_b\">B</a></li>\n</ul>"}},
		{"stem block wrapper", "[latexmath]\n++++\nx^2\n++++", []string{"<div class=\"stemblock\">\n\n$$\nx^2\n$$\n\n</div>"}},
		{"literal block", ".Label\n....\nDOCK 2\n....", []string{`<div class="literalblock"><div class="title">Label</div><div class="content"><pre>DOCK 2</pre></div></div>`}},
		{"author email", "= T\nAda Reyes <ada@example.com>\n\nx", []string{"author: Ada Reyes\nemail: ada@example.com"}},
		{"attributes before the title", ":type: article\n= T\n\nx", []string{"title: T", "type: article"}},
		{"passthroughs keep references", ":x: V\n\n+{x}+ pass:[{x}] ++{x}++ pass:a[{x}] {x}", []string{`\{x\} {x} \{x\} V V`}},
		{"index terms", "((shown)) indexterm:[hidden] indexterm2:[also]", []string{"((shown)) (((hidden))) ((also))"}},
		{"notes cues", "== N\n\nNotes: Say this. [CLICK] Then [BROWSER Shop: http://localhost:8080/a_b].", []string{"Notes: Say this. [CLICK] Then [BROWSER Shop: http://localhost:8080/a_b]."}},
	} {
		md := adocToMarkdown(tc.in)
		for _, w := range tc.want {
			if !strings.Contains(md, w) {
				t.Errorf("%s: missing %q in:\n%s", tc.name, w, md)
			}
		}
	}
}

// TestAdocWarnsOnWhatIsNotConverted: si check names, with its line, every
// construct si reads as plain text or drops (#65).
func TestAdocWarnsOnWhatIsNotConverted(t *testing.T) {
	src := "= T\n:leveloffset: +1\n\n[foo]\n====\nx\n====\n\n[bar]\n* item\n\nsee foo:bar[baz], kbd:[Ctrl], C:\\dir[x] and https://x.org[x]\n\ninclude::part.adoc[leveloffset=+1]\n\n[source,go]\n----\na := b\n----\n\n[loweralpha]\n. one\n"
	r := adocConvert(src, "", nil, false)
	got := map[string]int{}
	for _, w := range r.warns {
		got[w.Msg] = w.Line
	}
	want := map[string]int{
		"AsciiDoc: :leveloffset: is not applied (headings keep their level)":                                   2,
		"AsciiDoc: block style [foo] is not converted (written as a plain example block)":                      4,
		"AsciiDoc: list style [bar] is not converted (written as a plain list)":                                9,
		"AsciiDoc: inline macro foo:[] is not converted (shown as written)":                                    12,
		"AsciiDoc: include:: option leveloffset is not read (the part's headings and indents stay as written)": 14,
	}
	for msg, line := range want {
		if l, ok := got[msg]; !ok || l != line {
			t.Errorf("want %q at line %d, got line %d (all: %v)", msg, line, l, r.warns)
		}
	}
	for msg := range got {
		if strings.Contains(msg, "C:") || strings.Contains(msg, "https:") || strings.Contains(msg, "loweralpha") || strings.Contains(msg, "source") {
			t.Errorf("unexpected warning %q", msg)
		}
	}
}
