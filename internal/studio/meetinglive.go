package studio

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/felipeg48/simple-ideas/internal/meeting"
)

// The Record dialog's live transcript. While the browser records, it also
// sends each one-second chunk here; the chunks join into one file in a temp
// folder (never the workspace: nothing is saved there until Save), and every
// 20 seconds of audio the newest piece is cut out with ffmpeg and run through
// the local transcriber, the same one as si meeting transcribe. The dialog
// polls for the lines. Save writes them to live.txt beside the recording;
// Discard and Close delete the temp file.

var liveIDRE = regexp.MustCompile(`^[0-9a-f]{16}$`)

type liveSession struct {
	mu       sync.Mutex
	dir      string
	file     string
	ext      string
	recorded float64 // seconds the browser has recorded (pauses left out)
	next     float64 // where the next piece starts
	final    bool
	busy     bool
	done     bool // final and every piece transcribed
	lines    []meeting.LiveLine
	err      string
	touched  time.Time
}

type liveHub struct {
	mu       sync.Mutex
	sessions map[string]*liveSession
}

func (a *api) liveSession(id string, create bool, ext string) *liveSession {
	a.live.mu.Lock()
	defer a.live.mu.Unlock()
	if a.live.sessions == nil {
		a.live.sessions = map[string]*liveSession{}
	}
	for k, s := range a.live.sessions { // a closed tab never says goodbye
		if time.Since(s.touched) > 15*time.Minute {
			os.RemoveAll(s.dir)
			delete(a.live.sessions, k)
		}
	}
	s := a.live.sessions[id]
	if s == nil && create {
		dir, err := os.MkdirTemp("", "si-live-")
		if err != nil {
			return nil
		}
		s = &liveSession{dir: dir, file: filepath.Join(dir, "live"+ext), ext: ext}
		a.live.sessions[id] = s
	}
	if s != nil {
		s.touched = time.Now()
	}
	return s
}

