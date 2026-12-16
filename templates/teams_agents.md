# AGENTS.md — Seats and Teams

Work is organized in **seats**, not in agents. A seat is a durable position in
the miniverse with one responsibility and a stable address. An **occupant**
(a model running in an agent tool) sits in it, and can be replaced while the
seat, its place in the flow and its memory stay. A **team** is the set of
seats of a miniverse. This guide is addressed to the AI tool: it says how to
shape seats, how work moves between them, how an occupant is swapped, and how
to persist it all. **The miniverse never creates agents** and ships no seats,
agents or ready-made teams; the AI tool builds the folder below and starts
occupants from it.

The model comes from OpenRig (https://github.com/mvschwarz/openrig, v0.7.32).
SpaceKid takes only its data model, as files: no daemon, no tmux, no queues.

## Vocabulary

| Term | Meaning |
|---|---|
| Seat | A position with one responsibility, addressed `<seat>@<team>` (for example `builder@core`). Outlives plans and occupants. |
| Occupant | Who sits in a seat now: model, agent tool, working level. Replaceable. |
| Pod | A group of related seats that share guidance (for example `delivery`). |
| Link | A declared handoff from one seat to another: what is handed over. |
| Memory | What the leaving occupant hands to the next one, in the seat's `memory.md`. |
| Culture | Coordination norms for the whole team, in `TEAM.md`. |

## When to seat work

- **One occupant is enough** for a small, single-area change that one agent
  can hold in its head from spec to close. Use a single seat or none.
- **Add seats** when the plan spans several areas or repositories, when steps
  can run in parallel, or when the work needs an independent review.
- Start with the fewest seats that cover the work. Never give two seats the
  same responsibility. A seat is created once and kept; an idle seat costs
  nothing.

## Suggested starting seats

Use them, rename them or ignore them: the seat is defined by its
responsibility, not by its name.

| Seat | Responsibility | Suggested model tier |
|---|---|---|
| `lead` | Owns the flow: context, spec, plan, splitting the plan into tasks, assigning them, closing the loop. The only seat that changes specs. | Strongest reasoning |
| `builder` | Builds one task of the plan in one area, with its tests. Add one seat per area to run in parallel. | Balanced |
| `reviewer` | Reviews every change before it is done: bugs, security, load, missing tests, what to cut. Never reviews its own work. | Strongest reasoning |
| `scout` | Mechanical, bounded work: searching code, gathering context, running scans and checks, formatting, docs. | Fast and cheap |

Tiers: **strongest reasoning** is the most capable model the user has
(mistakes in planning and review are the costliest); **balanced** is a capable
mid-tier model (building a well-planned task needs skill, not the top tier);
**fast and cheap** is the smallest model that does the job. Move a seat up a
tier only when its occupants keep failing at it, and record why in its memory.

## Links and handoffs

- Links are declared once, in `TEAM.md`, as `from -> to: what is handed
  over`. Work moves only along declared links. A new flow means a new link, not
  a workaround.
- The default is `lead -> builder`, `builder -> reviewer`, `reviewer -> lead`,
  `scout -> lead`. Other shapes (builder to builder, reviewer to builder) are
  fine when declared.
- Every task is handed over with: the spec and plan it serves, the exact
  scope (what to change and what not to touch), the done criteria, and the
  contexts to read first.
- Every handoff back says: what changed, how it was verified, what was
  skipped or not checked, and any risk. Work without this report is not done.
- No change reaches the lead as done without the reviewer's approval.
  Findings go back to the seat that owns the change.
- A blocked occupant stops and escalates along a link, or to the lead, with the
  concrete blocker and what it needs. The lead escalates to the user what only
  the user can decide.
- Every occupant follows the miniverse flow, `ponytail.md`, and the guide of
  each folder it writes in. Knowledge found while working becomes a context.

## Occupant swap

Changing the occupant (a stronger model, another tool, a fresh session)
changes only the `occupant` block of `SEAT.md`:

1. The leaving occupant updates the seat's `memory.md` and hands back any open
   task with the usual report.
2. The lead edits `occupant` (model, tool, `since`) and refreshes `updated`.
3. The new occupant reads, in order: `miniverse/AGENTS.md`, `ponytail.md`,
   its `SEAT.md`, its `memory.md`, the contexts they point to, the plan it is
   staffed on.

Memory is for what the next occupant needs to continue: state, open risks,
next step. Lasting knowledge becomes a context and lasting decisions become
an ADR; `memory.md` is never the only place they live. Keep it short and
replace stale lines instead of appending.

## Ponytail in a team

Every occupant follows `ponytail.md`, the miniverse's own copy of the
ponytail rules, from its first task to its last. Nothing is installed, and the
upstream skill or plugin is never added on top of it. The lead puts it in
every `SEAT.md`. The working level belongs to the occupant block, because it
follows the seat's work:

- **`lead`:** `ultra` while writing the spec and the plan, cutting scope
  nobody needs before it reaches a builder. Runs the codebase audit before
  planning on a codebase no context describes yet. When closing the loop,
  records the team's `shortcut:` markers in the work's ADR.
- **`builder`:** `full`. Ends every handoff with what was skipped or not
  checked and any risk.
- **`reviewer`:** runs the review in `ponytail.md` on every change and hands
  the numbered findings and the verdict back to the lead. Only
  `Verdict: Ship.` lets a change reach the lead as done.
- **`scout`:** `full`; reports are short and say what was not searched or
  checked.

## Persisting a team

Seats are saved in the miniverse as a folder. The AI tool starts occupants
from it; the folder is the source of truth, and the tool's copy follows it.

```text
.local/teams/<team>/
├── TEAM.md              # purpose, pods, links, culture, plans being executed
└── seats/
    └── <seat>/
        ├── SEAT.md      # the seat: responsibility, pod, occupant, instructions
        └── memory.md    # what the next occupant inherits
```

Names are kebab-case. The lead writes the folder before the first plan that
needs it and keeps it current, refreshing `updated` on every edit. The folder
is local (`.local/` is never committed). Seats stay when a loop closes; only
the entry of the finished plan leaves `TEAM.md`.

`TEAM.md`:

```markdown
---
name: <Team Name>
slug: <team>
description: What this team delivers, in one line.
status: active
created: YYYY-MM-DD
updated: YYYY-MM-DD
---

# <Team Name>

## Culture
Coordination norms for every seat, in a few lines (optional).

## Pods
| Pod | Seats | Shared guidance |
|---|---|---|
| `delivery` | `lead`, `builder`, `reviewer` | <one line> |

## Links
- `lead -> builder`: task, spec, plan, scope, done criteria
- `builder -> reviewer`: change and handoff report
- `reviewer -> lead`: findings and verdict

## Plans
| Plan | Staffed seats |
|---|---|
| `.local/plans/<name>.md` | `lead`, `builder` |
```

`seats/<seat>/SEAT.md`:

```markdown
---
name: <Seat Name>
slug: <seat>
address: <seat>@<team>
pod: <pod>
responsibility: <one responsibility, in one line>
occupant:
  model: <exact model id>
  tool: <agent tool>
  ponytail: lite | full | ultra
  since: YYYY-MM-DD
created: YYYY-MM-DD
updated: YYYY-MM-DD
---

You hold the <seat> seat of the <Team Name> team: <its one responsibility>.

Follow `miniverse/AGENTS.md` and `miniverse/ponytail.md` on every task, at
the <level> level. Read `memory.md` before working. Take work only along the
links of `TEAM.md` that end here, and hand every task back along the links
that start here, with what changed, how it was verified, what was skipped,
and any risk.
```

`seats/<seat>/memory.md`:

```markdown
# <Seat Name> memory

Updated: YYYY-MM-DD

## State
Where the seat's work stands.

## Open risks
What the next occupant must watch.

## Next
The first thing to do.
```

The frontmatter is what the agent tool needs to start the occupant; the body
stays short, because the flow and `ponytail.md` carry the rest and are never
copied into it. Set `status: done` on a team that has nothing left to
staff. **English only.**
