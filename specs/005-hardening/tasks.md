# Tasks 005 — Hardening

Spec: `spec.md` · Plan: `plan.md` · Created: 2026-12-14

Format: `- [ ] T### [P] description (AC-xx)`. `[P]` = can run in parallel with other `[P]` tasks in the same group.
Each group leaves the project building with its tests passing. A bug fix's test comes first and fails.

## Group 1 — Settings and store
- [x] T001 [P] `internal/config`: `os.LookupEnv`, set but empty refused; `DATA_FILE`, `ALLOWED_HOSTS`, `WRITE_TIMEOUT_SECONDS`, `IDLE_TIMEOUT_SECONDS` with defaults and ranges; `DefaultHost`, `DefaultPort`; tests (AC-04, AC-07)
- [x] T002 [P] `internal/store`: `State`, `NewSaved`, `ErrNotSaved`, `ValidTitle`; tests for saves, refused saves and bad starting states (AC-02, AC-03)

## Group 2 — The data file
- [x] T003 `internal/filestore`: `Open` (folder, lock, `O_NOFOLLOW`, mode and size checks, strict decode), `Save` (temp file, `fsync`, `rename`, folder `fsync`); tests and `FuzzDecode` (AC-01, AC-02, AC-03)
- [x] T004 `cmd/server`: `openStore`, `newServer` with every timeout, wait for shutdown; tests for the store choice and each timeout and the header limit (AC-01, AC-05)
- [x] T005 Architecture rules: `NewSaved` and `internal/filestore` only in `cmd/server`; `internal/store` imports no `os`; `internal/filestore` no HTTP; a test that each fires (AC-03)

## Group 3 — Host check and contract
- [x] T006 `internal/api`: `checkHost` before CORS, 421 `host_not_allowed`; 500 on `ErrNotSaved`; `TestHostHeader`, `TestAFailedSaveIs500AndChangesNothing` (AC-02, AC-07)
- [x] T007 Contract: `host-not-allowed.json`, `421` and the code in `openapi.yaml`, `Host` in the backend replay; the web UI's error codes; the frontend settings test reads `DefaultHost` and `DefaultPort` (AC-07)
- [x] T008 [P] Review the limits: body, title and list tests already through a real server; headers and timeouts added in T004 (AC-05)

## Group 4 — End to end and CI
- [x] T009 `scripts/e2e.sh`, `frontend/playwright.system.config.ts`, `frontend/system/system.spec.ts`; the frontend's browser checks and `cli/scripts/smoke-backend.sh` get their own `DATA_FILE` (AC-06)
- [x] T010 `.github/workflows/e2e.yml`, `.github/actions/backend-setup` in every backend workflow; `frontend` and `e2e` in `.github/required-checks` (AC-06, AC-08)
- [x] T011 [P] `scripts/check_required_checks.py` and `scripts/check_specs.py` from the templates, with their tests; `Ready` in `AGENTS.md` and the spec template (AC-08, AC-10)
- [x] T012 [P] `.github/dependabot.yml`: the TypeScript hold and the `backend-setup` entry (AC-09)

## Group 5 — Docs and finish
- [x] T013 [P] `backend/README.md`, `frontend/README.md`, `docs/testing/README.md`, `docs/threat-model.md`, `product/plan.md`, `product/tech-stack.md`, `CONTRIBUTING.md` (AC-11)
- [x] T014 [P] D-013 to D-017 (Accepted 2026-12-14) in `product/decisions.md`, with Q rows (AC-01, AC-04, AC-06, AC-07, AC-11)
- [x] T015 The local checks and the manual check in `plan.md`; tick the roadmap (AC-01 to AC-11)
- [x] T016 CI green (AC-01 to AC-11)

## Traceability

| AC | Tasks |
| --- | --- |
| AC-01 | T003, T004, T014, T015, T016 |
| AC-02 | T002, T003, T006, T015, T016 |
| AC-03 | T002, T003, T005, T015, T016 |
| AC-04 | T001, T014, T015, T016 |
| AC-05 | T004, T008, T015, T016 |
| AC-06 | T009, T010, T014, T015, T016 |
| AC-07 | T001, T006, T007, T014, T015, T016 |
| AC-08 | T010, T011, T015, T016 |
| AC-09 | T012, T015 |
| AC-10 | T011, T015, T016 |
| AC-11 | T013, T014, T015 |
