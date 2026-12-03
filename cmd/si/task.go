package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/tasks"
	"github.com/felipeg48/simple-ideas/internal/ui"
)

const taskUsage = `si task: a task list in tasks.md (type: task)
  si task add "text" [--project N] [--priority high|medium|low] [--due YYYY-MM-DD] [--who name] [--est 2h]
  si task add project "Name"
  si task modify "new text" --task N      (the same flags change the rest; --project N moves it)
  si task done N [N…] | reopen N | start N | stop [N] | rm N
  si task list [--project N] [--all] [--output html|md|adoc|kanban|gantt|json] [-o file]
  The file: --file, else the nearest tasks.md here or above, else ./tasks.md (made by the first add).
`

// runTask is si task.
func runTask(args []string, o *options, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, taskUsage)
		return exitUsage
	}
	cmd, rest := args[0], args[1:]
	path, found := taskFile(o.taskFile)
	if !found && cmd != "add" {
		fmt.Fprintf(stderr, "si task: no tasks.md here or in a folder above (si task add \"…\" makes one, or --file)\n")
		return exitProblems
	}
	src := tasks.New("")
	if found {
		raw, err := os.ReadFile(path)
		if err != nil {
			return taskErr(stderr, err)
		}
		src = string(raw)
	}
	f := tasks.Parse(src)
	now := time.Now()
	today := now.Format(tasks.DateFmt)
	fancy := ui.Fancy(stdout, stderr)
	changed := false
	switch cmd {
	case "add":
		if len(rest) == 2 && rest[0] == "project" {
			p, err := f.AddProject(rest[1])
			if err != nil {
				return taskErr(stderr, err)
			}
			fmt.Fprintf(stdout, "project %d: %s\n", p.ID, p.Name)
			changed = true
			break
		}
		t := &tasks.Task{Text: strings.Join(rest, " ")}
		if err := taskFlags(t, o, f, true); err != nil {
			return taskErr(stderr, err)
		}
		t, err := f.Add(t, today)
		if err != nil {
			return taskErr(stderr, err)
		}
		fmt.Fprintf(stdout, "added #%d to %s: %s\n", t.ID, f.ProjectName(t.Project), t.Text)
		changed = true
	case "modify", "edit":
		id, text := o.taskID, strings.Join(rest, " ")
		if id == "" && len(rest) > 0 { // si task modify 4 "new text" works too
			if _, err := strconv.Atoi(rest[0]); err == nil {
				id, text = rest[0], strings.Join(rest[1:], " ")
			}
		}
		t, err := taskByID(f, id)
		if err != nil {
			return taskErr(stderr, err)
		}
		if strings.TrimSpace(text) != "" {
			t.Text = strings.TrimSpace(text)
		}
		if err := taskFlags(t, o, f, false); err != nil {
			return taskErr(stderr, err)
		}
		f.Save(t)
		if o.taskProject != "" {
			p, _ := strconv.Atoi(o.taskProject)
			if p != t.Project {
				if err := f.Move(t, p); err != nil {
					return taskErr(stderr, err)
				}
			}
		}
		t, _ = f.Task(t.ID)
		_, line, _ := strings.Cut(t.Line(), "] ")
		fmt.Fprintln(stdout, "changed "+line)
		changed = true
	case "done", "reopen", "start", "rm", "remove":
		if len(rest) == 0 && o.taskID != "" {
			rest = []string{o.taskID}
		}
		if len(rest) == 0 {
			return usageErr(stderr, "si task "+cmd+" needs a task number: si task "+cmd+" 3")
		}
		for _, a := range rest {
			t, err := taskByID(f, a)
			if err != nil {
				return taskErr(stderr, err)
			}
			switch cmd {
			case "done":
				ran := f.Stop(t, now)
				f.Finish(t, now)
				msg := fmt.Sprintf("done #%d: %s", t.ID, t.Text)
				if ran > 0 {
					msg += " (" + tasks.FormatDuration(ran) + " more)"
				}
				if t.Spent > 0 {
					msg += " · " + tasks.FormatDuration(t.Spent) + " in all"
				}
				fmt.Fprintln(stdout, msg)
			case "reopen":
				f.Reopen(t)
				fmt.Fprintf(stdout, "open again #%d: %s\n", t.ID, t.Text)
			case "start":
				if err := f.Start(t, now); err != nil {
					return taskErr(stderr, err)
				}
				fmt.Fprintf(stdout, "started #%d at %s: %s\n", t.ID, now.Format("15:04"), t.Text)
			default:
				f.Remove(t)
				fmt.Fprintf(stdout, "removed #%d: %s\n", t.ID, t.Text)
			}
		}
		changed = true
	case "stop":
		ids := rest
		if len(ids) == 0 { // every running timer
			for _, t := range f.Tasks {
				if t.Started != "" {
					ids = append(ids, strconv.Itoa(t.ID))
				}
			}
			if len(ids) == 0 {
				fmt.Fprintln(stdout, "no timer is running")
				return exitOK
			}
		}
		for _, a := range ids {
			t, err := taskByID(f, a)
			if err != nil {
				return taskErr(stderr, err)
			}
			if t.Started == "" {
				return taskErr(stderr, fmt.Errorf("#%d has no running timer (si task start %d)", t.ID, t.ID))
			}
			ran := f.Stop(t, now)
			fmt.Fprintf(stdout, "stopped #%d after %s · %s in all: %s\n", t.ID, tasks.FormatDuration(ran), tasks.FormatDuration(t.Spent), t.Text)
		}
		changed = true
	case "list", "ls":
		return taskList(f, path, o, stdout, stderr, now, fancy)
	default:
		fmt.Fprintf(stderr, "si task: unknown %q\n%s", cmd, taskUsage)
		return exitUsage
	}
	if changed {
		if err := writeAtomic(path, f.String()); err != nil {
			return taskErr(stderr, err)
		}
		if !found {
			fmt.Fprintf(stdout, "  (made %s)\n", path)
		}
	}
	return exitOK
}

