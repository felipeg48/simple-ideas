package studio

import (
	"net/http"
	"os"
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
