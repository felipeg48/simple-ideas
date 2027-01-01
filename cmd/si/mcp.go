package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/felipeg48/simple-ideas/docs"
	"github.com/felipeg48/simple-ideas/internal/cdp"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/diagram"
	"github.com/felipeg48/simple-ideas/internal/docsite"
	"github.com/felipeg48/simple-ideas/internal/mcp"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/tui"
)

// runMCP is `si mcp [dir]`: an MCP server on stdio for AI agents, with tools
// that check, explain, start, build, picture and QR-code si documents in dir
// (default: the current folder). Paths outside dir are refused.
func runMCP(rest []string, stdout, stderr io.Writer) int {
	dir := "."
	if len(rest) > 0 {
		dir = rest[0]
	}
	root, err := filepath.Abs(dir)
	if err == nil {
		_, err = os.Stat(root)
	}
	if err != nil {
		fmt.Fprintf(stderr, "si mcp: %v\n", err)
		return exitUsage
	}
	s := &mcp.Server{Name: "si", Version: version, Tools: mcpTools(root), Instructions: mcpInstructions}
	// preview bundles (and review sessions) end with the process
	defer removeNativeBundles()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)
	go func() {
		if _, ok := <-stop; ok {
			nativeClosing.Store(true) // a render still running makes no new private folder
			removeNativeBundles()
			stopNativeReviews()
			os.Exit(exitOK)
		}
	}()
	defer stopNativeReviews() // stdin closed: every review link stops, its snapshot goes
	if err := s.Serve(os.Stdin, stdout); err != nil {
		fmt.Fprintf(stderr, "si mcp: %v\n", err)
		return exitProblems
	}
	return exitOK
}

const mcpInstructions = "si turns Markdown into slide decks (with a teleprompter script in Notes:), articles, guides, books, mind maps and code shows. " +
	"Work in a loop: write the Markdown, call si_check and fix every problem, call si_screenshot to see the result, and only then report it done. " +
	"Look syntax up with si_rules instead of guessing. Notes: is what the speaker says to the room, word for word; Points: is the speaker's own list. " +
	"A theme is a .css file of --si-* tokens: si_theme_spec for the tokens, si_theme_write, si_theme_check (fix every contrast pair), si_theme_preview light and dark. " +
	"Call si_install for ways to run si, including its versioned container image."

// mcpMu runs one si command at a time (the CLI keeps a few package
// settings): a command holds it for writing; native renders, which set the
// same settings the same way, hold it for reading, side by side
// (nativeShared).
var mcpMu sync.RWMutex

