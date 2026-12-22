package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/cdp"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/serve"
)

// Real-motion video: headless Chrome driven over the DevTools pipe
// (--remote-debugging-pipe: requests on fd 3, replies on fd 4, one JSON value
// per message, NUL-terminated), so the export films what a viewer sees move —
// slide transitions, canvas morphs, code glides, 3D fly-ins — not a dissolve
// between stills. The page runs slowed down (CSS and Web Animations at
// motionRate through the Animation domain; performance.now, Date.now,
// requestAnimationFrame and timers through a script injected before the
// page's own), screenshots are taken as fast as Chrome gives them, and each is
// stamped with its time on the page's slowed clock; the 30 fps video then
// takes, for every frame, the last screenshot at or before it.

const motionRate = 0.25 // page time per real second while filming

// motionShim slows the page's JavaScript clock to motionRate, the same rate
// the Animation domain gives CSS, so JS tweens (the 3D map's camera) and CSS
// transitions stay in step.
const motionShim = `(function(){var r=%g;var pn=performance.now.bind(performance),t0=pn();performance.now=function(){return t0+(pn()-t0)*r};
var dn=Date.now,d0=dn();Date.now=function(){return d0+(dn()-d0)*r};
var raf=window.requestAnimationFrame.bind(window);window.requestAnimationFrame=function(cb){return raf(function(){cb(performance.now())})};
var st=window.setTimeout,si=window.setInterval;window.setTimeout=function(f,ms){var a=[].slice.call(arguments,2);return st.apply(window,[f,(ms||0)/r].concat(a))};
window.setInterval=function(f,ms){var a=[].slice.call(arguments,2);return si.apply(window,[f,(ms||0)/r].concat(a))};})();`

