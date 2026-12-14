// The page's API client (spec 003). The types are written by hand from contract/openapi.yaml; src/contract.test.ts
// replays contract/examples/ through them, so a change to the contract shows up as a failing test (D-008).

/** A to-do as the API sends it. */
export interface Todo {
  id: string;
  title: string;
  done: boolean;
  createdAt: string;
}

/** The error codes of the contract's error shape. */
export const ERROR_CODES = [
  "invalid_json",
  "invalid_field",
  "unknown_field",
  "body_too_large",
  "unsupported_media_type",
  "not_found",
  "method_not_allowed",
  "limit_reached",
  "host_not_allowed",
] as const;

export type ErrorCode = (typeof ERROR_CODES)[number];

/** The inside of the contract's error shape, `{"error": {...}}`. */
export interface ErrorBody {
  code: ErrorCode;
  message: string;
  field?: string;
}

// Bounds the client keeps, wide enough for any setting the backend accepts (D-006).
const MAX_ID = 64;
const MAX_TITLE = 1000;
const MAX_MESSAGE = 500;
const MAX_FIELD = 64;
const MAX_TODOS = 100_000;
const RFC3339_UTC = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?Z$/;

/** Why a call failed: no answer, an answer outside the contract, or a refusal in the error shape. */
export type FailureKind = "unreachable" | "unexpected" | "refused";

/** A failure the page can show. The message is plain text, never HTML, and never a body outside the contract. */
export class ApiError extends Error {
  override name = "ApiError";
  readonly kind: FailureKind;
  readonly status: number | undefined;
  readonly code: ErrorCode | undefined;
  readonly field: string | undefined;

  constructor(message: string, kind: FailureKind, status?: number, body?: ErrorBody) {
    super(message);
    this.kind = kind;
    this.status = status;
    this.code = body?.code;
    this.field = body?.field;
  }
}

/** Thrown by the parsers: the body is not what the contract says. */
export class ContractError extends Error {
  override name = "ContractError";
}

type Json = Record<string, unknown>;

function object(value: unknown, keys: readonly string[], optional: readonly string[] = []): Json {
  if (typeof value !== "object" || value === null || Array.isArray(value)) {
    throw new ContractError("not a JSON object");
  }
  const record = value as Json;
  for (const key of Object.keys(record)) {
    if (!keys.includes(key) && !optional.includes(key)) throw new ContractError(`unknown key ${JSON.stringify(key)}`);
  }
  for (const key of keys) {
    if (!(key in record)) throw new ContractError(`no ${key}`);
  }
  return record;
}

function text(value: unknown, name: string, max: number): string {
  if (typeof value !== "string" || value.length === 0 || value.length > max) {
    throw new ContractError(`${name} is not a string of 1 to ${String(max)} characters`);
  }
  return value;
}

/** Checks one to-do. */
export function parseTodo(body: unknown): Todo {
  const o = object(body, ["id", "title", "done", "createdAt"]);
  const done = o["done"];
  if (typeof done !== "boolean") throw new ContractError("done is not a boolean");
  const createdAt = text(o["createdAt"], "createdAt", 40);
  if (!RFC3339_UTC.test(createdAt)) throw new ContractError("createdAt is not an RFC 3339 UTC time");
  return { id: text(o["id"], "id", MAX_ID), title: text(o["title"], "title", MAX_TITLE), done, createdAt };
}

/** Checks the body of GET /api/todos and returns its to-dos in the API's order. */
export function parseTodoList(body: unknown): Todo[] {
  const todos = object(body, ["todos"])["todos"];
  if (!Array.isArray(todos) || todos.length > MAX_TODOS) throw new ContractError("todos is not a list");
  return todos.map(parseTodo);
}

/** Checks a body in the error shape and returns what is inside `error`. */
export function parseErrorBody(body: unknown): ErrorBody {
  const e = object(object(body, ["error"])["error"], ["code", "message"], ["field"]);
  const code = e["code"];
  const known = ERROR_CODES.find((c) => c === code);
  if (known === undefined) throw new ContractError("code is not one of the contract's codes");
  const out: ErrorBody = { code: known, message: text(e["message"], "message", MAX_MESSAGE) };
  if ("field" in e) out.field = text(e["field"], "field", MAX_FIELD);
  return out;
}

export type FetchFn = typeof fetch;

interface Call<T> {
  method: "GET" | "POST" | "PATCH" | "DELETE";
  path: string;
  body?: Json;
  /** The one success status the contract gives this call. */
  status: number;
  parse: (body: unknown) => T;
}

async function call<T>(baseUrl: string, fetchFn: FetchFn, c: Call<T>, signal?: AbortSignal): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (c.body !== undefined) headers["Content-Type"] = "application/json";
  let response: Response;
  try {
    response = await fetchFn(`${baseUrl}${c.path}`, {
      method: c.method,
      headers,
      ...(c.body !== undefined ? { body: JSON.stringify(c.body) } : {}),
      ...(signal ? { signal } : {}),
    });
  } catch (e) {
    if (signal?.aborted === true) throw e;
    throw new ApiError(`Could not reach the API at ${baseUrl}.`, "unreachable");
  }
  const unexpected = new ApiError(
    `The API sent an answer the page doesn't understand (HTTP ${String(response.status)}).`,
    "unexpected",
    response.status,
  );
  let body: unknown;
  try {
    const raw = await response.text();
    body = raw === "" ? undefined : JSON.parse(raw);
  } catch {
    throw unexpected;
  }
  let refusal: ErrorBody;
  try {
    if (response.status === c.status) return c.parse(body);
    if (response.status < 400) throw new ContractError("a success status the contract doesn't give this call");
    refusal = parseErrorBody(body);
  } catch {
    throw unexpected;
  }
  throw new ApiError(refusal.message, "refused", response.status, refusal);
}

function noBody(body: unknown): undefined {
  if (body !== undefined) throw new ContractError("a body where the contract has none");
  return undefined;
}

function todoPath(id: string): string {
  return `/api/todos/${encodeURIComponent(id)}`;
}

/** GET /api/todos. */
export function listTodos(baseUrl: string, fetchFn: FetchFn = fetch, signal?: AbortSignal): Promise<Todo[]> {
  return call(baseUrl, fetchFn, { method: "GET", path: "/api/todos", status: 200, parse: parseTodoList }, signal);
}

/** POST /api/todos with the title as typed; the API trims and checks it. */
export function createTodo(baseUrl: string, title: string, fetchFn: FetchFn = fetch): Promise<Todo> {
  return call(baseUrl, fetchFn, { method: "POST", path: "/api/todos", body: { title }, status: 201, parse: parseTodo });
}

/** PATCH /api/todos/{id} with `{"done": done}`. */
export function setDone(baseUrl: string, id: string, done: boolean, fetchFn: FetchFn = fetch): Promise<Todo> {
  return call(baseUrl, fetchFn, { method: "PATCH", path: todoPath(id), body: { done }, status: 200, parse: parseTodo });
}

/** DELETE /api/todos/{id}. */
export function deleteTodo(baseUrl: string, id: string, fetchFn: FetchFn = fetch): Promise<void> {
  return call(baseUrl, fetchFn, { method: "DELETE", path: todoPath(id), status: 204, parse: noBody });
}

/** The text to show for any failure; only an ApiError's own message reaches the page. */
export function failureText(e: unknown): string {
  return e instanceof ApiError ? e.message : "Something went wrong.";
}
