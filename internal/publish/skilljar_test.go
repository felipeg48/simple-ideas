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

// TestSkillJarManage (#53): list pages through every course; a course's
// lessons in order and its publications per domain; publish to a domain
// (create, then patch the slug); unpublish; delete; dry runs send nothing.
func TestSkillJarManage(t *testing.T) {
	var steps []string
	pubs := map[string]map[string]any{} // domain -> its publication of c1
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		step := r.Method + " " + r.URL.RequestURI()
		steps = append(steps, step)
		var b map[string]any
		json.NewDecoder(r.Body).Decode(&b)
		p := r.URL.Path
		switch {
		case p == "/courses" && r.URL.Query().Get("page") == "1":
			w.Write([]byte(`{"count":3,"next":"x","results":[{"id":"c1","title":"One"},{"id":"c2","title":"Two"}]}`))
		case p == "/courses":
			w.Write([]byte(`{"count":3,"next":null,"results":[{"id":"c3","title":"Three"}]}`))
		case p == "/courses/c1" && r.Method == "GET":
			w.Write([]byte(`{"id":"c1","title":"One","modified_at":"2026-12-20"}`))
		case p == "/lessons":
			w.Write([]byte(`{"next":null,"results":[{"id":"l2","title":"B","type":"HTML","order":2},{"id":"l1","title":"A","type":"SECTION","order":1}]}`))
		case p == "/domains":
			w.Write([]byte(`{"next":null,"results":[{"name":"academy.example.com"},{"name":"partners.example.com"}]}`))
		case strings.HasSuffix(p, "/published-courses") && r.Method == "GET":
			d := strings.Split(p, "/")[2]
			if pc := pubs[d]; pc != nil {
				raw, _ := json.Marshal(map[string]any{"next": nil, "results": []any{pc}})
				w.Write(raw)
				return
			}
			w.Write([]byte(`{"next":null,"results":[]}`))
		case strings.HasSuffix(p, "/published-courses") && r.Method == "POST":
			d := strings.Split(p, "/")[2]
			c, _ := b["course"].(map[string]any)
			if c == nil || c["id"] == nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"course":{"non_field_errors":["Invalid data. Expected a dictionary, but got str."]}}`))
				return
			}
			pubs[d] = map[string]any{"id": "p1", "course": c, "slug": b["slug"], "hidden": false, "course_url": "https://" + d + "/" + fmt.Sprint(b["slug"])}
			raw, _ := json.Marshal(pubs[d])
			w.WriteHeader(http.StatusCreated)
			w.Write(raw)
		case strings.Contains(p, "/published-courses/") && r.Method == "PATCH":
			w.Write([]byte(`{"slug":"` + fmt.Sprint(b["slug"]) + `"}`))
		case r.Method == "DELETE":
			if strings.Contains(p, "/published-courses/") {
				delete(pubs, strings.Split(p, "/")[2])
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected %s", step)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	sj := &SkillJar{API: srv.URL, Key: "k"}
	ctx := context.Background()

	cs, err := sj.Courses(ctx)
	if err != nil || len(cs) != 3 || cs[2].Title != "Three" {
		t.Fatalf("courses: %v %+v", err, cs)
	}
	p, err := sj.PublishTo(ctx, "academy.example.com", "c1", "web-101", true, nil)
	if err != nil || p.ID != "p1" || p.Slug != "web-101" || p.URL != "https://academy.example.com/web-101" {
		t.Fatalf("publish: %v %+v", err, p)
	}
	if b := pubs["academy.example.com"]; b == nil {
		t.Fatal("not published")
	}
	info, err := sj.CourseInfo(ctx, "c1")
	if err != nil || len(info.Lessons) != 2 || info.Lessons[0].Title != "A" || len(info.Published) != 1 || info.Published[0].Domain != "academy.example.com" || info.Published[0].Slug != "web-101" {
		t.Fatalf("get: %v %+v", err, info)
	}
	steps = nil // published already: the slug is patched, nothing created twice
	if p, err = sj.PublishTo(ctx, "academy.example.com", "c1", "web-102", false, nil); err != nil || p.Slug != "web-102" {
		t.Fatalf("republish: %v %+v", err, p)
	}
	if got := strings.Join(steps, ","); got != "GET /domains/academy.example.com/published-courses?course__id=c1,PATCH /domains/academy.example.com/published-courses/p1" {
		t.Errorf("republish steps: %s", got)
	}
	steps = nil // nothing to change: only the look-up
	if _, err = sj.PublishTo(ctx, "academy.example.com", "c1", "", false, nil); err != nil || len(steps) != 1 {
		t.Errorf("no-op publish: %v %v", err, steps)
	}

	var dry bytes.Buffer
	steps = nil
	if ok, err := sj.Unpublish(ctx, "academy.example.com", "c1", &dry); err != nil || !ok || len(steps) != 0 || !strings.Contains(dry.String(), "DELETE "+srv.URL+"/domains/academy.example.com/published-courses/") {
		t.Fatalf("dry unpublish: %v %v %v\n%s", ok, err, steps, dry.String())
	}
	if ok, err := sj.Unpublish(ctx, "academy.example.com", "c1", nil); err != nil || !ok || pubs["academy.example.com"] != nil {
		t.Fatalf("unpublish: %v %v", ok, err)
	}
	if ok, err := sj.Unpublish(ctx, "academy.example.com", "c1", nil); err != nil || ok {
		t.Fatalf("unpublish again: %v %v", ok, err)
	}
	steps = nil
	if err := sj.DeleteCourse(ctx, "c1", nil); err != nil || strings.Join(steps, ",") != "DELETE /courses/c1" {
		t.Fatalf("delete: %v %v", err, steps)
	}
}

// TestSkillJarAdopt (#56): publishing into an existing course: a lesson of the
// same title and kind is taken over (patched, its id kept), the others there
// are deleted after the new ones are made; the course is patched, never made
// again; a course that is not there is an error, not a new course.
func TestSkillJarAdopt(t *testing.T) {
	var steps []string
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		step := r.Method + " " + r.URL.Path
		steps = append(steps, step)
		switch {
		case r.URL.Path == "/courses/gone":
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"detail":"Not found."}`))
		case step == "GET /courses/c1":
			w.Write([]byte(`{"id":"c1","title":"Architecture"}`))
		case step == "GET /lessons":
			w.Write([]byte(`{"next":null,"results":[{"id":"l1","title":"Foundations","type":"SECTION","order":1},{"id":"l2","title":"Session 1","type":"HTML","order":2},{"id":"l3","title":"Survey","type":"HTML","order":3}]}`))
		case step == "GET /domains":
			w.Write([]byte(`{"next":null,"results":[{"name":"academy.example.com"}]}`))
		case strings.HasSuffix(r.URL.Path, "/published-courses"):
			w.Write([]byte(`{"results":[{"id":"p1","slug":"architecture"}]}`))
		case r.Method == "POST":
			n++
			fmt.Fprintf(w, `{"id":"new%d"}`, n)
		case r.Method == "DELETE":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()
	sj := &SkillJar{API: srv.URL, Key: "k", Adopted: true}
	ctx := context.Background()
	course := SJCourse{Title: "Architecture", Lessons: []SJLesson{
		{Key: "module-1", Title: "Foundations", Type: "SECTION"},
		{Key: "01/read.md", Title: "How a range splits", Type: "HTML", HTML: "<p>x</p>"},
	}}
	ids := &SJIDs{Course: "other", Lessons: map[string]string{"module-1": "x9"}, Contents: map[string]string{"v": "h a1"}}
	a, err := sj.Adopt(ctx, "c1", course, ids)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Kept) != 1 || a.Kept[0].ID != "l1" || len(a.Removed) != 2 || len(a.Course.Published) != 1 || ids.Contents["v"] != "h a1" {
		t.Fatalf("adoption: %+v ids %+v", a, ids)
	}
	steps = nil
	if _, err := sj.Publish(ctx, course, ids, nil); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(steps, ","), "PATCH /courses/c1,PATCH /lessons/l1,POST /lessons,DELETE /lessons/l2,DELETE /lessons/l3"; got != want {
		t.Errorf("publish into c1:\n got %s\nwant %s", got, want)
	}
	if ids.Course != "c1" || ids.Lessons["module-1"] != "l1" || len(ids.Lessons) != 2 {
		t.Errorf("ids after: %+v", ids)
	}
	if _, err := sj.Adopt(ctx, "gone", course, &SJIDs{}); err == nil || !strings.Contains(err.Error(), "no course gone") {
		t.Errorf("a missing course: %v", err)
	}
	steps = nil
	if _, err := sj.Publish(ctx, course, &SJIDs{Course: "gone"}, nil); err == nil || strings.Contains(strings.Join(steps, ","), "POST /courses") {
		t.Errorf("an adopted course that is gone is never made again: %v %v", err, steps)
	}
}