// slowOpen prepares the page clock (motionRate), loads url and waits for it
// to settle (settle seconds of page time).
func slowOpen(c *cdp.Client, url string, settle float64) error {
	for _, step := range []struct {
		m string
		p any
	}{
		{"Page.enable", map[string]any{}},
		{"Runtime.enable", map[string]any{}},
		{"Animation.enable", map[string]any{}},
		{"Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": fmt.Sprintf(motionShim, motionRate)}},
	} {
		if err := c.Call(step.m, step.p, nil); err != nil {
			return err
		}
	}
	if err := c.Call("Page.navigate", map[string]any{"url": url}, nil); err != nil {
		return err
	}
	if err := c.Call("Animation.setPlaybackRate", map[string]any{"playbackRate": motionRate}, nil); err != nil {
		return err
	}
	for i := 0; i < 200; i++ {
		v, _ := c.Eval("document.readyState")
		if string(v) == `"complete"` {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	time.Sleep(time.Duration(settle / motionRate * float64(time.Second)))
	return nil
}

type stamped struct {
	png string
	at  float64 // page seconds since the start of the clip
}

// film screenshots the page for d seconds of page time, after run (a key
// press, a click) starts the motion; files go to dir as tag-NNNN.png.
func film(c *cdp.Client, d float64, dir, tag string, run func() error) ([]stamped, error) {
	start := time.Now()
	if run != nil {
		if err := run(); err != nil {
			return nil, err
		}
	}
	var out []stamped
	for i := 0; ; i++ {
		at := time.Since(start).Seconds() * motionRate
		raw, err := c.Screenshot()
		if err != nil {
			return nil, err
		}
		p := filepath.Join(dir, fmt.Sprintf("%s-%04d.png", tag, i))
		if err := os.WriteFile(p, raw, 0o644); err != nil {
			return nil, err
		}
		out = append(out, stamped{p, at})
		if at >= d {
			return out, nil
		}
	}
}

// on30 turns stamped screenshots into 30 fps frames: frame k shows the last
// screenshot taken at or before k/30 s.
func on30(shots []stamped, d float64) []videoFrame {
	n := int(d*videoFPS + .5)
	var out []videoFrame
	j := 0
	for k := 0; k < n; k++ {
		t := float64(k) / videoFPS
		for j+1 < len(shots) && shots[j+1].at <= t {
			j++
		}
		if len(shots) > 0 {
			out = append(out, videoFrame{PNG: shots[j].png, Dur: 1.0 / videoFPS})
		}
	}
	return out
}

// exportDeckMotion writes <name>.mp4 with the deck's real motion: each view
// held for stepHold, then → pressed and the transition (slide, build step,
// canvas morph) filmed as it plays. page is the built deck's file, or the
// URL of si play serving it (a deck with [TERM …] / [BROWSER …] cues: the
// views with cues are filmed as they play, the drawer and windows moving).
func exportDeckMotion(chrome, page, out string, d *deckInfo, dwell float64, nar *narration) (views int, err error) {
	tmp, err := os.MkdirTemp("", "si-deckmotion-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)
	w, h := 1920, 1080
	if d.w > 0 && d.h > 0 { // a flash card reel: portrait or square
		w, h = d.w, d.h
	}
	c, err := cdp.Start(chrome, w, h)
	if err != nil {
		return 0, err
	}
	defer c.Close()
	if !strings.Contains(page, "://") {
		abs, _ := filepath.Abs(page)
		page = fileURL(abs)
	}
	if err := slowOpen(c, page+"#1", 1.5); err != nil {
		return 0, err
	}
	var video []videoFrame
	const move = 1.3             // page seconds filmed after each →: the longest transition and morph, with room
	if a := d.animOf(0); a > 0 { // an animated infographic on the first slide: from its start
		shots, err := film(c, a+0.3, tmp, "a000", func() error { _, err := c.Eval(`window.siIG && siIG.replay()`); return err })
		if err != nil {
			return 0, err
		}
		video = append(video, on30(shots, a+0.3)...)
	}
	for i, n := range d.steps {
		for k := 0; k <= n; k++ {
			views++
			held, err := film(c, 0, tmp, fmt.Sprintf("h%03d-%02d", i, k), nil)
			if err != nil {
				return views, err
			}
			dur := stepHold(d.minutes(i), n+1, dwell)
			if h, ok := nar.hold(i, k, move, views == 1); ok {
				dur = h
			}
			if acts := d.actsAt(nar, i, k, dur); len(acts) > 0 {
				shots, err := filmActs(c, dur, tmp, fmt.Sprintf("c%03d-%02d", i, k), acts)
				if err != nil {
					return views, err
				}
				video = append(video, shots...)
			} else if d.w > 0 && moving(c) { // a reel: a slide still animating (typing, a swipe, a scroll) is filmed as it moves
				shots, err := film(c, dur, tmp, fmt.Sprintf("v%03d-%02d", i, k), nil)
				if err != nil {
					return views, err
				}
				video = append(video, on30(shots, dur)...)
			} else {
				video = append(video, videoFrame{PNG: held[len(held)-1].png, Dur: dur})
			}
			if i == len(d.steps)-1 && k == n {
				break
			}
			span := move
			if k == n && d.morph != nil { // arriving at a morph slide: film the whole glide
				span = max(span, d.morph(i+1)+0.4)
			}
			if k == n { // arriving at an animated infographic: film it building
				span = max(span, d.animOf(i+1)+0.3)
			}
			shots, err := film(c, span, tmp, fmt.Sprintf("m%03d-%02d", i, k), func() error { return advance(c) })
			if err != nil {
				return views, err
			}
			video = append(video, on30(shots, span)...)
		}
	}
	c.Close() // Chrome's memory back before ffmpeg starts (#54)
	return views, encodeMP4(video, filepath.Join(out, d.name+".mp4"))
}

// advance moves the filmed deck on one view, as → does: through
// window.siPlay.next() on si play's page (a key would go to whatever has the
// focus, a terminal tab of the drawer), → on a built page.
func advance(c *cdp.Client) error {
	if v, err := c.Eval(`!!(window.siPlay && (siPlay.next(), true))`); err == nil && string(v) == "true" {
		return nil
	}
	return c.Key("ArrowRight", 39)
}

type deckInfo struct {
	slides  []*deck.Slide // their Notes: cues, when no narration places them
	name    string
	steps   []int
	minutes func(i int) float64
	morph   func(i int) float64 // seconds slide i's morph takes to arrive, 0 if it does not morph
	anim    []float64           // seconds slide i's animated infographic plays (igSlideSeconds)
	w, h    int                 // the frame, 1920×1080 when 0
}

// viewAct is a Notes: script's presenter-tool cues at a time (seconds) into
// a view's hold.
type viewAct struct {
	at   float64
	acts []deck.Act
}

// actsAt are view (i, k)'s cues: where a voiced narration says them, else
// where the words before them would end, read at auto-play's own pace with
// no voice (readSecs), the times shrunk to fit a hold of dur seconds.
func (d *deckInfo) actsAt(nar *narration, i, k int, dur float64) []viewAct {
	if nar != nil && nar.acts != nil {
		return nar.acts[[2]int{i, k}]
	}
	if i >= len(d.slides) {
		return nil
	}
	var out []viewAct
	view, at := 0, 0.0
	for _, p := range d.slides[i].Parts() {
		if p.Click {
			view++
		}
		if view != k {
			continue
		}
		if len(p.Acts) > 0 {
			out = append(out, viewAct{at, p.Acts})
		}
		at += readSecs(p.Text)
	}
	if at > dur && dur > 0 {
		for j := range out {
			out[j].at *= dur / at
		}
	}
	return out
}

var sentenceEndRE = regexp.MustCompile(`[.!?…]["'”’)\]]?(\s|$)`)

// readSecs is how long auto-play's browser voice holds words where no voice
// speaks (05-autoplay.js apBrowser, muted): 2.5 words a second (150 a
// minute), 0.2 s after each sentence.
func readSecs(text string) float64 {
	words := len(strings.Fields(text))
	if words == 0 {
		return 0
	}
	return float64(words)/2.5 + 0.2*float64(max(1, len(sentenceEndRE.FindAllString(text, -1))))
}

// dissolveActsNote is what si build says when a deck with [TERM …] /
// [BROWSER …] cues is made of dissolving stills (--dissolve, or the motion
// filming failed): the stills cannot act them.
const dissolveActsNote = "the [TERM …] / [BROWSER …] cues in Notes: are not in this video: --dissolve makes it from still pictures of the slides, which have no drawer or windows; leave out --dissolve to film them (si build --mp4)"

// hasActs reports whether a deck's Notes: drive si play's tools.
func hasActs(d *deck.Deck) bool {
	for i := range d.Slides {
		for _, p := range d.Slides[i].Parts() {
			if len(p.Acts) > 0 {
				return true
			}
		}
	}
	return false
}

// filmActs films a view's hold of dur seconds as it plays: each cue run
// (window.siPlay.act) at its time, the drawer and the windows moving.
func filmActs(c *cdp.Client, dur float64, dir, tag string, acts []viewAct) ([]videoFrame, error) {
	var out []videoFrame
	t, run := 0.0, []deck.Act(nil)
	seg := func(to float64) error {
		if to-t < 1.0/videoFPS && run == nil {
			return nil
		}
		span := max(to-t, 1.0/videoFPS)
		do := run
		shots, err := film(c, span, dir, fmt.Sprintf("%s-%02d", tag, len(out)), func() error {
			if do == nil {
				return nil
			}
			j, _ := json.Marshal(do)
			_, err := c.Eval(`void (window.siPlay ? siPlay.act(` + string(j) + `).catch(function(e){console.warn(e)}) : 0)`)
			return err
		})
		if err != nil {
			return err
		}
		out = append(out, on30(shots, span)...)
		t, run = to, nil
		return nil
	}
	for _, a := range acts {
		if a.at > t {
			if err := seg(min(a.at, dur)); err != nil {
				return nil, err
			}
		}
		run = append(run, a.acts...)
	}
	return out, seg(max(dur, t))
}

// playForFilm serves a deck with si play's drawer and browser windows on a
// loopback port of its own, for filming its [TERM …] / [BROWSER …] cues; it
// returns the deck's URL and a stop that ends its shells. Unless --no-live,
// the deck's setup: and start: run first, as si play runs them, and stop
// runs its stop:, the programs and cleanup: too.
func playForFilm(src string, o *options, log io.Writer) (string, func(), error) {
	down := func() {}
	if !o.noLive {
		var err error
		if down, err = liveStage(src, o, log); err != nil {
			return "", nil, err
		}
	}
	srv, err := serve.New(src, o.css, o.theme, o.conf)
	if err != nil {
		down()
		return "", nil, err
	}
	srv.Terminal = true
	srv.CleanPrompt = true // filmed: si's neutral prompt, not the presenter's
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		down()
		return "", nil, err
	}
	hs := &http.Server{Handler: srv.Handler()}
	go hs.Serve(ln)
	stop := func() { srv.CloseTerminals(); hs.Close(); down() }
	return "http://" + ln.Addr().String() + "/" + strings.TrimSuffix(filepath.Base(src), filepath.Ext(src)) + ".html", stop, nil
}

func (d *deckInfo) animOf(i int) float64 {
	if i < len(d.anim) {
		return d.anim[i]
	}
	return 0
}

var igDurRE = regexp.MustCompile(`data-animate="[a-z]+" data-duration="([0-9.]+)"`)

// igSlideSeconds is, per slide of a built deck, how long its animated
// infographic plays (0 without one).
func igSlideSeconds(page string) []float64 {
	parts := slideSplitRE.Split(page, -1)
	var out []float64
	for _, p := range parts[1:] {
		v := 0.0
		for _, m := range igDurRE.FindAllStringSubmatch(p, -1) {
			f, _ := strconv.ParseFloat(m[1], 64)
			v = max(v, f)
		}
		out = append(out, v)
	}
	return out
}

// morphSeconds is a morph length (`transition: morph 0.8s`, 600ms) in
// seconds; the default token (.7s) when none is given.
func morphSeconds(v string) float64 {
	if ms, ok := strings.CutSuffix(v, "ms"); ok {
		f, _ := strconv.ParseFloat(ms, 64)
		return f / 1000
	}
	if f, err := strconv.ParseFloat(strings.TrimSuffix(v, "s"), 64); err == nil {
		return f
	}
	return 0.7
}

// exportMindmap3DMotion films a 3D map's Play as it moves: each view held,
// then the camera's flight to the next branch.
func exportMindmap3DMotion(chrome, htmlPath, out, name string) (views int, err error) {
	tmp, err := os.MkdirTemp("", "si-map3dmotion-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)
	c, err := cdp.Start(chrome, 1600, 1000, "--use-gl=angle", "--use-angle=swiftshader", "--enable-unsafe-swiftshader")
	if err != nil {
		return 0, err
	}
	defer c.Close()
	abs, _ := filepath.Abs(htmlPath)
	if err := slowOpen(c, fileURL(abs)+"#si-film3d", 2.5); err != nil {
		return 0, err
	}
	const ready = `(function(){var el=document.querySelector('.si-mindmap[data-full]'),m=el&&el.siMindmap,d=m&&m.is3d&&m.d3;if(!d)return -1;
el.querySelectorAll('.si-mm-tools').forEach(function(t){t.style.display='none'});if(!d.tour)d.tour={k:0};d.tourGo(0);return d.steps().length})()`
	var n int
	for try := 0; try < 40 && n <= 0; try++ {
		v, err := c.Eval(ready)
		if err != nil {
			return 0, err
		}
		json.Unmarshal(v, &n)
		if n <= 0 {
			time.Sleep(250 * time.Millisecond)
		}
	}
	if n <= 0 {
		return 0, fmt.Errorf("the page did not start its 3D Play (no WebGL?)")
	}
	time.Sleep(time.Duration(1.5 / motionRate * float64(time.Second)))
	var video []videoFrame
	const fly = 1.6 // page seconds of a camera flight
	for k := 0; k < n; k++ {
		held, err := film(c, 0, tmp, fmt.Sprintf("h%02d", k), nil)
		if err != nil {
			return k, err
		}
		video = append(video, videoFrame{PNG: held[len(held)-1].png, Dur: 2.5})
		if k == n-1 {
			break
		}
		next := fmt.Sprintf(`document.querySelector('.si-mindmap[data-full]').siMindmap.d3.tourGo(%d)`, k+1)
		shots, err := film(c, fly, tmp, fmt.Sprintf("f%02d", k), func() error { _, err := c.Eval(next); return err })
		if err != nil {
			return k, err
		}
		video = append(video, on30(shots, fly)...)
	}
	return n, encodeMP4(video, filepath.Join(out, name+".mp4"))
}

// moving reports whether the current slide has an animation still to run:
// an infinite one, one not finished yet, or a greeting card's motion (snow,
// fireworks, confetti: drawn on a canvas, so no CSS animation shows it).
func moving(c *cdp.Client) bool {
	v, err := c.Eval(`(function(){var s=document.querySelector('.si-slide.si-current');if(!s||!document.getAnimations)return false;
if(s.querySelector('.si-gc-sky'))return true;
return document.getAnimations().some(function(a){var e=a.effect,t=e&&e.target;if(!t||!s.contains(t)||a.playState!=='running')return false;
var g=e.getComputedTiming();return g.endTime===Infinity||(g.endTime-(a.currentTime||0))>50})})()`)
	return err == nil && string(v) == "true"
}
