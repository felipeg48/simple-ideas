package deck

import (
	"strings"
	"testing"
)

func TestFlowchartAt(t *testing.T) {
	centre := func(d *Diagram, name string) (float64, float64) {
		for i, s := range d.States[0] {
			if s.T == name && strings.Contains(d.Els[i].C, "si-dg-node") {
				return s.X + s.W/2, s.Y + s.H/2
			}
		}
		t.Fatalf("no box %q", name)
		return 0, 0
	}
	for _, c := range []struct {
		attrs map[string]string
		body  string
	}{
		{nil, "A → B\nB → C · db · at 1,3"},
		{map[string]string{"direction": "down"}, "A → B\nB → C · db · at 1,3"},
		{nil, "## One\nA → B\n## Two\nB → C · db · at 1,3"},
		{map[string]string{"direction": "down"}, "## One\nA → B\n## Two\nB → C · db · at 1,3"},
	} {
		d, probs := ParseDiagram("flowchart", c.attrs, c.body)
		if len(probs) != 0 || d.Cell == nil {
			t.Fatalf("%q: problems %q", c.body, probs)
		}
		if len(elsOf(d, "is-db")) != 1 {
			t.Errorf("%q: the shape and the cell both read", c.body)
		}
		x, y := centre(d, "C")
		if col, row := d.Cell("C", x, y); col != 1 || row != 3 {
			t.Errorf("%v %q: C sits in cell %d,%d, want 1,3", c.attrs, c.body, col, row)
		}
		x, y = centre(d, "A")
		if col, row := d.Cell("A", x, y); col != 1 || row != 1 {
			t.Errorf("%v %q: A sits in cell %d,%d, want 1,1", c.attrs, c.body, col, row)
		}
	}
	if d, _ := ParseDiagram("flowchart", nil, "A · at 2"); len(elsOf(d, "si-dg-node")) != 1 {
		t.Error("a bad cell keeps the text as the name")
	}
	if d, _ := ParseDiagram("class", nil, "A: id"); d.Cell != nil {
		t.Error("only flowcharts place boxes in cells")
	}
}
