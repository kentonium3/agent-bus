---
work_package_id: WP08
title: Three-OS CI and Windows proof
dependencies:
- WP02
- WP03
- WP04
- WP05
- WP06
- WP07
requirement_refs:
- FR-014
- FR-015
- NFR-001
- NFR-002
- SC-006
- C-002
- C-003
- C-004
- C-006
planning_base_branch: feat/slice-6c-machine
merge_target_branch: feat/slice-6c-machine
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6c-machine. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6c-machine unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6c-machine-01M8TQB2
base_commit: 47d8eee340d5a84a3337abca1dd9197f7f347c55
created_at: '2026-12-02T11:55:40.137091+00:00'
subtasks:
- T032
- T033
- T034
- T035
history: []
agent_profile: implementer-ivan
authoritative_surface: .github/workflows/
create_intent:
- internal/e2e/install_acl_windows_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/buildgate/gates_test.go
- .github/workflows/ci.yml
- internal/e2e/install_acl_windows_test.go
- internal/platform/atomic_windows_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP08: Three-OS CI and Windows proof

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
- WP01 owns the shared contract files, frozen vector IDs, freeze table and pin. WP03 owns
  shared journal types and its writer. WP08's T035 is the sanctioned out-of-map exception for
  writing the measured D62 row and regenerating the freeze pin after WP01 and WP02–07 are integrated.
  Route other contract changes to the owning WP.
- C-004 lean rule. Implement the smallest complete behavior for normal use, security,
  secret protection and data preservation. Use a documented limit, clear refusal or follow-up
  for rare corners. Reuse the existing install package and production dependencies.
- Keep endpoint move deferred to slice 7. G5 covers unreadable closed history and PM-9 only.
- Apply the binding two-round review cap and record the relaxed cross-vendor rule in PR bodies.

## Objective

Verify the full Slice 6c contract and protected paths on Linux, macOS and Windows, then measure and pin
the final component gates.

## Context

Run after WP02–07, which transitively require WP01. Route audited production corrections to the owning
package. Record the checked paths in Windows CI evidence and the DACL result in D62.

**Dependencies**: WP02, WP03, WP04, WP05, WP06, WP07
**Requirement refs**: FR-014, FR-015, NFR-001, NFR-002, SC-006, C-002, C-003, C-004, C-006

**Owned files** (literal repo-relative paths)

- `internal/buildgate/gates_test.go`
- `.github/workflows/ci.yml`
- `internal/e2e/install_acl_windows_test.go`
- `internal/platform/atomic_windows_test.go`

New paths are identified by `create_intent` above. T035 grants a sanctioned out-of-map edit to
WP01-owned `docs/design/slice-1-contracts/freeze.md` and
`internal/contracttest/gates/testdata/freeze-rows.txt` for D62 and its pin. Keep all other edits
inside the owned paths and route cross-package findings to the file owner.

### Subtask T032: Run the existing slice-6 gate across all three operating systems

NFR-001, NFR-002. Extend the existing Linux/macOS/Windows Slice-6 matrix. Reuse pinned format-2
secondary and existing pre-6b smoke inputs where applicable. Build the real agent-bus and run all-ci
with require-zero-gaps and require-opt-in. Only macOS lacking verified gui/<uid> may allow the
documented service-manager capability gap. Linux and Windows require real-manager coverage. Keep
existing smoke prerequisites, allocation marker, harness prefix and exact teardown. Preserve existing
package/vector regressions, run every new ID and D61 with the existing matrix, and keep real binary
failures visible. Do not add elevation to product or tests. Report redacted evidence by test surface.

### Subtask T033: Audit owner-only paths while they exist on Windows

FR-014, SC-006. Implement TestInstallACLWindows in internal/e2e/install_acl_windows_test.go using
temporary install and bus roots and allocated service units. Use CheckOwnerOnly for ordinary paths, with
actual presence and a verified junction-specific owner/DACL check at the pointer seam. Include repaired
root and credential descriptors and negative cases for unexpected reparse and foreign ownership. Sample
atomic write temps while open at the existing platform seam. Check publication and replay boundaries,
rather than only final stable paths.

Record the actual checked paths in WP08's CI path matrix. An audited production change must be made by its
owning WP. The path table below is the required checklist. Verify real bearer provisioning and capture
graceful-stop files before cleanup. Exercise both healthy and repaired junctions without following them.
CI output identifies checked paths and stages without dumping credentials, raw manager output or
environment.

### Subtask T034: Prove Windows removal and document the fallback boundary

C-006, FR-014, SC-006. Preview whole removal from the installed Windows image. Run the approved
arguments from that image and require unsafe_location with outside-copy guidance before effects,
verifying the inventory is unchanged. Re-run the same approved arguments from the external test binary,
preserving stores, credentials and endpoints and verifying that the installed image and root are gone.
Validate in-root journals while still present. Reuse the exact test allocation and teardown.

