# Plan 003 — Web UI

Spec: `spec.md` · Status: Accepted · Created: 2026-12-14

## Approach

- Replace the template's health page with the list. `App` loads `GET /api/todos` on mount and keeps one state:
  loading, failed (one message and a Retry button) or ready (the to-dos as the API answered them).
- `src/api.ts` is the whole client: hand-written types (`Todo`, `TodoList`, `ApiErrorBody`), a parser per answer
  that refuses anything outside the contract, and `listTodos`, `createTodo`, `setDone`, `deleteTodo`. Every failure
  becomes an `ApiError` with plain text: the API's `message` (with its `code` and `field`) for an answer in the error
  shape, a fixed text for no answer or an answer outside the contract. A body outside the contract is never shown.
- No optimistic updates (D-008): each change waits for the API, then the list takes the answered `Todo`. The checkbox
  is controlled by the API's `done`, so a failed `PATCH` leaves it where it was. A `DELETE` answered 404 removes the
  item too: it is gone either way.
- Errors sit next to what caused them: the add form's under the field (`aria-describedby`, `aria-invalid`), an
  item's under the item, tied to its checkbox and Delete button. Controls stay focusable while a request runs
  (`aria-disabled` and a busy guard, not `disabled`, so keyboard focus isn't lost).
- After an add, the field clears and takes focus again; after a delete, focus goes to the field.
- Settings (AC-10): `DEFAULT_API_URL` becomes `http://127.0.0.1:8080`; Vite's dev server is pinned to
  `localhost:5173` and preview to `localhost:4173` with `strictPort`, the two origins the backend allows by default.
- Browser checks (D-012): the main flow runs against the real backend, built from `backend/` and started by
  Playwright on `127.0.0.1:8080` with `ALLOWED_ORIGINS` the preview origin, so the page, CORS and the API are proven
  together. The error states (unreachable, a refused title, an answer outside the contract) and the CSP checks use
  `page.route` with bodies from `contract/examples/`.
- `check:dist` also checks that `connect-src` names exactly one http(s) origin (AC-09).

## Constitution check

| Article | Answer | Pass |
| --- | --- | --- |
| I Spec before code | Every task in `tasks.md` names an AC of this spec | Yes |
| II Docs are the truth | Follows D-008 and D-009; records D-012 (browser checks against the real backend) with a Q row, and amends AC-08 and the Phase 2 gate to say so | Yes |
| III Tests prove ACs | Each AC has a Vitest or Playwright test, or `check:dist` (AC-09), or the finish-step doc check (AC-11). Browser checks wait on page state, never on sleeps; the backend runs on loopback only | Yes |
| IV Tools find problems | The contract-examples test keeps the hand-written types honest; `check:dist` gains the `connect-src` rule; the settings test reads the backend's `DefaultAllowedOrigins` so the two can't drift | Yes |
| V Pinned supply chain | No new npm dependency. The frontend job adds `actions/setup-go`, pinned to the SHA `backend.yml` already uses | Yes |
| VI Security tested | The browser-to-API boundary (CORS, `connect-src`) and API text shown in the page are in `docs/threat-model.md` with their tests; hostile bodies are covered by component tests | Yes |
| VII Green PRs only | Reaches `master` through this spec's PR | Yes |
| VIII Checks not weakened | The health page's tests are replaced by the list's; the budget, CSP, lint and type rules stay as they are; `check:dist` gets one more rule | Yes |
| IX Credited to people | No attribution lines | Yes |

## Design

| Piece | Where |
| --- | --- |
| Types, parsers, client calls, `ApiError` | `frontend/src/api.ts` |
| The list page: load, add, toggle, delete, errors, Retry | `frontend/src/App.tsx`, `frontend/src/index.css` |
| API URL default | `frontend/src/config.ts`, `frontend/.env.example` |
| Dev and preview origins | `frontend/vite.config.ts` |
| Client and parser tests, hostile bodies | `frontend/src/api.test.ts` |
| Contract-examples test | `frontend/src/contract.test.ts` |
| Component tests | `frontend/src/App.test.tsx` |
| Settings test (default URL, CSP, origins against the backend's default) | `frontend/scripts/settings.test.ts` |
| `connect-src` rule | `frontend/scripts/check-dist.ts`, `check-dist.test.ts` |
| Browser checks against the backend | `frontend/e2e/todos.spec.ts` |
| Browser checks with a stubbed API, CSP | `frontend/e2e/errors.spec.ts`, `frontend/e2e/csp.spec.ts` |
| Playwright servers (preview and backend) | `frontend/playwright.config.ts` |
| CI: Go, the backend binary, the API URL | `.github/workflows/frontend.yml` |

## Checks

- [ ] `npm run check` (Prettier, ESLint at 0 warnings, `tsc -b`, Vitest, build, `check:dist`)
- [ ] `npm run e2e` locally, with the backend from `backend/`
- [ ] Common checks: script tests and the four `scripts/check_*.py`
- [ ] Manual: `npm run dev` against the backend with its default `ALLOWED_ORIGINS`; add, complete, delete
- [ ] CI green

## Risks

| Risk | Response |
| --- | --- |
| The browser checks share one backend, so tests see each other's items | Each test uses its own titles and finds its item by name; none assumes an empty list (that case is a component test) |
| Port 8080 or 4173 is taken on a developer's machine | `reuseExistingServer` locally, `strictPort` on preview; the README says how to change both |
| React and the page outgrow the 80 kB budget | No library beyond React; the build's sizes are in the job summary |
| A controlled checkbox shows the clicked state before the API answers | React restores a controlled input in the same event; the component test checks the state after a failed `PATCH` |
