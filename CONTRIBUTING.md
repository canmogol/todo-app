# Contributing to To Do

Thanks for helping. To Do is planned with spec-driven development: the docs in this repository are the
source of truth. `AGENTS.md` has the full flow; this file is the short version plus how to build and check.

## Before you start

1. Read `product/constitution.md`. Every change must follow it.
2. Check `product/decisions.md`. Don't contradict an accepted decision (`D-NNN`); open an issue to propose a change.
3. Find or open an issue for the work, so it can be matched to an item in `product/roadmap.md`.
4. Turn the guards on: `git config core.hooksPath .githooks`.

## How a change is made

1. Every feature has a spec folder `specs/NNN-<slug>/` with `spec.md`, `plan.md` and `tasks.md`, copied from
   `specs/000-template/`. No production code without one.
2. Work on a branch named after the spec (`NNN-<slug>`) and open a pull request to `master`.
3. Tick tasks in `tasks.md` as they are done; each task names the acceptance criteria (`AC-NN`) it proves.
4. Small fixes (typos, docs, a bug with a regression test) don't need a spec.

## Build and test

The common checks need Python 3.12+ and git. Each part's `README.md` lists its own commands.

```sh
python3 -m unittest discover -s scripts/tests -t scripts/tests   # the scripts' own tests
python3 -I scripts/check_specs.py                                # every AC traced, every article answered
python3 -I scripts/check_action_pins.py                          # every action pinned
python3 -I scripts/check_lockfiles.py                            # every manifest locked
python3 -I scripts/check_required_checks.py                      # branch protection names real jobs
scripts/e2e.sh                                                   # the backend, the CLI and the page together (Go, Node, Chromium)
```

Linters, as CI runs them (install shellcheck, actionlint and ruff first):

```sh
shellcheck -S warning $(git ls-files '*.sh' '.githooks/*')
SHELLCHECK_OPTS="-S warning" actionlint
ruff check scripts
```

## What CI checks

| Check | Fails on |
| --- | --- |
| shellcheck, actionlint, ruff | Their findings |
| Script tests | A check or guard that no longer does what its tests say |
| Action pins | A `uses:` not pinned to a full commit SHA with `# vX.Y.Z` |
| Lockfiles | A manifest without its lockfile, a floating version |
| Specs | An untraced AC, an unanswered constitution article, a Done spec with open tasks |
| Required checks | A name in `.github/required-checks` that no pull-request job has |
| Attribution | An attribution line in the PR's commits, title or body |
| End-to-end (`e2e` job) | The page, the CLI and the backend not sharing one list across a restart; a foreign `Host` answered |

`docs/testing/README.md` lists every test and check, the parts' included. A finding that is right in general but wrong
in one place is suppressed in that place with a comment that says why.

### Pinned actions

Every `uses:` that isn't a local `./` action names a full commit SHA with its release as a comment:
`uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1`. A tag can be moved to other code; a
commit can't. Dependabot moves the SHA and the comment together. To add or update one by hand:

1. Find the tag's object: `gh api repos/OWNER/REPO/git/ref/tags/vX.Y.Z --jq .object`.
2. If `type` is `tag` (an annotated tag), read its commit: `gh api repos/OWNER/REPO/git/tags/SHA --jq .object.sha`.
3. Put the 40-hex commit SHA after `@` and `# vX.Y.Z` after it, everywhere the action is used.
4. Run `python3 -I scripts/check_action_pins.py`.

## Commits and pull requests

- Short imperative subjects: `Add the lockfile check`.
- One focused change per pull request; fill in the template's sections.
- No attribution lines (`Co-Authored-By:` trailers for tools, "Generated with" lines). A person who co-wrote a commit
  can be listed in `.guard/co-authors`.

## Security issues

Don't report them in public. See `SECURITY.md`.
