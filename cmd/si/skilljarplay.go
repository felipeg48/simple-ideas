package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// si play --skilljar course/ (issue #49): the course as Skilljar's learner
// view shows it, before it is published. It compiles the course exactly as
// si publish --to skilljar does (skilljarCourse) but into a temp folder,
// never inside the course, and makes no network call: a course page with the
// curriculum, then each lesson in a player with the curriculum beside it.
// HTML lessons show their content_html as Skilljar shows it (without si's
// styles), videos play, SCORM packages are unpacked and run against a small
// SCORM 1.2 API in the page, so a quiz or a deck reports its completion.
// Progress is kept in the browser. A change to the course rebuilds it and
// the page reloads.

//go:embed skilljarplay.html
var skilljarPage string

// sjView is one build of the preview: the course as the page gets it.
type sjView struct {
	Gen         int        `json:"gen"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Duration    string     `json:"duration"`
	Lessons     []sjViewLn `json:"lessons"`
	Warnings    []string   `json:"warnings,omitempty"`
	Error       string     `json:"error,omitempty"`
}

type sjViewLn struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Type    string `json:"type"`           // SECTION, HTML, ASSET, WEB_PACKAGE
	HTML    string `json:"html,omitempty"` // HTML: content_html, as Skilljar gets it
	Src     string `json:"src,omitempty"`  // ASSET: the video; WEB_PACKAGE: the package's launch page
	Seconds int    `json:"seconds,omitempty"`
}

var sjHrefRE = regexp.MustCompile(`adlcp:scormtype="sco"\s+href="([^"]+)"`)

type sjPreview struct {
	dir, tmp string
	mu       sync.Mutex
	gen      int
	view     sjView
}

// build compiles the course into tmp/g<gen>/ and unpacks its packages.
func (p *sjPreview) build() {
	p.mu.Lock()
	gen := p.gen + 1
	p.mu.Unlock()
	v := sjView{Gen: gen}
	defer func() {
		p.mu.Lock()
		p.gen, p.view = gen, v
		p.mu.Unlock()
		os.RemoveAll(filepath.Join(p.tmp, fmt.Sprintf("g%d", gen-2))) // the build before last: no page still reads it
	}()
	g, err := deck.LoadGuide(p.dir)
	if err != nil {
		v.Error = err.Error()
		return
	}
	if len(g.Problems) > 0 {
		v.Error = fmt.Sprintf("%s (run si check)", g.Problems[0])
		return
	}
	root := filepath.Join(p.tmp, fmt.Sprintf("g%d", gen))
	files := filepath.Join(root, "files")
	if err := os.MkdirAll(files, 0o755); err != nil {
		v.Error = err.Error()
		return
	}
	var warn bytes.Buffer
	base := fmt.Sprintf("/_sj/g%d/files", gen)
	c, _, err := skilljarCourse(g, base, files, &warn)
	for _, l := range strings.Split(strings.TrimSpace(warn.String()), "\n") {
		if l = strings.TrimPrefix(strings.TrimSpace(l), "si: warning: "); l != "" {
			v.Warnings = append(v.Warnings, l)
		}
	}
	if err != nil {
		v.Error = err.Error()
		return
	}
	v.Title, v.Description, v.Duration = c.Title, c.Description, c.Duration
	for _, l := range c.Lessons {
		ln := sjViewLn{Key: l.Key, Title: l.Title, Type: l.Type, HTML: l.HTML, Seconds: l.Seconds}
		switch l.Type {
		case "ASSET":
			ln.Src = l.URL
		case "WEB_PACKAGE":
			name := strings.TrimSuffix(path.Base(l.URL), ".zip")
			launch, err := sjUnpack(filepath.Join(files, path.Base(l.URL)), filepath.Join(root, "pkg", name))
			if err != nil {
				v.Warnings = append(v.Warnings, l.Key+": "+err.Error())
				continue
			}
			ln.Src = fmt.Sprintf("/_sj/g%d/pkg/%s/%s", gen, name, launch)
		}
		v.Lessons = append(v.Lessons, ln)
	}
}

// sjUnpack unzips a SCORM package into dst and returns its launch page.
func sjUnpack(zipPath, dst string) (string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	launch := ""
	for _, f := range zr.File {
		name := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(name) { // a package never writes outside its folder
			return "", fmt.Errorf("package entry %q leaves its folder", f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		data, err := io.ReadAll(io.LimitReader(rc, 512<<20))
		rc.Close()
		if err != nil {
			return "", err
		}
		if f.Name == "imsmanifest.xml" {
			if m := sjHrefRE.FindSubmatch(data); m != nil {
				launch = string(m[1])
			}
		}
		out := filepath.Join(dst, name)
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(out, data, 0o644); err != nil {
			return "", err
		}
	}
	if launch == "" {
		return "", errors.New("no launch page in imsmanifest.xml")
	}
	return launch, nil
}

// signature changes when a course file does (.si/ and dot folders left out).
func (p *sjPreview) signature() string {
	var b strings.Builder
	filepath.WalkDir(p.dir, func(fp string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && fp != p.dir && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if info, err := d.Info(); err == nil && !d.IsDir() {
			fmt.Fprintf(&b, "%s %d %d\n", fp, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return b.String()
}

func (p *sjPreview) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, skilljarPage)
	})
	mux.HandleFunc("GET /_sj/course.json", func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		v := p.view
		p.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(v)
	})
	mux.HandleFunc("GET /_sj/gen", func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		g := p.gen
		p.mu.Unlock()
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, g)
	})
	mux.Handle("GET /_sj/", http.StripPrefix("/_sj/", http.FileServer(http.Dir(p.tmp))))
	return mux
}

// playSkilljar is si play --skilljar <course dir>.
func playSkilljar(dir string, o *options, stdout, stderr io.Writer) int {
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return usageErr(stderr, "--skilljar previews a course folder (with _course.md): si play --skilljar course/")
	}
	if _, err := os.Stat(filepath.Join(dir, deck.CourseFile)); err != nil {
		return usageErr(stderr, dir+" has no "+deck.CourseFile+": --skilljar previews a course")
	}
	tmp, err := os.MkdirTemp("", "si-skilljar-")
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	defer os.RemoveAll(tmp)
	p := &sjPreview{dir: dir, tmp: tmp}
	p.build()
	if e := p.view.Error; e != "" {
		fmt.Fprintf(stderr, "si: %s\n", e)
	}
	for _, w := range p.view.Warnings {
		fmt.Fprintf(stderr, "si: warning: %s\n", w)
	}
	ln, err := net.Listen("tcp", o.addr)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	url := "http://" + ln.Addr().String() + "/"
	fmt.Fprintf(stdout, "si play --skilljar: %s as Skilljar shows it, at %s\n", p.view.Title, url)
	fmt.Fprintln(stdout, "Nothing is published and the course folder is not written to; a change rebuilds the preview. Ctrl+C stops.")
	hs := &http.Server{Handler: p.handler(), ReadHeaderTimeout: 10 * time.Second}
	go hs.Serve(ln)
	if !o.noOpen {
		openBrowser(url)
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	sig := p.signature()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			hs.Close()
			return exitOK
		case <-tick.C:
			if s := p.signature(); s != sig {
				sig = s
				p.build()
				fmt.Fprintf(stdout, "rebuilt (%d lessons)\n", len(p.view.Lessons))
			}
		}
	}
}
