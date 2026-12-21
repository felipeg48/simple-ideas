package main

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/cdp"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/serve"
)

// si play --pdf: every slide deck served gets pdfs/<name>.pdf beside it, the
// same PDF si build --pdf makes. A PDF newer than its deck and the deck's
// includes is kept; the missing and stale ones are built one by one in the
// background (a si build of that deck into a temporary folder), with a
// progress line each, while the server already answers. The index links
// every PDF in pdfs/ (serve.index), so a finished one shows on the next load.

// pdfNeeds is which decks under src need a PDF, and how many are fresh.
// ponytail: freshness is the deck and its includes only; a changed picture or
// theme file is not seen (si build --pdf --force, or delete the PDF).
func pdfNeeds(src string) (dir string, stale []*deck.Deck, fresh int) {
	dir = src
	files := []string{src}
	if st, err := os.Stat(src); err == nil && st.IsDir() {
		files, _ = deck.List(src)
	} else {
		dir = filepath.Dir(src)
	}
	for _, f := range files {
		d, err := deck.Parse(f)
		if err != nil || !printsAsSlides(d) {
			continue
		}
		pdf, err := os.Stat(filepath.Join(dir, "pdfs", d.Name+".pdf"))
		if err == nil && pdf.Size() > 0 && !newerThan(append([]string{f}, d.Includes...), pdf.ModTime()) {
			fresh++
			continue
		}
		stale = append(stale, d)
	}
	return dir, stale, fresh
}

// printsAsSlides is si build --pdf's test for the slides PDF (main.go).
func printsAsSlides(d *deck.Deck) bool {
	return (!d.IsDoc() || d.IsArchitecture() || d.IsStatus() || d.Meta.Type == "flashcard" || d.IsGreeting() || d.Meta.Type == "screenplay" || d.Meta.Type == "playscript") && !d.IsInfographic() && !d.IsTimeline()
}

// printsAsDoc reports whether d prints as an A4 document (docPDF): the
// document kinds that have no print path of their own.
func printsAsDoc(d *deck.Deck) bool {
	return d.IsDoc() && !printsAsSlides(d) && !d.IsMindmap() && !d.IsDiagram() && !d.IsTimeline() && !d.IsInfographic()
}

// docPDF prints a document page (an article, a guide or site page) on A4 in
// light mode, as a book's chapters print: the book's margins and the page
// number at the foot.
func docPDF(chrome, htmlPath, pdfPath string, letter bool) error {
	abs, err := filepath.Abs(htmlPath)
	if err != nil {
		return err
	}
	if p, err := filepath.Abs(pdfPath); err == nil {
		pdfPath = p
	}
	c, err := cdp.Launch(chrome, 1200, 900, "--allow-file-access-from-files")
	if err != nil {
		return err
	}
	defer c.Close()
	if _, err := c.OpenPage("", 1200, 900); err != nil {
		return err
	}
	c.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "light"}}}, nil)
	if err := c.Call("Page.navigate", map[string]any{"url": fileURL(abs) + "#print"}, nil); err != nil {
		return err
	}
	waitLoaded(c)
	c.Eval(`document.fonts.ready.then(function(){return 1})`)
	// the page colour to the paper's edge, as the book's PDF does
	c.Eval(`(function(){var d=document,s=d.createElement('style');s.textContent='@page{background:'+getComputedStyle(d.body).backgroundColor+'}html,body{background:transparent!important}';d.head.appendChild(s)})()`)
	time.Sleep(300 * time.Millisecond)
	const mm = 1 / 25.4 // inches
	pw, ph := 210*mm, 297*mm
	if letter { // book.paper: letter
		pw, ph = 8.5, 11
	}
	var r struct{ Data string }
	if err := c.Call("Page.printToPDF", map[string]any{
		"printBackground": true, "paperWidth": pw, "paperHeight": ph,
		"marginTop": 22 * mm, "marginBottom": 24 * mm, "marginLeft": 20 * mm, "marginRight": 20 * mm,
		"displayHeaderFooter": true, "headerTemplate": "<span></span>",
		"footerTemplate":          `<div style="width:100%;text-align:center;font:9pt sans-serif;color:#777"><span class="pageNumber"></span></div>`,
		"generateDocumentOutline": true, "generateTaggedPDF": true,
	}, &r); err != nil {
		return err
	}
	pdf, err := base64.StdEncoding.DecodeString(r.Data)
	if err != nil {
		return err
	}
	return os.WriteFile(pdfPath, pdf, 0o644)
}

