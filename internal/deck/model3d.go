package deck

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// 3D models: a ```3d fence in a slide or a document page (RULES §47). Each
// line is a model (stack, house, building, or a small model such as a server
// or a database), a part of the model above it (indented: a stack's layers, a
// house's blocks and tanks), an arrow between two models (A -> B), or a step
// (step explode, lift NAME, packet A -> B, focus NAME, spin), one per click.
// ParseModel3D only reads and checks the lines: web/model3d.js builds the
// models with three.js, lays them out in a row and plays the steps.

// Model3DBig are the models with parts of their own; Model3DSmall stand in a row.
var (
	Model3DBig   = []string{"stack", "house", "building"}
	Model3DSmall = []string{"laptop", "monitor", "phone", "server", "rack", "database", "cloud", "router", "switch", "firewall", "antenna", "container", "lock", "person", "tree", "box", "sphere", "cylinder", "cone", "pyramid"}
	Model3DFaces = []string{"door", "window", "glass", "bay", "lattice"}
	Model3DSides = []string{"front", "back", "left", "right"}
	Model3DSteps = []string{"explode", "lift", "packet", "focus", "spin"}
	// Model3DControls are the places of the Rotate/Stop HUD.
	Model3DControls = []string{"center", "top", "bottom", "top-left", "top-right", "bottom-left", "bottom-right", "off"}
)

// Model3D is one ```3d fence, read.
type Model3D struct {
	Camera string `json:"camera"` // iso | perspective
	Spin   string `json:"spin"`   // off | slow | on
	Ground string `json:"ground"` // shadow | plate | none
	// Controls is where the Rotate/Stop HUD shows on hover: center (the
	// default), top, bottom, a corner, or off.
	Controls string     `json:"controls"`
	Title    string     `json:"title,omitempty"`
	Models   []M3DModel `json:"models"`
	Links    []M3DLink  `json:"links,omitempty"`
	Steps    []M3DStep  `json:"steps,omitempty"`
}

// M3DModel is one model line and its parts.
type M3DModel struct {
	Kind   string            `json:"kind"`
	Name   string            `json:"name"`
	Opts   map[string]string `json:"opts,omitempty"`
	Layers []M3DLayer        `json:"layers,omitempty"`
	Blocks []M3DBlock        `json:"blocks,omitempty"`
	Tanks  []M3DTank         `json:"tanks,omitempty"`
}

// M3DLayer is one layer of a stack.
type M3DLayer struct {
	Name  string `json:"name"`
	Note  string `json:"note,omitempty"`
	Color string `json:"color,omitempty"`
}

// M3DBlock is one volume of a house, in floor units.
type M3DBlock struct {
	W     float64   `json:"w"`
	D     float64   `json:"d"`
	H     float64   `json:"h"`
	On    float64   `json:"on"`
	X     float64   `json:"x"`
	Z     float64   `json:"z"`
	Color string    `json:"color,omitempty"`
	Faces []M3DFace `json:"faces,omitempty"`
}

// M3DFace is a thing on one face of a block.
type M3DFace struct {
	Kind string `json:"kind"`
	Side string `json:"side"`
}

// M3DTank is a water tank on a house's roof.
type M3DTank struct {
	On float64 `json:"on"`
	At string  `json:"at"`
}

// M3DLink is an arrow between two models.
type M3DLink struct {
	A string `json:"a"`
	B string `json:"b"`
}

// M3DStep is one click.
type M3DStep struct {
	Op   string `json:"op"`
	A    string `json:"a,omitempty"`
	B    string `json:"b,omitempty"`
	Text string `json:"text"`
}

var (
	m3dKV    = regexp.MustCompile(`([A-Za-z][\w-]*)(?:=("[^"]*"|[^\s{}]+))?`)
	m3dLayer = regexp.MustCompile(`^-\s+([^{]+?)\s*(?:\{(.*)\})?$`)
	m3dBlock = regexp.MustCompile(`^block\s+([\d.]+)x([\d.]+)x([\d.]+)\b\s*(.*)$`)
	m3dColor = regexp.MustCompile(`^(#[0-9a-fA-F]{3,8}|[a-z]+)$`)
)

