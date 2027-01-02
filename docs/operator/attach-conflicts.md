# Duplicate sessions and `conversation_held`

`agent-bus attach` is the process that gives a Claude Code or Codex
conversation its bus tools, and that wakes Claude Code. Only one attach can
serve a conversation on a machine at a time.

## Symptom

A Claude Code session for a seat starts, but its `agent-bus` MCP server fails
to connect (`CONNECTION_CLOSED`). The session has no `agent-bus` tools and
gets no wakes. Claude Code records the refusal in the server's MCP log:

```text
~/.cache/claude-cli-nodejs/<working-directory-slug>/mcp-logs-agent-bus/<time>.jsonl
{"error":"Server stderr: agent-bus: conversation_held: conversation <C> is already held by another live session on this machine; close the duplicate session, or restart the seat\n", ...}
```

The same line appears in `~/.claude/debug/<session>.txt` with an `[ERROR]` prefix.
This was measured with Claude Code 2.1.348 on Linux on 2026-12-16, in a
non-interactive session. The interactive `/mcp` panel was not verified.

## Cause

Another live session in the same client profile on this machine already
holds the conversation. Usually it is a forked, copied or background session,
or a second terminal resumed into the same conversation.

## Remedy

- Close the duplicate session. The original keeps working; it was never
  affected.
- To restart a seat, stop the old session first, or let it finish exiting.
  A new attach waits up to 10 seconds for the old one to exit before it
  refuses.

## Timing

These figures come from stub servers measured with Claude Code 2.1.348, not
from a real seat restart:

- Claude Code started a server that exited before initialising a second
  time. With a 10 second wait before each refusal, the failure showed about
  20 seconds after the session started, inside Claude Code's 30 second
  connection timeout.
- A server that answered `initialize` only after 10 seconds connected
  normally (10032 ms). This shows Claude Code tolerates the longest wait a
  restarting listener can spend on an exiting predecessor. It does not
  test a real overlapping restart.

## Scope

- The lock covers one machine and one client profile (OS account and
  configuration). A session for the same conversation on another machine
  is not detected.
- The lock covers only the listener. A duplicate session can still run CLI
  commands as the conversation ([issue 227](../../../../issues/227)).
- Codex gets the same refusal: a second Codex server for the same thread is
  refused with `conversation_held` after the same wait of up to 10 seconds.
- A crash or reboot releases the lock: the OS frees it when the process dies,
  and there is no file to clean up.
