# Plan 002 — To Do API

Spec: `spec.md` · Status: Done · Created: 2026-12-14

## Approach

- Replace the template's `GET /api/hello` with the to-do routes; keep `GET /health`.
- Keep the to-dos in `internal/store`: a `Store` interface and `Memory`, guarded by one mutex. `cmd/server` picks
  the implementation; the handlers see only the interface (the architecture test says so).
- Route with `http.ServeMux` patterns without methods, and pick the method in a small `route` type, so a wrong method
  is a 405 with `Allow` in the error shape and an unknown path a 404 in it, never Go's plain-text answers. A path
  that isn't in clean form is 404 too (ServeMux would answer a plain-text redirect).
- Decode bodies in two steps: read at most `MAX_BODY_BYTES` (`http.MaxBytesReader`), then decode one JSON object
  into `map[string]json.RawMessage`, refuse trailing data and unknown keys, and check each field by hand. The pure
  decoders (`parseCreate`, `parsePatch`) are what `FuzzCreateTodo` reaches through the handler.
- Settings in `internal/config`: `HOST` (default `127.0.0.1`), the three limits and `ALLOWED_ORIGINS`, each with a
  default and a range; out of range stops the server at start.
- CORS as a wrapper around the mux: an allowed `Origin` gets `Access-Control-Allow-Origin` (and `Expose-Headers:
  Location`); a preflight gets 204, with the methods, `Content-Type` and `Max-Age` only for an allowed origin.
- The contract in `contract/`: `openapi.yaml` by hand, examples as JSON step files (`contract/README.md`). The
  backend's contract test replays every step against the handler over a loopback HTTP server, and checks that the
  OpenAPI file and the examples name the same paths, methods and statuses. No new dependency (D-004).

## Constitution check

| Article | Answer | Pass |
| --- | --- | --- |
| I Spec before code | Every task in `tasks.md` names an AC of this spec | Yes |
| II Docs are the truth | Follows D-001; records D-003 to D-011 from the open questions of specs 002–004, with Q rows | Yes |
| III Tests prove ACs | Every AC has a Go test or the finish-step doc check (AC-14); tests use a fixed clock and no network beyond loopback | Yes |
| IV Tools find problems | The architecture test gains the store rules; the contract test checks OpenAPI against the examples; what isn't checked (OpenAPI schema validation) is under "Not done and why" | Yes |
| V Pinned supply chain | No new dependency, action or tool; standard library only | — |
| VI Security tested | New entry points (the to-do routes, CORS) and the localhost default are in `docs/threat-model.md` (T-04 to T-07) with their tests | Yes |
| VII Green PRs only | Reaches `master` through this spec's PR | Yes |
| VIII Checks not weakened | The template's `MAX_NAME_LENGTH` goes with `/api/hello`; three new limits replace it, none can be turned off. `FuzzGreeting` is replaced by `FuzzCreateTodo` | Yes |
| IX Credited to people | No attribution lines | Yes |

## Design

| Piece | Where |
| --- | --- |
| Settings, ranges | `backend/internal/config/config.go` |
| `Store`, `Memory` | `backend/internal/store/store.go` |
| Routes, error shape, CORS | `backend/internal/api/api.go` |
| Body reading, decoding, validation | `backend/internal/api/decode.go` |
| HTTP tests, `FuzzCreateTodo` | `backend/internal/api/api_test.go` |
| Contract test | `backend/internal/api/contract_test.go` |
| Contract | `contract/openapi.yaml`, `contract/examples/*.json`, `contract/README.md` |
| Architecture rules | `backend/internal/archtest/arch_test.go` |

## Checks

- [x] `backend/check.sh` (gofmt, go mod verify, go vet, staticcheck, build, `go test -race` with fuzz seeds)
- [x] `go test -run '^$' -fuzz '^FuzzCreateTodo$' -fuzztime 30s ./internal/api`
- [x] Common checks: script tests and the four `scripts/check_*.py`
- [x] Manual: the server on `127.0.0.1`, `curl` create, list, patch, unknown path; a bad `HOST` stops it
- [ ] CI green

## Risks

| Risk | Response |
| --- | --- |
| `encoding/json` replaces invalid UTF-8 in strings silently | The title's raw JSON bytes are checked with `utf8.Valid` before decoding |
| A future Go release changes `encoding/json`'s error texts | No error text is parsed: unknown keys are found by decoding into a map |
| The page calls `http://localhost:8080`, the server listens on `127.0.0.1` | Spec 003 AC-10 moves the page's default to `http://127.0.0.1:8080` |
| A hostile page on a rebinding host name reaches `127.0.0.1` | It can't read answers (CORS); a `Host` check is noted in the threat model for Phase 4 |
