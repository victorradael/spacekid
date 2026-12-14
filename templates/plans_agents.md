# AGENTS.md — Writing Implementation Plans

A plan translates a spec into a **technical design**: how it will be built,
with the highest quality and best software engineering practices.

Follow the same writing discipline as `.local/specs/AGENTS.md` — concise, clear,
no fluff — applied here to engineering rather than business content.

## Guiding principles

- **KISS.** The simplest design that correctly satisfies the spec wins.
  Well-executed simplicity beats clever complexity every time.
- **SOLID.** Apply these principles where they add real value — not as
  ceremony.
- **Scalability & maintainability.** Design for the load and change patterns
  the spec actually implies, not speculative future needs. Don't build for
  hypothetical requirements.

## Rules

- **Working draft.** Like its spec, a plan is never committed. Its lasting
  decisions become ADRs in `adrs/` when the loop closes.
- **One plan per spec**, named identically: `.local/plans/<name>.md` implements
  `.local/specs/<name>.md`.
- **This file references its spec** — it opens by linking to
  `.local/specs/<name>.md`.
- **Respect the ADRs.** Read the accepted ADRs the work touches, in this
  miniverse and the ones above it. A plan that changes one of their decisions
  says so in Key Decisions; the work then supersedes that ADR.
- **English only.**

## Structure

```markdown
# <Feature Name> — Implementation Plan

Implements: `.local/specs/<name>.md`
Status: Draft | Approved | In Progress | Done

## Approach
The chosen technical approach and why it's the simplest one that satisfies
the spec.

## Steps
Ordered, concrete implementation steps.

## Key Decisions
Notable design/architecture choices and their trade-offs (only if
non-obvious). Each one that a future agent must respect becomes an ADR.

## Implementation Notes
Filled in after the work is done: what changed vs. the original plan, and
why (edge cases found, constraints discovered, simplifications made).
```

## After implementation — mandatory

As soon as the implementation is finished:

1. Set `Status: Done` and fill in **Implementation Notes**.
2. Write an ADR in `adrs/` for each lasting decision, following
   `adrs/AGENTS.md`, including the deviations from the plan that are
   decisions; mark the ADRs it replaces as superseded.
3. If this work affected any context, update it.

Never consider a task finished while this update step is pending.
