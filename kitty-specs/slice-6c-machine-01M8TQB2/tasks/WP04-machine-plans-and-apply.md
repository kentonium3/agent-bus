---
work_package_id: WP04
title: Machine plans and apply
dependencies:
- WP02
- WP03
requirement_refs:
- FR-002
- FR-003
- FR-004
- FR-005
- SC-001
- SC-002
- C-001
- C-002
- C-003
- C-004
- C-005
planning_base_branch: feat/slice-6c-machine
merge_target_branch: feat/slice-6c-machine
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6c-machine. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6c-machine unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6c-machine-01M8TQB2
base_commit: 1c9c4702773e3d356d58905c9ed95881cecf15d6
created_at: '2026-12-02T10:14:49.784308+00:00'
subtasks:
- T013
- T014
- T015
- T016
- T017
- T018
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/machine_plan.go
- internal/install/machine_plan_test.go
- internal/install/machine_apply.go
- internal/install/machine_apply_test.go
- internal/cli/root_status.go
- internal/cli/root_status_test.go
- internal/service/scheduler_observation.go
- internal/service/scheduler_observation_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/approval.go
- internal/install/approval_test.go
- internal/install/plan.go
- internal/install/plan_test.go
- internal/install/apply.go
- internal/install/apply_test.go
- internal/install/finalize.go
- internal/install/finalize_test.go
- internal/install/service_steps.go
- internal/install/service_steps_test.go
- internal/install/machine_plan.go
- internal/install/machine_plan_test.go
- internal/install/machine_apply.go
- internal/install/machine_apply_test.go
- internal/cli/root_status.go
- internal/cli/root_status_test.go
- internal/service/manager.go
- internal/service/manager_test.go
- internal/service/scheduler_observation.go
- internal/service/scheduler_observation_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: Machine plans and apply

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

Preview and apply one binary release to every registered suite with exact approvals and per-suite
evidence.

## Context

WP02 provides the registry and WP03 provides journal and compensation support. Reuse the scoped
finalizer through one ordered root-parameterized loop. WP05 consumes the same ownership proof for
removal.

**Dependencies**: WP02, WP03
**Requirement refs**: FR-002, FR-003, FR-004, FR-005, SC-001, SC-002, C-001, C-002, C-003, C-004, C-005

**Owned files** (literal repo-relative paths)

- `internal/install/approval.go`
- `internal/install/approval_test.go`
- `internal/install/plan.go`
- `internal/install/plan_test.go`
- `internal/install/apply.go`
- `internal/install/apply_test.go`
- `internal/install/finalize.go`
- `internal/install/finalize_test.go`
- `internal/install/service_steps.go`
- `internal/install/service_steps_test.go`
- `internal/install/machine_plan.go`
- `internal/install/machine_plan_test.go`
- `internal/install/machine_apply.go`
- `internal/install/machine_apply_test.go`
- `internal/cli/root_status.go`
- `internal/cli/root_status_test.go`
- `internal/service/manager.go`
- `internal/service/manager_test.go`
- `internal/service/scheduler_observation.go`
- `internal/service/scheduler_observation_test.go`

New paths are identified by `create_intent` above. Keep this package’s changes inside the
owned paths and route cross-package findings to the file owner.

### Subtask T013: Classify registry ownership and gather status

FR-002, FR-003. Start with WP02's canonical records and the existing scoped plan evidence. Expose one
ownership check for use by WP05 before removing a task. In the existing scheduler adapter, put the
run-time observation into scheduler_observation.go so WP02 retains sole ownership of taskscheduler.go.
Keep the new CLI status probe narrow and root-parameterized.

A read-only scan classifies all suites using the record, resolved name, manager command, run evidence
and store lock. Treat owned activation as running for quiescence. A held store lock requires separate
evidence of ownership. On Windows, where the manager has no PID, require Task Scheduler state Running
and correlate `controller.run.started_at` with the task’s `LastRunTime`. Read last-run time through the
existing scheduler adapter, compare in UTC at scheduler precision and require the run start at or after
that last run and within the existing 30-second service start timeout. A queued task or missing, invalid
or nonmatching timing evidence with a held lock returns `busy` before effects. Reuse this ownership
check where removal would stop a task. Foreign execution includes direct controllers on `none` and
controllers under another install. Unknown ownership with a held lock fails closed. For a live suite,
reuse the authenticated status and TLS checks with the selected root's endpoint and verified owner-only
`operator.bearer` as an in-memory credential. A single default client provisioned for one suite cannot
authenticate to all suites. Factor a narrow root status probe in the CLI layer and use the existing
matching client credential if it is already provisioned for that root. With neither usable credential,
return `busy` with `{reason:"status_unreadable",bus_root:path,instruction:"Restore operator status
access for data.bus_root, then retry."}`; keep credentials out of plans and journals. For an owned
pending unit without a held lock, read the normal offline stamp. Preflight every suite before retaining
an installer, staging, stopping or writing a journal. Apply repeats under the existing install lock.
Drift caught by that approval recheck has zero update effects. With a missing install, first do
read-only approval checks, then create and recheck the empty install under lock. A rooted apply can
still operate on its scoped suite independently.

