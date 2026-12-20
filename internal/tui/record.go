package tui

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/felipeg48/simple-ideas/internal/meeting"
)

// si record: the terminal recorder. A header that says ● REC the whole time
// a part runs, the elapsed time in block digits, the microphone's level and
// its recent history, and the current folder's files beside a preview.
// Nothing records until the person presses enter on the consent card.

// RecordOptions configure si record.
type RecordOptions struct {
	Theme string
	// Play plays an audio file and returns a stop function; the done channel
	// closes when it ends by itself.
	Play func(file string) (stop func(), done <-chan struct{}, err error)
}

// Record runs the recorder until the person quits. It returns the session
// as it ended (Parts is 0 when nothing was recorded).
func Record(rec *meeting.Recorder, dir string, opt RecordOptions) (meeting.Session, error) {
	m := newRecordModel(rec, dir, opt)
	_, err := tea.NewProgram(m).Run()
	if rec.Recording() {
		rec.Stop()
	}
	return rec.Session(), err
}

type recordModel struct {
	rec      *meeting.Recorder
	opt      RecordOptions
	pal      Palette
	w, h     int
	started  bool
	stopped  bool
	hist     []float64 // level readings, newest last
	blink    bool
	cwd      string
	files    []os.DirEntry
	sel, top int
	focus    int  // 0 files, 1 live transcript, 2 preview
	follow   bool // the transcript pane sticks to its newest line
	tscroll  int
	overlay  string // note, quit
	input    lineInput
	noteAt   float64
	status   string
	playing  string
	stopPlay func()
	scroll   int
}

type recTick time.Time
type playDone struct{}

func newRecordModel(rec *meeting.Recorder, dir string, opt RecordOptions) *recordModel {
	m := &recordModel{rec: rec, opt: opt, pal: PaletteFor(opt.Theme, ""), cwd: dir, follow: true}
	m.readDir()
	return m
}

func (m *recordModel) Init() tea.Cmd { return m.tick() }

func (m *recordModel) tick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg { return recTick(t) })
}

func (m *recordModel) readDir() {
	es, _ := os.ReadDir(m.cwd)
	var keep []os.DirEntry
	for _, e := range es {
		if !strings.HasPrefix(e.Name(), ".") {
			keep = append(keep, e)
		}
	}
	sort.SliceStable(keep, func(i, j int) bool { return keep[i].IsDir() && !keep[j].IsDir() })
	m.files = keep
	m.sel = min(m.sel, len(m.files)) // row 0 is ".."
}

func (m *recordModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case recTick:
		if m.rec.Recording() {
			m.hist = append(m.hist, m.rec.Level())
		} else if m.started {
			m.hist = append(m.hist, -90)
		}
		if len(m.hist) > 400 {
			m.hist = m.hist[len(m.hist)-400:]
		}
		m.blink = time.Time(msg).UnixMilli()/500%2 == 0
		if time.Time(msg).UnixMilli()/100%20 == 0 {
			m.readDir() // new parts and notes show up
		}
		if e := m.rec.Err(); e != "" && !m.stopped && !m.rec.Recording() && m.started {
			m.status = "The microphone stopped: " + e
		}
		return m, m.tick()
	case playDone:
		m.playing, m.stopPlay = "", nil
		m.status = "Playback ended."
	case tea.KeyPressMsg:
		return m, m.key(msg)
	}
	return m, nil
}

