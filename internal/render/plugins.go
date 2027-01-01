package render

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/yuin/goldmark/ast"
)

// Plugins: directives that work in every document (pages, articles, guides,
// books, labs, demos) and so in sites. Each is self-contained HTML plus a few
// lines in doc.js; nothing is fetched.
//
//	<!-- alert: Closed Monday 24 November · until=2026-11-25 · kind=warn -->
//	<!-- badge: Available from January 2027 · ok -->
//	<!-- accordion -->            the ### sections that follow, one open at a time
//	<!-- modal: reserve --> … <!-- end -->   any [link](#reserve) opens it
//	<!-- carousel: auto=6s -->     the image paragraphs that follow
//	<!-- event: 2026-11-20T18:00 Live tasting tonight · Book → #reserve -->
//	<!-- embed: … -->             see embed.go

// Plugins are the plugin directive names (documents only).
var Plugins = []string{"alert", "badge", "logo", "qr", "flashcard", "greeting", "poll", "cloud", "accordion", "modal", "solution", "check", "hint", "open", "shell", "end", "carousel", "event", "embed"}

// pluginKinds are the looks of an alert or a badge.
var pluginKinds = map[string]bool{"info": true, "ok": true, "warn": true, "crit": true}

// pluginKind returns the text and the kind of an alert or badge: kind= or a
// word that is a kind (info by default); any other "· part" belongs to the
// text, so "Prepared for Northwind · Session 1 of 5" keeps its dot.
func (dr *deckRenderer) pluginKind(sc *slideCtx, name, text string, opts map[string]string, words []string) (string, string) {
	kind := opts["kind"]
	if kind != "" && !pluginKinds[kind] {
		dr.problem(sc, "%s: kind=%q is not one of info, ok, warn, crit", name, kind)
		kind = ""
	}
	for _, w := range words {
		if kind == "" && pluginKinds[w] {
			kind = w
			continue
		}
		text += " · " + w
	}
	if kind == "" {
		kind = "info"
	}
	return text, kind
}

// badgeHTML is a status pill: in a document a pill in its own paragraph; on
// a slide the pill paragraph itself, with the mark a theme can style
// (a brand theme's .pill / .pill-mark).
func (dr *deckRenderer) badgeHTML(val string, sc *slideCtx, slide bool) string {
	text, opts, words := pluginParts(val)
	text, kind := dr.pluginKind(sc, "badge", text, opts, words)
	if slide {
		return fmt.Sprintf(`<p class="si-pill pill" data-kind="%s"><span class="si-pill-mark pill-mark"></span>%s</p>`, html.EscapeString(kind), dr.inline(text))
	}
	return fmt.Sprintf(`<p class="si-pill-row"><span class="si-pill" data-kind="%s">%s</span></p>`, html.EscapeString(kind), dr.inline(text))
}

// logoHTML is a logo lockup: <!-- logo: [image] × Partner · alt=Brand -->.
// Without an image the theme draws its own logo (--si-brand-logo).
func (dr *deckRenderer) logoHTML(val string, s *deck.Slide, sc *slideCtx) string {
	text, opts, _ := pluginParts(val)
	img, name, _ := strings.Cut(text, "×")
	img, name = strings.TrimSpace(img), strings.TrimSpace(name)
	alt := opts["alt"]
	if alt == "" {
		alt = "Logo"
	}
	var b strings.Builder
	b.WriteString(`<div class="si-lockup lockup">`)
	if img != "" {
		if !deck.IsImagePath(img) {
			dr.problem(sc, "logo: %q is not an image (want logo: path/to/logo.svg × Partner)", img)
			return ""
		}
		uri, ok := dr.media(s.Dir, img, sc)
		if !ok {
			return ""
		}
		fmt.Fprintf(&b, `<img class="si-lk-img" src="%s" alt="%s">`, uri, html.EscapeString(alt))
	} else {
		fmt.Fprintf(&b, `<span class="si-lk-logo lk-logo" role="img" aria-label="%s"></span>`, html.EscapeString(alt))
	}
	if name != "" {
		fmt.Fprintf(&b, `<span class="si-lk-x lk-x"></span><span class="si-lk-name lk-name">%s</span>`, dr.inline(name))
	}
	b.WriteString("</div>")
	return b.String()
}

