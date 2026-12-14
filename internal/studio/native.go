package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/mindmap"
	"github.com/felipeg48/simple-ideas/internal/motion"
)

// The native tools of si mcp (cmd/si/mcp_native*.go) answer with exactly what
// the web Studio's Motion, Map, Theme and inspector endpoints answer: these
// wrappers call the same code without HTTP. Nothing here writes files.

// NativeMotion is POST motion: one optional op applied to text, the frame
// model and the slide snippet.
func NativeMotion(ws *Workspace, abs, text string, op *motion.Op) (map[string]any, error) {
	return (&api{ws: ws}).motionEdit(abs, text, op)
}

// NativeMindmap is POST mindmap: line > 0 picks the ```mindmap fence holding
// that line; op is optional.
func NativeMindmap(ws *Workspace, abs, text string, line int, op *mindmap.Op) (map[string]any, error) {
	return (&api{ws: ws}).mindmapEdit(abs, mindmapReq{Text: text, Line: line, Op: op})
}

// ThemeOp is one Theme view edit: a token (light or dark), or the name or
// extends field.
type ThemeOp = themeOp

// NativeTheme is POST theme: tokens, effective values, checks and the
// specimen deck for the CSS text.
func NativeTheme(ws *Workspace, abs, text string, op *ThemeOp) (map[string]any, error) {
	return (&api{ws: ws}).themeEditOut(abs, text, op)
}

// SlideFacts is the inspector's view of a parsed deck's slides (the check
// endpoint's slides list), with workspace-relative files.
type SlideFacts = slideJSON

// NativeSlides lists d's slides as the inspector sees them.
func NativeSlides(ws *Workspace, d *deck.Deck) []SlideFacts {
	return (&api{ws: ws}).slides(d)
}

// InspectorFields are the directives the inspector edits.
var InspectorFields = []string{"layout", "transition", "background", "class", "eyebrow"}

// SetDirective is the inspector's edit (web/studio/src/inspector-edit.ts):
// it sets `<!-- name: value -->` in the slide spanning lines start..end
// (1-based, inclusive) of text, replacing the slide's own directive, removing
// it when value is empty, or adding it under the slide's heading (or at its
// first line when it has none; an AsciiDoc == heading counts). CRLF line endings are kept.
func SetDirective(text string, start, end int, name, value string) (string, error) {
	value = strings.TrimSpace(value)
	if strings.ContainsAny(value, "\r\n") || strings.Contains(value, "-->") {
		return "", errors.New("value must be one line without -->")
	}
	nl := ""
	if strings.Contains(text, "\r\n") {
		nl = "\r"
	}
	lines := strings.Split(text, "\n")
	lo, hi := max(start-1, 0), min(end-1, len(lines)-1)
	re := regexp.MustCompile(`^\s*<!--\s*` + regexp.QuoteMeta(name) + `\s*:.*-->\s*$`)
	line := "<!-- " + name + ": " + value + " -->" + nl
	blank := func(i int) bool { return i >= 0 && i < len(lines) && strings.TrimSpace(lines[i]) == "" }
	for i := lo; i <= hi; i++ {
		if !re.MatchString(strings.TrimSuffix(lines[i], "\r")) {
			continue
		}
		if value != "" {
			lines[i] = line
		} else if blank(i+1) && blank(i-1) {
			lines = append(lines[:i], lines[i+2:]...)
		} else {
			lines = append(lines[:i], lines[i+1:]...)
		}
		return strings.Join(lines, "\n"), nil
	}
	if value == "" {
		return text, nil
	}
	at := lo
	for at <= hi && strings.TrimSpace(lines[at]) == "" {
		at++
	}
	var ins []string
	if at <= hi && regexp.MustCompile(`^(#{1,6}|={1,6})\s`).MatchString(lines[at]) {
		at++
		ins = []string{nl, line}
	} else {
		ins = []string{line, nl}
	}
	lines = append(lines[:at], append(ins, lines[at:]...)...)
	return strings.Join(lines, "\n"), nil
}
