# Implementation Plan: Cheap logical time in the contract harness

**Branch**: `kitty/mission-harness-logical-time-01MAKR1A` → `feat/harness-logical-time` → PR into `main` | **Date**: 2026-12-24 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/harness-logical-time-01MAKR1A/spec.md`

## Summary

Two changes to the contract harness and one proof.

1. **Long jumps:** the harness sends all heartbeats of a jump in one request. The test build of the controller replays each through its ordinary code ([contract](contracts/catch-up.md)).
2. **Waits:** the harness sleeps only while something real is running, and waits for the controller's first clean-up pass when the old sleep would have reached it ([contract](contracts/waits.md)).
3. **Proof, built first:** a comparison of answers, logs, stored records and waits, tested with seeded faults ([contract](contracts/comparison.md)).

**The trap this plan is built around:** without the sleeps, at least 14 vectors stay green and silently stop checking something. See the spec and [research.md](research.md).

```mermaid
flowchart LR
  P[Planner: which beats, when] --> D{long jump and<br>all conditions met?}
  D -- no --> R[Replay one by one, as today]
  D -- yes --> B[One request: controller replays<br>each beat at its own time]
  R --> C[Clock to target, sweep]
  B --> C
  C2[Wait step] --> P
  C --> W{what is alive?}
  W -- provider, background, unknown --> S[Sleep as today]
  W -- controller before its first clean-up --> M[Wait for its marker]
  W -- nothing else --> N[No sleep]
```

In the code the sleep comes before the sweep, as today.

## Technical Context

**Language/Version**: Go 1.27.4
**Primary Dependencies**: Standard library and bbolt 1.4.3, both already in use. No new dependency.
**Storage**: bbolt store of the controller under test. The mission adds no record and no format change.
**Testing**: `go test ./...`, tests with the tag `contractclock`, the vector gates of slices 1, 4, 4a and 5, and the new comparison
**Target Platform**: Linux, macOS and Windows runners
**Project Type**: single
**Performance Goals**: at most 100 s of catch-up and 300 s of sleep in slice 1 on Linux; longest Windows slice-1 shard at most 15 minutes
**Constraints**: no frozen contract file changes; nothing in the release program; no check lost
**Scale/Scope**: 637 active vectors in four slices; about 111,000 beats

## Charter Check

| Principle | Result |
|---|---|
| P2 Contracts first | Contracts and red tests come before code. No product surface changes. |
| P3 One writer | The harness writes the clock file; the controller writes its markers. The process clock combines the file and the last beat in one place. |
| P6 Honest results | "Undecidable" is its own class and never counts as equal. A missing marker fails. |
| P8 Deep modules, small surfaces | One planner for both paths, one place that starts processes, one list for the isolation checks. |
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
internal/contracttest/run/          timing.go, heartbeat.go, server.go, provider.go, cli.go; new: planner, catch-up, live actors, wait rule, recorder
internal/contracttest/clockwire/    candidate.go (tagged), clock.go (marker names)
internal/api/                       new pair of files: wrapper with and without the tag; run.go calls it
internal/status/                    new pair of files: first clean-up pass; maintain.go calls it
internal/storage/                   new tagged file: delayed flush
internal/buildgate/harnessdiff/     new: comparison and noise rules
internal/buildgate/vectorgate/      flags, report, weights.json, README
internal/buildgate/                 isolation, process-start and timer checks; workflow test
.github/workflows/                  slice1-shard.yml, ci.yml (limits, nightly job); new equivalence.yml
```

**Structure Decision**: The harness stays where it is. Only the comparison gets its own package, because the gate must not depend on it.

## Order and gates

1. **Recorder and comparison.** Then two runs of today's harness on Linux. **Gate:** if vectors that will use a new path are undecidable, stop and report before anything else is built. The result is reference commit R.
2. **Three parts:** planner; controller side with isolation checks; then live actors, marker and wait log. The planner can run beside the other two. None of them changes how a vector runs.
3. **Batch in the harness.** Before it is switched on: measurement on Windows and macOS in the throwaway PR, while the runner queue is quiet.
4. **Wait rule.** After the batch, because both change the same function.
5. **Proof and switch-over:** full comparison on three systems, fault matrix, new weights, 6-minute limit, nightly run.

