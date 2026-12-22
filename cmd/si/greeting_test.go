package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

func TestGreetingVariants(t *testing.T) {
	dir := t.TempDir()
	card := filepath.Join(dir, "card.md")
	os.WriteFile(card, []byte("---\ntype: greeting\noccasion: birthday\nfrom: The team\n---\n\n# Hi\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "people"), 0o755)
	csv := filepath.Join(dir, "people", "names.csv")
	os.WriteFile(csv, []byte("\ufeffTo,name,occasion,photo,message\nAda Lovelace,,valentine,ada.jpg,https://example.com/v\nGrace,g,,,\nGrace,g,,,\n"), 0o644)
	d, err := deck.Parse(card)
	if err != nil {
		t.Fatal(err)
	}
	vs, err := greetingVariants(d, csv)
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) != 3 || vs[0].Name != "card-ada-lovelace" || vs[1].Name != "card-g" || vs[2].Name != "card-g-2" {
		t.Fatalf("names: %v", []string{vs[0].Name, vs[1].Name})
	}
	a := vs[0].Meta
	if a.To != "Ada Lovelace" || a.Occasion != "valentine" || a.From != "The team" || a.Photo != filepath.Join("people", "ada.jpg") || a.Message != "https://example.com/v" {
		t.Errorf("row 1: %+v", a)
	}
	if vs[1].Meta.Occasion != "birthday" || d.Meta.To != "" {
		t.Error("an empty cell keeps the card's value, and the card itself is unchanged")
	}
	for csvText, want := range map[string]string{"to,colour\nA,red\n": `column "colour"`, "to,occasion\nA,easter\n": `occasion "easter"`, "to\n": "a header line"} {
		os.WriteFile(csv, []byte(csvText), 0o644)
		if _, err := greetingVariants(d, csv); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %s", csvText, err, want)
		}
	}
}
