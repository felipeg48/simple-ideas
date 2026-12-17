package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/tui"
	"github.com/felipeg48/simple-ideas/internal/ui"
)

// The existing full help is the source of every view. Keeping the catalog
// derived from it prevents the interactive and machine views from drifting.
type helpItem struct {
	Syntax      string `json:"syntax"`
	Description string `json:"description"`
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
	"play":    "Present with live reload, terminal controls and a teleprompter.",
	"serve":   "Serve decks and documents for readers.",
	"build":   "Build HTML, PDFs, audiobooks and other exports.",
	"studio":  "Edit and preview in the browser or terminal.",
	"dist":    "Package a finished build for distribution.",
	"meeting": "Record, transcribe and review meeting notes.",
	"voice":   "Install, try and select narration voices.",
	"demo":    "Test and film scripted web demos.",
	"publish": "Publish documents, courses and videos.",
	"view":    "Read files in the terminal.",
	"check":   "Validate source files and their assets.",
	"new":     "Start a document or project.",
	"help":    "Browse help by topic or export it.",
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
	flush := func() {
		if current == nil {
			return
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
			description = append(description, strings.TrimSpace(line))
		}
	}
	flush()
	return c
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
	var b strings.Builder
	b.WriteString("si help — find what you need\n\n")
	names := []string{"build", "play", "serve", "studio", "check", "new", "view", "demo", "voice", "meeting", "publish"}
	if all {
		names = nil
		for _, t := range c.Topics {
			names = append(names, t.Name)
		}
	}
	for _, name := range names {
		for _, t := range c.Topics {
			if t.Name == name {
				fmt.Fprintf(&b, "  %-12s %s\n", name, t.Summary)
				break
			}
		}
	}
	b.WriteString("\nsi help <topic>  focused help · si help topics  all topics\n")
	b.WriteString("si help --pretty  searchable viewer · si help all  full reference\n")
	b.WriteString("si help --format json|tab|html  export help\n")
	return b.String()
}

func helpTopicText(c helpCatalog) string {
	var b strings.Builder
	for _, t := range c.Topics {
		fmt.Fprintf(&b, "%s — %s\n\n", t.Name, t.Summary)
		for _, item := range t.Commands {
			fmt.Fprintf(&b, "  %s\n", item.Syntax)
			if item.Description != "" {
				for _, line := range strings.Split(item.Description, "\n") {
					fmt.Fprintf(&b, "    %s\n", line)
				}
			}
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
		b.WriteString("Common topics: ")
		for i, name := range []string{"build", "play", "serve", "studio", "check", "new", "view", "demo", "voice", "meeting", "publish"} {
			if i > 0 {
				b.WriteString(" · ")
			}
			fmt.Fprintf(&b, "[%s](#%s)", name, name)
		}
		b.WriteString("\n\nSearch to find every other topic and option.\n\n")
	}
	for _, t := range c.Topics {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", t.Name, t.Summary)
		for _, item := range t.Commands {
			fmt.Fprintf(&b, "### `%s`\n\n%s\n\n", item.Syntax, strings.ReplaceAll(item.Description, "\n", " "))
		}
	}
	if len(c.Flags) > 0 {
		b.WriteString("## flags\n\n")
		for _, item := range c.Flags {
			fmt.Fprintf(&b, "### `%s`\n\n%s\n\n", item.Syntax, strings.ReplaceAll(item.Description, "\n", " "))
		}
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
		}
	}
	for _, item := range c.Flags {
		fmt.Fprintf(&b, "flag\tflags\t%s\t%s\n", cell(item.Syntax), cell(item.Description))
	}
	return b.String()
}

func helpHTML(c helpCatalog) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"en\"><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>si help</title>")
	b.WriteString(`<style>body{font:1rem/1.55 system-ui,sans-serif;max-width:78ch;margin:auto;padding:1rem;color:#1d2732;background:#fafbfc}input{box-sizing:border-box;width:100%;padding:.7em;font:inherit}section{border-top:1px solid #cbd5df;margin-top:2rem}article{margin:1.2rem 0}code{overflow-wrap:anywhere}h1,h2{line-height:1.2}@media(prefers-color-scheme:dark){body{background:#141b22;color:#e5edf4}section{border-color:#4b5865}}</style>`)
	b.WriteString("<main><h1>si help</h1><p>Version " + html.EscapeString(c.Version) + "</p><label>Search<input id=\"search\" type=\"search\" placeholder=\"Find a command or option\"></label>")
	for _, t := range c.Topics {
		fmt.Fprintf(&b, "<section><h2>%s</h2><p>%s</p>", html.EscapeString(t.Name), html.EscapeString(t.Summary))
		for _, item := range t.Commands {
			fmt.Fprintf(&b, "<article><h3><code>%s</code></h3><p>%s</p></article>", html.EscapeString(item.Syntax), html.EscapeString(strings.ReplaceAll(item.Description, "\n", " ")))
		}
		b.WriteString("</section>")
	}
	if len(c.Flags) > 0 {
		b.WriteString("<section><h2>flags</h2>")
		for _, item := range c.Flags {
			fmt.Fprintf(&b, "<article><h3><code>%s</code></h3><p>%s</p></article>", html.EscapeString(item.Syntax), html.EscapeString(strings.ReplaceAll(item.Description, "\n", " ")))
		}
		b.WriteString("</section>")
	}
	b.WriteString(`</main><script>const search=document.getElementById('search');search.addEventListener('input',()=>{const q=search.value.toLowerCase();document.querySelectorAll('section').forEach(s=>{const head=s.querySelector('h2').textContent.toLowerCase().includes(q);let any=false;s.querySelectorAll('article').forEach(a=>{const show=head||a.textContent.toLowerCase().includes(q);a.hidden=!show;any ||=show});s.hidden=!!q&&!any})})</script></html>`)
	return b.String()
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
