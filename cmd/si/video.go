package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/felipeg48/simple-ideas/internal/cdp"
	"github.com/felipeg48/simple-ideas/internal/tools"
	"html"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/render"
)

// MP4 exports (si code --mp4, si build map.md --mp4): headless Chrome renders
// the frames as PNG, ffmpeg (an optional external tool, like Chrome) encodes
// them: H.264, yuv420p, 30 fps, faststart, so every player and social site
// takes the file.

type videoFrame struct {
	PNG string  // absolute path
	Dur float64 // seconds on screen
}

var ffmpegHint = tools.Need("ffmpeg", "Video export")

const videoFPS = 30

// frameRun lays the frames out as a 30 fps image sequence (seq00000.png …),
// each frame repeated round(duration × 30) times as hard links (or copies), so
// every duration is exact; ffmpeg's concat durations drift on the last frame.
func frameRun(frames []videoFrame, dir string) (pattern string, n int, err error) {
	for _, f := range frames {
		reps := int(f.Dur*videoFPS + 0.5)
		if reps < 1 {
			reps = 1
		}
		for r := 0; r < reps; r++ {
			dst := filepath.Join(dir, fmt.Sprintf("seq%05d.png", n))
			if err := os.Link(f.PNG, dst); err != nil {
				raw, rerr := os.ReadFile(f.PNG)
				if rerr != nil {
					return "", 0, rerr
				}
				if err := os.WriteFile(dst, raw, 0o644); err != nil {
					return "", 0, err
				}
			}
			n++
		}
	}
	return filepath.Join(dir, "seq%05d.png"), n, nil
}

// ffmpegArgs encode an image sequence into an MP4 that plays everywhere
// (H.264, even sizes for yuv420p, faststart for the web).
// x264Threads caps libx264's threads: left alone it starts 1.5 per core,
// each with frames of its own (870 MB at 1080p on 16 cores, 540 MB at 8,
// about a second slower per 20 s of video); never more than the cores, so a
// 2-core CI runner keeps 2 (#54).
var x264Threads = fmt.Sprint(min(8, max(1, runtime.NumCPU())))

func ffmpegArgs(pattern, out string) []string {
	return []string{"-y", "-hide_banner", "-loglevel", "error", "-framerate", fmt.Sprint(videoFPS), "-i", pattern,
		"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2,format=yuv420p",
		"-c:v", "libx264", "-threads", x264Threads, "-preset", "medium", "-crf", "20", "-g", "60", "-r", fmt.Sprint(videoFPS), "-movflags", "+faststart", out}
}

// encodeChunk is how many frames one ffmpeg run encodes (a minute at 30
// fps): ffmpeg's memory grows with the frames it has read, so a long
// narrated deck was OOM-killed on a 7 GB CI runner (#54). The pieces are
// joined by stream copy, which takes no memory to speak of.
var encodeChunk = 60 * videoFPS

// chunkArgs encode frames [start, start+n) of the sequence into part.
func chunkArgs(pattern, part string, start, n int) []string {
	a := ffmpegArgs(pattern, part)
	i := 0
	for a[i] != "-i" {
		i++
	}
	a = append(a[:i:i], append([]string{"-start_number", fmt.Sprint(start)}, a[i:]...)...)
	a = append(a[:len(a)-3], "-frames:v", fmt.Sprint(n), part) // no faststart on a piece
	return a
}

func encodeMP4(frames []videoFrame, out string) error {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		return fmt.Errorf("%s", ffmpegHint)
	}
	if len(frames) == 0 {
		return fmt.Errorf("no frames")
	}
	dir, err := os.MkdirTemp("", "si-seq-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	pattern, n, err := frameRun(frames, dir)
	if err != nil {
		return err
	}
	abs, _ := filepath.Abs(out)
	run := func(args []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if msg, err := exec.CommandContext(ctx, ff, args...).CombinedOutput(); err != nil {
			return fmt.Errorf("ffmpeg: %v %s", err, strings.TrimSpace(string(msg)))
		}
		return nil
	}
	if n <= encodeChunk {
		return run(ffmpegArgs(pattern, abs))
	}
	var list strings.Builder
	for start, k := 0, 0; start < n; start, k = start+encodeChunk, k+1 {
		part := filepath.Join(dir, fmt.Sprintf("part%03d.mp4", k))
		if err := run(chunkArgs(pattern, part, start, min(encodeChunk, n-start))); err != nil {
			return err
		}
		fmt.Fprintf(&list, "file '%s'\n", filepath.Base(part))
	}
	lst := filepath.Join(dir, "parts.txt")
	if err := os.WriteFile(lst, []byte(list.String()), 0o644); err != nil {
		return err
	}
	return run([]string{"-y", "-hide_banner", "-loglevel", "error", "-f", "concat", "-safe", "0", "-i", lst, "-c", "copy", "-movflags", "+faststart", abs})
}