func newerThan(files []string, t time.Time) bool {
	for _, f := range files {
		if st, err := os.Stat(f); err == nil && st.ModTime().After(t) {
			return true
		}
	}
	return false
}

// playPDFs builds the stale PDFs, one progress line per deck on out.
func playPDFs(srv *serve.Server, src string, o *options, out io.Writer) {
	dir, stale, fresh := pdfNeeds(src)
	if len(stale) == 0 {
		fmt.Fprintf(out, "pdf: %d up to date in %s\n", fresh, filepath.Join(shown(dir), "pdfs"))
		return
	}
	if findChrome() == "" {
		fmt.Fprintf(out, "pdf: %d to build, but --pdf needs Chrome or Chromium (not found)\n", len(stale))
		return
	}
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintf(out, "pdf: %v\n", err)
		return
	}
	fmt.Fprintf(out, "pdf: %d up to date, building %d in the background\n", fresh, len(stale))
	start, failed := time.Now(), 0
	for i, d := range stale {
		took, err := buildOnePDF(srv, self, dir, d, o)
		state := fmt.Sprintf("%.1fs", took.Seconds())
		if err != nil {
			failed++
			state = "failed: " + err.Error()
		}
		fmt.Fprintf(out, "pdf: %s %d/%d %s.pdf %s\n", progressBar(i+1, len(stale), 20), i+1, len(stale), d.Name, state)
	}
	fmt.Fprintf(out, "pdf: done, %d built, %d failed in %.0fs; reload the index for the PDF badges\n", len(stale)-failed, failed, time.Since(start).Seconds())
}

// buildOnePDF runs si build <deck> --pdf into a temporary folder and copies
// the PDF into dir/pdfs without reloading the page on screen.
func buildOnePDF(srv *serve.Server, self, dir string, d *deck.Deck, o *options) (time.Duration, error) {
	start := time.Now()
	tmp, err := os.MkdirTemp("", "si-play-pdf-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)
	args := []string{"build", d.Path, "--pdf", "--output", tmp}
	if o.theme != "" {
		args = append(args, "--theme", o.theme)
	}
	if o.conf != "" {
		args = append(args, "--conf", o.conf)
	}
	for _, c := range o.css {
		args = append(args, "--css", c)
	}
	cmd := exec.Command(self, args...)
	cmd.Env = append(os.Environ(), "NO_COLOR=1")
	msg, runErr := cmd.CombinedOutput() // a deck with check problems still prints: keep the PDF if there is one
	raw, err := os.ReadFile(filepath.Join(tmp, "pdfs", d.Name+".pdf"))
	if err != nil {
		if runErr == nil {
			runErr = fmt.Errorf("no PDF produced")
		}
		return time.Since(start), fmt.Errorf("%v: %s", runErr, firstProblem(string(msg)))
	}
	srv.Quietly(func() {
		if err = os.MkdirAll(filepath.Join(dir, "pdfs"), 0o755); err == nil {
			err = os.WriteFile(filepath.Join(dir, "pdfs", d.Name+".pdf"), raw, 0o644)
		}
	})
	return time.Since(start), err
}

func progressBar(done, total, width int) string {
	n := done * width / total
	return "[" + strings.Repeat("█", n) + strings.Repeat("░", width-n) + "]"
}

// firstProblem is the first error line of si build's output, else its last line.
func firstProblem(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for _, l := range lines {
		if strings.Contains(l, "error") || strings.Contains(l, "si: pdf") {
			return strings.TrimSpace(l)
		}
	}
	return strings.TrimSpace(lines[len(lines)-1])
}
