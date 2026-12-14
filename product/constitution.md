# To Do — Constitution

The rules every feature must follow. A feature's `plan.md` must pass the constitution check below before tasks are
written. Changing an article needs a new entry in `decisions.md` that says why.

Version 1.0 · Ratified 2026-12-14

---

## Articles

### I. Spec before code
No production code without a spec in `specs/NNN-<slug>/` that has acceptance criteria, a plan that passes this check,
and tasks linked to those criteria. Spikes are allowed; their code is thrown away or rewritten under a spec.

### II. The docs are the source of truth
What the product does and why lives in `product/` and `specs/`. Architectural answers become decisions in
`decisions.md`; an accepted decision changes only through a new one that says why.

### III. Every acceptance criterion is proven by a test
Each AC has an automated test or check that a task names and CI runs. A bug fix starts with a test that fails. Tests
are deterministic: no sleeps without a reason on the line, no real network, seeds printed on failure.

### IV. Tools find the problems
Every rule a reviewer would check is a check in CI: linters, type checks, static analysis, architecture tests, the
guards. A rule that can't be checked yet is listed under "Not done and why" in `docs/testing/README.md`.

### V. Pinned supply chain
Lockfiles are committed. Every GitHub Action is pinned to a full commit SHA with its release as a comment. Every
downloaded tool is checked against its SHA-256. A new dependency is named and justified in the plan.

### VI. Security is tested, not assumed
`docs/threat-model.md` names what is protected and which test proves it. Every security bug becomes a regression test
before it is fixed. Secrets never reach the repository, logs or test fixtures.

### VII. The default branch changes only through green pull requests
Work happens on branches. A pull request merges when every check passes and it is conflict-free; never with
`--admin`, a skipped hook, a force push or a direct push.

### VIII. Checks are never weakened to pass
A failing check is fixed, or suppressed in one place with a comment that says why (and an end date for a
vulnerability). No limit, check or guard is removed without a decision.

### IX. Work is credited to people
Commits, pull requests and docs carry no attribution lines that credit a tool.

<!-- To Do's own articles (architecture rules, platform rules) go here, as X, XI, …, each with its check row. -->

---

## Constitution check

Copy this into each feature's `plan.md` and answer every line. Pass is `Yes`, `—` (doesn't apply) or
`Exception (<reason>)`; a `No` is raised with the user before the plan is written.

| Article | Question | Pass? |
| --- | --- | --- |
| I | Does every task trace to an acceptance criterion of this spec? | |
| II | Does it contradict an accepted decision? Are new architectural answers recorded? | |
| III | Does every AC have an automated test or check? Did each bug fix start with a failing test? | |
| IV | Is every new rule a check in CI, or listed as not done with a reason? | |
| V | Does it add a dependency, action or downloaded tool? Locked, pinned and justified? | |
| VI | Does it touch a trust boundary or a secret? Is the threat model updated and tested? | |
| VII | Does it reach the default branch only through a green pull request? | |
| VIII | Does it weaken, skip or remove a check, limit or guard? | |
| IX | Are commits, the PR and docs free of attribution lines? | |

## Quality gates (every pull request)

- Every CI check passes: the common job and each part's jobs.
- `scripts/check_specs.py` passes: every AC traced, every article answered.
- No new dependency without its lockfile entry; no unpinned action.
