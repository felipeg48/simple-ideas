package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

var (
	hintQuoted = regexp.MustCompile(`"([^"]+)"`)
	hintOption = regexp.MustCompile(`unknown option (-+[\w-]+)`)
	hintFlags  = regexp.MustCompile(`--[a-z][\w-]*`)
)

// usageHint is "Did you mean …?" for a misspelled command or option, taken
// from si's own help, or "".
func usageHint(msg string) string {
	if m := hintOption.FindStringSubmatch(msg); m != nil {
		word := "--" + strings.TrimLeft(m[1], "-")
		seen := map[string]bool{}
		var flags []string
		for _, f := range hintFlags.FindAllString(usage, -1) {
			if !seen[f] {
				seen[f] = true
				flags = append(flags, f)
			}
		}
		if best := deck.Closest(word, flags); best != "" {
			return fmt.Sprintf("Did you mean %s?", best)
		}
		return ""
	}
	if !strings.HasPrefix(msg, "unknown command") {
		return ""
	}
	m := hintQuoted.FindStringSubmatch(msg)
	if m == nil {
		return ""
	}
	var cmds []string
	for _, t := range helpCatalogFromUsage().Topics {
		cmds = append(cmds, t.Name)
	}
	if best := deck.Closest(strings.ToLower(m[1]), cmds); best != "" {
		return fmt.Sprintf("Did you mean si %s? (si help %s)", best, best)
	}
	return ""
}
