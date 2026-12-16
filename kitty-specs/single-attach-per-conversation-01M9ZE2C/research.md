# Research: One live bus listener per conversation

## R-01 Where can a hold live?
- **Decision**: client-side OS file lock per conversation, in the client profile's state directory.
- **Rationale**:
  - The server cannot tell an attach from a CLI process (same session bearer; no listener registry).
  - `internal/platform.LockWithin` already gives an exclusive lock with a timeout on Unix (`flock`) and Windows (`LockFileEx`).
  - The OS releases it on exit, crash or reboot (FR-003), and `hosted maintain` already uses the same single-instance pattern (`hosted_maintain.go:41-46`).
- **Alternatives considered**:
  - A server-side holder registry: new server state, lease-expiry delay after a crash, cross-host. Rejected for scope (C-003, NFR-004) and filed as a follow-up.
  - Pid files: stale after a crash. Rejected (FR-003).

## R-02 Telling a restart from a duplicate
- **Decision**: ordering plus a bounded wait (10 s). No token.
- **Rationale**:
  - Every legitimate restart stops the old attach before or while starting the new one. The old one exits on stdin EOF.
  - The fake provider (`fakeprovider.go:129-145`) and `attach-restart` vectors already do this.

## R-03 Write-gating (A4)
- **Decision**: split out to agent-bus#227 (lead ruling 2026-12-16).
- **Findings**:
  - Process ancestry alone would have allowed the 2026-12-15 fork, whose daemon ran under the lead's provider process.
  - `CLAUDE_CODE_SESSION_ID` distinguishes the two on Office4: the attach and the Bash tool share it, and a fork gets a new one. It is Claude-specific, and the `/clear` behaviour is unknown.
  - The harness, launch-child and out-of-tree writers (the autostart alert) need work first.

## R-04 Where the refusal reaches the operator
- **Finding so far**: Claude Code keeps per-server logs at `~/.cache/claude-cli-nodejs/<project>/mcp-logs-<server>/*.jsonl` on Linux.
- **Still open**: whether a failed server's stderr appears there or in `/mcp` is unverified. It is verified with a stub server during IC-04.

## R-05 Contract footprint of a new code
- The latest additions show the files a new code touches: `lease_not_held` and `channel_not_ready` (freeze rows D71, D75). See plan IC-01.
- The contract standard (`docs/design/contract-standard.md:708-718`) requires the registry entry, message, next step, owner and at least one vector before the emitting code, with bidirectional coverage tests.
