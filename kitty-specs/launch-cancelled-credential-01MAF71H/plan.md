# Implementation Plan: Refuse a cancelled join's credential at seat launch

**Branch**: `kitty/mission-launch-cancelled-credential-01MAF71H` | **Date**: 2026-12-22 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/launch-cancelled-credential-01MAF71H/spec.md`

## Summary

`joinLaunch` gets the check that the ordinary join already has: a credential whose join was cancelled is refused with `state_conflict` and the cancelled join in `data.intent`. Both paths share one helper, which lets an open join with the same credential go on, and a guard that never opens another join with it. A terminal launch's refusal names `attach --launch-id`. Without a saved session, attach's existing single restart also works when no join ID was saved. The contract text goes into the join flow and freeze row D118.

The client's drop rule is agent-bus#273's (D117) and isn't touched.

## Technical Context

**Language/Version**: Go, at the version in `go.mod`
**Primary Dependencies**: Go standard library only; nothing is added, upgraded or removed
**Storage**: the bus's existing store; no format, schema or index change
**Testing**: `go test`; unit tests in `internal/membership` and `internal/wake`, and acceptance tests in `internal/api` with the real client, the real attach and the real server code
**Target Platform**: Linux, macOS and Windows; the hosted path is built on Linux and macOS only
**Project Type**: single Go module
**Performance Goals**: no extra scan of the intents: the helper and the guard read the conversation's intents that both paths already load
**Constraints**: built on a base that contains agent-bus#273; no secret in any output
**Scale/Scope**: about 60 lines of product code in 4 files, plus tests and contract text; two work packages. The second one (agent-bus#305) adds about 50 lines in the client

## Charter Check

| Rule | Result |
|---|---|
| P1 and Directive 6, exact next command | Pass. A terminal launch gets a command that works. A hosted launch gets no command from the bus: the thread already has its `hosted attach` command, and it can be run again. |
| P2, contracts first | Pass. The text is in [contracts/launch-join-refusal.md](contracts/launch-join-refusal.md) and goes into the contract before the code. No schema or vector changes, as with D116. |
| P3, one writer | Pass. Membership still owns intents, and the client still owns its store. |
| P5, retries | Pass. A replay of a saved request returns its saved reply, before this check. |
| P8, one way to do each thing | Pass. One helper for both joins. |
| P11, secrets | Pass. The reply holds the intent view, which has no credential or hash. The command holds a launch ID and a conversation reference. |
| Lean rule | Pass. No new state, option or message type. |

Checked again after the design: no change.

## Design

### 1. One rule for both joins (`internal/membership/join.go`)

**The refusal.** A helper takes the call, the conversation's intents, the credential hash and `from_intent`, and returns the cancelled intent to name, if any:

- If any **open** intent of the conversation has the hash, there is none, whatever the request asks for. A poll of the cancelled join then gets a bare `state_conflict`, because the named refusal would make the client delete the open join's credential.
- Otherwise it is an intent in state `cancelled` with the hash, when the caller is a session or the intent was opened with the caller's base. This is today's ordinary condition. If several match, the one that `from_intent` names comes first, so that a poll gets its own join back.

`join` uses it in place of its own loop.

**The guard.** The open-join exception only lets the open join go on. Before an intent is created, the conversation's intents are checked: if a cancelled one has the hash, the request gets a bare `state_conflict` and nothing is created, changed or superseded. In `newJoin` this is at the start. In `rejoin` it comes right after the loop that looks for an open intent to continue, and only if the loop found none; at the start it would also refuse a resumed launch that waits for approval. Without the guard, a request for another role would skip the open join, supersede it, and open a third join with the dead credential.

### 2. The check in the launch join (`internal/membership/seat_join.go`)

It goes after `checkJoinHash` and after the intents are loaded, and before the `from_intent` check:

- **After `checkJoinHash`**, so that a session's credential is refused without a cancelled join in the reply. D117 depends on this.
- **Before the `from_intent` check**, so that a poll of a cancelled join names it. Today that poll gets a bare `state_conflict`.
- **Before the resume check and the attach-handle redemption**, so that a hosted seat keeps its handle.

The bus names a cancelled join only to the identity that opened it, as in an ordinary join. That doesn't depend on the launch proof or the handle, and the credential is dead whatever they say. So a hosted caller with a dead credential and a bad or unarmed handle also gets this refusal.

### 3. The next command

One function gives the command of `cancelledJoin`, for joins and for acknowledgements. `acknowledge` checks for a cancelled intent right after it has checked that the agent and the base own it, and before it looks up the intent's own launch. Today a launch that was released or replaced ends in a bare `state_conflict` there. It reads the launch that waits for a join in the conversation now (`unboundLaunch`):

- **None**: `agent-bus session join --conversation <C>`, as today.
- **A terminal seat's**: `agent-bus attach --launch-id <L> --conversation <C>`, with that launch's ID. A resumed launch keeps the conversation and has a new launch ID, so the cancelled join's own launch ID can be old.
- **A hosted seat's**: no command.

The `attach` command is what the seat's provider runs as its agent-bus MCP server. It joins only after the provider's handshake, so the way to run it is to restart that connection. The contract says so.

### 4. Attach (`internal/wake/supervisor.go`)

This is for attach without a saved session.

- The restart is allowed once when the conversation has a pending entry at the start, with or without a saved join ID.
- The branch for a cancelled join also takes a reply to a join that was sent without an ID (`pin == ""`).
- It restarts only if no pending entry is left, as today. If one is still there, attach ends, so it can't loop on a dead credential. D117 can keep an entry, for example while another process holds an acknowledgement's record.
- When attach ends here, its final message gives the reply's command if there is one, and the log line no longer tells a launch to run `session join`.

With a saved session, attach goes through its rejoin path. It still ends on the refusal, and its next start joins with a new credential. The only change there is that its final message gives the reply's command.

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

### 6. A saved session that has ended (agent-bus#305, WP02)

*(Amended 2026-12-22, lead ruling `m-mrayhjd9jkqoks6z9a7m5ivhpo`.)* All of it is in `internal/cli`. The text is in [contracts/ended-saved-session.md](contracts/ended-saved-session.md).

The saved session stays in place until the newer one can take its place in the same store change. So a run that stops, or is refused, removes nothing.

**`enroll advance`.**

1. The first read of the saved session, `wake.status`, stays as it is, with its recovery of a lost rotation. If it gets `not_member`, the run repeats it once, bound to the exact saved entry and to the store's bus, hat and trust root (`BindSession`). A bound request never tries another credential, and a changed entry is an error from the client, not a reply. The request names no project and no session, so a `not_member` from the bus to the bound read means that this session has left or is retired. Any other result of the bound read ends the run with the first `not_member`.
2. On that answer, look for the records that `enrollRecover` uses, in its order: the join that this client acknowledged last, newest record first. If there is none, the run ends with the refusal, as today. If `--project` or `--role` differs from the scope of the chosen record's own entry, the run ends with `state_conflict` and the command without the scope, and nothing is sent.
3. Replay them as `enrollRecover` does, under the attempt lock and with the same binding. The request itself uses the base credential, as it does today.
4. `promote` gets one new case. The run carries the ended entry and its bus, hat and trust root apart from `run.session`, which the choice of the base credential clears. For such a run, the first thing `promote` does inside the store change is to compare both with the store. If either differs, or the entry is gone, nothing is saved and the record stays. That comes before the existing cases for the same session, for no saved session and for a replacement. Then, if the reply's session has another ID, it replaces the saved entry. If the reply names the ended session itself, the acknowledgement was completed long ago: the saved entry stays, and the record is settled.
5. On success, the run reads the new session's status with the context from before the binding, and with this whole step switched off for the rest of the run. In every other case it ends: with the reply's own result where `enrollRecover` ends a run today, and otherwise with the first `not_member`. It never goes on to the pending-join path, so it never opens or replaces a join.

This happens once per run, for the session that was saved when the run started. If the recovered session has ended too, the run ends with that refusal.

**`session leave`.** On the first send only, a bare `not_member` from the bus gets the next command `agent-bus enroll advance --conversation <C>`, if the same entry is still saved and a record as in step 2 exists. A replay and a refusal by the client keep their own commands (D111). Nothing is removed.

**Not changed**: `staleJoin`, the discard rule and its test, and the server.

## Tests

| Test | Where | Covers |
|---|---|---|
| A cancelled credential at launch: `state_conflict`, named, nothing created; with and without `from_intent`; new and resumed launches | `internal/membership` | FR-001 |
| Two cancelled joins with one credential: a poll gets back the join it named, in either scan order | `internal/membership` | FR-001 |
| An open join with the credential goes on under its own launch; once it is cancelled too, the credential is refused | `internal/membership` | FR-003 |
| After the launch is released, an ordinary join for another role with that credential: bare `state_conflict`; the stored IDs, states and hashes are unchanged | `internal/membership` | FR-003 |
| A session's credential: refused, with no cancelled join named | `internal/membership` | FR-004 |
| Another base's cancelled join isn't named | `internal/membership` | FR-001 |
| With an open and a cancelled join on one credential: a poll of the cancelled join gets a bare `state_conflict`, and the open join can still be finished | `internal/membership` | FR-003 |
| A resumed launch that waits for approval, with an older cancelled join on the same credential: polls go on, and after the approval the same intent finishes | `internal/membership` | FR-003 |
| The command of a refused join and of a refused acknowledgement: terminal, hosted, ordinary; and an acknowledgement after its launch was released or replaced | `internal/membership` | FR-006, FR-007 |
| A resumed hosted launch whose earlier resume was cancelled while it waited for approval: refused, and the same handle then joins with a new credential | `internal/membership` (Linux, macOS; build tag `hostedintegration`); the refusal and the stored receipt hold no secret | FR-005, NFR-001 |
| Real client: lost reply, cancel, one refusal, new credential, session | `internal/api` | FR-002, SC-001 |
| Real client: the state left by today's bus, then the open join is acknowledged while its launch still waits | `internal/api` | FR-003, SC-002 |
| Real client: the acknowledgement's reply is lost, a launch join with that credential is refused, and the saved acknowledgement still recovers the session | `internal/api` | FR-004 |
| Real attach after a lost reply and a cancel, for a launch and an ordinary join: one refusal, one fresh join, session | `internal/api` | FR-008, NFR-002 |
| Real attach: the fresh join is cancelled too, and attach ends with the right command on stderr and in the final notification | `internal/api` | FR-006, FR-009 |
| Attach with a saved session: the refusal ends it, and the command is on stderr and in the final notification | `internal/wake` | FR-006 |
| Real attach: a pending entry is still there after the refusal, and attach ends | `internal/wake` | FR-009 |
| Attach started through `wake.MainWithTiming` with exactly the refusal's arguments, with the handshake: the fresh join appears | `internal/api` | FR-006, SC-003 |

The state in the open-join tests can't be made through the fixed server, so the tests write it to the store.

**Tests for agent-bus#305** *(Amended 2026-12-22, lead ruling `m-mrayhjd9jkqoks6z9a7m5ivhpo`)*

| Test | Where | For |
|---|---|---|
| The sequence of the issue, then one `enroll advance`: the newer session is saved, and no record or entry is left | `internal/api` | FR-011, SC-005 |
| The replay is refused (`choice_required`, `state_conflict`), also with an entry that replaces the ended session: the saved entry stays, the first refusal is the result, and 0 joins are sent | `internal/api` | FR-012 |
| The replay's reply is lost: the saved entry and the record stay, and a second run recovers the session | `internal/api` | FR-011 |
| The only record belongs to the ended session, also after its credential was renewed: the record is settled, and the session stays | `internal/cli` | FR-012 |
| The record is discarded, or the base registers again, while the run waits: the saved entry stays | `internal/cli` | FR-012 |
| Another join's record and credential are there when the replay returns the ended session itself, or a session that has ended too: both stay | `internal/cli` | FR-012 |
| The saved entry is removed while the replay is on its way: no session is added, and the record stays | `internal/cli` | FR-012 |
| The recovered session gets `not_member` too: the run ends, after one replacement | `internal/api` | FR-011 |
| A live session whose rotation reply was lost is still recovered by the first read (guard) | `internal/cli` | FR-012 |
| Two scopes: `--project` or `--role` that doesn't fit the record sends nothing | `internal/api` | FR-011 |
| Saved session live, lapsed, or refused with `unauthenticated`, with a record: the entry stays | `internal/api`, `internal/cli` | FR-012, C-007 |
| Saved session retired, with no record: `not_member`, and nothing changes | `internal/cli` | FR-012 |
| The entry changes between the read and the replacement: it stays | `internal/cli` | FR-012 |
| `session leave`, text and JSON: the command with a record, none without one, the replay's own command on a replay, and the client's own refusal unchanged; the entry stays | `internal/api` | FR-013 |
| No secret in any of the outputs | the same tests | NFR-001 |

## Review status

The plan had two Codex rounds ([research.md](research.md), R9 and R10). No reviewer has seen the fixes for the three blockers of round 2: the rule that an open join suppresses the named refusal for every request, the place of the guard in `rejoin`, and the early check in `acknowledge`. The lead accepted the plan in this state (`m-iz1mc76759d4pxgvi1kfkiwjtu`). The review of the work package and the pre-merge review must check these three points by name.

For section 6 (agent-bus#305), the plan had two Codex rounds as well (R11 at xhigh, R12 at high). No reviewer has seen the fixes after R12: the repeated bound read, the comparison at the start of the store change in `promote`, and the status read after the replacement. The review of WP02 must check these three points by name.

One blocker of R12 was declined: that the clean-up after a replay can delete another join's recovery record. In `internal/cli/join_over.go` at `2b41c3d8`, `finish` calls `dropFirstJoins` with the ID of the replayed join. The function then removes only acknowledgement records that name this join (`named == intent`), and returns before the part that removes other joins' records (`if intent != ""`). That part runs only after the bus has shown the saved session as live. The proposed test is planned all the same.

The lead accepted this plan, the new case in `promote`, the build in sequence and the declined finding on 2026-12-22 (`m-93mkllthgw1nw1pntsp8q8x071`).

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
internal/membership/join.go            # the shared helper, the guard and the command
internal/membership/seat_join.go       # the check for a launch join
internal/membership/acknowledge.go     # the command of a refused acknowledgement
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
4. Implement the two work packages. They don't depend on each other, but Spec Kitty puts both on one branch and in one workspace, so WP01 is built first and WP02 after it. WP01 owns the contract files and writes the text for D118 and D119, and WP02 changes only client code. WP02 edits only the `cli` row in `gates_test.go`, outside its files and with a reason in the commit. The new freeze rows go into `freeze-rows.txt` first, so the gate fails until `freeze.md` has them.

Mission C (row D110) also edits `surfaces.md`, `freeze.md` and the measured size row. Whichever merges second takes both texts and measures again.

## Implementation Concern Map

### IC-01 — One rule for a cancelled credential

- **Purpose**: a launch join refuses what an ordinary join refuses, never at the cost of an open join.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007
- **Affected surfaces**: `internal/membership/join.go`, `internal/membership/seat_join.go`, `internal/membership/acknowledge.go`
- **Sequencing/depends-on**: none
- **Risks**: the order of the checks decides what the client deletes.

### IC-02 — Attach's one fresh join

- **Purpose**: attach recovers by itself after a lost reply and a cancel.
- **Relevant requirements**: FR-006, FR-008, FR-009
- **Affected surfaces**: `internal/wake/supervisor.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: a loop, if the restart doesn't depend on the dropped credential.

### IC-04 — A saved session that has ended

- **Purpose**: `enroll advance` recovers a newer join past a saved session that can't come back.
- **Relevant requirements**: FR-011, FR-012, FR-013
- **Affected surfaces**: `internal/cli/enroll.go`, `internal/cli/enroll_recover.go`, `internal/cli/secrets.go`, `internal/cli/attempts.go`, `internal/cli/recovery.go`
- **Sequencing/depends-on**: none
- **Risks**: replacing a session that could still resume.

### IC-03 — Contract text

- **Purpose**: the contract states the rule, the command and the restart.
- **Relevant requirements**: FR-010, FR-014
- **Affected surfaces**: `docs/design/slice-1-contracts/`, the gate files
- **Sequencing/depends-on**: none
- **Risks**: conflicts with mission C's edits to the same files.
