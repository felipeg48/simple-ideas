// Package tasks is si task: a task list kept in a Markdown file (type:
// task). Parse reads it, the ops change only the lines they touch (every
// other line is kept as written), String writes it back; Page, Kanban and
// Gantt turn it into Markdown that si's renderers draw. Standard library only.
package tasks

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DateFmt and StampFmt are how dates and a running timer's start are written.
const (
	DateFmt  = "2006-01-02"
	StampFmt = "2006-01-02 15:04"
)

// Task is one `- [ ] #N text · …` line.
type Task struct {
	ID       int
	Done     bool
	Doing    bool
	Text     string
	Project  int    // 0: the inbox
	Priority string // high, medium, low or ""
	Who      string // without the @
	Due      string // YYYY-MM-DD
	Est      string // 2h, 3d
	Spent    time.Duration
	Started  string // YYYY-MM-DD HH:MM while the timer runs
	Finished string // the done date
	Added    string
	Tags     []string // without the #
	Extra    []string // pieces si does not know, kept
	line     int
}

// Project is a `## Name · project N` heading.
type Project struct {
	ID   int
	Name string
	line int
}

// File is a task file: its lines, and the tasks and projects found in them.
type File struct {
	lines    []string
	Tasks    []*Task
	Projects []*Project
}

var (
	taskRE    = regexp.MustCompile(`^[-*] \[([ xX])\] #(\d+)(?:\s+(.*))?$`)
	projectRE = regexp.MustCompile(`^##\s+(.+?)\s+·\s+project\s+(\d+)\s*$`)
	headRE    = regexp.MustCompile(`^#{1,6}\s`)
	dateRE    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// New is the text of a new task file.
func New(title string) string {
	if title == "" {
		title = "Tasks"
	}
	return "---\ntype: task\ntitle: " + title + "\n---\n\n# " + title + "\n"
}

// Parse reads a task file.
func Parse(src string) *File {
	f := &File{lines: strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")}
	f.scan()
	return f
}

func (f *File) scan() {
	f.Tasks, f.Projects = nil, nil
	proj := 0
	inFM, fence := false, ""
	for i, l := range f.lines {
		if i == 0 && l == "---" {
			inFM = true
			continue
		}
		if inFM {
			inFM = l != "---"
			continue
		}
		t := strings.TrimSpace(l)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:3]
			continue
		}
		if m := projectRE.FindStringSubmatch(l); m != nil {
			id, _ := strconv.Atoi(m[2])
			f.Projects = append(f.Projects, &Project{ID: id, Name: m[1], line: i})
			proj = id
			continue
		}
		if strings.HasPrefix(l, "## ") || strings.HasPrefix(l, "# ") {
			if strings.HasPrefix(l, "## ") {
				proj = 0 // a heading that is not a project: its tasks are the inbox's
			}
			continue
		}
		if m := taskRE.FindStringSubmatch(l); m != nil {
			id, _ := strconv.Atoi(m[2])
			t := parseTask(m[3])
			t.ID, t.Done, t.Project, t.line = id, m[1] != " ", proj, i
			f.Tasks = append(f.Tasks, t)
		}
	}
}

func parseTask(rest string) *Task {
	parts := strings.Split(rest, " · ")
	t := &Task{Text: strings.TrimSpace(parts[0])}
	for _, p := range parts[1:] {
		p = strings.TrimSpace(p)
		k, v, _ := strings.Cut(p, " ")
		switch {
		case p == "high" || p == "medium" || p == "low":
			t.Priority = p
		case p == "doing":
			t.Doing = true
		case strings.HasPrefix(p, "@") && !strings.Contains(p, " "):
			t.Who = p[1:]
		case strings.HasPrefix(p, "#") && len(p) > 1 && !strings.Contains(p, " "):
			t.Tags = append(t.Tags, p[1:])
		case k == "due" && dateRE.MatchString(v):
			t.Due = v
		case k == "done" && dateRE.MatchString(v):
			t.Finished = v
		case k == "added" && dateRE.MatchString(v):
			t.Added = v
		case k == "est" && v != "":
			t.Est = v
		case k == "started" && isStamp(v):
			t.Started = v
		case k == "spent":
			if d, err := ParseDuration(v); err == nil {
				t.Spent = d
				continue
			}
			t.Extra = append(t.Extra, p)
		default:
			t.Extra = append(t.Extra, p)
		}
	}
	return t
}

