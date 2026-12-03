---
work_package_id: WP05
title: Approved removal and status
dependencies:
- WP02
- WP03
- WP04
- WP06
requirement_refs:
- FR-006
- FR-007
- FR-008
- FR-009
- SC-003
- C-001
- C-002
- C-003
- C-004
- C-005
planning_base_branch: feat/slice-6c-machine
merge_target_branch: feat/slice-6c-machine
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6c-machine. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6c-machine unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6c-machine-01M8TQB2
base_commit: 5e66f190dfc40d0e1582c36548ebbeee221ab252
created_at: '2026-12-02T10:58:12.926819+00:00'
subtasks:
- T019
- T020
- T021
- T022
- T023
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/remove.go
- internal/install/remove_test.go
- internal/install/remove_plan.go
- internal/install/remove_plan_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/remove.go
- internal/install/remove_test.go
- internal/install/remove_plan.go
- internal/install/remove_plan_test.go
- internal/install/status.go
- internal/install/status_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP05: Approved removal and status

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

Implement approved suite and whole-install removal and expose observed progress in status.

## Context

WP02 and WP04 supply service removal and ownership checks. WP03 provides the common in-root writer.
WP06 supplies the CLI protected-path inventory. Reuse one replay loop through the final lock and root deletion.

**Dependencies**: WP02, WP03, WP04, WP06
**Requirement refs**: FR-006, FR-007, FR-008, FR-009, SC-003, C-001, C-002, C-003, C-004, C-005

**Owned files** (literal repo-relative paths)

- `internal/install/remove.go`
- `internal/install/remove_test.go`
- `internal/install/remove_plan.go`
- `internal/install/remove_plan_test.go`
- `internal/install/status.go`
- `internal/install/status_test.go`

New paths are identified by `create_intent` above. Keep this package’s changes inside the
owned paths and route cross-package findings to the file owner.

### Subtask T019: Inventory and approve named removal targets

FR-006. Use remove_plan.go for the read-only inventory, typed remove/keep targets and the shell-quoted
operator choice 1. A new removal requires both --approve and --yes and only accepts the exact current
digest. Preview never mutates install state. Preserve file digest and scope on the original approved
replay.

Build a read-only removal inventory. Hash the canonical remove plan without its digest (SHA-256 over RFC
8785), including scope, owned unit records, activity, sorted remove/keep targets and SHA-256 of each
selected provider file. Rebuild under the install lock before the first effect of a newly approved plan.
Capture only install-owned paths. Confirm units by resolved name and registered command, verify recorded
unit file location and content ownership before removing it, and never operate on a foreign unit. A
direct running controller requires an operator stop, including for manager none. Hold the verified store
lock across each suite deletion after quiescence to keep a late start from racing the owned unit
removal. Manager removal must be idempotent: accept verified absence or finish removing only the
validated, unchanged unit file/XML after a lost reply. Hold the install lock through suite effects. A
missing scoped target with no open operation returns the scoped refusal.

**Suite**

Stop/quiesce the selected owned unit if running; remove its systemd unit, launchd plist or Task
Scheduler task and copied XML, if present; unlink its registration. Keep its completed removal journal
for status/history.

All bus roots, stores (including snapshots, counters and lock), endpoint, TLS and operator credentials,
client credentials/config, other suites, provider assets, current and previous releases and shared
installer/history.

**Whole install**

All suites first, then install-owned `providers/wake/` and `providers/skills/` assets, `current`
link/junction and `install-pointer.json`, recognized releases/staging/failed release directories and
retained installers, and history and known residual metadata. Remove the lock before the empty install
root, including when cleanup creates the lock after preview.

All bus roots, endpoints, store files/snapshots, credentials and client config, and caller-owned
wake/skill files outside the install.


The install-owned provider inventory is limited to `I/providers/wake/` and `I/providers/skills/`. Use
existing `install configure --wake-config P` to write a fixture file into the reserved wake subtree and
seed a packaged skill in the skills subtree. The wake writer records `os.Executable()`, which can be
outside `current`. Preserve caller-owned wake and skill outputs outside those subtrees. Provider homes
are outside the scan.

