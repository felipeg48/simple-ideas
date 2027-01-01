package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/cdp"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/home"
	"github.com/felipeg48/simple-ideas/internal/render"
)

// Post assist (si publish --assist): for editors with no API for standard
// members (LinkedIn articles, Medium). si opens a Chrome window people see,
// on its own profile in ~/.si/assist/<site> (a login made there is kept; si
// never sees the password), waits for the editor, types the title, pastes
// the article as rich text with a real paste, and stops: the person reads it
// and presses Publish. Nothing is posted by si.

type assistSite struct {
	label  string
	editor string         // the page that starts a new article
	isEdit *regexp.Regexp // the path of the editor (after redirects)
	login  *regexp.Regexp // a sign-in or check page: wait for the person
}

var assistSites = map[string]assistSite{
	"linkedin": {"LinkedIn's article editor", "https://www.linkedin.com/article/new/",
		regexp.MustCompile(`^/(article|pulse)/(new|edit)`), regexp.MustCompile(`^/(login|checkpoint|uas|authwall|signup)`)},
	"medium": {"Medium's editor", "https://medium.com/new-story",
		regexp.MustCompile(`^/(new-story|p/[^/]+/edit)`), regexp.MustCompile(`^/(m/signin|m/callback|signin)`)},
}

// assistContent is the article as the editor gets it: title, HTML and plain
// text, and the pictures that stay behind (local files with no --base-url).
type assistContent struct {
	Title, HTML, Text string
	Left              []string
}

var assistImgRE = regexp.MustCompile(`<img [^>]*src="([^"]*)"[^>]*>`)

func assistArticle(d *deck.Deck, base string) (assistContent, error) {
	a, _ := articleFor(d, base, "")
	var h bytes.Buffer
	if err := render.NewParser(markdownOf(d, nil)).Convert([]byte(a.Body), &h); err != nil {
		return assistContent{}, err
	}
	c := assistContent{Title: a.Title}
	c.HTML = assistImgRE.ReplaceAllStringFunc(h.String(), func(m string) string {
		src := assistImgRE.FindStringSubmatch(m)[1]
		if strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "http://") {
			return m // the editor fetches a picture that is online
		}
		c.Left = append(c.Left, src)
		return ""
	})
	c.Text = strings.TrimSpace(regexp.MustCompile(`<[^>]+>`).ReplaceAllString(c.HTML, ""))
	return c, nil
}

// assistFindJS marks the editor's title and body (data-si-assist) and says
// what it found. Editors change their markup often, so it looks by role, not
// by class names: the largest visible editable box is the body, an editable
// box whose placeholder or label says title or headline is the title.
const assistFindJS = `(() => {
  const vis = (e) => { const r = e.getBoundingClientRect(); return r.width > 40 && r.height > 10 && getComputedStyle(e).visibility !== 'hidden'; };
  const label = (e) => [e.getAttribute('placeholder'), e.getAttribute('aria-label'), e.getAttribute('data-placeholder'), e.id, typeof e.className === 'string' ? e.className : ''].join(' ');
  const area = (e) => { const r = e.getBoundingClientRect(); return r.width * Math.max(r.height, 40); };
  const eds = [...document.querySelectorAll('textarea, [contenteditable="true"], [contenteditable=""]')]
    .filter(vis).filter((e) => !(e.parentElement && e.parentElement.closest('[contenteditable="true"]')));
  document.querySelectorAll('[data-si-assist]').forEach((e) => e.removeAttribute('data-si-assist'));
  const title = eds.find((e) => /title|headline/i.test(label(e)));
  const body = eds.filter((e) => e !== title && e.tagName !== 'TEXTAREA').sort((a, b) => area(b) - area(a))[0];
  if (title) title.setAttribute('data-si-assist', 'title');
  if (body) body.setAttribute('data-si-assist', 'body');
  return { path: location.pathname, host: location.hostname, title: !!title, body: !!body, text: body ? body.innerText.trim().length : 0 };
})()`

type assistState struct {
	Path, Host  string
	Title, Body bool
	Text        int
}

func assistFind(c *cdp.Client) (assistState, error) {
	var st assistState
	raw, err := c.Eval(assistFindJS)
	if err == nil {
		err = json.Unmarshal(raw, &st)
	}
	return st, err
}

