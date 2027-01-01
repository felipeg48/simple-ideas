package render

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html"
	"io"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// MediaMode says how images, videos and background files reach the page.
type MediaMode int

const (
	// MediaInline embeds every file as a data URI: one self-contained HTML file.
	MediaInline MediaMode = iota
	// MediaLink links files inside the deck directory by relative URL and
	// inlines the rest (si play: the server serves the deck directory).
	MediaLink
	// MediaCopy links every file by relative URL; files outside the deck
	// directory go to media/. The caller copies Result.Media next to the HTML.
	MediaCopy
)

// InlineWarnBytes is the size above which an inlined file draws a warning.
const InlineWarnBytes = 2 << 20

// MediaFile is a file to copy next to the HTML (MediaCopy).
type MediaFile struct {
	Src string // absolute source path
	Rel string // slash path relative to the output directory
}

var extraTypes = map[string]string{
	".mp4": "video/mp4", ".m4v": "video/mp4", ".webm": "video/webm", ".mov": "video/quicktime", ".ogv": "video/ogg",
	".svg": "image/svg+xml", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".webp": "image/webp", ".avif": "image/avif", ".woff2": "font/woff2", ".woff": "font/woff",
}

func cleanSrc(src string) string {
	return strings.SplitN(strings.SplitN(src, "#", 2)[0], "?", 2)[0]
}

func isExternal(src string) bool {
	// An absolute Windows path (C:\deck\clip.vtt) has a colon, but is a
	// local file, not a URL scheme. Sidecars use absolute paths internally.
	if filepath.IsAbs(src) && !strings.HasPrefix(src, "//") {
		return false
	}
	return strings.HasPrefix(src, "//") || schemeRE.MatchString(src)
}

var schemeRE = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)

// dataURI reads a file and returns it as a data URI.
func dataURI(path string) (string, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	ext := strings.ToLower(filepath.Ext(path))
	typ := extraTypes[ext]
	if typ == "" {
		typ = mime.TypeByExtension(ext)
	}
	if typ == "" {
		typ = "application/octet-stream"
	}
	if i := strings.IndexByte(typ, ';'); i > 0 {
		typ = typ[:i]
	}
	return "data:" + typ + ";base64," + base64.StdEncoding.EncodeToString(raw), true
}

// media resolves a relative file reference for the page according to the
// media mode. ok is false when the file does not exist.
func (dr *deckRenderer) media(dir, src string, sc *slideCtx) (string, bool) {
	abs := filepath.Join(dir, filepath.FromSlash(cleanSrc(src)))
	st, err := os.Stat(abs)
	if err != nil || st.IsDir() {
		return "", false
	}
	if dr.opt.Media != MediaInline {
		rel, err := filepath.Rel(filepath.Dir(dr.d.Path), abs)
		inside := err == nil && !strings.HasPrefix(rel, "..")
		if inside || dr.opt.Media == MediaCopy {
			if !inside {
				rel = filepath.Join("media", filepath.Base(abs))
			}
			rel = filepath.ToSlash(rel)
			if dr.opt.Media == MediaCopy {
				dr.files[abs] = rel
			}
			return (&url.URL{Path: rel}).String(), true
		}
	}
	if st.Size() > InlineWarnBytes {
		dr.warn(sc, "%s is %.1f MB, inlined as a data URI; build with --no-inline-media to copy it instead", src, float64(st.Size())/(1<<20))
	}
	return dataURI(abs)
}

// fileLink is a relative URL from the page to a file it links to or plays (a
// video, a PDF, a zip): never inlined, in any media mode. si build copies it
// beside the page (files outside the page's folder go to media/); si play
// serves the folder as it is. ok is false when the file does not exist.
func (dr *deckRenderer) fileLink(dir, src string, sc *slideCtx) (string, bool) {
	abs := filepath.Join(dir, filepath.FromSlash(cleanSrc(src)))
	st, err := os.Stat(abs)
	if err != nil || st.IsDir() {
		return "", false
	}
	rel, err := filepath.Rel(filepath.Dir(dr.d.Path), abs)
	inside := err == nil && !strings.HasPrefix(rel, "..")
	if !inside {
		if dr.opt.Media == MediaLink {
			return dr.media(dir, src, sc) // si play serves the page's folder only
		}
		rel = filepath.Join("media", filepath.Base(abs))
	}
	rel = filepath.ToSlash(rel)
	if dr.opt.Media != MediaLink {
		dr.files[abs] = rel
	}
	return (&url.URL{Path: rel}).String(), true
}

