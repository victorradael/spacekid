# 0010. Install OpenRig directly, not through its `rigs` skill

Status: Accepted
Date: 2026-12-15

## Context
OpenRig documents two agent-driven installs: its `rigs` skill, and its
`install.sh` with a dry run. The skill also starts OpenRig's operator, whose
default permissions are broader than a project team's.

## Decision
- The OpenRig prompt tells the agent to follow the README and
  `getting-started.md` at the latest tag, read at run time, and to install with
  `install.sh --dry-run` first, then for real only after a yes.
- It limits setup to the provider in use (`rig setup --providers claude`) and
  leaves sign-in to the person.
- It does not use the `rigs` skill route.

## Alternatives
- The `rigs` skill: rejected, it starts the operator and broadens permissions
  before the person asks.

## Consequences
- The install route is never copied into SpaceKid, so it cannot go stale.
- A person who wants the skill route must ask their agent for it.
