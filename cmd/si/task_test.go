package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTaskCommand(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	os.Chdir(dir)
	si := func(args ...string) (string, int) {
		var out, errb bytes.Buffer
		code := run(args, &out, &errb)
		return out.String() + errb.String(), code
	}
	if out, code := si("task", "list"); code == 0 || !strings.Contains(out, "no tasks.md") {
		t.Fatalf("list without a file: %d %s", code, out)
	}
	for _, c := range [][]string{
		{"task", "add", "remove the background"},
		{"task", "add", "project", "Simple Ideas"},
		{"task", "add", "get some promo", "--project", "1", "--priority", "high", "--who", "@ana"},
		{"task", "modify", "get some ideas for a new promo", "--task", "2"},
		{"task", "start", "2"},
		{"task", "done", "2"},
	} {
		if out, code := si(c...); code != 0 {
			t.Fatalf("%v: %d %s", c, code, out)
		}
	}
	os.Mkdir("sub", 0o755)
	os.Chdir("sub") // found from a folder below
	out, _ := si("task", "list", "--all")
	for _, want := range []string{"Inbox", "#1", "remove the background", "Simple Ideas · project 1", "get some ideas for a new promo", "3 tasks"} {
		if want == "3 tasks" {
			want = "2 tasks · 1 to do · 0 doing · 1 done (50%)"
		}
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if out, code := si("task", "list", "--output", "html"); code != 0 || !strings.Contains(out, "tasks.html") {
		t.Fatalf("html: %d %s", code, out)
	}
	page, _ := os.ReadFile("tasks.html")
	if !bytes.Contains(page, []byte("si-dia")) && !bytes.Contains(page, []byte("kanban")) {
		t.Error("the page has no board")
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "tasks.md"))
	if s := string(raw); !strings.Contains(s, "- [x] #2 get some ideas for a new promo · high · @ana · ") || !strings.Contains(s, " · done 2") { // start then done may add "spent 1m" between
		t.Errorf("file:\n%s", raw)
	}
	if out, code := si("task", "done", "9"); code == 0 || !strings.Contains(out, "no task #9") {
		t.Errorf("done 9: %d %s", code, out)
	}
	if out, code := si("task", "add", "x", "--priority", "urgent"); code == 0 || !strings.Contains(out, "--priority") {
		t.Errorf("bad priority: %d %s", code, out)
	}
}
