package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/tui"
	"github.com/felipeg48/simple-ideas/internal/ui"
)

// The existing full help is the source of every view. Keeping the catalog
// derived from it prevents the interactive and machine views from drifting.
type helpItem struct {
	Syntax      string     `json:"syntax"`
	Description string     `json:"description"`
	Options     []helpItem `json:"options,omitempty"` // the command's --options, one each
}

// helpOptionSyntax splits an option line into its syntax (the flag and its
// values: --mp4 [--dwell 3], --voice <engine[:name]>, --handout[=a|b]) and
// what it does.
func helpOptionSyntax(line string) (syntax, rest string) {
	depth, end := 0, 0
	for i, f := range strings.Fields(line) {
		if depth == 0 && i > 0 && !strings.HasPrefix(f, "[") && !strings.HasPrefix(f, "<") && !strings.HasPrefix(f, "--") && !strings.HasPrefix(f, "|") {
			break
		}
		depth += strings.Count(f, "[") + strings.Count(f, "<") - strings.Count(f, "]") - strings.Count(f, ">")
		end = i + 1
	}
	f := strings.Fields(line)
	return strings.Join(f[:end], " "), strings.Join(f[end:], " ")
}

type helpTopic struct {
	Name     string     `json:"name"`
	Summary  string     `json:"summary"`
	Commands []helpItem `json:"commands"`
}

type helpCatalog struct {
	SchemaVersion int         `json:"schema_version"`
	Version       string      `json:"version"`
	Topics        []helpTopic `json:"topics"`
	Flags         []helpItem  `json:"flags,omitempty"`
}

var helpSpaces = regexp.MustCompile(`\s{2,}`)
var helpFlagSyntax = regexp.MustCompile(`^(?:-\w,\s*)?--[\w-]+(?:\[[^]]+\])?(?:\s+<[^>]+>)?`)

var helpSummaries = map[string]string{
	"play":        "Present with live reload, a teleprompter and a terminal.",
	"serve":       "Serve decks and documents for readers.",
	"build":       "Build HTML, PDFs, videos, audiobooks and other exports.",
	"studio":      "Edit and preview in the browser or the terminal.",
	"check":       "Find problems in sources and their files.",
	"new":         "Start a deck, a document or a project.",
	"view":        "Read any file in the terminal.",
	"dist":        "Package a finished build to hand out.",
	"publish":     "Post to YouTube, Instagram, LinkedIn, blogs and Skilljar.",
	"demo":        "Test and film scripted web demos.",
	"voice":       "Install, try and choose narration voices.",
	"music":       "Free music for narrated videos.",
	"meeting":     "Record, transcribe and review meetings.",
	"record":      "Record the microphone in the terminal, with a live transcript.",
	"rehearse":    "See where a recorded talk ran long or rushed.",
	"lab":         "Run a hands-on lab for one learner.",
	"class":       "Run a lab for a whole class.",
	"sandbox":     "Set up the boxes labs run in.",
	"ops":         "Operate a running site or lab remotely.",
	"health":      "Check that a running si answers.",
	"code":        "Export code windows as pictures and animations.",
	"mindmap":     "Import and export mind maps.",
	"diagram":     "Import and export Mermaid, PlantUML and SQL diagrams.",
	"qr":          "Make QR codes.",
	"theme":       "Make, check and share themes.",
	"task":        "Keep a task list in Markdown.",
	"flashcard":   "Study and export flash cards.",
	"fix":         "Repair common problems in sources.",
	"migrate":     "Bring an existing deck into si.",
	"new-canvas":  "Start an animated SVG canvas.",
	"export":      "Write starters: CSS, rules, examples, themes, skills.",
	"rules":       "Print the Markdown rules.",
	"manual":      "Print the user manual.",
	"mcp":         "Let AI agents use si.",
	"ca":          "Show si's certificate authority for HTTPS.",
	"doctor":      "Check the optional programs si can use.",
	"report":      "Report a problem or ask for a feature.",
	"selfupdate":  "Update si.",
	"selfinstall": "Install this si on your PATH.",
	"help":        "Help by topic, or the whole reference.",
}