func (m *recordModel) key(msg tea.KeyPressMsg) tea.Cmd {
	k := msg.String()
	switch m.overlay {
	case "note":
		switch k {
		case "esc":
			m.overlay = ""
		case "enter":
			if strings.TrimSpace(m.input.value) != "" {
				m.rec.MarkAt(m.noteAt, m.input.value)
				m.status = "Note saved at " + meeting.Clock(m.noteAt) + "."
			}
			m.overlay = ""
		default:
			if msg.Text != "" && !strings.HasPrefix(k, "ctrl+") && !strings.HasPrefix(k, "alt+") {
				m.input.insert(msg.Text)
			} else {
				m.input.key(msg)
			}
		}
		return nil
	case "quit":
		if k == "y" || k == "enter" {
			m.endPlay()
			m.rec.Stop()
			return tea.Quit
		}
		m.overlay = ""
		return nil
	}
	switch k {
	case "ctrl+c":
		m.endPlay()
		m.rec.Stop()
		return tea.Quit
	case "q": // not esc: a stray esc must never end a recording session
		if m.rec.Recording() {
			m.overlay = "quit"
			return nil
		}
		m.endPlay()
		return tea.Quit
	case "enter":
		if !m.started {
			return m.start()
		}
		if m.focus == 0 {
			m.open()
		}
	case "r": // record: start, resume after a pause, or more after a stop (a new part)
		if !m.rec.Recording() {
			return m.start()
		}
	case "space", " ":
		if !m.started {
			return m.start()
		}
		if m.rec.Recording() {
			m.rec.Pause()
			m.status = "Paused. Space resumes in a new part."
		} else {
			return m.start()
		}
	case "s":
		if m.started && !m.stopped {
			m.rec.Stop()
			m.stopped = true
			s := m.rec.Session()
			m.status = fmt.Sprintf("Stopped: %s in %d part(s), saved in %s.", meeting.Clock(s.Seconds), s.Parts, m.rec.Dir)
		}
	case "m":
		if m.started {
			mk := m.rec.MarkAt(m.rec.Elapsed().Seconds(), "")
			m.status = "Marked " + meeting.Clock(mk.At) + "."
		}
	case "n":
		if m.started {
			m.noteAt = m.rec.Elapsed().Seconds()
			m.overlay, m.input = "note", lineInput{prompt: "Note at " + meeting.Clock(m.noteAt) + " › "}
		}
	case "p":
		return m.play()
	case "tab":
		m.focus = (m.focus + 1) % 3
		if m.rec.Transcribe == nil && m.focus == 1 {
			m.focus = 2
		}
	case "up", "k":
		switch m.focus {
		case 0:
			m.sel, m.scroll = max(0, m.sel-1), 0
		case 1:
			m.follow, m.tscroll = false, max(0, m.tscroll-1)
		default:
			m.scroll = max(0, m.scroll-1)
		}
	case "down", "j":
		switch m.focus {
		case 0:
			m.sel, m.scroll = min(len(m.files), m.sel+1), 0
		case 1:
			m.tscroll++
		default:
			m.scroll++
		}
	case "f":
		m.follow = true
	case "backspace", "left", "h":
		m.cwd, m.sel = filepath.Dir(m.cwd), 0
		m.readDir()
	}
	return nil
}

func (m *recordModel) start() tea.Cmd {
	m.endPlay()
	if err := m.rec.Start(); err != nil {
		m.status = "Could not start ffmpeg: " + err.Error()
		return nil
	}
	m.started, m.stopped = true, false
	m.status = ""
	return nil
}

// open enters the selected folder ("..": the parent).
func (m *recordModel) open() {
	if m.sel == 0 {
		m.cwd, m.sel = filepath.Dir(m.cwd), 0
		m.readDir()
		return
	}
	if e := m.files[m.sel-1]; e.IsDir() {
		m.cwd, m.sel = filepath.Join(m.cwd, e.Name()), 0
		m.readDir()
	}
}

func (m *recordModel) selected() string {
	if m.sel == 0 || m.sel > len(m.files) {
		return ""
	}
	return filepath.Join(m.cwd, m.files[m.sel-1].Name())
}

func isAudio(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".ogg", ".opus", ".m4a", ".mp3", ".wav", ".webm", ".aac", ".flac":
		return true
	}
	return false
}

// play plays the selected audio file, else the last part; p again stops.
func (m *recordModel) play() tea.Cmd {
	if m.stopPlay != nil {
		m.endPlay()
		m.status = "Playback stopped."
		return nil
	}
	if m.opt.Play == nil {
		return nil
	}
	file := m.selected()
	if !isAudio(file) {
		s := m.rec.Session()
		if s.Parts == 0 {
			m.status = "Nothing recorded yet. Select an audio file to play it."
			return nil
		}
		file = filepath.Join(m.rec.Dir, meeting.PartName(s.Parts))
	}
	if m.rec.Recording() {
		m.rec.Pause() // the speakers would be recorded too
	}
	stop, done, err := m.opt.Play(file)
	if err != nil {
		m.status = "Cannot play: " + err.Error()
		return nil
	}
	m.playing, m.stopPlay = filepath.Base(file), stop
	m.status = "▶ Playing " + m.playing + " · p stops"
	return func() tea.Msg { <-done; return playDone{} }
}

