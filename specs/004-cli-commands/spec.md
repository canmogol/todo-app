# Spec 004 — CLI commands

Status: Ready · Phase: P3 · Created: 2026-12-14

<!-- Ready: the spec round is done and its questions are answered (D-010, D-011). plan.md and tasks.md are still
stubs; the plan and tasks rounds (AGENTS.md, step 2) write them. -->

## Summary

The CLI manages the list from a terminal: `add`, `list`, `done`, `undo` and `rm` call the API from spec 002 and print
text or, with `--json`, one JSON document. The API URL comes from a flag or the environment. The HTTP calls live in
one package the architecture test allows to reach the network; the commands stay free of it. The binary is named
`todo`, and the release archives and `install.sh` follow. Plain `http://` is refused for a host that isn't loopback
unless `--insecure` is given. The template's `hello` sample command goes.

## Roadmap items

- `add`, `list`, `done` and `rm` commands on the API, with text and `--json` output (US-3.1, US-3.2)

## User stories

| ID | Story | From |
| --- | --- | --- |
| US-3.1 | As a user, I want `add`, `list`, `done` and `rm` commands, so that I can manage my list without leaving the terminal. | `product/user-stories.md` |
| US-3.2 | As a user, I want to point the CLI at my API, so that it works with the server I run. | `product/user-stories.md` |
| US-4.3 | As a contributor, I want the web UI, CLI and API checked against one contract, so that they can't drift apart. | `product/user-stories.md` |

## Commands

| Command | Does | Prints (text) |
| --- | --- | --- |
| `todo add <title>...` | `POST /api/todos` with the words joined by spaces | `added <id>: <title>` |
| `todo list` | `GET /api/todos` | One line per item: `[ ] <id>  <title>` or `[x] <id>  <title>`; `no to-dos` when empty |
| `todo done <id>` | `PATCH /api/todos/{id}` with `{"done": true}` | `done <id>: <title>` |
| `todo undo <id>` | `PATCH /api/todos/{id}` with `{"done": false}` | `open <id>: <title>` |
| `todo rm <id>` | `DELETE /api/todos/{id}` | `removed <id>` |

Global flags: `--api-url URL` (else `TODO_API_URL`, else `http://127.0.0.1:8080`), `--insecure` (allow `http://` to
a host that isn't loopback), `--timeout` (default 5 s, 1–60 s), `--json`, `--version`, `--help`.

`list` prints the API's `id` as it is; `done`, `undo` and `rm` take that `id`.

## Acceptance criteria

| ID | Criterion |
| --- | --- |
| AC-01 | Given a server, when the user runs each command in the table, then the CLI sends the request the table names and prints the text the table names, exit code 0; proven by tests against an `httptest` server. |
| AC-02 | Given `--json`, then each command prints exactly one line of JSON: the API's `Todo`, `{"todos": [...]}`, or `{"removed": "<id>"}`; proven by tests that parse the output. |
| AC-03 | Given the URL settings, when `--api-url` is given it wins over `TODO_API_URL`, which wins over the default; a URL that isn't absolute http(s), or has credentials, a query or a fragment, is a usage error (exit 2) before any request; `http://` to a host other than `localhost`, `127.0.0.0/8` or `::1` is a usage error (exit 2) unless `--insecure` is given; proven by unit tests. |
| AC-04 | Given the API answers an error in the contract's shape (`invalid_field`, `not_found`, `limit_reached`, any code), then the CLI prints its `message` to stderr and exits 1, with nothing on stdout; proven by tests against an `httptest` server. |
| AC-05 | Given the API is unreachable, slower than `--timeout`, redirects, or answers outside the contract, then the CLI prints one line to stderr naming the URL and exits 1, and follows no redirect; proven by tests. |
| AC-06 | Given a missing argument, an extra argument, an unknown command or flag, or an empty title, then the CLI prints usage help to stderr and exits 2 without a request; proven by unit tests and `cli/scripts/smoke.sh`. |
| AC-07 | Given the contract's examples (`contract/` from spec 002), when the CLI's contract test serves each example answer from an `httptest` server, then the CLI's client parses every one, and each request it sends matches the example's method, path and body; proven by the contract test in the `cli` jobs. |
| AC-08 | Given the architecture test, then only the API client package imports `net/http` or `net`, and `internal/cli` still imports no `os/exec`, `net`, `syscall`, `unsafe` or `log` and never calls `os.Exit`; proven by `cli/internal/cli/architecture_test.go` and a new rule for the client package. |
| AC-09 | Given the built binary, named `todo` in the build, the release archives and `install.sh`, then `--help` and each command's help match `cli/testdata/golden/`, `--version` matches `VERSION`, and the smoke run checks exit codes 0, 1 (unreachable API) and 2; proven by `cli/main_test.go`, `cli/scripts/smoke.sh` and `cli/scripts/release-check.sh`. |
| AC-10 | Given any bytes as an API answer body, then the client returns a value or an error and never panics; proven by a `FuzzParseAnswer` fuzz test (seeds on every PR, fuzzing nightly). |
| AC-11 | Given `docs/testing/README.md`, `docs/threat-model.md` and `cli/README.md`, then they name the new tests, the shell-to-CLI and CLI-to-API boundaries, the settings and the exit codes; checked in the finish step. |

## Out of scope

- A config file, profiles, shell completion, colour output, an interactive mode.
- Editing titles; filtering `list` (a later spec).
- Retries: a failed request is reported once.

## Dependencies and assumptions

- Spec 002: the API and its contract (`contract/`).
- cobra for commands and flags (D-001); Go's `net/http` client for requests, no new dependency.

## Open questions

None. The answers (2026-12-14):

| # | Question | Answer | Decision |
| --- | --- | --- | --- |
| 1 | Binary name | `todo`; the release archives and `install.sh` follow | D-010 |
| 2 | `undo` | In this spec | D-010 |
| 3 | Exit code for an API refusal | 1 for every API error | D-010 |
| 4 | IDs in `list` | The API's `id` as it is | D-010 |
| 5 | Plain `http://` to a non-loopback host | Refused (exit 2) unless `--insecure` is given | D-011 |
