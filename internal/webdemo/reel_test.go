package webdemo

import (
	"strings"
	"testing"
)

func TestReelChunks(t *testing.T) {
	ch := reelChunks(Cue{Text: "You write one Markdown file. Simple Ideas turns it into slides.", At: 1, Seconds: 6})
	var got []string
	for _, c := range ch {
		var ws []string
		for _, w := range c {
			ws = append(ws, w.Word)
		}
		got = append(got, strings.Join(ws, " "))
	}
	want := "You write one|Markdown file.|Simple Ideas|turns it into|slides."
	if strings.Join(got, "|") != want {
		t.Errorf("chunks %q, want %q", strings.Join(got, "|"), want)
	}
	if ch[0][0].At != 1 || ch[len(ch)-1][0].At >= 7 {
		t.Errorf("times %v", ch)
	}
	page := reelCaptionHTML(ch[0], 1, 1080, 1920, false)
	if !strings.Contains(page, `<span class="past">You</span> <span class="now">write</span> <span class="next">one</span>`) {
		t.Errorf("page %s", page)
	}
	pics, err := ReelCaptionPics([]Cue{{Text: "One two three four", At: 0, Seconds: 2}}, 1080, 1920, true, func(string, int) (string, error) { return "p.png", nil })
	if err != nil || len(pics) != 4 || pics[2].To != pics[3].From || pics[3].To != 2 {
		t.Errorf("pics %+v %v", pics, err)
	}
}
