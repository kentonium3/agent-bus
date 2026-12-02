---
work_package_id: WP10
title: 'E4 apply: live plan, controller journal steps, finalizer, shared close paths, binary-only units'
dependencies:
- WP09
requirement_refs:
- FR-006
- FR-007
- NFR-005
- SC-003
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: de8c70b89f07b9ce3dd033837e29e002191cf635
created_at: '2026-12-02T01:26:50.355549+00:00'
subtasks:
- T039
- T040
- T041
- T042
- T043
- T044
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/live.go
- internal/install/live_test.go
- internal/install/service_steps.go
- internal/install/service_steps_test.go
- internal/install/finalize.go
- internal/install/finalize_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/apply.go
- internal/install/apply_test.go
- internal/install/plan.go
- internal/install/plan_test.go
- internal/install/approval.go
- internal/install/approval_test.go
- internal/install/journal.go
- internal/install/journal_test.go
- internal/install/live.go
- internal/install/live_test.go
- internal/install/service_steps.go
- internal/install/service_steps_test.go
- internal/install/finalize.go
- internal/install/finalize_test.go
- internal/install/rollback.go
- internal/install/rollback_test.go
- internal/install/rollback_store.go
- internal/install/rollback_store_test.go
- internal/install/compensate.go
- internal/install/compensate_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP10: E4 apply: live plan, controller journal steps, finalizer, shared close paths, binary-only units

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

Make a store-scoped `install apply` safe on a running bus (E4). When the scoped bus's controller is ours (a recorded unit that the manager reports `active` or `activating`), apply:

1. plans from a live `controller status` read;
2. stops the controller after staging, with journalled intent;
3. checks the store under the lock against the approved stamp (a generation floor);
4. runs 6a's switch, migrate and check, or its rollback;
5. starts the controller again through one finalizer that owns every terminal result.

A binary-only apply restarts nothing; when any of our units is active, it returns `restart_required` listing them.

## Context

**Depends on:** WP09, which in turn needs WP03 (the widened schemas, vectors and codes), WP07 (`service.Manager`) and WP08 (`service` records and waits).

From WP07 and WP08 this WP uses:
- `service.Manager` with `Active`, `Start` (enable, then start) and `Stop` (disable, then stop);
- the states `active`, `activating` (systemd `auto-restart`, Windows `Queued`, and a launchd throttle wait: loaded, no pid, unsuccessful last exit) and `unknown`;
- `service.Lookup(installRoot, bus)`, `service.List(installRoot)` and the registered-executable read-back (`SameCommand`);
- `service.WaitStopped`, `service.GracefulStop` (Windows), `service.WaitReady(ctx, m, unit, bus, baseline, deadline)`, and the run record that `PreLaunchCheck` and `WaitReady` read.

From WP09 it uses:
- the ownership check (record plus matching registered command);
- the deadline helper;
- the `controller start` command renderer that names the retained installer (`restart.go`/`render.go`, the R1-6 seam).

Call those; do not re-implement them here.

The decisions behind this WP, in plan.md and research.md:
- **R1-1 floor (accepted by the lead, 18:10Z; R2-1 rejected):** a normal bus write between approval and stop is accepted by design. The approval covers the release, the scope, the store format and the store identity, not the absence of ordinary writes.
- **R1-2:** disable before stop, then confirm quiescence. A resume re-runs the whole unfinished sequence.
- **R1-4:** one finalizer owns every terminal result after `controller_stopping`.
- **R1-6:** journals get **no new members** (6a decodes with `RejectUnknownMembers`); only new step names, the effect `controller` and result values.
- **R2-2 and R3-1:** an activation-pending unit is ours and is quiesced; `unknown` refuses before any effect.
- **R2-3:** `finalizing` keeps the code in `code` and the reason in `outcome`.
- **R2-7:** the shared close paths (`rollback.go`, `rollback_store.go`, `compensate.go`) and the apply-final-start interleaving test live here.
- **R3-2:** `controller_starting.outcome` holds the readiness baseline, and a replay reuses it.

WP11 builds `install rollback`, verify and status on this WP's `service_steps.go` and `finalize.go`.

