package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReadYouTubeTxt(t *testing.T) {
	v, err := ReadYouTubeTxt(strings.NewReader(`TITLE
Flash cards from Markdown

DESCRIPTION
One file, a deck of cards.

Chapters:
0:00 Write the cards

TAGS
markdown, flash cards ,  si

FILES
Video: flash-cards.mp4 (or flash-cards.captions.mp4 with captions burnt in)
Subtitles: flash-cards.srt (English)

PUBLISH
Sunday 2026-12-06 10:00 (the founder's call)
`))
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 12, 6, 10, 0, 0, 0, time.Local)
	if v.Title != "Flash cards from Markdown" || !strings.HasSuffix(v.Description, "0:00 Write the cards") ||
		strings.Join(v.Tags, "|") != "markdown|flash cards|si" || v.File != "flash-cards.mp4" ||
		v.Subtitles != "flash-cards.srt" || !v.PublishAt.Equal(want) {
		t.Fatalf("got %+v", v)
	}
	if v, err := ReadYouTubeTxt(strings.NewReader("TITLE\nx\n\nPUBLISH\nNow, as the first video\n")); err != nil || !v.PublishAt.IsZero() {
		t.Errorf("PUBLISH now: %v %v", v.PublishAt, err)
	}
	for _, bad := range []string{"DESCRIPTION\nno title\n", "TITLE\n" + strings.Repeat("x", 101) + "\n", "TITLE\na <b> c\n"} {
		if _, err := ReadYouTubeTxt(strings.NewReader(bad)); err == nil {
			t.Errorf("no error for %q", bad)
		}
	}
}

func TestYouTubePublish(t *testing.T) {
	dir := t.TempDir()
	video, srt := filepath.Join(dir, "v.mp4"), filepath.Join(dir, "v.srt")
	os.WriteFile(video, bytes.Repeat([]byte("v"), 3000), 0o644)
	os.WriteFile(srt, []byte("1\n00:00:00,000 --> 00:00:01,000\nHi\n"), 0o644)

	var meta map[string]any
	var put int
	var capSnippet map[string]any
	var capFile, thumb string
	png := filepath.Join(dir, "t.png")
	os.WriteFile(png, []byte("PNGDATA"), 0o644)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/token":
			r.ParseForm()
			if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("refresh_token") != "R" || r.Form.Get("client_secret") != "S" {
				w.WriteHeader(400)
				io.WriteString(w, `{"error":"invalid_grant"}`)
				return
			}
			io.WriteString(w, `{"access_token":"A"}`)
		case r.URL.Path == "/upload/youtube/v3/videos" && r.Method == "POST":
			if r.Header.Get("Authorization") != "Bearer A" || r.Header.Get("X-Upload-Content-Length") != "3000" || r.URL.Query().Get("uploadType") != "resumable" {
				t.Errorf("start: %v %v", r.Header, r.URL)
			}
			json.NewDecoder(r.Body).Decode(&meta)
			w.Header().Set("Location", srv.URL+"/session/1")
		case r.URL.Path == "/session/1" && r.Method == "PUT":
			b, _ := io.ReadAll(r.Body)
			put = len(b)
			io.WriteString(w, `{"id":"VID"}`)
		case r.URL.Path == "/upload/youtube/v3/thumbnails/set":
			b, _ := io.ReadAll(r.Body)
			thumb = r.URL.Query().Get("videoId") + " " + r.Header.Get("Content-Type") + " " + string(b)
			io.WriteString(w, `{}`)
		case r.URL.Path == "/upload/youtube/v3/captions":
			_, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			mr := multipart.NewReader(r.Body, params["boundary"])
			p, _ := mr.NextPart()
			json.NewDecoder(p).Decode(&capSnippet)
			p, _ = mr.NextPart()
			b, _ := io.ReadAll(p)
			capFile = string(b)
			io.WriteString(w, `{"id":"CAP"}`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	y := NewYouTube("")
	y.API, y.OAuth = srv.URL, srv.URL
	ctx := context.Background()
	if err := y.Refresh(ctx, "C", "S", "bad"); err == nil || !strings.Contains(err.Error(), "si publish login youtube") {
		t.Fatalf("bad refresh token: %v", err)
	}
	if err := y.Refresh(ctx, "C", "S", "R"); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	var bar bytes.Buffer
	id, err := y.Publish(ctx, Video{File: video, Title: "T", Description: "D", Tags: []string{"a"}, PublishAt: at, Subtitles: srt, Thumbnail: png}, nil, &bar)
	if err != nil || id != "VID" {
		t.Fatalf("publish: %q %v", id, err)
	}
	st := meta["status"].(map[string]any)
	if st["privacyStatus"] != "private" || st["publishAt"] != "2026-12-06T10:00:00Z" || meta["snippet"].(map[string]any)["title"] != "T" {
		t.Errorf("metadata %v", meta)
	}
	if put != 3000 || bar.Len() != 3000 {
		t.Errorf("put %d bytes, progress saw %d", put, bar.Len())
	}
	if thumb != "VID image/png PNGDATA" {
		t.Errorf("thumbnail %q", thumb)
	}
	if capSnippet["snippet"].(map[string]any)["videoId"] != "VID" || !strings.Contains(capFile, "Hi") {
		t.Errorf("captions %v %q", capSnippet, capFile)
	}

	// a dry run sends nothing and masks the token
	var dry bytes.Buffer
	put = 0
	if _, err := y.Publish(ctx, Video{File: video, Title: "T", Privacy: "private", Subtitles: srt}, &dry, nil); err != nil {
		t.Fatal(err)
	}
	if put != 0 || strings.Contains(dry.String(), "Bearer A\n") || !strings.Contains(dry.String(), "<3000 bytes") || !strings.Contains(dry.String(), "captions") {
		t.Errorf("dry run:\n%s", dry.String())
	}
}

func TestYouTubeAuthURL(t *testing.T) {
	u := NewYouTube("").AuthURL("C", "http://127.0.0.1:8723/callback", "st", "ver")
	for _, w := range []string{"access_type=offline", "prompt=consent", "code_challenge_method=S256", "youtube.upload", "youtube.force-ssl", "client_id=C"} {
		if !strings.Contains(u, w) {
			t.Errorf("auth URL lacks %s: %s", w, u)
		}
	}
}