func isStamp(s string) bool {
	_, err := time.ParseInLocation(StampFmt, s, time.Local)
	return err == nil
}

// Line is the task as its Markdown line.
func (t *Task) Line() string {
	box := " "
	if t.Done {
		box = "x"
	}
	parts := []string{fmt.Sprintf("- [%s] #%d %s", box, t.ID, strings.ReplaceAll(t.Text, " · ", " - "))}
	add := func(s string) {
		if s != "" {
			parts = append(parts, s)
		}
	}
	add(t.Priority)
	if t.Doing && !t.Done {
		add("doing")
	}
	if t.Who != "" {
		add("@" + t.Who)
	}
	if t.Due != "" {
		add("due " + t.Due)
	}
	if t.Est != "" {
		add("est " + t.Est)
	}
	if t.Spent > 0 {
		add("spent " + FormatDuration(t.Spent))
	}
	if t.Started != "" {
		add("started " + t.Started)
	}
	if t.Done && t.Finished != "" {
		add("done " + t.Finished)
	}
	if t.Added != "" {
		add("added " + t.Added)
	}
	for _, g := range t.Tags {
		add("#" + g)
	}
	for _, x := range t.Extra {
		add(x)
	}
	return strings.Join(parts, " · ")
}

// State is To do, Doing or Done.
func (t *Task) State() string {
	switch {
	case t.Done:
		return "Done"
	case t.Doing || t.Started != "":
		return "Doing"
	}
	return "To do"
}

// Running is how long the timer has run, 0 when it is stopped.
func (t *Task) Running(now time.Time) time.Duration {
	if t.Started == "" {
		return 0
	}
	s, err := time.ParseInLocation(StampFmt, t.Started, time.Local)
	if err != nil || now.Before(s) {
		return 0
	}
	return now.Sub(s)
}

// Late: open, with a due date before today.
func (t *Task) Late(today string) bool { return !t.Done && t.Due != "" && t.Due < today }

func (f *File) String() string { return strings.Join(f.lines, "\n") }

// Task finds a task by id.
func (f *File) Task(id int) (*Task, error) {
	for _, t := range f.Tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return nil, fmt.Errorf("no task #%d", id)
}

// Project finds a project by id (0 is the inbox).
func (f *File) Project(id int) (*Project, error) {
	if id == 0 {
		return &Project{Name: "Inbox"}, nil
	}
	for _, p := range f.Projects {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, fmt.Errorf("no project %d (si task list shows them)", id)
}

// ProjectName is a project's name, "Inbox" for 0.
func (f *File) ProjectName(id int) string {
	p, err := f.Project(id)
	if err != nil {
		return "project " + strconv.Itoa(id)
	}
	return p.Name
}

func (f *File) nextTask() int {
	n := 0
	for _, t := range f.Tasks {
		n = max(n, t.ID)
	}
	return n + 1
}

// Save rewrites a task's line.
func (f *File) Save(t *Task) { f.lines[t.line] = t.Line() }

// Add adds a task to a project (0: the inbox) and returns it.
func (f *File) Add(t *Task, today string) (*Task, error) {
	if strings.TrimSpace(t.Text) == "" {
		return nil, fmt.Errorf("a task needs its text")
	}
	if _, err := f.Project(t.Project); err != nil {
		return nil, err
	}
	t.ID = f.nextTask()
	if t.Added == "" {
		t.Added = today
	}
	f.insert(f.endOf(t.Project), []string{t.Line()})
	return f.Task(t.ID)
}

// AddProject adds a `## Name · project N` section at the end and returns it.
func (f *File) AddProject(name string) (*Project, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("a project needs its name")
	}
	n := 0
	for _, p := range f.Projects {
		if strings.EqualFold(p.Name, name) {
			return nil, fmt.Errorf("project %d is already called %q", p.ID, p.Name)
		}
		n = max(n, p.ID)
	}
	end := len(f.lines)
	for end > 0 && strings.TrimSpace(f.lines[end-1]) == "" {
		end--
	}
	f.lines = append(f.lines[:end], "", fmt.Sprintf("## %s · project %d", name, n+1), "")
	f.scan()
	return f.Project(n + 1)
}

