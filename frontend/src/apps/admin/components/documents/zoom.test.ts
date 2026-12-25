import { describe, expect, it } from "vitest";
import { clampZoom } from "./zoom";

describe("clampZoom", () => {
  it("keeps the zoom between fit and six times", () => {
    expect(clampZoom(0.4)).toBe(1);
    expect(clampZoom(2.5)).toBe(2.5);
    expect(clampZoom(20)).toBe(6);
  });
});
