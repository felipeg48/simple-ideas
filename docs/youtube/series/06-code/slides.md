---
title: Code that explains itself
theme: lean.css
mode: light
aspect: 16:9
transition: fade
footer: simple-ideas.org
---

# Code that explains itself

<!-- badge: Getting started · Part 6 -->

Code windows, code that grows step by step, and a GIF for the post

---

<!-- layout: two-col -->
## Code people can read

### A screenshot

Blurry on a big screen, the wrong colours in dark mode, and out of date the day the code changes.

<!-- column -->

### A window

Sharp text at any size, your theme's colours, and one source you can edit and run.

---

## One fence, one window

```python window=mac title="tips.py" theme=night backdrop=dusk numbers
def tip(bill):
    return bill * 0.15
```
<!-- callout: 2 Fifteen percent, always. -->

---

<!-- layout: two-col -->
## A window for every screen

```python window=windows title="tips.py - Notepad" theme=paper
def tip(bill):
    return bill * 0.15
```

<!-- column -->

```console window=terminal title="table 4"
$ python3 tips.py
32.2
```

---

## Code that grows

```python id=tip title="tips.py" window=mac theme=night backdrop=ocean numbers step="One line"
def tip(bill):
    return bill * 0.15
```

```python id=tip title="tips.py" window=mac theme=night backdrop=ocean numbers step="Choose the percent" hl=1
def tip(bill, percent=15):
    return bill * percent / 100
```
<!-- callout: 1 Fifteen, unless you say otherwise. -->

```python id=tip title="tips.py" window=mac theme=night backdrop=ocean numbers step="Split the bill" hl=4-6
def tip(bill, percent=15):
    return bill * percent / 100

def share(bill, people, percent=15):
    total = bill + tip(bill, percent)
    return round(total / people, 2)
```
<!-- callout: 6 Rounded to the cent. -->

```python id=tip title="tips.py" window=mac theme=night backdrop=ocean numbers step="Nobody divides by zero" hl=5-6
def tip(bill, percent=15):
    return bill * percent / 100

def share(bill, people, percent=15):
    if people < 1:
        raise ValueError("someone has to pay")
    total = bill + tip(bill, percent)
    return round(total / people, 2)
```
<!-- callout: 5 Somebody has to pay. -->

---

## The same show on a page

<p class="cmd">si serve . · tips.md</p>

---

## Real files, real terminals

<p class="cmd">&lt;!-- include: tips.py window=terminal --&gt;</p>

---

## Pictures and a GIF

<p class="cmd">si code tips.md --gif --png</p>

---

# Easy, right?

<!-- badge: Free and open source -->

simple-ideas.org
