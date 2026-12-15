# 0005. `init` replaces the scripts and guides it owns

Status: Accepted
Date: 2026-12-15

## Context

`spacekid init` never overwrote a file and appended the rules to existing
folder guides. A miniverse therefore kept the scripts and guides of the
version that created it, and an old guide ended up holding both the old and
the new rules. The owner asked (FAB-45) for an update policy that replaces
the scripts and agent guides `init` creates.

## Decision

`init` sorts the files it writes by owner:

- **SpaceKid** owns `miniverse/scripts/*.sh`, `miniverse/AGENTS.md` and the
  folder guides (`adrs/AGENTS.md`, `.local/*/AGENTS.md`). `init` replaces
  each one that differs from the installed template and reports it as
  `updated`; running `init` again is how a miniverse is updated.
- **The project** owns the rest: the root `AGENTS.md`, `.miniverse`,
  `catalog.md`, `ponytail.md`, the ADRs and `.local/` content. `init` only
  creates them when missing; `.gitignore` still gets missing rules appended.
- On an update, the guides keep the name in `.miniverse` unless `--name` is
  given. Links are still never written through.

## Alternatives

- A separate `spacekid update` command: rejected, `init` already knows every
  file and a second command doubles the surface for the same job.
- Replacing the root `AGENTS.md` and `ponytail.md` too: rejected, the first
  holds the project overview and the second is refreshed from upstream
  ponytail by hand.

## Consequences

- Updating SpaceKid and running `init` brings every miniverse to the new
  rules, with no leftover old text.
- Edits to an owned script or guide are lost on the next `init`: project
  rules go in the root `AGENTS.md`. This repository's ponytail check lives
  there and in `MAINTAINING.md` for that reason.
