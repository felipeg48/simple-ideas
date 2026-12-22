package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/publish"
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
	stdout.Reset() // --domain also publishes it to that domain (#53)
	if code := run([]string{"publish", src, "--to", "skilljar", "--base-url", "https://files.example/web101/", "--domain", "academy.example.com", "--slug", "web-101", "--catalog"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "POST https://api.skilljar.com/v1/domains/academy.example.com/published-courses") || !strings.Contains(stdout.String(), `"slug": "web-101"`) || !strings.Contains(stdout.String(), `"hidden": false`) {
		t.Errorf("--domain dry run: %d %s %s", code, stdout.String(), stderr.String())
	}
	if out := stdout.String(); !strings.Contains(out, "\"course\": {\n") || !strings.Contains(out, `"id": "<new course id>"`) {
		t.Errorf("the course goes as an object, {\"id\": …} (#55):\n%s", out)
	}
	if code := run([]string{"publish", src, "--to", "skilljar", "--domain", "academy.example.com", "--slug", "Web_101"}, &stdout, &stderr); code == 0 {
		t.Error("a slug Skilljar refuses is refused before anything is sent")
	}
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

// TestSkilljarCommand (#53): si skilljar get/publish/unpublish/rm on a course
// folder (its id from the ids file) or an id; the writes are dry runs unless
// --yes; rm --yes forgets the course in the ids file; bad input is refused.
func TestSkilljarCommand(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(tmp, "si.conf"))
	var steps []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		steps = append(steps, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.Method == "DELETE":
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/courses/c9":
			w.Write([]byte(`{"id":"c9","title":"Web 101"}`))
		case r.URL.Path == "/domains":
			w.Write([]byte(`{"results":[{"name":"academy.example.com"}]}`))
		case strings.HasSuffix(r.URL.Path, "/published-courses") && r.Method == "GET":
			w.Write([]byte(`{"results":[{"id":"p1","slug":"web-101","course_url":"https://academy.example.com/web-101"}]}`))
		default:
			w.Write([]byte(`{"results":[]}`))
		}
	}))
	defer srv.Close()
	newSkillJar = func(key string) *publish.SkillJar { return &publish.SkillJar{API: srv.URL, Key: key} }
	defer func() { newSkillJar = publish.NewSkillJar }()
	course := filepath.Join(tmp, "web101")
	(&publish.SJIDs{Course: "c9", Lessons: map[string]string{"a": "l1"}, Contents: map[string]string{"v": "h a1"}}).Save(sjIDs(course))
	var stdout, stderr bytes.Buffer
	si := func(args ...string) int {
		stdout.Reset()
		stderr.Reset()
		steps = nil
		return run(args, &stdout, &stderr)
	}
	if si("skilljar", "get", course) == 0 {
		t.Error("a read needs a login")
	}
	if si("publish", "login", "skilljar", "--token", "sk-secret") != 0 {
		t.Fatal(stderr.String())
	}
	if si("skilljar", "get", course) != 0 || !strings.Contains(stdout.String(), "published: academy.example.com /web-101 https://academy.example.com/web-101") {
		t.Errorf("get: %s %s", stdout.String(), stderr.String())
	}
	if si("skilljar", "publish", course) == 0 || !strings.Contains(stderr.String(), "--domain") {
		t.Errorf("publish without --domain: %s", stderr.String())
	}
	if si("skilljar", "rm", "../etc") == 0 {
		t.Error("a path that is no folder and no id is refused")
	}
	if si("skilljar", "unpublish", course, "--domain", "academy.example.com") != 0 || len(steps) != 0 || !strings.Contains(stdout.String(), "Dry run") {
		t.Errorf("dry unpublish sent %v: %s", steps, stdout.String())
	}
	if si("skilljar", "unpublish", "c9", "--domain", "academy.example.com", "--yes") != 0 || strings.Join(steps, ",") != "GET /domains/academy.example.com/published-courses?course__id=c9,DELETE /domains/academy.example.com/published-courses/p1" {
		t.Errorf("unpublish: %v %s", steps, stderr.String())
	}
	if si("skilljar", "rm", course, "--yes") != 0 || strings.Join(steps, ",") != "DELETE /courses/c9" {
		t.Errorf("rm: %v %s", steps, stderr.String())
	}
	ids, _ := publish.LoadSJIDs(sjIDs(course))
	if ids.Course != "" || len(ids.Lessons) != 0 || ids.Contents["v"] != "h a1" {
		t.Errorf("after rm the ids keep only the sent files: %+v", ids)
	}
	if si("skilljar", "get", course) == 0 || !strings.Contains(stderr.String(), "no Skilljar course yet") {
		t.Errorf("get after rm: %s", stderr.String())
	}
}