// background renders a slide background: colours and gradients through the
// --si-slide-bg token, images and videos as a .si-bg layer with an overlay.
// It returns the extra classes, the inline style and the layer HTML.
func (dr *deckRenderer) background(s *deck.Slide, sc *slideCtx) (classes []string, style, layer string) {
	val, dir := s.Background, s.Dir
	if val == "" {
		val, dir = dr.d.Meta.Background, filepath.Dir(dr.d.Path)
	}
	if val == "" {
		return nil, "", ""
	}
	b, err := deck.ParseBackground(val)
	if err != nil || b.Kind == "none" {
		return nil, "", "" // the parser reported the error
	}
	classes = append(classes, "si-has-bg")
	if b.Kind == "colour" {
		style = "--si-slide-bg:" + b.Value
		if b.Overlay == "dark" || b.Overlay == "light" {
			classes = append(classes, "si-bg-"+b.Overlay)
		} else if tone := toneOf(b.Value); tone != "" && b.Overlay != "none" {
			classes = append(classes, "si-bg-"+tone)
		}
		return classes, style, ""
	}
	src, ok := dr.media(dir, b.Value, sc)
	if !ok {
		dr.problem(sc, "missing file: %s", b.Value)
		return nil, "", ""
	}
	var vars []string
	if b.Fit != "" {
		vars = append(vars, "--si-bg-fit:"+b.Fit)
	}
	if b.Position != "" {
		vars = append(vars, "--si-bg-position:"+b.Position)
	}
	if b.Opacity != "" {
		vars = append(vars, "--si-bg-opacity:"+b.Opacity)
	}
	if b.Blur != "" {
		vars = append(vars, "--si-bg-blur:calc("+b.Blur+" * .1cqi)")
	}
	overlay := b.Overlay
	if overlay == "" {
		overlay = "auto"
	}
	if overlay != "none" {
		tone := overlay
		if tone == "auto" {
			tone = "dark" // refined by the runtime from the image's brightness
		}
		classes = append(classes, "si-bg-"+tone)
	}
	styleAttr := ""
	if len(vars) > 0 {
		styleAttr = ` style="` + html.EscapeString(strings.Join(vars, ";")) + `"`
	}
	var mediaHTML string
	if b.Kind == "video" {
		poster := ""
		if b.Poster != "" {
			if p, ok := dr.media(dir, b.Poster, sc); ok {
				poster = ` poster="` + html.EscapeString(p) + `"`
			} else {
				dr.problem(sc, "missing file: %s", b.Poster)
			}
		}
		mediaHTML = fmt.Sprintf(`<video class="si-bg-media" src="%s"%s muted loop playsinline preload="auto"%s></video>`, html.EscapeString(src), poster, styleAttr)
	} else {
		mediaHTML = fmt.Sprintf(`<img class="si-bg-media" src="%s" alt=""%s>`, html.EscapeString(src), styleAttr)
	}
	layer = fmt.Sprintf(`<div class="si-bg" aria-hidden="true">%s<div class="si-bg-overlay" data-overlay="%s"></div></div>`+"\n", mediaHTML, overlay)
	return classes, "", layer
}

var hexRE = regexp.MustCompile(`#([0-9a-fA-F]{6}|[0-9a-fA-F]{3})\b`)

// toneOf guesses whether a colour or gradient is dark or light from its first
// hex colour, so text on it picks a readable palette.
func toneOf(v string) string {
	m := hexRE.FindStringSubmatch(v)
	if m == nil {
		return ""
	}
	h := m[1]
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	n, _ := strconv.ParseUint(h, 16, 32)
	r, g, b := float64(n>>16&255), float64(n>>8&255), float64(n&255)
	if (0.2126*r+0.7152*g+0.0722*b)/255 < 0.5 {
		return "dark"
	}
	return "light"
}

