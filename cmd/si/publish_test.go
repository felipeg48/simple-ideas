package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

func TestPublishDryRun(t *testing.T) {
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(t.TempDir(), "si.conf"))
	ex := filepath.Join("..", "..", "examples")
	var out, errb bytes.Buffer
	if code := run([]string{"publish", filepath.Join(ex, "showcase.md"), "--to", "linkedin"}, &out, &errb); code != 0 {
		t.Fatalf("deck dry run: %d %s", code, errb.String())
	}
	s := out.String()
	for _, want := range []string{"Dry run", "POST https://api.linkedin.com/rest/documents?action=initializeUpload", "POST https://api.linkedin.com/rest/posts", `"title": "`, "urn:li:person:<you>"} {
		if !strings.Contains(s, want) {
			t.Errorf("deck dry run lacks %q", want)
		}
	}
	out.Reset()
	if code := run([]string{"publish", filepath.Join(ex, "article", "retry.md"), "--to", "devto", "--base-url", "https://blog.example.com/retry"}, &out, &errb); code != 0 {
		t.Fatalf("article dry run: %d %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "POST https://dev.to/api/articles") || !strings.Contains(out.String(), `"published": false`) {
		t.Errorf("devto dry run:\n%s", out.String())
	}
	out.Reset()
	if code := run([]string{"publish", filepath.Join(ex, "article", "retry.md"), "--to", "linkedin"}, &out, &errb); code != 0 || !strings.Contains(out.String(), `"source": "https://northwind.example/engineering/one-retry"`) ||
		!strings.Contains(out.String(), "/rest/images?action=initializeUpload") || !strings.Contains(out.String(), `"thumbnail": "urn:li:image:from-initializeUpload"`) {
		t.Errorf("an article with canonical: goes to LinkedIn as a link post: %d %s", code, out.String())
	}
	bare := filepath.Join(t.TempDir(), "a.md")
	os.WriteFile(bare, []byte("---\ntype: article\ntitle: A\n---\n# A\n\nText.\n"), 0o644)
	errb.Reset()
	if code := run([]string{"publish", bare, "--to", "linkedin"}, &out, &errb); code != exitUsage || !strings.Contains(errb.String(), "--url") {
		t.Errorf("an article to LinkedIn without --url: %d %s", code, errb.String())
	}
	errb.Reset()
	if code := run([]string{"publish", filepath.Join(ex, "article", "retry.md"), "--to", "devto", "--yes"}, &out, &errb); code != exitProblems || !strings.Contains(errb.String(), "si publish login devto") {
		t.Errorf("--yes without a login: %d %s", code, errb.String())
	}
}

func TestArticleFor(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	os.WriteFile(p, []byte("---\ntype: article\ntitle: Retry\ndescription: Why\ntags: go, sql\n---\n# Retry\n\nSee ![van](img/van.png) and [next](next.md) or [web](https://x.dev).\n"), 0o644)
	d, err := deck.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	a, warns := articleFor(d, "https://me.dev/retry/", "https://me.dev/retry")
	if strings.Contains(a.Body, "# Retry") || !strings.Contains(a.Body, "![van](https://me.dev/retry/img/van.png)") || !strings.Contains(a.Body, "[next](https://me.dev/retry/next.html)") || !strings.Contains(a.Body, "(https://x.dev)") {
		t.Errorf("body:\n%s", a.Body)
	}
	if len(warns) != 0 || strings.Join(a.Tags, "|") != "go|sql" || a.Description != "Why" || a.Canonical != "https://me.dev/retry" {
		t.Errorf("%v %+v", warns, a)
	}
	if _, warns := articleFor(d, "", ""); len(warns) != 1 || !strings.Contains(warns[0], "img/van.png") {
		t.Errorf("relative image without --base-url should warn: %v", warns)
	}
}

func TestPublishInstagramDryRun(t *testing.T) {
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(t.TempDir(), "si.conf"))
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "r.mp4"), []byte("mp4"), 0o644)
	os.WriteFile(filepath.Join(dir, "youtube.txt"), []byte("TITLE\nT\n\nDESCRIPTION\nOne file in #si\n\nFILES\nVideo: r.mp4 (1080×1920)\n"), 0o644)
	var out, errb bytes.Buffer
	if code := run([]string{"publish", dir, "--to", "instagram"}, &out, &errb); code != 0 {
		t.Fatalf("dry run: %d %s", code, errb.String())
	}
	for _, want := range []string{"Dry run", `"media_type": "REELS"`, `"caption": "One file in #si"`, "rupload.facebook.com", "/media_publish"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("dry run lacks %q:\n%s", want, out.String())
		}
	}
	errb.Reset()
	if code := run([]string{"publish", dir, "--to", "instagram", "--yes"}, &out, &errb); code != exitProblems || !strings.Contains(errb.String(), "si publish login instagram") {
		t.Errorf("--yes without a login: %d %s", code, errb.String())
	}
	errb.Reset()
	if code := run([]string{"publish", "login", "instagram", "--token", "x"}, &out, &errb); code != exitUsage || !strings.Contains(errb.String(), "--user-id") {
		t.Errorf("login without --user-id: %d %s", code, errb.String())
	}
}

