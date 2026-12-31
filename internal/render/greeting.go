package render

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/qr"
)

// Greeting cards (RULES §44): `type: greeting` pages and <!-- greeting: -->
// on a slide or in a page. One card is a figure with the front (a canvas for
// the occasion's motion, its drawing, To and the front's Markdown), the
// inside (a left page and a right page with the From line) and the back,
// which only prints. web/greeting.css draws and prints it; web/greeting.js
// moves it and opens it.

// gcFaces is each occasion's display face, its file in web/fonts/greeting
// and the weight it is drawn at.
var gcFaces = map[string][3]string{
	"christmas": {"Fraunces", "fraunces", "600"}, "halloween": {"Creepster", "creepster", "400"},
	"birthday": {"Fredoka", "fredoka", "600"}, "new-year": {"Poiret One", "poiret-one", "400"},
	"thanks": {"DM Serif Display", "dm-serif-display", "400"}, "wedding": {"Great Vibes", "great-vibes", "400"},
	"baby": {"Quicksand", "quicksand", "600"}, "graduation": {"Cinzel", "cinzel", "700"},
	"valentine": {"Great Vibes", "great-vibes", "400"}, "get-well": {"Quicksand", "quicksand", "600"},
	"farewell": {"DM Serif Display", "dm-serif-display", "400"},
}

// gcLeft is what the inside's left page says when the card has no ## Left.
var gcLeft = map[string]string{
	"christmas": "Merry Christmas", "halloween": "Boo!", "birthday": "Make a wish", "new-year": "Happy New Year",
	"thanks": "Thank you", "wedding": "With love", "baby": "Hello, little one", "graduation": "Well done",
	"valentine": "With all my heart", "get-well": "Get well soon", "farewell": "Good luck",
}

