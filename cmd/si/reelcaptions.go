package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/cdp"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/music"
	"github.com/felipeg48/simple-ideas/internal/webdemo"
)

// filmSize is a filmed deck's frame: --size (story, square, …) when given,
// else the deck's portrait or square aspect:, else 1920×1080.
// --size 720p films the same frame at two thirds (1280×720 for 16:9): less
// memory for Chrome and ffmpeg, for small CI runners (#54); 1080p is the default.
func filmSize(o *options, aspect string) (int, int) {
	if o.sizeSet {
		if s, ok := reelSizes[o.size]; ok {
			return s[0], s[1]
		}
	}
	w, h := 1920, 1080
	switch aspect {
	case "9:16":
		w, h = 1080, 1920
	case "1:1":
		w, h = 1080, 1080
	}
	if o.sizeSet && o.size == "720p" {
		return w * 2 / 3, h * 2 / 3
	}
	return w, h
}

// reelCaptions lays short-video captions (a deck's captions: words) over
// the narrated video, a picture per word drawn by Chrome, in place.
func reelCaptions(chrome, video string, w, h int, bar bool, cues []webdemo.Cue) error {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return fmt.Errorf("%s", ffmpegHint)
	}
	tmp, err := os.MkdirTemp("", "si-reelcaps-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	c, err := cdp.Start(chrome, w, h)
	if err != nil {
		return err
	}
	defer c.Close()
	for _, s := range []struct {
		m string
		p any
	}{
		{"Page.enable", map[string]any{}},
		{"Emulation.setDefaultBackgroundColorOverride", map[string]any{"color": map[string]any{"r": 0, "g": 0, "b": 0, "a": 0}}},
	} {
		if err := c.Call(s.m, s.p, nil); err != nil {
			return err
		}
	}
	page := filepath.Join(tmp, "caption.html")
	pics, err := webdemo.ReelCaptionPics(cues, w, h, bar, func(html string, i int) (string, error) {
		if err := os.WriteFile(page, []byte(html), 0o644); err != nil {
			return "", err
		}
		if err := c.Call("Page.navigate", map[string]any{"url": fileURL(page)}, nil); err != nil {
			return "", err
		}
		for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if v, err := c.Eval(`document.readyState=="complete"&&document.fonts.status=="loaded"`); err == nil && string(v) == "true" {
				break
			}
		}
		raw, err := c.Screenshot()
		if err != nil {
			return "", err
		}
		f := filepath.Join(tmp, fmt.Sprintf("w%04d.png", i))
		return f, os.WriteFile(f, raw, 0o644)
	})
	if err != nil {
		return err
	}
	out := video + ".captions.tmp.mp4"
	defer os.Remove(out)
	args := webdemo.OverlayArgs(video, w, h, pics, out)
	if args == nil {
		return fmt.Errorf("captions: too few words to lay")
	}
	if b, err := exec.Command(ffmpeg, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg: %v: %s", err, b[max(0, len(b)-400):])
	}
	return os.Rename(out, video)
}

// deckMusic lays a deck's music: under its narrated video (ducked while the
// voice speaks, faded in and out), then brings the whole to -14 LUFS, the
// loudness short-video platforms play at; in place.
func deckMusic(video, music string, vol, secs float64) error {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return fmt.Errorf("%s", ffmpegHint)
	}
	mixed, loud := video+".music.tmp.mp4", video+".loud.tmp.mp4"
	defer os.Remove(mixed)
	defer os.Remove(loud)
	for _, args := range [][]string{
		webdemo.MusicArgs(video, music, vol, secs, mixed),
		{"-hide_banner", "-loglevel", "error", "-y", "-i", mixed, "-af", "loudnorm=I=-14:TP=-1.5:LRA=11", "-ar", "48000", "-c:v", "copy", "-c:a", "aac", "-b:a", "128k", "-movflags", "+faststart", loud},
	} {
		if b, err := exec.Command(ffmpeg, args...).CombinedOutput(); err != nil {
			return fmt.Errorf("ffmpeg: %v: %s", err, b[max(0, len(b)-400):])
		}
	}
	return os.Rename(loud, video)
}

// addDeckMusic lays the deck's music: (a file, or a track of si's library,
// fetched once) under its narrated video; a library track with a credit
// writes it to <video>.credits.txt, which si publish adds to the post.
func addDeckMusic(d *deck.Deck, video string, secs float64, stdout io.Writer) error {
	file, track, vol, err := d.MusicFile()
	if err != nil {
		return err
	}
	credit := ""
	if track != "" {
		t := music.Find(track)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if file, err = music.Get(ctx, t); err != nil {
			return err
		}
		credit = t.Credit
	}
	if err := deckMusic(video, file, vol, secs); err != nil {
		return err
	}
	name := filepath.Base(file)
	if track != "" {
		name = track
	}
	fmt.Fprintf(stdout, "  %-28s (music: %s at %.0f%%, ducked under the voice)\n", filepath.Base(video), name, vol*100)
	cf := strings.TrimSuffix(video, filepath.Ext(video)) + ".credits.txt"
	if credit == "" {
		os.Remove(cf)
		return nil
	}
	if err := os.WriteFile(cf, []byte(credit+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "  %-28s (%s)\n", filepath.Base(cf), credit)
	return nil
}
