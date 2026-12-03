package render

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// Flash cards (RULES §41). A card is one element with two faces stacked in
// one grid cell, so it is as tall as its longer face; .is-turned (a page) or
// .is-visible (a slide, where the card carries data-step) turns it. A cloze
// card has one face whose {{gaps}} open one at a time: data-step on a slide,
// data-gap on a page. web/flashcard.css draws the looks; web/flashcard.js is
// the study page; web/deck/05-flashcard.js turns a card on a slide by
// clicking it.

var fcMarkRE = regexp.MustCompile(`==([^=\n]+)==`)
var lookRE = regexp.MustCompile(`(?m)^look:\s*(\w+)`)

// fcMark turns ==text== into <mark>, outside fences.
func fcMark(md string) string {
	lines := strings.Split(md, "\n")
	fence := ""
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:3]
			continue
		}
		lines[i] = fcMarkRE.ReplaceAllString(l, "<mark>$1</mark>")
	}
	return strings.Join(lines, "\n")
}

// cardHTML draws one card. look is the set's look (a card's own wins);
// sc != nil puts it on a slide: the turn (or each gap) is a build step.
func (dr *deckRenderer) cardHTML(c deck.Card, look string, sc *slideCtx, extra string) string {
	dr.flashcard = true
	if c.Look != "" {
		look = c.Look
	}
	if look == "" {
		look = "lined"
	}
	var b strings.Builder
	cls := "si-fc si-fc-" + look
	if c.Cloze {
		cls += " si-fc-cloze"
	}
	fmt.Fprintf(&b, `<div class="%s" data-look="%s"%s`, cls, look, extra)
	if c.Cloze {
		n := 0
		front := deck.GapRE.ReplaceAllStringFunc(c.Front, func(m string) string {
			n++
			attr := fmt.Sprintf(` data-gap="%d"`, n)
			if sc != nil {
				attr = fmt.Sprintf(` data-step="%d"`, sc.steps+n)
			}
			return `<span class="si-fc-gap"` + attr + `>` + deck.GapRE.FindStringSubmatch(m)[1] + `</span>`
		})
		if sc != nil {
			for i := 0; i < n; i++ {
				sc.ops = append(sc.ops, "")
			}
			sc.steps += n
		}
		b.WriteString(` tabindex="0" aria-label="Flash card: fill the gaps"><div class="si-fc-inner"><div class="si-fc-face si-fc-front">`)
		b.WriteString(fcTag(c.Tag, "Fill the gaps"))
		b.WriteString(`<div class="si-fc-q">` + dr.cardMD(front, sc) + `</div></div></div></div>`)
		return b.String()
	}
	if sc != nil {
		sc.steps++
		sc.ops = append(sc.ops, "")
		fmt.Fprintf(&b, ` data-step="%d"`, sc.steps)
	}
	b.WriteString(` tabindex="0" role="button" aria-label="Flash card: turn"><div class="si-fc-inner"><div class="si-fc-face si-fc-front">`)
	b.WriteString(fcTag(c.Tag, "Question"))
	b.WriteString(`<div class="si-fc-q">` + dr.cardMD(c.Front, sc) + `</div></div>`)
	b.WriteString(`<div class="si-fc-face si-fc-back">` + fcTag("", "Answer"))
	b.WriteString(`<div class="si-fc-a">` + dr.cardMD(fcMark(c.Back), sc) + `</div></div></div></div>`)
	return b.String()
}

// guessPoll is a card's guess=: a poll the room answers on their phones
// (si play --audience) before the turn; its bars show with the answer, on
// the same click (the card's step).
func (dr *deckRenderer) guessPoll(c deck.Card, sc *slideCtx) string {
	sum := sha256.Sum256([]byte(c.Front))
	p := dr.pollHTML("card-"+hex.EncodeToString(sum[:4])+" · "+strings.Join(c.Guess, " · "), sc, true)
	return strings.Replace(p, `>`, fmt.Sprintf(` data-hidden><span class="si-step si-poll-reveal" data-step="%d" hidden></span>`, sc.steps), 1)
}

var fcSVGRE = regexp.MustCompile(`^\s*<!--\s*svg:\s*(.+?)\s*-->\s*$`)

