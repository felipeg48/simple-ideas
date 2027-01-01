package srcindex

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func project(t *testing.T, files map[string]string) string {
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

func find(res Result, kind, name string) []string {
	var out []string
	for _, d := range res.Defs {
		if d.Kind == kind && d.Name == name {
			out = append(out, fmt.Sprintf("def %s:%d", d.File, d.Line))
		}
	}
	for _, r := range res.Refs {
		if r.Kind == kind && (r.Name == name || r.Target == name) {
			out = append(out, fmt.Sprintf("ref %s:%d", r.File, r.Line))
		}
	}
	return out
}

const book = `= The Book
:product: Harbor

include::chapters/one.adoc[]

[[setup]]
== Setting up

See <<_install_it>> and <<chapters/one.adoc#deep,the deep part>> for {product}.footnote:why[Because.]

Again.footnote:why[]

[source,sh]
----
include::scripts/run.sh[]
----

ifdef::product[]
image::img/a.png[]
endif::[]
`

const one = `== Install it

[#deep]
=== Deep

Use {product}, see xref:setup[].
`

const readme = `---
title: R
---

# Intro {#start}

See [start](#start), [install](guide.md#install-steps) and the note.[^n]

[^n]: A note.

![pic](img/b.png)

<!-- include: part.md -->

` + "```" + `
# not a heading [x](#start)
` + "```" + `

[docs][d] and [d]: https://example.com
[d]: https://example.com
`

const guide = `## Install steps

Back to [the top](readme.md#start).
`

func TestIndexDefsAndRefs(t *testing.T) {
	dir := project(t, map[string]string{"book.adoc": book, "chapters/one.adoc": one, "readme.md": readme, "guide.md": guide})
	res, err := New().Update(dir, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		kind, name string
		want       []string
	}{
		{KindAnchor, "setup", []string{"def book.adoc:6"}},
		{KindHeading, "setup", []string{"def book.adoc:7"}}, // the anchor above names it (issue #82)
		{KindXref, "setup", []string{"ref chapters/one.adoc:6"}},
		{KindHeading, "_install_it", []string{"def chapters/one.adoc:1"}},
		{KindXref, "_install_it", []string{"ref book.adoc:9"}},
		{KindXref, "deep", []string{"ref book.adoc:9"}},
		{KindAnchor, "deep", []string{"def chapters/one.adoc:3"}},
		{KindAttribute, "product", []string{"def book.adoc:2", "ref book.adoc:9", "ref book.adoc:18", "ref chapters/one.adoc:6"}},
		{KindFootnote, "why", []string{"def book.adoc:9", "ref book.adoc:11"}},
		{KindInclude, "scripts/run.sh", []string{"ref book.adoc:15"}},
		{KindInclude, "chapters/one.adoc", []string{"ref book.adoc:4"}},
		{KindImage, "img/a.png", []string{"ref book.adoc:19"}},
		{KindHeading, "start", []string{"def readme.md:5"}},
		{KindXref, "start", []string{"ref guide.md:3", "ref readme.md:7"}},
		{KindXref, "install-steps", []string{"ref readme.md:7"}},
		{KindHeading, "install-steps", []string{"def guide.md:1"}},
		{KindFootnote, "n", []string{"def readme.md:9", "ref readme.md:7"}},
		{KindLinkRef, "d", []string{"def readme.md:20", "ref readme.md:19"}},
		{KindImage, "img/b.png", []string{"ref readme.md:11"}},
		{KindInclude, "part.md", []string{"ref readme.md:13"}},
	}
	for _, c := range checks {
		got := find(res, c.kind, c.name)
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
			t.Errorf("%s %s:\n got %v\nwant %v", c.kind, c.name, got, c.want)
		}
	}
	texts := map[string][]string{}
	for _, f := range res.Files {
		b, _ := os.ReadFile(filepath.Join(dir, f))
		texts[f] = strings.Split(string(b), "\n")
	}
	span := func(file string, r Range) string {
		l := []rune(texts[file][r.Line-1])
		return string(l[r.Col-1 : r.EndCol-1])
	}
	for _, d := range res.Defs {
		if d.IDRange != nil { // a heading named by the anchor above it: the id is at IDRange
			if got := span(d.File, *d.IDRange); got != d.Name {
				t.Errorf("heading %s: its id at %+v spans %q", d.Name, d.IDRange, got)
			}
			continue
		}
		if got := span(d.File, d.Range); !d.Auto && got != d.Name {
			t.Errorf("def %s at %+v spans %q", d.Name, d.Range, got)
		}
	}
	for _, r := range res.Refs {
		want := r.Name
		if want == "" || r.Kind == KindInclude || r.Kind == KindImage {
			want = r.Target
		}
		if got := span(r.File, r.Range); !strings.HasSuffix(want, strings.TrimPrefix(got, "../")) || got == "" {
			t.Errorf("ref %s at %+v spans %q", want, r.Range, got)
		}
	}
	for _, r := range res.Refs {
		if r.Kind == KindXref && r.Name != "" && res.Resolve(r) == nil {
			t.Errorf("unresolved %+v", r)
		}
	}
}

