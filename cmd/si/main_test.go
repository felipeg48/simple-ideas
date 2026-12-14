package main

import (
	"bytes"
	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/config"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseArgsGNUStyle(t *testing.T) {
	tests := []struct {
		argv   []string
		args   string
		output string
		css    string
	}{
		{[]string{"--css", "css/", "--output", "html/", "md/"}, "md/", "html/", "css/"},
		{[]string{"md/", "-o", "html/"}, "md/", "html/", ""},
		{[]string{"build", "md/", "--output=out", "--css", "a.css", "--css", "b/"}, "build md/", "out", "a.css,b/"},
		{[]string{"play", "--open", "decks", "--addr", ":0"}, "play decks", "", ""},
	}
	for _, tc := range tests {
		o, err := parseArgs(tc.argv, os.Stderr)
		if err != nil {
			t.Fatalf("%v: %v", tc.argv, err)
		}
		if strings.Join(o.args, " ") != tc.args || o.output != tc.output || o.css.String() != tc.css {
			t.Errorf("%v: args=%q output=%q css=%q", tc.argv, o.args, o.output, o.css.String())
		}
	}
}

func TestRunBuildCheckExport(t *testing.T) {
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	examples := filepath.Join("..", "..", "examples")
	if code := run([]string{"--css", filepath.Join(examples, "css"), "--output", out, examples}, &stdout, &stderr); code != 0 {
		t.Fatalf("build exit %d: %s", code, stderr.String())
	}
	for _, f := range []string{"index.html", "showcase.html", "appendix.html"} {
		raw, err := os.ReadFile(filepath.Join(out, f))
		if err != nil {
			t.Fatal(err)
		}
		if f == "showcase.html" && !strings.Contains(string(raw), "Harbor") {
			t.Error("--css stylesheet not inlined")
		}
	}
	stdout.Reset()
	if code := run([]string{"check", examples}, &stdout, &stderr); code != 0 {
		t.Fatalf("check exit %d: %s", code, stderr.String())
	}
	stdout.Reset()
	if code := run([]string{"--export", "css-rules"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "--si-accent:") {
		t.Errorf("export css-rules: %d %.200s", code, stdout.String())
	}
	stdout.Reset()
	if code := run([]string{"rules"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "# ") {
		t.Error("rules prints RULES.md")
	}
	ex := filepath.Join(t.TempDir(), "talk")
	if code := run([]string{"new", ex}, &stdout, &stderr); code != 0 {
		t.Fatalf("new: %s", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(ex, "talk.md")); err != nil {
		t.Error("new writes <name>/<name>.md")
	}
	if code := run([]string{"check", ex}, &stdout, &stderr); code != 0 {
		t.Errorf("a new deck checks clean: %s", stderr.String())
	}
}

func TestCheckFails(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "bad.md"), []byte("## no title\n\n<!-- wobble -->\n![x](missing.png)\n"), 0o644)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", dir}, &stdout, &stderr); code != exitProblems {
		t.Fatalf("check exit %d, want %d", code, exitProblems)
	}
	for _, want := range []string{"missing title", `unknown directive "wobble"`, "missing file: missing.png"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("check output lacks %q:\n%s", want, stderr.String())
		}
	}
}

func TestUsageErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	for _, argv := range [][]string{{}, {"nonexistent-path-xyz"}, {"--export", "nope"}, {"--bogus"}} {
		if code := run(argv, &stdout, &stderr); code != exitUsage {
			t.Errorf("%v: exit %d, want %d", argv, code, exitUsage)
		}
	}
}

func TestWebRefusesNonLoopback(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"--web", "--addr", "0.0.0.0:0", "--no-open", "."}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "loopback-only") {
		t.Fatalf("code %d: %s", code, errb.String())
	}
}

func TestWebFlagParses(t *testing.T) {
	o, err := parseArgs([]string{"--web", "decks"}, os.Stderr)
	if err != nil || !o.web || strings.Join(o.args, " ") != "decks" {
		t.Fatalf("%v %+v", err, o)
	}
}

const labMD = "---\ntype: lab\ntitle: Quorum Lab\n---\n\n# Quorum Lab\n\n## One\n\ntext\n\n```\n## not a section\n```\n\n## Two\n\n> [!NOTE]\n> hi\n"

