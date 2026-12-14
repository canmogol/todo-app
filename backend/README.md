# To Do — Backend (Go)

The To Do API (spec 002) on Go's standard library (`net/http`), no framework. The contract it follows is in
`../contract/` (OpenAPI plus replayed examples, D-004).

## Layout

| Path | What it is |
| --- | --- |
| `cmd/server/` | `main`: reads the settings, picks the store, serves, stops cleanly on SIGINT or SIGTERM |
| `internal/api/` | The handlers, request decoding and validation, the error shape, CORS; the contract test |
| `internal/store/` | The `Store` interface and its in-memory implementation; no HTTP, no JSON |
| `internal/config/` | The one package that reads the environment; every limit has a default and a range |
| `internal/archtest/` | The architecture test |
| `check.sh` | Every check CI runs on a pull request |

## The API

| Method and path | Body | Success | Errors |
| --- | --- | --- | --- |
| `GET /api/todos` | — | 200 `{"todos": [Todo, ...]}`, creation order | — |
| `POST /api/todos` | `{"title": "..."}` | 201 `Todo`, `Location: /api/todos/{id}` | 400, 409, 413, 415 |
| `PATCH /api/todos/{id}` | `{"done": true}` or `{"done": false}` | 200 `Todo` | 400, 404, 413, 415 |
| `DELETE /api/todos/{id}` | — | 204 | 404 |
| `GET /health` | — | 200 `{"status": "ok"}` | — |
| `OPTIONS` (CORS preflight) | — | 204 | — |

`Todo` is `{"id", "title", "done", "createdAt"}`. Every error is `{"error": {"code", "message", "field"?}}`; codes:
`invalid_json`, `invalid_field`, `unknown_field`, `body_too_large`, `unsupported_media_type`, `not_found`,
`method_not_allowed`, `limit_reached`. Unknown paths are 404 and other methods 405 with `Allow`, in the same shape.

## Run and check

Needs the Go version named in `go.mod`.

```sh
backend/check.sh                       # gofmt, go mod verify, go vet, staticcheck, build, go test -race
go -C backend run ./cmd/server         # serves on 127.0.0.1:8080
curl -s -H 'Content-Type: application/json' -d '{"title": "Buy milk"}' localhost:8080/api/todos
curl -s localhost:8080/api/todos
go -C backend tool govulncheck ./...   # known vulnerabilities, as the nightly job runs it
go -C backend test -run '^$' -fuzz '^FuzzCreateTodo$' -fuzztime 30s ./internal/api
```

## Settings

| Variable | Default | Range |
| --- | --- | --- |
| `HOST` | `127.0.0.1` | An IP address or a host name; `0.0.0.0` in a container (D-007) |
| `PORT` | 8080 | 1–65535 |
| `MAX_TITLE_LENGTH` | 200 | 1–1000 characters, after trimming |
| `MAX_BODY_BYTES` | 4096 | 256–65536 bytes |
| `MAX_TODOS` | 1000 | 1–100000 to-dos |
| `ALLOWED_ORIGINS` | `http://localhost:5173,http://localhost:4173` | 1–16 comma-separated `http(s)://host[:port]` origins, or `none`; `*` is refused (D-009) |
| `READ_TIMEOUT_SECONDS` | 10 | 1–300 |

A value outside its range stops the server at start with a message naming the setting. There is no authentication:
anything that reaches `HOST:PORT` can read and change the list.

## Rules the architecture test enforces

| Only in | What |
| --- | --- |
| `internal/process/` | `os/exec`: processes start with argument lists, never a shell string |
| `internal/config/` | `os.Getenv`, `os.LookupEnv`, `os.Environ` |
| `internal/outbound/` | Outbound HTTP (`http.Client`, `http.Get`, ...) and `net.Dial` |
| `cmd/server/` | `store.Memory`, `store.NewMemory`: the handlers see only the `store.Store` interface |

`internal/store/` imports no `net`, `net/http`, `encoding/json` or `internal/api`.

The tools (`staticcheck`, `govulncheck`) are `tool` lines in `go.mod`, so `go.sum` pins them and Dependabot moves
them.
