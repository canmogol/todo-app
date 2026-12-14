# To Do — CLI

`todo`, the command-line program: Go with [cobra](https://github.com/spf13/cobra), built as one static binary
for linux-amd64 and linux-arm64. It manages the list through the To Do API (`../backend/`, contract in
`../contract/`).

## Use

```sh
todo add Buy milk          # added 1: Buy milk
todo list                  # [ ] 1  Buy milk
todo done 1                # done 1: Buy milk
todo undo 1                # open 1: Buy milk
todo rm 1                  # removed 1
todo --json list           # {"todos":[{"id":"1","title":"Buy milk","done":false,"createdAt":"..."}]}
todo --version             # todo 0.1.0
todo --help                # and todo COMMAND --help
```

| Command | Request | Prints | With `--json` |
| --- | --- | --- | --- |
| `add <title>...` | `POST /api/todos`, the words joined by spaces | `added <id>: <title>` | The `Todo` |
| `list` | `GET /api/todos` | `[ ] <id>  <title>` or `[x] <id>  <title>` per item; `no to-dos` | `{"todos": [...]}` |
| `done <id>` | `PATCH /api/todos/{id}` `{"done": true}` | `done <id>: <title>` | The `Todo` |
| `undo <id>` | `PATCH /api/todos/{id}` `{"done": false}` | `open <id>: <title>` | The `Todo` |
| `rm <id>` | `DELETE /api/todos/{id}` | `removed <id>` | `{"removed": "<id>"}` |

IDs are the API's, as it gives them. Text output shows control, format and bidirectional characters in titles as
`\uXXXX`, so a title can't change the terminal; `--json` output is one line of JSON.

### Settings

| Setting | Default | Meaning |
| --- | --- | --- |
| `--api-url URL` | `TODO_API_URL`, else `http://127.0.0.1:8080` | The API's base URL: `http://` or `https://`, a host, maybe a path; no credentials, query or fragment |
| `TODO_API_URL` | — | The API URL when `--api-url` isn't given (an empty value counts as unset) |
| `--insecure` | off | Allow plain `http://` to a host that isn't this machine (`localhost`, `127.0.0.0/8`, `::1`); without it that is refused (D-011) |
| `--timeout D` | `5s` | How long one request may take, answer included: `1s` to `60s` |
| `--json` | off | Print the result as one line of JSON |

The CLI follows no redirects, reads at most 1 MiB of an answer, and retries nothing.

### Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Done |
| 1 | The command ran and failed: the API refused it (its message goes to stderr), the API couldn't be reached, was slower than `--timeout`, redirected or answered outside the contract (one line naming the URL), or the output couldn't be written |
| 2 | Bad usage, before any request: no command, an unknown command or flag, a missing or extra argument, an empty title or id, a refused API URL, a `--timeout` out of range. The message and the command's usage go to stderr |

Errors go to stderr, results to stdout; on an error stdout stays empty. The tests, `scripts/smoke.sh` and
`scripts/smoke-backend.sh` check every code.

## Layout

| Path | What |
| --- | --- |
| `main.go` | Connects the commands to the process: arguments, environment, streams, exit code |
| `internal/cli/` | The commands, flags and output; `architecture_test.go` holds the module's import and `os.Exit` rules |
| `internal/client/` | The one package that reaches the network: URL checks, requests, answer parsing; its contract test replays `../contract/examples/` |
| `VERSION` | The one place the version lives; `main.go` embeds it and a release tag must match it |
| `testdata/golden/` | The help texts the binary must print; `go test . -update` rewrites them |
| `internal/cli/testdata/list.golden` | The text `list` prints; `go test ./internal/cli -update` rewrites it |
| `scripts/` | `check.sh` (every CI check), `build.sh`, `smoke.sh`, `smoke-backend.sh`, `nightly.sh` and the release scripts |

## Build and test

Go as `go.mod` names it. `staticcheck` and `govulncheck` are tools of this module (`go tool …`), pinned in `go.sum`.

```sh
scripts/check.sh           # tidy, verify, gofmt, vet, staticcheck, govulncheck, tests with -race, build, smoke runs
scripts/build.sh           # dist/todo
scripts/smoke-backend.sh dist/todo   # the binary against the backend, built from ../backend, on 127.0.0.1
scripts/release-check.sh   # the archive, SHA256SUMS and install.sh against the local build
scripts/nightly.sh 1m      # fuzzing (FuzzParseAnswer), as the nightly job runs it
```

## Install a release

```sh
curl -fsSLO https://github.com/canmogol/todo-app/releases/latest/download/install.sh
sh install.sh --require-attestation
```

`install.sh` checks the archive's SHA-256 and, with `gh` logged in, its build provenance attestation; see
`cli/docs/releasing.md`.
