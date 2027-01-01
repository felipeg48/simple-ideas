package lint

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func rules(t *testing.T, kv ...string) []Rule {
	var out []Rule
	for i := 0; i < len(kv); i += 2 {
		r, ok, err := ParseRule(kv[i], kv[i+1])
		if err != nil || !ok {
			t.Fatalf("%s: %v %v", kv[i], ok, err)
		}
		out = append(out, r)
	}
	return out
}

func TestCheckMarkdown(t *testing.T) {
	src := "---\ntitle: Utilize\n---\n\n# Title\n\n#### Too deep\n\nWe utilize the `utilize` call and leverage https://example.com today.\n\n" +
		"```\nutilize\n```\n\n<!-- utilize -->\n\nSee [docs][d] and [site](https://example.com).\n\n" +
		"One two three four five six seven. Short one.\n"
	rs := rules(t, "heading-depth", "3 · error", "banned", "leverage", "prefer", "utilize => use", "require", "title, author",
		"link-style", "labelled", "sentence-length", "5")
	got := Check(src, false, []string{"title"}, rs)
	var b strings.Builder
	for _, f := range got {
		b.WriteString(f.Severity + " " + itoa(f.Line) + ":" + itoa(f.Col) + "-" + itoa(f.EndCol) + " " + f.Msg + "\n")
	}
	want := []string{
		"warn 1:0-0 front matter has no author: (lint.require)",
		"error 7:1-14 heading level 4 is deeper than 3 (lint.heading-depth)",
		`warn 9:4-11 use "use", not "utilize" (lint.prefer)`,
		`warn 9:35-43 "leverage" is a banned word (lint.banned)`,
		"warn 9:44-63 a bare URL: give the link a label (lint.link-style)",
		"warn 9:1-70 a sentence of 7 words (the most is 5) (lint.sentence-length)",
		"warn 19:1-35 a sentence of 7 words (the most is 5) (lint.sentence-length)",
	}
	for _, w := range want {
		if !strings.Contains(b.String(), w) {
			t.Errorf("missing %q in\n%s", w, b.String())
		}
	}
	if n := strings.Count(b.String(), "\n"); n != len(want) {
		t.Errorf("want %d findings, got %d:\n%s", len(want), n, b.String())
	}
}

func TestCheckAdoc(t *testing.T) {
	src := "= Title\n:description: x\n\n== Part\n\n==== Deep\n\nSee https://example.com[the site] and {url-docs}[docs].\n\n----\nhttps://example.com[x]\n----\n"
	got := Check(src, true, []string{"title", "description"}, rules(t, "heading-depth", "3", "link-style", "reference", "require", "description"))
	if len(got) != 2 || got[0].Line != 6 || got[1].Line != 8 || got[1].Col != 5 {
		t.Fatalf("%+v", got)
	}
}

func TestParseRuleErrors(t *testing.T) {
	for _, kv := range [][2]string{{"heading-depth", "x"}, {"prefer", "a b"}, {"link-style", "fancy"}, {"banned", "x · loud"}, {"nope", "1"}} {
		if _, _, err := ParseRule(kv[0], kv[1]); err == nil {
			t.Errorf("%v: want an error", kv)
		}
	}
	if _, ok, err := ParseRule("banned", "x · off"); ok || err != nil {
		t.Error("off should turn the rule off")
	}
}

func TestVale(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "styles", "Acme"), 0o755)
	os.WriteFile(filepath.Join(dir, ".vale.ini"), []byte("StylesPath = styles\n[*.md]\nBasedOnStyles = Vale, Acme\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "styles", "Acme", "Words.yml"), []byte("extends: substitution\nmessage: \"Use '%s' instead of '%s'.\"\nlevel: error\nignorecase: true\nswap:\n  utilize: use\n  'e-mail': email\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "styles", "Acme", "Weasel.yml"), []byte("extends: existence\nmessage: \"Avoid '%s'.\"\ntokens:\n  - very\n  - quite\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "styles", "Acme", "Rep.yml"), []byte("extends: repetition\ntokens:\n  - x\n"), 0o644)
	rs, notes := Vale(dir)
	if len(rs) != 2 || len(notes) != 1 {
		t.Fatalf("%d rules, notes %v", len(rs), notes)
	}
	got := Check("Send an E-mail, it is very quick.\n", false, nil, rs)
	if len(got) != 2 || got[0].Msg != "Use 'email' instead of 'E-mail'. (Vale Acme.Words)" || got[0].Severity != "error" || got[1].Msg != "Avoid 'very'. (Vale Acme.Weasel)" {
		t.Fatalf("%+v", got)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// Table cells and footnote definitions are text; math and passthroughs
// are not (issue #73).
func TestCheckCellsNotesMath(t *testing.T) {
	rs := rules(t, "banned", "obviously")
	md := "# T\n\n| a | b |\n|---|---|\n| x | obviously |\n\nText.[^1]\n\n[^1]: It is obviously so.\n\nMath $\\text{obviously}$ and\n\n$$\n\\text{obviously}\n$$\n"
	got := Check(md, false, nil, rs)
	if len(got) != 2 || got[0].Line != 5 || got[0].Col != 7 || got[1].Line != 9 {
		t.Errorf("markdown: %+v", got)
	}
	adoc := "= T\n\n|===\n|a |b\n\n|x a|obviously\n|===\n\nText.footnote:[It is obviously so.]\n\nKeep pass:[obviously] and +++obviously+++ and stem:[obviously] and +obviously+.\n"
	got = Check(adoc, true, nil, rs)
	if len(got) != 2 || got[0].Line != 6 || got[0].Col != 6 || got[1].Line != 9 {
		t.Errorf("asciidoc: %+v", got)
	}
}

func TestParseRuleEmptyAndNegative(t *testing.T) {
	for _, kv := range [][2]string{{"banned", ""}, {"banned", " · error"}, {"sentence-length", "-5"}, {"heading-depth", "0"}} {
		if _, _, err := ParseRule(kv[0], kv[1]); err == nil {
			t.Errorf("%v: want an error", kv)
		}
	}
}

func TestValeSkippedNoteLine(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "styles", "Acme"), 0o755)
	os.WriteFile(filepath.Join(dir, ".vale.ini"), []byte("StylesPath = styles\nBasedOnStyles = Acme\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "styles", "Acme", "Cap.yml"), []byte("# headings\nmessage: x\nextends: capitalization\n"), 0o644)
	_, notes := Vale(dir)
	if len(notes) != 1 || notes[0].File != filepath.Join(dir, "styles", "Acme", "Cap.yml") || notes[0].Line != 3 || !strings.Contains(notes[0].Msg, "capitalization is skipped") {
		t.Errorf("%+v", notes)
	}
}

// An image's (and a link's) title is text the reader sees: lint reads it,
// and still not the target (issue #91.9).
func TestCheckImageTitle(t *testing.T) {
	rs := rules(t, "banned", "obviously")
	md := "# T\n\n![The map](obviously.png \"It is obviously a map\")\n\nSee [the site](obviously.html).\n"
	got := Check(md, false, nil, rs)
	if len(got) != 1 || got[0].Line != 3 || got[0].Col != 33 || got[0].EndCol != 42 {
		t.Errorf("image title: %+v", got)
	}
}
