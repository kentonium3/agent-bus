---
work_package_id: WP07
title: 'Service managers: systemd, launchd and Task Scheduler behind one interface'
dependencies:
- WP04
requirement_refs:
- FR-002
- FR-012
- C-003
- C-008
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: 52e6a60c636f25a0ecdb8b87e841f40d299354c3
created_at: '2026-12-01T20:38:15.701554+00:00'
subtasks:
- T025
- T026
- T027
- T028
- T029
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/service/
create_intent:
- internal/service/manager.go
- internal/service/exec.go
- internal/service/systemd.go
- internal/service/launchd.go
- internal/service/taskscheduler.go
- internal/service/manager_test.go
- internal/service/systemd_test.go
- internal/service/launchd_test.go
- internal/service/taskscheduler_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/service/manager.go
- internal/service/exec.go
- internal/service/systemd.go
- internal/service/launchd.go
- internal/service/taskscheduler.go
- internal/service/manager_test.go
- internal/service/systemd_test.go
- internal/service/launchd_test.go
- internal/service/taskscheduler_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP07: Service managers: systemd, launchd and Task Scheduler behind one interface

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

Drive the three per-user service managers behind one small Go interface in `internal/service`:
- the systemd user manager (Linux);
- launchd in the `gui/<uid>` domain (macOS);
- Task Scheduler through the ScheduledTasks PowerShell cmdlets (Windows).

Every call is bounded by one invocation deadline. Programs are run only by absolute path. Manager output is parsed and never published. The backends are tested on every OS against a fake command runner; the real managers are exercised only by WP12's CI smoke and the real-manager vectors.

## Context

- **Plan sections:**
  - "Managers (WP06)" in the original plan text, renumbered by the R2 split. In the R2 split this is **WP07**.
  - "Unit contents (E6)".
  - The R1 dispositions R1-2, R1-5, R1-7, R1-10 and R1-13.
  - The R2 disposition R2-2 and its note on argument read-back.
  - The R3 disposition R3-1.
  - Research R-2 items 2-5 and 10, R-6 items 27, 32, 34, 35 and 37, R-7 item 47, and R-8 item 48.
- **Builds on WP04:**
  - `service.Unit`, `service.Render(goos, Unit)`, the unit-name and test-prefix rules;
  - `platform.PublishUserFile`, which publishes a 0600 user-owned file into a directory the user owns that is not group- or other-writable;
  - the `service` gate row (1,300).
- **Used by:**
  - WP08 primitives: `WaitReady`, `WaitStopped`, quiescence, the unit record and the guard.
  - WP09: `controller start` and `controller stop`.
  - WP10 and WP11, through WP09's helpers.
  - WP12 runs the real managers in CI.
- **What this WP does not do:**
  - No readiness, stop-wait, record or guard logic (WP08).
  - No install handlers (WP09).
  - No unit rendering (WP04). This WP receives the rendered bytes.
- **Depends on:** WP04.

Unit states as install reports them (data-model.md, "States", amended R2 and R3): `absent`, `inactive`, `activating`, `active`, `failed`, `unknown`.
- `activating` covers every activation-pending state: systemd `activating` or `SubState=auto-restart`; Windows `Queued`; a loaded launchd job with no pid and a non-zero last exit code (R3-1).
- Callers treat `activating` like `active` for ownership and quiescence.
- An update refuses on `unknown` before any effect. That refusal is enforced by WP08 and WP10; this WP only reports the state honestly.

### Subtask T025: The Manager interface, runner, deadline and redaction

**Purpose**: one interface, one place where programs run, one deadline and one redaction rule for every backend.

**Steps**:
1. `internal/service/manager.go`:
   ```go
   type State string // "absent", "inactive", "activating", "active", "failed", "unknown"

   type Status struct {
       State State
       PID   int // 0 when the manager reports none (always 0 on Windows)
   }

   type Manager interface {
       Name() string                                   // "systemd", "launchd", "task_scheduler"
       Available(ctx context.Context) error            // *contract.Refusal service_unavailable
       Register(ctx context.Context, u Unit, content []byte) (file string, err error)
       Start(ctx context.Context, name string) error   // enable, then start
       Stop(ctx context.Context, name string) error    // disable, then stop (R1-2 order)
       Active(ctx context.Context, name string) (Status, error)
       Registered(ctx context.Context, name string) (exec string, args []string, err error) // ownership read-back (R1-5)
       Remove(ctx context.Context, name string) error  // 6c seam; now used only by test cleanup
   }

   func ForOS(goos string, run Runner) (Manager, error) // linux, darwin, windows; otherwise an unsupported refusal
   ```
   - `Stop` disables first, so a crash between the two calls cannot leave an enabled, inactive unit that a login would start (R1-2).
   - `Start` enables first.
   - `Available` returns `contract.Refuse(contract.CodeServiceUnavailable)` with `data` `{manager, reason}`. The reasons are `no_user_manager` (systemd), `no_gui_domain` (launchd), `scheduler_unavailable` (Windows) and `manager_missing` (no program at the fixed path).