func mcpTools(root string) []mcp.Tool {
	// in resolves a path the agent gave, inside root only
	in := func(p string) (string, error) {
		if p == "" {
			p = "."
		}
		abs := p
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(root, p)
		}
		abs = filepath.Clean(abs)
		if rel, err := filepath.Rel(root, abs); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("%s is outside the folder si mcp serves (%s)", p, root)
		}
		return abs, nil
	}
	si := func(args ...string) (string, int) {
		mcpMu.Lock()
		defer mcpMu.Unlock()
		var out bytes.Buffer
		code := run(args, &out, &out)
		return strings.TrimSpace(out.String()), code
	}
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	obj := func(req []string, props map[string]any) map[string]any {
		o := map[string]any{"type": "object", "properties": props}
		if len(req) > 0 { // "required" must be an array or absent, never null
			o["required"] = req
		}
		return o
	}
	relTo := func(p string) string {
		if r, err := filepath.Rel(root, p); err == nil {
			return filepath.ToSlash(r)
		}
		return p
	}
	problemRE := regexp.MustCompile(`^(.+?):(\d+): (.+)$`)
	return append([]mcp.Tool{
		{Name: "si_install", Title: "Run or install si", ReadOnly: true,
			Description: "Ways to run this version of si, including its general-purpose Docker image (Studio by default, or check and build), plus the Install page for native packages. The image is different from si dist --container, which packages one project.",
			Input:       obj(nil, map[string]any{}),
			Call: func(json.RawMessage) (mcp.Result, error) {
				image := "ghcr.io/felipeg48/si:v" + version
				studio := `docker run --rm -p 8734:7070 -v "$PWD:/workspace" ` + image
				check := `docker run --rm -v "$PWD:/workspace" ` + image + ` check /workspace`
				build := `docker run --rm -v "$PWD:/workspace" ` + image + ` build /workspace -o /workspace/html`
				return mcp.Result{Text: "Studio (command-click its printed open link):\n" + studio +
					"\n\nCheck:\n" + check + "\n\nBuild:\n" + build +
					"\n\nDocker's short -p publishes on all host interfaces. Use -p 127.0.0.1:8734:7070 for this machine only. " +
					"The image has no Chrome or ffmpeg. Native packages: https://simple-ideas.org/download.html",
					Structured: map[string]any{"version": version, "image": image, "studio": studio, "check": check, "build": build,
						"install_url": "https://simple-ideas.org/download.html"}}, nil
			}},
		{Name: "si_check", Title: "Check si documents", ReadOnly: true,
			Description: "Validate a deck, document or folder like `si check`: front matter, directives, layouts, files, includes, links, Notes: [CLICK] cues. Returns every problem with its file and line; fix them all before you finish.",
			Input:       obj([]string{"path"}, map[string]any{"path": str("a .md file or a folder, relative to the served folder")}),
			Call: func(raw json.RawMessage) (mcp.Result, error) {
				var a struct{ Path string }
				json.Unmarshal(raw, &a)
				p, err := in(a.Path)
				if err != nil {
					return mcp.Result{}, err
				}
				out, code := si("check", p)
				problems := []map[string]any{}
				for _, l := range strings.Split(out, "\n") {
					if m := problemRE.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
						n, _ := strconv.Atoi(m[2])
						problems = append(problems, map[string]any{"file": relTo(m[1]), "line": n, "message": m[3]})
					}
				}
				return mcp.Result{Text: out, Structured: map[string]any{"ok": code == exitOK, "problems": problems}}, nil
			}},
		{Name: "si_rules", Title: "Look up the si format", ReadOnly: true,
			Description: "The si Markdown format, one section at a time. No arguments: the list of sections. section: a number (\"13\") or a word from its title. query: the sections that mention it (e.g. \"qr\", \"two-col\", \"Notes:\").",
			Input:       obj(nil, map[string]any{"section": str("section number or title word"), "query": str("text to search the rules for")}),
			Call: func(raw json.RawMessage) (mcp.Result, error) {
				var a struct{ Section, Query string }
				json.Unmarshal(raw, &a)
				_, secs := docsite.Split(docs.Rules)
				if a.Section == "" && a.Query == "" {
					var b strings.Builder
					for _, s := range secs {
						fmt.Fprintf(&b, "%s. %s\n", s.N, s.Title)
					}
					return mcp.Result{Text: b.String()}, nil
				}
				var b strings.Builder
				n := 0
				for _, s := range secs {
					hit := a.Section != "" && (s.N == a.Section || strings.Contains(strings.ToLower(s.Title), strings.ToLower(a.Section)))
					hit = hit || a.Query != "" && strings.Contains(strings.ToLower(s.Body), strings.ToLower(a.Query))
					if hit && n < 3 {
						fmt.Fprintf(&b, "# %s. %s\n\n%s\n\n", s.N, s.Title, strings.TrimSpace(s.Body))
						n++
					}
				}
				if n == 0 {
					return mcp.Result{}, fmt.Errorf("no section matches; call si_rules with no arguments for the list")
				}
				return mcp.Result{Text: b.String()}, nil
			}},
		{Name: "si_new", Title: "Start a document",
			Description: "Create a small starter of a kind, to edit: deck, article, guide, book, site, page, lab, demo, mindmap, mindmap3d, codeshow, timeline, infographic, architecture, design, status or flashcard. A guide, book or site is a folder; the rest a .md file.",
			Input:       obj([]string{"name", "type"}, map[string]any{"name": str("file or folder name, relative to the served folder"), "type": str("deck, article, guide, book, site, page, lab, demo, mindmap, mindmap3d, codeshow, timeline, infographic, architecture, design, status or flashcard")}),
			Call: func(raw json.RawMessage) (mcp.Result, error) {
				var a struct{ Name, Type string }
				json.Unmarshal(raw, &a)
				p, err := in(a.Name)
				if err != nil {
					return mcp.Result{}, err
				}
				out, code := si("new", p, "--type", a.Type)
				if code != exitOK {
					return mcp.Result{}, fmt.Errorf("%s", out)
				}
				return mcp.Result{Text: out}, nil
			}},
		{Name: "si_build", Title: "Build HTML",
			Description: "Build self-contained HTML (one file per deck or page, plus an index) like `si build`; pdf also renders each deck to a PDF (needs Chrome). Incremental: only what changed is built again; force builds everything.",
			Input: obj([]string{"path"}, map[string]any{"path": str("a .md file or a folder"), "output": str("output folder (default: html)"),
				"pdf":   map[string]any{"type": "boolean", "description": "also write PDFs"},
				"zip":   map[string]any{"type": "boolean", "description": "also write the output folder as <name>.zip beside it"},
				"force": map[string]any{"type": "boolean", "description": "build everything again, not only what changed"}}),
			Call: func(raw json.RawMessage) (mcp.Result, error) {
				var a struct {
					Path, Output    string
					PDF, Zip, Force bool
				}
				json.Unmarshal(raw, &a)
				p, err := in(a.Path)
				if err != nil {
					return mcp.Result{}, err
				}
				if a.Output == "" {
					a.Output = "html"
				}
				o, err := in(a.Output)
				if err != nil {
					return mcp.Result{}, err
				}
				args := []string{"build", p, "-o", o}
				for f, on := range map[string]bool{"--pdf": a.PDF, "--zip": a.Zip, "--force": a.Force} {
					if on {
						args = append(args, f)
					}
				}
				out, code := si(args...)
				if code != exitOK {
					return mcp.Result{}, fmt.Errorf("%s", out)
				}
				return mcp.Result{Text: out}, nil
			}},
		{Name: "si_dist", Title: "Make the distribution",
			Description: "Like `si dist`: build into dist/ with every deck voiced for auto-play; zip also writes dist-zip/<name>.zip; container also writes dist-container/ (a Containerfile, the site, a Linux si) and builds an image with Apple container, Docker, Podman or nerdctl (files_only: the folder, no image); lab makes a lab image (Ubuntu, a shell, Run buttons and checks for one learner). Incremental.",
			Input: obj([]string{"path"}, map[string]any{"path": str("a .md file or a folder"), "output": str("output folder (default: dist)"),
				"voice":      str("the auto-play voice, engine:name (kokoro:af_heart, clone:<name>, system); default the deck's"),
				"zip":        map[string]any{"type": "boolean", "description": "also write dist-zip/<name>.zip"},
				"container":  map[string]any{"type": "boolean", "description": "also make a container image"},
				"files_only": map[string]any{"type": "boolean", "description": "with container: write dist-container/ only, build no image"},
				"lab":        map[string]any{"type": "boolean", "description": "with container: a lab image (a shell, Run, checks)"},
				"tag":        str("with container: the image name (default si/<name>)")}),
			Call: func(raw json.RawMessage) (mcp.Result, error) {
				var a struct {
					Path, Output, Voice, Tag              string
					Zip, Container, FilesOnly, Lab, Force bool
				}
				var named struct {
					FilesOnly bool `json:"files_only"`
				}
				json.Unmarshal(raw, &a)
				json.Unmarshal(raw, &named)
				p, err := in(a.Path)
				if err != nil {
					return mcp.Result{}, err
				}
				if a.Output == "" {
					a.Output = "dist"
				}
				o, err := in(a.Output)
				if err != nil {
					return mcp.Result{}, err
				}
				args := []string{"dist", p, "-o", o}
				if a.Voice != "" {
					args = append(args, "--voice", a.Voice)
				}
				if a.Tag != "" {
					args = append(args, "--tag", a.Tag)
				}
				for f, on := range map[string]bool{"--zip": a.Zip, "--container": a.Container, "--files-only": named.FilesOnly, "--lab": a.Lab} {
					if on {
						args = append(args, f)
					}
				}
				out, code := si(args...)
				if code != exitOK {
					return mcp.Result{}, fmt.Errorf("%s", out)
				}
				return mcp.Result{Text: out}, nil
			}},
		{Name: "si_qr", Title: "Make a QR code file",
			Description: "Write a QR code for a link or text as png, jpg, svg and/or pdf (like `si qr`). On a slide, write <!-- qr: https://… · caption=… --> instead.",
			Input: obj([]string{"text", "output"}, map[string]any{"text": str("the link or text"), "output": str("file name; its extension picks the format"),
				"formats": str("comma list: png,jpg,svg,pdf"), "logo": str("a PNG/JPEG (or SVG for svg output) for the middle"), "style": str("square or dots")}),
			Call: func(raw json.RawMessage) (mcp.Result, error) {
				var a struct{ Text, Output, Formats, Logo, Style string }
				json.Unmarshal(raw, &a)
				o, err := in(a.Output)
				if err != nil {
					return mcp.Result{}, err
				}
				args := []string{"qr", a.Text, "-o", o}
				if a.Formats != "" {
					args = append(args, "--type", a.Formats)
				}
				if a.Logo != "" {
					l, err := in(a.Logo)
					if err != nil {
						return mcp.Result{}, err
					}
					args = append(args, "--logo", l)
				}
				if a.Style != "" {
					args = append(args, "--style", a.Style)
				}
				out, code := si(args...)
				if code != exitOK {
					return mcp.Result{}, fmt.Errorf("%s", out)
				}
				return mcp.Result{Text: out}, nil
			}},
		{Name: "si_screenshot", Title: "See a slide or page", ReadOnly: true,
			Description: "Build a deck or document and return a picture of it (headless Chrome): a slide by number (\"5\", or \"5.2\" for its second build step), at a screen size, light or dark. Look at it: a deck that passes si_check can still look wrong.",
			Input: obj([]string{"path"}, map[string]any{"path": str("the .md file"), "slide": str("slide number, e.g. 3 or 3.2 (decks)"),
				"width": map[string]any{"type": "integer", "description": "default 1280"}, "height": map[string]any{"type": "integer", "description": "default 720"},
				"dark": map[string]any{"type": "boolean"}}),
			Call: func(raw json.RawMessage) (mcp.Result, error) {
				var a struct {
					Path, Slide   string
					Width, Height int
					Dark          bool
				}
				json.Unmarshal(raw, &a)
				p, err := in(a.Path)
				if err != nil {
					return mcp.Result{}, err
				}
				tmp, err := os.MkdirTemp("", "si-mcp-shot-")
				if err != nil {
					return mcp.Result{}, err
				}
				defer os.RemoveAll(tmp)
				if out, code := si("build", p, "-o", tmp); code != exitOK {
					return mcp.Result{}, fmt.Errorf("%s", out)
				}
				page := filepath.Join(tmp, strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))+".html")
				w, h := max(a.Width, 0), max(a.Height, 0)
				if w == 0 {
					w = 1280
				}
				if h == 0 {
					h = 720
				}
				img, err := chromeShot(page, a.Slide, w, h, a.Dark)
				if err != nil {
					return mcp.Result{}, err
				}
				return mcp.Result{Text: fmt.Sprintf("%s%s at %dx%d", relTo(p), map[bool]string{true: " #" + a.Slide, false: ""}[a.Slide != ""], w, h),
					Images: []mcp.Image{{MIME: "image/png", Data: base64.StdEncoding.EncodeToString(img)}}}, nil
			}},
		mcpDiagramTool(in),
	}, append(mcpThemeTools(in, si, relTo), append(nativeTools(root), nativeReviewTool())...)...)
}

