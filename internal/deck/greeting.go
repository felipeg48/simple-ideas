package deck

import (
	"regexp"
	"strings"
)

// Greeting cards (`type: greeting`, RULES §44): a card with a front, an
// inside and an optional back, in one of the occasion looks. The body is
// split by `## Front`, `## Inside`, `## Left` (the inside's left page) and
// `## Back` headings; text before any of them is the front.

// Occasions are the card looks; none draws the card in the theme's colours.
var Occasions = []string{"christmas", "halloween", "birthday", "new-year", "thanks", "wedding", "baby", "graduation", "valentine", "get-well", "farewell", "none"}

// Greeting is a card's parts as Markdown.
type Greeting struct {
	Front, Inside, Left, Back string
}

var greetPartRE = regexp.MustCompile(`(?i)^##\s+(front|inside|left|back)\s*$`)

// IsGreeting reports whether the file is a greeting card (`type: greeting`).
func (d *Deck) IsGreeting() bool { return d.Meta.Type == "greeting" }

// ParseGreeting splits a card's body into its parts. Lines inside fences
// stay where they are; an unknown `##` heading stays in the part it is in.
func ParseGreeting(body string) Greeting {
	var g Greeting
	var lead string // the lines before the first part: the front, unless the front has its own heading
	part := &lead
	fence := ""
	for _, l := range strings.Split(body, "\n") {
		t := strings.TrimSpace(l)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
		} else if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:3]
		} else if m := greetPartRE.FindStringSubmatch(t); m != nil {
			part = map[string]*string{"front": &g.Front, "inside": &g.Inside, "left": &g.Left, "back": &g.Back}[strings.ToLower(m[1])]
			continue
		}
		*part += l + "\n"
	}
	if t := strings.TrimSpace(lead); t != "" && !(strings.HasPrefix(t, "# ") && !strings.Contains(t, "\n") && strings.Contains("\n"+g.Front, "\n# ")) {
		g.Front = lead + g.Front // an AsciiDoc card's = Title comes before == Front: kept unless the front has its own
	}
	g.Front, g.Inside, g.Left, g.Back = strings.TrimSpace(g.Front), strings.TrimSpace(g.Inside), strings.TrimSpace(g.Left), strings.TrimSpace(g.Back)
	return g
}
