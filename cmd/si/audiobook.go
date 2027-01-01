package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/felipeg48/simple-ideas/internal/bookexport"
	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/tools"
	"github.com/felipeg48/simple-ideas/internal/webdemo"
)

// buildAudiobook reads the book's source pages, not Notes: or generated HTML.
func buildAudiobook(src, out string, o *options, cfg *config.Config, stdout, stderr io.Writer) error {
	g, ok := guideAt(src)
	if !ok || !g.IsBook() {
		return fmt.Errorf("--audio requires a book folder")
	}
	ff := tools.Find("ffmpeg")
	if ff == "" {
		return fmt.Errorf("%s", tools.Need("ffmpeg", "--audio"))
	}
	v, err := chooseVoice(o.voice, g.Meta.Voice, cfg.Voice)
	if err != nil {
		return err
	}
	v.Style = cfg.VoiceStyle
	if why := v.Ready(); why != "" {
		return fmt.Errorf("voice %s: %s", v, why)
	}
	b, err := bookexport.FromGuide(g, cfg)
	if err != nil {
		return err
	}
	selected, err := audioChapters(g, b, o.chapters, o.splitChapters)
	if err != nil {
		return err
	}
	dir := filepath.Join(out, "audio")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sy := &webdemo.Synth{FFmpeg: ff, Cache: webdemo.VoiceCache(), Log: stderr}
	if o.splitChapters {
		for _, ch := range selected {
			path := filepath.Join(dir, ch.Name+".m4b")
			if err := writeM4B(ff, sy, v, b, []bookexport.Chapter{ch}, path); err != nil {
				return err
			}
			fmt.Fprintf(stdout, "  %s (audiobook, %s)\n", path, v)
		}
		return nil
	}
	name := "book.m4b"
	if len(o.chapters) > 0 {
		name = "chapters.m4b"
		if len(selected) == 1 {
			name = selected[0].Name + ".m4b"
		}
	}
	path := filepath.Join(dir, name)
	if err := writeM4B(ff, sy, v, b, selected, path); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "  %s (audiobook, %d chapters, %s)\n", path, len(selected), v)
	return nil
}

func audioChapters(g *deck.Guide, b *bookexport.Book, requests []string, split bool) ([]bookexport.Chapter, error) {
	if len(requests) == 0 && !split {
		return b.Chapters, nil
	}
	chosen, err := selectBookChapters(g, requests, split)
	if err != nil {
		return nil, err
	}
	byName := make(map[string]bookexport.Chapter, len(b.Chapters))
	for _, ch := range b.Chapters {
		byName[ch.Name] = ch
	}
	out := make([]bookexport.Chapter, 0, len(chosen))
	for _, ch := range chosen {
		bch, ok := byName[ch.slug]
		if !ok {
			return nil, fmt.Errorf("chapter %q missing from book", ch.slug)
		}
		out = append(out, bch)
	}
	return out, nil
}

// spokenChunks keeps TTS requests bounded while preserving source order.
func spokenChunks(text string) []string {
	text = strings.Join(strings.Fields(text), " ")
	var out []string
	var sentences []string
	start := 0
	for i, r := range text {
		if !strings.ContainsRune(".!?。！？", r) {
			continue
		}
		end := i + utf8.RuneLen(r)
		for end < len(text) && strings.ContainsRune("\"'”’)", rune(text[end])) {
			end++
		}
		if end < len(text) && text[end] != ' ' {
			continue
		}
		sentences = append(sentences, text[start:end])
		start = end
	}
	if start < len(text) {
		sentences = append(sentences, text[start:])
	}
	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		for len(sentence) > 400 {
			cut := strings.LastIndex(sentence[:400], " ")
			if cut < 100 {
				cut = 400
				for !utf8.RuneStart(sentence[cut]) {
					cut--
				}
			}
			out = append(out, strings.TrimSpace(sentence[:cut]))
			sentence = strings.TrimSpace(sentence[cut:])
		}
		if sentence = strings.TrimSpace(sentence); sentence != "" {
			out = append(out, sentence)
		}
	}
	return out
}

