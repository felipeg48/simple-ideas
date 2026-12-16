package main

import (
	"path/filepath"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

func TestSelectBookChapters(t *testing.T) {
	g, err := deck.LoadGuide(filepath.Join("..", "..", "examples", "book"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		req   []string
		split bool
		want  []string
	}{
		{[]string{"preface"}, false, []string{"preface"}},
		{[]string{"03-payments,preface"}, false, []string{"preface", "03-payments"}},
		{[]string{"01..03"}, false, []string{"01-journey", "02-promises", "03-payments"}},
		{nil, true, []string{"preface", "01-journey", "02-promises", "03-payments", "a-glossary"}},
	} {
		got, err := selectBookChapters(g, tc.req, tc.split)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != len(tc.want) {
			t.Fatalf("%v: got %+v", tc.req, got)
		}
		for i, ch := range got {
			if ch.slug != tc.want[i] || ch.anchor != "c-"+tc.want[i] {
				t.Errorf("%v: %+v", tc.req, got)
			}
		}
	}
	for _, bad := range []string{"none", "03..01", ","} {
		if _, err := selectBookChapters(g, []string{bad}, false); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
