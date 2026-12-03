---
work_package_id: WP02
title: Suite switch and status
dependencies:
- WP01
requirement_refs:
- FR-003
- NFR-003
- C-002
- C-004
planning_base_branch: feat/slice-4c-hosted
merge_target_branch: feat/slice-4c-hosted
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4c-hosted. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4c-hosted unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4c-hosted-01M8XF22
base_commit: 05c80795a3b7d3ab0216c1a84c901e55a55c40f5
created_at: '2026-12-03T10:37:13.045304+00:00'
subtasks:
- T007
- T008
- T009
- T010
- T011
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/install/hosted_feature.go
- internal/install/hosted_feature_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/controller.go
- internal/install/controller_test.go
- internal/install/hosted_feature.go
- internal/install/hosted_feature_test.go
- internal/status/api.go
- internal/status/controller.go
- internal/status/controller_test.go
- internal/status/counters.go
- internal/status/counters_test.go
- internal/status/types.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Suite switch and status

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Read the mission's `plan.md`, `spec.md`, `data-model.md` and `quickstart.md`. The 08:50Z lead ruling governs retained scope. WP01's D69–D70 contract cut and port definitions are the interface for this work.

## Standing rules (binding for this WP)

- **Lean rule.** Working code first, sized for normal use, data loss and security. Use one protected record, one stable lock and the existing atomic publisher. Keep bbolt format 3 and omit switch journaling and partial-switch recovery machinery.
- **Offline fixtures only.** Use a local cached Go toolchain, temporary suites and doubles. Never contact a live T3 service or provider account or modify a service.
- **Never print the process environment.** Do not dump it in commands, tests, logs or CI output. Keep paths, credential data and raw I/O errors out of public output.
- Run `gofmt -l .` before push. Format owned Go files and verify empty output. In commit text cite only qualified issue references, for example `kentonium3/agent-bus#118`. Never use a bare `#N`.
- Stay within `owned_files`. Contract changes belong solely to the owning WP. WP01 owns the catalogue, schemas, embedded wake envelope, freeze pins and shared fixtures. WP03 owns API/membership and the launch policy; WP04 owns CLI grammar, binary composition and Go gate ceilings. Raise a mismatch with the owner.
- Record completion through the task runtime. Use the first measured size from the existing gate before any proposed change to ceilings, and report the touched components and total in the handoff.

## Objective

Implement the provisioned suite's hosted setting, owner-protected read and atomic switch. Supply the shared admission fence and project setting, source and health into existing controller status. An enabled setting authorizes prerequisite checking under the closed launch policy (FR-003, C-002, C-004).

## Context

- **Install owns the record and the lock.** Use the existing `controller.configure` handler and the verified physical suite root and endpoint tuple. WP04 parses options and composes concrete dependencies at the binary boundary.
- **Membership owns seat state.** Accept a single scoped, unfiltered membership snapshot through the WP01 port, supplied by WP03 via the existing `seatMenu`/`scanSeats` path and wired by WP04. Keep existing import directions and avoid reading membership buckets directly or regathering a list through per-seat requests.
- **Status reads the projection.** Reuse the same owner-protected read through the status consumer port with WP03/WP04 wiring. Status receives only the three display fields. Admission receives the needed private target via its port and owns the lifetime of the shared lock it acquires.
- **Scope.** WP03 applies D70's disabled and unsafe handling at admission and holds the shared fence through the database boundary. WP04 checks launch target safety under the approved launch UID. The suite owner reads the feature record; its bearer and feature-record file stay out of the child.

### Subtask T007: Read the protected suite record

**Purpose**: Make one verified read path serve configure, status and admission (FR-003, C-002, C-004).

**Steps**:

