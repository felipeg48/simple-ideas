package publish

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SkillJar publishes a course through Skilljar's REST API
// (https://api.skilljar.com/docs/, spec at /docs/schema.yml): HTTP Basic
// with the API key as the user name and no password. Lessons are one flat,
// ordered list per course; a module is a lesson of type SECTION. A video (an
// asset) and a SCORM zip (a web package) either are fetched by Skilljar from
// a content_url (si publish --base-url: the files are online first), or are
// uploaded (#50): a video as a new asset (POST /assets, multipart, which the
// spec says "accepts a file or remote file URL"); a zip, whose web package
// takes only a URL, is uploaded as an asset first and its web package made
// from that asset's signed download URL (valid one hour; Skilljar fetches it
// at once and re-hosts it). Nothing needs a public host.
type SkillJar struct {
	API, Key string
	// WaitFetch waits, after each video or package made from a URL, until
	// Skilljar has fetched and processed it (its download_url is set): the
	// URL is a temporary tunnel that closes when si ends (#51).
	WaitFetch bool
	// Adopted: the course is one the caller named (--course-id, #56): a 404
	// is an error, never a new course made in its place.
	Adopted bool
}

// NewSkillJar is a client for the real Skilljar API.
func NewSkillJar(key string) *SkillJar {
	return &SkillJar{API: "https://api.skilljar.com/v1", Key: key}
}

// SJCourse is a course as Skilljar gets it.
type SJCourse struct {
	Title       string
	Description string // short_description
	LongHTML    string // long_description_html
	Duration    string // manual_course_time, shown on the course ("4h"; Skilljar keeps 15 characters)
	Lessons     []SJLesson
}

// SJLesson is one lesson, in course order.
type SJLesson struct {
	Key     string // stable across publishes (the lesson's path, "module-1"): the ids file's key
	Title   string
	Type    string // SECTION, HTML, ASSET (a video), WEB_PACKAGE (a SCORM zip)
	HTML    string // HTML: content_html
	URL     string // ASSET, WEB_PACKAGE: where Skilljar fetches the file; "" uploads File
	File    string // ASSET, WEB_PACKAGE: the local file
	Hash    string // ASSET, WEB_PACKAGE: the file's SHA-256; the same hash reuses the uploaded one
	Seconds int    // time_seconds
}

// SJIDs are the ids of an earlier publish (.si/publish/skilljar.json beside
// the course), so a publish updates in place.
type SJIDs struct {
	Course   string            `json:"course,omitempty"`
	Lessons  map[string]string `json:"lessons,omitempty"`  // lesson key -> lesson id
	Contents map[string]string `json:"contents,omitempty"` // lesson key -> "hash id" of its asset or web package
	Types    map[string]string `json:"types,omitempty"`    // lesson key -> its Skilljar type (fixed once created)
}

// LoadSJIDs reads the ids file; a missing file is a first publish.
func LoadSJIDs(path string) (*SJIDs, error) {
	ids := &SJIDs{}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return ids, nil
	}
	if err != nil {
		return nil, err
	}
	return ids, json.Unmarshal(raw, ids)
}

// Save writes the ids file.
func (ids *SJIDs) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, _ := json.MarshalIndent(ids, "", "  ")
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

func (s *SkillJar) req(ctx context.Context, method, path string, v any, dry io.Writer, fake string) (map[string]any, error) {
	var req *http.Request
	var body []byte
	var err error
	if v != nil {
		req, body, err = jsonReq(method, s.API+path, v)
	} else {
		req, err = http.NewRequest(method, s.API+path, nil)
	}
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(s.Key+":")))
	out, _, err := do(ctx, req, body, dry, fake)
	if err != nil {
		return nil, err
	}
	var r map[string]any
	if len(out) > 0 {
		json.Unmarshal(out, &r)
	}
	return r, nil
}

func idOf(r map[string]any) string {
	switch v := r["id"].(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%.0f", v)
	}
	return ""
}

