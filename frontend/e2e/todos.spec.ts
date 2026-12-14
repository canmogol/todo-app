import { expect, test, type Locator, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { API, collectCspViolations, expectNoAxeViolations } from "./helpers.ts";

// Against the real backend (D-012): the page, CORS and the API together. The tests share one server, so each uses
// its own titles and finds its items by name; none assumes the list is empty.

function uniqueTitle(label: string): string {
  return `${label} ${randomUUID().slice(0, 8)}`;
}

/** Presses Tab until `target` has focus; the keyboard is the only way the test moves. */
async function tabTo(page: Page, target: Locator): Promise<void> {
  for (let i = 0; i < 200; i++) {
    if (await target.evaluate((el) => el === document.activeElement)) return;
    await page.keyboard.press("Tab");
  }
  throw new Error("Tab never reached the element");
}

async function apiTitles(page: Page): Promise<string[]> {
  const response = await page.request.get(`${API}/api/todos`);
  expect(response.status()).toBe(200);
  const body = (await response.json()) as { todos: { title: string; done: boolean }[] };
  return body.todos.map((t) => `${t.title}:${String(t.done)}`);
}

for (const width of [360, 768, 1280]) {
  test(`adds, completes and deletes an item with the keyboard at ${String(width)}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    const violations = collectCspViolations(page);
    const title = uniqueTitle(`Keyboard ${String(width)}`);
    await page.goto("/");
    const field = page.getByLabel("New to-do");
    await expect(field).toBeVisible();
    await expectNoAxeViolations(page);

    await tabTo(page, field);
    await page.keyboard.type(title);
    await page.keyboard.press("Enter");
    const box = page.getByRole("checkbox", { name: title });
    await expect(box).toBeVisible();
    await expect(field).toHaveValue("");
    await expect(field).toBeFocused();
    expect(await apiTitles(page)).toContain(`${title}:false`);

    await tabTo(page, box);
    await page.keyboard.press("Space");
    await expect(box).toBeChecked();
    await expect(page.getByRole("listitem").filter({ has: box }).locator("s")).toHaveText(title);
    expect(await apiTitles(page)).toContain(`${title}:true`);

    await page.keyboard.press("Tab");
    await expect(page.getByRole("button", { name: `Delete ${title}` })).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(box).toHaveCount(0);
    await expect(field).toBeFocused();
    expect((await apiTitles(page)).some((t) => t.startsWith(title))).toBe(false);

    await expectNoAxeViolations(page);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    expect(violations).toEqual([]);
  });
}

test("shows what the API holds after a reload, done items in place", async ({ page }) => {
  const [first, second] = [uniqueTitle("First"), uniqueTitle("Second")];
  await page.goto("/");
  const field = page.getByLabel("New to-do");
  for (const title of [first, second]) {
    await field.fill(title);
    await field.press("Enter");
    await expect(page.getByRole("checkbox", { name: title })).toBeVisible();
  }
  // click, not check(): the box changes only once the API answers (D-008), which check() does not wait for.
  await page.getByRole("checkbox", { name: first }).click();
  await expect(page.getByRole("checkbox", { name: first })).toBeChecked();

  await page.reload();
  const titles = await page
    .getByRole("checkbox")
    .evaluateAll((boxes) => boxes.map((b) => (b as HTMLInputElement).labels?.[0]?.textContent ?? ""));
  expect(titles.filter((t) => t === first || t === second)).toEqual([first, second]);
  await expect(page.getByRole("checkbox", { name: first })).toBeChecked();
  await expect(page.getByRole("checkbox", { name: second })).not.toBeChecked();

  for (const title of [first, second]) {
    await page.getByRole("button", { name: `Delete ${title}` }).click();
    await expect(page.getByRole("checkbox", { name: title })).toHaveCount(0);
  }
});

test("shows the backend's refusal of a blank title, tied to the field", async ({ page }) => {
  await page.goto("/");
  const field = page.getByLabel("New to-do");
  await field.fill("   ");
  await field.press("Enter");
  const alert = page.getByRole("alert");
  await expect(alert).toHaveText("The title must be 1 to 200 characters of text, with no control characters.");
  await expect(field).toHaveAttribute("aria-describedby", (await alert.getAttribute("id")) ?? "");
  await expect(field).toHaveValue("   ");
  await expectNoAxeViolations(page);
});
