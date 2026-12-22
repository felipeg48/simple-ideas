// The Studio's Card view end to end: a greeting card opens in the Card view;
// picking a look, typing To and the inside's words, choosing a photo and a
// video message all land in the Markdown; the preview redraws the card;
// undo takes a change back; Pictures (PNG) writes exports/.
// Run: make build && node e2e/card.e2e.mjs
import { chromium } from "playwright";
import { spawn } from "node:child_process";
import { copyFileSync, existsSync, mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
mkdirSync(join(here, "out"), { recursive: true });
const root = mkdtempSync(join(tmpdir(), "si-card-"));
writeFileSync(join(root, "card.md"), "---\ntype: greeting\ntitle: Happy Holidays\noccasion: christmas\nfrom: The Northwind team\n---\n\n## Front\n\n# Happy Holidays\n\n## Inside\n\nThank you for the year.\n");
copyFileSync(join(here, "../../../internal/skill/icon.png"), join(root, "ada.png"));
const srv = spawn(join(here, "../../../bin/si"), ["--web", root, "--addr", "127.0.0.1:0", "--no-open"], { stdio: ["ignore", "pipe", "pipe"] });
process.on("exit", () => srv.kill());
const url = await new Promise((res, rej) => {
  let buf = "";
  const t = setTimeout(() => rej(new Error("no URL from si --web: " + buf)), 10000);
  const on = (d) => { buf += d; const m = buf.match(/open\s+(http:\/\/\S+)/); if (m) { clearTimeout(t); res(m[1]); } };
  srv.stdout.on("data", on); srv.stderr.on("data", on);
});
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const until = async (fn, ms = 6000, what = "condition") => {
  const end = Date.now() + ms;
  for (;;) {
    try { const v = await fn(); if (v) return v; } catch { /* retry */ }
    if (Date.now() > end) throw new Error("timeout: " + what);
    await sleep(100);
  }
};
let failed = 0;
const ok = (c, msg) => { console.log((c ? "ok   " : "FAIL ") + msg); if (!c) failed++; };

const browser = await chromium.launch({ headless: true });
try {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  await ctx.addInitScript(() => { try { localStorage.setItem("si-studio-toured", "1"); } catch {} });
  const page = await ctx.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.goto(url);
  await page.waitForSelector('.row-main[title="card.md"]');
  await page.click('.row-main[title="card.md"]');
  await page.waitForSelector(".card-ed");
  ok(true, "a greeting card opens in the Card view");
  const text = () => page.evaluate(() => document.querySelector(".cm-content").textContent);

  await page.click(".card-look:has-text('Valentine')");
  await until(async () => (await text()).includes("occasion: valentine"), 4000, "the look");
  ok(await page.getAttribute(".card-look:has-text('Valentine')", "aria-checked") === "true", "a look is picked: occasion: valentine");

  await page.fill(".card-field:has-text('To') input", "Ada");
  await page.fill(".card-part:has-text('Inside, right') textarea", "See you in January.");
  await page.selectOption(".card-field:has-text('Photo') select", "ada.png");
  await page.fill(".card-field:has-text('Video message') input", "https://example.com/v/ada");
  await until(async () => { const t = await text(); return t.includes("to: Ada") && t.includes("See you in January.") && t.includes("photo: ada.png") && t.includes("message: https://example.com/v/ada"); }, 4000, "the fields");
  ok(true, "To, the inside's words, the photo and the message are in the Markdown");

  const pv = await (await page.waitForSelector("iframe[title^=\"Preview of\"]")).contentFrame();
  await until(() => pv.$('.si-gc[data-occasion="valentine"].has-photo .si-gc-photo img'), 8000, "the preview");
  ok(true, "the preview redraws the card: valentine, with the photo");
  await sleep(800);
  await page.screenshot({ path: join(here, "out", "card-view.png") });

  await page.click(".card-look:has-text('Farewell')");
  await until(async () => (await text()).includes("occasion: farewell"), 4000, "farewell");
  await page.click(".card-ed h3");
  await page.keyboard.press(process.platform === "darwin" ? "Meta+z" : "Control+z");
  await until(async () => (await text()).includes("occasion: valentine"), 4000, "undo");
  ok(true, "undo takes the look back");

  await page.click(".card-exports button:has-text('Pictures')");
  await until(async () => (await page.textContent(".card-msg").catch(() => "")).includes("exports/"), 60000, "the export");
  ok(existsSync(join(root, "exports", "card.png")) && existsSync(join(root, "exports", "card-inside.png")), "Pictures (PNG) writes the front and the inside to exports/");
  ok(errors.length === 0, "no page errors" + (errors.length ? ": " + errors.join("; ") : ""));
} catch (e) {
  ok(false, String(e && e.message || e));
} finally {
  await browser.close();
  srv.kill();
}
process.exit(failed ? 1 : 0);
