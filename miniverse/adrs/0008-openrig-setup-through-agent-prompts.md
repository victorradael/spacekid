# 0008. Set up OpenRig through agent prompts, offered with Claude Code

Status: Accepted
Date: 2026-12-15

## Context

ADR 0007 adopted OpenRig's seats model as files. Running a team of seats needs
OpenRig, whose setup is long and changes often. SpaceKid installs nothing and
never creates agents, but can hand an agent the instructions to do it.

## Decision

- Two prompts are embedded in the binary (`templates/prompt_team.md`,
  `templates/prompt_openrig.md`), not written by `init`.
- `spacekid prompt <team|openrig>` prints one, for any agent.
- `spacekid openrig` starts an interactive `claude` session with the OpenRig
  prompt as its first argument. The menu item "Configure OpenRig with Claude"
  is listed only when the `claude` binary is on the PATH.
- The OpenRig prompt creates the team first if none exists (by running
  `spacekid prompt team`), reads OpenRig's README at its latest tag instead of
  hardcoding install commands, and asks before installing or starting
  anything.
- SpaceKid itself runs no installer and changes nothing but the agent's
  session.

## Alternatives

- Non-interactive `claude -p`: rejected, the person must approve installs.
- Hardcode OpenRig's install commands in the prompt: rejected, they change
  across releases.
- Detect `~/.claude` or Claude Desktop: rejected, only the CLI can be started.

## Consequences

- Menu numbers depend on the machine: they are assigned by position.
- Only Claude Code starts a session; other agents paste the printed prompt.
- The prompts name `sort -V`, `rig-spec.md` and the `TEAM.md` fields; a change
  to the seats guide or to upstream layout means updating them.
