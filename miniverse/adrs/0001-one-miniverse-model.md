# 0001. One miniverse model, no modes

Status: Accepted
Date: 2026-10-26

## Context

SpaceKid had two modes: "project" (spec and plan rules at the repo root) and
"brain" (a shared knowledge folder for several repositories). Two modes meant
a choice, a detection heuristic, and two layouts to document and maintain.

## Decision

SpaceKid has one usage model, the miniverse. Both modes are collapsed into it,
because the brain layout was a strict superset: knowledge next to the
workflow is as useful for one repository as for many.

## Consequences

- One behavior for every directory: simpler to explain and to test.
- No `--mode` option and no detection. Breaking for users of the old modes;
  migrating old layouts is manual.
- Knowledge across repositories is reached through nesting: the scanner
  lists the miniverses below a level by path.
