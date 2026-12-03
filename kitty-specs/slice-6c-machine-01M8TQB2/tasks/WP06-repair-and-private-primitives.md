---
work_package_id: WP06
title: Repair and private primitives
dependencies:
- WP02
- WP03
requirement_refs:
- FR-010
- FR-011
- FR-012
- FR-014
- SC-004
- C-002
- C-003
- C-004
- C-006
- C-007
planning_base_branch: feat/slice-6c-machine
merge_target_branch: feat/slice-6c-machine
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6c-machine. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6c-machine unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6c-machine-01M8TQB2
base_commit: 8cfb9b8b9849c44ae80c8afa85648835b9f835fd
created_at: '2026-12-02T10:15:19.852003+00:00'
subtasks:
- T024
- T025
- T026
- T027
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/repair.go
- internal/install/repair_test.go
- internal/install/prune.go
- internal/install/prune_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/repair.go
- internal/install/repair_test.go
- internal/install/prune.go
- internal/install/prune_test.go
- internal/install/wakeconfig.go
- internal/install/wakeconfig_test.go
- internal/platform/owner_unix.go
- internal/platform/owner_windows.go
- internal/platform/owner_test.go
- internal/platform/owner_windows_test.go
- internal/platform/pointer_windows.go
- internal/platform/pointer_windows_test.go
- internal/cli/config.go
- internal/cli/config_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP06: Repair and private primitives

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

Repair owner-only permissions and prune eligible history while retaining rollback and open-operation
dependencies.

## Context

WP02 supplies the `install repair` CLI grammar and handler hook. WP03 supplies journal history
classification and timestamps. WP08 uses the verified platform and
junction seams for ACL evidence. Repair needs no approval and only changes permissions and eligible
history.

**Dependencies**: WP02, WP03
**Requirement refs**: FR-010, FR-011, FR-012, FR-014, SC-004, C-002, C-003, C-004, C-006, C-007

**Owned files** (literal repo-relative paths)

- `internal/install/repair.go`
- `internal/install/repair_test.go`
- `internal/install/prune.go`
- `internal/install/prune_test.go`
- `internal/install/wakeconfig.go`
- `internal/install/wakeconfig_test.go`
- `internal/platform/owner_unix.go`
- `internal/platform/owner_windows.go`
- `internal/platform/owner_test.go`
- `internal/platform/owner_windows_test.go`
- `internal/platform/pointer_windows.go`
- `internal/platform/pointer_windows_test.go`
- `internal/cli/config.go`
- `internal/cli/config_test.go`

New paths are identified by `create_intent` above. Keep this package’s changes inside the
owned paths and route cross-package findings to the file owner.

### Subtask T024: Resolve and serialize the protection pass

FR-010. Wire the repair handler from `repair.go` through WP02's hook and verify dispatch via
`install repair`. Use repair-only canonical resolution so wrongly permissioned I can be opened without the normal
strict root check. Verify owner, type and local identity by handle and account for the platform's
trusted temp-parent alias. Repair install-root and existing lock permissions first, then use the lock
for inventory and prune. Walk I without following links or reparse points. In
`internal/cli/config.go`, supply a read-only `(*Local).ProtectedPaths()` inventory to repair and WP05
removal. It lists the config directory (also the credential store directory), state directory,
`client.json`, `bearers.json` and `bearers.json.lock` without opening files or creating paths.
Repair uses only the credential directory, bearer file and bearer lock from this inventory.
Skip absent optional credential paths and inspect metadata only. Outside release sources, caller-owned
wake files, stores, endpoints and other bus data are outside repair.

Skip every registered bus root nested under I and its entire subtree during the permission pass,
including any credential inventory paths beneath it. Skip any prune target at, under or containing
a skipped root. The bus owns its store, credential and endpoint permissions. List each skipped root
in the repair result if the schema has a field for it. With the current schema, name each skipped
root in a note on stderr.

In `internal/install/repair_test.go`, add a fixture with a registered bus nested under I and a
repairable install path outside that bus. Verify repair fixes the install path and preserves the
original permissions on the bus root, store, credentials and endpoint. Verify the skipped root is
named in the repair output.

Report permissions as ordered path/role entries using install_root and credential_store. A foreign
owner, unexpected link/reparse point or special object fails with protected_path_unsafe, including the
offending role/path and completed permission changes. Leave earlier corrections repeatable and ensure
pruning has yet to begin. Test an unsafe second object after one correction and a clean retry.

### Subtask T025: Implement and verify owner-only permission primitives

FR-010, FR-014, C-007. On Unix use verified no-follow descriptors with fchmod, 0700 for directories and
recognized install executables and 0600 for other regular files. Keep owner unchanged. Skip the known
well-formed current pointer as a link object. Tighten access only to owner-only. Tightening a same-user
hard-link alias outside I is accepted. On Windows use no-follow handles with READ_CONTROL|WRITE_DAC and
directory semantics. Verify SID and type and apply a protected DACL containing the same owner-only ACE
as creation. Keep the normal checker strict for all other reparse points.