// TestPublishIntoCourse (#56): --course-id in a dry run reads the course and
// says what it holds, where it is live and what is kept or removed, and sends
// nothing but reads; a bad id is refused.
func TestPublishIntoCourse(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(tmp, "si.conf"))
	src := filepath.Join(tmp, "web101")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"new", src, "--type", "course"}, &stdout, &stderr); code != 0 {
		t.Fatalf("new: %s", stderr.String())
	}
	run([]string{"publish", "login", "skilljar", "--token", "sk-secret"}, &stdout, &stderr)
	var writes []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			writes = append(writes, r.Method+" "+r.URL.Path)
		}
		switch {
		case r.URL.Path == "/courses/c1":
			w.Write([]byte(`{"id":"c1","title":"Web 101 (live class)"}`))
		case r.URL.Path == "/lessons":
			w.Write([]byte(`{"results":[{"id":"l1","title":"Live session 1","type":"HTML","order":1},{"id":"l2","title":"Survey","type":"HTML","order":2}]}`))
		case r.URL.Path == "/domains":
			w.Write([]byte(`{"results":[{"name":"academy.example.com"}]}`))
		case strings.HasSuffix(r.URL.Path, "/published-courses"):
			w.Write([]byte(`{"results":[{"id":"p1","slug":"web-101"}]}`))
		default:
			w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()
	newSkillJar = func(key string) *publish.SkillJar { return &publish.SkillJar{API: srv.URL, Key: key} }
	defer func() { newSkillJar = publish.NewSkillJar }()
	stdout.Reset()
	stderr.Reset()
	code := run([]string{"publish", src, "--to", "skilljar", "--base-url", "https://files.example/web101/", "--course-id", "c1"}, &stdout, &stderr)
	out := stdout.String()
	for _, want := range []string{`Publishing into course c1 "Web 101 (live class)": si will replace its curriculum (2 lessons now`, "live on academy.example.com /web-101", "removed: 2", "- HTML         Survey", "si skilljar get c1 --json", "PATCH " + srv.URL + "/courses/c1", "DELETE " + srv.URL + "/lessons/l2"} {
		if !strings.Contains(out, want) {
			t.Errorf("the dry run lacks %q", want)
		}
	}
	if code != 0 || len(writes) != 0 || strings.Contains(out, "POST "+srv.URL+"/courses\n") {
		t.Errorf("dry run: code %d, writes %v, %s", code, writes, stderr.String())
	}
	if code := run([]string{"publish", src, "--to", "skilljar", "--course-id", "../x"}, &stdout, &stderr); code == 0 {
		t.Error("a bad --course-id is refused")
	}
}

// TestPublishCourseSkillJarFileURLs: --file-urls gives each file its own
// address (a signed URL of a private bucket, #57): no tunnel, no upload; a
// file without a line is refused before anything is sent.
func TestPublishCourseSkillJarFileURLs(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(tmp, "si.conf"))
	src := filepath.Join(tmp, "web101")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"new", src, "--type", "course"}, &stdout, &stderr); code != 0 {
		t.Fatalf("new: %s", stderr.String())
	}
	sjTunnel = func() bool { return true } // even with cloudflared there, no tunnel
	defer func() { sjTunnel = func() bool { return tools.Find("cloudflared") != "" } }()
	run([]string{"publish", src, "--to", "skilljar"}, &stdout, &stderr) // the dry run writes the files
	files, _ := filepath.Glob(filepath.Join(sjFiles(src), "*"))
	var lines []string
	for _, f := range files {
		n := filepath.Base(f)
		lines = append(lines, n+" https://storage.example/b/"+n+"?X-Goog-Signature=abc")
	}
	urls := filepath.Join(tmp, "urls.txt")
	os.WriteFile(urls, []byte("# signed for two hours\n"+strings.Join(lines, "\n")+"\n"), 0o644)
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"publish", src, "--to", "skilljar", "--file-urls", urls}, &stdout, &stderr); code != 0 {
		t.Fatalf("dry run: %d %s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, `"content_url": "https://storage.example/b/01-web-page-load.mp4?X-Goog-Signature=abc"`) || strings.Contains(out, "tunnel") || strings.Contains(out, "uploaded)") {
		t.Errorf("each file from its own address, no tunnel, no upload:\n%s", out)
	}
	os.WriteFile(urls, []byte(lines[0]+"\n"), 0o644)
	stderr.Reset()
	if code := run([]string{"publish", src, "--to", "skilljar", "--file-urls", urls}, &stdout, &stderr); code == 0 || !strings.Contains(stderr.String(), "no address for") {
		t.Errorf("a file without an address is refused: %d %s", code, stderr.String())
	}
}
