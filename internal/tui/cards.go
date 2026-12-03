package tui

import (
	"crypto/sha256"
	hexenc "encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/home"
)

// Flash cards in the terminal (RULES §41): on a slide a ```flashcard fence
// or <!-- flashcard: file#N --> is a box per card whose turn (and each
// cloze gap) is a build step; `si play cards.md --terminal` studies a flash
// card page: one card at a time, Space turns, 1-4 rate it on the same
// SM-2-like schedule as the page, kept in ~/.si/cards/.

var cardMarkRE = strings.NewReplacer("==", "**")

// step counts one build step and says whether it is shown.
func (r *textRenderer) step() bool {
	r.steps++
	r.stepOps = append(r.stepOps, "")
	return r.steps <= r.k
}

// flashcardFence draws a fence's cards on a slide.
func (r *textRenderer) flashcardFence(code string, attrs map[string]string) []string {
	_, cards, _ := deck.ParseCards(code)
	if g := deck.SplitGuess(attrs["guess"]); len(cards) == 1 && len(g) > 1 {
		cards[0].Guess = g
	}
	return r.cardList(cards)
}

// flashcardRef draws <!-- flashcard: cards.md#3 --> (#2-4, #1,3, or all).
func (r *textRenderer) flashcardRef(val string) []string {
	file, sel, _ := strings.Cut(strings.TrimSpace(val), "#")
	p := file
	if !filepath.IsAbs(p) {
		p = filepath.Join(r.dir, file)
	}
	src, err := os.ReadFile(p)
	if err != nil {
		return r.placeholder("◆ flash card: "+file, []string{err.Error()})
	}
	_, all, _ := deck.ParseCards(string(src))
	var cards []deck.Card
	if sel == "" {
		cards = all
	}
	for _, part := range strings.Split(sel, ",") {
		a, z, rng := strings.Cut(strings.TrimSpace(part), "-")
		i, err1 := strconv.Atoi(a)
		j := i
		if rng {
			j, _ = strconv.Atoi(z)
		}
		if err1 == nil && i >= 1 && j >= i && j <= len(all) {
			cards = append(cards, all[i-1:j]...)
		}
	}
	return r.cardList(cards)
}

func (r *textRenderer) cardList(cards []deck.Card) []string {
	var out []string
	w := min(r.w, 72)
	for _, c := range cards {
		open := 0
		turned := false
		if c.Cloze {
			for g := 0; g < c.Gaps(); g++ {
				if r.step() {
					open++
				}
			}
		} else {
			turned = r.step()
		}
		out = append(out, r.card(c, turned, open, w)...)
		for _, g := range c.Guess {
			if !turned {
				out = append(out, r.st().Foreground(r.pal.Muted).Render("  ○ "+g))
			}
		}
	}
	return out
}

// card is one card in a box w wide: its tag over the front, or the back.
func (r *textRenderer) card(c deck.Card, turned bool, open, w int) []string {
	sub := &textRenderer{pal: r.pal, dir: r.dir, w: w - 4, maxH: r.maxH, noPics: true}
	tag, md := firstNonEmpty(c.Tag, "Question"), c.Front
	switch {
	case c.Cloze:
		tag = firstNonEmpty(c.Tag, "Fill the gaps")
		n := 0
		md = deck.GapRE.ReplaceAllStringFunc(c.Front, func(m string) string {
			n++
			if n <= open {
				return "**" + deck.GapRE.FindStringSubmatch(m)[1] + "**"
			}
			return "▁▁▁▁▁"
		})
	case turned:
		tag, md = "Answer", c.Back
	}
	var lines []string
	for i, b := range sub.body(cardMarkRE.Replace(md)) {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, b.lines...)
	}
	border := r.pal.Line
	if turned || (c.Cloze && open == c.Gaps()) {
		border = r.pal.Accent
	}
	return r.box(strings.ToUpper(tag), lines, w-4, border)
}

// ---------- the study model: si play cards.md --terminal ----------

type sched struct {
	N int     `json:"n"`
	I int     `json:"i"`
	E float64 `json:"e"`
	D int64   `json:"d"` // due, Unix milliseconds
}