func TestBuildWritesLab(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(dir, "talk.md"), []byte("# Talk\n\nhello\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "lab.md"), []byte(labMD), 0o644)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"build", "-o", out, dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "lab  2 sections") {
		t.Errorf("summary lacks lab line:\n%s", stdout.String())
	}
	idx, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"lab.html", "talk.html", `data-kind="lab"`, "2 sections"} {
		if !strings.Contains(string(idx), want) {
			t.Errorf("index lacks %q", want)
		}
	}
}

func TestBuildLinksLabs(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(dir, "talk.md"), []byte("# Talk\n\nhello\n"), 0o644)
	for _, n := range []string{"lab-1", "lab-2", "lab-3"} {
		os.WriteFile(filepath.Join(dir, n+".md"), []byte("---\ntype: lab\ntitle: T "+n+"\n---\n\n## One\n"), 0o644)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"build", "-o", out, dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	read := func(n string) string { b, _ := os.ReadFile(filepath.Join(out, n)); return string(b) }
	first, mid, last := read("lab-1.html"), read("lab-2.html"), read("lab-3.html")
	if strings.Contains(first, `rel="prev" href`) || !strings.Contains(first, `rel="next" href="lab-2.html"`) {
		t.Error("first lab: want only a next link to lab-2")
	}
	if !strings.Contains(mid, `rel="prev" href="lab-1.html"`) || !strings.Contains(mid, `rel="next" href="lab-3.html"`) || !strings.Contains(mid, "T lab-3") {
		t.Error("middle lab: want prev lab-1 and next lab-3 with its title")
	}
	if strings.Contains(last, `rel="next" href`) || strings.Contains(read("talk.html"), `class="si-doc-pager"`) {
		t.Error("last lab has no next link; decks get no pager")
	}
	// one lab alone: no pager
	one, out1 := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(one, "lab.md"), []byte(labMD), 0o644)
	if code := run([]string{"build", "-o", out1, one}, &stdout, &stderr); code != 0 {
		t.Fatal(stderr.String())
	}
	if b, _ := os.ReadFile(filepath.Join(out1, "lab.html")); strings.Contains(string(b), `class="si-doc-pager"`) {
		t.Error("a single lab must not get a pager")
	}
}

func TestCheckLab(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "lab.md"), []byte(labMD+"\n![x](missing.png)\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "bad.md"), []byte("---\ntype: wiki\n---\n# B\n"), 0o644)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", dir}, &stdout, &stderr); code != exitProblems {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{"lab.md:", "missing file: missing.png", "type"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("check lacks %q:\n%s", want, stderr.String())
		}
	}
}

func TestThemeList(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"theme", "list"}, &stdout, &stderr); code != 0 {
		t.Fatalf("theme list: %d %s", code, stderr.String())
	}
	for _, want := range []string{"studio", "newsprint", "twilight"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("theme list lacks %q", want)
		}
	}
	// client themes work by name but are never listed (TRADEMARKS.md)
	for _, never := range []string{"acemq", "AceMQ", "crdb", "cockroach", "osstend", "OSStend", "osseva", "OSSeva"} {
		if strings.Contains(stdout.String(), never) {
			t.Errorf("theme list shows unlisted %q", never)
		}
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"--theme", "nope", "build", "."}, &stdout, &stderr); code != exitUsage || !strings.Contains(stderr.String(), "si theme list") {
		t.Errorf("unknown --theme: code %d, %s", code, stderr.String())
	}
	dir, out := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "d.md"), []byte("# D\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"build", "--theme", "AceMQ Pro", "-o", out, dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("build --theme \"AceMQ Pro\": %d %s", code, stderr.String())
	}
	if html, _ := os.ReadFile(filepath.Join(out, "d.html")); !strings.Contains(string(html), `data-si-theme="acemq-pro"`) {
		t.Error("--theme \"AceMQ Pro\" does not render acemq-pro")
	}
}

