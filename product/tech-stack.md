# To Do — Tech Stack

Technologies and default limits. A plan must use these; changing one needs a decision in `decisions.md`.

Last updated: 2026-12-14

## Parts

| Part | Stack | Folder |
| --- | --- | --- |
| Backend | Go, standard library `net/http` (no framework) | `backend/` |
| Frontend | TypeScript (strict), React, Vite; Vitest and Playwright | `frontend/` |
| CLI | Go with cobra, one static binary | `cli/` |

## Versions

The pinned versions live in the part's own files; this table says where.

| Tool | Version | Pinned in |
| --- | --- | --- |
| Go (backend and CLI) | 1.27.5 | `backend/go.mod`, `cli/go.mod` (`go` line) |
| staticcheck, govulncheck | as locked | `tool` lines in each `go.mod`, `go.sum` |
| cobra | 1.10.2 | `cli/go.mod` |
| Node | 26.15.0 | `frontend/.nvmrc` |
| React | 19.3.1 | `frontend/package.json`, `package-lock.json` |
| Vite | 8.4.3 | `frontend/package.json`, `package-lock.json` |
| TypeScript | 6.0.3 | `frontend/package.json`, `package-lock.json` |
| Playwright | 1.66.0 (Chromium in CI) | `frontend/package.json`, `package-lock.json` |

## Common tools

| Tool | Use | Version |
| --- | --- | --- |
| GitHub Actions on `ubuntu-24.04` | CI | — |
| Python 3 (standard library only) | `scripts/`: checks and guards | 3.12+ |
| shellcheck | Shell scripts and git hooks | v0.12.0 |
| actionlint | Workflows | 1.7.12 |
| ruff | Python scripts | 0.17.6 |

## Data

| What | Where | Until |
| --- | --- | --- |
| To-dos | In memory, behind a store interface in the backend | Phase 4 adds a file-backed store behind the same interface |

## Limits

| Limit | Default | Where it is set |
| --- | --- | --- |
| Backend read timeout | 10 s (`READ_TIMEOUT_SECONDS`, 1–300) | `backend/internal/config/` |
| Backend header size | 16 KiB | `backend/cmd/server/main.go` |
| Frontend JavaScript budget | 80 kB gzip | `frontend/scripts/check-dist.ts` |
| Frontend CSS budget | 5 kB gzip | `frontend/scripts/check-dist.ts` |
| To-do title length, request body size, item count | Set by spec 002 | `backend/internal/config/` |
