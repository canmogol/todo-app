import { expect, test } from "@playwright/test";
import { spawn, spawnSync, type ChildProcess } from "node:child_process";
import { once } from "node:events";
import { closeSync, fstatSync, mkdtempSync, openSync, readFileSync, rmSync } from "node:fs";
import { request } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";

// Spec 005 AC-06: the page, the CLI and the backend on one list, across a restart of the backend. The binaries come
// from scripts/e2e.sh (TODO_SERVER, TODO_CLI). Each runs with its defaults; only DATA_FILE is set, to a temporary
// folder. Only loopback traffic.

const API = "http://127.0.0.1:8080";

function required(name: string): string {
  const value = process.env[name];
  if (value === undefined || value === "") throw new Error(`${name} is not set; run scripts/e2e.sh`);
  return value;
}

const serverBin = required("TODO_SERVER");
const cliBin = required("TODO_CLI");
const dir = mkdtempSync(join(tmpdir(), "todo-e2e-"));
const dataFile = join(dir, "todos.json");
let backend: ChildProcess | undefined;

/** Starts the backend with its defaults and DATA_FILE, and waits for /health (at most 10 s). */
async function startBackend(): Promise<void> {
  const child = spawn(serverBin, [], { env: { DATA_FILE: dataFile }, stdio: ["ignore", "ignore", "inherit"] });
  backend = child;
  for (let i = 0; i < 100; i++) {
    if (child.exitCode !== null) throw new Error(`the backend exited with ${String(child.exitCode)}`);
    try {
      if ((await fetch(`${API}/health`)).ok) return;
    } catch {
      // not listening yet
    }
    await new Promise((resolve) => setTimeout(resolve, 100)); // poll every 100 ms while the backend starts
  }
  throw new Error("the backend didn't answer /health within 10 s");
}

/** Stops the backend with SIGTERM, as a service manager would, and waits for it to exit. */
async function stopBackend(): Promise<void> {
  const child = backend;
  backend = undefined;
  if (child?.exitCode !== null) return; // none started, or it has exited already
  const exited = once(child, "exit");
  child.kill("SIGTERM");
  const [code] = (await exited) as [number | null];
  expect(code, "the backend's exit code after SIGTERM").toBe(0);
}

/** Runs the CLI against the default API URL and returns its exit code and output. */
function todo(...args: string[]): { status: number | null; stdout: string; stderr: string } {
  const run = spawnSync(cliBin, args, { encoding: "utf8", env: { PATH: process.env["PATH"] ?? "" }, timeout: 15_000 });
  return { status: run.status, stdout: run.stdout.trim(), stderr: run.stderr.trim() };
}

function expectTodo(args: string[], stdout: string): void {
  const run = todo(...args);
  expect(run, `todo ${args.join(" ")}`).toEqual({ status: 0, stdout, stderr: "" });
}

/** A GET with the given Host header, as a page on a rebinding host name would send it. */
function getWithHost(host: string): Promise<{ status: number; body: string }> {
  return new Promise((resolve, reject) => {
    const req = request(`${API}/api/todos`, { headers: { Host: host } }, (res) => {
      let body = "";
      res.setEncoding("utf8");
      res.on("data", (chunk: string) => (body += chunk));
      res.on("end", () => {
        resolve({ status: res.statusCode ?? 0, body });
      });
    });
    req.on("error", reject);
    req.end();
  });
}

test.beforeAll(startBackend);

test.afterAll(async () => {
  await stopBackend();
  rmSync(dir, { recursive: true, force: true });
});

test("the page, the CLI and the backend share one list that survives a restart", async ({ page }) => {
  await test.step("the CLI adds, the page shows it", async () => {
    expectTodo(["add", "Written by the CLI"], "added 1: Written by the CLI");
    await page.goto("/");
    await expect(page.getByRole("checkbox", { name: "Written by the CLI" })).toBeVisible();
  });

  await test.step("the page adds and completes, the CLI shows it", async () => {
    const field = page.getByLabel("New to-do");
    await field.fill("Written by the page");
    await field.press("Enter");
    const box = page.getByRole("checkbox", { name: "Written by the page" });
    await box.click(); // the page waits for the API's answer before it checks the box
    await expect(box).toBeChecked();
    expectTodo(["list"], "[ ] 1  Written by the CLI\n[x] 2  Written by the page");
  });

  await test.step("the backend restarts and keeps both, in a file only the user can read", async () => {
    await stopBackend();
    const fd = openSync(dataFile, "r"); // one open file for the mode and the content
    try {
      expect(fstatSync(fd).mode & 0o777).toBe(0o600);
      expect(readFileSync(fd, "utf8")).toContain('"title": "Written by the page"');
    } finally {
      closeSync(fd);
    }
    await startBackend();
    await page.reload();
    await expect(page.getByRole("checkbox", { name: "Written by the CLI" })).not.toBeChecked();
    await expect(page.getByRole("checkbox", { name: "Written by the page" })).toBeChecked();
    expectTodo(["list"], "[ ] 1  Written by the CLI\n[x] 2  Written by the page");
  });

  await test.step("after the restart IDs go on from where they were", async () => {
    expectTodo(["rm", "1"], "removed 1");
    expectTodo(["add", "After the restart"], "added 3: After the restart");
    await page.reload();
    await expect(page.getByRole("checkbox", { name: "After the restart" })).toBeVisible();
    await expect(page.getByRole("checkbox", { name: "Written by the CLI" })).toHaveCount(0);
  });

  await test.step("a request for another host name gets nothing", async () => {
    const refused = await getWithHost("rebind.example.invalid:8080");
    expect(refused.status).toBe(421);
    expect(refused.body).toContain('"host_not_allowed"');
    expect(refused.body).not.toContain("After the restart");
    expect((await getWithHost("localhost:8080")).status).toBe(200);
  });
});
