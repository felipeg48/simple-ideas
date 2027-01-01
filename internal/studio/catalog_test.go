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
	for _, e := range c.AsciiDoc.Entries {
		names = append(names, "a:"+e.Kind+":"+e.Name)
	}
	for _, e := range append(c.Lint, c.Extensions...) {
		names = append(names, "x:"+e.Name)
	}
	hash := sha256.Sum256([]byte(strings.Join(names, "\n")))
	if hex.EncodeToString(hash[:]) != "d67255e2b1b620dff6af1be9f7206aec1b3d51327acb4fe8131a63d011f9cdc1" {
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

// TestAdocCatalogConverts converts every AsciiDoc entry's snippet: each one
// must be a block or macro si's converter reads, with no AsciiDoc: warning.
func TestAdocCatalogConverts(t *testing.T) {
	c := Catalog().AsciiDoc
	if c.Version < 1 || len(c.Entries) < 80 {
		t.Fatalf("version %d, %d entries", c.Version, len(c.Entries))
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "part.adoc"), []byte("A part.\n"), 0o600)
	placeholder := regexp.MustCompile(`\$\{\d+:([^}]+)\}`)
	seen := map[string]bool{}
	for _, e := range c.Entries {
		if e.Name == "" || e.Kind == "" || e.Description == "" || e.Snippet == "" || len(e.Where) == 0 || !strings.HasPrefix(e.Doc, "https://") {
			t.Errorf("incomplete entry %+v", e)
		}
		if seen[e.Kind+e.Name] {
			t.Errorf("duplicate entry %s", e.Name)
		}
		seen[e.Kind+e.Name] = true
		body := placeholder.ReplaceAllString(e.Snippet, "$1")
		if strings.HasPrefix(body, "{") { // an attribute reference: in a sentence ({docfilesuffix} alone, .adoc, is a block title)
			body = "The value: " + body
		}
		src := "= Doc\n:type: article\n:experimental:\n\n" + body + "\n"
		if e.Where[0] == InHeader {
			src = "= Doc\n:type: article\n" + body + "\n\nBody.\n"
		}
		file := filepath.Join(dir, "x.adoc")
		d, err := deck.ParseSource(file, src, deck.Meta{})
		if err != nil {
			t.Errorf("%s: %v", e.Name, err)
			continue
		}
		warned := false
		for _, w := range d.Warnings {
			if strings.Contains(w.Msg, "AsciiDoc:") {
				warned = true
				if e.SI != adocSIUnset && e.SI != adocSIWarns {
					t.Errorf("%s %s: %s\n%s", e.Kind, e.Name, w.Msg, src)
				}
			}
		}
		if (e.SI == adocSIUnset && !strings.HasPrefix(e.Snippet, "ifdef::") || e.SI == adocSIWarns) && !warned { // the catalog says si check warns: it must
			t.Errorf("%s %s is marked %s but si check does not warn", e.Kind, e.Name, e.SI)
		}
		if md := deck.AdocToMarkdown(src); e.Kind == "block-macro" && strings.Contains(md, strings.SplitN(body, "[", 2)[0]+"[") {
			t.Errorf("%s: written as text", e.Name)
		}
	}
	for _, s := range c.Snippets {
		if s.Title == "" || s.Body == "" || len(s.Types) == 0 {
			t.Errorf("incomplete snippet %+v", s)
		}
	}
}

func TestCatalogForProject(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "si.conf"), []byte("lint.banned: simply · error\ninline-macro.issue: [#{target}](x)\n"), 0o600)
	c := CatalogFor(dir)
	if c.Revision == Catalog().Revision {
		t.Error("the project's rules should change the revision")
	}
	found := 0
	for _, e := range append(c.Lint, c.Extensions...) {
		if e.Source == "si.conf" && (e.Name == "lint.banned" || e.Name == "issue") {
			found++
		}
	}
	if found != 2 {
		t.Errorf("project entries: %d", found)
	}
}

// TestAdocCatalogAttributes: every Asciidoctor built-in document attribute
// is listed with a description and a link, every attribute an entry takes
// is described, the link macros and toc list theirs, and the version is
// the one the conformance test compares with.
func TestAdocCatalogAttributes(t *testing.T) {
	c := Catalog().AsciiDoc
	if c.Asciidoctor != "2.0.26" {
		t.Errorf("asciidoctor %q", c.Asciidoctor)
	}
	byName := map[string]AdocEntry{}
	for _, e := range c.Entries {
		byName[e.Name] = e
		for _, a := range e.Attributes {
			if a.Description == "" {
				t.Errorf("%s: attribute %s has no description", e.Name, a.Name)
			}
		}
	}
	for _, b := range adocBuiltinAttrs {
		e, ok := byName[b.name]
		if !ok || e.Kind != "attribute" || e.Description == "" || !strings.HasPrefix(e.Doc, "https://docs.asciidoctor.org/") {
			t.Errorf("built-in attribute %s: %+v", b.name, e)
		}
	}
	for _, n := range []string{"author", "email", "revnumber", "revdate", "doctype", "icons", "source-highlighter", "xrefstyle", "figure-caption", "nofooter"} {
		if _, ok := byName[n]; !ok {
			t.Errorf("missing %s", n)
		}
	}
	for _, e := range c.Entries {
		if slices.Contains([]string{"link", "xref", "mailto", "toc", "url"}, e.Name) && e.Kind != "attribute" && len(e.Attributes) == 0 {
			t.Errorf("%s lists no attributes", e.Name)
		}
	}
}

func TestCatalogForValeRelative(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "styles", "Acme"), 0o755)
	os.WriteFile(filepath.Join(dir, "si.conf"), []byte("lint.vale: on\n"), 0o600)
	os.WriteFile(filepath.Join(dir, ".vale.ini"), []byte("StylesPath = styles\nBasedOnStyles = Acme\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "styles", "Acme", "Weasel.yml"), []byte("extends: existence\ntokens:\n  - very\n"), 0o600)
	for _, e := range CatalogFor(dir).Lint {
		if e.Name == "Vale Acme.Weasel" {
			if e.Arguments != "styles/Acme/Weasel.yml" || strings.Contains(e.Example, dir) {
				t.Errorf("not project-relative: %+v", e)
			}
			return
		}
	}
	t.Error("no Vale entry")
}
