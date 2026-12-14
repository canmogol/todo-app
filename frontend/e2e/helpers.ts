import AxeBuilder from "@axe-core/playwright";
import { expect, type Page } from "@playwright/test";
import { readFileSync } from "node:fs";

/** The API the built page calls: the build's default VITE_API_URL, where Playwright starts the backend. */
export const API = "http://127.0.0.1:8080";

/** Collects the Content-Security-Policy errors the page logs. */
export function collectCspViolations(page: Page): string[] {
  const violations: string[] = [];
  page.on("console", (msg) => {
    if (msg.type() === "error" && msg.text().includes("Content Security Policy")) violations.push(msg.text());
  });
  return violations;
}

/** Fails on any axe violation. */
export async function expectNoAxeViolations(page: Page): Promise<void> {
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
}

interface ExampleStep {
  request: { method: string; path: string };
  response: { status: number; body?: unknown };
}

/** The response of a step in contract/examples/ (spec 002), so stubbed answers are the contract's own. */
export function exampleResponse(file: string, step: number): { status: number; json?: unknown } {
  const example = JSON.parse(readFileSync(new URL(`../../contract/examples/${file}`, import.meta.url), "utf8")) as {
    steps: ExampleStep[];
  };
  const found = example.steps[step];
  if (found === undefined) throw new Error(`${file} has no step ${String(step)}`);
  return { status: found.response.status, json: found.response.body };
}
