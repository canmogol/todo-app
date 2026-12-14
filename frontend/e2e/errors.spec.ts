import { expect, test } from "@playwright/test";
import { API, collectCspViolations, exampleResponse, expectNoAxeViolations } from "./helpers.ts";

// Error states a healthy backend never gives, answered with page.route (D-012). Bodies come from contract/examples/.
const todos = `${API}/api/todos`;

test("shows one message and Retry when the API can't be reached, and loads on Retry", async ({ page }) => {
  await page.route(todos, (route) => route.abort("connectionrefused"));
  await page.goto("/");
  await expect(page.getByRole("alert")).toHaveText(`Could not reach the API at ${API}.`);
  await expect(page.getByRole("alert")).toHaveCount(1);
  await expectNoAxeViolations(page);

  await page.unroute(todos);
  await page.route(todos, (route) => route.fulfill(exampleResponse("list-todos.json", 2)));
  await page.getByRole("button", { name: "Retry" }).focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("checkbox", { name: "First" })).toBeVisible();
  await expect(page.getByRole("checkbox", { name: "Second" })).toBeVisible();
  await expect(page.getByRole("alert")).toHaveCount(0);
});

test("shows a fixed message for an answer outside the contract, and none of it", async ({ page }) => {
  const violations = collectCspViolations(page);
  await page.route(todos, (route) =>
    route.fulfill({
      status: 500,
      contentType: "text/html",
      body: '<h1>Internal Server Error</h1><script>document.title="pwned"</script><img src=x onerror="alert(1)">',
    }),
  );
  await page.goto("/");
  await expect(page.getByRole("alert")).toHaveText("The API sent an answer the page doesn't understand (HTTP 500).");
  await expect(page.getByRole("button", { name: "Retry" })).toBeVisible();
  await expect(page.locator("main")).not.toContainText("Internal Server Error");
  expect(await page.locator("main img, main script, main h1 + h1").count()).toBe(0);
  expect(await page.title()).toBe("To Do");
  await expectNoAxeViolations(page);
  expect(violations).toEqual([]);
});

for (const [name, file, step] of [
  ["invalid_field", "invalid-title.json", 0],
  ["limit_reached", "limit-reached.json", 1],
] as const) {
  test(`shows ${name} tied to the field and keeps the text`, async ({ page }) => {
    await page.route(todos, (route) =>
      route.request().method() === "POST"
        ? route.fulfill(exampleResponse(file, step))
        : route.fulfill(exampleResponse("list-empty.json", 0)),
    );
    const refusal = exampleResponse(file, step).json as { error: { message: string } };
    await page.goto("/");
    const field = page.getByLabel("New to-do");
    await field.fill("Too much");
    await field.press("Enter");
    const alert = page.getByRole("alert");
    await expect(alert).toHaveText(refusal.error.message);
    await expect(field).toHaveAttribute("aria-describedby", (await alert.getAttribute("id")) ?? "");
    await expect(field).toHaveAttribute("aria-invalid", "true");
    await expect(field).toHaveValue("Too much");
    await expect(field).toBeFocused();
    await expectNoAxeViolations(page);
  });
}
