package render

import (
	"strings"
	"testing"
)

func TestTranscriptMarkdown(t *testing.T) {
	got := transcriptMarkdown("[1:02:03] **Ana:** hi\n\n- [ ] Write it · Ben [0:16]\n\n```\n[0:01] code\n```\n")
	for _, want := range []string{`data-t="3723">1:02:03</button> **Ana:** hi`, `- [ ] Write it · Ben <button type="button" class="si-tr-time" data-t="16">0:16</button>`, "\n[0:01] code\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("lacks %q in\n%s", want, got)
		}
	}
}

func TestNotesMarkdown(t *testing.T) {
	dr := &deckRenderer{}
	dr.md = dr.markdown()
	got := dr.notesMarkdown("## Group\n\n- Ship *it* · Ben · pink\n- Plain one\n\ntext after\n")
	for _, want := range []string{`<div class="si-notes"><figure class="si-note" data-color="pink"`, `<p>Ship <em>it</em></p><figcaption>Ben</figcaption>`, `data-color="yellow"`, "## Group", "text after"} {
		if !strings.Contains(got, want) {
			t.Errorf("lacks %q in\n%s", want, got)
		}
	}
	if strings.Count(got, `class="si-notes"`) != 1 {
		t.Errorf("one board expected:\n%s", got)
	}
}

func TestTrSecondsLeadingZero(t *testing.T) {
	for in, want := range map[string]int{"1:08": 68, "09:09": 549, "1:08:09": 4089} {
		if got := trSeconds(in); got != want {
			t.Errorf("trSeconds(%q) = %d, want %d", in, got, want)
		}
	}
}
