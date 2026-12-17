package render

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

func TestPlugins(t *testing.T) {
	res := renderDoc(t, `<!-- alert: Closed **Monday** · until=2026-11-25 · warn -->

<!-- badge: Open from January · ok -->

<!-- accordion -->

### Do you take bookings?

Yes, up to six people.

### Is there parking?

On the street.

<!-- modal: reserve -->

### Reserve

Call us.

<!-- end -->

[Book](#reserve)

<!-- carousel: auto=6s -->

![Room](data:image/gif;base64,R0lGODlhAQABAAAAACw=)

![Bar](data:image/gif;base64,R0lGODlhAQABAAAAACw=)

<!-- event: 2026-11-20T18:00 Live tasting · Book → #reserve -->
`)
	if len(res.Problems) > 0 {
		t.Fatal(res.Problems)
	}
	h := string(res.HTML)
	for _, want := range []string{
		`<div class="si-alert" role="status" data-kind="warn" data-until="2026-11-25"`,
		`<strong>Monday</strong>`,
		`<span class="si-pill" data-kind="ok">Open from January</span>`,
		`<details class="si-acc"`,
		`<summary>Is there parking?</summary>`,
		`<dialog class="si-modal" id="reserve"`,
		`<div class="si-carousel" data-auto="6s"`,
		`<template class="si-event" data-at="2026-11-20T18:00" data-text="Live tasting" data-label="Book" data-href="#reserve">`,
	} {
		if !strings.Contains(h, want) {
			t.Errorf("lacks %q", want)
		}
	}
	if strings.Count(h, `class="si-acc"`) != 2 {
		t.Errorf("want 2 accordion items")
	}
	if strings.Count(h, `<figure`) < 2 {
		t.Errorf("carousel lost its images")
	}
}

func TestPluginProblems(t *testing.T) {
	res := renderDoc(t, "<!-- modal: x -->\n\nText.\n\n<!-- end -->\n\n<!-- end -->\n\n<!-- accordion -->\n\nNo questions.\n\n<!-- event: soon Party -->\n\n<!-- badge: a · kind=nope -->\n")
	got := fmt.Sprint(res.Problems)
	for _, want := range []string{"end: without", "accordion: must be followed", "event: wants a date", `badge: kind="nope" is not one of`} {
		if !strings.Contains(got, want) {
			t.Errorf("problems lack %q: %s", want, got)
		}
	}
}

func TestEmbed(t *testing.T) {
	dir := t.TempDir()
	write := func(name, s string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("post.md", "---\ntype: article\ntitle: Retries\ndescription: Back off.\n---\n# Retries\n\n## Full jitter {#jitter}\n\nSpread them out.\n\n## Budgets\n\nCap them.\n")
	write("talk.md", "---\ntitle: Talk\n---\n# Talk\n\n---\n\n## Two\n")
	write("d.md", "---\ntype: article\n---\n# D\n\n<!-- embed: post.md -->\n\n<!-- embed: post.md#jitter -->\n\n<!-- embed: talk.md -->\n")
	d, err := deck.Parse(filepath.Join(dir, "d.md"))
	if err != nil {
		t.Fatal(err)
	}
	res := Deck(d, Options{})
	if len(res.Problems) > 0 {
		t.Fatal(res.Problems)
	}
	h := string(res.HTML)
	for _, want := range []string{`class="si-embed-card"`, `Back off.`, `class="si-embed-doc"`, `Spread them out.`, `srcdoc=`} {
		if !strings.Contains(h, want) {
			t.Errorf("lacks %q", want)
		}
	}
	if strings.Contains(h, "{#jitter}") {
		t.Error("a custom id is not part of the heading text")
	}
	if strings.Contains(h[strings.Index(h, `si-embed-doc`):], "Cap them.") {
		t.Errorf("section embed ran past its section")
	}
}

// bare drops the caption of an embedded deck and the title and From line of
// an embedded document.
func TestEmbedBare(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "post.md"), []byte("---\ntype: article\ntitle: Retries\n---\n# Retries\n\nSpread them out.\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "talk.md"), []byte("# Talk\n\n---\n\n## Two\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "d.md"), []byte("---\ntype: article\n---\n# D\n\n<!-- embed: talk.md 2 bare -->\n\n<!-- embed: post.md full bare -->\n"), 0o644)
	d, err := deck.Parse(filepath.Join(dir, "d.md"))
	if err != nil {
		t.Fatal(err)
	}
	res := Deck(d, Options{})
	h := string(res.HTML)
	if len(res.Problems) > 0 || !strings.Contains(h, "srcdoc=") || !strings.Contains(h, "Spread them out.") {
		t.Fatalf("bare embeds missing: %v", res.Problems)
	}
	if strings.Contains(h, "<figcaption>From") || strings.Contains(h, `<p class="si-embed-from"`) {
		t.Errorf("bare embeds kept a caption")
	}
}

func TestPluginsOnSlideAreProblems(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.md")
	os.WriteFile(p, []byte("# S\n\n<!-- alert: hi -->\n"), 0o644)
	d, err := deck.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	if res := Deck(d, Options{}); !strings.Contains(fmt.Sprint(res.Problems), "not on a slide") {
		t.Errorf("problems: %v", res.Problems)
	}
}

func TestBadgeKeepsItsDotAndWorksOnSlides(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "logo.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 4"><rect width="10" height="4"/></svg>`), 0o644)
	p := filepath.Join(dir, "d.md")
	os.WriteFile(p, []byte("# Cover\n\n<!-- logo: × Northwind · alt=Acme -->\n\n<!-- badge: Prepared for Northwind · Session 1 of 5 -->\n\n---\n\n## Two\n\n<!-- logo: logo.svg × Northwind -->\n\n<!-- badge: Pipeline healthy · ok -->\n"), 0o644)
	d, err := deck.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	res := Deck(d, Options{})
	if len(res.Problems) > 0 {
		t.Fatal(res.Problems)
	}
	h := string(res.HTML)
	for _, want := range []string{
		`<p class="si-pill pill" data-kind="info"><span class="si-pill-mark pill-mark"></span>Prepared for Northwind · Session 1 of 5</p>`,
		`<p class="si-pill pill" data-kind="ok"><span class="si-pill-mark pill-mark"></span>Pipeline healthy</p>`,
		`<div class="si-lockup lockup"><span class="si-lk-logo lk-logo" role="img" aria-label="Acme"></span><span class="si-lk-x lk-x"></span><span class="si-lk-name lk-name">Northwind</span></div>`,
		`<img class="si-lk-img" src="data:image/svg+xml`,
	} {
		if !strings.Contains(h, want) {
			t.Errorf("lacks %q", want)
		}
	}
}

