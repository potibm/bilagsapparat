import { describe, expect, it } from "vitest";
import { downscaleImage, fitWithin, parseTypedAmount } from "./downscale";

describe("fitWithin", () => {
  it("keeps the aspect ratio and the long edge at the maximum", () => {
    expect(fitWithin(4032, 3024)).toEqual({ width: 2000, height: 1500 });
    expect(fitWithin(3024, 4032)).toEqual({ width: 1500, height: 2000 });
  });

  it("never upscales", () => {
    expect(fitWithin(800, 600)).toEqual({ width: 800, height: 600 });
  });
});

describe("downscaleImage", () => {
  it("leaves PDFs alone", async () => {
    const pdf = new File(["%PDF-1.4"], "invoice.pdf", {
      type: "application/pdf",
    });
    expect(await downscaleImage(pdf)).toBe(pdf);
  });
});

describe("parseTypedAmount", () => {
  it.each([
    ["12,50", 1250],
    ["12.50", 1250],
    ["12", 1200],
    ["1.234,50", 123450],
    ["1,234.50", 123450],
    ["12,5 €", 1250],
  ])("parses %s", (input, expected) => {
    expect(parseTypedAmount(input)).toBe(expected);
  });

  it.each(["", "abc", "12,505", "-3"])("rejects %s", (input) => {
    expect(parseTypedAmount(input)).toBeNull();
  });
});
