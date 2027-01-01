// Package serve is the `si play` server: decks are rendered from markdown on
// every request, and a polling watcher pushes a reload over server-sent
// events when a deck, an asset or a user stylesheet changes.
package serve

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/sandbox"
	"github.com/felipeg48/simple-ideas/internal/ui"
	"github.com/felipeg48/simple-ideas/internal/videdit"
	"github.com/felipeg48/simple-ideas/internal/webdemo"
)

// Server renders the decks under Root (a directory or one .md file).
type Server struct {
	pos *positions // where each deck open in a browser is (position.go)
	gen int        // Broadcast count, sent on connect (guarded by mu)
	// Transcribe, when set, makes Record's live transcript (record.go): a
	// 16 kHz WAV in, WebVTT out (the local mlx-whisper or whisper.cpp).
	Transcribe  func(wav, lang string) ([]byte, error)
	Root        string     // directory or deck file
	CSSPaths    []string   // user CSS files or directories (--css)
	Theme       string     // --theme override; empty keeps each deck's theme: front matter
	Conf        string     // --conf path; empty falls back to si.conf next to the deck
	Terminal    bool       // enable the play terminal drawer; set only on a loopback address
	CheckDir    string     // si lab: page checks run here (the lab folder), not beside the page
	LabServer   bool       // si lab: pages are one learner's lab (the workspace)
	CleanPrompt bool       // the drawer's shells start with si's neutral prompt, no user rc (filming; si.conf terminal.prompt: clean)
	Relay       bool       // POST /_si/relay: forward and sign course result events (a loopback address, or --relay)
	Class       bool       // --class: courses send their events to /_si/class/event; the dashboard at /_si/class (class.go)
	ClassKey    string     // --class: the key of the dashboard link for other devices (the loopback needs none)
	watchMu     sync.Mutex // Watch's baseline, also moved by quietly
	watchSig    uint64
	guideMu     sync.Mutex             // one guide render at a time: tabs reloading together share it
	guides      map[string]guideRender // the last render of each guide, by guideKey
	outside     map[string]bool        // files a page includes from outside dir (../code/x.yaml): watched too; under watchMu
	Dev         bool                   // --dev: in-place hot reload instead of full-page reload
	Remote      bool                   // --remote: decks join the relay (see remote.go)
	RemoteQR    *render.RemoteQR       // --remote: the role links and QR codes the q key shows (loopback pages)
	AudienceKey string                 // --audience: the key of the audience pages (follow along), not the presenter's
	Title       string                 // --title / --site: the index page title; empty uses the directory name
	Interval    time.Duration
	Autoplay    bool                // --autoplay: decks open with the Auto-play bar ready
	Instructor  bool                // a course renders for the instructor (si play; si serve --instructor), else the learner
	Voicer      webdemo.Voicer      // auto-play voices (voice.go); nil: the voice programs, through the cache
	Sandbox     func() *sandbox.Box // the lab's Docker box (si play; nil or nil box: none yet): drawer tabs and checks run in it (sandbox.go)
	SandboxAll  bool                // the box is a course's (_course.md): every page's checks run in it, not only the pages with sandbox:
	Bundle      string              // --bundle: a built preview folder; its page is served until the first change (bundle.go)
	ProjectConf bool                // render with the project's si.conf only, not the user's: a native preview bundle's settings (bundle.go)

	dir     string
	file    string // set when Root is a single deck
	mu      sync.Mutex
	clients map[chan struct{}]string // live-reload streams -> the page's role (monitor.go)
	term    *termHub
	browser browserProxies // floating browser windows (w): per-origin loopback proxies
	relay   *relay
	polls   *polls     // si play --audience: the ballots (poll.go)
	qa      *qa        // si play --audience: the questions (qa.go)
	clouds  *clouds    // si play --audience: the word clouds (cloud.go)
	rec     recorder   // Record your talk (record.go)
	rev     *reviews   // review comments (review.go)
	class   *classRoom // --class: the learners' events (class.go)
	classMu sync.Mutex
	revOnce sync.Once
	voiceMu sync.Mutex   // one voicing at a time (voice.go)
	warned  sync.Map     // auto-play warnings already logged
	blobs   sync.Map     // --bundle: media the bundle's page inlined, by name (bundle.go)
	linked  sync.Map     // --bundle: each page with its media linked, by path and stamp (bundle.go)
	files   atomic.Int64 // files the watcher looked at last (Live)

	Mon      MonitorInfo  // what the monitor shows that only the command knows (monitor.go)
	monitors atomic.Int64 // web monitor pages open
	monMu    sync.Mutex
	smp      ui.Sampler // CPU and memory, sampled for both monitors (Stats)
	sampled  time.Time
	cpu      ui.Stats
}

