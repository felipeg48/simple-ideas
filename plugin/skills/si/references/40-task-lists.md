# 40. Task lists

`type: task` (or `tasks`) is a task list kept in plain Markdown: readable on
GitHub, kind to git, and edited from the command line with `si task`. A task
is a checklist line with a number; a project is a `##` heading with its
number. `si play` and `si build` draw the file as a page: a summary under
the title, then per project a board (To do, Doing, Done: §38) and a table.

````markdown
---
type: task
title: Northwind Tasks
---

# Northwind Tasks

- [ ] #1 Book the room for the operations review · @ravi · due 2026-12-08 · added 2026-12-01

## Checkout · project 1

Payments and the order page.

- [x] #2 Retry declined cards once before failing · high · @ada · spent 5h30m · done 2026-12-02 · added 2026-11-27
- [ ] #3 Show the promised day on the order page · high · doing · @ada · est 4h · spent 1h45m · added 2026-11-30
- [ ] #4 Receipts in Spanish · low · added 2026-12-01 · #i18n
````

- **A task:** `- [ ] #N text`, then ` · ` pieces in any order: `high`,
  `medium` or `low`; `doing`; `@who`; `due YYYY-MM-DD`; `est 2h` (or `3d`,
  `1w`); `spent 1h20m` (the time logged); `started YYYY-MM-DD HH:MM` (a
  timer running); `done YYYY-MM-DD`; `added YYYY-MM-DD`; `#tag`. Anything
  else is kept as written. `[x]` is done.
- **A project:** `## Name · project N`. Tasks above the first project are
  the **Inbox**. On the page the heading shows only the name.
- Every other line (an intro, a paragraph under a project, lines indented
  under a task) stays where it is; `si task` rewrites only the lines it
  changes.
- On the page: the summary (`7 tasks · 3 to do · 1 doing · 3 done (42%) ·
  1 late · 9h logged`), each project's line (`1 of 3 done · 1 doing`), its
  board, and a table with ✓ for done, ▶ for doing and **late** beside a due
  date that has passed.

**`si task`** edits the file: `--file`, else the nearest `tasks.md` in this
folder or one above, else `./tasks.md`, made by the first `add`.

```bash
si task add "Receipts in Spanish" --project 1 --priority low   # added #4 to Checkout
si task add project "Warehouse"                                 # project 2: Warehouse
si task modify "Receipts in Spanish and Portuguese" --task 4    # --priority, --due, --who, --est too; --project moves it
si task start 3        # the timer; si task stop [3] adds the time to spent
si task done 3         # done today (a running timer stops first); si task reopen 3
si task rm 4
si task list           # the open tasks by project; --all with the done ones, --project 2 one project
si task list --output html          # tasks.html, the page above (-o report.html, --open)
si task list --output kanban        # a ```kanban fence (§38) to paste into a deck; also gantt, md, adoc, json
```

`--due` takes a date, `today` or `tomorrow`; `none` clears `--due`,
`--priority`, `--who` or `--est`. The `gantt` output draws a bar per task
from the day it was added: its `est` in days, else until it was done, else
until it is due.