// A private company theme: off, it is invisible and falls back to studio with
// a warning; switched on (SI_PRIVATE_THEMES), it renders its palette.
func TestPrivateTheme(t *testing.T) {
	t.Setenv("SI_PRIVATE_THEMES", "")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "d.md"), []byte("---\ntheme: osseva\n---\n# D\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	for _, args := range [][]string{{"theme", "list"}, {"--version", "--verbose"}} {
		stdout.Reset()
		run(args, &stdout, &stderr)
		for _, never := range []string{"osseva", "OSSeva"} {
			if strings.Contains(stdout.String(), never) {
				t.Errorf("si %v shows %q with the switch off", args, never)
			}
		}
	}
	gallery := filepath.Join(t.TempDir(), "g")
	if code := run([]string{"--export", "themes", "-o", gallery}, &stdout, &stderr); code != 0 {
		t.Fatalf("export themes: %d %s", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(gallery, "osseva.md")); err == nil {
		t.Error("--export themes writes the private theme")
	}
	out := t.TempDir()
	stderr.Reset()
	if code := run([]string{"build", "-o", out, dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("build: %d %s", code, stderr.String())
	}
	html, _ := os.ReadFile(filepath.Join(out, "d.html"))
	if !strings.Contains(string(html), `data-si-theme="studio"`) || strings.Contains(string(html), "#6427e8") {
		t.Error("switched off, theme: osseva must render studio")
	}
	if !strings.Contains(stderr.String(), "private and not switched on") {
		t.Errorf("no fallback warning: %s", stderr.String())
	}

	t.Setenv("SI_PRIVATE_THEMES", "osseva")
	stderr.Reset()
	if code := run([]string{"build", "-o", out, dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("build: %d %s", code, stderr.String())
	}
	html, _ = os.ReadFile(filepath.Join(out, "d.html"))
	for _, want := range []string{`data-si-theme="osseva"`, "#6427e8", "#a07bff", "--si-radius:1.25em", `"Inter Tight"`} {
		if !strings.Contains(string(html), want) {
			t.Errorf("switched on, the page lacks %q", want)
		}
	}
	if strings.Contains(stderr.String(), "private and not switched on") {
		t.Error("switched on, no fallback warning")
	}
	stdout.Reset()
	run([]string{"--version", "--verbose"}, &stdout, &stderr)
	if !strings.Contains(stdout.String(), "trademarks of OSSeva") {
		t.Error("switched on, the credits carry the trademark notice")
	}
}

func TestExportAgentRules(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--export", "agent-rules", "-o", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("export: %d %s", code, stderr.String())
	}
	for _, n := range []string{"CLAUDE.md", "AGENTS.md"} {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil || !strings.Contains(string(b), "Teleprompter vs Speaker Notes") || !strings.Contains(string(b), "si "+version) {
			t.Errorf("%s: missing or without the teleprompter rule (%v)", n, err)
		}
	}
	if code := run([]string{"--export", "agent-rules", "-o", dir}, &stdout, &stderr); code != exitProblems {
		t.Error("an existing CLAUDE.md must not be overwritten")
	}
	stdout.Reset()
	if code := run([]string{"--export", "agent-rules", "-o", "-"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "Points:") {
		t.Error("-o - prints the guide")
	}
}

func TestExportPlayer(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "player")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--export", "player", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("export: %d %s", code, stderr.String())
	}
	want := map[string]string{
		"si-player.css":     assets.VideoplayerCSS,
		"si-player.js":      assets.VideoplayerJS,
		"README.md":         `data-video="clips/01-intro.mp4"`,
		"demo.html":         `<script src="si-player.js" defer></script>`,
		"demo.chapters.txt": "0:00 ",
	}
	for n, w := range want {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil || !strings.Contains(string(b), w) {
			t.Errorf("%s: missing or without %.40q (%v)", n, w, err)
		}
	}
	if !strings.Contains(string(must(os.ReadFile(filepath.Join(dir, "demo.html")))), `data-video="demo.mp4"`) {
		t.Error("the demo page has data-video cards")
	}
}

func must(b []byte, _ error) []byte { return b }

func TestSiteTitleFlag(t *testing.T) {
	o, err := parseArgs([]string{"build", "--site-title", "Harbor", "d"}, io.Discard)
	if err != nil || o.title != "Harbor" {
		t.Fatalf("--site-title: %v %q", err, o.title)
	}
	var stderr bytes.Buffer
	if o, _ := parseArgs([]string{"build", "--site", "Old", "d"}, &stderr); o.title != "Old" || !strings.Contains(stderr.String(), "--site-title") {
		t.Errorf("--site <text> still sets the title, with a warning: %q %q", o.title, stderr.String())
	}
}

