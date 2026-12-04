---
work_package_id: WP03
title: Owner-only pairing and restore
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-006
- FR-008
- FR-009
- NFR-001
- NFR-002
- C-001
- C-003
- C-004
- C-005
planning_base_branch: feat/slice-4d-hosted-transport
merge_target_branch: feat/slice-4d-hosted-transport
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4d-hosted-transport. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4d-hosted-transport unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4d-hosted-transport-01M8YJG8
base_commit: fe8076dca98a52faaa33ae5e0fc8aa43a5b1f86a
created_at: '2026-12-04T03:40:09.054895+00:00'
subtasks:
- T012
- T013
- T014
- T015
- T016
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/t3_pairing_integration.go
- internal/install/t3_pairing_integration_test.go
- internal/install/t3_pairing_secret.go
- internal/install/t3_pairing_restore_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/hosted_feature.go
- internal/install/t3_pairing_integration.go
- internal/install/t3_pairing_integration_test.go
- internal/install/t3_pairing_secret.go
- internal/install/restore.go
- internal/install/t3_pairing_restore_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: Owner-only pairing and restore

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Read the mission's [specification](../spec.md), [plan](../plan.md), [research](../research.md), [data model](../data-model.md) and [quickstart](../quickstart.md). Use WP01's D74 v1 suite pairing contract. WP03 runs on WP01 alone and can test the install boundary with synthetic exchange results and descriptor identities.

## Standing rules (binding for this WP)

- **Lean rule.** Implement only the plan's named behavior. Treat the line budget as a ceiling. Reuse existing owner-file, lock, snapshot and publication helpers. Avoid speculative abstraction. The WP02 double stays limited to the RPCs the mission uses, with JSON literals, one fault hook and one command-ID map. Keep WP03 independent of the double and add no fault framework.
- **Secret rule.** The pairing Bearer token is owner-only. Keep it and the bootstrap code out of output, stdout, stderr, logs, status, errors, the request log, runner evidence, vectors and snapshots. Keep private paths, endpoints and account data out of evidence. Assert token absence in tests, with a canary self-test of the collector/scanner before absence assertions (NFR-001, C-003).
- Never print the process environment. Avoid environment dumps in commands, tests, logs and CI. Use the staged module cache and a local toolchain. Work with temporary provisioned suites and synthetic material. The driver handles the live harness and Kent handles pairing and accounts in the live run (C-002).
- Run `gofmt` on all touched Go files before finishing and verify empty `gofmt -l .` output. Use `kentonium3/agent-bus#N` in commit text in place of bare `#N`.
- Contract and freeze-row changes belong only to WP01. WP01 runs `go test ./internal/contracttest/gates -run TestFreezeRows$ -update-freeze-rows` and `go test ./internal/contracttest/gates -run TestSlice4bContractPins$ -update-slice4b-pins`, then re-runs both without the update flags. Route any needed contract change to WP01. Stay within the six paths in `owned_files`.
- Keep the release policy closed with no new CLI command, route or runtime override. C-004 deferrals stay with 4e or their named follow-up. Codex implements, Sonnet reviews for at most two rounds, and the slice ends with a lean audit. Rank findings likely, plausible or rare. Apply likely findings and findings involving data loss or security (C-001, C-004, C-005).

## Objective

Make the tagged integration path able to publish and read one suite-local, environment-bound owner-only pairing record. Serialize pairing and restore against shared credential use. Restore removes a usable pairing durably before DB publication and still publishes the database and fresh operator credential when an already rejected entry cannot safely be removed (FR-002, FR-006, FR-008, FR-009, NFR-001).

## Context

- **Install owns the record and fence.** Keep tagged Linux/macOS read and publication in `t3_pairing_integration.go`. Keep the private record and the local invalidation needed by portable restore in `t3_pairing_secret.go` and `restore.go`. The default and `contractclock` graphs retain ordinary restore and exclude hosted transport.
- **WP02 owns the wire.** Its end of the seam validates the exchange response, bearer header form and lifetime, computes absolute expiry from the exchange start, and re-probes environment identity before credential use. WP03 owns verifying the absolute expiry and matching the bound environment on local publication and reads. Exercise the install boundary with synthetic values and an in-memory descriptor check so WP03 needs no WP02 import.
- **WP04 owns the coordinator.** It acquires attempt then launch locks. WP05's tagged command `TestMain` adapts `AcquireHostedFeature` and the pairing loader with two closures. WP04 holds the shared fence through load, validation, local publication and bounded I/O. The existing `install` → `cli` dependency remains the import direction.
- **WP05 owns integrated evidence.** It exercises real transport authentication, refusal, same-fixture closed controls and the complete credential scanner across all channels. WP03 verifies the local owner file, real snapshot and restore with focused tests.