func (m *recordModel) endPlay() {
	if m.stopPlay != nil {
		m.stopPlay()
		m.stopPlay, m.playing = nil, ""
	}
}

func (m *recordModel) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.BackgroundColor = m.pal.BG
	v.ForegroundColor = m.pal.FG
	v.WindowTitle = "si record"
	if m.rec.Recording() {
		v.WindowTitle = "● REC " + meeting.Clock(m.rec.Elapsed().Seconds()) + " · si record"
	}
	return v
}

func (m *recordModel) fg(c color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }

func (m *recordModel) render() string {
	if m.w < 60 || m.h < 18 {
		return "make the terminal at least 60×18"
	}
	st := lipgloss.NewStyle().Foreground(m.pal.FG)
	mu := st.Foreground(m.pal.Muted)
	s := m.rec.Session()

	// header: the state pill, the title, the folder
	var pill string
	switch {
	case m.rec.Recording():
		dot := "●"
		if !m.blink {
			dot = "○"
		}
		pill = lipgloss.NewStyle().Background(m.pal.Crit).Foreground(m.pal.BG).Bold(true).Render(" " + dot + " REC ")
	case m.stopped:
		pill = lipgloss.NewStyle().Background(m.pal.Muted).Foreground(m.pal.BG).Bold(true).Render(" ■ STOPPED ")
	case m.started:
		pill = lipgloss.NewStyle().Background(m.pal.Warn).Foreground(m.pal.BG).Bold(true).Render(" ❚❚ PAUSED ")
	default:
		pill = lipgloss.NewStyle().Background(m.pal.Accent).Foreground(m.pal.BG).Bold(true).Render(" ○ READY ")
	}
	title := s.Title
	if title == "" {
		title = "Untitled recording"
	}
	right := mu.Render(m.rec.Dir + " ")
	left := " " + pill + "  " + st.Bold(true).Render(title)
	gap := m.w - ansi.StringWidth(left) - ansi.StringWidth(right)
	header := left + strings.Repeat(" ", max(1, gap)) + right
	header = ansi.Truncate(header, m.w, "…")

	r := &textRenderer{pal: m.pal, w: m.w}
	var top []string
	if !m.started {
		top = m.consent(r)
	} else {
		top = m.meterPanel(r, s)
	}
	// files and preview fill the rest
	bodyH := m.h - 3 - len(top) // header, status line, key bar
	fw := min(40, max(26, m.w/3))
	files := m.filesPane(r, fw, bodyH)
	var prev []string
	if m.rec.Transcribe != nil {
		th := max(5, bodyH*3/5)
		prev = append(m.livePane(r, m.w-fw, th), m.previewPane(r, m.w-fw, bodyH-th)...)
	} else {
		prev = m.previewPane(r, m.w-fw, bodyH)
	}
	lines := []string{header}
	lines = append(lines, top...)
	for i := range files {
		lines = append(lines, files[i]+prev[i])
	}
	lines = append(lines, m.statusLine(), m.keyBar())
	out := strings.Join(lines, "\n")
	if m.overlay != "" {
		out = m.overlayOn(out)
	}
	return out
}

// consent is the card shown before anything records.
func (m *recordModel) consent(r *textRenderer) []string {
	st := lipgloss.NewStyle().Foreground(m.pal.FG)
	mu := st.Foreground(m.pal.Muted)
	ac := st.Foreground(m.pal.Accent).Bold(true)
	w := m.w - 4
	body := []string{
		ac.Render("Ready to record"),
		"",
		st.Render("Microphone  ") + mu.Render(m.rec.Device.Name),
		st.Render("Saves to    ") + mu.Render(m.rec.Dir),
		"",
		st.Render("Tell everyone who can be heard that this is being recorded."),
		mu.Render("Audio stays on this computer. Press r (or enter) to start."),
	}
	return r.box("si record", body, w, m.pal.Accent)
}

