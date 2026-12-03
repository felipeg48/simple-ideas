package deck

import (
	"strings"
	"testing"
)

func TestParseCards(t *testing.T) {
	src := "Intro text.\n\n## What is `x`? · look=tile · tag=Command\nmore front\n?\nThe back\n```\n?\n```\n\n## Fill · tag=Rule\nSet {{a}} per {{b}}.\n\n## No answer\njust front\n\n## Bad · look=neon\n?\nb\n\n## Keeps · a=b c in text\n?\nx\n"
	intro, cards, probs := ParseCards(src)
	if intro != "Intro text." {
		t.Errorf("intro %q", intro)
	}
	if len(cards) != 5 {
		t.Fatalf("cards %d: %+v", len(cards), cards)
	}
	c := cards[0]
	if c.Look != "tile" || c.Tag != "Command" || c.Front != "### What is `x`?\nmore front" || !strings.Contains(c.Back, "```\n?\n```") || c.Line != 3 {
		t.Errorf("card 1 = %+v", c)
	}
	if !cards[1].Cloze || cards[1].Gaps() != 2 || cards[1].Tag != "Rule" {
		t.Errorf("card 2 = %+v", cards[1])
	}
	if cards[3].Look != "" {
		t.Errorf("a bad look was kept: %+v", cards[3])
	}
	if cards[4].Front != "### Keeps · a=b c in text" {
		t.Errorf("not an option, part of the text: %q", cards[4].Front)
	}
	var msgs []string
	for _, p := range probs {
		msgs = append(msgs, p.Msg)
	}
	all := strings.Join(msgs, "\n")
	if len(probs) != 2 || !strings.Contains(all, "no ? line") || !strings.Contains(all, "look=neon") {
		t.Errorf("problems: %s", all)
	}

	// a fence's body: one card, no heading
	_, one, p := ParseCards("Which timeout?\n?\n`idle_in_transaction_session_timeout`\n")
	if len(one) != 1 || one[0].Front != "Which timeout?" || len(p) != 0 {
		t.Errorf("fence card = %+v %v", one, p)
	}
	if c, err := CardAt(src, 2); err != nil || !c.Cloze {
		t.Errorf("CardAt 2 = %+v %v", c, err)
	}
	if _, err := CardAt(src, 9); err == nil {
		t.Error("CardAt 9 found a card")
	}
}

func TestFlashcardMeta(t *testing.T) {
	for _, c := range []struct{ key, val, want string }{
		{"look", "chalk", ""}, {"look", "neon", "look"}, {"shuffle", "on", ""}, {"shuffle", "yes", "shuffle"},
		{"pomodoro", "25/5", ""}, {"pomodoro", "off", ""}, {"pomodoro", "25", "pomodoro"},
	} {
		if got := validateMeta(c.key, c.val); (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %s = %q", c.key, c.val, got)
		}
	}
	d, err := ParseSource("cards.md", "---\ntype: flashcards\n---\n\n## Q\n?\nA\n", Meta{})
	if err != nil || d.Meta.Type != "flashcard" || !d.IsDoc() {
		t.Errorf("type: %v %q", err, d.Meta.Type)
	}
}
