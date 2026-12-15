# Changelog

<!-- last-commit: 095f8c80a09b0fb06ae4ac8085b98e9fdd781216 -->

<!-- One entry per merged spec, newest first:
## YYYY-MM-DD · NNN Title

- What changed for users, in one or two bullets.
- Decision: <title> (D-NNN, QNN).
-->

## 2026-12-14 · 005 Hardening

- To-dos survive a restart: the backend keeps them in one JSON data file (`DATA_FILE`, by default under
  `~/.local/share/todo/`; `none` keeps them in memory only), written atomically, mode 0600, and it refuses to start
  on an unsafe or invalid file.
- The API answers only the host names in `ALLOWED_HOSTS` (421 otherwise), has write and idle timeouts, and refuses a
  setting that is set but empty; one end-to-end check runs the backend, the page and the CLI together.
- Decision: The data file (D-013, Q20).
- Decision: The Host allow-list (D-014, Q21).
- Decision: Write and idle timeouts (D-015, Q22).
- Decision: Set but empty settings are refused (D-016, Q23).
- Decision: One end-to-end check (D-017, Q24).

## 2026-12-14 · 004 CLI commands

- The `todo` CLI adds, lists, completes, undoes and removes to-dos through the API, as text or `--json`.
- It refuses plain `http://` to a host that isn't loopback unless `--insecure` is given.
- Decision: The CLI's name and commands (D-010, Q14–Q17).
- Decision: No plain HTTP to a remote host (D-011, Q18).

## 2026-12-14 · 003 Web UI

- The page lists, adds, completes and deletes to-dos through the API and shows its errors next to what caused them.
- Its browser checks run against the real backend in CI.
- Decision: The web UI's client and updates (D-008, Q9–Q11).
- Decision: CORS for the dev and preview origins (D-009, Q12–Q13).
- Decision: Browser checks against the real backend (D-012, Q19).

## 2026-12-14 · 002 To Do API

- The backend creates, lists, completes and deletes to-dos as JSON under `/api/todos`, with validation, limits and
  one error shape; it listens on `127.0.0.1:8080` by default.
- One API contract that the backend, the web UI and the CLI are all tested against.
- Decision: The to-do API (D-003, Q2).
- Decision: The API contract (D-004, Q3).
- Decision: Opaque IDs (D-005, Q4).
- Decision: API limits (D-006, Q5–Q6).
- Decision: Loopback by default (D-007, Q7).

## 2026-12-14 · 001 Project setup

- The project starts from the spec-driven development templates: a Go backend, a React web UI and a Go CLI, each
  with its checks and CI.
- Decision: Start from the templates (D-001).
- Decision: Who merges (D-002, Q1).
