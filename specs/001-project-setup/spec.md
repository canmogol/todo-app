# Spec 001 — Project setup

Status: Done · Phase: P0 · Created: 2026-12-14

## Summary

Start To Do from the spec-driven development templates: the common process core (spec flow, constitution, checks,
guards, CI) and three parts, `backend/` (Go, `net/http`), `frontend/` (React + Vite) and `cli/` (Go, cobra), each
with its sample app, checks and CI job. Write the product docs for this app: mission, user stories, roadmap, tech
stack and plan. No To Do feature yet; those come in specs 002 to 004.

## Roadmap items

- The mission, user stories and tech stack are written
- Each part builds, tests and lints in CI (backend/go, frontend/react-vite, cli/go)

The third Phase 0 item (guards on, branch protection) is not covered: branch protection is turned on by a developer,
never an agent (`AGENTS.md`, Branch protection), so it stays open until a developer runs `scripts/protect_branch.py`.

## User stories

| ID | Story | From |
| --- | --- | --- |
| US-4.1 | As a contributor, I want every part checked in CI, so that a mistake is found by a tool. | Project start, 2026-12-14 |

## Acceptance criteria

| ID | Criterion |
| --- | --- |
| AC-01 | Given the generated project, when CI runs on the pull request, then the `common` job passes: shellcheck, actionlint, ruff, the script tests, action pins, lockfiles, specs, required checks and attribution. |
| AC-02 | Given the backend, when the `backend` job runs `backend/check.sh`, then gofmt, `go mod verify`, `go vet`, staticcheck, the build and `go test -race` pass. |
| AC-03 | Given the frontend, when the `frontend` job runs, then format, lint, types, unit tests, the build, `check:dist` and the Playwright browser checks pass, and `frontend audit` passes. |
| AC-04 | Given the CLI, when the `cli` jobs run `cli/scripts/check.sh` and `cli/scripts/release-check.sh` on linux-amd64 and linux-arm64, then they pass and the `cli` summary job is green. |
| AC-05 | Given `product/`, then `mission.md`, `user-stories.md`, `roadmap.md` (phases setup, API, web, CLI, hardening), `tech-stack.md` and `plan.md` describe To Do with no `<...>` placeholder left, checked by `grep` in the finish step. |
| AC-06 | Given the repository's first commit, then `LICENSE` is kept unchanged and `README.md` and `.gitignore` are the generated ones, the `.gitignore` keeping the old file's log and cache entries. |

## Out of scope

- To Do features: the API (spec 002), the web UI (spec 003), the CLI commands (spec 004).
- Branch protection and code scanning settings on GitHub: a developer turns them on.
- Renaming the sample binary (`to-do`) or the backend module (`backend`): specs 004 and 002 decide.

## Dependencies and assumptions

- D-001 (start from the templates) and D-002 (`merge: agent`).
- The templates repository's `master` as of 2026-12-14.

## Open questions

None.
