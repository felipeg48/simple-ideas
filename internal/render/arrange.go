package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// Arrangements: <!-- arrange: NAME [· one by one] --> lays the next list out
// as cards in one of deck.Arranges (fan, stairs, spiral, …). web/arrange.js
// (inlined only into pages with one) places the items; they start as a stack
// and move into place. On a slide that is one build step, or one per item
// with "· one by one" (.si-arrange-mark); in a document it plays when
// scrolled into view. Without the script the list is a row of cards.

// arrangeList marks list l for the arrangement and returns the build-step
// marks to place after it on a slide ("" in a document).
func (dr *deckRenderer) arrangeList(c ast.Node, val string, sc *slideCtx, slide bool) string {
	l, ok := c.(*ast.List)
	if !ok {
		dr.problem(sc, "arrange works on a list (one card per item)")
		return ""
	}
	kind, each, _ := deck.ParseArrange(val) // the parser reports a bad value
	if kind == "" {
		return ""
	}
	dr.arrange = true
	l.SetAttributeString("class", "si-arrange")
	l.SetAttributeString("data-arrange", kind)
	if !slide {
		return ""
	}
	n := 1
	if each {
		n = l.ChildCount()
		l.SetAttributeString("data-arrange-each", "")
	}
	var b strings.Builder
	var steps []string
	for i := 0; i < n; i++ {
		sc.steps++
		sc.ops = append(sc.ops, "")
		steps = append(steps, strconv.Itoa(sc.steps))
		fmt.Fprintf(&b, `<span class="si-step si-arrange-mark" data-step="%d" hidden></span>`, sc.steps)
	}
	l.SetAttributeString("data-arrange-steps", strings.Join(steps, " "))
	return b.String()
}