func TestCardsOnSlidesAndInDocuments(t *testing.T) {
	body := "<!-- cards: 2 -->\n\n### High availability · In seconds · teal\n\nOne cluster.\n\n### [Disaster recovery](dr.md) · orange\n\nTwo sites.\n\n## After\n"
	h := string(renderDoc(t, body).HTML)
	for _, want := range []string{
		`<div class="si-cards cards c2">`,
		`<div class="si-cell card teal">`, `<span class="si-card-tag tag teal">In seconds</span><h4>High availability</h4>`,
		`<div class="si-cell card orange">`, `<h4><a href="dr.html">Disaster recovery</a></h4>`, // a title can be a link
	} {
		if !strings.Contains(h, want) {
			t.Errorf("document lacks %q", want)
		}
	}
	p := filepath.Join(t.TempDir(), "d.md")
	os.WriteFile(p, []byte("# T\n\n---\n\n## Two\n\n<!-- step -->\n<!-- cards -->\n\n### A\n\nx\n\n### B · hi\n\ny\n"), 0o644)
	d, _ := deck.Parse(p)
	res := Deck(d, Options{})
	if len(res.Problems) > 0 {
		t.Fatal(res.Problems)
	}
	if hs := string(res.HTML); !strings.Contains(hs, `<div class="si-cards cards si-step"`) && !strings.Contains(hs, `si-step`) || !strings.Contains(hs, `<div class="si-cell card hi">`) {
		t.Errorf("slide cards: %s", hs[strings.Index(hs, "si-cards")-80:strings.Index(hs, "si-cards")+200])
	}
}

