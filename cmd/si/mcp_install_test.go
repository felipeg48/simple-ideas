package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMCPInstallNamesCurrentImage(t *testing.T) {
	for _, tool := range mcpTools(t.TempDir()) {
		if tool.Name != "si_install" {
			continue
		}
		result, err := tool.Call(json.RawMessage(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"ghcr.io/felipeg48/si:v" + version, "-p 8734:7070", "check /workspace", "build /workspace"} {
			if !strings.Contains(result.Text, want) {
				t.Errorf("install result lacks %q: %s", want, result.Text)
			}
		}
		return
	}
	t.Fatal("si_install is missing")
}
