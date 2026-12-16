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
   provider). For whatever is missing, read the README's "Install and first
   run" and `docs/reference/getting-started.md` ("Before you start") at that
   tag and follow them; never copy commands from memory. Prefer OpenRig's
   `install.sh` with `--dry-run` first, and `rig setup --providers claude` to
   check only the provider I use. Do not use its `rigs` skill route: it also
   starts OpenRig's operator, whose default permissions are broader than a
   project team's. Tell me exactly which commands you will run and which files
   and settings they change, and install only after I say yes. I sign in to the
   provider myself (`claude auth login`). Stop and tell me about anything you
   cannot do without breaking those rules.
5. Turn the team's seats into an OpenRig topology: one OpenRig seat per seat
   of `TEAM.md`, the same pods, edges from its Links, `memory.md` as each
   seat's startup context, and the occupant's model and tool as its runtime.
   Write it to `miniverse/.local/teams/<team>/rig.yaml`, beside `TEAM.md`, and
   keep the miniverse's seat files as the source of truth. `spacekid rig`
   starts the team only when that file, OpenRig and tmux exist.
6. Do not start the rig, or grant broader permissions than OpenRig's default,
   until I ask. End by telling me what changed, what you did not check, and
   the one command that starts the rig: `spacekid rig`.
