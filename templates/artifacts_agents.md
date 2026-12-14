# AGENTS.md — Organizing Artifacts

An artifact is any generated file that is **not knowledge** itself: diagrams,
exports, reports, drafts, and similar. Knowledge goes in `.local/contexts/`.

## Rules

- **Local.** Artifacts live in `.local/` and are never committed.
- **Group by origin.** Place each artifact in a subfolder named after the work
  it comes from (the spec's name): `.local/artifacts/<spec-name>/`. Use
  `.local/artifacts/misc/` when it comes from no spec.
- **Naming.** Descriptive kebab-case names (for example
  `checkout-sequence-diagram.svg`).
- **No knowledge here.** If a future agent needs to know it to work well,
  write it as a context instead.
- **English only** for any text written by the agent.