// New prepares a server for root.
func New(root string, css []string, theme, conf string) (*Server, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	s := &Server{Root: abs, CSSPaths: css, Theme: theme, Conf: conf, Interval: 300 * time.Millisecond, clients: map[chan struct{}]string{}}
	if st.IsDir() {
		s.dir = abs
	} else {
		s.dir, s.file = filepath.Dir(abs), abs
	}
	s.term = newTermHub(s.dir)
	s.term.quiet = s.quietly
	s.term.clean = func() bool {
		return s.CleanPrompt || s.config().TermPrompt == "clean"
	}
	s.term.deckShell = func(r *http.Request) string { // the page that opens the tab names its deck
		u, err := url.Parse(r.Referer())
		if err != nil {
			return ""
		}
		md := s.source(strings.TrimSuffix(path.Clean("/"+u.Path), ".html"))
		if md == "" {
			return ""
		}
		d, err := deck.Parse(md)
		if err != nil {
			return ""
		}
		return d.Meta.Shell
	}
	s.term.box = func() *sandbox.Box {
		if s.Sandbox == nil {
			return nil
		}
		return s.Sandbox()
	}
	s.relay = newRelay()
	s.polls = newPolls()
	s.qa = newQA()
	s.clouds = newClouds()
	return s, nil
}

