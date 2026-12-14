# Spec 005 — Hardening

Status: Done · Phase: P4 · Created: 2026-12-14

## Summary

Phase 4: the list survives a restart, the three parts are checked together, and every limit is reviewed. The backend
keeps the to-dos in one JSON data file behind the existing `store.Store` interface, written atomically on every
change, mode 0600, never through a symbolic link, one server at a time. A new CI job, `e2e`, builds the backend, the
CLI and the page from one commit and drives all three on one list across a restart of the backend. The limits review
adds write and idle timeouts, a test for each limit through the real server, and a `Host` allow-list against DNS
rebinding, which the threat model had left for this phase. Settings that are set but empty are refused. CI's
required checks gain `frontend` and `e2e`; Dependabot holds TypeScript below 6.1. The fixes from the templates' spec
007 that fit this app come along (listed below).

## Roadmap items

- To-dos survive a restart: a file-backed store behind the same interface (US-4.2)
- An end-to-end check: the backend, the built page and the CLI together, in CI
- Limits reviewed: request size, list size, title length, timeouts; each with a test

## User stories

| ID | Story | From |
| --- | --- | --- |
| US-4.2 | As a user, I want my to-dos kept when the server restarts, so that I don't lose them. | `product/user-stories.md` |
| US-4.1 | As a contributor, I want every part checked in CI, so that a mistake is found by a tool. | `product/user-stories.md` |
| US-4.3 | As a contributor, I want the web UI, CLI and API checked against one contract, so that they can't drift apart. | `product/user-stories.md` |

## New settings

| Variable | Default | Range |
| --- | --- | --- |
| `DATA_FILE` | `$XDG_DATA_HOME/todo/todos.json`, else `$HOME/.local/share/todo/todos.json` | An absolute path, or `none` (memory only) |
| `ALLOWED_HOSTS` | `localhost`, `127.0.0.1`, `::1`, plus `HOST` unless it is `0.0.0.0` or `::` | 1–16 host names or IP addresses, no ports; `*`, `0.0.0.0` and `::` refused |
| `WRITE_TIMEOUT_SECONDS` | 10 | 1–300 |
| `IDLE_TIMEOUT_SECONDS` | 60 | 1–3600 |

Every setting, old and new, that is set but empty stops the server at start (it used to mean the default).

## Acceptance criteria

