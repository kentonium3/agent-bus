# Implementation Plan: Cheap logical time in the contract harness

**Branch**: `kitty/mission-harness-logical-time-01MAKR1A` → `feat/harness-logical-time` → PR into `main` | **Date**: 2026-12-24 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/harness-logical-time-01MAKR1A/spec.md`

## Summary

Two changes to the contract harness and one proof.

1. **Long jumps:** the harness sends all heartbeats of a jump in one request. The test build of the controller replays each through its ordinary code ([contract](contracts/catch-up.md)).
2. **Waits:** the harness sleeps only while something real is running, and waits for the controller's first clean-up pass when the old sleep would have reached it ([contract](contracts/waits.md)).
3. **Proof, built first:** a comparison of answers, logs, stored records and waits, tested with seeded faults ([contract](contracts/comparison.md)).

**The trap this plan is built around:** without the sleeps, at least 14 vectors stay green and silently stop checking something. See the spec and [research.md](research.md).

**First delivery:**

```mermaid
flowchart LR
  P[Clock jump in slice 1] --> D{1,000 beats or more, and<br>only listed step kinds?}
  D -- no --> R[Replay one by one, code unchanged]
  D -- yes --> B[One request: controller replays<br>each beat at its own time]
  R --> C[Clock to target]
  B --> C
  C --> S[Waits and sweeps exactly as today]
