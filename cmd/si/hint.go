package main

import (
	"fmt"
	"regexp"
	"strings"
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
		if best := closest(word, flags); best != "" {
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
	if best := closest(strings.ToLower(m[1]), cmds); best != "" {
		return fmt.Sprintf("Did you mean si %s? (si help %s)", best, best)
	}
	return ""
}

// closest is the word of words nearest to w (2 edits off, or a third of its letters
// off, and never more than 3), or "".
func closest(w string, words []string) string {
	best, bestD := "", min(3, max(2, len(w)/3))+1
	for _, c := range words {
		if d := editDistance(w, c); d < bestD {
			best, bestD = c, d
		}
	}
	return best
}

// editDistance is the Levenshtein distance between a and b.
func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
