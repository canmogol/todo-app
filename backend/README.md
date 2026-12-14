# To Do — Backend (Go)

The To Do API (spec 002) on Go's standard library (`net/http`), no framework, with the list kept in a file across
restarts and every request's `Host` checked (spec 005). The contract it follows is in
`../contract/` (OpenAPI plus replayed examples, D-004).

## Layout

| Path | What it is |
| --- | --- |
| `cmd/server/` | `main`: reads the settings, picks the store, serves with every timeout set, stops cleanly on SIGINT or SIGTERM |
| `internal/api/` | The handlers, request decoding and validation, the error shape, CORS; the contract test |
| `internal/store/` | The `Store` interface and its in-memory implementation, which can hand every change to a save function first; the title rule; no HTTP, no JSON, no files |
| `internal/filestore/` | The data file: read and checked at start, rewritten atomically on every change, one server at a time |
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
`method_not_allowed`, `limit_reached`, `host_not_allowed`, and `internal` (500, a change the data file couldn't
keep; nothing changed). Unknown paths are 404 and other methods 405 with `Allow`, in the same shape. A request whose
`Host` names a host outside `ALLOWED_HOSTS` is 421 `host_not_allowed` on every path, before anything else.

## Run and check

Needs the Go version named in `go.mod`.

```sh
backend/check.sh                       # gofmt, go mod verify, go vet, staticcheck, build, go test -race
go -C backend run ./cmd/server         # serves on 127.0.0.1:8080, keeps the list in ~/.local/share/todo/todos.json
DATA_FILE=none go -C backend run ./cmd/server   # the list in memory only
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
| `ALLOWED_HOSTS` | `localhost`, `127.0.0.1`, `::1`, plus `HOST` unless it is `0.0.0.0` or `::` | 1–16 comma-separated host names or IP addresses, no ports; `*` and `0.0.0.0` are refused |
| `DATA_FILE` | `$XDG_DATA_HOME/todo/todos.json`, else `$HOME/.local/share/todo/todos.json` | An absolute path, or `none` to keep the list in memory only |
| `READ_TIMEOUT_SECONDS` | 10 | 1–300: reading a request's headers and body |
| `WRITE_TIMEOUT_SECONDS` | 10 | 1–300: handling a request and writing its answer |
| `IDLE_TIMEOUT_SECONDS` | 60 | 1–3600: a kept-alive connection waiting for its next request |

Headers are limited to 16 KiB (431 past it). A value outside its range, or a setting that is set but empty, stops the
server at start with a message naming the setting.

## The data file

| What | How |
| --- | --- |
| Format | One JSON object: `{"version": 1, "last": N, "todos": [{"id", "title", "done", "createdAt"}, ...]}`, indented; `last` is the highest ID given, so IDs are never reused, across restarts too |
| A change | The whole file is written to a temporary file in the same folder (mode 0600), flushed, renamed over the old one, then the folder is flushed: a crash leaves the old list or the new one. A change the file can't keep is a 500 and nothing changes |
| At start | A missing file and folder (0700) are created. The server refuses to start on a symbolic link, anything but a regular file, a mode that lets others read or write it, a file another server holds (`todos.json.lock`), and content that isn't a list the limits allow; it never rewrites such a file |
| Platforms | Linux and macOS (`flock`, `O_NOFOLLOW`) | There is no authentication:
anything that reaches `HOST:PORT` can read and change the list.

## Rules the architecture test enforces

| Only in | What |
| --- | --- |
| `internal/process/` | `os/exec`: processes start with argument lists, never a shell string |
| `internal/config/` | `os.Getenv`, `os.LookupEnv`, `os.Environ` |
| `internal/outbound/` | Outbound HTTP (`http.Client`, `http.Get`, ...) and `net.Dial` |
| `cmd/server/` | `store.Memory`, `store.NewMemory`, `store.NewSaved` and `internal/filestore`: the handlers see only the `store.Store` interface |

`internal/store/` imports no `net`, `net/http`, `encoding/json`, `os`, `internal/api` or `internal/filestore`;
`internal/filestore/` imports no `net`, `net/http` or `internal/api`.

The tools (`staticcheck`, `govulncheck`) are `tool` lines in `go.mod`, so `go.sum` pins them and Dependabot moves
them.
