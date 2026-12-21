package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/publish"
)

// si skilljar (#53): what a CI job needs around si publish --to skilljar,
// with only an API key: list and get courses (read only), publish a course
// to a domain, take it off a domain, delete it. The writes are dry runs
// unless --yes, like si publish. A <course> is a course folder (its id from
// .si/publish/skilljar.json) or a Skilljar course id.

var (
	sjIDPattern     = regexp.MustCompile(`^[0-9a-z]+$`)              // the API's course_id pattern
	sjDomainPattern = regexp.MustCompile(`^[-:\.0-9a-z]+$`)          // the API's domain_name pattern
	sjSlugPattern   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)+$`) // the API's slug pattern: lowercase words joined by - (#55)
)

// newSkillJar is the client si skilljar uses; tests point it at a fake.
var newSkillJar = publish.NewSkillJar

func runSkilljar(rest []string, o *options, stdout, stderr io.Writer) int {
	if len(rest) == 0 {
		return usageErr(stderr, "skilljar needs an action: list, get <course>, publish <course> --domain D, unpublish <course> --domain D, rm <course>")
	}
	creds, err := publish.Load()
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	act, args := rest[0], rest[1:]
	reads := act == "list" || act == "get"
	if creds.SkillJar.Key == "" && (reads || o.yes) {
		return needLogin(stderr, "skilljar")
	}
	sj := newSkillJar(firstNonBlank(creds.SkillJar.Key, "<not logged in>"))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if act == "list" {
		if len(args) != 0 {
			return usageErr(stderr, "skilljar list takes no arguments")
		}
		cs, err := sj.Courses(ctx)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		if o.json {
			return printJSON(stdout, cs)
		}
		for _, c := range cs {
			fmt.Fprintf(stdout, "%-14s %-20s %s\n", c.ID, firstNonBlank(c.Modified, "-"), c.Title)
		}
		fmt.Fprintf(stdout, "%d course(s)\n", len(cs))
		return exitOK
	}
	if len(args) != 1 {
		return usageErr(stderr, "skilljar "+act+" needs one <course>: a course folder or a Skilljar course id")
	}
	id, dir, err := sjCourseID(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if act == "get" {
		info, err := sj.CourseInfo(ctx, id)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		if o.json {
			return printJSON(stdout, info)
		}
		fmt.Fprintf(stdout, "%s  %s\n", info.ID, info.Title)
		if info.Modified != "" {
			fmt.Fprintf(stdout, "modified: %s\n", info.Modified)
		}
		fmt.Fprintf(stdout, "lessons: %d\n", len(info.Lessons))
		for i, l := range info.Lessons {
			fmt.Fprintf(stdout, "  %2d. %-12s %s\n", i+1, l.Type, l.Title)
		}
		if len(info.Published) == 0 {
			fmt.Fprintln(stdout, "published: nowhere")
		}
		for _, p := range info.Published {
			shown := ""
			if p.Hidden {
				shown = " (hidden)"
			}
			fmt.Fprintf(stdout, "published: %s /%s %s%s\n", p.Domain, p.Slug, p.URL, shown)
		}
		return exitOK
	}
	if act != "publish" && act != "unpublish" && act != "rm" {
		return usageErr(stderr, "skilljar: unknown action "+act+" (list, get, publish, unpublish, rm)")
	}
	if act != "rm" {
		if !sjDomainPattern.MatchString(o.domain) {
			return usageErr(stderr, "skilljar "+act+" needs --domain <name> (lowercase, as in the Skilljar dashboard: academy.example.com)")
		}
	}
	if o.slug != "" && !sjSlugPattern.MatchString(o.slug) {
		return usageErr(stderr, "--slug is lowercase letters and digits in at least two words joined by -, as Skilljar wants: web-101")
	}
	var dry io.Writer
	if !o.yes {
		dry = stdout
		fmt.Fprintln(stdout, "Dry run: nothing is sent. These are the requests si would make (add --yes to send them):")
		fmt.Fprintln(stdout)
	}
	switch act {
	case "publish":
		return sjPublishTo(ctx, sj, id, o, dry, stdout, stderr)
	case "unpublish":
		ok, err := sj.Unpublish(ctx, o.domain, id, dry)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		if !ok {
			fmt.Fprintf(stdout, "course %s is not published to %s: nothing to do\n", id, o.domain)
		} else if o.yes {
			fmt.Fprintf(stdout, "course %s taken off %s (the course itself is kept)\n", id, o.domain)
		}
		return exitOK
	}
	if err := sj.DeleteCourse(ctx, id, dry); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if !o.yes {
		return exitOK
	}
	if dir != "" { // the next publish makes a new course; the sent files stay reusable
		if ids, err := publish.LoadSJIDs(sjIDs(dir)); err == nil {
			ids.Course, ids.Lessons, ids.Types = "", nil, nil
			ids.Save(sjIDs(dir))
		}
	}
	fmt.Fprintf(stdout, "course %s deleted from Skilljar (with its drafts; this cannot be undone)\n", id)
	return exitOK
}

// sjPublishTo publishes course id to --domain and says where it is.
func sjPublishTo(ctx context.Context, sj *publish.SkillJar, id string, o *options, dry, stdout, stderr io.Writer) int {
	p, err := sj.PublishTo(ctx, o.domain, id, o.slug, o.catalog, dry)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if dry == nil {
		fmt.Fprintf(stdout, "course %s published to %s: /%s %s\n", id, o.domain, p.Slug, p.URL)
	}
	return exitOK
}

// sjCourseID is the Skilljar course id of arg: a course folder that was
// published (dir is then the folder), or an id.
func sjCourseID(arg string) (id, dir string, err error) {
	if st, e := os.Stat(arg); e == nil && st.IsDir() {
		ids, err := publish.LoadSJIDs(sjIDs(arg))
		if err != nil {
			return "", "", err
		}
		if ids.Course == "" {
			return "", "", fmt.Errorf("%s has no Skilljar course yet (no course id in %s): run si publish %s --to skilljar --yes", arg, deck.Rel(sjIDs(arg)), arg)
		}
		return ids.Course, arg, nil
	}
	if !sjIDPattern.MatchString(arg) {
		return "", "", fmt.Errorf("%s is neither a course folder nor a Skilljar course id", arg)
	}
	return arg, "", nil
}

func printJSON(w io.Writer, v any) int {
	raw, _ := json.MarshalIndent(v, "", "  ")
	fmt.Fprintln(w, strings.TrimSpace(string(raw)))
	return exitOK
}
