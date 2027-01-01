package render

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestShareMedia(t *testing.T) {
	big := "data:image/png;base64," + strings.Repeat("A", 2000)
	small := "data:image/png;base64,AAAA"
	in := `<img src="` + big + `"><video src="v.mp4" poster="` + big + `"></video><img src="` + small + `"><img src="` + small + `">`
	out, script := shareMedia(in)
	if strings.Count(out+script, big) != 1 {
		t.Fatalf("big URI should appear once, got %d", strings.Count(out+script, big))
	}
	sum := sha256.Sum256([]byte(big))
	id := hex.EncodeToString(sum[:8])
	for _, want := range []string{`<img data-si-m-src="` + id + `">`, `poster`, `data-si-m-poster="` + id + `"`, `<img src="` + small + `">`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if out, script := shareMedia(`<img src="` + big + `">`); script != "" || !strings.Contains(out, big) {
		t.Error("a URI used once must stay in place")
	}
}

// A shared picture's id is of its content (issue #88): changing which
// picture one slide shows leaves the other slides' markup and the script as
// they were.
func TestShareMediaStableIDs(t *testing.T) {
	uri := func(c string) string { return "data:image/png;base64," + strings.Repeat(c, 2000) }
	a, b, c := uri("A"), uri("B"), uri("C")
	slides := func(first string) []string {
		return []string{`<section><img src="` + c + `"></section>`, `<section><img src="` + first + `"></section>`, `<section><img src="` + c + `"></section>`,
			`<section><img src="` + a + `"></section>`, `<section><img src="` + a + `"></section>`, `<section><img src="` + b + `"></section>`, `<section><img src="` + b + `"></section>`}
	}
	cut := func(first string) ([]string, string) {
		out, script := shareMedia(strings.Join(slides(first), "\n"))
		return strings.Split(out, "\n"), script
	}
	was, script1 := cut(a)
	now, script2 := cut(b)
	if script1 != script2 || script1 == "" {
		t.Error("the script changed though the same pictures repeat")
	}
	for i := range was {
		if (was[i] != now[i]) != (i == 1) {
			t.Errorf("slide %d: changed %v\n%s\n%s", i+1, was[i] != now[i], was[i], now[i])
		}
	}
}
