package main

// Incremental preview (issue #69): a protocol-3 page is cut into parts (a
// deck's slides, a document's sections: the top-level run of its main column
// from one h2 to the next), each with a stable key and a content hash, and
// compared with the page the client shows to answer a patch for SI.patch, or
// the reason a full load is needed (docs/native-preview.md).

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// nativePart is one patchable part of a page.
type nativePart struct {
	id, key, hash, src string
	start, end         int    // byte range in the page as rendered
	html               string // the part as answered (with its data-si-* marks)
}

// nativePage is a page cut into parts.
type nativePage struct {
	revision          string
	parts             []nativePart
	head, theme, data string // hashes: the page outside the parts (si-data left out), its theme styles, si-data
	dataText          string
	layout            string // "" or why the runtime cannot patch this page (a cards page-layout regroups sections)
}

func shortHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:8])
}

var (
	partAttrRE = regexp.MustCompile(`\s([a-z-]+)="([^"]*)"`)
	dataSrcRE  = regexp.MustCompile(` data-src="[^"]*"`)
	tagNameRE  = regexp.MustCompile(`^<([a-zA-Z][a-zA-Z0-9-]*)`)
)

func attrOf(tag, name string) string {
	for _, m := range partAttrRE.FindAllStringSubmatch(tag, -1) {
		if m[1] == name {
			return m[2]
		}
	}
	return ""
}

// tagEnd is the index just past the '>' closing the tag at i (quotes kept
// whole), or -1.
func tagEnd(s string, i int) int {
	var q byte
	for j := i + 1; j < len(s); j++ {
		switch c := s[j]; {
		case q != 0:
			if c == q {
				q = 0
			}
		case c == '"' || c == '\'':
			q = c
		case c == '>':
			return j + 1
		}
	}
	return -1
}

// sectionEnd is the index just past the </section> matching the <section at
// start, or -1.
func sectionEnd(s string, start int) int {
	depth, i := 0, start
	for i < len(s) {
		o := strings.Index(s[i:], "<section")
		c := strings.Index(s[i:], "</section>")
		if c < 0 {
			return -1
		}
		if o >= 0 && o < c {
			if k := i + o + len("<section"); k < len(s) && (s[k] == ' ' || s[k] == '>') {
				depth++
			}
			i += o + len("<section")
			continue
		}
		depth--
		i += c + len("</section>")
		if depth == 0 {
			return i
		}
	}
	return -1
}

var voidTags = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true,
	"link": true, "meta": true, "source": true, "track": true, "wbr": true}

// topLevel lists the [start, end) ranges of the elements at the top of s.
func topLevel(s string) ([][2]int, bool) {
	var out [][2]int
	depth, open := 0, 0
	for i := 0; i < len(s); {
		if s[i] != '<' {
			i++
			continue
		}
		if strings.HasPrefix(s[i:], "<!--") {
			e := strings.Index(s[i:], "-->")
			if e < 0 {
				return nil, false
			}
			i += e + 3
			continue
		}
		end := tagEnd(s, i)
		if end < 0 {
			return nil, false
		}
		if strings.HasPrefix(s[i:], "</") {
			depth--
			if depth < 0 {
				return nil, false
			}
			if depth == 0 {
				out = append(out, [2]int{open, end})
			}
			i = end
			continue
		}
		m := tagNameRE.FindStringSubmatch(s[i:])
		if m == nil {
			i++
			continue
		}
		name := strings.ToLower(m[1])
		if voidTags[name] || strings.HasSuffix(s[i:end], "/>") {
			if depth == 0 {
				out = append(out, [2]int{i, end})
			}
			i = end
			continue
		}
		if depth == 0 {
			open = i
		}
		depth++
		if name == "script" || name == "style" || name == "textarea" || name == "title" { // raw text
			c := strings.Index(strings.ToLower(s[end:]), "</"+name)
			if c < 0 {
				return nil, false
			}
			i = end + c
			continue
		}
		i = end
	}
	return out, depth == 0
}