// helpGroups order the short index.
var helpGroups = []struct {
	Title  string
	Topics []string
}{
	{"Make and present", []string{"new", "play", "build", "studio", "check", "view", "serve", "theme", "mindmap", "diagram", "code", "qr", "new-canvas"}},
	{"Videos and voice", []string{"voice", "music", "demo", "rehearse", "record", "meeting"}},
	{"Share", []string{"publish", "dist", "export"}},
	{"Labs and classes", []string{"lab", "class", "sandbox", "ops", "health"}},
	{"Study and tasks", []string{"task", "flashcard"}},
	{"si itself", []string{"help", "rules", "manual", "doctor", "fix", "migrate", "mcp", "ca", "report", "selfupdate", "selfinstall"}},
}

func helpTopicName(syntax string) string {
	s := strings.TrimSpace(strings.TrimPrefix(syntax, "si "))
	first, _, _ := strings.Cut(s, " ")
	switch first {
	case "[build]", "play|serve|build":
		return "build"
	case "--web", "--terminal":
		return "studio"
	case "--export":
		return "export"
	}
	return first
}

func helpCatalogFromUsage() helpCatalog {
	c := helpCatalog{SchemaVersion: 1, Version: version, Topics: []helpTopic{}}
	byName := map[string]int{}
	mode := "commands"
	var current *helpItem
	var description []string
	var option *helpItem // the --option being read inside a command's text
	flush := func() {
		if current == nil {
			return
		}
		if option != nil {
			current.Options = append(current.Options, *option)
			option = nil
		}
		current.Description = strings.Join(description, "\n")
		if mode == "flags" {
			c.Flags = append(c.Flags, *current)
		} else {
			name := helpTopicName(current.Syntax)
			i, ok := byName[name]
			if !ok {
				i = len(c.Topics)
				byName[name] = i
				summary := helpSummaries[name]
				if summary == "" {
					summary = "Commands and options for " + name + "."
				}
				c.Topics = append(c.Topics, helpTopic{Name: name, Summary: summary, Commands: []helpItem{}})
			}
			c.Topics[i].Commands = append(c.Topics[i].Commands, *current)
		}
		current, description = nil, nil
	}
	for _, line := range strings.Split(usage, "\n") {
		switch {
		case strings.HasPrefix(line, "Flags ("):
			flush()
			mode = "flags"
			continue
		case mode == "flags" && strings.HasPrefix(line, "Example:"):
			flush()
			mode = "done"
		}
		if mode == "done" {
			continue
		}
		command := mode == "commands" && strings.HasPrefix(line, "  si ")
		flag := mode == "flags" && (strings.HasPrefix(line, "  -") || strings.HasPrefix(line, "      --"))
		if command || flag {
			flush()
			trimmed := strings.TrimSpace(line)
			if flag {
				syntax := helpFlagSyntax.FindString(trimmed)
				if syntax == "" {
					syntax = trimmed
				}
				current = &helpItem{Syntax: syntax}
				if rest := strings.TrimSpace(strings.TrimPrefix(trimmed, syntax)); rest != "" {
					description = append(description, rest)
				}
			} else {
				parts := helpSpaces.Split(trimmed, 2)
				current = &helpItem{Syntax: parts[0]}
				if len(parts) == 2 {
					description = append(description, parts[1])
				}
			}
			continue
		}
		if current != nil && strings.TrimSpace(line) != "" {
			t := strings.TrimSpace(line)
			switch {
			case mode == "commands" && strings.HasPrefix(t, "--"): // an option of the command: its own entry
				if option != nil {
					current.Options = append(current.Options, *option)
				}
				syn, rest := helpOptionSyntax(t)
				option = &helpItem{Syntax: syn, Description: rest}
			case option != nil:
				option.Description = strings.TrimSpace(option.Description + " " + t)
			default:
				description = append(description, t)
			}
		}
	}
	flush()
	for ti := range c.Topics {
		for ci := range c.Topics[ti].Commands {
			helpSplitInline(&c.Topics[ti].Commands[ci])
		}
	}
	return c
}

