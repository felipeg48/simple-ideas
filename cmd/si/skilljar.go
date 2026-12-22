package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/publish"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/tools"
)

// si publish course/ --to skilljar: the learner build of a course as a
// Skilljar course. Modules become sections; a reading without a quiz is an
// HTML lesson; a video is an asset; slides, labs, quizzes (and a reading with
// a quiz) are SCORM 1.2 web packages, one per lesson; instructor demos are
// never published. si writes videos and packages into
// <course>/.si/publish/skilljar/ and uploads them through the API (#50), or,
// with --base-url, Skilljar fetches them from where you put that folder
// online. The ids go to <course>/.si/publish/skilljar.json
// so the next publish updates the course in place.

// sjFiles is the folder of the files to upload (or put online); sjIDs the ids file.
func sjFiles(dir string) string { return filepath.Join(dir, ".si", "publish", "skilljar") }
func sjIDs(dir string) string   { return filepath.Join(dir, ".si", "publish", "skilljar.json") }

// skilljarCourse turns a course into what Skilljar gets, writing the videos
// and packages into files (sjFiles(g.Dir) to publish; a temp folder for si
// play --skilljar). base is the URL that folder is served at.
func skilljarCourse(g *deck.Guide, base, files string, stderr io.Writer) (publish.SJCourse, []string, error) {
	c := publish.SJCourse{Title: g.Meta.Title, Description: firstNonBlank(g.Meta.Description, g.Meta.Title), Duration: strings.TrimSpace(g.Meta.Duration)}
	if err := os.MkdirAll(files, 0o755); err != nil {
		return c, nil, err
	}
	pages, probs, _ := render.RenderGuide(g, render.Options{Media: render.MediaInline})
	if len(probs) > 0 {
		return c, nil, fmt.Errorf("%s (run si check)", probs[0])
	}
	byFile := map[string]render.GuidePage{}
	for _, p := range pages {
		byFile[p.File] = p
	}
	base = strings.TrimRight(base, "/") // "": si uploads the files (#50)
	var wrote []string
	var file string // the file put wrote last
	put := func(name string, data []byte) (string, string, error) {
		sum := sha256.Sum256(data)
		wrote = append(wrote, name)
		file = filepath.Join(files, name)
		u := ""
		if base != "" {
			u = base + "/" + name
		}
		return u, hex.EncodeToString(sum[:]), os.WriteFile(file, data, 0o644)
	}
	learner := g.ForAudience(false)
	for i, m := range learner.Items {
		c.Lessons = append(c.Lessons, publish.SJLesson{Key: fmt.Sprintf("module-%d", i+1), Title: deck.ModuleTitle(m.Title), Type: "SECTION"})
		for _, it := range m.Children {
			if it.File == "" || it.LiveDemo() { // an instructor demo is never published
				continue
			}
			key, _ := filepath.Rel(g.Dir, it.File)
			key = filepath.ToSlash(key)
			flat := strings.ReplaceAll(strings.TrimSuffix(key, filepath.Ext(key)), "/", "-")
			l := publish.SJLesson{Key: key, Title: it.Title, Seconds: it.Minutes * 60}
			p, ok := byFile[it.File]
			switch {
			case it.Video != "":
				data, err := os.ReadFile(it.Video)
				if err != nil {
					fmt.Fprintf(stderr, "si: warning: %s: no video yet (si build films it); left out\n", key)
					continue
				}
				l.Type = "ASSET"
				if l.URL, l.Hash, err = put(flat+filepath.Ext(it.Video), data); err != nil {
					return c, nil, err
				}
				l.File = file
			case !ok:
				continue
			case it.Kind == "reading" && !strings.Contains(p.Result.Body(), `class="si-quiz"`):
				l.Type, l.HTML = "HTML", p.Result.Body()
			default: // slides, a lab, a quiz: the page as a SCORM package of its own
				data, err := lessonPackage(g, p, it.Title)
				if err != nil {
					return c, nil, err
				}
				l.Type = "WEB_PACKAGE"
				if l.URL, l.Hash, err = put(flat+"-scorm12.zip", data); err != nil {
					return c, nil, err
				}
				l.File = file
			}
			c.Lessons = append(c.Lessons, l)
		}
	}
	return c, wrote, nil
}

