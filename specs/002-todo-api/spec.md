# Spec 002 — To Do API

Status: Draft · Phase: P1 · Created: 2026-12-14

<!-- Draft from the spec round. plan.md and tasks.md are stubs so scripts/check_specs.py passes; they are written in
the plan and tasks rounds (AGENTS.md, step 2). -->

## Summary

The backend's first real feature: create, list, complete and delete to-dos as JSON over HTTP. The to-dos live in
memory behind a `Store` interface, so Phase 4 can add a file-backed store without touching the handlers. Every
request is validated, every error has one JSON shape, and every limit comes from the settings. The API is written
down once, in a contract the web UI (spec 003) and the CLI (spec 004) are tested against. The template's
`GET /api/hello` sample goes; `GET /health` stays.

## Roadmap items

- The API creates, lists, completes and deletes to-dos as JSON, with validation and one error shape (US-1.1 to US-1.4)
- One API contract file that the backend, the web UI and the CLI are tested against (US-4.3)

## User stories

| ID | Story | From |
| --- | --- | --- |
| US-1.1 | As a user, I want to create a to-do with a title, so that I don't forget it. | `product/user-stories.md` |
| US-1.2 | As a user, I want to list my to-dos, so that I see what is left. | `product/user-stories.md` |
| US-1.3 | As a user, I want to mark a to-do done, so that I see my progress. | `product/user-stories.md` |
| US-1.4 | As a user, I want to delete a to-do, so that the list holds only what matters. | `product/user-stories.md` |
| US-4.3 | As a contributor, I want the web UI, CLI and API checked against one contract, so that they can't drift apart. | `product/user-stories.md` |

## The API (proposed)

| Method and path | Body | Success | Errors |
| --- | --- | --- | --- |
| `GET /api/todos` | — | 200, `{"todos": [Todo, ...]}` in creation order | — |
| `POST /api/todos` | `{"title": "..."}` | 201, the new `Todo`, `Location: /api/todos/{id}` | 400, 413, 415, 409 (limit) |
| `PATCH /api/todos/{id}` | `{"done": true}` or `{"done": false}` | 200, the changed `Todo` | 400, 404, 413, 415 |
| `DELETE /api/todos/{id}` | — | 204, no body | 404 |
| `GET /health` | — | 200, `{"status": "ok"}` (unchanged) | — |

- `Todo` is `{"id": "<string>", "title": "<string>", "done": <bool>, "createdAt": "<RFC 3339 UTC>"}`. Clients treat
  `id` as opaque.
- Every error is `{"error": {"code": "<snake_case>", "message": "<text for a person>"}}`, plus `"field"` when one
  input field is at fault. Codes: `invalid_json`, `invalid_field`, `unknown_field`, `body_too_large`,
  `unsupported_media_type`, `not_found`, `method_not_allowed`, `limit_reached`.
- A title is trimmed, then must be valid UTF-8, 1 to `MAX_TITLE_LENGTH` characters, with no control characters.

## Acceptance criteria

