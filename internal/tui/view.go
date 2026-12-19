package tui

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/tasks"
)

// si view <file>: a file in the terminal, like bat. An si file (a deck,
// article, guide page… with si's front matter) opens with a card of what it
// is; plain Markdown or AsciiDoc is a coloured page; other text is highlighted
// code; a picture is drawn. Links are followed: Tab picks one, Enter opens a
// local file in place (Backspace goes back) or, after a yes, a web address in
// the browser.

// ViewOptions are what the CLI hands the viewer.
type ViewOptions struct {
	Theme string           // overrides the file's theme for the colours
	Open  func(url string) // opens a web address in the browser
	SI    string           // the si program, for the card's keys (play, build)
}

// ViewText is the file rendered at width w, styled; the CLI strips the
// colour when stdout is not a terminal.
func ViewText(path string, w int, opt ViewOptions) (string, error) {
	pg := &viewPage{path: path, sel: -1, plain: true}
	err := pg.render(w, opt.Theme)
	if err != nil {
		return "", err
	}
	return strings.Join(pg.lines, "\n") + "\n", nil
}

// View runs the viewer on path.
func View(path string, opt ViewOptions) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	m := &viewer{opt: opt, w: 80, h: 24}
	if err := m.open(path, ""); err != nil {
		return err
	}
	_, err := tea.NewProgram(m).Run()
	return err
}

// ViewMarkdown shows generated help in memory, with the viewer's navigation
// and search but without file editing or build actions.
func ViewMarkdown(title, source string, opt ViewOptions) error {
	pg := &viewPage{path: title + ".md", source: source, sel: -1}
	if err := pg.render(viewWidth(80), opt.Theme); err != nil {
		return err
	}
	m := &viewer{opt: opt, w: 80, h: 24, pg: pg, help: true}
	_, err := tea.NewProgram(m).Run()
	return err
}

// ---------- a page ----------

type vlink struct {
	line int
	url  string
}

type viewPage struct {
	path   string
	source string     // generated Markdown; no file access or live reload
	si     *deck.Deck // the parsed si file, nil for anything else
	lines  []string
	links  []vlink
	mtime  time.Time
	top    int
	sel    int // the picked link, -1 for none
	raw    bool
	plain  bool           // plain text out: pictures by name
	mode   string         // "light" on a light terminal (its colours from the light palette), else ""
	heads  map[string]int // heading anchors -> their line
}

// viewWidth is the text width for a terminal w columns wide: room for the
// link gutter, and prose kept readable on a wide screen.
func viewWidth(w int) int { return max(20, min(w-3, 100)) }

func loadView(path string, w int, theme string) (*viewPage, error) {
	pg := &viewPage{path: path, sel: -1}
	return pg, pg.render(w, theme)
}

func (pg *viewPage) render(w int, theme string) error {
	var raw []byte
	if pg.source != "" {
		raw = []byte(pg.source)
	} else {
		st, err := os.Stat(pg.path)
		if err != nil {
			return err
		}
		pg.mtime = st.ModTime()
		if st.IsDir() {
			return fmt.Errorf("%s is a folder: si view opens one file", pg.path)
		}
		raw, err = os.ReadFile(pg.path)
		if err != nil {
			return err
		}
	}
	pal := PaletteFor(theme, pg.mode)
	r := &textRenderer{pal: pal, dir: filepath.Dir(pg.path), w: w, maxH: 20, k: 1 << 30, noPics: pg.plain}
	ext := strings.ToLower(filepath.Ext(pg.path))
	pg.si, pg.heads = nil, map[string]int{}
	switch {
	case isPicture(ext):
		pg.lines = r.image(filepath.Base(pg.path), "")
		if pg.plain {
			pg.lines = []string{filepath.Base(pg.path) + ": a picture"}
		}
	case !isText(raw):
		pg.lines = []string{r.st().Foreground(pal.Muted).Render(fmt.Sprintf("%s: a binary file, %d bytes", filepath.Base(pg.path), len(raw)))}
	case pg.raw || !isMarkdown(pg.path):
		pg.lines = r.code(string(raw), langOf(ext), map[string]string{"numbers": "", "title": filepath.Base(pg.path)})
	default:
		pg.lines = pg.markdown(string(raw), w, theme)
	}
	for _, f := range pg.watched() { // the newest of the file and what it includes
		if st, err := os.Stat(f); err == nil && st.ModTime().After(pg.mtime) {
			pg.mtime = st.ModTime()
		}
	}
	pg.links = findLinks(pg.lines)
	if pg.sel >= len(pg.links) {
		pg.sel = -1
	}
	return nil
}

