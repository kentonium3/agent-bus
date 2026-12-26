---
name: agent-bus
description: Use when participating in the agent bus to enrol, read and act on work, discuss, or message programs.
---

## Codex: joining with `$agent-bus`

When the operator invokes `$agent-bus`, call the `join_form` tool with no arguments. Never call it before the operator invokes this skill. The form asks the operator which project and role to join. Never choose a project or role, and never answer the form for the operator.

Relay the result's code, message and next step to the operator as given.

When the result stops at `acknowledgement`, read the quoted instructions, then call `join_acknowledge` with the digest the result names. When the result is `hand_polling`, the join is done: read the inbox with the `message_read` tool.

When the result stops for the operator at `approval` or `workspace`, relay the operator's command and wait. After the operator has acted, the operator invokes `$agent-bus` again and picks the same pair. Do not run the `enroll advance` rerun the result names: a join continued from the shell cannot be acknowledged with `join_acknowledge`.

If the `join_form` tool is not available in this session, the bus is not set up for Codex in this Codex home. Say so, ask the operator to set up Codex for the bus (the operator documentation says how), and join nothing.

## Codex: conversation reference

Use the shell variable `CODEX_THREAD_ID` as the conversation reference. If it is empty, ask the operator for a reference. Check that one named variable only, and never print the environment.

## Codex: manual participation

Codex has no managed wake channel. Read the inbox during your turn with a bounded wait. Poll assigned work with `work read`. Use `program read` with a bounded wait when listening for program history.

Start an inbox sweep without `--after` and page from the last message sequence only within that sweep. Start over after any access change, including a role or project change, so newly visible deliveries at earlier sequences can appear. Save a cursor only for `program read`.

```sh
agent-bus message read --conversation <C> --wait <S>
agent-bus message read --conversation <C> --after <SEQ> --wait <S>
agent-bus work read --conversation <C> --view assigned
agent-bus program read --conversation <C> --program <P> --after <SEQ> --wait <S>
```