```

The second delivery changes the waits. Its contract is a draft until the first has shown its results.

## Technical Context

**Language/Version**: Go 1.27.4
**Primary Dependencies**: Standard library and bbolt 1.4.3, both already in use. No new dependency.
**Storage**: bbolt store of the controller under test. The mission adds no record and no format change.
**Testing**: `go test ./...`, tests with the tag `contractclock`, the vector gates of slices 1, 4, 4a and 5, and the new comparison
**Target Platform**: Linux, macOS and Windows runners
**Project Type**: single
**Performance Goals**: at most 100 s of catch-up and 300 s of sleep in slice 1 on Linux; longest Windows slice-1 shard at most 15 minutes
**Constraints**: no frozen contract file changes; nothing in the release program; no check lost
**Scale/Scope**: about 640 active vectors in four slices, fewer on some systems; about 111,000 beats

## Charter Check

| Principle | Result |
|---|---|
| P2 Contracts first | Contracts and red tests come before code. No product surface changes. |
| P3 One writer | The harness writes the clock file; the controller writes its markers. The process clock combines the file and the last beat in one place. |
| P6 Honest results | "Undecidable" is its own class and never counts as equal. A missing marker fails. |
| P8 Deep modules, small surfaces | Today's loop stays the only replay, one list for the isolation checks. |
| P11 Least privilege | The route exists only in the test build and needs a token. Credentials are removed from recordings. |
| P12 Few dependencies | None added. |
| P16 Deletion is progress | The replay stays on purpose: it handles short jumps and is the control group. The measurement PR is thrown away. |
| Review rule | Another model reviews each package, one tier up. Codex reviews this plan and the final diff. |
| Lean rule | Digest pin, merging of beats and other speed-ups are left out. |

After the design: no violation.

## Project Structure

### Documentation (this mission)

```
kitty-specs/harness-logical-time-01MAKR1A/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── checklists/requirements.md
├── contracts/   catch-up.md, waits.md, isolation.md, comparison.md
└── research/    heartbeats.md, sleeps.md and their result tables
```

### Source Code (repository root)

```
internal/contracttest/run/          timing.go, heartbeat.go, server.go, provider.go, cli.go; new: catch-up with its planner, recorder; second delivery: live actors, wait rule
internal/contracttest/clockwire/    candidate.go (tagged), clock.go (marker names)
internal/api/                       new pair of files: wrapper with and without the tag; run.go calls it
internal/status/                    second delivery: pair of files for the first clean-up pass; maintain.go calls it
internal/storage/                   new tagged file: delayed flush
internal/buildgate/harnessdiff/     new: comparison and noise rules
internal/buildgate/vectorgate/      flags, report, weights.json, README
internal/buildgate/                 isolation, process-start and timer checks; workflow test
.github/workflows/                  slice1-shard.yml, ci.yml (limits, nightly job); new equivalence.yml
```

**Structure Decision**: The harness stays where it is. Only the comparison gets its own package, because the gate must not depend on it.

## Two deliveries

| | First: long jumps | Second: waits |
|---|---|---|
| Changes | The 20 vectors of slice 1 with a jump of 1,000 beats | Every vector with a wait and nothing real running |
| Everything else | Today's replay loop and today's waits | – |
| Gain | Most of the Windows time | About 18 minutes per system before sharding, the larger gain on Linux and macOS |
| Proof | Those 20 in depth, plus evidence that no other vector took a new path | All four slices |
| Risk | Small | Larger: this is where checks can be lost silently |

**First delivery**
1. Recorder and comparison. Two runs of today's harness, and the clean-up and beat faults against the 20 vectors. **Gate:** undecidable observations in one of them, or a fault that only the replay can catch, are reported before anything else is built. Result: reference commit R.
2. Controller side with the isolation check.
3. Batch in the harness, still off. Measurement on Windows and macOS in the throwaway PR, while the runner queue is quiet.
4. Proof, weights, PR. Then the project lead decides about the second delivery.

**Second delivery:** revise and review the waits contract first. Then live actors and clean-up marker, wait rule, comparison over all four slices, fault matrix, nightly run and final weights. The 6-minute limit follows after three hosted runs that keep NFR-004.

Building starts when the project lead says so.

## Risks

| Risk | Handling |
|---|---|
| A check is lost and nobody notices | Comparison, nine product faults, wait log, nightly run with today's behaviour |
| The comparison is too noisy to decide anything | First gate, before the harness changes |
| Windows gains less than estimated | Measured before the batch is switched on; the lead then decides |
| The controller's clock goes back after a batch | Rule 5 of the catch-up contract, own test |
| A long batch runs into the client's 90-second limit | Own client limit, own test |
| The clean-up pass or the 30-second beat matters in one of the 20 vectors | Fault runs before the batch is built; such a vector keeps the replay |
| A future vector runs something beside a jump | Its step kind is not on the list, so it replays |
| The capability marker comes from an earlier start | Removed before each start, own test |
| A PR lands on `main` meanwhile and changes the harness | Merge `main` before the proof; R must have the same product code |

## Implementation Concern Map

### IC-01 — Recorder and comparison

- **Purpose**: Make a lost check visible before the harness changes.
- **Relevant requirements**: FR-001, FR-002, FR-003
- **Affected surfaces**: `internal/contracttest/run/` (recorder), `internal/buildgate/harnessdiff/`, `internal/buildgate/vectorgate/`
- **Sequencing/depends-on**: none
- **Risks**: Noise in slices 4 and 4a with live processes. Those vectors keep today's sleeps, so being undecidable there is acceptable only without a batch.

### IC-02 — Controller side and isolation

- **Purpose**: Replay a plan inside the test build and prove that the release build has none of it.
- **Relevant requirements**: FR-005, FR-008, FR-012, FR-013
- **Affected surfaces**: `internal/contracttest/clockwire/`, `internal/api/`, `internal/storage/`, `internal/buildgate/`, tagged test step in `ci.yml`
- **Sequencing/depends-on**: IC-01
- **Risks**: Clock going back, lock held too long, a check that passes for another reason.

### IC-03 — Batch in the harness

- **Purpose**: Use the fast path for long jumps in slice 1, replay otherwise, and keep a small comparison on every PR.
- **Relevant requirements**: FR-003, FR-005, FR-006, FR-007, FR-008, FR-018
- **Affected surfaces**: `internal/contracttest/run/`, `internal/buildgate/vectorgate/` (flag, report), a synthetic vector package under `testdata`
- **Sequencing/depends-on**: IC-02
- **Risks**: Controller downtime, overdue beats, inline schedules. Today's loop is the oracle.

### IC-04 — First proof and CI

- **Purpose**: File the first receipt and collect the gain.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-006, FR-015, FR-019
- **Affected surfaces**: `.github/workflows/`, `internal/buildgate/civerify/` (manifest), `internal/buildgate/vectorgate/`, `internal/buildgate/ci_workflow_test.go`
- **Sequencing/depends-on**: IC-03
- **Risks**: One shard may have no long jump. Every shard must report a whole number, zero or more, of finished batches in a new manifest version; the check per operating system wants a sum above zero. Cases: one shard at zero, all at zero, missing, rerun.

### IC-05 — What is running *(second delivery)*

- **Purpose**: Know every live process and piece of work, the controller's uptime and its first clean-up pass.
- **Relevant requirements**: FR-010, FR-011, FR-012, FR-014
- **Affected surfaces**: `internal/contracttest/run/`, `internal/contracttest/fakeprovider/`, `internal/status/`, `internal/api/`, `clockwire/`, `internal/buildgate/`
- **Sequencing/depends-on**: IC-04 and the project lead's go
- **Risks**: The open problems listed in the waits contract.

### IC-06 — Wait rule *(second delivery)*

- **Purpose**: Stop sleeping for nothing.
- **Relevant requirements**: FR-004, FR-009, FR-010, FR-011
- **Affected surfaces**: `internal/contracttest/run/timing.go`, `internal/buildgate/vectorgate/` (flags)
- **Sequencing/depends-on**: IC-05
- **Risks**: The trap above. Every test in the contract is shown red against simply removing the sleep.

### IC-07 — Second proof and switch-over *(second delivery)*

- **Purpose**: Prove all four slices, then lower the limits.
- **Relevant requirements**: FR-001, FR-002, FR-004, FR-016, FR-017, FR-019
- **Affected surfaces**: `.github/workflows/` (nightly run with its own checked mode and complete inventory), `weights.json`, `internal/buildgate/ci_workflow_test.go`, mission record
- **Sequencing/depends-on**: IC-06
- **Risks**: Runner time. The two savings overlap, because replay time already counts towards a wait; measure them together.