For current on Windows, open the junction itself with FILE_READ_ATTRIBUTES, verify it is the expected
junction and reuse owner/DACL checking on the same handle. Repair the junction DACL without following
it. Provision Windows junction staging with existing secure directory creation. Use the same secure
creation at the audited wake writer's private staging directory in wakeconfig.go, keeping other
configure behavior. Test a healthy Windows install, DACL repair of current, unexpected reparse refusal
and a false-owner negative where supported. Test wake staging through existing configure seams and give
WP08 the transient ACL observation points. Preserve strict write-through writes and leave the existing
nonstrict Root.Rename fallback in place (C-006).

### Subtask T026: Collect retention pins in the shared history traversal

FR-011, FR-012, SC-004. Run this only after a successful protection pass. Reuse WP03 journal enumeration
and collect pins during that traversal. Preserve releases observed at current and both releases in
`install-pointer.json`. On an unexplained disagreement between `current` and `install-pointer.json`,
skip all pruning. If permissions were corrected, return code and status `ok` with the accumulated
`permissions`, `pruned:[]` and T002's `data.prune_skipped_reason` directing the operator to run
`agent-bus install status` for the same install root. Keep the newest 20 closed journals
by close time, using the marker, otherwise the last recorded timestamp, then ID. While previous exists,
keep the apply journal named by operation_id regardless of age. Requested rollback reads it. Keep every
open journal and each known referenced release, source/target, rollback from/to, staged or failed path,
retained resume executable and other install-local input. Keep the installer copy containing the running
executable. Closed audit entries and the pointer journal pin do not pin their old resume executables.
Defer prune during open whole removal. For other open operations prune only with proven dependencies.
Unclassified history fails closed.

Only prune recognized release and installer layouts. A hash-layout installer has a 12-hex directory and
agent-bus[.exe], and .copy-* stages are eligible only when abandoned outside any open operation. Skip
unknown entries and verify the objects immediately before removal. Delete closed JSON before its marker,
orphan markers only after verified absence. Report each deletion with release, journal or installer
kind. Repeat the pass to verify unchanged with empty permissions and pruned arrays.

In `internal/install/repair_test.go`, add a fixture with one repairable permission, a valid `current`
that disagrees with `install-pointer.json` and otherwise prune-eligible entries. Run repair and assert
code and status `ok`, the corrected path and role in `permissions`, and T002's reason with the
`agent-bus install status` instruction. Verify the permission was corrected, `pruned` is empty and
all prune candidates still exist.

### Subtask T027: Exercise pruning boundaries and rollback after repair

Create a fixture with a protected outside source, repairable install paths and credential store, both
pointer releases, newest 20 closes, an older pointer-linked apply journal and an unrelated old close.
Pin an open scoped operation and its dependent staged/failed inputs and resume copy. Keep the executing
installer, prune eligible stale copies and skip unknown names. Verify all permission changes and
removals are listed, the unrelated history is gone and the older apply journal survives. Finish the open
removal without changing the pointer, preview and execute requested rollback. Separate tests should show
interrupted repair is repeatable, pruning does not alter the pointer or data, and open whole removal
defers pruning.

## Exact vector ids

**`vectors/install-repair.json`**

`in6c-repair-prune` (install root and credential store roles, with an outside release source fixture
left untouched; age the apply journal named by `install-pointer.json.operation_id` past 20 newer closes
while `previous` exists; prune an unrelated older journal, preserve open dependencies, finish the open
scoped removal without changing the pointer, then preview and run requested rollback);
`in6c-repair-unsafe` (repair the first path, refuse on the next, report the first change and verify
pruning has yet to begin).

- `in6c-repair-prune`
- `in6c-repair-unsafe`

## Definition of Done

Repair reports every fix and prune. Unsafe paths stop before prune. Both releases, the pointer-linked
older journal, open dependencies and executing binary stay protected.

Record evidence for each subtask through the workflow’s event-sourced completion action.
Include command results and any expected integration red by vector ID and failing surface.

## Acceptance commands

Run from the repository root in the package’s assigned lane.

```bash
export GOTOOLCHAIN=go1.27.4
go test ./internal/platform ./internal/cli ./internal/install -run 'Owner|Pointer|Repair|Prune'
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
  in6c-repair-prune,in6c-repair-unsafe docs/design/slice-6-contracts
```

## Size

4 subtasks. Plan estimate: 327 net production Go lines. 190 install, 125 platform and 12 CLI.

## Risks

- Pruning a pointer-linked apply journal can break requested rollback even with both binaries present. Keep the independent pointer pin.
- Repair a Windows junction through the junction handle. Refuse unrelated links and avoid changing file ownership.

## Reviewer Guidance

Check verified platforms descriptors, tight permission masks, JSON-before-marker pruning and
pointer/open dependency pins. Confirm requested rollback still works.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6c-machine-01M8TQB2`.
They consolidate into `feat/slice-6c-machine`, which lands on `main` by one PR.
Execution worktrees are allocated per computed lane from `lanes.json`. Use the lane
provided by the workflow and preserve its ancestry.

Implementation command:

```bash
spec-kitty agent action implement WP06 --agent <name> --mission slice-6c-machine-01M8TQB2
```