The foreign refusal uses a positive retry hint with reason controller_running, bus_root and the
instruction “Stop the controller for data.bus_root where it was started, then retry.” A held lock with
ambiguous ownership cannot authorize service action. Preserve the existing lock and status-unreadable
alternatives and record neither a credential nor a journal on early refusal.

### Subtask T014: Build the numbered plans and approval digest

FR-002, SC-001. On a nonempty registry the machine choice is binary scope with null bus_root and store,
no controller, required nonempty suites and stage/stop/switch/check/start steps. Emit the release, from,
target_format, digest and numbered choices with operator and exact approved command. No registrations
keeps the old binary wire form and digest. A rooted preview offers the machine choice first when
available. When a different suite blocks it, the scoped choice is numbered 1 and remains independently
usable.

Before offering a registered machine choice, reuse apply’s existing release-version floor check against
the installed release. Rootless plan refuses a lower version even if a compatible snapshot exists. For a
registered machine, a verified reapply of the same release ID returns unchanged after approval without
altering existing pointer metadata or restarting any suite. Use `digestPlan` over RFC 8785 canonical
JSON of the existing binary digest input plus `suites`, sorted by contract bus root, with its proposed
actions and default deterministic shell spelling. Generation is excluded for machine scope because a
live controller can advance it without changing any approved effect. Store identity/format, ownership,
activity and selection changes invalidate approval. For format below target, show the absolute target
release executable followed by `controller migrate --root R`. Above target, select the newest
owner-verified snapshot manifest and database pair matching the suite hat, origin and target format,
ordered by taken_at then basename. Emit the exact restore preview using that basename and the absolute
target release executable under I (available after apply). The existing restore path verifies the
snapshot contents and supplies its own confirmation. Refuse if no compatible candidate exists, naming
the suite and its format floor. Quote every concrete operand. A suite needing store work may remain
unready on the new format. Report the exact start command after that work.

### Subtask T015: Reuse one staged switch and make stops replayable

FR-003, FR-004, FR-005. Use WP03's approved journal with suite-keyed steps and the existing install
lock. Sort by contract bus root. Keep the planned version floor on approval recheck. Limit work before
locks to read-only evidence. Keep any actual unit identity check immediately next to its manager effect.

Reuse `applySession` stage/check, pointer publication, compensation and the 6b stop/start/readiness
primitives. Stage and verify once, then journal and stop every approved running unit in stable order.
Recheck recorded ownership immediately before each manager call. After stop, take existing store
evidence locks in order through publication to exclude a late foreign start; compare identity/format and
release all locks before any readiness work. A race after approval can leave an open journal with
observed effects, never a switched pointer while the required locks are unavailable. Journal service
steps by `(name,bus_root)`, retaining the prior-run baseline for replay. Reconcile an already-switched
pointer before resuming. Persist one terminal decision before finalizing. If stop outcome was lost,
observe whether that suite actually stopped before restart; avoid restarting a still-running original
instance. Run finalization for every stopped suite, even if an earlier start is unverified. Keep the
primary failure code and attach suite outcomes. If the locked store evidence drifts after stops and
before switching, leave the pointer unchanged, finalize every stopped suite by attempting restart and
readiness, and return stale with accurate suite outcomes and the replacement preview when available. On
an otherwise successful update with any unconfirmed restart, leave the release applied and return
`service_unverified` with a start command per affected suite.

Never execute the listed migration or restore commands in machine apply. Bind recording to actual
service outcomes even after an interrupted controller stop. Keep inactive managed and none suites in the
decision and report, without stop or start calls.

### Subtask T016: Use one finalizer and preserve the primary result

FR-004, FR-005. Preserve machine terminal result contracts with per-suite stop and restart outcomes and
per-suite command required exactly for unverified stop or restart. Keep the first failed unit in
service_unverified and preserve both recovery-command alternatives. Include suites on terminal staging
and compensation failures. Retain optional insecure_redirect reason on source_unreachable and required
nonempty reason on staging_io_failed. A blocked replacement preview is plan:null and choices:[] with
existing replan guidance.

The four failure classes remain staging failure (pointer untouched), incomplete effects (open, exact
resume), failed new check with verified compensation (`post_switch_check_failed`), and unverified
compensation with the existing reason-specific action. Machine compensation may restore a pinned prior
binary and its pointer metadata even if that release previously carried scoped metadata; it uses binary
verification and quiescence evidence and performs zero store restore, migration or counter moves.
Requested/store-scoped rollback keeps its existing scope and evidence guards. A failed compensation
probe does not become verified because some services start.