// MakePoster, when set (si build), writes the first frame of a video file to
// the still file and reports whether it did (ffmpeg); nil leaves the files as
// they are (si check, si play, tests).
var MakePoster func(video, still string) bool

// PosterOf is the still si keeps beside a video: x.mp4 → x.poster.jpg.
func PosterOf(video string) string {
	return strings.TrimSuffix(video, filepath.Ext(video)) + ".poster.jpg"
}

// autoPoster is the still of a video file that has none of its own: its
// <video>.poster.jpg, made from the first frame when it is missing and
// MakePoster is set; "" when there is none. A still si made carries its
// video's fingerprint (StampPoster) and is remade when the video's content
// changes (never by time: git checkouts scramble mtimes); a still without
// one (made by hand, or by an older si) is kept as it is.
func autoPoster(video string) string {
	if v, err := os.Stat(video); err != nil || v.IsDir() {
		return ""
	}
	still := PosterOf(video)
	if _, err := os.Stat(still); err == nil {
		if MakePoster != nil {
			if s := posterStamp(still); s != "" && s != VideoStamp(video) {
				MakePoster(video, still) // the older still stays if this fails
			}
		}
		return still
	}
	if MakePoster != nil && MakePoster(video, still) {
		return still
	}
	return ""
}

// VideoStamp is a video file's fingerprint: its size and the start of its
// SHA-256 ("" when it cannot be read).
func VideoStamp(video string) string {
	f, err := os.Open(video)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("si-video %d %x", n, h.Sum(nil)[:8])
}

// StampPoster writes video's fingerprint into the JPEG still as a comment
// (COM segment after SOI), replacing an older si one, so a later build
// knows which video the still was made from.
func StampPoster(still, video string) error {
	b, err := os.ReadFile(still)
	if err != nil {
		return err
	}
	stamp := VideoStamp(video)
	if len(b) < 2 || b[0] != 0xFF || b[1] != 0xD8 || stamp == "" {
		return fmt.Errorf("%s: not a JPEG", still)
	}
	if i, n := stampSegment(b); i > 0 {
		b = append(b[:i:i], b[i+n:]...)
	}
	seg := []byte{0xFF, 0xFE, byte((len(stamp) + 2) >> 8), byte(len(stamp) + 2)}
	out := append(append(append([]byte{0xFF, 0xD8}, seg...), stamp...), b[2:]...)
	return os.WriteFile(still, out, 0o644)
}

// posterStamp is the video fingerprint si wrote into a still, "" for none.
func posterStamp(still string) string {
	b, err := os.ReadFile(still)
	if err != nil {
		return ""
	}
	if i, n := stampSegment(b); i > 0 {
		return string(b[i+4 : i+n])
	}
	return ""
}

// stampSegment finds si's COM segment in a JPEG before its image data: its
// offset and length (marker included), or 0, 0.
func stampSegment(b []byte) (int, int) {
	for i := 2; i+4 <= len(b) && b[i] == 0xFF; {
		m, n := b[i+1], int(b[i+2])<<8|int(b[i+3])
		if m == 0xDA || n < 2 || i+2+n > len(b) { // image data: no more headers
			break
		}
		if m == 0xFE && strings.HasPrefix(string(b[i+4:i+2+n]), "si-video ") {
			return i, 2 + n
		}
		i += 2 + n
	}
	return 0, 0
}

// isVideo reports whether src names a video file (by its extension).
func isVideo(src string) bool {
	return strings.HasPrefix(extraTypes[strings.ToLower(filepath.Ext(cleanSrc(src)))], "video/")
}