2. `internal/service/exec.go`:
   - `type Runner func(ctx context.Context, program string, args []string, env []string) (stdout []byte, exitCode int, err error)`. The default runner uses `os/exec` with an explicit `Env`, never inherited wholesale for PowerShell (see T028), and returns stdout. **stderr is discarded.**
   - Program paths are absolute constants only:
     - systemd: `/usr/bin/systemctl`, falling back to `/bin/systemctl`, chosen by `os.Stat` once;
     - launchd: `/bin/launchctl`;
     - Windows: `filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")`, after checking that `SystemRoot` is a non-empty absolute path. Read only that one named variable, and never log its value.
   - Nothing is looked up through PATH.
3. Deadline (R1-13):
   - Every Manager method takes the caller's context.
   - Each program call gets `context.WithTimeout(ctx, min(remaining, 20*time.Second))`, where `remaining` comes from `ctx.Deadline()` (20 s when the context has none).
   - When the deadline passes, the call returns an error wrapping `context.DeadlineExceeded`. WP08 maps that to `service_unverified` with `observed: "unknown"`.
4. Redaction (R1-10, lead ruling 18:05Z, a **secrets** rule):
   - Manager output is used only to parse a state, a pid, an exit code, a path or the registered command.
   - It is **never** copied into an error string, a `contract.Refusal`'s data, a log line or a returned value other than the parsed fields.
   - Errors carry fixed text plus the program's base name and exit code, for example `errors.New("systemctl show failed")` and `fmt.Errorf("launchctl exit %d", code)`.
   - Put the helper `func managerFailure(program string, code int) error` in `exec.go` and use it everywhere.

**Files**: `internal/service/manager.go` (~70-100 lines), `internal/service/exec.go` (~50-80 lines).

**Validation**:
- `ForOS("plan9", ...)` refuses with `unsupported`.
- A fake runner sees only absolute program paths.
- An expired context returns before the runner is called.
- A runner stalled past the deadline is cancelled, and the method returns within the deadline plus a small margin (T029).

### Subtask T026: systemd user manager (Linux)

**Purpose**: register, start, stop, inspect and remove a systemd user unit without guessing where the manager reads units.

**Steps**:
1. **Unit directory** (research R-2 item 5):
   - Run `systemctl --user show-environment` and parse **only** the two lines `XDG_CONFIG_HOME=` and `HOME=`.
   - The directory is `$XDG_CONFIG_HOME/systemd/user`, else `$HOME/.config/systemd/user`.
   - The rest of the output is discarded immediately: not stored, not logged, not returned. This is a secrets rule; the review named this exact command.
   - Create missing directories owner-only (`0700`). Never change the mode of an existing directory.
2. **Available**: `systemctl --user show-environment` exits 0. Failure (including a missing `XDG_RUNTIME_DIR`) gives `service_unavailable` with `no_user_manager`. A missing program gives `manager_missing`.
3. **Register**: write `<dir>/<name>.service` with `platform.PublishUserFile` (0600; refuses an unsafe parent), then `systemctl --user daemon-reload`. Return the file path.
4. **Start**: `systemctl --user enable <name>.service`, then `systemctl --user start <name>.service`. Do not pass `--now`: keep the two steps explicit so a fake runner can interrupt between them.
5. **Stop**: `systemctl --user disable <name>.service`, then `systemctl --user stop <name>.service`. `stop` cancels a pending restart job.
6. **Active**: parse `systemctl --user show -p LoadState,ActiveState,SubState,MainPID <name>.service` (`key=value` lines). Mapping:
   - `LoadState=not-found` → `absent`;
   - `ActiveState=active` → `active`;
   - `ActiveState=activating`, or `SubState=auto-restart` → `activating` (R2-2);
   - `ActiveState=inactive` → `inactive`;
   - `ActiveState=failed` → `failed`;
   - anything else, including `deactivating` and `reloading` → `unknown`.
   - `PID` = `MainPID`, with 0 meaning none.
