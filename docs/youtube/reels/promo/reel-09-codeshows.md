---
title: Code that tells a story
theme: promo.css
mode: light
aspect: 9:16
transition: fade
captions: words · bar
music: investigations · 12%
voice: kokoro:am_michael
pronounce: si = ess eye; simple-ideas.org = simple ideas dot org; GIF = gif
---

# Code that tells a story

<div class="stage hook">
<div class="dyk">Did you know…</div>
<h2>your code can <em>tell a story</em>?</h2>
<div class="chips"><span style="--d:1.2s">find the bug</span><span style="--d:1.5s">fix it</span><span style="--d:1.8s">show why</span></div>
</div>

Notes: Did you know that with Simple Ideas your code can tell a story? [CLICK]

---

## The bug hunt

```js id=bug title="total.js" window=mac theme=night numbers step="The bug" hl=3 transition=morph
function total(xs) {
  let sum = 0;
  for (let i = 0; i <= xs.length; i++) {
    sum += xs[i];
  }
  return sum;
}
```
<!-- callout: 3 One step too far! -->

```js id=bug title="total.js" window=mac theme=night numbers step="The fix" hl=3
function total(xs) {
  let sum = 0;
  for (let i = 0; i < xs.length; i++) {
    sum += xs[i];
  }
  return sum;
}
```
<!-- callout: 3 Stop before the end. -->

```js id=bug title="total.js" window=mac theme=night numbers step="Even simpler" hl=2-3
function total(xs) {
  return xs.reduce(
    (sum, x) => sum + x, 0);
}
```
<!-- callout: 2 One line does it all. -->

Notes: Here's a total that comes out wrong. The loop takes one step too far. [CLICK] Change one sign, and it stops right before the end. [CLICK] Or say it in one line. Each step is a version of the same file, and only the changed parts move. [CLICK]

---

## Any window you like

```js window=mac title="mac" theme=night
total([3, 4, 5]); // 12
```

```js window=windows title="Windows" theme=paper
total([3, 4, 5]); // 12
```

```sh window=terminal title="terminal" backdrop=graphite
$ node total.js
12
```

Notes: Show it on a Mac, on Windows, or in a terminal. One word picks the window. [CLICK]

---

## Share it anywhere

```sh window=terminal title="share" backdrop=dusk
$ si code total.md --gif --png
  total.gif
  total-1.png  total-2.png  total-3.png
```

Notes: And one command turns the whole story into a GIF, and a picture of every step, ready for your post. [CLICK]

---

<div class="stage loop">
<div class="mark"><img src="mark.svg" alt=""></div>
<h2>Easy, right?</h2>
<span class="url">simple-ideas.org</span>
<p>So… <em>did you know</em> that with Simple Ideas you can…</p>
</div>

Notes: Easy, right? It's free, at simple-ideas.org. So... did you know that with Simple Ideas you can...
