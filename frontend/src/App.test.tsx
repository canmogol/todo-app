import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App.tsx";
import type { Todo } from "./api.ts";

const API = "https://api.example.invalid";
const at = "2026-12-14T09:00:00Z";

function todo(id: string, title: string, done = false): Todo {
  return { id, title, done, createdAt: at };
}

interface Answer {
  status: number;
  body?: unknown;
  raw?: string;
}

type Route = (body: unknown) => Answer | Promise<Answer>;

/**
 * A fetch that answers by "METHOD /path". Each route is a function of the JSON body the page sent; a missing route
 * fails the test. `calls` lists what the page sent, in order.
 */
function urlOf(input: RequestInfo | URL): string {
  return typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
}

function api(routes: Record<string, Route>) {
  const calls: { key: string; body: unknown }[] = [];
  const fetchFn = vi.fn<typeof fetch>(async (input, init) => {
    const key = `${init?.method ?? "GET"} ${new URL(urlOf(input)).pathname}`;
    const body: unknown = typeof init?.body === "string" ? JSON.parse(init.body) : undefined;
    calls.push({ key, body });
    const route = routes[key];
    if (route === undefined) throw new Error(`no route for ${key}`);
    const a = await route(body);
    const text = a.raw ?? (a.body === undefined ? null : JSON.stringify(a.body));
    return new Response(text, { status: a.status });
  });
  return { fetchFn, calls };
}

function list(...todos: Todo[]): Route {
  return () => ({ status: 200, body: { todos } });
}

/** A route that answers only when `release` is called, to see the page while it waits. */
function held(answer: Answer): { route: Route; release: () => void } {
  let release: () => void = () => undefined;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  return { route: () => gate.then(() => answer), release };
}

const invalidTitle = {
  error: {
    code: "invalid_field",
    message: "The title must be 1 to 200 characters of text, with no control characters.",
    field: "title",
  },
};
const notFound = { error: { code: "not_found", message: "There is no to-do with that id." } };

function items(): string[] {
  return within(screen.getByRole("list", { name: "To-dos" }))
    .getAllByRole("listitem")
    .map((li) => li.textContent);
}

describe("loading the list (AC-01)", () => {
  it("says it is loading, then lists the titles in the API's order with their done state", async () => {
    const answer = held({ status: 200, body: { todos: [todo("2", "Second", true), todo("1", "First")] } });
    render(<App apiUrl={API} fetchFn={api({ "GET /api/todos": answer.route }).fetchFn} />);
    expect(screen.getByRole("status")).toHaveTextContent("Loading the list…");
    answer.release();
    const second = await screen.findByRole("checkbox", { name: "Second" });
    expect(items()).toEqual(["SecondDelete", "FirstDelete"]);
    expect(second).toBeChecked();
    expect(screen.getByRole("checkbox", { name: "First" })).not.toBeChecked();
    expect(screen.queryByRole("status")).not.toBeInTheDocument();
  });

  it("strikes through done titles and leaves them in place", async () => {
    render(
      <App
        apiUrl={API}
        fetchFn={api({ "GET /api/todos": list(todo("1", "A"), todo("2", "B", true), todo("3", "C")) }).fetchFn}
      />,
    );
    const b = await screen.findByText("B");
    expect(b.tagName).toBe("S");
    expect(screen.getByText("A").tagName).not.toBe("S");
    expect(items()).toEqual(["ADelete", "BDelete", "CDelete"]);
  });

  it("says when the list is empty", async () => {
    render(<App apiUrl={API} fetchFn={api({ "GET /api/todos": list() }).fetchFn} />);
    expect(await screen.findByText("The list is empty.")).toBeInTheDocument();
    expect(screen.queryByRole("list")).not.toBeInTheDocument();
  });

  it("shows a hostile title as text, never as markup", async () => {
    const hostile = '<img src=x onerror="alert(1)"><script>alert(2)</script>';
    const { container } = render(
      <App apiUrl={API} fetchFn={api({ "GET /api/todos": list(todo("1", hostile)) }).fetchFn} />,
    );
    expect(await screen.findByText(hostile)).toBeInTheDocument();
    expect(container.querySelector("img, script")).toBeNull();
  });
});

