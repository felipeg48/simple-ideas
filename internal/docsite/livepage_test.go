package docsite

import (
	"strings"
	"testing"
)

// An example of front matter alone (theme: restaurant) shows its title slide
// in that theme, not the settings as text.
func TestAsLivePageFrontMatterOnly(t *testing.T) {
	got := asLivePage("---\ntitle: Spring menu\ntheme: restaurant\n---")
	if !strings.Contains(got, "theme: restaurant\n---\n") || !strings.HasSuffix(got, "# Spring menu\n") {
		t.Fatalf("got %q", got)
	}
	if strings.Count(got, "title: Spring menu") != 1 {
		t.Fatalf("settings shown as text: %q", got)
	}
}
