---
work_package_id: WP02
title: 'Contract definitions without coverage: slice-6b surfaces, unit and run-record schemas, golden unit files'
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-013
- C-007
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: fda78e24712bd8dacc3c610326f48e706958447a
created_at: '2026-12-01T18:47:51.465142+00:00'
subtasks:
- T006
- T007
- T008
- T009
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-6-contracts/
create_intent:
- docs/design/slice-6-contracts/schemas/local/service-unit.schema.json
- docs/design/slice-6-contracts/schemas/local/controller-run.schema.json
- docs/design/slice-6-contracts/units/systemd.service
- docs/design/slice-6-contracts/units/launchd.plist
- docs/design/slice-6-contracts/units/task.xml
- internal/contracttest/gates/slice6b_definitions_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-6-contracts/README.md
- docs/design/slice-6-contracts/surfaces.md
- docs/design/slice-6-contracts/schemas/local/service-unit.schema.json
- docs/design/slice-6-contracts/schemas/local/controller-run.schema.json
- docs/design/slice-6-contracts/units/systemd.service
- docs/design/slice-6-contracts/units/launchd.plist
- docs/design/slice-6-contracts/units/task.xml
- internal/contracttest/gates/slice6b_definitions_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Contract definitions without coverage: slice-6b surfaces, unit and run-record schemas, golden unit files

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

Write the slice-6b contract definitions that carry no code coverage obligation: the "Slice 6b" section of the slice-6 surfaces text, the two new machine-record schemas, the three golden unit files, the README rows, and a small Go test proving that the goldens and schemas are present and load. Everything later builds against these texts.

## Context

The plan's "Contract" section, "Unit contents (E6)", and the R1, R2 and R3 revisions define what these files say. WP03 then adds the coverage-bearing pieces: the three catalogue codes, the `controller.start` and `controller.stop` response schemas, the CR-1 widenings, the vectors and the freeze rows. Keep those pieces out of this WP, so `go test ./...` and `contract-test validate` stay green after it lands.

- **Depends on:** WP01. Its vector-schema extension and harness names (`unit_inspect`, `unit.prefix`, `service.runtime_dir`, `service:ci-only`, the allocation marker and the `capability_absent` outcome) are what surfaces.md describes.
- **Depended on by:** WP03 (codes, response schemas and vectors cite this text), and WP04 and WP07 (rendering and goldens).
- **No dependency on kentonium3/agent-bus#87 (lead 18:10Z).** Path members that the OS consumes keep the existing contract encoding. They are marked "native_abs_path after kentonium3/agent-bus#87" and switch at integration, with a freeze note.

### Subtask T006: The "Slice 6b" section of `docs/design/slice-6-contracts/surfaces.md`

**Purpose**: give the operator-visible behaviour of 6b one normative text.

**Steps**: append a `## Slice 6b (controller service)` section after the existing 6a text. Leave the 6a text untouched, except to replace the sentence that says slice 6b supplies the service restart (CR-4) with a pointer to the new section. Cover, in this order:

1. **Commands.** `controller start --root P [--install-root P] [--wait-seconds N] [--restart]` and `controller stop --root P [--install-root P] [--wait-seconds N]`.
   - `--wait-seconds` is 1-300, default 30.
   - The result table per code: `ok`, `unchanged`, `service_unverified`, `service_unavailable`, `controller_unmanaged` (with `data.reason` `not_ours`, `other_install`, `listener_in_use`), `update_incomplete`, `release_invalid`, `root_not_found`, `usage_invalid` (with `unrepresentable_path` on Windows), `unsafe_location`, `unsupported`, `internal_error`.
   - The `data` members, including `data.stop` (`graceful`, `forced`, `unclean`).
   - One sentence that `agent-bus start` starts an agent and `controller start` starts the bus service; the help text says the same.
2. **Units.**
   - The name is `<prefix>controller-<sha12>`, with the default prefix `agent-bus-`.
   - The test prefix must match `^agent-bus-test-[a-z0-9]{6,16}-$`. It is honoured only when both roots carry the harness's owner-only allocation marker `.agent-bus-test-allocation` holding that prefix. Anything else is refused before any manager mutation, with no fallback to the production prefix.
   - The unit locations per OS.
   - The unit contents per OS, by reference to `units/*`.
   - The rate limits each manager actually provides:
     - systemd: 5 starts per 300 s, and no restart on exit 2;
     - launchd: one start per 30 s, with no exit-code filter;
     - Task Scheduler: 5 restarts, 1 minute apart, with no exit-code filter.
