package render

import (
	"testing"

	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// A built page made into a play page is the page si play renders itself.
func TestPlayBundleMatchesPlayRender(t *testing.T) {
	d, err := deck.Parse("testdata/deck.md")
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Keys: map[string]string{"next": "j"}}
	built := Deck(d, Options{Media: MediaLink, Config: cfg}).HTML
	for _, opt := range []Options{
		{LiveReload: true, Media: MediaLink, Config: cfg, Terminal: true, Remote: true, VoiceServer: true},
		{LiveReload: true, Dev: true, Media: MediaLink, Config: cfg},
	} {
		want := Deck(d, opt).HTML
		got, err := PlayBundle(built, d, opt)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			for i := range min(len(got), len(want)) {
				if got[i] != want[i] {
					t.Fatalf("differs at byte %d:\n got: %.200q\nwant: %.200q", i, got[i:], want[i:])
				}
			}
			t.Fatalf("length %d, want %d", len(got), len(want))
		}
		if _, err := PlayBundle(got, d, opt); err == nil {
			t.Fatal("a play page taken as a bundle")
		}
	}
	if _, err := PlayBundle([]byte("<html><body></body></html>"), d, Options{}); err == nil {
		t.Fatal("a page with no SI_CONFIG taken as a bundle")
	}
}