### Subtask T020: Verify protection, overlap and target identity

FR-006, FR-007, FR-008. Build path sets before effects. A provider file's content SHA is part of the
approval and its typed journal entries. Recheck actual file/directory contents even on partial replay.
Refuse any selected directory that gains an unknown child.

Build the protected path set from all registrations, current and previous scoped pointer records
(including legacy unregistered roots), WP06's read-only `(*cli.Local).ProtectedPaths()` inventory,
and known endpoint-referenced credentials. The CLI inventory supplies the config directory (also the
credential store directory), state directory, `client.json`, `bearers.json` and `bearers.json.lock`.
Check those paths both lexically and through verified ancestor resolution. Refuse
bus/client/credential paths under any removal target, linked or reparse ancestors inside managed trees,
unexpected install entries and ambiguous overlap. Compare Windows names case-insensitively and never
traverse the pointer or an unexpected reparse point. Inventory complete only within known roots. Remove
the verified pointer entry through the existing durable publication removal seam used by first-install
compensation. Keep deletion constrained to named entries, and never delete the path named by the pointer
as part of unlinking it. Revalidate ownership and absence as steps run, including replay after partial
deletion. Compare a selected directory’s current children against the approval and refuse unknown
children. For each selected provider file, hash the verified file again immediately before unlinking and
require the approved digest. Missing approved targets are observed completed. Changed targets stop the
operation and identify the path.

Test an otherwise removable target with the CLI credential directory beneath it. Assert refusal
for protected-path overlap before any deletion and verify the target and credentials remain.

### Subtask T021: Execute owned scope and refuse the Windows installed image

FR-007, FR-008. Reuse WP02's manager removal and unit-record seams and WP04's ownership check. Resolve
the unit store before quiescence; keep the verified store lock through its unit and record deletion and
the install lock through all effects. A foreign controller, including on a manager-none suite, requires
operator stop. Missing scoped target with no open operation uses the scoped refusal. Never delete other
suites or shared install payload in scoped removal.

Scoped removal retains the normal installer inside I and records its resume command. On Windows, the
installed binary can preview whole removal. Before any effects, an approved invocation whose resolved
image is inside I, including through `current`, returns `unsafe_location` with instructions to run the
same approved arguments from another copy outside I. That copy can delete the installed image once
controllers stop and child handles close. On a sharing failure from another process, close the process
and re-run the plan. On Unix the installed binary can apply whole removal. If it has already been
deleted when a rerun is needed, use another copy with the same approved arguments. The invoking
executable path is independent of the approval digest.

Preserve the Windows instruction in the unsafe_location branch with role remove_target and the actual
path. The preview and approved command remain usable from a separate copy. For whole removal process all
suites before provider payload, verified pointer, releases, installer copies and in-root history, ending
with lock and root.

### Subtask T022: Use in-root replay, status and cleanup-only approval

FR-008, FR-009. Use WP03's single writer and typed intent/completion steps. Scoped status names
install.remove with scope suite, operation ID, effects, observed removed targets and the original resume
command. Whole removal status names scope install and observed effects while its journal exists, with no
resume or next-step command. Preserve release and Linux linger fields. Verify and other operations gated
by whole removal keep their generic busy response.

Reuse the in-root journal writer for approved target replay. Under the install lock, reconcile an open
removal against the canonical root, scope and digest before replaying its approved inventory. An open
operation of another kind blocks removal under the existing rule. Scoped removal closes after
registration deletion and keeps its journal. Whole removal uses the same target replay loop for history,
its own verified operation journal, the standard lock and the empty root. Only the current operation’s
own journal and the standard lock created to run the operation are incidental bookkeeping entries in the
inventory check. Retire the operation journal after other substantive targets are gone. Recheck root
identity and approved residual entries, release in-root handles at the lock target and remove the
directory only if still empty. Run whole removal without concurrent install writes during final cleanup.
A changed root or unexpected entry stops deletion.

