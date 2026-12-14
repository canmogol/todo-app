#!/bin/sh
# The release check on a tag: the tag is vX.Y.Z, matches the version scripts/version.sh reads from its one source,
# and cli/docs/releases/vX.Y.Z.md has the release notes. Prints the version.
# Usage: scripts/release-version.sh TAG
set -eu
[ $# -eq 1 ] || { echo "usage: scripts/release-version.sh TAG" >&2; exit 2; }
tag=$1
cli=$(cd "$(dirname "$0")/.." && pwd)
current=$("$cli/scripts/version.sh")
echo "$tag" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || { echo "release-version.sh: tag $tag isn't vX.Y.Z" >&2; exit 1; }
[ "${tag#v}" = "$current" ] || { echo "release-version.sh: tag $tag doesn't match the version $current" >&2; exit 1; }
[ -s "$cli/docs/releases/$tag.md" ] || { echo "release-version.sh: cli/docs/releases/$tag.md, the release notes, is missing" >&2; exit 1; }
echo "$current"