7. **Registered**:
   - Parse `systemctl --user show -p ExecStart <name>.service`. systemd prints `ExecStart={ path=... ; argv[]=... ; ... }`. Extract `path` and the `argv[]` words.
   - Prefer reading the unit file the record names if the `show` format is ambiguous. In that case parse only the single `ExecStart=` line with the same quoting rules WP04's renderer emits (double-quoted words, `\\`, `\"`, `%%`, `$$`).
   - Return `exec` and `args` (argv without argv[0]).
8. **Remove**: `disable`, `stop`, delete the file, `daemon-reload`. A missing file is not an error.

**Files**: `internal/service/systemd.go` (~110-150 lines, `//go:build linux` where it touches OS-only facts; the parsing helpers stay OS-neutral so tests run on every OS).

**Validation**: T029's recorded outputs for each state; a `show-environment` output that contains a secret marker never surfaces.

### Subtask T027: launchd LaunchAgent (macOS)

**Purpose**: register, start, stop, inspect and remove a per-user LaunchAgent in `gui/<uid>`, and report a throttled retry honestly (R3-1).

**Steps**:
1. **Paths**:
   - The plist goes in `<home>/Library/LaunchAgents/<name>.plist`, where `<home>` comes from `os/user.Current().HomeDir` (the account database, not `$HOME`) and `<uid>` from `os/user.Current().Uid`.
   - The log directory `<install-root>/logs` is created owner-only (0700) by Register. Its path is part of the rendered plist (WP04), and Register receives the `Unit`, which carries the install root.
2. **Available**: `launchctl print gui/<uid>` exits 0. Otherwise `service_unavailable` with `no_gui_domain` (for example an SSH-only session).
3. **Register**:
   - If the label is loaded (`print gui/<uid>/<name>` exits 0), run `launchctl bootout gui/<uid>/<name>` first.
   - Then publish the plist with `platform.PublishUserFile`. `LaunchAgents` is normally 0755 and user-owned, which the helper accepts. Never chmod it.
4. **Start**: `launchctl enable gui/<uid>/<name>`. Then, if not loaded, `launchctl bootstrap gui/<uid> <plist>`; if loaded but not running, `launchctl kickstart gui/<uid>/<name>`.
5. **Stop**: `launchctl disable gui/<uid>/<name>`, then `launchctl bootout gui/<uid>/<name>`. Bootout of an unloaded label is not an error. Bootout sends SIGTERM, which the controller already handles gracefully (CLI signal context, then carry write).
6. **Active**: parse `launchctl print gui/<uid>/<name>`. A non-zero exit means `absent` (not loaded). From the output read only the `state = <word>` line, the `pid = <n>` line and the `last exit code = <n>` line. Mapping (R3-1):
   - `state = running` with a pid → `active`;
   - loaded, no pid, `last exit code` non-zero → `activating` (KeepAlive with `SuccessfulExit=false` has a throttled retry pending: `ThrottleInterval` 30 s);
   - loaded, no pid, `last exit code = 0`, or never exited → `inactive`;
   - anything else, or lines that cannot be parsed → `unknown`.

   Do not try to be clever: a state you cannot classify is `unknown`, and the caller refuses an update on it before any effect.
7. **Registered**: read the plist file (not the `print` output). Decode `ProgramArguments` with `encoding/xml` and return `[0]` as `exec` and the rest as `args`.
8. **Remove**: bootout (ignoring not-loaded), delete the plist; the log file stays.

**Files**: `internal/service/launchd.go` (~110-150 lines; parsing OS-neutral).

**Validation**: recorded `print` outputs:
- running with a pid → `active`;
- the throttle wait (loaded, no `pid` line, `last exit code = 3`) → `activating`;
- clean exit → `inactive`;
- garbage → `unknown`;
- exit 113 (not loaded) → `absent`.

### Subtask T028: Task Scheduler through constant PowerShell (Windows)

**Purpose**: register, start, stop, inspect and remove a per-user Scheduled Task with locale-stable states and no script injection (R1-7).

