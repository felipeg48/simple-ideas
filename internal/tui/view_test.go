package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestIsSIFile(t *testing.T) {
	for _, c := range []struct {
		name, src  string
		adoc, want bool
	}{
		{"plain", "# Hello\n\ntext\n", false, false},
		{"front matter without si keys", "---\ntitle: Post\n---\n# Hi\n", false, false},
		{"theme", "---\ntheme: harbor\n---\n# Hi\n", false, true},
		{"type", "---\ntype: article\n---\n# Hi\n", false, true},
		{"notes", "# Hi\n\nNotes:\nHello all.\n", false, true},
		{"speaker notes", "# Hi\n\nNotes[Ana]:\nHello.\n", false, true},
		{"notes in a fence", "# Rules\n\n````markdown\n```\nx\n```\nNotes: (1 min)\n````\n", false, false},
		{"adoc attribute", "= Talk\n:theme: harbor\n\n== One\n", true, true},
		{"adoc notes in a listing", "= Doc\n\n----\nNotes:\n----\n", true, false},
		{"markdown rule is not a block", "# Hi\n\n----\n\nNotes:\nHello.\n", false, true},
	} {
		if got := isSIFile(c.src, c.adoc); got != c.want {
			t.Errorf("%s: isSIFile = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestStripFrontMatter(t *testing.T) {
	if got := stripFrontMatter("---\ntheme: x\n---\n# Hi\n"); got != "# Hi\n" {
		t.Errorf("got %q", got)
	}
	if got := stripFrontMatter("# Hi\n---\n"); got != "# Hi\n---\n" {
		t.Errorf("no front matter changed: %q", got)
	}
}

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestViewLinksAndAnchors(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a.md": "# Start\n\nSee [the other page](sub/b.md#deep), the [site](https://example.org) and [below](#far-away).\n\n" +
			strings.Repeat("filler\n\n", 40) + "## Far away\n\nend\n",
		"sub/b.md": "# B\n\n" + strings.Repeat("x\n\n", 30) + "## Deep\n\nhere\n",
	})
	m := &viewer{w: 80, h: 20}
	var opened string
	m.opt.Open = func(u string) { opened = u }
	if err := m.open(filepath.Join(dir, "a.md"), ""); err != nil {
		t.Fatal(err)
	}
	var urls []string
	for _, l := range m.pg.links {
		urls = append(urls, l.url)
	}
	if got := strings.Join(urls, " "); got != "sub/b.md#deep https://example.org #far-away" {
		t.Fatalf("links = %q", got)
	}

	// a heading on this page, and back
	m.follow("#far-away")
	if l, ok := m.pg.heads["far-away"]; !ok || !m.onScreen(l) || !strings.Contains(ansi.Strip(m.pg.lines[l]), "Far away") {
		t.Errorf("#far-away: heads %v, top %d", m.pg.heads, m.pg.top)
	}
	m.key("backspace")
	if m.pg.top != 0 {
		t.Errorf("back: top = %d", m.pg.top)
	}

	// another file at a heading, and back
	m.follow("sub/b.md#deep")
	if l, ok := m.pg.heads["deep"]; filepath.Base(m.pg.path) != "b.md" || !ok || !m.onScreen(l) {
		t.Errorf("b.md#deep: %s, heads %v, top %d", m.pg.path, m.pg.heads, m.pg.top)
	}
	m.key("backspace")
	if filepath.Base(m.pg.path) != "a.md" || len(m.back) != 0 {
		t.Errorf("back: %s, %d left", m.pg.path, len(m.back))
	}

	// a web address asks first
	m.follow("https://example.org")
	if opened != "" || m.ask == "" {
		t.Fatalf("opened before asking: %q", opened)
	}
	m.key("y")
	if opened != "https://example.org" {
		t.Errorf("opened %q", opened)
	}

	// a missing file says so and stays
	m.follow("nope.md")
	if filepath.Base(m.pg.path) != "a.md" || !strings.Contains(m.status, "cannot open") {
		t.Errorf("missing: %s, %q", m.pg.path, m.status)
	}
}

func TestViewWrappedLinkCountsOnce(t *testing.T) {
	dir := writeFiles(t, map[string]string{"a.md": "word word [a link whose text is long enough to wrap onto two lines](x.md) end\n"})
	pg := &viewPage{path: filepath.Join(dir, "a.md"), sel: -1}
	if err := pg.render(24, ""); err != nil {
		t.Fatal(err)
	}
	if len(pg.links) != 1 {
		t.Errorf("links = %v", pg.links)
	}
}

func TestViewTextSIFile(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"talk.md":  "---\ntheme: harbor\nspeakers: Ana, Ben\n---\n# The talk\n\nNotes[Ana]:\nWelcome, everyone.\n\n---\n\n## Second\n\n- a point\n",
		"plain.md": "# Plain\n\n![logo](missing.png)\n",
	})
	out, err := ViewText(filepath.Join(dir, "talk.md"), 80, ViewOptions{})
	if err != nil {
		t.Fatal(err)
	}
	out = ansi.Strip(out)
	for _, want := range []string{"si deck", "harbor", "2 · ", "Ana, Ben", "── 2 · Second", "│ Notes", "Welcome, everyone."} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	out, _ = ViewText(filepath.Join(dir, "plain.md"), 80, ViewOptions{})
	if strings.Contains(out, "si deck") || strings.Contains(out, "▀") {
		t.Errorf("plain page:\n%s", out)
	}
}