// markdown renders a Markdown or AsciiDoc file: an si file as its card and
// its slides (or its page), anything else as one page.
func (pg *viewPage) markdown(src string, w int, theme string) []string {
	if isSIFile(src, isAdoc(pg.path)) {
		if d, err := parsePage(pg.path, filepath.Dir(pg.path)); err == nil {
			pg.si = d
			return siLines(d, w, theme, pg.plain, pg.heads)
		}
	}
	if isAdoc(pg.path) {
		src = deck.AdocToMarkdown(src)
	}
	r := &textRenderer{pal: PaletteFor(theme, pg.mode), dir: filepath.Dir(pg.path), w: w, maxH: 20, k: 1 << 30, noPics: pg.plain}
	return appendBlocks(nil, r.body(stripFrontMatter(src)), pg.heads)
}

// siKeys: front matter (or AsciiDoc header) keys that make a file si's
// rather than plain Markdown; a teleprompter script does too.
var (
	siKeys   = regexp.MustCompile(`(?m)^(type|theme|speakers):`)
	adocKeys = regexp.MustCompile(`(?m)^:(type|theme|speakers):`)
	siNotes  = regexp.MustCompile(`(?m)^(Notes|Points)(\[[^\]]*\])?:`)
)

// outsideFences is src without its fenced code (``` and ~~~, a closing fence
// as long as the opening one, so a ```` fence may hold ``` lines) and, in
// AsciiDoc, its ---- blocks.
func outsideFences(src string, adoc bool) string {
	var b strings.Builder
	open := ""
	for _, l := range strings.Split(src, "\n") {
		t := strings.TrimSpace(l)
		if open == "" {
			if f := fenceMark(t, adoc); f != "" {
				open = f
				continue
			}
			b.WriteString(l + "\n")
		} else if strings.HasPrefix(t, open) && strings.Trim(t, open[:1]) == "" {
			open = ""
		}
	}
	return b.String()
}

func fenceMark(t string, adoc bool) string {
	for _, c := range []string{"`", "~", "-"} {
		n := len(t) - len(strings.TrimLeft(t, c))
		if n >= 3 && (c != "-" || adoc && n == len(t) && n == 4) {
			return t[:n]
		}
	}
	return ""
}

// isSIFile: a file si reads as more than plain Markdown.
func isSIFile(src string, adoc bool) bool {
	if siNotes.MatchString(outsideFences(stripFrontMatter(src), adoc)) {
		return true
	}
	if adoc {
		return adocKeys.MatchString(src)
	}
	fm := strings.TrimSuffix(src, stripFrontMatter(src))
	return fm != "" && siKeys.MatchString(fm)
}

func blockLines(bs []blk) []string { return appendBlocks(nil, bs, nil) }

// appendBlocks adds the blocks to out, a blank line between them, and notes
// where each heading starts in heads (by its anchor).
func appendBlocks(out []string, bs []blk, heads map[string]int) []string {
	for i, b := range bs {
		if i > 0 {
			out = append(out, "")
		}
		if b.anchor != "" && heads != nil {
			a := b.anchor
			if !strings.HasPrefix(a, "#") {
				a = slug(ansi.Strip(a))
			} else {
				a = strings.ToLower(a[1:])
			}
			if _, dup := heads[a]; !dup {
				heads[a] = len(out)
			}
		}
		out = append(out, b.lines...)
	}
	return out
}

// siLines: the card, then every slide with its script, or the page.
func siLines(d *deck.Deck, w int, theme string, plain bool, heads map[string]int) []string {
	pal := deckPalette(d, Options{Theme: theme})
	st := lipgloss.NewStyle().Foreground(pal.FG)
	mu := st.Foreground(pal.Muted)
	out := siCard(d, w, pal)
	for i, s := range d.Slides {
		r := &textRenderer{pal: pal, dir: s.Dir, w: w, maxH: 20, k: 1 << 30, noPics: plain}
		out = append(out, "")
		if d.IsMindmap() {
			out = append(out, r.mindmap(s.Body)...)
			continue
		}
		if t := slug(ansi.Strip(stripMarks(s.Title))); t != "" {
			if _, dup := heads[t]; !dup {
				heads[t] = len(out)
			}
		}
		if !d.IsDoc() {
			head := fmt.Sprintf("── %d ", i+1)
			if t := stripMarks(s.Title); t != "" {
				head += "· " + t + " "
			}
			out = append(out, st.Foreground(pal.Accent).Render(head+strings.Repeat("─", max(0, w-ansi.StringWidth(head)))), "")
		} else if i > 0 && s.Title != "" {
			out = append(out, st.Bold(true).Foreground(pal.Accent2).Render(stripMarks(s.Title)), "")
		}
		out = appendBlocks(out, r.body(s.Body), heads)
		for _, part := range []struct{ label, md string }{{"Notes", s.Notes}, {"Points", s.Points}} {
			if strings.TrimSpace(part.md) == "" {
				continue
			}
			nr := &textRenderer{pal: pal, w: w - 2, k: 1 << 30}
			out = append(out, "", mu.Render("│ "+part.label))
			for _, l := range blockLines(nr.body(part.md)) {
				out = append(out, mu.Render("│ ")+l)
			}
		}
	}
	return out
}

