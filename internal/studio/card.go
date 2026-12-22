package studio

import (
	"bytes"
	"net/http"
	"path"
	"path/filepath"
	"strings"
)

// The Card view (web/studio/src/card-editor.tsx) edits a greeting card's
// front matter and parts in the editor's text. POST card/export builds the
// card into exports/ beside it: png (the front and the inside), mp4 or gif
// (the card opening), pdf (A5 sheets) or fold (one A4 sheet to fold).
func (a *api) cardExport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path   string `json:"path"`
		Format string `json:"format"`
	}
	if !decode(w, r, &req) {
		return
	}
	abs, ok := a.resolve(w, req.Path)
	if !ok {
		return
	}
	flag := map[string]string{"png": "--png", "mp4": "--mp4", "gif": "--gif", "pdf": "--pdf", "fold": "--pdf=fold"}[req.Format]
	if flag == "" {
		fail(w, http.StatusBadRequest, "format is png, mp4, gif, pdf or fold")
		return
	}
	if a.run == nil {
		fail(w, http.StatusNotImplemented, "exports are not available")
		return
	}
	dir := filepath.Join(filepath.Dir(abs), "exports")
	var out bytes.Buffer
	code := a.run([]string{"build", abs, flag, "-o", dir}, &out)
	writeJSON(w, http.StatusOK, map[string]any{"code": code, "output": strings.TrimSpace(out.String()), "dir": path.Join(path.Dir(req.Path), "exports")})
}