## Detailed Subtasks

### Subtask T012: Read and validate the owner-only pairing record

**Purpose**: Serve credential data only to the tagged caller with the correct provisioned suite and environment (FR-002, FR-009, NFR-001).

**Steps**:

1. Verify the physical provisioned suite root and its owner, then read one suite-local, regular, owner-only file using `platform.OpenOwnerOnly` and the existing bounded, verified file pattern. Reject unsafe type, ownership, links, unsafe modes and pathname or descriptor identity changes. Keep file operands private.
2. Decode a closed v1 record. Require `schema_version` equal to `1`, nonempty `environment_id`, a nonempty opaque `access_token`, `scopes` equal to `['orchestration:read', 'orchestration:operate']` in canonical order, and `expires_at` in the shared UTC shape. Reject missing, extra or duplicate members and malformed values. Keep any token needed by restore classification private to the read.
3. Require `expires_at` to be in the future using UTC wall time, including on a fresh reopen while the bus clock is logical. Bind the record to the independently verified environment ID. Preserve the distinction between a genuinely absent or expired pairing (`re_pair_required`, fixed guidance “Re-pair with T3.”), mismatched environment (`state_conflict`), invalid record (`record_corrupt`) and unsafe location (`unsafe_location`). Return fixed symbols without raw errors or token data and agree on the CLI result mapping with WP04.
4. Supply the scoped bearer only through the private integration adapter while its caller holds the fence. Keep bootstrap codes out of disk writes. Put no T3 credential row or digest in the database and no bearer in attempts, D74, status, logs or request evidence.

**Files**: `internal/install/t3_pairing_integration.go`, `internal/install/t3_pairing_secret.go`, `internal/install/t3_pairing_integration_test.go`.

**Validation**: Verify valid read and fresh reopen, absence, expired and wall-clock boundary values, environment mismatch, invalid shape and grants, oversized and truncated content, unsafe ownership/mode and linked or substituted leaf. Assert inaccessible or invalid records never yield usable credentials. Use existing owner-check test patterns if the runner cannot change owner.

### Subtask T013: Fence and atomically publish pairing

**Purpose**: Prevent replacement or invalidation while a hosted create uses the credential (FR-002, FR-006, NFR-001).

**Steps**:

1. Reuse the stable hosted-feature fence and existing non-blocking shared acquisition in `AcquireHostedFeature`. Preserve its current semantics for all existing callers. Provide the exclusive helper for pairing and restore in the same lock domain. Pair only while the controller is stopped, acquiring the storage root lock before the exclusive feature fence. Dispatch uses the shared fence without taking the storage root lock.
2. Keep the stopped-suite root lock and exclusive feature fence across exchange, descriptor re-verification and publication. The tagged caller supplies WP02's validated exchange and descriptor checks through the integration boundary. Reject changed identity before replacement. Use synthetic caller-supplied checks for this WP's tests and leave network operations in the transport.
3. Validate the provisioned root, destination ownership and identity, canonical record shape and fresh wall-clock expiry. Publish the complete record with the strict durable 0600 atomic-write pattern and no partial credential state. On every exit release locks in reverse order. Keep the file private to the suite and preserve another suite's credential when updating the selected one.

**Files**: `internal/install/hosted_feature.go`, `internal/install/t3_pairing_integration.go`, `internal/install/t3_pairing_integration_test.go`.

**Validation**: Use real lock acquisitions to check both shared/exclusive contention orders, the stopped-suite storage lock, release on refusal and retry after release. For contention expect the existing `busy` and retry guidance, with no exchange or publication. Test complete 0600 publication, atomic replacement, environment-substitution refusal, second-suite isolation, and old-or-new complete data on a publication interruption.

### Subtask T014: Invalidate pairing at the restore publication boundary

**Purpose**: Prevent a usable pre-restore pairing from reaching post-restore authenticated I/O while preserving ordinary restore (FR-008, FR-009, NFR-001).

