import { describe, expect, it } from "vitest";
import { HttpError } from "react-admin";
import { withProblemDetail } from "./dataProvider";

describe("withProblemDetail", () => {
  it("uses the problem detail as message", () => {
    const error = new HttpError("Conflict", 409, {
      title: "Conflict",
      detail: "Still in use, cannot be deleted",
    });

    const result = withProblemDetail(error) as HttpError;
    expect(result.message).toBe("Still in use, cannot be deleted");
    expect(result.status).toBe(409);
  });

  it("keeps other errors", () => {
    const error = new HttpError("Not Found", 404, undefined);
    expect(withProblemDetail(error)).toBe(error);

    const plain = new Error("network");
    expect(withProblemDetail(plain)).toBe(plain);
  });
});
