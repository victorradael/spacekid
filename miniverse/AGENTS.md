# Miniverse — spacekid

## Purpose

This folder is a miniverse: a self-contained world holding everything an agent
needs to work well here — the knowledge gathered along the way, the decisions
taken, the files produced, and the spec-driven workflow that turns intent into
software.

## Always On: Ponytail

Every agent working here follows `ponytail.md` on every task, always: alone
or in a team, whatever its model or agent tool. It is the miniverse's own
copy of the ponytail rules: the smallest complete change, a short reply that
names what was skipped, a review before any change is done, and a ledger of
the shortcuts taken. There is nothing to install. Read it before step 0.

## The Flow

The flow is the heart of this miniverse. Every piece of work follows these
steps, in order, with no skipping:

0. **Context (mandatory first step).** Before executing anything:
   1. Run `./scripts/scan.sh` from this folder to refresh `catalog.md`. Run it
      again before starting any spec and before starting any plan.
   2. Read `catalog.md`. It says whether this miniverse belongs to a single
      project or covers several (each listed by its path), and lists the nested
      miniverses below this one, at any depth, each by its path. Use it, and
      never search the file tree, to reach them.
   3. Go to each nested miniverse the work touches and reuse its `.local/contexts/`
      instead of rediscovering what is already documented.
   4. Read the ADRs the work touches, in `adrs/` here and in each nested
      miniverse it reaches, looking for limitations and decisions already
      taken that the work must respect or deliberately supersede.
   5. Run `./scripts/sync.sh` before reading the current state of the
      projects, so every repository is on its latest commit. Use
      `./scripts/sync.sh --main` to also move every repository to `main`.
   6. Consult the existing files in `.local/contexts/` and create the missing contexts
      the task depends on. Do not proceed until they exist.
   7. Check upstream ponytail for a release newer than the one recorded in
      `ponytail.md`, following `.local/contexts/ponytail.md`. The check and any
      refresh are manual and done by the agent; nothing is installed. A
      newer release is carried in as its own change, never mixed into the
      task at hand.
1. **Spec.** Write a spec in `.local/specs/`, following `.local/specs/AGENTS.md`.
   It is a working draft: never committed.
2. **Plan.** Write an implementation plan in `.local/plans/`, following
   `.local/plans/AGENTS.md`. Also a working draft: never committed.
3. **Implementation.** Build what the plan describes, following
   `ponytail.md`. When the plan needs several agents, form the team first,
   following `.local/teams/AGENTS.md`. No change is done until it passes the
   review in `ponytail.md`.
4. **Close the loop.** As soon as the work finishes:
   - set the plan status and record any deviation in it;
   - write an ADR in `adrs/` for each lasting decision the work took,
     following `adrs/AGENTS.md`, and mark the ADRs it replaces as superseded;
   - record the work's `shortcut:` markers in its ADR, as `ponytail.md` says;
   - bring up to date every context the work affected.

   The ADRs are what gets committed; everything in `.local/` stays out of
   git, and the spec and plan may be deleted once the loop is closed.

### Conflicts between levels

Miniverses nest: one may sit inside a directory covered by another, to any
depth. When an ADR of a lower-level miniverse conflicts with an ADR of a
higher-level one, surface the conflict and resolve it before work proceeds.
The higher-level ADR prevails unless it is itself deliberately superseded.
With several levels, the higher the level, the higher the precedence.

## Map

- `AGENTS.md` (this file) — the flow, the map, the placement rule, and the rules.
- `ponytail.md` — how every agent works, always: the rules for the smallest
  complete change, the review every change passes, the codebase audit, and
  the shortcut ledger. Adapted from ponytail (MIT); nothing to install.
- `.miniverse` — marker file. A folder is a miniverse because it holds this
  file, not because of its name. Never delete it.
- `.gitignore` — keeps `.local/` out of git.
- `.local/` — the local working files: contexts, artifacts, specs, plans and
  teams. Never committed. On a fresh clone it is missing: run `spacekid init`
  to recreate its folder guides.
- `scripts/` — the miniverse's scripts. Self-contained (POSIX `sh`, no
  SpaceKid needed); run them from this folder.
- `scripts/scan.sh` — scans the directories this miniverse covers and
  rewrites `catalog.md`.
- `scripts/sync.sh` — uses the catalog to find every level of repositories,
  from this one down to the lowest, logs the branch of each, and runs
  `git pull --ff-only`. With `--main`, it first moves each repository to
  `main`. Repositories with uncommitted changes are never moved.
- `catalog.md` — generated: the projects this miniverse covers (or the
  statement that it belongs to a single project) and the nested miniverses below
  this one, each by its path. Never edit it by hand.
- `adrs/` — one ADR per decision: the versioned record of the work.
- `adrs/AGENTS.md` — when and how to write an ADR.
- `.local/contexts/` — every piece of knowledge produced while working: findings,
  how things relate, domain explanations.
- `.local/contexts/AGENTS.md` — how to write a context.
- `.local/artifacts/` — every other generated file that is not knowledge itself:
  diagrams, exports, reports, drafts, and similar.
- `.local/artifacts/AGENTS.md` — how to organize artifacts.
- `.local/specs/` — one spec per feature in progress. Business-only,
  self-contained, never committed.
- `.local/specs/AGENTS.md` — how to write a spec.
- `.local/plans/` — one implementation plan per spec, paired by matching name,
  never committed.
- `.local/plans/AGENTS.md` — how to write an implementation plan.
- `.local/teams/<team>/` — one folder per agent team: `TEAM.md` and one
  `agents/<member>/AGENTS.md` per member, with its model and instructions.
- `.local/teams/AGENTS.md` — when and how to form a team of agents, and how its
  members work. The miniverse never creates agents.

Before creating or editing anything in a folder, read that folder's
`AGENTS.md`.

## Where Things Go

- Anything that is **knowledge** is saved as a context in `.local/contexts/`.
- A **decision** and its reason is an ADR in `adrs/`.
- Any **other file** you produce is an artifact in `.local/artifacts/`.

When in doubt, ask: "Would a future agent need to know this to work well?"
If yes, it is a context. Otherwise, it is an artifact.

## Rules Agents Must Never Break

- Never work on any task without following `ponytail.md`.
- Never consider a change done before it passes the review in `ponytail.md`.
- Never start a task without checking upstream ponytail for a newer release; never install it.
- Never start execution without consulting or creating the context it depends on.
- Never start a spec or a plan without running `./scripts/scan.sh` first.
- Never search the file tree for nested miniverses; use `catalog.md`.
- Never read the current state of the projects without running `./scripts/sync.sh` first.
- Never create or edit anything in a folder without reading that folder's `AGENTS.md`.
- Never save knowledge outside `.local/contexts/`, a decision outside `adrs/`, or any other file outside `.local/artifacts/`.
- Never implement a non-trivial feature without a spec and a plan already in place.
- Never commit anything in `.local/`; commit the work's ADRs instead.
- Never close the loop on work that took a lasting decision without its ADR.
- Never rewrite an accepted ADR's decision; supersede it with a new ADR.
- Never let a context go stale after related work lands elsewhere.
- Never carry on past a conflict between ADRs of different levels; resolve it first, in favor of the higher level.
- Never write a spec that contains implementation details, or a plan that skips referencing its spec.