// gcArt is each occasion's drawing (viewBox 140 x 150).
var gcArt = map[string]string{
	"christmas":  `<polygon points="70,8 74,18 85,18 76,24 79,35 70,28 61,35 64,24 55,18 66,18" fill="#d9b45a"/><polygon points="70,30 104,74 36,74" fill="#2e6b4f"/><polygon points="70,52 116,106 24,106" fill="#2a604a"/><polygon points="70,80 126,138 14,138" fill="#25563f"/><rect x="62" y="138" width="16" height="10" fill="#6b4a2e"/><circle cx="58" cy="66" r="4" fill="#c8363a"/><circle cx="86" cy="94" r="4.5" fill="#c8363a"/><circle cx="52" cy="122" r="5" fill="#d9b45a"/><circle cx="96" cy="128" r="5" fill="#c8363a"/><circle cx="74" cy="100" r="3.5" fill="#d9b45a"/>`,
	"halloween":  `<circle cx="78" cy="56" r="44" fill="#f3e3b0"/><circle cx="64" cy="44" r="6" fill="#e6d29a"/><circle cx="92" cy="72" r="9" fill="#e6d29a"/><ellipse cx="54" cy="126" rx="22" ry="18" fill="#e0691a"/><ellipse cx="70" cy="126" rx="20" ry="20" fill="#f07a1a"/><ellipse cx="86" cy="126" rx="22" ry="18" fill="#e0691a"/><path d="M68 106 q2 -10 8 -12" stroke="#4d6b2c" stroke-width="4" fill="none" stroke-linecap="round"/><polygon points="60,120 66,120 63,114" fill="#1b1226"/><polygon points="74,120 80,120 77,114" fill="#1b1226"/><path d="M58 132 q12 8 24 0 l-3 3 -3 -2 -3 3 -3 -3 -3 3 -3 -3 z" fill="#1b1226"/>`,
	"birthday":   `<rect x="22" y="104" width="96" height="36" rx="6" fill="#ff5c6c"/><rect x="32" y="74" width="76" height="34" rx="6" fill="#ffc93c"/><rect x="42" y="50" width="56" height="28" rx="6" fill="#ffffff"/><path d="M22 116 q12 8 24 0 t24 0 t24 0 t24 0" stroke="#fff" stroke-width="4" fill="none"/><path d="M32 86 q9 7 19 0 t19 0 t19 0 t19 0" stroke="#ff5c6c" stroke-width="3.5" fill="none"/><rect x="52" y="30" width="5" height="22" rx="2" fill="#4a7bd1"/><rect x="68" y="26" width="5" height="26" rx="2" fill="#ff5c6c"/><rect x="84" y="30" width="5" height="22" rx="2" fill="#3fbf8f"/><ellipse cx="54.5" cy="25" rx="3.5" ry="6" fill="#ff9f1c"/><ellipse cx="70.5" cy="21" rx="3.5" ry="6" fill="#ff9f1c"/><ellipse cx="86.5" cy="25" rx="3.5" ry="6" fill="#ff9f1c"/>`,
	"new-year":   `<circle cx="70" cy="80" r="54" fill="none" stroke="#e3b64a" stroke-width="3"/><circle cx="70" cy="80" r="46" fill="none" stroke="#e3b64a" stroke-width="1" opacity=".6"/><g stroke="#e3b64a" stroke-width="2.5" stroke-linecap="round"><line x1="70" y1="30" x2="70" y2="38"/><line x1="120" y1="80" x2="112" y2="80"/><line x1="70" y1="130" x2="70" y2="122"/><line x1="20" y1="80" x2="28" y2="80"/></g><line x1="70" y1="80" x2="70" y2="44" stroke="#f5e6b8" stroke-width="4" stroke-linecap="round"/><line x1="70" y1="80" x2="70" y2="54" stroke="#e3b64a" stroke-width="6" stroke-linecap="round"/><circle cx="70" cy="80" r="4" fill="#e3b64a"/>`,
	"thanks":     `<g stroke="#e7a43c" stroke-width="3" stroke-linecap="round" fill="none"><path d="M70 146 Q68 90 70 20"/><path d="M52 146 Q52 100 40 44"/><path d="M88 146 Q88 100 100 44"/></g><g fill="#e7a43c"><ellipse cx="70" cy="22" rx="5" ry="10"/><ellipse cx="62" cy="38" rx="5" ry="10" transform="rotate(-30 62 38)"/><ellipse cx="78" cy="38" rx="5" ry="10" transform="rotate(30 78 38)"/><ellipse cx="62" cy="56" rx="5" ry="10" transform="rotate(-30 62 56)"/><ellipse cx="78" cy="56" rx="5" ry="10" transform="rotate(30 78 56)"/><ellipse cx="40" cy="46" rx="4.5" ry="9"/><ellipse cx="34" cy="60" rx="4.5" ry="9" transform="rotate(-30 34 60)"/><ellipse cx="46" cy="62" rx="4.5" ry="9" transform="rotate(25 46 62)"/><ellipse cx="100" cy="46" rx="4.5" ry="9"/><ellipse cx="94" cy="62" rx="4.5" ry="9" transform="rotate(-25 94 62)"/><ellipse cx="106" cy="60" rx="4.5" ry="9" transform="rotate(30 106 60)"/></g><path d="M44 120 q26 -12 52 0" stroke="#9bb08a" stroke-width="5" fill="none" stroke-linecap="round"/>`,
	"wedding":    `<g fill="#7f9a83"><ellipse cx="30" cy="120" rx="6" ry="12" transform="rotate(-40 30 120)"/><ellipse cx="44" cy="132" rx="6" ry="12" transform="rotate(-70 44 132)"/><ellipse cx="110" cy="120" rx="6" ry="12" transform="rotate(40 110 120)"/><ellipse cx="96" cy="132" rx="6" ry="12" transform="rotate(70 96 132)"/></g><circle cx="56" cy="76" r="30" fill="none" stroke="#c9a45c" stroke-width="6"/><circle cx="84" cy="76" r="30" fill="none" stroke="#d8b878" stroke-width="6"/><path d="M64 48 a30 30 0 0 1 8 6" stroke="#c9a45c" stroke-width="6" fill="none"/>`,
	"baby":       `<path d="M92 18 a34 34 0 1 0 28 52 a28 28 0 1 1 -28 -52 z" fill="#f5c45e"/><g fill="#ffffff"><circle cx="46" cy="110" r="20"/><circle cx="72" cy="100" r="26"/><circle cx="98" cy="112" r="18"/><rect x="26" y="110" width="90" height="20" rx="10"/></g><g fill="#b9a6e0"><circle cx="60" cy="112" r="3"/><circle cx="84" cy="112" r="3"/></g><path d="M64 120 q8 6 16 0" stroke="#b9a6e0" stroke-width="2.5" fill="none" stroke-linecap="round"/>`,
	"valentine":  `<path d="M70 136 C22 102 8 66 28 44 C46 25 64 34 70 50 C76 34 94 25 112 44 C132 66 118 102 70 136 Z" fill="#d6385a"/><path d="M106 40 C92 30 100 14 112 22 C116 10 134 16 126 32 C122 40 114 42 106 40 Z" fill="#ff8fa8"/><path d="M44 52 q6 -10 16 -8" stroke="#ffd3dc" stroke-width="5" fill="none" stroke-linecap="round"/>`,
	"get-well":   `<circle cx="96" cy="38" r="20" fill="#f4b942"/><g stroke="#f4b942" stroke-width="3.5" stroke-linecap="round"><line x1="96" y1="6" x2="96" y2="12"/><line x1="124" y1="38" x2="130" y2="38"/><line x1="116" y1="18" x2="120" y2="14"/><line x1="76" y1="18" x2="72" y2="14"/><line x1="116" y1="58" x2="120" y2="62"/></g><path d="M50 146 Q48 112 52 84" stroke="#5f9e80" stroke-width="4" fill="none"/><path d="M50 120 q-18 -4 -24 -18 q16 0 24 14" fill="#7cb69d"/><path d="M51 106 q16 -6 24 -20 q-16 2 -24 16" fill="#7cb69d"/><g fill="#f2a33a"><ellipse cx="52" cy="70" rx="9" ry="16"/><ellipse cx="40" cy="74" rx="8" ry="14" transform="rotate(-25 40 74)"/><ellipse cx="64" cy="74" rx="8" ry="14" transform="rotate(25 64 74)"/></g>`,
	"farewell":   `<g fill="none" stroke="#9cc5c9" stroke-width="2.5" stroke-dasharray="3 6" stroke-linecap="round"><path d="M14 132 Q40 100 62 110 T104 66"/></g><polygon points="132,30 70,58 94,66" fill="#f2ede4"/><polygon points="132,30 94,66 100,92" fill="#d9d2c4"/><polygon points="94,66 100,92 88,74" fill="#b9b0a0"/><circle cx="30" cy="40" r="3" fill="#f2b84b"/><circle cx="48" cy="24" r="2" fill="#f2b84b"/><circle cx="18" cy="70" r="2.5" fill="#f2b84b"/>`,
	"graduation": `<polygon points="70,30 132,58 70,86 8,58" fill="#0b1a33" stroke="#d7b24a" stroke-width="2"/><path d="M36 72 v26 q34 22 68 0 v-26 l-34 14 z" fill="#0b1a33" stroke="#d7b24a" stroke-width="2"/><circle cx="70" cy="58" r="4" fill="#d7b24a"/><path d="M70 58 L114 70 L114 106" stroke="#d7b24a" stroke-width="3" fill="none"/><path d="M108 106 h12 l-2 22 h-8 z" fill="#d7b24a"/>`,
}

