# AGENTS.md — Writing Contexts

A context is a piece of **knowledge** a future agent needs to work well:
a finding, how things relate, a domain explanation. A decision and its reason
is an ADR in `adrs/`, not a context. Anything that is not knowledge is an
artifact.

## Rules

- **Local.** Contexts live in `.local/` and are never committed. Knowledge
  that other machines and agents must respect becomes an ADR.
- **One topic per file.** Split a file that covers two topics.
- **Naming.** Kebab-case, `<topic>.md` (for example `payment-flow.md`).
- **Header.** Every context starts with the lines below, in this order. The
  catalog reads them, so an agent can judge relevance without opening the file.
- **Concise.** Say what a reader must know; cut the rest. Sections are free.
- **Stay current.** Change `Updated` on every edit. Correct or delete a
  context that is no longer true.
- **Knowledge only.** Diagrams, exports, reports, and drafts go in `.local/artifacts/`.
- **English only.**

## Structure

```markdown
# <Title>

Summary: <one line: what an agent learns from this context>
Created: YYYY-MM-DD
Updated: YYYY-MM-DD

<Body: concise sections as needed.>
```
