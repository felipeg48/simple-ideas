package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Attribution is a human correction, never guessed from a voice sample.
func meetingSetSpeaker(folder, id, name string) error {
	if strings.TrimSpace(name) != name || strings.ContainsAny(name, "\r\n<>") || len(name) > 100 {
		return errors.New("speaker name must be one plain line of at most 100 characters")
	}
	t, err := meetingLoadTranscript(folder)
	if err != nil {
		return err
	}
	found := false
	for i := range t.Segments {
		if t.Segments[i].ID == id {
			t.Segments[i].Speaker = name
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("unknown segment %q", id)
	}
	data, _ := json.MarshalIndent(t, "", "  ")
	jsonPath := filepath.Join(folder, "transcript.json")
	mdPath := filepath.Join(folder, "transcript.md")
	// Both representations are written privately. The JSON is authoritative;
	// rerunning this command repairs Markdown after an interrupted write.
	if err := meetingReplace(jsonPath, append(data, '\n')); err != nil {
		return err
	}
	return meetingReplace(mdPath, []byte(t.Markdown()))
}

func meetingReplace(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".si-meeting-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(data)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
