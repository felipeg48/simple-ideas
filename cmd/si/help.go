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
		locs := helpInlineOption.FindAllStringSubmatchIndex(text, -1)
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
				for _, line := range helpWrap(strings.ReplaceAll(item.Description, "\n", " "), 76) {
					fmt.Fprintf(&b, "    %s\n", line)
				}
			}
			for _, o := range item.Options {
				fmt.Fprintf(&b, "      %s\n", o.Syntax)
				for _, line := range helpWrap(o.Description, 70) {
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
			fmt.Fprintf(&b, "### `%s`\n\n%s\n\n", item.Syntax, helpEscape(strings.ReplaceAll(item.Description, "\n", " ")))
			for _, o := range item.Options {
				fmt.Fprintf(&b, "- `%s`  %s\n", o.Syntax, helpEscape(o.Description))
			}
			if len(item.Options) > 0 {
				b.WriteString("\n")
			}
		}
	}
	if len(c.Flags) > 0 {
		b.WriteString("## flags\n\n")
		for _, item := range c.Flags {
			fmt.Fprintf(&b, "### `%s`\n\n%s\n\n", item.Syntax, helpEscape(strings.ReplaceAll(item.Description, "\n", " ")))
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

func helpHTML(c helpCatalog) string {
	var b strings.Builder
	esc := html.EscapeString
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>si help</title><style>` + helpCSS + `</style></head><body>`)
	b.WriteString(`<header><div class="brand"><b>si</b> help <span class="ver">` + esc(c.Version) + `</span></div><label class="search"><input id="q" type="search" placeholder="Search commands and options" autocomplete="off" spellcheck="false"><kbd>/</kbd></label><span id="count"></span></header><div class="wrap"><nav id="nav">`)
	for _, t := range c.Topics {
		n := len(t.Commands)
		for _, it := range t.Commands {
			n += len(it.Options)
		}
		fmt.Fprintf(&b, `<a href="#%s" data-topic="%s">%s<span>%d</span></a>`, esc(t.Name), esc(t.Name), esc(t.Name), n)
	}
	if len(c.Flags) > 0 {
		fmt.Fprintf(&b, `<a href="#flags" data-topic="flags">flags<span>%d</span></a>`, len(c.Flags))
	}
	b.WriteString(`</nav><main>`)
	card := func(it helpItem) {
		fmt.Fprintf(&b, `<article class="cmd"><div class="syn"><code class="t">%s</code><button class="copy" title="Copy" aria-label="Copy the command">⧉</button></div>`, esc(it.Syntax))
		if it.Description != "" {
			fmt.Fprintf(&b, `<p class="t">%s</p>`, esc(strings.ReplaceAll(it.Description, "\n", " ")))
		}
		if len(it.Options) > 0 {
			b.WriteString(`<table class="opts"><tbody>`)
			for _, o := range it.Options {
				fmt.Fprintf(&b, `<tr class="opt"><td><code class="t">%s</code></td><td class="t">%s</td></tr>`, esc(o.Syntax), esc(o.Description))
			}
			b.WriteString(`</tbody></table>`)
		}
		b.WriteString(`</article>`)
	}
	for _, t := range c.Topics {
		fmt.Fprintf(&b, `<section id="%s" data-topic="%s"><h2>%s</h2><p class="sum">%s</p>`, esc(t.Name), esc(t.Name), esc(t.Name), esc(t.Summary))
		for _, it := range t.Commands {
			card(it)
		}
		b.WriteString(`</section>`)
	}
	if len(c.Flags) > 0 {
		b.WriteString(`<section id="flags" data-topic="flags"><h2>flags</h2><p class="sum">Options every command takes.</p><article class="cmd"><table class="opts"><tbody>`)
		for _, f := range c.Flags {
			fmt.Fprintf(&b, `<tr class="opt"><td><code class="t">%s</code></td><td class="t">%s</td></tr>`, esc(f.Syntax), esc(strings.ReplaceAll(f.Description, "\n", " ")))
		}
		b.WriteString(`</tbody></table></article></section>`)
	}
	b.WriteString(`<p id="none" hidden>Nothing matches. Try a shorter word, or a flag like --pdf.</p></main></div><script>` + helpJS + `</script></body></html>`)
	return b.String()
}

const helpCSS = `:root{--bg:#f7f8fa;--card:#fff;--fg:#1b2430;--mute:#5d6878;--line:#e2e6ec;--acc:#5b4bdb;--acc2:#0f9d82;--code:#f1f2f7;--mark:#ffe58a;color-scheme:light}
@media(prefers-color-scheme:dark){:root{--bg:#0f1218;--card:#161b23;--fg:#e6eaf0;--mute:#97a1b0;--line:#262d38;--acc:#9d93ff;--acc2:#45d1b4;--code:#1d2430;--mark:#6b5a12;color-scheme:dark}}
*{box-sizing:border-box}[hidden]{display:none!important}body{margin:0;background:var(--bg);color:var(--fg);font:15px/1.55 Inter,system-ui,-apple-system,"Segoe UI",sans-serif}
header{position:sticky;top:0;z-index:2;display:flex;align-items:center;gap:1rem;padding:.8rem 1.2rem;background:color-mix(in srgb,var(--bg) 88%,transparent);backdrop-filter:blur(8px);border-bottom:1px solid var(--line)}
.brand{font-size:1.1rem;white-space:nowrap}.brand b{color:var(--acc)}.ver{color:var(--mute);font-size:.8rem;margin-left:.3rem}
.search{position:relative;flex:1;max-width:38rem}.search input{width:100%;padding:.6rem 2.4rem .6rem .9rem;border:1px solid var(--line);border-radius:.7rem;background:var(--card);color:var(--fg);font:inherit;outline:none}.search input:focus{border-color:var(--acc);box-shadow:0 0 0 3px color-mix(in srgb,var(--acc) 22%,transparent)}
.search kbd{position:absolute;right:.6rem;top:50%;transform:translateY(-50%);font:.75rem ui-monospace,Menlo,monospace;color:var(--mute);border:1px solid var(--line);border-radius:.3rem;padding:0 .35rem}#count{color:var(--mute);font-size:.85rem;white-space:nowrap}
.wrap{display:grid;grid-template-columns:13rem 1fr;gap:1.5rem;max-width:72rem;margin:auto;padding:1.2rem}
nav{position:sticky;top:4.6rem;align-self:start;display:flex;flex-direction:column;gap:.15rem;max-height:calc(100vh - 6rem);overflow:auto}
nav a{display:flex;justify-content:space-between;padding:.35rem .6rem;border-radius:.45rem;color:var(--fg);text-decoration:none}nav a:hover{background:var(--code)}nav a span{color:var(--mute);font-size:.8rem}nav a.off{opacity:.35}
section{margin-bottom:2rem;scroll-margin-top:5rem}h2{margin:.2rem 0 .1rem;font-size:1.35rem;text-transform:capitalize}.sum{margin:0 0 .8rem;color:var(--mute)}
.cmd{background:var(--card);border:1px solid var(--line);border-radius:.8rem;padding:.9rem 1rem;margin:.7rem 0}
.syn{display:flex;gap:.5rem;align-items:flex-start}.syn code{flex:1;font:600 .9rem/1.5 ui-monospace,"SF Mono",Menlo,monospace;color:var(--acc);overflow-wrap:anywhere}
.copy{border:0;background:none;color:var(--mute);cursor:pointer;font-size:1rem}.copy:hover{color:var(--acc)}.cmd>p{margin:.5rem 0 0}
.opts{width:100%;border-collapse:collapse;margin-top:.7rem;font-size:.92rem}.opts td{border-top:1px solid var(--line);padding:.45rem .4rem;vertical-align:top}
.opts td:first-child{width:34%}.opts code{font:.85rem ui-monospace,"SF Mono",Menlo,monospace;color:var(--acc2);background:var(--code);padding:.1rem .35rem;border-radius:.3rem;overflow-wrap:break-word}
mark{background:var(--mark);color:inherit;border-radius:.2rem;padding:0 .1rem}#none{color:var(--mute)}
@media(max-width:760px){.wrap{grid-template-columns:1fr;padding:.8rem}nav{position:sticky;top:6.2rem;z-index:1;flex-direction:row;overflow-x:auto;max-height:none;padding-bottom:.3rem;background:var(--bg)}nav a{flex:none;gap:.4rem;background:var(--code)}header{flex-wrap:wrap}.opts td:first-child{width:auto;white-space:normal}.opts tr{display:grid}.opts td+td{border-top:0;padding-top:0}}`

const helpJS = `const q=document.getElementById('q'),count=document.getElementById('count'),none=document.getElementById('none');
const ts=[...document.querySelectorAll('.t')];ts.forEach(e=>e.dataset.raw=e.textContent);
const esc=s=>s.replace(/[&<>]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;'}[c]));
function run(){const v=q.value.trim().toLowerCase();let shown=0;const re=v?new RegExp(v.replace(/[.*+?^${}()|[\]\\]/g,'\\$&'),'gi'):null;
ts.forEach(e=>{e.innerHTML=re?esc(e.dataset.raw).replace(new RegExp(esc(v).replace(/[.*+?^${}()|[\]\\]/g,'\\$&'),'gi'),m=>'<mark>'+m+'</mark>'):esc(e.dataset.raw)});
document.querySelectorAll('section').forEach(s=>{const head=v&&(s.dataset.topic.includes(v));let any=false;
s.querySelectorAll('.cmd').forEach(c=>{const own=!v||head||[...c.querySelectorAll(':scope>.syn .t,:scope>p.t')].some(e=>e.dataset.raw.toLowerCase().includes(v));let rows=0;
c.querySelectorAll('tr.opt').forEach(r=>{const m=!v||own||r.textContent.toLowerCase().includes(v);r.hidden=!m;if(m)rows++});
const show=own||rows>0;c.hidden=!show;if(show){any=true;shown+=v?Math.max(1,own?1:rows):1}});
s.hidden=!any;const a=document.querySelector('nav a[data-topic="'+s.dataset.topic+'"]');if(a)a.classList.toggle('off',!any)});
count.textContent=v?shown+' match'+(shown===1?'':'es'):'';none.hidden=!v||shown>0}
q.addEventListener('input',run);
addEventListener('keydown',e=>{if(e.key==='/'&&document.activeElement!==q){e.preventDefault();q.focus();q.select()}else if(e.key==='Escape'){q.value='';run();q.blur()}else if(e.key==='Enter'&&document.activeElement===q){const f=document.querySelector('.cmd:not([hidden])');if(f)f.scrollIntoView({block:'center'})}});
document.querySelectorAll('.copy').forEach(b=>b.addEventListener('click',()=>{const t=b.parentElement.querySelector('code').dataset.raw;navigator.clipboard&&navigator.clipboard.writeText(t).then(()=>{b.textContent='✓';setTimeout(()=>b.textContent='⧉',1200)})}));
if(location.hash.length>1&&!document.getElementById(location.hash.slice(1))){q.value=decodeURIComponent(location.hash.slice(1));run()}`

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
