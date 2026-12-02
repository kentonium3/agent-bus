---
work_package_id: WP11
title: install rollback E4, live verify (E5), linger in install status (E3)
dependencies:
- WP10
requirement_refs:
- FR-006
- FR-008
- FR-009
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: 1bafd4efd6a075c85b4c272ba0de9df1a00e8182
created_at: '2026-12-02T02:02:49.124713+00:00'
subtasks:
- T045
- T046
- T047
- T048
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/rollback_cmd.go
- internal/install/rollback_cmd_test.go
- internal/install/verify.go
- internal/install/verify_test.go
- internal/install/status.go
- internal/install/status_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP11: install rollback E4, live verify (E5), linger in install status (E3)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

`kitty-specs/slice-6b-service-01M8SBHG/spec.md` (including its dated amendments), `plan.md`, `research.md` and `data-model.md`.

**Precedence:** in plan.md, the "Post-plan review R3 revision (final)" governs where it differs from the "R2 revision", the R2 revision governs over the "R1 revision", and all three govern over the earlier text. The same order applies to the dated amendments in spec.md, research.md (R-6, R-7, R-8) and data-model.md. The lead's rulings E1 to E9 (17:40Z) and those of 18:01Z, 18:05Z, 18:10Z and 18:13Z are binding.

## Standing rules (binding for this WP)

