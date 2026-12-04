---
type: design
title: Proctored exams
status: si design · 2026-12-04 · waiting for review
description: A hands-on exam in a lab: every student in their own box on the operator's machine or cluster, a proctor page that shows each seat live, a timer, checks graded by the server, honest integrity signals and a privacy notice the student accepts first.
tags: phase 4 of the operator API, builds on si class, server-side grading, no webcam
---

## Where it runs

On the operator's computer or cluster, never on the student's laptop. In a container on their own machine, a student owns the box: they could open another shell, change `/lab` or the checks. So an exam is a class: `si class` already gives each seat a box on the operator's side, and the operator API (phase 3) already names seats.

| | A lab on a laptop | A class | An exam |
|---|---|---|---|
| Where the box runs | the learner's computer | the operator's Mac or cluster | the operator's Mac or cluster |
| Who controls the box | the learner | the operator | the operator |
| Checks | when the learner asks | when the learner asks | graded by the server at submit and at time-up |
| Watching | none | the class planner | the proctor page, live |
| Good for | practice | teaching a group | a graded exam |

## Writing an exam

An exam is a course whose `_course.md` says `exam:`. The lessons are lab pages as usual; their checks become graded with `· points 2`.

````markdown
---
title: Unix basics, final exam
sandbox: ubuntu:24.04
exam: 45m
exam-start: operator
exam-network: none
exam-keep: 30d
exam-pass: 70%
---

- [Files and folders](01-files.md)
- [Finding things](02-find.md)
````

```markdown
## Make the reports folder

Create `/lab/reports` and inside it a file `summary.txt` with the line `done`.

<!-- check: test -d /lab/reports · points 2 · as "reports/ exists" -->
<!-- check: grep -qx done /lab/reports/summary.txt · points 3 · as "summary.txt says done" -->
```

| Key | What it does |
|---|---|
| `exam: 45m` | the time limit; the course becomes an exam |
| `exam-start: operator` | the clock starts for everyone when the operator presses Start (or `on-join`: when each student opens it) |
| `exam-network: none` | the box has no internet (default); `allow` keeps it |
| `exam-keep: 30d` | how long the logs and results are kept, then deleted |
| `exam-pass: 70%` | the score that passes |
| `· points N` on a check | its weight in the score |
| `· as "…"` on a check | what the student and the proctor read, instead of the command |

In exam mode Run buttons, Copy, hints and solutions are off; the steps can still be read in any order.

## The proctor page

A page for the operator only, on the operator port with the token, beside the class planner.

```steps
The grid · `every seat` · name, the step they are on, checks passed and score, last command, idle time, time left, flags
Watch · `one seat` · their terminal live, read-only, with their command log beside it
Message · `one seat or everyone` · a line on their page ("10 minutes left", "check the file name")
More time · `one seat` · minutes added for an accommodation, noted in the results
Reset · `one seat` · a fresh box, with a reason written in the log
- Take over · · the operator types in a student's terminal; the student sees a banner the whole time
```

```text
Operator → si class: Start the exam
si class → Every box: clock starts, network off
Student → Their box: commands
Their box --> Proctor page: commands, checks, focus
Student → si class: Submit
si class → Their box: run every check
si class --> Results: score, log
```

```sequence
Operator → si class: Start the exam
si class → Every box: clock starts, network off
Student → Their box: commands
Their box --> Proctor page: commands, checks, focus
Student → si class: Submit
si class → Their box: run every check
si class --> Results: score, log
```

## Grading

- At **Submit**, and for everyone at time-up, the server runs every check in the student's box: the browser's ✓ never counts.
- The score is the sum of the points of the checks that pass; `exam-pass:` says pass or not.
- Results: a CSV and JSON per exam (seat, name, score, each check, time used, added time, flags), and the existing result webhooks (§28) to send them on.
- After time-up the page is read-only and the box stays for the operator to look at, until `exam-keep:` runs out.

```console
$ si class results unix-final --csv
seat  name         score  pass  time   flags
A1    Ana Ruiz     27/30  yes   38:12  -
A2    Ravi Kumar   18/30  no    45:00  2 big pastes
A3    Mei Chen     30/30  yes   31:47  +10 min (accommodation)
```

## Integrity signals

Signals, reported to the proctor, never an automatic fail: a person decides.

| Signal | How it is seen |
|---|---|
| The page lost focus | the browser's own focus events, with how long |
| A big paste into the terminal | more than a few lines at once |
| The full command log | every command and its output, per seat |
| No internet in the box | `exam-network: none` (default) |
| A second browser on the same seat | the seat cookie in two places at once |

> [!WARNING]
> None of this stops a phone beside the laptop or a friend in the room. si leaves webcams and screen recording out on purpose: they are invasive, legally heavy in many places, and not what si is good at. For a high-stakes exam, a person in the room is still the proctor.

## Privacy

> [!IMPORTANT]
> Before the exam starts, each student sees exactly what is recorded (their terminal and commands, focus changes, pastes, their score) and who sees it, and must accept it to begin. Logs and results stay on the operator's machine, are deleted after `exam-keep:`, and a student can be given their own log.

## What it writes

```tree
.si/exams/unix-final/
  exam.json  # the settings, start and end, added time
  results.csv  # one row per seat
  + logs/A1.log  # commands and output, per seat
  + logs/A1.events.json  # focus, pastes, checks, messages
  notice.txt  # the privacy notice the students accepted
```

## Phases

1. **Exam mode:** `exam:`, the clock, `points`, `as`, server grading at submit and time-up, Run, Copy, hints and solutions off, results CSV and JSON.
2. **The proctor page:** the grid, Watch, Message, more time, reset.
3. **Signals and privacy:** focus, pastes, second browser, the notice, `exam-keep:`, a student's own log.
4. **Take over** with the banner; exams on Kubernetes (a box per seat on a cluster).
