# Security

Summary: where SpaceKid's security exposure is, the rules the binary and the CI follow, and how to check them.
Created: 2026-11-23
Updated: 2026-12-14

## Where the risk is

- The CLI uses only the Go standard library: no third-party modules. The
  only vulnerabilities it can ship are Go standard library ones, fixed by
  rebuilding with a patched Go.
- A published binary never changes, so it goes stale; only a new release
  delivers a standard library fix.
- The binary runs as the user with no sandbox (the container's containment
  is gone). `scan` and `sync` execute the project's own `scripts/scan.sh` /
  `scripts/sync.sh`, and `git` runs that repository's hooks. This is by design; the
  README tells users to run them only in directories they trust.
- `init` writes only under the target directory: every write goes through
  an `os.Root`, so a link leading outside makes `init` fail (links that stay
  inside are followed), and a link as the file itself is skipped (exclusive
  create). The tool writes
  nothing else on the machine.

## Rules to keep

- No third-party Go modules (keeps `go.sum` empty and the attack surface to
  the standard library).
- The `go` line in `go.mod` pins the toolchain CI and releases use. Raise it
  when `govulncheck` reports a standard library vulnerability, as a `fix:`
  commit, so a patch release ships the fix.
- CI gate: `govulncheck` (pinned version) on PRs, pushes and weekly;
  `go vet` and `go test` on Linux amd64/arm64 and macOS.
- Release builds: `CGO_ENABLED=0`, `-trimpath`, `-s -w`, `SHA256SUMS`, and
  `actions/attest-build-provenance` (verify with `gh attestation verify`).
- Every action pinned by commit SHA; checkouts with
  `persist-credentials: false`; workflow default `contents: read`; only the
  `publish` job gets `contents: write`, `id-token: write` and
  `attestations: write`.
- The README install is `install.sh` (`scripts/install.sh` in the repo,
  published as a release asset), downloaded and then run with `sh`
  (never piped to a shell, never `sudo`). It refuses a download whose
  SHA256 is not the one in the release's `SHA256SUMS`, installs only to the
  user's `~/.local/bin`, and edits a shell profile only to remove the old
  container shortcut, after a yes on the terminal (no terminal means no),
  keeping a `.spacekid-backup` copy. It is in `SHA256SUMS` and attested with
  the binaries. `SPACEKID_DOWNLOAD_URL` exists for the tests; it is the
  user's own environment, and the checksums come from the same place.

## Checking locally

`go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` from the repo root.
For a released binary: `govulncheck -mode=binary spacekid-linux-amd64`.
