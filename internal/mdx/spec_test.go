package mdx

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	ghtml "github.com/yuin/goldmark/renderer/html"
)

var update = flag.Bool("update", false, "rewrite testdata/spec-known.txt")

type specExample struct {
	Markdown  string `json:"markdown"`
	HTML      string `json:"html"`
	Example   int    `json:"example"`
	Section   string `json:"section"`
	Extension string `json:"extension"`
}

// TestSpec runs the CommonMark 0.31.2 and GFM 0.29 spec examples through
// si's Markdown (the dialect every page uses) and prints the pass rate. An
// example listed in testdata/spec-known.txt may fail (each line says why);
// any other failure fails the test, so the rate never drops.
func TestSpec(t *testing.T) {
	known := map[string]string{}
	raw, _ := os.ReadFile("testdata/spec-known.txt")
	for _, l := range strings.Split(string(raw), "\n") {
		if f := strings.Fields(l); len(f) >= 2 && !strings.HasPrefix(l, "#") {
			known[f[0]+" "+f[1]] = l
		}
	}
	si := New(Options{})
	plain := goldmark.New(goldmark.WithRendererOptions(ghtml.WithUnsafe()))
	gfm := goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(ghtml.WithUnsafe()))
	var lines []string
	for _, suite := range []struct{ name, file string }{{"commonmark", "commonmark-0.31.2.json"}, {"gfm", "gfm-0.29.json"}} {
		b, err := os.ReadFile("testdata/" + suite.file)
		if err != nil {
			t.Fatal(err)
		}
		var exs []specExample
		if err := json.Unmarshal(b, &exs); err != nil {
			t.Fatal(err)
		}
		pass := 0
		for _, ex := range exs {
			key := fmt.Sprintf("%s %d", suite.name, ex.Example)
			if specRender(si, ex.Markdown) == normHTML(ex.HTML) {
				pass++
				if _, ok := known[key]; ok {
					t.Logf("%s passes now: remove it from testdata/spec-known.txt (-update)", key)
				}
				continue
			}
			// why: one of si's own extensions reads it, or goldmark itself differs
			why := "goldmark: differs from the spec"
			ref := plain
			if suite.name == "gfm" {
				ref = gfm
			}
			got := specRender(si, ex.Markdown)
			switch {
			case suite.name == "commonmark" && specRender(gfm, ex.Markdown) == got:
				why = "gfm: GFM's own rule (autolinks: a bare URL or email is a link; spaces before a hard break kept, drawn the same)"
			case specRender(ref, ex.Markdown) == normHTML(ex.HTML):
				why = "si: " + siReason(ex.Markdown)
			case suite.name == "gfm" && strings.HasPrefix(ex.Section, "Emphasis"):
				why = "spec: GFM 0.29 predates CommonMark 0.30's emphasis rules, which goldmark follows"
			}
			lines = append(lines, fmt.Sprintf("%s  %s · %s", key, why, ex.Section))
			if _, ok := known[key]; !ok && !*update {
				t.Errorf("%s (%s) no longer renders as the spec says:\n%s\n--- want ---\n%s--- got ---\n%s", key, ex.Section, ex.Markdown, ex.HTML, specRender(si, ex.Markdown))
			}
		}
		t.Logf("%s: %d of %d examples pass (%.1f%%)", suite.name, pass, len(exs), 100*float64(pass)/float64(len(exs)))
		fmt.Printf("spec %s: %d/%d pass (%.1f%%)\n", suite.name, pass, len(exs), 100*float64(pass)/float64(len(exs)))
	}
	if *update {
		head := "# Spec examples si's Markdown renders differently (go test ./internal/mdx -run TestSpec -update).\n" +
			"# si: an si extension reads the text on purpose; gfm: a GFM extension does; spec: the specs disagree;\n" +
			"# goldmark: the parser itself differs.\n"
		os.WriteFile("testdata/spec-known.txt", []byte(head+strings.Join(lines, "\n")+"\n"), 0o644)
	}
}

func specRender(md goldmark.Markdown, src string) string {
	var b bytes.Buffer
	if err := md.Convert([]byte(src), &b); err != nil {
		return "error: " + err.Error()
	}
	return normHTML(b.String())
}

var (
	normBetweenRE = regexp.MustCompile(`>\s+<`)
	normSelfRE    = regexp.MustCompile(`\s*/>`)
)

// normHTML is the spec's own normalisation, roughly: no whitespace between
// tags or at the ends, <br /> as <br>.
func normHTML(s string) string {
	s = normSelfRE.ReplaceAllString(s, ">")
	s = normBetweenRE.ReplaceAllString(s, "><")
	return strings.TrimSpace(s)
}

// siReason names the si extension that most likely read the example.
func siReason(src string) string {
	switch {
	case strings.Contains(src, "$"):
		return "math ($…$)"
	case strings.Contains(src, "=="):
		return "highlight (==…==)"
	case strings.Contains(src, "[^"):
		return "footnotes"
	case strings.Contains(src, "{"):
		return "heading attributes ({#id})"
	case strings.Contains(src, "\n:") || strings.HasPrefix(src, ":"):
		return "definition lists"
	}
	return "an si extension"
}
