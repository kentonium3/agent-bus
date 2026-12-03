---
work_package_id: WP04
title: Install and endpoint
dependencies: []
requirement_refs:
- FR-007
- FR-008
- FR-009
- FR-010
- NFR-001
- NFR-002
- C-001
- C-002
- C-003
- C-004
- SC-001
- SC-002
planning_base_branch: feat/tierb-cleanup
merge_target_branch: feat/tierb-cleanup
branch_strategy: Planning artifacts for this mission were generated on feat/tierb-cleanup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/tierb-cleanup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-tierb-cleanup-01M8X2XK
base_commit: 5174ecbc14a7ca4dedf51601ee7d76ea9d640250
created_at: '2026-12-03T05:06:45.136094+00:00'
subtasks:
- T013
- T014
- T015
- T016
- T017
- T018
- T019
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/contract/endpoint.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/handlers.go
- internal/install/apply.go
- internal/install/rollback.go
- internal/install/rollback_cmd.go
- internal/install/status.go
- internal/install/verify.go
- internal/install/remove.go
- internal/install/repair.go
- internal/install/release.go
- internal/install/records.go
- internal/install/rollback_store.go
- internal/install/controller.go
- internal/install/register_test.go
- internal/install/apply_test.go
- internal/install/release_test.go
- internal/install/records_test.go
- internal/install/rollback_store_test.go
- internal/install/rollback_cmd_test.go
- internal/install/controller_test.go
- internal/api/endpoint.go
- internal/api/endpoint_test.go
- internal/cli/connect.go
- internal/cli/connect_test.go
- internal/contract/endpoint.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: Install and endpoint

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

The mission artifacts are `kitty-specs/tierb-cleanup-01M8X2XK/plan.md`, `spec.md`, `research.md`, `data-model.md` and `quickstart.md`. This prompt carries the checks and implementation steps for one run.

## Standing rules (binding for this WP)