// Handler serves the index, the decks, the SSE endpoint and static files.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /_si/health", func(w http.ResponseWriter, r *http.Request) { // a probe: a container's HEALTHCHECK, Kubernetes
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /_si/ready", s.ready) // a warm start: the client loads the page once (bundle.go)
	mux.HandleFunc("GET /_si/bundle-media/{name}", s.bundleMedia)
	mux.HandleFunc("/_si/events", s.events)
	if s.pos == nil {
		s.pos = newPositions()
	}
	mux.HandleFunc("POST /_si/position", s.pos.post)
	mux.HandleFunc("POST /_si/position/cmd", s.pos.command)
	mux.HandleFunc("GET /_si/position/events", s.pos.events)
	mux.HandleFunc("GET /_si/voice/{slide}/{part}", localOnly(s.voice)) // auto-play: runs the voice programs, loopback only
	mux.HandleFunc("GET /_si/t2s", localOnly(s.t2s))                    // listen (feature: t2s): the same voices, a sentence at a time
	mux.HandleFunc("POST /_si/callout", localOnly(s.callout))           // writes files: never on the remote listener
	s.recordRoutes(mux)                                                 // Record your talk: loopback only (record.go)
	mux.HandleFunc("GET /_si/qr", localOnly(s.qrPage))                  // the --remote links as codes: carries the key, loopback only
	s.authorRoutes(mux)                                                 // review comments: read, follow, reply, resolve (loopback)
	if s.Mon.Key != "" {
		s.monitorRoutes(mux, s.monitorLocal) // the web monitor: loopback, the run's key, the same origin (monitor.go)
	}
	if s.Remote {
		mux.HandleFunc("GET /_si/remote/events", s.relay.events)
		mux.HandleFunc("POST /_si/remote/send", s.relay.send)
		mux.HandleFunc("POST /_si/qa", localOnly(s.qaState)) // the presenter's Q&A buttons (deck, teleprompter)
		mux.HandleFunc("POST /_si/cloud", localOnly(s.cloudHide))
	}
	if s.Terminal {
		// Play terminal: loopback only (see Server.Terminal). Embedded xterm.js
		// assets are static; the shell endpoints run per tab.
		mux.Handle("/_si/term/assets/", http.StripPrefix("/_si/term/assets/", http.FileServer(http.FS(assets.TermFS))))
		// Method-restricted: a GET (link, <img>, navigation) never starts or
		// drives a shell; only the drawer's fetch POSTs do. out is the stream.
		mux.HandleFunc("POST /_si/term/api/new", localOnly(s.term.newTab))
		mux.HandleFunc("GET /_si/term/api/out", localOnly(s.term.out))
		mux.HandleFunc("GET /_si/term/api/ws", localOnly(s.term.ws)) // output and keystrokes on one WebSocket (ws.go)
		mux.HandleFunc("GET /_si/term/api/read", localOnly(s.term.read))
		mux.HandleFunc("GET /_si/term/api/list", localOnly(s.term.list))
		mux.HandleFunc("POST /_si/term/api/in", localOnly(s.term.in))
		mux.HandleFunc("POST /_si/term/api/resize", localOnly(s.term.resize))
		mux.HandleFunc("POST /_si/term/api/close", localOnly(s.term.close))
		mux.HandleFunc("GET /_si/term/api/ls", localOnly(s.term.ls))
		mux.HandleFunc("GET /_si/term/api/cat", localOnly(s.term.cat))
		mux.HandleFunc("GET /_si/term/api/raw", localOnly(s.term.raw))
		mux.HandleFunc("POST /_si/term/api/save", localOnly(s.term.save))
		mux.HandleFunc("GET /_si/term/api/stat", localOnly(s.term.stat))
		mux.HandleFunc("POST /_si/term/api/create", localOnly(s.term.create))
		mux.HandleFunc("POST /_si/term/api/rename", localOnly(s.term.rename))
		mux.HandleFunc("POST /_si/term/api/delete", localOnly(s.term.delete))
		mux.HandleFunc("GET /_si/term/api/cwd", localOnly(s.term.cwd))
		mux.HandleFunc("GET /_si/term/api/find", localOnly(s.term.find))
		mux.HandleFunc("GET /_si/term/api/grep", localOnly(s.term.grep))
		mux.HandleFunc("POST /_si/browser/open", localOnly(s.browserOpen))
		mux.HandleFunc("POST /_si/check", localOnly(s.check))                     // a lab's ✓ Check: runs only the page's own check commands
		mux.HandleFunc("GET /_si/sandbox", localOnly(s.sandboxState))             // the lab's box: image, how it runs, its ports (sandbox.go)
		mux.HandleFunc("GET /_si/sandbox/port/{port}/", localOnly(s.sandboxPort)) // a sandbox-ports: link opens the box's port
	}
	if s.Relay {
		mux.HandleFunc("POST /_si/relay", s.hookRelay) // course result events, signed and forwarded (check.go)
	}
	if s.Class {
		s.classRoutes(mux) // the live class view (class.go)
	}
	mux.HandleFunc("/", s.pageRoot(s.Terminal))
	return mux
}

// pageRoot serves the index, the pages and the folder's files; term turns
// the terminal drawer on in the pages.
func (s *Server) pageRoot(term bool) http.HandlerFunc {
	static := s.static()
	return func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean("/" + r.URL.Path)
		switch {
		case p == "/" && s.file != "":
			http.Redirect(w, r, "/"+strings.TrimSuffix(filepath.Base(s.file), ".md")+".html", http.StatusFound)
		case p == "/" && s.source("/index") != "":
			http.Redirect(w, r, "/index.html", http.StatusFound) // a site's (or folder's) own index.md is the home page
		case p == "/index.html" && s.source("/index") == "" && s.bookPage(w, p): // a course home, a book cover
		case p == "/" || (p == "/index.html" && s.source("/index") == ""):
			if g, err := deck.LoadGuide(s.dir); err == nil && len(g.Pages) > 0 {
				http.Redirect(w, r, "/"+guideHome(g), http.StatusFound) // serving a guide folder: open its first page
				return
			}
			s.index(w)
		case s.file == "" && p != "/" && deck.IsGuideDir(filepath.Join(s.dir, filepath.FromSlash(p))):
			if g, err := deck.LoadGuide(filepath.Join(s.dir, filepath.FromSlash(p))); err == nil && len(g.Pages) > 0 {
				http.Redirect(w, r, strings.TrimSuffix(p, "/")+"/"+guideHome(g), http.StatusFound) // a guide folder opens at its first page
				return
			}
			static.ServeHTTP(w, r)
		case strings.HasSuffix(p, ".html"):
			md := s.source(strings.TrimSuffix(p, ".html"))
			if md == "" {
				if !s.bookPage(w, p) { // a book's generated pages (cover, contents, index, book.html)
					static.ServeHTTP(w, r)
				}
				return
			}
			s.deck(w, md, term)
		default:
			static.ServeHTTP(w, r)
		}
	}
}

