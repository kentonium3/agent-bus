---
work_package_id: WP02
title: Independent per-OS shard verifier
dependencies: []
requirement_refs:
- FR-003
- FR-004
- NFR-002
- C-003
- SC-003
planning_base_branch: feat/ci-throughput
merge_target_branch: feat/ci-throughput
branch_strategy: Planning artifacts for this mission were generated on feat/ci-throughput. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/ci-throughput unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-ci-throughput-01MAJ615
base_commit: 4cda08f65b2022921a15aaec0e200f5c40fc3652
created_at: '2026-12-24T01:01:39.969031+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
phase: Phase 1 - Independent Go tooling
history:
- at: '2026-12-23T20:16:47Z'
  actor: codex
  action: Authored Stage 3 task prompt
agent_profile: implementer-ivan
authoritative_surface: internal/buildgate/civerify/
create_intent:
- internal/buildgate/civerify/main.go
- internal/buildgate/civerify/shards.go
- internal/buildgate/civerify/shards_test.go
- internal/buildgate/slice1policy/exclusions.go
execution_mode: code_change
model: sonnet-5.5
owned_files:
- internal/buildgate/civerify/main.go
- internal/buildgate/civerify/shards.go
- internal/buildgate/civerify/shards_test.go
- internal/buildgate/slice1policy/exclusions.go
- internal/buildgate/vectorgate/slice1_exclusions_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – Independent per-OS shard verifier

## ⚡ Do This First: Load Agent Profile

Load `implementer-ivan` with `/spk-charter-profile-load`, role `implementer`, tool `claude`. On a returned package read the review reference in the runtime status, address the findings and record the response through runtime history.

## Objective

Build the offline `civerify shards` command that a Linux reducer can use to verify one OS. It receives immutable run identity, frozen suites and the fixed workers’ latest job results. One green worker count or a previous attempt’s successful output cannot stand in for verified coverage.

**Model choice.** Sonnet 5.5 can implement this bounded verifier from the wire contract and mutation fixtures. An independent Opus 5.5 reviewer checks the coverage oracle and mixed-attempt behavior.

## Context and constraints