### Subtask T039: The live plan and its digest (`live.go`, `plan.go`, `approval.go`)

**Purpose**: plan a store-scoped update while our controller runs, with a stable digest across the stop.

**Steps**:
1. `live.go`: `readLiveStamp(ctx, bus) (storeStamp, error)`. Call `cli.Client.Call(ctx, cli.Request{Operation: "controller.status", Root: bus})` with the operator's configured client, as `install configure` set it up. From the reply take `data.store.format` and `data.store.generation`, and `scope.origin` as `BusOrigin`. Take `hat` from `<bus>/endpoint.json` (the existing endpoint reader in `controller.go`). Validate that the reply is `ok` and that `scope.origin` equals the endpoint's origin.
2. A failed status read (transport error, `credential_missing`, `insecure_endpoint`, a non-`ok` code) returns `busy` with `retry_after` 1 and `data.reason: "status_unreadable"`.
3. `probePlanStore` (plan.go): keep 6a's path when `storage.LockRoot` succeeds (try, then release). When the lock is held:
   - **ours** (`service.Lookup` finds a record, the read-back matches, and `Active` reports `active` or `activating`): use `readLiveStamp`, and add the plan member `controller: {unit, manager}`. The generation stays **required**; it is the floor.
   - **not ours**: `busy` with `data.reason: "controller_running"`, before any effect. Today's refusal, now explained.
4. `approval.go`: the digest's canonical object includes `controller` when present (RFC 8785; omit the member when absent, so 6a digests are unchanged).
5. Apply's preflight recomputes the plan the same way, so the digest matches while the unit is still active. If the unit became inactive between plan and apply, the digest changes and the result is `approval_stale` (as 6a).

**Files**: `live.go` (new, ~50-70), `plan.go` (+20-35), `approval.go` (+5-10).

**Validation**: Go tests with a fake status reply (ok, wrong origin, `credential_missing`); a plan with our fake unit active carries `controller` and the live generation; a 6a plan's digest is byte-identical to before; not ours gives `busy` with `controller_running`.

### Subtask T040: Controller journal steps and the stop and start sequences (`journal.go`, `service_steps.go`)

**Purpose**: journal every service effect intent-first, and make a resume finish whichever sequence was unfinished.

**Steps**:
1. `journal.go`: accept the step names `controller_stopping`, `controller_stopped`, `finalizing`, `controller_starting` and `controller_started`, and the effect `controller`. **Add no struct member**: the unit name comes from the plan's `controller` member, and every value goes into the existing `outcome` and `code` fields. Extend `validApplyStepNames` and `observedEffects` so `controller` is reported while `controller_stopping` is recorded without `controller_started`.
2. `service_steps.go`, `stopOurController(ctx, u)`. Use WP09's in-package helpers for the manager part: `stopUnit` (on Windows: `GracefulStop` first, then `m.Stop`, then `WaitStopped`) and `startUnit`. These wrappers add only the journal records and checkpoints, and must not redefine WP09's names:
   - a. Record `controller_stopping` with `outcome` = the prior state (`active` or `activating`), and add the effect `controller`.
   - b. Checkpoint `before controller stop`.
   - c. `m.Stop` (disable, then stop). On Windows use `service.GracefulStop` (a stop request bound to the run id; forced after the wait).
   - d. `service.WaitStopped`: quiescence means not `active` and not `activating`, and the store lock is free. `unknown` from the manager refuses before any effect (below).
   - e. Record `controller_stopped`, whose `outcome` is the stop kind (`graceful`, `unclean` or `forced`).
   - f. Checkpoint `after controller stopped`.
3. `startOurController(ctx, u)`:
   - a. Read the run record's `run_id`, or none, as the baseline. **If `controller_starting` is already recorded, reuse its baseline** (R3-2) instead of re-reading it.
   - b. Record `controller_starting` with `outcome` = `prior_run:<id>` or `prior_run:none`.
   - c. Checkpoint `before controller start`.
   - d. `m.Start` (enable, then start).
   - e. `service.WaitReady(ctx, m, unit, bus, baseline, deadline)`. No `PreLaunchCheck` here: our own unit was stopped by us, and on replay a running matching instance must be confirmed, not refused.
   - f. Record `controller_started` with `code` = `ok` or `service_unverified`, and drop the effect `controller`.
   - g. Checkpoint `after controller started`.
