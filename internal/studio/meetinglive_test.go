package studio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestMeetingLive sends a 45 s tone as WebM in pieces, as the Record dialog
// does, and gets one transcribed piece per 20 seconds plus the rest; Save
// writes them to live.txt.
func TestMeetingLive(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil || testing.Short() {
		t.Skip("needs ffmpeg")
	}
	root := t.TempDir()
	webm := filepath.Join(root, "tone.webm")
	if out, err := exec.Command(ff, "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=300:duration=45", "-c:a", "libopus", webm).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	data, _ := os.ReadFile(webm)
	ws, _ := OpenWorkspace(root)
	var mu sync.Mutex
	var cuts []int64
	a := &api{ws: ws, transcribe: func(wav, lang string) ([]byte, error) {
		st, _ := os.Stat(wav)
		mu.Lock()
		cuts = append(cuts, st.Size())
		n := len(cuts)
		mu.Unlock()
		return []byte(fmt.Sprintf("WEBVTT\n\n00:00:02.000 --> 00:00:03.000\npiece %d\n", n)), nil
	}}
	id := "0123456789abcdef"
	do := func(method, q string, body []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/_si/studio/api/meeting/live?session="+id+q, bytes.NewReader(body))
		r.Header.Set("X-Si-Recording-Consent", "yes")
		r.Header.Set("Content-Type", "audio/webm;codecs=opus")
		w := httptest.NewRecorder()
		a.meetingLive(w, r)
		return w
	}
	step := len(data) / 9
	for i := 0; i < 9; i++ {
		end := min(len(data), (i+1)*step)
		if i == 8 {
			end = len(data)
		}
		if w := do("POST", fmt.Sprintf("&t=%d", (i+1)*5), data[i*step:end]); w.Code != http.StatusNoContent {
			t.Fatalf("post %d: %d %s", i, w.Code, w.Body.String())
		}
	}
	do("POST", "&t=45&final=1", nil)
	var res struct {
		Lines []struct {
			At   float64
			Text string
		}
		Done  bool
		Error string
	}
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		json.Unmarshal(do("GET", "&after=0", nil).Body.Bytes(), &res)
		if res.Done {
			break
		}
	}
	if !res.Done || res.Error != "" || len(res.Lines) != 3 || res.Lines[0].At != 2 || res.Lines[1].At != 22 || res.Lines[2].At != 42 {
		t.Fatalf("lines: %+v", res)
	}
	mu.Lock()
	if cuts[0] < 600000 || cuts[2] > 200000 { // 20 s and 5 s of 16 kHz mono PCM
		t.Errorf("piece sizes %v", cuts)
	}
	mu.Unlock()
	dir := filepath.Join(root, "meetings", "m")
	os.MkdirAll(dir, 0700)
	a.liveSave(id, dir)
	if b, _ := os.ReadFile(filepath.Join(dir, "live.txt")); !strings.Contains(string(b), "[0:22] piece 2") {
		t.Fatalf("live.txt: %q", b)
	}
	if w := do("GET", "", nil); !strings.Contains(w.Body.String(), `"done":true`) {
		t.Fatalf("saved session should be gone: %s", w.Body.String())
	}
}