// checkHTML is a lab check: the command and what passes. The ✓ Check button
// stays hidden unless the page is served by si play with checks on.
func checkHTML(c deck.Check) string {
	want := fmt.Sprintf("It passes when it exits with %d", c.Exit)
	if c.Expect != "" {
		want += ` and prints “` + html.EscapeString(c.Expect) + `”`
	}
	if c.As != "" { // what it checks, in words; the command folded under it
		return fmt.Sprintf(`<div class="si-check" data-cmd="%s"><p class="si-check-how si-check-as">%s</p><details class="si-check-cmd"><summary>How it is checked</summary><pre><code>%s</code></pre><p class="si-check-want">%s.</p></details>`+
			`<p class="si-check-bar" hidden><button type="button" class="si-check-run">✓ Check</button><span class="si-check-result" role="status" aria-live="polite"></span></p><pre class="si-check-out" hidden></pre></div>`,
			html.EscapeString(c.Cmd), html.EscapeString(c.As), html.EscapeString(c.Cmd), want)
	}
	return fmt.Sprintf(`<div class="si-check" data-cmd="%s"><p class="si-check-how">Run this to check:</p><pre><code>%s</code></pre><p class="si-check-want">%s.</p>`+
		`<p class="si-check-bar" hidden><button type="button" class="si-check-run">✓ Check</button><span class="si-check-result" role="status" aria-live="polite"></span></p><pre class="si-check-out" hidden></pre></div>`,
		html.EscapeString(c.Cmd), html.EscapeString(c.Cmd), want)
}

func isPlugin(name string) bool {
	for _, p := range Plugins {
		if p == name {
			return true
		}
	}
	return false
}

// problemAt reports a problem at the line of block n: in a document a part's
// body starts at its slide's line, so the offset is exact; a slide keeps its
// own line (its body does not start there).
func (dr *deckRenderer) problemAt(sc *slideCtx, n ast.Node, src []byte, format string, a ...any) {
	p := dr.at(sc, format, a...)
	if dr.doc && sc != nil && n.Lines().Len() > 0 {
		p.Line = sc.s.BodyLine(bytes.Count(src[:n.Lines().At(0).Start], []byte("\n")))
	}
	dr.problems = append(dr.problems, p)
}

// pluginParts splits "text · key=value · word" into the text and its options.
func pluginParts(val string) (string, map[string]string, []string) {
	parts := strings.Split(val, "·")
	opts, words := map[string]string{}, []string{}
	text := strings.TrimSpace(parts[0])
	for _, p := range parts[1:] {
		p = strings.TrimSpace(p)
		if k, v, ok := strings.Cut(p, "="); ok && !strings.Contains(k, " ") {
			opts[k] = v
		} else if p != "" {
			words = append(words, p)
		}
	}
	return text, opts, words
}

