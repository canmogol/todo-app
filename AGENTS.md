# AGENTS.md

Guidance for coding agents and people working in this repository.

## What this repo is

To Do: A small To Do app with a web UI, an HTTP API and a CLI, for one person first.

The repository is planned with spec-driven development. **The docs in this repo are the source of truth**; nothing
outside it (chat notes, older design docs) overrides them.

## Settings

```text
merge: agent
```

| Setting | Values | Meaning |
| --- | --- | --- |
| `merge:` | `agent`, `person` | Who merges a green pull request (step 7): the agent that wrote the spec, or a person. With `person`, the agent stops at step 6, says the PR is ready, and `scripts/guard.py` refuses `gh pr merge`. |

Change a setting through a decision (`product/decisions.md`, D-002 for `merge:`).

## Read first

| File | Why |
| --- | --- |
| `product/constitution.md` | Rules every change must follow. Read before planning or coding. |
| `product/decisions.md` | Accepted decisions (`D-NNN`) and the questions behind them. Don't contradict them. |
| `product/roadmap.md` | Phases, items and gates. |
| `product/mission.md`, `product/user-stories.md`, `product/tech-stack.md`, `product/plan.md` | Scope, stories, technologies, architecture. |
| `specs/NNN-<slug>/` | The feature being worked on: `spec.md`, `plan.md`, `tasks.md`. |
| `docs/testing/README.md` | Every test and check, where it runs, and what isn't tested and why. |
| `docs/threat-model.md` | What is protected, from whom, and which test proves it. |

## The spec flow

No production code without a spec (constitution Article I). Every feature goes through these steps.

### 1. Start a feature

1. Start from an up-to-date default branch: `git switch master && git pull --ff-only`. Stop if the tree
   is dirty.
2. If a spec in `specs/` has a status other than `Done`, resume it instead: switch to its branch (the folder name).
3. Pick the roadmap items: the lowest phase in `product/roadmap.md` with unticked items. If that phase is just
   starting, its previous phase's **Gate** must have passed; ask the user.
4. Number: one more than the highest `specs/NNN-*` folder, three digits. Slug: lower case, words joined by `-`, at most
   five words.
5. `git switch -c NNN-<slug>`, then copy `specs/000-template/` to `specs/NNN-<slug>/`.

### 2. Ask before writing

Ask the user, with concrete options drawn from the roadmap, stories, decisions and tech stack, in three rounds:

| Round | About | Goes into |
| --- | --- | --- |
| Spec | Title, stories served, what's in and out, key acceptance criteria | `spec.md` |
| Plan | Design within the tech stack, contracts (APIs, events, settings), constitution articles it touches | `plan.md` |
| Tasks | Groups, order, what can run in parallel | `tasks.md` |

Don't invent requirements the user didn't confirm: put them under `## Open questions` in `spec.md`.

A spec can be reviewed after the spec round alone: with `Status: Draft`, `scripts/check_specs.py` needs only
`spec.md` (its `Status:` line and acceptance criteria). When the spec round is done and its questions are answered but
no plan is written yet, the status is `Ready`, checked the same way. From `In progress` on, `plan.md` and `tasks.md`
must be there and pass every check; several specs can be drafted ahead this way, each in its own folder. The statuses
are `Draft`, `Ready`, `In progress` and `Done`; the checker refuses any other.

### 3. Write the three files

| File | Holds |
| --- | --- |
| `spec.md` | `Status:` line, summary, the roadmap items covered, user stories, acceptance criteria `AC-01`, `AC-02`, … (each one testable), out of scope, dependencies, open questions |
| `plan.md` | Approach, the **constitution check** (every article answered; Pass is `Yes`, `—` or `Exception (<reason>)`), design, checks to run, risks |
| `tasks.md` | Groups of `- [ ] T001 [P] description (AC-01)` lines and a Traceability table: every AC has a task, every task names an AC |

If a constitution row would be `No`, raise it with the user; don't write a failing plan. `scripts/check_specs.py`
fails CI on a missing AC, an untraced task or an unanswered article.

### 4. Record decisions

When an answer settles something architectural, add it to `product/decisions.md` after the user confirms: an index
row, a `## D-NNN — <Title>` section (**Decision.**, **Why.**, **Rejected.**, **Source.**), a Q&A row and the
`Last updated` date. Never change an accepted decision silently: amend it with a new decision that says why.

### 5. Implement

