package deck

import (
	"strings"
	"testing"
)

func TestParseModel3D(t *testing.T) {
	m, probs := ParseModel3D(map[string]string{"spin": "slow", "camera": "iso"}, `stack The OSI model · numbers
  - Application {note="HTTP, DNS"}
  - Transport {note="TCP, UDP" color=blue}
house Studio
  block 3x2x1 · window · door
  block 2x2x1 on=1 shift=-1,0.5 · glass right · bay
  tank on=2 at=back-right
building Town hall · floors=2 windows=3 entrance trees
server API · color=#334455
database Orders
API -> Orders
step explode
step lift Transport
step packet API -> Orders
step focus floor 2
step spin`)
	if len(probs) > 0 {
		t.Fatalf("problems: %v", probs)
	}
	if m.Spin != "slow" || m.Camera != "iso" || m.Ground != "shadow" || m.Controls != "center" {
		t.Errorf("options: %+v", m)
	}
	if len(m.Models) != 5 {
		t.Fatalf("models: %d", len(m.Models))
	}
	st := m.Models[0]
	if st.Kind != "stack" || st.Name != "The OSI model" || st.Opts["numbers"] != "on" || len(st.Layers) != 2 || st.Layers[1].Note != "TCP, UDP" || st.Layers[1].Color != "blue" {
		t.Errorf("stack: %+v", st)
	}
	h := m.Models[1]
	if len(h.Blocks) != 2 || h.Blocks[1].On != 1 || h.Blocks[1].X != -1 || h.Blocks[1].Z != .5 || len(h.Blocks[1].Faces) != 2 || h.Blocks[1].Faces[0] != (M3DFace{"glass", "right"}) || h.Blocks[1].Faces[1].Side != "front" {
		t.Errorf("house: %+v", h)
	}
	if len(h.Tanks) != 1 || h.Tanks[0].On != 2 || h.Tanks[0].At != "back-right" {
		t.Errorf("tank: %+v", h.Tanks)
	}
	if b := m.Models[2]; b.Opts["floors"] != "2" || b.Opts["entrance"] != "on" || b.Opts["trees"] != "on" {
		t.Errorf("building: %+v", b)
	}
	if m.Models[3].Opts["color"] != "#334455" {
		t.Errorf("server: %+v", m.Models[3])
	}
	if len(m.Links) != 1 || m.Links[0] != (M3DLink{"API", "Orders"}) {
		t.Errorf("links: %+v", m.Links)
	}
	if len(m.Steps) != 5 || m.Steps[2] != (M3DStep{Op: "packet", A: "API", B: "Orders", Text: "packet API -> Orders"}) || m.Steps[3].A != "floor 2" {
		t.Errorf("steps: %+v", m.Steps)
	}
}

func TestParseModel3DProblems(t *testing.T) {
	cases := []struct {
		attrs      map[string]string
		body, want string
	}{
		{nil, "", "no models"},
		{map[string]string{"spin": "fast"}, "box A", "spin=fast"},
		{map[string]string{"zoom": "2"}, "box A", "unknown option zoom"},
		{map[string]string{"controls": "middle"}, "box A", "controls=middle"},
		{nil, "teapot Tea", `unknown model "teapot"`},
		{nil, "stack S", "has no layers"},
		{nil, "stack S\n  Transport", "a stack's layer"},
		{nil, "house H\n  block 0x2x1", "a block's size"},
		{nil, "house H\n  block 2x2x1 · chimney", `unknown face "chimney"`},
		{nil, "house H\n  block 2x2x1 · door up", "a face is a word and a side"},
		{nil, "house H\n  tank at=middle", "at=middle"},
		{nil, "building B · floors=99", "floors=99"},
		{nil, "building B · height=3", "building takes floors"},
		{nil, "server A · color=plaid", "color=plaid"},
		{nil, "server A\n  disk", "has no parts"},
		{nil, "server A\nA -> B", `no model named "B"`},
		{nil, "server A\nstep lift B", `no model or part named "B"`},
		{nil, "server A\nstep wobble", `unknown step "wobble"`},
		{nil, "server A\nstep packet A", "step packet A -> B"},
		{nil, "server A\nserver a", "two models"},
	}
	for _, c := range cases {
		_, probs := ParseModel3D(c.attrs, c.body)
		if !strings.Contains(strings.Join(probs, "\n"), c.want) {
			t.Errorf("%q: want %q in %v", c.body, c.want, probs)
		}
	}
}

func TestParseArrange(t *testing.T) {
	for _, c := range []struct {
		val, kind string
		each, bad bool
	}{{"fan", "fan", false, false}, {"ripple · one by one", "ripple", true, false}, {"fall one by one", "fall", true, false},
		{"", "", false, true}, {"teapot", "", false, true}, {"fan · twice", "", false, true}} {
		k, e, err := ParseArrange(c.val)
		if k != c.kind || e != c.each || (err != "") != c.bad {
			t.Errorf("%q: %q %v %q", c.val, k, e, err)
		}
	}
}
