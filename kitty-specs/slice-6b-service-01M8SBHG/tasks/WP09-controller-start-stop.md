---
work_package_id: WP09
title: controller start and controller stop; ownership; the restart seam
dependencies:
- WP08
requirement_refs:
- FR-003
- FR-004
- FR-005
- FR-013
- SC-004
- SC-005
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: 541be77f0bccfb58bac7d603cb6ae6d37193de69
created_at: '2026-12-02T00:56:36.207574+00:00'
subtasks:
- T035
- T036
- T037
- T038
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/controller_service.go
- internal/install/controller_service_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/controller_service.go
- internal/install/controller_service_test.go
- internal/install/restart.go
- internal/install/restart_test.go
- internal/install/render.go
- internal/install/render_test.go
- internal/install/handlers.go
role: implementer
tags: []
tracker_refs: []
---

# WP09: controller start and controller stop; ownership; the restart seam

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

Build the operator commands `controller start` and `controller stop` in `internal/install`, on top of the `internal/service` primitives (WP07, WP08) and the CLI rows (WP05). Make `restart_required` name `controller start` through the retained installer (CR-4). Only a controller that install can prove is its own is ever stopped or started.

## Context

- **Plan sections:** "Start and stop semantics (WP07)" in plan.md, as amended by:
  - R1-3: the install lock across the whole command;
  - R1-5: ownership by the record plus the registered-command read-back; `other_install`;
  - R1-9 and R2-5: readiness identity; the listener pre-check only on a fresh launch;
  - R3-2: the readiness baseline;
  - the R2 and R3 documented limits: no takeover between install roots (6c); rollback to a pre-6b release needs a manual `controller stop` first.
- **Interfaces from earlier WPs** (read their prompts in `tasks/`):
  - WP07 `internal/service`: `Manager` (`Available`, `Register`, `Start`, `Stop`, `Active`, `Registered`, `Remove`), `ForOS(goos, runner)`, `Status{State, PID}`, `State`, `SameCommand(exec, args, wantExec, bus)`.
  - WP08 `internal/service`: `ResolvePrefix` (the guard, and the single entry point for unit names), `ReadRecord`, `WriteRecord`, `Lookup`, `List`, `PreLaunchCheck`, `WaitReady(..., baseline, deadline)`, `WaitStopped`, `GracefulStop`, `Linger`.
  - WP04: `Name`, `Render(goos, Unit)`, and the unrepresentable-path refusal.
  - WP05: the `define` rows, and `cli.RootReady`.
  - 6a (`internal/install`, existing): `normalizedInstallRoot`, `lockInstall`, `findOpenJournal`, `pendingInstall`, `readInstallPointer`, `pointerAgrees`, `(*applySession).verifyPrevious`, `installedBinaryNameFor`, `shellCommand`, `nextStepCommand`.
- **The response shapes** are WP03's `schemas/cli/controller.start.response.schema.json` and `controller.stop.response.schema.json`. Match them exactly. WP03's vectors are the black-box contract.
- **Depends on:** WP08, and transitively WP03 to WP07.
- **Depended on by:** WP10, which reuses the stop/start helpers inside apply. Keep the helpers that WP10 needs exported within the package, as small functions: `ourUnit`, `stopUnit`, `startUnit` (WP10 wraps them in its journalled `stopOurController` and `startOurController` in `service_steps.go`; do not define those two names here).

### Subtask T035: `controller start`

**Purpose:** register or refresh our unit, start it, and say `ok` only when the intended instance is ready (FR-003, FR-005).

**Steps** (`internal/install/controller_service.go`, handler `controllerStart(ctx, options, stdin)`):

1. **Options.**
   - `--root` is required (`usage_invalid` otherwise).
   - `--wait-seconds` is an integer from 1 to 300, default 30; anything else is `usage_invalid`.
   - `--restart` is a flag.
   - `--install-root` follows 6a's `normalizedInstallRoot` rules (`unsafe_location`, role `install_root`).
   - Resolve the bus root's physical path (`EvalSymlinks`, as `controller configure` does).
   - If the OS is not linux, darwin or windows: `unsupported`.
   - Create **one deadline**: now + wait + 5 s. Every manager call and poll below uses a context carrying it (R1-13, NFR-004).
2. **Guard first.** Call `service.ResolvePrefix(installRoot, busRoot)` before anything touches a manager. A refusal returns `usage_invalid`, with zero manager calls (R1-10, R2-6). Then derive the unit name through the guard's single entry point. The Windows `%` refusal (`usage_invalid`, `data.reason: "unrepresentable_path"`) also comes before any mutation.
3. **Install lock for the whole command (R1-3).**
   - Take `lockInstall(installRoot)` and hold it until the result is built, including the readiness wait.
   - Never hold the store lock across a wait: every store-lock check is a try-and-release probe.
   - This serializes `controller start` with apply, rollback and `controller stop`.
