package diagram

import "testing"

func TestPlaceAndTidy(t *testing.T) {
	body := "Start → Pack · db: yes\nPacker → Pack · at 1,1\nPack → End"
	for _, c := range []struct{ value, want string }{
		{"3,2", "Start → Pack · db · at 3,2: yes\nPacker → Pack\nPack → End"},
		{"", "Start → Pack · db: yes\nPacker → Pack\nPack → End"},
	} {
		got, sel, err := Apply("flowchart", body, Op{Kind: "place", Name: "Pack", Value: c.value})
		if err != nil || got != c.want || sel != "Pack" {
			t.Errorf("place %q:\n got %q (%q, %v)\nwant %q", c.value, got, sel, err, c.want)
		}
	}
	if _, _, err := Apply("class", "A: id", Op{Kind: "place", Name: "A", Value: "1,1"}); err == nil {
		t.Error("a class takes no place")
	}
	if _, _, err := Apply("flowchart", body, Op{Kind: "place", Name: "Pack", Value: "0,1"}); err == nil {
		t.Error("cells start at 1")
	}
	got, _, _ := Apply("flowchart", "A · at 2,1 → B · io · at 1, 3\nB → C", Op{Kind: "tidy"})
	if got != "A → B · io\nB → C" {
		t.Errorf("tidy: %q", got)
	}
}