Read [plan IC-02](../plan.md#ic-02--b--independent-reducer-verification), [Required OS result](../contracts/shard-cli.md#required-os-result), [result schema](../contracts/shard-result.schema.json) and [fixed slot table](../contracts/jobs.md#slice-1). Use fixture manifests from the contract; this WP can start before the worker exists. WP01 owns vectorgate's production path and new shard tests. Here only the existing `TestSlice1Exclusions` file is shared with the *package*, and WP02 alone owns that file.

## Branch strategy

Planning base and merge target are both `feat/ci-throughput`. Work in the computed lane allocated by Spec Kitty via `lanes.json`. WP01, WP02 and WP03 can run in parallel. Implementers never push. Hosted workflow wiring and probes are assigned downstream.

## Subtasks and detailed guidance

### T006 – Write a failing black-box reducer matrix

Start in `internal/buildgate/civerify/shards_test.go`. Use a temporary contract root with small regular suite files below `vectors/`, a parked ID, ignored files under `vectors/fixtures/`, and one complete JSON worker capture for each required slot. Build and invoke the command from the tests or exercise its argument entry point with identical JSON files and verify compiled exit codes. A valid Linux/3 capture first fails because the command is absent. Add `TestShardVerifier`, `TestShardInventory` and `TestShardVerifierCLI` as named groups.

Use equal-length comparisons as adversarial controls: keep every job green and replace one observed ID with a duplicate, or lie about an exclusion. Add a passing, same-run/SHA mixed-attempt case, then change only the latest native conclusion to failure while leaving its older success manifest attached. Failure must win. Include Windows and Darwin on a Linux test host, so use of `runtime.GOOS` in the verifier will be detected.

### T007 – Give the approved exclusion pairs one home

Create the data-only `internal/buildgate/slice1policy/exclusions.go`. Expose the reviewed active ID/GOOS pairs in a form that callers cannot accidentally mutate globally, e.g. a function returning a fresh sorted slice. Move the six active pairs and their reasons from `vectorgate/slice1_exclusions_test.go` into that declaration. The existing test still compares them to the **observed** results of `selectVectors`, seeds a forbidden pair and separately checks the parked inventory. Keep parked cases outside the new active policy.

The verifier reads the policy for the **requested** GOOS. Keep the production worker’s classification derived from its contract preflight. No worker assignment, weight, loader or classification logic belongs in `slice1policy`.

### T008 – Enumerate expected active IDs independently

In `shards.go` implement a reader from a contract directory to a set of active vector IDs. Read the frozen layout defined in the shard contract; parse the containing suite identity, vector ID, and optional CI flag. Include omitted `ci` flags. Reject malformed suites, duplicate suite names/IDs, invalid field types or empty active inventory. An unreadable tree, unsupported nonregular suite input or invalid fixture set cannot silently shrink the inventory. Exclude the designated fixture subtree. Exercise nested suites and a malformed vector in a legitimate suite. Test the real frozen inventory’s covered set with synthetic records without freezing a copy of its 414 active IDs.

The verifier obtains expected coverage from this walk; do not reuse `selectVectors`, call `run.Run`, read weights, or construct expected results by merging the manifests. Use the once-defined policy for the allowable OS exclusions. A pin that names an absent active vector is an error.

### T009 – Verify the latest slot records and command status

In `main.go` parse the exact `shards` invocation. In `shards.go` accept expected run ID, tested SHA, target GOOS, count, current attempt, the parsed independent inventory and the records in the workers file. Enforce the schema and CLI exit codes; identify the offending slot or vector on stderr. Check the concrete expected slot numbers, each native conclusion and only that slot’s latest manifest. Cross-check inner/outer slot IDs, record count, run/SHA/OS identity, the producing attempt range and nonempty slot coverage.

Compare the union of passed and excluded IDs to the active set with exact cardinality and exact per-ID disposition. Reject duplicates within a slot, across slots or across dispositions. Reject a latest failure, cancellation, mixed revision or foreign run. Accept older producing attempts on the same run/SHA. The command always checks **selected** work: an all-skipped capture is a failure. WP05 separately verifies skipped calls only after an authorized family omission, and WP04 verifies the checkout SHA before invoking the command.

### T010 – Prove failures are observable to workflow callers

Run the compiled command with valid and deliberately damaged captures using the documented argument list. Confirm usage errors exit 2 and work/evidence failures exit 1; capture status from the binary rather than the `go run` wrapper. Exercise a missing slot, an extra slot, mismatched inner slot, dropped vector, duplicate at unchanged count, falsified exclusion, wrong run/SHA, future attempt, and latest cancelled/retried work. Verify the same passing fixture is accepted after restoring the one mutated input. Read all output as data. No hosted API, historical-artifact lookup or service connection is needed.

## Test strategy and handoff

Run locally from the assigned repository root. Tests may build their command into `t.TempDir()`. Use no live agent-bus server. Apply the same CPU limits to child builds and tests.

```sh
nice -n 19 env GOMAXPROCS=8 go test -count=1 ./internal/buildgate/civerify
nice -n 19 env GOMAXPROCS=8 go test -count=1 -run '^TestSlice1Exclusions$' ./internal/buildgate/vectorgate
nice -n 19 env GOMAXPROCS=8 go build ./...
nice -n 19 env GOMAXPROCS=8 go vet ./internal/buildgate/civerify ./internal/buildgate/slice1policy
```

Return the positive mixed-attempt case, first red test and passing local mutation results to the orchestrator. The orchestrator performs the partial-retry experiment in WP06 and records the run IDs, SHA, slot conclusions, manifests and reducer result. Review should reproduce the equal-count duplicate and latest-failure controls against the shipped command. Record progress in runtime history rather than editing this prompt.