| ID | Criterion |
| --- | --- |
| AC-01 | Given `DATA_FILE` (default under `XDG_DATA_HOME` or `HOME`), when the server creates, completes and deletes to-dos and is restarted, then the new server lists the same to-dos and the next ID follows the highest ever given; `DATA_FILE=none` keeps them in memory; proven by `TestTheListSurvivesARestart`, `TestOpenStore` and `TestDataFile`. |
| AC-02 | Given a change, when it is saved, then the whole file is replaced through a temporary file, `fsync`, `rename` and a folder `fsync`; when saving fails, the API answers 500 `internal`, the list and the file stay as they were and no ID is used up; proven by `TestAFailedSaveKeepsTheOldFile`, `TestAFailedSaveIs500AndChangesNothing`, `TestSavedStore` and `TestALeftoverTemporaryFileIsIgnored`. |
| AC-03 | Given a data file that is a symbolic link (or whose lock file is), not a regular file, readable or writable by others, held by another server, larger than the limits allow, or whose content isn't a version-1 list the API's limits and title rule allow with distinct IDs up to `last`, then the server stops at start with a message and leaves the file as it is; a new file is 0600 in a folder created 0700; proven by `TestUnsafeFilesAreRefused`, `TestASecondServerIsRefused`, `TestBadContentIsRefusedAndKept`, `TestNewSavedRefusesABadState` and `FuzzDecode`. |
| AC-04 | Given the settings, then `DATA_FILE`, `ALLOWED_HOSTS`, `WRITE_TIMEOUT_SECONDS` and `IDLE_TIMEOUT_SECONDS` have the defaults and ranges above, a value outside them stops the server, and any setting set but empty stops it with a message naming it; proven by `internal/config` tests. |
| AC-05 | Given the limits review, then each limit has a test through a real server: body size (413), title length (400), list size (409 at `MAX_TODOS`, which also bounds a list answer and the data file), headers (431 past 16 KiB), a slow request, a slow answer and an idle connection cut off by the read, write and idle timeouts; proven by `TestCreateRefusesBadBodies`, `TestCreateRefusesBadTitles`, `TestLimitReached` and `backend/cmd/server/main_test.go`. |
| AC-06 | Given a pull request, then the `e2e` job (`scripts/e2e.sh`) builds the backend, the CLI and the page from it and runs `frontend/system/system.spec.ts`: with default settings and `DATA_FILE` in a temporary folder, the CLI adds and the page shows it, the page adds and completes and the CLI lists it, the backend restarts on SIGTERM and both still show the list from a 0600 file, IDs go on, and a foreign `Host` gets 421; the job is in `.github/required-checks`. |
| AC-07 | Given a request whose `Host` names a host outside `ALLOWED_HOSTS` (with or without a port, any case), then on every path and method, preflights included, the answer is 421 `host_not_allowed` in the error shape with no CORS header and nothing changes; allowed hosts get their normal answer; the example `contract/examples/host-not-allowed.json` is replayed by the backend, the web UI's and the CLI's contract tests; proven by `TestHostHeader`, `TestAllowedHostsFollowHost` and the contract tests. |
| AC-08 | Given `.github/required-checks`, then it names `frontend` and `e2e`, and `scripts/check_required_checks.py` passes: it now reads `paths:` filters from the `pull_request` trigger only, so the frontend workflow's CodeQL `paths:` no longer hides its job (`test_check_required_checks.py`). |
| AC-09 | Given `.github/dependabot.yml`, then the `/frontend` npm entry ignores `typescript` `>=6.1.0`, with a comment that typescript-eslint's peer range is why and when to drop it; and the backend's composite action has its own `github-actions` entry; checked in the finish step. |
| AC-10 | Given `scripts/check_specs.py`, then it accepts the statuses `Draft`, `Ready`, `In progress` and `Done`, checks `Ready` like `Draft` and refuses any other status (`test_check_specs.py`); `AGENTS.md` and the spec template describe `Ready`. |
| AC-11 | Given `docs/threat-model.md`, `docs/testing/README.md`, `backend/README.md`, `product/` and `CONTRIBUTING.md`, then they name the data file, the `Host` check, the new settings and tests, and the threat model lists every entry point with its test (the Phase 4 gate); checked in the finish step. |

## Taken from the templates' spec 007

| Templates item | Taken | How, or why not |
| --- | --- | --- |
| 26 `Ready` status, unknown statuses refused | Yes | `scripts/check_specs.py` and its tests as the templates have them, `AGENTS.md`, `specs/000-template/spec.md` (AC-10) |
| The `check_required_checks.py` fix (paths filters from the `pull_request` trigger only) | Yes | The templates' script and tests (AC-08); without it `frontend` can't be required |
| 28 Settings from a lookup; set but empty refused | Yes, backend | `config.Load(os.LookupEnv)` (AC-04). The CLI's only setting, `TODO_API_URL`, falls back to the default when empty; left as it is |
| `backend-setup` composite action | Yes | Used by `backend`, `backend codeql`, `backend-nightly`, `frontend` and `e2e` |
| Dependabot TypeScript hold | Yes | AC-09 |
| 30, 36, 37 `combined/` contract replay, `e2e-frontend`, `e2e-cli` jobs | Pattern only | This app already replays the contract in every part (D-004) and runs the page (D-012) and the CLI (`smoke-backend.sh`) against the real backend; the new `e2e` job runs all three together instead of one job per pair. `backend/serve.sh` and `scripts/backend.py` are left out: one backend stack, built by `go build` |
| 24, 25, 31, 32, 35, 39 | Already here | The app is where these came from: JSON 404/405 and clean paths, archtest bans, CLI failed writes and usage, `connect-src` check |
| 38 `VITE_API_URL` not from `vars.` | Already here | The frontend job sets it to `http://127.0.0.1:8080` |
| 40 dev and preview on `127.0.0.1` | No | D-009 keeps `localhost` origins as the defaults; changing them is a decision of its own |
| 33, 34 CLI `Run` lookup, the CLI name in one place | No | `Run` already takes `getenv`; the name is `main.go`'s `const name` plus the scripts' `name=`. Low value for this spec |
| 41, 42 `click()` then `expect`, `SyntheticEvent`, `test-fetch.ts` | No | The app's tests already click then expect; its form and fetch stubs pass lint as they are |
| 29, `check_source_name.py`, `docs/inventory.md` | No | Templates-only |