func TestPublishPost(t *testing.T) {
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(t.TempDir(), "si.conf"))
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "r.mp4"), []byte("mp4"), 0o644)
	os.WriteFile(filepath.Join(dir, "post.md"), []byte("---\ntype: post\nto: youtube, instagram\nvideo: r.mp4\ntags: markdown\n---\n\n# One file in\n\nShared text.\n\n## YouTube\n#Shorts\n\n## Instagram\n#opensource\n"), 0o644)
	var out, errb bytes.Buffer
	if code := run([]string{"publish", dir}, &out, &errb); code != 0 {
		t.Fatalf("dry run: %d %s", code, errb.String())
	}
	s := out.String()
	for _, want := range []string{"── YouTube ──", `"title": "One file in"`, "Shared text.\\n\\n#Shorts", "── Instagram ──", `"caption": "Shared text.\n\n#opensource"`} {
		if !strings.Contains(s, want) {
			t.Errorf("dry run lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, `"caption": "Shared text.\n\n#Shorts`) {
		t.Error("YouTube's own text went to Instagram")
	}
	os.WriteFile(filepath.Join(dir, "r.credits.txt"), []byte("Music: \"Hackbeat\" by Kevin MacLeod\n"), 0o644)
	out.Reset()
	if code := run([]string{"publish", dir, "--to", "instagram"}, &out, &errb); code != 0 || strings.Contains(out.String(), "YouTube") || !strings.Contains(out.String(), `#opensource\n\nMusic: \"Hackbeat\" by Kevin MacLeod"`) {
		t.Errorf("--to instagram: %d\n%s", code, out.String())
	}
	errb.Reset()
	if code := run([]string{"publish", dir, "--to", "tiktok"}, &out, &errb); code != exitUsage {
		t.Errorf("--to tiktok: %d %s", code, errb.String())
	}
	os.WriteFile(filepath.Join(dir, "post.md"), []byte("---\ntype: post\nto: instagram\nvideo: r.mp4\npublish: 2099-01-01 10:00\n---\n\n# T\n\nText.\n"), 0o644)
	out.Reset()
	if code := run([]string{"publish", dir}, &out, &errb); code != 0 || !strings.Contains(out.String(), "not yet") || strings.Contains(out.String(), "/media") {
		t.Errorf("a future date waits: %d\n%s", code, out.String())
	}
}

func TestPublishPostSendsOnlyWhatIsNew(t *testing.T) {
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(t.TempDir(), "si.conf"))
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "r.mp4"), []byte("mp4"), 0o644)
	os.WriteFile(filepath.Join(dir, "cover.png"), []byte("png"), 0o644)
	post := filepath.Join(dir, "post.md")
	os.WriteFile(post, []byte("---\ntype: post\nto: youtube, instagram\nvideo: r.mp4\nthumbnail: cover.png\nyoutube: https://youtu.be/VID123\ninstagram: https://www.instagram.com/reel/ABC/\n---\n\n# T\n\nText.\n"), 0o644)
	var out, errb bytes.Buffer
	if code := run([]string{"publish", dir}, &out, &errb); code != 0 {
		t.Fatalf("follow-up dry run: %d %s", code, errb.String())
	}
	s := out.String()
	if !strings.Contains(s, "thumbnails/set?videoId=VID123") || strings.Contains(s, "/upload/youtube/v3/videos") || strings.Contains(s, "/media_publish") || !strings.Contains(s, "Already posted: https://www.instagram.com/reel/ABC/") {
		t.Errorf("a posted video sends only its new thumbnail:\n%s", s)
	}
	sum, _ := fileSum12(filepath.Join(dir, "cover.png"))
	if err := deck.SetPostKey(post, "youtube-thumbnail", sum); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := run([]string{"publish", dir, "--to", "youtube"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "Nothing new to send") || strings.Contains(out.String(), "thumbnails/set") {
		t.Errorf("nothing new: %d\n%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"publish", dir, "--to", "youtube", "--again"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "/upload/youtube/v3/videos") {
		t.Errorf("--again uploads the video: %d\n%s", code, out.String())
	}
}
