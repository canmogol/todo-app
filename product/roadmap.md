# To Do — Roadmap

Features in build order. Each phase ends with a gate it must pass before the next starts. Each item is covered by a
spec in `../specs/`; an item is ticked when that spec is finished. Why each choice was made is in `decisions.md`.

Last updated: 2026-12-14

---

## Phase 0 — Foundation (setup)

- [ ] The guards are on: `core.hooksPath` is `.githooks`, the agent hook is wired, branch protection on `master` requires pull requests and the CI checks
- [x] The mission, user stories and tech stack are written
- [x] Each part builds, tests and lints in CI (backend/go, frontend/react-vite, cli/go)

**Gate:** CI is green on `master`; a commit on `master` and an attribution line are refused by the hooks.

## Phase 1 — To Do API

- [x] The API creates, lists, completes and deletes to-dos as JSON, with validation and one error shape (US-1.1 to US-1.4)
- [x] One API contract file that the backend, the web UI and the CLI are tested against (US-4.3)

**Gate:** the contract test passes against the running backend; every endpoint's errors follow the error shape.

## Phase 2 — Web UI

- [x] The page lists, adds, completes and deletes to-dos through the API (US-2.1, US-2.2)

**Gate:** the browser checks drive every action against a stubbed API that follows the contract; no accessibility
violations.

## Phase 3 — CLI

- [ ] `add`, `list`, `done` and `rm` commands on the API, with text and `--json` output (US-3.1, US-3.2)

**Gate:** the CLI's tests pass against a local server that follows the contract; exit codes are documented and tested.

## Phase 4 — Hardening

- [ ] To-dos survive a restart: a file-backed store behind the same interface (US-4.2)
- [ ] An end-to-end check: the backend, the built page and the CLI together, in CI
- [ ] Limits reviewed: request size, list size, title length, timeouts; each with a test

**Gate:** the end-to-end check passes in CI; the threat model lists every entry point with its test.

## Later

- Several users and sign-in (needs a decision first).
- Due dates, tags and filters.
- A container image and a deployment guide.