var gcOccasionRE = regexp.MustCompile(`<figure class="si-gc[^"]*" data-occasion="([a-z-]+)"`)

func gcOccasion(m deck.Meta) string {
	if o := strings.ToLower(strings.TrimSpace(m.Occasion)); slices.Contains(deck.Occasions, o) {
		return o
	}
	return "none"
}

// greetingCard draws the card of file d. sc != nil puts it on a slide:
// opening it is a build step. button adds the Open button under it (its page).
func (dr *deckRenderer) greetingCard(d *deck.Deck, sc *slideCtx, button bool) string {
	occ := gcOccasion(d.Meta)
	if dr.greeting == nil {
		dr.greeting = map[string]bool{}
	}
	dr.greeting[occ] = true
	body := ""
	for _, s := range d.Slides {
		body += s.Body + "\n"
	}
	g := deck.ParseGreeting(body)
	md := func(s string) string { return dr.toHTML(s, nil) }
	cls, attr := "si-gc", ""
	if g.Back != "" {
		cls += " has-back"
	}
	photo := ""
	if p := strings.TrimSpace(d.Meta.Photo); p != "" {
		if src, ok := dr.media(filepath.Dir(d.Path), p, sc); ok && deck.IsImagePath(p) {
			photo, cls = src, cls+" has-photo"
		} else {
			dr.problem(sc, "greeting: photo: %s is not a picture beside the card", p)
		}
	}
	if sc != nil {
		sc.steps++
		sc.ops = append(sc.ops, "")
		attr = fmt.Sprintf(` data-step="%d"`, sc.steps)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<figure class="%s" data-occasion="%s"%s>`, cls, occ, attr)
	label := "Greeting card: open it"
	if sc != nil {
		label = "Greeting card"
	}
	fmt.Fprintf(&b, `<div class="si-gc-leaf" tabindex="0" role="button" aria-pressed="false" aria-label="%s"><div class="si-gc-turn">`, label)
	b.WriteString(`<div class="si-gc-face si-gc-front"><canvas class="si-gc-sky" aria-hidden="true"></canvas>`)
	if photo != "" {
		b.WriteString(`<div class="si-gc-photo"><img src="` + html.EscapeString(photo) + `" alt=""></div>`)
	} else if art := gcArt[occ]; art != "" {
		b.WriteString(`<div class="si-gc-art" aria-hidden="true"><svg viewBox="0 0 140 150">` + art + `</svg></div>`)
	}
	b.WriteString(`<div class="si-gc-greet">`)
	if to := strings.TrimSpace(d.Meta.To); to != "" {
		b.WriteString(`<span class="si-gc-to">To ` + html.EscapeString(to) + `</span>`)
	}
	b.WriteString(`<div class="si-gc-say">` + md(g.Front) + `</div></div></div>`)
	b.WriteString(`<div class="si-gc-face si-gc-inside"><div class="si-gc-left">`)
	if g.Left != "" {
		b.WriteString(md(g.Left))
	} else {
		if art := gcArt[occ]; art != "" {
			b.WriteString(`<div class="si-gc-mark" aria-hidden="true"><svg viewBox="0 0 140 150">` + art + `</svg></div>`)
		}
		b.WriteString(`<p>` + html.EscapeString(gcLeft[occ]) + `</p>`)
	}
	b.WriteString(`</div><div class="si-gc-right">` + md(g.Inside))
	if from := strings.TrimSpace(d.Meta.From); from != "" {
		b.WriteString(`<p class="si-gc-from">` + html.EscapeString(from) + `</p>`)
	}
	if u := strings.TrimSpace(d.Meta.Message); u != "" {
		if c, err := qr.Encode([]byte(u), qr.Options{Level: qr.M}); err != nil {
			dr.problem(sc, "greeting: message: %v", err)
		} else {
			svg := c.SVG(qr.Style{Quiet: 2, Label: "QR code: " + u}, "", "", "")
			if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
				svg = `<a href="` + html.EscapeString(u) + `">` + svg + `</a>`
			}
			b.WriteString(`<figure class="si-gc-qr">` + svg + `<figcaption>A video message for you: scan the code</figcaption></figure>`)
		}
	}
	b.WriteString(`</div></div></div>`)
	b.WriteString(`<div class="si-gc-face si-gc-back">` + md(g.Back) + `</div></div>`)
	if button && sc == nil {
		b.WriteString(`<button type="button" class="si-gc-open" data-open="Open the card" data-close="Close the card">Open the card</button>`)
	}
	b.WriteString(`</figure>`)
	return b.String()
}

// greetingRef is <!-- greeting: card.md --> in a slide or a page.
func (dr *deckRenderer) greetingRef(val string, sc *slideCtx) string {
	file := strings.TrimSpace(val)
	dir := dr.curDir
	if sc != nil && sc.s != nil && sc.s.Dir != "" {
		dir = sc.s.Dir
	}
	if dir == "" {
		dir = filepath.Dir(dr.d.Path)
	}
	p := file
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, file)
	}
	d, err := deck.Parse(p)
	if err != nil {
		dr.problem(sc, "greeting: %s: %v", file, err)
		return ""
	}
	if !d.IsGreeting() {
		dr.problem(sc, "greeting: %s is not a greeting card (type: greeting)", file)
		return ""
	}
	if dr.d.IsDoc() {
		sc = nil // a page: the card opens on a click
	}
	return dr.greetingCard(d, sc, false)
}

// greetingCSS is greeting.css and the faces of the occasions on the page.
// adocCSS is the AsciiDoc block looks, for a page written (or partly
// included) in AsciiDoc.
func (dr *deckRenderer) adocCSS() string {
	isAdoc := func(p string) bool {
		e := strings.ToLower(filepath.Ext(p))
		return e == ".adoc" || e == ".asciidoc"
	}
	if isAdoc(dr.d.Path) {
		return assets.AdocCSS
	}
	for _, s := range dr.d.Slides {
		if isAdoc(s.File) {
			return assets.AdocCSS
		}
	}
	return ""
}

func (dr *deckRenderer) greetingCSS() string {
	if len(dr.greeting) == 0 {
		return ""
	}
	var b strings.Builder
	for _, occ := range deck.Occasions {
		f, ok := gcFaces[occ]
		if !dr.greeting[occ] || !ok {
			continue
		}
		raw, err := assets.GreetingFonts.ReadFile("web/fonts/greeting/" + f[1] + ".woff2")
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "@font-face{font-family:\"%s\";font-style:normal;font-weight:%s;font-display:block;src:url(data:font/woff2;base64,%s) format(\"woff2\")}\n", f[0], f[2], base64.StdEncoding.EncodeToString(raw))
	}
	return b.String() + assets.GreetingCSS
}

// greetingJS is greeting.js when the page has a card.
func (dr *deckRenderer) greetingJS(b *bytes.Buffer) {
	if len(dr.greeting) > 0 {
		b.WriteString("<script>\n" + assets.GreetingJS + "</script>\n")
	}
}

// GreetingPage renders a `type: greeting` file: the card alone in the middle
// of the page. Printed: 210 x 148 mm sheets, or print: fold (and ?si-fold)
// an A4 portrait sheet folded across.
func GreetingPage(d *deck.Deck, opt Options) Result {
	dr := &deckRenderer{d: d, opt: opt, doc: true, lastState: map[string][]string{}, words: map[string]bool{}, files: map[string]string{}}
	dr.md = dr.markdown()
	dr.resolveTheme()
	card := dr.greetingCard(d, nil, true)
	res := Result{}
	dr.finish(&res)
	var b bytes.Buffer
	modeAttr := dr.head(&b)
	page := "@page{size:210mm 148mm;margin:0}\n"
	if d.Meta.Print == "fold" {
		page = "@page{size:210mm 297mm;margin:0}\n"
	}
	b.WriteString(`<style id="si-css">` + "\n" + assets.LayerOrder + assets.DocCSS + dr.themeCSS + dr.accentCSS() + dr.greetingCSS() + page + "</style>\n")
	dr.userAndMode(&b, modeAttr)
	if d.Meta.Print == "fold" {
		b.WriteString("<script>document.documentElement.setAttribute('data-si-print','fold')</script>\n")
	}
	b.WriteString("</head>\n<body class=\"si-gc-page\" data-si-doc=\"greeting\">\n<main>\n" + card + "\n</main>\n")
	dr.problemsBanner(&b, res.Problems)
	dr.greetingJS(&b)
	dr.reload(&b)
	b.WriteString("</body>\n</html>\n")
	res.HTML, res.body = b.Bytes(), card
	return res
}
