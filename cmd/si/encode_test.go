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
