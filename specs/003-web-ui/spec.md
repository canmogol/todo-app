# Spec 003 — Web UI

Status: Draft · Phase: P2 · Created: 2026-12-14

<!-- Draft from the spec round. plan.md and tasks.md are stubs so scripts/check_specs.py passes; they are written in
the plan and tasks rounds (AGENTS.md, step 2). -->

## Summary

The page becomes the To Do list: it shows the to-dos from the API (spec 002), and adds, completes and deletes them.
Every change is sent to the API and the list shows what the API answered. Errors from the API's error shape are
shown as text next to what caused them. The backend learns which browser origins may call it (CORS), so the built
page can reach it. The template's health page goes.

## Roadmap items

- The page lists, adds, completes and deletes to-dos through the API (US-2.1, US-2.2)

## User stories

| ID | Story | From |
| --- | --- | --- |
| US-2.1 | As a user, I want to see my list in a browser, so that I can check it anywhere. | `product/user-stories.md` |
| US-2.2 | As a user, I want to add, complete and delete items in the page, so that I don't need another tool. | `product/user-stories.md` |
| US-4.3 | As a contributor, I want the web UI, CLI and API checked against one contract, so that they can't drift apart. | `product/user-stories.md` |

## Acceptance criteria

| ID | Criterion |
| --- | --- |
| AC-01 | Given the API returns to-dos, when the page loads, then it lists each title with its done state in the API's order; with none, it says the list is empty; while loading, it says so; proven by a Vitest component test. |
| AC-02 | Given the add form, when the user types a title and presses Enter or the Add button, then the page posts it, shows the new item, and clears and refocuses the field; proven by a component test and a browser check. |
| AC-03 | Given the API refuses a title (`invalid_field`, `limit_reached`), then the page shows the error's `message` as text tied to the field (`aria-describedby`) and keeps what the user typed; proven by a component test. |
| AC-04 | Given an item, when the user toggles its checkbox, then the page sends `PATCH` and shows the state the API answered; on failure the checkbox returns to its old state and the error is shown; proven by a component test. |
| AC-05 | Given an item, when the user presses its Delete button (accessible name "Delete <title>"), then the page sends `DELETE` and the item goes after the API answers; a 404 removes it too; proven by a component test. |
| AC-06 | Given the API is unreachable or answers something outside the contract, then the page shows one error message as text and a Retry button, and no stack trace or HTML from the answer; proven by component tests with hostile bodies. |
| AC-07 | Given the API client, when it gets each answer in the contract's examples (`contract/` from spec 002), then it parses every success into typed values and every error into the error shape, and refuses a body outside it; proven by a Vitest test that reads the examples. |
| AC-08 | Given the built page in Chromium at 360, 768 and 1280 px against a stubbed API that serves the contract's examples (`page.route`), when a test adds, completes and deletes an item with the keyboard only, then each step shows, and axe finds no violations before and after; proven by Playwright browser checks in CI. |
| AC-09 | Given the built page, then the CSP still has no `'unsafe-inline'`, `connect-src` is the API origin only, and the bundle stays within the 80 kB JavaScript and 5 kB CSS gzip budget; proven by `npm run check:dist` and the CSP browser check. |
| AC-10 | Given the backend setting `ALLOWED_ORIGINS`, when a browser request or preflight comes from a listed origin, then the backend answers with the CORS headers for the API's methods and `Content-Type`; from any other origin it adds no CORS header; proven by backend HTTP tests. |
| AC-11 | Given `docs/testing/README.md`, `docs/threat-model.md`, `frontend/README.md` and `backend/README.md`, then they name the new tests, the browser-to-API boundary with CORS, and the new setting; checked in the finish step. |

## Out of scope

- Editing titles, filters, sorting, drag and drop, offline use.
- Optimistic updates: the page shows what the API answered (see open questions).
- Firefox and WebKit in CI (manual check before a release, as `docs/testing/README.md` says).

## Dependencies and assumptions

- Spec 002: the API and its contract (`contract/`).
- No UI or state library: React only, to stay within the bundle budget.

## Open questions

1. **Typed client:** hand-written types checked by the contract-examples test (proposed: no new dependency), or
   types generated from `contract/openapi.yaml` (for example openapi-typescript, a dev dependency)?
2. **Updates:** wait for the API (proposed) or update optimistically and roll back on failure?
3. **`ALLOWED_ORIGINS` default:** `http://localhost:5173,http://localhost:4173` (Vite dev and preview, proposed) or
   empty (no browser access until configured)?
4. **Dev server:** CORS against the backend (proposed, the same path as production), or a Vite dev proxy for
   `/api`?
5. **Done items:** stay in place with a struck-through title (proposed), or move to a "Done" section?