func taskErr(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "si task: %v\n", err)
	return exitProblems
}

// taskFile is --file, else the nearest tasks.md here or above (found), else
// ./tasks.md (not found).
func taskFile(flag string) (string, bool) {
	if flag != "" {
		_, err := os.Stat(flag)
		return flag, err == nil
	}
	dir, _ := os.Getwd()
	for d := dir; ; {
		p := filepath.Join(d, "tasks.md")
		if _, err := os.Stat(p); err == nil {
			return p, true
		}
		up := filepath.Dir(d)
		if up == d {
			break
		}
		d = up
	}
	return filepath.Join(dir, "tasks.md"), false
}

func taskByID(f *tasks.File, s string) (*tasks.Task, error) {
	if s == "" {
		return nil, fmt.Errorf("which task? --task N (si task list shows the numbers)")
	}
	id, err := strconv.Atoi(strings.TrimPrefix(s, "#"))
	if err != nil {
		return nil, fmt.Errorf("%q is not a task number", s)
	}
	return f.Task(id)
}

// taskFlags applies --project (on add), --priority, --due, --who and --est;
// "none" clears one.
func taskFlags(t *tasks.Task, o *options, f *tasks.File, adding bool) error {
	if adding && o.taskProject != "" {
		p, err := strconv.Atoi(o.taskProject)
		if err != nil {
			return fmt.Errorf("--project takes the project's number (si task list shows them)")
		}
		if _, err := f.Project(p); err != nil {
			return err
		}
		t.Project = p
	}
	if v := o.taskPriority; v != "" {
		switch v {
		case "high", "medium", "low":
			t.Priority = v
		case "none":
			t.Priority = ""
		default:
			return fmt.Errorf("--priority is high, medium, low or none")
		}
	}
	if v := o.taskDue; v != "" {
		switch v {
		case "none":
			t.Due = ""
		case "today":
			t.Due = time.Now().Format(tasks.DateFmt)
		case "tomorrow":
			t.Due = time.Now().AddDate(0, 0, 1).Format(tasks.DateFmt)
		default:
			if _, err := time.Parse(tasks.DateFmt, v); err != nil {
				return fmt.Errorf("--due is YYYY-MM-DD, today, tomorrow or none")
			}
			t.Due = v
		}
	}
	if v := o.taskWho; v != "" {
		t.Who = strings.TrimPrefix(v, "@")
		if v == "none" {
			t.Who = ""
		}
	}
	if v := o.taskEst; v != "" {
		if v == "none" {
			t.Est = ""
		} else if _, err := tasks.ParseDuration(strings.TrimSuffix(v, "w")); err != nil && !strings.HasSuffix(v, "w") {
			return fmt.Errorf("--est is a length: 2h, 45m, 3d, 1w")
		} else {
			t.Est = v
		}
	}
	return nil
}