// lessonPackage is one lesson page as a SCORM 1.2 zip: the page (one SCO),
// its media, the shared scripts it links, and imsmanifest.xml.
func lessonPackage(g *deck.Guide, p render.GuidePage, title string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	var names []string
	add := func(name string, data []byte) error {
		w, err := zw.Create(name)
		if err == nil {
			_, err = w.Write(data)
		}
		names = append(names, name)
		return err
	}
	if err := add(p.Rel, p.Result.HTML); err != nil {
		return nil, err
	}
	for _, m := range p.Result.Media {
		data, err := os.ReadFile(m.Src)
		if err != nil {
			return nil, err
		}
		if err := add(filepath.ToSlash(filepath.Join(filepath.Dir(p.Rel), m.Rel)), data); err != nil {
			return nil, err
		}
	}
	if render.UsesShared(p.Result.HTML) {
		tmp, err := os.MkdirTemp("", "si-sj-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(tmp)
		if err := render.WriteShared(tmp); err != nil {
			return nil, err
		}
		ents, _ := os.ReadDir(filepath.Join(tmp, render.ShareDir))
		for _, e := range ents {
			data, _ := os.ReadFile(filepath.Join(tmp, render.ShareDir, e.Name()))
			if err := add(render.ShareDir+"/"+e.Name(), data); err != nil {
				return nil, err
			}
		}
	}
	if err := add("imsmanifest.xml", render.ScormLessonManifest(filepath.Base(g.Dir)+"-"+p.Rel, title, p.Rel, names)); err != nil {
		return nil, err
	}
	err := zw.Close()
	return buf.Bytes(), err
}

// publishCourse is si publish <course dir> --to skilljar.
func publishCourse(dir string, o *options, stdout, stderr io.Writer) int {
	g, err := deck.LoadGuide(dir)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if len(g.Problems) > 0 {
		fmt.Fprintf(stderr, "si: %s has problems; run si check %s first\n", dir, dir)
		return exitProblems
	}
	if o.to != "skilljar" {
		return usageErr(stderr, "a course goes to --to skilljar")
	}
	if o.domain != "" && !sjDomainPattern.MatchString(o.domain) {
		return usageErr(stderr, "--domain is a Skilljar domain name, lowercase: academy.example.com")
	}
	if o.courseID != "" && !sjIDPattern.MatchString(o.courseID) {
		return usageErr(stderr, "--course-id is a Skilljar course id (lowercase letters and digits, as si skilljar list shows)")
	}
	if o.slug != "" && !sjSlugPattern.MatchString(o.slug) {
		return usageErr(stderr, "--slug is lowercase letters and digits in at least two words joined by -, as Skilljar wants: web-101")
	}
	creds, err := publish.Load()
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if o.yes && creds.SkillJar.Key == "" {
		return needLogin(stderr, "skilljar")
	}
	c, wrote, err := skilljarCourse(g, o.baseURL, sjFiles(g.Dir), stderr)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if o.fileURLs != "" { // each file's own address, a signed URL of a private bucket (#57)
		if err := sjApplyFileURLs(c.Lessons, o.fileURLs); err != nil {
			fmt.Fprintf(stderr, "si: --file-urls %s: %v\n", o.fileURLs, err)
			return exitProblems
		}
	}
	online := o.baseURL != "" || o.fileURLs != "" // Skilljar fetches the files from where they are online
	if len(wrote) > 0 {
		what := "for Skilljar to fetch from --base-url"
		switch {
		case o.fileURLs != "":
			what = "for Skilljar to fetch from the --file-urls addresses"
		case o.baseURL == "":
			what = "to send to Skilljar"
		}
		fmt.Fprintf(stdout, "Wrote %d file(s) %s into %s:\n", len(wrote), what, deck.Rel(sjFiles(g.Dir)))
		for _, w := range wrote {
			fmt.Fprintf(stdout, "  %s\n", w)
		}
		fmt.Fprintln(stdout)
	}
	ids, err := publish.LoadSJIDs(sjIDs(g.Dir))
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	var dry io.Writer = stdout
	if o.yes {
		dry = nil
	} else {
		fmt.Fprintln(stdout, "Dry run: nothing is sent. These are the requests si would make (add --yes to send them):")
		fmt.Fprintln(stdout)
	}
	limit := 10 * time.Minute
	if !online && len(wrote) > 0 {
		limit = 3 * time.Hour // uploads: a course's videos can be gigabytes
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	sj := newSkillJar(firstNonBlank(creds.SkillJar.Key, "<not logged in>"))
	if !online && len(wrote) > 0 && sjTunnel() {
		// Skilljar's upload endpoint refuses real videos (nginx 413, #51), so
		// Skilljar fetches the files from si itself, through a temporary
		// quick tunnel under a random path, and si waits for each one.
		base := "https://<a temporary tunnel>.trycloudflare.com/<random key>"
		if o.yes {
			var raw [16]byte
			rand.Read(raw[:])
			key := hex.EncodeToString(raw[:])
			u, stop, err := tunnelTo(sjFileServer(sjFiles(g.Dir), key))
			if err != nil {
				fmt.Fprintf(stderr, "si: %v\n%s", err, sjNoTunnel)
				return exitProblems
			}
			defer stop()
			base = u + "/" + key
			if err := waitReachable(ctx, base+"/"+wrote[0]); err != nil {
				fmt.Fprintf(stderr, "si: the tunnel does not answer: %v\n%s", err, sjNoTunnel)
				return exitProblems
			}
			sj.WaitFetch = true
		}
		for i := range c.Lessons {
			if f := c.Lessons[i].File; f != "" {
				c.Lessons[i].URL = base + "/" + filepath.Base(f)
			}
		}
		fmt.Fprintln(stdout, "Skilljar fetches the files from si through a temporary Cloudflare tunnel; si waits until it has each one, then closes it.")
		fmt.Fprintln(stdout)
	}
	if o.courseID != "" { // into an existing course: its id, URL, domains and paths stay; its curriculum is replaced (#56)
		sj.Adopted = true
		if creds.SkillJar.Key == "" { // a dry run without a login: the requests only
			ids.Course, ids.Lessons, ids.Types = o.courseID, map[string]string{}, map[string]string{}
			fmt.Fprintf(stdout, "Into course %s: log in (si publish login skilljar) to see what it holds and what would be kept or removed.\n\n", o.courseID)
		} else {
			a, err := sj.Adopt(ctx, o.courseID, c, ids)
			if err != nil {
				fmt.Fprintf(stderr, "si: %v\n", err)
				return exitProblems
			}
			sjAdoptionSummary(stdout, a, len(c.Lessons), o.yes)
		}
	}
	id, err := sj.Publish(ctx, c, ids, dry)
	if o.yes && (ids.Course != "" || len(ids.Contents) > 0) { // even after an error: what was created is reused next time, not created twice
		if serr := ids.Save(sjIDs(g.Dir)); serr != nil {
			fmt.Fprintf(stderr, "si: %v\n", serr)
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if o.yes {
		next := " Publish it to your domain in the Skilljar dashboard, or with --domain."
		if o.domain != "" {
			next = ""
		}
		fmt.Fprintf(stdout, "published to Skilljar: course %s (%d lessons; ids in %s).%s\n", id, len(c.Lessons), deck.Rel(sjIDs(g.Dir)), next)
	}
	if o.domain != "" {
		return sjPublishTo(ctx, sj, id, o, dry, stdout, stderr)
	}
	return exitOK
}

// sjNoTunnel is what to do when a quick tunnel fails: behind a company proxy
// (one shared address, rate-limited by Cloudflare) or in CI with many
// courses, put the files online yourself (#57).
const sjNoTunnel = `    Quick tunnels are limited per network address, so behind a company proxy or
    in CI they often fail. Put the files online yourself instead: --base-url URL
    (the folder at that address), or --file-urls FILE (a signed URL per file, so
    the bucket stays private). See si help publish and docs/publish.md.
`

// sjApplyFileURLs gives each lesson's file the address the --file-urls file
// names for it: one "<file> <url>" line per file (blank lines and # comments
// skipped), the file as si wrote it into .si/publish/skilljar/. A file
// without a line keeps its --base-url address; without one either, it is an
// error naming every such file.
func sjApplyFileURLs(lessons []publish.SJLesson, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	urls := map[string]string{}
	for n, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 2 || !strings.HasPrefix(f[1], "https://") {
			return fmt.Errorf("line %d: want <file> <https://url>", n+1)
		}
		urls[filepath.Base(f[0])] = f[1]
	}
	var missing []string
	for i := range lessons {
		f := lessons[i].File
		if f == "" {
			continue
		}
		if u, ok := urls[filepath.Base(f)]; ok {
			lessons[i].URL = u
		} else if lessons[i].URL == "" {
			missing = append(missing, filepath.Base(f))
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("no address for %s", strings.Join(missing, ", "))
	}
	return nil
}

// sjTunnel reports whether Skilljar can fetch the files through a quick tunnel.
var sjTunnel = func() bool { return tools.Find("cloudflared") != "" }

// sjFileServer serves the files of dir under /<key>/ only: GET and HEAD of a
// file, never a listing.
func sjFileServer(dir, key string) http.Handler {
	fs := http.StripPrefix("/"+key, http.FileServer(http.Dir(dir)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.Method != "GET" && r.Method != "HEAD") || !strings.HasPrefix(r.URL.Path, "/"+key+"/") || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		fs.ServeHTTP(w, r)
	})
}

// freshDNS asks a public resolver (1.1.1.1) directly: the system's resolver
// caches the "no such host" of a tunnel name looked up before it existed.
var freshDNS = &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{DialContext: (&net.Dialer{Resolver: &net.Resolver{PreferGo: true,
	Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, "1.1.1.1:53")
	}}}).DialContext}}

