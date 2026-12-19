package studio

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

func TestAuthoringCatalogCoverageAndSnippets(t *testing.T) {
	c := Catalog()
	if c.Revision == "" || c.Revision != Catalog().Revision {
		t.Fatal("catalog revision is unstable")
	}
	props, dirs := map[string]bool{}, map[string]bool{}
	for _, p := range c.Properties {
		if p.Description == "" || p.Example == "" || len(p.Types) == 0 {
			t.Errorf("incomplete property %+v", p)
		}
		props[p.Name] = true
	}
	for _, d := range c.Directives {
		if d.Description == "" || d.Example == "" || len(d.Types) == 0 {
			t.Errorf("incomplete directive %+v", d)
		}
		dirs[d.Name] = true
	}
	for _, name := range deck.MetaKeys {
		if !props[name] {
			t.Errorf("missing property %s", name)
		}
	}
	for name := range deck.Directives {
		if !dirs[name] {
			t.Errorf("missing directive %s", name)
		}
	}
	if len(c.Properties) != len(deck.MetaKeys) || len(c.Directives) != len(deck.Directives) || len(c.Types) != len(deck.Types) {
		t.Fatal("catalog contains duplicate or missing entries")
	}
	// A new accepted name requires an intentional catalog review, even though
	// Catalog enumerates the parser's names to avoid accidentally omitting one.
	names := []string{}
	for _, p := range c.Properties {
		names = append(names, "p:"+p.Name)
	}
	for _, d := range c.Directives {
		names = append(names, "d:"+d.Name)
	}
	hash := sha256.Sum256([]byte(strings.Join(names, "\n")))
	if hex.EncodeToString(hash[:]) != "9ea93fb078c466b8f02b76a7cf244712c8667fe9bf2775292f3cfc900e8dc93e" {
		t.Errorf("accepted front-matter keys or directives changed; review catalog descriptions and update this schema hash to %x", hash)
	}
	for _, typ := range deck.Types {
		if !slices.ContainsFunc(c.Types, func(x CatalogType) bool { return x.Name == typ && x.Description != "" && x.Starter != "" }) {
			t.Errorf("missing type %s", typ)
		}
	}
	placeholder := regexp.MustCompile(`\$\{\d+:([^}]+)\}`)
	for _, s := range c.Blocks {
		if s.Title == "" || s.Description == "" || len(s.Types) == 0 {
			t.Errorf("incomplete snippet %+v", s)
		}
		for _, typ := range s.Types {
			src := "---\ntype: " + typ + "\n---\n\n" + placeholder.ReplaceAllString(s.Body, "$1")
			file := filepath.Join(t.TempDir(), "snippet.md")
			if err := os.WriteFile(file, []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			d, err := deck.Parse(file)
			if err != nil {
				t.Errorf("%s/%s: %v", s.Title, typ, err)
				continue
			}
			for _, p := range d.Problems {
				if !strings.Contains(p.Msg, "Notes:") {
					t.Errorf("%s/%s: %v", s.Title, typ, p)
				}
			}
		}
	}
}