// nativeCut cuts html into parts and adds their marks: a slide's section
// gets data-si-key and data-si-hash; every top-level element of a document
// section gets data-si-sec (the part id), its first also the key and hash.
// ok is false for a page with no parts it can find (a mind map, a status
// board's own markup is still a document and works).
func nativeCut(html string) (annotated string, page nativePage, ok bool) {
	type mark struct {
		at   int
		text string
	}
	var marks []mark
	seen := map[string]int{}
	keyOf := func(base string) string {
		seen[base]++
		return shortHash(fmt.Sprintf("%s\x00%d", base, seen[base]))[:12]
	}
	if strings.Contains(html, `<section class="si-slide`) {
		for i := 0; ; {
			j := strings.Index(html[i:], `<section class="si-slide`)
			if j < 0 {
				break
			}
			start := i + j
			end := sectionEnd(html, start)
			te := tagEnd(html, start)
			if end < 0 || te < 0 {
				return html, page, false
			}
			tag := html[start:te]
			src := attrOf(tag, "data-src")
			file, _, _ := strings.Cut(src, ":")
			p := nativePart{id: attrOf(tag, "id"), key: keyOf(file + "\x00" + attrOf(tag, "data-title")), src: src, start: start, end: end,
				hash: shortHash(dataSrcRE.ReplaceAllString(html[start:end], ` data-src=""`))}
			page.parts = append(page.parts, p)
			marks = append(marks, mark{start + len("<section"), fmt.Sprintf(` data-si-key="%s" data-si-hash="%s"`, p.key, p.hash)})
			i = end
		}
	} else if m := strings.Index(html, `<main class="si-doc-body`); m >= 0 {
		te := tagEnd(html, m)
		c := strings.Index(html[max(te, 0):], "</main>")
		if te < 0 || c < 0 {
			return html, page, false
		}
		kids, good := topLevel(html[te : te+c])
		if !good {
			return html, page, false
		}
		var groups [][][2]int
		for _, k := range kids {
			k[0], k[1] = k[0]+te, k[1]+te
			if len(groups) == 0 || strings.HasPrefix(html[k[0]:], "<h2") {
				groups = append(groups, nil)
			}
			groups[len(groups)-1] = append(groups[len(groups)-1], k)
		}
		for n, g := range groups {
			start, end := g[0][0], g[len(g)-1][1]
			base := "intro"
			if strings.HasPrefix(html[start:], "<h2") {
				base = "h2\x00" + attrOf(html[start:tagEnd(html, start)], "id")
			}
			p := nativePart{id: fmt.Sprintf("d%d", n), key: keyOf(base), hash: shortHash(html[start:end]), start: start, end: end}
			page.parts = append(page.parts, p)
			for j, k := range g {
				name := tagNameRE.FindString(html[k[0]:])
				text := fmt.Sprintf(` data-si-sec="%s"`, p.id)
				if j == 0 {
					text += fmt.Sprintf(` data-si-key="%s" data-si-hash="%s"`, p.key, p.hash)
				}
				marks = append(marks, mark{k[0] + len(name), text})
			}
		}
		if b := strings.Index(html, "<body"); b >= 0 && attrOf(html[b:max(tagEnd(html, b), b)], "data-si-page") == "cards" {
			page.layout = "layout" // doc.js regroups the sections into cards
		}
	} else {
		return html, page, false
	}
	sort.SliceStable(marks, func(a, b int) bool { return marks[a].at < marks[b].at })
	var b, head strings.Builder
	last := 0
	for _, mk := range marks {
		b.WriteString(html[last:mk.at])
		b.WriteString(mk.text)
		last = mk.at
	}
	b.WriteString(html[last:])
	annotated = b.String()
	// each part as answered: its range in the annotated page (marks fall inside parts)
	shift, mi := 0, 0
	for k := range page.parts {
		p := &page.parts[k]
		for mi < len(marks) && marks[mi].at < p.start {
			shift += len(marks[mi].text)
			mi++
		}
		grow := 0
		for j := mi; j < len(marks) && marks[j].at < p.end; j++ {
			grow += len(marks[j].text)
		}
		p.html = annotated[p.start+shift : p.end+shift+grow]
	}
	last = 0
	for _, p := range page.parts {
		head.WriteString(html[last:p.start])
		head.WriteString("\x00")
		last = p.end
	}
	head.WriteString(html[last:])
	h := head.String()
	if i := strings.Index(h, `id="si-data">`); i >= 0 {
		i += len(`id="si-data">`)
		if e := strings.Index(h[i:], "</script>"); e >= 0 {
			page.dataText = h[i : i+e]
			h = h[:i] + h[i+e:]
		}
	}
	for _, id := range []string{`<style id="si-css">`, `<style id="si-user">`} {
		if i := strings.Index(h, id); i >= 0 {
			if e := strings.Index(h[i:], "</style>"); e >= 0 {
				page.theme += shortHash(h[i : i+e])
			}
		}
	}
	page.head, page.data = shortHash(h), shortHash(page.dataText)
	return annotated, page, true
}

// nativePatch is what moves the page the client shows (old) to cur: the
// patch for SI.patch, or the reason it cannot.
func nativePatch(old, cur nativePage) (map[string]any, string) {
	switch {
	case cur.layout != "":
		return nil, cur.layout
	case len(old.parts) != len(cur.parts):
		return nil, "count"
	}
	was := map[string]bool{}
	for _, p := range old.parts {
		was[p.key] = true
	}
	for i, p := range cur.parts {
		if p.key != old.parts[i].key && was[p.key] {
			return nil, "order"
		}
	}
	switch {
	case old.theme != cur.theme:
		return nil, "theme"
	case old.head != cur.head:
		return nil, "head"
	}
	slides, src := []map[string]any{}, map[string]string{}
	for i, p := range cur.parts {
		if p.hash != old.parts[i].hash || p.key != old.parts[i].key {
			slides = append(slides, map[string]any{"id": p.id, "key": p.key, "hash": p.hash, "html": p.html})
		} else if p.src != old.parts[i].src {
			src[p.id] = p.src
		}
	}
	patch := map[string]any{"slides": slides, "removed": []string{}, "src": src}
	if old.data != cur.data {
		patch["data"] = cur.dataText
	}
	return patch, ""
}

// sectionsJSON lists the parts for the answer.
func (p nativePage) sectionsJSON() []map[string]any {
	out := make([]map[string]any, 0, len(p.parts))
	for i, s := range p.parts {
		out = append(out, map[string]any{"id": s.id, "key": s.key, "hash": s.hash, "index": i})
	}
	return out
}