// meetingLive: POST appends a chunk (?t= seconds recorded so far, &final=1
// after the last), GET returns the lines (?after=N), DELETE forgets it.
func (a *api) meetingLive(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("session")
	if r.Method == http.MethodGet && id == "" {
		writeJSON(w, http.StatusOK, map[string]any{"enabled": a.transcribe != nil})
		return
	}
	if !liveIDRE.MatchString(id) {
		fail(w, http.StatusBadRequest, "bad live session")
		return
	}
	switch r.Method {
	case http.MethodDelete:
		a.live.mu.Lock()
		if s := a.live.sessions[id]; s != nil {
			os.RemoveAll(s.dir)
			delete(a.live.sessions, id)
		}
		a.live.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	case http.MethodGet:
		s := a.liveSession(id, false, "")
		if s == nil {
			writeJSON(w, http.StatusOK, map[string]any{"lines": []any{}, "done": true})
			return
		}
		after, _ := strconv.Atoi(r.URL.Query().Get("after"))
		s.mu.Lock()
		var out []map[string]any
		for i := max(0, after); i < len(s.lines); i++ {
			out = append(out, map[string]any{"at": s.lines[i].At, "text": s.lines[i].Text})
		}
		res := map[string]any{"lines": out, "total": len(s.lines), "done": s.done, "error": s.err}
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, res)
	case http.MethodPost:
		if a.transcribe == nil {
			fail(w, http.StatusNotImplemented, "no local transcriber (install mlx-whisper or whisper.cpp)")
			return
		}
		if r.Header.Get("X-Si-Recording-Consent") != "yes" {
			fail(w, http.StatusBadRequest, "confirm recording consent first")
			return
		}
		mime := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]))
		ext := map[string]string{"audio/webm": ".webm", "audio/mp4": ".m4a", "audio/ogg": ".ogg"}[mime]
		if ext == "" {
			fail(w, http.StatusUnsupportedMediaType, "unsupported recording format")
			return
		}
		s := a.liveSession(id, true, ext)
		if s == nil || s.ext != ext {
			fail(w, http.StatusInternalServerError, "cannot keep the live audio")
			return
		}
		f, err := os.OpenFile(s.file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			fail(w, http.StatusInternalServerError, "cannot keep the live audio")
			return
		}
		_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, 4<<20))
		f.Close()
		if err != nil {
			fail(w, http.StatusBadRequest, "chunk too large or incomplete")
			return
		}
		t, _ := strconv.ParseFloat(r.URL.Query().Get("t"), 64)
		lang := r.URL.Query().Get("lang")
		s.mu.Lock()
		s.recorded = max(s.recorded, t)
		s.final = s.final || r.URL.Query().Get("final") == "1"
		start := !s.busy
		s.busy = true
		s.mu.Unlock()
		if start {
			go a.livePump(s, lang)
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// livePump transcribes every whole 20-second piece, and the rest at the end.
// ponytail: each cut decodes the file from its start (a growing WebM has no
// index to seek by); fine for meetings of a few hours, keep a decoded WAV
// beside it if that ever gets slow.
func (a *api) livePump(s *liveSession, lang string) {
	for {
		s.mu.Lock()
		from, ready := s.next, s.recorded-s.next >= meeting.ChunkSeconds
		last := s.final && s.recorded-s.next > 0.5
		if !ready && !last {
			s.busy = false
			s.done = s.final
			s.mu.Unlock()
			return
		}
		n := float64(meeting.ChunkSeconds)
		if !ready {
			n = s.recorded - s.next
		}
		s.next += n
		s.mu.Unlock()
		lines, err := a.livePiece(s, from, n, lang)
		s.mu.Lock()
		s.lines = append(s.lines, lines...)
		if err != nil {
			s.err = err.Error()
		}
		s.mu.Unlock()
	}
}

func (a *api) livePiece(s *liveSession, from, n float64, lang string) ([]meeting.LiveLine, error) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, fmt.Errorf("the live transcript needs ffmpeg")
	}
	wav := filepath.Join(s.dir, fmt.Sprintf("piece-%d.wav", int(from)))
	defer os.Remove(wav)
	if out, err := exec.Command(ff, "-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", s.file,
		"-ss", strconv.FormatFloat(from, 'f', 2, 64), "-t", strconv.FormatFloat(n, 'f', 2, 64),
		"-vn", "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le", wav).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("cutting the audio: %s", strings.TrimSpace(string(out)))
	}
	vtt, err := a.transcribe(wav, lang)
	if err != nil {
		return nil, err
	}
	t, err := meeting.Parse("live.vtt", vtt)
	if err != nil {
		return nil, nil // nothing said
	}
	var lines []meeting.LiveLine
	for _, sg := range t.Segments {
		if txt := strings.Join(strings.Fields(sg.Text), " "); txt != "" {
			lines = append(lines, meeting.LiveLine{At: from + liveSeconds(sg.Start), Text: txt})
		}
	}
	return lines, nil
}

func liveSeconds(v string) float64 {
	var h, m int
	var s float64
	p := strings.Split(v, ":")
	if len(p) == 3 {
		h, _ = strconv.Atoi(p[0])
		p = p[1:]
	}
	if len(p) == 2 {
		m, _ = strconv.Atoi(p[0])
		s, _ = strconv.ParseFloat(p[1], 64)
	}
	return float64(h*3600+m*60) + s
}

// liveSave writes a session's lines to live.txt in dir and forgets it.
func (a *api) liveSave(id, dir string) {
	if !liveIDRE.MatchString(id) {
		return
	}
	a.live.mu.Lock()
	s := a.live.sessions[id]
	delete(a.live.sessions, id)
	a.live.mu.Unlock()
	if s == nil {
		return
	}
	defer os.RemoveAll(s.dir)
	s.mu.Lock()
	lines := s.lines
	s.mu.Unlock()
	if len(lines) == 0 {
		return
	}
	var b strings.Builder
	for _, l := range lines {
		fmt.Fprintf(&b, "[%s] %s\n", meeting.Clock(l.At), l.Text)
	}
	os.WriteFile(filepath.Join(dir, "live.txt"), []byte(b.String()), 0600)
}
