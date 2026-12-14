# To Do — Plan

How To Do is built: the architecture, the parts, how each phase is tested, and the top risks. Why each choice
was made is in `decisions.md`; what each feature does is in `../specs/`.

Last updated: 2026-12-14

## 1. Architecture in one page

- The **backend** owns the list. It serves a JSON HTTP API and keeps the to-dos in a store behind an interface:
  in memory, handing each change to one JSON data file (`DATA_FILE`) that keeps the list across restarts (spec 005).
- The **frontend** is a static page built by Vite. It calls the API across origins (CORS, D-009) at the URL set at
  build time (`VITE_API_URL`, default `http://127.0.0.1:8080`).
- The **CLI** is one binary. It calls the same API at a URL from a flag or the environment.
- The API contract is one file in the repository; the backend's tests and both clients' tests are checked against it.
- Single user: no accounts, no sign-in. The backend listens on `127.0.0.1:8080` by default (`HOST`, D-007) and
  answers CORS only for the origins in `ALLOWED_ORIGINS` (D-009), and only to requests whose `Host` is in
  `ALLOWED_HOSTS` (spec 005).

```text
browser ──HTTP/JSON──┐
                     ├──> backend (net/http) ──> store (interface: memory) ──> data file (JSON)
terminal (CLI) ──────┘
```

## 2. Parts

| Part | Stack | Folder | Owns |
| --- | --- | --- | --- |
| Backend | Go, `net/http` | `backend/` | The API, validation, the store |
| Frontend | TypeScript, React, Vite | `frontend/` | The page: showing and changing the list |
| CLI | Go, cobra | `cli/` | The commands: showing and changing the list from a terminal |

## 3. Contracts

| Contract | Between | Where it is defined | Checked by |
| --- | --- | --- | --- |
| HTTP API (to-dos, errors) | Backend, frontend, CLI | `contract/openapi.yaml` and `contract/examples/` (D-004) | `backend/internal/api/contract_test.go`; `frontend/src/contract.test.ts` (spec 003); the CLI's contract test (spec 004) |
| CLI commands, flags, exit codes | CLI and its users | `cli/README.md`, `cli/testdata/golden/` | `cli/main_test.go`, `cli/scripts/smoke.sh` |
| Settings (environment) | Backend and its operator | `backend/README.md` | `backend/internal/config/` tests |

## 4. Testing approach

The layers and where each runs are in `../docs/testing/README.md`. Every acceptance criterion has a test; every
security bug becomes a regression test.

| Phase | Tested by |
| --- | --- |
| 0 Setup | Each part's CI job and the common checks |
| 1 API | HTTP tests through `httptest`, the contract test, fuzzing of the request parser |
| 2 Web | Vitest on components and the client; Playwright against a stubbed API that follows the contract |
| 3 CLI | Unit tests, golden help, tests against an `httptest` server that follows the contract |
| 4 Hardening | The end-to-end check (`scripts/e2e.sh`, CI `e2e`): the built page, the CLI and the backend on one list across a restart; data file tests; server limit tests |

## 5. Top risks

| Risk | Mitigation |
| --- | --- |
| The clients drift from the API | One contract file, tested in every part (US-4.3) |
| The browser can't call the API (CORS, CSP `connect-src`) | Spec 002 answers CORS for `ALLOWED_ORIGINS` (default the Vite origins); spec 003 points the page and its CSP at `http://127.0.0.1:8080` |
| In-memory data is lost on restart | Spec 005: the data file, written atomically on every change |
| Every change rewrites the whole data file | Bounded by `MAX_TODOS` and `MAX_TITLE_LENGTH`; at the defaults a file is at most about 1 MB. A log or a database comes with a spec if the list outgrows it |
| The page outgrows the 80 kB JavaScript budget | No UI library; raise the budget only in a spec that says why |
