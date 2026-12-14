# To Do — CLI

`to-do`, the command-line program: Go with [cobra](https://github.com/spf13/cobra), built as one static
binary for linux-amd64 and linux-arm64.

## Use

```sh
to-do hello --name Ada          # Hello, Ada!
to-do hello --name Ada --json   # {"greeting":"Hello, Ada!"}
to-do --version                 # to-do 0.1.0
to-do --help
```

### Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Done |
| 1 | The command ran and failed, for example writing its output |
| 2 | Bad usage: no command, an unknown command or flag, a missing or empty `--name`, extra arguments |

Errors go to stderr, results to stdout. `scripts/smoke.sh` and the tests check every code.

## Layout

| Path | What |
| --- | --- |
| `main.go` | Connects the commands to the process: arguments, streams, exit code |
| `internal/cli/` | The commands; `architecture_test.go` keeps process exits, child processes and network out of it |
| `VERSION` | The one place the version lives; `main.go` embeds it and a release tag must match it |
| `testdata/golden/` | The help texts the binary must print; `go test . -update` rewrites them |
| `scripts/` | `check.sh` (every CI check), `build.sh`, `smoke.sh`, `nightly.sh` and the release scripts |

## Build and test

Go as `go.mod` names it. `staticcheck` and `govulncheck` are tools of this module (`go tool …`), pinned in `go.sum`.

```sh
scripts/check.sh           # tidy, verify, gofmt, vet, staticcheck, govulncheck, tests with -race, build, smoke run
scripts/build.sh           # dist/to-do
scripts/release-check.sh   # the archive, SHA256SUMS and install.sh against the local build
scripts/nightly.sh 1m      # fuzzing, as the nightly job runs it
```

## Install a release

```sh
curl -fsSLO https://github.com/canmogol/todo-app/releases/latest/download/install.sh
sh install.sh --require-attestation
```

`install.sh` checks the archive's SHA-256 and, with `gh` logged in, its build provenance attestation; see
`cli/docs/releasing.md`.
