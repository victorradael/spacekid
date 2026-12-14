# 0002. Ship as a single Go binary

Status: Accepted
Date: 2026-12-13

## Context

The CLI was Python in a container image. The owner asked (FAB-44) for a CLI
written 100% in Go or 100% in Python, whichever is easier to install, test
and uninstall, without putting the computer at risk or polluting it.

## Decision

SpaceKid is a single static Go binary, standard library only, released on
GitHub Releases for linux and darwin, amd64 and arm64.

Python rejected: it needs Python 3.9+ on the machine (not shipped on recent
macOS) plus `pipx`/`uv`/venv, leaves venvs and caches behind on uninstall,
and its security upkeep depends on the user's Python or on a container that
carries an OS. Its only win was zero rewrite cost, and the rewrite was small
(~360 lines of CLI and tests).

## Consequences

- Install is one file in `~/.local/bin`; uninstall is `rm`. ~3 MB, no runtime.
- The container image, Docker Hub publishing, Grype scans and Alpine
  Dependabot bumps are retired.
- Security upkeep: `govulncheck` on every PR and weekly, Go version pinned in
  `go.mod` (Dependabot `gomod` proposes bumps), release binaries built with
  `-trimpath` and `CGO_ENABLED=0`, with checksums and a build provenance
  attestation.
- Containment is lost: the binary runs as the user with no sandbox. `scan`
  and `sync` run the miniverse's own scripts and `git` runs the repository's
  hooks, so only run them in directories you trust.
- The miniverse scripts stay POSIX `sh`: they are the miniverse's standalone
  output, run by agents without SpaceKid, not part of the CLI.
