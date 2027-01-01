package deck

import (
	"strings"

	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/mdx"
)

// MarkdownOptions are the page's Markdown dialect switches, decided in this
// one place for every output (HTML, PDF, the terminal, book exports, flash
// cards, Anki, publishing): the page's own typographer: and math: first,
// then si.conf's markdown.typographer / markdown.math (cfg may be nil).
func (d *Deck) MarkdownOptions(cfg *config.Config) mdx.Options {
	var o mdx.Options
	if cfg != nil {
		o.Typographer, o.NoMath = cfg.Typographer, cfg.NoMath
	}
	if d == nil {
		return o
	}
	if v, ok := onOff(d.Meta.Typographer); ok {
		o.Typographer = v
	}
	if v, ok := onOff(d.Meta.Math); ok {
		o.NoMath = !v
	}
	return o
}

// onOff reads on/off, true/false, yes/no.
func onOff(v string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "on", "true", "yes":
		return true, true
	case "off", "false", "no":
		return false, true
	}
	return false, false
}
