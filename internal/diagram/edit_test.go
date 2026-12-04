package diagram

import (
	"strings"
	"testing"
)

func TestFenceAt(t *testing.T) {
	src := "# T\n\n```go\nx\n```\n\n```flowchart title=\"X\"\nA → B\n```\n"
	f, ok := FenceAt(src, 8)
	if !ok || f.Lang != "flowchart" || f.Body != "A → B" || f.Start != 6 {
		t.Fatalf("%+v %v", f, ok)
	}
	if _, ok := FenceAt(src, 4); ok {
		t.Error("a go fence is not a diagram")
	}
	if f, ok := FenceAt(src, 0); !ok || f.Start != 6 {
		t.Error("line 0: the first diagram")
	}
	if got := f.Replace(src, "```flowchart", "A → C"); !strings.Contains(got, "```flowchart\nA → C\n```") {
		t.Errorf("replace: %q", got)
	}
}

func TestApply(t *testing.T) {
	body := "Start → Check?\nCheck? → Pack: yes\nsystem S: Pack, Ship"
	cases := []struct {
		kind string
		op   Op
		want string
		sel  string
	}{
		{"flowchart", Op{Kind: "add", Shape: "db"}, body + "\nDatabase · db", "Database"},
		{"flowchart", Op{Kind: "add", Shape: "decision"}, body + "\nReady?", "Ready?"},
		{"flowchart", Op{Kind: "connect", Name: "Pack", To: "End", Text: "done"}, body + "\nPack → End: done", "End"},
		{"flowchart", Op{Kind: "rename", Name: "Pack", To: "Pack box"}, "Start → Check?\nCheck? → Pack box: yes\nsystem S: Pack box, Ship", "Pack box"},
		{"flowchart", Op{Kind: "rename", Name: "Check?", To: "Paid?"}, "Start → Paid?\nPaid? → Pack: yes\nsystem S: Pack, Ship", "Paid?"},
		{"flowchart", Op{Kind: "delete", Name: "Pack"}, "Start → Check?\nsystem S: Ship", ""},
		{"flowchart", Op{Kind: "shape", Name: "Pack", Shape: "db"}, "Start → Check?\nCheck? → Pack · db: yes\nsystem S: Pack, Ship", "Pack"},
		{"flowchart", Op{Kind: "line", Line: 1, Text: ""}, "Start → Check?\nsystem S: Pack, Ship", ""},
		{"class", Op{Kind: "add", Shape: "interface"}, body + "\ninterface Service: +run()", "Service"},
		{"er", Op{Kind: "connect", Name: "A", To: "B"}, body + "\nA 1 ── * B", "B"},
	}
	for _, c := range cases {
		got, sel, err := Apply(c.kind, body, c.op)
		if err != nil || got != c.want || sel != c.sel {
			t.Errorf("%s %+v:\n got %q (%q, %v)\nwant %q (%q)", c.kind, c.op, got, sel, err, c.want, c.sel)
		}
	}
	got, _, _ := Apply("flowchart", "Pack · db → Ship", Op{Kind: "shape", Name: "Pack", Shape: "box"})
	if got != "Pack → Ship" {
		t.Errorf("box removes the shape: %q", got)
	}
	got, _, _ = Apply("class", "Order: id\nOrder has Line", Op{Kind: "shape", Name: "Order", Shape: "interface"})
	if !strings.HasPrefix(got, "interface Order: id") {
		t.Errorf("class kind: %q", got)
	}
}

func TestSetOption(t *testing.T) {
	for _, c := range [][4]string{
		{"```flowchart", "direction", "down", "```flowchart direction=down"},
		{"```flowchart direction=down title=\"A b\"", "direction", "", "```flowchart title=\"A b\""},
		{"```flowchart title=\"A b\"", "title", "New one", "```flowchart title=\"New one\""},
		{"```sequence", "numbers", "on", "```sequence numbers"},
		{"```sequence numbers", "numbers", "", "```sequence"},
	} {
		if got := SetOption(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("%q %s=%s: %q, want %q", c[0], c[1], c[2], got, c[3])
		}
	}
}
