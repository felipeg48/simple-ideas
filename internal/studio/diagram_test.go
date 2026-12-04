package studio

import (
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
