// A file:// deck's teleprompter stays with the tab that opened it, even if
// another tab shows the same deck. This also exercises backward builds.
import { chromium } from "playwright";
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

const si = new URL("../../../bin/si", import.meta.url).pathname;
const dir = mkdtempSync(join(tmpdir(), "si-presenter-sync-"));
writeFileSync(join(dir, "talk.md"), `# Demo

Notes:
First slide.

---

## Cards

<!-- cards: 2 · steps -->

### A

Alpha.

### B

Bravo.

Notes:
Cards appear. [CLICK] Alpha. [CLICK] Bravo.

---

## End

Notes:
Last slide.
`);
execFileSync(si, ["build", join(dir, "talk.md"), "--output", join(dir, "html")]);
const url = pathToFileURL(join(dir, "html", "talk.html")).href;
const browser = await chromium.launch();
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
const errors = [];
const open = async (hash) => {
  const p = await ctx.newPage();
  p.on("pageerror", (e) => errors.push(e.message));
  await p.goto(url + hash);
  return p;
};
const pos = (p) => p.locator("#pos").innerText();
const hash = (p) => p.evaluate(() => location.hash);
const check = (ok, msg) => { if (!ok) throw new Error(msg); };
try {
  const deck = await open("#2");
  const popup = deck.waitForEvent("popup");
  await deck.keyboard.press("p");
  const tp = await popup;
  tp.on("pageerror", (e) => errors.push(e.message));
  await tp.waitForLoadState("domcontentloaded");
  await tp.locator("#pos").getByText(/slide 2 \/ 3/).waitFor();
  const other = await open("#3");
  await other.waitForTimeout(250);
  check((await pos(tp)).includes("slide 2 / 3"), "another deck tab took the teleprompter");
  await deck.keyboard.press("ArrowRight");
  await tp.locator("#pos").getByText(/step 1 \/ 2/).waitFor();
  await deck.keyboard.press("ArrowRight");
  await tp.locator("#pos").getByText(/step 2 \/ 2/).waitFor();
  await deck.keyboard.press("ArrowLeft");
  await tp.locator("#pos").getByText(/step 1 \/ 2/).waitFor();
  check(await hash(other) === "#3", "deck navigation moved another tab");
  await tp.click("#nextb");
  await tp.locator("#pos").getByText(/step 2 \/ 2/).waitFor();
  check(await hash(deck) === "#2.2" && await hash(other) === "#3", "teleprompter command reached the wrong deck");
  check(errors.length === 0, `browser errors: ${errors.join("; ")}`);
  console.log("presenter stays with its file:// deck through two tabs and backward steps");
} finally {
  await browser.close();
  rmSync(dir, { recursive: true, force: true });
}