Strict writes still require write-through MoveFileEx. Verify the current nonstrict Root.Rename
replacement fallback for a shared-open target if a control is missing in
internal/platform/atomic_windows_test.go. The fallback flushes the replaced file and attempts a
directory flush. Some filesystems reject that last flush. Preserve the fallback and record the verified
limit in WP08's Windows audit evidence. Keep ordinary-user acceptance manual. Supply the CI path
matrix to the driver to close kentonium3/agent-bus#21 only once that evidence is available.

### Subtask T035: Measure the final component sizes, update the gates and pin D62

C-002, FR-015. After WP02–07 are integrated, run TestSizeGate and record measured physical non-test
install lines. In `internal/buildgate/gates_test.go`, set the install gate row to the measured count
plus about 3% and rerun TestSizeGate. The 6,800-line install projection is for planning.
Verify the other measured components before pinning the planned
service 1,750, platform 1,850, CLI 4,500 and existing contract 1,250. Keep unrelated gate rows
unchanged.

WP08 directly appends D62 (or the next free row label) to `docs/design/slice-1-contracts/freeze.md`
with the measured values, verified gate and Windows DACL result. Regenerate
`internal/contracttest/gates/testdata/freeze-rows.txt` with
`go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows`. These two
WP01-owned paths are sanctioned out-of-map edits for T035. Run TestFreezeRows without update on
the integrated result before reporting the gate complete.
Supply evidence for the final implementation report, including the D61 change, actual gate counts and
all three runner outcomes.

**Windows path matrix**

**Install and interrupted/replayed apply**

Install root, install.lock, releases dir, staging/published/failed dirs and manifest/binary, pointer and
pointer temp junctions, pointer record, journal dir/entries/closed markers, installer dir/hash copy/temp
and their executable. Check representative owner-only atomic replacement temps at the platform seam
while open.

**Controller configure and install configure**

Configured bus root, store lock and store.db, endpoint.json, trust-root.crt, tls-server.crt,
tls-server.private, operator.bearer, client config directory/client.json/bearers.json and bearer lock,
configured wake file and its private parent directories and write temps. Exercise a real bearer
provisioning write.

**Start and stop**

Test allocation marker, units dir, unit JSON, Task Scheduler XML copy, controller.run and
controller.stop files while present during graceful stop, plus counters carry if published by the
stopped controller. Audit installer-owned service log directory/file where present (launchd); OS-owned
logs and the scheduler's internal files use native manager policy.

**Remove and repair**

In-root removal journals while present, repaired install-root and credential-store security descriptors,
surviving bus data, credentials and endpoint. Reparse/foreign-owner failures are negative controls.
Preview whole removal from the installed Windows image, verify that approved execution from that image
refuses before effects with outside-copy guidance, then run the same approved arguments from the test
binary outside the root and verify the installed image and root are gone.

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

Linux and Windows pass real-manager coverage. macOS passes or records only the authorized manager gap.
Windows evidence covers the full path matrix, and the measured component gates and D62 pin pass.

Record evidence for each subtask through the workflow’s event-sourced completion action.
Include command results and any expected integration red by vector ID and failing surface.

## Acceptance commands

Run from the repository root in the package’s assigned lane.

```bash
export GOTOOLCHAIN=go1.27.4
go test ./internal/buildgate -run '^TestSizeGate$' -v
go test ./internal/buildgate ./internal/contracttest/gates
go test ./internal/contracttest/gates -run 'TestFreezeRows$'
gofmt -l .
```

Run all listed IDs on the existing Slice-6 matrix, including D61 and the four scoped service controls.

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
go run ./internal/buildgate/vectorgate --bin "$BIN" --secondary-bin "$FORMAT2_BIN" --select all-ci --require-zero-gaps --require-opt-in docs/design/slice-6-contracts
```

Use `--allow-capability=service-manager` only for macOS missing verified `gui/<uid>`.
On Windows, with the same guarded service allocation, run:

```bash
go test -count=1 -v -run '^TestInstallACLWindows$' ./internal/e2e
```

## Size

4 subtasks. Plan estimate: 0 net production Go lines. Tests, CI and gate metadata. Measure the integrated production count.

## Risks

- A path checked only after cleanup provides no evidence of the transient DACL. Observe verified handles during each required stage.
- Distinguish a permitted macOS capability gap from a step skipped by error, and ensure Windows/Linux real-manager steps run.

## Reviewer Guidance

Compare all Windows audit rows against actual CI output, check removal refusal before effects, and
confirm the measured size, D62 pin and final three-runner vectorgate.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6c-machine-01M8TQB2`.
They consolidate into `feat/slice-6c-machine`, which lands on `main` by one PR.
Execution worktrees are allocated per computed lane from `lanes.json`. Use the lane
provided by the workflow and preserve its ancestry.

Implementation command:

```bash
spec-kitty agent action implement WP08 --agent <name> --mission slice-6c-machine-01M8TQB2
```
