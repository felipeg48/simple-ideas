package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestHelpViews(t *testing.T) {
	call := func(args ...string) (int, string, string) {
		var out, err bytes.Buffer
		code := run(args, &out, &err)
		return code, out.String(), err.String()
	}
	if code, out, err := call("help"); code != 0 || !strings.Contains(out, "si help <topic>") || len(strings.Split(out, "\n")) > 25 {
		t.Fatalf("index: %d %q %s", code, out, err)
	}
	if code, out, err := call("--help"); code != 0 || out != usage {
		t.Fatalf("legacy --help changed: %d %s", code, err)
	}
	if code, out, err := call("help", "all"); code != 0 || out != usage {
		t.Fatalf("help all: %d %s", code, err)
	}
	if code, out, err := call("help", "build"); code != 0 || !strings.Contains(out, "--audio") || strings.Contains(out, "si voice say") {
		t.Fatalf("build topic: %d %q %s", code, out, err)
	}
	if code, out, err := call("help", "book"); code != 0 || !strings.Contains(out, "--audio") {
		t.Fatalf("book alias: %d %q %s", code, out, err)
	}
	if code, out, err := call("help", "--pretty"); code != 0 || out != usage {
		t.Fatalf("piped pretty: %d %s", code, err)
	}
	for _, args := range [][]string{{"help", "bad-topic"}, {"help", "--format", "xml"}, {"help", "--pretty", "--format", "json"}, {"help", "build", "voice"}} {
		if code, _, _ := call(args...); code != exitUsage {
			t.Errorf("%v: exit %d, want usage error", args, code)
		}
	}
}

func TestHelpMachineFormats(t *testing.T) {
	var out, err bytes.Buffer
	if code := run([]string{"help", "--format", "json"}, &out, &err); code != 0 {
		t.Fatalf("JSON: %d %s", code, err.String())
	}
	var c helpCatalog
	if e := json.Unmarshal(out.Bytes(), &c); e != nil {
		t.Fatal(e)
	}
	if c.SchemaVersion != 1 || c.Version != version || len(c.Topics) < 20 || len(c.Flags) < 10 {
		t.Fatalf("catalog: %+v", c)
	}
	out.Reset()
	if code := run([]string{"help", "voice", "--format", "json"}, &out, &err); code != 0 {
		t.Fatalf("scoped JSON: %d %s", code, err.String())
	}
	c = helpCatalog{}
	if e := json.Unmarshal(out.Bytes(), &c); e != nil || len(c.Topics) != 1 || c.Topics[0].Name != "voice" || len(c.Flags) != 0 {
		t.Fatalf("scoped catalog: %+v, %v", c, e)
	}
	out.Reset()
	if code := run([]string{"help", "--format", "tab"}, &out, &err); code != 0 || !strings.HasPrefix(out.String(), "kind\ttopic\tsyntax\tdescription\n") || !strings.Contains(out.String(), "command\tvoice\tsi voice say") {
		t.Fatalf("tab: %d %q %s", code, out.String()[:min(out.Len(), 200)], err.String())
	}
	out.Reset()
	if code := run([]string{"help", "--format", "html"}, &out, &err); code != 0 || !strings.HasPrefix(out.String(), "<!doctype html>") || !strings.Contains(out.String(), "type=\"search\"") || strings.Contains(out.String(), "<script src=") {
		t.Fatalf("HTML: %d %s", code, err.String())
	}
}
