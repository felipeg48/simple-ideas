package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMeetingTranscriptionStorage(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "recording.wav")
	media := []byte("synthetic media bytes")
	if err := os.WriteFile(source, media, 0600); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, "meeting")
	vtt := []byte("WEBVTT\n\n00:01.000 --> 00:02.000\nWe agreed to try it.\n")
	if err := meetingSaveTranscription(source, filepath.Base(source), folder, "mlx-whisper", "cached-model", "en", vtt); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"recording.wav": string(media), "transcript.vtt": string(vtt)} {
		got, err := os.ReadFile(filepath.Join(folder, name))
		if err != nil || string(got) != want {
			t.Fatalf("%s: %q %v", name, got, err)
		}
	}
	md, err := os.ReadFile(filepath.Join(folder, "transcript.md"))
	if err != nil || !strings.Contains(string(md), "speaker unknown") {
		t.Fatalf("transcript: %q %v", md, err)
	}
	meta, err := os.ReadFile(filepath.Join(folder, "transcription.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m meetingTranscription
	if err = json.Unmarshal(meta, &m); err != nil || m.Engine != "mlx-whisper" || m.Model != "cached-model" {
		t.Fatalf("metadata: %+v %v", m, err)
	}
	if err = meetingSaveTranscription(source, filepath.Base(source), folder, "mlx-whisper", "cached-model", "en", vtt); err == nil {
		t.Fatal("overwrote existing meeting")
	}
	bad := filepath.Join(dir, "invalid")
	if err = meetingSaveTranscription(source, filepath.Base(source), bad, "mlx-whisper", "cached-model", "en", []byte("not a transcript")); err == nil {
		t.Fatal("accepted bad VTT")
	}
	if _, err = os.Stat(bad); !os.IsNotExist(err) {
		t.Fatalf("created failed meeting: %v", err)
	}
}

func TestMeetingTranscriptionArguments(t *testing.T) {
	file, flags, err := meetingTranscribePositional([]string{"--engine", "mlx-whisper", "audio.wav", "--language=en", "-o", "meeting"})
	if err != nil || file != "audio.wav" || len(flags) != 5 {
		t.Fatalf("%q %q %v", file, flags, err)
	}
	if _, _, err = meetingTranscribePositional([]string{"audio.wav", "another.wav"}); err == nil {
		t.Fatal("accepted two inputs")
	}
	if _, _, err = meetingEngine("unsupported", ""); err == nil {
		t.Fatal("accepted unknown engine")
	}
}

func TestMeetingSpeakerCorrection(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.vtt")
	if err := os.WriteFile(source, []byte("WEBVTT\n\n00:01.000 --> 00:02.000\nWe agreed.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, "meeting")
	if err := meetingImport(source, folder); err != nil {
		t.Fatal(err)
	}
	if err := meetingSetSpeaker(folder, "S001", "Maya"); err != nil {
		t.Fatal(err)
	}
	tx, err := meetingLoadTranscript(folder)
	if err != nil || tx.Segments[0].Speaker != "Maya" {
		t.Fatalf("attribution: %+v %v", tx, err)
	}
	md, err := os.ReadFile(filepath.Join(folder, "transcript.md"))
	if err != nil || !strings.Contains(string(md), "Maya") {
		t.Fatalf("Markdown: %s %v", md, err)
	}
	if err := meetingSetSpeaker(folder, "S001", "unknown"); err != nil {
		t.Fatal(err)
	}
	if err := meetingSetSpeaker(folder, "S999", "Maya"); err == nil {
		t.Fatal("accepted unknown ID")
	}
}