3. **Ownership.** Ownership needs the unit record in this install root, plus the manager-registered executable and the `controller run --root <bus>` arguments equal to this install's `current` binary and bus root. Otherwise the result is `controller_unmanaged` (`other_install`); a same-name unrelated unit is refused the same way. Moving a unit between install roots is a documented limit (slice 6c).
4. **States.**
   - `absent`, `inactive`, `activating`, `active`, `failed`, `unknown`.
   - These map to `activating`: systemd `activating` and `auto-restart`; Windows `Queued`; a loaded launchd job with no pid after an unsuccessful exit (a throttled retry is pending, R3-1).
   - `activating` counts as `active` for ownership and must be quiesced.
   - `unknown` refuses an update before any effect.
5. **Readiness identity.**
   - On a fresh launch, a `health.ready` answer before the launch is `listener_in_use`.
   - Ready needs all of these:
     - `health.ready` `ok`, read with the root's trust root, server name and origin;
     - the store lock held;
     - a run record `controller.run` that is new against the recorded baseline, whose `pid` equals the manager's main pid (systemd `MainPID`, launchd `pid`). On Windows the run id must be new and the task `Running`; `EnginePID` is never used;
     - the manager reporting `active` on a read taken after the probe.
   - Recovery confirms an already-running matching instance and skips the listener check.
6. **Stop sequence.**
   - Disable, then stop, then confirm quiescence (inactive or failed, not activating) and a free store lock.
   - On Windows, install first writes the run-bound stop request `controller.stop {run_id}` through the verified bus-root handle, and forces `Stop-ScheduledTask` only after the wait.
   - `graceful` means the run record is gone (the carry write succeeded), the lock is free and the process ended. `forced` means a forced termination. `unclean` means the run record remained.
7. **E4 journal steps.**
   - `controller_stopping` (its `outcome` records the prior state), `controller_stopped`, `finalizing` (`code` holds the terminal code, `outcome` holds its reason), `controller_starting` (`outcome` holds `prior_run:<run_id>` or `prior_run:none`, which replay reuses), `controller_started` (`code` holds the restart outcome).
   - The effect `controller`.
   - No new journal members.
8. **The finalizer rule.** Every terminal decision after `controller_stopping` records `finalizing`, starts the controller, then closes. Only `interrupted`, `store_busy` and `update_incomplete` leave the operation open with the controller stopped.
9. **Live plan.**
   - The plan member `controller {unit, manager}`.
   - The store stamp read through the authenticated `controller status`.
   - The generation is a **floor**. After the stop, under the lock, format, hat and origin must be equal and the generation at least the approved one; otherwise `approval_stale`, through the finalizer.
   - State: "A normal write between approval and stop is accepted by design (lead ruling 2026-12-01 18:10Z). The approval covers the release, the scope, the store format and the store identity, not the absence of ordinary writes."
10. **Binary-only apply.** It restarts nothing. With an active unit of ours it returns `restart_required`, with `data.restart.units` `[{unit, bus_root, command}]`, where the command is the `controller start ... --restart` line.
11. **The restart seam.** `<retained installer> controller start --root <bus> --install-root <root>`, never through `current`. The unit itself keeps running `current/agent-bus controller run`.
12. **E5.** The live read is taken only on actual lock contention. It returns `data.live {format, binary_format, generation, version, current}`, and the 6a pointer and digest checks are kept.
13. **E3.** `data.linger {enabled, command}` on Linux, with `loginctl enable-linger <user>`. Install never enables linger.
14. **E1.** A start-up `busy` exits 2. A transient failure exits 3. Each manager's actual behaviour is as stated in item 2.
15. **Documented limits.**
    - A replacement store with a higher generation put in place mid-apply.
    - Moving a unit between install roots (6c).
    - Rolling back to a pre-6b release while our unit is active. The manual step: run `controller stop` with the 6b installer before `install rollback`, and `controller start` after it.
16. **Paths.** OS-consumed path members (`unit.file`, `exec`, the task XML copy, the log path) carry the note "native_abs_path after kentonium3/agent-bus#87".
17. **Harness additions.**
    - The `unit_inspect` action; the `unit.prefix` and `service.runtime_dir` variables; the supported reason `service:ci-only`.
    - The opt-in (`AGENT_BUS_SERVICE_SMOKE=1` with `GITHUB_ACTIONS=true`) and the injected prefix; cleanup of exactly the units allocated by the run.
    - The `capability_absent` outcome; the selections `all-ci-local` and `--require-opt-in`.
    - Manager output and environment values never appear in results, logs or CI output.

