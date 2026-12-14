#!/bin/sh
# The nightly checks, too slow for pull requests: fuzzing. A finding is written to internal/client/testdata/fuzz/ and
# fails the run; commit that file with the fix, and every `go test` replays it from then on.
# Usage: scripts/nightly.sh [FUZZTIME]   (default: 5m per fuzz test)
set -eu
cd "$(dirname "$0")/.."
time=${1:-5m}
go test -run '^$' -fuzz '^FuzzParseAnswer$' -fuzztime "$time" ./internal/client
