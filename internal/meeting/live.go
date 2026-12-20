package meeting

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// Live transcribes a recording the browser is still sending: File grows,
// Feed says how many seconds it holds, and every ChunkSeconds of audio the
// newest piece is cut out with ffmpeg and run through Transcribe. Used by
// the Studio's Record dialog and by Record in si play (the deck bar and the
// teleprompter).
type Live struct {
	File       string // the growing recording (WebM, MP4 or Ogg)
	Dir        string // where the pieces are cut (removed after each)
	FFmpeg     string
	Lang       string
	Out        string // when set, the lines so far are written here after every piece
	Transcribe func(wav, lang string) ([]byte, error)

	mu       sync.Mutex
	recorded float64 // seconds the browser has recorded (pauses left out)
	next     float64 // where the next piece starts
	final    bool
	busy     bool
	done     bool // final and every piece transcribed
	lines    []LiveLine
	err      string
}

// Feed records that the file now holds seconds of audio (final after the
// last chunk) and starts transcribing when a piece is ready.
func (l *Live) Feed(seconds float64, final bool) {
	l.mu.Lock()
	l.recorded = max(l.recorded, seconds)
	l.final = l.final || final
	start := !l.busy
	l.busy = true
	l.mu.Unlock()
	if start {
		go l.pump()
	}
}

// Lines returns the lines from index after on, how many there are in all,
// whether the last piece is done and the last error.
func (l *Live) Lines(after int) (lines []LiveLine, total int, done bool, err string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if after < len(l.lines) {
		lines = append(lines, l.lines[max(0, after):]...)
	}
	return lines, len(l.lines), l.done, l.err
}

// Text is the lines as "[m:ss] text", one per line ("" when none).
func (l *Live) Text() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var b strings.Builder
	for _, x := range l.lines {
		fmt.Fprintf(&b, "[%s] %s\n", Clock(x.At), x.Text)
	}
	return b.String()
}

// pump transcribes every whole piece, and the rest at the end.
// ponytail: each cut decodes the file from its start (a growing WebM has no
// index to seek by); fine for meetings of a few hours, keep a decoded WAV
// beside it if that ever gets slow.
func (l *Live) pump() {
	for {
		l.mu.Lock()
		from, ready := l.next, l.recorded-l.next >= ChunkSeconds
		last := l.final && l.recorded-l.next > 0.5
		if !ready && !last {
			l.busy = false
			l.done = l.final
			l.mu.Unlock()
			return
		}
		n := float64(ChunkSeconds)
		if !ready {
			n = l.recorded - l.next
		}
		l.next += n
		l.mu.Unlock()
		lines, err := l.piece(from, n)
		l.mu.Lock()
		l.lines = append(l.lines, lines...)
		if err != nil {
			l.err = err.Error()
		}
		l.mu.Unlock()
		if l.Out != "" && len(lines) > 0 {
			os.WriteFile(l.Out, []byte(l.Text()), 0o600)
		}
	}
}

func (l *Live) piece(from, n float64) ([]LiveLine, error) {
	if l.FFmpeg == "" {
		return nil, fmt.Errorf("the live transcript needs ffmpeg")
	}
	wav := filepath.Join(l.Dir, fmt.Sprintf(".live-piece-%d.wav", int(from)))
	defer os.Remove(wav)
	if out, err := exec.Command(l.FFmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", l.File,
		"-ss", strconv.FormatFloat(from, 'f', 2, 64), "-t", strconv.FormatFloat(n, 'f', 2, 64),
		"-vn", "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le", wav).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("cutting the audio: %s", strings.TrimSpace(string(out)))
	}
	vtt, err := l.Transcribe(wav, l.Lang)
	if err != nil {
		return nil, err
	}
	t, err := Parse("live.vtt", vtt)
	if err != nil {
		return nil, nil // nothing said
	}
	var lines []LiveLine
	for _, sg := range t.Segments {
		if txt := strings.Join(strings.Fields(sg.Text), " "); txt != "" {
			at, _ := seconds(sg.Start)
			lines = append(lines, LiveLine{At: from + at, Text: txt})
		}
	}
	return lines, nil
}
