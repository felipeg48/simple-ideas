package studio

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"sort"
	"strings"

	docs "github.com/felipeg48/simple-ideas/docs"
	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// CatalogEntry is one native editor completion. Descriptions and defaults
// come from the same RULES.md that `si rules` prints; Studio's existing help
// supplies a short form where the rules use prose rather than a key table.
type CatalogEntry struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Example     string   `json:"example"`
	Arguments   string   `json:"arguments,omitempty"`
	Types       []string `json:"types"`
	Values      []string `json:"values,omitempty"`
	Default     string   `json:"default,omitempty"`
}

type CatalogSnippet struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Body        string   `json:"body"`
	Types       []string `json:"types"`
}

type CatalogType struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Starter     string `json:"starter"`
}

type AuthoringCatalog struct {
	Properties []CatalogEntry   `json:"properties"`
	Directives []CatalogEntry   `json:"directives"`
	Blocks     []CatalogSnippet `json:"blocks"`
	Types      []CatalogType    `json:"types"`
	Revision   string           `json:"revision"`
}

var ruleMarkup = regexp.MustCompile("[\\*_`\\[\\]]")

func ruleDirectiveExample(name string) string {
	re := regexp.MustCompile(`(?i)<!--\s*` + regexp.QuoteMeta(name) + `(?:\s*:\s*[^>]*?)?\s*-->`)
	return re.FindString(docs.Rules)
}

func rulesFields(name string) (description, values, def string) {
	for _, line := range strings.Split(docs.Rules, "\n") {
		if !strings.HasPrefix(line, "| ") || !(strings.Contains(line, "`"+name+"`") || strings.Contains(line, "`"+name+":`") || strings.Contains(line, "`"+name+":")) {
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) < 4 || !(strings.Contains(fields[1], "`"+name+"`") || strings.Contains(fields[1], "`"+name+":`") || strings.Contains(fields[1], "`"+name+":")) {
			continue
		}
		values = strings.TrimSpace(fields[2])
		if len(fields) >= 6 {
			def = strings.TrimSpace(fields[3])
			description = strings.TrimSpace(fields[4])
		} else {
			description = strings.TrimSpace(fields[len(fields)-2])
		}
		break
	}
	if description == "" {
		for _, line := range strings.Split(docs.Rules, "\n") {
			if strings.Contains(line, "`"+name+":") && !strings.HasPrefix(line, "|") && !strings.HasPrefix(line, "#") {
				description = strings.TrimSpace(line)
				break
			}
		}
	}
	if description == "" {
		for _, line := range strings.Split(docs.Rules, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, name+":") {
				if _, comment, ok := strings.Cut(trimmed, "#"); ok {
					description = strings.TrimSpace(comment)
					break
				}
			}
		}
	}
	clean := func(s string) string {
		s = ruleMarkup.ReplaceAllString(s, "")
		s = strings.Join(strings.Fields(s), " ")
		if len(s) > 200 {
			s = s[:200]
		}
		return s
	}
	return clean(description), clean(values), clean(def)
}

