Create a team of seats for the repository in the current folder.

1. Read `AGENTS.md`, then `miniverse/AGENTS.md` and `miniverse/ponytail.md`,
   and follow them. Run `./scripts/scan.sh` from `miniverse/` first.
2. Read `miniverse/.local/teams/AGENTS.md`. It defines seats, pods, links,
   occupants and memory, and the exact files to write. Follow it exactly.
   If `miniverse/.local/teams/` already holds a team, extend it; never
   replace its seats or erase their memory.
3. Study the repository before deciding anything: README, build and test
   config, folders, entry points, languages, and every repository listed in
   `miniverse/catalog.md`. Save what a future agent must know as contexts in
   `miniverse/.local/contexts/`.
4. Design the fewest seats that cover the real work: one builder seat per
   distinct area or repository that can run in parallel, one reviewer, one
   lead, and a scout only if mechanical work justifies it. Name seats after
   what they own here, not generically. Skip seats the repository does not
   need; a small repository may need one or two.
5. Write `TEAM.md` and each seat's `SEAT.md` and `memory.md`. Leave the
   occupant `model` as the model the person already uses; do not invent model
   ids. Declare every link in `TEAM.md`.
6. Reply with the seats, their pods and links, and what you chose not to
   create and why. Do not create agents, install anything or start any
   session.
