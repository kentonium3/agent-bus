---
work_package_id: WP03
title: Domain decisions
dependencies: []
requirement_refs:
- FR-005
- FR-006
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
base_commit: 81ef11b6dc021c5a4ed9897f7d0dc16118d791ee
created_at: '2026-12-03T05:06:20.106715+00:00'
subtasks:
- T009
- T010
- T011
- T012
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/presence.go
- internal/membership/renew.go
- internal/membership/wake.go
- internal/membership/floor.go
- internal/membership/renew_test.go
- internal/membership/wake_test.go
- internal/membership/floor_test.go
- internal/messaging/reconcile.go
- internal/messaging/work.go
- internal/messaging/reconcile_test.go
- internal/messaging/work_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: Domain decisions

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

Share membership lease calculation and messaging retry rules while preserving each entry point’s decisions and writes.

## Context

Start from the driver’s recorded pre-cleanup baseline after slice 4b (kentonium3/agent-bus#111) merges and main is integrated into the landing line. The planning source anchor was `5c62891e`. Recheck the named call sites on the integrated baseline shared by all five WPs.

**NFR-001 / SC-001.** The first subtask starts the characterization suite. Write all characterization cases (T009, T011) and save a green run of the full suite on the driver’s recorded baseline with unchanged production code before any production edit in this WP. Rerun the same tests and fixtures after the edits. Existing tests and vectors keep their original expectations and results.

**NFR-002 / SC-002.** Deliver component line counts and the evidence for each retained or dropped item. The integrated production delta must be at most −1. Measure harness changes separately.

**Priority:** P1 for behavior parity and P2 for measured delivery.

**Depends on:** None.

**Owned files:** The frontmatter is exhaustive. Keep lease mutations and retry authorization with their existing callers.

### Subtask T009: Characterization suite — membership lease timing, indexes and metadata

**Purpose:** Pin item 17 (FR-005) on the original production behavior.

**Files:** `internal/membership/renew_test.go`, `internal/membership/wake_test.go` and `internal/membership/floor_test.go`.

**Steps**

1. Pin custom and fallback policy, fractional times around a millisecond across all four callers, old/new index entries, the equal and later existing restart floor, idle origin and read-renewal `last_change` with advancing revision, generation and update time.

Use fractional instants on both sides of a millisecond boundary. In the read-renewal case compare revision, generation, update time and last-change separately.

**Validation:** Run the package acceptance command below on original production code. Save the green output for FR-005 before changing production. Resolve or report any baseline discrepancy before proceeding with the refactor.

### Subtask T011: Characterize evidence interpretation in reconciliation, begin and finish

**Purpose:** Pin item 18 (FR-006) on the original production behavior.

**Files:** `internal/messaging/reconcile_test.go` and `internal/messaging/work_test.go`.

**Steps**

1. Table-test omitted, matching and differing keys, legacy empty stored key, required reference for idempotence, holder versus successor, begin versus completed/failed finish, recovered results, wrong kind, and malformed evidence at each entry point.
2. Assert the result code, transition and persisted evidence list in each case.
3. Use the same schema-valid evidence with a mismatched effect key for pending begin and paired leased and stalled holder cases.
4. Pending begin returns `ok` and ignores the evidence.
5. A repeated leased begin by the holder returns `unchanged` and ignores it.
6. A leased holder’s finish skips the retry-evidence check, returns `ok` and appends the raw evidence.
7. The same holder’s stalled begin and finish both return `state_conflict` without mutation.
8. For accepted stalled retries, assert the raw evidence append.

Assert code, transition and persisted evidence for each scenario. Preserve raw evidence bytes where the caller appends them.

**Validation:** Run the package acceptance command below on original production code. Save the green output for FR-006 before changing production. Resolve or report any baseline discrepancy before proceeding with the refactor.

## Production edits

Begin these steps after the full characterization suite passes on unchanged baseline production code.

### Subtask T010: Share lease-window calculation at existing lookup points

**Purpose:** Deliver item 17 (FR-005) after T009 passes. Plan estimate is about 6–10 net production lines removed · medium.

**Steps**

1. `(*Service).leaseWindow(tx, record, at)` in `internal/membership/presence.go` owns policy lookup, old deadline parsing and `at.Add(lease).Truncate(time.Millisecond)`.
2. Call it at the existing lookup point from `Activity`, `RenewRead`, `configureWake` and `RestartFloor`.
3. Keep restart’s strict increase check, the existing deadline-index and idle-cache sequencing, and the separate read save that retains `last_change`.

**Validation:** Rerun the package acceptance command with the same characterization and existing tests. Compare outcomes, state and diagnostics against the saved baseline.

**Drop trigger (C-003):** Drop if extracting calculation changes lookup or parse error precedence, attribution, deadline indexing or idle state.

### Subtask T012: Share retry-evidence rules while preserving caller decisions

**Purpose:** Deliver item 18 (FR-006) after T011 passes. Plan estimate is −11 production lines · medium.

**Steps**

1. `retryEvidence` and its `supportsRetry(effectKey)` method in `internal/messaging/reconcile.go` own the wire fields and shared evidence rules.
2. `Service.reconcile` decodes into it, checks the holder for `holder_no_effect` and retains its decode error.
3. `supportsWorkEvidence` in `internal/messaging/work.go` uses it for shared retry cases, retains its nonempty wrong-key guard and handles the outcome-specific finish rules.
4. Its begin and finish callers retain standing, holder, obligation and consumption checks.

**Validation:** Rerun the package acceptance command with the same characterization and existing tests. Compare outcomes, state and diagnostics against the saved baseline.

**Drop trigger (C-003):** Drop if sharing requires changing authorization, evidence visibility or outcome semantics.

## Exact vector ids

The plan names no new or individually selected IDs. Compare all existing vector IDs selected or excluded by the four baseline gates, including their classifications and exclusion reasons.

## Definition of Done

- Each retained item consolidates its rule or removes its dead code, with green before/after characterization using unchanged fixtures and existing expectations.
- Account for every dropped item with its evidence and reason, and hand off the applicable component or tooling measurements.
- Preserve the owned-file boundary and frozen contracts.
- Record completed subtasks with `spec-kitty agent tasks mark-status T009 T010 T011 T012 --status done` at the workflow completion point.

## Acceptance commands

Run the package command from the module root with all characterization cases on the unchanged baseline before any production edit. Rerun it after each retained refactor. After edits, require empty formatting output.

```bash
export GOTOOLCHAIN=go1.27.4
go test -count=1 ./internal/membership ./internal/messaging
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

Compare deadline, index and idle metadata per entry point. Trace the same mismatched effect key through pending and leased begin, leased finish and the two stalled paths.

Check green characterization on the original code, unchanged expectations, retained/dropped disposition, and applicable size and parity evidence.

## Review notes

Record later findings and their disposition here when called for by the workflow.

## Branch strategy

Planning artifacts are on `kitty/mission-tierb-cleanup-01M8X2XK`. Completed changes consolidate into `feat/tierb-cleanup`, which lands through one PR. Finalization computes execution lanes from the manifest. Use the assigned lane workspace and the driver’s shared baseline.

Implementation command:

```bash
spec-kitty agent action implement WP03 --agent <name> --mission tierb-cleanup-01M8X2XK
```
