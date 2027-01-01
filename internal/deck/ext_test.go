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