**Files**: `docs/design/slice-6-contracts/surfaces.md` (+180 to 260 lines).

**Validation**: `contract-test validate docs/design/slice-6-contracts` still passes, and the link checks in `internal/contracttest/gates` pass. No bare issue numbers; issues are cited repo-qualified.

### Subtask T007: Local schemas

**Purpose**: freeze the two new machine records.

**Steps**:
1. Create `schemas/local/service-unit.schema.json` with `$id` `urn:agent-bus:contract:local.service-unit:1`, draft 2020-12, `additionalProperties: false`. Required members:
   - `schema_version` (const 1);
   - `unit` (pattern `^agent-bus-(test-[a-z0-9]{6,16}-)?controller-[0-9a-f]{12}$`);
   - `manager` (enum `systemd`, `launchd`, `task_scheduler`);
   - `bus_root`, `install_root` (`urn:agent-bus:contract:common:1#/$defs/abs_path`);
   - `file`, `exec`: the existing path encoding, each with a `description` reading "native_abs_path after kentonium3/agent-bus#87";
   - `content_sha256` (the common `sha256` def);
   - `registered_at` (the common `time` def).
2. Create `schemas/local/controller-run.schema.json` with `$id` `urn:agent-bus:contract:local.controller-run:1`, closed. Members:
   - `schema_version` (const 1);
   - `run_id` (pattern `^[0-9a-f]{32}$`);
   - `pid` (integer ≥ 1);
   - `started_at` (the common `time` def).

   A description states that the controller writes it owner-only after binding its listener, and removes it only after a successful carry write on a clean exit.
3. Match the style of the 6a local schemas (`install-pointer.schema.json`, `update-journal.schema.json`): `$ref`s by URN, and a title of the form "..., version 1".

**Files**: two new schemas (about 40 and 25 lines).

**Validation**: the package validates. The T009 test compiles both.

### Subtask T008: Golden unit files

**Purpose**: the byte-exact contract for E6, which WP04's renderer must reproduce on every OS.

