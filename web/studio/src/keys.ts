// Key hints that match the platform: ⌘ on macOS, Ctrl on Windows and Linux.

/** isMac is true on macOS (and iPad/iPhone), where shortcuts use ⌘. */
export const isMac = (platform: string = typeof navigator === "undefined" ? "" : navigator.platform): boolean => /Mac|iP(hone|ad|od)/.test(platform);

/** MOD is the command key's name for a <kbd>: ⌘ or Ctrl. */
export const MOD = isMac() ? "⌘" : "Ctrl";

const MAC_SIGN: Record<string, string> = { Ctrl: "⌃", Alt: "⌥", Shift: "⇧", Mod: "⌘" };

/** keyHint spells "Mod+Shift+Z" for the platform: ⇧⌘Z on macOS, Ctrl+Shift+Z elsewhere. */
export function keyHint(keys: string, mac: boolean = isMac()): string {
  const parts = keys.split("+");
  const key = parts.pop() ?? "";
  if (!mac) return [...parts.map((p) => (p === "Mod" ? "Ctrl" : p)), key].join("+");
  const order = ["Ctrl", "Alt", "Shift", "Mod"]; // the macOS order: ⌃⌥⇧⌘
  return parts.sort((a, b) => order.indexOf(a) - order.indexOf(b)).map((p) => MAC_SIGN[p] ?? p).join("") + key;
}
