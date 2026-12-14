# Agent Guide — spacekid

## Project Overview

SpaceKid is a minimalist spec kit for agentic development, distributed as a
single native binary. Its `init` command creates a miniverse — contexts, ADRs,
artifacts, and the spec-driven workflow — in any directory. SpaceKid follows
its own flow: its ADRs and contexts live in its own `miniverse/` folder.

## Miniverse

This directory works through a **miniverse**: the `miniverse/` folder, a
self-contained world holding the knowledge, the produced files, and the
spec-driven workflow for everything here.

The flow is the heart of it: context → spec → plan → implementation → close
the loop. Contexts, artifacts, specs, plans and teams are local, in
`miniverse/.local/`; what is committed is the ADRs in `miniverse/adrs/`, one
per decision. **Read `miniverse/AGENTS.md` before doing anything else**, and follow
it exactly.
Every agent here also follows `miniverse/ponytail.md` on every task, always,
and checks upstream ponytail for a newer release first (manual, nothing
installed; see the Ponytail section of `MAINTAINING.md`).