// Catalog builds a deterministic, workspace-free response for native Studio.
func Catalog() AuthoringCatalog {
	c := AuthoringCatalog{Properties: []CatalogEntry{}, Directives: []CatalogEntry{}, Blocks: []CatalogSnippet{}, Types: []CatalogType{}}
	keys := append([]string(nil), deck.MetaKeys...)
	sort.Strings(keys)
	for _, name := range keys {
		desc, valueText, def := rulesFields(name)
		if name == "features" && desc == "" {
			desc, valueText, def = rulesFields("feature")
		}
		if desc == "" {
			desc = help[name]
		}
		if desc == "" {
			desc = "Set " + name + " for this document (see si rules)."
		}
		vals := values[name]
		if name == "theme" {
			vals = assets.ThemeNames()
		}
		switch name {
		case "mode":
			vals = deck.Modes
		case "layout":
			vals = deck.Layouts
		case "transition":
			vals = deck.Transitions
		case "footer-position":
			vals = deck.FooterPositions
		case "feature", "features":
			vals = deck.Features
		case "t2s-highlight":
			vals = deck.T2SHighlights
		case "look":
			vals = deck.Looks
		case "occasion":
			vals = deck.Occasions
		case "shuffle", "certificate", "flow", "floors":
			vals = deck.OnOff
		case "print":
			vals = []string{"flat", "fold"}
		case "script-format":
			vals = []string{"modern", "traditional"}
		case "page-layout":
			vals = deck.PageLayouts
		case "instructor-demos":
			vals = []string{"hide", "show-placeholder"}
		case "number":
			vals = []string{"on", "off", "true", "false"}
		case "rail", "made-with":
			vals = deck.OnOff
		case "pomodoro":
			vals = []string{"25/5", "off"}
		}
		exampleValue := "value"
		if len(vals) > 0 {
			exampleValue = vals[0]
		} else if def != "" && def != "none" {
			exampleValue = def
		} else if valueText == "text" {
			exampleValue = "Example"
		}
		c.Properties = append(c.Properties, CatalogEntry{Name: name, Description: desc, Example: name + ": " + exampleValue, Types: deck.Types, Values: vals, Default: def})
	}
	directives := make([]string, 0, len(deck.Directives))
	for name := range deck.Directives {
		directives = append(directives, name)
	}
	sort.Strings(directives)
	for _, name := range directives {
		desc, _, _ := rulesFields(name)
		if desc == "" {
			desc = help[name]
		}
		if desc == "" {
			desc = "Use the " + name + " directive (see si rules)."
		}
		kind := deck.Directives[name]
		types := deck.Types
		if kind == "slide" {
			types = []string{"deck"}
		}
		example := "<!-- " + name + ": value -->"
		switch name {
		case "step", "column", "tabs", "accordion", "end":
			example = "<!-- " + name + " -->"
		case "layout":
			example = "<!-- layout: two-col -->"
		case "steps":
			example = "<!-- steps -->"
		case "transition":
			example = "<!-- transition: fade -->"
		case "process":
			example = "<!-- process: 5 -->"
		case "stagger":
			example = "<!-- stagger: 120ms -->"
		case "arrange":
			example = "<!-- arrange: fan -->"
		case "footer-band":
			example = "<!-- footer-band: Brand | Section | {slide}/{total} -->"
		}
		if shown := ruleDirectiveExample(name); shown != "" {
			example = shown
		}
		arguments := ""
		if _, rest, ok := strings.Cut(example, ":"); ok {
			arguments = strings.TrimSpace(strings.TrimSuffix(rest, "-->"))
		}
		v := values[name]
		if name == "layout" {
			v = deck.Layouts
		} else if name == "transition" {
			v = deck.Transitions
		}
		c.Directives = append(c.Directives, CatalogEntry{Name: name, Description: desc, Example: example, Arguments: arguments, Types: types, Values: v})
	}
	c.Blocks = []CatalogSnippet{
		{"Slide", "A titled slide", "# ${1:Title}\n\n${2:Key point}\n", []string{"deck"}},
		{"Two columns", "A slide with two columns", "# ${1:Title}\n\n<!-- layout: two-col -->\n\n${2:Left column}\n\n<!-- column -->\n\n${3:Right column}\n", []string{"deck"}},
		{"Build steps", "Reveal points one at a time", "# ${1:Title}\n\n<!-- steps -->\n\n- ${2:First point}\n- ${3:Second point}\n", []string{"deck"}},
		{"Cards", "A grid of cards", "# ${1:Title}\n\n<!-- cards: 2 -->\n\n### ${2:First card}\n\n${3:First idea}\n\n### ${4:Second card}\n\n${5:Second idea}\n", []string{"deck", "article"}},
		{"Code window", "A named code window", "# ${1:Title}\n\n```go window=${2:example}\n${3:fmt.Println(\"Hello\")}\n```\n", []string{"deck"}},
		{"Mind map", "A topic map fence", "# ${1:Title}\n\n```mindmap\n- ${2:Main idea}\n  - ${3:Detail}\n```\n", []string{"deck", "article"}},
		{"Speaker notes", "Spoken script and presenter reminders", "# ${1:Title}\n\n${2:Key point}\n\nNotes:\n${3:Here is the key point.} [CLICK]\n\nPoints:\n- ${4:Emphasize the point.}\n", []string{"deck"}},
	}
	for _, name := range deck.Types {
		desc, _, _ := rulesFields(name)
		if desc == "" {
			desc = "A " + name + " document; see si rules for its syntax."
		}
		starter := "---\ntype: " + name + "\ntitle: New " + name + "\n---\n\n# New " + name + "\n"
		if name == "book" || name == "guide" || name == "site" || name == "course" {
			starter = "---\ntype: " + name + "\ntitle: New " + name + "\n---\n\n- [Introduction](intro.md)\n"
		}
		c.Types = append(c.Types, CatalogType{Name: name, Description: desc, Starter: starter})
	}
	raw, _ := json.Marshal(c)
	h := sha256.Sum256(raw)
	c.Revision = "sha256:" + hex.EncodeToString(h[:])
	return c
}