**Steps**:

1. Reuse the existing maintenance root lock acquired by `ControllerRestore`. If the pairing entry exists, take the exclusive hosted-feature fence before invalidation and hold it through restore publication. If the verified suite has no pairing entry, preserve the existing path. Contention must prevent mutation at the pairing/DB publication boundary while a reader holds the fence.
2. Keep confirmation, backup and candidate verification ahead of invalidation. Invalidate just before database publication. Use owner-checked, durable leaf removal of a usable record, including the directory sync. Preserve the existing database and operator-bearer publication ordering and restore checkpoint behavior. A failure that may leave a usable pairing fences publication.
3. If the loader already rejects the entry as corrupt or unsafe, attempt safe removal of the verified leaf without following it. If safe removal fails, emit an isolated symbolic pairing-step failure and continue database and fresh operator credential publication. The loader still rejects the remaining entry. Do not follow links, touch their targets, report paths or raw errors, or treat ambiguous I/O as proof that an entry is unusable.
4. Keep release restore portable and local. No T3 request is needed to invalidate the record. A restart after durable deletion requires fresh pairing even if the previous DB survived. The old session can remain valid on T3 for up to 30 days under the default lifetime. Operator revocation and re-pairing are handled in the driver-gated live run.

**Files**: `internal/install/hosted_feature.go`, `internal/install/t3_pairing_secret.go`, `internal/install/restore.go`, `internal/install/t3_pairing_restore_test.go`.

**Validation**: Exercise real restore with a valid pairing, safe removal of a rejected entry, a rejected entry whose leaf cannot safely be removed, and failure to invalidate a potentially usable pairing. Independently read back DB contents and the newly published operator credential in the two rejected-entry paths. Confirm the loader requires fresh pairing before authenticated I/O, the linked target remains untouched, and the failure output is symbolic.

### Subtask T015: Exercise restore interruptions and snapshot exclusion

**Purpose**: Demonstrate durable ordering and verify the pairing is outside real snapshot artifacts (FR-008, NFR-001, C-003).

**Steps**:

1. Reuse install's real snapshot/restore fixture and existing checkpoint pattern. With usable pairing in place, interrupt after backup but before invalidation and prove the earlier record is still usable. Interrupt at durable pairing invalidation and around DB publication. Verify the pairing remains unusable on reopen, even when the old DB survives. Confirm a subsequent restore finishes through the ordinary publication path.
2. With a generated test token in the owner file, take a real snapshot and read the actual database and manifest members. Require the snapshot to still verify and restore. Use a focused canary self-test for WP03's collectors before checking absence. Plant raw, JSON-escaped, URL-encoded and base64 values separately, with distinct representations, and require every plant to be found. Reset captures between plants. Use the same read/scan helper for the real absence assertions with a distinct generated bearer. Cover snapshot members and locally owned result, error and restore-log captures on success and refusal. Report only failing channel and case.
3. Keep the complete runner-wide scanner in WP05. Its `hc-hosted-pairing-restore` case exercises real successful authentication with a distinct test bearer, local refusal after restore, a fresh exchange and authentication after re-pair, and the full collector set, including stdout, stderr, logs, status, errors, request log, runner evidence, vectors and both snapshot members. Keep any request count or refusal assertion symbolic.

**Files**: `internal/install/t3_pairing_restore_test.go`, `internal/install/t3_pairing_integration_test.go`.

**Validation**: Check the old credential never reappears after durable invalidation. Require zero occurrences of the distinct bearer in collected output and artifacts before emitting any evidence. Do not print snapshot bytes or canary values in test failures.

### Subtask T016: Verify tagged and ordinary paths and hand off

**Purpose**: Prove the install work independently and make its boundaries usable by WP04 and WP05 (FR-006, FR-008, FR-009, NFR-002, C-005).

**Steps**:

1. Run the acceptance commands below with WP01 and this WP applied. Verify the tagged path can publish and read the record, and ordinary restore still passes its existing confirmation, backup, DB replacement and operator-rotation cases.
2. Hand off the shared fence and loader interfaces to WP04 and WP05. Describe the root and environment inputs, lock lifetime and symbolic refusal results. WP05 installs both closures in the tagged test executable and runs the logical-time managed vector against the real bus.
3. Report measured net install Go lines and test delta. WP05 sets affected ceilings from measured sizes plus about 3% and owns the final size gate.

