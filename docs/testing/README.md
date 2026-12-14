# Testing

Every test and check in To Do, where it runs and what it fails on, and what isn't tested and why. A spec that
adds a test or a check adds its row here (constitution Articles III and IV).

Last updated: 2026-12-14

## Tests

| Layer | What | Where | Runs |
| --- | --- | --- | --- |
| Script tests | The checks and guards in `scripts/` against small trees and real git repositories | `scripts/tests/` | CI `common` job, every PR |
| Backend unit | Settings: defaults, values, both ends of every range, refused values (`HOST`, `ALLOWED_ORIGINS`, `ALLOWED_HOSTS`, `DATA_FILE` and the timeouts included); a setting set but empty is refused; the Host allow-list follows `HOST`; the data file's default under `XDG_DATA_HOME` or `HOME` | `backend/internal/config/config_test.go` | CI `backend`, every PR |
| Backend store | The in-memory store: order, IDs never reused, `ErrNotFound`, `ErrFull`, copies out; many goroutines at once under `-race`. The saved store: every change goes to the save function first, a refused save changes nothing and uses up no ID, a bad starting state is refused; the title rule | `backend/internal/store/store_test.go` | CI `backend`, every PR |
| Backend data file | The list survives a restart with IDs going on; modes 0600 and 0700; no temporary file left; a second server refused; a symbolic link (file or lock), a folder, a FIFO, a wide mode and a relative path refused; damaged, unknown, oversized or out-of-limit content refused and left as it is; a failed save keeps the old file; a leftover temporary file ignored | `backend/internal/filestore/filestore_test.go` | CI `backend`, every PR |
| Backend data file fuzz seeds | `FuzzDecode`'s seeds: any bytes give a list or an error, and a list re-encodes to the same list | `backend/internal/filestore/` | CI `backend`, every PR; fuzzed nightly |
| Backend server | The server takes every timeout from the settings; a slow request, a slow answer and an idle connection are cut off; headers over 16 KiB are 431; `DATA_FILE` picks the file store and `none` the memory one | `backend/cmd/server/main_test.go` | CI `backend`, every PR |
| Backend HTTP | Every route through a real server (`httptest`): create, list order, done and undo, delete, bad titles and bodies, 413, 415, 409, 404 and 405 in the error shape, CORS for allowed and other origins, common headers; a `Host` outside the allow-list is 421 on every path and method with no CORS header and no change; a failed save is 500 and changes nothing | `backend/internal/api/api_test.go` | CI `backend`, every PR |
| Backend contract | Replays every request in `contract/examples/` against the real handler and matches status, named headers and JSON body; checks that `contract/openapi.yaml` and the examples name the same paths, methods and statuses | `backend/internal/api/contract_test.go` | CI `backend`, every PR |
| Backend fuzz seeds | `FuzzCreateTodo`'s seeds and `testdata/fuzz/` findings, replayed by `go test`: any `POST /api/todos` body gets a documented status with a `Todo` or the error shape | `backend/internal/api/` | CI `backend`, every PR |
| Backend fuzzing | Every `FuzzXxx` for 3 minutes | `.github/workflows/backend-nightly.yml` | Nightly |
| Backend architecture | `os/exec`, `os.Getenv` and outbound `net/http` or `net.Dial` only in their own packages; `store.NewMemory`, `store.NewSaved` and `internal/filestore` only in `cmd/server`; `internal/store` imports no `net`, `net/http`, `encoding/json` or `os`; `internal/filestore` no `net` or `net/http` | `backend/internal/archtest/` | CI `backend`, every PR |
| Unit (frontend) | The list page (`App.test.tsx`): loading, empty, the API's order, done items struck through in place; add on Enter and the button, clear and refocus; `invalid_field` and `limit_reached` tied to the field with the text kept; `PATCH` showing the answered state and keeping the old one on failure; `DELETE` removing after the answer and on 404; one message and Retry when the API is unreachable; hostile titles, messages and bodies shown as text or not at all. The client (`api.test.ts`): parsers refusing bodies outside the contract (with fast-check), requests, failures. The API URL setting, the dist checks | `frontend/src/*.test.ts(x)`, `frontend/scripts/*.test.ts` (Vitest, Testing Library) | CI `frontend` job, every PR |
| Contract (frontend) | Replays every step of `contract/examples/` through the client: requests the page sends are made by `listTodos`, `createTodo`, `setDone`, `deleteTodo` against a fetch that checks method, path, media type and body, and must give the example's values or its error; other answers must parse into the error shape | `frontend/src/contract.test.ts` | CI `frontend` job, every PR |
| Settings (frontend) | The default API URL is the backend's default address, `connect-src` allows it, and dev and preview run on the origins in the backend's `DefaultAllowedOrigins` (read from `backend/internal/config/config.go`) | `frontend/scripts/settings.test.ts` | CI `frontend` job, every PR |
| Browser (frontend) | Playwright on Chromium against `vite preview` of the production build and the backend built from the same commit on `127.0.0.1:8080` (D-012): keyboard-only add, complete and delete at 360, 768 and 1280 px, checked in the API too, with axe before and after and no horizontal scroll; a reload; the backend's refusal of a blank title. Against `page.route` with bodies from `contract/examples/`: the API unreachable and Retry, an HTML answer outside the contract, `invalid_field` and `limit_reached`, each with axe. The security headers, `connect-src` the API origin only, CSP blocking an unlisted origin and inline script. Only loopback traffic. Screenshots and traces of failures are uploaded as the `playwright-report` artifact | `frontend/e2e/` | CI `frontend` job, every PR (unlike projects that keep browser checks manual, these run in CI) |
| Binary | `cli/scripts/smoke.sh`: the built binary's help (root and each command) against `cli/testdata/golden/`, `--version`, exit 1 for an unreachable API with the URL named, exit 1 for `--help` and `--version` to a full device, exit 2 for every kind of bad usage and a refused API URL | `cli/scripts/` | CI `cli` jobs, every PR; each release target |
| End-to-end | `scripts/e2e.sh` builds the backend, the CLI and the page from one commit; `frontend/system/system.spec.ts` (Playwright, Chromium) runs each with its default settings and `DATA_FILE` in a temporary folder: the CLI adds and the page shows it, the page adds and completes and the CLI lists it, the backend restarts on SIGTERM and both still show the list (file mode 0600), IDs go on after the restart, and a request for another host name gets 421. Only loopback traffic | `scripts/e2e.sh`, `frontend/system/`, `frontend/playwright.system.config.ts` | CI `e2e`, every PR |
| Binary against the backend (Go CLI) | `cli/scripts/smoke-backend.sh`: builds `backend/`, starts it on `127.0.0.1` on a free port with `MAX_TODOS=2` and its data file in a temporary folder, runs every command in text and JSON, `TODO_API_URL`, and the API's `limit_reached`, `not_found` and `invalid_field` (exit 1) | `cli/scripts/` | CI `cli` jobs, every PR (`cli/scripts/check.sh`) |
| Release pieces | `cli/scripts/release-check.sh`: archive layout and modes, reproducible archive, `SHA256SUMS`, `install.sh` from `file://` with no `gh`, a stand-in `gh` (verifies, refuses, logged out), `--require-attestation`, a tampered archive, a missing checksum line, `http://` | `cli/scripts/` | CI `cli` jobs, every PR; each release target |
| Commands (Go CLI) | Each command against an `httptest` server: the request sent, text and `--json` output, `no to-dos`, escaped titles, golden `list` output (`internal/cli/testdata/list.golden`); `--api-url` over `TODO_API_URL` over the default; refused URLs and `--timeout` out of range exit 2 with no request; API errors print the message and exit 1; unreachable, slow, redirecting and off-contract APIs exit 1 with one line naming the URL; every usage error; a failed write | `cli/internal/cli/cli_test.go` | CI `cli` jobs, every PR (`go test -race`) |
| API client (Go CLI) | URL rules (schemes, credentials, query, fragment, plain `http://` only to loopback unless `--insecure`, no password in messages); request building; answer parsing for each operation; against `httptest`: requests, timeouts on headers and body, no redirect followed, answers over 1 MiB and headers over 64 KiB refused | `cli/internal/client/client_test.go` | CI `cli` jobs, every PR |
| CLI contract | Serves every answer in `contract/examples/` from an `httptest` server: each step the CLI can send goes through the client and must match the example's method, path, body and `Content-Type`; every answer parses to the example's value or error; steps that aren't CLI requests (preflights, `/health`) are listed, so a new kind fails the test | `cli/internal/client/contract_test.go` | CI `cli` jobs, every PR |
| Architecture (Go CLI) | Over the whole module: `net` and `net/...` only in `internal/client`; `os.Exit` only in `main.go`; no `os/exec`, `syscall`, `unsafe` or `log` outside `main.go`; `internal/client` imports no `os`. A second test feeds the checker bad files so a broken rule shows | `cli/internal/cli/architecture_test.go` | Every PR |
| Binary (Go CLI) | `go test` builds the binary and checks help against the golden files (and that no stale golden file is left), `--version` against `VERSION`, exit codes 0, 1 and 2, `TODO_API_URL`, an unwritable stdout | `cli/main_test.go` | Every PR |
| Fuzz seeds (Go CLI) | `FuzzParseAnswer` seeds and saved findings replayed | `cli/internal/client/` | Every PR |
| Fuzzing (Go CLI) | `FuzzParseAnswer`: any status and bytes give a checked value, an `APIError` or a `ContractError`, never a panic | `cli/scripts/nightly.sh` | Nightly (`cli-nightly`) |