If the in-root journal is still present, re-run the approved arguments against its inventory. If
interruption leaves only the empty journal directory, standard lock or empty root after the operation
journal is gone, build a fresh cleanup preview and require approval for the remaining layout. A
cleanup-only preview verifies this narrow layout without requiring a release pointer. Approved cleanup
uses the same target loop against verified entries without creating a new journal or journal directory.
A lock created by cleanup leaves the approved digest unchanged, including when the preview saw an empty
root. At the lock step, always close and unlink that lock before `rmdir`, even if the lock was absent
from the preview. Old approvals for a larger inventory are stale. An already absent root returns
`unchanged` without recreating it.

The invocation that creates the incidental lock for an approved empty-root cleanup must also close and
unlink it. A second cleanup approval is unnecessary. Preserve unknown entries and recheck root identity
before rmdir.

### Subtask T023: Add fault and preservation tests

SC-003. Interrupt after unit removal and confirm status returns observed effects and the original
command; run it and compare the protected data for both suites. With the original journal still present,
interrupt after pointer or release deletion and rerun the approved whole-removal args. Interrupt after
journal deletion with the lock or root remaining, then obtain fresh approval and verify root is removed
last.

In a distinct test interrupt immediately after unlinking install.lock before root removal. Verify the
old approval is stale, the fresh empty-root approval completes in one invocation and a following call
returns unchanged without recreating I. Exercise unknown entry preventing root deletion. Check exact
ownership on absent/changed manager targets and no effects on foreign or overlap refusals. Replace an
approved provider file at the same path both before first execution and during partial replay, and
confirm it survives. Compare stores, credentials, endpoints, client configuration and caller-owned
outputs throughout.

**`vectors/install-remove.json`**

`in6c-remove-suite-resume` [real] (unit effect, status, original command, other suites and data intact);
`in6c-remove-install-rerun` (approved rerun against partial in-root state removes the remaining provider
assets, pointer, releases and journals, then the lock and root; repeat against an absent root and verify
`unchanged`, intact bus data and zero install residue; WP05 Go fault tests exercise fresh approval after
journal deletion); `in6c-remove-stale` (replace a provider file at the same path and show the
replacement survives both a fresh apply with stale approval and partial replay); `in6c-remove-overlap`
(protected data beneath deletion target); `in6c-remove-foreign` (manual controller and no deletion).

## Exact vector ids

- `in6c-remove-suite-resume`
- `in6c-remove-install-rerun`
- `in6c-remove-stale`
- `in6c-remove-overlap`
- `in6c-remove-foreign`

## Definition of Done

Approved removal preserves all bus data and finishes scoped resume and both whole cleanup paths. Stale,
foreign, overlapping and changed targets survive as required.

Record evidence for each subtask through the workflow’s event-sourced completion action.
Include command results and any expected integration red by vector ID and failing surface.

## Acceptance commands

Run from the repository root in the package’s assigned lane.

```bash
export GOTOOLCHAIN=go1.27.4
go test ./internal/install -run 'Remove|Status'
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
  in6c-remove-suite-resume,in6c-remove-install-rerun,in6c-remove-stale,in6c-remove-overlap,in6c-remove-foreign docs/design/slice-6-contracts
```

## Size

5 subtasks. Plan estimate: 290 net production Go lines. 290 install, including the shared target replay and final cleanup.

## Risks

- Late changes to provider files or selected directory children invalidate deletion evidence even after partial replay.
- The final lock may be created after preview. Keep it digest-neutral and remove it before the verified empty root.

## Reviewer Guidance

Review the verified allowlist, preserved data, provider content rechecks and effect ordering. Reproduce
both rerun paths and the lock-unlink interruption.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6c-machine-01M8TQB2`.
They consolidate into `feat/slice-6c-machine`, which lands on `main` by one PR.
Execution worktrees are allocated per computed lane from `lanes.json`. Use the lane
provided by the workflow and preserve its ancestry.

Implementation command:

```bash
spec-kitty agent action implement WP05 --agent <name> --mission slice-6c-machine-01M8TQB2
```