| ID | Criterion |
| --- | --- |
| AC-01 | Given a valid title, when a client sends `POST /api/todos`, then the answer is 201 with a `Todo` (new `id`, the trimmed title, `done: false`, `createdAt`) and a `Location` header; proven by an HTTP test through `httptest`. |
| AC-02 | Given an empty, blank, too long, non-UTF-8 or control-character title, when it is posted, then the answer is 400 with code `invalid_field` and `field: "title"`, and nothing is stored; proven by a table test. |
| AC-03 | Given a body that is not JSON, holds an unknown field, has trailing data, is larger than `MAX_BODY_BYTES`, or lacks `Content-Type: application/json`, then the answer is 400 `invalid_json`, 400 `unknown_field`, 400 `invalid_json`, 413 `body_too_large` or 415 `unsupported_media_type`; proven by a table test. |
| AC-04 | Given to-dos created in some order, when a client sends `GET /api/todos`, then it gets all of them in creation order, and `{"todos": []}` when there are none; proven by an HTTP test. |
| AC-05 | Given a to-do, when a client sends `PATCH /api/todos/{id}` with `{"done": true}` (or `false`), then the answer is 200 with the changed `Todo` and a later list shows it; an unknown `id` is 404 `not_found`; proven by an HTTP test. |
| AC-06 | Given a to-do, when a client sends `DELETE /api/todos/{id}`, then the answer is 204 and a later list doesn't have it; an unknown `id` is 404 `not_found`; proven by an HTTP test. |
| AC-07 | Given `MAX_TODOS` items, when one more is posted, then the answer is 409 `limit_reached`; proven by an HTTP test with a small limit. |
| AC-08 | Given an unknown path under `/api/` or a wrong method, then the answer is 404 `not_found` or 405 `method_not_allowed` with an `Allow` header, in the error shape, never Go's plain-text default; proven by an HTTP test. |
| AC-09 | Given the settings `MAX_TITLE_LENGTH`, `MAX_BODY_BYTES` and `MAX_TODOS`, then each has a default and a range, and a value outside it stops the server at start with a message; proven by `internal/config` tests. |
| AC-10 | Given the `Store` interface and its in-memory implementation, when many goroutines create, change, list and delete at once, then `go test -race` finds no race and every created item is listed exactly once until deleted; proven by a store test. |
| AC-11 | Given the architecture test, then the handlers reach to-dos only through the `Store` interface and the store package imports no `net/http`; proven by `internal/archtest`. |
| AC-12 | Given the contract (`contract/`), when the backend's contract test replays every example request in it against the handler, then each answer matches the example's status, headers named in it and JSON body (with `id` and `createdAt` matched by shape); proven by the contract test in the `backend` CI job. |
| AC-13 | Given any bytes as a `POST /api/todos` body, then the handler answers one of the documented statuses with a body in the error shape or a `Todo`, and never panics; proven by a `FuzzCreateTodo` fuzz test (seeds on every PR, fuzzing nightly). |
| AC-14 | Given `docs/testing/README.md`, `docs/threat-model.md`, `backend/README.md` and `product/plan.md`, then they name the new tests, the network entry points with their limits, the settings and the contract's place; checked in the finish step. |

## Out of scope

- The web UI (spec 003) and the CLI commands (spec 004), and CORS for the browser (spec 003).
- Keeping to-dos across a restart (Phase 4).
- Editing a title, ordering, filtering, paging, several users, authentication.

## Dependencies and assumptions

- Spec 001 (the project and its CI).
- Go's standard library only for the server (D-001: `net/http`, no framework).

## Open questions

1. **Complete:** `PATCH /api/todos/{id}` with `{"done": bool}` (proposed; also allows undo), or
   `POST /api/todos/{id}/complete` (complete only)?
2. **Contract form:** (a) an OpenAPI 3.1 file `contract/openapi.yaml` plus example request and response pairs in
   `contract/examples/`, where the examples are the executable part every part replays (proposed: no new
   dependency); (b) OpenAPI validated in Go by a library (for example kin-openapi) and in the web UI by generated
   types; (c) examples only, no OpenAPI.
3. **IDs:** opaque strings from a counter (proposed: readable, deterministic in tests) or random (UUID-like)?
4. **Limits' defaults:** `MAX_TITLE_LENGTH` 200 (1–1000), `MAX_BODY_BYTES` 4096 (256–65536), `MAX_TODOS` 1000
   (1–100000)?
5. **Listen address:** keep `:8080` (every interface, as the template does) or default to `127.0.0.1:8080` with a
   `HOST` setting, since there is no authentication?
6. **Status for the item limit:** 409 `limit_reached` (proposed) or 507?
7. **Module path:** keep `backend` or rename it to `github.com/canmogol/todo-app/backend`?