1. Work through `tasks.md` in order; tick each task `- [x]` when it's done.
2. Each AC is proven by an automated test or check that the task names. A bug fix starts with a test that fails.
3. Each group leaves the project building and its tests passing.
4. A new test or check gets a row in `docs/testing/README.md`; a new trust boundary or secret gets a row in
   `docs/threat-model.md`.

### 6. Finish

1. Every task is ticked except "CI green"; `python3 -I scripts/check_specs.py` passes (it allows that one open).
2. Run the local checks (`CONTRIBUTING.md`, Build and test) and the manual checks the change needs.
3. Set `Status: Done` in `spec.md`; tick the covered items in `product/roadmap.md`.
4. Commit `Finish NNN: <Title>`, push the branch, open a pull request to `master` with the template's
   sections filled in.
5. Wait for CI. Fix every failure on the branch; never re-run to get past a real failure. Then tick "CI green".

### 7. Merge

With `merge: person` (see Settings), stop here: say the PR is ready, with its checks, and a person merges it.

With `merge: agent`, the agent that wrote the spec merges the pull request (`gh pr merge --merge`) when all of these
hold:

1. Every CI check passes.
2. GitHub reports the PR `MERGEABLE` against the current `master`. Conflicts are fixed on the branch.
3. `tasks.md` is ticked, "CI green" included, and the local and manual checks the work needs have passed.
4. Any PR it depends on is merged first (the order is in the PR description).

After a merge, merge `master` into the other open PRs only where they now conflict. Never use `--admin`,
never bypass a failing check, never merge by pushing to `master`. Say what was merged.

### 8. Changelog

After a merge, `CHANGELOG.md` gets an entry for the spec (date, number, title, what changed for users, decisions) in a
pull request of its own, and its `<!-- last-commit: SHA -->` line moves to the merged commit.

### Changes without a spec

Typos, docs, dependency updates and a bug fix with its regression test don't need a spec. They still go through a
branch, a pull request and green CI.

## Rules the tools enforce

| Rule | Enforced by |
| --- | --- |
| No commit on `master`, no push to it, no force push | `.githooks/pre-commit`, `.githooks/pre-push`, the agent hook |
| No `--no-verify`, no turning the git hooks off, no `--admin` merge | The agent hook |
| No attribution lines (`Co-Authored-By:` trailers, "Generated with" lines) in commits or PRs | `.githooks/commit-msg`, `.githooks/pre-push`, the agent hook, the CI `attribution` step |
| Every manifest has its lockfile; no floating versions | `.githooks/pre-commit`, the CI `lockfiles` step |
| Every action pinned to a full commit SHA with a `# vX.Y.Z` comment | The CI `action pins` step |
| Every AC traced to a task; every constitution article answered | The CI `specs` step |
| Every name in `.github/required-checks` is a pull-request job | The CI `required checks` step |
| `merge: person` means no `gh pr merge` by an agent | The agent hook |
| Branch protection is set by a developer, never an agent | The agent hook refuses `scripts/protect_branch.py` (but `--dry-run`) and `gh api` changes to branch protection |

Turn the guards on once per clone:

1. `git config core.hooksPath .githooks`
2. For a coding agent with pre-tool hooks: merge `scripts/agent-settings.json` into the agent's project settings
   file. It runs `scripts/guard.py agent-hook` before every shell command and blocks (exit 2) what the rules forbid.

A refusal from a guard means change the action, not the guard. A guard rule changes only through a decision.

## Branch protection

GitHub enforces the same rules on the server once a developer turns branch protection on. A developer runs this,
never an agent, after the first push (`--dry-run` prints the `gh api` calls first):

```sh
python3 -I scripts/protect_branch.py
```

It requires a pull request and every check in `.github/required-checks` on `master`, and refuses force
pushes and deleting the branch. A part that adds a required job adds its name to that file.

## Commits and pull requests

- Work on branches (`NNN-<slug>`, or a short name for a change without a spec); open pull requests to
  `master`.
- Short imperative subjects: `Add the lockfile check`. Spec-finishing commits: `Finish NNN: <Title>`.
- Stage files by name, not `git add -A`. Never commit secrets (`.env`, keys, tokens).
- Commits and PRs carry no attribution lines and no links to tool sessions.
- An agent posts nothing outside this repository's own pull requests: no issues, comments or posts on other projects
  or services. It drafts the text for a person instead.
- Before saying a PR is ready, check its CI (`gh pr checks N`) and that it is `MERGEABLE`.

## Writing docs

Short and specific: tables for comparisons, numbered lists for steps, one idea per bullet. Keep the existing formats
of `product/` and spec files.
