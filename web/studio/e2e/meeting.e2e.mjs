// Headless consent, microphone recording, reload recovery, and responsive QA.
import { chromium } from "playwright";
import { spawn } from "node:child_process";
import { existsSync, mkdtempSync, writeFileSync, readdirSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const root = mkdtempSync(join(tmpdir(), "si-meeting-studio-"));
writeFileSync(join(root, "talk.md"), "# A test talk\n\nOne thought.\n");
const si = fileURLToPath(new URL(process.platform === "win32" ? "../../../bin/si.exe" : "../../../bin/si", import.meta.url));
const srv = spawn(si, ["--web", root, "--addr", "127.0.0.1:0", "--no-open"], { stdio: ["ignore", "pipe", "pipe"] });
process.on("exit", () => srv.kill());
const url = await new Promise((resolve, reject) => {
  let buf = "";
  const timeout = setTimeout(() => reject(new Error("Studio did not start: " + buf)), 15000);
  const receive = (data) => {
    buf += data;
    const match = buf.match(/open\s+(http:\/\/\S+)/);
    if (match) { clearTimeout(timeout); resolve(match[1]); }
  };
  srv.stdout.on("data", receive); srv.stderr.on("data", receive);
});
const browser = await chromium.launch({ headless: true, channel: process.platform === "win32" && !existsSync(chromium.executablePath()) ? "chrome" : undefined, args: ["--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream"] });
try {
  const sizes = [{ width: 1440, height: 900 }, { width: 400, height: 800 }, { width: 820, height: 1180 }, { width: 3840, height: 2160 }];
  for (const size of sizes) {
    const context = await browser.newContext({ viewport: size, permissions: ["microphone"] });
    const page = await context.newPage();
    const errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.goto(url);
    await page.getByRole("button", { name: "Record meeting" }).click();
    await page.locator(".meeting-recorder").waitFor();
    await page.waitForTimeout(250); // let the dialog's entrance finish before visual QA
    const start = page.getByRole("button", { name: "Start recording" });
    if (!(await start.isDisabled())) throw new Error("recording started without consent");
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth > innerWidth);
    if (overflow) throw new Error(`horizontal overflow at ${size.width}x${size.height}`);
    await page.screenshot({ path: join(tmpdir(), `si-meeting-${size.width}x${size.height}.png`) });
    if (size.width === 1440) {
      await page.getByLabel("Everyone has agreed to this recording.").check();
      await start.click();
      await page.locator(".meeting-controls strong").waitFor();
      await page.waitForTimeout(1200);
      await page.getByRole("button", { name: "Pause" }).click();
      await page.getByRole("button", { name: "Resume" }).click();
      await page.waitForTimeout(1200);
      // The periodic chunk must survive a browser page reload.
      await page.reload();
      await page.getByRole("button", { name: "Record meeting" }).click();
      await page.getByText("A recording from an earlier session is ready to recover.").waitFor();
      await page.getByLabel("Everyone has agreed to this recording.").check();
      await page.getByRole("button", { name: "Save to workspace" }).click();
      await page.getByText(/Saved privately in meetings\//).waitFor();
      const folder = join(root, "meetings", readdirSync(join(root, "meetings"))[0]);
      const recording = readdirSync(folder).find((name) => name.startsWith("recording.") && name !== "recording.json");
      if (!recording || statSync(join(folder, recording)).size === 0) throw new Error("recovered recording not saved");
    }
    if (errors.length) throw new Error(`page errors at ${size.width}: ${errors.join(" | ")}`);
    await context.close();
    console.log(`ok meeting recorder ${size.width}x${size.height}`);
  }
} finally {
  await browser.close(); srv.kill();
}
