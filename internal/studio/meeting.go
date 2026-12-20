package studio

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/meeting"
)

const maxMeetingRecording = 512 << 20

// meetingRecording saves a consented microphone take in the workspace. The
// browser keeps its own recoverable chunks until this request succeeds.
func (a *api) meetingRecording(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Si-Recording-Consent") != "yes" {
		fail(w, http.StatusBadRequest, "confirm recording consent before saving")
		return
	}
	mime := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]))
	ext := map[string]string{"audio/webm": ".webm", "audio/mp4": ".m4a", "audio/ogg": ".ogg"}[mime]
	if ext == "" {
		fail(w, http.StatusUnsupportedMediaType, "unsupported recording format")
		return
	}
	root, ok := a.meetingsRoot(w)
	if !ok {
		return
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		fail(w, http.StatusInternalServerError, "cannot create meetings folder")
		return
	}
	// ?folder= adds the next part (recording-2, -3, ...) to an existing
	// meeting, e.g. the next session of a course; without it a new meeting.
	var dir, base string
	cleanup := func() {}
	if folder := r.URL.Query().Get("folder"); folder != "" {
		d, ok := a.meetingFolder(w, folder)
		if !ok {
			return
		}
		dir, base = d, "recording-"+strconv.Itoa(len(meeting.Parts(d))+1)
	} else {
		var nonce [4]byte
		if _, err := rand.Read(nonce[:]); err != nil {
			fail(w, http.StatusInternalServerError, "cannot create recording ID")
			return
		}
		dir, base = filepath.Join(root, time.Now().UTC().Format("2006-01-02-150405")+"-"+hex.EncodeToString(nonce[:])), "recording"
		if err := os.Mkdir(dir, 0700); err != nil {
			fail(w, http.StatusInternalServerError, "cannot create meeting folder")
			return
		}
		cleanup = func() { _ = os.RemoveAll(dir) }
	}
	part := filepath.Join(dir, base+ext)
	ok = false
	defer func() {
		if !ok {
			_ = os.Remove(part)
			_ = os.Remove(filepath.Join(dir, base+".json"))
			cleanup()
		}
	}()
	f, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		fail(w, http.StatusInternalServerError, "cannot create recording")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxMeetingRecording)
	n, copyErr := io.Copy(f, r.Body)
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil || n == 0 {
		code := http.StatusBadRequest
		var tooLarge *http.MaxBytesError
		if errors.As(copyErr, &tooLarge) {
			code = http.StatusRequestEntityTooLarge
		}
		fail(w, code, "recording is empty, too large, or incomplete")
		return
	}
	meta, _ := json.MarshalIndent(map[string]any{"recorded_at": time.Now().UTC().Format(time.RFC3339), "source": "studio microphone", "consent_confirmed": true, "mime": mime, "bytes": n}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, base+".json"), append(meta, '\n'), 0600); err != nil {
		fail(w, http.StatusInternalServerError, "cannot save recording metadata")
		return
	}
	ok = true
	if id := r.URL.Query().Get("live"); id != "" {
		a.liveSave(id, dir)
	}
	writeJSON(w, http.StatusCreated, map[string]string{"path": a.meetingShow(part), "folder": a.meetingShow(dir)})
}

// meetingsRoot is --recordings, or meetings/ in the workspace.
func (a *api) meetingsRoot(w http.ResponseWriter) (string, bool) {
	if a.recordings != "" {
		return a.recordings, true
	}
	return a.resolve(w, "meetings")
}

// meetingFolder resolves one recording folder by its name, nothing else.
func (a *api) meetingFolder(w http.ResponseWriter, name string) (string, bool) {
	root, ok := a.meetingsRoot(w)
	if !ok {
		return "", false
	}
	if !meeting.IsRecordingFolder(name) {
		fail(w, http.StatusBadRequest, "not a recording folder")
		return "", false
	}
	dir := filepath.Join(root, name)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		fail(w, http.StatusNotFound, "no such recording")
		return "", false
	}
	return dir, true
}

// meetingShow names a path for the UI: workspace-relative inside it,
// absolute for a --recordings folder elsewhere.
func (a *api) meetingShow(abs string) string {
	if rel := a.ws.Rel(abs); !strings.HasPrefix(rel, "..") {
		return rel
	}
	return filepath.ToSlash(abs)
}

type meetingFile struct {
	File  string `json:"file"`
	Bytes int64  `json:"bytes"`
}

type meetingEntry struct {
	Folder      string        `json:"folder"`
	Path        string        `json:"path"`
	RecordedAt  string        `json:"recorded_at,omitempty"`
	Parts       []meetingFile `json:"parts"`
	Bytes       int64         `json:"bytes"`
	Transcripts []string      `json:"transcripts"`
}

// meetingList answers GET meeting/recordings: every recording folder, newest
// first, with its parts and any transcript folders made inside it.
func (a *api) meetingList(w http.ResponseWriter, r *http.Request) {
	root, ok := a.meetingsRoot(w)
	if !ok {
		return
	}
	entries, _ := os.ReadDir(root)
	list := []meetingEntry{}
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if !e.IsDir() || !meeting.IsRecordingFolder(e.Name()) {
			continue
		}
		dir := filepath.Join(root, e.Name())
		m := meetingEntry{Folder: e.Name(), Path: a.meetingShow(dir), Parts: []meetingFile{}, Transcripts: []string{}}
		for _, p := range meeting.Parts(dir) {
			if st, err := os.Stat(filepath.Join(dir, p)); err == nil {
				m.Parts = append(m.Parts, meetingFile{p, st.Size()})
				m.Bytes += st.Size()
			}
		}
		var meta struct {
			RecordedAt string `json:"recorded_at"`
		}
		if b, err := os.ReadFile(filepath.Join(dir, "recording.json")); err == nil && json.Unmarshal(b, &meta) == nil {
			m.RecordedAt = meta.RecordedAt
		}
		subs, _ := os.ReadDir(dir)
		for _, s := range subs {
			if _, err := os.Stat(filepath.Join(dir, s.Name(), "transcript.json")); s.IsDir() && err == nil {
				m.Transcripts = append(m.Transcripts, s.Name())
			}
		}
		list = append(list, m)
	}
	writeJSON(w, http.StatusOK, map[string]any{"root": a.meetingShow(root), "recordings": list})
}

// meetingAudio answers GET meeting/audio?folder=&file=: one part, for the
// list's player (ServeFile gives the ranges seeking needs).
func (a *api) meetingAudio(w http.ResponseWriter, r *http.Request) {
	dir, ok := a.meetingFolder(w, r.URL.Query().Get("folder"))
	if !ok {
		return
	}
	file := r.URL.Query().Get("file")
	if !meeting.IsRecordingPart(file) {
		fail(w, http.StatusBadRequest, "not a recording file")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, filepath.Join(dir, file))
}

// meetingDelete answers DELETE meeting/recording?folder=: the whole meeting
// folder, its parts and transcripts. The UI asks for confirmation first.
func (a *api) meetingDelete(w http.ResponseWriter, r *http.Request) {
	dir, ok := a.meetingFolder(w, r.URL.Query().Get("folder"))
	if !ok {
		return
	}
	if err := os.RemoveAll(dir); err != nil {
		fail(w, http.StatusInternalServerError, "cannot delete recording")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": r.URL.Query().Get("folder")})
}
