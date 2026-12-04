import { describe, expect, it } from "vitest";
import { diagramFenceAt } from "../src/diagram-editor";
import { codeFenceAt } from "../src/window-editor";

describe("diagramFenceAt", () => {
  const text = "# T\n\n```go\nx\n```\n\n```flowchart title=\"X\"\nA → B\n```\n\n```er\nA: id PK\n```\n";
  it("finds the diagram fence holding a line", () => {
    expect(diagramFenceAt(text, 8)).toBe(7);
    expect(diagramFenceAt(text, 12)).toBe(11);
    expect(diagramFenceAt(text, 4)).toBe(0);
  });
  it("leaves diagrams out of the Window view", () => {
    expect(codeFenceAt(text, 8)).toBe(0);
    expect(codeFenceAt(text, 4)).toBe(3);
  });
});
