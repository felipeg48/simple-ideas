package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/felipeg48/simple-ideas/internal/music"
)

// runMusic is `si music list | play <name> [seconds] | get <name> | credit <name>`.
func runMusic(argv []string, stdout, stderr io.Writer) int {
	if len(argv) == 0 || argv[0] == "list" {
		fmt.Fprintln(stdout, "si's music library: write music: <name> · 12% in a deck (si build --mp4 --voice)")
		fmt.Fprintln(stdout)
		for _, t := range music.Catalog {
			fmt.Fprintf(stdout, "  %-16s %-28s %3d:%02d  %-10s %s\n", t.Name, t.Title, t.Seconds/60, t.Seconds%60, t.License, t.Mood)
		}
		fmt.Fprintln(stdout, "\nsi music play <name> hears 15 seconds; tracks are fetched once into "+music.Dir())
		return exitOK
	}
	if len(argv) < 2 {
		return usageErr(stderr, "si music play|get|credit needs a track name (si music list)")
	}
	t := music.Find(argv[1])
	if t == nil {
		return usageErr(stderr, fmt.Sprintf("no track %q (si music list)", argv[1]))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	switch argv[0] {
	case "credit":
		if t.Credit == "" {
			fmt.Fprintf(stdout, "%s needs no credit\n", t.Name)
		} else {
			fmt.Fprintln(stdout, t.Credit)
		}
		return exitOK
	case "get", "play":
		if t.URL != "" {
			fmt.Fprintf(stderr, "Fetching %s (%s)…\n", t.Title, t.Artist)
		}
		file, err := music.Get(ctx, t)
		if err != nil {
			fmt.Fprintf(stderr, "si music: %v\n", err)
			return exitProblems
		}
		if argv[0] == "get" {
			fmt.Fprintln(stdout, file)
			return exitOK
		}
		secs := 15
		if len(argv) > 2 {
			if n, err := strconv.Atoi(argv[2]); err == nil && n > 0 {
				secs = n
			}
		}
		return musicPreview(file, secs, t, stdout, stderr)
	}
	return usageErr(stderr, "si music list | play <name> [seconds] | get <name> | credit <name>")
}

// musicPreview plays the first seconds of a track aloud.
func musicPreview(file string, secs int, t *music.Track, stdout, stderr io.Writer) int {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		fmt.Fprintln(stderr, "si music:", ffmpegHint)
		return exitProblems
	}
	tmp, err := os.MkdirTemp("", "si-music-")
	if err != nil {
		fmt.Fprintf(stderr, "si music: %v\n", err)
		return exitProblems
	}
	defer os.RemoveAll(tmp)
	wav := filepath.Join(tmp, "preview.wav")
	if b, err := exec.Command(ff, "-hide_banner", "-loglevel", "error", "-y", "-stream_loop", "-1", "-i", file, "-t", strconv.Itoa(secs),
		"-af", fmt.Sprintf("afade=t=out:st=%d:d=1", max(0, secs-1)), wav).CombinedOutput(); err != nil {
		fmt.Fprintf(stderr, "si music: ffmpeg: %v: %s\n", err, b)
		return exitProblems
	}
	argv := playerFor(runtime.GOOS, wav, lookPlayer)
	if argv == nil {
		fmt.Fprintf(stderr, "si music: no audio player found; the track is %s\n", file)
		return exitProblems
	}
	fmt.Fprintf(stdout, "▶ %s, %s (%d s)\n", t.Title, t.Artist, secs)
	if err := runPlayer(argv); err != nil {
		fmt.Fprintf(stderr, "si music: %s: %v\n", argv[0], err)
		return exitProblems
	}
	return exitOK
}
