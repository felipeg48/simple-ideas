// The Studio's Diagram view end to end: open a ```flowchart, add from the
// palette, drag to connect, rename, delete, undo, a fence option, light and
// dark pictures. Run: make build && node e2e/diagram.e2e.mjs
// SI_URL=http://127.0.0.1:PORT/?k=KEY runs it against a si --web started
// elsewhere (the Windows machine through an ssh tunnel) whose folder holds
// flow.md as written below. SI_BIN is the si to start (default bin/si);
// SI_CHANNEL=chrome or msedge drives that installed browser (on Windows:
// npm i playwright with PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1 is enough).
import { chromium } from "playwright";
import { spawn } from "node:child_process";
import { mkdtempSync, writeFileSync, mkdirSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

export const FLOW = "# Checkout\n\n```flowchart\nStart → Pay\nPay → End\n```\n";
const here = dirname(fileURLToPath(import.meta.url));
const out = join(here, "out");
mkdirSync(out, { recursive: true });
const tag = process.env.SI_TAG || "local";

let url = process.env.SI_URL;
let srv;
if (!url) {
  const root = mkdtempSync(join(tmpdir(), "si-dg-"));
  writeFileSync(join(root, "flow.md"), FLOW);
  srv = spawn(process.env.SI_BIN || join(here, "../../../bin/si"), ["--web", root, "--addr", "127.0.0.1:0", "--no-open"], { stdio: ["ignore", "pipe", "pipe"] });
  process.on("exit", () => srv.kill());
  url = await new Promise((res, rej) => {
    let buf = "";
    const t = setTimeout(() => rej(new Error("no URL from si --web: " + buf)), 10000);
    const on = (d) => { buf += d; const m = buf.match(/open\s+(http:\/\/\S+)/); if (m) { clearTimeout(t); res(m[1]); } };
    srv.stdout.on("data", on); srv.stderr.on("data", on);
  });
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const until = async (fn, ms = 6000, what = "condition") => {
  const end = Date.now() + ms;
  for (;;) {
    try { const v = await fn(); if (v) return v; } catch { /* retry */ }
    if (Date.now() > end) throw new Error("timeout: " + what);
    await sleep(100);
  }
};
const ok = (c, msg) => { if (!c) throw new Error("FAIL: " + msg); console.log("ok  " + msg); };

const browser = await chromium.launch({ headless: true, channel: process.env.SI_CHANNEL || undefined });
console.log("browser:", process.env.SI_CHANNEL || "chromium", browser.version(), "on", process.platform);
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
await ctx.addInitScript(() => { try { if (!localStorage.getItem("si-studio-theme")) localStorage.setItem("si-studio-theme", "light"); localStorage.setItem("si-studio-toured", "1"); } catch {} });
const page = await ctx.newPage();
const errors = [];
page.on("pageerror", (e) => errors.push(e.message));
await page.goto(url);
await page.waitForSelector(".app");
await page.waitForSelector('.row-main[title="flow.md"]');
await page.click('.row-main[title="flow.md"]');
await page.waitForSelector(".cm-content");
await page.click(".cm-line:has-text('Start → Pay')");
const text = () => page.evaluate(() => document.querySelector(".cm-content").textContent);

await page.click(".rb-bar button:has-text('Diagram')");
const f = await (await page.waitForSelector(".dgx iframe")).contentFrame();
const node = async (name) => until(async () => {
  for (const g of await f.$$("g.si-dg-e")) if ((await g.$eval(".t", (t) => t.textContent.trim()).catch(() => "")) === name) return g;
}, 6000, "box " + name);
await node("Pay");
ok(true, "the Diagram view draws the flowchart");

const click = async (name) => { const b = await (await node(name)).boundingBox(); await page.mouse.click(b.x + b.width / 2, b.y + b.height / 2); };
await click("Pay");
await until(async () => (await page.textContent(".dgx .mapx-side")).includes("Selected"), 4000, "the Selected panel");
ok((await page.inputValue("#dg-name")) === "Pay", "a click selects a box");

await page.click(".dgx-palette button:has-text('Database')");
await until(async () => (await text()).includes("Database · db"), 4000, "the palette's line");
ok(true, "the palette adds Database · db");

const a = await (await node("Start")).boundingBox(), b = await (await node("Database")).boundingBox();
await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
await page.mouse.down();
await page.mouse.move(a.x + a.width / 2 + 30, a.y + a.height / 2 + 10, { steps: 4 });
await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2, { steps: 8 });
await page.mouse.up();
await until(async () => (await text()).includes("Start → Database"), 4000, "the dragged connection");
ok(true, "a drag from Start to Database writes Start → Database");

await click("Pay");
await until(async () => (await page.inputValue("#dg-name")) === "Pay", 4000, "Pay selected");
await page.fill("#dg-name", "Charge");
await page.press("#dg-name", "Enter");
await until(async () => (await text()).includes("Start → Charge") && (await text()).includes("Charge → End"), 4000, "the rename");
ok(true, "renaming writes every line");

await click("Charge");
await until(async () => (await page.inputValue("#dg-name")) === "Charge", 4000, "Charge selected");
await page.keyboard.press("Delete");
await until(async () => !(await text()).includes("Charge"), 4000, "the delete");
ok(true, "Delete removes the box and its lines");
await page.keyboard.press("ControlOrMeta+z");
await until(async () => (await text()).includes("Charge → End"), 4000, "undo");
ok(true, "⌘Z in the canvas undoes");

await page.selectOption("#dg-direction", "down");
await until(async () => (await text()).includes("```flowchart direction=down"), 4000, "the option");
ok((await text()).includes("Charge → End"), "Direction writes direction=down, keeping the undone lines");
await sleep(1200);
await page.screenshot({ path: join(out, `diagram-${tag}-light.png`) });
await page.evaluate(() => { localStorage.setItem("si-studio-theme", "dark"); });
await page.reload();
await page.waitForSelector(".cm-content");
await page.click(".cm-line:has-text('Start → Database')");
await page.click(".rb-bar button:has-text('Diagram')");
await page.waitForSelector(".dgx iframe");
await sleep(1500);
await page.screenshot({ path: join(out, `diagram-${tag}-dark.png`) });
ok(errors.length === 0, "no page errors" + (errors.length ? ": " + errors.join("; ") : ""));
await browser.close();
if (srv) srv.kill();