## Checks

| Check | Where | Fails on |
| --- | --- | --- |
| shellcheck `-S warning` | CI `common` | Warnings in `*.sh` and `.githooks/*` |
| actionlint (with shellcheck on `run:` blocks) | CI `common` | Workflow errors |
| ruff (`ruff.toml`) | CI `common` | Findings in `scripts/` |
| `scripts/check_action_pins.py` | CI `common` | A `uses:` not pinned to a full commit SHA with `# vX.Y.Z` |
| `scripts/check_lockfiles.py` | CI `common`, `pre-commit` hook | A manifest without its lockfile; a floating Maven version |
| `scripts/check_specs.py` | CI `common` | A status other than Draft, Ready, In progress or Done; an untraced AC or task, an unanswered constitution article or a Pass other than `Yes`, `—` or `Exception (...)` past Draft and Ready; a Done spec with open tasks |
| `scripts/check_required_checks.py` | CI `common` | A name in `.github/required-checks` that no pull-request job has (a `paths:` filter on `pull_request` counts; a step's `paths:` doesn't) |
| `scripts/guard.py check-commits`, `check-text` | CI `common`, pull requests | Attribution lines in the PR's commits, title or body |
| `scripts/guard.py` git hooks and agent hook | Locally | Commits and pushes to `master`, force pushes, `--no-verify`, attribution; an agent running `protect_branch.py` or changing branch protection; `gh pr merge` under `merge: person` |
| Branch protection (`scripts/protect_branch.py`, run once by a developer) | GitHub | A merge without a PR or without the required checks, a force push, deleting `master` |
| `gofmt -l` | CI `backend` (`backend/check.sh`) | A file not in gofmt's format |
| `go mod verify` | CI `backend` | A downloaded module that differs from `go.sum` |
| `go vet` | CI `backend` | Its findings |
| staticcheck (pinned as a `tool` in `backend/go.mod`) | CI `backend` | Its findings |
| `go test -race` | CI `backend` | A failing test or a data race |
| Coverage (`go tool cover`) | CI `backend` job summary | Nothing: a report |
| govulncheck (pinned as a `tool` in `backend/go.mod`) | CI `backend vulnerabilities`: nightly and when `go.mod` or `go.sum` change | A known vulnerability in code the backend calls |
| CodeQL `go`, `security-extended` | CI `backend codeql`: PRs touching `backend/`, pushes, weekly | Its alerts (code scanning) |
| Prettier `--check` | CI `frontend` | A file not formatted as `frontend/.prettierrc.json` says |
| ESLint, `--max-warnings=0` (typescript-eslint strict type-checked, react-hooks, jsx-a11y strict, no `dangerouslySetInnerHTML`) | CI `frontend` | Any finding |
| `tsc -b` (strict, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`) | CI `frontend` | A type error |
| `npm ci` with `ignore-scripts` (`frontend/.npmrc`) | CI `frontend` | A lockfile out of step with `package.json`; no dependency install script runs |
| `npm run check:dist` (`frontend/scripts/check-dist.ts`) | CI `frontend` | An inline `<script>`, an `on…=` handler or `javascript:` URL in the build; a missing or unsafe CSP meta tag; a `connect-src` that isn't exactly one http(s) origin; JavaScript over 80 kB or CSS over 5 kB gzip. The sizes go to the job summary |
| `npm audit --audit-level=high` | CI `frontend audit`, every PR and nightly | A high or critical advisory in any npm dependency |
| CodeQL `javascript-typescript`, `security-extended` | CI `frontend codeql`, every PR and nightly | A code scanning alert (results in the Security tab) |
| Dependabot `npm` (`/frontend`), weekly | GitHub | — (opens PRs: minor and patch grouped, React and Vite each grouped, majors alone) |
| CodeQL `security-extended` on the CLI | CI `cli codeql`: pushes, PRs, weekly | Alerts in code scanning |
| `cli/scripts/release-version.sh` | `cli-release` workflow, on a tag | A tag that isn't `vX.Y.Z`, differs from the CLI's version, or has no `cli/docs/releases/vX.Y.Z.md` |
| Release build | `cli-release` workflow, on a tag | `--version` not the tag's version; a failing smoke run or release check on either target |
| `go mod tidy -diff`, `go mod verify` | CI `cli` jobs | `go.mod`/`go.sum` not tidy; a module that doesn't match `go.sum` |
| `gofmt -l` | CI `cli` jobs | An unformatted file |
| `go vet` | CI `cli` jobs | Any finding |
| staticcheck (`go tool staticcheck`) | CI `cli` jobs | Any finding |
| govulncheck (`go tool govulncheck`) | CI `cli` jobs | A known vulnerability in code the CLI reaches |
| Reproducible build | CI `cli` jobs | Two builds of one tree with different SHA-256 |

## Manual checks

Checks that need a person or a real device, run on request, after the changes named here and before each release.

| Check | When | How |
| --- | --- | --- |
| The page in Firefox and Safari at 360 and 1280 px | Before a release, after a layout change | `npm run build && npm run preview`, open `http://localhost:4173` |
| Install a release candidate on a clean Linux machine (amd64 and arm64) with `install.sh --require-attestation`, then run `--help`, `--version`, and `add`, `list`, `done`, `rm` against a local backend | Before each release | `cli/docs/releasing.md` |

## Not done and why

| Not done | Why | Instead |
| --- | --- | --- |
| Backend mutation testing | No maintained Go mutation tool to pin yet | Fuzzing and the HTTP tests |
| Validating `contract/openapi.yaml` against the OpenAPI 3.1 schema, and responses against its schemas | Needs a YAML and OpenAPI library in Go; D-004 keeps the contract dependency-free | The examples are the executable contract; a test checks that the OpenAPI file names the same paths, methods and statuses |
| WebKit and Firefox in the CI browser checks | Each adds a browser download and about a minute per run, for one page with no engine-specific code | Chromium in CI; the manual check above. Add a project in `frontend/playwright.config.ts` when the UI grows |
| Mutation testing (Stryker) | Cheap to add, little to mutate in a one-page template | Add it nightly when the frontend has logic worth it |
| macOS and Windows builds of the CLI | Linux only for now | linux-amd64 and linux-arm64 in CI and releases |
| Interactive (pseudo-terminal) checks | The sample CLI has no interactive screen | Add a recorded-input pseudo-terminal check with the first interactive command |
| Mutation testing (Go CLI) | No maintained Go mutation tool fits a nightly job yet | Fuzzing nightly; unit tests on every exit path |
| A browser test of DNS rebinding itself (a page on a host name resolved to `127.0.0.1`) | Needs a host-resolver override in the browser and the page served under that name; the attack's effect is a request with a foreign `Host` | `TestHostHeader` sends such requests to every route; the end-to-end check sends one to the built binary |
| macOS and Windows runs of the backend's data file tests | CI runs Linux only; the file store uses `flock` and `O_NOFOLLOW` (Linux and macOS) | Linux in CI; on macOS run `backend/check.sh` by hand before a release that changes `internal/filestore` |
