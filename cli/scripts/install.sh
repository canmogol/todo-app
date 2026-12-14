#!/bin/sh
# Installs to-do from a GitHub release: it checks the archive's SHA-256 against SHA256SUMS, then the build
# provenance attestation with `gh attestation verify` when gh is there and logged in, and only then installs.
#
#   curl -fsSLO https://github.com/OWNER/REPO/releases/latest/download/install.sh && sh install.sh
#
# Options:
#   --version X.Y.Z         a release (default: the latest)
#   --dir DIR               where the binary goes (default: ~/.local/bin; no sudo needed)
#   --repo OWNER/REPO       the GitHub repository (default: the one the release workflow wrote below)
#   --require-attestation   refuse to install when the attestation can't be checked (no gh, or gh not logged in)
#   --base-url URL          an https:// or file:// folder with the release files instead of GitHub (mirrors, tests)
#
# Exit codes: 0 installed, 1 refused or failed (nothing was installed), 2 bad options.
set -eu

name="to-do"
# The release workflow writes the repository here in the copy it publishes.
default_repo=""

version=latest
dir=${HOME:-}/.local/bin
repo=$default_repo
base=""
require=0

die() {
  echo "install.sh: $*" >&2
  exit 1
}
usage() {
  echo "install.sh: $*" >&2
  echo "usage: install.sh [--version X.Y.Z] [--dir DIR] [--repo OWNER/REPO] [--require-attestation] [--base-url URL]" >&2
  exit 2
}

while [ $# -gt 0 ]; do
  case $1 in
    --version | --dir | --repo | --base-url)
      [ $# -ge 2 ] || usage "$1 needs a value"
      case $1 in
        --version) version=${2#v} ;;
        --dir) dir=$2 ;;
        --repo) repo=$2 ;;
        --base-url) base=${2%/} ;;
      esac
      shift 2
      ;;
    --require-attestation) require=1; shift ;;
    -h | --help) sed -n '2,15p' "$0" 2>/dev/null | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) usage "unknown option $1" ;;
  esac
done

for tool in curl tar gzip awk mktemp; do
  command -v "$tool" >/dev/null 2>&1 || die "$tool is needed"
done
if [ -n "$repo" ]; then
  echo "$repo" | grep -Eq '^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$' || usage "--repo $repo isn't OWNER/REPO"
fi
[ "$version" = latest ] || echo "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || usage "--version $version isn't X.Y.Z"

case "$(uname -s)/$(uname -m)" in
  Linux/x86_64 | Linux/amd64) target=linux-amd64 ;;
  Linux/aarch64 | Linux/arm64) target=linux-arm64 ;;
  *) die "no $name build for $(uname -s) $(uname -m); there are linux-amd64 and linux-arm64 (macOS comes later)" ;;
esac

# Downloads go over https only; file:// is allowed only for a --base-url that asks for it.
if [ -z "$base" ]; then
  [ -n "$repo" ] || usage "no repository: pass --repo OWNER/REPO"
  if [ "$version" = latest ]; then
    base="https://github.com/$repo/releases/latest/download"
  else
    base="https://github.com/$repo/releases/download/v$version"
  fi
fi
case "$base" in
  https://*) proto="=https" ;;
  file://*) proto="=file" ;;
  *) usage "--base-url must start with https:// or file://" ;;
esac

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM
archive="$name-$target.tar.gz"
fetch() {
  curl -fsSL --proto "$proto" --proto-redir "$proto" --retry 3 "$base/$1" -o "$tmp/$1" \
    || die "couldn't download $base/$1; nothing was installed"
}
fetch "$archive"
fetch SHA256SUMS

# 1. The checksum.
want=$(awk -v f="$archive" '$2 == f || $2 == "*" f { print $1 }' "$tmp/SHA256SUMS")
[ -n "$want" ] || die "SHA256SUMS has no line for $archive; nothing was installed"
if command -v sha256sum >/dev/null 2>&1; then
  got=$(sha256sum "$tmp/$archive" | awk '{ print $1 }')
elif command -v shasum >/dev/null 2>&1; then
  got=$(shasum -a 256 "$tmp/$archive" | awk '{ print $1 }')
else
  die "sha256sum or shasum is needed to check the download"
fi
[ "$got" = "$want" ] || die "$archive doesn't match SHA256SUMS (got $got, expected $want); nothing was installed"
echo "install.sh: $archive matches SHA256SUMS"

# 2. The attestation: built by this repository's release workflow.
unchecked() {
  if [ "$require" = 1 ]; then
    die "$1, and --require-attestation was given; nothing was installed"
  fi
  echo "install.sh: warning: the attestation wasn't checked: $1 (--require-attestation refuses instead)" >&2
}
if ! command -v gh >/dev/null 2>&1; then
  unchecked "gh isn't installed"
elif [ -z "$repo" ]; then
  unchecked "no --repo to check it against"
elif ! gh auth status >/dev/null 2>&1; then
  unchecked "gh isn't logged in (gh auth login)"
elif gh attestation verify "$tmp/$archive" --repo "$repo" \
  --signer-workflow "$repo/.github/workflows/cli-release.yml" >"$tmp/attestation.txt" 2>&1; then
  echo "install.sh: the attestation shows $archive was built by $repo's release workflow"
else
  cat "$tmp/attestation.txt" >&2
  die "gh attestation verify refused $archive; nothing was installed"
fi

# 3. Install: a new file next to the old one, then a rename, so a failed copy leaves the old binary.
tar -C "$tmp" -xzf "$tmp/$archive"
[ -f "$tmp/$name-$target/$name" ] || die "$archive has no $name-$target/$name; nothing was installed"
mkdir -p "$dir"
cp "$tmp/$name-$target/$name" "$dir/.$name.new"
chmod 755 "$dir/.$name.new"
mv -f "$dir/.$name.new" "$dir/$name"

echo "Installed $("$dir/$name" --version 2>/dev/null || echo "$name") to $dir/$name"
case ":${PATH:-}:" in
  *":$dir:"*) ;;
  *) echo "$dir isn't on your PATH; add it, for example: echo 'export PATH=\"$dir:\$PATH\"' >> ~/.profile" ;;
esac
