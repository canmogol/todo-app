#!/bin/sh
# The backend's checks, as CI runs them on every pull request: formatting, module checksums, go vet, staticcheck, the
# build, and the tests with the race detector (fuzz seeds included). Run it from anywhere: backend/check.sh
set -eu
cd "$(dirname "$0")"

echo "== gofmt"
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  echo "these files need gofmt -w:" >&2
  echo "$unformatted" >&2
  exit 1
fi

echo "== go mod verify"
go mod verify

echo "== go vet"
go vet ./...

echo "== staticcheck"
go tool staticcheck ./...

echo "== go build"
go build ./...

echo "== go test -race"
go test -race -count=1 -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | tail -n 1