4. Where they run:
   - The stop runs after 6a's `staged` step and its verification, and before `LockRootForEvidence` in `stageAndSwitch`.
   - The start runs only from the finalizer (T041), after the store lock is released.
   - Neither ever holds the store lock during a manager wait.
5. **Resume rules** (R1-2): when an open journal is resumed with the identical command:
   - if `controller_stopping` is recorded and `controller_stopped` is not, re-run the whole stop sequence (disable, stop, confirm), **whatever state is observed**;
   - if `controller_starting` is recorded and `controller_started` is not, re-run the whole start sequence with the recorded baseline;
   - if `finalizing` is recorded, go straight to the finalizer with its recorded code.
6. **R3-1:** before the first update effect, an `unknown` state (the adapter cannot classify the job, for example an unparseable launchd `print`) closes the operation through the finalizer with `service_unverified`, `action: "stop"`, having changed nothing. A launchd throttle wait (loaded, no pid, unsuccessful last exit) arrives as `activating` and is quiesced like any active unit.

**Files**: `journal.go` (+10-20), `service_steps.go` (new, ~90-140).

**Validation**: fake-manager tests: the step order and outcomes; resume after an interruption between disable and stop, and between stop and confirm; a pending systemd `auto-restart` when apply enters; the launchd throttle wait; `unknown` refuses with nothing changed.

### Subtask T041: One finalizer and the shared close paths (`finalize.go`, `apply.go`, `rollback.go`, `rollback_store.go`, `compensate.go`)

**Purpose**: no terminal result after a stop can close the journal while the controller is still stopped (R1-4), and a crash at any point replays to the same operator response (R2-3).

**Steps**:
1. `finalize.go`: `func (u *applySession) finish(ctx, decision) (contract.Result, error)`.
   - `decision` holds the terminal code, its reason (for example `store_written`, `snapshot_unusable`, `interrupted`), the refusal or result data, and whether a stop happened.
   - When `controller_stopping` is recorded:
     - a. record `finalizing` with `code` = the terminal code and `outcome` = the reason (empty when none);
     - b. run `startOurController`;
     - c. close the journal with the terminal code;
     - d. return the terminal result with `data.controller` = `{code, command}`, where `code` is `controller_started.code` and `command` is WP09's `controller start` command.
   - When no stop happened, close as 6a does.
2. Success with a ready restart: `ok`. Scoped apply no longer returns `restart_required` when the controller is ours.
3. Success with the restart not confirmed: close with `service_unverified` (`action: "start"`, next step the `controller start` command). The update stays applied.
4. Convert every terminal close after `controller_stopping` to `finish`. Grep `u.close(` in `apply.go`, `rollback.go`, `rollback_cmd.go`, `rollback_store.go` and `compensate.go`; `rollback_cmd.go` is WP11's: do not edit it; WP11 converts its closes to `finish` (list them in the handoff). That covers:
   - `refuseStoreWrite` (`rollback_store.go`): **return a decision** (`rollback_unverified`, reason `store_written`) instead of closing;
   - `post_switch_check_failed` (`rollback.go` `rollbackFailedApply`);
   - first-install compensation (`compensate.go`);
   - `snapshot_unusable`, `previous_release_incomplete` and `staging_*` after the stop;
   - post-stop `approval_stale` (T042);
   - the `busy` close in `stageAndSwitch`, which can occur only before any stop; keep it, but route it through `finish` for uniformity.
5. **Open results** (`interrupted`, `store_busy`, `update_incomplete`) do not call the finalizer. The operation stays open with the controller stopped and `controller` in `effects`; `install status` shows it with the resume command.
6. Replay after a crash at `finalizing`: the identical command reads the recorded `code` and `outcome`, rebuilds the same decision, finishes the start and close, and returns the same code, data and next step as an uninterrupted run would.