// cardMD is a card face's Markdown as HTML: a <!-- svg: file +words -->
// line is that canvas in that state (RULES §10), drawn from the card's
// file's folder; the rest is Markdown.
func (dr *deckRenderer) cardMD(md string, sc *slideCtx) string {
	if !strings.Contains(md, "svg:") {
		return dr.toHTML(md, nil)
	}
	dir := dr.fcDir
	if dir == "" && sc != nil && sc.s != nil {
		dir = sc.s.Dir
	}
	if dir == "" {
		dir = filepath.Dir(dr.d.Path)
	}
	csc := &slideCtx{s: &deck.Slide{Dir: dir}}
	if sc != nil {
		csc.s.File, csc.s.Line = sc.s.File, sc.s.Line
	}
	var b strings.Builder
	var run []string
	flush := func() {
		if len(run) > 0 {
			b.WriteString(dr.toHTML(strings.Join(run, "\n"), nil))
			run = nil
		}
	}
	fence := ""
	for _, l := range strings.Split(md, "\n") {
		t := strings.TrimSpace(l)
		if fence == "" && (strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")) {
			fence = t[:3]
		} else if fence != "" && strings.HasPrefix(t, fence) {
			fence = ""
		} else if m := fcSVGRE.FindStringSubmatch(l); m != nil && fence == "" {
			flush()
			b.WriteString(dr.canvas(m[1], csc).html)
			continue
		}
		run = append(run, l)
	}
	flush()
	return b.String()
}

func fcTag(tag, def string) string {
	if tag == "" {
		tag = def
	}
	return `<span class="si-fc-tag">` + html.EscapeString(tag) + `</span>`
}

// flashcardFence is a ```flashcard fence: on a slide each card with its
// button (the turn is a build step); in a document the cards turn on a
// click; with set (a flash card page) the study set.
func (dr *deckRenderer) flashcardFence(body string, attrs map[string]string, sc *slideCtx) string {
	intro, cards, probs := deck.ParseCards(body)
	for _, p := range probs {
		dr.problem(sc, "%s (line %d of the fence)", p.Msg, p.Line)
	}
	look := attrs["look"]
	if look != "" && !slices.Contains(deck.Looks, look) {
		dr.problem(sc, "flashcard: look=%s is not one of %s", look, strings.Join(deck.Looks, ", "))
		look = ""
	}
	if _, ok := attrs["set"]; ok && dr.doc {
		return dr.studySet(intro, cards, look)
	}
	var b strings.Builder
	if intro != "" {
		b.WriteString(dr.toHTML(intro, nil))
	}
	if g := attrs["guess"]; g != "" {
		if len(cards) != 1 {
			dr.problem(sc, "flashcard: guess= on the fence needs one card; give a card its own · guess= in its ## heading")
		} else if cards[0].Guess = deck.SplitGuess(g); len(cards[0].Guess) < 2 || len(cards[0].Guess) > 6 {
			dr.problem(sc, "flashcard: guess= takes 2 to 6 choices split by | (guess=\"Once|Twice|Never\")")
			cards[0].Guess = nil
		}
	}
	b.WriteString(dr.cardsHTML(cards, look, attrs["button"], sc))
	return b.String()
}

// cardsHTML draws cards outside a study set: on a slide, each with its
// button; in a document, a grid that turns on a click.
func (dr *deckRenderer) cardsHTML(cards []deck.Card, look, button string, sc *slideCtx) string {
	var b strings.Builder
	slide := sc != nil && !dr.doc
	if !slide {
		sc = nil
	}
	cls := "si-fcg"
	if slide && sc.s != nil && sc.s.Layout == "flashcard" {
		cls += " si-fc-full"
	}
	b.WriteString(`<div class="` + cls + `">`)
	for _, c := range cards {
		b.WriteString(`<figure class="si-fc-hold">`)
		b.WriteString(dr.cardHTML(c, look, sc, ""))
		if slide && !c.Cloze && len(c.Guess) > 0 {
			b.WriteString(dr.guessPoll(c, sc))
		}
		if slide && !c.Cloze && button != "off" {
			if button == "" {
				button = "Show answer"
			}
			b.WriteString(`<button type="button" class="si-fc-turn">` + html.EscapeString(button) + `</button>`)
		}
		b.WriteString(`</figure>`)
	}
	b.WriteString("</div>\n")
	return b.String()
}

