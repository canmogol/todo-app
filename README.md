# To Do

A small To Do app with a web UI, an HTTP API and a CLI, for one person first.

## Layout

| Path | What it is |
| --- | --- |
| `backend/` | Backend: go |
| `frontend/` | Frontend: react-vite |
| `cli/` | CLI: go |
| `product/` | Mission, roadmap, user stories, tech stack, constitution, decisions |
| `specs/` | One folder per feature: `spec.md`, `plan.md`, `tasks.md`; `000-template/` to copy |
| `docs/` | Testing index, threat model |
| `scripts/` | Checks and guards, with their tests |
| `.githooks/` | Git hooks that run the guards |

## Start here

1. `git config core.hooksPath .githooks`
2. Read `AGENTS.md` (the spec flow) and `CONTRIBUTING.md` (build and checks).
3. Fill in `product/mission.md`, `product/user-stories.md` and Phase 1 of `product/roadmap.md`.
4. After the first push to GitHub, a developer turns on branch protection: `python3 -I scripts/protect_branch.py`
   (`AGENTS.md`, Branch protection).

## License

MIT; see `LICENSE`.
