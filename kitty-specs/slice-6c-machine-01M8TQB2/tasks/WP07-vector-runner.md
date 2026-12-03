---
work_package_id: WP07
title: Vector runner
dependencies:
- WP01
requirement_refs:
- NFR-001
- NFR-002
- SC-001
- SC-002
- SC-003
- SC-004
- SC-005
- C-003
- C-004
- C-005
planning_base_branch: feat/slice-6c-machine
merge_target_branch: feat/slice-6c-machine
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6c-machine. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6c-machine unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6c-machine-01M8TQB2
base_commit: 3cda8ab6cb3a215639750ef20b069e8d304d6c6e
created_at: '2026-12-02T09:10:18.618172+00:00'
subtasks:
- T028
- T029
- T030
- T031
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/slice6c.go
- internal/contracttest/run/slice6c_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/install.go
- internal/contracttest/run/install_test.go
- internal/contracttest/run/service.go
- internal/contracttest/run/service_test.go
- internal/contracttest/run/registry.go
- internal/contracttest/run/registry_test.go
- internal/contracttest/run/slice6c.go
- internal/contracttest/run/slice6c_test.go
- internal/contracttest/releasefixture/stall/main.go
- internal/contracttest/releasefixture/wrapper/main.go
- internal/contracttest/validate/slice6_vars_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP07: Vector runner

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package’s `task_type` and `authoritative_surface`.

---

## Read first

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md),
[data-model.md](../data-model.md) and [quickstart.md](../quickstart.md).
The lead’s 07:08Z rulings and approved CR-1 govern the reuse, removal and repair details.
The implementation steps below include the requirements and evidence for this package.

## Standing rules (binding for this WP)

- Set `GOTOOLCHAIN=go1.27.4` for every Go command.
- Run `gofmt -w` on every edited Go file. Require empty output from `gofmt -l .` before push.
- Never print the process environment in a command, test, log or CI output. Inspect only the
  named variable needed and avoid echoing its value. Treat raw manager output as sensitive.
- Use repo-qualified issue references in commit text, for example `kentonium3/agent-bus#21`.
  Never use a bare `#N` reference.
- Use temporary roots and the existing test-only unit prefix and allocation marker. Keep
  native manager activity in the existing guarded CI harness. Wait for background jobs by PID.
- Make contract changes only in the owning WP. WP01 owns the shared contract files, frozen
  vector IDs and the D60/D61 freeze rows and pins. WP03 owns shared journal types and writer.
  WP08 appends and pins the measured D62 row under the serialized exception in T035.
- C-004 lean rule. Implement the smallest complete behavior for normal use, security,
  secret protection and data preservation. Use a documented limit, clear refusal or follow-up
  for rare corners. Reuse the existing install package and production dependencies.
- Keep endpoint move deferred to slice 7. G5 covers unreadable closed history and PM-9 only.
- Apply the binding two-round review cap and record the relaxed cross-vendor rule in PR bodies.

## Objective

Extend the existing contract runner so Slice 6c vectors exercise the real agent-bus binary.

## Context

WP01 fixes vector and argument schemas. Develop the test-only runner alongside production WPs,
exercising each seam as it lands. WP08 owns final CI.

**Dependencies**: WP01
**Requirement refs**: NFR-001, NFR-002, SC-001, SC-002, SC-003, SC-004, SC-005, C-003, C-004, C-005

**Owned files** (literal repo-relative paths)

- `internal/contracttest/run/install.go`
- `internal/contracttest/run/install_test.go`
- `internal/contracttest/run/service.go`
- `internal/contracttest/run/service_test.go`
- `internal/contracttest/run/registry.go`
- `internal/contracttest/run/registry_test.go`
- `internal/contracttest/run/slice6c.go`
- `internal/contracttest/run/slice6c_test.go`
- `internal/contracttest/releasefixture/stall/main.go`
- `internal/contracttest/releasefixture/wrapper/main.go`
- `internal/contracttest/validate/slice6_vars_test.go`

New paths are identified by `create_intent` above. Keep this package’s changes inside the
owned paths and route cross-package findings to the file owner.

### Subtask T028: Bind typed harness inputs and named roots

NFR-001, NFR-002, C-003, C-005. Agree closed harness arguments with WP01. Reuse the registry, typed
expansion, existing release fixture builder, process helpers, per-vector workspace, and the allocation
marker and harness-injected prefix from 6b. Support several named, distinct canonical suite roots in one
allocation, including one inactive managed unit and one none registration. Reject unknown args, missing
bindings, escaped roots, linked/reparsed paths and unallocated units. Keep service:ci-only guard and
teardown behavior. Real manager checks need the existing GitHub Actions opt-in and
AGENT_BUS_SERVICE_SMOKE=1.

