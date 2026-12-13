![SpaceKid](https://raw.githubusercontent.com/victorradael/spacekid/main/assets/spacekid_logo.jpg)

A minimalist spec kit for agentic development. One command creates a
**miniverse** in your directory: a small, self-contained world holding the
knowledge, the produced files and the spec-driven workflow that AI agents (and
humans) need to work well — instead of ad-hoc prompting. It works on projects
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
    A["0. Context\nrun ./scan.sh,\nread catalog.md,\nconsult or create contexts"] --> B["1. Spec\nbusiness intent,\nacceptance criteria"]
    B --> C["2. Plan\ntechnical design\nKISS + SOLID"]
    C --> D["3. Implementation\ncode, following\nthe plan"]
    D --> E["4. Close the loop\nstatuses, deviations,\ncontexts, traceability"]
    E -.->|"next piece of work"| A

    style A fill:#fff4cc,stroke:#a16207
    style B fill:#e0f2ff,stroke:#0369a1
    style C fill:#e0f7ea,stroke:#15803d
    style D fill:#fef3e0,stroke:#b45309
    style E fill:#fbe0f0,stroke:#a21caf
```

0. **Context (mandatory first step).** Before any work, run the miniverse's
   `scan.sh` (it refreshes `catalog.md`), read the catalog, consult the
   existing contexts and create the missing ones the task depends on.
1. **Spec** — what and why, in business terms: context, requirements,
   acceptance criteria. No code. Carries a creation date, a last-updated date
   and a traceability section.
2. **Plan** — how to build it, the simplest design that satisfies the spec.
   Run `scan.sh` again before starting it.
3. **Implementation** — code exactly what the plan says, only after the spec
   and the plan exist and are approved.
4. **Close the loop** — as soon as the work is done, set the plan to `Done` and
   the spec to `Implemented`, record deviations, bring affected specs, plans
   and contexts up to date, and register every plan, context and artifact in
   the originating spec's traceability section (with the date it was added),
   refreshing the spec's last-updated date.

Around the loop:

- **Knowledge is a context, anything else is an artifact.** Findings,
  decisions and explanations are saved in `contexts/` (each with a one-line
  summary, a creation date and a last-updated date, so an agent can judge
  relevance without opening it). Diagrams, exports, reports and drafts go in
  `artifacts/`.
- **Miniverses nest, to any depth.** A miniverse can sit inside a directory
  covered by a higher-level one, which can sit inside another, and so on.
  `scan.sh` finds them by their `.miniverse` marker (not by folder name) and
  writes `catalog.md`: the projects the miniverse covers (or a statement that it
  belongs to a single project) and the path of every nested miniverse, as a tree.
  Agents use the catalog, never a file-tree search, to go to a nested
  miniverse, **reuse the contexts** already documented there and read its specs
  for limitations and decisions already taken.
- **Projects stay current.** `sync.sh` uses the catalog to find every level of
  repositories, logs the branch of each and runs `git pull --ff-only`;
  `./sync.sh --main` first moves each one to `main`.
- **Conflicts are resolved before work proceeds.** If a lower-level spec
  conflicts with a higher-level one, the higher level prevails unless it is
  deliberately updated. The higher the level, the higher the precedence.
- **Everything is traceable.** Each spec indexes the plans, contexts and
  artifacts created from it, each entry dated, so you can follow the process
  from rule to result.

Every file reads on its own, so any agent can resume cold: read the root
`AGENTS.md`, then `miniverse/AGENTS.md`, and follow the flow.

## Quick start

SpaceKid is one small program (about 2.5 MB) with nothing else to install. It
runs natively on Linux and macOS, on Intel/AMD and ARM (Apple Silicon). Three
steps take you from nothing to a miniverse; none needs `sudo`.

**1. Download and verify (once).**

```bash
os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m); case "$arch" in x86_64) arch=amd64 ;; aarch64) arch=arm64 ;; esac
base=https://github.com/victorradael/spacekid/releases/latest/download
curl -fLO "$base/spacekid-$os-$arch" -fLO "$base/SHA256SUMS"
grep " spacekid-$os-$arch\$" SHA256SUMS | sha256sum -c    # macOS: replace sha256sum -c with shasum -a 256 -c
```

The last line must print `OK`. If it does not, delete the file and do not run
it. To also check that the file was built by this project's release pipeline
from its public source, run `gh attestation verify "spacekid-$os-$arch" --repo victorradael/spacekid`
(needs the [GitHub CLI](https://cli.github.com/)).

**2. Install it for your user (once).**

```bash
mkdir -p ~/.local/bin
install -m 755 "spacekid-$os-$arch" ~/.local/bin/spacekid
rm "spacekid-$os-$arch" SHA256SUMS
```

If `spacekid --version` then says `command not found`, `~/.local/bin` is not
on your `PATH` (the macOS default). Add it once, using `~/.zshrc` for zsh (the
macOS default) or `~/.bashrc` for bash:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc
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
created: miniverse/scan.sh
created: miniverse/sync.sh
created: miniverse/catalog.md
created: miniverse/ponytail.md
created: miniverse/contexts/AGENTS.md
created: miniverse/artifacts/AGENTS.md
created: miniverse/sdd/specs/AGENTS.md
created: miniverse/sdd/plans/AGENTS.md
created: miniverse/sdd/teams/AGENTS.md
created: miniverse/contexts/.gitkeep
created: miniverse/artifacts/.gitkeep
```

