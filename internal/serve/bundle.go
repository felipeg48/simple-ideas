// si play --bundle: the native app's preview bundle served as the play page
// until the first change, so Play does not draw the deck a second time.

package serve

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/config"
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
	key := p + "\x00" + strconv.FormatInt(st.Size(), 10) + "." + strconv.FormatInt(st.ModTime().UnixNano(), 10)
	if b, ok := s.linked.Load(key); ok {
		return b.([]byte)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	b = s.linkInlined(b)
	s.linked.Store(key, b)
	return b
}

// BundleInfo is the file a native preview bundle (si_native_preview,
// protocol 2 and 3) writes beside its page: the settings it was drawn with.
// si play --bundle renders with the same ones after a change, so the look
// does not change mid-talk (issue #84).
const BundleInfo = ".si-bundle.json"

// BundleSettings is a bundle folder's BundleInfo: projectConf when the page
// was drawn with the project's si.conf alone (a native preview, whose
// private home has no user si.conf). A folder without it (si build output)
// was drawn with the user's si.conf too.
func BundleSettings(dir string) (projectConf bool) {
	b, err := os.ReadFile(filepath.Join(dir, BundleInfo))
	if err != nil {
		return false
	}
	var info struct {
		UserConf *bool `json:"user_conf"`
	}
	return json.Unmarshal(b, &info) == nil && info.UserConf != nil && !*info.UserConf
}

// config is the settings pages render with: the user's si.conf (or --conf)
// under the project's, or the project's alone for a native bundle.
func (s *Server) config() *config.Config {
	if s.ProjectConf {
		return config.LoadProject(filepath.Join(s.dir, "si.conf"))
	}
	return config.Load(s.Conf, filepath.Join(s.dir, "si.conf"))
}

// inlinedRE is a base64 data URI in a page.
var inlinedRE = regexp.MustCompile(`data:([a-z]+/[a-zA-Z0-9.+-]+);base64,([A-Za-z0-9+/]+=*)`)

// linkMin is the smallest data URI linkInlined takes out of a page.
const linkMin = 1024

// linkInlined takes the media a built page inlined (data URIs of linkMin
// bytes or more: images, fonts, posters) out of it: each is served at
// /_si/bundle-media/<sha256><ext> and the page links it there, so the play
// page is the size si play's own is (issue #84).
func (s *Server) linkInlined(page []byte) []byte {
	return inlinedRE.ReplaceAllFunc(page, func(m []byte) []byte {
		if len(m) < linkMin {
			return m
		}
		g := inlinedRE.FindSubmatch(m)
		raw, err := base64.StdEncoding.DecodeString(string(g[2]))
		if err != nil {
			return m
		}
		sum := sha256.Sum256(raw)
		name := hex.EncodeToString(sum[:]) + mediaExt(string(g[1])) // the whole SHA-256, as docs/native-preview.md says
		s.blobs.LoadOrStore(name, bundleBlob{typ: string(g[1]), data: raw})
		return []byte("/_si/bundle-media/" + name)
	})
}

type bundleBlob struct {
	typ  string
	data []byte
}

func mediaExt(typ string) string {
	_, sub, _ := strings.Cut(typ, "/")
	sub, _, _ = strings.Cut(sub, "+") // svg+xml
	return "." + sub
}

// bundleMedia answers a medium linkInlined took out of a bundle page.
func (s *Server) bundleMedia(w http.ResponseWriter, r *http.Request) {
	v, ok := s.blobs.Load(r.PathValue("name"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	b := v.(bundleBlob)
	w.Header().Set("Content-Type", b.typ)
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable") // the name is the content's hash
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(b.data))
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