**Files**: `finalize.go` (new, ~60-90); `apply.go`, `rollback.go`, `rollback_store.go` and `compensate.go` (+30-60 in total).

**Validation**: a closed journal from each terminal path validates against the widened `local.update-journal:1` schema (WP03); its `result` value is in the completed enum; crash tests (T044) show identical responses.

### Subtask T042: The check under the lock after the stop (`apply.go`)

**Purpose**: bind the approval to the store's identity while accepting ordinary writes (R1-1; lead 18:10Z).

**Steps**:
1. After `controller_stopped`, take `storage.LockRootForEvidence(bus)` and read `Evidence()` as 6a does.
2. With `controller` in the plan, compare: `format`, `hat` and `bus_origin` equal to the plan's store stamp, **and** `generation` ≥ the plan's generation. A normal write between approval and stop is accepted by design (lead 18:10Z). Without `controller`, keep 6a's exact digest comparison.
3. On a mismatch: release the lock, then `finish` with `approval_stale` (the controller is started first), returning a fresh plan in `data` as 6a does.
4. Record the full locked stamp in 6a's `migrating` intent (unchanged), so migration recovery and rollback (b) never depend on the plan's generation.

**Files**: `apply.go` (+15-30).

**Validation**: a fake write that raises the generation during staging is accepted, and the apply completes; a store replaced by one with a lower generation (same hat and origin) gives `approval_stale` with the controller started again; a hat or origin change gives `approval_stale`.

### Subtask T043: Binary-only apply with our units active

**Purpose**: the lead's Q2 ruling (18:01Z): report and restart nothing.

**Steps**:
1. After a binary-scope apply closes, call `service.List(installRoot)`. For each record, read `Active`. Keep units that are `active` or `activating` and pass the read-back check.
2. If any are kept, return `restart_required` with `data.restart.units` = `[{unit, bus_root, command}]`, where `command` is WP09's `controller start --root <bus> --install-root <root> --restart` rendered through the retained installer. `next_step.command` is that command when there is exactly one unit and it is 300 characters or fewer (6a's rule), else null.
3. Otherwise `ok` as today. Never stop or start a unit here.

**Files**: `apply.go` (+15-25).

**Validation**: fake-manager tests with zero, one and two active units, and with an inactive unit (`ok`). No manager mutation is called (a counting fake runner).

### Subtask T044: Crash, interleaving and replay tests

**Purpose**: prove SC-003 and the R1-3, R3-1 and R3-2 behaviour.

**Steps**:
1. Crash tests through the `applyCheckpoint` hook at `before controller stop`, `after controller stopped`, `before controller start` and `after controller started`, and after each finalizer decision (`finalizing` recorded, start not finished). Each re-run of the identical command must finish with the same response, and the controller started.
2. The apply-final-start interleaving: a paused fake manager during apply's final start, and a concurrent `controller stop` (WP09). Stop must wait on `install.lock`, and neither may undo the other.
3. Apply entering during a launchd throttle wait (fake `print`: loaded, no pid, non-zero last exit). The unit is quiesced before any effect, and `unknown` refuses.
4. R3-2:
   - a healthy run B, published after start and before `controller_started` was durable, is confirmed on replay with the persisted baseline;
   - a fresh launch replacing a stale run A is not accepted while only A's record is present.
5. Each terminal path's closed journal is validated against the WP03 schema.
6. Every 6a vector this WP owns still passes (below).

**Files**: the `*_test.go` files listed in `owned_files`.

**Validation**: `go test ./internal/install -count=1` passes on 3 OSes.

## Exact vector ids

