# Implementation Plan: One live bus listener per conversation

**Branch**: `kitty/mission-single-attach-per-conversation-01M9ZE2C` → target `feat/single-attach-per-conversation` → PR into `main` | **Date**: 2026-12-16 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/single-attach-per-conversation-01M9ZE2C/spec.md`

## Summary

`agent-bus attach` takes an exclusive OS file lock for its conversation in the client profile's state
directory before it does anything else. The OS releases the lock when the process exits or crashes, so
no stale hold can survive a crash or reboot. A second attach for the same conversation waits up to 10
seconds for the holder to go (this covers restart overlap), then refuses with a new catalogued code,
`conversation_held`. It writes one diagnostic line naming the conversation and how to recover, and exits
2 before answering the provider's MCP handshake, so the provider marks the server failed. The holder is
never contacted.

**Scope after the 2026-12-16 split:** FR-001 to FR-004, FR-007 to FR-009, NFR-001/002/004, SC-001 to
SC-003. Write-gating (FR-005, FR-006, FR-010, NFR-003, SC-004) moved to agent-bus#227.

## Technical Context

**Language/Version**: Go 1.27.4 (module `github.com/kentonium3/agent-bus`)
**Primary Dependencies**: standard library; `golang.org/x/sys` (already a dependency) through the existing `internal/platform` lock (`flock` on Unix, `LockFileEx` on Windows). No new dependency.
**Storage**: one empty owner-only lock file per conversation: `<state dir>/attach/<conversation>.lock`. No server state (NFR-004).
**Testing**: `go test ./...` (unit tests in `internal/cli` and `internal/wake` that run real subprocess attaches); the frozen-contract vector suite through `internal/buildgate/vectorgate --logical-time --select all-ci --require-zero-gaps`; `contractclock` build tag; per-OS CI jobs (linux, macos, windows) in agent-bus CI.
**Target Platform**: Linux, macOS, Windows (Office4, Mac, Office3).
**Project Type**: single Go module (CLI + controller).
**Performance Goals**: no measurable change to attach startup when the conversation is free (one non-blocking lock call).
**Constraints**: restart wait ≤ 10 s (NFR-002); size gates (`internal/buildgate`); lean-delivery posture; frozen-contract standard for the new code.
**Scale/Scope**: one lock per live attach; a machine runs a handful.

## Charter Check

| Principle | Check | Result |
|---|---|---|
| P1 Deterministic core | The hold is decided by the OS lock, not by an agent. Agents see a refusal code with a next step. | Pass |
| P2 Contracts first | `conversation_held` lands in `catalogue.json`, the envelope schema enum, `freeze.md` and a vector before the code that emits it (IC-01). | Pass |
| P3 One writer per state | The attach is the only writer of its lock; nothing else creates or removes it. | Pass |
| P4 Explicit state machines | The hold has two states (free, held) and they are the OS lock's; no new lifecycle. | Pass |
| P5 Idempotent | The refusal makes no bus call, so there is nothing to retry or replay. | Pass |
| P6 Honest results | A catalogued code, a next step, exit 2. A lock-file error that is not contention (for example an unsafe location) keeps its existing code (`unsafe_location`). | Pass |
| P7 Nothing hidden; stale state expires by rule | The lock is released by the OS on exit or crash; the file left behind holds no state. | Pass |
| P8 Small surfaces | No new flag, command or field. One code. | Pass |

## Design

```mermaid
sequenceDiagram
    participant P1 as Lead's provider
    participant A1 as attach (holder)
    participant L as attach/<C>.lock
    participant P2 as Duplicate provider
    participant A2 as second attach
    P1->>A1: start (MCP stdio)
    A1->>L: lock exclusive (wait ≤10s)
    L-->>A1: acquired
    A1->>A1: serve MCP, join/refresh, poll wakes
    P2->>A2: start (inherited config)
    A2->>L: lock exclusive (wait ≤10s)
    L-->>A2: still held after 10s
    A2-->>P2: stderr "agent-bus: conversation_held: …", exit 2 (no MCP reply)
    Note over A1: untouched, keeps every wake
    P1--xA1: provider exits / crash
    Note over L: OS releases lock
