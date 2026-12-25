import { describe, expect, it } from "vitest";
import { exportFileName } from "./exportFileName";

describe("exportFileName", () => {
  it("builds the same name as the server", () => {
    expect(exportFileName("Evoke", 2026, "xlsx")).toBe("evoke-2026.xlsx");
    expect(exportFileName("Party 2026", 2026, "zip")).toBe("party-2026.zip");
    expect(exportFileName("!!!", 2025, "xlsx")).toBe("event-2025.xlsx");
  });
});
