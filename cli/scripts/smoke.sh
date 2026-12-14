#!/bin/sh
# Runs a built binary through the command-line contract (README.md, Exit codes): the help texts against the golden
# files in testdata/golden/, --version against scripts/version.sh, a greeting in text and JSON, and each exit code.
# Usage: scripts/smoke.sh BIN
set -eu
[ $# -eq 1 ] || { echo "usage: scripts/smoke.sh BIN" >&2; exit 2; }
bin=$1
name="to-do"
cli=$(cd "$(dirname "$0")/.." && pwd)
golden="$cli/testdata/golden"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fails=0

# expect CODE WANT ARGS...: the exit code, and stdout equal to the file WANT; with WANT "-", stdout empty and a
# message on stderr.
expect() {
  code=$1 want=$2
  shift 2
  set +e
  "$bin" "$@" >"$work/out" 2>"$work/err" </dev/null
  got=$?
  set -e
  if [ "$got" != "$code" ]; then
    echo "FAIL $name $*: exit $got, expected $code" >&2
    sed 's/^/     /' "$work/err" >&2
    fails=$((fails + 1))
  elif [ "$want" = - ] && { [ -s "$work/out" ] || [ ! -s "$work/err" ]; }; then
    echo "FAIL $name $*: expected no output and a message on stderr" >&2
    fails=$((fails + 1))
  elif [ "$want" != - ] && ! diff -u "$want" "$work/out" >&2; then
    echo "FAIL $name $*: output differs from $want" >&2
    fails=$((fails + 1))
  else
    echo "ok   $name $* (exit $code)"
  fi
}

printf '%s %s\n' "$name" "$("$cli/scripts/version.sh")" >"$work/version"
printf 'Hello, Ada!\n' >"$work/hello"
printf '{"greeting":"Hello, Ada!"}\n' >"$work/json"

expect 0 "$golden/help.txt" --help
expect 0 "$golden/hello-help.txt" hello --help
expect 0 "$work/version" --version
expect 0 "$work/hello" hello --name Ada
expect 0 "$work/json" hello --name Ada --json
expect 2 -
expect 2 - hello
expect 2 - hello --name ""
expect 2 - hello --name Ada extra
expect 2 - --no-such-flag
expect 2 - no-such-command

# Exit 1: the command ran but couldn't write its output.
if [ -w /dev/full ]; then
  set +e
  "$bin" hello --name Ada >/dev/full 2>"$work/err" </dev/null
  got=$?
  set -e
  if [ "$got" = 1 ] && [ -s "$work/err" ]; then
    echo "ok   $name hello --name Ada >/dev/full (exit 1)"
  else
    echo "FAIL $name hello --name Ada >/dev/full: exit $got, expected 1 with a message" >&2
    fails=$((fails + 1))
  fi
fi

[ "$fails" = 0 ] || { echo "smoke: $fails failed" >&2; exit 1; }
echo "smoke: pass"
