# To Do — Threat model

What To Do protects, from whom, and which test proves each mitigation (constitution Article VI). A spec that
adds a trust boundary, an entry point or a secret updates this file.

Last updated: 2026-12-14

## Assets

| Asset | Why it matters |
| --- | --- |
| The user's to-dos | They are the user's own notes; a stranger reading or changing them costs privacy and trust |
| The data file (`DATA_FILE`, spec 005) | It holds every to-do between restarts; a lost, half-written or swapped file loses the list or feeds the server a hostile one |
| CI and release credentials (the `GITHUB_TOKEN`, release attestations) | A leak lets someone publish a tampered CLI |

## Actors

| Actor | Can | Wants |
| --- | --- | --- |
| Anonymous network client | Reach the API only if the user sets `HOST` beyond loopback (default `127.0.0.1`, D-007) | Read, change or flood the list |
| Local program or user on the same machine | Reach `127.0.0.1:8080` | Read or change the list (no authentication yet) |
| Hostile web page in the user's browser | Send requests to the API from another origin, or from its own host name resolved to `127.0.0.1` (DNS rebinding) | Read or change the list through the user's browser |
| Another user on the same machine | Read and write files their permissions allow; make symbolic links in shared folders | Read or change the data file |
| Dependency or build tool | Run code at build time | Steal CI secrets, plant code in a release |

## Trust boundaries and entry points

| Boundary | Entry points | Checked by |
| --- | --- | --- |
| Network to backend | `GET /health`, `GET`/`POST /api/todos`, `PATCH`/`DELETE /api/todos/{id}`, `OPTIONS` preflights; listens on `127.0.0.1:8080` by default | `Host` must name a host in `ALLOWED_HOSTS` (default the loopback names), else 421 before anything else (`TestHostHeader`, `contract/examples/host-not-allowed.json`, `frontend/system/`); `application/json` only; bodies at most `MAX_BODY_BYTES` (4096, `TestCreateRefusesBadBodies`); titles trimmed, 1–`MAX_TITLE_LENGTH` (200) characters, no control or bidirectional characters (`TestCreateRefusesBadTitles`); at most `MAX_TODOS` (1000) items, so a list answer is bounded too (`TestLimitReached`); read, write and idle timeouts and 16 KiB headers (`backend/cmd/server/main_test.go`); unknown fields refused. `backend/internal/api/api_test.go`, `contract_test.go`, `FuzzCreateTodo`, `backend/internal/config/config_test.go` |
| Backend to data file | The file at `DATA_FILE`, read once at start and replaced on every change; its folder; `todos.json.lock` | Mode 0600 (folder 0700 when created); a symbolic link, a non-regular file, a mode others can use or a file another server holds stops the server at start; the content is one version-1 object with no unknown field, at most `MAX_TODOS` to-dos with titles the API would accept and distinct IDs up to `last`, and at most the bytes those limits allow; a refused file is never rewritten; each change is a temporary file, `fsync`, `rename`, folder `fsync`. `backend/internal/filestore/filestore_test.go`, `FuzzDecode`, `backend/internal/store/store_test.go`, `backend/cmd/server/main_test.go`, `frontend/system/system.spec.ts` |
| Browser origin to backend | Any page the user opens can send requests to `127.0.0.1:8080` | CORS headers only for `ALLOWED_ORIGINS` (default the Vite dev and preview origins, `*` refused); JSON-only bodies need a preflight, which other origins fail. `TestCORS`, `contract/examples/cors.json` |
| Browser to frontend | The add form; to-do titles from the API shown in the page | Text rendering only (ESLint refuses `dangerouslySetInnerHTML`), strict CSP (`npm run check:dist`, browser checks) |
| Page to backend (browser, across origins) | The page's `fetch` calls to `VITE_API_URL` (default `http://127.0.0.1:8080`), and every answer it reads | CSP `connect-src` is the API origin only (`check:dist`, `frontend/e2e/csp.spec.ts`); the backend answers CORS only for `ALLOWED_ORIGINS` (`frontend/e2e/todos.spec.ts` runs the real backend with the preview origin); every answer is parsed against the contract and one outside it shows a fixed message, never its body (`frontend/src/api.test.ts`, `App.test.tsx`, `contract.test.ts`, `frontend/e2e/errors.spec.ts`) |
| Shell to CLI | Arguments; the API URL from `--api-url` or `TODO_API_URL`; `--timeout` | cobra parsing, exit code 2 on bad usage before any request; the URL must be absolute `http(s)` with a host and no credentials, query or fragment; plain `http://` only to loopback unless `--insecure` (D-011); `--timeout` 1–60 s. `cli/internal/client/client_test.go`, `cli/internal/cli/cli_test.go`, `cli/scripts/smoke.sh` |
| CLI to API | The answers the CLI reads: status, headers, body | No redirect followed; one request bounded by `--timeout`; answers at most 1 MiB, headers 64 KiB; every answer checked against the contract (`FuzzParseAnswer`, `contract_test.go`); text output escapes control, format and bidirectional characters. `cli/internal/client/`, `cli/internal/cli/cli_test.go` (`TestListGolden`, `TestSafe`) |
| CI to repository | Pull requests, Dependabot updates | Pinned actions, `permissions: contents: read`, no secrets in PR jobs |

## Threats

