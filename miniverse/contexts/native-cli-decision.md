# Native CLI Decision: Go over Python

Summary: why SpaceKid moved from a Python CLI in a container image to a single Go binary, and what that trades away.
Created: 2026-12-13
Updated: 2026-12-13

## The ask

The owner asked (FAB-44, 2026-12-13) for a CLI written 100% in Go or 100% in
Python, whichever is easier to install, test and uninstall, without putting
the computer at risk or polluting it.

## Comparison

| Criterion | Go | Python |
|---|---|---|
| Install | Download one static file, put it in `~/.local/bin` | Needs Python 3.9+ on the machine (not shipped on recent macOS), then `pipx`/`uv`/venv |
| Uninstall | `rm` one file | `pipx uninstall`, plus venvs, `__pycache__`, pip caches left behind |
| Footprint | ~3 MB, no runtime | Interpreter + venv, tens of MB |
| Test | `go test ./...`, toolchain only | venv + `pip install -e .[test]` + pytest |
| Security upkeep | Only the Go toolchain; `govulncheck` sees exactly the stdlib code paths used. Rebuild with a patched Go to fix | The user's own Python (unknown version) or a container that carries an OS (the Alpine CVE treadmill this replaces) |
| Cross-platform build | `GOOS`/`GOARCH`, no emulation, darwin/arm64 binaries are ad-hoc signed by the linker | Not a binary; needs a runtime or a container per platform |
| Rewrite cost | ~360 lines of CLI + tests ported | Zero |

Go wins on every criterion the owner named; Python only wins on rewrite
cost, which is small here. Both use only the standard library.

## What changed

- The container image, Docker Hub publishing, Grype scans and the Alpine
  Dependabot bumps are retired.
- Security upkeep is now: `govulncheck` on every PR and weekly, the Go
  version pinned in `go.mod` (Dependabot `gomod` proposes bumps), release
  binaries built with `-trimpath`, `CGO_ENABLED=0`, checksums and a GitHub
  build provenance attestation (`gh attestation verify`).
- Containment is lost: the binary runs as the user with no sandbox. `scan`
  and `sync` still run the project's own `scan.sh`/`sync.sh` and `git` runs
  that repo's hooks, so only run them in directories you trust, as with any
  script in a repo you cloned.
- `scan.sh`/`sync.sh` stay POSIX shell: they are the miniverse's standalone
  output, run by agents without SpaceKid, not part of the CLI.