// Move puts a task (and the lines indented under it) at the end of another
// project.
func (f *File) Move(t *Task, project int) error {
	if _, err := f.Project(project); err != nil {
		return err
	}
	block := f.block(t.line)
	saved := append([]string{t.Line()}, f.lines[t.line+1:t.line+len(block)]...)
	f.lines = append(f.lines[:t.line], f.lines[t.line+len(block):]...)
	f.scan()
	f.insert(f.endOf(project), saved)
	return nil
}

// Remove deletes a task and the lines indented under it.
func (f *File) Remove(t *Task) {
	n := len(f.block(t.line))
	f.lines = append(f.lines[:t.line], f.lines[t.line+n:]...)
	f.scan()
}

// block is the task's line and the indented lines under it.
func (f *File) block(i int) []string {
	j := i + 1
	for j < len(f.lines) && (strings.HasPrefix(f.lines[j], " ") || strings.HasPrefix(f.lines[j], "\t")) {
		j++
	}
	return f.lines[i:j]
}

// endOf is where a new task of the project goes: after its last task (and
// the lines under it), else after its heading (the inbox: after the title).
func (f *File) endOf(project int) int {
	last := -1
	for _, t := range f.Tasks {
		if t.Project == project {
			last = t.line + len(f.block(t.line))
		}
	}
	if last >= 0 {
		return last
	}
	if project != 0 {
		for _, p := range f.Projects {
			if p.ID == project {
				return f.afterHeading(p.line)
			}
		}
	}
	for i, l := range f.lines { // the inbox: under the title, before the first section
		if strings.HasPrefix(l, "# ") {
			return f.afterHeading(i)
		}
	}
	for i, l := range f.lines {
		if strings.HasPrefix(l, "## ") {
			return i
		}
	}
	return len(f.lines)
}

// afterHeading: after the heading and the paragraph under it, if any.
func (f *File) afterHeading(i int) int {
	j := i + 1
	for j < len(f.lines) && strings.TrimSpace(f.lines[j]) == "" {
		j++
	}
	if j < len(f.lines) && !headRE.MatchString(f.lines[j]) && !taskRE.MatchString(f.lines[j]) { // a paragraph: after it
		for j < len(f.lines) && strings.TrimSpace(f.lines[j]) != "" {
			j++
		}
		return j
	}
	return i + 1
}

// insert puts lines at i, with a blank line before them when they follow a
// heading or a paragraph, and after them before a heading.
func (f *File) insert(i int, lines []string) {
	if i > 0 && strings.TrimSpace(f.lines[i-1]) != "" && !taskRE.MatchString(f.lines[i-1]) && !strings.HasPrefix(f.lines[i-1], " ") {
		lines = append([]string{""}, lines...)
	}
	if i < len(f.lines) && headRE.MatchString(f.lines[i]) {
		lines = append(lines, "")
	}
	f.lines = append(f.lines[:i], append(lines, f.lines[i:]...)...)
	f.scan()
}

// Start starts a task's timer (and marks it doing).
func (f *File) Start(t *Task, now time.Time) error {
	if t.Done {
		return fmt.Errorf("#%d is done (si task reopen %d first)", t.ID, t.ID)
	}
	if t.Started != "" {
		return fmt.Errorf("#%d is already running since %s", t.ID, t.Started)
	}
	t.Started, t.Doing = now.Format(StampFmt), true
	f.Save(t)
	return nil
}

// Stop stops a task's timer and adds the time to spent; it says how long it ran.
func (f *File) Stop(t *Task, now time.Time) time.Duration {
	d := t.Running(now).Round(time.Minute)
	if t.Started == "" {
		return 0
	}
	t.Spent += d
	t.Started = ""
	f.Save(t)
	return d
}

