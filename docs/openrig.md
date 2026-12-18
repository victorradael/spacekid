# Running your team with OpenRig

Everyday tasks for a miniverse whose team was set up with `spacekid openrig`.
Written against OpenRig 0.7.32; `rig <command> --help` is always the most
current answer.

## The daily flow

This is how OpenRig's own documentation teaches it.

1. **No team yet:** tell the kernel's operator your goal and project folder. It
   helps you choose and start a team, and hands the goal to the team's lead
   [[1]](#references). If `spacekid openrig` already gave you a team, start it
   with `spacekid rig`.
2. **Continuing work:** give the next outcome to the same lead, citing the
   earlier result [[2]](#references). Say what you should be able to observe,
   what is off limits and how to check it [[3]](#references):
   `rig send delivery-lead@<rig> "your request"`.
3. **Follow it:** the message starts the conversation; the queue and the
   repository keep the work [[3]](#references).

## Four words

| Word | Meaning |
|---|---|
| Rig | A team in OpenRig. Its name is the `name:` line of `rig.yaml`. |
| Seat | One agent position, addressed `<pod>-<seat>@<rig>`, for example `delivery-lead@myteam`. |
| Project folder | Where the seats work, chosen when the rig starts (`--cwd`). |
| Daemon | OpenRig's background service. The `rig` commands below need it. |

Each running seat is a live agent using your provider quota.

## Start, look, talk

| I want to | Run |
|---|---|
| Start this project's team for the first time | `spacekid rig` |
| See what would happen, without starting | `rig up miniverse/.local/teams/<team>/rig.yaml --cwd . --plan` |
| List the teams | `rig ps` |
| List one team's seats and their state | `rig ps --nodes --rig <rig>` |
| Open the dashboard | `rig tui` |
| Send a message to a seat | `rig send delivery-lead@<rig> "your request"` |
| Glance at a seat's screen | `rig capture delivery-lead@<rig>` |
| Open the team's conversations | `rig terminal open <rig> --window` [[4]](#references) |

## The kernel

`rig daemon start` also starts a rig called `kernel`, OpenRig's own helpers.
It is not your team and does no project work [[5]](#references).

| Kernel seat | Ask it to |
|---|---|
| `operator` | Start, stop, restore and inspect teams; hand a goal to a team's lead. |
| `advisor` | Think a goal through and propose a team. It advises, it does not run things. |
| `queue` worker | Nothing: it sorts incoming work on its own. |

## Which team is the operator working with?

None in particular. The operator serves every team, and there is no setting that
ties it to one. What ties your request to a team is the task it puts on that
team's lead's queue [[9]](#references).

So name the team and the folder every time:

```sh
rig send operator-agent@kernel "For team <rig>, folder <absolute path>: <goal>. Tell me the lead and the task ID."
```

Then check it yourself:

| I want to know | Run |
|---|---|
| Which teams exist | `rig ps` |
| Who the lead of a team is | `rig ps --nodes --rig <rig>` |
| Whether the lead got the task | `rig queue list -A -a --destination delivery-lead@<rig>` |
| Where that task is now | `rig queue transitions <id>` |

After that, continue with the same lead (see [The daily flow](#the-daily-flow)).

## Send a task and keep track of it

A `rig send` is only a message: it leaves no task and no ID. For work you want
to follow, write the request in a file and create a task [[6]](#references):

```sh
rig queue create --source <you>@external --destination delivery-lead@<rig> \
  --summary "<the goal in one line>" --body-file <file> --verify
```

It prints an ID. `<you>` is any name, used the same way every time.

| I want to | Run |
|---|---|
| List everything I asked for, in every team | `rig queue list -A -a --source <you>@external` |
| See what a lead has open | `rig queue list -A --destination delivery-lead@<rig>` |
| Read one task and its result | `rig queue show <id> --full` |
| Follow who it was passed to | `rig queue transitions <id>` |

## Turn teams off and on

Sources: [[7]](#references).

| I want to | Run |
|---|---|
| Stop a team | `rig down <rig>` |
| Bring it back with its conversations | `rig up <rig> --existing` |
| Stop one seat | `rig seat stop delivery-reviewer@<rig>` |
| Start that seat again | `rig launch <rig> delivery.reviewer` |
| Come back after a reboot | `rig start` (pick what to restore) |
| Stop the background service | `rig daemon stop` |

- **Bring a stopped team back with `rig up <rig> --existing`, not
  `spacekid rig`.** Starting from `rig.yaml` again creates a new team with
  empty conversations and archives the stopped one.
- `rig down` interrupts work in progress. Check `rig ps --nodes` first.
- `rig daemon stop` does **not** stop the agents. Run `rig down` first.
- `rig down <rig> --delete` also removes the record, so it cannot be resumed.

## Switch teams or projects

A running team stays in the folder it was started in: changing folders in your
terminal does not move it.

To switch, stop one and start the other:

```sh
rig down <old-rig>
cd <other-project>
rig up <new-rig> --existing   # or, the first time: spacekid rig
```

Stopping is optional. Teams in different folders can run at the same time, at
the cost of more quota.

## Two teams, two projects

Give every rig a different name. Two `rig.yaml` files with the same `name:`
collide: OpenRig refuses while the other one runs, and replaces it if it is
stopped. Change `name:` in one of them, or name it at the first start:

```sh
rig up miniverse/.local/teams/<team>/rig.yaml --cwd . --name <project>-team
```

From then on use that name: `rig down <project>-team`,
`rig up <project>-team --existing`.

## One team, several repositories

A rig can declare a workspace in `rig.yaml`: a `workspace_root` and a list of
`repos` [[8]](#references). Ask your agent to add it to the team's file.

`spacekid rig` starts only the first team by folder name. Start any other with
`rig up miniverse/.local/teams/<team>/rig.yaml --cwd .`.

## When something looks wrong

Start with these three [[10]](#references):

```sh
rig doctor                 # installation, sign-in, paths, daemon
rig status                 # daemon and kernel
rig ps --nodes --rig <rig> # each seat of the team
```

A healthy daemon does not mean the seats are ready.

| What you see | What to do |
|---|---|
| `Daemon not running` | `rig daemon start` |
| "Startup attention" on a seat | Answer the prompt in that seat's terminal, then `rig seat continue <seat>` [[11]](#references) |
| A seat still needs attention after that, following a restore | `rig seat clear-attention <seat>`; it names the check that failed [[11]](#references) |
| "Readiness timeout" | `rig config set runtime.readiness_timeout_seconds 120`, then start the seat again [[11]](#references) |
| A large team takes long to come back | `rig up <rig> --existing --timeout 900`; a timeout does not cancel it, so check `rig ps` [[11]](#references) |
| You closed the window with the conversations | Open it again with `rig terminal open <rig> --window`. Do not restart the team [[11]](#references) |
| The daemon restarted | Read `rig status` and the queue; the team is not a new one [[11]](#references) |
| You do not know why a seat is idle | `rig parked --rig <rig>` |
| Something else | `rig context get help` (needs the daemon) [[10]](#references) |

## Questions that come to you

A team may need a decision or a permission answer while you are away. Register
yourself once so those questions have somewhere to go; the operator offers to do
it, or run [[9]](#references):

```sh
rig gateway human add <id> --display-name "<name>" --delivery-class B --default
```

Without a connector such as Slack, the questions appear only in the dashboard
(`rig tui`).

## Fewer permission prompts

Keep the team's default unless you have a reason. You can ask your agent to
remember only the OpenRig commands you choose, for this project; `rig up` and
`rig down` still ask on Claude seats [[12]](#references). Broader access lets
agents change files and use the network with fewer stops, so read that section
before turning it on.

## Ready-made teams and growing one

| I want to | Run |
|---|---|
| See OpenRig's built-in teams | `rig specs ls --kind rig` |
| Look inside one before starting | `rig specs preview <name> --kind rig` |
| Try the smallest one (builder and reviewer) | `rig up starter --cwd . --plan`, then without `--plan` |
| Add a seat to a running team | `rig grow <rig-id> <name> --pod <pod>` |

Sources: [[13]](#references). `starter` needs both Claude Code and Codex. A seat
added with `rig grow` is not written to your miniverse's `TEAM.md` or
`rig.yaml`; ask your agent to add it there too. Get the `<rig-id>` from
`rig ps --json`.

## References

OpenRig's documentation at `v0.7.32`, the release this guide was written for.

1. [Installing-agent handoff](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/getting-started.md#installing-agent-handoff)
2. [Continue real project work](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/getting-started.md#continue-real-project-work)
3. [Give the builder an outcome](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/getting-started.md#give-the-builder-an-outcome)
4. [Share the dashboard and return to it](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/getting-started.md#share-the-dashboard-and-return-to-it)
5. [Kernel rig culture](https://github.com/mvschwarz/openrig/blob/v0.7.32/packages/daemon/specs/rigs/launch/kernel/culture/CULTURE.md)
6. [Queue handoff skill](https://github.com/mvschwarz/openrig/blob/v0.7.32/packages/daemon/assets/plugins/openrig-core/skills/queue-handoff/SKILL.md)
7. [Start the kernel](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/getting-started.md#start-the-kernel-and-check-its-state) and
   [Stop your teams](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/getting-started.md#stop-your-teams)
8. [RigSpec reference](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/rig-spec.md) (the `workspace` field)
9. [Operator role](https://github.com/mvschwarz/openrig/blob/v0.7.32/packages/daemon/specs/rigs/launch/kernel/agents/operator/agent/guidance/role.md)
   ("Helping someone start a team", "Hand the goal to the team's lead")
10. [Help: get unstuck](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/help.md)
11. [Incomplete setup and restart](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/getting-started.md#incomplete-setup-and-restart)
12. [Permissions](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/getting-started.md#have-your-agent-configure-permissions)
13. [Choose your first team](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/getting-started.md#choose-your-first-team) and
    [Continue real project work](https://github.com/mvschwarz/openrig/blob/v0.7.32/docs/reference/getting-started.md#continue-real-project-work)

The command tables also follow the CLI's own help (`rig up --help`,
`rig down --help`, `rig queue create --help`). `spacekid rig` is SpaceKid's
shortcut for `rig up` on the team's file.
