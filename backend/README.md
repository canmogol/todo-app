# To Do — Backend (Go)

An HTTP server on Go's standard library (`net/http`), no framework.

## Layout

| Path | What it is |
| --- | --- |
| `cmd/server/` | `main`: reads the settings, serves, stops cleanly on SIGINT or SIGTERM |
| `internal/api/` | The handlers: `GET /health`, `GET /api/hello?name=X` |
| `internal/config/` | The one package that reads the environment; every limit has a default and a range |
| `internal/archtest/` | The architecture test |
| `check.sh` | Every check CI runs on a pull request |

## Run and check

Needs the Go version named in `go.mod`.

```sh
backend/check.sh                       # gofmt, go mod verify, go vet, staticcheck, build, go test -race
go -C backend run ./cmd/server         # serves on :8080
curl -s 'localhost:8080/api/hello?name=Ada'
go -C backend tool govulncheck ./...   # known vulnerabilities, as the nightly job runs it
go -C backend test -run '^$' -fuzz '^FuzzGreeting$' -fuzztime 30s ./internal/api
```

## Settings

| Variable | Default | Range |
| --- | --- | --- |
| `PORT` | 8080 | 1–65535 |
| `MAX_NAME_LENGTH` | 64 | 1–1024 characters |
| `READ_TIMEOUT_SECONDS` | 10 | 1–300 |

## Rules the architecture test enforces

| Only in | What |
| --- | --- |
| `internal/process/` | `os/exec`: processes start with argument lists, never a shell string |
| `internal/config/` | `os.Getenv`, `os.LookupEnv`, `os.Environ` |
| `internal/outbound/` | Outbound HTTP (`http.Client`, `http.Get`, ...) and `net.Dial` |

The tools (`staticcheck`, `govulncheck`) are `tool` lines in `go.mod`, so `go.sum` pins them and Dependabot moves
them.
