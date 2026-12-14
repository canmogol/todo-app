# To Do — Frontend

TypeScript (strict) + React + Vite. One page that calls the backend's `GET /health` at a URL set at build time and
shows the result, or an error.

## Commands

Run from `frontend/`, with Node from `.nvmrc`.

| Command | Does |
| --- | --- |
| `npm ci` | Installs exactly what `package-lock.json` names; `.npmrc` turns install scripts off |
| `npm run dev` | Dev server with hot reload (no CSP: Vite's dev client uses inline scripts) |
| `npm run check` | Prettier, ESLint, `tsc -b`, Vitest, the production build and `check:dist`: everything CI runs but the browser checks |
| `npx playwright install --only-shell chromium` | Once per Playwright version: the browser the checks run in |
| `npm run e2e` | Playwright against `vite preview` of the build (build first) |
| `npm run format` | Rewrites files with Prettier |

## The API URL

`VITE_API_URL` is read at build time (default `http://localhost:8080`): `VITE_API_URL=https://api.example.invalid npm
run build`. A value that is not an absolute http(s) URL without query, fragment or credentials fails the build. CI
uses the repository variable `VITE_API_URL` if one is set. For local work, copy `.env.example` to `.env.local`.

## Content-Security-Policy

| Where | What |
| --- | --- |
| `<meta>` in the built `index.html` | `default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src <API origin>; base-uri 'none'; form-action 'none'; object-src 'none'` (`scripts/csp.ts`) |
| HTTP header, wherever the page is served | The same policy plus `frame-ancestors 'none'` (a meta tag can't carry it), with `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`. `vite preview` sends them (`securityHeaders` in `scripts/csp.ts`); copy them to the host's config |

The policy has no `'unsafe-inline'`, so the build must not emit inline scripts or styles; `npm run check:dist` fails
if it does, and a browser check proves the policy blocks inline script and unlisted origins. Render server values as
text: ESLint refuses `dangerouslySetInnerHTML`.

## Browsers

The CI browser checks run on Chromium only (headless shell). Its build is fixed by the `@playwright/test` version in
`package-lock.json`, and CI caches it under that version. WebKit and Firefox are left out: each adds a download and
about a minute to every run, for a page with no engine-specific code. Check them by hand before a release
(`docs/testing/README.md`); add a `projects` entry in `playwright.config.ts` when the UI grows.

## Bundle budget

`scripts/check-dist.ts` fails when the JavaScript passes 80 kB gzip or the CSS 5 kB (React alone is about 60 kB).
Raise `BUDGET` only in a spec that needs it, with the reason in its plan.
