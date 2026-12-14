import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

// The built page calls the API at VITE_API_URL (http://localhost:8080 unless set). The tests answer for it with
// page.route, so they need no backend and no network.
const health = "**/health";

function collectCspViolations(page: Page): string[] {
  const violations: string[] = [];
  page.on("console", (msg) => {
    if (msg.type() === "error" && msg.text().includes("Content Security Policy")) violations.push(msg.text());
  });
  return violations;
}

for (const width of [360, 768, 1280]) {
  test(`shows the API status at ${String(width)}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    const violations = collectCspViolations(page);
    await page.route(health, (route) => route.fulfill({ json: { status: "ok" } }));
    await page.goto("/");
    await page.getByRole("button", { name: "Check the API" }).click();
    await expect(page.getByTestId("health-status")).toHaveText("ok");
    expect(violations).toEqual([]);
  });
}

test("shows an error when the API fails", async ({ page }) => {
  await page.route(health, (route) => route.fulfill({ status: 503, json: { error: "down" } }));
  await page.goto("/");
  await page.getByRole("button", { name: "Check the API" }).click();
  await expect(page.getByRole("alert")).toHaveText("The API answered 503.");
});

test("has no accessibility violations, before and after a check", async ({ page }) => {
  await page.route(health, (route) => route.fulfill({ status: 503, json: {} }));
  await page.goto("/");
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
  await page.getByRole("button", { name: "Check the API" }).click();
  await expect(page.getByRole("alert")).toBeVisible();
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test("sends the security headers and enforces the CSP", async ({ page }) => {
  const response = await page.goto("/");
  const headers = response?.headers() ?? {};
  expect(headers["content-security-policy"]).toContain("frame-ancestors 'none'");
  expect(headers["x-content-type-options"]).toBe("nosniff");
  // A request to an origin the policy doesn't name is blocked by the browser, as a connect-src violation.
  const violated = await page.evaluate(async () => {
    const seen = new Promise<string>((resolve) => {
      document.addEventListener("securitypolicyviolation", (e) => {
        resolve(e.effectiveDirective);
      });
    });
    await fetch("https://elsewhere.example.invalid/").catch(() => undefined);
    return seen;
  });
  expect(violated).toBe("connect-src");
  // So is inline script.
  const ran = await page.evaluate(() => {
    const s = document.createElement("script");
    s.textContent = "document.body.dataset.inline = 'ran'";
    document.body.append(s);
    return document.body.dataset["inline"] === "ran";
  });
  expect(ran).toBe(false);
});
