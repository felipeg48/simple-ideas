---
type: lab
title: Unix in ten minutes
description: Move around, make files, find things. No experience needed.
sandbox: ubuntu:24.04
sandbox-files: files
sandbox-setup: apt-get update && apt-get install -y --no-install-recommends tree less && rm -rf /var/lib/apt/lists/*
---

# Unix in ten minutes

Open the terminal with the **>_ Terminal** button (or the `` ` `` key). Every
command below has a **Run** button that types it there for you.

## Where am I?

Every shell starts in a folder. `pwd` prints it; `ls` lists what is in it.

```bash
pwd
ls
```

<!-- check: test -f todo.txt -->

## Make a folder

A folder keeps related files together. Make one called `notes` and step into it.

```bash
mkdir notes
cd notes
```

<!-- check: test -d notes -->

## Write a file

`echo` prints a line; `>` sends it into a file instead. `cat` shows the file.

```bash
echo "hello from the lab" > today.txt
cat today.txt
```

<!-- check: grep -q hello notes/today.txt -->

## Add to a list

`>>` adds a line to the end of a file, where `>` would replace it.

```bash
echo "buy milk" >> ../todo.txt
cat ../todo.txt
```

<!-- check: grep -qx "buy milk" todo.txt -->

## Find things

`grep` finds the lines that match; `wc -l` counts lines; `tree` draws the folder.

```bash
grep -n milk ../todo.txt
wc -l ../todo.txt
tree ..
```

<!-- check: test "$(wc -l < todo.txt)" -ge 4 -->
