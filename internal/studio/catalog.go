package studio

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	docs "github.com/felipeg48/simple-ideas/docs"
	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/lint"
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
	Source      string   `json:"source,omitempty"` // lint rules and extensions: si (built in) or si.conf (the project's)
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
	AsciiDoc   AdocCatalog      `json:"asciidoc"`
	Lint       []CatalogEntry   `json:"lint"`       // the si.conf lint.* rules (RULES §49)
	Extensions []CatalogEntry   `json:"extensions"` // macros, block styles and postprocessors: si's and the project's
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
	c.AsciiDoc = adocCatalog()
	c.Lint, c.Extensions = lintCatalog(), extensionCatalog()
	c.revise()
	return c
}

func (c *AuthoringCatalog) revise() {
	c.Revision = ""
	raw, _ := json.Marshal(c)
	h := sha256.Sum256(raw)
	c.Revision = "sha256:" + hex.EncodeToString(h[:])
}

// CatalogFor is Catalog with the lint rules and extensions of the project
// si.conf nearest root (source si.conf), so a client lists them too.
func CatalogFor(root string) AuthoringCatalog {
	c := baseCatalog()
	cfg := config.Project(root)
	if cfg == nil {
		return c
	}
	c.Lint, c.Extensions = slices.Clip(c.Lint), slices.Clip(c.Extensions) // appends below copy, never touch the shared one
	all := deck.Types
	for _, r := range cfg.Lint {
		name := "lint." + r.Kind
		if strings.HasPrefix(r.Kind, "vale:") {
			name = "Vale " + strings.TrimPrefix(r.Kind, "vale:")
		}
		c.Lint = append(c.Lint, CatalogEntry{Name: name, Description: "This project's rule (" + r.Severity + ").", Example: name + ": " + r.Value, Arguments: r.Value, Types: all, Default: r.Severity, Source: "si.conf"})
	}
	add := func(kind string, m map[string]string, example func(string) string) {
		names := make([]string, 0, len(m))
		for n := range m {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			c.Extensions = append(c.Extensions, CatalogEntry{Name: n, Description: "This project's " + kind + " (si.conf " + kind + "." + n + ").", Example: example(n), Arguments: m[n], Types: all, Source: "si.conf"})
		}
	}
	add("block-macro", cfg.Ext.BlockMacros, func(n string) string { return n + "::target[]" })
	add("inline-macro", cfg.Ext.InlineMacros, func(n string) string { return n + ":target[]" })
	add("block-style", cfg.Ext.BlockStyles, func(n string) string { return "[" + n + "]\n----\n…\n----" })
	for _, p := range cfg.Ext.Postprocess {
		c.Extensions = append(c.Extensions, CatalogEntry{Name: p.Name, Description: "This project's postprocessor: a find and replace on the page's HTML.", Example: "postprocess." + p.Name + ": " + p.Find.String() + " => " + p.Replace, Types: all, Source: "si.conf"})
	}
	c.revise()
	return c
}

// baseCatalog is si's own catalog, built once per process (si mcp asks for it
// on every keystroke of the native app).
var baseCatalog = sync.OnceValue(Catalog)

// lintCatalog describes the lint.* rules si.conf can set.
func lintCatalog() []CatalogEntry {
	sev := []string{"error", "warn", "off"}
	rows := []struct{ kind, desc, ex string }{
		{"heading-depth", "No heading deeper than N (# or = counted).", "lint.heading-depth: 3 · warn"},
		{"banned", "Words or phrases the text must not use (case ignored, whole words).", "lint.banned: simply, obviously · warn"},
		{"prefer", "A better word for each word: word => better.", "lint.prefer: utilize => use, e-mail => email · warn"},
		{"require", "Front matter keys (or AsciiDoc header attributes) every page must set.", "lint.require: description · error"},
		{"link-style", "How links are written: inline, reference or labelled (no bare URLs).", "lint.link-style: labelled · warn"},
		{"sentence-length", "No sentence longer than N words.", "lint.sentence-length: 30 · warn"},
		{"vale", "Also read the existence and substitution rules of the .vale.ini beside si.conf.", "lint.vale: on"},
	}
	out := make([]CatalogEntry, 0, len(rows))
	for _, r := range rows {
		e := CatalogEntry{Name: "lint." + r.kind, Description: r.desc, Example: r.ex, Types: deck.Types, Values: sev, Default: "warn", Source: "si"}
		if r.kind == "link-style" {
			e.Values = lint.LinkStyles
		}
		if r.kind == "vale" {
			e.Values, e.Default = deck.OnOff, "off"
		}
		out = append(out, e)
	}
	return out
}

// extensionCatalog describes the extension kinds and si's built-in ones.
func extensionCatalog() []CatalogEntry {
	all := deck.Types
	out := []CatalogEntry{
		{Name: "block-macro", Description: "si.conf block-macro.NAME: a template for NAME::target[attrs] on its own line ({target} {1}…{9} {key} {text} {attrs}); @file reads it from a project file.", Example: "block-macro.youtube: [▶ Watch](https://youtu.be/{target})", Types: all, Source: "si"},
		{Name: "inline-macro", Description: "si.conf inline-macro.NAME: a template for NAME:target[attrs] in text.", Example: "inline-macro.issue: [#{target}](https://github.com/acme/app/issues/{target})", Types: all, Source: "si"},
		{Name: "block-style", Description: "si.conf block-style.NAME: a template for a [NAME] block or paragraph; {body} is its lines as written.", Example: `block-style.shout: <p class="shout">{body}</p>`, Types: all, Source: "si"},
		{Name: "postprocess", Description: "si.conf postprocess.NAME: REGEX => REPLACEMENT, on each rendered block of HTML ($1 for groups).", Example: `postprocess.wide: <table> => <table class="wide">`, Types: all, Source: "si"},
	}
	for _, n := range []string{"tabs"} {
		out = append(out, CatalogEntry{Name: n, Description: "Built in: [tabs] on a ==== block, one tab per term (si's <!-- tabs -->).", Example: "[tabs]\n====\nJava::\n+\n[source,java]\n----\n…\n----\n====", Types: all, Source: "si"})
	}
	for n, tpl := range deck.BuiltinInlineMacros {
		out = append(out, CatalogEntry{Name: n, Description: "Built in: inline macro " + n + ":target[text].", Example: n + ":API[Application Programming Interface]", Arguments: tpl, Types: all, Source: "si"})
	}
	styles := make([]string, 0, len(deck.BuiltinBlockStyles))
	for k := range deck.BuiltinBlockStyles {
		styles = append(styles, k)
	}
	sort.Strings(styles)
	for _, k := range styles {
		out = append(out, CatalogEntry{Name: "[" + k + "]", Description: "Built in: a [" + k + "] block becomes si's ```" + k + " fence.", Example: "[" + k + "]\n....\n…\n....", Arguments: deck.BuiltinBlockStyles[k], Types: all, Source: "si"})
	}
	return out
}
