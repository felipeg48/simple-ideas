package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInstagramPublishReel(t *testing.T) {
	video := filepath.Join(t.TempDir(), "r.mp4")
	os.WriteFile(video, bytes.Repeat([]byte("v"), 2048), 0o644)

	var got, tries int
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if tries++; tries == 1 { // Meta's first answer into a new container
			w.WriteHeader(400)
			io.WriteString(w, `{"debug_info":{"retriable":false,"type":"ProcessingFailedError","message":"Request processing failed"}}`)
			return
		}
		if r.Header.Get("Authorization") != "OAuth TOK" || r.Header.Get("offset") != "0" || r.Header.Get("file_size") != "2048" {
			t.Errorf("upload headers %v", r.Header)
		}
		b, _ := io.ReadAll(r.Body)
		got = len(b)
		io.WriteString(w, `{"success":true}`)
	}))
	defer up.Close()
	upHost := strings.TrimPrefix(up.URL, "https://")

	var create, publish map[string]any
	polls := 0
	uri := up.URL + "/ig-api-upload/v27.0/C1"
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "OAuth TOK" {
			t.Errorf("no token on %s", r.URL)
		}
		switch r.URL.Path {
		case "/1784/content_publishing_limit":
			io.WriteString(w, `{"data":[{"quota_usage":2,"config":{"quota_total":100}}]}`)
		case "/1784/media":
			json.NewDecoder(r.Body).Decode(&create)
			json.NewEncoder(w).Encode(map[string]string{"id": "C1", "uri": uri})
		case "/C1":
			polls++
			if polls < 2 {
				io.WriteString(w, `{"status_code":"IN_PROGRESS"}`)
				return
			}
			io.WriteString(w, `{"status_code":"FINISHED"}`)
		case "/1784/media_publish":
			json.NewDecoder(r.Body).Decode(&publish)
			io.WriteString(w, `{"id":"M9"}`)
		case "/M9":
			io.WriteString(w, `{"permalink":"https://www.instagram.com/reel/abc/"}`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
			w.WriteHeader(404)
		}
	}))
	defer api.Close()

	g := NewInstagram("TOK", "1784")
	g.API, g.Rupload, g.Poll, g.Retry, g.Upload = api.URL, upHost, time.Millisecond, time.Millisecond, up.Client()
	ctx := context.Background()
	if used, total, err := g.Quota(ctx); err != nil || used != 2 || total != 100 {
		t.Fatalf("quota %d/%d %v", used, total, err)
	}
	var bar bytes.Buffer
	id, link, err := g.PublishReel(ctx, video, "Hi #si", nil, &bar)
	if err != nil || id != "M9" || link != "https://www.instagram.com/reel/abc/" {
		t.Fatalf("publish: %q %q %v", id, link, err)
	}
	if create["media_type"] != "REELS" || create["upload_type"] != "resumable" || create["caption"] != "Hi #si" || publish["creation_id"] != "C1" {
		t.Errorf("create %v publish %v", create, publish)
	}
	if got != 2048 || polls != 2 || tries != 2 {
		t.Errorf("uploaded %d, polls %d, tries %d", got, polls, tries)
	}

	// an upload address on another host never gets the token
	uri = "https://evil.example/ig-api-upload/v27.0/C1"
	got = 0
	if _, _, err := g.PublishReel(ctx, video, "Hi", nil, nil); err == nil || !strings.Contains(err.Error(), "refusing") || got != 0 {
		t.Errorf("foreign upload address: %v", err)
	}

	// a dry run sends nothing and masks the token
	var dry bytes.Buffer
	d := NewInstagram("SECRETTOKEN", "1784")
	if _, _, err := d.PublishReel(ctx, video, "Hi", &dry, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(dry.String(), "SECRETTOKEN") || !strings.Contains(dry.String(), "<2048 bytes") || !strings.Contains(dry.String(), "media_publish") {
		t.Errorf("dry run:\n%s", dry.String())
	}
}

func TestInstagramWaitError(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status_code":"ERROR","status":"Error: video too short"}`)
	}))
	defer api.Close()
	g := NewInstagram("T", "1")
	g.API = api.URL
	if err := g.wait(context.Background(), "C"); err == nil || !strings.Contains(err.Error(), "too short") {
		t.Errorf("wait: %v", err)
	}
}

func TestReadInstagramTxt(t *testing.T) {
	v, err := ReadInstagramTxt(strings.NewReader("TITLE\nT\n\nDESCRIPTION\nFrom YouTube #si\n\nFILES\nVideo: a.mp4 (1080×1920)\n"))
	if err != nil || v.Caption != "From YouTube #si" || v.File != "a.mp4" {
		t.Errorf("youtube.txt fallback: %+v %v", v, err)
	}
	v, err = ReadInstagramTxt(strings.NewReader("CAPTION\nOwn caption\n\nFILES\nVideo: b.mp4\n"))
	if err != nil || v.Caption != "Own caption" || v.File != "b.mp4" {
		t.Errorf("instagram.txt: %+v %v", v, err)
	}
	if _, err := ReadInstagramTxt(strings.NewReader("CAPTION\n" + strings.Repeat("#a ", 31) + "\n")); err == nil {
		t.Error("31 hashtags passed")
	}
}
