package deck

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// ```sequence: participants (named as they appear, by participants:, or
// declared with a UML icon: actor, database, queue, boundary, control,
// entity, participant) and messages, one per step: `A → B: text` a call
// (a filled head), `A ->> B: text` an async message (an open head), `A -->
// B: text` a reply, `· 380 ms` a timing badge, `note A: text` a note on a
// lifeline. Fragments: `alt cond` / `else cond` / `end`, `loop`, `opt`,
// `par`, `critical`, `break`. `create B` starts B's lifeline at its first
// message; `destroy B` ends it with an X. Activation bars are drawn from a
// call to its reply. `numbers` on the fence numbers the messages.

var (
	seqMsgRE   = regexp.MustCompile(`^(.+?)\s*(-->>|->>|-->|->|→|⇢)\s*(.+?)\s*:\s*(.*)$`)
	seqNoteRE  = regexp.MustCompile(`(?i)^note\s+(?:over\s+)?(.+?)\s*:\s*(.*)$`)
	seqFragRE  = regexp.MustCompile(`(?i)^(alt|loop|opt|par|critical|break)\b\s*(.*)$`)
	seqElseRE  = regexp.MustCompile(`(?i)^(else|and)\b\s*(.*)$`)
	seqPartyRE = regexp.MustCompile(`(?i)^(actor|database|queue|boundary|control|entity|participant)\s+(.+)$`)
	seqLifeRE  = regexp.MustCompile(`(?i)^(create|destroy)\s+(.+)$`)
)

const (
	sPad, sHeadH, sRow = 12.0, 36.0, 46.0
)

// seqIcon is a party's UML icon in a 24 × 26 box.
var seqIcon = map[string]string{
	"actor":    "M12 1a4 4 0 1 1 0 8a4 4 0 1 1 0-8ZM12 9V18M4 12H20M12 18L6 26M12 18L18 26",
	"database": "M2 5A10 4 0 0 1 22 5V21A10 4 0 0 1 2 21ZM2 5A10 4 0 0 0 22 5",
	"queue":    "M4 6H20A4 7 0 0 1 20 20H4A4 7 0 0 1 4 6ZM20 6A4 7 0 0 0 20 20",
	"boundary": "M2 5V21M2 13H8M8 13a8 8 0 1 0 16 0a8 8 0 1 0-16 0Z",
	"control":  "M4 14a8 8 0 1 0 16 0a8 8 0 1 0-16 0ZM13 3L10 6L13 9",
	"entity":   "M4 12a8 8 0 1 0 16 0a8 8 0 1 0-16 0ZM4 24H20",
}