func (s *Server) css() []render.Stylesheet {
	sheets, err := render.LoadCSS(s.CSSPaths)
	if err != nil {
		log.Printf("si play: %v", err)
	}
	return sheets
}

// deck renders one deck; term turns the terminal drawer on (loopback only).
func (s *Server) deck(w http.ResponseWriter, md string, term bool) { s.deckPage(w, md, term, false) }

// deckPage renders a deck; audience leaves Notes: and Points: out of the page
// (an audience phone must not be able to read the speaker's script).
func (s *Server) deckPage(w http.ResponseWriter, md string, term, audience bool) {
	if videdit.Is(md) { // a video edit: the preview player
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(videdit.Preview(md, s.config(), render.LiveReloadJS))
		return
	}
	d, err := deck.Parse(md)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.watchIncludes(d.Includes)
	cfg := s.config()
	for _, w := range cfg.Warnings {
		log.Printf("%s", w)
	}
	// The terminal drawer shows only when the capability is on (loopback play)
	// and the feature is not explicitly disabled in si.conf.
	termOn := term
	if v, ok := cfg.Features["terminal"]; ok && !v {
		termOn = false
	}
	opt := render.Options{LiveReload: true, Dev: s.Dev, ShowProblems: true, UserCSS: s.css(), Media: render.MediaLink, Theme: s.Theme, Config: cfg, Terminal: termOn, LabServer: s.LabServer && termOn, Checks: termOn, Relay: s.Relay && !audience, Class: s.Class && !audience, Remote: s.Remote, RemoteQR: s.RemoteQR, Pages: s.pages(cfg), NoSpeakerText: audience, VoiceServer: !audience, Autoplay: s.Autoplay && !audience, Instructor: s.Instructor && !audience}
	if g := deck.FindGuide(md, s.dir); g != nil && g.Item(md) != nil { // a guide or book renders as a whole (numbering, search across pages)
		s.writeBookPage(w, g, opt, filepath.Join(filepath.Dir(md), strings.TrimSuffix(filepath.Base(md), filepath.Ext(md))+".html"))
		return
	}
	if g := deck.FindGuide(md, s.dir); g != nil && g.Item(md) != nil { // a guide page: the guide's nav and settings
		if gd, err := deck.ParseWith(md, g.Defaults()); err == nil {
			d, opt.Guide = gd, g
		}
	}
	if !audience && opt.Guide == nil && !d.IsDoc() && s.servedBundle(w, md, d, opt) { // --bundle: the preview's page, not drawn again
		return
	}
	res := render.Deck(d, opt)
	for _, p := range res.Problems {
		log.Printf("si play: %s", p)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(res.HTML)
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// bookPage serves a book's generated page at URL path p, if p is one.
func (s *Server) bookPage(w http.ResponseWriter, p string) bool {
	name := path.Base(p)
	file := filepath.Join(s.dir, filepath.FromSlash(p))
	g := deck.FindGuide(file, s.dir)
	switch {
	case g != nil && g.IsCourse(): // the home, the completion page, a video lesson
	case name != "index.html" && name != "contents.html" && name != "book-index.html" && name != "book.html":
		return false
	case g == nil || !g.IsBook() || filepath.Dir(file) != g.Dir:
		return false
	}
	cfg := s.config()
	opt := render.Options{LiveReload: true, ShowProblems: true, UserCSS: s.css(), Media: render.MediaLink, Theme: s.Theme, Config: cfg, Instructor: s.Instructor, Relay: s.Relay, Class: s.Class}
	s.writeBookPage(w, g, opt, file)
	return true
}

// guideRender is a whole guide, rendered once for a state of the files.
type guideRender struct {
	sig   uint64
	pages []render.GuidePage
}

// guideKey names a guide render: its folder and every option the pages
// depend on (the audience's pages, without speaker text, never share the
// presenter's). Config and RemoteQR go by value; files go by signature.
func guideKey(g *deck.Guide, opt render.Options) string {
	cfg, _ := json.Marshal(opt.Config)
	qr, _ := json.Marshal(opt.RemoteQR)
	o := opt
	o.Config, o.RemoteQR, o.UserCSS, o.Pages, o.VoiceAudio, o.Guide = nil, nil, nil, nil, nil, nil
	return fmt.Sprintf("%s\x00%+v\x00%s\x00%s", g.Dir, o, cfg, qr)
}

// guidePages renders the whole guide, or gives the last render when no file
// the watcher sees has changed since (a book renders every chapter for any
// one page: numbers, cross-references, the index and search span them all).
func (s *Server) guidePages(g *deck.Guide, opt render.Options) []render.GuidePage {
	s.watchMu.Lock()
	sig := s.signature()
	s.watchMu.Unlock()
	key := guideKey(g, opt)
	s.guideMu.Lock()
	defer s.guideMu.Unlock()
	if c, ok := s.guides[key]; ok && c.sig == sig {
		return c.pages
	}
	pages, probs, _ := render.RenderGuide(g, opt)
	for _, pr := range probs {
		log.Printf("si: %s", pr)
	}
	if s.guides == nil {
		s.guides = map[string]guideRender{}
	}
	s.guides[key] = guideRender{sig, pages}
	return pages
}

// writeBookPage writes the page of the whole book (or guide) whose output
// file (inside the book folder) is file.
func (s *Server) writeBookPage(w http.ResponseWriter, g *deck.Guide, opt render.Options, file string) {
	pages := s.guidePages(g, opt)
	rel, _ := filepath.Rel(g.Dir, file)
	for _, pg := range pages {
		if pg.Rel == filepath.ToSlash(rel) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(pg.Result.HTML)
			return
		}
	}
	http.NotFound(w, nil)
}

// source is the .md (or .adoc) file a URL path (without .html) names, or "".
func (s *Server) source(stem string) string {
	for _, ext := range []string{".md", ".adoc", ".asciidoc"} {
		f := filepath.Join(s.dir, filepath.FromSlash(stem)+ext)
		if _, err := os.Stat(f); err == nil {
			return f
		}
	}
	return ""
}

// guideHome is the first page of a guide, relative to its folder.
func guideHome(g *deck.Guide) string {
	if g.IsBook() || g.IsCourse() {
		return "index.html" // the cover
	}
	r, _ := filepath.Rel(g.Dir, g.Home())
	return filepath.ToSlash(strings.TrimSuffix(r, filepath.Ext(r)) + ".html")
}

// pages is the find (/) page list for the served folder, read per request so
// a new deck or .html file shows up after a reload.
// ponytail: parses every deck per request; fine for a folder of talks.
func (s *Server) pages(cfg *config.Config) []render.Page {
	files := []string{s.file}
	if s.file == "" {
		files, _ = deck.List(s.dir)
	}
	var decks []*deck.Deck
	for _, f := range files {
		if d, err := deck.Parse(f); err == nil {
			decks = append(decks, d)
		}
	}
	return render.Pages(decks, s.file == "", false, s.dir, cfg)
}

func (s *Server) index(w http.ResponseWriter) {
	files, err := deck.List(s.dir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var entries []render.IndexEntry
	for _, f := range files {
		if d, err := deck.Parse(f); err == nil {
			e := render.Entry(d)
			for _, p := range []struct {
				dir  string
				href *string
			}{{"pdfs", &e.PDF}, {"handouts", &e.Handout}} { // PDFs si build --pdf / --handout (or si play --pdf) left beside the decks
				if _, err := os.Stat(filepath.Join(s.dir, p.dir, d.Name+".pdf")); err == nil {
					*p.href = p.dir + "/" + d.Name + ".pdf"
				}
			}
			entries = append(entries, e)
		}
	}
	if dirs, err := os.ReadDir(s.dir); err == nil { // a guide in a subfolder is one tile
		for _, e := range dirs {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || strings.HasPrefix(e.Name(), "_") {
				continue
			}
			if g, err := deck.LoadGuide(filepath.Join(s.dir, e.Name())); err == nil && len(g.Pages) > 0 {
				entries = append(entries, render.IndexEntry{Href: e.Name() + "/" + guideHome(g), Title: g.Meta.Title, Subtitle: g.Meta.Description,
					Lab: true, Kind: guideKind(g), Sections: len(g.Pages), Version: g.Meta.Version, Status: g.Meta.Status})
			}
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	title := s.Title
	if title == "" {
		title = filepath.Base(s.dir)
	}
	theme := s.Theme
	if theme == "" {
		theme = s.config().Theme
	}
	w.Write(render.Index(title, entries, render.Options{LiveReload: true, UserCSS: s.css(), Theme: theme}))
}

// events is the server-sent events endpoint: one `reload` event per change.
// The page names its role (?role=deck, teleprompter, tp…) for the monitor.
// With ?page=/talk.html it also carries the terminal teleprompter's commands
// for that page (the position stream's events), so a deck page holds one
// stream, not two: browsers allow six connections per host, and the Studio,
// its preview, a Play tab and the terminal drawer share them.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	s.eventsAs(w, r, pageRole(r.URL.Query().Get("role")))
}

// eventsAs is events for a page whose role the listener knows (an audience
// phone, a review page), whatever it says.
func (s *Server) eventsAs(w http.ResponseWriter, r *http.Request, role string) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	sseHeaders(w)
	ch := make(chan struct{}, 1)
	s.mu.Lock()
	s.clients[ch] = role
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.clients, ch)
		s.mu.Unlock()
	}()
	var pos chan posEvent // nil (never ready) without ?page=
	if page := r.URL.Query().Get("page"); page != "" && s.pos != nil && role != "audience" && role != "review" {
		pos = make(chan posEvent, 16)
		s.pos.mu.Lock()
		s.pos.subs[pos] = page
		s.pos.mu.Unlock()
		defer func() {
			s.pos.mu.Lock()
			delete(s.pos.subs, pos)
			s.pos.mu.Unlock()
		}()
	}
	s.mu.Lock()
	gen := s.gen
	s.mu.Unlock()
	// gen: the changes so far; a page that closed its stream while hidden
	// reloads when it comes back to a different number
	fmt.Fprintf(w, "retry: 1000\n: connected\nevent: gen\ndata: %d\n\n", gen)
	fl.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			fmt.Fprint(w, "event: reload\ndata: changed\n\n")
			fl.Flush()
		case e := <-pos:
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.kind, e.data)
			fl.Flush()
		}
	}
}