func writeAtomic(path, text string) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(text), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// taskList prints the tasks, or a report with --output.
func taskList(f *tasks.File, path string, o *options, stdout, stderr io.Writer, now time.Time, fancy bool) int {
	today := now.Format(tasks.DateFmt)
	only := -1
	if o.taskProject != "" {
		p, err := strconv.Atoi(o.taskProject)
		if err != nil {
			return taskErr(stderr, fmt.Errorf("--project takes the project's number"))
		}
		if _, err := f.Project(p); err != nil {
			return taskErr(stderr, err)
		}
		only = p
	}
	keep := func(t *tasks.Task) bool { return (o.all || !t.Done) && (only < 0 || t.Project == only) }
	format, target := taskOutput(o.output)
	if format != "" {
		return taskReport(f, path, format, target, keep, o, stdout, stderr, today)
	}
	c := func(code, s string) string {
		if !fancy {
			return s
		}
		return "\x1b[" + code + "m" + s + "\x1b[0m"
	}
	for _, g := range f.Groups(nil) {
		if only >= 0 && g.ID != only {
			continue
		}
		cnt := tasks.Count(g.Tasks, today)
		head := g.Name
		if g.ID > 0 {
			head += c("2", fmt.Sprintf(" · project %d", g.ID))
		}
		info := fmt.Sprintf("%d of %d done", cnt.Done, cnt.All)
		if cnt.Spent > 0 {
			info += " · " + tasks.FormatDuration(cnt.Spent) + " logged"
		}
		fmt.Fprintf(stdout, "%s  %s\n", c("1", head), c("2", info))
		shown := 0
		for _, t := range tasks.Sorted(g.Tasks) {
			if !keep(t) {
				continue
			}
			shown++
			box := "☐"
			switch t.State() {
			case "Done":
				box = c("32", "☑")
			case "Doing":
				box = c("36", "▶")
			}
			var meta []string
			switch t.Priority {
			case "high":
				meta = append(meta, c("31", "high"))
			case "medium":
				meta = append(meta, c("33", "medium"))
			case "low":
				meta = append(meta, c("2", "low"))
			}
			if t.Who != "" {
				meta = append(meta, "@"+t.Who)
			}
			if t.Due != "" {
				d := "due " + t.Due
				if t.Late(today) {
					d = c("31", d+" late")
				}
				meta = append(meta, d)
			}
			if t.Spent > 0 || t.Est != "" {
				tm := tasks.FormatDuration(t.Spent)
				if t.Est != "" {
					tm += " / " + t.Est
				}
				meta = append(meta, tm)
			}
			if r := t.Running(now); t.Started != "" {
				meta = append(meta, c("36", "running "+tasks.FormatDuration(r)))
			}
			if t.Done && t.Finished != "" {
				meta = append(meta, "done "+t.Finished)
			}
			text := t.Text
			if t.Done {
				text = c("2", text)
			}
			fmt.Fprintf(stdout, "  %s %-5s %s", box, "#"+strconv.Itoa(t.ID), text)
			if len(meta) > 0 {
				fmt.Fprintf(stdout, "  %s", c("2", "·")+" "+strings.Join(meta, c("2", " · ")))
			}
			fmt.Fprintln(stdout)
		}
		if shown == 0 {
			fmt.Fprintln(stdout, c("2", "  nothing open"))
		}
	}
	var all []*tasks.Task
	for _, t := range f.Tasks {
		if only < 0 || t.Project == only {
			all = append(all, t)
		}
	}
	fmt.Fprintln(stdout, c("2", tasks.Count(all, today).Summary()+" · "+taskRel(path)))
	return exitOK
}

