#!/bin/sh
# Runs a built binary against the real backend: builds it from ../backend, starts it on 127.0.0.1 on a free port with
# MAX_TODOS=2 and its data file in a temporary folder, and runs every command in text and JSON, then the API's refusals (limit_reached, not_found,
# invalid_field), each with its exit code. Nothing leaves the machine.
# Usage: scripts/smoke-backend.sh BIN
set -eu
[ $# -eq 1 ] || { echo "usage: scripts/smoke-backend.sh BIN" >&2; exit 2; }
bin=$1
name="todo"
cli=$(cd "$(dirname "$0")/.." && pwd)
backend=$(cd "$cli/../backend" && pwd)
work=$(mktemp -d)
pid=""
cleanup() {
  if [ -n "$pid" ]; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
  rm -rf "$work"
}
trap cleanup EXIT INT TERM
fails=0

go -C "$backend" build -o "$work/server" ./cmd/server

# start: the server on a random high port; false when it exits (the port was taken) or doesn't answer.
start() {
  port=$(awk -v seed="$$$(date +%N 2>/dev/null || echo 0)" 'BEGIN { srand(seed); print 20000 + int(rand() * 40000) }')
  url="http://127.0.0.1:$port"
  rm -f "$work/todos.json"
  HOST=127.0.0.1 PORT=$port MAX_TODOS=2 DATA_FILE="$work/todos.json" "$work/server" >"$work/server.log" 2>&1 &
  pid=$!
  tries=0
  while [ $tries -lt 100 ]; do
    if ! kill -0 "$pid" 2>/dev/null; then
      wait "$pid" 2>/dev/null || true
      pid=""
      return 1
    fi
    "$bin" --api-url "$url" --timeout 1s list >/dev/null 2>&1 && return 0
    tries=$((tries + 1))
    sleep 0.1 # the server is starting: poll its port every 100 ms, for at most 10 s
  done
  return 1
}
started=0
for attempt in 1 2 3 4 5; do
  if start; then
    started=1
    break
  fi
  echo "smoke-backend: no server on port $port (attempt $attempt)" >&2
done
if [ "$started" != 1 ]; then
  cat "$work/server.log" >&2
  echo "smoke-backend: the backend didn't start" >&2
  exit 1
fi
echo "smoke-backend: the backend answers at $url"

# expect CODE WANT ARGS...: the exit code, and stdout equal to WANT (\n between lines; createdAt values shown as T);
# with CODE 1 or 2, stdout empty and WANT somewhere in stderr.
expect() {
  code=$1 want=$2
  shift 2
  set +e
  (unset TODO_API_URL; "$bin" --api-url "$url" "$@") >"$work/out" 2>"$work/err" </dev/null
  got=$?
  set -e
  sed 's/"createdAt":"[^"]*"/"createdAt":T/g' "$work/out" >"$work/shown"
  if [ "$got" != "$code" ]; then
    echo "FAIL $name $*: exit $got, expected $code" >&2
    sed 's/^/     /' "$work/err" >&2
    fails=$((fails + 1))
  elif [ "$code" = 0 ] && [ "$(cat "$work/shown")" != "$(printf '%b' "$want")" ]; then
    echo "FAIL $name $*: printed" >&2
    sed 's/^/     /' "$work/out" >&2
    echo "     expected $want" >&2
    fails=$((fails + 1))
  elif [ "$code" != 0 ] && { [ -s "$work/out" ] || ! grep -qF -- "$want" "$work/err"; }; then
    echo "FAIL $name $*: expected no output and \"$want\" on stderr, got: $(cat "$work/err")" >&2
    fails=$((fails + 1))
  else
    echo "ok   $name $* (exit $code)"
  fi
}

expect 0 "no to-dos" list
expect 0 '{"todos":[]}' --json list
expect 0 "added 1: Buy milk" add Buy milk
expect 0 '{"id":"2","title":"Water the plants","done":false,"createdAt":T}' --json add "  Water the plants  "
expect 1 "The list already holds 2 to-dos, the most allowed." add One more
expect 0 "done 1: Buy milk" "done" 1
expect 0 "[x] 1  Buy milk\n[ ] 2  Water the plants" list
expect 0 '{"id":"1","title":"Buy milk","done":false,"createdAt":T}' --json undo 1
expect 0 "open 1: Buy milk" undo 1
expect 0 '{"todos":[{"id":"1","title":"Buy milk","done":false,"createdAt":T},{"id":"2","title":"Water the plants","done":false,"createdAt":T}]}' --json list
expect 0 "removed 2" rm 2
expect 1 "There is no to-do with that id." rm 2
expect 1 "There is no to-do with that id." --json "done" 99
expect 1 "The title must be" add "$(printf 'tab\there')"
expect 0 '{"removed":"1"}' --json rm 1
expect 0 "no to-dos" list
expect 2 "plain http://" --api-url "http://192.0.2.1:$port" list

# The environment variable sets the URL when no flag does.
if [ "$(TODO_API_URL=$url "$bin" list)" = "no to-dos" ]; then
  echo "ok   TODO_API_URL=$url $name list"
else
  echo "FAIL TODO_API_URL didn't reach the backend" >&2
  fails=$((fails + 1))
fi

[ "$fails" = 0 ] || { cat "$work/server.log" >&2; echo "smoke-backend: $fails failed" >&2; exit 1; }
echo "smoke-backend: pass"