func publishAssist(d *deck.Deck, site string, o *options, stdout, stderr io.Writer) int {
	s, ok := assistSites[site]
	if !ok {
		return usageErr(stderr, "--assist works with --to linkedin (an article) or --to medium")
	}
	if !d.IsDoc() {
		return usageErr(stderr, "--assist is for articles: a deck goes to LinkedIn as a document post (si publish deck.md --to linkedin)")
	}
	content, err := assistArticle(d, o.baseURL)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	chrome := findChrome()
	if chrome == "" {
		fmt.Fprintln(stderr, "si: --assist needs Google Chrome or Chromium")
		return exitProblems
	}
	profile := home.Path("assist", site)
	if err := os.MkdirAll(profile, 0o700); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	c, err := cdp.LaunchWindow(chrome, profile, 1280, 900)
	if err != nil {
		fmt.Fprintf(stderr, "si: Chrome: %v\n", err)
		return exitProblems
	}
	ended := make(chan struct{})
	go func() { c.Wait(); close(ended) }()
	if err := assistOpen(c, s.editor); err != nil {
		c.Close()
		fmt.Fprintf(stderr, "si: Chrome: %v\n", err)
		return exitProblems
	}
	fmt.Fprintf(stdout, "Opened %s in a Chrome window of its own.\nLog in there if it asks (only the first time: the window keeps its login in %s).\nsi waits for the editor, then fills in %q; it never presses Publish.\n", s.label, profile, content.Title)
	st, err := assistWait(c, s, ended, stdout)
	if err != nil {
		if err.Error() != "closed" {
			fmt.Fprintf(stderr, "si: %v\n", err)
		}
		c.Close()
		return exitProblems
	}
	how, onClip := assistFill(c, st, content)
	switch {
	case how == "" && onClip:
		fmt.Fprintln(stdout, "The article is on the clipboard: click in the editor's body and paste it (⌘V / Ctrl+V).")
	case how == "":
		fmt.Fprintln(stdout, "The editor did not take the article: copy it with si publish --copy (macOS) and paste it into the body.")
	default:
		fmt.Fprintf(stdout, "Filled in the title and the article (%s).\n", how)
	}
	if len(content.Left) > 0 {
		fmt.Fprintf(stdout, "Add these pictures by hand (give --base-url to send them as links the editor fetches):\n")
		for _, p := range content.Left {
			fmt.Fprintf(stdout, "  %s\n", p)
		}
	}
	fmt.Fprintln(stdout, "Read it in the window, add a cover or tags there, and press Publish yourself. Close the window when you are done.")
	<-ended
	return exitOK
}

// assistOpen opens a tab on the editor's page and attaches to it.
func assistOpen(c *cdp.Client, u string) error {
	var tgt struct{ TargetID string }
	if err := c.CallIn("", "Target.createTarget", map[string]any{"url": u}, &tgt); err != nil {
		return err
	}
	var att struct{ SessionID string }
	if err := c.CallIn("", "Target.attachToTarget", map[string]any{"targetId": tgt.TargetID, "flatten": true}, &att); err != nil {
		return err
	}
	c.Session = att.SessionID
	return nil
}

// assistWait waits (up to 15 minutes) for the editor to be there and settle;
// a page that is neither the editor nor a sign-in (a home feed after the
// login) is sent to the editor again.
func assistWait(c *cdp.Client, s assistSite, ended <-chan struct{}, stdout io.Writer) (assistState, error) {
	deadline := time.Now().Add(15 * time.Minute)
	lastNav, navs, seen := time.Now(), 0, 0
	told := false
	for time.Now().Before(deadline) {
		select {
		case <-ended:
			return assistState{}, fmt.Errorf("closed")
		case <-time.After(time.Second):
		}
		st, err := assistFind(c)
		if err != nil {
			continue // a page loading
		}
		switch {
		case s.isEdit.MatchString(st.Path) && st.Body:
			if seen++; seen >= 2 { // still there a second later: loaded
				return st, nil
			}
			continue
		case s.login.MatchString(st.Path):
			if !told {
				fmt.Fprintln(stdout, "Waiting for you to log in…")
				told = true
			}
		case !s.isEdit.MatchString(st.Path) && time.Since(lastNav) > 8*time.Second && navs < 3:
			navs++
			lastNav = time.Now()
			c.Call("Page.navigate", map[string]any{"url": s.editor}, nil)
		}
		seen = 0
	}
	return assistState{}, fmt.Errorf("the editor did not open within 15 minutes")
}