// mcpDiagramTool is si_diagram: one diagram fence (given, or the Nth in a
// file) checked as si check does, drawn as an SVG and as terminal text.
func mcpDiagramTool(in func(string) (string, error)) mcp.Tool {
	return mcp.Tool{Name: "si_diagram", Title: "Check and draw a diagram", ReadOnly: true,
		Description: "Check one diagram fence (```flowchart, ```activity, ```class, ```sequence, ```state, ```usecase, ```er, ```kanban, ```gantt, ```cfd, ```burndown, ```cycle-time, ```throughput, ```wbs, ```storymap) the way `si check` does and draw it: the problems, a standalone SVG as si draws it (last state by default, or first), and the same diagram as terminal text. Pass the fence itself, or a file path and which diagram fence in it (index, from 1).",
		Input: map[string]any{"type": "object", "properties": map[string]any{
			"fence": map[string]any{"type": "string", "description": "the whole fence: ```kind options, its lines, ```"},
			"path":  map[string]any{"type": "string", "description": "a .md file holding the fence, relative to the served folder (instead of fence)"},
			"index": map[string]any{"type": "integer", "description": "with path: the Nth diagram fence in the file, from 1 (default 1)"},
			"state": map[string]any{"type": "string", "enum": []string{"first", "last"}, "description": "the state to draw: before any step (first) or after every step (last, default)"},
			"theme": map[string]any{"type": "string", "description": "a built-in theme for the SVG's colours (default studio)"},
			"dark":  map[string]any{"type": "boolean", "description": "the theme's dark colours"},
			"width": map[string]any{"type": "integer", "description": "columns for the terminal drawing (default 100)"},
		}},
		Call: func(raw json.RawMessage) (mcp.Result, error) {
			var a struct {
				Fence, Path, State, Theme string
				Index, Width              int
				Dark                      bool
			}
			json.Unmarshal(raw, &a)
			src, where := a.Fence, "fence"
			if a.Path != "" {
				p, err := in(a.Path)
				if err != nil {
					return mcp.Result{}, err
				}
				b, err := os.ReadFile(p)
				if err != nil {
					return mcp.Result{}, err
				}
				src, where = string(b), a.Path
			}
			fs := diagram.Fences(src)
			n := max(a.Index, 1)
			if a.Path == "" {
				n = 1
			}
			if len(fs) < n {
				return mcp.Result{}, fmt.Errorf("%s has %d diagram fence(s); a diagram fence starts with ```kind (%s)", where, len(fs), strings.Join(deck.DiagramKinds, ", "))
			}
			f := fs[n-1]
			info := strings.TrimLeft(strings.TrimSpace(f.Info), "`~")
			svg, d, probs := render.DiagramSVG(f.Lang, info, f.Body, a.Theme, a.State != "first", a.Dark)
			w := a.Width
			if w < 24 || w > 400 {
				w = 100
			}
			text := tui.DiagramText(f.Lang, render.FenceOptions(info), f.Body, w)
			var b strings.Builder
			fmt.Fprintf(&b, "%s diagram, %d step(s), fence at line %d of %s\n", f.Lang, len(d.Steps), f.Start+1, where)
			if len(probs) == 0 {
				b.WriteString("No problems.\n")
			}
			for _, p := range probs {
				b.WriteString("problem: " + p + "\n")
			}
			b.WriteString("\n" + text + "\n" + svg)
			if probs == nil {
				probs = []string{}
			}
			steps := d.Steps
			if steps == nil {
				steps = []string{}
			}
			return mcp.Result{Text: b.String(), Structured: map[string]any{"ok": len(probs) == 0, "kind": f.Lang, "line": f.Start + 1,
				"problems": probs, "steps": steps, "facts": d.Facts, "svg": svg, "text": text}}, nil
		}}
}

// chromeShot is a PNG of a built page (a slide by number for a deck) in
// headless Chrome, light or dark.
func chromeShot(page, slide string, w, h int, dark bool) ([]byte, error) {
	chrome := findChrome()
	if chrome == "" {
		return nil, fmt.Errorf("no Chrome or Chromium found for screenshots")
	}
	if _, err := os.Stat(page); err != nil {
		return nil, fmt.Errorf("built no %s", filepath.Base(page))
	}
	url := fileURL(page)
	if slide != "" {
		url += "#" + slide
	}
	png := filepath.Join(filepath.Dir(page), "shot.png")
	args := []string{"--headless=new", "--use-mock-keychain", "--password-store=basic", "--disable-gpu", "--hide-scrollbars", atRest, "--screenshot=" + png, fmt.Sprintf("--window-size=%d,%d", w, h), "--virtual-time-budget=3000"}
	if dark {
		args = append(args, "--force-dark-mode", "--blink-settings=preferredColorScheme=0")
	}
	if b, err := cdp.Run(chromeWait, chrome, append(args, url)...); err != nil {
		return nil, fmt.Errorf("chrome: %v: %s", err, b)
	}
	return os.ReadFile(png)
}
