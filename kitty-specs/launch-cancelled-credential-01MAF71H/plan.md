# Implementation Plan: Refuse a cancelled join's credential at seat launch

**Branch**: `kitty/mission-launch-cancelled-credential-01MAF71H` | **Date**: 2026-12-22 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/launch-cancelled-credential-01MAF71H/spec.md`

## Summary

`joinLaunch` gets the check that the ordinary join already has: a credential whose join was cancelled is refused with `state_conflict` and the cancelled join in `data.intent`. Both paths share one helper, which doesn't refuse while an open join of the conversation holds the same credential. A terminal launch's refusal names `attach --launch-id`. Attach's existing single restart also works when no join ID was saved. The contract text goes into the join flow and freeze row D118.

The client's drop rule is agent-bus#273's (D117) and isn't touched.

## Technical Context

**Language/Version**: Go, at the version in `go.mod`
**Primary Dependencies**: Go standard library only; nothing is added, upgraded or removed
**Storage**: the bus's existing store; no format, schema or index change
**Testing**: `go test`; unit tests in `internal/membership` and `internal/wake`, and acceptance tests in `internal/api` with the real client, the real attach and the real server code
**Target Platform**: Linux, macOS and Windows; the hosted path is built on Linux and macOS only
**Project Type**: single Go module
**Performance Goals**: no extra store scan; the helper reads the conversation's intents that both paths already load
**Constraints**: built on a base that contains agent-bus#273; no secret in any output
**Scale/Scope**: about 40 lines of product code in 3 files, plus tests and contract text; one work package

## Charter Check

| Rule | Result |
|---|---|
| P1 and Directive 6, exact next command | Pass. A terminal launch gets a command that works. A hosted launch gets no command, because the next step is the operator's new launch. |
| P2, contracts first | Pass. The text is in [contracts/launch-join-refusal.md](contracts/launch-join-refusal.md) and goes into the contract before the code. No schema or vector changes, as with D116. |
| P3, one writer | Pass. Membership still owns intents, and the client still owns its store. |
| P5, retries | Pass. A replay of a saved request returns its saved reply, before this check. |
| P8, one way to do each thing | Pass. One helper for both joins. |
| P11, secrets | Pass. The reply holds the intent view, which has no credential or hash. The command holds a launch ID and a conversation reference. |
| Lean rule | Pass. No new state, option or message type. |

Checked again after the design: no change.

## Design

### 1. One rule for both joins (`internal/membership/join.go`)

A helper takes the call, the conversation's intents and the credential hash, and returns the cancelled intent to name, if any:

- If any **open** intent of the conversation has the hash, there is none. The normal path then continues that intent or refuses for its own reasons.
- Otherwise it is an intent in state `cancelled` with the hash, when the caller is a session or the intent was opened with the caller's base. This is today's ordinary condition.

`join` uses it in place of its own loop. The only change for an ordinary join is the open-join exception, which matters only for joins that a launch opened before this fix.

### 2. The check in the launch join (`internal/membership/seat_join.go`)

It goes after `checkJoinHash` and after the intents are loaded, and before the `from_intent` check:

- **After `checkJoinHash`**, so that a session's credential is refused without a cancelled join in the reply. D117 depends on this.
- **Before the `from_intent` check**, so that a poll of a cancelled join names it. Today that poll gets a bare `state_conflict`.
- **Before the resume check and the attach-handle redemption**, so that a hosted seat keeps its handle.

The proof, the seat and the caller's identity are still checked first, so the refusal tells nothing to a caller who couldn't join.

### 3. The next command

`cancelledJoin` keeps its command for ordinary joins and for acknowledgements. The launch path sets its own:

- **Terminal seat**: `agent-bus attach --launch-id <L> --conversation <C>`. `<L>` is the launch the request named, not the cancelled join's: a resumed launch keeps the conversation and has a new launch ID.
- **Hosted seat**: no command.

### 4. Attach (`internal/wake/supervisor.go`)

- The restart is allowed once when the conversation has a pending entry at the start, with or without a saved join ID.
- The branch for a cancelled join also takes a reply to a join that was sent without an ID (`pin == ""`).
- It restarts only if the client has dropped the credential (no pending entry is left), as today. If the entry is still there, attach ends, so it can't loop on a dead credential.
- When attach ends here, its final message uses the reply's command if there is one. For a launch, that replaces the text that tells the reader to run `session join`.

```mermaid
flowchart TD
  A[attach starts, pending entry saved] --> B[first join or poll]
  B -->|ok| C[present the join]
  B -->|refused, join cancelled| D{pending entry gone,<br/>restart not used?}
  D -->|yes| E[one fresh join, new credential]
  E --> B
  D -->|no| F[end, name the next command]