// siCard is what the file is: its kind, title, theme, size and problems.
func siCard(d *deck.Deck, w int, pal Palette) []string {
	st := lipgloss.NewStyle().Foreground(pal.FG)
	mu := st.Foreground(pal.Muted)
	kind := d.Meta.Type
	if kind == "" {
		kind = "deck"
	}
	var rows [][2]string
	add := func(k, v string) {
		if v != "" {
			rows = append(rows, [2]string{k, v})
		}
	}
	add("title", stripMarks(d.Title()))
	add("type", kind)
	add("theme", d.Meta.Theme)
	if d.Meta.Description != "" {
		add("about", d.Meta.Description)
	}
	if !d.IsDoc() {
		add("slides", fmt.Sprintf("%d · %s min", len(d.Slides), strconv.FormatFloat(d.Minutes(), 'f', -1, 64)))
	}
	add("speakers", d.Meta.Speakers)
	if d.Meta.Type == "task" {
		if raw, err := os.ReadFile(d.Path); err == nil {
			f := tasks.Parse(string(raw))
			add("tasks", tasks.Count(f.Tasks, time.Now().Format(tasks.DateFmt)).Summary())
			add("projects", strconv.Itoa(len(f.Projects)))
		}
	}
	if d.Meta.Type == "flashcard" {
		if raw, err := os.ReadFile(d.Path); err == nil {
			_, cards, _ := deck.ParseCards(string(raw))
			cloze := 0
			for _, c := range cards {
				if c.Cloze {
					cloze++
				}
			}
			n := plural(len(cards), "card")
			if cloze > 0 {
				n += fmt.Sprintf(" · %d fill the gaps", cloze)
			}
			add("cards", n)
			look := d.Meta.Look
			if look == "" {
				look = "lined"
			}
			add("look", look)
		}
	}
	if n := len(d.Includes); n > 0 {
		add("includes", plural(n, "file"))
	}
	switch n := len(d.Problems); {
	case n > 0:
		add("problems", plural(n, "problem")+": "+d.Problems[0].Msg)
	case len(d.Warnings) > 0:
		add("problems", plural(len(d.Warnings), "warning")+": "+d.Warnings[0].Msg)
	default:
		add("problems", "none found while reading (si check looks deeper)")
	}
	keys := "B build"
	if !d.IsDoc() {
		keys = "s slides here · p play in the browser · " + keys
	}
	add("keys", keys)
	var body []string
	for _, r := range rows {
		v := st.Render(r[1])
		if r[0] == "problems" && len(d.Problems) > 0 {
			v = st.Foreground(pal.Accent).Render(r[1])
		}
		for j, l := range strings.Split(ansi.Wrap(v, max(10, w-16), ""), "\n") {
			k := ""
			if j == 0 {
				k = r[0]
			}
			body = append(body, mu.Render(padRight(k, 10))+l)
		}
	}
	return (&textRenderer{pal: pal, w: w}).box("si "+kind, body, w-4, pal.Accent)
}

func plural(n int, s string) string {
	if n == 1 {
		return "1 " + s
	}
	return strconv.Itoa(n) + " " + s + "s"
}

func padRight(s string, n int) string { return s + strings.Repeat(" ", max(0, n-len(s))) }

func stripFrontMatter(src string) string {
	if !strings.HasPrefix(src, "---\n") && !strings.HasPrefix(src, "---\r\n") {
		return src
	}
	rest := src[strings.Index(src, "\n")+1:]
	for i := 0; i < len(rest); {
		j := strings.IndexByte(rest[i:], '\n')
		line := rest[i:]
		if j >= 0 {
			line = rest[i : i+j]
		}
		if strings.TrimRight(line, "\r") == "---" {
			if j < 0 {
				return ""
			}
			return rest[i+j+1:]
		}
		if j < 0 {
			break
		}
		i += j + 1
	}
	return src
}