// mapPlayFrame is one frame of a mind map's Play, as the runtime exports it
// (#si-export-play): the overview, then each branch, with tweened frames between.
type mapPlayFrame struct {
	SVG  string `json:"svg"`
	W    int    `json:"w"`
	H    int    `json:"h"`
	Hold bool   `json:"hold"`
}

var playExportRE = regexp.MustCompile(`(?s)<pre id="si-export-play"[^>]*>(.*?)</pre>`)

// exportMindmapMP4 writes <name>.mp4: the page's first map played branch by
// branch (2D, like the other exports).
func exportMindmapMP4(chrome, htmlPath, out, name string, scale float64, stdout io.Writer) error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("%s", ffmpegHint)
	}
	abs, err := filepath.Abs(htmlPath)
	if err != nil {
		return err
	}
	dom, err := cdp.Output(chromeWait, chrome, "--headless=new", "--use-mock-keychain", "--password-store=basic", "--disable-gpu", "--virtual-time-budget=6000",
		"--window-size=1600,1000", "--dump-dom", fileURL(abs)+"#si-export-play")
	if err != nil {
		return fmt.Errorf("chrome: %v", err)
	}
	m := playExportRE.FindSubmatch(dom)
	if m == nil {
		return fmt.Errorf("the page did not export its Play")
	}
	var frames []mapPlayFrame
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &frames); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "si-play-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	var video []videoFrame
	for i, f := range frames {
		page := filepath.Join(tmp, "frame.html")
		doc := `<!doctype html><meta charset="utf-8"><style>html,body{margin:0;background:#fff}svg{display:block}</style>` + f.SVG
		if err := os.WriteFile(page, []byte(doc), 0o644); err != nil {
			return err
		}
		p := filepath.Join(tmp, fmt.Sprintf("f%03d.png", i))
		if err := chromeRun(chrome, "--screenshot="+p, fmt.Sprintf("--window-size=%d,%d", f.W, f.H),
			fmt.Sprintf("--force-device-scale-factor=%g", scale), "--hide-scrollbars", fileURL(page)); err != nil {
			return fmt.Errorf("frame %d: %v", i, err)
		}
		dur := 1.0 / 30 * 2
		if f.Hold {
			dur = 2.5
		}
		video = append(video, videoFrame{PNG: p, Dur: dur})
	}
	dest := filepath.Join(out, name+".mp4")
	if err := encodeMP4(video, dest); err != nil {
		return err
	}
	st, _ := os.Stat(dest)
	var size int64
	if st != nil {
		size = st.Size()
	}
	fmt.Fprintf(stdout, "  %-28s (mp4, %d frames, %d KB)\n", name+".mp4", len(video), size/1024)
	return nil
}

