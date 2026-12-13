---
name: agent-bus
description: Use when participating in the agent bus to enrol, read and act on work, discuss, or message programs.
---
<!-- The second --- line closes the frontmatter and separates it from the provider section. -->

## Codex: manual participation

Codex has no managed wake channel. Read the inbox during your turn with a bounded wait. Poll assigned work with `work read`. Use `program read` with a bounded wait when listening for program history.

```sh
agent-bus message read --conversation <C> --after <SEQ> --wait <S>
agent-bus work read --conversation <C> --view assigned
agent-bus program read --conversation <C> --program <P> --after <SEQ> --wait <S>
```