describe("adding (AC-02, AC-03)", () => {
  it("posts the title on Enter, shows the new item, and clears and refocuses the field", async () => {
    const server = api({
      "GET /api/todos": list(todo("1", "First")),
      "POST /api/todos": () => ({ status: 201, body: todo("2", "Buy milk") }),
    });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    const field = await screen.findByLabelText("New to-do");
    await userEvent.type(field, "Buy milk{Enter}");
    expect(await screen.findByRole("checkbox", { name: "Buy milk" })).toBeInTheDocument();
    expect(items()).toEqual(["FirstDelete", "Buy milkDelete"]);
    expect(field).toHaveValue("");
    expect(field).toHaveFocus();
    expect(server.calls.at(-1)).toEqual({ key: "POST /api/todos", body: { title: "Buy milk" } });
  });

  it("posts on the Add button too, and shows the item only after the API answers", async () => {
    const answer = held({ status: 201, body: todo("1", "Call Ana") });
    const server = api({ "GET /api/todos": list(), "POST /api/todos": answer.route });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    await userEvent.type(await screen.findByLabelText("New to-do"), "Call Ana");
    await userEvent.click(screen.getByRole("button", { name: "Add" }));
    expect(screen.queryByRole("checkbox", { name: "Call Ana" })).not.toBeInTheDocument();
    answer.release();
    expect(await screen.findByRole("checkbox", { name: "Call Ana" })).toBeInTheDocument();
    expect(screen.getByLabelText("New to-do")).toHaveFocus();
  });

  it.each([
    ["invalid_field", 400, invalidTitle],
    ["limit_reached", 409, { error: { code: "limit_reached", message: "The list is full (1000 to-dos)." } }],
  ])("shows %s as text tied to the field and keeps what was typed", async (_code, status, body) => {
    const server = api({ "GET /api/todos": list(), "POST /api/todos": () => ({ status, body }) });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    const field = await screen.findByLabelText("New to-do");
    await userEvent.type(field, "  {Enter}");
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent(body.error.message);
    expect(field).toHaveAttribute("aria-describedby", alert.id);
    expect(field).toHaveAccessibleDescription(body.error.message);
    expect(field).toHaveAttribute("aria-invalid", "true");
    expect(field).toHaveValue("  ");
    expect(screen.getByText("The list is empty.")).toBeInTheDocument();
  });

  it("clears the error after a later add succeeds", async () => {
    let first = true;
    const server = api({
      "GET /api/todos": list(),
      "POST /api/todos": () => {
        const a = first ? { status: 400, body: invalidTitle } : { status: 201, body: todo("1", "ok") };
        first = false;
        return a;
      },
    });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    const field = await screen.findByLabelText("New to-do");
    await userEvent.type(field, "{Enter}");
    await screen.findByRole("alert");
    await userEvent.type(field, "ok{Enter}");
    await screen.findByRole("checkbox", { name: "ok" });
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(field).toHaveAttribute("aria-invalid", "false");
    expect(field).not.toHaveAttribute("aria-describedby");
  });
});

describe("completing (AC-04)", () => {
  it("sends PATCH and shows the state the API answered", async () => {
    const answer = held({ status: 200, body: todo("1", "Walk", true) });
    const server = api({ "GET /api/todos": list(todo("1", "Walk")), "PATCH /api/todos/1": answer.route });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    const box = await screen.findByRole("checkbox", { name: "Walk" });
    await userEvent.click(box);
    expect(server.calls.at(-1)).toEqual({ key: "PATCH /api/todos/1", body: { done: true } });
    expect(box).not.toBeChecked();
    answer.release();
    await waitFor(() => {
      expect(screen.getByRole("checkbox", { name: "Walk" })).toBeChecked();
    });
    expect(screen.getByText("Walk").tagName).toBe("S");
  });

  it("undoes a done item with done false", async () => {
    const server = api({
      "GET /api/todos": list(todo("1", "Walk", true)),
      "PATCH /api/todos/1": () => ({ status: 200, body: todo("1", "Walk", false) }),
    });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    await userEvent.click(await screen.findByRole("checkbox", { name: "Walk" }));
    await waitFor(() => {
      expect(screen.getByRole("checkbox", { name: "Walk" })).not.toBeChecked();
    });
    expect(server.calls.at(-1)?.body).toEqual({ done: false });
  });

  it("on failure keeps the old state and shows the error tied to the item", async () => {
    const server = api({
      "GET /api/todos": list(todo("1", "Walk")),
      "PATCH /api/todos/1": () => ({ status: 404, body: notFound }),
    });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    const box = await screen.findByRole("checkbox", { name: "Walk" });
    await userEvent.click(box);
    expect(await screen.findByRole("alert")).toHaveTextContent("There is no to-do with that id.");
    expect(box).not.toBeChecked();
    expect(box).toHaveAccessibleDescription("There is no to-do with that id.");
  });

  it("sends one request while one is in flight", async () => {
    const answer = held({ status: 200, body: todo("1", "Walk", true) });
    const server = api({ "GET /api/todos": list(todo("1", "Walk")), "PATCH /api/todos/1": answer.route });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    const box = await screen.findByRole("checkbox", { name: "Walk" });
    await userEvent.click(box);
    await userEvent.click(box);
    expect(box).toHaveAttribute("aria-disabled", "true");
    answer.release();
    await waitFor(() => {
      expect(box).toBeChecked();
    });
    expect(server.calls.filter((c) => c.key.startsWith("PATCH"))).toHaveLength(1);
  });
});

