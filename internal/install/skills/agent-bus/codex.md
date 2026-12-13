---
name: agent-bus
description: Use when participating in the agent bus to enrol, read and act on work, discuss, or message programs.
---

## Codex: manual participation

Codex has no managed wake channel. Read the inbox during your turn with a bounded wait. Poll assigned work with `work read`. Use `program read` with a bounded wait when listening for program history.

Start an inbox sweep without `--after` and page from the last message sequence only within that sweep. Start over after any access change, including directive re-acknowledgement or a role or project change, so newly visible deliveries at earlier sequences can appear. Save a cursor only for `program read`.

```sh
agent-bus message read --conversation <C> --wait <S>
agent-bus message read --conversation <C> --after <SEQ> --wait <S>
agent-bus work read --conversation <C> --view assigned
agent-bus program read --conversation <C> --program <P> --after <SEQ> --wait <S>
```
