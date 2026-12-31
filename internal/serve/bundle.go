// si play --bundle: the native app's preview bundle served as the play page
// until the first change, so Play does not draw the deck a second time.

package serve

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/render"
)

// layered opens a file from the first file system that has it: the bundle,
// then the workspace (a media path the bundle did not copy).
type layered []http.FileSystem

func (l layered) Open(name string) (http.File, error) {
	var err error
	for _, fs := range l {
		f, e := fs.Open(name)
		if e == nil {
			return f, nil
		}
		err = e
	}
	return nil, err
}

// static serves the folder's files; with a bundle, the bundle's first.
func (s *Server) static() http.Handler {
	if s.Bundle == "" {
		return http.FileServer(http.Dir(s.dir))
	}
	return http.FileServer(layered{http.Dir(s.Bundle), http.Dir(s.dir)})
}

// bundlePage is the built page the bundle holds for md, while it is still
// the deck on disk: nothing changed since si play started (no reload sent)
// and neither md nor an include is newer than the page.
func (s *Server) bundlePage(md string, d *deck.Deck) []byte {
	if s.Bundle == "" {
		return nil
	}
	s.mu.Lock()
	gen := s.gen
	s.mu.Unlock()
	if gen != 0 {
		return nil
	}
	rel, err := filepath.Rel(s.dir, md)
	if err != nil || strings.HasPrefix(rel, "..") {
		return nil
	}
	p := filepath.Join(s.Bundle, strings.TrimSuffix(rel, filepath.Ext(rel))+".html")
	st, err := os.Stat(p)
	if err != nil {
		return nil
	}
	for _, f := range append([]string{md}, d.Includes...) {
		if fs, err := os.Stat(f); err == nil && fs.ModTime().After(st.ModTime()) {
			return nil
		}
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	return b
}

// servedBundle writes the bundle's page for md as the play page; false when
// there is none or it is not a built slide deck (the caller renders).
func (s *Server) servedBundle(w http.ResponseWriter, md string, d *deck.Deck, opt render.Options) bool {
	page := s.bundlePage(md, d)
	if page == nil {
		return false
	}
	out, err := render.PlayBundle(page, d, opt)
	if err != nil {
		if _, seen := s.warned.LoadOrStore("bundle:"+md, true); !seen {
			log.Printf("si play: --bundle: %s: %v; rendering it", filepath.Base(md), err)
		}
		return false
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(out)
	return true
}

// ready answers GET /_si/ready once the server serves pages (a page with
// setup steps answers from the getting-ready gate until they pass): a client
// that started si play before its window opens loads the page once.
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(struct {
		Ready  bool   `json:"ready"`
		URL    string `json:"url,omitempty"`
		Bundle bool   `json:"bundle,omitempty"`
	}{true, s.Mon.Open, s.Bundle != ""})
}
