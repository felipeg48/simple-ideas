package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestSkillJarPublish: a first publish creates the course, a section, an HTML
// lesson, a video (an asset from its URL) and a SCORM lesson (a web package);
// a second publish patches them in place, fetches only the changed package
// again and deletes the lesson that is gone. Files go first, the course after.
func TestSkillJarPublish(t *testing.T) {
	var steps []string
	bodies := map[string]map[string]any{}
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "sk-key" || p != "" {
			t.Errorf("%s %s: basic auth %q %q", r.Method, r.URL.Path, u, p)
		}
		step := r.Method + " " + r.URL.Path
		steps = append(steps, step)
		var b map[string]any
		json.NewDecoder(r.Body).Decode(&b)
		bodies[step] = b
		if r.Method == "POST" {
			n++
			fmt.Fprintf(w, `{"id":"id%d"}`, n)
			return
		}
		if r.Method == "DELETE" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	sj := &SkillJar{API: srv.URL, Key: "sk-key"}
	course := SJCourse{Title: "Web 101", Description: "A first page.", Duration: "1h", Lessons: []SJLesson{
		{Key: "module-1", Title: "How the web works", Type: "SECTION"},
		{Key: "01/read.md", Title: "Read", Type: "HTML", HTML: "<p>Hi</p>"},
		{Key: "01/video.mp4", Title: "Watch", Type: "ASSET", URL: "https://files.example/video.mp4", Hash: "v1"},
		{Key: "01/quiz.md", Title: "Quiz", Type: "WEB_PACKAGE", URL: "https://files.example/quiz.zip", Hash: "q1"},
	}}
	ids := &SJIDs{}
	id, err := sj.Publish(context.Background(), course, ids, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := "POST /assets,POST /web-packages,POST /courses,POST /lessons,POST /lessons,POST /lessons,POST /lessons" // files first: a failed one leaves no empty course (#51)
	if id != "id3" || strings.Join(steps, ",") != want {
		t.Fatalf("first publish: %s %v", id, steps)
	}
	if c := bodies["POST /courses"]; c["title"] != "Web 101" || c["short_description"] != "A first page." || c["manual_course_time"] != "1h" || c["enforce_sequential_navigation"] != false {
		t.Errorf("course: %v", c)
	}
	if w := bodies["POST /web-packages"]; w["content_url"] != "https://files.example/quiz.zip" {
		t.Errorf("web package: %v", w)
	}
	if l := bodies["POST /lessons"]; l["type"] != "WEB_PACKAGE" || l["content_web_package_id"] != "id2" || l["course_id"] != "id3" || l["order"] != float64(4) {
		t.Errorf("the last lesson: %v", l)
	}
	if ids.Lessons["01/video.mp4"] != "id6" || ids.Contents["01/video.mp4"] != "v1 id1" {
		t.Errorf("ids: %+v", ids)
	}
	path := filepath.Join(t.TempDir(), ".si", "publish", "skilljar.json")
	if err := ids.Save(path); err != nil {
		t.Fatal(err)
	}
	again, err := LoadSJIDs(path)
	if err != nil || again.Course != "id3" {
		t.Fatalf("reload: %v %+v", err, again)
	}

	steps = nil
	course.Lessons = []SJLesson{course.Lessons[0], course.Lessons[2], course.Lessons[3]} // the reading is gone
	course.Lessons[2].Hash = "q2"                                                        // the quiz changed
	if _, err := sj.Publish(context.Background(), course, again, nil); err != nil {
		t.Fatal(err)
	}
	want = "POST /web-packages,PATCH /courses/id3,PATCH /lessons/id4,PATCH /lessons/id6,PATCH /lessons/id7,DELETE /lessons/id5"
	if strings.Join(steps, ",") != want {
		t.Errorf("second publish:\n got %v\nwant %s", steps, want)
	}
	if _, gone := again.Lessons["01/read.md"]; gone {
		t.Error("the deleted lesson leaves the ids")
	}

	var dry bytes.Buffer // a dry run prints the requests, the key masked, and sends nothing
	steps = nil
	if _, err := sj.Publish(context.Background(), course, &SJIDs{}, &dry); err != nil {
		t.Fatal(err)
	}
	if len(steps) != 0 || !strings.Contains(dry.String(), "POST "+srv.URL+"/courses") || strings.Contains(dry.String(), "c2sta2V5") {
		t.Errorf("dry run: %v\n%s", steps, dry.String())
	}
}

// TestSkillJarUpload: without a URL a video is uploaded as an asset
// (multipart: the file and asset.name), and a SCORM zip is uploaded as an
// asset whose signed download URL, once processed, makes the web package (#50).
func TestSkillJarUpload(t *testing.T) {
	sjPoll = time.Millisecond
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "v.mp4"), []byte("VIDEO"), 0o644)
	os.WriteFile(filepath.Join(dir, "q.zip"), []byte("ZIP"), 0o644)
	var steps []string
	got := map[string]string{} // uploaded file name -> its bytes and name field
	gets := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		steps = append(steps, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == "POST" && r.URL.Path == "/assets" && strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data"):
			if r.ContentLength <= 0 {
				t.Error("an upload has its Content-Length")
			}
			f, h, err := r.FormFile("file")
			if err != nil {
				t.Fatal(err)
			}
			b, _ := io.ReadAll(f)
			got[h.Filename] = string(b) + " " + r.FormValue("asset.name")
			fmt.Fprintf(w, `{"id":"a-%s"}`, h.Filename)
		case r.Method == "GET" && r.URL.Path == "/assets/a-q.zip":
			if gets++; gets < 3 { // processing
				w.Write([]byte(`{"id":"a-q.zip"}`))
				return
			}
			w.Write([]byte(`{"id":"a-q.zip","download_url":"https://signed.example/q.zip?sig=1"}`))
		case r.Method == "POST" && r.URL.Path == "/web-packages":
			var b map[string]any
			json.NewDecoder(r.Body).Decode(&b)
			if b["content_url"] != "https://signed.example/q.zip?sig=1" {
				t.Errorf("web package from %v", b["content_url"])
			}
			w.Write([]byte(`{"id":"wp1"}`))
		default:
			w.Write([]byte(`{"id":"x"}`))
		}
	}))
	defer srv.Close()
	ids := &SJIDs{}
	_, err := (&SkillJar{API: srv.URL, Key: "k"}).Publish(context.Background(), SJCourse{Title: "T", Lessons: []SJLesson{
		{Key: "v", Title: "Watch", Type: "ASSET", File: filepath.Join(dir, "v.mp4"), Hash: "h1"},
		{Key: "q", Title: "Quiz", Type: "WEB_PACKAGE", File: filepath.Join(dir, "q.zip"), Hash: "h2"},
	}}, ids, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got["v.mp4"] != "VIDEO Watch" || got["q.zip"] != "ZIP Quiz" {
		t.Errorf("uploads: %v", got)
	}
	if ids.Contents["v"] != "h1 a-v.mp4" || ids.Contents["q"] != "h2 wp1" {
		t.Errorf("ids: %+v (steps %v)", ids.Contents, steps)
	}
}