// meterPanel: the clock in block digits, the level bar and its history.
func (m *recordModel) meterPanel(r *textRenderer, s meeting.Session) []string {
	st := lipgloss.NewStyle().Foreground(m.pal.FG)
	mu := st.Foreground(m.pal.Muted)
	w := m.w - 4
	clock := meeting.Clock(m.rec.Elapsed().Seconds())
	cc := m.pal.FG
	if m.rec.Recording() {
		cc = m.pal.Crit
	} else if !m.stopped {
		cc = m.pal.Warn
	}
	digits := big(clock)
	cw := bigWidth(clock) + 3
	for i := range digits {
		digits[i] = st.Foreground(cc).Bold(true).Render(digits[i]) + strings.Repeat(" ", max(0, cw-ansi.StringWidth(digits[i])))
	}
	rw := max(10, w-cw)
	lvl := m.rec.Level()
	if !m.rec.Recording() {
		lvl = -90
	}
	db := fmt.Sprintf(" %4.0f dB", lvl)
	if lvl <= -90 {
		db = "   — dB"
	}
	right := []string{
		mu.Render("◉ ") + st.Render(ansi.Truncate(m.rec.Device.Name, rw-3, "…")),
		m.levelBar(lvl, rw-len(db)) + mu.Render(db),
		m.sparkline(rw),
	}
	notes := 0
	for _, mk := range s.Marks {
		if mk.Note != "" {
			notes++
		}
	}
	facts := fmt.Sprintf("parts %d · marks %d · notes %d", s.Parts, len(s.Marks)-notes, notes)
	if s.Language != "" {
		facts += " · " + s.Language
	}
	if m.playing != "" {
		facts += " · ▶ " + m.playing
	}
	body := make([]string, 3)
	for i := range body {
		body[i] = digits[i] + right[i]
	}
	body = append(body, mu.Render(facts))
	border := m.pal.Line
	if m.rec.Recording() {
		border = m.pal.Crit
	}
	return r.box("", body, w, border)
}

// levelBar maps -60..0 dB onto w cells: green, then amber, then red.
func (m *recordModel) levelBar(db float64, w int) string {
	w = max(4, w)
	n := int(math.Round((db + 60) / 60 * float64(w)))
	n = max(0, min(w, n))
	var b strings.Builder
	for i := 0; i < w; i++ {
		c := m.pal.OK
		at := float64(i)/float64(w)*60 - 60
		if at > -12 {
			c = m.pal.Warn
		}
		if at > -3 {
			c = m.pal.Crit
		}
		if i < n {
			b.WriteString(m.fg(c).Render("█"))
		} else {
			b.WriteString(m.fg(m.pal.Line).Render("░"))
		}
	}
	return b.String()
}

// sparkline is the level's recent history, newest on the right.
func (m *recordModel) sparkline(w int) string {
	ticks := []rune("▁▂▃▄▅▆▇█")
	h := m.hist
	if len(h) > w {
		h = h[len(h)-w:]
	}
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", w-len(h)))
	for _, v := range h {
		f := (v + 60) / 60
		if v <= -90 {
			b.WriteString(m.fg(m.pal.Line).Render("·"))
			continue
		}
		i := int(math.Round(max(0, min(1, f)) * float64(len(ticks)-1)))
		b.WriteString(m.fg(m.pal.Accent2).Render(string(ticks[i])))
	}
	return b.String()
}

