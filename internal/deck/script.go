package deck

import "strings"

// ScriptBlock is one semantic unit of a screenplay or stage play.
// Source coordinates let si check report an incomplete speaker cue precisely.
type ScriptBlock struct {
	Kind string // title, act, scene, action, direction, character, parenthetical, dialogue, transition
	Text string
	File string
	Line int
}

// buildScript reads a small, Markdown-compatible script vocabulary. A speaker
// cue starts with @; the next paragraph is dialogue. Screen scenes use ##,
// stage acts ## and scenes ###. Directions are [bracketed], and a screenplay
// transition starts with >. Everything else is action.
func (d *Deck) buildScript(lines []srcLine) {
	var paragraph []string
	var first srcLine
	paragraphKind := ""
	actor := false
	awaiting := false
	actorLine := srcLine{}
	flush := func() {
		if len(paragraph) == 0 {
			return
		}
		d.Script = append(d.Script, ScriptBlock{paragraphKind, strings.Join(paragraph, " "), first.file, first.no})
		paragraph = nil
		if paragraphKind == "dialogue" {
			actor = false
		}
	}
	for _, l := range lines {
		t := strings.TrimSpace(l.text)
		if t == "" {
			flush()
			continue
		}
		kind, value := "", ""
		switch {
		case strings.HasPrefix(t, "# "):
			kind, value = "title", strings.TrimSpace(t[2:])
		case strings.HasPrefix(t, "## "):
			kind, value = "scene", strings.TrimSpace(t[3:])
			if d.Meta.Type == "playscript" {
				kind = "act"
			}
		case strings.HasPrefix(t, "### ") && d.Meta.Type == "playscript":
			kind, value = "scene", strings.TrimSpace(t[4:])
		case strings.HasPrefix(t, "@"):
			kind, value = "character", strings.TrimSpace(t[1:])
			if value == "" {
				d.problem(l.file, l.no, "a character cue needs a name after @")
			}
		case strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]"):
			kind, value = "direction", strings.TrimSpace(t[1:len(t)-1])
		case strings.HasPrefix(t, ">") && d.Meta.Type == "screenplay":
			kind, value = "transition", strings.TrimSpace(t[1:])
		case strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") && actor:
			kind, value = "parenthetical", t
		}
		if kind != "" {
			flush()
			if awaiting && kind != "parenthetical" {
				d.problem(actorLine.file, actorLine.no, "character cue has no dialogue")
				awaiting = false
			}
			d.Script = append(d.Script, ScriptBlock{kind, value, l.file, l.no})
			switch kind {
			case "character":
				actor, awaiting, actorLine = true, true, l
			case "parenthetical":
				// A parenthetical belongs to the cue before the dialogue.
			default:
				actor = false
			}
			continue
		}
		if len(paragraph) == 0 {
			first = l
			paragraphKind = "action"
			if actor {
				paragraphKind = "dialogue"
				awaiting = false
			}
		}
		paragraph = append(paragraph, t)
	}
	flush()
	if awaiting {
		d.problem(actorLine.file, actorLine.no, "character cue has no dialogue")
	}
}