1. Use the provisioned, physical suite root. Verify existing ownership, root identity and suite endpoint tuple before trusting the feature record. Reuse platform verification and install's provisioning helpers. The hosted-setting path must neither bootstrap a suite nor silently normalize a linked suite into another one.
2. Read `<suite-root>/hosted-feature.json` as a bounded, owner-protected regular file. Check the pathname and expected kind, use `platform.OpenVerifiedOwner`, and verify descriptor permissions and identity. Reject a changed pathname target on reopen. Links, unsafe type or mode, wrong owner and mismatched path identity fail closed.
3. Decode strictly against D69's closed v1 shape. The required keys are `schema_version` (1), `hat`, `origin`, `enabled`, `program` and `home`. Bind hat and origin to the verified suite; accept only the contract's absolute path encodings for program and home. Keep the read bounded even when the file changes while open. A failed read, oversized body or invalid JSON/shape must never look like absence.
4. Preserve the distinctions used by consumers. True absence under a verified suite is default off. Unsafe locations are `unsafe`; file I/O failures on a verified location are `unreadable`; malformed content is `corrupt`. For a local configure failure expose `unsafe_location` with an existing symbolic role only, or `record_corrupt` for malformed content. Admission consumes the classification and maps it to D70 codes in WP03.

**Files**: `internal/install/hosted_feature.go`, `internal/install/hosted_feature_test.go`.

**Validation**: Add a table covering absent, valid on/off, tuple mismatch, truncation, over-limit, extra/missing/duplicate/wrong-type fields, version mismatch, relative paths, mode, link, wrong owner and inaccessible read. Use fixture-controlled permission or read failure where the runner cannot vary ownership or permissions. Test safe counterparts and assert refusals contain symbolic roles without private file names or contents.

### Subtask T008: Fence and publish the provisioned switch

**Purpose**: Implement the idempotent owner operation and the lock shared with fresh hosted admission (FR-003, C-002, C-004).

**Steps**:

1. Extend the existing install controller configure handler with the provisioned `controller configure --root ROOT --hosted-backend on|off` path. WP04 supplies grammar support for `--hosted-program` and `--hosted-home`, mutually exclusive with bootstrap `--hat`, `--origin` and `--listen`. Preserve the existing bootstrap path and its result.
2. Use one stable `<suite-root>/hosted-feature.lock` via `platform.LockWithin`. Configure uses exclusive acquisition across protected read, disable snapshot, decision and publication. Admission uses non-waiting shared acquisition and holds the fence through the closed-policy refusal decision. Status reads a complete committed record through the read port and never acquires the admission fence. Map lock contention through the existing `busy` convention and redact unsafe lock errors.
3. First enable requires both trusted absolute operands. On disable retain the stored program and home. With no record and no blockers, an off request is already satisfied and returns `unchanged` without creating a feature record. An identical requested state and paths returns `unchanged`; evaluate disable blockers before reporting success.
4. Publish only a complete record with the existing atomic replacement helper and mode 0600. Validate the supplied trusted suite/record and path inputs before publication; never execute the target when configuring. Release the lock on every exit. On success return `data.hosted_backend` with the D69 projection and `ok` for a committed change, or `unchanged` for a current setting.
5. After interruption before or after replacement, a rerun inspects the last complete record and converges. Preserve the existing suite files and other suites. The stable lock remains in place; there is no persisted switch stage.

**Files**: `internal/install/controller.go`, `internal/install/controller_test.go`, `internal/install/hosted_feature.go`, `internal/install/hosted_feature_test.go`.

**Validation**: Add tests for first enable, repeated on/off and bootstrap, current permissions and complete content after replacement, default-off no record, contention using real separate lock acquisitions, publication interruption on both sides, and rerun and release on error. Use a second temporary suite and read back its original state.

### Subtask T009: Block disable on coherent hosted work

**Purpose**: Prevent disable from succeeding while any hosted seat still has live or unresolved work (FR-003, C-002).

**Steps**:

