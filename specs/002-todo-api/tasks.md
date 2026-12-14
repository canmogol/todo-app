# Tasks 002 — To Do API

Spec: `spec.md` · Plan: `plan.md` · Created: 2026-12-14

Format: `- [ ] T### [P] description (AC-xx)`. `[P]` = can run in parallel with other `[P]` tasks in the same group.
Each group leaves the project building with its tests passing. A bug fix's test comes first and fails.

## Group 1 — Settings and store
- [x] T001 [P] `internal/config`: `HOST` (default `127.0.0.1`), `MAX_TITLE_LENGTH`, `MAX_BODY_BYTES`, `MAX_TODOS`, `ALLOWED_ORIGINS` with defaults and ranges; `MAX_NAME_LENGTH` goes; tests for defaults, both range ends and refused values (AC-09, AC-15, AC-16)
- [x] T002 [P] `internal/store`: `Store` interface, `Memory` with counter IDs; tests for order, errors and concurrent use under `-race` (AC-10)

## Group 2 — Handlers
- [x] T003 Routes, `route` type for 405 with `Allow`, 404 catch-all and clean-path check, the error shape; `/api/hello` goes (AC-01, AC-04, AC-05, AC-06, AC-08)
- [x] T004 Body reading and decoding: media type, size limit, one JSON object, unknown fields, title and done validation, the item limit (AC-02, AC-03, AC-07)
- [x] T005 CORS wrapper for `ALLOWED_ORIGINS` and preflights (AC-16)
- [x] T006 HTTP tests through `httptest` for every route and error (AC-01 to AC-08, AC-16)
- [x] T007 `FuzzCreateTodo` with seeds; `FuzzGreeting` goes (AC-13)
- [x] T008 `cmd/server` wires the store, limits and origins; listens on `HOST:PORT` (AC-15)
- [x] T009 Architecture rules: `store.NewMemory` only in `cmd/server`; `internal/store` imports no HTTP or JSON; a test that each rule catches a violation (AC-11)

## Group 3 — Contract
- [x] T010 `contract/openapi.yaml`, `contract/examples/*.json`, `contract/README.md` (AC-12)
- [x] T011 Contract test: replay every example over a loopback server; OpenAPI and examples name the same operations (AC-12)

## Group 4 — Docs and finish
- [x] T012 [P] `backend/README.md`, `docs/testing/README.md`, `docs/threat-model.md`, `product/plan.md`, `product/tech-stack.md` (AC-14)
- [x] T013 [P] Answers in specs 002, 003 and 004; D-003 to D-011 in `product/decisions.md` (AC-14)
- [x] T014 `backend/check.sh`, a fuzz run and the common checks locally; tick the roadmap (AC-01 to AC-16)
- [ ] T015 CI green (AC-01 to AC-16)

## Traceability

| AC | Tasks |
| --- | --- |
| AC-01 | T003, T006, T014, T015 |
| AC-02 | T004, T006, T014, T015 |
| AC-03 | T004, T006, T014, T015 |
| AC-04 | T003, T006, T014, T015 |
| AC-05 | T003, T006, T014, T015 |
| AC-06 | T003, T006, T014, T015 |
| AC-07 | T004, T006, T014, T015 |
| AC-08 | T003, T006, T014, T015 |
| AC-09 | T001, T014, T015 |
| AC-10 | T002, T014, T015 |
| AC-11 | T009, T014, T015 |
| AC-12 | T010, T011, T014, T015 |
| AC-13 | T007, T014, T015 |
| AC-14 | T012, T013 |
| AC-15 | T001, T008, T014, T015 |
| AC-16 | T001, T005, T006, T014, T015 |
