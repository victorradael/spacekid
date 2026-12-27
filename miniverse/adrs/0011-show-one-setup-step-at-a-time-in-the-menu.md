# 0011. Show one setup step at a time in the menu

Status: Accepted
Date: 2026-12-27

## Context
The menu listed "Configure OpenRig" and "Start the rig" side by side whenever
each could run alone. Each step depends on the one before, so showing them
together hid which one comes next.

## Decision
- The menu carries one setup entry: the first unmet step of Claude, OpenRig,
  team, daemon, start.
  - OpenRig missing, Claude present: "Install and configure OpenRig with Claude".
  - OpenRig present, no team, Claude present: "Create the team with Claude",
    whether or not the daemon is up. The team comes from an agent prompt that
    never calls the daemon, so it does not wait for it.
  - Team configured but tmux missing, Claude present: "Finish setting up OpenRig with Claude".
  - Team, `rig` and tmux ready, daemon not up: "Start the OpenRig daemon
    (rig daemon start)", which runs `rig daemon start`.
  - Team ready and daemon up: "Start the rig (OpenRig)". The rig starts only
    with the daemon up, as the person required.
  - Any step that needs Claude is omitted without it; the menu then shows a
    short line saying what is missing (Claude, or what `rig` lacks) instead of
    a dead end.
- The daemon check has three answers, read from the first line of
  `rig daemon status`: "Daemon running" (not UNHEALTHY) is up, "Daemon stopped"
  is stopped (it exits 0, so the text decides, not the exit status), and
  anything else is unconfirmed: no answer within the limit, a failing exit,
  an unhealthy daemon, wording not understood.
- It fails closed. Unconfirmed never starts the rig: `spacekid rig` prints
  "Could not confirm the daemon is running. Check with: rig daemon status" and
  exits 1, and the menu offers the daemon step, never "Start the rig". Reason:
  `rig up` with no daemon starts the daemon and its kernel agents. This
  replaces the earlier choice to count a timeout as running.
- `spacekid rig` itself refuses without the daemon: it prints "Start the
  daemon first: rig daemon start" and exits 1, running no `rig up`. The main
  help and the unknown-command list show `rig` only when the daemon is up too.
- The menu computes its list once per drawing, so what is shown is what can be
  chosen and the daemon is asked once.
- Supersedes the "probe the daemon" rejection of ADR 0009: readiness now
  includes the daemon.

## Consequences
- The menu, `--help` and an unknown command all run `rig daemon status`.
- The stopped output was read with `OPENRIG_URL` and `OPENRIG_HOME` pointed
  away from the live daemon, which was never touched.
- `rig.go`, daemon detection: shortcut: it reads the first line of
  `rig daemon status`. ceiling: a changed wording makes the answer unconfirmed,
  so the rig is not offered until the wording is read again. upgrade: a JSON
  status or health endpoint from rig.
- A rig that does not answer makes the menu, `--help` and unknown commands wait
  up to 11 s each time they are drawn.
