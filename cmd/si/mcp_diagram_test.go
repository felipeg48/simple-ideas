package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/mcp"
)

func diagramTool(t *testing.T, root string) mcp.Tool {
	for _, tool := range mcpTools(root) {
		if tool.Name == "si_diagram" {
			return tool
		}
	}
	t.Fatal("si_diagram is missing")
	return mcp.Tool{}
}

func TestMCPDiagramFence(t *testing.T) {
	tool := diagramTool(t, t.TempDir())
	if !tool.ReadOnly {
		t.Error("si_diagram should be read-only")
	}
	in, _ := json.Marshal(map[string]any{"fence": "```sequence\nBrowser → Shop: POST /orders\nShop --> Browser: 201 Created\n```\n", "state": "first"})
	res, err := tool.Call(in)
	if err != nil {
		t.Fatal(err)
	}
	st := res.Structured.(map[string]any)
	if st["ok"] != true || st["kind"] != "sequence" || len(st["steps"].([]string)) != 2 {
		t.Errorf("structured: %v", st)
	}
	svg := st["svg"].(string)
	// the first state: the parties, no message yet
	for _, want := range []string{`<svg xmlns="http://www.w3.org/2000/svg"`, "--si-fg:", "Browser", "</svg>"} {
		if !strings.Contains(svg, want) {
			t.Errorf("svg lacks %q", want)
		}
	}
	if !strings.Contains(res.Text, "No problems.") || !strings.Contains(res.Text, "│") {
		t.Errorf("text: %s", res.Text)
	}

	in, _ = json.Marshal(map[string]any{"fence": "```flowchart direction=sideways\nA → B\n```"})
	res, err = tool.Call(in)
	if err != nil {
		t.Fatal(err)
	}
	if st := res.Structured.(map[string]any); st["ok"] != false || len(st["problems"].([]string)) == 0 {
		t.Errorf("a bad shape should be a problem: %v", st["problems"])
	}
	if _, err := tool.Call(json.RawMessage(`{"fence":"just text"}`)); err == nil {
		t.Error("text without a diagram fence should be an error")
	}
}

func TestMCPDiagramFromFile(t *testing.T) {
	root := t.TempDir()
	page := "# Two\n\n```flowchart\nA → B\n```\n\n```class\nOrder: +id: UUID\nLine: +qty: int\nOrder owns Line\n```\n"
	if err := os.WriteFile(filepath.Join(root, "two.md"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	tool := diagramTool(t, root)
	res, err := tool.Call(json.RawMessage(`{"path":"two.md","index":2}`))
	if err != nil {
		t.Fatal(err)
	}
	st := res.Structured.(map[string]any)
	if st["kind"] != "class" || st["line"] != 7 || !strings.Contains(st["svg"].(string), "Order") || !strings.Contains(st["text"].(string), "+id: UUID") {
		t.Errorf("second fence: %v %v\n%s", st["kind"], st["line"], st["text"])
	}
	if _, err := tool.Call(json.RawMessage(`{"path":"two.md","index":3}`)); err == nil {
		t.Error("index past the last fence should be an error")
	}
	if _, err := tool.Call(json.RawMessage(`{"path":"../x.md"}`)); err == nil {
		t.Error("a path outside the folder should be refused")
	}
}