1. Inside the exclusive fence, consume one coherent unfiltered seat menu snapshot. The snapshot includes both hosted pairs and provides the membership-authoritative facts to identify live hosted sessions, outstanding dispatches and unresolved reservations. Any such fact blocks disable. A hold or pause alone does not clear a live blocker.
2. Use the existing inspection failure `could_not_check` for a missing or failed snapshot. An authoritative empty snapshot gives permission to proceed. Never infer an empty snapshot from missing or partial data or issue a second per-seat read that can overtake the first.
3. Return `state_conflict` with D69's `data.choices` if blocked. Number choices in seat-ID order, with existing quoting rules. Provide executable scoped pause and seat-status inspection commands; label the following managed stop as deferred under the closed policy. Give each blocking seat guidance once even if it has more than one reason. Do not mutate seat state while giving guidance.
4. When the fixture clears the last blocker, rerun the same configure request under the fence. Preserve threads, rosters and deliveries. Confine switch writes to the feature record.

**Files**: `internal/install/hosted_feature.go`, `internal/install/hosted_feature_test.go`.

**Validation**: Test isolated live, outstanding-dispatch and unresolved-reservation blockers, reverse-ordered input, overlapping reasons, a paused yet live seat, terminal controls, failed snapshot with no publication and retry after a subsequent clean snapshot. Assert one snapshot per off request requiring the check, and no extra transition or effects while a blocker remains.

### Subtask T010: Publish status and close counter coverage

**Purpose**: Expose consistent D69 status without making a prerequisite check, and retain closed code handling (FR-003, C-004).

**Steps**:

1. Extend `StatusData` and the controller status read using the injected projection port. Default to `{setting:"off", source:"default", health:"ok"}` for a truly missing feature file. A usable file yields `on` or `off` with `source:"feature_record"` and `health:"ok"`. Degraded reads yield `setting:"unknown"`, `source:"feature_record"` and the exact health `unsafe`, `unreadable` or `corrupt`.
2. Use the same normalized projection for configure and the HTTP/CLI status contracts. Emit only setting, source and health; paths, identity proof, credentials and visibility/capability fields stay private. Running status must do no hosted preflight, startup or mutation. Preserve existing status records, response members and counter-flush semantics.
3. Add `codes.disabled` to the runtime counter allowlist, preserving closed names. WP04 T024 verifies log-code closure against the D69 log schema with the integrated status vector. The actual API logger allowlist update belongs to WP03 and the log schema belongs to WP01. Existing operation and rule enums suffice.

**Files**: `internal/status/api.go`, `internal/status/types.go`, `internal/status/controller.go`, `internal/status/controller_test.go`, `internal/status/counters.go`, `internal/status/counters_test.go`.

**Validation**: Test all status projection combinations, including the three degraded health values and exact serialized keys, and assert no path or credential leakage. Test accepted `codes.disabled` accumulation and strict reload, plus continued rejection of an unknown code.

### Subtask T011: Verify switch and status at the production entry points

**Purpose**: Prove switch and status behavior in the owned packages and hand off integration coverage (FR-003, NFR-003, C-002, C-004).

**Steps**:

1. Prove the install/status seams in owned package tests. Hand off the four WP01-owned vector IDs below to WP04 T024 for Linux and macOS integration.
2. Exercise both fence acquisition orders with the same stable lock. For admission-first, pause local target validation and verify disable cannot acquire the exclusive fence before the refusal decision. Retry disable after the shared fence releases. For disable-first, verify admission returns `busy` and retries as `disabled` after publication. Neither order creates a fresh reservation or pending start receipt.
3. Verify wrong ownership, unsafe modes and links, substituted executable or home, and distinct suite-owner and launch UIDs with safe controls. Assert no use of a rejected target. Target identity checks and no-effect evidence are supplied at the WP03/WP04 call sites.
4. Check default/on/off and degraded state and counter persistence in owned tests. Record net Go lines per touched component. WP04 T024 verifies both format-3 reopen directions, status parity, persisted counter/log evidence and unchanged deliveries.

**Files**: Owned install/status test files only. Consume shared vectors, production route wiring and fixture assets from their owners.

**Validation**: Run the owned package checks below. Retain their results and list the vector IDs for WP04 T024 in the handoff.

