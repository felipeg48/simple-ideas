package webdemo

import (
	"fmt"
	"html"
	"strings"
)

// Reel captions (a deck's `captions: words`, filmed with --mp4 --voice):
// short-video captions over the picture, one to three words at a time, the
// word being said in bold and the words still to come dimmed. Word times
// are the narration's, shared by letters (the voices give no word timing).

const reelChunk = 18 // letters on screen at most (one short line)

// reelChunks splits a cue into chunks of at most three words and about
// reelChunk letters, each word timed by its letters.
func reelChunks(c Cue) [][]wordAt {
	ws := wordTimes(caption{c.Text, c.At, c.At + c.Seconds})
	var out [][]wordAt
	var cur []wordAt
	n := 0
	for _, w := range ws {
		l := len([]rune(w.Word))
		if len(cur) > 0 && (len(cur) == 3 || n+1+l > reelChunk) {
			out, cur, n = append(out, cur), nil, 0
		}
		cur = append(cur, w)
		n += l + 1
		if strings.ContainsAny(w.Word[len(w.Word)-1:], ".?!") { // a sentence ends a chunk
			out, cur, n = append(out, cur), nil, 0
		}
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// reelCaptionHTML is a w×h transparent page with words, word k the one said.
func reelCaptionHTML(words []wordAt, k, w, h int, bar bool) string {
	var b strings.Builder
	for i, x := range words {
		cls := "past"
		switch {
		case i == k:
			cls = "now"
		case i > k:
			cls = "next"
		}
		fmt.Fprintf(&b, `<span class="%s">%s</span> `, cls, html.EscapeString(x.Word))
	}
	size := w * 6 / 100
	if bar { // white on a dark bar: reads on any background
		return pageHTML(`<div><span>`+strings.TrimSpace(b.String())+`</span></div>`, fmt.Sprintf(`div{position:fixed;left:5%%;right:5%%;top:%d%%;text-align:center}
div>span{display:inline-block;background:#0b0d12;border-radius:%dpx;padding:%dpx %dpx;font:700 %dpx/1.25 "Inter",system-ui,-apple-system,"Segoe UI",sans-serif;color:#d7dae0;box-shadow:0 8px 30px rgb(0 0 0/.35)}
.now{color:#fff;font-weight:800}.next{color:#7d828c}`, 78, size/3, size/4, size/2, size*9/10))
	}
	return pageHTML(`<div>`+strings.TrimSpace(b.String())+`</div>`, fmt.Sprintf(`div{position:fixed;left:6%%;right:6%%;top:%d%%;text-align:center;
font:600 %dpx/1.2 "Inter",system-ui,-apple-system,"Segoe UI",sans-serif;letter-spacing:-.01em;color:#2a2d33}
.now{font-weight:800;color:#0f1115}.next{color:#a7acb4}`, 76, size))
}

// ReelCaptionPics draw a picture per word of every cue (draw writes the
// page to the i-th file), each on screen while its word is said.
func ReelCaptionPics(cues []Cue, w, h int, bar bool, draw func(page string, i int) (string, error)) ([]Pic, error) {
	var out []Pic
	n := 0
	for _, c := range cues {
		chunks := reelChunks(c)
		for ci, ch := range chunks {
			for k, x := range ch {
				to := c.At + c.Seconds
				switch {
				case k+1 < len(ch):
					to = ch[k+1].At
				case ci+1 < len(chunks):
					to = chunks[ci+1][0].At
				}
				f, err := draw(reelCaptionHTML(ch, k, w, h, bar), n)
				if err != nil {
					return nil, err
				}
				out = append(out, Pic{f, x.At, to})
				n++
			}
		}
	}
	return out, nil
}

// OverlayArgs lay pics (w×h, transparent) over the whole picture of video,
// the sound copied.
func OverlayArgs(video string, w, h int, ps []Pic, out string) []string {
	a := ff("-i", video)
	in, ok := slideshow(pics(ps), w, h)
	if !ok {
		return nil
	}
	a = append(a, in...)
	a = append(a, "-filter_complex", "[0:v][1:v]overlay=0:0:eof_action=pass,setsar=1,format=yuv420p[v]", "-map", "[v]", "-map", "0:a?", "-c:a", "copy")
	return append(a, append(h264, out)...)
}