// Publish creates the course or updates the one in ids: the course fields,
// every lesson in order (created, or patched in place), the videos and SCORM
// packages whose file changed (Skilljar fetches them from their URL), and
// deletes the lessons of the earlier publish that are gone. ids is updated
// as it goes; the caller saves it. It returns the course id.
func (s *SkillJar) Publish(ctx context.Context, c SJCourse, ids *SJIDs, dry io.Writer) (string, error) {
	if ids.Lessons == nil {
		ids.Lessons = map[string]string{}
	}
	if ids.Contents == nil {
		ids.Contents = map[string]string{}
	}
	if ids.Types == nil {
		ids.Types = map[string]string{}
	}
	course := map[string]any{"title": c.Title, "short_description": c.Description, "enforce_sequential_navigation": false}
	if c.LongHTML != "" {
		course["long_description_html"] = c.LongHTML
	}
	if d := c.Duration; d != "" {
		if len(d) > 15 {
			d = d[:15]
		}
		course["manual_course_time"], course["display_manual_course_time"] = d, true
	}
	// The videos and packages first: a file that fails leaves no empty course
	// behind, and the ones already made are kept in ids.Contents (#51).
	for _, l := range c.Lessons {
		if l.Type != "ASSET" && l.Type != "WEB_PACKAGE" {
			continue
		}
		var prevHash, id string
		if v := ids.Contents[l.Key]; v != "" {
			fmt.Sscan(v, &prevHash, &id)
		}
		if prevHash == l.Hash && id != "" {
			continue
		}
		id, err := s.content(ctx, l, dry)
		if err != nil {
			return ids.Course, err
		}
		ids.Contents[l.Key] = l.Hash + " " + id
	}
	if ids.Course != "" {
		_, err := s.req(ctx, "PATCH", "/courses/"+ids.Course, course, dry, `{}`)
		if statusOf(err) == http.StatusNotFound && s.Adopted {
			return ids.Course, fmt.Errorf("skilljar: no course %s (the --course-id); nothing was changed", ids.Course)
		}
		if statusOf(err) == http.StatusNotFound { // deleted in the dashboard: its lessons went with it; make it again (#52)
			ids.Course, ids.Lessons, ids.Types = "", map[string]string{}, map[string]string{}
		} else if err != nil {
			return ids.Course, err
		}
	}
	if ids.Course == "" {
		r, err := s.req(ctx, "POST", "/courses", course, dry, `{"id":"<new course id>"}`)
		if err != nil {
			return "", err
		}
		if ids.Course = idOf(r); ids.Course == "" {
			return "", fmt.Errorf("skilljar: no course id in the answer")
		}
	}
	keep := map[string]bool{}
	for i, l := range c.Lessons {
		keep[l.Key] = true
		lesson := map[string]any{"title": l.Title, "order": i + 1, "type": l.Type}
		if l.Seconds > 0 {
			lesson["time_seconds"] = l.Seconds
		}
		switch l.Type {
		case "HTML":
			lesson["content_html"] = l.HTML
		case "ASSET", "WEB_PACKAGE":
			var hash, id string
			fmt.Sscan(ids.Contents[l.Key], &hash, &id)
			if l.Type == "ASSET" {
				lesson["content_asset_id"] = id
			} else {
				lesson["content_web_package_id"] = id
			}
		}
		if id := ids.Lessons[l.Key]; id != "" {
			// A lesson's type is fixed once made (400 "Cannot update lesson
			// type"): a lesson that changed kind is deleted and made again;
			// one deleted in the dashboard (404) is made again (#52).
			var err error
			if t := ids.Types[l.Key]; t == "" || t == l.Type {
				if _, err = s.req(ctx, "PATCH", "/lessons/"+id, lesson, dry, `{}`); err == nil {
					ids.Types[l.Key] = l.Type
					continue
				}
			}
			switch st := statusOf(err); {
			case st == http.StatusNotFound:
			case err == nil || st == http.StatusBadRequest && strings.Contains(err.Error(), "lesson type"):
				if err := s.deleteLesson(ctx, id, dry); err != nil {
					return ids.Course, err
				}
			default:
				return ids.Course, err
			}
			delete(ids.Lessons, l.Key)
		}
		lesson["course_id"] = ids.Course
		r, err := s.req(ctx, "POST", "/lessons", lesson, dry, `{"id":"<new lesson id>"}`)
		if err != nil {
			return ids.Course, err
		}
		ids.Lessons[l.Key], ids.Types[l.Key] = idOf(r), l.Type
	}
	var gone []string
	for key := range ids.Lessons {
		if !keep[key] {
			gone = append(gone, key)
		}
	}
	sort.Strings(gone)
	for _, key := range gone {
		if err := s.deleteLesson(ctx, ids.Lessons[key], dry); err != nil {
			return ids.Course, err
		}
		delete(ids.Lessons, key)
		delete(ids.Contents, key)
		delete(ids.Types, key)
	}
	return ids.Course, nil
}