## Exact vector ids

- `hc-switch-disabled` exercises default and configured off guidance through CLI and raw authenticated HTTP for both pairs and modes. Re-enable reaches local target validation and the closed refusal before any child or T3 call.
- `hc-switch-refused` exercises both fence orders, live and outstanding/unresolved blockers, pause alone, interrupted publication and preservation of suites and existing data.
- `hc-switch-unsafe` checks unsafe configure and admission, owner/UID boundaries, safe controls, symbolic role and zero rejected-target use.
- `hc-status-reopen` checks status parity, closed code/log enums, degraded health and both format-3 reopen directions.

## Definition of Done

- The owner can rerun the provisioned switch safely. The durable setting is atomically replaced and belongs only to the selected suite.
- Owned tests verify the off setting and the status and counter contracts. WP04 T024 verifies D70’s `disabled` literals on the integrated path. Unresolved work prevents disable with deterministic, executable guidance and a deferred stop label.
- The feature record's unsafe and degraded paths fail closed. Status exposes exactly the required projection and keeps ordinary status behavior.
- Owned install/status tests and applicable import and module gates pass. WP04 T024 owns the four integrated vector passes. Report measured production line counts and component deltas at handoff. WP04 owns ceiling recalibration and the passing size gate.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status T007 T008 T009 T010 T011 --status done`.

## Acceptance commands

Use the pinned, locally supplied format-2 binary at `7e40c52` for `format2_bin`. The vector command is a reference for WP04 T024 after the production wiring is present.

Use the size test to measure against current ceilings. Record its exit status, per-component counts and deltas. Ceiling overages are allowed at handoff if measurement completes. Investigate any other measurement failure.

```bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
gofmt -l .
go test -count=1 ./internal/install ./internal/status
size_rc=0
go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate || size_rc=$?
printf 'Size measurement exit %s\n' "$size_rc"
```

WP04 T024 integration reference:

```bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
work4c="$(mktemp -d /tmp/agent-bus-4c.XXXXXX)"
bin4c="$work4c/agent-bus"
format2_bin='/absolute/path/to/agent-bus-format2-7e40c52'
export AGENT_BUS_4C_BASE_BIN='/absolute/path/to/agent-bus-4c-base-8a5cd96'
go build -o "$bin4c" ./cmd/agent-bus
run4c() {
  go run ./cmd/contract-test run --cli "$bin4c" --secondary-bin "$format2_bin" \
    --only "$1" docs/design/slice-4-contracts
}
run4c 'hc-switch-disabled,hc-switch-refused,hc-switch-unsafe,hc-status-reopen'
```

## Size

Plan estimate is about 190 net production Go lines across install and status (150–225). Count with the existing size gate and report the per-component delta and total. WP04 owns any measured, authorized recalibration.

## Risks

- A linked or replaced suite, lock or feature record must not redirect the owner into another suite. Verify descriptor identity and redact errors.
- A second snapshot or early lock release can hide a blocker. Confirm one coherent snapshot under exclusive ownership and one admission fence through the refusal decision.
- Defaulting a damaged record to off masks safety failures. Confirm absence and degraded states remain distinct.

## Reviewer Guidance

- Trace the owner checks and every exit that releases the stable lock, including effective no-op, failed snapshot and publication failure.
- Check configure, admission and status use the same protected feature record. Verify the three-field projection and code closure against WP01's D69/D70 freeze.
- Check owned lock tests and the retry after fence release. WP04 T024 reviews the assembled entry points. Review the live-only and dispatch/reservation-only cases individually and verify ordered choices, second-suite isolation and unchanged ordinary data.
- Confirm all writes are inside this WP's `owned_files` and the measured size stays aligned with the plan.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-4c-hosted-01M8XF22`. They consolidate into `feat/slice-4c-hosted`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Let the workflow select the lane and base.

Implementation command:

```bash
spec-kitty agent action implement WP02 --agent <name> --mission slice-4c-hosted-01M8XF22
```
