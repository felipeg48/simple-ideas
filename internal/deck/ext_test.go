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
