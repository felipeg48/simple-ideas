package render

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const testCards = "---\ntype: flashcard\ntitle: Timeouts\nlook: grid\nshuffle: on\npomodoro: 50/10\n---\n\n# Timeouts\n\nIntro.\n\n## What does `statement_timeout` cancel?\n?\nA ==long statement==.\n\n## The command · look=tile · tag=Command\n?\n```sql\nSET x = 1;\n```\n\n## Fill\nSet {{timeouts}} per {{role}}.\n"

func TestFlashcardPage(t *testing.T) {
	dir := writeFiles(t, map[string]string{"cards.md": testCards})
	res, page := renderLab(t, filepath.Join(dir, "cards.md"), Options{})
	if len(res.Problems) != 0 {
		t.Errorf("problems: %v", res.Problems)
	}
	for _, want := range []string{
		`<section class="si-fcs" data-mode="grid" data-key="`, `data-pomodoro="50/10" data-shuffle`,
		`class="si-fc si-fc-grid" data-look="grid" data-n="1" data-id="`, `class="si-fc si-fc-tile" data-look="tile" data-n="2"`,
		`<span class="si-fc-tag">Command</span>`, `<mark>long statement</mark>`,
		`class="si-fc si-fc-grid si-fc-cloze"`, `<span class="si-fc-gap" data-gap="2">role</span>`,
		`<p>Intro.</p>`, `class="si-fcp-sheet si-fcp-backs"`, "si-fcs-rate",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	// the backs row swaps its two cards: card 2's back first, then card 1's
	backs := page[strings.Index(page, `si-fcp-backs`):]
	if i, j := strings.Index(backs, "SET"), strings.Index(backs, "long statement"); i < 0 || j < 0 || i > j {
		t.Error("the backs sheet does not swap a row's cards")
	}
	if !strings.Contains(page, `data-fc="voice"`) || strings.Contains(page, `data-voice-server aria-label`) {
		t.Error("read aloud: a built page has the button and the browser's voice")
	}
	if _, served := renderLab(t, filepath.Join(dir, "cards.md"), Options{VoiceServer: true}); !strings.Contains(served, `data-voice-server aria-label`) {
		t.Error("si play's page does not ask for its voices")
	}
	if strings.Contains(page, `data-step=`) {
		t.Error("a page's card is not a build step")
	}
}

func TestFlashcardSlides(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"cards.md": testCards,
		"talk.md":  "---\ntitle: T\n---\n\n# T\n\n---\n\n## One\n\n- a\n\n<!-- step -->\n- b\n\n```flashcard look=sticky button=\"Turn it\" guess=\"Once|Twice|Never\"\nQ?\n?\nA\n```\n\nNotes: x [CLICK] y [CLICK]\n\n---\n\n<!-- layout: flashcard -->\n## Two\n\n<!-- flashcard: cards.md#2-3 -->\n\n---\n\n## Three\n\n<!-- flashcard: cards.md#7 -->\n",
	})
	res, page := renderLab(t, filepath.Join(dir, "talk.md"), Options{})
	for _, want := range []string{
		`class="si-fc si-fc-sticky" data-look="sticky" data-step="2"`, `<button type="button" class="si-fc-turn">Turn it</button>`,
		`<div class="si-fcg si-fc-full">`, `class="si-fc si-fc-tile" data-look="tile" data-step="1"`,
		`<span class="si-fc-gap" data-step="2">timeouts</span>`, `<span class="si-fc-gap" data-step="3">role</span>`,
		`data-hidden><span class="si-step si-poll-reveal" data-step="2" hidden></span>`, `<span class="si-poll-label">Twice</span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("deck lacks %q", want)
		}
	}
	if n := len(regexp.MustCompile(`class="si-fcp-sheet`).FindAllString(page, -1)); n != 0 {
		t.Errorf("a deck carries %d print sheets", n)
	}
	if len(res.Problems) != 1 || !strings.Contains(res.Problems[0].Msg, "no card 7 (3 cards)") {
		t.Errorf("problems: %v", res.Problems)
	}
}
