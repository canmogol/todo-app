# Tasks 001 — Project setup

Spec: `spec.md` · Plan: `plan.md` · Created: 2026-12-14

Format: `- [ ] T### [P] description (AC-xx)`. `[P]` = can run in parallel with other `[P]` tasks in the same group.
Each group leaves the project building with its tests passing. A bug fix's test comes first and fails.

## Group 1 — Generate
- [x] T001 Generate the project with `scripts/new-project.sh` and copy it in, keeping `LICENSE` (AC-01 to AC-04, AC-06)
- [x] T002 Merge the first `.gitignore`'s log and cache entries into the generated one; add the license to `README.md` (AC-06)

## Group 2 — Product docs
- [x] T003 [P] `product/mission.md` and `product/user-stories.md` for To Do (AC-05)
- [x] T004 [P] `product/roadmap.md` with phases setup, API, web, CLI, hardening; `product/tech-stack.md`, `product/plan.md` (AC-05)
- [x] T005 [P] First To Do rows in `docs/threat-model.md`, `SECURITY.md` filled, placeholder rows out of `docs/testing/README.md` (AC-05)

## Group 3 — Checks
- [x] T006 [P] Common checks and script tests locally (AC-01)
- [x] T007 [P] `backend/check.sh` locally (AC-02)
- [x] T008 [P] `npm ci`, `npm run check`, `npm run e2e` locally (AC-03)
- [x] T009 [P] `cli/scripts/check.sh`, `cli/scripts/release-check.sh` locally (AC-04)
- [x] T010 CodeQL's `js/bad-tag-filter` alert on `frontend/scripts/check-dist.ts`: regression tests for `</script\t\n bar>` end tags first (failing), then the fix (AC-03)
- [ ] T011 CI green (AC-01 to AC-04)

## Traceability

| AC | Tasks |
| --- | --- |
| AC-01 | T001, T006, T011 |
| AC-02 | T001, T007, T011 |
| AC-03 | T001, T008, T010, T011 |
| AC-04 | T001, T009, T011 |
| AC-05 | T003, T004, T005 |
| AC-06 | T001, T002 |
