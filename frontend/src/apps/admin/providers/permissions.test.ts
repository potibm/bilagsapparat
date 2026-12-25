import { describe, expect, it } from "vitest";
import { isAdmin } from "./permissions";

describe("isAdmin", () => {
  it("treats only an explicit user as non-admin", () => {
    expect(isAdmin("admin")).toBe(true);
    expect(isAdmin(undefined)).toBe(true);
    expect(isAdmin("user")).toBe(false);
  });
});
