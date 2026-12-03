---
work_package_id: WP02
title: Registry and CLI grammar
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-007
- C-002
- C-003
- C-004
- C-005
planning_base_branch: feat/slice-6c-machine
merge_target_branch: feat/slice-6c-machine
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6c-machine. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6c-machine unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6c-machine-01M8TQB2
base_commit: 1df1ac07b6f3e444c5f4209de39f7b7ab05581b5
created_at: '2026-12-02T09:09:28.689337+00:00'
subtasks:
- T006
- T007
- T008
- T009
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/register.go
- internal/install/register_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/service/record.go
- internal/service/record_test.go
- internal/service/systemd.go
- internal/service/systemd_test.go
- internal/service/launchd.go
- internal/service/launchd_test.go
- internal/service/taskscheduler.go
- internal/service/taskscheduler_test.go
- internal/install/register.go
- internal/install/register_test.go
- internal/install/controller_service.go
- internal/install/controller_service_test.go
- internal/install/handlers.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- cmd/agent-bus/dispatch.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Registry and CLI grammar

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

Make the existing unit record the only suite registry and wire the three install commands.

## Context

WP01 defines the wire form. WP04 classifies registrations for the shared release and WP05 executes
approved removal through this WP's service seams.

**Dependencies**: WP01
**Requirement refs**: FR-001, FR-007, C-002, C-003, C-004, C-005

**Owned files** (literal repo-relative paths)

- `internal/service/record.go`
- `internal/service/record_test.go`
- `internal/service/systemd.go`
- `internal/service/systemd_test.go`
- `internal/service/launchd.go`
- `internal/service/launchd_test.go`
- `internal/service/taskscheduler.go`
- `internal/service/taskscheduler_test.go`
- `internal/install/register.go`
- `internal/install/register_test.go`
- `internal/install/controller_service.go`
- `internal/install/controller_service_test.go`
- `internal/install/handlers.go`
- `internal/cli/commands.go`
- `internal/cli/commands_test.go`
- `cmd/agent-bus/dispatch.go`

New paths are identified by `create_intent` above. Keep this package’s changes inside the
owned paths and route cross-package findings to the file owner.

### Subtask T006: Read and write version-1 suite registrations

FR-001. Use the existing unit record as the sole registry. Extend its manager discriminator with
record-only none. Preserve its native current executable path and the version-1 wire shape for real
managers. No-unit records require null file and content SHA; existing real-manager records keep verified
non-null fields. Canonicalize roots as controller start does and deduplicate by canonical path,
accounting for Windows volume and case. Resolve and validate unit names through the allocation guard.
Keep service.ForOS limited to real backends. The install caller skips manager actions for none but still
treats a held store lock as evidence that a foreign controller may be running.

Keep registration writes and verified unlink in internal/service. Expose only the record and manager
seams that the other packages need. WP04 will use them for read-only classification, and WP05 will use
them under its approved removal loop. Test no-unit encoding and real records, path aliases, mismatch
refusal and exact absence handling.

### Subtask T007: Register configured roots and promote under controller start

FR-001. Under the existing install lock require an initialized install, valid current pointer, verified
configured suite and stable store lock. Return ok with the durable registration on first register and
unchanged with the existing registration on exact replay, including replay against a managed
registration. Refuse contradictory evidence about a real unit slot, applying existing pending-operation
and unsafe-root envelopes when applicable.

Controller start validates ownership and promotes none to the real manager after the manager accepts the
unit. Keep the record consistent when manager provisioning fails. Stop preserves registration. Do not
move the bus data or recreate an owned unit on register. Add tests for new registration, replay,
none-to-managed promotion, preserved managed records, invalid or unallocated names and conflicting
ownership. Test that a manager failure before accepting the unit leaves the none record available for a
retry.

### Subtask T008: Make manager removal safe to replay

FR-007. Use resolved unit name, registered command, and verified unchanged unit file or copied XML
before uninstalling an owned unit. For user systemd, launchd and Task Scheduler, accept proven absence.
If the OS operation already succeeded and its reply was lost, finish removing only the validated file.
Check the file identity and content evidence before deletion. A mismatched or foreign unit survives. Use
existing manager interfaces and commands. WP05 owns stop, quiescence, effect tracking and service-record
deletion sequencing. Test present/absent, lost-reply/file-only cleanup and mismatch cases in each
affected adapter. WP04 owns Windows observation in scheduler_observation.go, while this WP owns
taskscheduler.go and its removal tests.

### Subtask T009: Wire grammar and handler entries

Own local command grammar for install register --root R, install remove [--root R] and install repair,
including install-root selection, --json and scope-appropriate options. Register requires a configured
root. Remove has paired --approve <digest> and --yes for execution, while repair needs no approval. Keep
install family defaulting, option validation and existing usage behavior. Use the established handler
indirection so WP05 and WP06 can install their handlers in their own files while WP02 compiles
independently. Update cmd/agent-bus/dispatch.go only if the handler map needs it. Add command parser
coverage, scoped/whole removal forms, and required-root and allowed-option controls. Confirm prior 6b
start/stop and the test allocation guard remain intact.

## Exact vector ids

**`vectors/install-register.json`**

`in6c-register-none` (durable record, replay, next preview and intact data); `in6c-register-promote`
[real] (none → managed, register replay preserves managed ownership).

- `in6c-register-none`
- `in6c-register-promote`

## Definition of Done

Register and promotion succeed and replay preserves the existing record. The three manager adapters
accept verified absence and reject mismatched ownership. Grammar and allocation guards hold.

Record evidence for each subtask through the workflow’s event-sourced completion action.
Include command results and any expected integration red by vector ID and failing surface.

## Acceptance commands

Run from the repository root in the package’s assigned lane.

```bash
export GOTOOLCHAIN=go1.27.4
go test ./internal/service ./internal/install ./internal/cli ./cmd/agent-bus
gofmt -l .
```

Run these IDs after WP04 and WP07 are available.

Set BIN to the absolute executable path inside a temporary directory, with .exe on
Windows. For mixed-format cases set FORMAT2_BIN to the already built binary from the
existing CI secondary pin. The full direct batch is for a guarded real-manager
runner when it contains service:ci-only steps. Never simulate CI opt-in locally.

```bash
go build -o "$BIN" ./cmd/agent-bus
go run ./cmd/contract-test run --cli "$BIN" --only \
  in6c-register-none,in6c-register-promote docs/design/slice-6-contracts
```

## Size

4 subtasks. Plan estimate: 142 net production Go lines. 95 install, 35 service, 12 CLI and cmd.

## Risks

- A none record represents registration even when a direct controller holds the store lock. It cannot be treated as ownership evidence.
- A replay of register against a managed root must preserve the managed record and its verified unit.

## Reviewer Guidance

Review owner evidence before each record/manager mutation, verify the registry is only unit records, and
confirm adapter retries operate on the same verified unit.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6c-machine-01M8TQB2`.
They consolidate into `feat/slice-6c-machine`, which lands on `main` by one PR.
Execution worktrees are allocated per computed lane from `lanes.json`. Use the lane
provided by the workflow and preserve its ancestry.

Implementation command:

```bash
spec-kitty agent action implement WP02 --agent <name> --mission slice-6c-machine-01M8TQB2
```