// deleteLesson deletes a lesson; one already gone (404) is not an error.
func (s *SkillJar) deleteLesson(ctx context.Context, id string, dry io.Writer) error {
	if _, err := s.req(ctx, "DELETE", "/lessons/"+id, nil, dry, ``); err != nil && statusOf(err) != http.StatusNotFound {
		return err
	}
	return nil
}

// content makes the asset (a video) or web package (a SCORM zip) of a lesson
// and returns its id: fetched from l.URL, or uploaded from l.File.
func (s *SkillJar) content(ctx context.Context, l SJLesson, dry io.Writer) (string, error) {
	contentURL := l.URL
	if contentURL == "" {
		aid, err := s.upload(ctx, l.File, l.Title, l.Type == "ASSET", dry)
		if err != nil || l.Type == "ASSET" {
			return aid, err
		}
		if contentURL, err = s.downloadURL(ctx, aid, dry); err != nil {
			return "", err
		}
	}
	path, body, fake := "/assets", map[string]any{"content_url": contentURL, "asset": map[string]any{"name": l.Title, "aspect_ratio": "16:9", "sync_completion": true}}, `{"id":"<new asset id>"}`
	if l.Type == "WEB_PACKAGE" {
		path, body, fake = "/web-packages", map[string]any{"content_url": contentURL, "web_package": map[string]any{"title": l.Title, "redirect_on_completion": true, "sync_completion": true}}, `{"id":"<new web package id>"}`
	}
	r, err := s.req(ctx, "POST", path, body, dry, fake)
	if err != nil {
		return "", err
	}
	id := idOf(r)
	if s.WaitFetch && l.URL != "" { // the file is served only while si runs: wait until Skilljar has it
		if _, err := s.processed(ctx, path, id, dry); err != nil {
			return "", err
		}
	}
	return id, nil
}

// uploadClient has no overall timeout: a video can take many minutes; the
// publish's context bounds it.
var uploadClient = &http.Client{}

