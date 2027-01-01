package render

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// RenderGuidePage answers the bytes, problems and warnings RenderGuide gives
// for that page, cold and from facts remembered before an edit.
func TestRenderGuidePageMatches(t *testing.T) {
	for _, kind := range []string{"book", "guide"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string]string{
				"_nav.md":     "---\ntype: " + kind + "\ntitle: The Reference\n---\n- [Preface](preface.md)\n- Part I\n  - [Flows](flows.md)\n  - [Queues](queues.md)\n  - [Talk](talk.md)\n- Appendices\n  - [Glossary](glossary.md)\n",
				"preface.md":  "# Preface\n\nRead [](flows.md) first, then [queues](queues.md#quorum) and [gone](gone.md).\n",
				"flows.md":    "# Flows\n\n## Exchanges\n\nAn ((exchange)) routes. See [](#tbl-routes) and [](queues.md#quorum).\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\nTable: Routes\n\n## Bindings\n\n(((binding, topic)))Text. A [](#nowhere) link, [a term](queues.md#ix-2) and [bad](queues.md#nope).\n",
				"queues.md":   "# Queues\n\n## Quorum\n\nA ((quorum queue)) and an ((exchange)); back to [](flows.md#exchanges).\n",
				"talk.md":     "---\ntype: deck\n---\n# Talk\n\n---\n\n## Two\n\nSee [the start](flows.md).\n",
				"glossary.md": "# Glossary\n\nWords, and [slide](talk.html#2).\n",
				"extra.md":    "---\nunlisted: true\n---\n# Extra\n\n## Aside\n\nAn [anchor](flows.md#bindings).\n",
				"orphan.md":   "# Orphan\n",
			}
			for name, body := range files {
				os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644)
			}
			c := &GuideCache{}
			check := func(when string) {
				g, err := deck.LoadGuide(dir)
				if err != nil {
					t.Fatal(err)
				}
				pages, probs, warns := RenderGuide(g, Options{Media: MediaInline})
				for _, name := range []string{"preface.md", "flows.md", "queues.md", "talk.md", "glossary.md", "extra.md"} {
					f := filepath.Join(g.Dir, name)
					var want *GuidePage
					for i := range pages {
						if pages[i].File == f {
							want = &pages[i]
						}
					}
					got, gp, gw := RenderGuidePage(g, Options{Media: MediaInline}, f, c)
					if got == nil || want == nil {
						t.Fatalf("%s %s: no page (%v %v)", when, name, got, want)
					}
					if string(got.Result.HTML) != string(want.Result.HTML) {
						t.Errorf("%s %s: the page differs from RenderGuide's", when, name)
					}
					if fmt.Sprint(gp) != fmt.Sprint(probs) || fmt.Sprint(gw) != fmt.Sprint(warns) {
						t.Errorf("%s %s:\nproblems %v\nwant     %v\nwarnings %v\nwant     %v", when, name, gp, probs, gw, warns)
					}
				}
				if p, _, _ := RenderGuidePage(g, Options{}, filepath.Join(g.Dir, "orphan.md"), c); p != nil {
					t.Errorf("%s: an orphan is not a page", when)
				}
			}
			check("cold")
			check("warm")
			// an edit that moves labels: the other pages' facts follow
			time.Sleep(10 * time.Millisecond)
			f := filepath.Join(dir, "flows.md")
			os.WriteFile(f, []byte("# Flows\n\n## Intro\n\nNew ((intro)).\n\n## Exchanges\n\nAn ((exchange)) routes. See [](queues.md#quorum).\n"), 0o644)
			c.Changed([]string{f})
			check("edited")
			q := filepath.Join(dir, "queues.md")
			os.WriteFile(q, []byte("# Queues\n\n## Quorum\n\nNow [](flows.md#bindings) is gone.\n"), 0o644)
			c.Changed([]string{q})
			check("edited again")
		})
	}
}
