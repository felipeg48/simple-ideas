package studio

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/diagram"
	"github.com/felipeg48/simple-ideas/internal/render"
)

// The Diagram view: the canvas (dgcanvas, with diagram-edit.js) sends ops;
// POST diagram applies one to the diagram fence holding the line through
// internal/diagram and answers with the new text, the figure to draw and
// the selection's lines for the panel. The UI puts the text in the editor as
// one undoable change; nothing here writes files.

type diagramReq struct {
	Path   string      `json:"path"`
	Text   string      `json:"text"`
	Line   int         `json:"line"` // the fence holding this line (0: a diagram page's first)
	Select string      `json:"select"`
	Op     *diagram.Op `json:"op"`
}

type dgLine struct {
	N    int    `json:"n"` // 0-based in the body
	Text string `json:"text"`
}

func (a *api) diagram(w http.ResponseWriter, r *http.Request) {
	var req diagramReq
	if !decode(w, r, &req) {
		return
	}
	abs, ok := a.resolve(w, req.Path)
	if !ok {
		return
	}
	text := req.Text
	f, ok := diagram.FenceAt(text, req.Line)
	if !ok {
		fail(w, http.StatusUnprocessableEntity, "no diagram fence at that line")
		return
	}
	sel := req.Select
	if req.Op != nil {
		info, body := f.Info, f.Body
		if req.Op.Kind == "option" {
			info = diagram.SetOption(f.Info, req.Op.Field, req.Op.Value)
		} else {
			if op := req.Op; op.Kind == "place" && op.Value == "" && (op.X != 0 || op.Y != 0) { // a drop: the cell under the box's centre
				if dg, _ := deck.ParseDiagram(f.Lang, render.FenceOptions(f.Info), f.Body); dg != nil && dg.Cell != nil {
					c, r := dg.Cell(op.Name, op.X, op.Y)
					op.Value = fmt.Sprintf("%d,%d", c, r)
				}
			}
			b, s, err := diagram.Apply(f.Lang, f.Body, *req.Op)
			if err != nil {
				fail(w, http.StatusUnprocessableEntity, err.Error())
				return
			}
			body, sel = b, s
		}
		text = f.Replace(text, info, body)
		f, _ = diagram.FenceAt(text, f.Start+1)
	}
	d, err := deck.ParseSource(abs, text, deck.Meta{Type: "deck"})
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	html, probs := render.DiagramEdit(d, f.Lang, f.Info, f.Body, render.Options{Media: render.MediaInline})
	lines := []dgLine{}
	all := []dgLine{}
	for i, l := range strings.Split(f.Body, "\n") {
		all = append(all, dgLine{i, l})
	}
	for _, i := range diagram.Lines(f.Body, sel) {
		lines = append(lines, all[i])
	}
	if probs == nil {
		probs = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"text": text, "html": html, "kind": f.Lang, "info": f.Info,
		"fenceLine": f.Start + 1, "select": sel, "lines": lines, "all": all, "problems": probs,
		"options": render.FenceOptions(f.Info)})
}

// diagramExport writes the fence holding the line as a picture or a film
// beside the file (<name>-<kind>.png|svg|gif|mp4): the fence alone on a
// `type: diagram` page, built by si build in a scratch folder.
func (a *api) diagramExport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path   string `json:"path"`
		Text   string `json:"text"`
		Line   int    `json:"line"`
		Format string `json:"format"`
	}
	if !decode(w, r, &req) {
		return
	}
	abs, ok := a.resolve(w, req.Path)
	if !ok {
		return
	}
	switch req.Format {
	case "png", "svg", "gif", "mp4":
	default:
		fail(w, http.StatusBadRequest, "format is png, svg, gif or mp4")
		return
	}
	f, ok := diagram.FenceAt(req.Text, req.Line)
	if !ok {
		fail(w, http.StatusUnprocessableEntity, "no diagram fence at that line")
		return
	}
	if a.run == nil {
		fail(w, http.StatusNotImplemented, "exports are not available")
		return
	}
	base := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
	front := "---\ntype: diagram\ntitle: " + strconv.Quote(base) + "\n"
	if d, err := deck.ParseSource(abs, req.Text, deck.Meta{Type: "deck"}); err == nil && d.Meta.Theme != "" && !strings.ContainsAny(d.Meta.Theme, "./\\") {
		front += "theme: " + d.Meta.Theme + "\n" // a built-in theme; a theme file stays with its deck
	}
	tmp, err := os.MkdirTemp("", "si-dg-export-")
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer os.RemoveAll(tmp)
	name := base + "-" + f.Lang
	page := filepath.Join(tmp, name+".md")
	if err := os.WriteFile(page, []byte(front+"---\n\n"+strings.TrimSpace(f.Info)+"\n"+f.Body+"\n```\n"), 0o644); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	var out bytes.Buffer
	code := a.run([]string{"build", page, "--" + req.Format, "-o", filepath.Join(tmp, "out")}, &out)
	file := name + "." + req.Format
	if code == 0 {
		b, err := os.ReadFile(filepath.Join(tmp, "out", file))
		if err == nil {
			err = os.WriteFile(filepath.Join(filepath.Dir(abs), file), b, 0o644)
		}
		if err != nil {
			code = 1
			fmt.Fprintf(&out, "si: %v\n", err)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": code, "output": out.String(), "file": file})
}

// diagramCopy answers the fence holding the line as Mermaid or PlantUML
// text (diagram.Export) with what that format cannot say; the UI copies it.
func (a *api) diagramCopy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path   string `json:"path"`
		Text   string `json:"text"`
		Line   int    `json:"line"`
		Format string `json:"format"`
	}
	if !decode(w, r, &req) {
		return
	}
	if _, ok := a.resolve(w, req.Path); !ok {
		return
	}
	f, ok := diagram.FenceAt(req.Text, req.Line)
	if !ok {
		fail(w, http.StatusUnprocessableEntity, "no diagram fence at that line")
		return
	}
	out, warns, err := diagram.Export(f.Info+"\n"+f.Body+"\n```\n", req.Format)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	prefix := fmt.Sprintf("diagram 1 (%s): ", f.Lang)
	for i, x := range warns {
		warns[i] = strings.TrimPrefix(x, prefix)
	}
	if len(out) == 0 {
		name := map[string]string{"mermaid": "Mermaid", "plantuml": "PlantUML"}[req.Format]
		fail(w, http.StatusUnprocessableEntity, "a "+f.Lang+" fence cannot be written as "+name+": "+strings.TrimPrefix(warns[len(warns)-1], "not written: ")) // the last says why
		return
	}
	if warns == nil {
		warns = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"text": out[0].Text, "warnings": warns, "kind": f.Lang})
}

// dgcanvas is the Diagram view's canvas page (the UI sends the figure).
func (a *api) dgcanvas(w http.ResponseWriter, r *http.Request) {
	abs, ok := a.resolve(w, r.URL.Query().Get("path"))
	if !ok {
		return
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	d, err := deck.ParseSource(abs, string(raw), deck.Meta{Type: "deck"})
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(render.DiagramCanvas(d, render.Options{Media: render.MediaInline}))
}