## Exact vector ids

- `hc-hosted-pairing-restore` exercises real snapshot, restore, wrong environment, scanner self-tests, publication interruption, rejected-record recovery and fresh pairing. WP03 supplies the focused install proof. WP05 runs the managed vector.
- `hc-hosted-transport-pairing` consumes the read/publish boundary through the integrated pairing path. WP02 owns focused wire and expiry handling, and WP05 runs the managed vector.

## Definition of Done

- An owner-only v1 record is published atomically for the verified suite and environment. A fresh load enforces absolute UTC expiry, rejects unsafe/corrupt entries and redacts all refusals.
- The shared and exclusive callers use the same non-blocking hosted-feature fence. Existing hosted admission stays closed. Restore without a pairing file preserves its existing behavior.
- Real restore durably invalidates a usable pairing before DB publication and proceeds with DB and operator publication for an already rejected entry. Focused tests cover the safe and failed removal cases, both interruption boundaries and the actual snapshot members.
- Tagged and untagged install checks pass on the available Linux or macOS runner. Hand off symbolic evidence, touched-file and line counts, and the expected WP05 vector coverage. Record T012–T016 through the task runtime.

## Acceptance commands

```bash
set -euo pipefail
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
gofmt -w internal/install/hosted_feature.go internal/install/restore.go \
  internal/install/t3_pairing_integration.go internal/install/t3_pairing_integration_test.go \
  internal/install/t3_pairing_secret.go internal/install/t3_pairing_restore_test.go
test -z "$(gofmt -l internal/install/hosted_feature.go internal/install/restore.go \
  internal/install/t3_pairing_integration.go internal/install/t3_pairing_integration_test.go \
  internal/install/t3_pairing_secret.go internal/install/t3_pairing_restore_test.go)"
go test -mod=readonly -count=1 -tags hostedintegration ./internal/install -run '^(TestT3Pairing.*|TestRestore.*)$'
go test -mod=readonly -count=1 ./internal/install -run '^(TestRestore.*|TestT3Pairing.*)$'
```

The focused checks use wall-clock credential expiry and need only `hostedintegration` for the pairing publisher and loader. WP05 uses `hostedintegration,contractclock` for the offline test executable and `contractclock` for the real candidate, then runs `contract-test run --logical-time --only hc-hosted-pairing-restore` and the integrated `vectorgate --logical-time` per the quickstart. Those integrated results depend on WP02, WP04 and WP05.

## Size

The plan ceiling is **120 added product Go lines** and **20 added test Go lines** for install pairing and restore. Start from 8,007 non-test install lines under an 8,240 gate. The plan projects 8,127 lines and illustrates an adjusted gate at 8,371. Report the actual measured size and delta to WP05 (NFR-002).

## Risks

- Pairing and restore could overtake a credential reader if they acquire a different lock or release early. Trace the single stable fence and root-lock order.
- An unsafe leaf could redirect removal outside the suite. Preserve verified root identity and unlink only the fixed leaf when safe.
- Refusing restore for every rejected pairing could leave the database and operator unrotated. Conversely, continuing after a possibly usable record survives could expose an old credential. Test both outcomes through the real publication boundary.
- Using the simulated join clock for `expires_at` or logging raw errors can invalidate or leak a real pairing. Check fresh wall-clock reads and redacted refusals.

## Reviewer Guidance

- Verify provisioning, owner protection, strict shape, grants and UTC expiry at the actual installed read/write boundary, including independent reopen and a wrong environment control.
- Confirm ordinary restore remains independent of T3 I/O, while paired restore leaves no usable old credential. Trace live database and operator-bearer readback through unsafe/corrupt entry handling.
- Review the scanner positive controls for separately detectable encodings, actual snapshot member reads and symbolic failures. Verify no credentials enter status results or the logs owned by this WP.
- Compare changes with the six owned paths and size ceiling. Apply the specified Sonnet two-round review rule (C-005).

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-4d-hosted-transport-01M8YJG8`. They consolidate into `feat/slice-4d-hosted-transport`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Let the workflow select the lane and base.

Implementation command:

```bash
spec-kitty agent action implement WP03 --agent <name> --mission slice-4d-hosted-transport-01M8YJG8
```
