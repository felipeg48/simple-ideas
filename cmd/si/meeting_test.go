package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMeetingWorkflow(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "meeting.txt")
	if err := os.WriteFile(source, []byte("[00:01] Ana: We decided to run a pilot.\n[00:02] Ben: I will write the consent copy.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, "record")
	var out, errOut bytes.Buffer
	call := func(args ...string) int { out.Reset(); errOut.Reset(); return runMeeting(args, &out, &errOut) }
	if code := call("import", source, "-o", folder); code != 0 {
		t.Fatal(errOut.String())
	}
	if code := call("draft", folder); code != 0 || !strings.Contains(out.String(), "S001") {
		t.Fatalf("prompt: %d %s", code, errOut.String())
	}
	draft := `{"title":"Pilot","summary":[{"text":"A pilot was agreed","evidence":["S001"]}],"decisions":[{"text":"Run a pilot","evidence":["S001"]}],"actions":[{"text":"Write consent copy","owner":"Ben","evidence":["S002"]}],"topics":[{"text":"Pilot","evidence":["S001"]}],"next_agenda":[{"text":"Review pilot","evidence":["S001"]}]}`
	if err := os.WriteFile(filepath.Join(folder, "draft.json"), []byte(draft), 0600); err != nil {
		t.Fatal(err)
	}
	if code := call("review", folder); code != 0 || !strings.Contains(out.String(), "S002: I will write") {
		t.Fatalf("review: %d %s", code, errOut.String())
	}
	if code := call("approve", folder); code != 0 {
		t.Fatal(errOut.String())
	}
	if code := call("approve", folder); code != 0 {
		t.Fatalf("idempotent approval: %s", errOut.String())
	}
	task, err := os.ReadFile(filepath.Join(folder, "approved", "tasks.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(task), "type: task") || !strings.Contains(string(task), "transcript.md#s002") {
		t.Fatal(string(task))
	}
	for _, name := range []string{"tasks.md", "mindmap.md"} {
		out.Reset()
		errOut.Reset()
		if code := run([]string{"check", filepath.Join(folder, "approved", name)}, &out, &errOut); code != 0 {
			t.Fatalf("si check %s: %d %s %s", name, code, out.String(), errOut.String())
		}
	}
	if err := os.WriteFile(filepath.Join(folder, "approved", "tasks.md"), []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if code := call("approve", folder); code == 0 {
		t.Fatal("overwrote edited output")
	}
}

func TestMeetingUnfence(t *testing.T) {
	for in, want := range map[string]string{
		"```json\n{\"a\":1}\n```\n": "{\"a\":1}\n",
		"```\n{}\n```":              "{}\n",
		"{\"a\":1}":                 "{\"a\":1}",
		"note ```{}```":             "note ```{}```",
	} {
		if got := string(meetingUnfence([]byte(in))); got != want {
			t.Errorf("meetingUnfence(%q) = %q, want %q", in, got, want)
		}
	}
}
