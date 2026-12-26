---
title: Explain code, step by step
theme: promo.css
mode: light
aspect: 9:16
transition: fade
captions: words · bar
music: hackbeat · 12%
voice: kokoro:am_michael
pronounce: si = ess eye; simple-ideas.org = simple ideas dot org
---

# Explain code, step by step

<div class="stage hook">
<div class="dyk">Did you know…</div>
<h2>you can <em>explain code</em>, one step at a time?</h2>
<div class="chips"><span style="--d:1.2s">for a talk</span><span style="--d:1.5s">for a class</span><span style="--d:1.8s">for your team</span></div>
</div>

Notes: Did you know that with Simple Ideas you can explain code, one step at a time? [CLICK]

---

## Start small

```js id=hello title="hello.js" window=mac theme=night numbers step="Say hi"
function hello() {
  return "Hi!";
}
```
<!-- callout: 2 It always says the same thing. -->

```js id=hello title="hello.js" window=mac theme=night numbers step="Add a name" hl=1-2
function hello(name) {
  return `Hi, ${name}!`;
}
```
<!-- callout: 1 Now it takes a name. -->

```js id=hello title="hello.js" window=mac theme=night numbers step="Call it" hl=5
function hello(name) {
  return `Hi, ${name}!`;
}

hello("Ana");
```
<!-- callout: 5 Hi, Ana! -->

Notes: Put your code in a text file, one version after another. Here it always says hi. [CLICK] Now it takes a name, and only the new parts move. [CLICK] And here we call it. Hi, Ana! [CLICK]

---

## Run it

```sh window=terminal title="hello" backdrop=graphite
$ node hello.js
Hi, Ana!
```

Notes: Show the terminal too, right on the slide. [CLICK]

---

<div class="stage loop">
<div class="mark"><img src="mark.svg" alt=""></div>
<h2>Easy, right?</h2>
<span class="url">simple-ideas.org</span>
<p>So… <em>did you know</em> that with Simple Ideas you can…</p>
</div>

Notes: Easy, right? It's free, at simple-ideas.org. So... did you know that with Simple Ideas you can...