// flashcardRef is <!-- flashcard: cards.md#3 -->: card 3 of that file
// (#2-4 or #1,3 for several; no # for all of them).
func (dr *deckRenderer) flashcardRef(val string, sc *slideCtx) string {
	file, sel, _ := strings.Cut(strings.TrimSpace(val), "#")
	dir := dr.curDir
	if sc != nil && sc.s != nil && sc.s.Dir != "" {
		dir = sc.s.Dir
	}
	if dir == "" {
		dir = filepath.Dir(dr.d.Path)
	}
	p := file
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, file)
	}
	src, err := os.ReadFile(p)
	if err != nil {
		dr.problem(sc, "flashcard: %s: %v", file, err)
		return ""
	}
	_, all, _ := deck.ParseCards(string(src)) // the front matter falls in the intro
	look := ""
	if lm := lookRE.FindStringSubmatch(string(src)); lm != nil {
		look = lm[1]
	}
	var cards []deck.Card
	if sel == "" {
		cards = all
	}
	for _, part := range strings.Split(sel, ",") {
		if part == "" {
			continue
		}
		a, z, rng := strings.Cut(part, "-")
		i, err1 := strconv.Atoi(strings.TrimSpace(a))
		j := i
		var err2 error
		if rng {
			j, err2 = strconv.Atoi(strings.TrimSpace(z))
		}
		if err1 != nil || err2 != nil || i < 1 || j < i || j > len(all) {
			dr.problem(sc, "flashcard: %s: no card %s (%d cards)", file, part, len(all))
			continue
		}
		cards = append(cards, all[i-1:j]...)
	}
	if len(cards) == 0 {
		return ""
	}
	defer func(prev string) { dr.fcDir = prev }(dr.fcDir)
	dr.fcDir = filepath.Dir(p) // a card's canvas is beside its own file
	return dr.cardsHTML(cards, look, "", sc)
}

// flashcardPage turns the body of a `type: flashcard` page into its intro
// (before the first ## card) and one study-set fence.
func flashcardPage(body string, m deck.Meta) string {
	info := "flashcard set"
	if m.Look != "" {
		info += " look=" + m.Look
	}
	lines := strings.Split(body, "\n")
	fence := ""
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:3]
			continue
		}
		if strings.HasPrefix(l, "## ") {
			return strings.Join(lines[:i], "\n") + "\n\n`````" + info + "\n" + strings.Join(lines[i:], "\n") + "\n`````\n"
		}
	}
	return body + "\n\n`````" + info + "\n`````\n"
}