Add runner tests for typed argument dispatch and validation tests for suite variable expansion. Return
useful labels for a rejected binding without dumping fixture or process data.

### Subtask T029: Extend install inspection and typed partial state fixtures

SC-001–005. Extend install_inspect with per-bus journal steps, target steps and path assertions,
including presence, absence, file hashes, pointer and journal state. Reuse verified workspace path
handling and existing inspect helpers. Validate before reading or writing. Fixture-only actions seed
recognized partial install records and paths under the allocation. They cannot stand in for actual
command behavior. Ensure typed in-root removal fixtures provide the exact approved inventories and
retained journal state needed by the two distinct replay forms.

Seed a unit already removed in scoped removal and approved partial whole removal with remaining provider
payload/history. Seed replaced file at identical path; use real CLI to verify stale and replay refusals
preserve it. Use existing install configure wake fixture path in I/providers/wake and a packaged skill
under I/providers/skills. Verify external provider outputs and bus-local files by inspection. For repair
seed pointer-linked and unrelated old closes, open dependency pins, install-root and credential store
corrections and an unsafe path after a safe correction. For recovery seed unreadable verified-closed
history and a real open operation, plus damaged and intact previous fixtures. Run the real recovery
command issued by the damaged fixture.

### Subtask T030: Exercise the real binary interruption and mixed-format directions

FR-005 evidence, SC-001, SC-005. Extend the test release stall wrapper and existing run_until_marker to
stop the real installer at the machine binary probe after owned stops. Maintain proof of helper identity
and marker ordering. Terminate and wait by PID using the harness primitives, then execute the command
from ordinary install status. Add tests for marker and path validation and deterministic cleanup.

Use the existing pinned format-2 secondary in both directions. Format-2 to format-3 previews migrate.
Format-3 to format-2 chooses a verified compatible snapshot using an eligible release version. Apply the
distinct pinned binary and run the restore preview emitted by the plan, comparing bus data before and
after apply. Exercise the lower-release-version control with its compatible snapshot still present and
assert refusal during plan. A schema-valid guessed preview is insufficient evidence.

### Subtask T031: Run each exact vector batch through the CLI

Keep WP01 as the schema and vector owner. Deliver runnable evidence for each vector when its product
seam is integrated. Keep existing runner controls green. Exercise machine and registration behavior,
foreign and stale refusals, interrupted removal and update, permissions and retention and forward
recovery. Directly run all new IDs plus D61 and its four scoped regression controls listed in this
section. Use the local gate early after the first wiring with the pinned secondary and require zero
harness gaps.

`[real]` uses `AGENT_BUS_SERVICE_SMOKE=1`, the allocation marker and the existing `service:ci-only`
annotations on dependent steps. All other cases run locally on all three OSes. Windows ACL coverage is a
direct CI test rather than a host-specific JSON fixture.

**`vectors/install-register.json`**

`in6c-register-none` (durable record, replay, next preview and intact data); `in6c-register-promote`
[real] (none → managed, register replay preserves managed ownership).

**`vectors/install-machine.json`**

`in6c-machine-three-suites` [real] (two running owned and one none; add an inactive managed unit in the
fixture, keep it inactive and assert no start journal entry for its root; one switch and two fresh ready
runs); `in6c-machine-store-actions` (format-2 → format-3 migration preview; format-3 → format-2 with an
eligible release version and a compatible snapshot, apply and run the emitted restore preview; a
lower-version control with the compatible snapshot refuses during plan; apply performs neither store
operation); `in6c-machine-foreign` (direct controller, both plan and apply recheck refuse, no writes);
`in6c-machine-stale` (changed registry); `in6c-machine-resume` [real] (interrupt at the post-stop binary
probe, use status command); `in6c-machine-unready` [real] (first readiness unconfirmed, continue
finalizing, release stays applied).

**`vectors/install-service.json`**

`in-apply-binary-unit-active` [real], D61 step 7 machine preview and step 8 ready machine result. Regression controls `in-plan-live`,
`in-apply-service-restart`, `in-apply-service-stale-store`, `in-rollback-service-restart` [real].

**`vectors/install-remove.json`**

`in6c-remove-suite-resume` [real] (unit effect, status, original command, other suites and data intact);
`in6c-remove-install-rerun` (approved rerun against partial in-root state removes the remaining provider
assets, pointer, releases and journals, then the lock and root; repeat against an absent root and verify
`unchanged`, intact bus data and zero install residue; WP05 Go fault tests exercise fresh approval after
journal deletion); `in6c-remove-stale` (replace a provider file at the same path and show the
replacement survives both a fresh apply with stale approval and partial replay); `in6c-remove-overlap`
(protected data beneath deletion target); `in6c-remove-foreign` (manual controller and no deletion).

