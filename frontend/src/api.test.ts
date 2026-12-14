import fc from "fast-check";
import { describe, expect, it, vi } from "vitest";
import {
  ApiError,
  ContractError,
  createTodo,
  deleteTodo,
  failureText,
  listTodos,
  parseErrorBody,
  parseTodo,
  parseTodoList,
  setDone,
} from "./api.ts";

const API = "https://api.example.invalid";
const todo = { id: "1", title: "Buy milk", done: false, createdAt: "2026-12-14T09:00:00Z" };

function answer(status: number, body?: unknown, raw?: string): ReturnType<typeof vi.fn<typeof fetch>> {
  return vi.fn<typeof fetch>(() =>
    Promise.resolve(new Response(raw ?? (body === undefined ? null : JSON.stringify(body)), { status })),
  );
}

describe("parseTodo", () => {
  it("accepts a to-do with fractional seconds", () => {
    expect(parseTodo({ ...todo, createdAt: "2026-12-14T09:00:00.123456789Z" }).createdAt).toBe(
      "2026-12-14T09:00:00.123456789Z",
    );
  });

  it.each([
    null,
    [],
    "x",
    {},
    { ...todo, id: "" },
    { ...todo, id: 1 },
    { ...todo, title: "" },
    { ...todo, title: "x".repeat(1001) },
    { ...todo, done: "true" },
    { ...todo, createdAt: "yesterday" },
    { ...todo, createdAt: "2026-12-14T09:00:00+01:00" },
    { ...todo, extra: 1 },
    { id: "1", title: "a", done: false },
  ])("refuses %j", (body) => {
    expect(() => parseTodo(body)).toThrow(ContractError);
  });
});

describe("parseTodoList", () => {
  it("keeps the API's order", () => {
    const list = parseTodoList({ todos: [todo, { ...todo, id: "2", title: "Second" }] });
    expect(list.map((t) => t.id)).toEqual(["1", "2"]);
  });

  it.each([{}, { todos: {} }, { todos: [{}] }, { todos: [], more: true }, []])("refuses %j", (body) => {
    expect(() => parseTodoList(body)).toThrow(ContractError);
  });
});

describe("parseErrorBody", () => {
  it("keeps the code, message and field", () => {
    expect(parseErrorBody({ error: { code: "invalid_field", message: "Bad title.", field: "title" } })).toEqual({
      code: "invalid_field",
      message: "Bad title.",
      field: "title",
    });
  });

  it.each([
    {},
    { error: "down" },
    { error: { code: "teapot", message: "x" } },
    { error: { code: "not_found" } },
    { error: { code: "not_found", message: "" } },
    { error: { code: "not_found", message: "x".repeat(501) } },
    { error: { code: "not_found", message: "x", stack: "at main.go:1" } },
    { error: { code: "not_found", message: "x", field: 1 } },
  ])("refuses %j", (body) => {
    expect(() => parseErrorBody(body)).toThrow(ContractError);
  });
});

// Any JSON value either parses or throws a ContractError; nothing else escapes the parsers.
describe("the parsers on any JSON value", () => {
  for (const parse of [parseTodo, parseTodoList, parseErrorBody]) {
    it(`${parse.name} throws only ContractError`, () => {
      fc.assert(
        fc.property(fc.jsonValue(), (body) => {
          try {
            parse(body);
            return true;
          } catch (e) {
            return e instanceof ContractError;
          }
        }),
      );
    });
  }
});

describe("the client calls", () => {
  it("lists with GET and parses the to-dos", async () => {
    const fetchFn = answer(200, { todos: [todo] });
    expect(await listTodos(API, fetchFn)).toEqual([todo]);
    expect(fetchFn).toHaveBeenCalledWith(`${API}/api/todos`, expect.objectContaining({ method: "GET" }));
  });

  it("creates with a JSON POST of the title as typed", async () => {
    const fetchFn = answer(201, todo);
    expect(await createTodo(API, "  Buy milk  ", fetchFn)).toEqual(todo);
    const [url, init] = fetchFn.mock.calls[0] ?? [];
    expect(url).toBe(`${API}/api/todos`);
    expect(init?.method).toBe("POST");
    expect(init?.headers).toMatchObject({ "Content-Type": "application/json" });
    expect(JSON.parse(typeof init?.body === "string" ? init.body : "")).toEqual({ title: "  Buy milk  " });
  });

  it("patches done and escapes the id in the path", async () => {
    const fetchFn = answer(200, { ...todo, id: "a/b", done: true });
    await setDone(API, "a/b", true, fetchFn);
    const [url, init] = fetchFn.mock.calls[0] ?? [];
    expect(url).toBe(`${API}/api/todos/a%2Fb`);
    expect(JSON.parse(typeof init?.body === "string" ? init.body : "")).toEqual({ done: true });
  });

  it("deletes and expects no body", async () => {
    await expect(deleteTodo(API, "1", answer(204))).resolves.toBeUndefined();
    await expect(deleteTodo(API, "1", answer(200, {}))).rejects.toMatchObject({ kind: "unexpected" });
  });

  it("turns a refusal into an ApiError with the API's message, code and field", async () => {
    const body = {
      error: { code: "invalid_field", message: "The title must be 1 to 200 characters.", field: "title" },
    };
    await expect(createTodo(API, "", answer(400, body))).rejects.toMatchObject({
      kind: "refused",
      status: 400,
      code: "invalid_field",
      field: "title",
      message: "The title must be 1 to 200 characters.",
    });
  });

  it("names the API when it can't be reached", async () => {
    const fetchFn = vi.fn<typeof fetch>(() => Promise.reject(new TypeError("Failed to fetch")));
    await expect(listTodos(API, fetchFn)).rejects.toMatchObject({
      kind: "unreachable",
      message: `Could not reach the API at ${API}.`,
    });
  });

  it("passes an abort through, so an unmounted page shows nothing", async () => {
    const controller = new AbortController();
    controller.abort();
    const fetchFn = vi.fn<typeof fetch>(() => Promise.reject(new DOMException("aborted", "AbortError")));
    await expect(listTodos(API, fetchFn, controller.signal)).rejects.not.toBeInstanceOf(ApiError);
  });

  // Hostile or broken answers: one fixed message with the status, never the body.
  const hostile = [
    { status: 500, raw: "<html><body><script>alert(1)</script>panic: runtime error</body></html>" },
    { status: 500, raw: '{"error":{"code":"internal","message":"<img src=x onerror=alert(1)>"}}' },
    { status: 502, raw: "" },
    { status: 200, raw: "not json" },
    { status: 200, raw: '{"todos":[{"id":"1","title":"<b>x</b>","done":"yes","createdAt":"now"}]}' },
    { status: 201, raw: JSON.stringify({ todos: [] }) },
    { status: 302, raw: "" },
    { status: 404, raw: "404 page not found\n" },
  ];
  it.each(hostile)("shows only a fixed message for HTTP $status $raw", async ({ status, raw }) => {
    const error: unknown = await listTodos(API, answer(status, undefined, raw)).catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ApiError);
    expect(failureText(error)).toBe(`The API sent an answer the page doesn't understand (HTTP ${String(status)}).`);
  });

  it("shows a fixed text for anything that isn't an ApiError", () => {
    expect(failureText(new Error("secret stack"))).toBe("Something went wrong.");
  });
});
