package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// Diagram fences in the terminal (RULES §38, §42, §43): the same layout the
// SVG is drawn from (deck.ParseDiagram: elements placed in viewBox units, a
// state per step) mapped onto a character grid. Boxes are box-drawing
// rectangles with their labels, lines are orthogonal runs (a slanted or
// curved edge becomes an elbow) with an arrowhead where the SVG has one,
// sequence lifelines are │ and messages ──▶. Each step of the diagram is a
// build step on a slide; the step just shown is in the accent colour. When
// the grid cannot hold the boxes (too narrow, too tall) the diagram is a
// list of its boxes and steps instead.

// dgCell is one character of the grid.
type dgCell struct {
	ch   rune  // a text character; 0: drawn from bits
	bits uint8 // line connections: up, down, left, right
	dash bool
	box  bool // a box's border
	in   bool // inside a box: lines do not cross it
	tone uint8
}

const (
	dgUp uint8 = 1 << iota
	dgDown
	dgLeft
	dgRight
)

const (
	toneLine uint8 = iota
	toneText
	toneMuted
	toneAccent
	toneBold
)

type dgGrid struct {
	w, h int
	c    [][]dgCell
}

func newDgGrid(w, h int) *dgGrid {
	g := &dgGrid{w: w, h: h, c: make([][]dgCell, h)}
	for i := range g.c {
		g.c[i] = make([]dgCell, w)
	}
	return g
}

func (g *dgGrid) at(r, c int) *dgCell {
	if r < 0 || c < 0 || r >= g.h || c >= g.w {
		return nil
	}
	return &g.c[r][c]
}

// text writes s from column c (clipped to the grid).
func (g *dgGrid) text(r, c int, s string, tone uint8) {
	for _, ch := range s {
		if cl := g.at(r, c); cl != nil {
			cl.ch, cl.tone = ch, tone
		}
		c++
	}
}

// link joins two neighbouring cells with a line.
func (g *dgGrid) link(a, b [2]int, dash bool, tone uint8) {
	ca, cb := g.at(a[0], a[1]), g.at(b[0], b[1])
	if ca == nil || cb == nil || ca.in || cb.in {
		return
	}
	var out, in uint8
	switch {
	case b[0] < a[0]:
		out, in = dgUp, dgDown
	case b[0] > a[0]:
		out, in = dgDown, dgUp
	case b[1] < a[1]:
		out, in = dgLeft, dgRight
	default:
		out, in = dgRight, dgLeft
	}
	for _, x := range []struct {
		c   *dgCell
		bit uint8
	}{{ca, out}, {cb, in}} {
		x.c.bits |= x.bit
		if !x.c.box {
			x.c.tone, x.c.dash = tone, dash
		}
	}
}

var dgBoxChars = map[uint8]rune{
	dgUp: '│', dgDown: '│', dgUp | dgDown: '│',
	dgLeft: '─', dgRight: '─', dgLeft | dgRight: '─',
	dgDown | dgRight: '╭', dgDown | dgLeft: '╮', dgUp | dgRight: '╰', dgUp | dgLeft: '╯',
	dgUp | dgDown | dgRight: '├', dgUp | dgDown | dgLeft: '┤',
	dgDown | dgLeft | dgRight: '┬', dgUp | dgLeft | dgRight: '┴',
	dgUp | dgDown | dgLeft | dgRight: '┼',
}

func (cl dgCell) rune() rune {
	if cl.ch != 0 {
		return cl.ch
	}
	if cl.bits == 0 {
		return ' '
	}
	if cl.dash {
		switch cl.bits {
		case dgLeft | dgRight, dgLeft, dgRight:
			return '╌'
		case dgUp | dgDown, dgUp, dgDown:
			return '╎'
		}
	}
	return dgBoxChars[cl.bits]
}

// lines renders the grid in the palette, trailing blanks dropped.
func (r *textRenderer) dgLines(g *dgGrid) []string {
	colour := map[uint8]func(...string) string{
		toneLine:   r.st().Foreground(r.pal.Line).Render,
		toneText:   r.st().Render,
		toneMuted:  r.st().Foreground(r.pal.Muted).Render,
		toneAccent: r.st().Foreground(r.pal.Accent).Bold(true).Render,
		toneBold:   r.st().Bold(true).Render,
	}
	var out []string
	for _, row := range g.c {
		end := len(row)
		for end > 0 && row[end-1].rune() == ' ' {
			end--
		}
		var b strings.Builder
		for i := 0; i < end; {
			j := i
			var run strings.Builder
			for j < end && row[j].tone == row[i].tone {
				run.WriteRune(row[j].rune())
				j++
			}
			b.WriteString(colour[row[i].tone](run.String()))
			i = j
		}
		out = append(out, b.String())
	}
	for len(out) > 0 && out[0] == "" {
		out = out[1:]
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

// DiagramText is a diagram fence drawn as plain text w columns wide, in its
// last state (si_diagram shows it to an agent beside the SVG).
func DiagramText(kind string, attrs map[string]string, body string, w int) string {
	r := &textRenderer{pal: PaletteFor("studio", "dark"), w: w, k: 1 << 30}
	var b strings.Builder
	for _, l := range r.diagram(kind, body, attrs) {
		b.WriteString(strings.TrimRight(ansi.Strip(l), " ") + "\n")
	}
	return b.String()
}

// diagram draws a diagram fence: a build step per diagram step on a slide,
// the last state in a document.
func (r *textRenderer) diagram(kind, src string, attrs map[string]string) []string {
	d, _ := deck.ParseDiagram(kind, attrs, src)
	if attrs["steps"] == "off" && len(d.States) > 1 {
		d.States, d.Steps = d.States[len(d.States)-1:], nil
	}
	on := 0
	for range d.Steps {
		if r.step() {
			on++
		}
	}
	if len(d.States) == 0 {
		return r.placeholder("◆ "+kind+" diagram", nil)
	}
	on = min(on, len(d.States)-1)
	var prev []deck.DState
	if on > 0 && r.k < 1<<29 { // presenting: the step just shown stands out
		prev = d.States[on-1]
	}
	head := kind + " diagram"
	if d.Title != "" {
		head = stripMarks(d.Title) + " · " + head
	}
	if len(d.Steps) > 0 && r.k < 1<<29 {
		head += fmt.Sprintf(" · %d/%d", on, len(d.Steps))
	}
	out := []string{r.st().Bold(true).Render(head)}
	if g := dgDraw(d, on, prev, r.w); g != nil {
		out = append(out, r.dgLines(g)...)
	} else {
		for _, l := range dgList(d, on, r.w) {
			out = append(out, r.st().Render(l))
		}
	}
	for _, f := range d.Facts {
		out = append(out, r.st().Foreground(r.pal.Muted).Render(ansi.Truncate("· "+f, r.w, "…")))
	}
	return out
}
