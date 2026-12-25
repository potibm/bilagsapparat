import { describe, expect, it } from "vitest";
import { centsToUnits, formatMoney, unitsToCents } from "./money";

describe("money", () => {
  it("converts between cents and units", () => {
    expect(centsToUnits(150000)).toBe(1500);
    expect(centsToUnits(null)).toBeNull();
    expect(unitsToCents(1500.5)).toBe(150050);
    expect(unitsToCents("19.99")).toBe(1999);
    expect(unitsToCents(0.1 + 0.2)).toBe(30);
    expect(unitsToCents("")).toBeNull();
    expect(unitsToCents("abc")).toBeNull();
  });

  it("formats with locale and currency", () => {
    expect(formatMoney(123456, "de-DE", "EUR")).toBe("1.234,56 €");
    expect(formatMoney(123456, "en-GB", "GBP")).toBe("£1,234.56");
    expect(formatMoney(undefined, "de-DE", "EUR")).toBe("");
  });
});
