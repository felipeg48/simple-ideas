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

      // Stop finishes and offers Save, and the timer counts.
      await start.click();
      await page.getByText(/● Recording 0:0[2-9]/).waitFor({ timeout: 6000 });
      await page.getByRole("button", { name: "Stop" }).click();
      await page.getByRole("button", { name: "Save to workspace" }).waitFor({ timeout: 5000 });
      await page.getByRole("button", { name: "Discard" }).click();

      // A microphone that ends on its own (taken by another app) stops the
      // take; the recorder is already inactive, so Stop must not wait on it.
      await page.evaluate(() => {
        const get = navigator.mediaDevices.getUserMedia.bind(navigator.mediaDevices);
        navigator.mediaDevices.getUserMedia = async (c) => (window.siMic = await get(c));
      });
      await start.click();
      await page.waitForTimeout(1500);
      await page.evaluate(() => window.siMic.getAudioTracks().forEach((t) => { t.stop(); t.dispatchEvent(new Event("ended")); }));
      await page.getByText(/The microphone stopped/).waitFor({ timeout: 5000 });
      await page.getByRole("button", { name: "Discard" }).click();
      await page.reload();

      // A take kept by the version 1 store is migrated and recovered.
      await page.evaluate(() => new Promise((resolve, reject) => {
        const del = indexedDB.deleteDatabase("si-meeting-recorder");
        del.onsuccess = () => {
          const open = indexedDB.open("si-meeting-recorder", 1);
          open.onupgradeneeded = () => open.result.createObjectStore("take");
          open.onsuccess = () => {
            const tx = open.result.transaction("take", "readwrite");
            tx.objectStore("take").put({ mime: "audio/webm", chunks: [new Blob(["old take"], { type: "audio/webm" })] }, "current");
            tx.oncomplete = () => { open.result.close(); resolve(); };
            tx.onerror = () => reject(tx.error);
          };
        };
        del.onerror = () => reject(del.error);
      }));
      await page.getByRole("button", { name: "Record meeting" }).click();
      await page.getByText("A recording from an earlier session is ready to recover.").waitFor();
      await page.getByRole("button", { name: "Discard" }).click();

      // The list: the saved meeting gets a second part, plays, and is deleted
      // only after confirmation.
      const item = page.locator(".meeting-item").first();
      await item.waitFor();
      if (await item.locator("audio").count() !== 1) throw new Error("listed recording has no player");
      await page.getByLabel("Everyone has agreed to this recording.").check();
      await item.getByRole("button", { name: "Add a part" }).click();
      await page.getByRole("button", { name: "Start next part" }).click();
      await page.waitForTimeout(1500);
      await page.getByRole("button", { name: "Stop" }).click();
      await page.getByRole("button", { name: "Save to workspace" }).click();
      await page.getByText(/Saved privately in meetings\/.*recording-2\./).waitFor();
      await item.getByText("2 parts").waitFor();
      if (!readdirSync(folder).some((name) => /^recording-2\./.test(name))) throw new Error("second part not saved in the same meeting");
      await item.getByRole("button", { name: "Delete" }).click();
      await item.getByRole("button", { name: "Cancel" }).click();
      if (!existsSync(folder)) throw new Error("deleted without confirmation");
      await item.getByRole("button", { name: "Delete" }).click();
      await item.getByRole("button", { name: "Delete permanently" }).click();
      await page.getByText("Recording deleted.").waitFor();
      if (existsSync(folder)) throw new Error("recording folder not deleted");
    }
    if (errors.length) throw new Error(`page errors at ${size.width}: ${errors.join(" | ")}`);
    await context.close();
    console.log(`ok meeting recorder ${size.width}x${size.height}`);
  }
} finally {
  await browser.close(); srv.kill();
}
