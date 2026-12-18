![SpaceKid](https://raw.githubusercontent.com/victorradael/spacekid/main/assets/spacekid_logo.jpg)

A minimalist spec kit for agentic development. One command creates a
**miniverse** in your directory: a small, self-contained world holding the
knowledge, the decisions, the produced files and the spec-driven workflow that
AI agents (and humans) need to work well — instead of ad-hoc prompting. It works on projects
in any language.

> **Study project.** SpaceKid is a personal project built to learn and evolve
> my own knowledge of AI-assisted development. It is public so it can be read,
> tried and discussed, but it is not a supported product: expect rough edges,
> breaking changes and no stability guarantees.

## The flow

The flow is the heart of SpaceKid. Every piece of work goes through the same
steps, in this order, with no skipping:

```mermaid
flowchart LR
    A["0. Context\nrun ./scripts/scan.sh,\nread catalog.md and ADRs,\nconsult or create contexts"] --> B["1. Spec\nbusiness intent,\nacceptance criteria"]
    B --> C["2. Plan\ntechnical design\nKISS + SOLID"]
    C --> D["3. Implementation\ncode, following\nthe plan"]
    D --> E["4. Close the loop\nwrite the ADRs,\nupdate contexts"]
    E -.->|"next piece of work"| A

    style A fill:#fff4cc,stroke:#a16207
    style B fill:#e0f2ff,stroke:#0369a1
    style C fill:#e0f7ea,stroke:#15803d
    style D fill:#fef3e0,stroke:#b45309
    style E fill:#fbe0f0,stroke:#a21caf
```

0. **Context (mandatory first step).** Before any work, run the miniverse's
   `scripts/scan.sh` (it refreshes `catalog.md`), read the catalog and the
   ADRs the work touches, consult the existing contexts and create the missing
   ones the task depends on.
1. **Spec** — what and why, in business terms: context, requirements,
   acceptance criteria. No code. A working draft, never committed.
2. **Plan** — how to build it, the simplest design that satisfies the spec.
   Run `scripts/scan.sh` again before starting it. Also a working draft.
3. **Implementation** — code exactly what the plan says, only after the spec
   and the plan exist and are approved.
4. **Close the loop** — as soon as the work is done, write an ADR for each
   lasting decision it took (superseding the ADRs it replaces), record its
   shortcuts there, and bring affected contexts up to date.

**What is versioned are the ADRs.** Contexts, artifacts, specs, plans and
teams are local: they live in `miniverse/.local/`, which the miniverse's
`.gitignore` keeps out of git. What must
outlive the work goes in `miniverse/adrs/`: short, numbered Architecture
Decision Records, one decision each (Context, Decision, Consequences),
never rewritten once accepted, only superseded by a newer one.
`adrs/AGENTS.md` says how to write them.

Around the loop:

- **Knowledge is a context, a decision is an ADR, anything else is an
  artifact.** Findings and explanations are saved in `.local/contexts/` (each with a
  one-line summary, a creation date and a last-updated date, so an agent can
  judge relevance without opening it). Decisions and their reasons are ADRs in
  `adrs/`. Diagrams, exports, reports and drafts go in `.local/artifacts/`.
- **Miniverses nest, to any depth.** A miniverse can sit inside a directory
  covered by a higher-level one, which can sit inside another, and so on.
  `scripts/scan.sh` finds them by their `.miniverse` marker (not by folder name) and
  writes `catalog.md`: the projects the miniverse covers (or a statement that it
  belongs to a single project) and the path of every nested miniverse, as a tree.
  Agents use the catalog, never a file-tree search, to go to a nested
  miniverse, **reuse the contexts** already documented there and read its ADRs
  for limitations and decisions already taken.
- **Projects stay current.** `scripts/sync.sh` uses the catalog to find every
  level of repositories, logs the branch of each and runs `git pull --ff-only`;
  `./scripts/sync.sh --main` first moves each one to `main`.
- **Conflicts are resolved before work proceeds.** If a lower-level ADR
  conflicts with a higher-level one, the higher level prevails unless it is
  deliberately superseded. The higher the level, the higher the precedence.

Every file reads on its own, so any agent can resume cold: read the root
`AGENTS.md`, then `miniverse/AGENTS.md`, and follow the flow.

## Quick start

SpaceKid is one small program (about 2.5 MB) with nothing else to install. It
runs natively on Linux and macOS, on Intel/AMD and ARM (Apple Silicon). Three
steps take you from nothing to a miniverse; none needs `sudo`.

**1. Install (once).** Download the installer, then run it:

```bash
curl -fLO https://github.com/victorradael/spacekid/releases/latest/download/install.sh
sh install.sh
```

It downloads the right file for your computer, checks it against the
release's checksums (and installs nothing if the check fails), and puts it in
`~/.local/bin`. If you used the old container shortcut, it finds it and asks
before removing it; see [Coming from the container](#coming-from-the-container).
It is a short script: open `install.sh` to read it before running it.

If it says `~/.local/bin` is not on your `PATH` (the macOS default), run the
line it prints once, then open a new terminal.

**2. Check it works.**

```bash
spacekid --help
```

**3. Use it, from the directory you want to work in** — a single repository,
several repositories side by side, or an empty folder:

```bash
spacekid init
```

```
created: AGENTS.md
created: miniverse/AGENTS.md
created: miniverse/.miniverse
created: miniverse/.gitignore
created: miniverse/scripts/scan.sh
created: miniverse/scripts/sync.sh
created: miniverse/catalog.md
created: miniverse/ponytail.md
created: miniverse/adrs/AGENTS.md
created: miniverse/.local/contexts/AGENTS.md
created: miniverse/.local/artifacts/AGENTS.md
created: miniverse/.local/specs/AGENTS.md
created: miniverse/.local/plans/AGENTS.md
created: miniverse/.local/teams/AGENTS.md
```

Afterwards, from the same directory (or with `--path <dir>`):

```bash
spacekid scan          # refresh miniverse/catalog.md (runs miniverse/scripts/scan.sh)
spacekid sync          # git pull --ff-only on every repository (runs miniverse/scripts/sync.sh)
spacekid sync --main   # move every repository to main first
```

They print exactly what the scripts print and return their exit status. If the
directory has no miniverse (or its scripts are missing), run `spacekid init`.
A miniverse created before the scripts moved to `miniverse/scripts/` gets them
there on the next `spacekid init`; the old root copies can then be deleted.
After updating SpaceKid, run `spacekid init` again to bring the miniverse's
scripts and guides up to date.

From now on, `spacekid` is all you type.

In a color terminal, `init` prints a banner and color-coded results
(✔ created, ↻ updated, ✚ appended, • skipped). Run `spacekid` with no arguments to open an
interactive menu (create a miniverse, scan, sync, update or uninstall SpaceKid, about, quit);
it also tells you when a newer release is out. When output is piped or redirected, or `NO_COLOR` is set, the
output stays plain text, and running `spacekid` with no arguments prints the
usage help instead.

## Install, update and uninstall

| Task | Command |
|---|---|
| Install or update to the latest release | `sh install.sh` |
| Update to the latest release | `spacekid update` |
| Install a specific release | `sh install.sh --version v3.0.0` (any release from v3.0.0 on, listed on the [releases page](https://github.com/victorradael/spacekid/releases)) |
| Check the installed version | `spacekid version` |
| Uninstall | `spacekid uninstall`, or `sh install.sh --uninstall` (also removes the old container shortcut), or simply `rm ~/.local/bin/spacekid` |
| Answer yes to every question (scripts, CI) | add `--yes` |

Get `install.sh` as in step 1 of the [Quick start](#quick-start).
`SPACEKID_INSTALL_DIR=/other/folder sh install.sh` installs somewhere else.

Uninstalling removes SpaceKid completely: it writes nothing else to your
computer (no configuration, cache, history or telemetry). The miniverses you
created are your files and stay where they are.

`spacekid update` downloads the latest release for your system, checks it
against the release's `SHA256SUMS` as `install.sh` does, and replaces the
installed binary in one step; if anything fails, nothing changes. After
updating, run `spacekid init` in each miniverse to update its scripts and
guides. Opening the menu (`spacekid` with no arguments) asks GitHub which
release is the latest, with a 2-second limit, and suggests updating when a
newer one is out; nothing is sent besides that request and nothing is stored.

**What it can touch.** SpaceKid runs as you, with no special privileges, and
only writes inside the directory you run it in (or the one given with
`--path`). `init` never deletes a file and only overwrites the scripts and
guides SpaceKid owns (see [Existing files and repeated runs](#existing-files-and-repeated-runs)),
never writes into a file that is a link, and stops with an error instead of following a link that
leads outside that directory. `scan` and `sync` run that miniverse's own
`scripts/scan.sh` and `scripts/sync.sh`, and `sync` runs `git`, which runs the repositories' git hooks: run
them only in directories you trust, as you would any script in a repository
you cloned.

**Requirements.** Linux or macOS, and `curl` or `wget` to install. `sync`
also needs `git`.

**Installing by hand.** To do what `install.sh` does yourself, download
`spacekid-<os>-<arch>` (`linux` or `darwin`, `amd64` or `arm64`) and
`SHA256SUMS` from the [releases page](https://github.com/victorradael/spacekid/releases),
check it with `grep " spacekid-<os>-<arch>$" SHA256SUMS | sha256sum -c` (on
macOS, `shasum -a 256 -c`), then `install -m 755 spacekid-<os>-<arch> ~/.local/bin/spacekid`.
To also check that the file was built by this project's release pipeline
from its public source, run `gh attestation verify spacekid-<os>-<arch> --repo victorradael/spacekid`
(needs the [GitHub CLI](https://cli.github.com/)).

## Commands and options

```
spacekid <command> [options]
```

| Command | What it does |
|---|---|
| `spacekid init` | Create a miniverse in the current folder. Run it again to update the miniverse's scripts and guides; your other files are kept. |
| `spacekid init --path PATH` | Create it in another folder (created if missing). |
| `spacekid init --name NAME` | Name written into the guides and the marker. Default: the `name` in `pyproject.toml` if present, otherwise the folder name. |
| `spacekid scan` | Refresh `miniverse/catalog.md`: the projects the miniverse covers and the miniverses nested below it. |
| `spacekid sync` | Update every repository with `git pull --ff-only` and log each branch. |
| `spacekid sync --main` | Switch every repository to `main` first, then update. |
| `spacekid prompt team` | Print a prompt that directs any AI agent to create a team of seats from the repository in the current folder. |
| `spacekid prompt openrig` | Print a prompt that directs any AI agent to set up [OpenRig](https://github.com/mvschwarz/openrig) from the miniverse's seats (it creates the team first if there is none). |
| `spacekid openrig` | Open an interactive [Claude Code](https://claude.com/claude-code) session that starts with the OpenRig prompt. Needs the `claude` command; the menu lists it as "Configure OpenRig with Claude" only when Claude is installed. |
| `spacekid rig` | Start the miniverse's team in OpenRig (`rig up` on the team's `rig.yaml`). Listed in the menu and help only when OpenRig, tmux and a configured team exist; called anyway, it names what is missing. |
| `spacekid update` | Update SpaceKid itself to the latest release, checked against its `SHA256SUMS`. |
| `spacekid uninstall [--yes]` | Remove SpaceKid after a yes (`--yes` skips the question). Your miniverses stay. |
| `spacekid help [command]` | Show help, for one command if you name it. Same as `--help`. |
| `spacekid version` | Show the installed version. Same as `--version`. |
| `spacekid` | In a terminal, pick from a menu; it says when a newer release is out. |

The OpenRig prompt makes the agent read OpenRig's current README, tell you
what it will install and change (with a dry run first), and wait for your yes
before installing. It writes the team's topology to `rig.yaml` and never
starts the rig: `spacekid rig` does, when you run it. SpaceKid itself installs nothing and only hands the
prompt to the agent.

Once the team exists, [Running your team with OpenRig](docs/openrig.md) shows how
to start, stop, resume and switch teams and projects.

`scan` and `sync` also take `--path PATH` to work on another folder. A
mistyped command says which commands exist and how to get help.

## The miniverse

SpaceKid has a single model. Whatever the directory — a single repository,
several repositories side by side, or an empty folder — `init` creates the same
`miniverse/` folder plus a short root `AGENTS.md` that tells any agent to read
the miniverse's guide before doing anything.

```
workspace/
├── AGENTS.md              # short: this directory works through a miniverse
├── api/  web/             # your repositories, untouched (if any)
└── miniverse/
    ├── AGENTS.md          # the flow, folder map, placement rule, rules
    ├── .miniverse         # marker: what makes this folder a miniverse
    ├── .gitignore         # keeps .local/ out of git
    ├── scripts/
    │   ├── scan.sh        # standalone script that writes catalog.md
    │   └── sync.sh        # standalone script: log the branch and git pull every repo
    ├── catalog.md         # generated: projects covered + nested miniverses (paths)
    ├── ponytail.md        # how every agent works, always (adapted from ponytail)
    ├── adrs/              # one ADR per decision: what is versioned
    │   └── AGENTS.md      # how to write an ADR
    └── .local/            # local working files: never committed
        ├── contexts/AGENTS.md   # how to write a context (knowledge)
        ├── artifacts/AGENTS.md  # how to organize artifacts (every other file)
        ├── specs/AGENTS.md      # how to write a spec
        ├── plans/AGENTS.md      # how to write an implementation plan
        └── teams/AGENTS.md      # how to form and run a team of agents
```

- Every folder that holds a kind of document has its own `AGENTS.md` with the
  structure and patterns its files follow. Agents read it before creating or
  editing anything there.
- `.local/teams/AGENTS.md` guides work split across several AI agents, using
  **seats**, the model proposed by [OpenRig](https://github.com/mvschwarz/openrig).
  A seat is a durable position with one responsibility and an address
  (`builder@core`). Whoever sits in it, the *occupant* (model, tool, working
  level), can be replaced without redefining the seat. Seats belong to the
  miniverse, so they outlive plans: a plan only staffs the seats it needs.
  Seats are grouped in pods and connected by *links* declared once in
  `TEAM.md` (what is handed over, from whom to whom), so work does not have to
  pass through a single coordinator. When an occupant leaves, it updates the
  seat's `memory.md` for the next one. The guide suggests four starting seats
  (lead, builder, reviewer, scout), sets which model tier each runs on and how
  each applies `ponytail.md`. A team is saved as `.local/teams/<team>/`:
  `TEAM.md` plus `seats/<seat>/SEAT.md` and `memory.md`. SpaceKid takes only
  OpenRig's data model, as files: no daemon, tmux or messaging. It ships no
  agents and never creates them; the guide directs your AI tool, which builds
  the folder and starts the occupants.
- `ponytail.md` is the miniverse's own copy of the
  [ponytail](https://github.com/DietrichGebert/ponytail) rules (MIT), adapted
  to the flow. Every agent follows it on every task, alone or in a team: the
  smallest complete change, a short reply naming what was skipped, a review
  before any change is done, and a ledger of shortcuts. Nothing is installed.
- `scripts/scan.sh` needs only a POSIX shell (`find`, `sort`, `sed`, `tr`,
  `cmp`, `mv`) and works without SpaceKid. Run it from the miniverse folder:
  `./scripts/scan.sh`. It never changes your repositories; it only reads them, looking
  for other miniverses. Repeated runs with nothing changed produce the same
  `catalog.md`.
- `scripts/sync.sh` needs only a POSIX shell and `git`. Run
  `./scripts/sync.sh` to log the branch of every repository at this level and
  at each nested miniverse's level and update it with `git pull --ff-only`,
  or `./scripts/sync.sh --main` to move
  each repository to `main` first. Repositories with uncommitted changes are
  never moved, a diverged branch is never merged, and one failing repository
  does not stop the others (the script exits `1` and says which ones need
  attention). It never asks for input.
- A fresh clone has no `.local/`: run `spacekid init` to recreate its folder
  guides. Moving an older miniverse's `contexts/`, `artifacts/` and `sdd/`
  into `.local/` is manual.
- Migration from the retired `project` and `brain` modes is manual. Specs and
  plans are no longer committed: record the decisions that still matter as
  ADRs in `miniverse/adrs/`.

## Existing files and repeated runs

`init` never deletes a file. It sorts the files it writes by who owns them:

- **SpaceKid owns** the scripts (`miniverse/scripts/scan.sh`, `sync.sh`) and
  the agent guides (`miniverse/AGENTS.md` and the six folder guides:
  `adrs`, `.local/contexts`, `.local/artifacts`, `.local/specs`,
  `.local/plans`, `.local/teams`). `init` replaces them with the template of
  the installed version, so running it again is how a miniverse is updated.
  Edits made to them are lost: put project rules in the root `AGENTS.md`.
- **The project owns** everything else: the root `AGENTS.md`, `.miniverse`,
  `catalog.md`, `ponytail.md`, ADRs and everything in `.local/`. `init`
  creates them when missing and never changes them, except `.gitignore`,
  which gets the SpaceKid rules added to its end when it lacks them.

The guides keep the name the miniverse was created with (from `.miniverse`)
unless `--name` is given. For each file `init` reports one of four outcomes:

| Message | When | What happened |
|---|---|---|
| `created: <file>` | the file did not exist | written from the template |
| `updated: <file>` | a script or guide SpaceKid owns differs from the template | replaced with the template |
| `appended to: <file>` | `miniverse/.gitignore` exists but lacks the SpaceKid rules | the rules were added to the end; your lines are kept |
| `skipped (already exists): <file>` | the file exists and needs nothing, or is a link | left untouched |

Running `init` again with the same SpaceKid version changes nothing:

```
$ spacekid init        # second run in the same directory
skipped (already exists): AGENTS.md
skipped (already exists): miniverse/AGENTS.md
skipped (already exists): miniverse/.miniverse
skipped (already exists): miniverse/.gitignore
skipped (already exists): miniverse/scripts/scan.sh
skipped (already exists): miniverse/scripts/sync.sh
skipped (already exists): miniverse/catalog.md
skipped (already exists): miniverse/ponytail.md
skipped (already exists): miniverse/adrs/AGENTS.md
skipped (already exists): miniverse/.local/contexts/AGENTS.md
skipped (already exists): miniverse/.local/artifacts/AGENTS.md
skipped (already exists): miniverse/.local/specs/AGENTS.md
skipped (already exists): miniverse/.local/plans/AGENTS.md
skipped (already exists): miniverse/.local/teams/AGENTS.md
```

## Troubleshooting

**`spacekid: command not found` after installing.**
`~/.local/bin` is not on your `PATH`, or this terminal has not reloaded your
profile. Run the line `install.sh` printed, then open a new terminal.

**`spacekid` still starts Docker after installing.**
The old container shortcut is still loaded. Open a new terminal (or run
`unalias spacekid`). If it persists, run `sh install.sh` again and answer
yes when it offers to remove the shortcut.

**macOS: "spacekid cannot be opened because the developer cannot be verified".**
This happens when the file was downloaded with a browser, which marks it as
quarantined; `install.sh` does not. Install with `install.sh`, or check the
checksum as in [Installing by hand](#install-update-and-uninstall), then run
`xattr -d com.apple.quarantine ~/.local/bin/spacekid`.

**`checksum mismatch` from the installer.**
The download is incomplete or was altered, and nothing was installed. Run
`sh install.sh` again; if it keeps failing, open an issue and do not install
by hand.

**`permission denied` when SpaceKid writes.**
You do not own the directory. SpaceKid never asks for more rights: run it in
a directory you own. Files created by the old container shortcut without
`-u` may belong to `root`; fix them with `sudo chown -R "$(id -u):$(id -g)" miniverse AGENTS.md`.

## Coming from the container

SpaceKid is no longer published as a container image, and nothing changes in
your miniverses: the commands, their options and the files they create are
the same. To switch, run the installer from the [Quick start](#quick-start):

1. `sh install.sh` installs the program, then finds the old
   `alias spacekid='docker run ...'` line (in `~/.zshrc`, `~/.bashrc`,
   `~/.bash_profile` or `~/.profile`, or fish's `spacekid.fish`) and asks
   before removing it. The file is backed up first as
   `<file>.spacekid-backup`.
2. It then offers to delete the old image (`docker rmi`).
3. Open a new terminal, and `spacekid version` shows the new program.

Said no? Nothing was changed: delete the line yourself and remove the image
with `docker rmi $(docker images -q victorradael/spacekid)`. Until the line is
gone, `spacekid` keeps running the container.

Older installs from the retired npm package or `pipx` are removed with
`npm uninstall -g spacekid` or `pipx uninstall spacekid`.

## Issues and contributing

- Report bugs and ideas at <https://github.com/victorradael/spacekid/issues>.
- Contributions are welcome as pull requests. This project follows its own
  loop: start from context, then a spec and a plan (drafts, not committed),
  then the code, closing with an ADR in `miniverse/adrs/` for each decision.
  Read `AGENTS.md` in the repository first.
- Commits follow [Conventional Commits](https://www.conventionalcommits.org/);
  releases are generated from them.
- The CLI is written in Go, standard library only. That is an internal
  detail, not something users need. To run the tests locally, see
  [MAINTAINING.md](MAINTAINING.md).
- Maintainers: see [MAINTAINING.md](MAINTAINING.md).

## Repository layout

```
/AGENTS.md                         # short pointer to the miniverse
/miniverse/AGENTS.md               # the flow, folder map and rules
/miniverse/adrs/NNNN-<title>.md    # SpaceKid's decisions, one per ADR
/*.go                # the CLI and its tests
/scripts/install.sh  # installer, published with every release
/templates/          # every file init writes, embedded in the binary
/MAINTAINING.md      # release process and maintainer setup
```

## Language

All documentation — specs, plans, ADRs, contexts, `AGENTS.md` files, this README — is written
in English, regardless of the language used in conversation with the agent.