func TestRename(t *testing.T) {
	dir := project(t, map[string]string{"book.adoc": book, "chapters/one.adoc": one, "readme.md": readme, "guide.md": guide})
	res, _ := New().Update(dir, nil, nil)
	apply := func(edits []Edit) map[string]string {
		out := map[string]string{}
		by := map[string][]Edit{}
		for _, e := range edits {
			by[e.File] = append(by[e.File], e)
		}
		for f, es := range by {
			b, _ := os.ReadFile(filepath.Join(dir, f))
			out[f] = Apply(string(b), es)
		}
		return out
	}
	d, _ := res.At("book.adoc", 6, 4)
	if d == nil || d.Name != "setup" {
		t.Fatalf("At: %+v", d)
	}
	edits, err := res.Rename(d, "getting-ready")
	if err != nil {
		t.Fatal(err)
	}
	got := apply(edits)
	if !strings.Contains(got["book.adoc"], "[[getting-ready]]") || !strings.Contains(got["chapters/one.adoc"], "xref:getting-ready[]") {
		t.Errorf("anchor rename: %v", got)
	}
	if strings.Replace(got["book.adoc"], "getting-ready", "setup", 1) != book {
		t.Error("rename touched other text")
	}

	_, r := res.At("chapters/one.adoc", 6, 8) // {product} use: renames the attribute everywhere
	if r == nil || r.Name != "product" {
		t.Fatalf("At ref: %+v", r)
	}
	edits, err = res.Rename(res.Resolve(*r), "brand")
	if err != nil || len(edits) != 4 {
		t.Fatalf("%v %v", err, edits)
	}
	got = apply(edits)
	if !strings.Contains(got["book.adoc"], ":brand: Harbor") || !strings.Contains(got["book.adoc"], "ifdef::brand[]") || !strings.Contains(got["chapters/one.adoc"], "Use {brand}") {
		t.Errorf("attribute rename: %v", got)
	}

	d, _ = res.At("readme.md", 5, 13)
	edits, _ = res.Rename(d, "top")
	got = apply(edits)
	if !strings.Contains(got["readme.md"], "{#top}") || !strings.Contains(got["readme.md"], "[start](#top)") || !strings.Contains(got["guide.md"], "readme.md#top") ||
		!strings.Contains(got["readme.md"], "[x](#start)") { // the fence is not text
		t.Errorf("markdown id rename: %v", got)
	}

	d, _ = res.At("guide.md", 1, 5)
	if _, err := res.Rename(d, "x"); err == nil || err.(*RenameError).Code != "not_renamable" {
		t.Errorf("auto id: %v", err)
	}
	d, _ = res.At("book.adoc", 6, 4)
	if _, err := res.Rename(d, "deep"); err == nil || err.(*RenameError).Code != "name_taken" {
		t.Errorf("taken: %v", err)
	}
	if _, err := res.Rename(d, "no spaces"); err == nil || err.(*RenameError).Code != "invalid_name" {
		t.Errorf("invalid: %v", err)
	}
}

