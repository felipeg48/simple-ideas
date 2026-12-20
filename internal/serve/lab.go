package serve

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/sandbox"
)

// Lab is si lab: one learner, one key. It is si class for a single seat
// whose box is this machine (the lab's container): the drawer's shells, the
// Run buttons and the page checks run here, in Dir (/lab in the image).
type Lab struct {
	Key  string // the key the learner gives once (/go/<key>); a cookie after
	Dir  string // where shells start and checks run
	Orig string // a pristine copy of Dir (/lab.orig in an image): Reset copies it back; "" no reset
	hub  *termHub
	mu   sync.Mutex
}

const labCookie = "si_lab"

// NewLabKey is a key easy to read and type: 7Q2M-4KXD.
func NewLabKey() string {
	const abc = "23456789ABCDEFGHJKMNPQRSTUVWXYZ" // no 0/O, 1/I/L
	b := make([]byte, 8)
	rand.Read(b)
	for i := range b {
		b[i] = abc[int(b[i])%len(abc)]
	}
	return string(b[:4]) + "-" + string(b[4:])
}

func (l *Lab) ok(r *http.Request) bool {
	c, err := r.Cookie(labCookie)
	return err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(l.key())) == 1
}

// key is the current key (the operator may make a new one).
func (l *Lab) key() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Key
}

// LabHandler is everything the learner reaches: the key link, the lab's
// pages with the drawer, shells and checks on this machine, the events
// for live reload and a health probe. The sources (.md, si.conf, dot and
// underscore files) are never served.
func (s *Server) LabHandler(l *Lab) http.Handler {
	if l.hub == nil {
		l.hub = newTermHub(l.Dir)
	}
	s.CheckDir, s.LabServer = l.Dir, true
	mux := http.NewServeMux()
	pages := s.pageRoot(true)
	mux.HandleFunc("GET /_si/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok\n")) })
	mux.HandleFunc("GET /go/{key}", func(w http.ResponseWriter, r *http.Request) {
		k := strings.ToUpper(strings.TrimSpace(r.PathValue("key")))
		if subtle.ConstantTimeCompare([]byte(k), []byte(l.key())) != 1 {
			labGate(w, http.StatusUnauthorized, "That key does not open this lab. Copy it again from the container's log.")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: labCookie, Value: l.key(), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		home := "/"
		if files, err := deck.List(s.dir); err == nil && len(files) == 1 { // a one-page lab opens on its page
			home = "/" + strings.TrimSuffix(filepath.Base(files[0]), filepath.Ext(files[0])) + ".html"
		}
		http.Redirect(w, r, home, http.StatusFound)
	})
	mux.HandleFunc("GET /go", func(w http.ResponseWriter, r *http.Request) {
		if k := r.URL.Query().Get("key"); k != "" {
			http.Redirect(w, r, "/go/"+k, http.StatusFound)
			return
		}
		labGate(w, http.StatusOK, "")
	})
	mux.Handle("GET /_si/term/assets/", http.StripPrefix("/_si/term/assets/", http.FileServer(http.FS(assets.TermFS))))
	gate := func(post bool, h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !l.ok(r) {
				if strings.HasPrefix(r.URL.Path, "/_si/") {
					http.Error(w, "open the lab with its key first", http.StatusForbidden)
				} else {
					labGate(w, http.StatusUnauthorized, "")
				}
				return
			}
			if post && !sameOrigin(r) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			w.Header().Set("Referrer-Policy", "no-referrer")
			h(w, r)
		}
	}
	mux.HandleFunc("POST /_si/term/api/new", gate(true, l.hub.newTab))
	mux.HandleFunc("GET /_si/term/api/out", gate(false, l.hub.out))
	mux.HandleFunc("GET /_si/term/api/ws", gate(true, l.hub.ws)) // gate(true): a WebSocket needs the Origin check
	mux.HandleFunc("GET /_si/term/api/read", gate(false, l.hub.read))
	mux.HandleFunc("GET /_si/term/api/list", gate(false, l.hub.list))
	mux.HandleFunc("POST /_si/term/api/in", gate(true, l.hub.in))
	mux.HandleFunc("POST /_si/term/api/resize", gate(true, l.hub.resize))
	mux.HandleFunc("POST /_si/term/api/close", gate(true, l.hub.close))
	// the Viewer: read and edit the lab's files (the drawer's file tabs)
	mux.HandleFunc("GET /_si/term/api/ls", gate(false, l.hub.ls))
	mux.HandleFunc("GET /_si/term/api/cat", gate(false, l.hub.cat))
	mux.HandleFunc("GET /_si/term/api/raw", gate(false, l.hub.raw))
	mux.HandleFunc("POST /_si/term/api/save", gate(true, l.hub.save))
	mux.HandleFunc("GET /_si/term/api/stat", gate(false, l.hub.stat))
	mux.HandleFunc("POST /_si/term/api/create", gate(true, l.hub.create))
	mux.HandleFunc("POST /_si/term/api/rename", gate(true, l.hub.rename))
	mux.HandleFunc("POST /_si/term/api/delete", gate(true, l.hub.delete))
	mux.HandleFunc("GET /_si/term/api/cwd", gate(false, l.hub.cwd))
	mux.HandleFunc("GET /_si/term/api/find", gate(false, l.hub.find))
	mux.HandleFunc("GET /_si/term/api/grep", gate(false, l.hub.grep))
	mux.HandleFunc("GET /_si/lab/progress", gate(false, l.progressGet))
	mux.HandleFunc("POST /_si/lab/progress", gate(true, l.progressPost))
	mux.HandleFunc("POST /_si/lab/reset", gate(true, func(w http.ResponseWriter, r *http.Request) {
		if err := l.Reset(); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.Write([]byte("reset\n"))
	}))
	mux.HandleFunc("POST /_si/check", gate(true, func(w http.ResponseWriter, r *http.Request) {
		s.checkIn(w, r, func(*deck.Deck) *sandbox.Box { return nil })
	}))
	mux.HandleFunc("GET /_si/events", gate(false, func(w http.ResponseWriter, r *http.Request) { s.eventsAs(w, r, "learner") }))
	mux.HandleFunc("/", gate(false, func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean("/" + r.URL.Path)
		switch ext := path.Ext(p); {
		case strings.HasPrefix(p, "/_si/") || strings.Contains(p, "/.") || strings.Contains(p, "/_"),
			ext == ".md" || ext == ".adoc" || ext == ".asciidoc" || ext == ".conf":
			http.NotFound(w, r) // the sources (solutions), si.conf, dot and underscore files
		default:
			pages(w, r)
		}
	}))
	return mux
}