func isAdoc(p string) bool {
	e := strings.ToLower(filepath.Ext(p))
	return e == ".adoc" || e == ".asciidoc"
}

func isPicture(ext string) bool {
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif":
		return true
	}
	return false
}

// isText: no NUL byte in the first 8 KB.
func isText(b []byte) bool { return strings.IndexByte(string(b[:min(len(b), 8192)]), 0) < 0 }

func langOf(ext string) string {
	l := strings.TrimPrefix(ext, ".")
	switch l {
	case "md":
		return "markdown"
	case "yml":
		return "yaml"
	}
	return l
}

// osc8 finds a hyperlink's start: ESC ] 8 ; params ; URL ST.
var osc8 = regexp.MustCompile("\x1b\\]8;[^;\x1b\x07]*;([^\x1b\x07]+)(?:\x1b\\\\|\x07)")

// findLinks lists the links in rendered lines, in order; a link wrapped onto
// the next line counts once.
func findLinks(lines []string) []vlink {
	var out []vlink
	for i, l := range lines {
		for _, m := range osc8.FindAllStringSubmatch(l, -1) {
			if n := len(out); n > 0 && out[n-1].url == m[1] && out[n-1].line == i-1 && wrappedOn(lines[i-1], l, m[1]) {
				continue
			}
			if n := len(out); n > 0 && out[n-1].url == m[1] && out[n-1].line == i {
				continue
			}
			out = append(out, vlink{i, m[1]})
		}
	}
	return out
}

// wrappedOn: the link ends the previous line and starts this one.
func wrappedOn(prev, cur, u string) bool {
	last := osc8.FindAllStringSubmatchIndex(prev, -1)
	first := osc8.FindStringSubmatchIndex(cur)
	if len(last) == 0 || first == nil {
		return false
	}
	return prev[last[len(last)-1][2]:last[len(last)-1][3]] == u && strings.TrimSpace(ansi.Strip(cur[:first[0]])) == ""
}

// slug is a heading's anchor the way GitHub and si make it.
func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}

// ---------- the program ----------

type viewer struct {
	opt     ViewOptions
	help    bool // generated content: no edit or raw-source keys
	w, h    int
	pg      *viewPage
	back    []*viewPage
	status  string
	ask     string // a web address waiting for y/n
	typing  bool   // the / search box is open
	query   string
	lastHit int
}

type viewTick time.Time
type viewDone struct{ msg string }

func (m *viewer) open(path, anchor string) error {
	pg := &viewPage{path: path, sel: -1}
	if m.pg != nil { // a followed link keeps the terminal's light or dark
		pg.mode = m.pg.mode
	}
	if err := pg.render(viewWidth(m.w), m.opt.Theme); err != nil {
		return err
	}
	m.pg = pg
	if anchor != "" {
		m.jumpTo(anchor)
	}
	return nil
}

func (m *viewer) jumpTo(anchor string) {
	if l, ok := m.pg.heads[strings.ToLower(anchor)]; ok {
		m.pg.top = l
		return
	}
	m.status = "no heading #" + anchor
}

func (m *viewer) Init() tea.Cmd {
	return tea.Batch(tea.Tick(time.Second, func(t time.Time) tea.Msg { return viewTick(t) }), tea.RequestBackgroundColor)
}

func (m *viewer) bodyH() int { return max(1, m.h-2) }

func (m *viewer) clamp() {
	m.pg.top = max(0, min(m.pg.top, len(m.pg.lines)-m.bodyH()))
}

func (m *viewer) rerender() {
	if err := m.pg.render(viewWidth(m.w), m.opt.Theme); err != nil {
		m.status = err.Error()
	}
	m.clamp()
}

func (m *viewer) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.rerender()
	case tea.BackgroundColorMsg: // a light terminal: dark text, not the dark palette's pale grey
		if mode := map[bool]string{true: "", false: "light"}[msg.IsDark()]; mode != m.pg.mode {
			m.pg.mode = mode
			m.rerender()
		}
	case viewTick: // live reload: the file (and what it includes) changed
		if m.changed() {
			m.rerender()
			m.status = "reloaded"
		}
		return m, m.Init()
	case viewDone:
		m.status = msg.msg
		m.rerender()
	case tea.KeyPressMsg:
		return m, m.key(msg.String())
	}
	return m, nil
}

