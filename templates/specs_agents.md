# AGENTS.md — Writing Specs

A spec captures the **business intent** of a feature: why it exists, what it
must do, and how we know it's done. Nothing more. A spec is the rule of the
product while the work is in progress.

## Rules

- **Working draft.** A spec lives here only while its work is in progress. It
  is never committed (the miniverse's `.gitignore` keeps it out of git). What
  must outlive the work is recorded as an ADR in `adrs/` when the loop closes.
- **Self-contained.** A reader must understand the full spec without opening
  any other file. Do not reference other specs, plans, code files, or paths.
- **No implementation detail.** No code, no technology choices, no
  architecture, no data models. That belongs exclusively in the matching
  `.local/plans/<name>.md`.
- **Concise and clear.** Say only what's needed to preserve the core idea.
  Prefer short sentences and bullet lists over long prose. Cut anything that
  doesn't change what gets built or how it's accepted.
- **Business-only scope.** A spec centralizes business points: context,
  problem, what must be delivered, and acceptance criteria. It does not
  belong to engineering.
- **Respect the ADRs.** A spec must not contradict an accepted ADR of this
  miniverse or of a higher level; to change one, the work supersedes it.
- **English only.**

## Structure

```markdown
# <Feature Name>

Status: Draft | Approved

## Context
Why this is needed. The problem or opportunity, in business terms.

## Requirements
What must exist or happen once this is delivered. Plain, unambiguous
statements — no solution design.

## Acceptance Criteria
A checklist of verifiable conditions that define "done".

## Out of Scope
What this spec explicitly does not cover (optional, only if it prevents
ambiguity).
```

## What happens next

The implementation plan for this spec is written in `.local/plans/<name>.md`
(same `<name>`), following `.local/plans/AGENTS.md`. If real-world constraints
force an acceptance criterion to change during implementation, update the
spec, and record the change in the work's ADR if it is a decision.
