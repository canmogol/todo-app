#!/bin/sh
# Checks the release pieces against a local build, the way the release workflow uses them, with nothing downloaded:
#   1. package.sh: the archive's layout and modes, and two runs give the same bytes;
#   2. SHA256SUMS: sha256sum -c accepts it;
#   3. install.sh from a file:// folder, with a PATH that has no gh, then a stand-in gh: it installs on a good
#      checksum, refuses a tampered archive and a missing checksum line, refuses when gh refuses the attestation,
#      and with --require-attestation refuses when the attestation can't be checked.
# CI runs it on every pull request and before each release.
# Usage: scripts/release-check.sh [BIN]   (without BIN, scripts/build.sh builds one)
set -eu
cli=$(cd "$(dirname "$0")/.." && pwd)
name="to-do"
repo=test-owner/test-repo
bin=${1:-}
[ -n "$bin" ] || bin=$("$cli/scripts/build.sh")
bin=$(cd "$(dirname "$bin")" && pwd)/$(basename "$bin")
case "$(uname -m)" in
  x86_64 | amd64) target=linux-amd64 ;;
  aarch64 | arm64) target=linux-arm64 ;;
  *) echo "release-check: no target for $(uname -m)" >&2; exit 1 ;;
esac
version=$("$cli/scripts/version.sh")
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fails=0
fail() {
  echo "FAIL $*" >&2
  fails=$((fails + 1))
}
pass() {
  echo "ok   $*"
}

# 1. The archive.
dist="$work/dist"
archive=$("$cli/scripts/package.sh" "$bin" "$target" "$dist")
file=$(basename "$archive")
{
  echo "$name-$target/"
  echo "$name-$target/$name"
  echo "$name-$target/README.md"
  [ ! -f "$cli/../LICENSE" ] || echo "$name-$target/LICENSE"
} | sort >"$work/want-layout"
tar -tzf "$archive" | sort >"$work/got-layout"
if diff -u "$work/want-layout" "$work/got-layout" >&2; then pass "archive layout"; else fail "archive layout"; fi
mode=$(tar -tvzf "$archive" | awk -v f="$name-$target/$name" '$NF == f { print $1 }')
if [ "$mode" = "-rwxr-xr-x" ]; then pass "binary mode $mode"; else fail "binary mode is $mode, not -rwxr-xr-x"; fi
"$cli/scripts/package.sh" "$bin" "$target" "$work/again" >/dev/null
if cmp -s "$archive" "$work/again/$file"; then pass "package.sh is reproducible"; else fail "two package.sh runs differ"; fi

# 2. The checksums, as the release job writes them.
(cd "$dist" && sha256sum "$file" >SHA256SUMS)
if (cd "$dist" && sha256sum -c SHA256SUMS >/dev/null); then pass "SHA256SUMS"; else fail "SHA256SUMS"; fi

# 3. install.sh, with the repository written in as the release job does.
sed "s|^default_repo=\"\"\$|default_repo=\"$repo\"|" "$cli/scripts/install.sh" >"$dist/install.sh"
if grep -q "^default_repo=\"$repo\"\$" "$dist/install.sh"; then pass "install.sh names the repository"; else fail "install.sh has no default_repo line to fill"; fi

# The tools install.sh needs, and nothing else: so the real gh, if any, isn't found.
mkdir -p "$work/path" "$work/gh"
for tool in sh curl tar gzip awk mktemp grep sed cat cp chmod mv rm mkdir uname sha256sum; do
  ln -s "$(command -v "$tool")" "$work/path/$tool"
done
# The stand-in gh: logs its arguments; GH_AUTH and GH_VERIFY set its exit codes.
cat >"$work/gh/gh" <<'EOF'
#!/bin/sh
echo "$*" >>"$GH_LOG"
case "$1 $2" in
  "auth status") exit "${GH_AUTH:-0}" ;;
  "attestation verify") exit "${GH_VERIFY:-0}" ;;