func (m *recordModel) filesPane(r *textRenderer, w, h int) []string {
	st := lipgloss.NewStyle().Foreground(m.pal.FG)
	mu := st.Foreground(m.pal.Muted)
	view := h - 2
	if m.sel < m.top {
		m.top = m.sel
	}
	if m.sel >= m.top+view {
		m.top = m.sel - view + 1
	}
	var rows []string
	for i := m.top; i <= len(m.files) && len(rows) < view; i++ {
		name, icon, s := "..", "↰ ", mu
		if i > 0 {
			e := m.files[i-1]
			name, icon, s = e.Name(), "  ", st
			switch {
			case e.IsDir():
				icon, s = "▸ ", st.Foreground(m.pal.Accent)
				name += "/"
			case isAudio(name):
				icon = "♪ "
			case strings.HasSuffix(name, ".md"):
				icon = "¶ "
			}
			if filepath.Join(m.cwd, e.Name()) == m.rec.Dir {
				name += " ●"
			}
		}
		line := icon + ansi.Truncate(name, w-8, "…")
		if i == m.sel {
			bg := m.pal.Line
			if m.focus == 0 {
				bg = m.pal.HL
			}
			line = lipgloss.NewStyle().Background(bg).Foreground(m.pal.FG).Bold(true).Render(line + strings.Repeat(" ", max(0, w-4-ansi.StringWidth(line))))
		} else {
			line = s.Render(line)
		}
		rows = append(rows, line)
	}
	title := "Files · " + filepath.Base(m.cwd)
	return m.pane(r, title, rows, w, h, m.focus == 0)
}

func (m *recordModel) previewPane(r *textRenderer, w, h int) []string {
	mu := lipgloss.NewStyle().Foreground(m.pal.Muted)
	p := m.selected()
	var lines []string
	title := "Preview"
	switch {
	case p == "":
		lines = []string{mu.Render(m.cwd)}
	default:
		title = filepath.Base(p)
		st, err := os.Stat(p)
		switch {
		case err != nil:
			lines = []string{err.Error()}
		case st.IsDir():
			es, _ := os.ReadDir(p)
			for _, e := range es {
				n := e.Name()
				if e.IsDir() {
					n += "/"
				}
				lines = append(lines, n)
			}
			if len(es) == 0 {
				lines = []string{mu.Render("empty folder")}
			}
		case isAudio(p):
			lines = []string{fmt.Sprintf("audio · %.1f MB", float64(st.Size())/(1<<20)), "", mu.Render("p plays it, p again stops")}
		case st.Size() > 2<<20:
			lines = []string{fmt.Sprintf("%.1f MB", float64(st.Size())/(1<<20))}
		default:
			b, _ := os.ReadFile(p)
			if strings.ContainsRune(string(b[:min(len(b), 512)]), 0) {
				lines = []string{mu.Render(fmt.Sprintf("binary · %d bytes", len(b)))}
				break
			}
			for _, l := range strings.Split(strings.ReplaceAll(string(b), "\t", "    "), "\n") {
				lines = append(lines, l)
			}
		}
	}
	if m.scroll > 0 && m.scroll < len(lines) {
		lines = lines[m.scroll:]
	}
	return m.pane(r, title, lines, w, h, m.focus == 2)
}

// livePane is the live transcript: each 20-second piece appears a few
// seconds after it is recorded; it follows the newest line until the person
// scrolls up (f follows again).
func (m *recordModel) livePane(r *textRenderer, w, h int) []string {
	st := lipgloss.NewStyle().Foreground(m.pal.FG)
	mu := st.Foreground(m.pal.Muted)
	live, lerr := m.rec.Live()
	var lines []string
	tw := w - 4 - 8
	for _, l := range live {
		for i, part := range r.wrap(l.Text, tw) {
			at := "        "
			if i == 0 {
				at = st.Foreground(m.pal.Accent2).Render(fmt.Sprintf("%-7s ", meeting.Clock(l.At)))
			}
			lines = append(lines, at+st.Render(part))
		}
	}
	if len(lines) == 0 {
		msg := "Words appear here a few seconds after they are said."
		if !m.started {
			msg = "The live transcript starts with the recording."
		}
		lines = []string{mu.Render(msg)}
	}
	if lerr != "" {
		lines = append(lines, st.Foreground(m.pal.Warn).Render("transcriber: "+lerr))
	}
	inner := max(0, h-2)
	maxTop := max(0, len(lines)-inner)
	if m.follow {
		m.tscroll = maxTop
	}
	m.tscroll = min(m.tscroll, maxTop)
	if m.tscroll >= maxTop {
		m.follow = true
	}
	title := "Live transcript"
	if !m.follow {
		title += " · f follows"
	}
	return m.pane(r, title, lines[m.tscroll:], w, h, m.focus == 1)
}