// TestSkillJarFailedFileNoCourse: a video Skilljar refuses stops the publish
// before any course exists; with WaitFetch a pulled file is waited for (#51).
func TestSkillJarFailedFileNoCourse(t *testing.T) {
	sjPoll = time.Millisecond
	var steps []string
	gets := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		steps = append(steps, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == "POST" && r.URL.Path == "/assets":
			w.Write([]byte(`{"id":"a1"}`))
		case r.Method == "GET" && r.URL.Path == "/assets/a1":
			if gets++; gets < 2 {
				w.Write([]byte(`{"id":"a1"}`))
				return
			}
			w.Write([]byte(`{"id":"a1","download_url":"https://x/a1"}`))
		case r.URL.Path == "/web-packages":
			http.Error(w, "bad zip", http.StatusBadRequest)
		default:
			w.Write([]byte(`{"id":"x"}`))
		}
	}))
	defer srv.Close()
	ids := &SJIDs{}
	_, err := (&SkillJar{API: srv.URL, Key: "k", WaitFetch: true}).Publish(context.Background(), SJCourse{Title: "T", Lessons: []SJLesson{
		{Key: "v", Title: "Watch", Type: "ASSET", URL: "https://tunnel.example/t/v.mp4", Hash: "h1"},
		{Key: "q", Title: "Quiz", Type: "WEB_PACKAGE", URL: "https://tunnel.example/t/q.zip", Hash: "h2"},
	}}, ids, nil)
	if err == nil || ids.Course != "" || strings.Contains(strings.Join(steps, ","), "/courses") {
		t.Fatalf("a failed file: err %v, course %q, steps %v", err, ids.Course, steps)
	}
	if gets != 2 || ids.Contents["v"] != "h1 a1" {
		t.Errorf("the video was waited for and kept: gets %d, %+v", gets, ids.Contents)
	}
}

