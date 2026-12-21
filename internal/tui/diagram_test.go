package tui

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

var updateDiagrams = flag.Bool("update", false, "rewrite testdata/diagram-*.txt")

// The diagram fences drawn on the character grid at 80 columns, as golden
// text (go test ./internal/tui -update rewrites them; read the diff).
var diagramCases = map[string]string{
	"flowchart": "```flowchart\nStart → Order placed\nOrder placed → Paid?\nPaid? → Ship: yes\nPaid? → Cancel · terminal: no\nShip → Done\n```\n",
	"sequence":  "```sequence\nactor Customer\nCustomer → Shop: POST /orders\nShop → Payments: authorise €84\nPayments --> Shop: ok\nShop ->> Warehouse: pick #4711\nShop --> Customer: 201 Created\n```\n",
	"class":     "```class\nOrder: +id: UUID, +total(): Money\nLineItem: +sku: String, +qty: int\ninterface Payment: +charge(): Receipt\nCardPayment: -last4: String\nOrder owns 1..* LineItem\nOrder uses Payment\nCardPayment implements Payment\n```\n",
}

func TestDiagramsAsText(t *testing.T) {
	for name, src := range diagramCases {
		r := &textRenderer{pal: PaletteFor("studio", "dark"), w: 80, k: 1 << 30}
		got := ""
		for _, l := range lines(r.body(src)) {
			got += strings.TrimRight(ansi.Strip(l), " ") + "\n"
		}
		file := filepath.Join("testdata", "diagram-"+name+".txt")
		if *updateDiagrams {
			if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Errorf("%s diagram drew\n%s\nwant\n%s", name, got, want)
		}
	}
}

func TestDiagramStepsAndFallback(t *testing.T) {
	src := diagramCases["sequence"]
	r := &textRenderer{pal: PaletteFor("studio", "dark"), w: 80, k: 2}
	got := ansi.Strip(strings.Join(lines(r.body(src)), "\n"))
	if r.steps != 5 || !strings.Contains(got, "sequence diagram · 2/5") || !strings.Contains(got, "authorise €84") || strings.Contains(got, "pick #4711") {
		t.Errorf("step 2 of 5: steps %d\n%s", r.steps, got)
	}
	r = &textRenderer{pal: PaletteFor("studio", "dark"), w: 20, k: 1 << 30}
	got = ansi.Strip(strings.Join(lines(r.body(src)), "\n"))
	for _, want := range []string{"▢ Customer", "1. POST /orders", "5. 201 Created"} {
		if !strings.Contains(got, want) {
			t.Errorf("narrow: missing %q in\n%s", want, got)
		}
	}
}

// Every diagram fence in the examples draws at any width without a panic.
func TestExampleDiagramsDraw(t *testing.T) {
	files, _ := filepath.Glob("../../examples/diagram/*.md")
	if len(files) == 0 {
		t.Fatal("no examples/diagram")
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range []int{24, 60, 80, 200} {
			r := &textRenderer{pal: PaletteFor("studio", "dark"), w: w, k: 1 << 30}
			if len(lines(r.body(string(b)))) == 0 {
				t.Errorf("%s at %d: nothing drawn", f, w)
			}
		}
	}
}