- **Per-id runner (this WP):** `in-apply-service-unmanaged`, and every 6a id: `in-apply-first`, `in-apply-no-yes`, `in-apply-stale`, `in-apply-stale-store`, `in-apply-stale-root`, `in-apply-unchanged`, `in-apply-downgrade`, `in-apply-migrate`, `in-apply-store-busy`, `in-apply-interrupted`, `in-plan-ok`, `in-plan-no-pin`, `in-plan-pin-mismatch`, `in-plan-pin-malformed`, `in-plan-pin-uppercase`, `in-plan-manifest-invalid`, `in-plan-unsupported-platform`, `in-plan-source-not-allowed`, `in-plan-source-unreachable`, `in-install-root-unsafe`, `in-stage-artefact-mismatch`, `in-stage-io`, `in-check-failed-flip`, `in-check-failed-restore`, `in-first-install-compensated`.
- **On PR CI (proven in WP12, real manager):** `in-plan-live`, `in-apply-service-restart`, `in-apply-binary-unit-active`, `in-apply-service-stale-store`.

## Definition of Done

- T039 to T044 are done and recorded with `mark-status`.
- Scoped apply with our controller returns `ok` after a confirmed restart, `service_unverified` when the restart is not confirmed, and the 6a failure code with `data.controller` on a failure.
- No new journal members; a closed journal from every terminal path validates.
- Crash, interleaving and replay tests pass; every listed vector id passes with the per-id runner.
- The size report shows install within 5,800.

## Acceptance commands

```bash
export GOTOOLCHAIN=go1.27.4
gofmt -l .
go vet ./internal/install
go test ./internal/install -count=1
go test ./... -count=1
go build -o <notes>/agent-bus-6b ./cmd/agent-bus
# the previous release: the pinned format-2 build, as in 6a
mkdir -p <notes>/format2 && git archive "$FORMAT2_PIN" | tar -x -C <notes>/format2
(cd <notes>/format2 && go build -o <notes>/agent-bus-format2 ./cmd/agent-bus)
go run ./cmd/contract-test run --cli <notes>/agent-bus-6b --secondary-bin <notes>/agent-bus-format2 \
  --only in-apply-service-unmanaged,in-apply-first,in-apply-no-yes,in-apply-stale,in-apply-stale-store,in-apply-stale-root,in-apply-unchanged,in-apply-downgrade,in-apply-migrate,in-apply-store-busy,in-apply-interrupted,in-plan-ok,in-plan-no-pin,in-plan-pin-mismatch,in-plan-pin-malformed,in-plan-pin-uppercase,in-plan-manifest-invalid,in-plan-unsupported-platform,in-plan-source-not-allowed,in-plan-source-unreachable,in-install-root-unsafe,in-stage-artefact-mismatch,in-stage-io,in-check-failed-flip,in-check-failed-restore,in-first-install-compensated \
  docs/design/slice-6-contracts
go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$' -v -count=1
```

`<notes>` is a durable notes directory outside the repository; `FORMAT2_PIN` is the value in `.github/workflows/ci.yml`. Real-manager ids are not run locally.

## Size

- install: +300 to +460 against 5,800.
- Report the running install total after WP09 (plan R2 estimate: 4,620 + 180-270 from WP09, then + this WP, so 5,100 to 5,350 after WP10, before WP11's +125-230).
- Other components: none expected.

## Risks

- **Routing every close through the finalizer** touches 6a's rollback code. Every 6a vector in the list above must still pass unchanged.
- **Adding a struct member to the journal** would break a 6a installer reading closed history (R1-6). Use `outcome` and `code` only.
- **Re-reading the baseline on replay** would reject a healthy run B. Always reuse the recorded `prior_run:`.
- **Holding the store lock across a manager wait** would deadlock the readiness probe (the controller needs the lock). Release it before `startOurController`.
- **The live plan depends on the operator's client** being configured for this bus. Otherwise the result is `busy` with `status_unreadable`, a documented limit until 6c.

## Reviewer Guidance

- Check that every terminal path after `controller_stopping` goes through `finish`, with no stray `u.close(` left in the owned files.
- Check the resume rules re-run whole sequences regardless of the observed state, and that the baseline comes from the journal on replay.
- Check the floor comparison (format, hat, origin equal; generation ≥) and that 6a's exact comparison is unchanged without `controller`.
- Check that the binary-only path never calls `Start` or `Stop`.
- Check that no manager output or environment value reaches a result, an error or a log.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP10 --agent <name> --mission slice-6b-service-01M8SBHG
```