**Steps**: create `docs/design/slice-6-contracts/units/` with:
1. `systemd.service`. Exact text from the plan's Linux block:
   - the managed-by comment, `[Unit]` with `Description=agent-bus controller <sha12>`, `StartLimitIntervalSec=300`, `StartLimitBurst=5`;
   - `[Service]` with `Type=simple`, then `ExecStart` with every word double-quoted (`\` and `"` escaped, `%` as `%%`, `$` as `$$`), then `Restart=on-failure`, `RestartSec=5`, `RestartPreventExitStatus=2`, `UMask=0077`;
   - `[Install]` with `WantedBy=default.target`.
2. `launchd.plist`. Exact text from the plan's macOS block: the XML header and DOCTYPE; `Label`; `ProgramArguments` (exe, `controller`, `run`, `--root`, bus); `RunAtLoad` true; `KeepAlive` `{SuccessfulExit false}`; `ThrottleInterval` 30; `Umask` 63; `ProcessType` Background; `StandardOutPath` and `StandardErrorPath` set to `<install-root>/logs/<name>.log`. XML-escape every string.
3. `task.xml`. Exact text from the plan's Windows block:
   - `RegistrationInfo/Description`;
   - a `LogonTrigger` with `UserId` set to the SID;
   - a `Principal` with `UserId` set to the SID, `LogonType` `InteractiveToken`, `RunLevel` `LeastPrivilege`;
   - `Settings`: `MultipleInstancesPolicy` `IgnoreNew`, `DisallowStartIfOnBatteries` false, `StopIfGoingOnBatteries` false, `ExecutionTimeLimit` `PT0S`, `RestartOnFailure` (`PT1M`, 5), `Enabled` true;
   - `Exec` with `Command` = exe and `Arguments` = `controller run --root "<bus>"`, using the Windows argument quoting.

   Store it as UTF-8 text with the `encoding="UTF-16"` declaration. The product writes UTF-16LE with a BOM; the golden is compared as text before encoding. CRLF or LF: pick LF, and say so in surfaces.md.
4. Fixture inputs, shared by all three:
   - POSIX exe `/example/install root/current/agent-bus`, bus `/example/bus root`;
   - Windows exe `C:\example\install root\current\agent-bus.exe`, bus `C:\example\bus root`, SID `S-1-5-21-1-2-3-1001`;
   - unit name `agent-bus-controller-<sha12>`, with `<sha12>` computed as data-model.md defines from the fixture bus root's contract path. Record the value in surfaces.md.
5. The goldens hold no real user names, hosts or paths.

**Files**: three golden files (about 20, 25 and 25 lines).

**Validation**: the T009 test; a human read against plan.md "Unit contents".

### Subtask T009: README rows and the definitions test

**Purpose**: list the new files, and fail fast if one goes missing or stops compiling.

**Steps**:
1. In `docs/design/slice-6-contracts/README.md`, add rows for `units/` (golden unit files, compared byte for byte by `internal/service` tests on every OS), `schemas/local/service-unit.schema.json` and `schemas/local/controller-run.schema.json`. Add one sentence pointing at the surfaces "Slice 6b" section.
2. Create `internal/contracttest/gates/slice6b_definitions_test.go` (package `gates`). `TestSlice6bDefinitions`:
   - finds the module root with `load.FindModuleRoot(".")`;
   - checks that `units/systemd.service`, `units/launchd.plist` and `units/task.xml` exist and are non-empty, and that the systemd and launchd goldens contain no `\r`;
   - loads the package with `load.Load(<root>/docs/design/slice-6-contracts)`, then compiles `urn:agent-bus:contract:local.service-unit:1` and `urn:agent-bus:contract:local.controller-run:1` with `load.NewCompiler(pkg)`. Both must compile without error.
3. Keep the test under about 60 lines. It must pass on all 3 OSes (use `filepath.Join`).

**Files**: README (+5 to 8 lines); the test (about 50 to 60 lines, not gated).

**Validation**: `go test ./internal/contracttest/gates -run 'TestSlice6bDefinitions$' -count=1`.

## Exact vector ids

None. The JSON vectors arrive in WP03. This WP's check is `TestSlice6bDefinitions`. The golden Go-test vectors `svc-golden-systemd`, `svc-golden-launchd` and `svc-golden-task` belong to WP04, which compares its renderer against these files.

## Definition of Done

- The surfaces.md "Slice 6b" section covers items 1-17 of T006. The CR-4 sentence is replaced. The 6a text is otherwise unchanged.
- Both local schemas exist and compile.
- The three goldens exist with the exact plan contents and the fixture inputs.
- The README rows exist. `TestSlice6bDefinitions` passes on Linux, macOS and Windows.
- No catalogue code, response schema, vector or freeze row is touched.
- `contract-test validate` passes for slices 1, 5 and 6.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status T006 T007 T008 T009 --status done`.

## Acceptance commands

```bash
export GOTOOLCHAIN=go1.27.4
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-5-contracts
go run ./cmd/contract-test validate docs/design/slice-6-contracts
go test ./internal/contracttest/... -count=1
```

## Size

No gated component changes: the docs are not counted, and `internal/contracttest` is outside the budgets. Report this in the handoff, with the total line from `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` (tracking only; 27,623 at 70f03056).

## Risks

- **Surfaces text that promises more than the plan.** Every guarantee must match the R1, R2 and R3 revisions. Pay most attention to the per-manager rate limits (E1 is stated as each manager actually behaves) and to the generation floor.
- **Golden drift.** A golden that disagrees with the plan's "Unit contents" breaks WP04. Copy the plan's blocks exactly and substitute only the fixture values.
- **Schema `$ref`s.** A wrong common-def path fails compilation. Use the same refs as the 6a local schemas.
- **Personal data.** The fixture paths are `/example/...` and `C:\example\...` only.

## Reviewer Guidance

- Read surfaces.md against plan.md (R1, R2, R3 revisions) and the lead's rulings of 18:01Z, 18:05Z, 18:10Z and 18:13Z.
- Check the explicit floor sentence, the three documented limits with the manual pre-6b step, and the kentonium3/agent-bus#87 note.
- Diff each golden against the plan's blocks.
- Confirm that WP02 adds no codes, response schemas or vectors (those are WP03), and that nothing outside `owned_files` changed.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Never choose a base branch by hand, and never rebase a lane: if asked to rebase, merge the mission branch into the lane.

Implementation command:

```bash
spec-kitty agent action implement WP02 --agent <name> --mission slice-6b-service-01M8SBHG
```
