package render

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

func parse91(t *testing.T, files map[string]string, name string) *deck.Deck {
	t.Helper()
	d, err := deck.Parse(filepath.Join(writeFiles(t, files), name))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Issue #91.6: a $$ with no closing $$ is a warning at the $$ itself, in a
// document and on a slide; a closed one is not.
func TestUnclosedMathWarning(t *testing.T) {
	for _, c := range []struct {
		name, src string
		line      int
	}{
		{"article", "---\ntype: article\ntitle: T\n---\n\n# T\n\n$$\na\n$$\n\ntext\n\n$$\nx + y\n\nswallowed\n", 14},
		{"slide", "# T\n\n---\n\n## One\n\n- a\n\n$$\n", 9},
	} {
		res := Deck(parse91(t, map[string]string{"a.md": c.src}, "a.md"), Options{})
		var got []deck.Problem
		for _, w := range res.Warnings {
			if strings.Contains(w.Msg, "no closing $$") {
				got = append(got, w)
			}
		}
		if len(got) != 1 || got[0].Line != c.line || got[0].Col != 1 || got[0].EndCol != 3 {
			t.Errorf("%s: warnings %+v (all: %+v)", c.name, got, res.Warnings)
		}
	}
}

// Issue #91.9: a slide's data-title is the heading's text, a formula as its
// LaTeX without the dollars or the MathML.
func TestSlideDataTitleMath(t *testing.T) {
	res := Deck(parse91(t, map[string]string{"a.md": "# T\n\n---\n\n## Cols $x^2$ & *more*\n\n- a\n"}, "a.md"), Options{})
	if h := string(res.HTML); !strings.Contains(h, `data-title="Cols x^2 &amp; more"`) {
		t.Errorf("data-title: %s", h[strings.Index(h, `id="s2"`):][:120])
	}
}

// Issue #91.9: a book with no index terms has no Index page and no link to
// one; a book with terms keeps both.
func TestBookWithoutIndex(t *testing.T) {
	for _, terms := range []bool{false, true} {
		text := "# One\n\nPlain words.\n"
		if terms {
			text = "# One\n\nThe ((warehouse)) packs.\n"
		}
		dir := writeFiles(t, map[string]string{"_nav.md": "---\ntitle: B\ntype: book\n---\n\n- [One](one.md)\n", "one.md": text})
		g, err := deck.LoadGuide(dir)
		if err != nil {
			t.Fatal(err)
		}
		pages, probs, _ := RenderGuide(g, Options{})
		if len(probs) > 0 {
			t.Fatalf("problems: %v", probs)
		}
		page, link := false, false
		for _, p := range pages {
			page = page || p.Rel == "book-index.html"
			h := string(p.Result.HTML)
			link = link || strings.Contains(h, `book-index.html`) || strings.Contains(h, `id="si-book-index"`) || strings.Contains(h, `href="#si-book-index"`)
		}
		if page != terms || link != terms {
			t.Errorf("terms %v: index page %v, link or section %v", terms, page, link)
		}
	}
}

// Issue #91.8: a postprocess rule is text; a javascript: URL it writes is
// taken out, with a warning.
func TestPostprocessScriptURL(t *testing.T) {
	d := parse91(t, map[string]string{
		"si.conf": "postprocess.bad: <a href=\"https://example.com\" => <a href=\"java&#115;cript:alert(1)\"\n",
		"a.md":    "---\ntype: article\ntitle: T\n---\n\n# T\n\n[x](https://example.com)\n",
	}, "a.md")
	res := Document(d, Options{})
	if h := string(res.HTML); strings.Contains(h, "cript:alert") || !strings.Contains(h, `<a href="">x</a>`) {
		t.Error("the script URL reached the page")
	}
	found := false
	for _, w := range res.Warnings {
		found = found || strings.Contains(w.Msg, "postprocess.bad: a javascript: URL is refused")
	}
	if !found {
		t.Errorf("no warning: %+v", res.Warnings)
	}
}