Afterwards, from the same directory (or with `--path <dir>`):

```bash
spacekid scan          # refresh miniverse/catalog.md (runs miniverse/scan.sh)
spacekid sync          # git pull --ff-only on every repository (runs miniverse/sync.sh)
spacekid sync --main   # move every repository to main first
```

They print exactly what the scripts print and return their exit status. If the
directory has no miniverse (or its scripts are missing), run `spacekid init`.

From now on, `spacekid` is all you type.

In a color terminal, `init` prints a banner and color-coded results
(✔ created, ✚ appended, • skipped). Run `spacekid` with no arguments to open an
interactive menu (create a miniverse, about, quit). When output is piped or redirected, or `NO_COLOR` is set, the
output stays plain text, and running `spacekid` with no arguments prints the
usage help instead.

## Install, update and uninstall

| Task | How |
|---|---|
| Install | The [Quick start](#quick-start) steps 1 and 2. |
| Pin a version | In step 1, replace `releases/latest/download` with `releases/download/v1.2.3` (any tag from the [releases page](https://github.com/victorradael/spacekid/releases)). |
| Update | Repeat steps 1 and 2: the new file replaces the old one. |
| Check the version | `spacekid --version` |
| Uninstall | `rm ~/.local/bin/spacekid` |

Uninstalling removes SpaceKid completely: it writes nothing else to your
computer (no configuration, cache, history or telemetry). The miniverses you
created are your files and stay where they are.

**What it can touch.** SpaceKid runs as you, with no special privileges, and
only writes inside the directory you run it in (or the one given with
`--path`). `init` never overwrites or deletes a file, never writes into a file
that is a link, and stops with an error instead of following a link that
leads outside that directory. `scan` and `sync` run that miniverse's own `scan.sh` and
`sync.sh`, and `sync` runs `git`, which runs the repositories' git hooks: run
them only in directories you trust, as you would any script in a repository
you cloned.

**Requirements.** Linux or macOS. `sync` also needs `git`.

## Commands and options

```
spacekid [--version] [-h] init [--path PATH] [--name NAME]
```

| Command / option | Description |
|---|---|
| `--version` | Print the installed version and exit. |
| `-h`, `--help` | Show help. Also works after `init`. |
| `init` | Create a miniverse. The only command. |
| `init --path PATH` | Directory to create the miniverse in; created if missing. Default: current directory. |
| `init --name NAME` | Name written into the guides and the marker. Default: the `name` in `pyproject.toml` if present, otherwise the directory name. |

Put the options after `init`. SpaceKid works on the current folder, so
`--path` is rarely needed:

```bash
spacekid init --name "My App"
```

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
    ├── scan.sh            # standalone script that writes catalog.md
    ├── sync.sh            # standalone script: log the branch and git pull every repo
    ├── catalog.md         # generated: projects covered + nested miniverses (paths)
    ├── ponytail.md        # how every agent works, always (adapted from ponytail)
    ├── contexts/          # knowledge produced while working
    │   └── AGENTS.md      # how to write a context
    ├── artifacts/         # every other generated file
    │   └── AGENTS.md      # how to organize artifacts
    └── sdd/
        ├── specs/AGENTS.md    # how to write a spec
        ├── plans/AGENTS.md    # how to write an implementation plan
        └── teams/AGENTS.md    # how to form and run a team of agents
```

- Every folder that holds a kind of document has its own `AGENTS.md` with the
  structure and patterns its files follow. Agents read it before creating or
  editing anything there.
- `sdd/teams/AGENTS.md` guides work split across several AI agents: when a
  team is worth it, one responsibility per role, which model tier each role
  runs on, how work is handed over, and how each role applies `ponytail.md`.
  Each team is saved as a folder, `sdd/teams/<team>/`: a `TEAM.md` and one
  `agents/<member>/AGENTS.md` per member, the layout Paperclip uses for teams.
  SpaceKid ships no agents and never creates or installs them: the guide
  directs your AI tool, which builds the team folder and creates the agents.
- `ponytail.md` is the miniverse's own copy of the
  [ponytail](https://github.com/DietrichGebert/ponytail) rules (MIT), adapted
  to the flow. Every agent follows it on every task, alone or in a team: the
  smallest complete change, a short reply naming what was skipped, a review
  before any change is done, and a ledger of shortcuts. Nothing is installed.
- `scan.sh` needs only a POSIX shell (`find`, `sort`, `sed`, `tr`, `cmp`, `mv`)
  and works without SpaceKid. Run it from the miniverse folder:
  `./scan.sh`. It never changes your repositories; it only reads them, looking
  for other miniverses. Repeated runs with nothing changed produce the same
  `catalog.md`.
- `sync.sh` needs only a POSIX shell and `git`. Run `./sync.sh` to log the
  branch of every repository at this level and at each nested miniverse's
  level and update it with `git pull --ff-only`, or `./sync.sh --main` to move
  each repository to `main` first. Repositories with uncommitted changes are
  never moved, a diverged branch is never merged, and one failing repository
  does not stop the others (the script exits `1` and says which ones need
  attention). It never asks for input.
- The `.gitkeep` files keep the empty folders in version control.
- Migration from the retired `project` and `brain` modes is manual: move your
  old root `specs/` and `plans/` (or `brain/sdd/`) into `miniverse/sdd/`.

## Existing files and repeated runs

`init` never deletes or overwrites your content. For each file it reports one
of three outcomes:

| Message | When | What happened |
|---|---|---|
| `created: <file>` | the file did not exist | written from the template |
| `appended to: <file>` | one of the five folder guides (`contexts`, `artifacts`, `sdd/specs`, `sdd/plans`, `sdd/teams`) exists but does not contain the SpaceKid rules | the standard rules were added to the end; your content is kept |
| `skipped (already exists): <file>` | the file exists and needs nothing: `AGENTS.md`, `miniverse/AGENTS.md`, `.miniverse`, `scan.sh`, `catalog.md`, `ponytail.md`, the `.gitkeep` files, or a folder guide that already contains the SpaceKid rules | left untouched |

Running `init` again is safe: a directory that already has a miniverse is left
exactly as it is, even if you edited the files around the rules.

```
$ spacekid init        # second run in the same directory
skipped (already exists): AGENTS.md
skipped (already exists): miniverse/AGENTS.md
skipped (already exists): miniverse/.miniverse
skipped (already exists): miniverse/scan.sh
skipped (already exists): miniverse/sync.sh
skipped (already exists): miniverse/catalog.md
skipped (already exists): miniverse/ponytail.md
skipped (already exists): miniverse/contexts/AGENTS.md
skipped (already exists): miniverse/artifacts/AGENTS.md
skipped (already exists): miniverse/sdd/specs/AGENTS.md
skipped (already exists): miniverse/sdd/plans/AGENTS.md
skipped (already exists): miniverse/sdd/teams/AGENTS.md
skipped (already exists): miniverse/contexts/.gitkeep
skipped (already exists): miniverse/artifacts/.gitkeep
```

## Troubleshooting

**`spacekid: command not found` after installing.**
`~/.local/bin` is not on your `PATH`, or this terminal has not reloaded your
profile. Follow the end of step 2 of the [Quick start](#quick-start), or open
a new terminal.

**macOS: "spacekid cannot be opened because the developer cannot be verified".**
This happens when the file was downloaded with a browser, which marks it as
quarantined; `curl` does not. Verify the checksum as in step 1, then run
`xattr -d com.apple.quarantine ~/.local/bin/spacekid`.

**The checksum check fails or prints nothing.**
The download is incomplete or `os`/`arch` do not match a published file
(`uname -s` must be Linux or Darwin, `uname -m` x86_64, aarch64 or arm64).
Delete the files and repeat step 1; never run a file that failed the check.

**`permission denied` when SpaceKid writes.**
You do not own the directory. SpaceKid never asks for more rights: run it in
a directory you own. Files created by the old container shortcut without
`-u` may belong to `root`; fix them with `sudo chown -R "$(id -u):$(id -g)" miniverse AGENTS.md`.

**Migrating from the container image.**
SpaceKid is no longer published as a container image. Install it with the
[Quick start](#quick-start), then remove the old setup:

1. Delete the `alias spacekid='docker run ...'` line from your shell profile
   (`~/.zshrc`, `~/.bashrc` or `~/.bash_profile`; for fish, delete
   `~/.config/fish/functions/spacekid.fish`), and open a new terminal.
2. Remove the image: `docker rmi $(docker images -q victorradael/spacekid)`.

Your miniverses need no change: the commands and the files they create are
the same. Older installs from the retired npm package or `pipx` are removed
with `npm uninstall -g spacekid` or `pipx uninstall spacekid`.

## Issues and contributing

- Report bugs and ideas at <https://github.com/victorradael/spacekid/issues>.
- Contributions are welcome as pull requests. This project follows its own
  loop: start from context, then a spec in `miniverse/sdd/specs/`, then a plan in
  `miniverse/sdd/plans/`, then the code. Read `AGENTS.md` in the repository first.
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
/miniverse/contexts/               # SpaceKid's own knowledge
/miniverse/sdd/specs/<name>.md     # one per feature, business-only
/miniverse/sdd/plans/<name>.md     # one per spec, technical design + status
/*.go                # the CLI and its tests
/templates/          # every file init writes, embedded in the binary
/MAINTAINING.md      # release process and maintainer setup
```

## Language

All documentation — specs, plans, contexts, `AGENTS.md` files, this README — is written
in English, regardless of the language used in conversation with the agent.