// studySet is a flash card page's set: the study bar (counts, pomodoro,
// Study / Grid / Shuffle / Turn all), the cards (all of them: a grid until
// flashcard.js takes over, and when printed without it), the rating
// buttons, and the print sheets.
func (dr *deckRenderer) studySet(intro string, cards []deck.Card, look string) string {
	m := dr.d.Meta
	// the key: the file name without its extension (progress kept as .md or
	// .adoc) and the title, never the folder, so a build is the same anywhere
	base := filepath.Base(dr.d.Path)
	sum := sha256.Sum256([]byte(strings.TrimSuffix(base, filepath.Ext(base)) + "|" + dr.d.Title()))
	pomo := m.Pomodoro
	if pomo == "" {
		pomo = "25/5"
	}
	var b strings.Builder
	if intro != "" {
		b.WriteString(`<div class="si-fcs-intro">` + dr.toHTML(intro, nil) + `</div>`)
	}
	fmt.Fprintf(&b, `<section class="si-fcs" data-mode="grid" data-key="%s" data-pomodoro="%s"`, hex.EncodeToString(sum[:6]), html.EscapeString(pomo))
	if m.Shuffle == "on" {
		b.WriteString(` data-shuffle`)
	}
	if dr.opt.VoiceServer {
		b.WriteString(` data-voice-server`) // si play voices the cards at /_si/t2s
	}
	b.WriteString(` aria-label="Flash cards">`)
	b.WriteString(`<div class="si-fcs-top">`)
	b.WriteString(`<div class="si-fcs-counts" aria-live="polite"><span><b data-c="due">0</b> due</span><span><b data-c="new">0</b> new</span><span><b data-c="done">0</b> done today</span></div>`)
	if pomo != "off" {
		b.WriteString(`<div class="si-fcs-pomo" data-state="focus" hidden><svg viewBox="0 0 40 40" aria-hidden="true"><circle class="si-fcs-trk" cx="20" cy="20" r="16"/><circle class="si-fcs-prg" cx="20" cy="20" r="16" pathLength="100" stroke-dasharray="100" stroke-dashoffset="0"/></svg>` +
			`<span class="si-fcs-ptxt"><b class="si-fcs-time">25:00</b><small class="si-fcs-pmode">Focus</small></span><span class="si-fcs-ticks"><i></i><i></i><i></i><i></i></span>` +
			`<button type="button" data-fc="pomo">Start</button><button type="button" data-fc="skip" title="Skip to the next part">Skip</button></div>`)
	}
	b.WriteString(`<div class="si-fcs-tools" hidden><button type="button" data-fc="study">Study</button><button type="button" data-fc="grid">Grid</button><button type="button" data-fc="shuffle">Shuffle</button><button type="button" data-fc="all">Turn all</button><button type="button" data-fc="voice" aria-pressed="false" title="Read each side aloud (R)">Read aloud</button></div></div>`)
	b.WriteString(`<div class="si-fcs-bar" hidden><i></i></div>`)
	b.WriteString(`<div class="si-fcs-cards">`)
	for i, c := range cards {
		id := sha256.Sum256([]byte(c.Front))
		b.WriteString(dr.cardHTML(c, look, nil, fmt.Sprintf(` data-n="%d" data-id="%s"`, i+1, hex.EncodeToString(id[:5]))))
	}
	b.WriteString(`</div>`)
	b.WriteString(`<div class="si-fcs-rate" aria-disabled="true" hidden>` +
		`<button type="button" data-r="0">Again<small>1</small></button><button type="button" data-r="1">Hard<small>2</small></button>` +
		`<button type="button" data-r="2">Good<small>3</small></button><button type="button" data-r="3">Easy<small>4</small></button></div>`)
	b.WriteString(`<div class="si-fcs-done" hidden><b>All caught up</b><p class="si-fcs-next"></p><button type="button" data-fc="again">Study all of them again</button></div>`)
	b.WriteString(`<p class="si-fcs-keys" hidden>Space or a click turns · 1 Again · 2 Hard · 3 Good · 4 Easy · G grid · R read aloud</p>`)
	b.WriteString(`</section>`)
	b.WriteString(dr.printSheets(cards, look))
	return b.String()
}

// printSheets are the cards for double-sided printing: sheets of 8 (2 × 4),
// fronts, then backs with each row's two cards swapped so a back lands
// behind its front when the paper turns on its long edge.
func (dr *deckRenderer) printSheets(cards []deck.Card, look string) string {
	var b strings.Builder
	b.WriteString(`<div class="si-fcp" aria-hidden="true">`)
	face := func(c deck.Card, back bool) string {
		l := look
		if c.Look != "" {
			l = c.Look
		}
		if l == "" {
			l = "lined"
		}
		var md, tag string
		switch {
		case c.Cloze && back:
			md, tag = deck.GapRE.ReplaceAllString(c.Front, "<mark>$1</mark>"), "Answer"
		case c.Cloze:
			md, tag = deck.GapRE.ReplaceAllString(c.Front, `<span class="si-fc-gap">$1</span>`), firstNonEmpty(c.Tag, "Fill the gaps")
		case back:
			md, tag = fcMark(c.Back), "Answer"
		default:
			md, tag = c.Front, firstNonEmpty(c.Tag, "Question")
		}
		cls := "si-fc-q"
		side := "si-fc-front"
		if back {
			cls, side = "si-fc-a", "si-fc-back"
		}
		return `<div class="si-fcp-cell si-fc si-fc-` + l + `"><div class="si-fc-face ` + side + `">` + fcTag(tag, "") + `<div class="` + cls + `">` + dr.cardMD(md, nil) + `</div></div></div>`
	}
	for at := 0; at < len(cards); at += 8 {
		end := min(at+8, len(cards))
		page := cards[at:end]
		b.WriteString(`<div class="si-fcp-sheet">`)
		for _, c := range page {
			b.WriteString(face(c, false))
		}
		b.WriteString(`</div><div class="si-fcp-sheet si-fcp-backs">`)
		for r := 0; r < len(page); r += 2 {
			if r+1 < len(page) {
				b.WriteString(face(page[r+1], true))
			} else {
				b.WriteString(`<div class="si-fcp-cell"></div>`)
			}
			b.WriteString(face(page[r], true))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString("</div>\n")
	return b.String()
}
