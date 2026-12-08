package deck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseGreeting(t *testing.T) {
	g := ParseGreeting("## Front\n\n# Happy Holidays\n\n## Inside\n\nThank you.\n\n```\n## Back\n```\n\n## left\n\n# 00:00\n\n## Back\n\nPrinted in December\n")
	if g.Front != "# Happy Holidays" || !strings.HasPrefix(g.Inside, "Thank you.") || !strings.Contains(g.Inside, "## Back") || g.Left != "# 00:00" || g.Back != "Printed in December" {
		t.Fatalf("parts: %+v", g)
	}
	if g := ParseGreeting("# Title\n\nWords"); g.Front != "# Title\n\nWords" {
		t.Errorf("no parts: the body is the front, got %q", g.Front)
	}
	// an AsciiDoc card: the header's = Title lands before == Front
	if g := ParseGreeting("# Happy Halloween\n\n## Front\n\n# Happy Halloween\n"); g.Front != "# Happy Halloween" {
		t.Errorf("the title twice: %q", g.Front)
	}
	if g := ParseGreeting("# Happy Halloween\n\n## Front\n\nTo all of you\n"); g.Front != "# Happy Halloween\n\n\nTo all of you" {
		t.Errorf("a front without a heading keeps the title: %q", g.Front)
	}
}

func TestGreetingMeta(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) *Deck {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte(src), 0o644)
		d, err := Parse(p)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	d := write("card.md", "---\ntype: greeting\noccasion: new-year\nto: Ada\nfrom: The team\nprint: fold\n---\n\n## Front\n\n# Hi\n")
	if !d.IsGreeting() || !d.IsDoc() || d.Meta.Occasion != "new-year" || d.Meta.To != "Ada" || d.Meta.From != "The team" || d.Meta.Print != "fold" || len(d.Problems) != 0 {
		t.Fatalf("meta: %+v problems %v", d.Meta, d.Problems)
	}
	d = write("bad.md", "---\ntype: greeting-card\noccasion: easter\nprint: tent\n---\n\n# Hi\n")
	if !d.IsGreeting() || len(d.Problems) != 2 {
		t.Errorf("alias and two problems, got %q %v", d.Meta.Type, d.Problems)
	}
	d = write("commented.md", "---\ntitle: Order #4711\ntype: greeting\noccasion: thanks      # the look\nto: Lin\t# the night shift\n---\n\n# Hi\n")
	if d.Meta.Title != "Order #4711" || d.Meta.Occasion != "thanks" || d.Meta.To != "Lin" || len(d.Problems) != 0 {
		t.Errorf("comments after values: %q %q %q %v", d.Meta.Title, d.Meta.Occasion, d.Meta.To, d.Problems)
	}
	d = write("card.adoc", "= Boo\n:type: greeting\n:occasion: halloween\n:to: Ada\n:from: Lin\n\n== Inside\n\nCostumes at four.\n")
	if !d.IsGreeting() || d.Meta.Occasion != "halloween" || d.Meta.To != "Ada" || d.Meta.From != "Lin" {
		t.Errorf("asciidoc: %+v", d.Meta)
	}
}
