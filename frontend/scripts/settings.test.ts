// @vitest-environment node
// The page's settings against the backend's defaults (spec 003 AC-10, D-007, D-009): the default API URL is the
// backend's default address, the CSP lets the page reach it, and the dev and preview servers run on the origins the
// backend allows by default. The backend's list is read from its source, so the two can't drift apart.
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import config, { DEV_PORT, PREVIEW_PORT } from "../vite.config.ts";
import { apiBaseUrl, DEFAULT_API_URL } from "../src/config.ts";
import { headerPolicy, pagePolicy } from "./csp.ts";

const backendConfig = readFileSync(new URL("../../backend/internal/config/config.go", import.meta.url), "utf8");

function backendDefault(name: string): string {
  const m = new RegExp(`const ${name} = "([^"]*)"`).exec(backendConfig);
  if (m?.[1] === undefined) throw new Error(`backend/internal/config/config.go has no const ${name}`);
  return m[1];
}

describe("settings", () => {
  it("defaults the API URL to the backend's default address", () => {
    expect(DEFAULT_API_URL).toBe("http://127.0.0.1:8080");
    expect(apiBaseUrl(undefined)).toBe("http://127.0.0.1:8080");
    // The backend's defaults: HOST 127.0.0.1, PORT 8080.
    expect(backendConfig).toMatch(/return "127\.0\.0\.1", nil/);
    expect(backendConfig).toMatch(/number\(getenv, "PORT", 8080,/);
  });

  it("lets the page connect to the default API origin and nothing else", () => {
    expect(pagePolicy(DEFAULT_API_URL)).toContain("connect-src http://127.0.0.1:8080;");
    expect(headerPolicy(DEFAULT_API_URL).match(/connect-src [^;]*/g)).toEqual(["connect-src http://127.0.0.1:8080"]);
  });

  it("serves dev and preview on the origins the backend allows by default", () => {
    const allowed = backendDefault("DefaultAllowedOrigins").split(",");
    const resolved = config({ mode: "production", command: "serve" });
    expect(resolved.server).toMatchObject({ host: "localhost", port: DEV_PORT, strictPort: true });
    expect(resolved.preview).toMatchObject({ host: "localhost", port: PREVIEW_PORT, strictPort: true });
    expect(allowed).toEqual([`http://localhost:${String(DEV_PORT)}`, `http://localhost:${String(PREVIEW_PORT)}`]);
  });
});
