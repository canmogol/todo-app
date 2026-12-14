#!/bin/sh
# Packs a built binary for a release: OUTDIR/to-do-TARGET.tar.gz holding to-do-TARGET/ with the
# binary, cli/README.md as README.md and the repository's LICENSE when it has one. Two runs on the same binary give
# the same bytes (sorted names, fixed times and owners, gzip without a timestamp).
# Usage: scripts/package.sh BIN TARGET OUTDIR    (TARGET: linux-amd64 or linux-arm64); prints the archive's path
set -eu
if [ $# -ne 3 ]; then
  echo "usage: scripts/package.sh BIN TARGET OUTDIR" >&2
  exit 2
fi
bin=$1 target=$2 out=$3
name="to-do"
case "$target" in
  linux-amd64 | linux-arm64) ;;
  *) echo "package.sh: unknown target $target (linux-amd64, linux-arm64)" >&2; exit 2 ;;
esac
[ -f "$bin" ] || { echo "package.sh: no binary at $bin" >&2; exit 1; }
cli=$(cd "$(dirname "$0")/.." && pwd)
root=$(cd "$cli/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
dir="$work/$name-$target"
mkdir -p "$dir" "$out"
cp "$bin" "$dir/$name"
cp "$cli/README.md" "$dir/README.md"
[ ! -f "$root/LICENSE" ] || cp "$root/LICENSE" "$dir/LICENSE"
chmod 755 "$dir/$name"
chmod 644 "$dir/README.md"
[ ! -f "$dir/LICENSE" ] || chmod 644 "$dir/LICENSE"
tar -C "$work" --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - "$name-$target" \
  | gzip -n -9 > "$out/$name-$target.tar.gz"
echo "$out/$name-$target.tar.gz"
