package main

import (
	"encoding/json"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/studio"
)

func TestNativeCatalog(t *testing.T) {
	tool := nativeCatalogTool(t.TempDir())
	if !tool.ReadOnly {
		t.Fatal("catalog should be read only")
	}
	for _, proto := range []int{1, 2} {
		raw, _ := json.Marshal(map[string]int{"protocol_version": proto})
		result, err := tool.Call(raw)
		if err != nil {
			t.Fatal(err)
		}
		got := result.Structured.(map[string]any)
		if proto == 2 {
			if got["ok"] != false || got["error"].(map[string]any)["code"] != "incompatible_protocol" {
				t.Errorf("bad version: %+v", got)
			}
			continue
		}
		if got["ok"] != true || got["engine_version"] != version || got["revision"] != studio.Catalog().Revision {
			t.Errorf("catalog envelope: %+v", got)
		}
		if _, ok := got["asciidoc"].(studio.AdocCatalog); !ok || got["lint"] == nil || got["extensions"] == nil {
			t.Errorf("catalog sections missing: %v", got["asciidoc"] != nil)
		}
	}
}
