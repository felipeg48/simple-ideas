package render

import (
	"encoding/base64"
	"fmt"
	"html"
	"strings"
	"sync"

	"github.com/felipeg48/simple-ideas/internal/assets"
)

var scriptFontsOnce sync.Once
var scriptFontsStyle string

// scriptFontsCSS keeps the four Courier Prime faces inside the HTML page.
// Courier Prime was designed for screenplays and is licensed under SIL OFL 1.1.
func scriptFontsCSS() string {
	scriptFontsOnce.Do(func() {
		var b strings.Builder
		for _, face := range []struct{ name, weight, style string }{
			{"Regular", "400", "normal"}, {"Bold", "700", "normal"},
			{"Italic", "400", "italic"}, {"BoldItalic", "700", "italic"},
		} {
			raw, err := assets.ScriptFonts.ReadFile("web/fonts/script/CourierPrime-" + face.name + ".ttf")
			if err != nil {
				panic(err)
			} // embedded asset; a missing file is a broken build
			fmt.Fprintf(&b, `@font-face{font-family:"Courier Prime";font-style:%s;font-weight:%s;font-display:block;src:url(data:font/ttf;base64,%s) format("truetype")}`+"\n", face.style, face.weight, base64.StdEncoding.EncodeToString(raw))
		}
		scriptFontsStyle = b.String()
	})
	return scriptFontsStyle
}

// scriptBody renders the semantic blocks parsed from a screenplay or stage
// play. A whole speaker turn is kept together when the manuscript prints.
func (dr *deckRenderer) scriptBody() (string, []tocEntry) {
	var b strings.Builder
	var toc []tocEntry
	sl := newSlugger()
	b.WriteString(`<div class="si-script">` + "\n")
	blocks := dr.d.Script
	for i := 0; i < len(blocks); i++ {
		block := blocks[i]
		value := dr.inline(block.Text)
		switch block.Kind {
		case "title":
			// The document header shows the title and byline.
		case "act", "scene":
			level := 2
			if block.Kind == "scene" && dr.d.Meta.Type == "playscript" {
				level = 3
			}
			id := sl.slug(block.Text)
			fmt.Fprintf(&b, "<h%d id=\"%s\" class=\"si-script-%s\">%s</h%d>\n", level, html.EscapeString(id), block.Kind, value, level)
			toc = append(toc, tocEntry{level, id, html.EscapeString(block.Text)})
		case "character":
			b.WriteString(`<div class="si-script-turn">` + "\n")
			fmt.Fprintf(&b, "<p class=\"si-script-character\">%s</p>\n", html.EscapeString(block.Text))
			for i+1 < len(blocks) && (blocks[i+1].Kind == "parenthetical" || blocks[i+1].Kind == "dialogue") {
				i++
				line := blocks[i]
				fmt.Fprintf(&b, "<p class=\"si-script-%s\">%s</p>\n", line.Kind, dr.inline(line.Text))
			}
			b.WriteString("</div>\n")
		case "action", "direction", "transition", "parenthetical", "dialogue":
			fmt.Fprintf(&b, "<p class=\"si-script-%s\">%s</p>\n", block.Kind, value)
		}
	}
	b.WriteString("</div>\n")
	return b.String(), toc
}
