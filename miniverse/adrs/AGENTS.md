# AGENTS.md — Writing ADRs

An ADR (Architecture Decision Record) records **one decision** the work took:
what forced it, what was decided, and what follows from it. ADRs are the
record of the work that is versioned in git. Contexts, artifacts, specs,
plans and teams live in `.local/` and are never committed; whatever must
outlive them goes in an ADR.

## When to write one

When closing the loop, write one ADR for each decision a future agent must
know and respect: a choice between real alternatives, a constraint accepted,
a behavior chosen on purpose, a shortcut with a known limit. Work that
decided nothing new (a bug fix that restores the intended behavior, a typo)
needs none. An ADR may be written earlier, as `Proposed`, to agree on the
decision before building it.

## Rules

- **One decision per ADR.** Split a file that records two.
- **Simple and direct.** A reader gets the decision in one read, without
  opening another file. Short sentences, bullets over prose. Say only what
  changes what gets built or decided: no account of the discussion, no code
  the repository already shows.
- **Naming.** `NNNN-<kebab-title>.md`, numbered from `0001`. The next ADR
  takes the highest number plus one; numbers are never reused.
- **Title.** States the decision, not the topic: "Ship as a single native
  binary", not "Distribution".
- **Alternatives.** Name the options rejected, one line each with why, only
  when there were real ones.
- **Immutable once accepted.** Never rewrite an accepted decision. When it
  changes, write a new ADR and set the old one's status to
  `Superseded by NNNN`; that status line is the only edit an accepted ADR
  takes, besides fixing a typo.
- **Links.** May point to other ADRs, by path from the miniverse root; never
  to anything in `.local/` (contexts, artifacts, specs, plans, teams), which
  is not versioned.
- **Levels.** An ADR that conflicts with an ADR of a higher-level miniverse
  yields to it, unless that one is deliberately superseded.
- **English only.**

## Structure

```markdown
# NNNN. <The decision, in a few words>

Status: Proposed | Accepted | Superseded by NNNN
Date: YYYY-MM-DD

## Context
What made a decision necessary: the problem and the constraints, in a few
lines.

## Decision
What was decided, stated directly ("We ...").

## Consequences
What follows, good and bad: what becomes easier, what becomes harder, what
is given up. One line per `shortcut:` marker the work left, as `ponytail.md`
says.
```

`Date` is the day the ADR was accepted (or proposed, while `Proposed`).
