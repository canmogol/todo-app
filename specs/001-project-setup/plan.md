# Plan 001 — Project setup

Spec: `spec.md` · Status: Done · Created: 2026-12-14

## Approach

- Generate the project into an empty folder with the templates' `scripts/new-project.sh --name "To Do" --part
  backend/go --part frontend/react-vite --part cli/go --default-branch master --merge agent`, then copy it over the
  repository's first commit on this branch.
- Keep `LICENSE`; take the generated `README.md` and `.gitignore`, and add the first `.gitignore`'s log and cache
  entries that still apply.
- Fill the product docs for this app; leave the constitution as generated.
- Run every part's checks locally before pushing; CI proves them on the pull request.

## Constitution check

| Article | Answer | Pass |
| --- | --- | --- |
| I Spec before code | The only code is the templates' sample code, brought in by this spec; every task names an AC | Yes |
| II Docs are the truth | Relies on D-001 and D-002; no new decision | Yes |
| III Tests prove ACs | AC-01 to AC-04 are the CI jobs; AC-05 and AC-06 are checked in the finish step | Yes |
| IV Tools find problems | Adds the templates' checks; what they don't cover is under "Not done and why" in `docs/testing/README.md` | Yes |
| V Pinned supply chain | The templates' dependencies, all locked (`go.sum`, `package-lock.json`); actions pinned to SHAs | Yes |
| VI Security tested | First threat model rows for To Do; no secret added | Yes |
| VII Green PRs only | Reaches `master` through this spec's PR | Yes |
| VIII Checks not weakened | None changed | Yes |
| IX Credited to people | No attribution lines | Yes |

## Design

| Piece | Where |
| --- | --- |
| Process core | `AGENTS.md`, `CONTRIBUTING.md`, `product/`, `specs/000-template/`, `scripts/`, `.githooks/`, `.github/` |
| Backend sample | `backend/` |
| Frontend sample | `frontend/` |
| CLI sample | `cli/` |

## Checks

- [x] `python3 -m unittest discover -s scripts/tests -t scripts/tests` and the four `scripts/check_*.py`
- [x] `backend/check.sh`
- [x] `npm ci && npm run check && npm run e2e` in `frontend/`
- [x] `cli/scripts/check.sh` and `cli/scripts/release-check.sh`
- [ ] CI green

## Risks

| Risk | Response |
| --- | --- |
| The generated files clash with the first commit | Only `README.md` and `.gitignore` overlap; both are replaced on purpose (AC-06) |
| CodeQL flags the template's own code | Fixed here with a regression test first: `check-dist.ts` missed `</script foo>` end tags (CodeQL `js/bad-tag-filter`) |
| `frontend` is not a required check | `scripts/check_required_checks.py` reads the CodeQL `paths:` block in `frontend.yml` as a paths filter, so the name can't be added yet; it is added once the templates fix the check |
