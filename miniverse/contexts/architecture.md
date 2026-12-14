# SpaceKid Architecture

Summary: how the CLI, its templates, and the generated miniverse fit together.
Created: 2026-10-26
Updated: 2026-12-14

## Shape

- A small Go CLI, standard library only, one `main` package at the repo
  root: `main.go` (`flag`-based `init`, `scan` and `sync` commands, help,
  interactive menu), `ui.go` (colors, banner, menu), `scaffold.go` (writes the
  miniverse). Tests sit next to them (`*_test.go`), run with `go test ./...`.
- `scripts/install.sh` (POSIX `sh`) installs, updates and uninstalls the released
  binary and removes the old container shortcut; `install_test.go` runs it
  against a fake local release, home and `docker`.
- Everything written to a user's directory comes from `templates/`, embedded
  in the binary (`embed.FS`): the guides (`*_agents.md`), the initial
  `catalog.md`, the miniverse `.gitignore` (`miniverse_gitignore`, since
  `embed` skips dotfiles), and the standalone `scan.sh` and `sync.sh`, written
  to `miniverse/scripts/`. `{{APP_NAME}}` is the only placeholder.
- Distribution: static binaries on GitHub Releases (see
  `adrs/0002-ship-as-a-single-go-binary.md`); the version comes from
  `-X main.version`.

## Write behavior

- `write_or_skip` for files owned by the user once created (root and miniverse
  guides, `ponytail.md`, marker, scripts, catalog, `.gitkeep`).
- `write_or_append` for the six folder guides (`contexts`, `artifacts`,
  `adrs`, `sdd/specs`, `sdd/plans`, `sdd/teams`) and the miniverse
  `.gitignore`: appended only when the file lacks the standard text, so
  repeated runs change nothing. Changing a guide's template
  text makes `init` append it again to existing miniverses, so edit them
  sparingly.

## Team guide

`sdd/teams/AGENTS.md` is guidance only: SpaceKid creates no agents and installs
no skills. It defines roles, model tiers, handoffs, and how each role applies
`ponytail.md`; each team is saved as `sdd/teams/<team>/`, in the layout of Paperclip's team
packages: `TEAM.md` plus one `agents/<member>/AGENTS.md` per member.

`miniverse/ponytail.md` (`write_or_skip`) is the vendored, adapted copy of the
ponytail rules every agent follows on every task (see `contexts/ponytail.md`);
the main guide makes it always on and the root `AGENTS.md` points to it.

## The scanner

`scripts/scan.sh` is POSIX `sh` and runs without SpaceKid. It finds miniverses by the
`.miniverse` marker, records the projects at its level (or declares a single project: direct
subdirectories holding `.git`), lists the nested miniverses (paths, as an
indented tree), and rewrites `catalog.md` only when content changed. Its output has no timestamps,
so it is deterministic. The scripts resolve the miniverse as the parent of
their own folder. Tests in `scanner_test.go` run it in temp trees.

## Dogfooding

This repo follows its own flow. Its specs and plans are drafts kept out of
git by `miniverse/.gitignore`; its decisions are ADRs in `miniverse/adrs/`.
`repo_test.go` checks every ADR against the guide (numbering, header,
sections) and that no spec or plan is committed.

## The repository sync

`scripts/sync.sh` (POSIX `sh`, standalone) refreshes `catalog.md` via `scan.sh`, reads
the nested miniverse paths from it to learn every level, and for each level
directory and its direct subdirectories that is a git repository logs the
branch and runs `git pull --ff-only`. `--main` first checks out `main`, skipping
repositories with uncommitted changes. Exit `1` when any repository needs
attention. Tests: `sync_test.go` (real git, bare remotes).

## Scan and sync commands

`spacekid scan` and `spacekid sync [--main]` (both take `--path`) are thin
launchers in `main.go`: they find the miniverse (`.miniverse` in the path, or in
`path/miniverse`) and run its own `scripts/scan.sh` / `scripts/sync.sh` with inherited stdio,
returning the script's exit code. A missing miniverse or script prints a hint
to run `spacekid init` and returns `1`. `sync` needs `git` on the user's machine.

## Release binaries

`ci.yml` cross-builds linux/darwin × amd64/arm64 with `CGO_ENABLED=0
-trimpath`, publishes them with `SHA256SUMS` and a provenance attestation;
see `security.md` for the rules. Tests of the CLI's scan/sync launchers are
at the end of `sync_test.go`.