// crossfade adds n frames (each one frame long at 30 fps) blending a into b,
// so a cut between two screenshots becomes a short dissolve.
func crossfade(a, b, dir string, n int, tag string) ([]videoFrame, error) {
	ia, err := readPNG(a)
	if err != nil {
		return nil, err
	}
	ib, err := readPNG(b)
	if err != nil {
		return nil, err
	}
	r := ia.Bounds()
	if ib.Bounds() != r {
		return nil, nil // sizes differ: a cut
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	var out []videoFrame
	for i := 1; i < n; i++ {
		dst := image.NewRGBA(r)
		draw.Draw(dst, r, ia, r.Min, draw.Src)
		draw.DrawMask(dst, r, ib, r.Min, image.NewUniform(color.Alpha{uint8(255 * i / n)}), image.Point{}, draw.Over)
		p := filepath.Join(dir, fmt.Sprintf("%s-x%02d.png", tag, i))
		f, err := os.Create(p)
		if err != nil {
			return nil, err
		}
		err = enc.Encode(f, dst)
		f.Close()
		if err != nil {
			return nil, err
		}
		out = append(out, videoFrame{PNG: p, Dur: 1.0 / videoFPS})
	}
	return out, nil
}

// withFades holds each shot for its time and dissolves into the next one.
func withFades(shots []videoFrame, dir string) ([]videoFrame, error) {
	var out []videoFrame
	for i, s := range shots {
		out = append(out, s)
		if i+1 < len(shots) {
			x, err := crossfade(s.PNG, shots[i+1].PNG, dir, 12, fmt.Sprintf("s%03d", i))
			if err != nil {
				return nil, err
			}
			out = append(out, x...)
		}
	}
	return out, nil
}

var (
	slideSplitRE = regexp.MustCompile(`<section class="si-slide`)
	dataStepRE   = regexp.MustCompile(`data-step="(\d+)"`)
)

// slideSteps is the number of build steps of every slide of a built deck.
func slideSteps(page string) []int {
	parts := slideSplitRE.Split(page, -1)
	var steps []int
	for _, p := range parts[1:] {
		n := 0
		for _, m := range dataStepRE.FindAllStringSubmatch(p, -1) {
			var k int
			fmt.Sscan(m[1], &k)
			n = max(n, k)
		}
		steps = append(steps, n)
	}
	return steps
}

// stepHold is how long one view of a slide stays: dwell when given, else the
// slide's (N min) shared by its views, else 3 s.
func stepHold(minutes float64, views int, dwell float64) float64 {
	switch {
	case dwell > 0:
		return dwell
	case minutes > 0:
		return max(1, minutes*60/float64(views))
	}
	return 3
}

// exportDeckMP4 writes <name>.mp4: every slide and build step as the audience
// sees it (w×h, filmSize), each held for stepHold, dissolving into the next.
func exportDeckMP4(chrome, htmlPath, out string, d *deck.Deck, w, h int, dwell float64, nar *narration, stdout io.Writer) error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("%s", ffmpegHint)
	}
	page, err := os.ReadFile(htmlPath)
	if err != nil {
		return err
	}
	abs, _ := filepath.Abs(htmlPath)
	steps := slideSteps(string(page))
	tmp, err := os.MkdirTemp("", "si-deckvid-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	var shots []videoFrame
	for i, n := range steps {
		minutes := 0.0
		if i < len(d.Slides) {
			minutes = d.Slides[i].Minutes
		}
		for k := 0; k <= n; k++ {
			p := filepath.Join(tmp, fmt.Sprintf("shot%03d-%02d.png", i, k))
			if err := chromeRun(chrome, atRest, "--screenshot="+p, fmt.Sprintf("--window-size=%d,%d", w, h), "--hide-scrollbars", "--virtual-time-budget=2500",
				fmt.Sprintf("%s#%d.%d", fileURL(abs), i+1, k)); err != nil {
				return fmt.Errorf("slide %d.%d: %v", i+1, k, err)
			}
			dur := stepHold(minutes, n+1, dwell)
			if h, ok := nar.hold(i, k, 12.0/videoFPS, len(shots) == 0); ok { // the dissolve into it: 12 frames
				dur = h
			}
			shots = append(shots, videoFrame{PNG: p, Dur: dur})
		}
	}
	video, err := withFades(shots, tmp)
	if err != nil {
		return err
	}
	dest := filepath.Join(out, d.Name+".mp4")
	if err := encodeMP4(video, dest); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "  %-28s (mp4, %d views, %d KB)\n", d.Name+".mp4", len(shots), fileKB(dest))
	return nil
}

// atRest is the Chrome flag for a single picture of a page whose slides must
// be at rest: with reduced motion the layout drops every transition and
// animation, so a theme whose slides animate in is not caught mid-entrance
// (blank) by the screenshot.
const atRest = "--force-prefers-reduced-motion"

// deckPoster writes a filmed deck's still (still, a JPEG): its first slide at
// w×h, as the video opens. A nearly uniform picture (a slide still
// empty) gives way to the video's frame at 0.5 s.
func deckPoster(chrome, htmlPath, video, still string, w, h int) error {
	abs, _ := filepath.Abs(htmlPath)
	tmp, err := os.MkdirTemp("", "si-poster-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	p := filepath.Join(tmp, "first.png")
	if err := chromeRun(chrome, atRest, "--screenshot="+p, fmt.Sprintf("--window-size=%d,%d", w, h), "--hide-scrollbars", "--virtual-time-budget=2500",
		fileURL(abs)+"#1.0"); err != nil {
		return err
	}
	if img, err := readPNG(p); err == nil && nearlyUniform(img) && ffmpegPoster(video, still) {
		return nil
	}
	if err := pngToJPEG(p, still); err != nil {
		return err
	}
	render.StampPoster(still, video) // remade when the video changes (no video yet: no stamp)
	return nil
}

// nearlyUniform reports whether a picture is (almost) only its background:
// under 0.3 % of a sample of its pixels stand out (by more than 24 of 255 on
// a channel) from the most common colour. A faint grid or a slide counter
// stays under it; a title is well above it.
func nearlyUniform(img image.Image) bool {
	r := img.Bounds()
	var px [][3]int
	count := map[[3]int]int{}
	for y := r.Min.Y; y < r.Max.Y; y += 4 {
		for x := r.Min.X; x < r.Max.X; x += 4 {
			c, g, b, _ := img.At(x, y).RGBA()
			p := [3]int{int(c >> 8), int(g >> 8), int(b >> 8)}
			px = append(px, p)
			count[p]++
		}
	}
	var bg [3]int
	for p, k := range count {
		if k > count[bg] {
			bg = p
		}
	}
	off := 0
	for _, p := range px {
		if max(absInt(p[0]-bg[0]), absInt(p[1]-bg[1]), absInt(p[2]-bg[2])) > 24 {
			off++
		}
	}
	return len(px) > 0 && float64(off) < 0.003*float64(len(px))
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// pngToJPEG writes the PNG file src as the JPEG file dst.
func pngToJPEG(src, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return err
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 85}); err != nil {
		return err
	}
	return os.WriteFile(dst, b.Bytes(), 0o644)
}

