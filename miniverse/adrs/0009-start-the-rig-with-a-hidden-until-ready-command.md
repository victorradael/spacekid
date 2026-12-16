# 0009. Start the rig with a command that exists only when it can run

Status: Accepted
Date: 2026-12-15

## Context
ADR 0008 sets OpenRig up through agent prompts but leaves starting the team to
OpenRig's own command. People need one SpaceKid command for it, and it must
not be offered where it cannot work.

## Decision
- `spacekid rig` runs `rig up <rig.yaml> --cwd .`, handing over the terminal.
  It runs no shell and installs nothing.
- It is ready when `rig` and `tmux` are on the PATH and
  `miniverse/.local/teams/<team>/` holds `TEAM.md` and `rig.yaml`.
- When not ready, the menu, the main help and the unknown-command list omit
  it. Calling it anyway names each missing item and points to
  `spacekid openrig`.
- The OpenRig prompt writes the topology to that `rig.yaml`; the seat files
  stay the source of truth.

## Alternatives
- Remove the command when not ready: rejected, a typed call would say only
  "unknown command" with no way forward.
- Probe the OpenRig daemon for "configured": rejected, files are enough and
  need no running service.

## Consequences
- `rig.yaml` is derived and can drift from the seats; regenerate it with
  `spacekid openrig` after editing seats.
- A `rig.yaml` placed in the folder is run as is by `rig up`, on an explicit
  command only.
- `rig.go:23`, with several teams it takes the first by name. ceiling: one
  configured team per miniverse. upgrade: a miniverse keeps more than one.
