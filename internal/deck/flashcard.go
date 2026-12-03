package deck

import (
	"fmt"
	"regexp"
	"strings"
)

// Flash cards (RULES §41): one card per `## heading`, the heading and the
// lines under it are the front, a line with only `?` splits off the back. A
// card with {{gaps}} and no `?` is a cloze card. ` · look=… · tag=…` at the
// end of a heading sets that card's look and label. The body of a
// `type: flashcard` page and of a ```` ```flashcard ```` fence.

// Looks are the flash card looks; lined is the default.
var Looks = []string{"lined", "grid", "tile", "sticky", "chalk", "blueprint"}

// Card is one flash card.
type Card struct {
	Front string   // Markdown: the heading (first line) and the lines before `?`
	Back  string   // Markdown after `?` (empty for a cloze card)
	Look  string   // a per-card look, or ""
	Tag   string   // the small label over the front, or ""
	Cloze bool     // {{gaps}}, no back
	Guess []string // guess=A|B|C: the room votes before the turn (si play --audience)
	Line  int      // 1-based line of the card in its source
}

// Gaps counts the {{gaps}} of a cloze card.
func (c Card) Gaps() int { return len(GapRE.FindAllStringIndex(c.Front, -1)) }

var (
	cardHeadRE = regexp.MustCompile(`^ {0,3}##\s+(.+?)\s*#*\s*$`)
	// GapRE is a cloze gap: {{text}}.
	GapRE = regexp.MustCompile(`\{\{\s*(.+?)\s*\}\}`)
)

// ParseCards reads flash cards. intro is the Markdown before the first card.
// Without any `##` the whole source is one card (a fence's usual body).
func ParseCards(src string) (intro string, cards []Card, problems []Problem) {
	lines := strings.Split(strings.TrimRight(src, "\n"), "\n")
	var cur *Card
	var front, back []string
	inBack, fence := false, ""
	flush := func() {
		if cur == nil {
			return
		}
		cur.Front = strings.TrimSpace(strings.Join(front, "\n"))
		cur.Back = strings.TrimSpace(strings.Join(back, "\n"))
		switch {
		case inBack && cur.Back == "":
			problems = append(problems, Problem{Line: cur.Line, Msg: "flashcard: nothing after the ? line"})
		case !inBack && GapRE.MatchString(cur.Front):
			cur.Cloze = true
		case !inBack:
			problems = append(problems, Problem{Line: cur.Line, Msg: "flashcard: no ? line between the front and the back (or {{gaps}} for a cloze card)"})
		}
		if cur.Front != "" || cur.Back != "" {
			cards = append(cards, *cur)
		}
		cur, front, back, inBack = nil, nil, nil, false
	}
	hasHeads := false
	for _, l := range lines {
		if cardHeadRE.MatchString(l) {
			hasHeads = true
			break
		}
	}
	if !hasHeads {
		cur = &Card{Line: 1}
	}
	var pre []string
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
		} else if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:3]
		} else if m := cardHeadRE.FindStringSubmatch(l); m != nil && hasHeads {
			flush()
			cur = &Card{Line: i + 1}
			head, opts := splitCardOpts(m[1])
			for _, o := range opts {
				k, v, _ := strings.Cut(o, "=")
				switch strings.TrimSpace(k) {
				case "look":
					v = strings.TrimSpace(v)
					if !contains(Looks, v) {
						problems = append(problems, Problem{Line: i + 1, Msg: fmt.Sprintf("flashcard: look=%s is not one of %s", v, strings.Join(Looks, ", "))})
						v = ""
					}
					cur.Look = v
				case "tag":
					cur.Tag = strings.TrimSpace(v)
				case "guess":
					cur.Guess = SplitGuess(v)
					if len(cur.Guess) < 2 || len(cur.Guess) > 6 {
						problems = append(problems, Problem{Line: i + 1, Msg: "flashcard: guess= takes 2 to 6 choices split by | (guess=Once|Twice|Never)"})
						cur.Guess = nil
					}
				default:
					head += " · " + o // not an option: part of the text
				}
			}
			front = []string{"### " + head}
			continue
		} else if t == "?" && cur != nil && !inBack {
			inBack = true
			continue
		}
		switch {
		case cur == nil:
			pre = append(pre, l)
		case inBack:
			back = append(back, l)
		default:
			front = append(front, l)
		}
	}
	flush()
	return strings.TrimSpace(strings.Join(pre, "\n")), cards, problems
}

// splitCardOpts cuts ` · key=value` pieces off the end of a heading.
func splitCardOpts(h string) (string, []string) {
	parts := strings.Split(h, " · ")
	i := len(parts)
	for i > 1 && strings.Contains(parts[i-1], "=") && !strings.Contains(strings.SplitN(parts[i-1], "=", 2)[0], " ") {
		i--
	}
	return strings.Join(parts[:i], " · "), parts[i:]
}

// CardAt is card n (1-based) of a flash card source.
func CardAt(src string, n int) (Card, error) {
	_, cards, _ := ParseCards(src)
	if n < 1 || n > len(cards) {
		return Card{}, fmt.Errorf("there is no card %d (%d cards)", n, len(cards))
	}
	return cards[n-1], nil
}

var pomodoroRE = regexp.MustCompile(`^[1-9]\d{0,2}/[1-9]\d{0,2}$`)

// SplitGuess splits guess=Once|Twice|Never into its choices.
func SplitGuess(v string) []string {
	var out []string
	for _, g := range strings.Split(v, "|") {
		if g = strings.TrimSpace(g); g != "" {
			out = append(out, g)
		}
	}
	return out
}
