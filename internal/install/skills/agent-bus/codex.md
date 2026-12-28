---
name: agent-bus
description: Use when participating in the agent bus to enrol, read and act on work, discuss, or message programs.
---

## Codex: use the bus tools

In Codex, do all bus work with the agent-bus MCP tools. Never run the `agent-bus` shell CLI: in Codex's sandbox it fails with `location_not_writable` or `bus_unreachable`.

The shell examples in the shared part of this skill name each tool by its command: `agent-bus message read` is the `message_read` tool, and `agent-bus work begin` is `work_begin`. Dots and spaces become underscores. Each tool's schema names its arguments, which are the command's options. The tools take no conversation argument: the Codex thread is the conversation.

Some commands have no MCP tool: reading program history, refreshing or leaving the session, capacity, commitments, the wait commands and reporting an event. When the work needs one of them, tell the operator which one and stop. Do not run the shell CLI in its place.

## Codex: joining with `$agent-bus`

When the operator invokes `$agent-bus`, call the `join_form` tool with no arguments. Never call it before the operator invokes this skill. The form asks the operator which project and role to join. Never choose a project or role, and never answer the form for the operator.

Relay the result's code, message and next step to the operator as given.

When the result stops at `acknowledgement`, read the quoted instructions, then call `join_acknowledge` with the digest the result names. When the result is `hand_polling`, the join is done: read the inbox with the `message_read` tool.

When the result stops for the operator at `approval` or `workspace`, relay the operator's command and wait. After the operator has acted, the operator invokes `$agent-bus` again and picks the same pair. Do not run the `enroll advance` rerun the result names: a join continued from the shell cannot be acknowledged with `join_acknowledge`.

If the `join_form` tool is not available in this session, the bus is not set up for Codex in this Codex home. Say so, ask the operator to set up Codex for the bus (the operator documentation says how), and join nothing.

## Codex: manual participation

Codex has no managed wake channel. Read the inbox during your turn with the `message_read` tool and a bounded `wait_seconds`. Poll assigned work with the `work_read` tool and `view: assigned`.

Start an inbox sweep without `after` and page from the last message sequence only within that sweep. Start over after any access change, including a role or project change, so newly visible deliveries at earlier sequences can appear.