// Broadcast tells every connected page to reload.
func (s *Server) Broadcast() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gen++
	for ch := range s.clients {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// CloseTerminals tears down any open play-terminal shells. No-op unless the
// terminal was enabled. Call on server shutdown so demo shells don't orphan.
func (s *Server) CloseTerminals() {
	if s.term != nil {
		s.term.closeAll()
	}
	s.browser.closeAll()
}

// Watch polls the deck directory and the CSS paths and broadcasts a reload
// when anything changes. It returns when stop is closed.
// ponytail: mtime polling, no fsnotify dependency; fine for deck-sized trees.
func (s *Server) Watch(stop <-chan struct{}) {
	s.watchMu.Lock()
	s.watchSig = s.signature()
	s.watchMu.Unlock()
	t := time.NewTicker(s.Interval)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			s.watchMu.Lock()
			sig := s.signature()
			changed := sig != s.watchSig
			s.watchSig = sig
			s.watchMu.Unlock()
			if changed {
				log.Printf("si play: change detected, reloading")
				s.Broadcast()
			}
		}
	}
}

// quietly runs write (a Viewer save) and takes its change into the watcher's
// baseline, so it causes no reload.
// ponytail: any other change in the same instant is absorbed too; the next one reloads.
func (s *Server) quietly(write func()) {
	s.watchMu.Lock()
	defer s.watchMu.Unlock()
	write()
	s.watchSig = s.signature()
}

