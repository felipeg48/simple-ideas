package render

import (
	"strings"
	"testing"
)

func TestModel3DFence(t *testing.T) {
	res := chartMD(t, "# Layers\n\n```3d spin=slow\nstack OSI · numbers\n  - Application\n  - Transport {note=\"TCP\"}\nstep explode\nstep lift Transport\n```\n\nNotes: One. [CLICK] Two. [CLICK]\n\n---\n\n# Plain\n\nNo models here.\n")
	page := string(res.HTML)
	if len(res.Problems) != 0 {
		t.Fatalf("problems %v", res.Problems)
	}
	if res.Steps != 2 {
		t.Errorf("steps = %d, want 2 (one per 3d step)", res.Steps)
	}
	for _, want := range []string{
		`<figure class="si-figure si-m3d" aria-label="3D model" data-m3d="`,
		`<li>OSI</li><li class="si-m3d-sub">Application</li><li class="si-m3d-sub">Transport (TCP)</li>`,
		`class="si-step si-m3d-mark" data-step="1"`,
		`.si-m3d-stage{`,
		`function Model(fig)`,
		`THREE.OrbitControls`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(page, "data-m3d-nav><div") {
		t.Error("a slide's model follows the builds, it gets no nav")
	}

	plain := string(chartMD(t, "# Plain\n\nNo models.\n").HTML)
	if strings.Contains(plain, "function Model(fig)") || strings.Contains(plain, "THREE.OrbitControls") {
		t.Error("a page without a 3d fence carries three.js")
	}

	doc, dres := renderTypedDoc(t, "---\ntype: article\ntitle: A\n---\n\n# A\n\n```3d\nserver API\ndatabase DB\nAPI -> DB\nstep packet API -> DB\n```\n")
	if len(dres.Problems) != 0 {
		t.Fatalf("doc problems %v", dres.Problems)
	}
	if !strings.Contains(doc, "data-m3d-nav><div") || !strings.Contains(doc, "function Model(fig)") {
		t.Error("a document's model gets the nav and the runtime")
	}

	bad := chartMD(t, "# Bad\n\n```3d\nteapot Tea\n```\n")
	if len(bad.Problems) == 0 || !strings.Contains(bad.Problems[0].Msg, `unknown model "teapot"`) {
		t.Errorf("problems = %v", bad.Problems)
	}
}