describe("deleting (AC-05)", () => {
  it("sends DELETE from the button named after the title; the item goes after the API answers", async () => {
    const answer = held({ status: 204 });
    const server = api({
      "GET /api/todos": list(todo("1", "Old"), todo("2", "Keep")),
      "DELETE /api/todos/1": answer.route,
    });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    await userEvent.click(await screen.findByRole("button", { name: "Delete Old" }));
    expect(server.calls.at(-1)?.key).toBe("DELETE /api/todos/1");
    expect(screen.getByRole("checkbox", { name: "Old" })).toBeInTheDocument();
    answer.release();
    await waitFor(() => {
      expect(screen.queryByRole("checkbox", { name: "Old" })).not.toBeInTheDocument();
    });
    expect(items()).toEqual(["KeepDelete"]);
    expect(screen.getByLabelText("New to-do")).toHaveFocus();
  });

  it("removes the item on 404 too", async () => {
    const server = api({
      "GET /api/todos": list(todo("1", "Gone")),
      "DELETE /api/todos/1": () => ({ status: 404, body: notFound }),
    });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    await userEvent.click(await screen.findByRole("button", { name: "Delete Gone" }));
    expect(await screen.findByText("The list is empty.")).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("keeps the item and shows the error on any other failure", async () => {
    const server = api({
      "GET /api/todos": list(todo("1", "Stay")),
      "DELETE /api/todos/1": () => ({ status: 500, raw: "<h1>Internal Server Error</h1>" }),
    });
    render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    const button = await screen.findByRole("button", { name: "Delete Stay" });
    await userEvent.click(button);
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "The API sent an answer the page doesn't understand (HTTP 500).",
    );
    expect(button).toHaveAccessibleDescription("The API sent an answer the page doesn't understand (HTTP 500).");
    expect(screen.getByRole("checkbox", { name: "Stay" })).toBeInTheDocument();
  });
});

describe("failures (AC-06)", () => {
  it("shows one message and Retry when the API can't be reached, and loads on Retry", async () => {
    let up = false;
    const fetchFn = vi.fn<typeof fetch>(() =>
      up
        ? Promise.resolve(new Response(JSON.stringify({ todos: [todo("1", "Back")] }), { status: 200 }))
        : Promise.reject(new TypeError("Failed to fetch")),
    );
    render(<App apiUrl={API} fetchFn={fetchFn} />);
    expect(await screen.findByRole("alert")).toHaveTextContent(`Could not reach the API at ${API}.`);
    expect(screen.getAllByRole("alert")).toHaveLength(1);
    up = true;
    await userEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(await screen.findByRole("checkbox", { name: "Back" })).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  const hostile: [string, Answer][] = [
    ["an HTML error page", { status: 500, raw: "<html><script>alert(1)</script><pre>goroutine 1 [running]:</pre>" }],
    ["markup in a message outside the codes", { status: 500, body: { error: { code: "x", message: "<b>boom</b>" } } }],
    ["a stack trace", { status: 500, body: { error: { code: "not_found", message: "x", stack: "at main.go:12" } } }],
    ["a list that isn't one", { status: 200, body: { todos: "<img src=x onerror=alert(1)>" } }],
    ["not JSON", { status: 200, raw: "<?xml version='1.0'?><todos/>" }],
  ];
  it.each(hostile)("shows a fixed message for %s, and none of the body", async (_name, answer) => {
    const { container } = render(<App apiUrl={API} fetchFn={api({ "GET /api/todos": () => answer }).fetchFn} />);
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent(
      `The API sent an answer the page doesn't understand (HTTP ${String(answer.status)}).`,
    );
    expect(container.textContent).not.toMatch(/script|goroutine|main\.go|boom|img|xml/);
    expect(container.querySelector("img, script, b, pre")).toBeNull();
    expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
  });

  it("shows a hostile refusal message as text", async () => {
    const message = "<img src=x onerror=alert(1)>";
    const server = api({
      "GET /api/todos": list(),
      "POST /api/todos": () => ({ status: 400, body: { error: { code: "invalid_field", message, field: "title" } } }),
    });
    const { container } = render(<App apiUrl={API} fetchFn={server.fetchFn} />);
    await userEvent.type(await screen.findByLabelText("New to-do"), "x{Enter}");
    expect(await screen.findByRole("alert")).toHaveTextContent(message);
    expect(container.querySelector("img")).toBeNull();
  });
});