// upload sends a local file as a new asset (multipart/form-data: the file,
// and the asset's fields as asset.name and so on, the nested form of the
// API's Django REST framework) and returns its id. The file is streamed,
// not read into memory, with its exact Content-Length.
func (s *SkillJar) upload(ctx context.Context, file, name string, video bool, dry io.Writer) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	var head, tail bytes.Buffer
	sw := &switchWriter{w: &head}
	mw := multipart.NewWriter(sw)
	fields := [][2]string{{"asset.name", name}, {"asset.sync_completion", "true"}}
	if video {
		fields = append(fields, [2]string{"asset.aspect_ratio", "16:9"})
	}
	for _, kv := range fields {
		mw.WriteField(kv[0], kv[1])
	}
	if _, err := mw.CreateFormFile("file", filepath.Base(file)); err != nil {
		return "", err
	}
	sw.w = &tail
	mw.Close()
	if dry != nil {
		fmt.Fprintf(dry, "POST %s/assets\n  Authorization: %s\n  Content-Type: multipart/form-data\n", s.API, mask("Basic "+base64.StdEncoding.EncodeToString([]byte(s.Key+":"))))
		for _, kv := range fields {
			fmt.Fprintf(dry, "  %s: %s\n", kv[0], kv[1])
		}
		fmt.Fprintf(dry, "  file: %s (%d KB, uploaded)\n\n", filepath.Base(file), st.Size()/1024)
		return "<new asset id>", nil
	}
	req, err := http.NewRequestWithContext(ctx, "POST", s.API+"/assets", io.MultiReader(bytes.NewReader(head.Bytes()), f, bytes.NewReader(tail.Bytes())))
	if err != nil {
		return "", err
	}
	req.ContentLength = int64(head.Len()) + st.Size() + int64(tail.Len())
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(s.Key+":")))
	resp, err := uploadClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		msg := strings.TrimSpace(string(out))
		if len(msg) > 400 {
			msg = msg[:400] + "…"
		}
		if resp.StatusCode == http.StatusRequestEntityTooLarge {
			return "", fmt.Errorf("skilljar: %s (%d MB) is larger than Skilljar's upload endpoint takes (413); install cloudflared and si serves the files to Skilljar through a temporary tunnel, or pass --base-url", filepath.Base(file), st.Size()>>20)
		}
		return "", fmt.Errorf("skilljar: upload %s: %s: %s", filepath.Base(file), resp.Status, msg)
	}
	var r map[string]any
	json.Unmarshal(out, &r)
	if id := idOf(r); id != "" {
		return id, nil
	}
	return "", fmt.Errorf("skilljar: upload %s: no asset id in the answer", filepath.Base(file))
}

// switchWriter lets one multipart writer write its head and its closing
// boundary into two buffers, with the file streamed between them.
type switchWriter struct{ w io.Writer }

func (s *switchWriter) Write(p []byte) (int, error) { return s.w.Write(p) }

// sjPoll is how often and how long downloadURL waits for an upload to be processed.
var sjPoll, sjPollFor = 3 * time.Second, 30 * time.Minute

// downloadURL is the signed download URL of an uploaded asset, once Skilljar
// has processed it (the create answer leaves it out until then).
func (s *SkillJar) downloadURL(ctx context.Context, id string, dry io.Writer) (string, error) {
	return s.processed(ctx, "/assets", id, dry)
}

// processed waits until the asset or web package (path "/assets" or
// "/web-packages") has a download_url, which Skilljar sets once it has the
// file, and returns it.
func (s *SkillJar) processed(ctx context.Context, path, id string, dry io.Writer) (string, error) {
	deadline := time.Now().Add(sjPollFor)
	for {
		r, err := s.req(ctx, "GET", path+"/"+id, nil, dry, `{"download_url":"<the signed download URL>"}`)
		if err != nil {
			return "", err
		}
		if u, _ := r["download_url"].(string); u != "" {
			return u, nil
		}
		if time.Now().After(deadline) {
			return "", fmt.Errorf("skilljar: %s %s is not processed after %v; try the publish again", path[1:], id, sjPollFor)
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(sjPoll):
		}
	}
}

// The management calls (#53): read a course and where it is published,
// publish it to a domain, take it off one, delete it. Reads are always sent;
// the writes print their requests instead when dry is set.

// SJInfo is a course as si skilljar list/get shows it.
type SJInfo struct {
	ID        string        `json:"id"`
	Title     string        `json:"title"`
	Modified  string        `json:"modified_at,omitempty"`
	Lessons   []SJLessonRef `json:"lessons,omitempty"`
	Published []SJPublished `json:"published,omitempty"`
}

// SJLessonRef is one lesson of a course, in order.
type SJLessonRef struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
}

// SJPublished is a course published to a domain.
type SJPublished struct {
	Domain string `json:"domain"`
	ID     string `json:"id"` // the published course id
	Slug   string `json:"slug"`
	URL    string `json:"url,omitempty"`
	Hidden bool   `json:"hidden"`
}

