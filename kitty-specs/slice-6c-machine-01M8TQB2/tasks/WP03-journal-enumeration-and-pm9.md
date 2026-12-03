---
work_package_id: WP03
title: Journal enumeration and PM-9
dependencies:
- WP01
requirement_refs:
- FR-005
- FR-009
- FR-011
- FR-012
- FR-013
- SC-005
- C-001
- C-004
- C-005
planning_base_branch: feat/slice-6c-machine
merge_target_branch: feat/slice-6c-machine
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6c-machine. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6c-machine unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6c-machine-01M8TQB2
base_commit: 4c2af9acc2d85dca44548c60eb6fcfdf20b84a4f
created_at: '2026-12-02T09:09:53.711953+00:00'
subtasks:
- T010
- T011
- T012
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/journal_history.go
- internal/install/journal_history_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/journal.go
- internal/install/journal_test.go
- internal/install/rollback.go
- internal/install/rollback_test.go
- internal/install/journal_history.go
- internal/install/journal_history_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: Journal enumeration and PM-9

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

Make install recovery use one history traversal, and close failed updates when the previous release is
definitively damaged.

## Context

WP04 and WP05 use the same journal writer. WP06 consumes the same history traversal. Keep install
operations in one package and retain the existing scoped rollback guards.

**Dependencies**: WP01
**Requirement refs**: FR-005, FR-009, FR-011, FR-012, FR-013, SC-005, C-001, C-004, C-005

**Owned files** (literal repo-relative paths)

- `internal/install/journal.go`
- `internal/install/journal_test.go`
- `internal/install/rollback.go`
- `internal/install/rollback_test.go`
- `internal/install/journal_history.go`
- `internal/install/journal_history_test.go`

New paths are identified by `create_intent` above. Keep this package’s changes inside the
owned paths and route cross-package findings to the file owner.

### Subtask T010: Extend the shared operation journal

FR-005, FR-009. Keep the existing install lock, writer, strict publication and immutable approved input.
Support machine stop/start intent and completion keyed by step name and bus root, with prior-run
evidence for replay and a single unkeyed finalizing decision. Old scoped entries stay compatible.
Machine steps cannot migrate or restore stores.

Add install.remove with the canonical remove digest input minus digest. Allow approved then
controller_stopping/controller_stopped, unit_removing/unit_removed,
registration_removing/registration_removed and asset_removing/asset_removed. The four pairs carry typed
approved targets including provider file hashes where required. The first three pairs also carry the bus
root. Intents are pending; completion is ok or absent, with existing stop outcomes for the controller.
Preserve ordered, unique effects with controller, pointer and the new unit, registration,
provider_assets, releases, journals and installer effects. Scoped removal keeps original resume argv and
command, closes ok and retains the journal. Whole removal has resume:null and lets WP05 retire its own
journal in the target replay loop. Exercise strict decoding and old scoped record compatibility.

### Subtask T011: Publish closed markers and share one traversal

FR-011, FR-012. Once the existing closed JSON is durably published, strictly write a private
journal/<operation>.closed containing schema_version:1, matching operation_id and closed_at. A crash
before this write leaves a readable legacy-style closed record. Use verified filename, owner/type and
matching marker in one traversal that supplies open lookup and gives WP06 the evidence for retention pin
collection. Honor readable old closed journals, even without markers. An unreadable JSON can be ignored
for open lookup only if the matching closed marker is verified. Unclassified history fails closed
regardless of age. Make an orphan distinct from a paired marker so WP06 can remove JSON before marker
and remove an orphan only after proving the JSON is absent.

Test readable legacy history, corruption with verified closed marker plus a real open operation and
usable command, corruption without a marker, mismatched/invalid/unsafe markers, closed publication order
and interruption between JSON and marker. Ensure WP06 can collect open dependencies and close timestamps
during this same traversal.

### Subtask T012: Reuse compensation and make definitive previous damage terminal

FR-013, SC-005. In rollback.go use the existing binary verification and quiescence evidence for machine
compensation. Restore verified prior binary and pointer metadata even if they carry scoped metadata.
Perform no store restore, migration or counter movement. Preserve requested/scoped rollback guards and
keep WP04's common service finalizer and primary decision ordering.

For a demonstrably incomplete previous release, close after service finalization as
previous_release_incomplete, preserve the observed pointer and store and never claim rollback_verified.
Keep the existing terminal missing-release handler. Cover definitively corrupt releases and
deterministic failure of the prior binary's check. Transient interruptions or store contention stay
resumable. Use the existing catalogue action. Verify that the terminal journal no longer blocks approval
and apply of an independently pinned complete forward release at or above the active floor. With the
intact prior-release twin, verify actual compensation and post_switch_check_failed. Assert neither
finalizer readiness nor a working forward command can substitute for compensation evidence.

## Exact vector ids

**`vectors/install-recovery.json`**

`in6c-status-closed-unreadable` (confirmed closed history and open command);
`in6c-apply-damaged-previous` (valid refusal, terminal journal, actually apply a separately pinned
forward release); `in6c-apply-intact-previous` (same failed check, verified compensation).

- `in6c-status-closed-unreadable`
- `in6c-apply-damaged-previous`
- `in6c-apply-intact-previous`

## Definition of Done

Open lookup reports the real open operation despite verified closed unreadable history. Damaged previous
closes and the emitted forward action succeeds. Intact previous compensates and verifies.

Record evidence for each subtask through the workflow’s event-sourced completion action.
Include command results and any expected integration red by vector ID and failing surface.

## Acceptance commands

Run from the repository root in the package’s assigned lane.

```bash
export GOTOOLCHAIN=go1.27.4
go test ./internal/install -run 'Journal|Rollback|Previous'
gofmt -l .
```

Run these IDs after WP07 is available.

Set BIN to the absolute executable path inside a temporary directory, with .exe on
Windows. For mixed-format cases set FORMAT2_BIN to the already built binary from the
existing CI secondary pin. The full direct batch is for a guarded real-manager
runner when it contains service:ci-only steps. Never simulate CI opt-in locally.

```bash
go build -o "$BIN" ./cmd/agent-bus
go run ./cmd/contract-test run --cli "$BIN" --only \
  in6c-status-closed-unreadable,in6c-apply-damaged-previous,in6c-apply-intact-previous docs/design/slice-6-contracts
```

## Size

3 subtasks. Plan estimate: 70 net production Go lines. 70 install, including shared enumeration, markers, journal steps and compensation.

## Risks

- Treating age as proof of closure can hide an open update. Require a verified marker when the original record is unreadable.
- Terminal closure is reserved for demonstrated previous-release damage. Transient failures need a valid resume.

## Reviewer Guidance

Inspect the publication order, matching marker and open-operation lookup. Reproduce the forward action
on the closed damaged case and compensation on the intact twin.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6c-machine-01M8TQB2`.
They consolidate into `feat/slice-6c-machine`, which lands on `main` by one PR.
Execution worktrees are allocated per computed lane from `lanes.json`. Use the lane
provided by the workflow and preserve its ancestry.

Implementation command:

```bash
spec-kitty agent action implement WP03 --agent <name> --mission slice-6c-machine-01M8TQB2
```