| ID | Threat | Mitigation | Test |
| --- | --- | --- | --- |
| T-01 | An action's tag is moved to malicious code | Every action pinned to a commit SHA | `scripts/check_action_pins.py` in CI |
| T-02 | A dependency resolves to a different version than reviewed | Lockfiles committed, no floating versions | `scripts/check_lockfiles.py` in CI |
| T-03 | A to-do title carries HTML or script into the page | Titles rendered as text; CSP without `'unsafe-inline'` | `frontend/src/App.test.tsx` (hostile titles shown as text), `frontend/e2e/csp.spec.ts` (CSP) |
| T-04 | Another machine on the network reads or changes the list (no authentication) | Listens on `127.0.0.1` unless `HOST` says otherwise; a malformed `HOST` stops the server | `TestDefaults`, `TestHosts`, `TestLimitsCannotBeTurnedOff` in `backend/internal/config/` |
| T-05 | A hostile page in the user's browser reads or changes the list through the API | CORS only for listed origins; `Content-Type: application/json` required on writes, so a cross-origin write needs a preflight; `*` and malformed origins refused at start | `TestCORS`, `TestCreateRefusesBadBodies` (415), `contract/examples/cors.json` |
| T-06 | A large or many requests exhaust memory | Body limit (413), title limit, item limit (409), read timeout, header limit; every limit has a range and can't be turned off | `TestCreateRefusesBadBodies`, `TestLimitReached`, `TestLimitsCannotBeTurnedOff`, `FuzzCreateTodo` |
| T-07 | A title carries terminal escapes or bidirectional controls into the CLI's output or the page | Control characters (`Cc`, ESC included), line and paragraph separators and bidirectional controls refused at the API; the CLI escapes them too, in titles, ids and API messages, should a server send them | `TestCreateRefusesBadTitles`, `contract/examples/invalid-title.json`, `TestListGolden`, `TestSafe`, `TestAPIErrorsPrintTheMessageAndExitOne` |
| T-08 | A broken or hostile answer (an HTML error page, a stack trace, markup in a message) reaches the user as markup or leaks server internals in the page | The client refuses any body outside the contract and shows a fixed message with the status; only the error shape's `message` is shown, as text | `frontend/src/api.test.ts` (hostile bodies), `frontend/src/App.test.tsx` (`failures`), `frontend/e2e/errors.spec.ts` |
| T-09 | The CLI sends the list in clear text across a network, or to a host it was redirected to | Plain `http://` refused for a host that isn't loopback unless `--insecure` (D-011); no redirect followed; credentials in the URL refused and never printed | `TestParseBaseURLRefuses`, `TestParseBaseURLNeverQuotesAPassword`, `TestDoFollowsNoRedirect`, `TestBadURLsAndTimeoutsAreUsageErrorsBeforeAnyRequest` |
| T-10 | A wrong or hostile server hangs the CLI or fills its memory | `--timeout` (1–60 s, default 5 s) on the whole request, answer included; answers over 1 MiB and headers over 64 KiB refused; answers outside the contract refused | `TestDoTimesOut`, `TestDoTimesOutOnASlowBody`, `TestDoRefusesALargeAnswer`, `TestDoRefusesLargeHeaders`, `FuzzParseAnswer` |
| T-11 | A hostile page on a host name that resolves to `127.0.0.1` (DNS rebinding) reads or changes the list: to the browser it is same-origin, so CORS doesn't stop it | Every request's `Host` must name a host in `ALLOWED_HOSTS` (loopback names by default, plus `HOST`; `*` and `0.0.0.0` refused); any other gets 421 `host_not_allowed` before routing, CORS or the store | `TestHostHeader`, `TestAllowedHostsFollowHost`, `contract/examples/host-not-allowed.json`, `frontend/system/system.spec.ts` |
| T-12 | Another user reads or changes the data file, or points it at a file of their choice with a symbolic link | Created 0600 in a 0700 folder; a mode others can use and a symbolic link (`O_NOFOLLOW`, the lock file too) stop the server at start | `TestUnsafeFilesAreRefused`, `TestTheListSurvivesARestart` |
| T-13 | A crash, a full disk or a second server leaves a half-written or overwritten list | Temporary file, `fsync`, `rename`, folder `fsync`; a failed save is a 500 and changes nothing; a lock file lets one server at a time use the file | `TestAFailedSaveKeepsTheOldFile`, `TestAFailedSaveIs500AndChangesNothing`, `TestSavedStore`, `TestASecondServerIsRefused`, `TestALeftoverTemporaryFileIsIgnored` |
| T-14 | A damaged or hand-edited data file feeds the server titles the API would refuse (terminal escapes), a huge list or reused IDs | The file is checked like a request: size bound from the limits, known fields only, every title through the API's rule, at most `MAX_TODOS`, IDs distinct and up to `last`; a refused file stops the server and is kept as it is | `TestBadContentIsRefusedAndKept`, `FuzzDecode`, `TestNewSavedRefusesABadState` |
| T-15 | Slow or idle clients hold connections open until the server runs out | Read (headers and body), write and idle timeouts from the settings, each with a range; headers at most 16 KiB | `TestASlowRequestIsCutOff`, `TestASlowAnswerIsCutOff`, `TestAnIdleConnectionIsClosed`, `TestLargeHeadersAre431`, `TestLimitsCannotBeTurnedOff` |

## Out of scope

- Authentication and several users: To Do has one user (`product/mission.md`). The backend listens on `127.0.0.1`
  by default (D-007); anyone who can run programs on that machine can use the API. Setting `HOST` beyond loopback
  opens the list to the network: do that only on a trusted network, or behind a proxy that authenticates.
- Programs running as the same user: they can read and change the data file as they can any of the user's files.
  The file isn't encrypted.
- Backups and other copies of the data file (for example a synced home folder) are the user's to protect.

## Findings

| Date | Finding | Regression test | Fixed in |
| --- | --- | --- | --- |
