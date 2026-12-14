import { defineConfig, devices } from "@playwright/test";

// Browser checks run in CI against `vite preview` of the production build. Chromium only: see README.md
// ("Browsers") for why WebKit and Firefox are left out and how to add them.
const port = 4173;
const ci = process.env["CI"] !== undefined && process.env["CI"] !== "";

export default defineConfig({
  testDir: "e2e",
  fullyParallel: true,
  forbidOnly: ci,
  retries: 0,
  ...(ci ? { workers: 2 } : {}),
  reporter: ci ? [["list"], ["html", { open: "never" }]] : "list",
  use: {
    baseURL: `http://127.0.0.1:${String(port)}`,
    screenshot: "only-on-failure",
    trace: "retain-on-failure",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: `npm run preview -- --host 127.0.0.1 --port ${String(port)}`,
    url: `http://127.0.0.1:${String(port)}`,
    reuseExistingServer: !ci,
    timeout: 60_000,
  },
});
