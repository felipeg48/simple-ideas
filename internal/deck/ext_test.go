package deck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdocExtensions(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "macros"), 0o755)
	os.WriteFile(filepath.Join(dir, "macros", "card.md"), []byte("<div class=\"card\">\n\n**{target}**: {1}\n\n</div>\n"), 0o644)
	conf := "block-macro.card: @macros/card.md\n" +
		"inline-macro.issue: [#{target}](https://example.com/issues/{target})\n" +
		"block-style.shout: <p class=\"shout\">{body}</p>\n" +
		"block-macro.bad: @../outside.md\n" +
		"lint.banned: simply · error\n"
	os.WriteFile(filepath.Join(dir, "si.conf"), []byte(conf), 0o644)
	src := "= Ext\n:type: article\n\ncard::Ports[Two services]\n\nSee issue:42[] and term:API[Application Programming Interface].\n\n[shout]\n----\nhello\n----\n\n" +
		"[sequence,title=Pay]\n....\nShop -> Bank: charge\n....\n\n[tabs]\n====\nJava::\n+\n[source,java]\n----\nint x;\n----\nPython::\n+\n[source,python]\n----\nx = 1\n----\n====\n\nIt is simply done.\n"
	file := filepath.Join(dir, "x.adoc")
	os.WriteFile(file, []byte(src), 0o644)
	r := adocConvert(src, file, nil, false)
	for _, w := range []string{"**Ports**: Two services", "[#42](https://example.com/issues/42)", `<abbr title="Application Programming Interface">API</abbr>`,
		`<p class="shout">hello</p>`, "```sequence title=Pay\nShop -> Bank: charge\n```", "<!-- tabs -->", "```java title=\"Java\"", "```python title=\"Python\""} {
		if !strings.Contains(r.md, w) {
			t.Errorf("missing %q in\n%s", w, r.md)
		}
	}
	for _, w := range r.warns {
		t.Errorf("warning: %v", w)
	}
	d, err := ParseSource(file, src, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Problems) != 1 || d.Problems[0].Line != 34 || d.Problems[0].Col != 7 || d.Problems[0].EndCol != 13 {
		t.Errorf("lint: %+v", d.Problems)
	}
}

// Template values are escaped for the template's own syntax: a ) or ] in a
// value cannot end a Markdown link, a javascript: URL is refused, and an
// HTML line keeps its value as HTML (issue #73).
func TestTemplateEscaping(t *testing.T) {
	dir := t.TempDir()
	conf := "block-macro.yt: [{text}](https://youtu.be/{target})\n" +
		"inline-macro.go: [{1}]({target})\n" +
		"block-macro.box: <div class=\"box\">{target}</div>\n"
	os.WriteFile(filepath.Join(dir, "si.conf"), []byte(conf), 0o644)
	src := "= Ext\n:type: article\n\nyt::abc[hello,w=1) [click](javascript:alert(1)]\n\nSee go:javascript:alert(1)[x].\n\nbox::a_b[]\n"
	file := filepath.Join(dir, "x.adoc")
	os.WriteFile(file, []byte(src), 0o644)
	r := adocConvert(src, file, nil, false)
	for _, w := range []string{`[hello,w=1\) \[click\]\(javascript:alert\(1\)](https://youtu.be/abc)`, `[x]()`, `<div class="box">a_b</div>`} {
		if !strings.Contains(r.md, w) {
			t.Errorf("missing %q in\n%s", w, r.md)
		}
	}
	refused := false
	for _, w := range r.warns {
		refused = refused || strings.Contains(w.Msg, "javascript: URL is refused")
	}
	if !refused {
		t.Errorf("no warning for the javascript: URL: %+v", r.warns)
	}
}

// Issue #91.8: a value in URL position is percent-encoded, and a javascript:
// or data: URL is refused wherever it comes from: the template itself, a
// value, an entity or a line break hiding the scheme. A picture's data: URL
// and a block's own lines are left alone.
func TestTemplateURLs(t *testing.T) {
	dir := t.TempDir()
	conf := "block-macro.yt: [Watch {1}](https://youtu.be/{target}?w={w})\n" +
		"inline-macro.go: [go {1}](javascript:{target})\n" +
		"inline-macro.open: [open]({target})\n" +
		"inline-macro.a: <a href=\"{target}\" title=\"{1}\">{1}</a>\n" +
		"inline-macro.ent: <a href=\"&#106;avascript:{target}\">x</a>\n" +
		"block-style.keep: <pre>{body}</pre>\n"
	os.WriteFile(filepath.Join(dir, "si.conf"), []byte(conf), 0o644)
	src := "= Ext\n:type: article\n\nyt::abc[hello,w=a b]\n\nSee go:alert(1)[now], open:data:text/html,<script>alert(1)</script>[], " +
		"open:data:image/png;base64,AAAA[], a:my%20page.html?q=a&b=c[a title], ent:x[].\n\n[keep]\n----\n<a href=\"javascript:void(0)\">sample</a>\n----\n"
	file := filepath.Join(dir, "x.adoc")
	os.WriteFile(file, []byte(src), 0o644)
	r := adocConvert(src, file, nil, false)
	for _, w := range []string{`[Watch hello](https://youtu.be/abc?w=a%20b)`, `[go now]()`, `[open]()`, `[open](data:image/png;base64,AAAA)`,
		`<a href="my%20page.html?q=a&amp;b=c" title="a title">a title</a>`, `<a href="">x</a>`, `<pre><a href="javascript:void(0)">sample</a></pre>`} {
		if !strings.Contains(r.md, w) {
			t.Errorf("missing %q in\n%s", w, r.md)
		}
	}
	var got []string
	for _, w := range r.warns {
		got = append(got, w.Msg)
	}
	all := strings.Join(got, "\n")
	for _, w := range []string{"go: a javascript: URL is refused", "open: a data: URL is refused", "ent: a javascript: URL is refused"} {
		if !strings.Contains(all, w) {
			t.Errorf("no warning %q in\n%s", w, all)
		}
	}
	if len(got) != 3 {
		t.Errorf("warnings: %q", got)
	}
}