- `GOTOOLCHAIN=go1.27.4` for every Go command.
- **Never print the process environment**: no `env`, `printenv`, `set`, `export -p`, full `go env`, or `os.Environ()` dumps, in commands, tests, logs or CI output. Check one named variable at a time, and only whether it is set. Service-manager output (for example `systemctl --user show-environment`) is treated as secret: parse what you need, never echo it.
- **Wait on background jobs by PID** (`wait $pid`); never `pgrep -f` loops. Verify that a killed process is gone by its PID.
- **Run `gofmt -l .` (empty output) before any push**; CI fails on it.
- **Any change to a row in `docs/design/slice-1-contracts/freeze.md`** must run `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows` and commit the regenerated pin. Only WP03 owns freeze.md and its pin.
- **File lists are literal.** In shell commands, list paths as separate literal arguments (for safe-commit too); never build them in zsh arrays.
- **Public repository.** Cite issues repo-qualified (kentonium3/agent-bus#88); never a bare number. No machine, host or account names, private repository names, personal paths, emails, IPs or secrets in code, tests, fixtures, commit messages or notes.
- **No live units, no live installs (E9, C-005).** Tests use temporary roots. A real service manager is touched only by the harness or the smoke under the CI opt-in, with a harness-injected test prefix and allocation marker; never on a developer's or the operator's machine.
- **Shared contract files:**
  - `docs/design/slice-6-contracts/schemas/vector.schema.json` belongs to WP01.
  - `docs/design/slice-6-contracts/surfaces.md` belongs to WP02.
  - The slice-1 catalogue, envelope and `coverage-delegation.json`, `freeze.md` and its pin, the frozen-id list and `contract-tests.md` belong to WP03.
  - `internal/buildgate/gates_test.go` belongs to WP04.

  If this WP needs a change in one of them, stop and report it; do not edit it.
- **Gates (lead rulings 18:01Z and 18:10Z), landed by WP04 as its first edit:**
  - new budget row `service` 1,300 for `internal/service`, reason `lead recalibration 2026-12-01 (8): 6b after the R1 fold`;
  - platform 1,550 and api 1,800, same reason;
  - install 5,800, reason `lead recalibration 2026-12-01 (7): 6b after plan`;
  - cli 4,450 (shared with 4a) and contract 1,200, unchanged.
- **Stay inside `owned_files`.** A small out-of-map edit needs a one-line rationale in the handoff.
- On any unexpected spec-kitty behaviour, stop and report the command, its output and `git status --short`.
- **Report the measured size per component** in the handoff. Run `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` and quote the lines for each component this WP changes, plus the total (tracking only), against the plan's estimate. If a gate would be crossed, stop and report the numbers; do not squeeze code to fit.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Objective

Finish the operator surfaces on a running bus:
- a store-scoped `install rollback` stops our controller, rolls back and starts it again, using the same journalled steps and finalizer as apply (E4);
- `install verify` reads a running controller's store stamp through `controller status` when, and only when, the store lock is held (E5);
- `install status` reports linger on Linux (E3).

## Context

**Depends on:** WP10. WP10 provides these, in files this WP must not edit:
- `internal/install/service_steps.go`:
  - "ours" detection: a unit record plus the manager reporting `active` or `activating`, with the executable and arguments read back;
  - the stop sequence: disable, stop, quiescence, a free store lock, journalled `controller_stopping`/`controller_stopped`;
  - the start sequence: `controller_starting` carrying the `prior_run:` baseline in `outcome`, then `controller_started`;
  - the resume rules.
- `internal/install/finalize.go`: the single finalizer. It records `finalizing {code, outcome: reason}`, runs the start steps, then closes. It also handles the shared close paths in `rollback.go`, `rollback_store.go` and `compensate.go`.
- `internal/install/live.go`: the authenticated `controller status` read through the operator's configured client (`cli.Client.Call` with `Root`), returning `{format, binary_format, generation, version}` or an error.
- The journal step names, the `controller` effect and the completed `result` enum (`journal.go`; schema from WP03).

If any of these is missing or has a different shape, stop and report; do not re-implement it here.

Relevant plan sections:
- plan.md "E4: stop and start around store-scoped updates", "E5: live verify", "E3: linger";
- the R1 dispositions R1-3, R1-4 and R1-6, and the notes on E5;
- R2-2, R2-3 and R2-5;
- R3-1 and R3-2;
- research.md items 17, 26-28, 33, 39, 41-43, 48 and 49;
- the documented limits in the spec amendments of 18:10Z. Rollback to a pre-6b release while our unit is active is a documented limit, and the manual step is `controller stop` with the 6b installer first.

Facts on main (70f03056):
- `rollback_cmd.go:182` builds a rollback journal whose `Resume.Executable` comes from the original apply's journal (`origin.Resume.Executable`). R1-6 changes this.
- `verify.go` runs `checkInstalledBinary`, whose child `controller migrate --plan` finds the store held (`storage.ErrServerRunning`) and maps that to `busy` (retry 1).
- `status.go` reports `current`, `previous` and the open operation.

### Subtask T045: `install rollback` with our controller (E4), and its own writer (R1-6)

**Purpose**: a store-scoped rollback on a running bus behaves exactly like a store-scoped apply on one: stop ours, run the 6a rollback steps, start it, confirm readiness, journal every step.

**Steps**:
1. **Retained writer (R1-6).**
   - At rollback `begin`, call the existing `retainInstaller(root)` for the **running** executable, and record that path as `Resume.Executable`. Do not copy `origin.Resume.Executable` from the apply's journal.
   - The resume command, the `data.resume` member and the restart and `controller start` next-step commands all name this retained 6b installer, never `current/agent-bus`.
   - The apply's journal is still the source of the plan and the migration facts.
2. **Preflight ownership.**
   - When the rollback plan has a bus root (case (b), or case (a) with a recorded root), ask WP10's helper whether the unit is ours and `active` or `activating`. Activation pending includes systemd `auto-restart`, Windows `Queued`, and the launchd throttle wait (R3-1).
   - An `unknown` manager state is refused before any effect: `service_unverified`, `action: "stop"`, nothing changed.
   - Not ours, with the store held: return `busy` with `data.reason: "controller_running"` and no journal effect, as apply does.
   - Ours: the rollback plan carries the `controller` member (`{unit, manager}`), and the rollback digest covers it (CR-1). A change between approval and run is `approval_stale` before any effect.
3. **Sequence.** After the approval and preflight checks (`previous_release_incomplete` and `no_previous_release` stay pre-stop refusals that need no restart):
   - `controller_stopping`;
   - stop (through WP10);
   - `controller_stopped`;
   - 6a's rollback steps (`rolling_back`, `restoring_store`, `rollback_store_restored`, `rollback_switched`, `rollback_verified`), all unchanged;
   - the finalizer: `finalizing {code, outcome}`, then `controller_starting` (with the `prior_run:` baseline), start and readiness, `controller_started`, close.
4. **Terminal codes go through the finalizer**: `ok` / `restart_required` (no longer returned when ours), `rollback_unverified` with `store_written` or `snapshot_unusable`, `previous_release_incomplete` after a stop, and post-stop `approval_stale`. Only the results that leave the operation open skip the start: `rollback_unverified` with `interrupted` or `store_busy`, and `update_incomplete`. Their `effects` keep `controller`.
5. **Result when ours and healthy:** `ok`, with `data.controller {code: "ok", command}`. If the restart is not confirmed, the result is `service_unverified` (`action: "start"`, next step the retained installer's `controller start` command), and the rollback itself stands.
6. **Resume:**
   - the identical command, run through the retained installer, reads the journal;
   - `controller_stopping` without `controller_stopped` re-runs the whole stop sequence;
   - `controller_starting` without `controller_started` re-runs the start sequence against the **persisted** baseline (R3-2);
   - `finalizing` without close finishes with the recorded code and reason (R2-3).

**Files**: `internal/install/rollback_cmd.go` (+60-110).

**Validation**: T048 crash and writer tests; the per-id runner on every 6a `in-rollback-*` id (unchanged behaviour when no unit is recorded).

### Subtask T046: live verify (E5)

**Purpose**: `install verify` works on a running bus without opening the locked store.

**Steps**:
1. Keep 6a's checks exactly: the open-journal check (`pendingInstall`), the pointer and pointer-record agreement, the previous-release digest checks, and the after-read re-check of the pointer, the record and the journal.
2. Select the live path **only on actual lock contention**: probe the store lock with `storage.LockRoot` and release it at once.
   - When the lock is free, run today's strict check (`checkInstalledBinary`).
   - When the probe returns `storage.ErrServerRunning`, or the child reports `busy` (a race), take the live path.
3. **Live path.** Call WP10's `live.go` read for the recorded bus root.
   - Success with `format == binary_format == record.Current.StoreFormat`: `ok` with `data: {current, live: {format, binary_format, generation, version, current}}`. Here `live.current` is `version == record.Current.Version`. A running controller on another version still verifies (the formats match), and `live.current` false tells the operator; the binary-only case reports the restart elsewhere.
   - A read that succeeds with mismatched formats: `release_invalid`.
   - A read that fails (the client is not configured for this bus, the credential is missing, an insecure endpoint, a timeout): `busy` with `RetryAfter = 1`, as today. Never claim `ok` without a live read.
4. The after-read consistency checks run after the live read too.

**Files**: `internal/install/verify.go` (+40-70).

**Validation**: T048 fake-status tests; the per-id runner `in-verify-ok`, `in-verify-altered` (unchanged) and `in-verify-live` (harness server running, recorded bus root).

### Subtask T047: linger in `install status` (E3)

**Purpose**: the operator on Linux learns whether the bus survives logout, with the exact command, and install never changes it.

**Steps**:
1. On Linux only (`runtime.GOOS == "linux"`), add `data.linger` from `service.Linger()` (WP08): `{enabled: bool, command: "loginctl enable-linger <user>"}`.
   - Add it to both the `ok` and the `update_incomplete` data.
   - Omit the member entirely on macOS and Windows.
2. If `service.Linger()` cannot determine the user, omit the member rather than guessing. No new code is involved.
3. Nothing in install runs `loginctl` or writes under `/var/lib/systemd`.

**Files**: `internal/install/status.go` (+20-40).

**Validation**: T048 tests; the per-id runner `in-status-ok` (on Linux, the vector's schema allows the optional member; its value is not asserted).

### Subtask T048: tests

**Purpose**: prove the normal-use paths and the recovery points.

**Steps** (in `rollback_cmd_test.go`, `verify_test.go` and `status_test.go`, using WP08's fake manager and counting runner, and temporary roots only):
1. **Crash between stop and start.** Kill the rollback with checkpoint hooks:
   - after `controller_stopped`;
   - after `finalizing` (before `controller_starting`);
   - after `controller_starting` (before `controller_started`).

   After each, `install status` reports the open operation with `controller` in `effects` and the resume command. Re-running that command finishes: the controller is started once, the persisted baseline is used, and the closed journal validates against the WP03 schema with the recorded terminal code and reason.
2. **Writer.** An apply journal whose `Resume.Executable` names an older retained installer, then `install rollback` by the 6b binary: the rollback journal's `Resume.Executable` is the 6b retained copy, and the `controller start` next step names it.
3. **Not ours.** The store held with no record gives `busy` with `controller_running`, zero manager calls and no journal effect.
4. **Activation pending.** A fake `activating` unit (an auto-restart, `Queued`, or a launchd throttle wait) is quiesced before any rollback effect. A fake `unknown` gives a refusal with nothing changed.
5. **Live verify**, with a fake `live.go` read injected through a package variable that WP10 provides (or a test server): matching formats give `ok` with `live`; mismatched formats give `release_invalid`; a read error gives `busy` with retry 1; a free lock takes the strict path and the fake is never called.
6. **Linger** on Linux, on and off through `service.Linger` with an injected path; other OSes have no member.

**Files**: tests only.

**Validation**: `go test ./internal/install -count=1` passes on 3 OSes in PR CI.

## Exact vector ids

- Per-id runner (this WP): `in-verify-live`, `in-verify-ok`, `in-verify-altered`, `in-status-ok`, `in-apply-interrupted`, `in-rollback-flip`, `in-rollback-restore`, `in-rollback-store-written`, `in-rollback-snapshot-altered`, `in-rollback-wrong-store`, `in-rollback-previous-altered`, `in-rollback-none`, `in-rollback-no-yes`, `in-rollback-interrupted`.
- Proven on PR CI in WP12 (a real manager): `in-rollback-service-restart`.

## Definition of Done

- A scoped rollback with our unit active or activating stops, rolls back, starts and confirms through WP10's steps and finalizer. Every terminal path closes through the finalizer, except the open ones.
- A rollback journal names its own running 6b executable as the resume and service-control writer.
- Live verify is used only on lock contention and keeps 6a's checks. `ok` needs a successful live read with matching formats.
- `install status` reports `data.linger` on Linux only; nothing runs `loginctl`.
- T048's tests pass; every listed vector id passes the per-id runner; all 6a ids are unchanged.
- The measured install size is reported against 5,800, with the running total.

## Acceptance commands

```bash
export GOTOOLCHAIN=go1.27.4
gofmt -l .
go vet ./internal/install && go test ./internal/install -count=1
GOOS=windows go vet ./internal/install
GOOS=darwin go vet ./internal/install
go run ./cmd/contract-test validate docs/design/slice-6-contracts
go build -o <notes>/agent-bus-6b ./cmd/agent-bus
mkdir -p <notes>/format2 && git archive "$FORMAT2_PIN" | tar -x -C <notes>/format2
(cd <notes>/format2 && go build -o <notes>/agent-bus-format2 ./cmd/agent-bus)
go run ./cmd/contract-test run --cli <notes>/agent-bus-6b --secondary-bin <notes>/agent-bus-format2 \
  --only in-verify-live,in-verify-ok,in-verify-altered,in-status-ok,in-apply-interrupted,in-rollback-flip,in-rollback-restore,in-rollback-store-written,in-rollback-snapshot-altered,in-rollback-wrong-store,in-rollback-previous-altered,in-rollback-none,in-rollback-no-yes,in-rollback-interrupted \
  docs/design/slice-6-contracts
go run ./internal/buildgate/vectorgate --bin <notes>/agent-bus-6b --secondary-bin <notes>/agent-bus-format2 \
  --select all-ci-local --require-zero-gaps docs/design/slice-6-contracts
go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$' -v -count=1
```

`<notes>` is a durable working directory outside the repository; `FORMAT2_PIN` is the value in `.github/workflows/ci.yml`. The vectorgate line runs the local selection, which excludes the real-manager vectors.

## Size

- install: +125 to +230 in this WP, against a gate of 5,800.
- The running estimate: 4,620 at main, plus WP09 (+180-270) and WP10 (+300-460), then this WP, gives 5,225 to 5,580 (220 spare at the high end).
- Report the measured install lines and the total (tracking only). If install would cross 5,800, stop and report; do not squeeze.

## Risks

- **Hidden closes.** A terminal path in `rollback_cmd.go` that still calls `u.close` directly after a stop would close with the controller down. Every close after `controller_stopping` must go through the finalizer; grep for `u.close(` in this file.
- **Writer regression.** Retaining a new installer copy must not change a 6a resume. Only new rollback journals use the new writer; an open 6a-style rollback journal resumes as before.
- **The live path masking a real fault.** Only `ErrServerRunning` or a child `busy` may select it; any other strict-check failure stays `release_invalid`.
- **Linger on non-Linux.** The member must be absent, not `null`.

## Reviewer Guidance

- Check that the rollback's ownership, stop, start and finalizer calls are WP10's, not re-implemented.
- Check the persisted `prior_run:` baseline is reused on resume (R3-2) and that an `unknown` state refuses before effects (R3-1).
- Check that `verify.go` still performs every 6a check around the live read and never returns `ok` without one.
- Check that no manager output or environment value appears in results, errors or test logs.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP11 --agent <name> --mission slice-6b-service-01M8SBHG
```