**`vectors/install-repair.json`**

`in6c-repair-prune` (install root and credential store roles, with an outside release source fixture
left untouched; age the apply journal named by `install-pointer.json.operation_id` past 20 newer closes
while `previous` exists; prune an unrelated older journal, preserve open dependencies, finish the open
scoped removal without changing the pointer, then preview and run requested rollback);
`in6c-repair-unsafe` (repair the first path, refuse on the next, report the first change and verify
pruning has yet to begin).

**`vectors/install-recovery.json`**

`in6c-status-closed-unreadable` (confirmed closed history and open command);
`in6c-apply-damaged-previous` (valid refusal, terminal journal, actually apply a separately pinned
forward release); `in6c-apply-intact-previous` (same failed check, verified compensation).


A red contract-first expectation for a seam that has yet to land is recorded for mission integration. Do
not mock, silence or bypass an unresolved runtime failure. Hand verified results to WP08 for the final
three-OS gate.

## Exact vector ids

- `in6c-register-none`
- `in6c-register-promote`
- `in6c-machine-three-suites`
- `in6c-machine-store-actions`
- `in6c-machine-foreign`
- `in6c-machine-stale`
- `in6c-machine-resume`
- `in6c-machine-unready`
- `in-apply-binary-unit-active`
- `in-plan-live`
- `in-apply-service-restart`
- `in-apply-service-stale-store`
- `in-rollback-service-restart`
- `in6c-remove-suite-resume`
- `in6c-remove-install-rerun`
- `in6c-remove-stale`
- `in6c-remove-overlap`
- `in6c-remove-foreign`
- `in6c-repair-prune`
- `in6c-repair-unsafe`
- `in6c-status-closed-unreadable`
- `in6c-apply-damaged-previous`
- `in6c-apply-intact-previous`

## Definition of Done

The real CLI yields the exact expected results in each new vector and preserves D61/scoped regressions.
The early local gate has zero harness gaps.

Record evidence for each subtask through the workflow’s event-sourced completion action.
Include command results and any expected integration red by vector ID and failing surface.

## Acceptance commands

Run from the repository root in the package’s assigned lane.

```bash
export GOTOOLCHAIN=go1.27.4
go test ./internal/contracttest/run ./internal/contracttest/validate
gofmt -l .
```

Run these IDs in per-seam batches as owners land. Run the early local gate after the first real-binary
wiring.

Set BIN to the absolute executable path inside a temporary directory, with .exe on
Windows. For mixed-format cases set FORMAT2_BIN to the already built binary from the
existing CI secondary pin. The full direct batch is for a guarded real-manager
runner when it contains service:ci-only steps. Never simulate CI opt-in locally.

```bash
go build -o "$BIN" ./cmd/agent-bus
go run ./cmd/contract-test run --cli "$BIN" --secondary-bin "$FORMAT2_BIN" --only \
  in6c-register-none,in6c-register-promote,in6c-machine-three-suites,in6c-machine-store-actions,in6c-machine-foreign,in6c-machine-stale,in6c-machine-resume,in6c-machine-unready,in-apply-binary-unit-active,in-plan-live,in-apply-service-restart,in-apply-service-stale-store,in-rollback-service-restart,in6c-remove-suite-resume,in6c-remove-install-rerun,in6c-remove-stale,in6c-remove-overlap,in6c-remove-foreign,in6c-repair-prune,in6c-repair-unsafe,in6c-status-closed-unreadable,in6c-apply-damaged-previous,in6c-apply-intact-previous docs/design/slice-6-contracts
```

```bash
go run ./internal/buildgate/vectorgate --bin "$BIN" --secondary-bin "$FORMAT2_BIN" --select all-ci-local --require-zero-gaps docs/design/slice-6-contracts
```

## Size

4 subtasks. Plan estimate: 0 net production Go lines. Test-only tooling. Reuse existing harness and release fixtures.

## Risks

- Helper fixtures can make a test pass without product behavior. Route all normal operations through the real CLI and use fixture actions only to seed initial state.
- A skipped manager operation must be explicit. Keep the real-manager evidence in guarded CI.

## Reviewer Guidance

Review typed argument scope, symlink/reparse rejection, fixture-only code, real CLI invocation and exact
real-manager gates. Verify required scenarios are never accepted through stub results.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6c-machine-01M8TQB2`.
They consolidate into `feat/slice-6c-machine`, which lands on `main` by one PR.
Execution worktrees are allocated per computed lane from `lanes.json`. Use the lane
provided by the workflow and preserve its ancestry.

Implementation command:

```bash
spec-kitty agent action implement WP07 --agent <name> --mission slice-6c-machine-01M8TQB2
```