// One changed buffer is read again alone; a 200-file book re-indexes in
// well under 50 ms (issue #66).
func TestIncremental(t *testing.T) {
	files := map[string]string{"book.adoc": book}
	for i := 0; i < 200; i++ {
		files[fmt.Sprintf("ch/%03d.adoc", i)] = strings.Repeat(one+"\nSome text with {product} and <<setup>>.\n\n", 20)
	}
	dir := project(t, files)
	ix := New()
	if res, _ := ix.Update(dir, nil, nil); res.Read != 201 {
		t.Fatalf("first read %d", res.Read)
	}
	buf := map[string]string{"ch/007.adoc": "[[fresh]]\n== Fresh\n"}
	start := time.Now()
	res, _ := ix.Update(dir, buf, []string{"ch/007.adoc"})
	took := time.Since(start)
	if res.Read != 1 || len(find(res, KindAnchor, "fresh")) != 1 {
		t.Fatalf("buffer read %d", res.Read)
	}
	if took > 50*time.Millisecond {
		t.Errorf("one buffer took %v", took)
	}
	start = time.Now()
	res, _ = ix.Update(dir, buf, nil) // a whole walk with nothing changed
	if res.Read != 0 {
		t.Errorf("walk read %d unchanged files", res.Read)
	}
	t.Logf("one buffer %v, unchanged walk of 201 files %v", took, time.Since(start))
	os.Remove(filepath.Join(dir, "ch/001.adoc"))
	if res, _ = ix.Update(dir, nil, nil); len(res.Files) != 200 {
		t.Errorf("deleted file kept: %d files", len(res.Files))
	}
}

// Issue #88: what an inline code span shows is not indexed (as a fenced
// block's lines are not), so a rename leaves it alone.
func TestMarkdownInlineCodeIsText(t *testing.T) {
	text := "# Intro {#intro}\n\nSee [here](#intro), `[code](#intro)`, ``a ` [^n] <a id=\"x\">``, [^n] and \\`[there](#intro).\n\n[^n]: Note.\n"
	f := Scan("a.md", text)
	var xrefs, notes int
	for _, r := range f.Refs {
		switch r.Kind {
		case KindXref:
			xrefs++
		case KindFootnote:
			notes++
		}
	}
	if xrefs != 2 || notes != 1 {
		t.Errorf("xrefs %d (want 2), footnote uses %d (want 1): %+v", xrefs, notes, f.Refs)
	}
	for _, d := range f.Defs {
		if d.Kind == KindAnchor {
			t.Errorf("an id inside a code span is a definition: %+v", d)
		}
	}
	res := Result{Defs: f.Defs, Refs: f.Refs}
	edits, err := res.Rename(&res.Defs[0], "start")
	if err != nil {
		t.Fatal(err)
	}
	if got := Apply(text, edits); !strings.Contains(got, "`[code](#intro)`") || strings.Count(got, "#start") != 3 {
		t.Errorf("renamed text: %s", got)
	}
}

// Issue #88: an attribute set in several documents resolves to the one that
// includes the file using it, or to a file that document includes, before
// an unrelated document of the workspace.
func TestAttributePrefersIncluder(t *testing.T) {
	var res Result
	for rel, text := range map[string]string{
		"book/three.adoc":  "= Three\n:prod: Book\n",
		"guide/attrs.adoc": ":ver: 2\n",
		"aaa/ver.adoc":     ":ver: 1\n",
		"guide/main.adoc":  "= Guide\n:prod: Guide\ninclude::attrs.adoc[]\n\ninclude::part.adoc[]\n",
		"guide/part.adoc":  "== Part\n\n{prod} {ver}\n",
	} {
		f := Scan(rel, text)
		res.Defs, res.Refs = append(res.Defs, f.Defs...), append(res.Refs, f.Refs...)
	}
	sort.Slice(res.Defs, func(i, j int) bool { return res.Defs[i].File < res.Defs[j].File }) // file order, as Update gives
	want := map[string]string{"prod": "guide/main.adoc", "ver": "guide/attrs.adoc"}
	for _, r := range res.Refs {
		if r.Kind != KindAttribute || r.File != "guide/part.adoc" {
			continue
		}
		if d := res.Resolve(r); d == nil || d.File != want[r.Name] {
			t.Errorf("{%s} resolves to %+v, want %s", r.Name, d, want[r.Name])
		}
		delete(want, r.Name)
	}
	if len(want) != 0 {
		t.Errorf("not referenced: %v", want)
	}
}
