# Agent Guide — {{APP_NAME}}

## Project Overview

<!--
AGENT TODO: This section is a placeholder. Replace it as soon as you have
enough context about this specific project — its purpose, its intended
users, and any key constraints or decisions that shape it. Do this the
first time you work on a real feature here, not before you actually know
the answers. Once this section reflects the real project, delete this
comment block; a placeholder left in place after that point is a bug in
this file, not a feature.
-->

_Not yet described. Fill in what this project does, who it's for, and any
constraints that matter before writing the first spec._

## Miniverse

This directory works through a **miniverse**: the `miniverse/` folder, a
self-contained world holding the knowledge, the produced files, and the
spec-driven workflow for everything here.

The flow is the heart of it: context → spec → plan → implementation → close
the loop. Contexts, artifacts, specs, plans and teams are local, in
`miniverse/.local/`; what is committed is the ADRs in `miniverse/adrs/`, one
per decision. **Read `miniverse/AGENTS.md` before doing anything else**, and follow
it exactly.
Every agent here also follows `miniverse/ponytail.md` on every task, always.