type study struct {
	path, key string
	d         *deck.Deck
	pal       Palette
	cards     []deck.Card
	ids       []string
	st        map[string]*sched
	queue     []int
	now       int // index into cards, -1 when caught up
	turned    bool
	open      int
	today     int
	w, h      int
	help      bool
	clock     func() time.Time
}

func cardsOf(d *deck.Deck) []deck.Card {
	var body strings.Builder
	for _, s := range d.Slides {
		body.WriteString(s.Body + "\n")
	}
	_, cards, _ := deck.ParseCards(body.String())
	return cards
}

func newStudy(path string, d *deck.Deck, pal Palette, clock func() time.Time) *study {
	abs, _ := filepath.Abs(path)
	sum := sha256.Sum256([]byte(strings.TrimSuffix(abs, filepath.Ext(abs)) + "|" + d.Title()))
	m := &study{path: path, d: d, pal: pal, cards: cardsOf(d), st: map[string]*sched{}, now: -1, clock: clock,
		key: home.Path("cards/"+hexenc.EncodeToString(sum[:6])+".json", "")}
	for _, c := range m.cards {
		id := sha256.Sum256([]byte(c.Front))
		m.ids = append(m.ids, hexenc.EncodeToString(id[:5]))
	}
	if raw, err := os.ReadFile(m.key); err == nil {
		json.Unmarshal(raw, &m.st)
	}
	m.start(false)
	return m
}

func (m *study) ms() int64 { return m.clock().UnixMilli() }

func (m *study) start(all bool) {
	m.queue, m.today = nil, 0
	for i, id := range m.ids {
		if s := m.st[id]; all || s == nil || s.D <= m.ms() {
			m.queue = append(m.queue, i)
		}
	}
	if m.d.Meta.Shuffle == "on" {
		rand.Shuffle(len(m.queue), func(i, j int) { m.queue[i], m.queue[j] = m.queue[j], m.queue[i] })
	}
	m.next()
}

func (m *study) next() {
	m.turned, m.open, m.now = false, 0, -1
	if len(m.queue) > 0 {
		m.now, m.queue = m.queue[0], m.queue[1:]
	}
}

func (m *study) done() bool {
	if m.now < 0 {
		return false
	}
	if c := m.cards[m.now]; c.Cloze {
		return m.open >= c.Gaps()
	}
	return m.turned
}

func (m *study) turn() {
	if m.now < 0 {
		return
	}
	if c := m.cards[m.now]; c.Cloze {
		if m.open < c.Gaps() {
			m.open++
		} else {
			m.open = 0
		}
		return
	}
	m.turned = !m.turned
}

// grade is the page's schedule (web/flashcard.js): Again comes back three
// cards later; Hard, Good and Easy push the next time out by days.
func (m *study) grade(r int) {
	if !m.done() {
		return
	}
	id := m.ids[m.now]
	s := m.st[id]
	if s == nil {
		s = &sched{E: 2.5}
	}
	if r == 0 {
		s.N, s.I, s.E = 0, 0, math.Max(1.3, s.E-.2)
		at := min(3, len(m.queue))
		m.queue = append(m.queue[:at], append([]int{m.now}, m.queue[at:]...)...)
	} else {
		switch r {
		case 1:
			s.I, s.E = max(1, int(math.Round(float64(s.I)*1.2))), math.Max(1.3, s.E-.15)
		case 2:
			switch s.N {
			case 0:
				s.I = 1
			case 1:
				s.I = 3
			default:
				s.I = int(math.Round(float64(s.I) * s.E))
			}
		default:
			if s.N == 0 {
				s.I = 3
			} else {
				s.I = int(math.Round(float64(s.I) * s.E * 1.3))
			}
			s.E += .15
		}
		s.N++
		m.today++
	}
	s.D = m.ms() + int64(s.I)*864e5
	m.st[id] = s
	if raw, err := json.Marshal(m.st); err == nil {
		os.MkdirAll(filepath.Dir(m.key), 0o755)
		os.WriteFile(m.key, raw, 0o644)
	}
	m.next()
}

