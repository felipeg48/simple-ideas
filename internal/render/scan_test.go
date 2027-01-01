package render

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// scanInputs are texts the hand-written scans are held to their patterns
// on: edge cases, and the rendered golden page cut at odd places.
func scanInputs(t *testing.T) []string {
	in := []string{
		"", "plain words", "<p>a *b* _c_ `d`</p>", "a <pre>x\n<b>y</b></pre> b <pre>z</pre>", "<pre>never closed <p>a</p>",
		"a <> b < c", "a <b\nclass=\"x\">c</b>", "<a title=\"<pre\">x</a></pre> y", "<pre</pre>tail", "x <pre>a</pre> <pre> b", "<<i>> a<",
		"</pre> <pre>a</pre></pre>", "é <em>ü</em> &amp; &nbsp;<pre>ß</pre>", " \t\n a \r\f b  ", "<", ">", "<>", "a<b", "<a>",
		`<a id="x" href="y">`, `<a  id="">`, `<p id="a"id="b" id="c>d" x>`, "<h2\nid=\"n l\" href=\"\">", `id="start"`, ` id="open`, ` id="" id="z"`,
		`<i data-id="no" xid="no"	id="tab">`, ` href="a" href="b"`, ` id="a" " id="b"`,
	}
	b, err := os.ReadFile("testdata/golden.html")
	if err != nil {
		t.Fatal(err)
	}
	h := string(b)
	for _, cut := range []int{0, 1, 997, 4099, 20011, len(h) / 2, len(h) - 5000} {
		in = append(in, h[cut:min(len(h), cut+200000)])
	}
	return in
}

func TestScansMatchPatterns(t *testing.T) {
	pre := regexp.MustCompile(`(?s)<pre.*?</pre>`)
	for _, in := range scanInputs(t) {
		name := in[:min(len(in), 40)]
		if got, want := readingText(in), tagRE.ReplaceAllString(pre.ReplaceAllString(in, " "), " "); got != want {
			t.Errorf("readingText(%q…) = %q, want %q", name, got, want)
		}
		if got, want := stripTags(in), stripRE.ReplaceAllString(in, " "); got != want {
			t.Errorf("stripTags(%q…) = %q, want %q", name, got, want)
		}
		if got, want := oneSpace(in), spaceRE.ReplaceAllString(in, " "); got != want {
			t.Errorf("oneSpace(%q…) = %q, want %q", name, got, want)
		}
		for attr, re := range map[string]*regexp.Regexp{"id": idAttrRE, "href": bookHrefRE} {
			var got, want []string
			attrValues(in, attr, func(v string) { got = append(got, v) })
			for _, m := range re.FindAllStringSubmatch(in, -1) {
				want = append(want, m[1])
			}
			if !slices.Equal(got, want) {
				t.Errorf("attrValues(%q…, %s) = %q, want %q", name, attr, got, want)
			}
		}
		var got []string
		htmlParts(in, func(s string) { got = append(got, s) }, func(s string) { got = append(got, s) })
		if want := htmlPartRE.FindAllString(in, -1); !slices.Equal(got, want) {
			t.Errorf("htmlParts(%q…): %d parts, want %d: %q", name, len(got), len(want), strings.Join(got, "|")[:min(200, len(strings.Join(got, "|")))])
		}
	}
}