func (pg *viewPage) watched() []string {
	files := []string{pg.path}
	if pg.si != nil {
		files = append(files, pg.si.Includes...)
	}
	return files
}

func (m *viewer) changed() bool {
	if m.pg.source != "" {
		return false
	}
	for _, f := range m.pg.watched() {
		if st, err := os.Stat(f); err == nil && st.ModTime().After(m.pg.mtime) {
			return true
		}
	}
	return false
}

func (m *viewer) key(k string) tea.Cmd {
	if m.ask != "" { // y opens the web address, anything else keeps you here
		u := m.ask
		m.ask = ""
		if k == "y" || k == "Y" || k == "enter" {
			if m.opt.Open != nil {
				m.opt.Open(u)
			}
			m.status = "opened " + u
		} else {
			m.status = ""
		}
		return nil
	}
	if m.typing {
		switch k {
		case "enter":
			m.typing = false
			m.lastHit = m.pg.top - 1
			m.find(1)
		case "esc", "ctrl+c":
			m.typing, m.query = false, ""
		case "backspace":
			if m.query != "" {
				_, n := utf8.DecodeLastRuneInString(m.query)
				m.query = m.query[:len(m.query)-n]
			}
		case "space":
			m.query += " "
		default:
			if utf8.RuneCountInString(k) == 1 {
				m.query += k
			}
		}
		return nil
	}
	m.status = ""
	pg := m.pg
	switch k {
	case "q", "ctrl+c", "esc":
		return tea.Quit
	case "j", "down":
		pg.top++
	case "k", "up":
		pg.top--
	case "space", "pgdown", "f", "ctrl+d":
		pg.top += m.bodyH() - 1
	case "b", "pgup", "ctrl+u":
		pg.top -= m.bodyH() - 1
	case "B":
		if pg.si != nil {
			return m.build()
		}
	case "g", "home":
		pg.top = 0
	case "G", "end":
		pg.top = len(pg.lines)
	case "/":
		m.typing, m.query = true, ""
	case "n":
		m.find(1)
	case "N":
		m.find(-1)
	case "tab", "shift+tab":
		m.pick(k == "tab")
	case "enter":
		if pg.sel >= 0 {
			return m.follow(pg.links[pg.sel].url)
		}
	case "backspace", "left", "h":
		if n := len(m.back); n > 0 {
			m.pg, m.back = m.back[n-1], m.back[:n-1]
			m.rerender()
		}
	case "r":
		if m.help {
			break
		}
		pg.raw = !pg.raw
		pg.top = 0
		m.rerender()
	case "e":
		if m.help {
			break
		}
		return m.edit()
	case "s", "p":
		if pg.si != nil && !pg.si.IsDoc() && m.opt.SI != "" {
			args := []string{"play", pg.path}
			if k == "s" {
				args = []string{"play", "--terminal", pg.path}
			}
			return tea.ExecProcess(exec.Command(m.opt.SI, args...), func(err error) tea.Msg { return viewDone{} })
		}
	}
	m.clamp()
	return nil
}

func (m *viewer) find(dir int) {
	if m.query == "" {
		return
	}
	q := strings.ToLower(m.query)
	n := len(m.pg.lines)
	for i := 1; i <= n; i++ {
		j := ((m.lastHit+dir*i)%n + n) % n
		if strings.Contains(strings.ToLower(ansi.Strip(m.pg.lines[j])), q) {
			m.lastHit, m.pg.top = j, max(0, j-2)
			m.clamp()
			return
		}
	}
	m.status = "not found: " + m.query
}

// pick moves to the next (or previous) link, starting from the screen.
func (m *viewer) pick(next bool) {
	pg := m.pg
	if len(pg.links) == 0 {
		m.status = "no links on this page"
		return
	}
	switch {
	case pg.sel < 0 || !m.onScreen(pg.links[pg.sel].line):
		pg.sel = -1
		for i, l := range pg.links {
			if l.line >= pg.top {
				pg.sel = i
				break
			}
		}
		if pg.sel < 0 {
			pg.sel = 0
		}
	case next:
		pg.sel = (pg.sel + 1) % len(pg.links)
	default:
		pg.sel = (pg.sel - 1 + len(pg.links)) % len(pg.links)
	}
	if l := pg.links[pg.sel].line; !m.onScreen(l) {
		pg.top = max(0, l-m.bodyH()/3)
	}
}

