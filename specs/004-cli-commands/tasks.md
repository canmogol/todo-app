# Tasks 004 — CLI commands

Spec: `spec.md` · Plan: `plan.md` · Created: 2026-12-14

Format: `- [ ] T### [P] description (AC-xx)`. `[P]` = can run in parallel with other `[P]` tasks in the same group.
Each group leaves the project building with its tests passing. A bug fix's test comes first and fails.

## Group 1 — The API client
- [ ] T001 Tests for `ParseBaseURL`: every refused URL shape, and the loopback rule with and without `insecure`; then the code (AC-03)
- [ ] T002 Tests for `ParseAnswer` (every op, success, error shape, outside the contract) and `FuzzParseAnswer` with seeds; then the code (AC-04, AC-10)
- [ ] T003 Tests against an `httptest` server: each method's request, an unreachable server, a timeout, a redirect not followed, an oversized answer; then `Client` (AC-01, AC-05)
- [ ] T004 Contract test replaying `contract/examples/` against the request builder and `ParseAnswer` (AC-07)

## Group 2 — Commands
- [ ] T005 Command tests against an `httptest` server: each command's request, text and exit 0, `no to-dos`, escaped titles, golden `list` output; then `add`, `list`, `done`, `undo`, `rm` replacing `hello` (AC-01)
- [ ] T006 [P] `--json` tests that parse one line per command (AC-02)
- [ ] T007 [P] Flag and environment precedence tests (`--api-url`, `TODO_API_URL`, default), `--timeout` range, URL usage errors with no request made (AC-03)
- [ ] T008 [P] API error and transport error tests: message on stderr, nothing on stdout, exit 1 (AC-04, AC-05)
- [ ] T009 [P] Usage error tests: missing and extra arguments, empty title, unknown command and flag, usage on stderr, exit 2, no request (AC-06)
- [ ] T010 Architecture test over the module: `net` only in `internal/client`, `os.Exit` only in `main.go`, the old `internal/cli` rules, client rules, and a case that proves the checker catches a violation (AC-08)

## Group 3 — The binary and its scripts
- [ ] T011 Rename the binary to `todo` in `main.go`, the scripts, `cli/docs/releasing.md`; golden help for the root and each command; `main_test.go` exit codes and an unwritable stdout (AC-09)
- [ ] T012 `cli/scripts/smoke.sh` for the new commands (exit 0, 1 unreachable, 2) and `cli/scripts/smoke-backend.sh` against the backend built from `backend/`, run from `check.sh` (AC-06, AC-09)
- [ ] T013 `cli/scripts/nightly.sh` fuzzes `FuzzParseAnswer`; `release-check.sh` passes with the new name (AC-09, AC-10)

## Group 4 — Docs and checks
- [ ] T014 `cli/README.md` (commands, settings, exit codes), `docs/testing/README.md` rows, `docs/threat-model.md` rows for shell-to-CLI and CLI-to-API (AC-11)
- [ ] T015 Local checks: `cli/scripts/check.sh`, `release-check.sh`, fuzzing for 1 minute, the common checks, the manual run against the backend (AC-01 to AC-11)
- [ ] T016 CI green (AC-01 to AC-11)

## Traceability

| AC | Tasks |
| --- | --- |
| AC-01 | T003, T005, T015, T016 |
| AC-02 | T006, T015, T016 |
| AC-03 | T001, T007, T015, T016 |
| AC-04 | T002, T008, T015, T016 |
| AC-05 | T003, T008, T015, T016 |
| AC-06 | T009, T012, T015, T016 |
| AC-07 | T004, T015, T016 |
| AC-08 | T010, T015, T016 |
| AC-09 | T011, T012, T013, T015, T016 |
| AC-10 | T002, T013, T015, T016 |
| AC-11 | T014, T015, T016 |
