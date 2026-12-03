package tasks

import (
	"fmt"
	"strings"
	"time"
)

// Page is a task file as the Markdown si renders for `type: task`: the
// summary under the title, and in place of each section's task list a
// kanban board (To do, Doing, Done) and a table. Every other line stays.
func Page(src, today string) string {
	f := Parse(src)
	section := map[int]int{} // a task's line -> its section
	sec := 0
	inBlock := map[int]bool{} // lines of task blocks (the task and its indented lines)
	for _, t := range f.Tasks {
		for j := range f.block(t.line) {
			inBlock[t.line+j] = true
		}
	}
	tasksOf := map[int][]*Task{}
	byLine := map[int]*Task{}
	for _, t := range f.Tasks {
		byLine[t.line] = t
	}
	for i, l := range f.lines {
		if strings.HasPrefix(l, "## ") {
			sec++
		}
		if t := byLine[i]; t != nil {
			section[i] = sec
			tasksOf[sec] = append(tasksOf[sec], t)
		}
	}
	var out []string
	summary := "**" + Count(f.Tasks, today).Summary() + "**"
	wroteSummary, emitted := false, map[int]bool{}
	fmEnd := 0
	if len(f.lines) > 0 && f.lines[0] == "---" {
		for i := 1; i < len(f.lines); i++ {
			if f.lines[i] == "---" {
				fmEnd = i + 1
				break
			}
		}
	}
	out = append(out, f.lines[:fmEnd]...)
	for i := fmEnd; i < len(f.lines); i++ {
		l := f.lines[i]
		if !wroteSummary && (strings.HasPrefix(l, "## ") || inBlock[i]) {
			out = append(out, "", summary, "")
			wroteSummary = true
		}
		if inBlock[i] {
			if t := byLine[i]; t != nil && !emitted[section[i]] {
				emitted[section[i]] = true
				if section[i] == 0 && len(f.Projects) > 0 { // the inbox, named beside the projects
					out = append(out, "## Inbox", "")
				}
				out = append(out, sectionBlock(tasksOf[section[i]], today)...)
			}
			continue
		}
		if m := projectRE.FindStringSubmatch(l); m != nil { // the heading without its id
			l = "## " + m[1]
		}
		out = append(out, l)
		if !wroteSummary && strings.HasPrefix(l, "# ") {
			out = append(out, "", summary)
			wroteSummary = true
		}
	}
	if !wroteSummary {
		out = append(out, "", summary)
	}
	return strings.Join(out, "\n") + "\n"
}

func sectionBlock(ts []*Task, today string) []string {
	c := Count(ts, today)
	line := fmt.Sprintf("%d of %d done", c.Done, c.All)
	if c.Doing > 0 {
		line += fmt.Sprintf(" · %d doing", c.Doing)
	}
	if c.Late > 0 {
		line += fmt.Sprintf(" · %d late", c.Late)
	}
	if c.Spent > 0 {
		line += " · " + FormatDuration(c.Spent) + " logged"
	}
	out := []string{line, ""}
	out = append(out, strings.Split(strings.TrimRight(Kanban(ts), "\n"), "\n")...)
	out = append(out, "")
	out = append(out, Table(ts, today)...)
	return append(out, "")
}

// Kanban is a ```kanban fence of the tasks (RULES §38).
func Kanban(ts []*Task) string {
	var b strings.Builder
	b.WriteString("```kanban\ncolumns: To do, Doing, Done\n")
	for _, t := range Sorted(ts) {
		card := fmt.Sprintf("#%d %s · %s", t.ID, cardText(t.Text), t.State())
		if t.Who != "" {
			card += " · @" + t.Who
		}
		if t.Priority != "" {
			card += " · " + t.Priority
		}
		b.WriteString(card + "\n")
	}
	b.WriteString("```\n")
	return b.String()
}

func cardText(s string) string {
	return strings.NewReplacer("→", "->", "·", "-").Replace(s)
}

// Table is a Markdown table of the tasks: done, id, task, priority, who,
// due (late marked), time.
func Table(ts []*Task, today string) []string {
	out := []string{"| | # | Task | Priority | Who | Due | Time |", "|---|---|---|---|---|---|---|"}
	esc := strings.NewReplacer("|", `\|`)
	for _, t := range Sorted(ts) {
		mark, text := "", esc.Replace(t.Text)
		switch t.State() {
		case "Done":
			mark, text = "✓", "~~"+text+"~~"
		case "Doing":
			mark = "▶"
		}
		due := t.Due
		if t.Late(today) {
			due += " **late**"
		}
		who := ""
		if t.Who != "" {
			who = "@" + t.Who
		}
		tm := ""
		if t.Spent > 0 {
			tm = FormatDuration(t.Spent)
		}
		if t.Est != "" {
			tm = strings.TrimPrefix(tm+" / "+t.Est, " / ")
		}
		out = append(out, fmt.Sprintf("| %s | %d | %s | %s | %s | %s | %s |", mark, t.ID, text, t.Priority, who, due, tm))
	}
	return out
}

// Report is the file as plain Markdown, no fences: the summary, then per
// project its line and its table (si task list --output md, adoc).
func Report(f *File, title, today string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n**%s**\n", title, Count(f.Tasks, today).Summary())
	for _, g := range f.Groups(nil) {
		if len(g.Tasks) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n\n", g.Name)
		for _, l := range sectionReport(g.Tasks, today) {
			b.WriteString(l + "\n")
		}
	}
	return b.String()
}

func sectionReport(ts []*Task, today string) []string {
	blk := sectionBlock(ts, today)
	var out []string
	in := false
	for _, l := range blk { // the block without its kanban fence
		if strings.HasPrefix(l, "```") {
			in = !in
			continue
		}
		if !in {
			out = append(out, l)
		}
	}
	return out
}

// Gantt is a ```gantt fence (RULES §38): a section per project, a bar per
// task from the day it was added: its est in days, else until it was done,
// else until it is due, else one day.
func Gantt(f *File, today string) string {
	start := today
	for _, t := range f.Tasks {
		if t.Added != "" && t.Added < start {
			start = t.Added
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "```gantt start=%s\n", start)
	for _, g := range f.Groups(nil) {
		if len(g.Tasks) == 0 {
			continue
		}
		fmt.Fprintf(&b, "section %s\n", g.Name)
		for _, t := range g.Tasks {
			from := t.Added
			if from == "" {
				from = start
			}
			line := fmt.Sprintf("#%d %s · from %s · %dd", t.ID, cardText(t.Text), from, barDays(t, from))
			if t.Done {
				line += " · 100%"
			}
			b.WriteString(line + "\n")
		}
	}
	b.WriteString("```\n")
	return b.String()
}

func barDays(t *Task, from string) int {
	if t.Est != "" && (strings.HasSuffix(t.Est, "d") || strings.HasSuffix(t.Est, "w")) {
		n := 0
		fmt.Sscanf(t.Est, "%d", &n)
		if strings.HasSuffix(t.Est, "w") {
			n *= 7
		}
		if n > 0 {
			return n
		}
	}
	end := t.Finished
	if end == "" {
		end = t.Due
	}
	a, err1 := time.Parse(DateFmt, from)
	z, err2 := time.Parse(DateFmt, end)
	if err1 != nil || err2 != nil || z.Before(a) {
		return 1
	}
	return int(z.Sub(a).Hours()/24) + 1
}
