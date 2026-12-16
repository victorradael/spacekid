Set up OpenRig for the miniverse in the current folder, with me watching.

1. Read `AGENTS.md`, then `miniverse/AGENTS.md` and `miniverse/ponytail.md`,
   and follow them.
2. If `miniverse/.local/teams/` has no `TEAM.md`, run `spacekid prompt team`
   and carry out what it says first. Show me the seats and wait for my
   approval before going on.
3. Find the latest OpenRig release with
   `git ls-remote --tags --refs https://github.com/mvschwarz/openrig | sed 's#.*refs/tags/##' | sort -V | tail -1`
   and read its README (install, requirements, "What OpenRig changes on your
   machine") and `docs/reference/rig-spec.md` at that tag. Do not rely on
   memory: OpenRig changes often.
4. Check my machine against its requirements (Node.js, tmux, a signed-in
   provider). If OpenRig is missing, tell me exactly which commands you will
   run and which files and settings they change, run the dry run it offers,
   and install only after I say yes. Stop and tell me about anything you
   cannot do without breaking those rules.
5. Turn the team's seats into an OpenRig topology: one OpenRig seat per seat
   of `TEAM.md`, the same pods, edges from its Links, `memory.md` as each
   seat's startup context, and the occupant's model and tool as its runtime.
   Write it where OpenRig expects it and keep the miniverse's seat files as
   the source of truth.
6. Do not start the rig, or grant broader permissions than OpenRig's default,
   until I ask. End by telling me what changed, what you did not check, and
   the one command that starts the rig.
