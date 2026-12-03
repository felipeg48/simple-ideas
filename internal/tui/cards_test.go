package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

func TestStudy(t *testing.T) {
	t.Setenv("SI_HOME", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "cards.md")
	os.WriteFile(p, []byte("---\ntype: flashcard\ntitle: Timeouts\n---\n\n# Timeouts\n\n## What cancels?\n?\nThe ==timeout==.\n\n## Fill\nSet {{a}} per {{b}}.\n"), 0o644)
	d, err := deck.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	m := newStudy(p, d, deckPalette(d, Options{}), func() time.Time { return now })
	screen := func() string { return ansi.Strip(m.render(90, 30)) }
	for _, wh := range [][2]int{{0, 0}, {10, 3}} { // before the first window size: no panic
		if s := ansi.Strip(m.render(wh[0], wh[1])); !strings.Contains(s, "What cancels?") {
			t.Errorf("render(%d, %d):\n%s", wh[0], wh[1], s)
		}
	}
	if s := screen(); !strings.Contains(s, "What cancels?") || !strings.Contains(s, "0 due · 2 new") {
		t.Fatalf("first screen:\n%s", s)
	}
	m.grade(2) // not turned yet: no grade
	if m.today != 0 {
		t.Error("graded a card not turned")
	}
	m.turn()
	if s := screen(); !strings.Contains(s, "The timeout.") || !strings.Contains(s, "3 Good") {
		t.Errorf("turned:\n%s", s)
	}
	m.grade(0) // Again: back in the queue
	if m.today != 0 || len(m.queue) != 1 {
		t.Errorf("again: today %d, queue %v", m.today, m.queue)
	}
	if s := screen(); !strings.Contains(s, "▁▁▁▁▁ per ▁▁▁▁▁") {
		t.Errorf("cloze:\n%s", s)
	}
	m.turn()
	m.turn()
	if s := screen(); !strings.Contains(s, "Set a per b.") {
		t.Errorf("both gaps:\n%s", s)
	}
	m.grade(2)
	m.turn()
	m.grade(3)
	if s := screen(); !strings.Contains(s, "All caught up") || !strings.Contains(s, "due in 1 day") {
		t.Errorf("done:\n%s", s)
	}
	again := newStudy(p, d, deckPalette(d, Options{}), func() time.Time { return now.Add(2 * time.Hour) })
	if again.now != -1 {
		t.Error("the schedule was not kept between runs")
	}
	if later := newStudy(p, d, deckPalette(d, Options{}), func() time.Time { return now.Add(26 * time.Hour) }); later.now < 0 {
		t.Error("a card due tomorrow is not due the day after")
	}
}

func TestFlashcardOnSlide(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "talk.md")
	os.WriteFile(p, []byte("---\ntitle: T\n---\n\n## Q\n\n```flashcard guess=\"A|B\"\nWhat now?\n?\nRetry once.\n```\n"), 0o644)
	d, _ := deck.Parse(p)
	front, steps := Slide(d, 0, 0, 90, 30, deckPalette(d, Options{}))
	if f := ansi.Strip(front); steps != 1 || !strings.Contains(f, "What now?") || strings.Contains(f, "Retry once.") || !strings.Contains(f, "○ A") {
		t.Errorf("front (%d steps):\n%s", steps, f)
	}
	back, _ := Slide(d, 0, 1, 90, 30, deckPalette(d, Options{}))
	if b := ansi.Strip(back); !strings.Contains(b, "Retry once.") || !strings.Contains(b, "ANSWER") {
		t.Errorf("back:\n%s", b)
	}
}
