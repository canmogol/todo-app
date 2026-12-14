#!/bin/sh
# Every check the cli CI job runs, in its order; the same commands run locally. Stops at the first failure.
set -eu
cd "$(dirname "$0")/.."
step() { printf '\n== %s\n' "$*"; }

step "go mod tidy: go.mod and go.sum are complete and minimal"
go mod tidy -diff
step "go mod verify: the module cache matches go.sum"
go mod verify
step "gofmt -l"
unformatted=$(gofmt -l .)
[ -z "$unformatted" ] || { echo "gofmt: run gofmt -w on:"; echo "$unformatted"; exit 1; }
step "go vet"
go vet ./...
step "staticcheck"
go tool staticcheck ./...
step "govulncheck: known vulnerabilities in reachable code"
go tool govulncheck ./...
step "tests, with the race detector"
CGO_ENABLED=1 go test -race -count=1 ./...
step "build"
bin=$(scripts/build.sh)
step "reproducible: a second build has the same SHA-256"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
again=$(scripts/build.sh "$tmp/todo")
[ "$(sha256sum <"$bin")" = "$(sha256sum <"$again")" ] || { echo "two builds of one tree differ"; exit 1; }
echo "same SHA-256: $(sha256sum <"$bin" | cut -c1-16)…"
step "smoke run of the binary"
scripts/smoke.sh "$bin"
step "smoke run against the backend, built from ../backend, on 127.0.0.1"
scripts/smoke-backend.sh "$bin"
