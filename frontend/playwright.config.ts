import { defineConfig, devices } from "@playwright/test";

// Browser checks run against `vite preview` of the production build and the real backend (D-012). The backend is
// the binary in TODO_SERVER (CI builds it) or `go run ./cmd/server` from backend/, with its to-dos in memory
// (DATA_FILE=none: the tests share one server and never touch a real list). It listens where the build's
// default VITE_API_URL points (127.0.0.1:8080) and allows the preview origin. Chromium only: see README.md
// ("Browsers") for why WebKit and Firefox are left out and how to add them.
const port = 4173;
const origin = `http://127.0.0.1:${String(port)}`;
const ci = process.env["CI"] !== undefined && process.env["CI"] !== "";
const server = process.env["TODO_SERVER"];

export default defineConfig({
  testDir: "e2e",
  fullyParallel: true,
  forbidOnly: ci,
  retries: 0,
  ...(ci ? { workers: 2 } : {}),
  reporter: ci ? [["list"], ["html", { open: "never" }]] : "list",
  use: {
    baseURL: origin,
    screenshot: "only-on-failure",
    trace: "retain-on-failure",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: [
    {
      command: `npm run preview -- --host 127.0.0.1 --port ${String(port)}`,
      url: origin,
      reuseExistingServer: !ci,
      timeout: 60_000,
    },
    {
      command: server !== undefined && server !== "" ? server : "go run ./cmd/server",
      cwd: "../backend",
      env: { HOST: "127.0.0.1", PORT: "8080", ALLOWED_ORIGINS: origin, DATA_FILE: "none" },
      url: "http://127.0.0.1:8080/health",
      reuseExistingServer: !ci,
      timeout: 120_000,
      stdout: "ignore",
    },
  ],
});
