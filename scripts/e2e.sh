#!/bin/sh
# The end-to-end check (spec 005): builds the backend binary, the CLI binary and the page from this commit, then runs
# frontend/system/ with Playwright: the page, the CLI and the backend on one list, across a restart of the backend.
# Each part runs with its default settings; only the backend's DATA_FILE points at a temporary folder. Needs Go and
# Node, with Chromium installed for Playwright; port 8080 and 4173 on loopback must be free. Nothing leaves the
# machine. CI's e2e job runs it. Usage: scripts/e2e.sh
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
step() { printf '\n== %s\n' "$*"; }

step "build the backend"
go -C "$root/backend" build -o "$work/todo-server" ./cmd/server
step "build the CLI"
cli=$("$root/cli/scripts/build.sh" "$work/todo")
step "build the page (default VITE_API_URL)"
cd "$root/frontend"
npm ci --no-audit --no-fund
env -u VITE_API_URL npm run build
step "the page, the CLI and the backend together"
TODO_SERVER="$work/todo-server" TODO_CLI="$cli" npx playwright test -c playwright.system.config.ts
