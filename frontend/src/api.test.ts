import fc from "fast-check";
import { describe, expect, it, vi } from "vitest";
import { ApiError, fetchHealth, parseHealth } from "./api.ts";

describe("parseHealth", () => {
  it("accepts an object with a status string", () => {
    expect(parseHealth({ status: "ok", extra: 1 })).toEqual({ status: "ok" });
  });

  it.each([null, [], "ok", 1, {}, { status: 1 }, { status: "" }, { status: "x".repeat(201) }])("refuses %j", (body) => {
    expect(() => parseHealth(body)).toThrow(ApiError);
  });

  // Any JSON value either parses or throws an ApiError; nothing else escapes.
  it("throws only ApiError on any JSON value", () => {
    fc.assert(
      fc.property(fc.jsonValue(), (body) => {
        try {
          const health = parseHealth(body);
          return typeof health.status === "string";
        } catch (e) {
          return e instanceof ApiError;
        }
      }),
    );
  });
});

describe("fetchHealth", () => {
  it("turns a body that is not JSON into an ApiError", async () => {
    const fetchFn = vi.fn(() => Promise.resolve(new Response("<html>", { status: 200 })));
    await expect(fetchHealth("https://api.example.invalid", fetchFn)).rejects.toThrow("not JSON");
  });
});
