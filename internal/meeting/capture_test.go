package meeting

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseDevices(t *testing.T) {
	mac := `[AVFoundation indev @ 0x1] AVFoundation video devices:
[AVFoundation indev @ 0x1] [0] FaceTime HD Camera  [uid:1F06]
[AVFoundation indev @ 0x1] AVFoundation audio devices:
[AVFoundation indev @ 0x1] [0] BoomAudio  [uid:GDAudioDevice_UID]
[AVFoundation indev @ 0x1] [1] MacBook Pro Microphone`
	ds := ParseDevices("darwin", mac)
	if len(ds) != 2 || ds[0].Name != "BoomAudio" || ds[1].Index != 1 || ds[1].Name != "MacBook Pro Microphone" {
		t.Fatalf("darwin: %+v", ds)
	}
	win := `[dshow @ 0x1] "HD Webcam" (video)
[dshow @ 0x1] "Microphone (Realtek Audio)" (audio)`
	if ds := ParseDevices("windows", win); len(ds) != 1 || ds[0].Name != "Microphone (Realtek Audio)" {
		t.Fatalf("windows: %+v", ds)
	}
	lin := "0\talsa_output.pci.monitor\tmodule\n1\talsa_input.pci-0000\tmodule\n"
	if ds := ParseDevices("linux", lin); len(ds) != 1 || ds[0].Name != "alsa_input.pci-0000" {
		t.Fatalf("linux: %+v", ds)
	}
	if d, err := PickDevice("macbook", ParseDevices("darwin", mac)); err != nil || d.Index != 1 {
		t.Fatalf("pick by name: %+v %v", d, err)
	}
	if _, err := PickDevice("7", ParseDevices("darwin", mac)); err == nil {
		t.Fatal("pick missing number: no error")
	}
}

func TestCaptureArgsDefault(t *testing.T) {
	a := strings.Join(CaptureArgs("darwin", Device{-1, "default"}, "o.ogg", ""), " ")
	if !strings.Contains(a, "-f avfoundation -i :default") || strings.Contains(a, "segment") {
		t.Fatal(a)
	}
	a = strings.Join(CaptureArgs("darwin", Device{3, "x"}, "o.ogg", "c-%04d.wav"), " ")
	if !strings.Contains(a, "-i :3") || !strings.HasSuffix(a, "-f segment -segment_time 20 -reset_timestamps 1 c-%04d.wav") {
		t.Fatal(a)
	}
}

// TestRecorderTone records a tone (no microphone) through the real ffmpeg:
// two parts, a level reading, a mark, a live piece, session.json.
func TestRecorderTone(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil || testing.Short() {
		t.Skip("needs ffmpeg")
	}
	dir := filepath.Join(t.TempDir(), "2026-12-20-101500-tone")
	r := NewRecorder(dir, ff, "lavfi", Device{-1, "tone"}, "Tone", "en")
	pieces := make(chan string, 8)
	r.Transcribe = func(wav string) ([]byte, error) {
		pieces <- wav
		return []byte("WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nhello there\n"), nil
	}
	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1500 * time.Millisecond)
	if r.Level() <= -90 {
		t.Errorf("no level reading: %v", r.Level())
	}
	r.MarkAt(r.Elapsed().Seconds(), "first idea")
	r.Pause()
	r.Start()
	time.Sleep(time.Second)
	r.Stop()
	if got := Parts(dir); len(got) != 2 || got[0] != "recording.ogg" || got[1] != "recording-2.ogg" {
		t.Fatalf("parts: %v", got)
	}
	s := LoadSession(dir)
	if s.Parts != 2 || s.Seconds < 2 || len(s.Marks) != 1 || s.Marks[0].Note != "first idea" || s.Title != "Tone" {
		t.Fatalf("session: %+v", s)
	}
	select {
	case <-pieces:
	case <-time.After(5 * time.Second):
		t.Fatal("no live piece")
	}
	time.Sleep(200 * time.Millisecond)
	if live, _ := r.Live(); len(live) == 0 || live[0].Text != "hello there" {
		t.Fatalf("live: %+v", live)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "live.txt")); !strings.Contains(string(b), "hello there") {
		t.Fatalf("live.txt: %q", b)
	}
	if !IsRecordingFolder(filepath.Base(dir)) {
		t.Error("folder name not recognised")
	}
}