- Use Go 1.27.4 for all Go commands. Run `GOTOOLCHAIN=go1.27.4 gofmt -l .` and require empty output before pushing.
- Never print the process environment in commands, tests, logs or CI. Check only for the presence of an individual variable when needed. Treat service-manager environment output as secret.
- Use repo-qualified issue references in commit text, such as `kentonium3/agent-bus#92`. Bare issue numbers are prohibited. Keep personal or machine details and secrets out of public artifacts.
- **C-001.** Exclude items 15 (release fixtures) and 16 (direct-child variants), the 6b publication merge, 4b seat cleanup, untiered change-name enforcement, service locks and owner-checked reads (kentonium3/agent-bus#98), and repair, prune and journal policy work (kentonium3/agent-bus#107). Reassess the 4b seat items separately after kentonium3/agent-bus#111 merges.
- **C-002.** Preserve wire and on-disk formats, schemas, existing vectors, freeze rows, permissions, gate rows and import edges. Add zero features. Edit only the literal `owned_files`. Contract changes belong exclusively to the owning WP. WP01 owns the shared record envelope in `internal/storage/families.go`, and WP04 owns the shared endpoint declaration in `internal/contract/endpoint.go`. No WP owns edits to frozen contract artifacts.
- **C-003.** Apply each item’s drop trigger. Record its evidence and reason in the delivery report and omit the risky refactor. If a refactor needs a higher size ceiling, trim it within scope or drop the item.
- **C-004.** Use isolated fixtures, temporary stores and fixture credentials. Use the existing opted-in CI setup for service-manager verification. Touch zero live machines.
- **Lean rule.** Keep work to the current slice and its seams. Block review for likely normal-use failures or risk of data loss, corruption, secret leakage or security failure. Rank findings likely, plausible or rare and give other findings a one-line disposition. Cap review at two rounds and send remaining blockers to the lead. Codex sol implements, Codex astra reviews, and astra high makes the final judgment.

## Objective

Remove dead install dispatch and consolidate release IDs, the store-written rollback decision and endpoint validation.

## Context

Start from the driver’s recorded pre-cleanup baseline after slice 4b (kentonium3/agent-bus#111) merges and main is integrated into the landing line. The planning source anchor was `5c62891e`. Recheck the named call sites on the integrated baseline shared by all five WPs.

**NFR-001 / SC-001.** The first subtask starts the characterization suite. Write all characterization cases (T013, T015, T016, T018) and save a green run of the full suite on the driver’s recorded baseline with unchanged production code before any production edit in this WP. Rerun the same tests and fixtures after the edits. Existing tests and vectors keep their original expectations and results.

**NFR-002 / SC-002.** Deliver component line counts and the evidence for each retained or dropped item. The integrated production delta must be at most −1. Measure harness changes separately.

**Priority:** P1 for behavior parity and P2 for measured delivery.

**Depends on:** None.

**Owned files:** The frontmatter is exhaustive. WP04 owns the shared endpoint declaration in `internal/contract/endpoint.go`, the combined edits to `internal/install/apply.go` and `internal/install/rollback_cmd.go`, and the shared install tests. Read the prune predicate and runner expectation as independent oracles.

### Subtask T013: Characterization suite — install dispatch, approval and apply compensation

**Purpose:** Pin item 11 (FR-007) on the original production behavior.

**Files:** `internal/install/register_test.go` and `internal/install/apply_test.go`.

**Steps**

1. Use the CLI handler table with temp roots for apply, status, verify and rollback and assert their actual results/refusals.
2. Add `TestInstallLifecycleApprovalAndHelp` in `internal/install/register_test.go` for the approval and help-command assertions. Preserve all assertions in `TestInstallLifecycleHandlers`. Pin automatic compensation/resume via the existing apply fixtures.

Invoke the returned CLI handlers with temporary roots. For remove and repair verify the call-time seam by swapping it after obtaining the table.

**Validation:** Run the package acceptance command below on original production code. Save the green output for FR-007 before changing production. Resolve or report any baseline discrepancy before proceeding with the refactor.

### Subtask T015: Characterize release-ID derivation

**Purpose:** Pin item 21 (FR-008) on the original production behavior. Complete the implementation portion of T015 after the full baseline suite passes.

**Files:** `internal/install/release_test.go`, `internal/install/apply_test.go` and `internal/install/records_test.go`.

**Steps**

1. Pin ordinary and prerelease IDs against literal expected strings, valid plan and record matches, mismatches and short/invalid digests, and verify those generated IDs still pass the independent prune predicate with invalid suffix controls.

Use literal ID expectations including a prerelease. Retain independent prune acceptance and the runner’s independent expectation.

**Validation:** Run the package acceptance command below on original production code. Save the green output for FR-008 before changing production. Resolve or report any baseline discrepancy before proceeding with the refactor.

### Subtask T016: Characterize store-written refusal data and journal closure

**Purpose:** Pin item 22 (FR-009) on the original production behavior.

**Files:** `internal/install/rollback_store_test.go` and `internal/install/rollback_cmd_test.go`.

**Steps**

1. Pin early refusal without journal creation, a terminal store-write refusal with journal closure and correct effects, the unmanaged requested reason-only response versus managed controller data, and store and pointer stability for each refusal point.

Test both an early refusal that creates no journal and a terminal refusal that closes the journal. Assert public payload differences and persisted pointer/store stability.

**Validation:** Run the package acceptance command below on original production code. Save the green output for FR-009 before changing production. Resolve or report any baseline discrepancy before proceeding with the refactor.

### Subtask T018: Characterize endpoint decoding and output by caller

**Purpose:** Pin item 13 (FR-010) on the original production behavior.

**Files:** `internal/api/endpoint_test.go`, `internal/cli/connect_test.go` and `internal/install/controller_test.go`.

**Steps**

1. Assert unsupported version, missing/extra/duplicate/case-folded fields, origin/listen/path validation and precedence, which fields each reader converts, scoped root hashes without path disclosure, install’s `unsafe_location` versus `state_conflict`, and writer byte/order parity.
2. Use an owner-only `endpoint.json` with an unsupported version and otherwise valid inputs for each path.
3. Assert live status returns `busy` with reason `status_unreadable` and a one-second retry, while registration and restore return `state_conflict`.

Keep the fixtures owner-only and vary input shape independently from trust-root, certificate and key conversion. Assert exact destination and byte ordering for writers.

**Validation:** Run the package acceptance command below on original production code. Save the green output for FR-010 before changing production. Resolve or report any baseline discrepancy before proceeding with the refactor.

## Production edits

Begin these steps after the full characterization suite passes on unchanged baseline production code.

### Subtask T014: Remove unreachable install dispatch defaults

**Purpose:** Deliver item 11 (FR-007) after T013 passes. Plan estimate is −31 production lines · low.

**Steps**

1. In `internal/install/handlers.go`, bind apply, status, verify and requested rollback directly to `applyRelease`, `installStatus`, `verifyInstall` and `rollbackRelease`.
2. Initialize the call-time remove/repair variables directly to a named `removeInstall` in `internal/install/remove.go` (existing closure body) and `repairInstall`.
3. Remove the dead `installNotBuilt` default and superseded init assignments.
4. Route the three `autoRollback` calls in `internal/install/apply.go` directly to `rollbackFailedApply` in `internal/install/rollback.go`.
5. Keep remove approval validation and the remove/repair test seam.

**Validation:** Rerun the package acceptance command with the same characterization and existing tests. Compare outcomes, state and diagnostics against the saved baseline.

**Drop trigger (C-003):** Drop if a build variant or supported seam relies on mutable dispatch beyond remove and repair.

### T015 continued — Consolidate release-ID derivation

**Purpose:** Deliver item 21 (FR-008). Plan estimate is +2 production lines · low.

**Steps**

1. Use `releaseID(version, manifestSHA256)` in `internal/install/release.go` for `trustedRelease.ID`, `(*applySession).validatePlan` and `recordedRelease.valid`.
2. Preserve the existing validation before slicing and the exact version plus 12 lowercase digest characters.
3. `pruneReleaseID` stays an independent predicate, as does the fixture expectation in `internal/contracttest/run/install.go`.

**Validation:** Rerun the package acceptance command with the same characterization and existing tests. Compare outcomes, state and diagnostics against the saved baseline.

**Drop trigger (C-003):** Drop if the paths rely on different digest preconditions or the work would alter prune or runner policy.

### Subtask T017: Reuse the store-written rollback decision

**Purpose:** Deliver item 22 (FR-009) after T016 passes. Plan estimate is +2 production lines · medium.

**Steps**

1. Own the code/reason pair in one read-only-by-convention `rollbackStoreWritten` terminal decision in `internal/install/rollback_store.go`.
2. `(*applySession).refuseStoreWrite` returns a fresh copy by pointer for the existing restore and pointer checks.
3. `rollbackRelease` supplies the value to `finish` when a case-b journal lacks migration evidence and uses the shared reason in its compatibility branch.
4. `rollbackForwardFix` builds its existing reason-only refusal from the same pair.
5. Keep the existing `undoUpdate`/automatic and requested finalizers, including closure and effects or controller data.

**Validation:** Rerun the package acceptance command with the same characterization and existing tests. Compare outcomes, state and diagnostics against the saved baseline.

**Drop trigger (C-003):** Drop if the shared decision requires merging finalizers, moving locks, or changing which branches close the journal or shape the refusal.

### Subtask T019: Consolidate the endpoint wire type and shape

**Purpose:** Deliver item 13 (FR-010) after T018 passes. Plan estimate is −17 production lines · medium.

**Steps**

1. Define `contract.EndpointFile` and `contract.EndpointFileShape` in new `internal/contract/endpoint.go`, with the existing wire order, version validation, field names and path rules.
2. API’s `readEndpointWithPath` aliases the wire type and uses the common shape, preserves decode refusal detail and converts only certificate/key.
3. CLI’s `readEndpointWithPath` decodes to the wire type with its existing `decodeMachine` reporting, converts only trust root and returns its existing client projection (without JSON tags).
4. Install’s local type and shape alias the owner, so `configureRoot`, `reconfigure`, `readLiveStatus`, `registerSuite` and `restore` all use it.
5. Preserve native-path conversion and exact configured destinations in reconfigure, configure’s marshaling and all existing owner-only reads and refusal mappings.

**Validation:** Rerun the package acceptance command with the same characterization and existing tests. Compare outcomes, state and diagnostics against the saved baseline.

**Drop trigger (C-003):** Drop if sharing widens accepted inputs, changes which paths are opened/converted or requires new dependencies or a gate adjustment.

## Exact vector ids

The plan names no new or individually selected IDs. Compare all existing vector IDs selected or excluded by the four baseline gates, including their classifications and exclusion reasons.

## Definition of Done

- Each retained item consolidates its rule or removes its dead code, with green before/after characterization using unchanged fixtures and existing expectations.
- Account for every dropped item with its evidence and reason, and hand off the applicable component or tooling measurements.
- Preserve the owned-file boundary and frozen contracts.
- Record completed subtasks with `spec-kitty agent tasks mark-status T013 T014 T015 T016 T017 T018 T019 --status done` at the workflow completion point.

## Acceptance commands

Run the package command from the module root with all characterization cases on the unchanged baseline before any production edit. Rerun it after each retained refactor. After edits, require empty formatting output.

```bash
export GOTOOLCHAIN=go1.27.4
go test -count=1 ./internal/install ./internal/api ./internal/cli ./internal/contract ./cmd/agent-bus
gofmt -l .
```

### Shared integration gate

The mission driver runs this gate on the integrated pre-cleanup baseline and after all five WPs. Supply the local baseline/final characterization evidence and the affected component counts for that comparison.

```bash
export GOTOOLCHAIN=go1.27.4
go test -count=1 ./...
go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate
```

Use the existing CI matrix and service-manager setup. Set `tierb_bin`, `tierb_format2_bin` and `tierb_pre6b_bin` to absolute temporary executable paths and use `.exe` on Windows. Build `tierb_bin` from the revision under test. Reuse the same binaries built at the CI `FORMAT2_PIN` and `PRE6B_PIN` on both revisions. At planning time these were `7e40c52ca0e811e298ecc13864478b6ed42851e0` and `70f03056b482ba30ddbc0edbf721338e241dd0e9` respectively.

```bash
go build -o "$tierb_bin" ./cmd/agent-bus
test -x "$tierb_bin"
test -x "$tierb_format2_bin"
test -x "$tierb_pre6b_bin"
export AGENT_BUS_FORMAT2_BIN="$tierb_format2_bin"
export AGENT_BUS_FORMAT3_BIN="$tierb_bin"
export AGENT_BUS_PRE6B_BIN="$tierb_pre6b_bin"
export AGENT_BUS_SERVICE_SMOKE=1
```

### Named CI rehearsals

Run each command on both revisions. Run the OI-56 selectors on Linux only and the service and mixed-version selectors in the existing GitHub Actions service-manager setup with `GITHUB_ACTIONS=true`.

```bash
go test -count=1 -v -run '^(TestRestoreRehearsals|TestMigrationRollbackRehearsal|TestCompactRehearsal)$' ./internal/e2e
go test -count=1 -v -run '^TestInstallRollbackRehearsal$' ./internal/e2e
# Linux only
go test -count=1 -v -run '^(TestOI56StrictReopen|TestOI56MigrationRehearsal)$' ./internal/e2e
go test -count=1 -v -run '^TestInstallApplyTiming$' ./internal/e2e
# Existing service-manager setup
go test -count=1 -v -run '^(TestServiceSmoke|TestInstallCompat)$' ./internal/e2e
```

Require named passes, including `TestInstallRollbackRehearsal/a`, `TestInstallRollbackRehearsal/b` and `TestInstallRollbackRehearsal/negative_b`. For macOS service smoke and compatibility only, accept named skips when both revisions also log the corresponding `capability_absent: gui_domain (<test name>)`. Require named passes when the GUI domain is available and flag any other skip or change.

On Windows, run the existing **Audit Windows install ACLs** step in `.github/workflows/ci.yml`, including its platform ACL checks. With the existing step’s variables and temporary paths, include both builds and verify the named pass on both revisions.

```bash
go build -o "$AGENT_BUS_ACL_PROVIDER_BIN" ./cmd/contract-test
go build -tags install_acl_rehearsal -o "$AGENT_BUS_ACL_INSTALLER_BIN" ./cmd/agent-bus
go test -count=1 -v -run '^TestInstallACLWindows$' ./internal/e2e
```

Require `--- PASS: TestInstallACLWindows (` in both logs.

### Four contract vector gates

```bash
go run ./internal/buildgate/vectorgate --bin "$tierb_bin" --secondary-bin "$tierb_format2_bin" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./internal/buildgate/vectorgate --bin "$tierb_bin" --secondary-bin "$tierb_format2_bin" --select all-ci --require-zero-gaps docs/design/slice-4a-contracts
go run ./internal/buildgate/vectorgate --bin "$tierb_bin" --secondary-bin "$tierb_format2_bin" --select all-ci --require-zero-gaps docs/design/slice-5-contracts

tierb_service_flags=()
if [[ "${RUNNER_OS:-}" == macOS ]]; then
  tierb_service_flags+=(--allow-capability=service-manager)
fi
go run ./internal/buildgate/vectorgate --bin "$tierb_bin" --secondary-bin "$tierb_format2_bin" --select all-ci --require-zero-gaps --require-opt-in "${tierb_service_flags[@]}" docs/design/slice-6-contracts
```

Run slice 6 with the existing CI service-manager setup and opt-in in `.github/workflows/ci.yml`. Its macOS allowance covers missing GUI domain only. Compare the exit status, vector IDs by classification, reasons, and counts per slice and OS. Require matching results and zero failures and harness gaps. Keep schemas, vectors, freeze rows and capability handling unchanged.

For each gate save stdout, stderr and exit status. Compare per-vector IDs, outcomes, declared exclusions and reasons, and counts across both revisions and each applicable OS. Require zero failures and harness gaps.

## Size

Record the before and after physical line count of every affected component and the after-minus-before delta. Use the existing size test, which counts non-test Go lines, comments, blanks and all platform implementations with its configured exclusions. Use the same convention to measure harness files under `internal/contracttest` and `internal/buildgate/vectorgate` separately. The mission total must remove at least one production line. Keep ceilings fixed and report any budget failures or ceilings with room to come down.

## Risks

A green suite can miss a behavior change when the assertion observes only success or sees state after rollback. Compare failure output and state at the actual boundary. Apply each drop trigger when its behavior cannot be retained safely.

## Reviewer Guidance

Trace approval at invocation, digest preconditions, each requested and automatic journal finalizer, and caller-specific path conversions and endpoint error precedence.

Check green characterization on the original code, unchanged expectations, retained/dropped disposition, and applicable size and parity evidence.

## Review notes

Record later findings and their disposition here when called for by the workflow.

## Branch strategy

Planning artifacts are on `kitty/mission-tierb-cleanup-01M8X2XK`. Completed changes consolidate into `feat/tierb-cleanup`, which lands through one PR. Finalization computes execution lanes from the manifest. Use the assigned lane workspace and the driver’s shared baseline.

Implementation command:

```bash
spec-kitty agent action implement WP04 --agent <name> --mission tierb-cleanup-01M8X2XK
```
