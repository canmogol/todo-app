#!/bin/sh
# Runs a built binary through the command-line contract (README.md, Exit codes) without a server: the help texts
# against the golden files in testdata/golden/, --version against scripts/version.sh, exit 1 for an API that can't be
# reached or the output can't be written, and exit 2 for every kind of bad usage. scripts/smoke-backend.sh runs the
# commands against the real backend.
# Usage: scripts/smoke.sh BIN
set -eu
[ $# -eq 1 ] || { echo "usage: scripts/smoke.sh BIN" >&2; exit 2; }
bin=$1
name="todo"
cli=$(cd "$(dirname "$0")/.." && pwd)
golden="$cli/testdata/golden"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fails=0
# Nothing listens on port 1 of the loopback address: connections are refused at once.
unreachable=http://127.0.0.1:1

# expect CODE WANT ARGS...: the exit code, and stdout equal to the file WANT; with WANT "-", stdout empty and a
# message on stderr. TODO_API_URL is unset, so a value from the caller's environment can't change the result.
expect() {
  code=$1 want=$2
  shift 2
  set +e
  (unset TODO_API_URL; "$bin" "$@") >"$work/out" 2>"$work/err" </dev/null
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

expect 0 "$golden/help.txt" --help
for cmd in add list "done" undo rm; do
  expect 0 "$golden/$cmd-help.txt" "$cmd" --help
done
expect 0 "$work/version" --version

# Exit 1: the command ran, but the API can't be reached; the message names the URL.
expect 1 - --api-url "$unreachable" list
if grep -q "GET $unreachable/api/todos" "$work/err"; then
  echo "ok   the message names the URL"
else
  echo "FAIL the message doesn't name the URL: $(cat "$work/err")" >&2
  fails=$((fails + 1))
fi
expect 1 - --api-url "$unreachable" --json add Buy milk

# Exit 2: bad usage, before any request.
expect 2 -
expect 2 - add
expect 2 - add ""
expect 2 - list extra
expect 2 - "done"
expect 2 - undo 1 2
expect 2 - rm ""
expect 2 - --no-such-flag
expect 2 - no-such-command
expect 2 - --api-url ftp://127.0.0.1 list
expect 2 - --api-url "http://user:pw@127.0.0.1:8080" list
expect 2 - --api-url "http://192.0.2.1:8080" list
expect 2 - --timeout 0s list
expect 2 - --timeout 61s list

# Exit 1: the output can't be written (help and version included).
if [ -w /dev/full ]; then
  for args in --version --help; do
    set +e
    "$bin" "$args" >/dev/full 2>"$work/err" </dev/null
    got=$?
    set -e
    if [ "$got" = 1 ] && grep -q "writing the output" "$work/err"; then
      echo "ok   $name $args >/dev/full (exit 1)"
    else
      echo "FAIL $name $args >/dev/full: exit $got, expected 1 with a message" >&2
      fails=$((fails + 1))
    fi
  done
fi

[ "$fails" = 0 ] || { echo "smoke: $fails failed" >&2; exit 1; }
echo "smoke: pass"
