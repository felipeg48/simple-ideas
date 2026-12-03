package tasks

import (
	"strings"
	"testing"
	"time"
)

const today = "2026-12-02"

func TestRoundTripKeepsEverything(t *testing.T) {
	src := "---\ntype: task\ntitle: Work\n---\n\n# Work\n\nWhat we do this month.\n\n- [ ] #1 Inbox thing · added 2026-12-01\n  a note under it\n\n## Simple Ideas · project 1\n\nThe tool.\n\n- [x] #2 Ship · spent 45m · done 2026-12-02 · added 2026-12-01 · odd piece\n- [ ] #3 Promo · high · @ana · due 2026-12-01 · added 2026-11-30 · #marketing\n\n```\n- [ ] #9 in a fence\n```\n"
	f := Parse(src)
	if f.String() != src {
		t.Fatalf("round trip changed the file:\n%s", f.String())
	}
	if len(f.Tasks) != 3 || len(f.Projects) != 1 {
		t.Fatalf("tasks %d projects %d", len(f.Tasks), len(f.Projects))
	}
	t3, _ := f.Task(3)
	if t3.Project != 1 || t3.Priority != "high" || t3.Who != "ana" || t3.Due != "2026-12-01" || t3.Tags[0] != "marketing" || !t3.Late(today) {
		t.Errorf("task 3 = %+v", t3)
	}
	t2, _ := f.Task(2)
	if !t2.Done || t2.Spent != 45*time.Minute || t2.Extra[0] != "odd piece" {
		t.Errorf("task 2 = %+v", t2)
	}
	for _, tk := range f.Tasks { // every line writes back as it was read
		if got := tk.Line(); got != f.lines[tk.line] {
			t.Errorf("line %q wrote %q", f.lines[tk.line], got)
		}
	}
}

func TestOps(t *testing.T) {
	f := Parse(New("Tasks"))
	a, err := f.Add(&Task{Text: "remove the background"}, today)
	if err != nil || a.ID != 1 {
		t.Fatal(a, err)
	}
	p, _ := f.AddProject("Simple Ideas")
	if p.ID != 1 {
		t.Fatalf("project id %d", p.ID)
	}
	if _, err := f.AddProject("simple ideas"); err == nil {
		t.Error("same project twice")
	}
	b, _ := f.Add(&Task{Text: "get some promo", Project: 1, Priority: "high"}, today)
	c, _ := f.Add(&Task{Text: "write the spec", Project: 1}, today)
	f.Add(&Task{Text: "another inbox one"}, today)
	if _, err := f.Add(&Task{Text: "x", Project: 7}, today); err == nil {
		t.Error("a missing project took a task")
	}
	want := "---\ntype: task\ntitle: Tasks\n---\n\n# Tasks\n\n- [ ] #1 remove the background · added 2026-12-02\n- [ ] #4 another inbox one · added 2026-12-02\n\n## Simple Ideas · project 1\n\n- [ ] #2 get some promo · high · added 2026-12-02\n- [ ] #3 write the spec · added 2026-12-02\n"
	if f.String() != want {
		t.Fatalf("file:\n%s\nwant:\n%s", f.String(), want)
	}

	// the timer, done
	start := time.Date(2026, 12, 2, 10, 0, 0, 0, time.Local)
	c, _ = f.Task(c.ID)
	if err := f.Start(c, start); err != nil || c.State() != "Doing" {
		t.Fatal(err, c.State())
	}
	if f.Start(c, start) == nil {
		t.Error("started twice")
	}
	if d := f.Stop(c, start.Add(80*time.Minute)); d != 80*time.Minute {
		t.Errorf("ran %v", d)
	}
	f.Start(c, start.Add(2*time.Hour))
	f.Finish(c, start.Add(2*time.Hour+10*time.Minute))
	c, _ = f.Task(c.ID)
	if !c.Done || c.Spent != 90*time.Minute || c.Started != "" || c.Line() != "- [x] #3 write the spec · spent 1h30m · done 2026-12-02 · added 2026-12-02" {
		t.Errorf("done: %s", c.Line())
	}
	f.Reopen(c)
	if c.Done || c.Finished != "" {
		t.Error("reopen")
	}

	// move to the inbox and remove
	b, _ = f.Task(b.ID)
	if err := f.Move(b, 0); err != nil {
		t.Fatal(err)
	}
	b, _ = f.Task(2)
	if b.Project != 0 {
		t.Errorf("moved to %d", b.Project)
	}
	f.Remove(b)
	if _, err := f.Task(2); err == nil {
		t.Error("still there")
	}
	if n, _ := f.Add(&Task{Text: "next"}, today); n.ID != 5 {
		t.Errorf("next id %d", n.ID)
	}
}

func TestAddUnderProseAndIndentedNotes(t *testing.T) {
	f := Parse("# T\n\n## P · project 1\n\nWhy this project.\n\n- [ ] #1 a\n  note\n\n## Q · project 2\n")
	f.Add(&Task{Text: "b", Project: 1}, today)
	f.Add(&Task{Text: "c", Project: 2}, today)
	want := "# T\n\n## P · project 1\n\nWhy this project.\n\n- [ ] #1 a\n  note\n- [ ] #2 b · added 2026-12-02\n\n## Q · project 2\n\n- [ ] #3 c · added 2026-12-02\n"
	if f.String() != want {
		t.Errorf("file:\n%s\nwant:\n%s", f.String(), want)
	}
}

func TestDurations(t *testing.T) {
	for in, want := range map[string]time.Duration{"45m": 45 * time.Minute, "1h20m": 80 * time.Minute, "2h": 2 * time.Hour, "1d": 8 * time.Hour, "1d2h": 10 * time.Hour} {
		if d, err := ParseDuration(in); err != nil || d != want {
			t.Errorf("%s = %v %v", in, d, err)
		}
	}
	if _, err := ParseDuration("soon"); err == nil {
		t.Error("soon parsed")
	}
	if FormatDuration(80*time.Minute) != "1h20m" || FormatDuration(45*time.Minute) != "45m" || FormatDuration(3*time.Hour) != "3h" {
		t.Error("format")
	}
}

func TestPage(t *testing.T) {
	src := "---\ntype: task\n---\n\n# Work\n\nIntro.\n\n- [ ] #1 Inbox thing · added 2026-12-01\n\n## Simple Ideas · project 1\n\nThe tool.\n\n- [x] #2 Ship · done 2026-12-02 · spent 45m\n- [ ] #3 Promo | ads · high · due 2026-12-01\n"
	p := Page(src, today)
	for _, want := range []string{
		"# Work\n\n**3 tasks · 2 to do · 0 doing · 1 done (33%) · 1 late · 45m logged**",
		"Intro.",
		"The tool.",
		"```kanban\ncolumns: To do, Doing, Done\n#3 Promo | ads · To do · high\n#2 Ship · Done\n```",
		"| ✓ | 2 | ~~Ship~~ |",
		`|  | 3 | Promo \| ads | high |  | 2026-12-01 **late** |  |`,
		"1 of 2 done · 1 late · 45m logged",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("missing %q in\n%s", want, p)
		}
	}
	if strings.Contains(p, "- [ ]") {
		t.Errorf("a task line was left:\n%s", p)
	}
	g := Gantt(Parse(src), today)
	if !strings.Contains(g, "```gantt start=2026-12-01\nsection Inbox\n#1 Inbox thing · from 2026-12-01 · 1d\nsection Simple Ideas\n") || !strings.Contains(g, "#2 Ship · from 2026-12-01 · 2d · 100%") {
		t.Errorf("gantt:\n%s", g)
	}
}