func (m *viewer) onScreen(line int) bool { return line >= m.pg.top && line < m.pg.top+m.bodyH() }

// follow opens a link: a heading here, a file beside this one, or (after a
// yes) a web address in the browser.
func (m *viewer) follow(link string) tea.Cmd {
	u, err := url.Parse(link)
	if err == nil && u.Scheme != "" && u.Scheme != "file" {
		m.ask = link
		return nil
	}
	path, anchor := link, ""
	if err == nil {
		path, anchor = u.Path, u.Fragment
	}
	if path == "" { // #heading on this page; Backspace comes back here
		here := *m.pg
		m.back = append(m.back, &here)
		m.jumpTo(anchor)
		m.clamp()
		return nil
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(m.pg.path), filepath.FromSlash(path))
	}
	prev := m.pg
	if err := m.open(path, anchor); err != nil {
		m.pg = prev
		m.status = "cannot open " + link + ": " + err.Error()
		return nil
	}
	m.back = append(m.back, prev)
	m.clamp()
	return nil
}

func (m *viewer) edit() tea.Cmd {
	editor := strings.Fields(os.Getenv("VISUAL"))
	if len(editor) == 0 {
		editor = strings.Fields(os.Getenv("EDITOR"))
	}
	if len(editor) == 0 {
		editor = []string{"vi"}
	}
	c := exec.Command(editor[0], append(editor[1:], m.pg.path)...)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		if err != nil {
			return viewDone{"editor: " + err.Error()}
		}
		return viewDone{}
	})
}

// build runs si build on an si file and says where the output went.
func (m *viewer) build() tea.Cmd {
	if m.opt.SI == "" {
		return nil
	}
	path := m.pg.path
	m.status = "building…"
	return func() tea.Msg {
		out, err := exec.Command(m.opt.SI, "build", path).CombinedOutput()
		lines := strings.Split(strings.TrimSpace(ansi.Strip(string(out))), "\n")
		msg := lines[len(lines)-1]
		if err != nil {
			msg = "build failed: " + msg
		}
		return viewDone{msg}
	}
}

func (m *viewer) View() tea.View {
	pg := m.pg
	pal := PaletteFor(m.opt.Theme, pg.mode)
	if pg.si != nil {
		pal = deckPalette(pg.si, Options{Theme: m.opt.Theme})
	}
	st := lipgloss.NewStyle().Foreground(pal.FG)
	mu := st.Foreground(pal.Muted)
	selLine := -1
	if pg.sel >= 0 {
		selLine = pg.links[pg.sel].line
	}
	var b strings.Builder
	name := pg.path
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, pg.path); err == nil && !strings.HasPrefix(rel, "..") {
			name = rel
		}
	}
	if m.help {
		name = strings.TrimSuffix(name, ".md")
	}
	pos := "all"
	if len(pg.lines) > m.bodyH() {
		pos = strconv.Itoa(min(100, (pg.top+m.bodyH())*100/len(pg.lines))) + "%"
	}
	head := " " + name
	if len(m.back) > 0 {
		head = " ‹ " + strconv.Itoa(len(m.back)) + " ·" + head
	}
	b.WriteString(st.Bold(true).Render(ansi.Truncate(head, m.w-8, "…")) + mu.Render("  "+pos) + "\n")
	for i := pg.top; i < pg.top+m.bodyH(); i++ {
		if i < len(pg.lines) {
			mark := "  "
			if i == selLine {
				mark = st.Foreground(pal.Accent).Bold(true).Render("▶ ")
			}
			b.WriteString(mark + ansi.Truncate(pg.lines[i], m.w-2, "…"))
		}
		b.WriteString("\n")
	}
	var foot string
	switch {
	case m.ask != "":
		foot = st.Foreground(pal.Accent).Render("Open " + m.ask + " in the browser? y/n")
	case m.typing:
		foot = st.Render("/" + m.query + "▏")
	case m.status != "":
		foot = st.Render(m.status)
	case pg.sel >= 0:
		foot = st.Foreground(pal.Accent).Render(pg.links[pg.sel].url) + mu.Render("  Enter open · Tab next")
	default:
		keys := "↑↓ space scroll · / search · Tab links · r source · e edit · q quit"
		if m.help {
			keys = "↑↓ space scroll · / search · n/N next/previous · Tab links · q quit"
		}
		if len(m.back) > 0 {
			keys = "⌫ back · " + keys
		}
		foot = mu.Render(keys)
	}
	b.WriteString(ansi.Truncate(foot, m.w, "…"))
	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}
