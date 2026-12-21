import { describe, expect, it } from "vitest";
import { isMac, keyHint } from "../src/keys";

describe("keyHint", () => {
  it("uses ⌘ and the macOS order on a Mac", () => {
    expect(keyHint("Mod+K", true)).toBe("⌘K");
    expect(keyHint("Mod+Shift+Z", true)).toBe("⇧⌘Z");
    expect(keyHint("Alt+Mod+F", true)).toBe("⌥⌘F");
  });
  it("uses Ctrl on Windows and Linux", () => {
    expect(keyHint("Mod+K", false)).toBe("Ctrl+K");
    expect(keyHint("Mod+Shift+Z", false)).toBe("Ctrl+Shift+Z");
    expect(keyHint("F2", false)).toBe("F2");
  });
  it("knows the platforms", () => {
    expect(isMac("MacIntel")).toBe(true);
    expect(isMac("iPad")).toBe(true);
    expect(isMac("Win32")).toBe(false);
    expect(isMac("Linux x86_64")).toBe(false);
  });
});