func taskRel(p string) string {
	if wd, err := os.Getwd(); err == nil {
		if r, err := filepath.Rel(wd, p); err == nil && !strings.HasPrefix(r, "..") {
			return r
		}
	}
	return p
}

// taskOutput reads --output: a format (html, md, adoc, kanban, gantt, json)
// or a file whose extension names it.
func taskOutput(v string) (format, target string) {
	switch v {
	case "":
		return "", ""
	case "html", "md", "markdown", "adoc", "asciidoc", "kanban", "gantt", "json":
		return strings.NewReplacer("markdown", "md", "asciidoc", "adoc").Replace(v), ""
	}
	switch strings.ToLower(filepath.Ext(v)) {
	case ".html", ".htm":
		return "html", v
	case ".adoc", ".asciidoc":
		return "adoc", v
	case ".json":
		return "json", v
	}
	return "md", v
}

func taskReport(f *tasks.File, path, format, target string, keep func(*tasks.Task) bool, o *options, stdout, stderr io.Writer, today string) int {
	title := "Tasks"
	if d, err := deck.Parse(path); err == nil && d.Meta.Title != "" {
		title = d.Meta.Title
	}
	var out string
	switch format {
	case "html":
		src := f.String()
		if !strings.Contains(src, "type: task") {
			src = tasks.New(title) + "\n" + src
		}
		d, err := deck.ParseSource(path, src, deck.Meta{Type: "task"})
		if err != nil {
			return taskErr(stderr, err)
		}
		res := render.Document(d, render.Options{Media: render.MediaInline, Theme: o.theme})
		if target == "" {
			target = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) + ".html"
		}
		if err := os.WriteFile(target, res.HTML, 0o644); err != nil {
			return taskErr(stderr, err)
		}
		abs, _ := filepath.Abs(target)
		fmt.Fprintf(stdout, "si task: %s\n", taskRel(abs))
		if o.open {
			openBrowser("file://" + abs)
		}
		return exitOK
	case "md":
		out = tasks.Report(f, title, today)
	case "adoc":
		out = deck.MarkdownToAdoc(tasks.Report(f, title, today))
	case "kanban":
		var ts []*tasks.Task
		for _, t := range f.Tasks {
			if keep(t) || t.Done {
				ts = append(ts, t)
			}
		}
		out = tasks.Kanban(ts)
	case "gantt":
		out = tasks.Gantt(f, today)
	case "json":
		type jt struct {
			ID       int      `json:"id"`
			Text     string   `json:"text"`
			State    string   `json:"state"`
			Project  int      `json:"project"`
			Priority string   `json:"priority,omitempty"`
			Who      string   `json:"who,omitempty"`
			Due      string   `json:"due,omitempty"`
			Est      string   `json:"est,omitempty"`
			Minutes  int      `json:"minutes,omitempty"`
			Started  string   `json:"started,omitempty"`
			Done     string   `json:"done,omitempty"`
			Added    string   `json:"added,omitempty"`
			Tags     []string `json:"tags,omitempty"`
		}
		var list []jt
		for _, t := range f.Tasks {
			if !keep(t) {
				continue
			}
			list = append(list, jt{t.ID, t.Text, t.State(), t.Project, t.Priority, t.Who, t.Due, t.Est, int(t.Spent.Minutes()), t.Started, t.Finished, t.Added, t.Tags})
		}
		type jp struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		}
		var ps []jp
		for _, p := range f.Projects {
			ps = append(ps, jp{p.ID, p.Name})
		}
		b, _ := json.MarshalIndent(map[string]any{"projects": ps, "tasks": list}, "", "  ")
		out = string(b) + "\n"
	}
	if target != "" {
		if err := os.WriteFile(target, []byte(out), 0o644); err != nil {
			return taskErr(stderr, err)
		}
		fmt.Fprintf(stdout, "si task: %s\n", target)
		return exitOK
	}
	io.WriteString(stdout, out)
	return exitOK
}