## Out of scope

- Several users, authentication, encryption of the data file.
- A database or an append-only log (the whole file is rewritten; `MAX_TODOS` bounds it).
- The 500 `internal` answer in the contract examples: no example can make a healthy server fail a save. Clients show
  their off-contract message for it.
- Windows: the data file uses `flock` and `O_NOFOLLOW` (Linux and macOS).

## Dependencies and assumptions

- Specs 001 to 004 merged.
- Go's standard library only; no new dependency in any part.

## Open questions

Each has the recommended answer this spec implements; a lead confirms them with the user, and a different answer is a
follow-up change.

| # | Question | Recommended answer (implemented) | Options | Decision |
| --- | --- | --- | --- | --- |
| 1 | Where is the list kept by default? | `DATA_FILE`, default `$XDG_DATA_HOME/todo/todos.json`, else `$HOME/.local/share/todo/todos.json`; `none` keeps it in memory | Opt-in only (no file unless `DATA_FILE` is set); a file in the working folder; `os.UserConfigDir` (`~/Library/Application Support` on macOS) | D-013 (Proposed) |
| 2 | Which format? | One JSON object `{"version": 1, "last", "todos"}`, indented, rewritten whole through temp file, `fsync`, `rename`, folder `fsync` | JSON Lines append log; SQLite (a dependency, cgo or a large pure-Go module) | D-013 (Proposed) |
| 3 | How strict is the file check at start? | Refuse (never repair) a symbolic link, a non-regular file, a mode others can use, a locked file and any content the API wouldn't accept | Fix the mode with `chmod`; skip bad items with a warning; follow symbolic links | D-013 (Proposed) |
| 4 | IDs across restarts? | Never reused: the file keeps `last`, the highest ID given (extends D-005) | Restart from the highest ID in the list (an ID deleted last would come back) | D-013 (Proposed) |
| 5 | Which `Host` names does the API answer, and how does it refuse others? | `ALLOWED_HOSTS`, default `localhost`, `127.0.0.1`, `::1` plus `HOST` unless it is every interface; others get 421 `host_not_allowed` on every path | 400 or 403; no default for `HOST` beyond loopback; an `any` value (would turn the check off) | D-014 (Proposed) |
| 6 | New timeouts? | `WRITE_TIMEOUT_SECONDS` 10 (1–300), `IDLE_TIMEOUT_SECONDS` 60 (1–3600); the read timeout covers headers and body as before | Fixed values in code; a separate header timeout | D-015 (Proposed) |
| 7 | A setting that is set but empty? | Refused at start, as in the templates' spec 007 | Empty means the default (until now) | D-016 (Proposed) |
| 8 | The end-to-end check's shape? | One Playwright test (`frontend/system/`) that drives the built page and runs the CLI and backend binaries, with default settings, in a required `e2e` job | One job per pair as in the templates (`e2e-frontend`, `e2e-cli`); a shell script with `curl` and no browser | D-017 (Proposed) |