// ffmpegPoster writes the frame at 0.5 s of video (the first one of a
// shorter video) to still as a JPEG; false, quietly, without ffmpeg or when
// ffmpeg cannot read the video. render.MakePoster under si build.
func ffmpegPoster(video, still string) bool {
	ff := tools.Find("ffmpeg")
	if ff == "" {
		return false
	}
	tmp := strings.TrimSuffix(still, ".jpg") + ".part.jpg" // an older still stays until a new one is made
	defer os.Remove(tmp)
	for _, at := range []string{"0.5", "0"} {
		os.Remove(tmp)
		if exec.Command(ff, "-y", "-loglevel", "error", "-ss", at, "-i", video, "-frames:v", "1", "-q:v", "3", tmp).Run() == nil {
			if st, err := os.Stat(tmp); err == nil && st.Size() > 0 {
				render.StampPoster(tmp, video) // the video's fingerprint: remade when it changes
				return os.Rename(tmp, still) == nil
			}
		}
	}
	return false
}

func fileKB(p string) int64 {
	if st, err := os.Stat(p); err == nil {
		return st.Size() / 1024
	}
	return 0
}

var play3DRE = regexp.MustCompile(`<pre[^>]*id="si-play3d"[^>]*>(\d+)</pre>`)

// chromeGL is headless Chrome with software WebGL (SwiftShader through ANGLE),
// for the exports of a 3D map only.
var chromeGL = []string{"--headless=new", "--use-mock-keychain", "--password-store=basic", "--use-gl=angle", "--use-angle=swiftshader", "--enable-unsafe-swiftshader", "--hide-scrollbars"}

// exportMindmap3DMP4 writes <name>.mp4 for a map that starts in 3D: its Play
// (the overview, then each branch with the rest dimmed), each view rendered by
// Chrome's software WebGL, held 2.5 s and dissolving into the next.
func exportMindmap3DMP4(chrome, htmlPath, out, name string, stdout io.Writer) error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("%s", ffmpegHint)
	}
	abs, _ := filepath.Abs(htmlPath)
	gl := append(append([]string{}, chromeGL...), "--window-size=1600,1000")
	url := func(k int) string { return fmt.Sprintf("%s#si-play3d-%d", fileURL(abs), k) }
	run := func(args ...string) ([]byte, error) {
		return cdp.Run(chromeWait, chrome, append(append([]string{}, gl...), args...)...)
	}
	dom, err := run("--virtual-time-budget=8000", "--dump-dom", url(0))
	if err != nil {
		return fmt.Errorf("chrome: %v", err)
	}
	m := play3DRE.FindSubmatch(dom)
	if m == nil {
		return fmt.Errorf("the page did not start its 3D Play (no WebGL?)")
	}
	var n int
	fmt.Sscan(string(m[1]), &n)
	tmp, err := os.MkdirTemp("", "si-play3d-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	var shots []videoFrame
	for k := 0; k < n; k++ {
		p := filepath.Join(tmp, fmt.Sprintf("v%02d.png", k))
		if msg, err := run("--virtual-time-budget=8000", "--screenshot="+p, url(k)); err != nil {
			return fmt.Errorf("view %d: %v %s", k, err, strings.TrimSpace(string(msg)))
		}
		shots = append(shots, videoFrame{PNG: p, Dur: 2.5})
	}
	video, err := withFades(shots, tmp)
	if err != nil {
		return err
	}
	dest := filepath.Join(out, name+".mp4")
	if err := encodeMP4(video, dest); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "  %-28s (mp4, 3D Play, %d views, %d KB)\n", name+".mp4", n, fileKB(dest))
	return nil
}
