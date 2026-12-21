package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/bookexport"
	"github.com/felipeg48/simple-ideas/internal/cdp"
)

// Pictures of the figures si draws (charts, scenes, stage and flow diagrams,
// mind maps, timelines) for the book exports (--md --docx --rtf --epub): each
// fence is built on a page of its own, in its folder so its paths resolve,
// and headless Chrome takes a picture of it at its last step. A fence that
// does not draw stays a placeholder.

// figureLangs are the fences drawn as pictures; Mermaid needs the network
// (and Markdown keeps its fence), quizzes, polls and videos are no pictures.
var figureLangs = map[string]bool{"chart": true, "scene": true, "stage": true, "mindmap": true, "timeline": true, "flow": true}

// drawFigures turns the book's drawable placeholders into Image blocks whose
// PNGs it writes into dir. It returns how many it drew.
func drawFigures(b *bookexport.Book, chrome, theme, dir string, stderr io.Writer) int {
	var figs []*bookexport.Block
	var walk func([]bookexport.Block)
	walk = func(bs []bookexport.Block) {
		for i := range bs {
			if bs[i].Kind == bookexport.Placeholder && figureLangs[bs[i].Lang] && bs[i].Dir != "" {
				figs = append(figs, &bs[i])
			}
			for _, it := range bs[i].Items {
				walk(it)
			}
			walk(bs[i].Blocks)
		}
	}
	walk(b.Colophon)
	for c := range b.Chapters {
		walk(b.Chapters[c].Blocks)
	}
	if len(figs) == 0 {
		return 0
	}
	byDir := map[string][]int{}
	var dirs []string
	for i, f := range figs {
		if byDir[f.Dir] == nil {
			dirs = append(dirs, f.Dir)
		}
		byDir[f.Dir] = append(byDir[f.Dir], i)
	}
	c, err := cdp.Launch(chrome, 1280, 900, "--allow-file-access-from-files")
	if err != nil {
		fmt.Fprintf(stderr, "si: figures stay placeholders: %v\n", err)
		return 0
	}
	defer c.Close()
	c.Scale = 2
	if _, err := c.OpenPage("", 1280, 900); err != nil {
		fmt.Fprintf(stderr, "si: figures stay placeholders: %v\n", err)
		return 0
	}
	c.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}, {"name": "prefers-color-scheme", "value": "light"}}}, nil)
	drew := 0
	for _, d := range dirs {
		drew += drawFiguresIn(c, figs, byDir[d], d, theme, dir, stderr)
	}
	return drew
}

// drawFiguresIn builds the figures of one folder as one page (each after a
// marker paragraph) and takes a picture of each.
func drawFiguresIn(c *cdp.Client, figs []*bookexport.Block, idx []int, src, theme, dir string, stderr io.Writer) int {
	var md strings.Builder
	md.WriteString("---\ntype: article\ntitle: Figures\n")
	if theme != "" {
		fmt.Fprintf(&md, "theme: %s\n", theme)
	}
	md.WriteString("---\n\n")
	for _, i := range idx {
		f := figs[i]
		fence := "```"
		for strings.Contains(f.Text, fence) {
			fence += "`"
		}
		fmt.Fprintf(&md, "SIFIG%d\n\n%s%s\n%s\n%s\n\n", i, fence, f.Info, f.Text, fence)
	}
	// in the figures' own folder, so their relative files (maps, pictures) resolve
	page := filepath.Join(src, fmt.Sprintf("si-figures-%d.md", os.Getpid()))
	if err := os.WriteFile(page, []byte(md.String()), 0o644); err != nil {
		fmt.Fprintf(stderr, "si: figures stay placeholders: %v\n", err)
		return 0
	}
	defer os.Remove(page)
	built := filepath.Join(dir, "page")
	if code := run([]string{"build", page, "--output", built}, io.Discard, io.Discard); code != 0 {
		fmt.Fprintf(stderr, "si: figures in %s stay placeholders (they did not build)\n", src)
		return 0
	}
	html := filepath.Join(built, strings.TrimSuffix(filepath.Base(page), ".md")+".html")
	abs, _ := filepath.Abs(html)
	if err := c.Call("Page.navigate", map[string]any{"url": fileURL(abs)}, nil); err != nil {
		return 0
	}
	waitLoaded(c)
	c.Eval(hideChrome + `;(function(){var s=document.createElement('style');s.textContent='.si-chart-nav,.si-scene-nav,.si-mm-tools,.si-doc-find,.si-doc-head,.si-doc-side,.si-doc-toc{display:none!important}';document.head.appendChild(s)})()`)
	time.Sleep(600 * time.Millisecond) // charts, maps and scenes settle
	drew := 0
	for _, i := range idx {
		// the block after the marker, at its last step (a chart or scene in a page steps with ← →)
		raw, err := c.Eval(fmt.Sprintf(`(function(){var p=[].find.call(document.querySelectorAll('p'),function(p){return p.textContent.trim()==='SIFIG%d'});if(!p)return null;var e=p.nextElementSibling;if(!e)return null;
p.style.display='none';
var one=function(sel){return e.matches(sel)?e:e.querySelector(sel)},ch=one('.si-chart'),sc=one('.si-scene');
if(ch&&ch.siChart)ch.siChart.show(ch.siChart.frames.length-1,false);if(sc&&sc.siScene)sc.siScene.set(sc.siScene.n);
e.scrollIntoView();var r=e.getBoundingClientRect();return {x:r.left+scrollX,y:r.top+scrollY,w:r.width,h:r.height}})()`, i))
		var r *struct{ X, Y, W, H float64 }
		if err != nil || json.Unmarshal(raw, &r) != nil || r == nil || r.W < 8 || r.H < 8 {
			continue
		}
		time.Sleep(300 * time.Millisecond)
		var shot struct{ Data string }
		if err := c.CallIn(c.Session, "Page.captureScreenshot", map[string]any{"format": "png", "captureBeyondViewport": true,
			"clip": map[string]any{"x": r.X, "y": r.Y, "width": r.W, "height": r.H, "scale": 1}}, &shot); err != nil {
			continue
		}
		png, err := base64.StdEncoding.DecodeString(shot.Data)
		if err != nil || len(png) == 0 {
			continue
		}
		p := filepath.Join(dir, fmt.Sprintf("figure-%d.png", i+1))
		if os.WriteFile(p, png, 0o644) != nil {
			continue
		}
		f := figs[i]
		*f = bookexport.Block{Kind: bookexport.Image, Src: p, Alt: strings.ToUpper(bookexport.Drawn(f.Lang)[:1]) + bookexport.Drawn(f.Lang)[1:]}
		drew++
	}
	return drew
}
