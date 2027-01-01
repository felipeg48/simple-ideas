package render

import "strings"

// Scans of a rendered page by hand, each answering what its pattern answers
// (scan_test.go holds them to the patterns). A book reads every page's HTML
// several times; the patterns were most of that time (issue #87).

// attrValues calls fn with every value the pattern \s<name>="([^"]+)" finds
// in text, in order.
func attrValues(text, name string, fn func(val string)) {
	lit := name + `="`
	for {
		i := strings.Index(text, lit)
		if i < 0 {
			return
		}
		if i > 0 && isSpaceByte(text[i-1]) {
			v := text[i+len(lit):]
			if j := strings.IndexByte(v, '"'); j > 0 {
				fn(v[:j])
				text = v[j+1:]
				continue
			}
		}
		text = text[i+1:]
	}
}

// isSpaceByte is the pattern class \s.
func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}

// htmlParts calls tag for every tag of h (the pattern <[^>]+>) and text for
// the text between them ([^<]+), in order; a < that opens no tag is left
// out, as the pattern htmlPartRE left it.
func htmlParts(h string, tag, text func(string)) {
	for i := 0; i < len(h); {
		if h[i] == '<' {
			j := strings.IndexByte(h[i+1:], '>')
			if j <= 0 {
				i++
				continue
			}
			tag(h[i : i+j+2])
			i += j + 2
			continue
		}
		j := strings.IndexByte(h[i:], '<')
		if j < 0 {
			j = len(h) - i
		}
		text(h[i : i+j])
		i += j
	}
}

// stripTags is s with every <pre> element and every tag made one space: the
// pattern (?s)<pre.*?</pre>|<[^>]+> replaced by " ".
func stripTags(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	pre := true // a </pre> may still follow
	for i := 0; i < len(s); i++ {
		if s[i] != '<' {
			b.WriteByte(s[i])
			continue
		}
		if pre && strings.HasPrefix(s[i:], "<pre") {
			if j := strings.Index(s[i+4:], "</pre>"); j >= 0 {
				b.WriteByte(' ')
				i += 4 + j + len("</pre>") - 1
				continue
			}
			pre = false
		}
		if j := strings.IndexByte(s[i+1:], '>'); j > 0 {
			b.WriteByte(' ')
			i += j + 1
			continue
		}
		b.WriteByte('<')
	}
	return b.String()
}

// oneSpace is s with every run of white space made one space: the pattern
// \s+ replaced by " ".
func oneSpace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	run := false
	for i := 0; i < len(s); i++ {
		if isSpaceByte(s[i]) {
			if !run {
				b.WriteByte(' ')
			}
			run = true
			continue
		}
		run = false
		b.WriteByte(s[i])
	}
	return b.String()
}