```

### 5. Contract

The text in [contracts/launch-join-refusal.md](contracts/launch-join-refusal.md) goes into `docs/design/slice-1-contracts/surfaces.md`, with row D118 in `freeze.md` and its generated checks.

## Tests

| Test | Where | Covers |
|---|---|---|
| A cancelled credential at launch: refused, named, and nothing opened; with and without `from_intent`; new and resumed | `internal/membership` | FR-001 |
| An open join with the same credential continues, for launch and ordinary joins; once it is cancelled too, it is refused | `internal/membership` | FR-003 |
| A session's credential: refused, with no cancelled join named | `internal/membership` | FR-004 |
| Another base's cancelled join isn't named | `internal/membership` | FR-001 |
| A resumed hosted launch: refused, and the handle still works for the next join | `internal/membership` (Linux, macOS) | FR-005, FR-007 |
| Real client: lost reply, cancel, one refusal, new credential, session | `internal/api` | FR-002, SC-001 |
| Real client: the state left by today's bus, then finish the open join | `internal/api` | FR-003, SC-002 |
| Real attach after a lost reply and a cancel, for a launch and an ordinary join: one refusal, one fresh join, session | `internal/api` | FR-008, NFR-002 |
| Real attach: the fresh join is cancelled too, and attach ends with the right command | `internal/api` | FR-006, FR-009 |
| The command from the refusal, parsed and run by attach's own argument check | `internal/api` | FR-006, SC-003 |

The state in the open-join tests can't be made through the fixed server, so the tests write it to the store.

## Project Structure

### Documentation (this mission)

```
kitty-specs/launch-cancelled-credential-01MAF71H/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── contracts/launch-join-refusal.md
```

### Source Code (repository root)

```
internal/membership/join.go            # the shared helper; the ordinary join uses it
internal/membership/seat_join.go       # the check and the command for a launch join
internal/wake/supervisor.go            # the single restart without a saved join ID
internal/membership/*_test.go
internal/wake/*_test.go
internal/api/*_test.go
docs/design/slice-1-contracts/surfaces.md
docs/design/slice-1-contracts/freeze.md
internal/contracttest/gates/testdata/freeze-rows.txt
internal/buildgate/gates_test.go       # measured size row
```

**Structure Decision**: the existing packages. No new product file.

## Build order

1. agent-bus#273 merges to `main`.
2. Merge `main` into `fix/304-launch-cancelled-credential` and into the mission branch.
3. Compare D117's final text and `dropCancelledJoin` with [research.md](research.md), R2. If the rule changed, plan again before building.
4. Implement the one work package.

Mission C (row D110) also edits `surfaces.md`, `freeze.md` and the measured size row. Whichever merges second takes both texts and measures again.

## Implementation Concern Map

### IC-01 — One rule for a cancelled credential

- **Purpose**: a launch join refuses what an ordinary join refuses, never at the cost of an open join.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007
- **Affected surfaces**: `internal/membership/join.go`, `internal/membership/seat_join.go`
- **Sequencing/depends-on**: none
- **Risks**: the order of the checks decides what the client deletes.

### IC-02 — Attach's one fresh join

- **Purpose**: attach recovers by itself after a lost reply and a cancel.
- **Relevant requirements**: FR-006, FR-008, FR-009
- **Affected surfaces**: `internal/wake/supervisor.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: a loop, if the restart doesn't depend on the dropped credential.

### IC-03 — Contract text

- **Purpose**: the contract states the rule, the command and the restart.
- **Relevant requirements**: FR-010
- **Affected surfaces**: `docs/design/slice-1-contracts/`, the gate files
- **Sequencing/depends-on**: none
- **Risks**: conflicts with mission C's edits to the same files.
