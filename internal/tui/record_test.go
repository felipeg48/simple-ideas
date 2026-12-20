package tui

import (
	tea "charm.land/bubbletea/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/felipeg48/simple-ideas/internal/meeting"
)

func TestRecordViews(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "agenda.md"), []byte("# Agenda\n\n- budget\n"), 0600)
	dir := filepath.Join(root, "recordings", "2026-12-20-101500-sync")
	rec := meeting.NewRecorder(dir, "ffmpeg", "lavfi", meeting.Device{Index: -1, Name: "Desk Mic"}, "Weekly sync", "en")
	rec.Transcribe = func(string) ([]byte, error) { return nil, nil }
	m := newRecordModel(rec, root, RecordOptions{})
	m.w, m.h = 100, 30
	ready := ansi.Strip(m.render())
	for _, want := range []string{"READY", "Weekly sync", "Ready to record", "Desk Mic", "Tell everyone", "agenda.md", "Live transcript", "start", "quit"} {
		if !strings.Contains(ready, want) {
			t.Errorf("ready view lacks %q", want)
		}
	}
	for i, l := range strings.Split(ready, "\n") {
		if w := ansi.StringWidth(l); w > m.w {
			t.Errorf("line %d is %d wide", i, w)
		}
	}
	if os.Getenv("SI_SHOW") != "" {
		os.Stdout.WriteString(ready + "\n")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil || testing.Short() {
		return
	}
	m.start()
	time.Sleep(1200 * time.Millisecond)
	m.hist = []float64{-40, -30, -20, -10, -25, -90}
	m.rec.MarkAt(1, "pricing question")
	rec2 := ansi.Strip(m.render())
	m.key(tea.KeyPressMsg{Code: 's', Text: "s"})
	stopped := ansi.Strip(m.render())
	for _, want := range []string{"Stopped:", "record more", "quit"} { // the key bar stays after a stop
		if !strings.Contains(stopped, want) {
			t.Errorf("stopped view lacks %q", want)
		}
	}
	for _, want := range []string{"REC", "notes 1", "Desk Mic", "dB", "pause", "mark", "Words appear"} {
		if !strings.Contains(rec2, want) {
			t.Errorf("recording view lacks %q", want)
		}
	}
	if os.Getenv("SI_SHOW") != "" {
		os.Stdout.WriteString(rec2 + "\n")
	}
}
