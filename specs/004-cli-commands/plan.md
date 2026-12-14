# Plan 004 — CLI commands

Spec: `spec.md` · Status: In progress · Created: 2026-12-14

## Approach

- Rename the binary to `todo` (D-010) everywhere it is named: `main.go`, the scripts (`build.sh`, `check.sh`,
  `smoke.sh`, `package.sh`, `install.sh`, `release-check.sh`), the golden help files, `cli/README.md` and
  `cli/docs/releasing.md`. The Go module path (`to-do/cli`) stays: nothing outside `cli/` imports it.
- Drop the template's `hello` command, its golden file and `FuzzHelloJSON`.
- New package `cli/internal/client`: the only code that imports `net/http` or anything under `net/`. It holds:
  - `ParseBaseURL(raw, insecure)`: absolute `http`/`https`, a host, no user info, no query (`?` included), no fragment;
    `http://` only to `localhost`, `127.0.0.0/8` or `::1` unless `insecure` (D-011). A trailing `/` is dropped; a path
    prefix is kept (an API behind a reverse proxy). Its errors are usage errors.
  - `Client` with `List`, `Add`, `SetDone`, `Remove`: builds the request (`Content-Type: application/json` on bodies,
    the id path-escaped), sends it with an `http.Client` that has the timeout and follows no redirect
    (`CheckRedirect` returns `http.ErrUseLastResponse`), reads at most 1 MiB of the answer.
  - `ParseAnswer(op, status, body)`: the expected success status gives a checked value (`Todo` needs a non-empty
    `id` and `title`, a boolean `done`, an RFC 3339 `createdAt`; unknown fields are ignored); any other status with a
    body in the error shape (non-empty `code` and `message`) gives an `*APIError`; anything else gives an "answer
    outside the contract" error. Pure, so `FuzzParseAnswer` reaches it directly.
  - The request builder and `ParseAnswer` are what the contract test replays (AC-07).
- `cli/internal/cli` keeps the commands and output; it imports the client package but nothing under `net/`.
  - Global (persistent) flags: `--api-url`, `--insecure`, `--timeout` (a duration, 1 s to 60 s, default 5 s),
    `--json`; `TODO_API_URL` comes from a `getenv` function `Run` is given (`main.go` passes `os.Getenv`).
  - Text output escapes control, format and bidirectional characters in titles, ids and API messages (`‮`),
    so a hostile server can't move the cursor or reorder a terminal line (T-07 holds at the client too).
  - `--json` prints one line: the `Todo`, `{"todos": [...]}` or `{"removed": "<id>"}`.
  - Errors: a usage error prints the message and the command's usage to stderr, exit 2; an API error prints its
    `message`, exit 1; a transport error or an answer outside the contract prints one line naming the method and URL,
    exit 1. Nothing goes to stdout on an error.
- Architecture rule, narrowed (AC-08): `internal/cli/architecture_test.go` now walks every non-test Go file of the
  module. Everywhere: no `net` or `net/...` import except in `internal/client`; only `main.go` calls `os.Exit`. In
  `internal/cli` as before: no `os/exec`, `syscall`, `unsafe`, `log`. In `internal/client`: no `os/exec`, `os`,
  `syscall`, `unsafe`, `log` (it reads no environment and no files). A test feeds the checker a small bad file, so a
  broken rule shows.
- Smoke runs: `cli/scripts/smoke.sh BIN` (no server: help, version, exit 2 cases, exit 1 on an unreachable API) and
  `cli/scripts/smoke-backend.sh BIN`, which builds the backend from `backend/`, starts it on `127.0.0.1` on a free
  port with `MAX_TODOS=2`, and runs every command in text and JSON, a `not_found` and a `limit_reached` (exit 1).
  `check.sh` runs both; the CLI CI jobs' Go (from `cli/go.mod`) is the version `backend/go.mod` names (1.27.5).

## Constitution check

| Article | Answer | Pass |
| --- | --- | --- |
| I Spec before code | Every task in `tasks.md` names an AC of this spec | Yes |
| II Docs are the truth | Follows D-001, D-003 to D-007, D-010 and D-011; no new architectural answer (the architecture rule change is recorded here, as the spec asks) | Yes |
| III Tests prove ACs | Unit, `httptest`, contract, golden, fuzz-seed and binary tests per AC (Design); servers on loopback only; the backend smoke run uses a real server on `127.0.0.1` | Yes |
| IV Tools find problems | The architecture test covers the new package; `FuzzParseAnswer` joins the nightly job; gofmt, vet, staticcheck, govulncheck, `-race`, release-check stay | Yes |
| V Pinned supply chain | No new dependency, action or tool: `net/http` from the standard library | — |
| VI Security tested | Shell-to-CLI and CLI-to-API boundaries get rows in `docs/threat-model.md`: URL checks and plain-HTTP refusal (D-011), no redirects, timeout, answer size limit, escaped terminal output; each with its test | Yes |
| VII Green PRs only | Reaches `master` through this spec's PR | Yes |
| VIII Checks not weakened | The architecture rule lets one package (`internal/client`) use `net/http` and keeps every other rule, adding module-wide `net` and `os.Exit` rules; `FuzzHelloJSON` goes with `hello` and `FuzzParseAnswer` replaces it | Yes |
| IX Credited to people | No attribution lines | Yes |

## Design

| Piece | Where |
| --- | --- |
| Base URL checks, client, answer parsing | `cli/internal/client/client.go` |
| Client tests (URL rules, `httptest`, redirects, timeout, size), `FuzzParseAnswer` | `cli/internal/client/client_test.go` |
| Contract test (replays `contract/examples/`) | `cli/internal/client/contract_test.go` |
| Commands, flags, output, exit codes | `cli/internal/cli/cli.go` |
| Command tests against an `httptest` server, golden `list` output | `cli/internal/cli/cli_test.go`, `cli/internal/cli/testdata/` |
| Architecture rules | `cli/internal/cli/architecture_test.go` |
| Binary tests: golden help, version, exit codes | `cli/main_test.go`, `cli/testdata/golden/` |
| Smoke runs | `cli/scripts/smoke.sh`, `cli/scripts/smoke-backend.sh`, `cli/scripts/check.sh` |
| Renamed release pieces | `cli/scripts/{build,package,install,release-check}.sh`, `cli/docs/releasing.md` |
| Fuzzing | `cli/scripts/nightly.sh` |

## Checks

- [ ] `cli/scripts/check.sh` (tidy, verify, gofmt, vet, staticcheck, govulncheck, `go test -race`, reproducible build, both smoke runs)
- [ ] `cli/scripts/release-check.sh`
- [ ] `go test -run '^$' -fuzz '^FuzzParseAnswer$' -fuzztime 1m ./internal/client`
- [ ] Common checks: script tests and the four `scripts/check_*.py`
- [ ] Manual: the built `todo` against `go -C backend run ./cmd/server`, every command in text and JSON
- [ ] CI green

## Risks

| Risk | Response |
| --- | --- |
| A hostile or wrong server floods memory or the terminal | Answers capped at 1 MiB, headers at 64 KiB; text output escapes control and bidirectional characters |
| `--api-url` points at the wrong host and sends the list in clear text | `http://` only to loopback unless `--insecure` (D-011); no redirects followed |
| The smoke run's port is taken | `smoke-backend.sh` picks a random high port and retries a few times; it fails with the server's log otherwise |
| The contract grows a request the CLI can't classify | The contract test fails on any step it neither replays nor lists as not a CLI request (preflights, `/health`) |