// Quietly is quietly for other packages: si play --pdf writes a deck's PDF
// without reloading the deck on screen.
func (s *Server) Quietly(write func()) { s.quietly(write) }

// watchIncludes adds the included files outside the served folder to what
// Watch looks at, quietly: a new one is the baseline, not a change.
func (s *Server) watchIncludes(files []string) {
	var add []string
	for _, f := range files {
		if r, err := filepath.Rel(s.dir, f); err == nil && !strings.HasPrefix(r, "..") {
			continue // the folder walk sees it
		}
		add = append(add, f)
	}
	if len(add) == 0 {
		return
	}
	s.watchMu.Lock()
	defer s.watchMu.Unlock()
	fresh := false
	for _, f := range add {
		if !s.outside[f] {
			if s.outside == nil {
				s.outside = map[string]bool{}
			}
			s.outside[f], fresh = true, true
		}
	}
	if fresh {
		s.watchSig = s.signature()
	}
}

// recordingRE is a recording folder's name: <talk>-<date-time>.
var recordingRE = regexp.MustCompile(`-\d{4}-\d{2}-\d{2}-\d{6}$`)

// isRecording is a folder ● Record writes into (recordings/<talk>-<date-time>):
// its audio grows every few seconds and is no deck input, so the watcher
// skips it (or the slides would reload mid-talk).
func isRecording(dir string) bool {
	return filepath.Base(filepath.Dir(dir)) == "recordings" && recordingRE.MatchString(filepath.Base(dir))
}

