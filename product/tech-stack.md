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
| To-dos | In memory (`backend/internal/store`, `store.Store`), each change saved to one JSON file (`backend/internal/filestore`, `DATA_FILE`, default `$XDG_DATA_HOME/todo/todos.json` or `~/.local/share/todo/todos.json`; `none` for memory only) | — |
| API contract | `contract/openapi.yaml` (OpenAPI 3.1) and `contract/examples/` (D-004) | — |

## Limits

| Limit | Default | Where it is set |
| --- | --- | --- |
| Backend listen address | `127.0.0.1:8080` (`HOST`, `PORT` 1–65535) | `backend/internal/config/` |
| Backend read timeout | 10 s (`READ_TIMEOUT_SECONDS`, 1–300), headers and body | `backend/internal/config/` |
| Backend write timeout | 10 s (`WRITE_TIMEOUT_SECONDS`, 1–300) | `backend/internal/config/` |
| Backend idle timeout | 60 s (`IDLE_TIMEOUT_SECONDS`, 1–3600) | `backend/internal/config/` |
| Host names the backend answers | `localhost`, `127.0.0.1`, `::1` and `HOST` (`ALLOWED_HOSTS`, 1–16 names or addresses) | `backend/internal/config/` |
| Data file size | `MAX_TODOS` × (4 × `MAX_TITLE_LENGTH` + 256) + 1024 bytes (about 1 MB at the defaults) | `backend/internal/filestore/` |
| Backend header size | 16 KiB | `backend/cmd/server/main.go` |
| Frontend JavaScript budget | 80 kB gzip | `frontend/scripts/check-dist.ts` |
| Frontend CSS budget | 5 kB gzip | `frontend/scripts/check-dist.ts` |
| To-do title length | 200 characters (`MAX_TITLE_LENGTH`, 1–1000) | `backend/internal/config/` |
| Request body size | 4096 bytes (`MAX_BODY_BYTES`, 256–65536) | `backend/internal/config/` |
| To-do count | 1000 (`MAX_TODOS`, 1–100000) | `backend/internal/config/` |
| Browser origins | Vite dev and preview (`ALLOWED_ORIGINS`, 1–16 origins or `none`) | `backend/internal/config/` |
