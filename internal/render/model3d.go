package render

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// 3D models: a ```3d fence (deck.ParseModel3D) is a figure that carries the
// models, arrows and steps as JSON (data-m3d); web/model3d.js builds them
// with three.js (inlined only into pages with a 3D fence or a 3D map) and
// plays the steps. Without the script the figure is the list it was written
// as. On a slide each step is a build step (.si-m3d-mark), as a scene's are;
// in a document the figure gets ← → and Play.

func (dr *deckRenderer) model3dFence(attrs map[string]string, body string, problem func(string)) string {
	sc := dr.cur
	dr.model3d = true
	m, probs := deck.ParseModel3D(attrs, body)
	for _, p := range probs {
		problem(p)
	}
	data, _ := json.Marshal(m)
	label := firstNonEmpty(plain(m.Title), "3D model")
	var b strings.Builder
	fmt.Fprintf(&b, `<figure class="si-figure si-m3d" aria-label="%s" data-m3d="%s"`, html.EscapeString(label), html.EscapeString(string(data)))
	if (dr.doc || sc == nil) && len(m.Steps) > 0 {
		b.WriteString(` data-m3d-nav`)
	}
	b.WriteString(`><div class="si-m3d-stage" role="img" aria-label="` + html.EscapeString(label) + `"><ul class="si-m3d-src">`)
	for _, l := range m.Source() {
		cls := ""
		if strings.HasPrefix(l, "  ") {
			cls = ` class="si-m3d-sub"`
		}
		fmt.Fprintf(&b, "<li%s>%s</li>", cls, html.EscapeString(strings.TrimSpace(l)))
	}
	b.WriteString("</ul></div>")
	if m.Title != "" {
		fmt.Fprintf(&b, `<figcaption>%s</figcaption>`, dr.inline(m.Title))
	}
	if sc != nil && !dr.doc {
		for i := range m.Steps {
			fmt.Fprintf(&b, `<span class="si-step si-m3d-mark" data-step="%d" hidden></span>`, sc.steps+i+1)
			sc.ops = append(sc.ops, "")
		}
		sc.steps += len(m.Steps)
	}
	b.WriteString("</figure>\n")
	return b.String()
}

// model3dJS is three.js (unless a 3D mind map brought it) and the 3D model
// runtime, for pages with a ```3d fence.
func (dr *deckRenderer) model3dJS() string {
	if !dr.model3d {
		return ""
	}
	js := ""
	if !(dr.mindmap && dr.mindmap3d) { // mindmapScripts already has it
		if dr.opt.SharedAssets {
			p := html.EscapeString(dr.opt.AssetPrefix + ShareDir)
			js = `<script src="` + p + `/three.min.js"></script>` + "\n" + `<script src="` + p + `/three-orbitcontrols.js"></script>` + "\n"
		} else {
			js = "<script>\n" + assets.ThreeJS + "\n" + assets.ThreeOrbitJS + "</script>\n"
		}
	}
	return js + "<script>\n" + assets.Model3DJS + "</script>\n"
}
