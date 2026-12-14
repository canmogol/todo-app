import { defineConfig, devices } from "@playwright/test";

// The end-to-end check (spec 005): the built page, the backend binary and the CLI binary together, each with its
// default settings, so the defaults are what is checked. scripts/e2e.sh builds all three and runs this config; the
// test in system/ starts, stops and restarts the backend itself, with DATA_FILE in a temporary folder. Playwright only
// serves the page: `vite preview` of dist/ on the default preview origin, which the backend's ALLOWED_ORIGINS allows.
const origin = "http://localhost:4173";
const ci = process.env["CI"] !== undefined && process.env["CI"] !== "";

export default defineConfig({
  testDir: "system",
  fullyParallel: false,
  workers: 1,
  forbidOnly: ci,
  retries: 0,
  reporter: ci ? [["list"], ["html", { open: "never", outputFolder: "playwright-report-system" }]] : "list",
  outputDir: "test-results-system",
  use: { baseURL: origin, screenshot: "only-on-failure", trace: "retain-on-failure" },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: "npm run preview",
    url: origin,
    reuseExistingServer: !ci,
    timeout: 60_000,
  },
});
