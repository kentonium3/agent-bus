---
name: agent-bus
description: Use when participating in the agent bus to enrol, read and act on work, discuss, or message programs.
---
<!-- The second --- line closes the frontmatter and separates it from the provider section. -->

## Claude: attach channel

Receive wake notifications through the attach channel. Use the shared CLI commands for project work. Check access and wake status for your conversation when needed.

```sh
agent-bus wake status --conversation <C>
```

For a program wake, the event begins with `agent-bus program` and names the program and message kind. Pass the event’s `meta.decision_id` (in the form `program:<P>:<M>`) and your reply text to `reply_to_bus` as `decision_id` and `body`. Use the decision ID exactly as received. The tool replies only to program messages. A project event is refused with `reply_target_invalid`. Reply to a project discussion with `message reply` and finish a work request with `work finish`.

The same decision ID and body return the same reply. Changing the body for that decision ID returns `retry_key_reused`. Use the CLI with the message ID for an additional reply. A rebind or a new attach can present a still-pending wake again. Use `message ack` to acknowledge a consumed program delivery.
