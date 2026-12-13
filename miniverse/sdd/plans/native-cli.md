# Native CLI — Implementation Plan

Implements: `sdd/specs/native-cli.md`
Status: Done

## Approach

Port the Python CLI to Go, standard library only, as one `main` package at
the repository root, and ship static binaries from GitHub Releases. Go was
chosen over Python (see `contexts/native-cli-decision.md`): one file to
install and delete, no runtime on the user's machine, trivial
cross-compilation, `go test` with no setup. The port is line-for-line: same
commands, same messages, same write rules.

## Steps

1. `go.mod` (`github.com/victorradael/spacekid`, Go version pinned), no
   requirements.
2. Move `src/spacekid/templates/` to `templates/`, embedded with `embed.FS`.
3. `scaffold.go`: `writeOrSkip` (exclusive create, never through symlinks,
   `0755` for scripts), `writeOrAppend`, `detectAppName` (pyproject `name`,
   else directory name), the same file list and order.
4. `ui.go`: color detection (`NO_COLOR`, `TERM=dumb`, stdout is a character
   device), banner, mark, status lines, menu with retry and EOF as quit.
5. `main.go`: `flag`-based subcommands `init`, `scan`, `sync` with the same
   options; `--version` from `var version` set by `-ldflags -X`; help with the
   banner (main) or mark (subcommands) on a color terminal; menu when
   interactive with no command; `scan`/`sync` run `sh <miniverse>/<script>`
   with inherited stdio and return its exit code.
6. Port every pytest file to `*_test.go` (scaffold, ui/cli, scanner, sync,
   cli scan/sync, repo sdd). PTY tests use `script(1)` and skip when it is
   unavailable.
7. Delete `src/`, `tests/`, `pyproject.toml`, `Dockerfile`, `.dockerignore`,
   `DOCKERHUB.md`.
8. CI (`.github/workflows/ci.yml`, replaces `docker.yml`): `test` on
   ubuntu (amd64, arm64) and macOS runs `go vet`, `go test`, `govulncheck`
   and a built-binary smoke test; weekly `govulncheck`; `release` runs
   semantic-release, then `publish` cross-builds linux/darwin ×
   amd64/arm64 with `CGO_ENABLED=0 -trimpath`, writes `SHA256SUMS`, attests
   provenance and uploads the assets to the release.
9. Dependabot: drop the docker ecosystem; keep actions.
10. Docs: README (install, verify, pin, uninstall, migrate from the image),
    MAINTAINING (tests, release, security), contexts (`architecture.md`,
    `container-security.md` → `security.md`).
11. Mark the container-era specs and plans `Superseded`.
12. Smooth transition (owner feedback on PR #12): `install.sh` at the
    repository root, POSIX `sh`, also uploaded to every release. It picks
    the platform file, downloads it and `SHA256SUMS` into a temporary folder,
    verifies the checksum (`sha256sum` or `shasum -a 256`), installs to
    `${SPACEKID_INSTALL_DIR:-~/.local/bin}` and prints the `PATH` line when
    that folder is missing from it. It then looks for the container shortcut
    (`alias spacekid=...victorradael/spacekid` in `~/.zshrc`, `~/.bashrc`,
    `~/.bash_profile`, `~/.profile`, and fish's
    `functions/spacekid.fish`) and, after a yes on the terminal, removes it,
    keeping `<file>.spacekid-backup`; the same for `docker rmi` of the old
    image. `--uninstall` deletes the installed file. `--version vX.Y.Z` pins.
13. Clear commands: rewrite `mainUsage` and the subcommand usages in plain
    words with examples; accept `help [command]` and `version`; unknown
    commands print a short error naming the commands and `spacekid --help`
    instead of the whole usage.

## Key Decisions

- `flag` over a CLI library: no dependency; the help text differs from
  argparse's but carries the same commands and options.
- `scan.sh`/`sync.sh` stay shell: they are miniverse output agents run
  without SpaceKid, and the spec keeps them out of scope.
- `install.sh` replaces the four manual commands (owner asked for a smooth
  transition). The README shows it downloaded and run (`curl -fLO` then
  `sh install.sh`), so it can be read first, never piped to a shell, and it
  verifies the binary itself. It edits a shell profile only to remove the old
  shortcut, only after a yes, and keeps a backup.
- No Windows build: `scan`/`sync` need `sh`.

## Implementation Notes

- Parity checked by running the last Python CLI and the Go binary on the
  same scenarios (init twice, scan, sync, `--version`): stdout, created files
  and file modes were byte-identical.
- 67 Go tests replace the pytest suite one-to-one, plus three new ones
  (`--version`, bad arguments exit 2, write errors exit 1 with a message
  instead of a traceback).
- Help text is hand-written in argparse's layout. `scan --help` and
  `sync --help` now show the one-line mark like `init --help` (Python showed
  the big logo there, against its own docstring).
- `init --path` creates a missing directory, as the Python version already
  did; the README said it had to exist and was corrected.
- Ctrl-C at the menu now ends the process by signal instead of printing a
  blank line and exiting 0.
- Dependabot keeps only GitHub Actions: there are no Go modules, and the
  weekly `govulncheck` is what signals a Go bump.
- Review fixes: `isTerminal` asks the terminal driver (ioctl in
  `term_*.go`), because `/dev/null` is a character device and redirected
  runs opened the menu; every `init` write goes through `os.Root`, so a
  linked folder (for example `miniverse -> ~/.local/bin` in a cloned repo)
  makes `init` fail instead of writing outside the target directory (the
  container used to contain this); releases are drafts until the binaries
  are attached.
- A script killed by a signal makes `scan`/`sync` exit `128+signal` (shell
  convention); Python returned `256-signal`.
- Go `flag` does not accept abbreviated options (`--vers`, `--pa`) as
  argparse did; the full names work as before.
- Owner feedback on PR #12 ("smooth transition, clearer commands") added
  steps 12-13. `install.sh` asks only on a terminal (piped, it never reads
  its own source as an answer) and `--yes` answers for scripts; a profile it
  cannot write is reported, not claimed fixed; a failed `docker rmi` does
  not fail the install. `install_test.go` runs it against a fake release,
  home and `docker` (never the real ones), and also passes with bash as
  `sh` (macOS). Errors no longer dump the whole usage: one line plus the
  `--help` to run, exit 2 as before. Releases with a binary start at
  v3.0.0 (this `feat!`); older tags are container-only.
- Shortcut ledger: no `shortcut:` markers added.
