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

func TestMeetingRecordingsListAppendDelete(t *testing.T) {
	root, elsewhere := t.TempDir(), t.TempDir()
	ws, err := OpenWorkspace(root)
	if err != nil {
		t.Fatal(err)
	}
	a := &api{ws: ws, recordings: elsewhere}
	do := func(method, query string, body []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/x?"+query, bytes.NewReader(body))
		r.Header.Set("X-Si-Recording-Consent", "yes")
		r.Header.Set("Content-Type", "audio/webm")
		w := httptest.NewRecorder()
		switch method {
		case http.MethodPost:
			a.meetingRecording(w, r)
		case http.MethodDelete:
			a.meetingDelete(w, r)
		default:
			if query == "" {
				a.meetingList(w, r)
			} else {
				a.meetingAudio(w, r)
			}
		}
		return w
	}
	if w := do(http.MethodPost, "", []byte("one")); w.Code != http.StatusCreated {
		t.Fatalf("save: %d %s", w.Code, w.Body)
	}
	entries, _ := os.ReadDir(elsewhere)
	if len(entries) != 1 {
		t.Fatalf("--recordings folder not used: %v", entries)
	}
	folder := entries[0].Name()
	if w := do(http.MethodPost, "folder="+folder, []byte("two")); w.Code != http.StatusCreated {
		t.Fatalf("append: %d %s", w.Code, w.Body)
	}
	os.MkdirAll(filepath.Join(elsewhere, folder, "transcript"), 0700)
	os.WriteFile(filepath.Join(elsewhere, folder, "transcript", "transcript.json"), []byte("{}"), 0600)
	var list struct {
		Recordings []meetingEntry
	}
	json.Unmarshal(do(http.MethodGet, "", nil).Body.Bytes(), &list)
	if len(list.Recordings) != 1 || len(list.Recordings[0].Parts) != 2 || list.Recordings[0].Parts[1].File != "recording-2.webm" || list.Recordings[0].Bytes != 6 || len(list.Recordings[0].Transcripts) != 1 {
		t.Fatalf("list: %+v", list)
	}
	if w := do(http.MethodGet, "folder="+folder+"&file=recording-2.webm", nil); w.Body.String() != "two" {
		t.Fatalf("audio: %d %q", w.Code, w.Body)
	}
	for _, q := range []string{"folder=../x&file=recording.webm", "folder=" + folder + "&file=../recording.json", "folder=" + folder + "&file=recording.json"} {
		if w := do(http.MethodGet, q, nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", q, w.Code)
		}
	}
	if w := do(http.MethodDelete, "folder=..", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("delete outside: %d", w.Code)
	}
	if w := do(http.MethodDelete, "folder="+folder, nil); w.Code != http.StatusOK {
		t.Fatalf("delete: %d", w.Code)
	}
	if _, err := os.Stat(filepath.Join(elsewhere, folder)); !os.IsNotExist(err) {
		t.Fatal("folder still there")
	}
}