// all GETs every page of a paginated list (path with its query, "?" or "&page=" added).
func (s *SkillJar) all(ctx context.Context, path string) ([]map[string]any, error) {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	var out []map[string]any
	for page := 1; page < 1000; page++ {
		r, err := s.req(ctx, "GET", fmt.Sprintf("%s%spage=%d", path, sep, page), nil, nil, "")
		if err != nil {
			return nil, err
		}
		rs, _ := r["results"].([]any)
		for _, x := range rs {
			if m, ok := x.(map[string]any); ok {
				out = append(out, m)
			}
		}
		if r["next"] == nil || len(rs) == 0 {
			break
		}
	}
	return out, nil
}

func str(m map[string]any, k string) string {
	switch v := m[k].(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%.0f", v)
	}
	return ""
}

// Courses lists every course of the organization.
func (s *SkillJar) Courses(ctx context.Context) ([]SJInfo, error) {
	rs, err := s.all(ctx, "/courses?page_size=100")
	if err != nil {
		return nil, err
	}
	out := make([]SJInfo, 0, len(rs))
	for _, r := range rs {
		out = append(out, SJInfo{ID: str(r, "id"), Title: str(r, "title"), Modified: str(r, "modified_at")})
	}
	return out, nil
}

// Domains lists the organization's domain names.
func (s *SkillJar) Domains(ctx context.Context) ([]string, error) {
	rs, err := s.all(ctx, "/domains")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range rs {
		if n := str(r, "name"); n != "" {
			out = append(out, n)
		}
	}
	return out, nil
}

// CourseInfo is one course: its lessons and every domain it is published to.
func (s *SkillJar) CourseInfo(ctx context.Context, id string) (SJInfo, error) {
	r, err := s.req(ctx, "GET", "/courses/"+id, nil, nil, "")
	if err != nil {
		return SJInfo{}, err
	}
	info := SJInfo{ID: str(r, "id"), Title: str(r, "title"), Modified: str(r, "modified_at")}
	ls, err := s.all(ctx, "/lessons?page_size=100&course_id="+url.QueryEscape(id))
	if err != nil {
		return info, err
	}
	sort.SliceStable(ls, func(i, j int) bool { o, _ := ls[i]["order"].(float64); p, _ := ls[j]["order"].(float64); return o < p })
	for _, l := range ls {
		info.Lessons = append(info.Lessons, SJLessonRef{ID: str(l, "id"), Title: str(l, "title"), Type: str(l, "type")})
	}
	domains, err := s.Domains(ctx)
	if err != nil {
		return info, err
	}
	for _, d := range domains {
		p, err := s.published(ctx, d, id, nil, "")
		if err != nil {
			return info, err
		}
		if p != nil {
			info.Published = append(info.Published, *p)
		}
	}
	return info, nil
}

// published is the course's publication on domain, nil when there is none.
func (s *SkillJar) published(ctx context.Context, domain, id string, dry io.Writer, fake string) (*SJPublished, error) {
	r, err := s.req(ctx, "GET", "/domains/"+url.PathEscape(domain)+"/published-courses?course__id="+url.QueryEscape(id), nil, dry, fake)
	if err != nil {
		return nil, err
	}
	rs, _ := r["results"].([]any)
	for _, x := range rs {
		m, _ := x.(map[string]any)
		if c, _ := m["course"].(map[string]any); c != nil && str(c, "id") != "" && str(c, "id") != id {
			continue // the filter is the API's; check it
		}
		h, _ := m["hidden"].(bool)
		return &SJPublished{Domain: domain, ID: str(m, "id"), Slug: str(m, "slug"), URL: str(m, "course_url"), Hidden: h}, nil
	}
	return nil, nil
}

