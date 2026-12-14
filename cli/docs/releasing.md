# Releasing the CLI

How a release of `to-do` (`cli/`) is made. The version lives in one place, which `cli/scripts/version.sh`
reads; `cli/README.md` names it. Linux only for now (linux-amd64, linux-arm64); macOS comes later.

## Once

1. Push the repository to GitHub. Releases need nothing else: the release job gets `contents: write`, `id-token: write`
   and `attestations: write` for itself only.
2. Build provenance attestations need a public repository, or a private one on a plan that has them.
3. CodeQL (`cli codeql` in `cli.yml`) needs a public repository or code scanning on a private one; remove the job
   otherwise.
4. The arm64 jobs run on `ubuntu-24.04-arm`; if the repository's plan has no arm64 runners, remove those matrix rows.

## Each release

1. Run the manual checks in `docs/testing/README.md` that the changes need.
2. On a branch `release-vX.Y.Z`:
   1. Set the version to `X.Y.Z` in its one place.
   2. Write the release notes in `cli/docs/releases/vX.Y.Z.md`, from `CHANGELOG.md`.
   3. Open a pull request and wait for CI to be green; merge it.
3. A person tags the merge commit and pushes the tag:
   ```sh
   git switch master && git pull --ff-only
   git tag -a vX.Y.Z -m "to-do X.Y.Z"
   git push origin vX.Y.Z
   ```
4. `.github/workflows/cli-release.yml` then:
   1. refuses the tag unless it matches the version and the notes exist (`cli/scripts/release-version.sh`);
   2. on each target builds the binary, checks `--version`, runs `cli/scripts/smoke.sh` and
      `cli/scripts/release-check.sh`, and packs the archive;
   3. writes `SHA256SUMS`, writes the repository into `install.sh`, attests the build provenance of the archives,
      `SHA256SUMS` and `install.sh`, and publishes the release with `gh release create --verify-tag`.
5. Open a pull request that moves the version on (`X.Y+1.0`, or the stack's snapshot form).

## Release files

| File | What |
| --- | --- |
| `to-do-linux-amd64.tar.gz`, `to-do-linux-arm64.tar.gz` | `to-do-TARGET/` with the binary, `README.md` (from `cli/`) and `LICENSE` when the repository has one |
| `SHA256SUMS` | `sha256sum` lines for the archives |
| `install.sh` | `cli/scripts/install.sh` at the tag, with the repository written in |

Names carry no version, so `releases/latest/download/NAME` always gives the newest release.

## Installing and checking a download

```sh
curl -fsSLO https://github.com/OWNER/REPO/releases/latest/download/install.sh
sh install.sh --require-attestation          # or --version X.Y.Z, --dir DIR
```

`install.sh` downloads over https only, checks the archive against `SHA256SUMS`, then, with `gh` installed and logged
in, runs `gh attestation verify ARCHIVE --repo OWNER/REPO --signer-workflow OWNER/REPO/.github/workflows/cli-release.yml`.
A failed check installs nothing. Without `gh` it warns and installs; `--require-attestation` refuses instead.

By hand:

```sh
sha256sum -c SHA256SUMS --ignore-missing
gh attestation verify to-do-linux-amd64.tar.gz --repo OWNER/REPO
```

## Trying the release pieces

`cli/scripts/release-check.sh [BIN]` builds the binary (or takes one), packs it, writes `SHA256SUMS`, and runs
`install.sh` from a `file://` folder: with no `gh`, with a stand-in `gh` that verifies, refuses or isn't logged in,
with `--require-attestation`, with a tampered archive and with a missing checksum line. The `cli` CI job runs it on
every pull request; the release job runs it again on each target.

## Later

| Item | Why not yet |
| --- | --- |
| macOS builds (`macos-arm64`), a Homebrew formula | Linux only for now |
| Signed binaries | Build provenance attestations cover where a file came from; signing comes with macOS |