func (s *Server) signature() uint64 {
	h, n := fnv.New64a(), 0
	add := func(p string, info fs.FileInfo) {
		fmt.Fprintf(h, "%s|%d|%d\n", p, info.ModTime().UnixNano(), info.Size())
		n++
	}
	walk := func(root string) {
		filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			name := e.Name()
			if p != root && (strings.HasPrefix(name, ".") || name == "node_modules" || e.IsDir() && isRecording(p)) {
				if e.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(name, ".log") { // logs a demo writes are no deck input (the Viewer can Follow them)
				return nil
			}
			if info, err := e.Info(); err == nil && !e.IsDir() {
				add(p, info)
			}
			return nil
		})
	}
	walk(s.dir)
	for _, c := range s.CSSPaths {
		walk(c)
	}
	for _, f := range slices.Sorted(maps.Keys(s.outside)) {
		if info, err := os.Stat(f); err == nil {
			add(f, info)
		}
	}
	s.files.Store(int64(n))
	return h.Sum64()
}

// Live is what the si play monitor shows of the server.
type Live struct {
	Shells, Pages, Files int            // terminal drawer shells, pages open (live reload and the class and monitor pages), files watched
	Roles                map[string]int // pages open by role: deck, teleprompter, tp, draw, clicker, audience, review, class, monitor, page
	Slide, Slides        int            // the last position a deck sent: slide (1-based) of Slides; 0 = none yet
	Step, Steps          int
	SlideAt, TalkAt      time.Time // when that slide was reached, when the first position came
}

// Live reports the server's shells, open pages, watched files and the
// latest deck position.
func (s *Server) Live() Live {
	if s.files.Load() == 0 {
		s.watchMu.Lock()
		s.signature()
		s.watchMu.Unlock()
	}
	l := Live{Files: int(s.files.Load())}
	l.Roles = map[string]int{}
	s.mu.Lock()
	for _, r := range s.clients {
		l.Roles[r]++
	}
	s.mu.Unlock()
	if n := s.monitors.Load(); n > 0 {
		l.Roles["monitor"] = int(n)
	}
	s.classMu.Lock()
	c := s.class
	s.classMu.Unlock()
	if c != nil {
		c.mu.Lock()
		if n := len(c.subs); n > 0 {
			l.Roles["class"] = n
		}
		c.mu.Unlock()
	}
	for _, n := range l.Roles {
		l.Pages += n
	}
	if s.term != nil {
		s.term.mu.Lock()
		l.Shells = len(s.term.tabs)
		s.term.mu.Unlock()
	}
	if s.pos != nil {
		s.pos.mu.Lock()
		raw := s.pos.last[s.pos.newest]
		l.SlideAt, l.TalkAt = s.pos.slideAt, s.pos.began
		s.pos.mu.Unlock()
		var p position
		if json.Unmarshal(raw, &p) == nil && p.N > 0 {
			l.Slide, l.Slides, l.Step, l.Steps = p.I+1, p.N, p.K, p.Steps
		}
	}
	return l
}

func guideKind(g *deck.Guide) string {
	switch {
	case g.IsBook():
		return "book"
	case g.IsSite():
		return "site"
	case g.IsCourse():
		return "course"
	}
	return "guide"
}
