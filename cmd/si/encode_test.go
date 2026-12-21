package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestEncodeInChunks (#54): a video longer than encodeChunk is encoded in
// pieces joined by stream copy, with every frame kept.
func TestEncodeInChunks(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("needs ffmpeg")
	}
	probe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("needs ffprobe")
	}
	dir := t.TempDir()
	var frames []videoFrame
	for i, c := range []color.RGBA{{200, 40, 40, 255}, {40, 200, 40, 255}, {40, 40, 200, 255}} {
		img := image.NewRGBA(image.Rect(0, 0, 64, 36))
		for p := 0; p < len(img.Pix); p += 4 {
			copy(img.Pix[p:], []byte{c.R, c.G, c.B, c.A})
		}
		f, _ := os.Create(filepath.Join(dir, string(rune('a'+i))+".png"))
		png.Encode(f, img)
		f.Close()
		frames = append(frames, videoFrame{PNG: f.Name(), Dur: 0.5}) // 15 frames each
	}
	old := encodeChunk
	encodeChunk = 20
	defer func() { encodeChunk = old }()
	out := filepath.Join(dir, "v.mp4")
	if err := encodeMP4(frames, out); err != nil {
		t.Fatal(err)
	}
	n, err := exec.Command(probe, "-v", "error", "-count_frames", "-select_streams", "v:0", "-show_entries", "stream=nb_read_frames", "-of", "csv=p=0", out).Output()
	if err != nil || strings.TrimSpace(string(n)) != "45" {
		t.Errorf("frames: %q %v (want 45: three pieces of 20, 20, 5)", n, err)
	}
}

func TestFilmSize720p(t *testing.T) {
	o := &options{sizeSet: true, size: "720p"}
	if w, h := filmSize(o, ""); w != 1280 || h != 720 {
		t.Errorf("16:9 at 720p: %dx%d", w, h)
	}
	if w, h := filmSize(o, "9:16"); w != 720 || h != 1280 {
		t.Errorf("9:16 at 720p: %dx%d", w, h)
	}
	if w, h := filmSize(&options{}, ""); w != 1920 || h != 1080 {
		t.Errorf("default: %dx%d", w, h)
	}
}

// TestBookFiguresDrawn (DK-1): a chart in an article exported with --md and
// --docx is a picture, not a placeholder; the page si built to draw it is gone.
func TestBookFiguresDrawn(t *testing.T) {
	if findChrome() == "" || testing.Short() {
		t.Skip("needs Chrome")
	}
	dir := t.TempDir()
	md := "---\ntype: article\ntitle: Retries\n---\n\n# Retries\n\n```chart bar title=\"Declines\"\n| reason | n |\n|---|---|\n| Timeout | 38 |\n| Fraud | 4 |\n```\n\n```quiz\nWhich?\n- [x] One\n- [ ] Two\n```\n"
	os.WriteFile(filepath.Join(dir, "a.md"), []byte(md), 0o644)
	var stdout, stderr strings.Builder
	if code := run([]string{"build", filepath.Join(dir, "a.md"), "--md", "--docx", "-o", filepath.Join(dir, "out")}, &stdout, &stderr); code != 0 {
		t.Fatalf("%d %s", code, stderr.String())
	}
	got, _ := os.ReadFile(filepath.Join(dir, "out", "md", "a.md"))
	if !strings.Contains(string(got), "![A chart](images/figure-1.png)") || !strings.Contains(string(got), "Figure: a quiz") {
		t.Errorf("the Markdown:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "out", "md", "images", "figure-1.png")); err != nil {
		t.Error(err)
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "si-figures-*")); len(m) != 0 {
		t.Errorf("left behind: %v", m)
	}
}