// waitReachable waits until url answers 200 (a new quick tunnel's name takes
// a few seconds to resolve), for a minute at most.
func waitReachable(ctx context.Context, url string) error {
	deadline := time.Now().Add(time.Minute)
	for {
		req, _ := http.NewRequestWithContext(ctx, "HEAD", url, nil)
		resp, err := freshDNS.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
			err = fmt.Errorf("%s", resp.Status)
		}
		if time.Now().After(deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

// sjAdoptionSummary says what publishing into an existing course changes,
// before it changes it: the course and every domain it is live on (the new
// curriculum shows there at once), the lessons kept and removed.
func sjAdoptionSummary(w io.Writer, a publish.Adoption, built int, yes bool) {
	verb := "will replace"
	if yes {
		verb = "replaces"
	}
	fmt.Fprintf(w, "Publishing into course %s %q: si %s its curriculum (%d lessons now, %d after).\n", a.Course.ID, a.Course.Title, verb, len(a.Course.Lessons), built)
	if len(a.Course.Published) == 0 {
		fmt.Fprintln(w, "  published: nowhere yet")
	}
	for _, p := range a.Course.Published {
		fmt.Fprintf(w, "  live on %s /%s: learners there see the new curriculum at once\n", p.Domain, p.Slug)
	}
	fmt.Fprintf(w, "  kept (same title and kind, so their ids and progress stay): %d\n", len(a.Kept))
	for _, l := range a.Kept {
		fmt.Fprintf(w, "    = %-12s %s\n", l.Type, l.Title)
	}
	fmt.Fprintf(w, "  removed: %d\n", len(a.Removed))
	for _, l := range a.Removed {
		fmt.Fprintf(w, "    - %-12s %s\n", l.Type, l.Title)
	}
	if !yes {
		fmt.Fprintln(w, "  (back the course up first with si skilljar get "+a.Course.ID+" --json)")
	}
	fmt.Fprintln(w)
}
