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

// A video's timeline lines and a script alone get no Result.
func TestNoResultForFragments(t *testing.T) {
	for _, md := range []string{
		"- 0:03 · trim start\n- 1:36–1:46 · replace with fix.mp4 · fade 0.4s",
		"---\ntitle: Cut\ntype: video\n---\n\n- 0:03 · trim start",
		"Notes: (1 min)\nLet's see it in action. [CLICK]",
	} {
		if !videoEditRE.MatchString(md) && !notesOnlyRE.MatchString(md) {
			t.Errorf("gets a Result: %q", md)
		}
	}
	if videoEditRE.MatchString("# Talk\n\n- 3 · things") || notesOnlyRE.MatchString("# Talk\n\nNotes: hi") {
		t.Error("a slide lost its Result")
	}
}

// Settings without a title (browser: …) have nothing to show.
func TestAsLivePageSettingsOnlyNoTitle(t *testing.T) {
	if got := asLivePage("---\nbrowser: Shop=http://localhost:8080\n---"); strings.Contains(got, "# ") {
		t.Fatalf("got %q", got)
	}
	if !videoEditRE.MatchString(`- at chapter "Users" + 2s · keys "⌘ K"`) {
		t.Fatal("a video anchor line gets a Result")
	}
}
