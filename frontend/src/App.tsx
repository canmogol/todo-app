import { useState } from "react";
import { ApiError, fetchHealth, type Health } from "./api.ts";

type State =
  { kind: "idle" } | { kind: "loading" } | { kind: "ok"; health: Health } | { kind: "error"; message: string };

export interface AppProps {
  apiUrl: string;
  fetchFn?: typeof fetch;
}

export function App({ apiUrl, fetchFn }: AppProps) {
  const [state, setState] = useState<State>({ kind: "idle" });

  async function check() {
    setState({ kind: "loading" });
    try {
      const health = await fetchHealth(apiUrl, fetchFn);
      setState({ kind: "ok", health });
    } catch (e) {
      setState({ kind: "error", message: e instanceof ApiError ? e.message : "Something went wrong." });
    }
  }

  return (
    <main>
      <h1>API status</h1>
      <p>
        API: <code>{apiUrl}</code>
      </p>
      <button type="button" onClick={() => void check()} disabled={state.kind === "loading"}>
        Check the API
      </button>
      <div role="status" aria-live="polite">
        {state.kind === "loading" && <p>Checking…</p>}
        {state.kind === "ok" && (
          <p>
            Status: <strong data-testid="health-status">{state.health.status}</strong>
          </p>
        )}
      </div>
      {state.kind === "error" && (
        <p role="alert" className="error">
          {state.message}
        </p>
      )}
    </main>
  );
}
