# To Do — Decisions

Decision log. Each entry records what was decided, why, and what was rejected.
Status values: **Accepted** (settled), **Proposed** (recommended, not yet confirmed), **Open** (needs an answer before
the related work starts).

Last updated: 2026-12-14

---

## Decision index

| ID | Decision | Status |
| --- | --- | --- |
| D-001 | Start from the spec-driven development templates: the common process core plus backend/go, frontend/react-vite, cli/go | Accepted |
| D-002 | Who merges a green pull request is the `merge:` setting in `AGENTS.md`; it starts as `agent` | Accepted |
| D-003 | The to-do API: JSON routes under `/api/todos`, `PATCH` with `{"done": bool}` to complete and undo, one error shape | Accepted |
| D-004 | The API contract is `contract/openapi.yaml` (OpenAPI 3.1) plus example pairs in `contract/examples/` that every part replays | Accepted |
| D-005 | To-do IDs are opaque strings from a counter | Accepted |
| D-006 | API limits: title 200 characters, body 4096 bytes, 1000 to-dos, each in a range; a full list is 409 `limit_reached` | Accepted |
| D-007 | The backend listens on `127.0.0.1:8080` by default, with a `HOST` setting; no authentication yet | Accepted |
| D-008 | The web UI: hand-written client types checked by the contract examples, no optimistic updates, done items stay in place | Accepted |
| D-009 | Browser access is CORS for `ALLOWED_ORIGINS` (default the Vite dev and preview origins), in development too; no Vite proxy | Accepted |
| D-010 | The CLI binary is `todo`, with `undo`; every API error exits 1; `list` shows the API's IDs | Accepted |
| D-011 | The CLI refuses plain `http://` to a host that isn't loopback unless `--insecure` is given | Accepted |
| D-012 | The web UI's browser checks run against the real backend built in CI; a stubbed API only for the error states | Accepted |
| D-013 | The list is kept in one JSON data file (`DATA_FILE`, default under the XDG data folder), rewritten atomically, refused unless it is the user's own; IDs never reused across restarts | Accepted |
| D-014 | The API answers only requests whose `Host` is in `ALLOWED_HOSTS` (default the loopback names plus `HOST`); others get 421 `host_not_allowed` | Accepted |
| D-015 | Write and idle timeouts are settings: `WRITE_TIMEOUT_SECONDS` 10 (1–300), `IDLE_TIMEOUT_SECONDS` 60 (1–3600) | Accepted |
| D-016 | A backend setting that is set but empty stops the server at start | Accepted |
| D-017 | The end-to-end check is one Playwright test that drives the built page and runs the CLI and backend binaries with their defaults, in a required `e2e` job | Accepted |

---

## D-001 — Start from the spec-driven development templates

**Decision.** The repository starts from the templates' `common/` core (spec flow, constitution, checks, guards) and
the parts backend/go, frontend/react-vite, cli/go.

**Why.** The process, checks and guards exist before the first line of code, so every feature goes through them.

**Rejected.** Writing the process later; a process kept outside the repository.

**Source.** Project start, 2026-12-14.

## D-002 — Who merges green pull requests: `merge: agent`

**Decision.** `AGENTS.md`'s `merge:` setting says who merges; it starts as `agent`.

- `agent`: the agent that wrote the spec merges its pull request with a merge commit (`gh pr merge --merge`) when
  every CI check passes, GitHub reports it `MERGEABLE` against the current default branch, its tasks are ticked and
  any PR it depends on is merged. Other open PRs get the default branch merged in only when they conflict.
- `person`: the agent stops when the PR is ready and says so; a person merges. The agent hook refuses `gh pr merge`.

Either way: never `--admin`, never a push to the default branch.

**Why.** With `agent`, a green PR doesn't wait in a queue for a person; the finished spec's docs say what changed, so
they can be read after the merge. `person` is there for projects where a person must see each change first.

**Rejected.** Merging with a failing check; squash or rebase merges; merging master into every PR after each merge (it
re-runs CI for nothing).

**Source.** Project start, 2026-12-14. To switch, change the `merge:` line in `AGENTS.md` and amend this decision.

## D-003 — The to-do API

**Decision.** `GET /api/todos`, `POST /api/todos`, `PATCH /api/todos/{id}` with `{"done": true}` or `{"done": false}`,
`DELETE /api/todos/{id}`, all JSON. Every error is `{"error": {"code", "message", "field"?}}` with a fixed set of
codes (spec 002). Unknown paths are 404 and wrong methods 405 with `Allow`, both in the error shape.

**Why.** One `PATCH` completes and undoes, so the CLI's `undo` and the page's checkbox need no second route. One error
shape lets both clients show any refusal the same way.

**Rejected.** `POST /api/todos/{id}/complete` (complete only, no undo); Go's plain-text 404 and 405 answers.