func parseSequence(attrs map[string]string, body string) (*Diagram, []string) {
	d := &Diagram{Kind: "sequence", Title: attrs["title"]}
	sW := dgWidth(attrs, 1000)
	row := sRow
	if sW < 800 { // a narrow (portrait) layout: its text is larger, give it room
		row = 70
	}
	_, numbers := attrs["numbers"]
	var probs []string
	var parts []string
	icon := map[int]string{}
	created := map[int]bool{}
	idx := func(name string) int {
		name = strings.TrimSpace(name)
		for i, p := range parts {
			if strings.EqualFold(p, name) {
				return i
			}
		}
		parts = append(parts, name)
		return len(parts) - 1
	}
	// the lines, in order: a step (msg, note, destroy) or a fragment mark
	type item struct {
		kind            string // msg, note, destroy, open, else, end
		from, to        int
		text, badge     string
		reply, async    bool
		op              string // a fragment's operator
		y               float64
		step, frag, num int
	}
	var items []item
	depth := 0
	for _, l := range diagramLines(body) {
		low := strings.ToLower(l)
		switch {
		case strings.HasPrefix(low, "participants:"):
			for _, p := range strings.Split(l[len("participants:"):], ",") {
				if p = strings.TrimSpace(p); p != "" {
					idx(p)
				}
			}
		case seqNoteRE.MatchString(l):
			m := seqNoteRE.FindStringSubmatch(l)
			i := idx(m[1])
			items = append(items, item{kind: "note", from: i, to: i, text: m[2]})
		case seqMsgRE.MatchString(l):
			m := seqMsgRE.FindStringSubmatch(l)
			f := dotFields(m[4])
			text, badge := "", ""
			if len(f) > 0 {
				text = f[0]
			}
			if len(f) > 1 {
				badge = strings.Join(f[1:], " · ")
			}
			items = append(items, item{kind: "msg", from: idx(m[1]), to: idx(m[3]), text: text, badge: badge,
				reply: strings.HasPrefix(m[2], "--"), async: strings.HasSuffix(m[2], ">>")})
		case seqFragRE.MatchString(l):
			m := seqFragRE.FindStringSubmatch(l)
			items = append(items, item{kind: "open", op: strings.ToLower(m[1]), text: m[2]})
			depth++
		case seqElseRE.MatchString(l):
			if depth == 0 {
				probs = append(probs, fmt.Sprintf("sequence %q: else without an alt (or a par) before it", l))
				continue
			}
			items = append(items, item{kind: "else", text: seqElseRE.FindStringSubmatch(l)[2]})
		case strings.EqualFold(l, "end"):
			if depth == 0 {
				probs = append(probs, "sequence: end without a fragment (alt, loop, opt, par, critical, break) to close")
				continue
			}
			depth--
			items = append(items, item{kind: "end"})
		case seqLifeRE.MatchString(l):
			m := seqLifeRE.FindStringSubmatch(l)
			i := idx(m[2])
			if strings.EqualFold(m[1], "create") {
				created[i] = true
			} else {
				items = append(items, item{kind: "destroy", from: i, to: i})
			}
		case seqPartyRE.MatchString(l):
			m := seqPartyRE.FindStringSubmatch(l)
			i := idx(m[2])
			if k := strings.ToLower(m[1]); k != "participant" {
				icon[i] = k
			}
		default:
			probs = append(probs, fmt.Sprintf("sequence %q: write A → B: what is sent (->> async, --> a reply), note A: text, alt … / else … / end, or actor A", l))
		}
	}
	for ; depth > 0; depth-- {
		probs = append(probs, "sequence: a fragment is never closed (end)")
		items = append(items, item{kind: "end"})
	}
	d.Model = &DiagramModel{}
	for i, p := range parts {
		d.Model.Nodes = append(d.Model.Nodes, ModelNode{Name: p, Shape: icon[i], Lane: -1, Created: created[i]})
	}
	for _, it := range items {
		mm := ModelMsg{Kind: it.kind, Text: it.text, Badge: it.badge, Op: it.op, Reply: it.reply, Async: it.async}
		if it.kind == "msg" || it.kind == "note" || it.kind == "destroy" {
			mm.From, mm.To = parts[it.from], parts[it.to]
		}
		d.Model.Msgs = append(d.Model.Msgs, mm)
	}
	if len(parts) == 0 {
		return &Diagram{Kind: "sequence", W: 400, H: 60, States: [][]DState{{}}}, append(probs, "sequence: no messages (Browser → Shop: POST /orders)")
	}
	top := sPad
	if d.Title != "" {
		top += 22
	}
	iconH := 0.0
	if len(icon) > 0 {
		iconH = 30
	}
	headY := top + iconH
	colW := (sW - 2*sPad) / float64(len(parts))
	px := func(i int) float64 { return sPad + colW*(float64(i)+.5) }
	headW := min(colW-16, 170)

	// lay the lines out top to bottom
	y := headY + sHeadH + 34
	var steps []int // item index of each step
	n := 0
	type frag struct {
		open, end int
		top, bot  float64
		depth     int
		elses     []int
	}
	var frags []frag
	var openFr []int
	firstMsg := map[int]float64{}
	for i := range items {
		it := &items[i]
		switch it.kind {
		case "msg", "note", "destroy":
			it.y, it.step = y, len(steps)
			steps = append(steps, i)
			if it.kind == "msg" {
				n++
				it.num = n
				for _, p := range []int{it.from, it.to} {
					if _, ok := firstMsg[p]; !ok {
						firstMsg[p] = y
					}
				}
			}
			if it.kind == "destroy" {
				y += row * .6
			} else {
				y += row
			}
		case "open":
			frags = append(frags, frag{open: i, top: y - 22, depth: len(openFr)})
			openFr = append(openFr, len(frags)-1)
			it.frag = len(frags) - 1
			y += 26
		case "else":
			f := openFr[len(openFr)-1]
			it.frag, it.y = f, y-22
			frags[f].elses = append(frags[f].elses, i)
			y += 18
		case "end":
			f := openFr[len(openFr)-1]
			openFr = openFr[:len(openFr)-1]
			frags[f].end, frags[f].bot = i, y-row+16
			it.frag = f
			y += 14
		}
	}
	d.W, d.H = sW, y+sPad
	for p := range created { // a created party's head where it is first used
		if _, ok := firstMsg[p]; !ok {
			delete(created, p)
		}
	}
	// a lifeline's end: the bottom, or where it is destroyed
	lifeEnd := make([]float64, len(parts))
	for i := range lifeEnd {
		lifeEnd[i] = d.H - sPad
	}
	for _, it := range items {
		if it.kind == "destroy" {
			lifeEnd[it.from] = it.y
		}
	}
	// activation bars: a call to its reply
	type bar struct {
		p, from, to int // party, call and reply items
		depth       int
	}
	var bars []bar
	var open []bar
	for i, it := range items {
		if it.kind != "msg" || it.from == it.to || it.async {
			continue
		}
		if !it.reply {
			dep := 0
			for _, o := range open {
				if o.p == it.to {
					dep++
				}
			}
			open = append(open, bar{p: it.to, from: i, depth: dep})
			continue
		}
		for j := len(open) - 1; j >= 0; j-- {
			if open[j].p == it.from && items[open[j].from].from == it.to {
				b := open[j]
				b.to = i
				bars = append(bars, b)
				open = append(open[:j], open[j+1:]...)
				break
			}
		}
	}
	barAt := func(p int, y float64) (float64, bool) { // the x of p's innermost bar at y
		best, found := -1, false
		for _, b := range bars {
			if b.p == p && items[b.from].y <= y+.5 && y <= items[b.to].y+.5 && b.depth > best {
				best, found = b.depth, true
			}
		}
		return px(p) + 5*float64(max(best, 0)), found
	}

	var st0 []DState
	add := func(e DEl, s DState) int { d.Els = append(d.Els, e); st0 = append(st0, s); return len(d.Els) - 1 }
	lifeAt := make([]int, len(parts))
	for i := range parts {
		y0 := headY + sHeadH
		if created[i] {
			y0 = firstMsg[i] + sHeadH/2
		}
		lifeAt[i] = add(DEl{K: "line", C: "si-dg-life", D: fmt.Sprintf("M0 0V%g", math.Max(0, lifeEnd[i]-y0))}, DState{X: px(i), Y: y0, O: 1, P: 1})
	}
	barEl := make([]int, len(bars))
	for bi, b := range bars {
		x := px(b.p) + 5*float64(b.depth)
		y0, y1 := items[b.from].y, items[b.to].y
		barEl[bi] = add(DEl{K: "box", C: "si-dg-activation", R: 1}, DState{X: x - 5, Y: y0, W: 10, H: y1 - y0, O: 1})
	}
	// fragments, over the bars and behind the messages
	fragAt := make([]int, len(frags))
	var elseAt []int
	var elseItem []int
	for fi, f := range frags {
		lo, hi, self := len(parts), -1, false
		for _, it := range items[f.open:f.end] {
			if it.kind == "msg" || it.kind == "note" || it.kind == "destroy" {
				lo, hi = min(lo, it.from, it.to), max(hi, it.from, it.to)
				self = self || it.from == it.to
			}
		}
		if hi < 0 {
			lo, hi = 0, len(parts)-1
		}
		in := 8 * float64(f.depth)
		x0, x1 := px(lo)-colW*.45+in, px(hi)+colW*.45-in
		if self {
			x1 = math.Max(x1, px(hi)+150)
		}
		x1 = math.Min(x1, d.W-2)
		label := items[f.open].op
		if c := strings.TrimSpace(items[f.open].text); c != "" {
			label += "  [" + c + "]"
		}
		fragAt[fi] = add(DEl{K: "box", C: "si-dg-frag", R: 3}, DState{X: x0, Y: f.top, W: x1 - x0, H: f.bot - f.top, O: 1, T: label})
		for _, ei := range f.elses {
			it := items[ei]
			t := ""
			if c := strings.TrimSpace(it.text); c != "" {
				t = "[" + c + "]"
			}
			elseAt = append(elseAt, add(DEl{K: "line", C: "si-dg-else", D: fmt.Sprintf("M0 0H%g", x1-x0), TX: 8, TY: 13}, DState{X: x0, Y: it.y, O: 1, P: 1, T: t}))
			elseItem = append(elseItem, ei)
		}
	}
	iconAt := map[int]int{}
	for i := range parts { // in party order: the same page every time
		k, ok := icon[i]
		if !ok {
			continue
		}
		y0 := top
		if created[i] {
			y0 = firstMsg[i] - sHeadH/2 - 30
		}
		iconAt[i] = add(DEl{K: "shape", C: "si-dg-picon is-" + k, D: seqIcon[k]}, DState{X: px(i) - 12, Y: y0, O: 1})
	}
	headAt := len(d.Els)
	for i, p := range parts {
		y0 := headY
		if created[i] {
			y0 = firstMsg[i] - sHeadH/2
		}
		add(DEl{K: "box", C: "si-dg-actor", R: 8}, DState{X: px(i) - headW/2, Y: y0, W: headW, H: sHeadH, O: 1, T: p})
	}
	msgAt := make([]int, len(steps))
	for k, ii := range steps {
		m := items[ii]
		a, b := px(m.from), px(m.to)
		text := m.text
		if numbers && m.kind == "msg" {
			text = fmt.Sprintf("%d. %s", m.num, text)
		}
		switch {
		case m.kind == "note":
			w := min(colW*.9, 260)
			msgAt[k] = add(DEl{K: "box", C: "si-dg-note", R: 4}, DState{X: a - w/2, Y: m.y - 16, W: w, H: 28, T: text})
		case m.kind == "destroy":
			msgAt[k] = add(DEl{K: "line", C: "si-dg-destroy", D: "M-9 -9L9 9M9 -9L-9 9"}, DState{X: a, Y: m.y, T: ""})
		case m.from == m.to:
			msgAt[k] = add(DEl{K: "line", C: "si-dg-msg is-self", D: "M0 0h46v18h-46M9 13l-9 5l9 5", TX: 54, TY: 9}, DState{X: a + 5, Y: m.y - 6, T: text, U: m.badge})
		default:
			// start and end at an activation bar's edge
			if x, ok := barAt(m.from, m.y); ok {
				a = x + 5*math.Copysign(1, b-a)
			}
			if x, ok := barAt(m.to, m.y); ok {
				b = x - 5*math.Copysign(1, b-a)
			}
			if created[m.to] && firstMsg[m.to] == m.y { // to a head made here: stop at the head
				b -= math.Copysign(headW/2, b-a)
			}
			L := b - a
			s := math.Copysign(1, L)
			path := fmt.Sprintf("M0 0H%g M%g -5L%g 0L%g 5", L, L-9*s, L, L-9*s)
			cls := "si-dg-msg"
			switch {
			case m.reply:
				cls += " is-reply"
			case m.async:
				cls += " is-async"
			default: // a call: a filled head
				path += "Z"
				cls += " is-call"
			}
			msgAt[k] = add(DEl{K: "line", C: cls, D: path, TX: L / 2, TY: -9}, DState{X: a, Y: m.y, T: text, U: m.badge})
		}
		label := text
		if label == "" {
			label = parts[m.from] + " → " + parts[m.to]
			if m.kind == "destroy" {
				label = parts[m.from] + " ends"
			}
		}
		d.Steps = append(d.Steps, label)
	}
	if d.Title != "" {
		add(DEl{K: "text", C: "si-dg-title"}, DState{X: sPad, Y: sPad + 8, O: 1, T: strings.ToUpper(d.Title)})
	}
	// a fragment and an else line appear with their first step
	firstStep := func(from int) int {
		for i := from; i < len(items); i++ {
			if k := items[i].kind; k == "msg" || k == "note" || k == "destroy" {
				return items[i].step
			}
		}
		return len(steps)
	}
	// state k: the first k steps shown, the parties of the k-th lit
	for k := 0; k <= len(steps); k++ {
		st := dsCopy(st0)
		for j := range steps {
			st[msgAt[j]].O, st[msgAt[j]].P = 0, 0
			if j < k {
				st[msgAt[j]].O, st[msgAt[j]].P = 1, 1
			}
		}
		for fi, f := range frags {
			if firstStep(f.open) >= k {
				st[fragAt[fi]].O = 0
			}
		}
		for j, ei := range elseItem {
			if firstStep(ei) >= k {
				st[elseAt[j]].O, st[elseAt[j]].P = 0, 0
			}
		}
		for bi, b := range bars {
			c, r := items[b.from].step, items[b.to].step
			switch {
			case c >= k:
				st[barEl[bi]].O, st[barEl[bi]].H = 0, 0
			case r >= k: // open: down to the newest step
				st[barEl[bi]].H = items[steps[k-1]].y - items[b.from].y + 8
			}
		}
		for p := range created {
			if k == 0 || items[steps[k-1]].y < firstMsg[p] { // made by its first message
				st[headAt+p].O, st[lifeAt[p]].P = 0, 0
				if i, ok := iconAt[p]; ok {
					st[i].O = 0
				}
			}
		}
		if k > 0 {
			m := items[steps[k-1]]
			st[headAt+m.from].C = "is-on"
			st[headAt+m.to].C = "is-on"
			st[msgAt[k-1]].C = "is-on"
		}
		d.States = append(d.States, st)
	}
	d.In = dsCopy(d.States[0])
	for i := range parts {
		d.In[headAt+i].O, d.In[headAt+i].Y = 0, d.In[headAt+i].Y-10
		d.In[lifeAt[i]].P = 0
	}
	for _, i := range iconAt {
		d.In[i].O = 0
	}
	return d, probs
}
