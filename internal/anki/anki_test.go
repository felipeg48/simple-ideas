package anki

import (
	"bytes"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/mdx"
)

func TestRoundTrip(t *testing.T) {
	src := "## What does `statement_timeout` cancel? · tag=Postgres basics\n?\nAny **single** statement, ==cancelled==.\n\n## Code\n?\n```sql\nSET a = 1;\nSET b = 2;\n```\n\n## Fill\nSet {{timeouts}} per {{role}}.\n"
	_, cards, _ := deck.ParseCards(src)
	var b bytes.Buffer
	if err := Export(&b, cards, mdx.Options{}); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, w := range []string{"#separator:tab\n", "#notetype column:4\n", "What does <code>statement_timeout</code> cancel?</p>\t", "<mark>cancelled</mark>", "\tPostgres_basics\tBasic\n", "SET a = 1;<br>SET b = 2;", "{{c1::timeouts}} per {{c2::role}}", "\tCloze\n"} {
		if !strings.Contains(out, w) {
			t.Errorf("missing %q in\n%s", w, out)
		}
	}
	back, err := Import(&b)
	if err != nil {
		t.Fatal(err)
	}
	if len(back) != 3 {
		t.Fatalf("%d cards: %+v", len(back), back)
	}
	if back[0].Front != "What does `statement_timeout` cancel?" || back[0].Back != "Any **single** statement, ==cancelled==." || back[0].Tag != "Postgres basics" {
		t.Errorf("card 1 = %+v", back[0])
	}
	if !strings.Contains(back[1].Back, "```\nSET a = 1;\nSET b = 2;\n```") {
		t.Errorf("card 2 back = %q", back[1].Back)
	}
	if !back[2].Cloze || back[2].Front != "Fill\nSet {{timeouts}} per {{role}}." {
		t.Errorf("card 3 = %+v", back[2])
	}
	page := Markdown("Postgres", back)
	_, again, probs := deck.ParseCards(page)
	if len(again) != 3 || len(probs) != 0 || again[0].Tag != "Postgres basics" {
		t.Errorf("the page reads back as %d cards, %v:\n%s", len(again), probs, page)
	}
}

func TestImportPlain(t *testing.T) {
	cards, err := Import(strings.NewReader("hola\thello\n\"two\nlines\"\tyes &amp; no<br>maybe\n"))
	if err != nil || len(cards) != 2 || cards[1].Front != "two\nlines" || cards[1].Back != "yes & no\nmaybe" {
		t.Errorf("%+v %v", cards, err)
	}
}