var eventAtRE = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}(?:[T ]\d{2}:\d{2})?)\s+(.+)$`)

// plugins runs before a document part is rendered: it turns plugin
// directives (and the blocks they own) into HTML.
func (dr *deckRenderer) plugins(doc ast.Node, src []byte, s *deck.Slide, sc *slideCtx) {
	for c := doc.FirstChild(); c != nil; {
		next := c.NextSibling()
		hb, ok := c.(*ast.HTMLBlock)
		if !ok {
			c = next
			continue
		}
		name, val, isDir := deck.ParseDirective(blockText(hb, src))
		if !isDir || !isPlugin(name) {
			c = next
			continue
		}
		switch name {
		case "alert":
			text, opts, words := pluginParts(val)
			text, kind := dr.pluginKind(sc, name, text, opts, words)
			sum := sha256.Sum256([]byte(text))
			doc.ReplaceChild(doc, c, &rawNode{html: fmt.Sprintf(`<div class="si-alert" role="status" data-kind="%s" data-until="%s" data-id="%x"><p>%s</p><button type="button" class="si-alert-x" aria-label="Dismiss">×</button></div>`,
				html.EscapeString(kind), html.EscapeString(opts["until"]), sum[:6], dr.inline(text))})
		case "badge":
			doc.ReplaceChild(doc, c, &rawNode{html: dr.badgeHTML(val, sc, false)})
		case "logo":
			doc.ReplaceChild(doc, c, &rawNode{html: dr.logoHTML(val, s, sc)})
		case "qr":
			doc.ReplaceChild(doc, c, &rawNode{html: dr.qrHTML(val, s, sc)})
		case "flashcard":
			doc.ReplaceChild(doc, c, &rawNode{html: dr.flashcardRef(val, sc)})
		case "greeting":
			doc.ReplaceChild(doc, c, &rawNode{html: dr.greetingRef(val, sc)})
		case "poll":
			doc.ReplaceChild(doc, c, &rawNode{html: dr.pollHTML(val, sc, false)})
		case "cloud":
			doc.ReplaceChild(doc, c, &rawNode{html: dr.cloudHTML(val, sc, false)})
		case "event":
			text, opts, _ := pluginParts(val)
			m := eventAtRE.FindStringSubmatch(text)
			if m == nil {
				dr.problem(sc, "event: wants a date and a text, e.g. <!-- event: 2026-11-20T18:00 Live tasting · Book → #reserve -->")
				doc.RemoveChild(doc, c)
				break
			}
			label, href := "", ""
			if _, rest, ok := strings.Cut(val, "·"); ok {
				l, h, ok := strings.Cut(rest, "→")
				if !ok {
					l, h, _ = strings.Cut(rest, "->")
				}
				label, href = strings.TrimSpace(l), strings.TrimSpace(h)
			}
			_ = opts
			doc.ReplaceChild(doc, c, &rawNode{html: fmt.Sprintf(`<template class="si-event" data-at="%s" data-text="%s" data-label="%s" data-href="%s"></template>`,
				html.EscapeString(strings.Replace(m[1], " ", "T", 1)), html.EscapeString(m[2]), html.EscapeString(label), html.EscapeString(href))})
		case "accordion":
			acc := &divNode{class: "si-accordion"}
			group := fmt.Sprintf("acc-%d", dr.stageN+len(dr.problems)+int(hb.Lines().At(0).Start))
			var cur *divNode
			k := next
			for k != nil {
				kn := k.NextSibling()
				if h, ok := k.(*ast.Heading); ok && h.Level <= 2 {
					break
				}
				if _, ok := k.(*ast.ThematicBreak); ok {
					break
				}
				if kh, ok := k.(*ast.HTMLBlock); ok { // the next directive ends the accordion
					if _, _, ok := deck.ParseDirective(blockText(kh, src)); ok {
						break
					}
				}
				if h, ok := k.(*ast.Heading); ok && h.Level == 3 {
					cur = &divNode{tag: "details", class: "si-acc", attrs: [][2]string{{"name", group}},
						open: "<summary>" + dr.inline(textOf(h, src)) + "</summary>\n"}
					acc.AppendChild(acc, cur)
					doc.RemoveChild(doc, k)
				} else if cur != nil {
					doc.RemoveChild(doc, k)
					cur.AppendChild(cur, k)
				} else {
					break
				}
				k = kn
			}
			if acc.ChildCount() == 0 {
				dr.problem(sc, "accordion: must be followed by ### questions")
				doc.RemoveChild(doc, c)
				break
			}
			doc.ReplaceChild(doc, c, acc)
			next = acc.NextSibling()
		case "modal":
			id := strings.TrimSpace(val)
			if id == "" {
				dr.problem(sc, "modal: needs an id, e.g. <!-- modal: reserve -->")
				doc.RemoveChild(doc, c)
				break
			}
			dlg := &divNode{tag: "dialog", class: "si-modal", attrs: [][2]string{{"id", id}},
				open: `<form method="dialog" class="si-modal-close"><button aria-label="Close">×</button></form>` + "\n"}
			closed := false
			k := next
			for k != nil {
				kn := k.NextSibling()
				if kh, ok := k.(*ast.HTMLBlock); ok {
					if n, _, ok := deck.ParseDirective(blockText(kh, src)); ok && n == "end" {
						doc.RemoveChild(doc, k)
						closed = true
						k = kn
						break
					}
				}
				doc.RemoveChild(doc, k)
				dlg.AppendChild(dlg, k)
				k = kn
			}
			if !closed {
				dr.problemAt(sc, hb, src, "modal: %s has no <!-- end -->", id)
			}
			doc.ReplaceChild(doc, c, dlg)
			next = k
		case "solution": // a lab's answer: folded behind a button for learners, open in an instructor build
			sol := &divNode{tag: "details", class: "si-solution", open: "<summary>Show the solution</summary>\n"}
			if dr.opt.Instructor {
				sol.attrs = [][2]string{{"open", ""}}
			}
			closed := false
			k := next
			for k != nil {
				kn := k.NextSibling()
				if kh, ok := k.(*ast.HTMLBlock); ok {
					if n, _, ok := deck.ParseDirective(blockText(kh, src)); ok && n == "end" {
						doc.RemoveChild(doc, k)
						closed, k = true, kn
						break
					}
				}
				doc.RemoveChild(doc, k)
				sol.AppendChild(sol, k)
				k = kn
			}
			if !closed {
				dr.problemAt(sc, hb, src, "solution: no <!-- end --> after it")
			}
			doc.ReplaceChild(doc, c, sol)
			next = k
		case "check": // a lab step's self-check: shown as a command; si play adds ✓ Check (doc.js, serve/check.go)
			ck, err := deck.ParseCheck(val)
			if err != nil {
				dr.problemAt(sc, hb, src, "%v", err)
				doc.RemoveChild(doc, c)
				break
			}
			doc.ReplaceChild(doc, c, &rawNode{html: checkHTML(ck)})
		case "hint": // a lab hint: folded until the learner opens it
			if strings.TrimSpace(val) == "" {
				dr.problemAt(sc, hb, src, "hint: needs the text, <!-- hint: folder names are case sensitive -->")
				doc.RemoveChild(doc, c)
				break
			}
			doc.ReplaceChild(doc, c, &rawNode{html: `<details class="si-hint"><summary>Hint</summary><p>` + dr.inline(strings.TrimSpace(val)) + "</p></details>\n"})
		case "open", "shell": // a lab step's tab: a file to open, a shell to start (the lab workspace, docterm.go)
			v := strings.TrimSpace(val)
			if v == "" {
				dr.problemAt(sc, hb, src, "%s: needs a %s", name, map[string]string{"open": "file, <!-- open: todo.txt -->", "shell": "name, <!-- shell: Logs · tail -f app.log -->"}[name])
				doc.RemoveChild(doc, c)
				break
			}
			arg, cmd, _ := strings.Cut(v, " · ")
			doc.ReplaceChild(doc, c, &rawNode{html: fmt.Sprintf(`<span class="si-lab-%s" data-arg="%s" data-cmd="%s" hidden></span>`+"\n", name, html.EscapeString(strings.TrimSpace(arg)), html.EscapeString(strings.TrimSpace(cmd)))})
		case "end":
			dr.problemAt(sc, hb, src, "end: without a <!-- modal: … --> or <!-- solution --> before it")
			doc.RemoveChild(doc, c)
		case "carousel":
			_, opts, _ := pluginParts("·" + strings.ReplaceAll(val, " ", "·"))
			car := &divNode{class: "si-carousel", attrs: [][2]string{{"data-auto", opts["auto"]}, {"role", "region"}, {"aria-label", "Images"}}}
			track := &divNode{class: "si-carousel-track"}
			car.AppendChild(car, track)
			k := next
			for k != nil {
				kn := k.NextSibling()
				fig := imageFigure(k, src, nil)
				if fig == nil {
					break
				}
				doc.RemoveChild(doc, k)
				track.AppendChild(track, fig)
				k = kn
			}
			if track.ChildCount() == 0 {
				dr.problem(sc, "carousel: must be followed by images, one per paragraph")
				doc.RemoveChild(doc, c)
				break
			}
			doc.ReplaceChild(doc, c, car)
			next = k
		case "embed":
			doc.ReplaceChild(doc, c, &rawNode{html: dr.embed(val, s, sc)})
		}
		c = next
	}
}
