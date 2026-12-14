import { describe, expect, it } from "vitest";
import { apiBaseUrl, DEFAULT_API_URL } from "./config.ts";

describe("apiBaseUrl", () => {
  it("falls back to the default when unset or blank", () => {
    expect(apiBaseUrl(undefined)).toBe(DEFAULT_API_URL);
    expect(apiBaseUrl("  ")).toBe(DEFAULT_API_URL);
  });

  it("drops trailing slashes and keeps a path", () => {
    expect(apiBaseUrl("https://api.example.invalid/v1/")).toBe("https://api.example.invalid/v1");
  });

  it.each(["not a url", "ftp://api.example.invalid", "javascript:alert(1)", "https://a.example.invalid/?q=1"])(
    "refuses %s",
    (value) => {
      expect(() => apiBaseUrl(value)).toThrow(/VITE_API_URL/);
    },
  );
});