**Steps**:
1. **Program**: `<SystemRoot>\System32\WindowsPowerShell\v1.0\powershell.exe -NoProfile -NonInteractive -Command <CONSTANT SCRIPT>`.
2. **Constant source**:
   - Every script is a Go string constant, one per operation, that reads its data only from environment variables set on that child process: `$env:AGENT_BUS_TASK_NAME`, `$env:AGENT_BUS_TASK_XML`.
   - It uses `-LiteralPath` for file access, for example `Register-ScheduledTask -TaskName $env:AGENT_BUS_TASK_NAME -Xml (Get-Content -LiteralPath $env:AGENT_BUS_TASK_XML -Raw) -Force`.
   - **No value is ever interpolated into script text**, so quoting, including typographic apostrophes, is never in play.
   - The child's `Env` is built explicitly: `SystemRoot`, `PATH` set to `<SystemRoot>\System32` only, and the two data variables. The parent environment is not inherited.
3. **Available**: `Get-ScheduledTask -TaskPath '\' | Out-Null` succeeds (a constant script). Otherwise `service_unavailable` with `scheduler_unavailable`.
4. **Register**:
   - Write the XML copy at `<install-root>\units\<name>.xml` as **UTF-16LE with a BOM** (the text is WP04's rendered content). The units directory is under the owner-only install root, so use the existing strict owner-only publication there.
   - Then run Register-ScheduledTask as above with `-Force`. That is the refresh. Return the copy's path.
5. **Start**: `Enable-ScheduledTask -TaskName ...; Start-ScheduledTask -TaskName ...`.
6. **Stop**: `Disable-ScheduledTask ...; Stop-ScheduledTask ...`. The forced `Stop-ScheduledTask` is the last resort: WP08 tries the graceful, run-bound stop request first (R1-8, R2-4). This method only performs the disable-then-stop.
7. **Active**:
   - `(Get-ScheduledTask -TaskName $env:AGENT_BUS_TASK_NAME).State` prints an enum name, which does not change with the display language.
   - Mapping: `Running` → `active`; `Queued` → `activating` (R2-2); `Ready` or `Disabled` → `inactive`; task not found → `absent`; anything else → `unknown`.
   - `PID` is always 0. **Never use `EnginePID`**: it identifies the task engine, not the controller (R3-2). WP08 correlates through the run record instead.
8. **Registered**: print `$t.Actions[0].Execute` and `$t.Actions[0].Arguments` on two lines. Split `Arguments` with the Windows command-line rules (the inverse of WP04's quoting) and return them.
9. **Remove**: `Unregister-ScheduledTask -TaskName ... -Confirm:$false`, then delete the XML copy. Not found is not an error.
10. `%` in either root never reaches here: WP04's unit validation refuses it (`unrepresentable_path`). Add a defensive check that returns an error if `Unit` paths contain `%`.

**Files**: `internal/service/taskscheduler.go` (~120-170 lines; the scripts are constants; OS-neutral parsing).

**Validation**: the fake runner asserts:
- the `-Command` argument is byte-equal to one of the constants for every call;
- the data appears only in the child env;
- the env contains no inherited variables beyond the named ones;
- state mapping for each enum name;
- Arguments read-back with a space and a typographic apostrophe in the bus root.

### Subtask T029: Fake-runner tests on every OS

**Purpose**: prove each backend's commands, parsing, deadline and redaction without touching a real manager (E9, C-005).

**Steps**:
1. A table-driven fake `Runner` that records `(program, args, env)` and returns recorded stdout and an exit code per call. Tests construct each backend with `ForOS(goos, fake)` for all three `goos` values on every OS.
2. **States**:
   - systemd: `active`; `activating`; `SubState=auto-restart` (→ `activating`); `inactive`; `failed`; `not-found` (→ `absent`); an unknown pair (→ `unknown`).
   - launchd: running with a pid; the **throttle wait** (loaded, no pid, `last exit code = 3` → `activating`, R3-1); clean exit; not loaded; garbage (→ `unknown`).
   - Task Scheduler: each enum name, plus not found.
3. **Order**: `Stop` issues disable before stop, and `Start` enable before start, for all three. A runner that fails the second call leaves the first done, and the method returns the error: interrupted-manager-operation coverage for R1-2.
4. **Deadline**: a runner that blocks until its context ends. The method returns an error wrapping `context.DeadlineExceeded` within the parent deadline plus 100 ms. No method makes a call after the deadline.
5. **Redaction**: every recorded stdout includes a marker string, for example `SECRET-MARKER-6b`. Assert the marker appears in no returned error text and no refusal data, for every method on every backend, including failure paths.
6. **Read-back** (R1-5 and R2 note): `Registered` returns the executable **and** the argument list `controller run --root <bus>`, exactly, for each backend, including a bus root with a space. A unit whose arguments name another bus root does not match. The comparison helper `SameCommand(exec string, args []string, wantExec, bus string) bool` lives in `manager.go` and is what WP08 and WP09 call.
7. **Paths**: the fake runner sees only absolute program paths. The Windows child env has exactly the named variables.

**Files**: `internal/service/manager_test.go`, `systemd_test.go`, `launchd_test.go`, `taskscheduler_test.go` (tests are not gated).

**Validation**: `go test ./internal/service -count=1` on Linux, macOS and Windows (PR CI runs all three in the `test` job).

## Exact vector ids

None. This WP is proven by fake-runner Go tests on every OS. The real managers are proven in WP12 (the `service:ci-only` vectors and `TestServiceSmoke` on PR CI). Do not register a real unit from any test in this WP.

## Definition of Done

- `internal/service` exposes `Manager`, `Runner`, `Status`, `State`, `ForOS` and `SameCommand` as specified; WP08 and WP09 need nothing else from the backends.
- Each backend:
  - runs programs only by absolute path;
  - disables before stopping and enables before starting;
  - maps activation-pending states to `activating` (systemd `auto-restart`, Windows `Queued`, the launchd throttle wait) and unclassifiable states to `unknown`;
  - reads back the registered executable and arguments.
- The PowerShell scripts are constants; data reaches them only through the child env; `EnginePID` is never read.
- No manager output appears in any error, refusal, log or return value except the parsed fields. The secret-marker test proves it.
- One deadline bounds every call (`min(remaining, 20 s)`).
- `go test ./internal/service` passes on 3 OSes; `GOOS=windows` and `GOOS=darwin` `go vet` are clean.
- The size gate is reported (service, running total with WP04).
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Acceptance commands

```bash
gofmt -l .
GOTOOLCHAIN=go1.27.4 go test ./internal/service -count=1
GOTOOLCHAIN=go1.27.4 GOOS=windows go vet ./internal/service
GOTOOLCHAIN=go1.27.4 GOOS=darwin go vet ./internal/service
GOTOOLCHAIN=go1.27.4 go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$|TestLinkedModules$' -v -count=1
GOTOOLCHAIN=go1.27.4 go test ./... -count=1
```

## Size

- service: +390 to +560 for this WP (manager and exec 120-180; systemd 110-150; launchd 110-150; Task Scheduler 120-170, partly offset by shared parsing helpers).
- Running service total against the gate of 1,300:
  - WP04: 240-340;
  - plus this WP: 630-900;
  - plus WP08 (245-365): 875-1,265.
- Report the measured service lines after this WP.
- If this WP alone would exceed 600 lines, stop and report; do not squeeze. The systemd and launchd pair and the Task Scheduler backend are independently reviewable, but the WP stays one.
- No other gated component changes. `internal/service` imports only `internal/platform` and `internal/contract` here; `internal/cli` and `internal/storage` arrive with WP08.

## Risks

- **systemd `show` format drift**: the `ExecStart=` structure differs across versions. Fall back to the unit file line; test both forms.
- **launchd `print` is not a stable interface**: parse three lines only and map anything else to `unknown`. The caller refuses on `unknown`, which is safe.
- **PowerShell start-up cost** (about 0.5-1.5 s per call): keep calls few (one script per operation, not one per cmdlet). The deadline still bounds them.
- **Leaking manager output** through `%w`-wrapped errors from `os/exec` (`*exec.ExitError` carries stderr). Never wrap it; use `managerFailure`.
- Windows argument splitting must be the exact inverse of WP04's quoting, or the read-back mismatches and every start is refused as `other_install`.

## Reviewer Guidance

- Grep every error construction in `internal/service/{systemd,launchd,taskscheduler,exec}.go`. None may include runner stdout or stderr, and none may wrap `exec.ExitError`.
- Check that every PowerShell `-Command` value is a package-level constant and that the child env is built, not inherited.
- Check the state tables against data-model.md "States" (and the R2 and R3 amendments): `activating` for systemd `auto-restart`, Windows `Queued` and the launchd throttle wait; `unknown` for anything unclassified.
- Check the disable-before-stop and enable-before-start order, and that `EnginePID` appears nowhere.
- Check that no test registers a real unit or calls a real manager.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Never choose a base branch by hand, and never rebase a lane; if asked to rebase, merge the mission branch into the lane instead.

Implementation command:

```bash
spec-kitty agent action implement WP07 --agent <name> --mission slice-6b-service-01M8SBHG
```
