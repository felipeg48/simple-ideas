---
type: lab
title: Unix in ten minutes
description: Move around, make files, find things. No experience needed.
sandbox: ubuntu:24.04
sandbox-files: files
sandbox-setup: apt-get update && apt-get install -y --no-install-recommends tree less && rm -rf /var/lib/apt/lists/*
lab-layout: split
lab-tabs: shell lab, file todo.txt
---

# Unix in ten minutes

The terminal is beside this page; its first tab is a shell, its second
`todo.txt`. Every command below has a **Run** button that types it there for
you, then checks the step. The buttons on the terminal's bar move it: at the
bottom, beside the lesson, the whole window, or beside the lesson with files.

## Where am I?

Every shell starts in a folder. In [the terminal](tab:lab), `pwd` prints it;
`ls` lists what is in it.

```bash
pwd
ls
```

<!-- check: test -f todo.txt · as "You can see todo.txt" -->

## Make a folder

A folder keeps related files together. Make one called `notes` and step into it.

```bash
mkdir notes
cd notes
```

<!-- check: test -d notes · as "The folder notes exists" -->
<!-- hint: Folder names are case sensitive: notes, not Notes. -->

## Write a file

`echo` prints a line; `>` sends it into a file instead. `cat` shows the file.

```bash
echo "hello from the lab" > today.txt
cat today.txt
```

<!-- check: grep -q hello notes/today.txt · as "today.txt says hello" -->

## Add to a list

<!-- open: todo.txt -->

`>>` adds a line to the end of a file, where `>` would replace it. Watch
`todo.txt` in its tab change.

```bash
echo "buy milk" >> ../todo.txt
cat ../todo.txt
```

<!-- check: grep -qx "buy milk" todo.txt · as "todo.txt has buy milk" -->

## Change a line

Open [todo.txt](file:todo.txt#1) in the editor: its first line is `buy
bread`. Put the line below in its place, with the button or by typing it.

```text file=todo.txt line=1
buy sourdough bread
```

<!-- check: head -1 todo.txt | grep -qx "buy sourdough bread" · as "The first line is buy sourdough bread" -->

## Find things

`grep` finds the lines that match; `wc -l` counts lines; `tree` draws the folder.

```bash
grep -n milk ../todo.txt
wc -l ../todo.txt
tree ..
```

<!-- check: test "$(wc -l < todo.txt)" -ge 4 · as "todo.txt has four lines or more" -->
