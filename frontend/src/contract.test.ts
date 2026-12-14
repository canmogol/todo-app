// Replays contract/examples/ (spec 002) through the page's client (spec 003 AC-07, D-004, D-008). For each step:
//
// - a request the page itself sends (list, create with a title, set done, delete) is made by the client against a
//   fetch that checks the method, path, media type and body against the example and answers with its response;
//   the client must give the example's body as typed values, or an ApiError carrying the example's error;
// - any other step (bodies the page never sends, other paths and methods) has its error body parsed into the
//   error shape;
// - preflights and GET /health have no answer the page reads; they are counted, not parsed.
import { describe, expect, it } from "vitest";
import { ApiError, createTodo, deleteTodo, listTodos, parseErrorBody, setDone } from "./api.ts";

interface Step {
  request: { method: string; path: string; headers?: Record<string, string>; body?: unknown; rawBody?: string };
  response: { status: number; headers?: Record<string, string | null>; body?: unknown };
}

interface Example {
  description: string;
  settings?: Record<string, string>;
  steps: Step[];
}

const examples = import.meta.glob<Example>("../../contract/examples/*.json", { eager: true, import: "default" });
const API = "http://127.0.0.1:8080";

type Outcome = "client" | "error shape" | "not read by the page";

function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null && !Array.isArray(v);
}

/** The client call that would send this request, if the page sends requests like it. */
function clientCall(step: Step): ((fetchFn: typeof fetch) => Promise<unknown>) | undefined {
  const { method, path, headers = {}, body } = step.request;
  const media = (headers["Content-Type"] ?? "").split(";")[0]?.trim();
  const id = /^\/api\/todos\/([^/]+)$/.exec(path)?.[1];
  if (method === "GET" && path === "/api/todos") return (f) => listTodos(API, f);
  if (media !== "application/json" || !isRecord(body) || step.request.rawBody !== undefined) {
    return method === "DELETE" && id !== undefined && body === undefined
      ? (f) => deleteTodo(API, decodeURIComponent(id), f)
      : undefined;
  }
  const keys = Object.keys(body);
  if (method === "POST" && path === "/api/todos" && keys.join() === "title" && typeof body["title"] === "string") {
    const title = body["title"];
    return (f) => createTodo(API, title, f);
  }
  if (method === "PATCH" && id !== undefined && keys.join() === "done" && typeof body["done"] === "boolean") {
    const done = body["done"];
    return (f) => setDone(API, decodeURIComponent(id), done, f);
  }
  return undefined;
}

/** A fetch that checks the client's request against the step and answers with the step's response. */
function replay(step: Step): typeof fetch {
  return (input, init) => {
    const url = new URL(typeof input === "string" ? input : input instanceof URL ? input.href : input.url);
    expect(url.origin + url.pathname).toBe(API + step.request.path);
    expect(url.search).toBe("");
    expect(init?.method ?? "GET").toBe(step.request.method);
    const sent = (init?.headers ?? {}) as Record<string, string>;
    if (step.request.body === undefined) {
      expect(init?.body).toBeUndefined();
    } else {
      expect(sent["Content-Type"]).toBe("application/json");
      expect(JSON.parse(typeof init?.body === "string" ? init.body : "")).toEqual(step.request.body);
    }
    const { status, body } = step.response;
    return Promise.resolve(new Response(body === undefined ? null : JSON.stringify(body), { status }));
  };
}

async function check(step: Step): Promise<Outcome> {
  const { request, response } = step;
  if (request.method === "OPTIONS" || request.path === "/health") return "not read by the page";
  const run = clientCall(step);
  if (run === undefined) {
    expect(response.status, "a request the page never sends should be refused").toBeGreaterThanOrEqual(400);
    parseErrorBody(response.body);
    return "error shape";
  }
  if (response.status >= 400) {
    const expected = parseErrorBody(response.body);
    const error: unknown = await run(replay(step)).catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({
      kind: "refused",
      status: response.status,
      code: expected.code,
      message: expected.message,
      field: expected.field,
    });
  } else {
    const value = await run(replay(step));
    const body = response.body as Record<string, unknown> | undefined;
    expect(value).toEqual(request.method === "GET" ? body?.["todos"] : body);
  }
  return "client";
}

const files = Object.entries(examples).sort(([a], [b]) => a.localeCompare(b));

describe("contract examples", () => {
  it("are all found", () => {
    expect(files.length).toBeGreaterThanOrEqual(14);
  });

  const seen: Record<Outcome, number> = { client: 0, "error shape": 0, "not read by the page": 0 };

  for (const [file, example] of files) {
    const name = file.split("/").pop() ?? file;
    it(`${name}: ${example.description}`, async () => {
      for (const [i, step] of example.steps.entries()) {
        try {
          seen[await check(step)] += 1;
        } catch (e) {
          throw new Error(`step ${String(i + 1)} (${step.request.method} ${step.request.path})`, { cause: e });
        }
      }
    });
  }

  // Runs last (tests in a file run in order): every kind of call the page makes was replayed at least once.
  it("drive the client, not only the parsers", () => {
    expect(seen.client).toBeGreaterThanOrEqual(20);
    expect(seen["error shape"]).toBeGreaterThan(0);
  });
});