func audioText(ch bookexport.Chapter) []string {
	var out []string
	add := func(s string) { out = append(out, spokenChunks(s)...) }
	if ch.Part != "" {
		add(ch.Part)
	}
	add(ch.Heading())
	var blocks func([]bookexport.Block)
	blocks = func(bs []bookexport.Block) {
		for _, bl := range bs {
			switch bl.Kind {
			case bookexport.Heading:
				add(strings.TrimSpace(bl.Num + " " + audioRuns(bl.Runs)))
			case bookexport.Para:
				add(audioRuns(bl.Runs))
			case bookexport.List:
				for _, item := range bl.Items {
					blocks(item)
				}
			case bookexport.Quote:
				blocks(bl.Blocks)
			case bookexport.Admonition:
				add(bl.Label)
				blocks(bl.Blocks)
			case bookexport.Image, bookexport.Table, bookexport.Placeholder:
				if bl.Caption != "" {
					add(bl.Caption)
				}
			}
		}
	}
	blocks(ch.Blocks)
	return out
}

func audioRuns(runs []bookexport.Run) string {
	var s strings.Builder
	for _, r := range runs {
		s.WriteString(r.Text)
	}
	return s.String()
}

func ffmeta(s string) string {
	r := strings.NewReplacer("\\", "\\\\", "=", "\\=", ";", "\\;", "#", "\\#", "\n", "\\n")
	return r.Replace(s)
}

func writeM4B(ff string, sy webdemo.Voicer, voice webdemo.Voice, book *bookexport.Book, chapters []bookexport.Chapter, dest string) error {
	tmp, err := os.MkdirTemp(filepath.Dir(dest), ".si-audiobook-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	var list, meta strings.Builder
	meta.WriteString(";FFMETADATA1\n")
	if len(chapters) == len(book.Chapters) {
		fmt.Fprintf(&meta, "title=%s\n", ffmeta(book.Title))
	}
	if book.Author != "" {
		fmt.Fprintf(&meta, "artist=%s\n", ffmeta(book.Author))
	}
	ms := int64(0)
	n := 0
	for _, ch := range chapters {
		texts := audioText(ch)
		lines, _, err := sy.Voice(voice, texts)
		if err != nil {
			return fmt.Errorf("%s: %w", ch.Name, err)
		}
		start := ms
		for _, text := range texts {
			line, ok := lines[text]
			if !ok {
				return fmt.Errorf("%s: no audio for %q", ch.Name, text)
			}
			// Use short local names so the concat list works with any cache path.
			name := fmt.Sprintf("%06d.wav", n)
			if err := os.Link(line.WAV, filepath.Join(tmp, name)); err != nil {
				in, e := os.Open(line.WAV)
				if e != nil {
					return e
				}
				out, e := os.Create(filepath.Join(tmp, name))
				if e != nil {
					in.Close()
					return e
				}
				_, e = io.Copy(out, in)
				in.Close()
				if closeErr := out.Close(); e == nil {
					e = closeErr
				}
				if e != nil {
					return e
				}
			}
			fmt.Fprintf(&list, "file '%s'\n", name)
			ms += int64(line.Seconds*1000 + 0.5)
			n++
		}
		if ms == start {
			return fmt.Errorf("%s: no readable text", ch.Name)
		}
		fmt.Fprintf(&meta, "[CHAPTER]\nTIMEBASE=1/1000\nSTART=%d\nEND=%d\ntitle=%s\n", start, ms, ffmeta(ch.Heading()))
	}
	if n == 0 {
		return fmt.Errorf("book has no readable text")
	}
	if err := os.WriteFile(filepath.Join(tmp, "list.txt"), []byte(list.String()), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, "chapters.txt"), []byte(meta.String()), 0o644); err != nil {
		return err
	}
	result := filepath.Join(tmp, "book.m4b")
	cmd := exec.Command(ff, "-y", "-hide_banner", "-loglevel", "error", "-f", "concat", "-safe", "0", "-i", "list.txt", "-f", "ffmetadata", "-i", "chapters.txt", "-map", "0:a:0", "-map_metadata", "1", "-map_chapters", "1", "-c:a", "aac", "-b:a", "96k", "-movflags", "+faststart", "-f", "ipod", result)
	cmd.Dir = tmp
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg: %v %s", err, strings.TrimSpace(string(output)))
	}
	if runtime.GOOS == "windows" {
		// Windows cannot rename a file over an existing destination.
		if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.Rename(result, dest); err != nil {
		return err
	}
	return nil
}