// helpInlineOption is an option written mid-sentence: "…; --zip also writes …".
var helpInlineOption = regexp.MustCompile(`[;.]\s+(--[a-z][\w-]*\b)`)

// helpSplitInline moves options written inside a sentence into entries of
// their own, so each --option can be found by itself.
func helpSplitInline(item *helpItem) {
	split := func(text string) (string, []helpItem) {
		var locs [][]int
		for _, l := range helpInlineOption.FindAllStringSubmatchIndex(text, -1) {
			if strings.Count(text[:l[0]], "(") == strings.Count(text[:l[0]], ")") { // not inside (…)
				locs = append(locs, l)
			}
		}
		if len(locs) == 0 {
			return text, nil
		}
		head := strings.TrimSpace(text[:locs[0][0]])
		var out []helpItem
		for i, l := range locs {
			end := len(text)
			if i+1 < len(locs) {
				end = locs[i+1][0]
			}
			syn, rest := helpOptionSyntax(strings.TrimSpace(text[l[2]:end]))
			out = append(out, helpItem{Syntax: syn, Description: strings.TrimSuffix(strings.TrimSpace(rest), ";")})
		}
		return head, out
	}
	desc, extra := split(strings.ReplaceAll(item.Description, "\n", " "))
	item.Description = desc
	var opts []helpItem
	for _, o := range item.Options {
		d, more := split(o.Description)
		o.Description = strings.TrimSuffix(d, ";")
		opts = append(opts, o)
		opts = append(opts, more...)
	}
	item.Options = append(extra, opts...)
}

func helpSelect(c helpCatalog, topic string) (helpCatalog, bool) {
	if topic == "" || topic == "all" || topic == "topics" {
		return c, true
	}
	aliases := map[string]string{"audio": "build", "audiobook": "build", "book": "build", "pdf": "build", "web": "studio", "terminal": "studio", "options": "flags", "tts": "voice"}
	if a := aliases[topic]; a != "" {
		topic = a
	}
	if topic == "flags" {
		c.Topics = []helpTopic{}
		return c, true
	}
	for _, t := range c.Topics {
		if t.Name == topic {
			c.Topics, c.Flags = []helpTopic{t}, nil
			return c, true
		}
	}
	return helpCatalog{}, false
}

func helpIndex(c helpCatalog, all bool) string {
	byName := map[string]helpTopic{}
	for _, t := range c.Topics {
		byName[t.Name] = t
	}
	heads := func(t helpTopic) string {
		var out []string
		for _, it := range t.Commands {
			f := strings.Fields(strings.Replace(it.Syntax, "[build]", "build", 1))
			if len(f) < 2 || strings.Contains(f[1], "|") {
				continue
			}
			if h := f[0] + " " + f[1]; !slices.Contains(out, h) {
				out = append(out, h)
			}
		}
		return strings.Join(out, " · ")
	}
	var b strings.Builder
	b.WriteString("si: Markdown in, decks, documents and videos out\n")
	seen := map[string]bool{}
	group := func(title string, names []string) {
		var rows [][2]string
		for _, n := range names {
			if t, ok := byName[n]; ok && !seen[n] {
				seen[n] = true
				rows = append(rows, [2]string{heads(t), t.Summary})
			}
		}
		if len(rows) == 0 {
			return
		}
		fmt.Fprintf(&b, "\n%s\n", title)
		for _, r := range rows {
			fmt.Fprintf(&b, "  %-26s %s\n", r[0], r[1])
		}
	}
	for _, g := range helpGroups {
		group(g.Title, g.Topics)
	}
	var rest []string
	for _, t := range c.Topics {
		if !seen[t.Name] {
			rest = append(rest, t.Name)
		}
	}
	group("More", rest)
	b.WriteString("\nsi help <command>   that command in full (si help build, si help web)\n")
	b.WriteString("si help all         every command and option · si help --pretty  a searchable viewer\n")
	b.WriteString("si help --format html > help.html   the reference as a page (also json, tab)\n")
	return b.String()
}

