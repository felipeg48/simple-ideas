// Headless end-to-end for a room of phones. Run: make build && node e2e/room.e2e.mjs
// si play --audience on a talk with a flash card that has a guess poll and a
// hidden word cloud → the deck and three phones (touch, phone-sized) open →
// the deck moves to the card; every phone follows and guesses → the deck's
// counts add up; one phone changes its mind → the counts move → the deck
// turns the card. Then the cloud: the phones send words, the deck keeps them
// hidden, the control room's Reveal words shows them, Hide words hides them.
import { chromium } from "playwright";
import { spawn } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const si = join(here, "../../../bin/si");
const dir = mkdtempSync(join(tmpdir(), "si-e2e-room-"));
writeFileSync(join(dir, "talk.md"), `---
title: Retries
---

# Retries

---

## Guess first

\`\`\`flashcard guess="Once|Three times|Never"
How often should a client retry a timeout?
?
Once, after 30 seconds, with the same idempotency key.
\`\`\`

Notes:
Guess on your phone. [CLICK] Here is the answer.

---

## One word for a retry storm

<!-- cloud: storm · hidden -->

Notes:
Type one word. [CLICK] Here they are.
`);

const srv = spawn(si, ["play", join(dir, "talk.md"), "--audience", "--addr", "127.0.0.1:0", "--remote-addr", "127.0.0.1:0"], { stdio: ["ignore", "pipe", "pipe"] });
process.on("exit", () => { srv.kill(); try { rmSync(dir, { recursive: true, force: true }); } catch {} });
const links = await new Promise((res, rej) => {
  let buf = "";
  const t = setTimeout(() => rej(new Error("no links from si play: " + buf)), 15000);
  const on = (d) => {
    buf += d;
    const deck = buf.match(/serving \S+ at (http:\/\/\S+)/), mon = buf.match(/monitor [^:]*: (http:\/\/\S+)/), aud = buf.match(/Audience \(follow along\): (http:\/\/\S+)/);
    if (deck && mon && aud) { clearTimeout(t); res({ deck: deck[1] + "talk.html", mon: mon[1], aud: aud[1] }); }
  };
  srv.stdout.on("data", on); srv.stderr.on("data", on);
});
let failed = 0; const check = (ok, what) => { console.log((ok ? "ok   " : "FAIL ") + what); if (!ok) failed++; };
const browser = await chromium.launch({ headless: true });
const errors = [];
const page = async (url, opts) => {
  const p = await (await browser.newContext(opts)).newPage();
  p.on("pageerror", (e) => errors.push(e.message));
  await p.goto(url);
  return p;
};
try {
  const deck = await page(links.deck, { viewport: { width: 1280, height: 720 } });
  await deck.waitForSelector(".si-slide.si-current");
  const phones = [];
  for (const vp of [{ width: 390, height: 844 }, { width: 412, height: 915 }, { width: 360, height: 780 }]) {
    const p = await page(links.aud, { viewport: vp, hasTouch: true, isMobile: true, deviceScaleFactor: 2 });
    await p.waitForSelector(".si-slide.si-current");
    phones.push(p);
  }

  // the deck moves to the card; the phones follow and guess
  await deck.keyboard.press("ArrowRight");
  const opt = (p, i) => p.locator(`.si-slide.si-current .si-poll-opt[data-i="${i}"]`);
  for (const p of phones) await opt(p, 0).waitFor({ timeout: 8000 });
  check(true, "every phone follows the deck to the card's guess");
  await opt(phones[0], 0).tap();
  await opt(phones[1], 0).tap();
  await opt(phones[2], 2).tap();
  const n = (i) => deck.locator(`.si-slide.si-current .si-poll-opt[data-i="${i}"] .si-poll-n`);
  const total = deck.locator(".si-slide.si-current [data-poll-total]").first();
  await deck.waitForFunction(() => document.querySelector('.si-slide.si-current [data-poll-total]')?.textContent === "3", null, { timeout: 8000 });
  check(await n(0).textContent() === "2" && await n(2).textContent() === "1", "the deck counts the room: 2 · 0 · 1");
  // a phone changes its mind: one vote each, never two
  await new Promise((r) => setTimeout(r, 400)); // one change per phone at a time (300 ms)
  await opt(phones[2], 1).tap();
  await deck.waitForFunction(() => document.querySelector('.si-slide.si-current .si-poll-opt[data-i="1"] .si-poll-n')?.textContent === "1", null, { timeout: 8000 });
  check(await n(2).textContent() === "0" && await total.textContent() === "3", "a changed guess moves its vote: 2 · 1 · 0, still 3 phones");
  // the click turns the card
  await deck.keyboard.press("ArrowRight");
  const turned = await deck.waitForFunction(() => !!document.querySelector(".si-slide.si-current .si-fc[data-step].is-visible"), null, { timeout: 5000 }).then(() => true, () => false);
  check(turned, "the card turns on the next click");

  // the cloud: words stay hidden until the control room reveals them
  await deck.keyboard.press("ArrowRight"); // the cloud's slide, before its reveal click
  await deck.waitForSelector('.si-slide.si-current .si-cloud[data-cloud="storm"]', { timeout: 8000 });
  for (const [i, w] of ["backoff", "jitter", "backoff"].entries()) {
    const p = phones[i];
    await p.waitForSelector('.si-slide.si-current .si-cloud-form input', { timeout: 8000 });
    await p.locator(".si-slide.si-current .si-cloud-form input").fill(w);
    await p.locator(".si-slide.si-current .si-cloud-form button").tap();
  }
  await deck.waitForFunction(() => document.querySelectorAll('.si-slide.si-current .si-cloud-word').length === 2, null, { timeout: 8000 });
  const shown = () => deck.locator(".si-slide.si-current .si-cloud-words").evaluate((e) => getComputedStyle(e).visibility);
  check(await shown() === "hidden", "a hidden cloud keeps its words off the deck");
  const mon = await page(links.mon, { viewport: { width: 1440, height: 900 } });
  const item = mon.locator('[data-cloud="storm"]');
  await item.getByRole("button", { name: "Reveal words" }).click({ timeout: 8000 });
  await deck.waitForSelector('.si-slide.si-current .si-cloud[data-revealed]', { timeout: 8000 });
  check(await shown() === "visible", "Reveal words shows them on the deck");
  await item.getByRole("button", { name: "Hide words" }).click({ timeout: 8000 });
  await deck.waitForFunction(() => !document.querySelector('.si-slide.si-current .si-cloud[data-revealed]'), null, { timeout: 8000 });
  check(await shown() === "hidden", "Hide words hides them again");
} catch (e) {
  check(false, String(e && e.message || e));
} finally {
  check(errors.length === 0, "no page errors" + (errors.length ? ": " + errors.join(" | ") : ""));
  await browser.close();
  srv.kill();
}
process.exit(failed ? 1 : 0);