func TestRemoteFlag(t *testing.T) {
	o, err := parseArgs([]string{"play", "--remote", "d.md"}, io.Discard)
	if err != nil || strings.Join(o.remote.roles, ",") != "tp,draw,clicker,monitor" || len(o.args) != 2 {
		t.Fatalf("--remote: %v %v %v", err, o.remote.roles, o.args)
	}
	o, err = parseArgs([]string{"play", "d.md", "--remote=draw", "--remote-addr", "127.0.0.1:0"}, io.Discard)
	if err != nil || strings.Join(o.remote.roles, ",") != "draw" || o.remoteAddr != "127.0.0.1:0" {
		t.Fatalf("--remote=draw: %v %v", err, o.remote.roles)
	}
	if _, err := parseArgs([]string{"play", "d.md", "--remote=nope"}, io.Discard); err == nil {
		t.Error("an unknown role should fail")
	}
}

func TestExportExampleTypesAndBuildGuide(t *testing.T) {
	for _, kind := range []string{"", "slides", "article", "guide", "tutorial", "lab", "book", "reference", "site", "all"} {
		dir := filepath.Join(t.TempDir(), "ex")
		var stdout, stderr bytes.Buffer
		if code := run([]string{"--export", "example", "--type", kind, "-o", dir}, &stdout, &stderr); code != 0 {
			t.Fatalf("--type %q: %d %s", kind, code, stderr.String())
		}
		if code := run([]string{"check", dir}, &stdout, &stderr); code != 0 {
			t.Errorf("--type %q: si check failed: %s", kind, stderr.String())
		}
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--export", "example", "--type", "slideshow", "-o", t.TempDir()}, &stdout, &stderr); code != exitUsage {
		t.Error("an unknown --type is a usage error")
	}
	src := filepath.Join(t.TempDir(), "all")
	run([]string{"--export", "example", "--type", "all", "-o", src}, &stdout, &stderr)
	out := t.TempDir()
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"build", "-o", out, src}, &stdout, &stderr); code != 0 {
		t.Fatalf("build all: %d %s", code, stderr.String())
	}
	for _, f := range []string{"index.html", "retry.html", "showcase.html", "guide/index.html", "guide/happy/pay.html", "guide/reset.html", "site/index.html", "site/about.html", "site/docs/break.html", "site/talks/journey.html"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("build all lacks %s", f)
		}
	}
	idx, _ := os.ReadFile(filepath.Join(out, "index.html"))
	if !strings.Contains(string(idx), `href="guide/index.html"`) || !strings.Contains(string(idx), ">GUIDE<") || !strings.Contains(string(idx), ">ARTICLE<") {
		t.Error("the index has a guide tile and an article tile")
	}
}

func TestNewWithTypeAndFix(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if code := run([]string{"new", "harbor", "--type", "website"}, &out, &errb); code != 0 { // website: an alias of site
		t.Fatalf("new site: %d %s", code, errb.String())
	}
	if code := run([]string{"new", "harbor/queues", "--type", "article"}, &out, &errb); code != 0 {
		t.Fatalf("new article: %d %s", code, errb.String())
	}
	if nav, _ := os.ReadFile(filepath.Join(dir, "harbor", "_site.md")); !strings.Contains(string(nav), "- [Queues](queues.md)") {
		t.Errorf("the article joins the site menu:\n%s", nav)
	}
	if code := run([]string{"check", "harbor"}, &out, &errb); code != 0 {
		t.Errorf("starters check clean: %s", errb.String())
	}
	if code := run([]string{"new", "harbor/queues", "--type", "article"}, &out, &errb); code == 0 {
		t.Error("si new never overwrites")
	}

	os.WriteFile(filepath.Join(dir, "talk.md"), []byte("# Talk\n\n## A <span class=\"hl\">phrase</span>\n"), 0o644)
	out.Reset()
	run([]string{"fix", "talk.md"}, &out, &errb)
	if raw, _ := os.ReadFile(filepath.Join(dir, "talk.md")); strings.Contains(string(raw), "==") || !strings.Contains(out.String(), "1 highlight") {
		t.Errorf("a dry run reports and writes nothing: %s", out.String())
	}
	run([]string{"fix", ".", "--write"}, &out, &errb)
	if raw, _ := os.ReadFile(filepath.Join(dir, "talk.md")); !strings.Contains(string(raw), "## A ==phrase==") {
		t.Errorf("--write applies it: %s", raw)
	}
}

