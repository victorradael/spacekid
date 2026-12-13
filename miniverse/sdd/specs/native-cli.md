# Native CLI

Status: Approved
Created: 2026-12-13
Updated: 2026-12-13

## Context

SpaceKid is used today only through a container image. That keeps the tool
stack-neutral, but it costs a lot to keep safe: the image carries a whole
operating system and a language runtime whose vulnerabilities must be
rebuilt, scanned and republished all the time, and every user needs a
container runtime and a long shell shortcut just to run one small command.

The owner wants SpaceKid to be a single command-line program, written
entirely in one language, that is easy to install, test and uninstall, never
compromises the security of the user's computer and leaves nothing behind.

## Requirements

- SpaceKid is one self-contained program per operating system and processor:
  nothing else (no language runtime, interpreter, package manager or
  container runtime) is needed to run it. `git` is only needed by `sync`,
  as before.
- It runs natively on Linux and macOS, on both Intel/AMD and ARM processors.
- Installing it means placing that one file in a folder of the user's choice,
  with no administrator rights. Uninstalling it means deleting that file.
  The program itself never writes anything outside the directory it is told
  to work on: no configuration, cache, history or telemetry.
- Every download can be verified before use: each release publishes
  checksums for every file and a signed proof that the files were built by
  the project's own release pipeline from the tagged source.
- The commands, options, files created and results printed by `init`,
  `scan` and `sync` stay the same as before (`init`, `scan`, `sync`,
  `--version`, `--help`, the interactive menu, colors and plain-text mode).
- The commands are clear on their own: the help says in plain words what
  each command does, shows examples, and points to how to install, update
  and uninstall. `spacekid help [command]` and `spacekid version` work as
  plain words next to `--help` and `--version`. A mistyped command says
  which commands exist and how to get help.
- The transition is smooth: one documented command installs or updates the
  program, verifying the download before installing it, with no
  administrator rights. It finds a leftover container shortcut that would
  still answer to `spacekid`, and removes it only after the user agrees,
  keeping a backup of the changed file. The same command uninstalls the
  program. Nothing changes in existing miniverses.
- The tool and its tests are written in a single programming language. The
  `scan.sh` and `sync.sh` scripts that `init` writes into a miniverse are
  part of the product's output, not of the tool, and stay standalone.
- Tests run with one command and no setup beyond that language's own
  toolchain.
- Releases stay automatic and follow semantic versioning from the commit
  history, as before; the version the program reports matches the release.
- Proposed changes are built and tested on Linux and macOS before merging,
  and the project is checked for known vulnerabilities on every change and
  weekly, so a vulnerability fixed upstream is caught even with no new
  commits.
- The container image is retired: it is no longer built or published, and
  its users are told how to switch to the program and remove the image.
- All documentation is written in English and describes no language
  ecosystem install.

## Acceptance Criteria

- [ ] On a clean Linux or macOS machine, the documented steps install the
      program, verify it, and run `spacekid init` with no other software.
- [x] Deleting the installed file removes SpaceKid completely.
- [x] Running `init`, `scan` and `sync` produces the same files and the same
      output as the container did.
- [x] The whole test suite runs with one command.
- [ ] A release publishes one program per supported platform, a checksum
      file and a build provenance attestation.
- [x] A failing build, test or vulnerability check blocks the merge and the
      release.
- [x] The documentation explains install, verification, version pinning,
      uninstall, and how to move from the container.
- [ ] One command installs or updates SpaceKid with the download verified,
      and another one removes it.
- [ ] A user with the old container shortcut ends up running the new
      program after the install command, without editing files by hand.
- [x] `spacekid --help`, `spacekid help <command>` and a mistyped command
      tell a new user what to type next.

## Out of Scope

- Windows support.
- Distribution through operating-system or language package managers.
- Changing what the commands do, or the scripts a miniverse holds.

## Traceability

- Plans: `sdd/plans/native-cli.md` (added 2026-12-13)
- Contexts: `contexts/native-cli-decision.md` (added 2026-12-13), `contexts/security.md` (added 2026-12-13)
- Artifacts: —
