---
work_package_id: WP01
title: Deterministic native slice-1 shards and result files
dependencies: []
requirement_refs:
- FR-003
- FR-004
- FR-005
- NFR-001
- C-003
- SC-002
- SC-003
planning_base_branch: feat/ci-throughput
merge_target_branch: feat/ci-throughput
branch_strategy: Planning artifacts for this mission were generated on feat/ci-throughput. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/ci-throughput unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-ci-throughput-01MAJ615
base_commit: c3f89de6adc7d6a658565801451c69d755d38cc0
created_at: '2026-12-24T01:01:30.215529+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
phase: Phase 1 - Independent Go tooling
history:
- at: '2026-12-23T20:16:47Z'
  actor: codex
  action: Authored Stage 3 task prompt
agent_profile: implementer-ivan
authoritative_surface: internal/buildgate/vectorgate/
create_intent:
- internal/buildgate/vectorgate/shard.go
- internal/buildgate/vectorgate/shard_result.go
- internal/buildgate/vectorgate/shard_test.go
- internal/buildgate/vectorgate/weights.json
execution_mode: code_change
model: sonnet-5.5
owned_files:
- internal/buildgate/vectorgate/main.go
- internal/buildgate/vectorgate/shard.go
- internal/buildgate/vectorgate/shard_result.go
- internal/buildgate/vectorgate/shard_test.go
- internal/buildgate/vectorgate/weights.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Deterministic native slice-1 shards and result files

## ⚡ Do This First: Load Agent Profile

Load `implementer-ivan` with `/spk-charter-profile-load`, role `implementer`, tool `claude`. On a returned package, read the review reference in the runtime status and address it before resubmission.

## Objective

Expose the existing slice-1 gate as a reproducible one-based native shard. The worker classifies the cases it ran and writes a result file only on success. WP02 can build its independent verifier against the same wire contract.

**Model choice.** Sonnet 5.5 implements the deterministic algorithm against fixed CLI and JSON contracts. An independent Opus 5.5 reviewer checks preservation of the original execution path.

## Context and constraints

Read [plan IC-01](../plan.md#ic-01--a--native-shard-execution), [Run a shard and Worker result](../contracts/shard-cli.md), the [weight seed](../contracts/weights.seed.json), [result schema](../contracts/shard-result.schema.json) and [quickstart](../quickstart.md). The immutable fixture and timeouts already used by CI remain in effect for hosted workers. Use `gate`, `selectVectors`, `selectedIDs`, `classify` and the existing fake-provider entry point in `main.go`. WP02 owns `slice1_exclusions_test.go`; WP04 owns workflow and README changes.

## Branch strategy

Planning base and merge target are both `feat/ci-throughput`. Start in the worktree allocated from the computed lane in `lanes.json`. WP02 and WP03 may proceed concurrently. Implementers never push. All changes here are local Go tooling and test data.

## Subtasks and detailed guidance

### T001 – Write failing shard and publication tests

Add `shard_test.go` before production changes. Exercise the real `gate` entry point, a small synthetic expectation map, an in-memory runner report and temporary output paths. Start with a valid small shard whose metadata and IDs can be checked by reading its file. The current gate must fail this control because it does not understand the option. Add named test groups `TestShardCLI`, `TestShardAssignment`, `TestShardWeights`, `TestShardResult` and `TestShardMigrationOwner` so each red/green transition can be rerun alone.

Include invalid slot syntax, count beyond active inventory, all-equal costs, an unlisted ID, a parked key, an exclusion-only slot, nonzero status, and a pre-existing destination. For the exclusion-only case make any runner invocation fail the test. Include a local result with a valid deadline other than 15 minutes. Keep all fixture runs hermetic.

### T002 – Partition the complete expectation map

In `shard.go`, parse the slot/count and take the whole native `selectVectors` map, the target GOOS and weights as inputs. Return the requested subset using the stable order and three-way tie break in the shard contract. Verify malformed syntax before execution; validate the count against the active set once loaded. Sum in integer tenths of a second so ties are independent of floating-point rounding or map iteration. Load the embedded `weights.json` from the supplied seed and apply the documented default to new IDs.

Check every per-OS weight key against the frozen active inventory in a test. Seed an unknown or parked key in the test input and observe rejection. Compare results after permuting the input order. For all three hosted counts, verify independent slot union, disjointness, and local determinism. OS exclusions take slots alongside runnable cases.

### T003 – Integrate shard selection before running cases

In `gate` add `--shard` and `--result-file` using the argument/exit-code contract. Validate that sharding applies to slice 1 with `all-ci`. With a shard, restrict the expectations **before** calling `selectedIDs`; pass exactly those runnable IDs as `run.Options.Only`. Preserve the empty-runnable guard: an empty `Only` passed to `run.Run` executes all. Keep classification even for an exclusion-only slot. The no-flag path and other selections retain their present results and output.

Immediately after assignment and before invoking the runner, print the exact single line `shard owns st-migrate-format-2` on stdout only if this slot owns that ID. Emit it even if the managed run will subsequently fail. Unsharded runs and sibling slots do not emit it. WP04 consumes this marker to scope the failure diagnostic and its incomplete-evidence summary; WP01 does not edit workflows.

### T004 – Publish classified worker evidence

In `shard_result.go` accept the successful classification, producing metadata and destination. Take pass IDs from `out.passes` and declared exclusions from `out.excluded`, sort them, and encode the schema's two arrays even if one is empty. Match the classified set to the slot, including disallowed gaps or capability-only outcomes. The assignment itself is never evidence that an ID passed. Before publishing, honor the existing setup, interruption, classification, zero-gap and exclusion failure paths.

Validate run ID, SHA and producing attempt for an explicit file. Ordinary local runs need none. Prepare compact JSON in a temporary sibling and publish the completed file atomically without overwriting an existing destination. Remove any temporary file on failure. A pair of simultaneous writers to the same path can produce at most one success; exercise that property and a failed-write case. A failed run must not publish fresh evidence.

### T005 – Demonstrate worker parity and preserve baseline behavior

Use the same inputs to exercise each slot and the existing whole-gate path. Red controls should catch dropping a classified pass, substituting the assigned list for observed outcomes, treating a declared exclusion as a pass, and marking a nonowner migration slot. Check that a synthetic failure leaves the original nonzero exit and the requested result file absent. If pre-existing evidence was supplied, verify the file stayed byte-for-byte unchanged. Include baseline controls for the no-flag gate, fake-provider dispatch and other selections.

## Test strategy and handoff

Run locally from the assigned repository root at low priority. Supply synthetic metadata using `t.Setenv` and fixtures under `t.TempDir()`. No live agent-bus server or production credentials. Record the first relevant failure, the passing controls, compiler result and short local slot sample for review.

```sh
nice -n 19 env GOMAXPROCS=8 go test -count=1 -run '^TestShard' ./internal/buildgate/vectorgate
nice -n 19 env GOMAXPROCS=8 go test -count=1 ./internal/buildgate/vectorgate
nice -n 19 env GOMAXPROCS=8 go build ./...
nice -n 19 env GOMAXPROCS=8 go vet ./internal/buildgate/vectorgate
```

The implementer supplies local outputs and the owner-marker convention. The orchestrator runs the hosted workers in WP04/WP06 and records their timings and job receipts. Local modelled weights cannot establish the 40-minute target. The reviewer should delete one pass from a good synthetic report, retain the successful no-flag control, and confirm the file cannot be mistaken for a whole-run manifest. Report progress through runtime history rather than editing this prompt.
