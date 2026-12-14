#!/bin/sh
# Prints the version from its one place, VERSION (main.go embeds it).
set -eu
tr -d '[:space:]' <"$(dirname "$0")/../VERSION"
echo
