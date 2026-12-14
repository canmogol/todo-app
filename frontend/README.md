# To Do — Frontend

TypeScript (strict) + React + Vite. The To Do list (spec 003): it lists, adds, completes and deletes to-dos through
the API (`contract/`), waits for each answer before it shows a change (D-008), and shows the API's errors as text
next to what caused them.

## Commands

Run from `frontend/`, with Node from `.nvmrc`.

| Command | Does |
| --- | --- |
| `npm ci` | Installs exactly what `package-lock.json` names; `.npmrc` turns install scripts off |
| `npm run dev` | Dev server with hot reload on `http://localhost:5173` (no CSP: Vite's dev client uses inline scripts) |
| `npm run check` | Prettier, ESLint, `tsc -b`, Vitest, the production build and `check:dist`: everything CI runs but the browser checks |
| `npx playwright install --only-shell chromium` | Once per Playwright version: the browser the checks run in |
| `npm run e2e` | Playwright against `vite preview` of the build and the backend (build first; needs Go, see below) |
| `npm run format` | Rewrites files with Prettier |

## The API URL

`VITE_API_URL` is read at build time (default `http://127.0.0.1:8080`, the backend's default address):
`VITE_API_URL=https://api.example.invalid npm run build`. A value that is not an absolute http(s) URL without query,
fragment or credentials fails the build. CI builds with the default, where its browser checks start the backend. For
local work, copy `.env.example` to `.env.local`.

## Running against a local backend

The page calls the backend across origins, in development as in production (D-009): there is no Vite proxy. The
backend answers CORS only for the origins in its `ALLOWED_ORIGINS`, by default `http://localhost:5173` (dev) and
`http://localhost:4173` (preview), the two ports `vite.config.ts` pins (`strictPort`).

1. In `backend/`: `go run ./cmd/server` (listens on `127.0.0.1:8080`).
2. In `frontend/`: `npm run dev`, then open `http://localhost:5173`. Or `npm run build && npm run preview` and open
   `http://localhost:4173`.

Open the page on `localhost`, not `127.0.0.1`: the origin must match `ALLOWED_ORIGINS` exactly. Another port or host
needs `ALLOWED_ORIGINS` on the backend and `VITE_API_URL` on the build to match.

## The API client

`src/api.ts` has hand-written types for the contract (D-008) and a parser per answer that refuses any body outside
it. `src/contract.test.ts` replays every step of `contract/examples/`: requests the page sends go through the client
(method, path and body checked), other answers through the error-shape parser. A change to the contract fails this
test until the client follows.

## Content-Security-Policy

| Where | What |
| --- | --- |
| `<meta>` in the built `index.html` | `default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src <API origin>; base-uri 'none'; form-action 'none'; object-src 'none'` (`scripts/csp.ts`) |
| HTTP header, wherever the page is served | The same policy plus `frame-ancestors 'none'` (a meta tag can't carry it), with `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`. `vite preview` sends them (`securityHeaders` in `scripts/csp.ts`); copy them to the host's config |

`connect-src` is the API's origin and nothing else (`check:dist` refuses more than one origin, a path or a wildcard).
The policy has no `'unsafe-inline'`, so the build must not emit inline scripts or styles; `npm run check:dist` fails
if it does, and a browser check proves the policy blocks inline script and unlisted origins. Render server values as
text: ESLint refuses `dangerouslySetInnerHTML`.

## Browser checks

`e2e/` runs on the built page, with two servers that `playwright.config.ts` starts:

| Server | Where |
| --- | --- |
| `vite preview` | `http://127.0.0.1:4173` |
| The backend | `127.0.0.1:8080`, `ALLOWED_ORIGINS=http://127.0.0.1:4173`; the binary in `TODO_SERVER` (CI builds it) or `go run ./cmd/server` in `backend/` |

| File | Against |
| --- | --- |
| `e2e/todos.spec.ts` | The real backend (D-012): keyboard-only add, complete and delete at 360, 768 and 1280 px with axe, a reload, a refused title |
| `e2e/errors.spec.ts` | A stubbed API (`page.route`, bodies from `contract/examples/`): unreachable, an answer outside the contract, `invalid_field`, `limit_reached` |
| `e2e/csp.spec.ts` | The page's headers and CSP |

The tests share the one backend, so each uses its own titles; its list is in memory (`DATA_FILE=none`). Locally a server already on 4173 or 8080 is reused;
stop it first if it isn't this backend.

## The end-to-end check

`system/system.spec.ts` (with `playwright.system.config.ts`) runs the built page, the backend binary and the CLI binary
together with their default settings (spec 005): `scripts/e2e.sh` from the top folder builds all three and runs it.
Playwright serves only the page, on `http://localhost:4173`; the test starts and restarts the backend itself, with
`DATA_FILE` in a temporary folder.

## Browsers

The CI browser checks run on Chromium only (headless shell). Its build is fixed by the `@playwright/test` version in
`package-lock.json`, and CI caches it under that version. WebKit and Firefox are left out: each adds a download and
about a minute to every run, for a page with no engine-specific code. Check them by hand before a release
(`docs/testing/README.md`); add a `projects` entry in `playwright.config.ts` when the UI grows.

## Bundle budget

`scripts/check-dist.ts` fails when the JavaScript passes 80 kB gzip or the CSS 5 kB (React alone is about 60 kB).
Raise `BUDGET` only in a spec that needs it, with the reason in its plan. The list page (spec 003) builds to about
70 kB.
