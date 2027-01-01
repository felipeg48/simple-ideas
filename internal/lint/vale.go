package lint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Vale reads the .vale.ini in dir and the existence and substitution rules
// of the styles it names (BasedOnStyles, in StylesPath). Vale's other rule
// kinds (occurrence, repetition, consistency, capitalization, spelling,
// sequence, metric, script, conditional) need its NLP and are skipped with a
// note at the rule's extends: line. A note with no File is about the
// .vale.ini setting itself. A rule's Value is its file, relative to dir. Only the YAML Vale writes for these two kinds is read: top-level
// key: value lines, a tokens: list and a swap: map.
func Vale(dir string) (rules []Rule, notes []Note) {
	ini, err := os.ReadFile(filepath.Join(dir, ".vale.ini"))
	if err != nil {
		return nil, []Note{{Msg: "lint.vale: no .vale.ini beside si.conf"}}
	}
	stylesPath, styles := "", []string{}
	for _, l := range strings.Split(string(ini), "\n") {
		k, v, ok := strings.Cut(l, "=")
		if !ok || strings.HasPrefix(strings.TrimSpace(l), "#") || strings.HasPrefix(strings.TrimSpace(l), ";") {
			continue
		}
		switch strings.TrimSpace(k) {
		case "StylesPath":
			stylesPath = strings.TrimSpace(v)
		case "BasedOnStyles":
			for _, s := range strings.Split(v, ",") {
				if s = strings.TrimSpace(s); s != "" && s != "Vale" && !contains(styles, s) {
					styles = append(styles, s)
				}
			}
		}
	}
	if stylesPath == "" {
		return nil, []Note{{File: filepath.Join(dir, ".vale.ini"), Msg: "lint.vale: .vale.ini sets no StylesPath"}}
	}
	root := filepath.Join(dir, stylesPath)
	for _, style := range styles {
		files, _ := filepath.Glob(filepath.Join(root, style, "*.yml"))
		more, _ := filepath.Glob(filepath.Join(root, style, "*.yaml"))
		files = append(files, more...)
		sort.Strings(files)
		for _, f := range files {
			name := style + "." + strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			r, note := valeRule(f, name)
			if note.Msg != "" {
				note.File = f
				notes = append(notes, note)
			}
			if r != nil {
				if rel, err := filepath.Rel(dir, f); err == nil {
					r.Value = filepath.ToSlash(rel)
				}
				rules = append(rules, *r)
			}
		}
	}
	return rules, notes
}

// valeRule reads one Vale rule file; a note (its Line, its Msg) when si
// cannot use it.
func valeRule(file, name string) (*Rule, Note) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, Note{Msg: fmt.Sprintf("lint.vale: %s: %v", name, err)}
	}
	at := map[string]int{} // a top-level key's line
	note := func(key, f string, a ...any) Note { return Note{Line: at[key], Msg: fmt.Sprintf(f, a...)} }
	top := map[string]string{}
	var tokens []string
	var swap [][2]string
	block := ""
	for i, l := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if strings.TrimSpace(l) == "" || strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		indented := l[0] == ' ' || l[0] == '\t'
		t := strings.TrimSpace(l)
		if !indented {
			k, v, _ := strings.Cut(t, ":")
			k, v = strings.TrimSpace(k), unquote(strings.TrimSpace(v))
			block = ""
			if v == "" {
				block = k
			}
			top[k] = v
			at[k] = i + 1
			continue
		}
		switch block {
		case "tokens":
			if item, ok := strings.CutPrefix(t, "- "); ok {
				tokens = append(tokens, unquote(strings.TrimSpace(item)))
			}
		case "swap":
			if k, v, ok := cutYAMLPair(t); ok {
				swap = append(swap, [2]string{k, v})
			}
		}
	}
	sev := map[string]string{"error": "error", "warning": "warn", "suggestion": "warn", "": "warn"}[strings.ToLower(top["level"])]
	if sev == "" {
		sev = "warn"
	}
	r := &Rule{Kind: "vale:" + name, Severity: sev, Value: file}
	flags := ""
	if strings.EqualFold(top["ignorecase"], "true") {
		flags = "(?i)"
	}
	bound := func(t string) string {
		if strings.EqualFold(top["nonword"], "true") {
			return t
		}
		return `\b(?:` + t + `)\b`
	}
	msg := top["message"]
	switch ext := top["extends"]; ext {
	case "existence":
		if len(tokens) == 0 {
			return nil, note("tokens", "lint.vale: %s: no tokens", name)
		}
		re, err := regexp.Compile(flags + bound(strings.Join(tokens, "|")))
		if err != nil {
			return nil, note("tokens", "lint.vale: %s: %v (Go regexp)", name, err)
		}
		r.pats = append(r.pats, pattern{re, func(m string) string { return valeMsg(msg, m) }})
	case "substitution":
		for _, kv := range swap {
			re, err := regexp.Compile(flags + bound(kv[0]))
			if err != nil {
				return nil, note("swap", "lint.vale: %s: %v (Go regexp)", name, err)
			}
			to := kv[1]
			r.pats = append(r.pats, pattern{re, func(m string) string { return valeMsg(msg, to, m) }})
		}
		if len(r.pats) == 0 {
			return nil, note("swap", "lint.vale: %s: no swap", name)
		}
	default:
		return nil, note("extends", "lint.vale: %s: extends: %s is skipped (si reads existence and substitution)", name, ext)
	}
	return r, Note{}
}

// valeMsg fills Vale's %s placeholders, in order, from args.
func valeMsg(msg string, args ...string) string {
	if msg == "" {
		msg = "%s"
	}
	n := strings.Count(msg, "%s")
	vals := make([]any, n)
	for i := range vals {
		if i < len(args) {
			vals[i] = args[i]
		} else {
			vals[i] = ""
		}
	}
	return fmt.Sprintf(strings.ReplaceAll(strings.ReplaceAll(msg, "%", "%%"), "%%s", "%s"), vals...)
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}

// cutYAMLPair reads `key: value` where either may be quoted.
func cutYAMLPair(t string) (string, string, bool) {
	if t != "" && (t[0] == '"' || t[0] == '\'') {
		if end := strings.IndexByte(t[1:], t[0]); end >= 0 {
			k := t[1 : end+1]
			rest := strings.TrimSpace(t[end+2:])
			v, ok := strings.CutPrefix(rest, ":")
			return k, unquote(strings.TrimSpace(v)), ok
		}
	}
	k, v, ok := strings.Cut(t, ":")
	return unquote(strings.TrimSpace(k)), unquote(strings.TrimSpace(v)), ok
}