esac
exit 3
EOF
chmod 755 "$work/gh/gh"
export GH_LOG="$work/gh.log" GH_AUTH=0 GH_VERIFY=0

# run CASE GH BASE ARGS...: install.sh into $work/CASE; GH is "gh" for the stand-in, "-" for none.
run() {
  case_dir="$work/$1" gh_path="$work/path"
  [ "$2" = - ] || gh_path="$work/gh:$work/path"
  base=$3
  shift 3
  : >"$GH_LOG"
  set +e
  PATH="$gh_path" "$work/path/sh" "$dist/install.sh" --base-url "$base" --dir "$case_dir" "$@" \
    >"$work/out" 2>"$work/err"
  code=$?
  set -e
}
installed() {
  [ -x "$work/$1/$name" ] && [ "$("$work/$1/$name" --version)" = "$name $version" ]
}
says() {
  grep -q -- "$1" "$work/out" "$work/err"
}

run no-gh - "file://$dist"
if [ $code = 0 ] && installed no-gh && says "gh isn't installed" && says "isn't on your PATH"; then
  pass "no gh: installed, with a warning"
else fail "no gh: exit $code: $(cat "$work/err")"; fi

run no-gh-required - "file://$dist" --require-attestation
if [ $code = 1 ] && ! installed no-gh-required && says "require-attestation"; then
  pass "no gh, --require-attestation: refused"
else fail "no gh, --require-attestation: exit $code"; fi

run gh-ok gh "file://$dist" --require-attestation
if [ $code = 0 ] && installed gh-ok && says "built by $repo" \
  && grep -q "^attestation verify .*/$file --repo $repo --signer-workflow $repo/.github/workflows/cli-release.yml\$" "$GH_LOG"; then
  pass "gh verifies: installed"
else fail "gh verifies: exit $code: $(cat "$work/err" "$GH_LOG")"; fi

GH_VERIFY=1
run gh-refuses gh "file://$dist"
if [ $code = 1 ] && ! installed gh-refuses && says "refused"; then
  pass "gh refuses the attestation: refused"
else fail "gh refuses the attestation: exit $code"; fi

GH_VERIFY=0 GH_AUTH=1
run gh-logged-out gh "file://$dist"
if [ $code = 0 ] && installed gh-logged-out && says "isn't logged in"; then
  pass "gh not logged in: installed, with a warning"
else fail "gh not logged in: exit $code"; fi

run gh-logged-out-required gh "file://$dist" --require-attestation
if [ $code = 1 ] && ! installed gh-logged-out-required; then
  pass "gh not logged in, --require-attestation: refused"
else fail "gh not logged in, --require-attestation: exit $code"; fi

GH_AUTH=0

# A tampered archive: one byte more, the published SHA256SUMS unchanged.
mkdir -p "$work/tampered"
cp "$dist/SHA256SUMS" "$work/tampered/"
cp "$archive" "$work/tampered/$file"
printf 'x' >>"$work/tampered/$file"
run tampered gh "file://$work/tampered"
if [ $code = 1 ] && ! installed tampered && says "doesn't match SHA256SUMS" && ! grep -q attestation "$GH_LOG"; then
  pass "tampered archive: refused before the attestation"
else fail "tampered archive: exit $code"; fi

mkdir -p "$work/no-line"
cp "$archive" "$work/no-line/"
: >"$work/no-line/SHA256SUMS"
run no-line - "file://$work/no-line"
if [ $code = 1 ] && ! installed no-line && says "has no line"; then
  pass "no checksum line: refused"
else fail "no checksum line: exit $code"; fi

run plain-http - "http://127.0.0.1:9"
if [ $code = 2 ] && ! installed plain-http; then pass "http:// refused"; else fail "http://: exit $code"; fi

[ "$fails" = 0 ] || { echo "release-check: $fails failed" >&2; exit 1; }
echo "release-check: pass"