func (m *recordModel) pane(r *textRenderer, title string, lines []string, w, h int, focused bool) []string {
	border := m.pal.Line
	if focused {
		border = m.pal.Accent
	}
	inner := max(0, h-2)
	if len(lines) > inner {
		lines = lines[:inner]
	}
	for len(lines) < inner {
		lines = append(lines, "")
	}
	for i, l := range lines {
		if ansi.StringWidth(l) > w-4 {
			lines[i] = ansi.Truncate(l, w-4, "…")
		}
	}
	return r.box(title, lines, w-4, border)
}

// statusLine is the last thing that happened (a mark, a stop, an error);
// the key bar stays below it.
func (m *recordModel) statusLine() string {
	if m.status == "" {
		return ""
	}
	return ansi.Truncate(" "+lipgloss.NewStyle().Foreground(m.pal.Accent2).Render(m.status), m.w, "…")
}

func (m *recordModel) keyBar() string {
	cap := lipgloss.NewStyle().Background(m.pal.Surface).Foreground(m.pal.FG).Bold(true)
	mu := lipgloss.NewStyle().Foreground(m.pal.Muted)
	var keys [][2]string
	switch {
	case !m.started:
		keys = [][2]string{{"r", "record"}, {"p", "play"}, {"tab", "pane"}, {"q", "quit"}}
	case m.stopped:
		keys = [][2]string{{"r", "record more"}, {"p", "play"}, {"tab", "pane"}, {"enter", "open"}, {"q", "quit"}}
	case m.rec.Recording():
		keys = [][2]string{{"space", "pause"}, {"s", "stop"}, {"m", "mark"}, {"n", "note"}, {"p", "play"}, {"tab", "pane"}, {"enter", "open"}, {"q", "quit"}}
	default: // paused
		keys = [][2]string{{"r", "resume"}, {"s", "stop"}, {"m", "mark"}, {"n", "note"}, {"p", "play"}, {"tab", "pane"}, {"enter", "open"}, {"q", "quit"}}
	}
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(" " + cap.Render(" "+k[0]+" ") + mu.Render(" "+k[1]))
	}
	return ansi.Truncate(b.String(), m.w, "…")
}

// overlayOn draws the note prompt or the quit question over the screen.
func (m *recordModel) overlayOn(screen string) string {
	r := &textRenderer{pal: m.pal, w: m.w}
	st := lipgloss.NewStyle().Foreground(m.pal.FG)
	var box []string
	bw := min(m.w-8, 64)
	switch m.overlay {
	case "note":
		v := m.input.value
		rs := []rune(v)
		c := m.input.cursor
		line := m.input.prompt + string(rs[:c]) + lipgloss.NewStyle().Reverse(true).Render(string(append(rs[c:min(len(rs), c+1)], ' ')[:1])) + string(rs[min(len(rs), c+1):])
		box = r.box("Note", []string{st.Render(line), "", lipgloss.NewStyle().Foreground(m.pal.Muted).Render("enter saves · esc cancels")}, bw, m.pal.Accent)
	case "quit":
		box = r.box("Quit", []string{st.Render("Stop recording and quit?"), "", lipgloss.NewStyle().Foreground(m.pal.Muted).Render("y stops and quits · any other key goes back")}, bw, m.pal.Crit)
	}
	lines := strings.Split(screen, "\n")
	top := max(0, (len(lines)-len(box))/2)
	left := max(0, (m.w-ansi.StringWidth(box[0]))/2)
	for i, b := range box {
		if top+i >= len(lines) {
			break
		}
		row := lines[top+i]
		lines[top+i] = ansi.Truncate(row, left, "") + strings.Repeat(" ", max(0, left-ansi.StringWidth(row))) + b + ansi.TruncateLeft(row, left+ansi.StringWidth(b), "")
	}
	return strings.Join(lines, "\n")
}
