# Implementation Plan: Cheap logical time in the contract harness

**Branch**: `kitty/mission-harness-logical-time-01MAKR1A` → `feat/harness-logical-time` → PR into `main` | **Date**: 2026-12-24 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/harness-logical-time-01MAKR1A/spec.md`

## Summary

One change to the contract harness and one proof.

1. **Long jumps:** the harness sends all heartbeats of a jump in one request. The test build of the controller replays each through its ordinary code ([contract](contracts/catch-up.md)).
2. **Proof, built first:** a comparison of answers, logs, stored records and waits, tested with seeded faults ([contract](contracts/comparison.md)).

**The trap this plan is built around:** a harness that does less can leave every vector green while some of them silently stop checking something. Without the sleeps this would happen to at least 14 vectors, so the sleeps are not touched here. See the spec and [research.md](research.md).

```mermaid
flowchart LR
  P[Clock jump in slice 1] --> D{1,000 beats or more, and<br>only listed step kinds?}
  D -- no --> R[Replay one by one, code unchanged]
  D -- yes --> B[One request: controller replays<br>each beat at its own time]
  R --> C[Clock to target]
  B --> C
  C --> S[Waits and sweeps exactly as today]
```

## Technical Context

**Language/Version**: Go 1.27.4
**Primary Dependencies**: Standard library and bbolt 1.4.3, both already in use. No new dependency.
**Storage**: bbolt store of the controller under test. The mission adds no record and no format change.
**Testing**: `go test ./...`, tests with the tag `contractclock`, the vector gates of slices 1, 4, 4a and 5, and the new comparison
**Target Platform**: Linux, macOS and Windows runners
**Project Type**: single
**Performance Goals**: at most 100 s of catch-up in slice 1 on Linux (511 s today); Windows and macOS are measured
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
├── contracts/   catch-up.md, isolation.md, comparison.md (waits.md: draft, not part of this mission)
├── evidence/    receipt
└── research/    both studies with result tables; draft of the second delivery
```

### Source Code (repository root)

```
internal/contracttest/run/          timing.go, heartbeat.go, server.go, provider.go, cli.go; new: catch-up with its planner, recorder
internal/contracttest/clockwire/    candidate.go (tagged), clock.go (marker names)
internal/api/                       new pair of files: wrapper with and without the tag; run.go calls it
internal/storage/                   new tagged file: delayed flush
internal/buildgate/harnessdiff/     new: comparison; reference/ holds noise rules, reference runs and the fault script
internal/buildgate/vectorgate/      flags, report, weights.json, README
internal/buildgate/                 isolation check; workflow test
.github/workflows/                  slice1-shard.yml, ci.yml (tagged storage tests); new equivalence.yml
```

**Structure Decision**: The harness stays where it is. Only the comparison gets its own package, because the gate must not depend on it.

## Scope of this mission

| | |
|---|---|
| Changes | The 20 vectors of slice 1 with a jump of 1,000 beats |
| Everything else | Today's replay loop and today's waits |
| Gain | Most of the Windows time spent on heartbeats |
| Proof | Those 20 in depth, plus evidence that no other vector took a new path |
| Not here | The waits: [second delivery](research/second-delivery.md), decided after the results of this one |

## Order and gates

1. Recorder and comparison. Two runs of today's harness, and the clean-up and beat faults against the 20 vectors. **Gate:** undecidable observations in one of them, or a fault that only the replay can catch, are reported before the batch is built. Result: reference commit R.
2. Controller side with the isolation check.
3. Batch in the harness, still off in CI. Measurement on Windows and macOS in the throwaway PR, while the runner queue is quiet.
4. CI wiring, weights, proof, PR.

The project lead gave the go for building on 2026-12-24.

## Risks

| Risk | Handling |
|---|---|
| A check is lost and nobody notices | Comparison, seeded faults, unchanged waits, slice 5 stays on replay |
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
- **Risks**: Noise in slices 4 and 4a with live processes. Those vectors never batch.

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
