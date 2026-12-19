package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/webdemo"
)

func TestDemoWithFlags(t *testing.T) {
	dir := t.TempDir()
	ok := filepath.Join(dir, "ok.md")
	os.WriteFile(ok, []byte("---\ntype: demo\napp: http://localhost:1\n---\n\n## A\n\n- go /\n"), 0o644)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"demo", "run", ok, "--with", "captions,subtitels"}, `si demo: --with "subtitels": use captions, silent, audio`},
		{[]string{"demo", "run", ok, "--with", "captions", "--with", "nope"}, `--with "nope"`},
		{[]string{"demo", "run", ok, "--no-captions"}, "--no-captions is gone: si demo run makes no captions unless asked (--with captions)"},
		{[]string{"demo", "test", ok, "--with", "report"}, "--with and --captions are for si demo run"},
	} {
		var out, errb bytes.Buffer
		if code := run(c.args, &out, &errb); code != exitUsage || !strings.Contains(errb.String(), c.want) {
			t.Errorf("%q: exit %d, %s", c.args, code, errb.String())
		}
	}
	var fm bytes.Buffer
	bad := filepath.Join(dir, "bad.md")
	os.WriteFile(bad, []byte("---\ntype: demo\napp: http://localhost:1\nwith: clips, reprot\n---\n\n## A\n\n- go /\n"), 0o644)
	if code := run([]string{"check", bad}, &fm, &fm); code != exitProblems || !strings.Contains(fm.String(), `bad.md:4: with "reprot"`) {
		t.Errorf("si check with: %d %s", code, fm.String())
	}
}

func TestDemoWithPrecedence(t *testing.T) {
	for _, c := range []struct {
		flags       []string
		front, conf string
		want        webdemo.With
		warn, err   string
	}{
		{nil, "", "", webdemo.With{}, "", ""},
		{nil, "", "subtitles, chapters", webdemo.With{Subtitles: true, Chapters: true}, "", ""},
		{nil, "captions", "subtitles", webdemo.With{Captions: true}, "", ""},
		{[]string{"clips", "report"}, "captions", "subtitles", webdemo.With{Clips: true, Report: true}, "", ""},
		{[]string{"captions"}, "", "", webdemo.With{Captions: true}, "", ""}, // --captions
		{nil, "", "subtitles, nope", webdemo.With{}, `si.conf: demo.with "nope"`, ""},
		{[]string{"nope"}, "", "", webdemo.With{}, "", `with "nope"`},
	} {
		w, warn, err := demoWith(c.flags, c.front, c.conf)
		if w != c.want || !strings.HasPrefix(warn, c.warn) || (c.err == "") != (err == nil) || (err != nil && !strings.HasPrefix(err.Error(), c.err)) {
			t.Errorf("%q %q %q: %+v %q %v", c.flags, c.front, c.conf, w, warn, err)
		}
	}
}

func TestDemoCommand(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"demo"}, &out, &errb); code != exitUsage {
		t.Errorf("si demo: exit %d", code)
	}
	errb.Reset()
	if code := run([]string{"demo", "--help"}, &out, &errb); code != exitOK || !strings.Contains(out.String(), "si demo test") || !strings.Contains(out.String(), "--with") {
		t.Errorf("si demo --help: %d %s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"help", "all"}, &out, &errb); code != exitOK || !strings.Contains(out.String(), "si demo test") {
		t.Error("si help all does not list si demo")
	}
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.md")
	os.WriteFile(bad, []byte("---\ntype: demo\ntitle: Bad\napp: http://localhost:1\n---\n\n## A\n\n- clik \"Pay\"\n- type $SI_DEMO_TEST_UNSET into \"Password\"\n"), 0o644)
	errb.Reset()
	if code := run([]string{"check", bad}, &out, &errb); code != exitProblems || !strings.Contains(errb.String(), `bad.md:9: unknown step "clik`) || !strings.Contains(errb.String(), "$SI_DEMO_TEST_UNSET is not set") {
		t.Errorf("si check: %d %s", code, errb.String())
	}
	errb.Reset()
	if code := run([]string{"demo", "test", bad}, &out, &errb); code != exitProblems || !strings.Contains(errb.String(), "unknown step") {
		t.Errorf("si demo test on a bad script: %d %s", code, errb.String())
	}
	js := filepath.Join(dir, "ok.json")
	os.WriteFile(js, []byte(`{"type":"demo","app":"http://localhost:1","features":[{"name":"A","blocks":[{"steps":["go /"]}]}]}`), 0o644)
	out.Reset()
	if code := run([]string{"check", js}, &out, &errb); code != exitOK {
		t.Errorf("si check ok.json: %d %s", code, errb.String())
	}
	// the promo kit's keys pass si check; a bad value is a problem with its line
	os.WriteFile(filepath.Join(dir, "bed.mp3"), []byte("x"), 0o644)
	promo := filepath.Join(dir, "promo.md")
	os.WriteFile(promo, []byte("---\ntype: demo\napp: http://localhost:1\nsession: keep\nheader-offset: auto\nregion: main\nintro: Harbor · Ship on time\noutro: on\nmusic: bed.mp3 · 20%\nurl: https://harbor.example\n---\n\n## A\n\nLower-third: Ana · Ops\n\n- go /\n- click \"Buy\" in frame .shop\n"), 0o644)
	errb.Reset()
	if code := run([]string{"check", promo}, &out, &errb); code != exitOK {
		t.Errorf("si check promo.md: %d %s", code, errb.String())
	}
	os.WriteFile(promo, []byte("---\ntype: demo\napp: http://localhost:1\nsession: often\n---\n\n## A\n\n- go /\n"), 0o644)
	errb.Reset()
	if code := run([]string{"check", promo}, &out, &errb); code != exitProblems || !strings.Contains(errb.String(), "promo.md:4: session") {
		t.Errorf("si check bad session: %d %s", code, errb.String())
	}
	errb.Reset()
	if code := run([]string{"demo", "draft"}, &out, &errb); code != exitUsage || !strings.Contains(errb.String(), "one site address") {
		t.Errorf("si demo draft with no site: %d %s", code, errb.String())
	}
}