4. **Open operation.** If `findOpenJournal` finds one, return `pendingInstall(...)` (`update_incomplete`, with the resume command). Nothing is registered.
5. **Active release.** Check that `readInstallPointer` and `pointerAgrees` hold and that `verifyPrevious(record.Current)` passes (6a's pointer and digest checks). Otherwise `release_invalid`.
6. **Bus root.** No `<bus>/endpoint.json`: `root_not_found` (the slice-1 shape).
7. **Ownership (R1-5).**
   - `rec := service.Lookup(installRoot, busRoot)`.
   - **No record:**
     - If the store lock is held (the probe fails): `controller_unmanaged` with `data.reason: "not_ours"`. **Do not call the manager.**
     - Otherwise call `Available`. If the manager already knows a unit with this name (`Registered` succeeds), return `controller_unmanaged`, `other_install`; do not adopt it, because takeover is a documented limit (6c).
   - **Record present:**
     - Call `Available` (`service_unavailable` with `{manager, reason}` on failure).
     - Then call `Registered`. If the manager knows the unit and `SameCommand(exec, args, <install-root>/current/agent-bus[.exe], bus)` is false: `controller_unmanaged`, `other_install`.
     - If the manager does not know it, it will be re-registered in step 9.
     - If the store lock is held and our unit is neither `active` nor `activating`: `controller_unmanaged`, `not_ours`.
   - An `unknown` state from `Active`: `service_unverified` (`action: "start"`, `observed: "unknown"`), with nothing changed.
8. **Already running.** Our unit is `active` (or `activating`), its rendered digest equals the record's `content_sha256`, and `--restart` is absent:
   - Run `WaitReady` with the baseline `nil` (any matching run record counts) as a confirmation.
   - Ready: `unchanged`.
   - Not ready within the deadline: `service_unverified`.
   - **No `PreLaunchCheck` here**, because the instance is already running (R2-5). This also covers a re-run after a crash: `controller start` has no journal, so a healthy matching instance is confirmed as `unchanged`.
9. **Register or refresh (within this install root only).**
   - Render with `service.Render(runtime.GOOS, unit)`. The executable is `<install-root>/current/agent-bus[.exe]` (6a's `restartCommand` path; never PATH).
   - Register when any of these holds: the record is missing; the digest differs; the manager reports `absent`.
   - Then `WriteRecord` with `exec`, `file`, `content_sha256` and `registered_at`. `registered` is `new` (no record before) or `refreshed`.
   - A refreshed unit that is active is stopped first, with the T036 sequence.
10. **`--restart`** on an active, current unit: run the T036 stop sequence (with the deadline), then continue at step 11.
11. **Launch.**
    - Fresh launch only (the unit was not active before this command): `service.PreLaunchCheck(ctx, bus)`. If something already answers `health.ready`: `controller_unmanaged`, `listener_in_use`, and do **not** call `Start`.
    - Read the current `controller.run`, if any, to get the **baseline** (its `run_id`, or none). Keep it in memory and pass it to `WaitReady` (R3-2). There is no journal on this path; WP10 persists the baseline for the update path.
    - Call `m.Start` (enable, then start), then `WaitReady(ctx, m, unit, bus, baseline, deadline)`.
12. **Result.**
    - Ready: `ok`.
    - Otherwise: `service_unverified` with `{unit, action: "start", observed, waited_seconds, log}`.
    - `data` carries:
      - `unit` `{name, manager, file, bus_root, install_root}`;
      - `registered`;
      - `ready` `{generation}`;
      - `linger` (Linux, from `service.Linger()`, both `ok` and `unchanged`);
      - `log`: `journalctl --user -u <unit>` on Linux, the log path on macOS, null on Windows (kentonium3/agent-bus#88).
    - Path members use the existing contract encoding ("native_abs_path after kentonium3/agent-bus#87").

**Files:** `internal/install/controller_service.go` (new, about 120-170 lines for start and stop together).

**Validation (fake manager, through the WP07 runner seam; temporary roots with the harness-style allocation marker):**
- a fresh start: `ok`, a record written, `registered: "new"`, and the baseline passed;
- a second start: `unchanged`, and no `Start` call;
- an unknown executable: `other_install`, with zero mutations;
- the store held with no record: `not_ours`, and zero manager calls;
- a listener already answering before a fresh launch: `listener_in_use`, and no `Start`;
- readiness never reached: `service_unverified` within the deadline;
- an open journal: `update_incomplete`, and no record written;
- an empty install root: `release_invalid`.

### Subtask T036: `controller stop`

**Purpose:** stop our unit, keep it from starting at the next login, and say `ok` only when the store is free (FR-004).

**Steps** (`controllerStop` in the same file):

1. Options and the guard as in T035 steps 1 and 2. There is no release or journal check: stopping is always allowed.
2. **Hold `lockInstall`** for the whole command (R1-3).
3. `endpoint.json` missing: `root_not_found`.
4. **No record:** store lock free gives `unchanged` (`data.unit` null); held gives `controller_unmanaged`, `not_ours`. No manager call.
5. **Record present:**
   - `Available`, then `Registered`. If `SameCommand` is false: `controller_unmanaged`, `other_install`.
   - `Active`:
     - `unknown`: `service_unverified` (`action: "stop"`, `observed: "unknown"`), with nothing changed (R3-1).
     - `active` or `activating` (an auto-restart or throttle wait counts, per R2-2 and R3-1): run the stop sequence below.
     - Otherwise: call `m.Stop` anyway (idempotent; it disables autostart). Then a free store gives `unchanged`, and a held store gives `controller_unmanaged`, `not_ours`.
6. **Stop sequence** (helper `stopUnit(ctx, m, unit, bus, deadline) (stop string, observed, error)`, which WP10 reuses):
   - **Linux and macOS:**
     - `m.Stop` (disable, then stop; the manager sends SIGTERM, which the controller handles gracefully).
     - Then `WaitStopped`.
     - Then `stop` is `graceful` if the run record is gone, else `unclean`.
   - **Windows:**
     - `service.GracefulStop(ctx, m, unit, bus, deadline)` writes the run-bound stop request, and falls back to the forced stop at the deadline.
     - Then `m.Stop` (idempotent; it ensures the task is disabled).
     - Then `WaitStopped`.
   - Quiescent and the store free: `ok` with `data.stop` (`graceful`, `forced` or `unclean`).
   - The deadline passes first: `service_unverified` (`action: "stop"`).

**Files:** `controller_service.go`.

**Validation:**
- active to stopped: `ok` with `stop: "graceful"`, disabled;
- an activation-pending unit is quiesced;
- the Windows forced path reports `forced`;
- a leftover run record reports `unclean`;
- a held store with no record gives `not_ours`, with zero manager calls;
- `unknown` is refused before any effect;
- a stalled manager returns within the bound.

### Subtask T037: The restart seam

**Purpose:** `restart_required` names a command that exists in the release that wrote it (R1-6, CR-4).

**Steps** (`internal/install/render.go`, `restart.go`):

1. Add a pure helper, `controllerStartCommand(executable, installRoot, busRoot string, windows bool) string`. It returns `'<executable>' controller start --root <bus> --install-root <install-root>`, quoted with the existing `shellCommand` (sh or PowerShell, including smart quotes).
2. Change `restartCommand(installRoot, busRoot, windows)`, keeping its **signature** because `status.go`, `verify.go`, `apply.go` and `rollback_cmd.go` call it and belong to other WPs:
   - Its executable becomes the **retained installer** of the running binary: `<install-root>/installer/<sha256[:12] of os.Executable()>/agent-bus[.exe]`, if that copy exists. This is a pure read, with no copy in a read-only command.
   - Otherwise it is the resolved running executable.
   - **Never `current`**: after a rollback, `current` may name a pre-6b release without `controller start`.
   - It returns `controllerStartCommand(...)`.
   - `restartResult` keeps its signature and behaviour otherwise.
3. Add an exported-in-package helper, `unitRestartEntry(rec service.Record, windows bool) map[string]string`, giving `{unit, bus_root, command}` with `command` ending in ` --restart`. WP10 uses it to build `data.restart.units` for binary-only apply (lead ruling 18:01Z, Q2).
4. Update the restart and render tests for the new command text.
   - If a 6a vector asserts the literal `controller run` text, stop and report; that is WP03's file under CR-4.
   - Run `in-apply-migrate` and `in-verify-ok` with the per-id runner to confirm they bind the command as a variable.

**Files:** `render.go` (+15-25), `restart.go` (+5-10), and the tests.

**Validation:** the rendered command for a path with a space and an apostrophe runs through `sh -c` and `powershell -NoProfile -Command` in the existing render tests' style. The seam never contains `/current/`.

### Subtask T038: Handlers and interleaving tests

**Steps:**

1. In `internal/install/handlers.go`, add `"controller.start"` and `"controller.stop"` to `Handlers()`. Dispatch through package variables, as the 6a handlers do.
2. Interleaving tests (R1-3), with a fake manager whose `Start` blocks on a channel:
   - **start against apply opening a journal:** while `controller start` holds the install lock inside `Start`, an apply begun in another goroutine waits for `lockInstall` and does not open its journal until start returns. Conversely, with an open journal written first, start returns `update_incomplete` and never calls `Start`.
   - **stop against start:** a `controller stop` begun while start is paused in `WaitReady` waits for the lock, then stops the unit start brought up. The final state is stopped and disabled, and both results are truthful.
   - Wait on goroutines with channels and `sync.WaitGroup`. Wait on child processes by PID only.
   - The apply-final-start interleaving belongs to WP10.
3. Zero-mutation assertions: every refusal that comes before step 9 of T035 records zero `Register`, `Start`, `Stop` or `Remove` calls in the counting runner.

**Files:** `handlers.go` (+4-8), `controller_service_test.go` (new).

## Exact vector ids

Run with the per-id runner on the binary this WP builds:

```
svc-start-unmanaged,svc-stop-unmanaged,svc-stop-none,svc-start-manager-unavailable,svc-start-update-open,svc-start-no-release,svc-start-root-missing,svc-start-prefix-invalid,svc-start-wait-invalid,svc-start-listener-in-use,svc-start-path-unrepresentable
```

- `svc-start-manager-unavailable` runs on Linux only.
- `svc-start-path-unrepresentable` runs on Windows only; it reports its supported reason elsewhere.
- The real-manager ids `svc-start-stop`, `svc-start-other-install` and `svc-start-not-ready` are `service:ci-only`. Here they are covered by the fake-manager Go tests above; they are proven on PR CI in WP12. Never register a real unit locally.

## Definition of Done

- `controller start` and `controller stop` behave as T035 and T036 specify, with every result matching WP03's schemas.
- The install lock covers each whole command. The store lock is never held during a wait.
- The guard runs first, and its refusals cause zero manager mutations.
- The restart seam names the retained installer's `controller start`, never `current`.
- The 11 per-id vectors pass. Every 6a `in-*` id that this WP's files touch (`in-apply-migrate`, `in-verify-ok`) still passes.
- Measured sizes are reported: install, plus the total (tracking only).
- Each subtask is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Acceptance commands

```bash
gofmt -l .
GOTOOLCHAIN=go1.27.4 go test ./internal/install -count=1
GOTOOLCHAIN=go1.27.4 go test ./... -count=1
GOOS=windows GOTOOLCHAIN=go1.27.4 go vet ./internal/install
GOOS=darwin GOTOOLCHAIN=go1.27.4 go vet ./internal/install
bin_dir=$(mktemp -d)
GOTOOLCHAIN=go1.27.4 go build -o "$bin_dir/agent-bus" ./cmd/agent-bus
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test run --cli "$bin_dir/agent-bus" \
  --only svc-start-unmanaged,svc-stop-unmanaged,svc-stop-none,svc-start-manager-unavailable,svc-start-update-open,svc-start-no-release,svc-start-root-missing,svc-start-prefix-invalid,svc-start-wait-invalid,svc-start-listener-in-use,svc-start-path-unrepresentable \
  docs/design/slice-6-contracts
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test run --cli "$bin_dir/agent-bus" \
  --only in-apply-migrate,in-verify-ok docs/design/slice-6-contracts
GOTOOLCHAIN=go1.27.4 go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$' -v -count=1
```

## Size

| Component | Gate | Plan estimate for this WP |
|---|---|---|
| install | 5,800 | +180 to +270 (start/stop about 120-170; seam 20-35; handlers 4-8) |

Report the measured install lines and the total (tracking only). If install would cross 5,800, stop and report; do not squeeze code.

## Risks

- **Holding the store lock during a wait** would deadlock the controller's own open. Probe it, then release it.
- **Adopting a foreign unit.** Any path that registers over a manager-known unit without a matching record breaks R1-5. Refuse with `other_install`.
- **Pre-check on recovery.** Running `PreLaunchCheck` against an already-running instance of ours would reject it (R2-5). Use it only on a fresh launch.
- **The seam's executable** must not be `current`, and must not copy files in read-only commands such as status and verify.
- **Windows stop** is graceful only through the run-bound request. A forced stop must say `forced`.

## Reviewer Guidance

- Trace each refusal and check that it happens before any manager mutation. The counting runner shows zero mutations.
- Check that the lock covers the whole command, and the readiness wait in particular.
- Check that `WaitReady` receives the baseline read before `Start`, and that `unchanged` needs a matching instance.
- Check that the restart command points at the retained installer, with correct quoting.
- Check that the help text and the operation names match WP05's rows.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

The planning artifacts live on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. That branch consolidates into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand. Never rebase a lane: if asked to rebase, merge the mission branch into the lane instead.

Implementation command:

```bash
spec-kitty agent action implement WP09 --agent <name> --mission slice-6b-service-01M8SBHG
```