func TestCardBuildsCountAndKeepSourceOrder(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cards.md")
	src := `# Cards

---

## Sequence

<!-- step -->
Before.

<!-- cards: 3 · steps=2 · focus · enter=pop -->

### A · teal
Alpha.

### B · enter=fade
Bravo.

### C
Charlie.

### D
Delta.

<!-- step -->
After.

Notes:
Before. [CLICK] Alpha and Bravo. [CLICK] Charlie. [CLICK] Delta. [CLICK] After. [CLICK]
`
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := deck.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	r := Deck(d, Options{})
	if len(r.Problems) != 0 || len(r.Warnings) != 0 || r.Steps != 5 {
		t.Fatalf("steps=%d problems=%v warnings=%v", r.Steps, r.Problems, r.Warnings)
	}
	h := string(r.HTML)
	for _, want := range []string{
		`class="si-cards cards c3 si-cards-focus si-cards-steps"`,
		`class="si-cell card teal si-card-enter-pop si-card-step" data-step="2"`,
		`class="si-cell card si-card-enter-fade si-card-step" data-step="2"`,
		`class="si-cell card si-card-enter-pop si-card-step" data-step="3"`,
		`class="si-cell card si-card-enter-pop si-card-step" data-step="4"`,
	} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q", want)
		}
	}
	if got := strings.Count(h, `data-step="5"`); got == 0 {
		t.Error("following block did not receive the next step")
	}
	doc := string(renderDoc(t, `<!-- cards: 2 · steps · focus · enter=flip -->

### A · enter=pop

Text.
`).HTML)
	if strings.Contains(doc, `class="si-cards cards c2 si-cards-steps`) || strings.Contains(doc, `class="si-cell card si-card-enter`) || strings.Contains(doc, `class="si-cell card si-card-step`) || strings.Contains(doc, `enter=pop</`) {
		t.Errorf("card builds leaked into a document: %s", doc[strings.Index(doc, `class="si-cards`):strings.Index(doc, `class="si-cards`)+250])
	}
}

func TestPresentationObjects(t *testing.T) {
	p := filepath.Join(t.TempDir(), "objects.md")
	src := `---
footer-band: Northwind | Coverage model | {slide}/{total}
rail: on
---
# One partner

---

## How coverage grows

<!-- process: 5 · stagger=120ms -->

### Start with RabbitMQ
Support begins here.

### Choose the next system
Add it when ready.

### Onboard
We prepare the build.

### Test
We verify the patch.

### Keep running
The build remains yours.

---

## The portfolio

<!-- cards: 3 · stagger=150ms · enter=fade -->

### Core · span=2x2 · hi
The foundation.

### Redis
One slot.

### MongoDB
Two slots.

<!-- stagger: 80ms -->
First block.

Second block.

<!-- stagger: off -->
Last block.
`
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := deck.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	r := Deck(d, Options{})
	if len(r.Problems) != 0 {
		t.Fatalf("problems: %v", r.Problems)
	}
	h := string(r.HTML)
	for _, want := range []string{
		`class="si-cards cards si-process c5 si-cards-stagger" style="--si-card-stagger:120ms"`,
		`class="si-cards cards c3 si-cards-stagger" style="--si-card-stagger:150ms"`,
		`class="si-cell card hi si-card-enter-fade si-card-span" style="--si-card-cols:2;--si-card-rows:2;--si-card-order:0"`,
		`class="si-stagger-item" style="--si-stagger-delay:80ms;--si-stagger-order:0"`,
		`Northwind</span><span>Coverage model</span><span>2/3</span>`,
		`class="si-rail"`,
		`data-si-rail-target="2"`,
		`data-si-rail-reset`,
	} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Count(h, `class="si-stagger-item"`) != 2 {
		t.Errorf("stagger off did not stop the group")
	}
}

func TestCardSpanFitsGrid(t *testing.T) {
	p := filepath.Join(t.TempDir(), "span.md")
	if err := os.WriteFile(p, []byte("# Span\n\n<!-- cards: 2 -->\n\n### Too wide · span=3x1\n\nText.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := deck.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(Deck(d, Options{}).Problems); !strings.Contains(got, "exceeds the 2-column grid") {
		t.Fatalf("expected an oversize span problem, got %s", got)
	}
}

// An embedded document's mind maps and code windows keep working: the page
// that embeds it loads their runtimes.
func TestEmbedFullLoadsRuntimes(t *testing.T) {
	dir := t.TempDir()
	other := "---\ntype: article\ntitle: Other\n---\n# Other\n\n```mindmap view=3d\n# M\n\n- a\n```\n\n```go window=mac\nfunc f() {}\n```\n\n```flashcard\n## Q\n?\nA\n```\n"
	host := "---\ntype: article\ntitle: Host\n---\n# Host\n\n<!-- embed: other.md full -->\n"
	os.WriteFile(filepath.Join(dir, "other.md"), []byte(other), 0o644)
	os.WriteFile(filepath.Join(dir, "host.md"), []byte(host), 0o644)
	d, err := deck.Parse(filepath.Join(dir, "host.md"))
	if err != nil {
		t.Fatal(err)
	}
	out := string(Deck(d, Options{}).HTML)
	for name, js := range map[string]string{"mindmap": assets.MindmapJS, "3D": assets.Mindmap3DJS, "code window": assets.CodewinJS, "flash card": assets.FlashcardJS} {
		if !strings.Contains(out, js[:200]) {
			t.Errorf("the embedding page does not load the %s runtime", name)
		}
	}
}
