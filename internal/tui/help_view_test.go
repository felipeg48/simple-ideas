package tui

import "testing"

func TestGeneratedHelpViewer(t *testing.T) {
	pg := &viewPage{path: "si help.md", source: "# si help\n\n## build\n\nMake an audiobook.\n\n## voice\n\nChoose a voice.\n", sel: -1}
	if err := pg.render(60, ""); err != nil {
		t.Fatal(err)
	}
	m := &viewer{w: 60, h: 4, pg: pg, help: true}
	if m.changed() {
		t.Fatal("generated help must not watch a file")
	}
	m.key("/")
	for _, k := range []string{"v", "o", "i", "c", "e", "enter"} {
		m.key(k)
	}
	if m.pg.top == 0 {
		t.Fatal("search did not jump to voice")
	}
	if cmd := m.key("e"); cmd != nil {
		t.Fatal("help viewer opened an editor")
	}
	if m.pg.raw {
		t.Fatal("help viewer changed to raw source")
	}
	m.key("r")
	if m.pg.raw {
		t.Fatal("help viewer changed to raw source")
	}
}