// Finish marks a task done today, its timer stopped.
func (f *File) Finish(t *Task, now time.Time) {
	f.Stop(t, now)
	t.Done, t.Doing, t.Finished = true, false, now.Format(DateFmt)
	f.Save(t)
}

// Reopen makes a done task open again.
func (f *File) Reopen(t *Task) {
	t.Done, t.Finished = false, ""
	f.Save(t)
}

// ParseDuration reads 1h20m, 45m, 2h, 1d (8 hours), 1d2h.
func ParseDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	var total time.Duration
	if i := strings.Index(s, "d"); i > 0 {
		n, err := strconv.Atoi(s[:i])
		if err != nil {
			return 0, fmt.Errorf("%q is not a time (1h20m, 45m, 2d)", s)
		}
		total, s = time.Duration(n)*8*time.Hour, s[i+1:]
	}
	if s == "" {
		return total, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("%q is not a time (1h20m, 45m, 2d)", s)
	}
	return total + d, nil
}

// FormatDuration writes 1h20m, 45m, 3h.
func FormatDuration(d time.Duration) string {
	d = d.Round(time.Minute)
	h, m := int(d/time.Hour), int(d%time.Hour/time.Minute)
	switch {
	case h == 0:
		return strconv.Itoa(m) + "m"
	case m == 0:
		return strconv.Itoa(h) + "h"
	}
	return fmt.Sprintf("%dh%02dm", h, m)
}

// Group is a project with its tasks, in file order.
type Group struct {
	ID    int
	Name  string
	Tasks []*Task
}

// Groups are the inbox (when it has tasks) and every project, with the
// tasks keep picks.
func (f *File) Groups(keep func(*Task) bool) []Group {
	var gs []Group
	ids := []int{0}
	for _, p := range f.Projects {
		ids = append(ids, p.ID)
	}
	for _, id := range ids {
		g := Group{ID: id, Name: f.ProjectName(id)}
		for _, t := range f.Tasks {
			if t.Project == id && (keep == nil || keep(t)) {
				g.Tasks = append(g.Tasks, t)
			}
		}
		if id != 0 || len(g.Tasks) > 0 {
			gs = append(gs, g)
		}
	}
	return gs
}

// Counts are a list's numbers.
type Counts struct {
	All, Todo, Doing, Done, Late int
	Spent                        time.Duration
}

// Count counts tasks.
func Count(ts []*Task, today string) Counts {
	var c Counts
	for _, t := range ts {
		c.All++
		c.Spent += t.Spent
		switch t.State() {
		case "Done":
			c.Done++
		case "Doing":
			c.Doing++
		default:
			c.Todo++
		}
		if t.Late(today) {
			c.Late++
		}
	}
	return c
}

// Pct is the share done, 0-100.
func (c Counts) Pct() int {
	if c.All == 0 {
		return 0
	}
	return c.Done * 100 / c.All
}

// Summary is a one-line account: "7 tasks · 3 to do · 1 doing · 3 done (42%) · 2h logged".
func (c Counts) Summary() string {
	s := fmt.Sprintf("%d tasks · %d to do · %d doing · %d done (%d%%)", c.All, c.Todo, c.Doing, c.Done, c.Pct())
	if c.Late > 0 {
		s += fmt.Sprintf(" · %d late", c.Late)
	}
	if c.Spent > 0 {
		s += " · " + FormatDuration(c.Spent) + " logged"
	}
	return s
}

// byPriority orders open tasks: running, then high, medium, none, low; done last.
func byPriority(ts []*Task) []*Task {
	rank := map[string]int{"high": 0, "medium": 1, "": 2, "low": 3}
	out := append([]*Task(nil), ts...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Done != b.Done {
			return !a.Done
		}
		if (a.State() == "Doing") != (b.State() == "Doing") {
			return a.State() == "Doing"
		}
		return rank[a.Priority] < rank[b.Priority]
	})
	return out
}

// Sorted is ts in the order a list shows them.
func Sorted(ts []*Task) []*Task { return byPriority(ts) }
