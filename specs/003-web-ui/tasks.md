# Tasks 003 — Web UI

Spec: `spec.md` · Plan: `plan.md` · Created: 2026-12-14

Format: `- [ ] T### [P] description (AC-xx)`. `[P]` = can run in parallel with other `[P]` tasks in the same group.
Each group leaves the project building with its tests passing. A bug fix's test comes first and fails.

## Group 1 — Client and settings
- [x] T001 [P] `src/api.ts`: types, parsers that refuse bodies outside the contract, `listTodos`, `createTodo`, `setDone`, `deleteTodo`, `ApiError` with code and field; tests with hostile bodies and fast-check (AC-06, AC-07)
- [x] T002 Contract-examples test: every response in `contract/examples/` parsed by the client, every request the client sends matched to its example (AC-07)
- [x] T003 [P] Default `VITE_API_URL` `http://127.0.0.1:8080`; dev and preview on `localhost:5173` and `localhost:4173`; settings test against the backend's `DefaultAllowedOrigins` (AC-10)
- [x] T004 [P] `check:dist`: `connect-src` is exactly one http(s) origin; tests (AC-09)

## Group 2 — The page
- [x] T005 `App`: load with loading, empty and failed states and Retry; the list in the API's order, done items struck through (AC-01, AC-06)
- [x] T006 Add form: Enter and the button, clear and refocus, errors tied to the field, text kept (AC-02, AC-03)
- [x] T007 Toggle and delete: `PATCH` and `DELETE`, the answered state, per-item errors, 404 on delete removes (AC-04, AC-05)
- [x] T008 Component tests for every state and action, hostile titles and messages shown as text (AC-01 to AC-06)

## Group 3 — Browser checks
- [x] T009 Playwright starts the backend (`TODO_SERVER` or `go run`) on `127.0.0.1:8080` with `ALLOWED_ORIGINS` the preview origin; keyboard-only add, complete, delete at 360, 768 and 1280 px with axe before and after (AC-02, AC-08)
- [x] T010 [P] Stubbed-API checks: unreachable, refused title, answer outside the contract, with axe; CSP header and `connect-src` (AC-06, AC-08, AC-09, AC-10)
- [x] T011 CI: `actions/setup-go`, build the backend, `VITE_API_URL` `http://127.0.0.1:8080` in the frontend job (AC-08)

## Group 4 — Docs and finish
- [x] T012 [P] `frontend/README.md`, `docs/testing/README.md`, `docs/threat-model.md` (AC-11)
- [x] T013 [P] D-012 in `product/decisions.md`; AC-08 and the Phase 2 gate say the browser checks use the real backend (AC-08)
- [x] T014 `npm run check`, `npm run e2e`, the common checks and the manual dev-server check locally; tick the roadmap (AC-01 to AC-11)
- [x] T015 CI green (AC-01 to AC-11)

## Traceability

| AC | Tasks |
| --- | --- |
| AC-01 | T005, T008, T014, T015 |
| AC-02 | T006, T008, T009, T014, T015 |
| AC-03 | T006, T008, T014, T015 |
| AC-04 | T007, T008, T014, T015 |
| AC-05 | T007, T008, T014, T015 |
| AC-06 | T001, T005, T008, T010, T014, T015 |
| AC-07 | T001, T002, T014, T015 |
| AC-08 | T009, T010, T011, T013, T014, T015 |
| AC-09 | T004, T010, T014, T015 |
| AC-10 | T003, T010, T014, T015 |
| AC-11 | T012 |
