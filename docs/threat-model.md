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
| Anonymous network client | Reach the API if it listens beyond localhost | Read, change or flood the list |
| Hostile web page in the user's browser | Send requests to the API from another origin | Read or change the list through the user's browser |
| Dependency or build tool | Run code at build time | Steal CI secrets, plant code in a release |

## Trust boundaries and entry points

| Boundary | Entry points | Checked by |
| --- | --- | --- |
| Network to backend | `GET /health`; the to-do endpoints from spec 002 | Validation and size limits (spec 002); allowed origins (spec 003) |
| Browser to frontend | The add form; to-do titles from the API shown in the page | Text rendering only (ESLint refuses `dangerouslySetInnerHTML`), strict CSP (`npm run check:dist`, browser checks) |
| Shell to CLI | Arguments, the API URL from a flag or the environment | cobra parsing, exit code 2 on bad usage (`cli/scripts/smoke.sh`); URL checks (spec 004) |
| CI to repository | Pull requests, Dependabot updates | Pinned actions, `permissions: contents: read`, no secrets in PR jobs |

## Threats

| ID | Threat | Mitigation | Test |
| --- | --- | --- | --- |
| T-01 | An action's tag is moved to malicious code | Every action pinned to a commit SHA | `scripts/check_action_pins.py` in CI |
| T-02 | A dependency resolves to a different version than reviewed | Lockfiles committed, no floating versions | `scripts/check_lockfiles.py` in CI |
| T-03 | A to-do title carries HTML or script into the page | Titles rendered as text; CSP without `'unsafe-inline'` | `frontend/src/App.test.tsx` (hostile text shown as text), `frontend/e2e/page.spec.ts` (CSP) |

## Out of scope

- Authentication and several users: To Do has one user (`product/mission.md`). Until spec 002 changes the
  default, the backend listens on every interface: run it on a trusted machine.

## Findings

| Date | Finding | Regression test | Fixed in |
| --- | --- | --- | --- |