// PublishTo publishes the course to domain, or updates its publication
// there: slug (when set) and, with catalog, shown in the catalog
// (hidden false). It returns the publication.
func (s *SkillJar) PublishTo(ctx context.Context, domain, id, slug string, catalog bool, dry io.Writer) (*SJPublished, error) {
	p, err := s.published(ctx, domain, id, dry, `{"results":[]}`)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	if slug != "" {
		body["slug"] = slug
	}
	if catalog {
		body["hidden"] = false
	}
	if p != nil {
		if len(body) == 0 {
			return p, nil
		}
		r, err := s.req(ctx, "PATCH", "/domains/"+domain+"/published-courses/"+p.ID, body, dry, `{}`)
		if err != nil {
			return nil, err
		}
		if v := str(r, "slug"); v != "" {
			p.Slug = v
		} else if slug != "" {
			p.Slug = slug
		}
		if catalog {
			p.Hidden = false
		}
		return p, nil
	}
	body["course"] = map[string]any{"id": id} // an object, not the bare id (#55)
	r, err := s.req(ctx, "POST", "/domains/"+domain+"/published-courses", body, dry, `{"id":"<new published course id>","course_url":"<its address>"}`)
	if err != nil {
		return nil, err
	}
	h, _ := r["hidden"].(bool)
	return &SJPublished{Domain: domain, ID: str(r, "id"), Slug: firstOf(str(r, "slug"), slug), URL: str(r, "course_url"), Hidden: h}, nil
}

func firstOf(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Unpublish takes the course off domain; ok is false when it was not published there.
func (s *SkillJar) Unpublish(ctx context.Context, domain, id string, dry io.Writer) (ok bool, err error) {
	p, err := s.published(ctx, domain, id, dry, `{"results":[{"id":"<published course id>"}]}`)
	if err != nil || p == nil {
		return false, err
	}
	_, err = s.req(ctx, "DELETE", "/domains/"+domain+"/published-courses/"+p.ID, nil, dry, ``)
	return err == nil, err
}

// DeleteCourse deletes the course and its drafts (cannot be undone).
func (s *SkillJar) DeleteCourse(ctx context.Context, id string, dry io.Writer) error {
	_, err := s.req(ctx, "DELETE", "/courses/"+id, nil, dry, ``)
	return err
}

// Adoption is what publishing into an existing course will do (#56): the
// course as it is, the lessons kept (taken over by a built lesson of the same
// title and kind, so their ids and learners' progress stay) and the ones that
// go.
type Adoption struct {
	Course  SJInfo
	Kept    []SJLessonRef
	Removed []SJLessonRef
}

// Adopt makes ids point at the existing course id and plans its new
// curriculum: every lesson there that ids does not know is matched to a
// built lesson of the same title and type that has no id yet, or marked for
// deletion (Publish deletes it after the new lessons are in). Ids of another
// course are dropped first; the uploaded files are kept. Adopt only reads.
func (s *SkillJar) Adopt(ctx context.Context, id string, c SJCourse, ids *SJIDs) (Adoption, error) {
	info, err := s.CourseInfo(ctx, id)
	if statusOf(err) == http.StatusNotFound {
		return Adoption{}, fmt.Errorf("skilljar: no course %s in this organization (si skilljar list shows them)", id)
	}
	if err != nil {
		return Adoption{}, err
	}
	a := Adoption{Course: info}
	if ids.Course != id {
		ids.Course, ids.Lessons, ids.Types = id, map[string]string{}, map[string]string{}
	}
	if ids.Lessons == nil {
		ids.Lessons = map[string]string{}
	}
	if ids.Types == nil {
		ids.Types = map[string]string{}
	}
	known := map[string]bool{}
	for _, v := range ids.Lessons {
		known[v] = true
	}
	for _, l := range info.Lessons {
		if known[l.ID] {
			a.Kept = append(a.Kept, l)
			continue
		}
		matched := false
		for _, b := range c.Lessons {
			if ids.Lessons[b.Key] == "" && b.Title == l.Title && b.Type == l.Type {
				ids.Lessons[b.Key], ids.Types[b.Key] = l.ID, l.Type
				matched = true
				break
			}
		}
		if matched {
			a.Kept = append(a.Kept, l)
		} else {
			ids.Lessons["skilljar:"+l.ID] = l.ID // no built lesson has this key: Publish deletes it
			a.Removed = append(a.Removed, l)
		}
	}
	return a, nil
}
