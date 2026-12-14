# Plan 005 — Hardening

Spec: `spec.md` · Status: Done · Created: 2026-12-14

## Approach

- Keep `store.Memory` as the one implementation of the list. `store.NewSaved(max, now, state, save)` starts it from a
  saved `State` (`Last`, `Items`) and calls `save` with the new state under the lock before a change counts; a failed
  save returns `ErrNotSaved` and leaves the state as it was. The store still knows nothing of JSON or files.
- `internal/filestore` owns the file: `Open` makes the folder (0700), takes `todos.json.lock` with `flock`, opens the
  file with `O_NOFOLLOW|O_NONBLOCK`, checks it is a regular file with no group or other bits, reads at most the bytes
  the limits allow and decodes it strictly; a missing file is written empty at once, so an unwritable folder stops the
  server at start. `Save` writes a temporary file in the same folder, `fsync`, `rename`, folder `fsync`.
- The title rule moves from `internal/api` to `store.ValidTitle`, so the API and the file check the same rule.
- `cmd/server`: `openStore` picks memory (`DATA_FILE=none`) or the file; `newServer` sets every timeout and the header
  limit from the settings; `run` waits for `Shutdown` to finish before it lets the file go.
- `internal/config` reads through `os.LookupEnv`: set but empty is refused. New: `DATA_FILE`, `ALLOWED_HOSTS`,
  `WRITE_TIMEOUT_SECONDS`, `IDLE_TIMEOUT_SECONDS`; `DefaultHost` and `DefaultPort` as constants the frontend's settings
  test reads.
- `internal/api`: `checkHost` wraps everything (before CORS) and answers 421 `host_not_allowed` for a `Host` outside
  the list, compared without the port, in lower case, IP addresses in canonical form, zones refused.
- The contract gains `host-not-allowed.json`, `421` under `GET /api/todos` and the code in the error enum; the backend
  replay sends a `Host` header as `req.Host`; the web UI's client knows the code.
- End to end: `scripts/e2e.sh` builds the three parts; `frontend/playwright.system.config.ts` serves only the page
  (`vite preview`, default origin); `frontend/system/system.spec.ts` starts, stops and restarts the backend binary and
  runs the CLI binary with `child_process`. A new `e2e` workflow runs it; `.github/actions/backend-setup` installs Go
  for every workflow that builds the backend.
- From the templates' spec 007: `check_specs.py` (`Ready`), `check_required_checks.py` (paths filters from the
  `pull_request` trigger only) with their tests, `backend-setup`, the Dependabot TypeScript hold.

## Constitution check

| Article | Answer | Pass |
| --- | --- | --- |
| I Spec before code | Every task in `tasks.md` names an AC of this spec | Yes |
| II Docs are the truth | Follows D-003 to D-012; D-013 to D-017 record the open questions' recommended answers, Accepted by the user 2026-12-14, for the user to confirm; D-005 is extended (IDs never reused across restarts), not changed | Yes |
| III Tests prove ACs | Every AC has a Go, Python or Playwright test, or the finish-step doc check (AC-09, AC-11). Timeout tests wait at most 400 ms, with the reason on the line | Yes |
| IV Tools find problems | Architecture rules for `internal/filestore` and `NewSaved`; the `e2e` job is required; a browser test of rebinding itself and macOS runs are under "Not done and why" | Yes |
| V Pinned supply chain | No new dependency. The new workflow uses actions already pinned in the repository (checkout, setup-node, cache, upload-artifact, setup-go through `backend-setup`) | Yes |
| VI Security tested | New boundary (backend to data file) and threats T-11 to T-15 in `docs/threat-model.md`, each with its tests; the `Host` check closes the DNS rebinding gap the model listed as out of scope | Yes |
| VII Green PRs only | Reaches `master` through this spec's PR | Yes |
| VIII Checks not weakened | No limit removed; new limits have ranges and can't be turned off (`ALLOWED_HOSTS` refuses `*` and `0.0.0.0`). `check_required_checks.py` now ignores a step's `paths:` (a CodeQL config), which was never a trigger filter; a `pull_request` paths filter still fails it | Yes |
| IX Credited to people | No attribution lines | Yes |

## Design

| Piece | Where |
| --- | --- |
| Settings | `backend/internal/config/config.go` |
| `State`, `NewSaved`, `ErrNotSaved`, `ValidTitle` | `backend/internal/store/store.go` |
| The data file | `backend/internal/filestore/filestore.go` |
| Store choice, server limits, shutdown | `backend/cmd/server/main.go` |
| `Host` check, 500 on a failed save | `backend/internal/api/api.go` |
| Architecture rules | `backend/internal/archtest/arch_test.go` |
| Contract | `contract/examples/host-not-allowed.json`, `contract/openapi.yaml`, `contract/README.md` |
| End-to-end check | `scripts/e2e.sh`, `frontend/playwright.system.config.ts`, `frontend/system/system.spec.ts`, `.github/workflows/e2e.yml` |
| CI plumbing | `.github/actions/backend-setup/`, `.github/required-checks`, `.github/dependabot.yml` |
| Spec checks | `scripts/check_specs.py`, `scripts/check_required_checks.py` and their tests |

## Checks

- [x] `backend/check.sh` (gofmt, go mod verify, go vet, staticcheck, build, `go test -race`)
- [x] `go test -run '^$' -fuzz '^FuzzDecode$' -fuzztime 20s ./internal/filestore` and `FuzzCreateTodo` for 20 s
- [x] `cli/scripts/check.sh` (the smoke run against the backend with a data file)
- [x] `npm run check` and `npm run e2e` in `frontend/` against the backend built from this branch
- [x] `scripts/e2e.sh`
- [x] Common checks: script tests, the four `scripts/check_*.py`, shellcheck, actionlint, ruff
- [x] Manual: the server with the default `DATA_FILE` under a scratch `HOME`; `curl` with `Host: rebind.example.invalid` is 421; a second server on the same file stops; `chmod 644` on the file stops the next start
- [x] CI green

## Risks

| Risk | Response |
| --- | --- |
| Rewriting the whole file on every change is slow for a long list | Bounded: `MAX_TODOS` (default 1000) and `MAX_TITLE_LENGTH` give at most about 1 MB at the defaults; at the top of both ranges a save is up to about 400 MB, which the ranges' docs warn of. A log or a database is a later spec |
| `fsync` on macOS doesn't flush the drive's cache (`F_FULLFSYNC`) | The rename keeps the file whole; a power cut on macOS may lose the last change. Noted, not handled |
| The folder `fsync` fails after the rename | The change is answered as not saved though the file has it; the next start shows it. Rare (the folder was just written to) |
| A proxy in front of the backend sends its own `Host` | Add that name to `ALLOWED_HOSTS`; the 421 message names the setting |
| A user who set `ALLOWED_ORIGINS=` (empty) to mean the default | Now refused at start with a message that says to unset it |
| Port 8080 or 4173 busy on a developer's machine | `scripts/e2e.sh` says they must be free; CI runners have them free |