// m3dColors are the colour words a model takes besides #hex.
var m3dColors = map[string]bool{"red": true, "blue": true, "amber": true, "green": true, "orange": true, "teal": true, "purple": true, "pink": true, "ink": true, "white": true, "grey": true, "gray": true, "accent": true, "accent-2": true}

func m3dOpts(s string) map[string]string {
	o := map[string]string{}
	for _, m := range m3dKV.FindAllStringSubmatch(s, -1) {
		v := strings.Trim(m[2], `"`)
		if m[2] == "" {
			v = "on"
		}
		o[strings.ToLower(m[1])] = v
	}
	return o
}

func m3dIs(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// model3dOpts are the options each model takes (besides color).
var model3dOpts = map[string][]string{
	"stack":    {"numbers"},
	"building": {"floors", "windows", "entrance", "trees"},
	"house":    {},
}

// ParseModel3D reads a ```3d fence. Problems are si check errors, each with
// its line in the fence.
func ParseModel3D(attrs map[string]string, body string) (*Model3D, []string) {
	m := &Model3D{Camera: "perspective", Spin: "off", Ground: "shadow", Controls: "center", Title: attrs["title"]}
	var probs []string
	bad := func(n int, f string, a ...any) {
		probs = append(probs, fmt.Sprintf("3d line %d: ", n)+fmt.Sprintf(f, a...))
	}
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := attrs[k]
		switch k {
		case "camera":
			if v != "iso" && v != "perspective" {
				probs = append(probs, "3d: camera="+v+" (use iso or perspective)")
			} else {
				m.Camera = v
			}
		case "spin":
			if v != "off" && v != "slow" && v != "on" {
				probs = append(probs, "3d: spin="+v+" (use off, slow or on)")
			} else {
				m.Spin = v
			}
		case "ground":
			if v != "shadow" && v != "plate" && v != "none" {
				probs = append(probs, "3d: ground="+v+" (use shadow, plate or none)")
			} else {
				m.Ground = v
			}
		case "controls":
			if !slices.Contains(Model3DControls, v) {
				probs = append(probs, "3d: controls="+v+" (use "+strings.Join(Model3DControls, ", ")+")")
			} else {
				m.Controls = v
			}
		case "title":
		default:
			probs = append(probs, "3d: unknown option "+k+" (use camera=, spin=, ground=, controls=, title=)")
		}
	}
	type stepAt struct {
		n int
		s M3DStep
	}
	var steps []stepAt
	type linkAt struct {
		n int
		l M3DLink
	}
	var links []linkAt
	cur := -1
	color := func(n int, c string) string {
		if c == "" || c == "on" {
			return ""
		}
		if !m3dColor.MatchString(c) || (!strings.HasPrefix(c, "#") && !m3dColors[c]) {
			bad(n, "color=%s (a #hex colour, or red, blue, amber, green, orange, teal, purple, pink, ink, white, grey, accent, accent-2)", c)
			return ""
		}
		return c
	}
	for i, raw := range strings.Split(body, "\n") {
		n := i + 1
		t := strings.TrimSpace(raw)
		if t == "" || strings.HasPrefix(t, "//") {
			continue
		}
		if rest, ok := strings.CutPrefix(t, "step "); ok {
			f := strings.Fields(rest)
			op := strings.ToLower(f[0])
			arg := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest), f[0]))
			st := M3DStep{Op: op, Text: strings.TrimSpace(rest)}
			switch op {
			case "explode", "spin":
				if arg != "" {
					bad(n, "step %s takes nothing after it", op)
				}
			case "lift", "focus":
				if arg == "" {
					bad(n, "step %s needs a name", op)
					continue
				}
				st.A = arg
			case "packet":
				a, b, ok := strings.Cut(arg, "->")
				if !ok || strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
					bad(n, "write step packet A -> B")
					continue
				}
				st.A, st.B = strings.TrimSpace(a), strings.TrimSpace(b)
			default:
				bad(n, "unknown step %q (use %s)", op, strings.Join(Model3DSteps, ", "))
				continue
			}
			steps = append(steps, stepAt{n, st})
			continue
		}
		indented := raw != "" && (raw[0] == ' ' || raw[0] == '\t')
		if indented && cur >= 0 {
			md := &m.Models[cur]
			switch md.Kind {
			case "stack":
				g := m3dLayer.FindStringSubmatch(t)
				if g == nil {
					bad(n, "a stack's layer is a line like \"- Transport {note=\\\"TCP\\\"}\"")
					continue
				}
				o := m3dOpts(g[2])
				l := M3DLayer{Name: strings.TrimSpace(g[1]), Color: color(n, o["color"])}
				if o["note"] != "on" {
					l.Note = o["note"]
				}
				for k := range o {
					if k != "note" && k != "color" {
						bad(n, "a layer takes note= and color=, not %s", k)
					}
				}
				md.Layers = append(md.Layers, l)
			case "house":
				if g := m3dBlock.FindStringSubmatch(t); g != nil {
					segs := strings.Split(g[4], "·")
					o := m3dOpts(segs[0])
					b := M3DBlock{Color: color(n, o["color"])}
					b.W, _ = strconv.ParseFloat(g[1], 64)
					b.D, _ = strconv.ParseFloat(g[2], 64)
					b.H, _ = strconv.ParseFloat(g[3], 64)
					if b.W <= 0 || b.D <= 0 || b.H <= 0 || b.W > 40 || b.D > 40 || b.H > 20 {
						bad(n, "a block's size is W x D x H in floor units, each above 0 (3x2x1)")
						continue
					}
					if v, ok := o["on"]; ok {
						f, err := strconv.ParseFloat(v, 64)
						if err != nil || f < 0 {
							bad(n, "on=%s (the floor it sits on: 0, 1, 2…)", v)
						}
						b.On = f
					}
					if v, ok := o["shift"]; ok {
						xs, zs, _ := strings.Cut(v, ",")
						x, e1 := strconv.ParseFloat(xs, 64)
						z, e2 := strconv.ParseFloat(zs, 64)
						if zs == "" {
							z, e2 = 0, nil
						}
						if e1 != nil || e2 != nil {
							bad(n, "shift=%s (x,z in floor units: shift=1,0)", v)
						}
						b.X, b.Z = x, z
					}
					for k := range o {
						if k != "on" && k != "shift" && k != "color" {
							bad(n, "a block takes on=, shift= and color=, not %s", k)
						}
					}
					for _, s := range segs[1:] {
						w := strings.Fields(strings.ToLower(s))
						if len(w) == 0 {
							continue
						}
						side := "front"
						if len(w) > 1 {
							side = w[1]
						}
						if !m3dIs(Model3DFaces, w[0]) {
							bad(n, "unknown face %q (use %s)", w[0], strings.Join(Model3DFaces, ", "))
							continue
						}
						if !m3dIs(Model3DSides, side) || len(w) > 2 {
							bad(n, "a face is a word and a side: %s %s (sides: %s)", w[0], side, strings.Join(Model3DSides, ", "))
							continue
						}
						b.Faces = append(b.Faces, M3DFace{Kind: w[0], Side: side})
					}
					md.Blocks = append(md.Blocks, b)
					continue
				}
				if rest, ok := strings.CutPrefix(t, "tank"); ok && (rest == "" || rest[0] == ' ') {
					o := m3dOpts(rest)
					tk := M3DTank{At: "back-left"}
					if v, ok := o["on"]; ok {
						tk.On, _ = strconv.ParseFloat(v, 64)
					}
					if v, ok := o["at"]; ok {
						if !m3dIs([]string{"back-left", "back-right", "front-left", "front-right"}, v) {
							bad(n, "at=%s (back-left, back-right, front-left or front-right)", v)
						} else {
							tk.At = v
						}
					}
					md.Tanks = append(md.Tanks, tk)
					continue
				}
				bad(n, "a house is made of \"block WxDxH\" and \"tank\" lines")
			default:
				bad(n, "%s %q has no parts: write it without indenting", md.Kind, md.Name)
			}
			continue
		}
		if a, b, ok := strings.Cut(t, "->"); ok {
			if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
				bad(n, "an arrow is A -> B")
				continue
			}
			links = append(links, linkAt{n, M3DLink{A: strings.TrimSpace(a), B: strings.TrimSpace(b)}})
			continue
		}
		w := strings.Fields(t)
		kind := strings.ToLower(w[0])
		if kind == "cube" {
			kind = "box"
		}
		if !m3dIs(Model3DBig, kind) && !m3dIs(Model3DSmall, kind) {
			bad(n, "unknown model %q (use %s, or %s)", w[0], strings.Join(Model3DBig, ", "), strings.Join(Model3DSmall, ", "))
			cur = -1
			continue
		}
		segs := strings.Split(strings.TrimSpace(strings.TrimPrefix(t, w[0])), "·")
		name := strings.TrimSpace(segs[0])
		if name == "" {
			name = strings.ToUpper(kind[:1]) + kind[1:]
		}
		o := map[string]string{}
		for _, s := range segs[1:] {
			for k, v := range m3dOpts(s) {
				o[k] = v
			}
		}
		allowed := model3dOpts[kind]
		for k, v := range o {
			switch {
			case k == "color":
				if o[k] = color(n, v); o[k] == "" {
					delete(o, k)
				}
			case (k == "floors" || k == "windows") && kind == "building":
				if x, err := strconv.Atoi(v); err != nil || x < 1 || x > 12 {
					bad(n, "%s=%s (a whole number from 1 to 12)", k, v)
					delete(o, k)
				}
			case !m3dIs(allowed, k):
				use := "color="
				if len(allowed) > 0 {
					use = strings.Join(allowed, ", ") + " and color="
				}
				bad(n, "%s takes %s, not %s", kind, use, k)
				delete(o, k)
			}
		}
		if len(o) == 0 {
			o = nil
		}
		m.Models = append(m.Models, M3DModel{Kind: kind, Name: name, Opts: o})
		cur = len(m.Models) - 1
	}
	// names: models, a stack's layers, a house's blocks, a building's floors
	names := map[string]bool{}
	models := map[string]bool{}
	for _, md := range m.Models {
		k := strings.ToLower(md.Name)
		if models[k] {
			probs = append(probs, fmt.Sprintf("3d: two models are named %q", md.Name))
		}
		models[k] = true
		names[k] = true
		for _, l := range md.Layers {
			names[strings.ToLower(l.Name)] = true
		}
		switch md.Kind {
		case "stack":
			if len(md.Layers) == 0 {
				probs = append(probs, fmt.Sprintf("3d: stack %q has no layers (one \"- Name\" line each, indented)", md.Name))
			}
		case "house":
			if len(md.Blocks) == 0 {
				probs = append(probs, fmt.Sprintf("3d: house %q has no blocks (\"block 3x2x1\" lines, indented)", md.Name))
			}
			for i := range md.Blocks {
				names["block "+strconv.Itoa(i+1)] = true
			}
			if len(md.Tanks) > 0 {
				names["tank"] = true
			}
		case "building":
			f, _ := strconv.Atoi(md.Opts["floors"])
			if f == 0 {
				f = 3
			}
			for i := 1; i <= f; i++ {
				names["floor "+strconv.Itoa(i)] = true
			}
			names["roof"] = true
		}
	}
	if len(m.Models) == 0 {
		probs = append(probs, "3d: no models (start with a line like \"stack Layers\", \"house Home\" or \"server API\")")
	}
	for _, l := range links {
		for _, x := range []string{l.l.A, l.l.B} {
			if !models[strings.ToLower(x)] {
				bad(l.n, "no model named %q for the arrow", x)
			}
		}
		m.Links = append(m.Links, l.l)
	}
	for _, s := range steps {
		for _, x := range []string{s.s.A, s.s.B} {
			if x != "" && !names[strings.ToLower(x)] {
				bad(s.n, "no model or part named %q", x)
			}
		}
		m.Steps = append(m.Steps, s.s)
	}
	return m, probs
}

// Model3DSource is the fence as a plain list, for pages without the script.
func (m *Model3D) Source() []string {
	var out []string
	for _, md := range m.Models {
		out = append(out, md.Name)
		for _, l := range md.Layers {
			s := "  " + l.Name
			if l.Note != "" {
				s += " (" + l.Note + ")"
			}
			out = append(out, s)
		}
	}
	return out
}