Put the restart, readiness and outcome pass in one root-parameterized loop in the scoped finalizer.
Scoped apply supplies its single root and keeps its existing response, codes, restart timing and journal
steps. Machine apply supplies the ordered suite roots and its per-root journal evidence, and reports the
same observations as suite results. Keep the 6b scoped tests and frozen vectors green.

On replay never mistake recovery of a stopped suite for verified binary compensation. WP03 owns rollback
and shared journal types. Record primary decision before finalizing and then preserve its code,
including late drift stale with the replacement preview when available.

### Subtask T017: Add machine approval, lock and replay tests

FR-002–005, SC-001, SC-002. Add fake-manager interruption immediately after the first stop. Capture the
original status resume command, then reconcile actual service state and pointer before retrying effects.
Cover Windows held lock with ambiguous task ownership refusing before any effects and ordinary Running
owned task with correlated run evidence proceeding. Show a foreign direct controller blocks both plan
and approval, even on manager none. Remove the blocker and check the same preview is available.

With two running owned suites test changed approval before any effects and, in a separate case, late
store drift after both stops. Verify unchanged pointer, actual service states, both restart outcomes and
replacement preview. Cover first unverified readiness while subsequent finalization continues. Prove one
switch, two fresh ready runs, no start journal entry for the inactive suite and unchanged stores. Test
same-release reapply leaves pointer metadata unchanged with no service effects.

### Subtask T018: Test root-specific status authentication and store follow-up previews

Use two distinct test credentials to prove each root authenticates. Check that neither value appears in
captured stdout, stderr, approvals, resume commands or persisted machine journals, both on success and
on status_unreadable. Verify refusal produces no new journal. Report only the failing surface. Keep all
scoped tests and vectors green.

Exercise both format directions with the existing pinned secondary binary. Verify the migration preview
and an eligible format-2 release with a compatible snapshot. Execute the emitted restore preview after
applying that binary. Confirm lower version still refuses during plan with a compatible snapshot, and
machine apply performs neither store operation.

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

`in-apply-binary-unit-active` [real], D61 delta above. Regression controls `in-plan-live`,
`in-apply-service-restart`, `in-apply-service-stale-store`, `in-rollback-service-restart` [real].

## Exact vector ids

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

## Definition of Done

The machine plan binds suite evidence and apply switches once after verified stops. Replay and
finalization preserve primary outcomes, keep initially inactive suites inactive, and keep scoped
contracts green.

Record evidence for each subtask through the workflow’s event-sourced completion action.
Include command results and any expected integration red by vector ID and failing surface.

## Acceptance commands

Run from the repository root in the package’s assigned lane.

```bash
export GOTOOLCHAIN=go1.27.4
go test ./internal/install -run 'Plan|Apply|Finalize|Machine'
go test ./internal/cli ./internal/service
gofmt -l .
```

Run these IDs after WP07 is available. Keep the complete existing scoped test and vector suite green.

Set BIN to the absolute executable path inside a temporary directory, with .exe on
Windows. For mixed-format cases set FORMAT2_BIN to the already built binary from the
existing CI secondary pin. The full direct batch is for a guarded real-manager
runner when it contains service:ci-only steps. Never simulate CI opt-in locally.

```bash
go build -o "$BIN" ./cmd/agent-bus
go run ./cmd/contract-test run --cli "$BIN" --secondary-bin "$FORMAT2_BIN" --only \
  in6c-machine-three-suites,in6c-machine-store-actions,in6c-machine-foreign,in6c-machine-stale,in6c-machine-resume,in6c-machine-unready,in-apply-binary-unit-active,in-plan-live,in-apply-service-restart,in-apply-service-stale-store,in-rollback-service-restart docs/design/slice-6-contracts
```

## Size

6 subtasks. Plan estimate: 491 net production Go lines. 420 install, 25 service and 46 CLI.

## Risks

- A stale store after stops can strand several services. Restart and report every stopped suite with the pointer unchanged before returning stale.
- Windows scheduler Running alone is inadequate for a held lock. Correlate time and run evidence without leaking authentication.

## Reviewer Guidance

Review ordering of preflight, second approval check, quiescence locks, switch and shared finalization.
Confirm exact per-suite evidence and no secret material on either output or disk.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6c-machine-01M8TQB2`.
They consolidate into `feat/slice-6c-machine`, which lands on `main` by one PR.
Execution worktrees are allocated per computed lane from `lanes.json`. Use the lane
provided by the workflow and preserve its ancestry.

Implementation command:

```bash
spec-kitty agent action implement WP04 --agent <name> --mission slice-6c-machine-01M8TQB2
```
