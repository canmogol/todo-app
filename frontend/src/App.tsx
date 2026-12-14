import { useEffect, useRef, useState, type SyntheticEvent } from "react";
import { ApiError, createTodo, deleteTodo, failureText, listTodos, setDone, type FetchFn, type Todo } from "./api.ts";

type Load = { kind: "loading" } | { kind: "failed"; message: string } | { kind: "ready"; todos: Todo[] };

/** Per-item request state: a request in flight, or the last one's error. */
type ItemState = Partial<Record<string, { busy?: boolean; error?: string }>>;

export interface AppProps {
  apiUrl: string;
  fetchFn?: FetchFn;
}

/** An id safe inside an HTML id and an aria-describedby list (no spaces), for any to-do id. */
function domId(prefix: string, id: string): string {
  return `${prefix}-${encodeURIComponent(id)}`;
}

/**
 * The To Do list. Every change waits for the API and then shows what it answered (D-008); errors are shown as text
 * next to what caused them.
 */
export function App({ apiUrl, fetchFn = fetch }: AppProps) {
  const [load, setLoad] = useState<Load>({ kind: "loading" });
  const [attempt, setAttempt] = useState(0);
  const [title, setTitle] = useState("");
  const [addError, setAddError] = useState<string | null>(null);
  const [adding, setAdding] = useState(false);
  const [items, setItems] = useState<ItemState>({});
  const titleRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    const controller = new AbortController();
    listTodos(apiUrl, fetchFn, controller.signal).then(
      (todos) => {
        if (!controller.signal.aborted) setLoad({ kind: "ready", todos });
      },
      (e: unknown) => {
        if (!controller.signal.aborted) setLoad({ kind: "failed", message: failureText(e) });
      },
    );
    return () => {
      controller.abort();
    };
  }, [apiUrl, fetchFn, attempt]);

  function retry() {
    setLoad({ kind: "loading" });
    setAttempt((n) => n + 1);
  }

  function updateTodos(change: (todos: Todo[]) => Todo[]) {
    setLoad((l) => (l.kind === "ready" ? { kind: "ready", todos: change(l.todos) } : l));
  }

  function setItem(id: string, state: { busy?: boolean; error?: string }) {
    setItems((all) => ({ ...all, [id]: state }));
  }

  async function add(event: SyntheticEvent<HTMLFormElement>) {
    event.preventDefault();
    if (adding) return;
    setAdding(true);
    try {
      const todo = await createTodo(apiUrl, title, fetchFn);
      updateTodos((todos) => [...todos, todo]);
      setTitle("");
      setAddError(null);
    } catch (e) {
      setAddError(failureText(e));
    } finally {
      setAdding(false);
      titleRef.current?.focus();
    }
  }

  async function toggle(todo: Todo) {
    if (items[todo.id]?.busy === true) return;
    setItem(todo.id, { busy: true });
    try {
      const answered = await setDone(apiUrl, todo.id, !todo.done, fetchFn);
      updateTodos((todos) => todos.map((t) => (t.id === answered.id ? answered : t)));
      setItem(todo.id, {});
    } catch (e) {
      setItem(todo.id, { error: failureText(e) });
    }
  }

  async function remove(todo: Todo) {
    if (items[todo.id]?.busy === true) return;
    setItem(todo.id, { busy: true });
    try {
      await deleteTodo(apiUrl, todo.id, fetchFn);
    } catch (e) {
      // A 404 means it is gone already: the page shows that, as it would after a delete.
      if (!(e instanceof ApiError && e.code === "not_found")) {
        setItem(todo.id, { error: failureText(e) });
        return;
      }
    }
    updateTodos((todos) => todos.filter((t) => t.id !== todo.id));
    setItems((all) => {
      const rest = { ...all };
      // eslint-disable-next-line @typescript-eslint/no-dynamic-delete -- the per-item map is keyed by to-do id
      delete rest[todo.id];
      return rest;
    });
    titleRef.current?.focus();
  }

  return (
    <main>
      <h1>To Do</h1>
      {load.kind === "loading" && <p role="status">Loading the list…</p>}
      {load.kind === "failed" && (
        <div className="failed">
          <p role="alert" className="error">
            {load.message}
          </p>
          <button type="button" onClick={retry}>
            Retry
          </button>
        </div>
      )}
      {load.kind === "ready" && (
        <>
          <form className="add" onSubmit={(e) => void add(e)} noValidate>
            <label htmlFor="new-title">New to-do</label>
            <div className="add-row">
              <input
                id="new-title"
                ref={titleRef}
                value={title}
                autoComplete="off"
                aria-invalid={addError !== null}
                aria-describedby={addError !== null ? "new-title-error" : undefined}
                onChange={(e) => {
                  setTitle(e.target.value);
                }}
              />
              <button type="submit" aria-disabled={adding}>
                Add
              </button>
            </div>
            {addError !== null && (
              <p id="new-title-error" role="alert" className="error">
                {addError}
              </p>
            )}
          </form>
          {load.todos.length === 0 ? (
            <p className="empty">The list is empty.</p>
          ) : (
            <ul className="todos" aria-label="To-dos">
              {load.todos.map((todo) => {
                const state = items[todo.id] ?? {};
                const box = domId("todo", todo.id);
                const errorId = domId("todo-error", todo.id);
                const describedBy = state.error !== undefined ? errorId : undefined;
                return (
                  <li key={todo.id} aria-busy={state.busy === true}>
                    <input
                      type="checkbox"
                      id={box}
                      checked={todo.done}
                      aria-disabled={state.busy === true}
                      aria-describedby={describedBy}
                      onChange={() => void toggle(todo)}
                    />
                    <label htmlFor={box} className={todo.done ? "title done" : "title"}>
                      {todo.done ? <s>{todo.title}</s> : todo.title}
                    </label>
                    <button
                      type="button"
                      aria-label={`Delete ${todo.title}`}
                      aria-disabled={state.busy === true}
                      aria-describedby={describedBy}
                      onClick={() => void remove(todo)}
                    >
                      Delete
                    </button>
                    {state.error !== undefined && (
                      <p id={errorId} role="alert" className="error item-error">
                        {state.error}
                      </p>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </>
      )}
    </main>
  );
}