**Source.** Spec 002, open question 1, 2026-12-14.

## D-004 — The API contract: OpenAPI plus replayed examples

**Decision.** `contract/openapi.yaml` (OpenAPI 3.1) describes the API for people and tools. `contract/examples/*.json`
holds request and response pairs; they are the executable part: the backend replays every request against its
handler, and the web UI and CLI parse every response and match their requests to them. A test checks that the
examples and the OpenAPI file name the same routes and statuses.

**Why.** Every part is tested against one contract (US-4.3) with no new dependency in any part.

**Rejected.** An OpenAPI validator library in Go (for example kin-openapi) and generated types in the web UI (a
dependency in two parts); examples only (no description for people and tools).

**Source.** Spec 002, open question 2, 2026-12-14.

## D-005 — To-do IDs are counter strings

**Decision.** The store numbers to-dos `"1"`, `"2"`, … and never reuses a number while it runs. The API sends them as
strings; clients treat them as opaque.

**Why.** Short to type in the CLI, deterministic in tests. Strings leave room for another scheme in the file-backed
store (Phase 4) without changing the contract.

**Rejected.** Random UUID-like IDs (long to type, random in tests).

**Source.** Spec 002, open question 3, 2026-12-14.

## D-006 — API limits and the full-list status

**Decision.** `MAX_TITLE_LENGTH` 200 (1–1000 characters), `MAX_BODY_BYTES` 4096 (256–65536), `MAX_TODOS` 1000
(1–100000). A value outside its range stops the server at start. Creating past `MAX_TODOS` is 409 `limit_reached`.

**Why.** Every input the network reaches is bounded, and no limit can be turned off (constitution Article VIII). 409
says the request conflicts with the list's state, which deleting an item changes.