func helpTopicText(c helpCatalog) string {
	var b strings.Builder
	for _, t := range c.Topics {
		fmt.Fprintf(&b, "%s — %s\n\n", t.Name, t.Summary)
		for _, item := range t.Commands {
			fmt.Fprintf(&b, "  %s\n", item.Syntax)
			if item.Description != "" {
				for _, line := range helpWrap(helpProse(item.Description), 76) {
					fmt.Fprintf(&b, "    %s\n", line)
				}
			}
			for _, o := range item.Options {
				fmt.Fprintf(&b, "      %s\n", o.Syntax)
				for _, line := range helpWrap(helpProse(o.Description), 70) {
					fmt.Fprintf(&b, "          %s\n", line)
				}
			}
			b.WriteString("\n")
		}
	}
	if len(c.Flags) > 0 {
		b.WriteString("Flags\n\n")
		for _, item := range c.Flags {
			fmt.Fprintf(&b, "  %s\n", item.Syntax)
			for _, line := range strings.Split(item.Description, "\n") {
				fmt.Fprintf(&b, "    %s\n", line)
			}
		}
	}
	return b.String()
}

func helpMarkdown(c helpCatalog) string {
	var b strings.Builder
	b.WriteString("# si help\n\nScroll with ↑/↓ or Space, search with `/`, move through matches with n/N, and quit with q.\n\n")
	if len(c.Topics) > 1 {
		b.WriteString("**Common topics:** ")
		for i, name := range helpCommon {
			if i > 0 {
				b.WriteString(" · ")
			}
			fmt.Fprintf(&b, "[%s](#%s)", name, name)
		}
		b.WriteString("\n\nSearch to find every other topic and option.\n\n")
	}
	for _, t := range c.Topics {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", t.Name, helpEscape(t.Summary))
		for _, item := range t.Commands {
			fmt.Fprintf(&b, "### %s\n\n```\n%s\n```\n\n", helpEscape(helpShort(item.Syntax)), item.Syntax)
			if d := helpProse(item.Description); d != "" {
				fmt.Fprintf(&b, "%s\n\n", helpEscape(d))
			}
			for _, o := range item.Options {
				fmt.Fprintf(&b, "- `%s`  %s\n", o.Syntax, helpEscape(helpProse(o.Description)))
			}
			if len(item.Options) > 0 {
				b.WriteString("\n")
			}
		}
	}
	if len(c.Flags) > 0 {
		b.WriteString("## Options for every command\n\n")
		for _, item := range c.Flags {
			fmt.Fprintf(&b, "- `%s`  %s\n", item.Syntax, helpEscape(helpProse(strings.ReplaceAll(item.Description, "\n", " "))))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func helpTab(c helpCatalog) string {
	var b strings.Builder
	b.WriteString("kind\ttopic\tsyntax\tdescription\n")
	cell := func(s string) string {
		r := strings.NewReplacer("\\", "\\\\", "\t", "\\t", "\n", "\\n", "\r", "\\r")
		return r.Replace(s)
	}
	for _, t := range c.Topics {
		fmt.Fprintf(&b, "topic\t%s\t\t%s\n", cell(t.Name), cell(t.Summary))
		for _, item := range t.Commands {
			fmt.Fprintf(&b, "command\t%s\t%s\t%s\n", cell(t.Name), cell(item.Syntax), cell(item.Description))
			for _, o := range item.Options {
				fmt.Fprintf(&b, "option\t%s\t%s\t%s\n", cell(t.Name), cell(o.Syntax), cell(o.Description))
			}
		}
	}
	for _, item := range c.Flags {
		fmt.Fprintf(&b, "flag\tflags\t%s\t%s\n", cell(item.Syntax), cell(item.Description))
	}
	return b.String()
}

// helpHTML is the help as a reference page: a Markdown article written from
// the catalog (a section per topic, each command's syntax, what it does in
// sentences, its options as a table), rendered by si's own document
// renderer, so it has the contents, the / search and the themes of every si
// page, in one self-contained file.
func helpHTML(c helpCatalog) string {
	d, err := deck.ParseSource("si-help.md", helpReference(c), deck.Meta{Type: "article"})
	if err != nil {
		return "<!doctype html><title>si help</title><pre>" + html.EscapeString(err.Error()) + "</pre>"
	}
	page := string(render.Document(d, render.Options{}).HTML)
	if i := strings.Index(page, `<nav class="si-doc-toc"`); i >= 0 { // the common topics up top stand in for a list of every command
		if j := strings.Index(page[i:], "</nav>"); j >= 0 {
			page = page[:i] + page[i+j+len("</nav>"):]
		}
	}
	return page
}

// helpCommon are the main features, linked first in every help view.
var helpCommon = []string{"build", "play", "serve", "studio", "check", "new", "view", "demo", "voice", "music", "meeting", "publish"}

// helpReference is the catalog as a Markdown reference article.
func helpReference(c helpCatalog) string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntitle: si command reference\nsubtitle: Every command and option of si %s\ntype: article\ntheme: wayfinding\n---\n\n# si command reference\n\n", c.Version)
	b.WriteString("Every command si knows, by topic, with what each option does. Press `/` to search.\n\n")
	if len(c.Topics) > 1 {
		b.WriteString("**Common topics:** ")
		n := 0
		for _, name := range helpCommon {
			for _, t := range c.Topics {
				if t.Name == name {
					if n > 0 {
						b.WriteString(" · ")
					}
					fmt.Fprintf(&b, "[%s](#%s)", helpTitle(name), name)
					n++
				}
			}
		}
		b.WriteString("\n\n")
	}
	cell := func(s string) string { return strings.ReplaceAll(helpEscape(s), "|", "\\|") }
	codeCell := func(s string) string { return "`" + strings.ReplaceAll(s, "|", "\\|") + "`" }
	for _, t := range c.Topics {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", helpTitle(t.Name), helpEscape(t.Summary))
		for _, it := range t.Commands {
			// a zero-width space after each | lets a long choice list (a|b|c…) wrap on a phone
			fmt.Fprintf(&b, "### %s\n\n```bash\n%s\n```\n\n", strings.ReplaceAll(helpEscape(helpShort(it.Syntax)), "|", "|\u200b"), it.Syntax)
			if d := helpProse(it.Description); d != "" {
				fmt.Fprintf(&b, "%s\n\n", helpEscape(d))
			}
			if len(it.Options) > 0 {
				b.WriteString("| Option | What it does |\n|---|---|\n")
				for _, o := range it.Options {
					fmt.Fprintf(&b, "| %s | %s |\n", codeCell(o.Syntax), cell(helpProse(o.Description)))
				}
				b.WriteString("\n")
			}
		}
	}
	if len(c.Flags) > 0 {
		b.WriteString("## Options for every command\n\n| Option | What it does |\n|---|---|\n")
		for _, f := range c.Flags {
			fmt.Fprintf(&b, "| %s | %s |\n", codeCell(f.Syntax), cell(helpProse(strings.ReplaceAll(f.Description, "\n", " "))))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// helpTitle is a topic's heading: "build" → "Build", "new-canvas" → "New canvas".
func helpTitle(name string) string {
	name = strings.ReplaceAll(name, "-", " ")
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// helpShort is a command's name for its heading: the syntax up to its first
// optional part ("si [build] <dir|file.md> [--output …]" → "si build <dir|file.md>").
func helpShort(syntax string) string {
	var out []string
	for _, f := range strings.Fields(syntax) {
		if f == "[build]" {
			out = append(out, "build")
			continue
		}
		if strings.HasPrefix(f, "[") || strings.HasPrefix(f, "(") || (strings.HasPrefix(f, "--") && len(out) > 1) {
			break // si --web, si --export … keep their first option: it is the command
		}
		out = append(out, f)
	}
	return strings.Join(out, " ")
}

// helpProse turns a help line's "a; b; c" clauses into sentences.
func helpProse(s string) string {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), ";"))
	if s == "" {
		return ""
	}
	depth, last := 0, 0
	var parts []string
	for i, r := range s {
		switch r {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ';':
			if depth == 0 {
				parts = append(parts, s[last:i])
				last = i + 1
			}
		}
	}
	parts = append(parts, s[last:])
	var out []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		if first, _, _ := strings.Cut(p, " "); p[0] >= 'a' && p[0] <= 'z' && !strings.ContainsAny(first, "/.:$-_=0123456789") {
			p = strings.ToUpper(p[:1]) + p[1:] // a sentence; never a path, a value or a name (linux/amd64, si.conf)
		}
		if !strings.HasSuffix(p, ".") && !strings.HasSuffix(p, "?") && !strings.HasSuffix(p, ")") {
			p += "."
		} else if strings.HasSuffix(p, ")") {
			p += "."
		}
		out = append(out, p)
	}
	return strings.Join(out, " ")
}

func runHelp(args []string, o *options, stdout, stderr io.Writer) int {
	if len(args) > 1 {
		return usageErr(stderr, "help takes one topic: si help [topic|topics|all]")
	}
	if o.pretty && o.format != "" {
		return usageErr(stderr, "help --pretty and --format cannot be combined")
	}
	switch o.format {
	case "", "json", "tab", "tsv", "html":
	default:
		return usageErr(stderr, "help --format is json, tab (or tsv), or html")
	}
	topic := ""
	if len(args) == 1 {
		topic = strings.ToLower(args[0])
	}
	c, ok := helpSelect(helpCatalogFromUsage(), topic)
	if !ok {
		return usageErr(stderr, fmt.Sprintf("unknown help topic %q; see si help topics", topic))
	}
	switch o.format {
	case "json":
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(c); err != nil {
			return fail(stderr, err)
		}
	case "tab", "tsv":
		io.WriteString(stdout, helpTab(c))
	case "html":
		io.WriteString(stdout, helpHTML(c))
	case "":
		if o.pretty {
			if !ui.Terminal(stdout) || !ui.Terminal(os.Stdin) {
				if topic == "" || topic == "all" {
					io.WriteString(stdout, usage)
				} else {
					io.WriteString(stdout, helpTopicText(c))
				}
				return exitOK
			}
			if err := tui.ViewMarkdown("si help", helpMarkdown(c), tui.ViewOptions{}); err != nil {
				return fail(stderr, err)
			}
			return exitOK
		}
		switch topic {
		case "":
			io.WriteString(stdout, helpIndex(c, false))
		case "topics":
			io.WriteString(stdout, helpIndex(c, true))
		case "all":
			io.WriteString(stdout, usage)
		default:
			io.WriteString(stdout, helpTopicText(c))
		}
	}
	return exitOK
}

// helpEscape keeps help text literal in Markdown: <name> stays visible and
// ~/.si is not struck through.
func helpEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, "*", `\*`, "_", `\_`, "~", `\~`, "<", `\<`, "[", `\[`, "`", "\\`", "#", `\#`).Replace(s)
}

// helpWrap breaks s into lines of at most n letters.
func helpWrap(s string, n int) []string {
	var out []string
	cur := ""
	for _, w := range strings.Fields(s) {
		if cur != "" && len(cur)+1+len(w) > n {
			out, cur = append(out, cur), ""
		}
		if cur == "" {
			cur = w
		} else {
			cur += " " + w
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
