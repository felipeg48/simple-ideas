package studio

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/diagram"
)

func TestDiagramEdit(t *testing.T) {
	f := newFx(t)
	page := "# Talk\n\n```flowchart title=\"Checkout\"\nStart → Pay\nPay → End\n```\n"
	f.put("talk.md", page)
	code, m := f.do("POST", "diagram", diagramReq{Path: "talk.md", Text: page, Line: 4, Op: &diagram.Op{Kind: "connect", Name: "Pay", To: "Refund", Text: "no"}})
	if code != 200 {
		t.Fatalf("%d %v", code, m)
	}
	if m["text"] != "# Talk\n\n```flowchart title=\"Checkout\"\nStart → Pay\nPay → End\nPay → Refund: no\n```\n" || m["select"] != "Refund" || m["kind"] != "flowchart" {
		t.Fatalf("text %q select %v", m["text"], m["select"])
	}
	if !strings.Contains(m["html"].(string), `class="si-figure si-dg si-dg-flowchart"`) || len(m["lines"].([]any)) != 1 {
		t.Fatalf("html or lines: %v", m["lines"])
	}
	code, m = f.do("POST", "diagram", diagramReq{Path: "talk.md", Text: page, Line: 4, Op: &diagram.Op{Kind: "option", Field: "direction", Value: "down"}})
	if code != 200 || !strings.Contains(m["text"].(string), "```flowchart title=\"Checkout\" direction=down\n") || m["options"].(map[string]any)["direction"] != "down" {
		t.Fatalf("option: %d %q", code, m["text"])
	}
	// a drop far right and down: the box goes to a cell past the others
	code, m = f.do("POST", "diagram", diagramReq{Path: "talk.md", Text: page, Line: 4, Op: &diagram.Op{Kind: "place", Name: "End", X: 900, Y: 400}})
	if code != 200 || !strings.Contains(m["text"].(string), "Pay → End · at ") {
		t.Fatalf("place: %d %q", code, m["text"])
	}
	code, m = f.do("POST", "diagram", diagramReq{Path: "talk.md", Text: m["text"].(string), Line: 4, Op: &diagram.Op{Kind: "tidy"}})
	if code != 200 || m["text"] != page {
		t.Fatalf("tidy: %d %q", code, m["text"])
	}
	if code, _ = f.do("POST", "diagram", diagramReq{Path: "talk.md", Text: page, Line: 1}); code != 422 {
		t.Fatalf("line outside a fence: %d", code)
	}
	if code, _ = f.do("POST", "diagram", diagramReq{Path: "../x.md", Text: page}); code != 403 {
		t.Fatalf("outside the workspace: %d", code)
	}
	page2 := "---\ntype: diagram\ntitle: X\n---\n\n```class\nOrder: id\n```\n"
	f.put("model.md", page2)
	if code, m = f.do("POST", "diagram", diagramReq{Path: "model.md", Text: page2, Select: "Order"}); code != 200 || m["kind"] != "class" || len(m["lines"].([]any)) != 1 {
		t.Fatalf("a diagram page opens on its first fence: %d %v", code, m)
	}
	if code, _ := f.do("GET", "dgcanvas?path=talk.md", nil); code != 200 {
		t.Fatalf("canvas: %d", code)
	}
}

func TestDiagramExport(t *testing.T) {
	f := newFx(t)
	page := "---\ntheme: forest\n---\n# Talk\n\n```flowchart title=\"Checkout\"\nStart → Pay\n```\n"
	f.put("talk.md", page)
	req := map[string]any{"path": "talk.md", "text": page, "line": 7, "format": "png"}
	if code, _ := f.do("POST", "diagram/export", req); code != 501 {
		t.Fatalf("export without the CLI: %d", code)
	}
	var built string
	f.api.run = func(args []string, out io.Writer) int { // a fake si build: read the page, write the picture
		b, _ := os.ReadFile(args[1])
		built = string(b)
		os.MkdirAll(args[4], 0o755)
		os.WriteFile(filepath.Join(args[4], "talk-flowchart.png"), []byte("png"), 0o644)
		return 0
	}
	code, m := f.do("POST", "diagram/export", req)
	if code != 200 || m["code"] != 0.0 || m["file"] != "talk-flowchart.png" || f.read("talk-flowchart.png") != "png" {
		t.Fatalf("export: %d %v", code, m)
	}
	if !strings.Contains(built, "type: diagram") || !strings.Contains(built, "theme: forest") || !strings.Contains(built, "```flowchart title=\"Checkout\"\nStart → Pay\n```") {
		t.Errorf("the page built: %q", built)
	}
	req["format"] = "pdf"
	if code, _ := f.do("POST", "diagram/export", req); code != 400 {
		t.Errorf("pdf: %d", code)
	}
}

func TestDiagramCopy(t *testing.T) {
	f := newFx(t)
	page := "# Talk\n\n```flowchart\nStart → Pay\n```\n\n```sequence\nShop -> Bank: charge\n```\n\n```kanban\n## Todo\n- Pay\n```\n"
	f.put("talk.md", page)
	for _, c := range []struct {
		line         int
		format, want string
		code         int
	}{
		{4, "mermaid", "flowchart LR", 200},
		{8, "plantuml", "@startuml", 200},
		{12, "mermaid", "cannot be written as Mermaid: only the UML kinds", 422},
		{4, "dot", "unknown format", 400},
		{1, "mermaid", "no diagram fence", 422},
	} {
		code, m := f.do("POST", "diagram/copy", map[string]any{"path": "talk.md", "text": page, "line": c.line, "format": c.format})
		got, _ := m["text"].(string)
		if e, ok := m["error"].(string); ok {
			got = e
		}
		if code != c.code || !strings.Contains(got, c.want) {
			t.Errorf("line %d %s: %d %v", c.line, c.format, code, m)
		}
		if _, ok := m["warnings"].([]any); code == 200 && !ok {
			t.Errorf("line %d: no warnings list: %v", c.line, m)
		}
	}
}
