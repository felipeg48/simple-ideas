package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/tools"
)

// TestPublishCourseSkillJarDryRun: a dry run writes the files Skilljar
// fetches (one SCORM package per slides, lab and quiz lesson, the video),
// prints the requests, sends nothing, saves no ids and never publishes an
// instructor demo; without --base-url the files are uploaded.
func TestPublishCourseSkillJarDryRun(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(tmp, "si.conf"))
	src := filepath.Join(tmp, "web101")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"new", src, "--type", "course"}, &stdout, &stderr); code != 0 {
		t.Fatalf("new: %s", stderr.String())
	}
	stdout.Reset()
	if code := run([]string{"publish", src, "--to", "skilljar", "--base-url", "https://files.example/web101/"}, &stdout, &stderr); code != 0 {
		t.Fatalf("dry run: %d\n%s", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{"Dry run", "POST https://api.skilljar.com/v1/courses", `"type": "SECTION"`, `"type": "HTML"`,
		`"content_url": "https://files.example/web101/02-html-quiz-scorm12.zip"`, `"content_url": "https://files.example/web101/01-web-page-load.mp4"`} {
		if !strings.Contains(out, want) {
			t.Errorf("the dry run lacks %q", want)
		}
	}
	if strings.Contains(out, "Inspect a page live") || strings.Contains(out, "inspect") {
		t.Error("an instructor demo is never published")
	}
	if _, err := os.Stat(sjIDs(src)); err == nil {
		t.Error("a dry run saves no ids")
	}
	checkManifest(t, filepath.Join(sjFiles(src), "02-html-quiz-scorm12.zip"))
	if code := run([]string{"publish", "login", "skilljar", "--token", "sk-secret"}, &stdout, &stderr); code != 0 {
		t.Fatalf("login: %s", stderr.String())
	}
	if fi, err := os.Stat(filepath.Join(tmp, "si.conf")); err != nil || runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Errorf("the login file has owner-only permissions on Unix: %v %v", fi, err)
	}
	stdout.Reset()
	stderr.Reset()
	// without --base-url and without cloudflared the files are uploaded (#50)
	sjTunnel = func() bool { return false }
	// (a video as an asset, a package as an asset whose signed download URL
	// makes the web package)
	defer func() { sjTunnel = func() bool { return tools.Find("cloudflared") != "" } }()
	if code := run([]string{"publish", src, "--to", "skilljar"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "-scorm12.zip (") || !strings.Contains(stdout.String(), "uploaded)") || !strings.Contains(stdout.String(), "GET https://api.skilljar.com/v1/assets/") || !strings.Contains(stdout.String(), `"content_url": "<the signed download URL>"`) {
		t.Errorf("upload dry run: %d %s %s", code, stdout.String(), stderr.String())
	}
	// with cloudflared Skilljar fetches them through a temporary tunnel (#51)
	sjTunnel = func() bool { return true }
	stdout.Reset()
	if code := run([]string{"publish", src, "--to", "skilljar"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), `"content_url": "https://<a temporary tunnel>.trycloudflare.com/<random key>/01-web-journey-scorm12.zip"`) || strings.Contains(stdout.String(), "uploaded)") {
		t.Errorf("tunnel dry run: %d %s", code, stdout.String())
	}
	if strings.Contains(stdout.String()+stderr.String(), "sk-secret") {
		t.Error("the key is never printed")
	}
}
