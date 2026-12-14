# 0003. Version only ADRs; keep working files in `.local/`

Status: Accepted
Date: 2026-12-14

## Context

Every spec and plan was committed and kept current forever, with dates and a
Traceability index tying them to contexts and artifacts. The owner asked
(FAB-45) to keep the same way of working but to stop persisting specs and
plans: what is versioned in git must be simple, direct ADRs. Contexts,
artifacts and teams were then made local too, all under one folder.

## Decision

- The flow is unchanged: context → spec → plan → implementation → close the
  loop.
- Contexts, artifacts, specs, plans and teams live in `.local/contexts/`,
  `.local/artifacts/`, `.local/specs/`, `.local/plans/` and `.local/teams/`.
  The miniverse's `.gitignore` holds one line, `.local/`.
- What is versioned: the ADRs in `adrs/` and the scaffold (`AGENTS.md`,
  `ponytail.md`, `catalog.md`, `.gitignore`, `.miniverse`, `scripts/`).
- Closing the loop writes one ADR per lasting decision in `adrs/`, following
  `adrs/AGENTS.md`: numbered, one decision each, Context / Decision /
  Consequences, immutable once accepted and superseded by a new ADR. ADRs
  link only to other ADRs.
- The `shortcut:` ledger moves from the plan's Implementation Notes to the
  ADR's Consequences, since the plan is no longer kept.
- `spacekid init` creates the `.local/` folder guides, `adrs/AGENTS.md` and
  the `.gitignore`, appending their rules to existing files that lack them.

## Alternatives

- Ignore only the drafts and keep the `.local/` guides versioned: rejected,
  the owner wants one ignored folder; `init` recreates the guides.

## Consequences

- The committed record is short and only holds what a future agent must
  respect; there are no `Updated` dates or Traceability indexes to maintain.
- A fresh clone has no `.local/`: run `spacekid init` to recreate its guides.
  Knowledge that every clone needs must be an ADR or live in a versioned
  file. This repository's upstream ponytail check moved to `MAINTAINING.md`
  for that reason.
- The repository-level tests check that nothing under `.local/` is committed
  and that every ADR follows the guide.
- This repository's specs and plans were removed from the tree; they remain
  in git history. Its two decision contexts became ADRs 0001 and 0002; the
  decisions of the removed specs are not backfilled as ADRs.
- Existing miniverses keep their old `AGENTS.md` and `ponytail.md` (never
  overwritten) and their old `contexts/`, `artifacts/` and `sdd/` folders;
  running `init` again adds `.local/` and the new guides, and moving the old
  files is manual.
