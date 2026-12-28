package render

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/yuin/goldmark/ast"
)

// <!-- cards: 2 --> turns the ### headings that follow into a grid of cards,
// on a slide or in a document:
//
//	<!-- cards: 2 -->
//
//	### High availability · In seconds · teal
//	One cluster, one site, three hosts.
//
// A heading part that is a colour (teal, orange, ok, crit, hi = the
// highlighted card) styles the card; any other part is its tag. The value is
// the number of columns (2, 3 or 4); without one the cards fill the width.
// The grid ends at the next ## heading, --- or directive.

var cardColours = map[string]bool{"teal": true, "orange": true, "ok": true, "crit": true, "hi": true}
var cardEnters = map[string]bool{"fade": true, "rise": true, "pop": true, "slide-left": true, "slide-right": true, "flip": true}
var cardSpan = regexp.MustCompile(`^span=([1-4])x([1-4])$`)

// CardStyles are the looks of style=NAME, on a grid or on one card.
var CardStyles = []string{"simple", "outline", "accent", "stacked", "floating", "split", "fold", "ticket", "dashed", "offset", "glass", "gradient", "inset", "cut", "glow"}

func (dr *deckRenderer) cardStyle(v string, sc *slideCtx) string {
	if slices.Contains(CardStyles, v) {
		return v
	}
	dr.problem(sc, "cards: style needs one of %s", strings.Join(CardStyles, ", "))
	return ""
}

// cardsPass replaces every cards directive and the cards it owns with one
// grid node, so a <!-- step --> before it reveals the whole grid.
func (dr *deckRenderer) cardsPass(doc ast.Node, src []byte, sc *slideCtx) {
	for c := doc.FirstChild(); c != nil; {
		next := c.NextSibling()
		hb, ok := c.(*ast.HTMLBlock)
		if !ok {
			c = next
			continue
		}
		name, val, isDir := deck.ParseDirective(blockText(hb, src))
		if !isDir || (name != "cards" && name != "process") {
			c = next
			continue
		}
		class := "si-cards cards"
		if name == "process" {
			class += " si-process"
		}
		parts := strings.Split(val, "·")
		gridCols := 0
		switch v := strings.TrimSpace(parts[0]); v {
		case "":
		case "2", "3", "4", "5", "6":
			if name == "cards" && (v == "5" || v == "6") {
				dr.problem(sc, "cards: column count is 2, 3 or 4")
				break
			}
			gridCols, _ = strconv.Atoi(v)
			class += " c" + v
		default:
			dr.problem(sc, "%s: %q is not a column count (cards: 2–4; process: 2–6)", name, v)
		}
		grid := &divNode{class: class, cardSteps: -1}
		enter := "rise"
		stagger := 0
		style := ""
		rest := parts[:1]
		for _, option := range parts[1:] { // style= works in documents too
			if o := strings.TrimSpace(option); strings.HasPrefix(o, "style=") {
				style = dr.cardStyle(strings.TrimPrefix(o, "style="), sc)
			} else {
				rest = append(rest, option)
			}
		}
		parts = rest
		if sc != nil && !dr.doc { // reveal options apply only to a deck
			for _, option := range parts[1:] {
				option = strings.TrimSpace(option)
				switch {
				case option == "steps":
					grid.cardSteps = 0
				case strings.HasPrefix(option, "steps="):
					n, err := strconv.Atoi(strings.TrimPrefix(option, "steps="))
					if err != nil || n < 1 {
						dr.problem(sc, "cards: steps needs a positive number")
					} else {
						grid.cardSteps = n
					}
				case option == "focus":
					grid.class += " si-cards-focus"
				case strings.HasPrefix(option, "enter="):
					enter = strings.TrimPrefix(option, "enter=")
					if !cardEnters[enter] {
						dr.problem(sc, "cards: enter needs fade, rise, pop, slide-left, slide-right or flip")
						enter = "rise"
					}
				case strings.HasPrefix(option, "stagger="):
					v := strings.TrimPrefix(option, "stagger=")
					ms, err := strconv.Atoi(strings.TrimSuffix(v, "ms"))
					if err != nil || !strings.HasSuffix(v, "ms") || ms < 0 || ms > 1000 {
						dr.problem(sc, "%s: stagger needs 0–1000ms", name)
					} else {
						stagger = ms
					}
				default:
					dr.problem(sc, "%s: unknown option %q", name, option)
				}
			}
			if stagger > 0 && grid.cardSteps >= 0 {
				dr.problem(sc, "%s: stagger and steps cannot be combined", name)
				stagger = 0
			}
			if grid.cardSteps >= 0 {
				grid.class += " si-cards-steps"
			} else if stagger > 0 {
				grid.class += " si-cards-stagger"
				grid.attrs = append(grid.attrs, [2]string{"style", fmt.Sprintf("--si-card-stagger:%dms", stagger)})
			} else if strings.Contains(grid.class, "si-cards-focus") || enter != "rise" {
				dr.problem(sc, "cards: focus and enter need steps")
			}
		}
		var card *divNode
		k := next
		for k != nil {
			kn := k.NextSibling()
			if h, ok := k.(*ast.Heading); ok && h.Level <= 2 {
				break
			}
			if _, ok := k.(*ast.ThematicBreak); ok {
				break
			}
			if kh, ok := k.(*ast.HTMLBlock); ok {
				if _, _, ok := deck.ParseDirective(blockText(kh, src)); ok {
					break
				}
			}
			if h, ok := k.(*ast.Heading); ok && h.Level == 3 {
				card = dr.cardOf(strings.TrimSpace(blockText(h, src)), enter, style, grid.cardSteps >= 0 || stagger > 0, gridCols, sc) // the source, so a title can be a link
				if stagger > 0 {
					if len(card.attrs) > 0 && card.attrs[0][0] == "style" {
						card.attrs[0][1] += fmt.Sprintf(";--si-card-order:%d", grid.ChildCount())
					} else {
						card.attrs = append(card.attrs, [2]string{"style", fmt.Sprintf("--si-card-order:%d", grid.ChildCount())})
					}
				}
				grid.AppendChild(grid, card)
				doc.RemoveChild(doc, k)
			} else if card != nil {
				doc.RemoveChild(doc, k)
				card.AppendChild(card, k)
			} else {
				break
			}
			k = kn
		}
		if grid.ChildCount() == 0 {
			dr.problem(sc, "cards: must be followed by ### headings, one per card")
			doc.RemoveChild(doc, c)
		} else {
			doc.ReplaceChild(doc, c, grid)
		}
		c = k
	}
}

