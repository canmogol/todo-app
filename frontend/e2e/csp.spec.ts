import { expect, test } from "@playwright/test";
import { API } from "./helpers.ts";

test("sends the security headers, and connect-src is the API origin only", async ({ page }) => {
  const response = await page.goto("/");
  const headers = response?.headers() ?? {};
  const policy = headers["content-security-policy"] ?? "";
  expect(policy).toContain("frame-ancestors 'none'");
  expect(policy).not.toContain("unsafe-inline");
  expect(policy.match(/connect-src [^;]*/g)).toEqual([`connect-src ${API}`]);
  expect(headers["x-content-type-options"]).toBe("nosniff");
  const meta = await page.locator('meta[http-equiv="Content-Security-Policy"]').getAttribute("content");
  expect(meta?.match(/connect-src [^;]*/g)).toEqual([`connect-src ${API}`]);
});

test("the CSP blocks other origins and inline script", async ({ page }) => {
  await page.goto("/");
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