Building starts when the project lead says so.

## Risks

| Risk | Handling |
|---|---|
| A check is lost and nobody notices | Comparison, nine product faults, wait log, nightly run with today's behaviour |
| The comparison is too noisy to decide anything | First gate, before the harness changes |
| Windows gains less than estimated | Measured before the batch is switched on; the lead then decides |
| The controller's clock goes back after a batch | Rule 5 of the catch-up contract, own test |
| A long batch is cancelled after 30 seconds | Rule 2 of the catch-up contract, own test |
| A future vector runs background work during a jump | The batch is refused, replay is used |
| The clean-up marker comes from an earlier start | Removed before each start, own test |
| A PR lands on `main` meanwhile and changes the harness | Merge `main` before the proof; R must have the same product code |

## Implementation Concern Map

### IC-01 — Recorder and comparison

- **Purpose**: Make a lost check visible before the harness changes.
- **Relevant requirements**: FR-001, FR-002, FR-003
- **Affected surfaces**: `internal/contracttest/run/` (recorder), `internal/buildgate/harnessdiff/`, `internal/buildgate/vectorgate/`
- **Sequencing/depends-on**: none
- **Risks**: Noise in slices 4 and 4a with live processes. Those vectors keep today's sleeps, so being undecidable there is acceptable only without a batch.

### IC-02 — Planner

- **Purpose**: Separate "which beats, when" from sending them, without changing behaviour.
- **Relevant requirements**: FR-005, FR-006
- **Affected surfaces**: `internal/contracttest/run/timing.go`, `heartbeat.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: Order of ties. Today's loop stays in the test as the oracle.

### IC-03 — Controller side and isolation

- **Purpose**: Replay a plan inside the test build and prove that the release build has none of it.
- **Relevant requirements**: FR-005, FR-008, FR-012, FR-013
- **Affected surfaces**: `internal/contracttest/clockwire/`, `internal/api/`, `internal/storage/`, `internal/buildgate/`
- **Sequencing/depends-on**: IC-01
- **Risks**: Clock going back, read limit, changing the flush switch without the writer lock.

### IC-04 — Batch in the harness

- **Purpose**: Use the fast path for long jumps, fall back otherwise, and keep a small comparison on every PR.
- **Relevant requirements**: FR-003, FR-005, FR-006, FR-007, FR-008, FR-015, FR-018
- **Affected surfaces**: `internal/contracttest/run/`, `internal/buildgate/vectorgate/`, a synthetic vector package under `testdata`
- **Sequencing/depends-on**: IC-02, IC-03
- **Risks**: The gate's shards must each report; a shard without a long jump must not fail. The check belongs where the shard results are combined.

### IC-05 — What is running

- **Purpose**: Know every live process, the controller's uptime and its first clean-up pass, and log each wait. Behaviour stays the same.
- **Relevant requirements**: FR-010, FR-011, FR-012, FR-014
- **Affected surfaces**: `internal/contracttest/run/` (process starts), `internal/status/`, `internal/api/`, `clockwire/`, `internal/buildgate/`
- **Sequencing/depends-on**: IC-01, IC-03. Shares the file pair in `internal/api` and the isolation list with IC-03.
- **Risks**: A process start that bypasses the helper. The source check covers it.

### IC-06 — Wait rule

- **Purpose**: Stop sleeping for nothing.
- **Relevant requirements**: FR-004, FR-009, FR-010, FR-011, FR-016
- **Affected surfaces**: `internal/contracttest/run/timing.go`, `internal/buildgate/vectorgate/` (flags)
- **Sequencing/depends-on**: IC-04, IC-05
- **Risks**: The trap above. Every test in the contract is shown red against simply removing the sleep.

### IC-07 — Proof and switch-over

- **Purpose**: File the receipt and collect the gain in CI.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004, FR-016, FR-017, FR-019
- **Affected surfaces**: `.github/workflows/`, `internal/buildgate/vectorgate/weights.json`, `internal/buildgate/ci_workflow_test.go`, mission record
- **Sequencing/depends-on**: IC-06
- **Risks**: Runner time. The full comparison needs about one old gate run twice per system.