**Rejected.** 507 Insufficient Storage (a WebDAV status, about the server's storage, not a set limit); unbounded
settings.

**Source.** Spec 002, open questions 4 and 6, 2026-12-14.

## D-007 — The backend listens on localhost by default

**Decision.** The default listen address is `127.0.0.1:8080`. `HOST` (an IP address or host name) and `PORT` change
it; a container sets `HOST=0.0.0.0`.

**Why.** The API has no authentication yet, so only programs on the same machine reach it unless the user chooses
otherwise.

**Rejected.** Every interface (`:8080`, the template's default); authentication now (single user, `product/mission.md`).

**Source.** Spec 002, open question 5, 2026-12-14 (the user changed the draft's proposal).

## D-008 — The web UI's client and updates

**Decision.** The page's API client has hand-written TypeScript types; a Vitest test parses every response in
`contract/examples/` with it. The page waits for the API's answer before it shows a change. Done items stay in place
with a struck-through title.

**Why.** No new dependency and no generated code in the bundle budget; the examples keep the types honest. Showing only
what the API answered keeps the page and the list in step.

**Rejected.** Types generated from `contract/openapi.yaml` (openapi-typescript); optimistic updates with rollback; a
separate "Done" section.

**Source.** Spec 003, open questions 1, 2 and 5, 2026-12-14.

## D-009 — Browser access through CORS

**Decision.** The backend answers CORS for the origins in `ALLOWED_ORIGINS`, default
`http://localhost:5173,http://localhost:4173` (Vite dev and preview); `none` allows no browser origin, and `*` is
refused. The page calls the backend across origins in development too; there is no Vite proxy. Spec 002 builds it.

**Why.** Development takes the same path as production, so CORS problems show up early; the list is explicit, so a
hostile page in another origin can't read the API through the user's browser.

**Rejected.** An empty default (the page doesn't work until configured); a Vite dev proxy for `/api` (dev differs from
production).

**Source.** Spec 003, open questions 3 and 4, 2026-12-14.

## D-010 — The CLI's name and commands

**Decision.** The binary is `todo` (the release archives and `install.sh` follow). `undo` ships with `add`, `list`,
`done` and `rm`. Every API error exits 1; usage errors exit 2. `list` prints the API's `id` as it is.

**Why.** `todo` is what people type; `undo` is one `PATCH` (D-003). One exit code for API errors keeps scripts simple;
the message says which error it was. Showing the real ID means no mapping that could point at the wrong item.

**Rejected.** `to-do` (the project slug); `undo` later; a separate exit code for `not_found`; short positions in
`list`.

**Source.** Spec 004, open questions 1 to 4, 2026-12-14.

## D-011 — The CLI refuses plain HTTP to other machines

**Decision.** The CLI refuses an `http://` API URL whose host isn't loopback (`localhost`, `127.0.0.0/8`, `::1`) with a
usage error, unless `--insecure` is given. `https://` works for any host.

**Why.** The API has no authentication; sending the list in clear text across a network should be a choice the user
makes on purpose.

**Rejected.** Allowing it silently (the draft's proposal).

**Source.** Spec 004, open question 5, 2026-12-14 (the user changed the draft's proposal).

## D-012 — Browser checks against the real backend

**Decision.** The page's main browser checks (add, complete, delete at three widths, with axe) run against the
backend built from `backend/` in the same CI job, started by Playwright on `127.0.0.1:8080` with `ALLOWED_ORIGINS`
the preview origin. The error states (the API unreachable, a refused title, an answer outside the contract) and the
CSP checks answer with `page.route`, using bodies from `contract/examples/`. This amends spec 003 AC-08 and the Phase
2 gate, which named a stubbed API for everything.

**Why.** A stub only proves the page against the stub; the real server proves the page, CORS and the API together on
every pull request, which the contract tests alone can't. Error states a healthy server never gives still need a
stub.

**Rejected.** A stubbed API for every check (the parts could drift apart with every test green); waiting for the
Phase 4 end-to-end check.

**Source.** Spec 003, plan round, 2026-12-14.

## D-013 — The data file

**Decision.** The backend keeps the list in memory and hands every change to one JSON file before the change counts.
`DATA_FILE` names it: default `$XDG_DATA_HOME/todo/todos.json`, else `$HOME/.local/share/todo/todos.json`; an absolute
path; `none` keeps the list in memory only. The file is `{"version": 1, "last": N, "todos": [...]}`, rewritten whole
through a temporary file in the same folder, `fsync`, `rename` and a folder `fsync`. It is created 0600 (its folder
0700). The server refuses to start, and never rewrites the file, when it is a symbolic link, not a regular file, open
to others, held by another server (a `flock` on `todos.json.lock`), or holds content the API wouldn't accept. `last`
keeps the highest ID given, so IDs are never reused, across restarts too (this extends D-005).

**Why.** A restart keeps every item (US-4.2) with no dependency and a file a person can read. Writing whole files
through `rename` means a crash leaves the old list or the new one. Refusing rather than repairing keeps a damaged or
swapped file for the user to look at.

**Rejected.** Persistence only when `DATA_FILE` is set (a restart would still lose the list by default); a JSON Lines
log (needs compaction); SQLite (a dependency); following symbolic links; fixing a wide mode with `chmod`.

**Source.** Spec 005, open questions 1 to 4, 2026-12-14. Accepted: the user confirmed the recommended answers, 2026-12-14.

## D-014 — The `Host` allow-list

**Decision.** Every request's `Host` header, without its port and in lower case, must name a host in `ALLOWED_HOSTS`:
default `localhost`, `127.0.0.1`, `::1`, plus `HOST` unless `HOST` is every interface (`0.0.0.0`, `::`). The setting
takes 1–16 host names or IP addresses; `*`, `0.0.0.0` and `::` are refused. Any other `Host` gets 421 Misdirected
Request with code `host_not_allowed`, on every path and method, before routing, CORS or the store.

**Why.** A hostile page whose own host name resolves to `127.0.0.1` (DNS rebinding) is same-origin to the browser, so
CORS doesn't stop it; its requests carry its host name, which isn't on the list. 421 says the server doesn't answer for
that name.

**Rejected.** 400 or 403 (they say the request or the client is at fault, not the name); an `any` value (it would turn
the check off, Article VIII); loopback names only, with no `HOST` (a server on a LAN address would refuse its own
address).

**Source.** Spec 005, open question 5, 2026-12-14; the threat model's DNS rebinding item. Accepted: the user confirmed it, 2026-12-14.

## D-015 — Write and idle timeouts

**Decision.** `WRITE_TIMEOUT_SECONDS` (default 10, 1–300) bounds handling a request and writing its answer;
`IDLE_TIMEOUT_SECONDS` (default 60, 1–3600) bounds a kept-alive connection's wait for its next request.
`READ_TIMEOUT_SECONDS` keeps bounding the headers and the body. Headers stay at 16 KiB.

**Why.** Without them a client that reads slowly or keeps connections idle holds them open for ever. As settings they
have ranges and can't be turned off (D-006).

**Rejected.** Fixed values in code (every other limit is a setting); a separate header timeout (one read timeout is
enough for this API).

**Source.** Spec 005, open question 6, 2026-12-14. Accepted: the user confirmed it, 2026-12-14.

## D-016 — Set but empty settings are refused

**Decision.** The backend reads its settings with `os.LookupEnv`. Unset means the default; set and empty stops the
server at start with a message naming the setting (`ALLOWED_ORIGINS=` too, which used to mean the default).

**Why.** `HOST=$TYPO` or a template left blank shouldn't quietly mean the default; the templates' spec 007 does the
same.

**Rejected.** Empty means the default (the old behaviour).

**Source.** Spec 005, open question 7, 2026-12-14. Accepted: the user confirmed it, 2026-12-14.

## D-017 — The end-to-end check

**Decision.** `scripts/e2e.sh` builds the backend, the CLI and the page from one commit and runs
`frontend/system/system.spec.ts`: Playwright serves only the built page, and the test starts, stops (SIGTERM) and
restarts the backend binary and runs the CLI binary, each with its default settings and `DATA_FILE` in a temporary
folder. The `e2e` workflow runs it on every pull request and is a required check.

**Why.** It checks what a user runs: the built binaries and page, their defaults, and the list across a restart. One
test keeps one list across all three parts.

**Rejected.** One job per pair (`e2e-frontend`, `e2e-cli`, as in the templates): this app already runs each client
against the backend, and the gap was all three together; a shell script with `curl` (no page).

**Source.** Spec 005, open question 8, 2026-12-14. Accepted: the user confirmed it, 2026-12-14.

---

## Questions and answers

| # | Question | Answer | Why it mattered | Decision |
| --- | --- | --- | --- | --- |
| Q1 | Who merges green pull requests? | `merge: agent` in `AGENTS.md`, under the conditions in D-002 | Merges waited on a person | D-002 |
| Q2 | Complete a to-do: `PATCH` with `{"done": bool}` or `POST .../complete`? | `PATCH /api/todos/{id}` with `{"done": bool}`, which also undoes | Two clients build on the routes | D-003 |
| Q3 | Contract form: OpenAPI plus examples, OpenAPI with a validator library, or examples only? | OpenAPI 3.1 plus example pairs every part replays; no new dependency | Every part is tested against it (US-4.3) | D-004 |
| Q4 | IDs: counter strings or random? | Opaque counter strings | IDs are typed in the CLI and shown in tests | D-005 |
| Q5 | Defaults and ranges of the title, body and list limits? | 200 (1–1000), 4096 (256–65536), 1000 (1–100000) | Every network input is bounded | D-006 |
| Q6 | Status when the list is full: 409 or 507? | 409 `limit_reached` | Both clients show it | D-006 |
| Q7 | Listen on every interface or on localhost by default? | `127.0.0.1:8080`, with a `HOST` setting | No authentication yet | D-007 |
| Q8 | Backend module path: `backend` or `github.com/canmogol/todo-app/backend`? | Keep `backend`; nothing outside the repository imports it | Import paths in every file | — |
| Q9 | Web UI types: hand-written or generated from OpenAPI? | Hand-written, checked by the contract examples | A dev dependency and the bundle | D-008 |
| Q10 | Web UI updates: wait for the API or optimistic? | Wait for the API | What the page shows when a request fails | D-008 |
| Q11 | Done items: in place, struck through, or a "Done" section? | In place, struck through | The page's layout | D-008 |
| Q12 | `ALLOWED_ORIGINS` default: Vite dev and preview origins or empty? | `http://localhost:5173,http://localhost:4173` | The page works out of the box | D-009 |
| Q13 | Dev server: CORS against the backend or a Vite proxy? | CORS, as in production | Dev and production take one path | D-009 |
| Q14 | CLI binary name: `to-do` or `todo`? | `todo`; archives and `install.sh` follow | What people type | D-010 |
| Q15 | CLI `undo` now or later? | Now | One `PATCH` | D-010 |
| Q16 | CLI exit code for API errors: 1 for all or a separate one for `not_found`? | 1 for every API error | Scripts that call the CLI | D-010 |
| Q17 | IDs in `list`: the API's or short positions? | The API's, as they are | `done` and `rm` must hit the right item | D-010 |
| Q18 | Plain `http://` to a non-loopback host: allow or refuse without `--insecure`? | Refuse unless `--insecure` | The list in clear text on a network | D-011 |
| Q19 | Web UI browser checks: a stubbed API or the real backend? | The real backend built in CI; a stub for the error states | A stub can't show the parts drifting apart | D-012 |
| Q20 | Where and how is the list kept across restarts? | Accepted: one JSON file at `DATA_FILE` (default under the XDG data folder, `none` for memory), atomic rewrite, 0600, refused unless it is the user's own; `last` keeps IDs unique | US-4.2; what a crash or another user can do to the list | D-013 |
| Q21 | Which `Host` names does the API answer, and how does it refuse others? | Accepted: `ALLOWED_HOSTS`, default loopback plus `HOST`; 421 `host_not_allowed` | DNS rebinding | D-014 |
| Q22 | Which server timeouts are settings? | Accepted: write 10 s and idle 60 s, next to the read timeout | Slow and idle clients | D-015 |
| Q23 | A setting set but empty: default or refused? | Accepted: refused | A blank value meaning the default by accident | D-016 |
| Q24 | The end-to-end check: one test of all three parts or one job per pair? | Accepted: one Playwright test with the built binaries, a required `e2e` job | The Phase 4 gate | D-017 |