```

1. **Where the lock is taken.** In `wake.attachWithTiming`, right after `cli.DefaultLocal()` and the
   one-shot `--channel-nonce` branch (which is not a listener and takes no lock), and before the MCP
   reader and writer start. The lock is held for the life of the process. *Corrected 2026-12-16 (post-plan
   F-1):* attach keeps the returned release closure and runs `defer release()`, as `hosted maintain`
   does. Discarding it would let garbage collection close the descriptor and admit a second holder. The
   OS still releases on crash.
2. **The lock helper** lives with the other state files in `internal/cli`:
   `(*Local).HoldConversation(conversation string, wait time.Duration) (release func() error, err error)`.
   It builds the path with `stateFile("attach", conversation, ".lock", true)`, checks it with the
   existing provisioning checks, and calls `platform.LockWithin(path, false, wait)`.
   `platform.ErrLockTimeout` maps to `contract.Refuse(contract.CodeConversationHeld)`; any other
   failure maps to `unsafe_location("attach")` as the other state files do.
3. **Restart overlap (FR-004).** The wait is 10 s (NFR-002). The existing restart paths (fake-provider
   `attach_restart`, `launch print --resume`, autostart restart, launch-id attach) stop the old attach
   before or while starting the new one; the old attach exits on stdin EOF. If the old one is still
   exiting, the new one acquires within the wait. Ordering alone is therefore enough, and no restart
   token is needed. The cost is that a real duplicate is refused after 10 s rather than at once, which
   is acceptable. *Corrected 2026-12-16 (post-plan F-3):* this is a precondition, not something the
   code proves. `launch print --resume` only prints a command, and `launch-child` starts the provider
   without stopping an old listener. The documented precondition for a restart is "the old provider
   session is closed or shutting down". One overlap test covers an exit during the wait. IC-04 verifies
   that the real provider's MCP startup timeout tolerates a wait of up to 10 s. `hosted attach` is a
   finite command, not a listener, and stays outside the lock.
4. **Refusal output (FR-001, lead requirement (c)).** One stderr line:
   `agent-bus: conversation_held: conversation <C> is already held by another live session on this machine; close the duplicate session, or restart the seat`.
   Exit 2. The process never answers `initialize`, so Claude Code and Codex mark the server failed.
   Where the operator sees the line is verified in IC-04 (Claude Code keeps per-server logs under
   `~/.cache/claude-cli-nodejs/<project>/mcp-logs-<server>/`; `/mcp` shows the server as failed).
5. **Same-instant start.** Both call `flock`/`LockFileEx`; the OS grants exactly one.
6. **Scope (C-003).** The lock is per client profile. A launched child's profile is its own (its
   `XDG_*` point at the profile), and a fork inherits that environment, so a fork of a launched seat
   meets the same lock. A different profile or another machine is not covered (filed follow-up).
7. **Remaining gap (lead requirement (a)).** A duplicate with no listener can still run CLI reads and
   writes as the conversation if something prompts it. Stated in the operator guide and the skill;
   closed by agent-bus#227.

## Project Structure

### Documentation (this mission)

```
kitty-specs/single-attach-per-conversation-01M9ZE2C/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/conversation-held.md
└── tasks.md            (created by /spec-kitty.tasks)
```

### Source Code (repository root)

```
internal/contract/{codes.go,catalogue.go,codes_test.go}        new code
internal/cli/attach_hold.go (+ _test.go)                       HoldConversation
internal/cli/client.go                                         code enum string (if listed there)
internal/wake/attach.go (+ attach_hold_test.go)                take the hold, refuse
internal/contracttest/run/provider.go, fakeprovider/*          harness action for a second attach
docs/design/slice-1-contracts/{catalogue.json,schemas/envelope.schema.json,coverage-delegation.json,freeze.md,vectors/cli-attach.json}
internal/install/skills/agent-bus/{shared.md, claude.md}       skill text
docs/operator guide (Go client)                                refusal meaning and remedy
internal/buildgate/gates_test.go                               measured budget raises, with notes
```

**Structure Decision**: single Go module; changes stay in the attach entry, the client state helpers,
the contract catalogue and the contract-test harness.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Contract: the `conversation_held` code

- **Purpose**: Catalogue the new refusal before any code emits it (P2, C-004, FR-008).
- **Relevant requirements**: FR-008, FR-001.
- **Affected surfaces**: `internal/contract/codes.go`, `catalogue.go`, `codes_test.go`; `docs/design/slice-1-contracts/catalogue.json`, `schemas/envelope.schema.json` (code enum), `coverage-delegation.json`, `freeze.md` (new D-row, modelled on D71/D75); any mirrored enum the schema tests require (`internal/cli/client.go`, `internal/api/observe.go`, `internal/status/counters.go`, the slice-5 `log-line` and `controller.status` enums, `contracttest/gates/freeze_rows_test.go`, `schemacheck/check_test.go`). Catalogue entry: status `refused`, exit 2, no HTTP mapping (local), retry false, owner `lifecycle`, message "Another live session on this machine already holds this conversation's listener.", next step "Close the duplicate session, or restart the seat."
- **Sequencing/depends-on**: none.
- **Risks**: The registry has many mirrors; the bidirectional coverage test names any that are missed. A local-only code with no HTTP status may need a "local" marker as `busy` and `unsafe_location` have; follow their pattern.

### IC-02 — The hold and the refusal

- **Purpose**: One live attach per conversation per profile; crash-safe; restart-tolerant (FR-001 to FR-004, FR-007).
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004, FR-007, NFR-001, NFR-002, NFR-004.
- **Affected surfaces**: `internal/cli/attach_hold.go`, `internal/wake/attach.go`, tests in both packages.
- **Sequencing/depends-on**: IC-01.
- *Tests (amended 2026-12-16, post-plan F-1/F-4):*
  - One table-driven helper test: the directory is missing (created), the directory is unsafe (refused `unsafe_location`), the file is unsafe, the lock is held (`conversation_held` after the wait), the holder exits during the wait (acquired), and the lock stays held across a forced GC.
  - A subprocess test: kill the holder (SIGKILL / `TerminateProcess`), then reacquire.
  - Both are portable and run in the linux, macos and windows CI jobs, so Windows exercises real `LockFileEx` contention.
  - Reuse the existing platform lock tests rather than duplicating their mechanics.
- **Risks**: Must be taken before the MCP reader starts, or a refused attach could answer `initialize`. The one-shot `--channel-nonce` path must not take it (it runs while the holder is live). Tests use real subprocesses for crash release (kill -9 / TerminateProcess), and a holder that exits during the wait.

### IC-03 — Contract-test harness and vector

- **Purpose**: Prove FR-001/FR-002 black-box: a second attach for a held conversation refuses, and the holder still receives the next wake.
- **Relevant requirements**: FR-001, FR-002, FR-008, SC-001, SC-003.
- **Affected surfaces**: `internal/contracttest/run/provider.go` (new harness action, for example `attach_duplicate`, that starts a second attach under the same actor profile and asserts exit 2 and the `conversation_held` diagnostic), `fakeprovider` if needed, `vectors/cli-attach.json` (new vector `attach-duplicate-refused`), vectorgate coverage.
- **Sequencing/depends-on**: IC-01, IC-02.
- **Risks**: Existing restart vectors must stay green unchanged (SC-003); they already stop the old attach first.
- *Amended 2026-12-16 (post-plan F-2, F-4):*
  - Catalogue coverage counts codes only from expected response bodies, and CI literal coverage needs a CLI or HTTP step (`internal/contracttest/validate/coverage.go:22-25,122-130`). The vector therefore uses a declarative step that coverage recognises: a CLI-style step for `agent-bus attach` that expects exit 2, empty stdout, and a stderr line carrying the code. It does not hard-code the code inside a harness action.
  - Extend `schemas/vector.schema.json` (step kinds and the closed harness-action enum) and `validate/coverage.go` as needed.
  - Add the pre-handshake refusal to the attach section of `surfaces.md` (around line 1934).
  - The vector owns these assertions: the duplicate writes nothing to stdout (no initialize reply), it makes no bus request, the holder's session is unchanged, and the holder still gets the next wake.

### IC-04 — Operator guide and skill

- **Purpose**: Explain the refusal, where to see it, what to do, and the remaining gap (FR-009, lead (a) and (c)).
- **Relevant requirements**: FR-009.
- **Affected surfaces**: `internal/install/skills/agent-bus/*.md` (shared and the Claude/Codex sections), the Go operator guide in `docs/`.
- **Sequencing/depends-on**: IC-01 (code name).
- **Also verify (post-plan F-3):** the real provider's MCP startup timeout tolerates the attach waiting up to 10 s for an exiting holder. Claude Code logs `Starting connection with timeout of 30000ms`.
- **Risks**: Where Claude Code surfaces a failed server's stderr must be verified, not assumed: run a throwaway stub MCP server that writes one stderr line and exits 2 under `claude -p` with `--strict-mcp-config` in a scratch directory, and record what `/mcp`-equivalent status and the MCP log show. Codex: record what `codex mcp` / its log shows, or say it was not verified.

## Post-plan review (2026-12-16)

- **Reviewer:** Codex `gpt-6.1-sol`, reasoning medium, read-only; the implementer is Claude Opus 5.5. Prompt and output: `~/agent-bus-work/da71c6be/m226/postplan-{prompt,codex-out}.txt`.
- **Verdict:** the attach-only scope is sound, and #227 stays separate.
- **Findings and dispositions:**
  - F-1 (likely), retain the release closure: folded into Design 1 and the IC-02 tests.
  - F-2 (likely), vector coverage, schema and surfaces: folded into IC-03.
  - F-3 (plausible), restart is a precondition, the provider timeout, and hosted attach outside the lock: folded into Design 3 and IC-04.
  - F-4 (plausible, security-relevant), the vector's assertions and per-OS tests: folded into IC-02 and IC-03.
