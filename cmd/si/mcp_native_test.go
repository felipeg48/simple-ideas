package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativePreview(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "parts"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"talk.md":           "---\ntype: article\ntitle: Preview\n---\n\n# Preview\n\n<!-- include: parts/text.md -->\n\n![Picture](parts/picture.svg)\n",
		"note.adoc":         "= A native note\n\nA paragraph from AsciiDoc.\n",
		"parts/text.md":     "The included sentence.\n",
		"parts/picture.svg": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><circle cx="5" cy="5" r="4"/></svg>`,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tool := nativePreviewTool(root)
	call := func(s string) map[string]any {
		t.Helper()
		res, err := tool.CallContext(context.Background(), json.RawMessage(s))
		if err != nil {
			t.Fatal(err)
		}
		return res.Structured.(map[string]any)
	}
	good := call(`{"protocol_version":1,"path":"talk.md","request_id":"1"}`)
	if good["ok"] != true || good["engine_version"] != version || !strings.Contains(good["html"].(string), "The included sentence") || !strings.Contains(good["html"].(string), "data:image/svg+xml") {
		t.Fatalf("preview: %+v", good)
	}
	if _, err := os.Stat(filepath.Join(root, "html")); !os.IsNotExist(err) {
		t.Fatalf("preview wrote into project: %v", err)
	}
	var buildLog bytes.Buffer
	buildOut := t.TempDir()
	if code := run([]string{"build", filepath.Join(root, "talk.md"), "-o", buildOut, "--force", "--offline"}, &buildLog, &buildLog); code != exitOK {
		t.Fatalf("normal build: %s", buildLog.String())
	}
	built, err := os.ReadFile(filepath.Join(buildOut, "talk.html"))
	if err != nil {
		t.Fatal(err)
	}
	if good["html"] != string(built) {
		t.Error("native HTML differs from si build")
	}
	if err := os.WriteFile(filepath.Join(root, "parts", "text.md"), []byte("The revised sentence.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	revised := call(`{"protocol_version":1,"path":"talk.md","request_id":"revised"}`)
	if revised["ok"] != true || !strings.Contains(revised["html"].(string), "The revised sentence") || strings.Contains(revised["html"].(string), "The included sentence") {
		t.Error("a repeated preview did not reflect the saved edit")
	}
	userHome := t.TempDir()
	if err := os.WriteFile(filepath.Join(userHome, "si.conf"), []byte("theme: paper\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SI_HOME", userHome)
	isolated := call(`{"protocol_version":1,"path":"talk.md","request_id":"isolated"}`)
	if isolated["ok"] != true || isolated["html"] != revised["html"] {
		t.Error("native preview inherited the user's si.conf")
	}
	adoc := call(`{"protocol_version":1,"path":"note.adoc","request_id":"adoc"}`)
	if adoc["ok"] != true || !strings.Contains(adoc["html"].(string), "A paragraph from AsciiDoc") {
		t.Errorf("AsciiDoc preview failed: %+v", adoc["error"])
	}
	for request, code := range map[string]string{
		`{"protocol_version":2,"path":"talk.md","request_id":"2"}`:     "incompatible_protocol",
		`{"protocol_version":1,"path":"../other.md","request_id":"3"}`: "outside_workspace",
	} {
		got := call(request)
		if got["ok"] != false || got["error"].(map[string]any)["code"] != code {
			t.Errorf("%s: %+v", code, got)
		}
	}
	outside := filepath.Join(t.TempDir(), "secret.md")
	if err := os.WriteFile(outside, []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link.md")); err != nil {
		t.Fatal(err)
	}
	if got := call(`{"protocol_version":1,"path":"link.md","request_id":"link"}`); got["error"].(map[string]any)["code"] != "outside_workspace" {
		t.Errorf("symlink escaped workspace: %+v", got["error"])
	}
	if err := os.WriteFile(filepath.Join(root, "escape.md"), []byte("# Escape\n\n<!-- include: ../../secret.md -->\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := call(`{"protocol_version":1,"path":"escape.md","request_id":"escape"}`); got["error"].(map[string]any)["code"] != "outside_workspace" {
		t.Errorf("include escaped workspace: %+v", got)
	}
	if err := os.WriteFile(filepath.Join(root, "font.md"), []byte("---\nfonts: body=file:/etc/passwd\n---\n# Font\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := call(`{"protocol_version":1,"path":"font.md","request_id":"font"}`); got["error"].(map[string]any)["code"] != "outside_workspace" {
		t.Errorf("font escaped workspace: %+v", got)
	}
	if err := os.WriteFile(filepath.Join(root, "bad.md"), []byte("---\ntype: deck\n---\n\n# Bad\n\n<!-- layout: nope -->\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	bad := call(`{"protocol_version":1,"path":"bad.md","request_id":"4"}`)
	ds := bad["diagnostics"].([]map[string]any)
	if bad["ok"] != false || len(ds) == 0 || ds[0]["file"] != "bad.md" || ds[0]["line"] != 7 || ds[0]["severity"] != "error" {
		t.Errorf("diagnostics: %+v", ds)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, err := tool.CallContext(ctx, json.RawMessage(`{"protocol_version":1,"path":"talk.md","request_id":"5"}`))
	if err != nil || res.Structured.(map[string]any)["error"].(map[string]any)["code"] != "cancelled" {
		t.Errorf("cancelled: %v %+v", err, res.Structured)
	}
}