// cardOf makes one card from its heading: "Title · tag · colour".
func (dr *deckRenderer) cardOf(heading, enter, style string, stepped bool, gridCols int, sc *slideCtx) *divNode {
	parts := strings.Split(heading, "·")
	title, tag, colour := strings.TrimSpace(parts[0]), "", ""
	cols, rows := 1, 1
	for _, p := range parts[1:] {
		p = strings.TrimSpace(p)
		if strings.HasPrefix(p, "span=") {
			if m := cardSpan.FindStringSubmatch(p); m != nil {
				cols, _ = strconv.Atoi(m[1])
				rows, _ = strconv.Atoi(m[2])
			} else {
				dr.problem(sc, "cards: span needs columns x rows, like span=2x2 (1–4 each)")
			}
		} else if strings.HasPrefix(p, "style=") {
			if v := dr.cardStyle(strings.TrimPrefix(p, "style="), sc); v != "" {
				style = v
			}
		} else if strings.HasPrefix(p, "enter=") && !stepped {
			continue
		} else if strings.HasPrefix(p, "enter=") {
			v := strings.TrimPrefix(p, "enter=")
			if cardEnters[v] {
				enter = v
			} else {
				dr.problem(sc, "cards: enter needs fade, rise, pop, slide-left, slide-right or flip")
			}
		} else if cardColours[strings.ToLower(p)] && colour == "" {
			colour = strings.ToLower(p)
		} else if p != "" {
			tag = strings.TrimSpace(strings.TrimPrefix(tag+" · "+p, " · "))
		}
	}
	if gridCols > 0 && cols > gridCols {
		dr.problem(sc, "cards: span=%dx%d exceeds the %d-column grid", cols, rows, gridCols)
	}
	class := "si-cell card"
	if colour != "" {
		class += " " + colour
	}
	if style != "" {
		class += " si-cs-" + style
	}
	if stepped {
		class += " si-card-enter-" + enter
	}
	open := ""
	if tag != "" {
		tc := "si-card-tag tag"
		if colour != "" && colour != "hi" {
			tc += " " + colour
		}
		open += fmt.Sprintf(`<span class="%s">%s</span>`, tc, dr.inline(tag))
	}
	open += fmt.Sprintf("<h4>%s</h4>\n", dr.inline(title))
	card := &divNode{class: class, open: open}
	if cols > 1 || rows > 1 {
		card.class += " si-card-span"
		card.attrs = append(card.attrs, [2]string{"style", fmt.Sprintf("--si-card-cols:%d;--si-card-rows:%d", cols, rows)})
	}
	return card
}
