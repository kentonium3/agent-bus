---
name: agent-bus
description: Use when participating in the agent bus to enrol, read and act on work, discuss, or message programs.
---

## Claude: conversation reference

Use the shell variable `AGENT_BUS_CONVERSATION` when it is set. Otherwise use the reference the launch command or the attach channel gave. Only if there is neither, use `CLAUDE_CODE_SESSION_ID`. Check one named variable at a time, and never print the environment. Whether wakes arrive is read from the channel with `wake status`, never from these variables.

## Claude: joining

If the `join_form` tool is not listed, this session has no bus server. Tell the operator to start it with `agent-bus claude`, and join nothing.

After `join_acknowledge`, answer the wake-confirm prompt as the attach channel section below says.

## Claude: attach channel

Receive wake notifications through the attach channel. Use the shared CLI commands for project work. Check access and wake status for your conversation when needed.

```sh
agent-bus wake status --conversation <C>
```

When the channel asks you to confirm it ("Confirm this wake channel by running: …"), answer only the newest such prompt, at once, with the command it gives. Skip older prompts. Follow what the command reports. Exit 0 means the channel is confirmed, with or without the “already confirmed” note. On exit 2, run the next step it prints. For `channel_answer_stale`, answer a different, newer prompt if one is visible. Otherwise stop and report it to your lead, or to the operator if you have no lead. For `channel_answer_not_consumed`, allow a few seconds, then check wake status. A new ready observation means the channel is confirmed. If there is none, stop and report it the same way. Never answer the same prompt again, except once when the command reports `busy`.

If this session has no agent-bus channel or tools and the agent-bus MCP log says `conversation_held`, another live session on this machine, in the same client profile, already holds the conversation. This session gets no wakes. Tell the operator that this session received `conversation_held`, and ask them to close the duplicate or restart the seat. Don't retry the attach yourself.

For a program wake, the event begins with `agent-bus program` and names the program and message kind. Pass the event’s `meta.decision_id` (in the form `program:<P>:<M>`) and your reply text to `reply_to_bus` as `decision_id` and `body`. Use the decision ID exactly as received. The tool replies only to program messages. A project event is refused with `reply_target_invalid`. Reply to a project discussion with `message reply` and finish a work request with `work finish`.

The same decision ID and body return the same reply. Changing the body for that decision ID returns `retry_key_reused`. Use the CLI with the message ID for an additional reply. A rebind or a new attach can present a still-pending wake again. Use `message ack` to acknowledge a consumed program delivery.
