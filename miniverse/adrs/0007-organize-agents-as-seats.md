# 0007. Organize agents as durable seats, not role-bound teams

Status: Accepted
Date: 2026-12-15

## Context

Teams were sets of role-bound agents (lead, implementer, reviewer, scout)
built for one plan. What an agent learned left with it, changing a model meant
redefining the member, and every handoff went through the lead. The owner
asked for the seats model proposed by OpenRig.

## Decision

- Work is organized in **seats**: durable positions with one responsibility
  and an address `<seat>@<team>`, grouped in pods. Seats belong to the
  miniverse and outlive plans; a plan only staffs the seats it needs.
- The **occupant** (model, tool, ponytail level) is a block of `SEAT.md` and
  changes without redefining the seat.
- Links between seats are declared once, in `TEAM.md`; work moves only along
  them.
- A leaving occupant updates the seat's `memory.md`; lasting knowledge still
  becomes a context, lasting decisions an ADR.
- Lead, builder, reviewer and scout are suggested starting seats only.
- Layout stays under `.local/teams/<team>/`: `TEAM.md`, and
  `seats/<seat>/SEAT.md` + `memory.md`. The guide path is unchanged.
- Only OpenRig's data model is taken, as files. No runtime. The miniverse
  still never creates agents.
- The guide records the OpenRig release it follows; `MAINTAINING.md` says how
  to check upstream and refresh it.

## Alternatives

- Keep teams and add seats beside them: rejected, two models confuse agents.
- Rename the folder to `.local/seats/`: rejected, it would orphan the old
  guide in existing miniverses for no gain.
- Per-plan seats: rejected, continuity needs seats that outlive plans.

## Consequences

- Continuity and model swaps become cheap; handoffs are explicit.
- Existing `agents/<member>/` team folders are not migrated: `init` replaces
  the guide, and the lead rebuilds the team as seats.
- The guide can drift from OpenRig; the version in its intro and the
  `MAINTAINING.md` check bound that.
