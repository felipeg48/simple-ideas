// A built deck page made into the page si play serves, without drawing the
// slides again (si play --bundle: the native app's preview bundle).

package render

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

const confOpen, confClose = "<script>window.SI_CONFIG=", ";</script>\n"

// PlayBundle turns page, a deck page written by the build path (si build, a
// native preview bundle), into what si play serves for d with opt: SI_CONFIG
// carries the play settings (terminal, remote, live reload, voices), the play
// globals follow it (relay, runbook, browser windows, demos) and the reload
// client goes before </body>. The slides, styles and media are the page's
// own. A page that is not a built slide deck (no SI_CONFIG, already live) is
// an error: render it instead.
func PlayBundle(page []byte, d *deck.Deck, opt Options) ([]byte, error) {
	i := bytes.Index(page, []byte(confOpen))
	if i < 0 {
		return nil, errors.New("not a built slide deck: no SI_CONFIG")
	}
	j := bytes.Index(page[i:], []byte(confClose))
	end := bytes.LastIndex(page, []byte("</body>"))
	if j < 0 || end < i {
		return nil, errors.New("not a built slide deck: SI_CONFIG or </body> cut short")
	}
	j += i
	var old map[string]any
	if err := json.Unmarshal(page[i+len(confOpen):j], &old); err != nil {
		return nil, fmt.Errorf("SI_CONFIG: %v", err)
	}
	if live, _ := old["live"].(bool); live {
		return nil, errors.New("already a si play page")
	}
	dr := &deckRenderer{d: d, opt: opt}
	dr.resolveRunbook()
	dr.resolveDemos()
	conf := dr.siConfig()
	// ponytail: the timer animations are the ones the page carries (their
	// templates are in it); a personal timer.* the bundle was built without
	// shows after the first change, when si play renders the deck itself.
	conf["timer"] = old["timer"]
	cfg, _ := json.Marshal(conf)
	var b bytes.Buffer
	b.Grow(len(page) + 4096)
	b.Write(page[:i])
	fmt.Fprintf(&b, "%s%s%s", confOpen, cfg, confClose)
	dr.playScripts(&b)
	b.Write(page[j+len(confClose) : end])
	dr.reload(&b)
	b.Write(page[end:])
	return b.Bytes(), nil
}
