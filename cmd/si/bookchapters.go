package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

type bookChapter struct{ slug, anchor string }

// selectBookChapters uses the same file stem as the per-chapter Markdown
// export. Every page in _nav.md, including a preface or appendix, is eligible.
func selectBookChapters(g *deck.Guide, requests []string, split bool) ([]bookChapter, error) {
	all := make([]bookChapter, 0, len(g.Pages))
	seenSlugs := map[string]bool{}
	for _, file := range g.Pages {
		rel, _ := filepath.Rel(g.Dir, file)
		rel = filepath.ToSlash(rel)
		stem := strings.TrimSuffix(rel, filepath.Ext(rel))
		slug := filepath.Base(stem)
		if seenSlugs[slug] {
			return nil, fmt.Errorf("chapter slug %q appears more than once; use unique file names for chapter PDFs", slug)
		}
		seenSlugs[slug] = true
		all = append(all, bookChapter{slug: slug, anchor: "c-" + strings.ReplaceAll(stem, "/", "-")})
	}
	if split {
		return all, nil
	}
	find := func(id string) (int, error) {
		id = strings.TrimSuffix(strings.TrimSpace(id), ".md")
		id = strings.TrimSuffix(id, ".adoc")
		id = strings.TrimSuffix(id, ".asciidoc")
		match := -1
		for i, ch := range all {
			if ch.slug == id || strings.TrimPrefix(ch.anchor, "c-") == id || strings.TrimLeft(ch.slug, "0123456789-_") == id || strings.HasPrefix(ch.slug, id+"-") {
				if match >= 0 {
					return 0, fmt.Errorf("ambiguous chapter %q", id)
				}
				match = i
			}
		}
		if match < 0 {
			return 0, fmt.Errorf("unknown chapter %q", id)
		}
		return match, nil
	}
	want := map[int]bool{}
	for _, arg := range requests {
		for _, part := range strings.Split(arg, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				return nil, fmt.Errorf("empty chapter in --chapters")
			}
			if a, b, rangeOK := strings.Cut(part, ".."); rangeOK {
				lo, err := find(a)
				if err != nil {
					return nil, err
				}
				hi, err := find(b)
				if err != nil {
					return nil, err
				}
				if hi < lo {
					return nil, fmt.Errorf("chapter range %q is backward", part)
				}
				for i := lo; i <= hi; i++ {
					want[i] = true
				}
			} else {
				i, err := find(part)
				if err != nil {
					return nil, err
				}
				want[i] = true
			}
		}
	}
	selected := make([]bookChapter, 0, len(want))
	for i, ch := range all {
		if want[i] {
			selected = append(selected, ch)
		}
	}
	return selected, nil
}
