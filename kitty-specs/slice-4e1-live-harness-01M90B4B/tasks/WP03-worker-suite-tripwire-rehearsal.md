---
work_package_id: WP03
title: Worker protocol, suite, tripwire and offline rehearsal
dependencies:
- WP02
requirement_refs:
- C-002
- C-003
- C-005
- C-006
- FR-003
- FR-004
- FR-006
- FR-008
- NFR-001
- NFR-002
- NFR-003
planning_base_branch: feat/slice-4e1-live-harness
merge_target_branch: feat/slice-4e1-live-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e1-live-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e1-live-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e1-live-harness-01M90B4B
base_commit: 8a5600a828c42baa5601d51b32d275d7c584d857
created_at: '2026-12-04T12:08:44.387788+00:00'
subtasks:
- T009
- T010
- T011
- T012
- T013
- T014
history: []
agent_profile: implementer-ivan
authoritative_surface: cmd/agent-bus/
create_intent:
- cmd/agent-bus/hosted_barrier_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/hostedtransport/rpc.go
- cmd/agent-bus/hosted_create_test.go
- cmd/agent-bus/hosted_barrier_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: Provider sequence, tripwire and bounded lifecycle

*Amended by lead re-scope ruling 2026-12-04. This body supersedes the original scope recorded in frozen frontmatter.*

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Follow the [plan's re-scope](../plan.md#re-scope-lead-ruling-2026-12-04), [spec](../spec.md), [data model](../data-model.md) and [quickstart](../quickstart.md). WP03 supplies the shared sequence, tripwire and lifecycle. WP04 owns the live entry point, teardown verification and CI.

## Standing rules (binding for this WP)

- Work in `internal/hostedtransport/rpc.go` and `cmd/agent-bus/hosted_create_test.go`. Keep the sole hook installer in the latter. The frozen `create_intent` and ownership for `cmd/agent-bus/hosted_barrier_test.go` remain recorded. Leave that file uncreated. The tagged pre-write hook is the only product change. Preserve the closed shipped and ordinary tagged command paths and 4d P11 transport checks (C-002, C-003).
- Keep credentials out of argv, the environment, IPC, output, logs, evidence, the request log and snapshots. Use synthetic credentials offline and WP02's four-form canary control (raw, JSON-escaped, URL-encoded, base64). Keep host, IP, secret, token and personal path values out of public code, tests and records (NFR-001, C-006).
- Run gofmt on edited Go files. Never print the process environment. Cite issues as `kentonium3/agent-bus#N` in commit text.
- Codex implements and Sonnet reviews, at most two rounds (C-005). If the provider filter forces Claude Opus to implement, Codex reviews read-only. If no qualifying independent reviewer can complete review, park the WP. Keep the lean slice-end audit.

## Objective

Provide one provider-parametrised sequence for WP04 and prove it offline for both providers against the 4d T3 double/managed fixture. Add the pre-write tripwire and its positive control, and share a bounded whole-run lifecycle helper.

## Context

Reuse the 4d test fixture and provider bindings and WP02's private support. Keep the existing 4d managed vectors and worker behavior. New test code is tagged `hostedintegration && (linux || darwin)`. Slice 4d already proves checkpoint reopen against the double pinned to T3 v0.1.11 source.

> **Sanctioned cross-WP edit (lead ruling 2026-12-04; analysis run 4 I7).** WP03 may make ONE edit outside its owned files: the evidence symbol allowlist in `cmd/agent-bus/hosted_live_guard_test.go` (WP02-owned, the `slices.Contains` list in the evidence writer). Add `select`, `create` and `lookup`, and keep `changed_payload`. Drop the retired checkpoint symbols (`hosted_journal`, `write_before_read`, `hosted_reply`) only if nothing else references them, and update the WP02 evidence test row that uses one if needed. WP03's reviewer checks this explicitly as a secrecy-relevant surface.

> **Sanctioned budget edit (lead ruling 2026-12-04).** WP03 may change ONE line in `internal/buildgate/gates_test.go`: the `transport` size budget, 530 -> 538, exactly measured. The size counter includes tagged files, so the 8-line `hostedintegration` pre-write hook in `rpc.go` counts toward the transport package even though it is test-only behaviour.

## Detailed Subtasks

### Subtask T009: Extended killable-worker inputs

**Status:** moved to Slice 4e.2 (lead re-scope ruling 2026-12-04). Skip this subtask. T010 uses project, model and expected instance as harness inputs.

### Subtask T010: Share and prove the provider sequence (FR-003, FR-004, FR-006, NFR-001)

- Implement one provider-parametrised helper in `hosted_create_test.go`. Accept the paired suite and the disposable project, actual model and expected provider instance as harness inputs. Select the provider and fail closed before launch if the selected instance is ambiguous or differs from the expected instance. Ensure the launch uses the checked instance, model and project.
- Create one thread from one owned attempt per row. Run exact Lookup for the created thread and verify its identity, zero messages and zero runs. Shape-check each reply against the shape established by the corresponding result and projection from the double. Compare structure and relevant values using each run's own identity. Keep raw replies private.
- Retry that row's own attempt with only the payload changed and the pre-write tripwire armed. Require `retry_key_reused` with zero trips and reuse the reservation.
- Add `TestHostedProviderSequence` running the same helper WP04 calls, using the 4d T3 double/managed fixture for both `claude_code` and `codex`. Check one launch and one thread per provider and zero additional launch writes during its changed-payload retry. Exercise T011's offline positive control and T012's boundedness checks in this focused test.

### Subtask T011: Add and positively test the no-write tripwire (FR-006, NFR-002, C-003)

- In `internal/hostedtransport/rpc.go`, add the tagged hook immediately before the sole launch `conn.Write`. An armed trip prevents the write and reports symbolically with `MayHaveWritten` false.
- Use the same hook for the changed-payload check and its offline positive control. Drive a legitimate launch up to the armed hook in the control. Require a recorded trip, zero launch writes seen by the double and no secret output. For the changed-payload check require zero trips and corroborate zero extra writes offline.

### Subtask T012: Bound the whole run (FR-008, NFR-003)

- Supply whole-run `signal.NotifyContext` for INT, TERM, HUP and QUIT and an internal deadline within the 15-minute finish-or-fail budget. Reserve time for teardown verification on a fresh bounded context after cancellation. The driver's outer `-test.timeout` is about 25 minutes.
- Bound each prompt, read and child wait. Keep one Wait owner per child and reap every started child after success or failure. Verify this offline. WP04 arms teardown before Kent is asked to issue the grant.

### Subtask T013: Commit barrier

**Status:** moved to Slice 4e.2 (lead re-scope ruling 2026-12-04). Skip this subtask. Slice 4e.2 also owns the journal-first created-thread ledger previously in T012.

### Subtask T014: Offline barrier rehearsal

**Status:** moved to Slice 4e.2 (lead re-scope ruling 2026-12-04). Skip this subtask. This includes delayed visibility and late commit.

## Definition of Done

- Both offline provider rows pass the shared select, create, exact Lookup, shape and changed-payload sequence. The tagged tripwire is reached by its positive control and sees zero trips on refusal.
- The lifecycle bounds the run, reserves teardown time and reaps every child. WP04 can call the sequence once per provider after Kent's single pairing.
- Slice 4d managed coverage remains green for both providers on Linux and macOS. The ordinary tagged command stays closed.

## Acceptance commands

Run from the repository root. In the new focused acceptance checks, only `TestHostedProviderSequence` uses the 4d managed fixture and requires absolute product and candidate paths. Supply both with the same untagged real-time build. Use synthetic inputs. The driver live invocation does not use this offline fixture handoff.

```bash
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
work4e="$(mktemp -d)"
go build -mod=readonly -o "$work4e/agent-bus" ./cmd/agent-bus
AGENT_BUS_4D_PRODUCT_BIN="$work4e/agent-bus" AGENT_BUS_4D_CANDIDATE_BIN="$work4e/agent-bus" \
  go test -mod=readonly -count=1 -tags hostedintegration ./cmd/agent-bus -run '^TestHostedProviderSequence$'
go test -mod=readonly -count=1 -tags hostedintegration ./internal/cli ./internal/install ./internal/hostedtransport/...
go test -mod=readonly -count=1 ./internal/buildgate -run '^TestHostedIntegrationIsolation$'
```

For the existing 4d regression run, use the `vectors-slice4` recipe on Linux and macOS. The managed runner supplies its logical-time `--bin` as `AGENT_BUS_4D_CANDIDATE_BIN` to its subprocess. For a local replay, use the pinned format-2 and 4b format-3 executables from the existing CI recipe as `format2_bin` and `format3_bin`.

```bash
go build -mod=readonly -tags contractclock -o "$work4e/agent-bus-clock" ./cmd/agent-bus
go test -mod=readonly -c -tags hostedintegration,contractclock -o "$work4e/hosted-managed.test" ./cmd/agent-bus
AGENT_BUS_4C_BASE_BIN="$format3_bin" AGENT_BUS_4D_PRODUCT_BIN="$work4e/agent-bus" \
  AGENT_BUS_4D_TEST_BIN="$work4e/hosted-managed.test" \
  go run -mod=readonly ./internal/buildgate/vectorgate --logical-time \
  --bin "$work4e/agent-bus-clock" --secondary-bin "$format2_bin" --select all-ci \
  --require-zero-gaps --require-zero-exclusions --trace-steps docs/design/slice-4-contracts
```

Expect 71 passes per OS (142 across Linux and macOS), zero product failures, zero harness gaps, zero OS exclusions and no skips. Check that all five managed hosted vectors ran.

## Size

Expected WP03 test/support additions are **100–150 lines**, plus about six product lines for the pre-write hook. Mission caps (NFR-002) are **10 product, 650 test/support and 660 Go lines overall**. Share 4d helpers, compress and measure before commit. If WP03 still exceeds 150 test/support lines after compression, the driver brings the numbers to the lead.

## Risks

- Verify the launch uses the checked provider instance. Preflight alone can miss a changed selection at launch.
- A deduplicated write can leave the same thread count. Require the offline positive control and zero-trip retry.
- Cancellation can leave children or skip teardown verification. Check the absolute deadline ordering and single Wait ownership.

## Reviewer Guidance

Trace both providers through the same helper and the same-attempt retry to the sole pre-write hook. Inspect offline shape checks, the positive control, unchanged 4d managed behavior and the deadline and child ownership.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts are on `kitty/mission-slice-4e1-live-harness-01M90B4B`, consolidating into `feat/slice-4e1-live-harness` for one PR to `main`. Execution worktrees are allocated per computed lane from `lanes.json`. Use the computed lane and let the workflow select the base.

Implementation command:

```bash
spec-kitty agent action implement WP03 --agent <name> --mission slice-4e1-live-harness-01M90B4B
```
