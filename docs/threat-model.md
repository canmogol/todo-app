# To Do — Threat model

What To Do protects, from whom, and which test proves each mitigation (constitution Article VI). A spec that
adds a trust boundary, an entry point or a secret updates this file.

Last updated: 2026-12-14

## Assets

| Asset | Why it matters |
| --- | --- |
| The user's to-dos | They are the user's own notes; a stranger reading or changing them costs privacy and trust |
| CI and release credentials (the `GITHUB_TOKEN`, release attestations) | A leak lets someone publish a tampered CLI |

## Actors

| Actor | Can | Wants |
| --- | --- | --- |
| Anonymous network client | Reach the API only if the user sets `HOST` beyond loopback (default `127.0.0.1`, D-007) | Read, change or flood the list |
| Local program or user on the same machine | Reach `127.0.0.1:8080` | Read or change the list (no authentication yet) |
| Hostile web page in the user's browser | Send requests to the API from another origin | Read or change the list through the user's browser |
| Dependency or build tool | Run code at build time | Steal CI secrets, plant code in a release |

## Trust boundaries and entry points

| Boundary | Entry points | Checked by |
| --- | --- | --- |
| Network to backend | `GET /health`, `GET`/`POST /api/todos`, `PATCH`/`DELETE /api/todos/{id}`, `OPTIONS` preflights; listens on `127.0.0.1:8080` by default | `application/json` only; bodies at most `MAX_BODY_BYTES` (4096); titles trimmed, 1–`MAX_TITLE_LENGTH` (200) characters, no control or bidirectional characters; at most `MAX_TODOS` (1000) items; read timeout and 16 KiB headers; unknown fields refused. `backend/internal/api/api_test.go`, `contract_test.go`, `FuzzCreateTodo`, `backend/internal/config/config_test.go` |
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

## Out of scope

- Authentication and several users: To Do has one user (`product/mission.md`). The backend listens on `127.0.0.1`
  by default (D-007); anyone who can run programs on that machine can use the API. Setting `HOST` beyond loopback
  opens the list to the network: do that only on a trusted network, or behind a proxy that authenticates.
- DNS rebinding (a hostile page whose host name resolves to `127.0.0.1`): it can't read answers, since CORS lists
  origins, but the server doesn't check the `Host` header yet. A later hardening item (Phase 4, limits review).

## Findings

| Date | Finding | Regression test | Fixed in |
| --- | --- | --- | --- |
