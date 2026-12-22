import { describe, expect, it } from "vitest";
import { getKey, getParts, isGreetingCard, relTo, setKey, setParts } from "../src/card-editor";

const card = "---\ntype: greeting\ntitle: Hi\noccasion: christmas\nto: Ada\n---\n\n# Happy Holidays\n\n## Inside\n\nThank you.\n\n```text\n## Back\n```\n";

describe("card editor", () => {
  it("knows a card", () => {
    expect(isGreetingCard(card)).toBe(true);
    expect(isGreetingCard("---\ntitle: talk\n---\n# Hi\n")).toBe(false);
  });
  it("reads and writes front matter keys", () => {
    expect(getKey(card, "occasion")).toBe("christmas");
    let t = setKey(card, "occasion", "valentine");
    expect(getKey(t, "occasion")).toBe("valentine");
    t = setKey(t, "from", "Lin: the night shift");
    expect(t).toContain('from: "Lin: the night shift"');
    t = setKey(t, "message", "https://example.com/v");
    expect(t).toContain("message: https://example.com/v\n");
    t = setKey(t, "to", "");
    expect(t).not.toContain("to:");
    expect(t).toContain("# Happy Holidays");
  });
  it("reads parts, a fence's ## line stays in its part", () => {
    const p = getParts(card);
    expect(p.Front).toBe("# Happy Holidays");
    expect(p.Inside).toContain("Thank you.");
    expect(p.Inside).toContain("## Back");
    expect(p.Back).toBe("");
  });
  it("writes parts back in order", () => {
    const t = setParts(card, { ...getParts(card), Left: "# Ada", Back: "" });
    expect(t).toMatch(/## Front\n\n# Happy Holidays\n\n## Left\n\n# Ada\n\n## Inside\n/);
    expect(getParts(t).Back).toBe("");
    expect(getKey(t, "occasion")).toBe("christmas");
  });
  it("paths relative to the card", () => {
    expect(relTo("cards/ada.md", "cards/img/a.png")).toBe("img/a.png");
    expect(relTo("cards/ada.md", "photos/a.png")).toBe("../photos/a.png");
    expect(relTo("ada.md", "a.png")).toBe("a.png");
  });
});