// TestSkillJarStaleIDs (#52): a course deleted in the dashboard (404) is made
// again with all its lessons; a lesson whose type changed (Skilljar's 400
// "Cannot update lesson type") is deleted and made again; a lesson already
// gone is no error.
func TestSkillJarStaleIDs(t *testing.T) {
	var steps []string
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		step := r.Method + " " + r.URL.Path
		steps = append(steps, step)
		var b map[string]any
		json.NewDecoder(r.Body).Decode(&b)
		switch {
		case step == "PATCH /courses/dead", step == "DELETE /lessons/gone":
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"detail":"Not found."}`))
		case step == "PATCH /lessons/asset1" && b["type"] != "ASSET":
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"type":["Cannot update lesson type. Lesson is type ASSET"]}`))
		case r.Method == "POST":
			n++
			fmt.Fprintf(w, `{"id":"id%d"}`, n)
		case r.Method == "DELETE":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()
	sj := &SkillJar{API: srv.URL, Key: "k"}
	course := SJCourse{Title: "T", Lessons: []SJLesson{
		{Key: "a", Title: "A", Type: "HTML", HTML: "<p>a</p>"},
		{Key: "b", Title: "B", Type: "SECTION"},
	}}

	ids := &SJIDs{Course: "dead", Lessons: map[string]string{"a": "l1", "b": "l2"}}
	if _, err := sj.Publish(context.Background(), course, ids, nil); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(steps, ","), "PATCH /courses/dead,POST /courses,POST /lessons,POST /lessons"; got != want {
		t.Errorf("deleted course:\n got %s\nwant %s", got, want)
	}
	if ids.Course != "id1" || ids.Lessons["a"] != "id2" || ids.Types["b"] != "SECTION" {
		t.Errorf("ids: %+v", ids)
	}

	steps = nil // an ids file from before 6.9.5 (no types) over a lesson made as a video
	ids = &SJIDs{Course: "c", Lessons: map[string]string{"a": "asset1", "b": "l2", "x": "gone"}}
	if _, err := sj.Publish(context.Background(), course, ids, nil); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(steps, ","), "PATCH /courses/c,PATCH /lessons/asset1,DELETE /lessons/asset1,POST /lessons,PATCH /lessons/l2,DELETE /lessons/gone"; got != want {
		t.Errorf("changed type:\n got %s\nwant %s", got, want)
	}

	steps = nil // a known type that changed is not patched first
	ids.Types["a"] = "ASSET"
	ids.Lessons["a"] = "asset1"
	if _, err := sj.Publish(context.Background(), course, ids, nil); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(steps, ","), "PATCH /courses/c,DELETE /lessons/asset1,POST /lessons,PATCH /lessons/l2"; got != want {
		t.Errorf("known type:\n got %s\nwant %s", got, want)
	}
}