func (m *study) counts() (due, fresh int) {
	for _, id := range m.ids {
		if s := m.st[id]; s == nil {
			fresh++
		} else if s.D <= m.ms() {
			due++
		}
	}
	return
}

func (m *study) Init() tea.Cmd { return nil }

func (m *study) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if m.help {
			m.help = false
			return m, nil
		}
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "space", " ", "enter":
			m.turn()
		case "1", "2", "3", "4":
			m.grade(int(msg.String()[0] - '1'))
		case "a":
			if m.now < 0 {
				m.start(true)
			}
		case "s":
			rand.Shuffle(len(m.queue), func(i, j int) { m.queue[i], m.queue[j] = m.queue[j], m.queue[i] })
		case "?":
			m.help = true
		}
	}
	return m, nil
}

// render is the screen: the counts, the card, the rating keys.
func (m *study) render(w, h int) string {
	if w < 24 || h < 8 { // before the first window size (0×0), or a tiny pane
		w, h = max(w, 80), max(h, 24)
	}
	r := &textRenderer{pal: m.pal, dir: filepath.Dir(m.path), w: w, maxH: max(4, h-10), noPics: true}
	st := r.st()
	muted := st.Foreground(m.pal.Muted)
	due, fresh := m.counts()
	var out []string
	out = append(out, st.Bold(true).Render(m.d.Title()), muted.Render(fmt.Sprintf("%d due · %d new · %d done today · %d cards", due, fresh, m.today, len(m.cards))), "")
	cw := min(w-4, 76)
	if m.now < 0 {
		out = append(out, st.Foreground(m.pal.Accent).Bold(true).Render("All caught up"))
		next := int64(math.MaxInt64)
		for _, s := range m.st {
			next = min(next, s.D)
		}
		if next != math.MaxInt64 {
			days := max(1, int(math.Round(float64(next-m.ms())/864e5)))
			out = append(out, muted.Render(fmt.Sprintf("The next card is due in %d day%s.", days, map[bool]string{true: "", false: "s"}[days == 1])))
		}
		out = append(out, "", muted.Render("a study all of them again · q quit"))
	} else {
		c := m.cards[m.now]
		out = append(out, r.card(c, m.turned, m.open, cw+4)...)
		out = append(out, "")
		if m.done() {
			keys := []string{"1 Again", "2 Hard", "3 Good", "4 Easy"}
			for i, k := range keys {
				s := st
				if i == 0 {
					s = s.Foreground(m.pal.Crit)
				} else if i == 2 {
					s = s.Foreground(m.pal.Accent)
				}
				keys[i] = s.Render(k)
			}
			out = append(out, strings.Join(keys, "   "))
		} else {
			out = append(out, muted.Render("Space turns · s shuffle · ? keys · q quit"))
		}
	}
	if m.help {
		out = []string{st.Bold(true).Render("Keys"), "", "Space / Enter  turn the card (a cloze card: the next gap)", "1 2 3 4        Again, Hard, Good, Easy (once turned)",
			"s              shuffle the cards left", "a              study all of them again (when caught up)", "q / Esc        quit", "", muted.Render("any key closes this")}
	}
	pad := strings.Repeat(" ", max(0, (w-cw)/2))
	for i := range out {
		out[i] = pad + ansi.Truncate(out[i], w-len(pad), "…")
	}
	top := max(0, (h-len(out))/3)
	return strings.Repeat("\n", top) + strings.Join(out, "\n")
}

func (m *study) View() tea.View {
	v := tea.NewView(lipgloss.NewStyle().Width(m.w).Height(m.h).Render(m.render(m.w, m.h)))
	v.AltScreen = true
	v.BackgroundColor = m.pal.BG
	v.ForegroundColor = m.pal.FG
	v.WindowTitle = m.d.Title()
	return v
}

// Study studies a flash card page in the terminal.
func Study(path string, d *deck.Deck, opt Options) error {
	_, err := tea.NewProgram(newStudy(path, d, deckPalette(d, opt), time.Now)).Run()
	return err
}
