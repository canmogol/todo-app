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

---

## Questions and answers

| # | Question | Answer | Why it mattered | Decision |
| --- | --- | --- | --- | --- |
| Q1 | Who merges green pull requests? | `merge: agent` in `AGENTS.md`, under the conditions in D-002 | Merges waited on a person | D-002 |
