package webdemo

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The video side of si demo run: screencast frames laid out at 30 fps (long
// waits fast-forwarded), the voice mixed under, in the captions variant the
// picture shrunk over a band where the captions go, the features joined into
// all.mp4 with a title card and a chapter each. Every ffmpeg call gets
// -nostdin (it runs in a loop) and plain -filter_complex text (ffmpeg 9 has
// no -filter_complex_script).

const fps = 30

// cardSeconds is how long a feature's title card stays in all.mp4.
const cardSeconds = 3.0

// frame is a screencast frame and when it came, in seconds since the clip
// started.
type frame struct {
	File string
	At   float64
}

// sequence links frames into a 30 fps image sequence (seq00000.jpg …) of the
// d seconds of the take as the video plays them (fs: the stretches played
// faster): output frame k shows the last frame that came at or before the
// take time it maps to. fx (nil: none) adds the take's transitions and camera
// moves (effects.go); a w×h frame. It returns the ffmpeg input pattern and the
// number of frames.
func sequence(frames []frame, d float64, fs []fast, dir string, fx *effects, w, h int) (string, int, error) {
	if len(frames) == 0 {
		return "", 0, fmt.Errorf("no frames were filmed")
	}
	sort.SliceStable(frames, func(i, j int) bool { return frames[i].At < frames[j].At })
	if !fx.none() {
		shots := plan(frames, d, fs, fx, w, h)
		return filepath.Join(dir, "seq%05d.jpg"), len(shots), drawShots(frames, shots, fx.view, dir)
	}
	n := max(1, int(outT(fs, d)*fps+.5))
	j := 0
	for k := 0; k < n; k++ {
		t := inT(fs, float64(k)/fps)
		for j+1 < len(frames) && frames[j+1].At <= t {
			j++
		}
		dst := filepath.Join(dir, fmt.Sprintf("seq%05d.jpg", k))
		if err := os.Link(frames[j].File, dst); err != nil {
			raw, err := os.ReadFile(frames[j].File)
			if err != nil {
				return "", 0, err
			}
			if err := os.WriteFile(dst, raw, 0o644); err != nil {
				return "", 0, err
			}
		}
	}
	return filepath.Join(dir, "seq%05d.jpg"), n, nil
}

// span is a stretch of a take, in seconds since it started.
type span struct{ From, To float64 }

// fast is a stretch of the take the video plays X times faster.
type fast struct {
	From, To float64
	X        int
}

// ffMost is how long a fast-forwarded stretch lasts at most, once sped up.
const ffMost = 2.0

// fastForward picks the stretches of a d-second take to play faster: each
// wait beyond its first after seconds, never under the narration (the voice
// plays at its own pace over the picture at its own pace), sped up so it
// lasts ffMost seconds at most. after <= 0: none.
func fastForward(waits, spoken []span, after, d float64) []fast {
	if after <= 0 {
		return nil
	}
	var cand []span
	for _, w := range waits {
		if from, to := w.From+after, min(w.To, d); from < to {
			cand = append(cand, span{from, to})
		}
	}
	for _, v := range spoken {
		var keep []span
		for _, c := range cand {
			if v.To <= c.From || v.From >= c.To {
				keep = append(keep, c)
				continue
			}
			if c.From < v.From {
				keep = append(keep, span{c.From, v.From})
			}
			if v.To < c.To {
				keep = append(keep, span{v.To, c.To})
			}
		}
		cand = keep
	}
	sort.Slice(cand, func(i, j int) bool { return cand[i].From < cand[j].From })
	var fs []fast
	for _, c := range cand {
		if x := int(math.Ceil((c.To - c.From) / ffMost)); x >= 2 {
			fs = append(fs, fast{c.From, c.To, x})
		}
	}
	return fs
}

// outT is where take time t falls in the video.
func outT(fs []fast, t float64) float64 {
	o := t
	for _, f := range fs {
		if t > f.From {
			o -= (min(t, f.To) - f.From) * (1 - 1/float64(f.X))
		}
	}
	return o
}

// inT is the take time video time o shows (outT's inverse).
func inT(fs []fast, o float64) float64 {
	shift := 0.0
	for _, f := range fs {
		start := f.From - shift
		if o < start {
			break
		}
		l := f.To - f.From
		if o < start+l/float64(f.X) {
			return f.From + (o-start)*float64(f.X)
		}
		shift += l - l/float64(f.X)
	}
	return o + shift
}

var ffHead = []string{"-nostdin", "-y", "-hide_banner", "-loglevel", "error"}

func ff(a ...string) []string { return append(append([]string(nil), ffHead...), a...) }

// outSize is the last filter of a clip: frames k times the viewport's size
// (a supersampled take) scaled down to it with lanczos, to even sizes.
func outSize(k int) string {
	return fmt.Sprintf("scale=trunc(iw/%d/2)*2:trunc(ih/%d/2)*2:flags=lanczos:out_range=tv,setsar=1,format=yuv420p", max(k, 1), max(k, 1))
}

var h264 = []string{"-c:v", "libx264", "-preset", "medium", "-crf", "20", "-threads", "8", "-g", "60", "-r", fmt.Sprint(fps), "-movflags", "+faststart"}

// caption is one caption on screen: its words and when.
type caption struct {
	Text     string
	From, To float64
}

// pic is a picture the size of the frame, transparent around what it draws
// (a caption, a fast-forward badge), over the video from From to To.
type pic struct {
	PNG      string
	From, To float64
}

// The captions variant: the picture shrinks to picScale of the frame, picTop
// below its top edge, centered, on bandColor; the captions go in the band
// under it (1 - picTop - picScale of the height).
const (
	picScale  = 0.85
	picTop    = 0.02
	bandColor = "0x111318"
)

func even(f float64) int { return int(f/2) * 2 }

// band is the filter that lays an inW×inH picture into the top of an
// outW×outH frame for the captions variant, its aspect kept (a cropped region
// is narrower than the frame: it is centered, the rest of the band colour).
func band(inW, inH, outW, outH int) string {
	sh := even(float64(outH) * picScale)
	sw := even(float64(inW) * float64(sh) / float64(inH))
	if sw > outW { // a wide region: fit the width instead
		sw = even(float64(outW))
		sh = even(float64(inH) * float64(sw) / float64(inW))
	}
	return fmt.Sprintf("scale=%d:%d,pad=%d:%d:%d:%d:color=%s", sw, sh, outW, outH, (outW-sw)/2, even(float64(outH)*picTop), bandColor)
}

// videoArgs encode the sequence of w×h frames with the badges over it. cr
// crops every frame (and the badges, drawn at frame size) to a region: the
// clip is then the region's size. thirds (lower thirds) are laid after the
// crop, uncut: drawn at the region's size when cropped, so none is cut off. With caps, the picture (the region when
// cropped) shrinks into the top of the w×h frame (band), the captions go under
// it and wav is the voice: the captions variant. Frames, badges and captions
// are k times the viewport's size (cr in frame pixels); the clip is scaled
// down k times at the end (outSize).
func videoArgs(pattern string, w, h, k int, cr *rect, badges, thirds, caps []pic, wav, out string) []string {
	evenSize := outSize(k)
	a := ff("-framerate", fmt.Sprint(fps), "-i", pattern)
	cw, ch := w, h
	crop := ""
	if cr != nil {
		cw, ch = cr.W, cr.H
		crop = fmt.Sprintf("crop=%d:%d:%d:%d,", cr.W, cr.H, cr.X, cr.Y)
	}
	if len(badges) == 0 && len(thirds) == 0 && len(caps) == 0 && wav == "" {
		return append(append(a, "-vf", crop+evenSize), append(h264, out)...)
	}
	var g strings.Builder
	last, in := "0:v", 1
	if cr != nil {
		fmt.Fprintf(&g, "[0:v]crop=%d:%d:%d:%d[c0];", cr.W, cr.H, cr.X, cr.Y)
		last = "c0"
	}
	// lay overlays each picture; crop'd ones are cut to the region first so
	// they line up with the cropped base (a badge outside the region drops off).
	lay := func(ps []pic, cropInput bool) {
		for _, p := range ps {
			a = append(a, "-i", p.PNG)
			src := fmt.Sprintf("%d:v", in)
			if cropInput {
				fmt.Fprintf(&g, "[%d:v]crop=%d:%d:%d:%d[p%d];", in, cr.W, cr.H, cr.X, cr.Y, in)
				src = fmt.Sprintf("p%d", in)
			}
			fmt.Fprintf(&g, "[%s][%s]overlay=0:0:enable='between(t,%.3f,%.3f)'[o%d];", last, src, p.From, p.To, in)
			last = fmt.Sprintf("o%d", in)
			in++
		}
	}
	lay(badges, cr != nil)
	lay(thirds, false)
	if len(caps) > 0 {
		fmt.Fprintf(&g, "[%s]%s[band];", last, band(cw, ch, w, h))
		last = "band"
		// the captions are drawn at frame size, over the w×h band; one input when they follow each other
		if s, ok := slideshow(caps, w, h); ok {
			a = append(a, s...)
			fmt.Fprintf(&g, "[band][%d:v]overlay=0:0:eof_action=pass[o%d];", in, in)
			last = fmt.Sprintf("o%d", in)
			in++
		} else {
			lay(caps, false)
		}
	}
	fmt.Fprintf(&g, "[%s]%s[v]", last, evenSize)
	if wav != "" {
		a = append(a, "-i", wav)
	}
	a = append(a, "-filter_complex", g.String(), "-map", "[v]")
	if wav != "" {
		a = append(append(a, "-map", fmt.Sprintf("%d:a", in)), aac...)
		a = append(a, "-shortest")
	}
	return append(a, append(h264, out)...)
}

var aac = []string{"-c:a", "aac", "-b:a", "128k", "-ar", "48000", "-ac", "2"}

// muxArgs put the voice under the silent clip.
func muxArgs(video, wav, out string) []string {
	a := ff("-i", video, "-i", wav, "-map", "0:v", "-map", "1:a", "-c:v", "copy")
	return append(append(a, aac...), "-shortest", "-movflags", "+faststart", out)
}

// m4aArgs encode the voice alone.
func m4aArgs(wav, out string) []string {
	return append(ff("-i", wav, "-vn", "-c:a", "aac", "-b:a", "128k"), out)
}

// part is one feature in all.mp4: its title card and its clip; or, with
// Hold, a card alone for Hold seconds (the brand's intro: and outro:).
type part struct {
	Name, Card, Clip string
	Seconds          float64 // the clip's length
	Hold             float64 // > 0: a card alone, for this long
}

// cardLen is how long the part's card shows.
func (p part) cardLen() float64 {
	if p.Hold > 0 {
		return p.Hold
	}
	return cardSeconds
}

// clipLen is the clip's length in whole frames (0: a card alone).
func (p part) clipLen() float64 {
	if p.Hold > 0 {
		return 0
	}
	return float64(max(1, int(p.Seconds*fps+.5))) / fps
}

// allArgs join the parts, each clip after its card (silent), into one video
// with the chapters in meta. Every card and clip is fitted into the tw×th
// frame (region clips are smaller: they are centered, letterboxed) so concat
// sees one size. A transition other than cut overlaps each card and clip with
// the next (xfade): the outgoing one is held tr.Dur longer, so every part
// starts where it did with cuts and the chapters keep their times.
func allArgs(parts []part, tw, th int, tr Transition, meta, out string) []string {
	if tr.Kind != "cut" && tr.Dur > 0 {
		return xfadeArgs(parts, tw, th, tr, meta, out)
	}
	tw, th = tw&^1, th&^1
	fit := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease:flags=lanczos,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:color=black,setsar=1,format=yuv420p", tw, th, tw, th)
	a := ff()
	var g strings.Builder
	var cat strings.Builder
	in, n := 0, 0
	for i, p := range parts {
		a = append(a, "-loop", "1", "-framerate", fmt.Sprint(fps), "-t", fmt.Sprint(p.cardLen()), "-i", p.Card,
			"-f", "lavfi", "-t", fmt.Sprint(p.cardLen()), "-i", "anullsrc=r=48000:cl=stereo")
		fmt.Fprintf(&g, "[%d:v]%s,fps=%d[cv%d];[%d:a]aformat=sample_rates=48000:channel_layouts=stereo[ca%d];", in, fit, fps, i, in+1, i)
		fmt.Fprintf(&cat, "[cv%d][ca%d]", i, i)
		in, n = in+2, n+1
		if p.Hold > 0 {
			continue
		}
		a = append(a, "-i", p.Clip)
		fmt.Fprintf(&g, "[%d:v]%s,fps=%d[fv%d];[%d:a]aresample=48000,aformat=sample_rates=48000:channel_layouts=stereo[fa%d];", in, fit, fps, i, in, i)
		fmt.Fprintf(&cat, "[fv%d][fa%d]", i, i)
		in, n = in+1, n+1
	}
	fmt.Fprintf(&g, "%sconcat=n=%d:v=1:a=1[v][a]", cat.String(), n)
	a = append(a, "-i", meta, "-filter_complex", g.String(), "-map", "[v]", "-map", "[a]", "-map_metadata", fmt.Sprint(in), "-map_chapters", fmt.Sprint(in))
	a = append(a, h264[:10]...) // codec, preset, crf, threads, keyframes
	return append(append(a, aac...), "-r", fmt.Sprint(fps), "-movflags", "+faststart", out)
}

// xfadeNames are the xfade transitions for si's names (pop has none: a fade).
var xfadeNames = map[string]string{"fade": "fade", "pop": "fade", "zoom": "zoomin", "circle": "circleopen",
	"slide-left": "slideleft", "slide-right": "slideright", "slide-up": "slideup", "slide-down": "slidedown",
	"wipe-left": "wipeleft", "wipe-right": "wiperight", "wipe-up": "wipeup", "wipe-down": "wipedown"}

// xfadeArgs is allArgs with transitions: card, clip, card, clip … each
// (but the last) held tr.Dur longer and blended into the next at the time
// it would have ended; the sound is concatenated as with cuts.
func xfadeArgs(parts []part, tw, th int, tr Transition, meta, out string) []string {
	tw, th = tw&^1, th&^1
	fit := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease:flags=lanczos,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:color=black,setsar=1,format=yuv420p", tw, th, tw, th)
	name := xfadeNames[tr.Kind]
	if name == "" {
		name = "fade"
	}
	a := ff()
	var g, cat strings.Builder
	in := 0
	var segs []string // the video segments in order
	var lens []float64
	n := 0
	for i, p := range parts {
		hold := p.cardLen() + tr.Dur
		if i == len(parts)-1 && p.Hold > 0 {
			hold = p.Hold // the outro: nothing comes after it
		}
		a = append(a, "-loop", "1", "-framerate", fmt.Sprint(fps), "-t", fmt.Sprintf("%.3f", hold), "-i", p.Card,
			"-f", "lavfi", "-t", fmt.Sprint(p.cardLen()), "-i", "anullsrc=r=48000:cl=stereo")
		fmt.Fprintf(&g, "[%d:v]%s,fps=%d,settb=1/%d[cv%d];[%d:a]aformat=sample_rates=48000:channel_layouts=stereo[ca%d];", in, fit, fps, fps, i, in+1, i)
		fmt.Fprintf(&cat, "[ca%d]", i)
		segs = append(segs, fmt.Sprintf("cv%d", i))
		lens = append(lens, p.cardLen())
		in, n = in+2, n+1
		if p.Hold > 0 {
			continue
		}
		a = append(a, "-i", p.Clip)
		pad := ""
		if i < len(parts)-1 {
			pad = fmt.Sprintf(",tpad=stop_mode=clone:stop_duration=%.3f", tr.Dur)
		}
		fmt.Fprintf(&g, "[%d:v]%s,fps=%d%s,settb=1/%d[fv%d];[%d:a]aresample=48000,aformat=sample_rates=48000:channel_layouts=stereo[fa%d];", in, fit, fps, pad, fps, i, in, i)
		fmt.Fprintf(&cat, "[fa%d]", i)
		segs = append(segs, fmt.Sprintf("fv%d", i))
		lens = append(lens, p.clipLen())
		in, n = in+1, n+1
	}
	last, t := segs[0], 0.0
	for k := 1; k < len(segs); k++ {
		t += lens[k-1]
		fmt.Fprintf(&g, "[%s][%s]xfade=transition=%s:duration=%.3f:offset=%.3f[x%d];", last, segs[k], name, tr.Dur, t, k)
		last = fmt.Sprintf("x%d", k)
	}
	fmt.Fprintf(&g, "[%s]null[v];%sconcat=n=%d:v=0:a=1[a]", last, cat.String(), n)
	a = append(a, "-i", meta, "-filter_complex", g.String(), "-map", "[v]", "-map", "[a]", "-map_metadata", fmt.Sprint(in), "-map_chapters", fmt.Sprint(in))
	a = append(a, h264[:10]...)
	return append(append(a, aac...), "-r", fmt.Sprint(fps), "-movflags", "+faststart", out)
}

// chapter is one feature's place in all.mp4.
type chapter struct {
	Title      string
	Start, End float64
	Clip       float64 // where its clip starts (after its title card)
}

// chapters places the parts: each chapter starts at its card. An intro card
// belongs to the first chapter (chapters start at 0:00), an outro card to the
// last.
func chapters(parts []part) []chapter {
	var cs []chapter
	t, lead := 0.0, -1.0
	for _, p := range parts {
		if p.Hold > 0 {
			if len(cs) > 0 {
				cs[len(cs)-1].End += p.Hold
			} else if lead < 0 {
				lead = t
			}
			t += p.Hold
			continue
		}
		start := t
		if lead >= 0 {
			start, lead = lead, -1
		}
		d := cardSeconds + p.clipLen()
		cs = append(cs, chapter{p.Name, start, t + d, t + cardSeconds})
		t += d
	}
	return cs
}

// joinCaptions puts each clip's captions on all.mp4's clock: after the
// title card of its chapter.
func joinCaptions(cs []chapter, caps [][]caption) []caption {
	var all []caption
	for i, c := range cs {
		for _, k := range caps[i] {
			all = append(all, caption{k.Text, c.Clip + k.From, c.Clip + k.To})
		}
	}
	return all
}

// ffmetadata is the chapters as an FFMETADATA1 file.
func ffmetadata(title string, cs []chapter) string {
	esc := strings.NewReplacer(`\`, `\\`, "=", `\=`, ";", `\;`, "#", `\#`, "\n", `\`+"\n")
	var b strings.Builder
	b.WriteString(";FFMETADATA1\n")
	if title != "" {
		fmt.Fprintf(&b, "title=%s\n", esc.Replace(title))
	}
	for _, c := range cs {
		fmt.Fprintf(&b, "\n[CHAPTER]\nTIMEBASE=1/1000\nSTART=%d\nEND=%d\ntitle=%s\n", int(c.Start*1000+.5), int(c.End*1000+.5), esc.Replace(c.Title))
	}
	return b.String()
}

// youtube is chapters.txt: one `0:00 Title` line per chapter.
func youtube(cs []chapter) string {
	var b strings.Builder
	for _, c := range cs {
		s := int(c.Start)
		if s >= 3600 {
			fmt.Fprintf(&b, "%d:%02d:%02d %s\n", s/3600, s/60%60, s%60, c.Title)
		} else {
			fmt.Fprintf(&b, "%d:%02d %s\n", s/60, s%60, c.Title)
		}
	}
	return b.String()
}

// captionMax is the most a caption holds: two lines of captionLine.
const (
	captionLine = 42
	captionMax  = 2 * captionLine
)

// captions splits a Say: line spoken from at for secs into captions of at
// most two lines, each on screen for its share of the words.
func captions(text string, at, secs float64) []caption {
	words := strings.Fields(text)
	var chunks []string
	cur := ""
	for i, w := range words {
		if cur != "" && len(cur)+1+len(w) > captionMax {
			chunks, cur = append(chunks, cur), ""
		}
		if cur == "" {
			cur = w
		} else {
			cur += " " + w
		}
		// a sentence end past half a caption is a good place to break
		if end := strings.HasSuffix(w, ".") || strings.HasSuffix(w, "?") || strings.HasSuffix(w, "!"); end && len(cur) > captionMax/2 && i < len(words)-1 {
			chunks, cur = append(chunks, cur), ""
		}
	}
	if cur != "" {
		chunks = append(chunks, cur)
	}
	total := 0
	for _, c := range chunks {
		total += len(c)
	}
	var out []caption
	t := at
	for _, c := range chunks {
		d := secs * float64(len(c)) / float64(total)
		out = append(out, caption{Text: c, From: t, To: t + d})
		t += d
	}
	return out
}

// wrap breaks a caption into lines of at most captionLine (two at most).
func wrap(s string) []string {
	if len(s) <= captionLine {
		return []string{s}
	}
	// the space nearest the middle that leaves both lines short enough
	best := -1
	for i := range s {
		if s[i] == ' ' && (best < 0 || abs(i-len(s)/2) < abs(best-len(s)/2)) {
			best = i
		}
	}
	if best < 0 {
		return []string{s}
	}
	return []string{s[:best], s[best+1:]}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// srt is the captions as SubRip.
func srt(cs []caption) string {
	var b strings.Builder
	for i, c := range cs {
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, stamp(c.From, ","), stamp(c.To, ","), strings.Join(wrap(c.Text), "\n"))
	}
	return b.String()
}

// Cue is a line said from At for Seconds.
type Cue struct {
	Text        string
	At, Seconds float64
}

// VTT is WebVTT captions for cues, each split into captions of at most two
// lines like a take's (si build --mp4 --voice writes it beside the video).
func VTT(cues []Cue) string {
	var cs []caption
	for _, c := range cues {
		cs = append(cs, captions(c.Text, c.At, c.Seconds)...)
	}
	return vtt(cs)
}

// vtt is the captions as WebVTT (what a browser's <track> reads).
func vtt(cs []caption) string {
	var b strings.Builder
	b.WriteString("WEBVTT\n\n")
	for _, c := range cs {
		fmt.Fprintf(&b, "%s --> %s\n%s\n\n", stamp(c.From, "."), stamp(c.To, "."), strings.Join(wrap(c.Text), "\n"))
	}
	return b.String()
}

// stamp is t as hh:mm:ss<sep>mmm.
func stamp(t float64, sep string) string {
	ms := int(t*1000 + .5)
	return fmt.Sprintf("%02d:%02d:%02d%s%03d", ms/3600000, ms/60000%60, ms/1000%60, sep, ms%1000)
}
