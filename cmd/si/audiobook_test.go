package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/bookexport"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/webdemo"
)

type fixedAudiobookVoice struct{ wav string }

func (f fixedAudiobookVoice) Voice(_ webdemo.Voice, texts []string) (map[string]webdemo.Line, int, error) {
	out := make(map[string]webdemo.Line, len(texts))
	for _, text := range texts {
		out[text] = webdemo.Line{WAV: f.wav, Seconds: .12}
	}
	return out, 0, nil
}

func TestAudiobookTextAndSelection(t *testing.T) {
	g, err := deck.LoadGuide(filepath.Join("..", "..", "examples", "book"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := bookexport.FromGuide(g, nil)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := audioChapters(g, b, []string{"01..02"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(selected) != 2 || selected[0].Name != "01-journey" || selected[1].Name != "02-promises" {
		t.Fatalf("chapters: %+v", selected)
	}
	text := strings.Join(audioText(selected[0]), " ")
	if !strings.Contains(text, selected[0].Title) || !strings.Contains(text, "Chapter 1") {
		t.Fatalf("missing chapter heading: %q", text)
	}
	ch := bookexport.Chapter{Title: "First", Blocks: []bookexport.Block{
		{Kind: bookexport.Para, Runs: []bookexport.Run{{Text: "This is the story."}}},
		{Kind: bookexport.Code, Text: "secret code"},
		{Kind: bookexport.Image, Caption: "Figure 1.1 · The route"},
		{Kind: bookexport.Table, Caption: "Table 1.1 · Arrival times", Rows: [][][]bookexport.Run{{{{Text: "not spoken"}}}}},
	}}
	got := strings.Join(audioText(ch), " ")
	for _, want := range []string{"First", "This is the story.", "Figure 1.1", "Table 1.1"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	for _, unwanted := range []string{"secret code", "not spoken"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("spoke %q in %q", unwanted, got)
		}
	}
}

func TestWriteM4BChapters(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg unavailable")
	}
	probe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe unavailable")
	}
	dir := t.TempDir()
	wav := filepath.Join(dir, "line.wav")
	if b, err := exec.Command(ff, "-y", "-loglevel", "error", "-f", "lavfi", "-i", "anullsrc=r=24000:cl=mono", "-t", "0.12", "-c:a", "pcm_s16le", wav).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v %s", err, b)
	}
	b := &bookexport.Book{Title: "A book", Author: "A Writer", Chapters: []bookexport.Chapter{{Name: "one", Title: "One", Blocks: []bookexport.Block{{Kind: bookexport.Para, Runs: []bookexport.Run{{Text: "First."}}}}}, {Name: "two", Title: "Two", Blocks: []bookexport.Block{{Kind: bookexport.Para, Runs: []bookexport.Run{{Text: "Second."}}}}}}}
	out := filepath.Join(dir, "book.m4b")
	if err := writeM4B(ff, fixedAudiobookVoice{wav}, webdemo.Voice{Engine: "test"}, b, b.Chapters, out); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(out); err != nil || info.Size() < 1000 {
		t.Fatalf("M4B: %v, %v", info, err)
	}
	raw, err := exec.Command(probe, "-v", "error", "-show_chapters", "-show_format", "-of", "json", out).Output()
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Chapters []struct {
			Tags struct {
				Title string `json:"title"`
			} `json:"tags"`
		} `json:"chapters"`
		Format struct {
			Tags struct{ Title, Artist string }
		}
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Chapters) != 2 || result.Chapters[0].Tags.Title != "One" || result.Chapters[1].Tags.Title != "Two" {
		t.Fatalf("chapters: %s", raw)
	}
}
