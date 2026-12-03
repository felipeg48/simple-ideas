package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/anki"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

const flashcardUsage = `si flashcard: flash card pages (type: flashcard, RULES §41)
  si flashcard from talk.md [-o cards.md]     draft a card per slide from its Points:
  si flashcard export cards.md [-o out.txt]   Anki's "Notes in Plain Text" (- for stdout)
  si flashcard import notes.txt [-o cards.md] [--title T]   an Anki or tab-separated file as a page
`

// runFlashcard is si flashcard.
func runFlashcard(args []string, o *options, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		fmt.Fprint(stdout, flashcardUsage)
		return exitUsage
	}
	cmd, in := args[0], args[1]
	base := strings.TrimSuffix(in, filepath.Ext(in))
	var out []byte
	def := ""
	switch cmd {
	case "from":
		d, err := deck.Parse(in)
		if err != nil {
			return flashErr(stderr, err)
		}
		var cards []deck.Card
		for i, s := range d.Slides {
			if strings.TrimSpace(s.Points) == "" {
				continue
			}
			head := strings.TrimSpace(strings.ReplaceAll(s.Title, "==", ""))
			if head == "" {
				head = fmt.Sprintf("Slide %d", i+1)
			}
			if n := len(cards); n > 0 && cards[n-1].Front == head { // a slide built over several: one card
				cards[n-1].Back += "\n" + s.Points
				continue
			}
			cards = append(cards, deck.Card{Front: head, Back: s.Points})
		}
		if len(cards) == 0 {
			fmt.Fprintf(stderr, "si flashcard: %s has no slide with Points:, nothing to draft from\n", in)
			return exitProblems
		}
		out, def = []byte(anki.Markdown(d.Title(), cards)), base+".cards.md"
		fmt.Fprintf(stderr, "%d cards drafted from the slides' Points: (a draft: turn each heading into a question)\n", len(cards))
	case "export":
		d, err := deck.Parse(in)
		if err != nil {
			return flashErr(stderr, err)
		}
		if d.Meta.Type != "flashcard" {
			fmt.Fprintf(stderr, "si flashcard: %s is not a flash card page (type: flashcard)\n", in)
			return exitProblems
		}
		body := ""
		for _, s := range d.Slides {
			body += s.Body + "\n"
		}
		_, cards, _ := deck.ParseCards(body)
		var b bytes.Buffer
		if err := anki.Export(&b, cards); err != nil {
			return flashErr(stderr, err)
		}
		out, def = b.Bytes(), base+".anki.txt"
		fmt.Fprintf(stderr, "%d cards for Anki (File > Import)\n", len(cards))
	case "import":
		f, err := os.Open(in)
		if err != nil {
			return flashErr(stderr, err)
		}
		cards, err := anki.Import(f)
		f.Close()
		if err != nil {
			return flashErr(stderr, err)
		}
		if len(cards) == 0 {
			fmt.Fprintf(stderr, "si flashcard: no cards in %s\n", in)
			return exitProblems
		}
		title := o.title
		if title == "" {
			title = strings.ReplaceAll(filepath.Base(base), "-", " ")
		}
		out, def = []byte(anki.Markdown(title, cards)), base+".md"
		fmt.Fprintf(stderr, "%d cards imported\n", len(cards))
	default:
		fmt.Fprint(stdout, flashcardUsage)
		return exitUsage
	}
	dest := o.output
	if dest == "-" {
		stdout.Write(out)
		return 0
	}
	if dest == "" {
		dest = def
	}
	if _, err := os.Stat(dest); err == nil && o.output == "" {
		fmt.Fprintf(stderr, "si flashcard: %s exists; name another with -o\n", dest)
		return exitProblems
	}
	if err := os.WriteFile(dest, out, 0o644); err != nil {
		return flashErr(stderr, err)
	}
	fmt.Fprintln(stdout, dest)
	return 0
}

func flashErr(w io.Writer, err error) int {
	fmt.Fprintf(w, "si flashcard: %v\n", err)
	return exitProblems
}