// figure renders a paragraph that holds a single image as a figure: the
// image title becomes the caption, the image directive sizes and places it.
func figure(alt, dest, title string, a *deck.ImageAttrs) string {
	var b strings.Builder
	b.WriteString(`<figure class="si-image"`)
	if a != nil {
		if a.Align != "" {
			fmt.Fprintf(&b, ` data-align="%s"`, a.Align)
		}
		var vars []string
		if a.Width != "" {
			vars = append(vars, "--si-img-width:"+a.Width)
		}
		if a.Ratio != "" {
			vars = append(vars, "--si-img-ratio:"+a.Ratio)
		}
		if a.Fit != "" {
			vars = append(vars, "--si-img-fit:"+a.Fit)
		}
		if a.Position != "" {
			vars = append(vars, "--si-img-position:"+a.Position)
		}
		if a.Ratio != "" {
			b.WriteString(` data-ratio`)
		}
		if len(vars) > 0 {
			fmt.Fprintf(&b, ` style="%s"`, html.EscapeString(strings.Join(vars, ";")))
		}
	}
	if isVideo(dest) { // ![caption](talk.mp4): a player; postprocess links the file (never inlined)
		poster := ""
		if a != nil && a.Poster != "" {
			poster = ` poster="` + html.EscapeString(a.Poster) + `"`
		}
		fmt.Fprintf(&b, ` data-video><video controls preload="metadata" playsinline src="%s"%s aria-label="%s"></video>`, html.EscapeString(dest), poster, html.EscapeString(alt))
		if title == "" {
			title = alt
		}
	} else {
		fmt.Fprintf(&b, `><img src="%s" alt="%s">`, html.EscapeString(dest), html.EscapeString(alt))
	}
	if title != "" {
		fmt.Fprintf(&b, `<figcaption class="si-caption">%s</figcaption>`, html.EscapeString(title))
	}
	b.WriteString(`</figure>`)
	return b.String()
}

// mediaAttrRE finds a data URI in an src, href, poster or xlink:href
// attribute.
var mediaAttrRE = regexp.MustCompile(`(src|href|poster|xlink:href)="(data:[^"]+)"`)

// shareMedia embeds a data URI used more than once only once: each use becomes
// a data-si-m-<attr> id, and the returned script (after the markup) puts
// the URI back. html comes back unchanged, with no script, when nothing
// repeats. The id is of the URI's content and the script lists the URIs in
// id order, so a picture changed on one slide leaves every other slide's
// markup, and the script while the same pictures repeat, as they were (a
// native preview patches that one slide).
func shareMedia(html string) (string, string) {
	if strings.Count(html, `="data:`) < 2 { // nothing can repeat: skip the regex over the page
		return html, ""
	}
	count := map[string]int{} // by hand, not mediaAttrRE: this pass reads the whole page
	for rest := html; ; {
		i := strings.Index(rest, `="data:`)
		if i < 0 {
			break
		}
		rest = rest[i+2:]
		j := strings.IndexByte(rest, '"')
		if j < 0 {
			break
		}
		if j >= 1024 { // small ones cost less than the script
			count[rest[:j]]++
		}
		rest = rest[j:]
	}
	shared := false
	for _, c := range count {
		shared = shared || c >= 2
	}
	if !shared { // the common case: no second pass over the page
		return html, ""
	}
	ids := map[string]string{} // by URI
	html = mediaAttrRE.ReplaceAllStringFunc(html, func(attr string) string {
		m := mediaAttrRE.FindStringSubmatch(attr)
		if count[m[2]] < 2 {
			return attr
		}
		id, ok := ids[m[2]]
		if !ok {
			sum := sha256.Sum256([]byte(m[2]))
			id = hex.EncodeToString(sum[:8])
			ids[m[2]] = id
		}
		return fmt.Sprintf(`data-si-m-%s="%s"`, strings.Replace(m[1], ":", "-", 1), id)
	})
	if len(ids) == 0 {
		return html, ""
	}
	list := make([]string, 0, len(ids))
	for u, id := range ids {
		list = append(list, `"`+id+`":`+strconv.Quote(u))
	}
	sort.Strings(list)
	return html, `<script>(function(){var M={` + strings.Join(list, ",") + `};['src','poster','href','xlink-href'].forEach(function(a){document.querySelectorAll('[data-si-m-'+a+']').forEach(function(e){e.setAttribute(a==='xlink-href'?'href':a,M[e.getAttribute('data-si-m-'+a)]);e.removeAttribute('data-si-m-'+a)})})})();</script>` + "\n"
}
