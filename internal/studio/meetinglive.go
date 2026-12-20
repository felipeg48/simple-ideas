package studio

import (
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
	*meeting.Live
	dir     string
	ext     string
	touched time.Time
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
		ff, _ := exec.LookPath("ffmpeg")
		s = &liveSession{dir: dir, ext: ext, Live: &meeting.Live{File: filepath.Join(dir, "live"+ext), Dir: dir, FFmpeg: ff, Transcribe: a.transcribe}}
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
		lines, total, done, lerr := s.Lines(after)
		var out []map[string]any
		for _, l := range lines {
			out = append(out, map[string]any{"at": l.At, "text": l.Text})
		}
		res := map[string]any{"lines": out, "total": total, "done": done, "error": lerr}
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
		f, err := os.OpenFile(s.File, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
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
		if lang := r.URL.Query().Get("lang"); lang != "" {
			s.Lang = lang // set before the first Feed starts the pump
		}
		s.Feed(t, r.URL.Query().Get("final") == "1")
		w.WriteHeader(http.StatusNoContent)
	}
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
	if text := s.Text(); text != "" {
		os.WriteFile(filepath.Join(dir, "live.txt"), []byte(text), 0600)
	}
}
