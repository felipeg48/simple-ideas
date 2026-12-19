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
	if code, out, err := call("help"); code != 0 || !strings.Contains(out, "si help <command>") || !strings.Contains(out, "si --web · si --terminal") || len(strings.Split(out, "\n")) > 70 {
		t.Fatalf("index: %d %q %s", code, out, err)
	}
	if code, out, err := call("--help"); code != 0 || !strings.Contains(out, "si help all") || out == usage {
		t.Fatalf("--help is the short index: %d %s", code, err)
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

func TestHelpOptionsAndEscapes(t *testing.T) {
	for line, want := range map[string]string{
		"--mp4 [--dwell 3] also films each deck":               "--mp4 [--dwell 3]",
		"--voice <engine[:name]> narrates the video":           "--voice <engine[:name]>",
		"--handout[=slides|lines|points|notes] also prints it": "--handout[=slides|lines|points|notes]",
		"--md --docx --rtf --epub  a book, guide or article":   "--md --docx --rtf --epub",
	} {
		if got, _ := helpOptionSyntax(line); got != want {
			t.Errorf("%q: syntax %q, want %q", line, got, want)
		}
	}
	c, _ := helpSelect(helpCatalogFromUsage(), "build")
	var build helpItem
	for _, it := range c.Topics[0].Commands {
		if strings.HasPrefix(it.Syntax, "si [build] <dir|file.md>") {
			build = it
		}
	}
	names := map[string]bool{}
	for _, o := range build.Options {
		names[strings.Fields(o.Syntax)[0]] = o.Description != ""
	}
	for _, f := range []string{"--pdf", "--mp4", "--voice", "--narration", "--autoplay[=inline]", "--dissolve"} {
		if !names[f] {
			t.Errorf("si build lacks its own %s entry: %v", f, names)
		}
	}
	md := helpMarkdown(c)
	if !strings.Contains(md, `\~/.si/cache/repos`) || !strings.Contains(md, `pdfs/\<name>.pdf`) || !strings.Contains(md, "- `--pdf`") {
		t.Errorf("markdown escapes and option list:\n%s", md[:600])
	}
	full, _ := helpSelect(helpCatalogFromUsage(), "")
	page := helpHTML(full)
	if strings.Contains(page, `class="si-doc-toc"`) {
		t.Error("the help page keeps the long contents list")
	}
	for _, want := range []string{`data-si-doc="article"`, `data-si-action="search"`, "<table>", "--voice &lt;engine[:name]&gt;", "Common topics:", `href="#build"`} {
		if !strings.Contains(page, want) {
			t.Errorf("html lacks %q", want)
		}
	}
}

func TestUsageErrorsAreShort(t *testing.T) {
	for args, want := range map[string]string{
		"buidl x.md":                 "Did you mean si build?",
		"publsh":                     "Did you mean si publish?",
		"build examples/x.md --pdff": "Did you mean --pdf?",
	} {
		var out, errb bytes.Buffer
		if code := run(strings.Fields(args), &out, &errb); code != exitUsage || !strings.Contains(errb.String(), want) || strings.Count(errb.String(), "\n") > 4 {
			t.Errorf("si %s: %d\n%s", args, code, errb.String())
		}
	}
}

func TestHelpProse(t *testing.T) {
	for in, want := range map[string]string{
		"a deck; a page (one; two); done": "A deck. A page (one; two). Done.",
		"linux/amd64 (default: here)":     "linux/amd64 (default: here).",
		"si.conf wins;":                   "si.conf wins.",
	} {
		if got := helpProse(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	var out, errb bytes.Buffer
	run(nil, &out, &errb)
	if s := out.String(); !strings.Contains(s, "si music") || strings.Count(s, "\n") > 70 {
		t.Errorf("bare si prints the short index:\n%s", s)
	}
}
