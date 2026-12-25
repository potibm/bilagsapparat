import { describe, expect, it } from "vitest";
import { originalFileName, scanFileName } from "./scan";

describe("scan helpers", () => {
  it("names the scan and the original after the photo", () => {
    expect(scanFileName("IMG_1234.jpg")).toBe("IMG_1234-scan.jpg");
    expect(originalFileName("IMG_1234.jpeg")).toBe("IMG_1234-original.jpg");
    expect(scanFileName(".jpg")).toBe("receipt-scan.jpg");
  });
});
