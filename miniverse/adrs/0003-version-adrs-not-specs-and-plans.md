# 0003. Version ADRs, not specs and plans

Status: Accepted
Date: 2026-12-14

## Context

Every spec and plan was committed and kept current forever, with dates and a
Traceability index tying them to contexts and artifacts. The owner asked
(FAB-45) to keep the same way of working but to stop persisting specs and
plans: what is versioned in git must be simple, direct ADRs.

## Decision

- The flow is unchanged: context → spec → plan → implementation → close the
  loop. Specs and plans are working drafts in `sdd/specs/` and `sdd/plans/`,
  kept out of git by the miniverse's `.gitignore`.
- Closing the loop writes one ADR per lasting decision in `adrs/`, following
  `adrs/AGENTS.md`: numbered, one decision each, Context / Decision /
  Consequences, immutable once accepted and superseded by a new ADR.
- Decisions move out of `contexts/`: contexts hold knowledge, ADRs hold
  decisions and their reasons.
- The `shortcut:` ledger moves from the plan's Implementation Notes to the
  ADR's Consequences, since the plan is no longer kept.
- `spacekid init` creates `adrs/AGENTS.md` and the `.gitignore`, appending
  their rules to existing files that lack them.

## Consequences

- The committed record is short and only holds what a future agent must
  respect; there are no `Updated` dates or Traceability indexes to maintain.
- The repository-level tests no longer check specs and plans; they check
  that every ADR follows the guide.
- This repository's specs and plans were removed from the tree; they remain
  in git history. Its two decision contexts became ADRs 0001 and 0002; the
  decisions of the removed specs are not backfilled as ADRs.
- Existing miniverses keep their old `AGENTS.md` and `ponytail.md`
  (never overwritten); running `init` again adds the new folder guides.
