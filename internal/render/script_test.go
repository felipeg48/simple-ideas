package render

import (
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

func TestScriptDocumentRendersTurnsAndPrintStyle(t *testing.T) {
	for _, typ := range []string{"screenplay", "playscript"} {
		d, err := deck.ParseSource("room.md", "---\ntype: "+typ+"\ntitle: The Room\nscript-format: traditional\n---\n\n# The Room\n\n## Act One\n\n@MARA\n(softly)\nWe can begin.\n", deck.Meta{})
		if err != nil {
			t.Fatal(err)
		}
		h := string(Deck(d, Options{Media: MediaInline}).HTML)
		for _, want := range []string{`data-si-doc="` + typ + `"`, `class="si-script-turn"`, `class="si-script-character"`, `class="si-script-parenthetical"`, `class="si-script-dialogue"`, `@page{size:letter`, `font-family:"Courier Prime"`, `data:font/ttf;base64,`} {
			if !strings.Contains(h, want) {
				t.Errorf("%s missing %q", typ, want)
			}
		}
		if typ == "playscript" && !strings.Contains(h, `data-si-script-format="traditional"`) {
			t.Error("traditional play format missing")
		}
	}
}
