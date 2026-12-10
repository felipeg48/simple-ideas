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
	"strings"
	"time"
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
	root, ok := a.resolve(w, "meetings")
	if !ok {
		return
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		fail(w, http.StatusInternalServerError, "cannot create meetings folder")
		return
	}
	var nonce [4]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		fail(w, http.StatusInternalServerError, "cannot create recording ID")
		return
	}
	name := time.Now().UTC().Format("2006-01-02-150405") + "-" + hex.EncodeToString(nonce[:])
	dir := filepath.Join(root, name)
	if err := os.Mkdir(dir, 0700); err != nil {
		fail(w, http.StatusInternalServerError, "cannot create meeting folder")
		return
	}
	ok = false
	defer func() {
		if !ok {
			_ = os.RemoveAll(dir)
		}
	}()
	f, err := os.OpenFile(filepath.Join(dir, "recording"+ext), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
	if err := os.WriteFile(filepath.Join(dir, "recording.json"), append(meta, '\n'), 0600); err != nil {
		fail(w, http.StatusInternalServerError, "cannot save recording metadata")
		return
	}
	ok = true
	writeJSON(w, http.StatusCreated, map[string]string{"path": a.ws.Rel(filepath.Join(dir, "recording"+ext)), "folder": a.ws.Rel(dir)})
}