// assistFill types the title and pastes the body. It tries a real paste
// first (the clipboard holds the HTML, then a ⌘V / Ctrl+V through DevTools:
// the editor handles it as a person's paste), then a paste event, then
// insertHTML; it returns how the body went in, or "" when the person has to
// paste (onClip: the clipboard holds it).
func assistFill(c *cdp.Client, st assistState, a assistContent) (how string, onClip bool) {
	js := func(f string, args ...any) json.RawMessage {
		for i, v := range args {
			b, _ := json.Marshal(v)
			args[i] = string(b)
		}
		raw, _ := c.Eval(fmt.Sprintf(f, args...))
		return raw
	}
	key := func(k, code string, vk int, mods int, text string, commands ...string) {
		for _, t := range []string{"keyDown", "keyUp"} {
			p := map[string]any{"type": t, "key": k, "code": code, "windowsVirtualKeyCode": vk, "nativeVirtualKeyCode": vk, "modifiers": mods}
			if t == "keyDown" {
				if text != "" {
					p["text"] = text
				}
				if len(commands) > 0 {
					p["commands"] = commands
				}
			}
			c.Call("Input.dispatchKeyEvent", p, nil)
		}
	}
	c.Call("Page.bringToFront", nil, nil)
	focus := func(which string, atEnd bool) {
		js(`(() => { const e = document.querySelector('[data-si-assist=%s]'); if (!e) return; e.focus();
		  if (e.isContentEditable) { const r = document.createRange(); r.selectNodeContents(e); r.collapse(%v); const s = getSelection(); s.removeAllRanges(); s.addRange(r); } })()`, which, !atEnd)
	}
	if st.Title {
		focus("title", true)
		c.Call("Input.insertText", map[string]any{"text": a.Title}, nil)
		focus("body", true)
	} else { // one editor for both (Medium): the title is its first line
		focus("body", false)
		c.Call("Input.insertText", map[string]any{"text": a.Title}, nil)
		key("Enter", "Enter", 13, 0, "\r")
	}
	text := func() int {
		var n int
		json.Unmarshal(js(`(document.querySelector('[data-si-assist=body]') || {innerText: ''}).innerText.trim().length`), &n)
		return n
	}
	before := text()
	took := func() bool { time.Sleep(1500 * time.Millisecond); return text()-before >= len([]rune(a.Text))/3 }
	origin := ""
	var loc string
	json.Unmarshal(js(`location.origin`), &loc)
	if u, err := url.Parse(loc); err == nil {
		origin = u.Scheme + "://" + u.Host
	}
	c.CallIn("", "Browser.grantPermissions", map[string]any{"origin": origin, "permissions": []string{"clipboardReadWrite", "clipboardSanitizedWrite"}}, nil)
	var wrote bool
	json.Unmarshal(js(`navigator.clipboard.write([new ClipboardItem({'text/html': new Blob([%s], {type: 'text/html'}), 'text/plain': new Blob([%s], {type: 'text/plain'})})]).then(() => true, () => false)`, a.HTML, a.Text), &wrote)
	mod := 2 // Ctrl
	if runtime.GOOS == "darwin" {
		mod = 4 // ⌘
	}
	if wrote {
		key("v", "KeyV", 86, mod, "", "paste")
		if took() {
			return "a paste", true
		}
	}
	js(`(() => { const e = document.querySelector('[data-si-assist=body]'); const dt = new DataTransfer(); dt.setData('text/html', %s); dt.setData('text/plain', %s);
	  e.dispatchEvent(new ClipboardEvent('paste', {clipboardData: dt, bubbles: true, cancelable: true})); })()`, a.HTML, a.Text)
	if took() {
		return "a paste event", wrote
	}
	js(`document.execCommand('insertHTML', false, %s)`, a.HTML)
	if took() {
		return "inserted HTML", wrote
	}
	return "", wrote
}