// Website kinds: each starter is written, checks clean and builds; --kind
// goes with --type website (or alone), and --type resume works directly.
func TestNewWebsiteKinds(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	for name, args := range map[string][]string{
		"cv":     {"--type", "website", "--kind", "resume"},
		"folio":  {"--kind", "portfolio"},
		"launch": {"--type", "landing"},
	} {
		var out, errb bytes.Buffer
		if code := run(append([]string{"new", name}, args...), &out, &errb); code != 0 {
			t.Fatalf("new %s %v: %d %s", name, args, code, errb.String())
		}
		if code := run([]string{"check", name}, &out, &errb); code != 0 {
			t.Errorf("%s checks clean: %s %s", name, out.String(), errb.String())
		}
		if code := run([]string{"build", name, "-o", filepath.Join("out", name)}, &out, &errb); code != 0 {
			t.Errorf("%s builds: %s", name, errb.String())
		}
		if _, err := os.Stat(filepath.Join(dir, "out", name, "index.html")); err != nil {
			t.Errorf("%s: no index.html: %v", name, err)
		}
	}
	page, _ := os.ReadFile(filepath.Join(dir, "out", "launch", "index.html"))
	if !strings.Contains(string(page), `<p class="si-page-cta"><a class="si-site-cta" href="pricing.html">`) {
		t.Error("a page's own cta: is a button under its title")
	}
	var out, errb bytes.Buffer
	if code := run([]string{"new", "x", "--type", "deck", "--kind", "resume"}, &out, &errb); code == 0 {
		t.Error("--kind goes with --type website only")
	}
}

func TestMindmapImportExport(t *testing.T) {
	dir := t.TempDir()
	mmd := filepath.Join(dir, "plan.mmd")
	os.WriteFile(mmd, []byte("mindmap\n  root((Launch))\n    Plan\n      Budget\n    Ship\n"), 0o644)
	var out, errb strings.Builder
	if code := run([]string{"mindmap", "import", mmd}, &out, &errb); code != 0 {
		t.Fatalf("import: %d %s", code, errb.String())
	}
	md, _ := os.ReadFile(filepath.Join(dir, "plan.md"))
	if !strings.Contains(string(md), "type: mindmap\ntitle: Launch\n---\n# Launch\n\n- Plan\n  - Budget\n- Ship\n") {
		t.Fatalf("%s", md)
	}
	if code := run([]string{"mindmap", "export", filepath.Join(dir, "plan.md"), "--to", "opml", "-o", "-"}, &out, &errb); code != 0 || !strings.Contains(out.String(), `<outline text="Budget"/>`) {
		t.Fatalf("export: %d %s %s", code, out.String(), errb.String())
	}
	if code := run([]string{"mindmap", "export", filepath.Join(dir, "plan.md")}, &out, &errb); code != 2 {
		t.Fatalf("export without --to: %d", code)
	}
	if code := run([]string{"mindmap", "import", mmd}, &out, &errb); code == 0 {
		t.Fatal("import overwrote plan.md")
	}
	x8 := filepath.Join(dir, "plan8.xmind")
	if code := run([]string{"mindmap", "export", filepath.Join(dir, "plan.md"), "--to", "xmind8", "-o", x8}, &out, &errb); code != 0 {
		t.Fatalf("export xmind8: %d %s", code, errb.String())
	}
	if code := run([]string{"mindmap", "import", x8}, &out, &errb); code != 0 {
		t.Fatalf("import xmind8: %d %s", code, errb.String())
	}
	if back, _ := os.ReadFile(filepath.Join(dir, "plan8.md")); !strings.Contains(string(back), "# Launch\n\n- Plan\n  - Budget\n- Ship\n") {
		t.Fatalf("xmind8 round trip:\n%s", back)
	}
}

