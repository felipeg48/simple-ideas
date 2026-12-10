package studio

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMeetingRecording(t *testing.T) {
	root := t.TempDir()
	ws, err := OpenWorkspace(root)
	if err != nil {
		t.Fatal(err)
	}
	a := &api{ws: ws}
	call := func(consent, mime string, body []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/_si/studio/api/meeting/recording", bytes.NewReader(body))
		r.Header.Set("X-Si-Recording-Consent", consent)
		r.Header.Set("Content-Type", mime)
		w := httptest.NewRecorder()
		a.meetingRecording(w, r)
		return w
	}
	if w := call("", "audio/webm", []byte("sound")); w.Code != http.StatusBadRequest {
		t.Fatalf("consent: %d", w.Code)
	}
	if w := call("yes", "text/plain", []byte("sound")); w.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("mime: %d", w.Code)
	}
	w := call("yes", "audio/webm;codecs=opus", []byte("sound"))
	if w.Code != http.StatusCreated {
		t.Fatalf("save: %d %s", w.Code, w.Body.String())
	}
	var saved struct{ Path, Folder string }
	if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(saved.Path)))
	if err != nil || string(data) != "sound" {
		t.Fatalf("recording: %q %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(saved.Folder), "recording.json")); err != nil {
		t.Fatal(err)
	}
}
