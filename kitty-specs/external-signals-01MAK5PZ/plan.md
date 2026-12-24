# Implementation Plan: External signals: a host service can tell the bus

**Branch**: `kitty/mission-external-signals-01MAK5PZ`, into `feat/external-signals`, then a PR to `main` | **Date**: 2026-12-24 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/external-signals-01MAK5PZ/spec.md`

## Summary

A host service reports a power level with `agent-bus signal emit` and its own credential, which can do nothing else. The controller keeps one record per signal type and tells sessions about changes with ordinary `alert` messages. By default, leads hear an `urgent` first, and seats are told directly if their lead doesn't take charge within 120 seconds. The admin can change that per level in the settings file.

The logic is one new file in `internal/manager`, driven by the existing sweep. There is no new message kind, refusal code, package or dependency.

**Engineering alignment.** The lead's assignment (m-waesyb487s2y0pljje2swdh7la) says to work straight through, so no separate planning interview was held. The format order was asked and ruled on. Kent chose the default policy on 2026-12-24: leads first with a 2-minute lead step, then seats.

## Technical Context

**Language/Version**: Go 1.27.4
**Primary Dependencies**: Go standard library and the existing bbolt store. Nothing added.
**Storage**: bbolt, one additive record family and one store format step (8 or 9, by the lead's ruling)
**Testing**: Go tests with an injected clock, slice-1 contract vectors, and the scratch-bus end-to-end harness
**Target Platform**: Linux, macOS and Windows
**Project Type**: single Go module (`cmd/`, `internal/`, tests beside the code)
**Performance Goals**: an attached session gets its wake event within 5 seconds of the report or the end of the lead step (NFR-001)
**Constraints**: no level sent twice in a row, except a materially earlier deadline; 0 lost and 0 duplicate messages across a restart
**Scale/Scope**: about 1,050 lines of Go, 1,700 of tests and 850 of contract JSON; one signal type; tested at 3 projects and 12 sessions

## Charter Check

| Principle | How the plan meets it |
|---|---|
| P1 Mechanical core | The bus decides level, deadline, stage and who is told. Agents decide only what a safe stop means for their work. |
| P2 Contracts first | IC-01 writes the schemas and failing vectors before any code. |
| P3, P4 One writer, explicit states | Manager owns the record. Stages and moves are in [data-model.md](data-model.md). |
| P5 Idempotent | A report is identified by type, level and observed time, so a repeat changes nothing. It has no retry-key header; see R-02. |
| P6, P7 Honest, visible | Every refusal has an existing code and a reason. `signal status` shows everything, including credentials that no longer work. |
| P11 Least privilege | One operation, named types, same host, own lockout class, no free text. |
| P12, P17 | No dependency, and no bus logic in the host's hook. |
| P15 Fix forward | One migration step, no dual reader. |
| P18 Admin settings | All four commands are class admin. No setting name reaches an everyday surface. |

**Result:** pass, before and after design. No violations to justify.

**Security design.** This adds a kind of caller, which is why it is a full mission. The controls are in IC-03, each with a test that fails first. The post-plan and post-merge reviewers are asked to attack them by name.

## Project Structure

### Documentation (this mission)

```
kitty-specs/external-signals-01MAK5PZ/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/signals.md
└── tasks.md             # from /spec-kitty.tasks, not written yet
```

### Source Code (repository root)

```
internal/manager/signals.go          # new: record, report, sending, timed rules, status
internal/core/                       # alert signal object, three rule names and their order
internal/messaging/messages.go       # fixed wording, one message to several sessions, widened shape
internal/identity/                   # producer kind, issue, revoke, lockout class
internal/api/                        # producer bearer, same-host check, wiring
internal/adminsettings/              # signal_delivery group
internal/governance/                 # hands the policy to manager
internal/membership/                 # lists live and away sessions
internal/storage/migrate/            # one format step
internal/cli/                        # four commands, bounded retry
internal/wake/                       # keeps the signal from the inbox read and names it
internal/install/skills/agent-bus/   # what each level asks of you
docs/operator/                       # setup guide
docs/design/slice-1-contracts/       # schemas, vectors, freeze row D128
```

**Structure Decision**: extend the existing packages. Manager already has the sweeper, the alert path and the lead lookups (R-01).

## Complexity Tracking

No charter violations.

## Implementation Concern Map

> These are concerns, not work packages. `/spec-kitty.tasks` decides the packages.

### IC-01 — Contracts

- **Purpose**: fix what the operations, alert, settings and refusals must say before code exists.
- **Relevant requirements**: FR-001 to FR-005, FR-014, FR-022, FR-026
- **Affected surfaces**: `docs/design/slice-1-contracts` (schemas, `vectors/signals.json`, `contract-tests.md`, `surfaces.md`, freeze row D128); the family and rule lists in `slice-5-contracts`; the pins under `internal/contracttest/gates/testdata`; `internal/wake/testdata/tool-schema-bundles.json`
- **Sequencing/depends-on**: none
- **Risks**: many pinned lists. Changing what an existing vector asserts goes to the lead first, with the contract line. Widened enums and new list entries are expected; each is listed in the commit.

### IC-02 — Store format

- **Purpose**: widen the credential kind and stored alerts, and add the `manager/signals` family.
- **Relevant requirements**: FR-015, C-004
- **Affected surfaces**: `internal/storage/format.go`, `internal/storage/migrate`, `internal/storage/keylayout`, format pins in tests and vectors
- **Sequencing/depends-on**: IC-01
- **Risks**: the number depends on whether #338 merges first. Step 7 needs its own final validation once it is no longer the last step. The previous-format fixture must be written by the last build of that format.

### IC-03 — Producer credential and its limits

- **Purpose**: a caller that can only signal, from this host.
- **Relevant requirements**: FR-018 to FR-021, NFR-004, SC-005
- **Affected surfaces**: `internal/identity`, `internal/api` (`op.go`, `pipeline.go`), `internal/cli` (issue and revoke)
- **Sequencing/depends-on**: IC-02
- **Risks**: the security core. Tests that must fail first:
  1. refused on every other route that needs a credential, checked against the whole route table (the two health routes are public);
  2. every other credential refused on emit;
  3. refused for a type it wasn't issued;
  4. refused from another address, before it can touch a lockout counter;
  5. its lockout never affects agents or the operator;
  6. refused when revoked or issued before a restore;
  7. its secret in no output, log or error.

### IC-04 — Delivery policy setting

- **Purpose**: let the admin choose who hears each level.
- **Relevant requirements**: FR-006, FR-007, SC-004, NFR-005
- **Affected surfaces**: `internal/adminsettings`, `internal/governance`, the settings guide
- **Sequencing/depends-on**: none
- **Risks**: none beyond keeping the default in one place. Snapshots already carry the file.

### IC-05 — Signal state and sending

- **Purpose**: apply reports, choose who is told, settle, step past a silent lead, and expire.
- **Relevant requirements**: FR-002 to FR-005, FR-008 to FR-016, FR-022, FR-023, NFR-002, NFR-003, SC-001 to SC-003
- **Affected surfaces**: `internal/manager/signals.go`, `internal/core`, `internal/messaging`, `internal/membership`
- **Sequencing/depends-on**: IC-02, IC-04
- **Risks**: the largest piece. Every timed rule must write, or the sweep loops. One reconcile function serves reports, timers, lead arrival and start-up. Sequences that must have a test: power back during the lead step; start-up after the deadline; `urgent`, `notice` sent, `urgent` again; a lead replaced after expiry; `clear` after expiry. Test with the injected clock, never by sleeping. Restart tests stop before and after each commit.

### IC-06 — Emit and status commands

- **Purpose**: a one-line hook, and a view of what happened.
- **Relevant requirements**: FR-001, FR-003, FR-005, FR-022
- **Affected surfaces**: `internal/cli`
- **Sequencing/depends-on**: IC-03, IC-05
- **Risks**: the CLI has no retry today, so the bounded retry is new. The command must work in an account with no stored credential.

### IC-07 — Wake event, skill and guides

- **Purpose**: agents recognise a signal and know what it asks of them; the admin can set it up and test it.
- **Relevant requirements**: FR-017, FR-024, FR-025, NFR-001, NFR-005
- **Affected surfaces**: `internal/wake/poller.go` and `notify.go` (the inbox read drops alert details today), `internal/install/skills/agent-bus/shared.md`, `docs/operator`
- **Sequencing/depends-on**: IC-05
- **Risks**: the skill must not contain a setting or admin command name; the surface scan enforces it. The guide states the 10-minute requirement, the reissue after a restore, and the passthrough limit (R-04).

### IC-08 — End to end

- **Purpose**: prove the quickstart on a real scratch bus, including restart and restore.
- **Relevant requirements**: NFR-001, NFR-003, NFR-006, SC-001 to SC-005
- **Affected surfaces**: `internal/e2e`
- **Sequencing/depends-on**: IC-06, IC-07
- **Risks**: the binary runs on real time, so end-to-end runs use a 30-second lead step. The 120-second and 300-second rules are covered with the injected clock.

**Can run in parallel:** IC-04 beside IC-01 and IC-02; then IC-03 beside IC-05; then IC-06 beside IC-07.

**Line budgets.** Manager, messaging, API, CLI, wake, admin settings and storage have no headroom. Each package raises its cap by the measured amount, with the reason in the row, as earlier missions did.

## Known limits of this slice

- A lead that acknowledges and does nothing isn't caught.
- A worker that joins during an episode isn't told.
- A provider in a long tool call sees the event only when it next takes input.
- Behind a passthrough on the controller's host, the same-host check can't tell local from remote.
- Producer credentials must be reissued after a restore.
- An acknowledgement that lands after the lead step ends but before the next sweep (at most 250 ms) still counts.
- On Windows hosts with several addresses, the same-host check is untested on unusual address settings.
- On macOS, no bus secret file is checked for extended access lists. This applies to the producer's file as to every other.