// Close ends the learner's shells.
func (l *Lab) Close() {
	if l.hub != nil {
		l.hub.closeAll()
	}
}

// labGate is the page that asks for the key.
func labGate(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	note := ""
	if msg != "" {
		note = `<p class="bad">` + msg + `</p>`
	}
	fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Open the lab</title>
<style>:root{color-scheme:light dark}body{margin:0;min-height:100vh;display:grid;place-items:center;font:16px/1.5 system-ui,sans-serif;background:#f4f3f2;color:#16181d}
@media (prefers-color-scheme:dark){body{background:#121419;color:#eceef3}form{background:#1a1d24!important;border-color:#2c313b!important}}
form{display:grid;gap:12px;width:min(92vw,360px);padding:24px;background:#fff;border:1px solid #dedbd6;border-radius:12px}
h1{margin:0;font-size:20px}input{font:600 17px ui-monospace,Menlo,monospace;letter-spacing:.12em;padding:9px 12px;border:1px solid #2f55d4;border-radius:8px;text-transform:uppercase}
button{justify-self:start;font:600 14px system-ui;padding:8px 16px;border:0;border-radius:8px;background:#2f55d4;color:#fff}.bad{color:#c0392b;margin:0}small{color:#7a7f8a}</style>
<form action="/go" method="get"><h1>Open the lab</h1><p style="margin:0">This lab gives you a terminal. Enter the key printed when it started.</p>%s
<input name="key" placeholder="7Q2M-4KXD" autocomplete="off" autofocus aria-label="Key"><button>Open the lab</button><small>Or open the link from the log: it carries the key.</small></form>`, note)
}

// progressFile is where a lab keeps the checks that passed, beside the
// learner's files (so a volume keeps it with them).
func (l *Lab) progressFile() string { return filepath.Join(l.Dir, ".si-progress.json") }

type labProgress struct {
	Pages map[string]map[string]bool `json:"pages"` // page path → check command → passed
}

func (l *Lab) progress() labProgress {
	p := labProgress{Pages: map[string]map[string]bool{}}
	if b, err := os.ReadFile(l.progressFile()); err == nil {
		json.Unmarshal(b, &p)
	}
	if p.Pages == nil {
		p.Pages = map[string]map[string]bool{}
	}
	return p
}

func (l *Lab) progressGet(w http.ResponseWriter, r *http.Request) {
	l.mu.Lock()
	p := l.progress()
	l.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (l *Lab) progressPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Page, Cmd string
		Pass      bool
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&req); err != nil || req.Page == "" || req.Cmd == "" {
		http.Error(w, "want {page, cmd, pass}", http.StatusBadRequest)
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.progress()
	if p.Pages[req.Page] == nil {
		p.Pages[req.Page] = map[string]bool{}
	}
	if req.Pass {
		p.Pages[req.Page][req.Cmd] = true
	} else {
		delete(p.Pages[req.Page], req.Cmd)
	}
	b, _ := json.MarshalIndent(p, "", "  ")
	if err := os.WriteFile(l.progressFile(), b, 0o644); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Reset puts the lab folder back as the image shipped it (Orig), clears the
// progress and ends the shells: a fresh start for the whole lab.
func (l *Lab) Reset() error {
	if l.Orig == "" {
		return fmt.Errorf("this lab has no pristine copy to reset from")
	}
	if _, err := os.Stat(l.Orig); err != nil {
		return fmt.Errorf("the pristine copy %s is missing", l.Orig)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hub.closeAll()
	entries, err := os.ReadDir(l.Dir)
	if err != nil {
		return err
	}
	for _, e := range entries { // the folder itself stays (it may be a volume's mount point)
		if err := os.RemoveAll(filepath.Join(l.Dir, e.Name())); err != nil {
			return err
		}
	}
	return filepath.Walk(l.Orig, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(l.Orig, p)
		dst := filepath.Join(l.Dir, rel)
		if fi.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, fi.Mode().Perm()|0o600)
	})
}