// TestMindmap3DExport: a view: 3d page's --png and --pdf picture the 3D view
// (software WebGL, default camera, --scale), and --svg stays 2D, said plainly.
func TestMindmap3DExport(t *testing.T) {
	if findChrome() == "" || testing.Short() {
		t.Skip("needs Chrome")
	}
	dir := t.TempDir()
	md := filepath.Join(dir, "plan.md")
	os.WriteFile(md, []byte("---\ntype: mindmap\ntitle: Launch\nview: 3d\n---\n# Launch\n\n- Plan\n  - Budget\n- Ship\n"), 0o644)
	var out, errb strings.Builder
	if code := run([]string{"build", md, "--png", "--pdf", "--svg", "--scale", "1.5", "-o", filepath.Join(dir, "out")}, &out, &errb); code != 0 {
		t.Fatalf("build: %d %s %s", code, out.String(), errb.String())
	}
	f, err := os.Open(filepath.Join(dir, "out", "plan.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil || cfg.Width != 2400 || cfg.Height != 1500 {
		t.Errorf("plan.png: %dx%d %v, want the 3D view at 1.5x: 2400x1500", cfg.Width, cfg.Height, err)
	}
	if pdf, _ := os.ReadFile(filepath.Join(dir, "out", "pdfs", "plan.pdf")); !bytes.HasPrefix(pdf, []byte("%PDF")) {
		t.Error("no pdfs/plan.pdf")
	}
	if _, err := os.Stat(filepath.Join(dir, "out", "plan-launch.svg")); err != nil {
		t.Errorf("--svg still writes the 2D map: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "out", "plan-launch.png")); err == nil {
		t.Error("a 3D page wrote a 2D PNG")
	}
	if !strings.Contains(out.String(), "3D is raster only") {
		t.Errorf("--svg on a 3D page says nothing:\n%s", out.String())
	}
}

// TestMindmap3DExportPerMap: a 3D page of several maps writes the combined
// view and one picture of each map alone, <name>-<map id>.png.
func TestMindmap3DExportPerMap(t *testing.T) {
	if findChrome() == "" || testing.Short() {
		t.Skip("needs Chrome")
	}
	dir := t.TempDir()
	md := filepath.Join(dir, "plan.md")
	os.WriteFile(md, []byte("---\ntype: mindmap\ntitle: Launch\nview: 3d\n---\n# Launch\n\n- Plan\n  - Budget\n- Refunds → #refunds\n\n# Refunds\n\n- Ask\n- Approve\n- Pay back\n"), 0o644)
	var out, errb strings.Builder
	if code := run([]string{"build", md, "--png", "--scale", "1", "-o", filepath.Join(dir, "out")}, &out, &errb); code != 0 {
		t.Fatalf("build: %d %s %s", code, out.String(), errb.String())
	}
	pics := map[string][]byte{}
	for _, n := range []string{"plan.png", "plan-launch.png", "plan-refunds.png"} {
		b, err := os.ReadFile(filepath.Join(dir, "out", n))
		if err != nil {
			t.Fatalf("%s: %v\n%s", n, err, out.String())
		}
		if cfg, err := png.DecodeConfig(bytes.NewReader(b)); err != nil || cfg.Width != 1600 || cfg.Height != 1000 {
			t.Errorf("%s: %dx%d %v", n, cfg.Width, cfg.Height, err)
		}
		pics[n] = b
	}
	if bytes.Equal(pics["plan-launch.png"], pics["plan-refunds.png"]) {
		t.Error("the two maps' pictures are the same")
	}
}

func TestCheckBudget(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "talk.md"), []byte("# Talk\n\n---\n\n## One\n\nText.\n"), 0o644)
	var out, errb bytes.Buffer
	if code := run([]string{"check", dir, "--budget"}, &out, &errb); code != 0 {
		t.Fatalf("a small deck is under the default budget: %d %s", code, errb.String())
	}
	os.WriteFile(filepath.Join(dir, "si.conf"), []byte("budget.page: 10 KB\n"), 0o644)
	out.Reset()
	errb.Reset()
	if code := run([]string{"check", dir}, &out, &errb); code != exitProblems || !strings.Contains(errb.String(), "over its budget of 10 KB (budget.page") {
		t.Errorf("si.conf budget.page turns the check on: %d %s", code, errb.String())
	}
	if msg := overBudget([]byte(`<div data-view="3d">`+strings.Repeat("x", 3000)), config.Budget{Page: 1, ThreeD: 5}); msg != "" {
		t.Errorf("a 3D page uses budget.3d: %s", msg)
	}
}

func TestDocsSiteShowsThisVersion(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	if code := run([]string{"--export", "docs-site", "--output", out}, io.Discard, io.Discard); code != 0 {
		t.Fatalf("export docs-site exited %d", code)
	}
	site, _ := os.ReadFile(filepath.Join(out, "_site.md"))
	dl, _ := os.ReadFile(filepath.Join(out, "download.md"))
	badge := "version: v" + version + " → https://github.com/felipeg48/simple-ideas/releases/tag/v" + version
	if !strings.Contains(string(site), badge) {
		t.Errorf("_site.md has no %q", badge)
	}
	if !strings.Contains(string(dl), "**v"+version+"**") || strings.Contains(string(site)+string(dl), "$SI_") {
		t.Error("the Download page names this version, and no placeholder is left")
	}
}
