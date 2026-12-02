# Implementation Plan: Slice 6b: controller service, start and stop

**Branch**: minted `kitty/mission-slice-6b-service-01M8SBHG`, landing on `feat/slice-6b-service` (from `main` 70f03056), then one PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/slice-6b-service-01M8SBHG/spec.md`

## Summary

6b puts the controller under the operating system's service manager and makes install use it.

- **Units.** One per bus root, named `agent-bus-controller-<sha12>`, running `<install-root>/current/agent-bus controller run --root <bus>`: a systemd user unit (Linux), a launchd LaunchAgent (macOS), a per-user Scheduled Task from task XML (Windows). Rendering is pure and golden-tested for all three formats on every OS.
- **`controller start` / `controller stop`** (local, owned by install): register or refresh, enable and start, then a readiness poll of `health.ready`; stop and disable, then wait for the store lock. Only a unit install recorded and the manager reports active is ever stopped.
- **E4.** A store-scoped `install apply` or `install rollback` with our unit active stops it after staging, runs 6a's steps, starts it and polls readiness, with four new journal steps (intent before effect). Scoped apply then returns `ok`, not `restart_required`. A controller that is not ours keeps `busy`.
- **E5.** `install verify` (and `install plan`) on a running bus read the store through `controller status`.
- **E3.** `install status` reports linger on Linux. **E1** needs no product change: a freeze row, the unit policy and one exit-3 vector.
- Three new codes in the slice-1 catalogue, delegated to slice 6: `service_unavailable`, `service_unverified`, `controller_unmanaged`.

Contracts come first (WP01 to WP03); everything builds against them.

## Engineering Alignment (lead rulings E1 to E9, binding)

- **E1** start-up `busy` stays refused (exit 2) and is not restarted; transient failures exit 3 and are restarted; a freeze row records the resolved conflict with research-brief.md:376-392.
- **E2** Windows: a per-user Scheduled Task from task XML; no Windows service, no admin, no stored password.
- **E3** `install status` reports linger with `loginctl enable-linger <user>`; install never enables it.
- **E4** stop, wait for the store lock, step, start, readiness, all journalled; not ours keeps `busy`; scoped apply drops `restart_required`; binary-only decided by precedent (research R-2 item 19).
- **E5** live verify through `controller status` (operator bearer, local HTTPS); otherwise today's strict read-only open.
- **E6** unit contents (below), test-only prefix. **E7** golden vectors on every OS plus a real smoke per runner; gaps recorded, never faked. **E8** codes in slice 1, coverage delegated to slice 6. **E9** tests never touch real units.
- Reviews (charter §5): Claude Opus designs; Codex gpt-6.2-sol implements; Claude Sonnet reviews each WP (two rounds max); Codex gpt-6.2-astra runs the post-plan and post-merge checkpoints.

## Technical Context

**Language/Version**: Go 1.27.4 (`GOTOOLCHAIN=go1.27.4`)
**Primary Dependencies**: bbolt and golang.org/x/sys only (product); `os/exec`, `os/user`, `crypto/tls` and `encoding/xml` from the standard library. No new module.
**Storage**: install machine files (the unit record, the Windows task XML copy, the macOS log) under the install root; unit files where each manager reads them. The bus store is never written by 6b code; it is locked only to probe and, inside an update, by 6a's steps.
**Testing**:
- `go test ./...` (pure rendering with goldens on every OS; backends against a fake command runner; Go crash tests at each new journal checkpoint);
- `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `docs/design/slice-6-contracts`, and the delegation gate;
- the per-id runner and the slice-6 vectorgate `--select all-ci --require-zero-gaps`;
- real-manager steps run only where the harness has the CI opt-in (`AGENT_BUS_SERVICE_SMOKE=1`, set only in CI) and are otherwise reported unsupported with reason `service:ci-only`, so nothing registers a unit on a developer's or the operator's machine;
- the service smoke in `internal/e2e` per runner.
**Target Platform**: Linux (systemd user manager), macOS (launchd `gui/<uid>` domain), Windows (Task Scheduler); other OSes refuse with `unsupported`.
**Project Type**: single Go module
**Performance Goals**: readiness and stop waits bounded by `--wait-seconds` (default 30) plus 5 s (NFR-004); controller downtime in a store-scoped apply without migration at most the switch and check plus 10 s on CI (NFR-005).
**Constraints**: install ≤ 5,200 (at risk; see Size); cli ≤ 4,450 shared with 4a; platform ≤ 1,500 (no change planned); a new `service` gate needs a ruling; modules bbolt and x/sys only; public-repo hygiene.
**Scale/Scope**: one unit per bus root; one install root per unit; one user.

## Charter Check

- **P2 contracts first:** WP01 (definitions) and WP03 (vectors and freeze) land before product code; WP02 (tooling and harness) lets the vectors run.
- **P3 one writer:** install owns the unit files, the unit record and the journal; storage stays the only writer of the store. 6b never writes the store.
- **P6 honest results:** `ok` only after readiness or a free store lock; `service_unverified` when either cannot be confirmed; an update failure keeps its 6a code and reports the controller's restart in data.
- **P10 seams named:** `service.Manager` (Available, Register, Start, Stop, Active, Remove) and the unit record are the 6c seams; the restart seam now names `controller start`.
- **P12/C-003:** no new module.
- **P13:** the unit runs the one binary behind the one pointer.
- **Lean rule:** one unit per bus root; no `controller restart` command (`controller start --restart`); no log rotation; no Windows log capture; no multi-suite credential lookup (6c).

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-6b-service-01M8SBHG/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── checklists/requirements.md
├── decisions/            # discovery answers (resolved Decision Moments)
└── tasks/                # written by /spec-kitty.tasks
```

No mission `contracts/` directory: the contracts are WP01's and WP03's deliverables in `docs/design/slice-6-contracts/` (`meta.json` records `contracts: none` with that rationale, as 6a did).

### Source code (literal paths; owner WP in brackets)

```
docs/design/slice-1-contracts/catalogue.json, schemas/envelope.schema.json,
  coverage-delegation.json                                   [WP01] 3 codes, delegated to slice-6-contracts
docs/design/contract-standard.md                             [WP01] catalogue rows for the 3 codes
docs/design/slice-6-contracts/README.md, surfaces.md         [WP01] 6b sections
docs/design/slice-6-contracts/schemas/cli/controller.start.response.schema.json   [WP01] new
docs/design/slice-6-contracts/schemas/cli/controller.stop.response.schema.json    [WP01] new
docs/design/slice-6-contracts/schemas/local/service-unit.schema.json              [WP01] new
docs/design/slice-6-contracts/schemas/cli/install.{plan,apply,rollback,status,verify}.response.schema.json,
  schemas/local/update-journal.schema.json                   [WP01] CR-1 widenings
docs/design/slice-6-contracts/schemas/vector.schema.json     [WP01] unit_inspect; service:ci-only
docs/design/slice-6-contracts/units/systemd.service, launchd.plist, task.xml      [WP01] golden unit files
internal/contract/codes.go (+ test), internal/schemacheck/check_test.go           [WP01]
internal/contracttest/validate/**, internal/contracttest/run/service*.go,
  internal/contracttest/run/registry.go, internal/contracttest/run/cli.go         [WP02]
docs/design/slice-6-contracts/vectors/service.json, vectors/install-service.json,
  contract-tests.md                                          [WP03]
docs/design/slice-1-contracts/freeze.md,
  internal/contracttest/gates/testdata/{freeze-rows.txt,frozen-vector-ids.txt},
  internal/contracttest/gates/frozen_ids_test.go             [WP03]
internal/buildgate/gates_test.go                             [WP04] service row, edges, any install ruling
internal/service/doc.go, name.go, unit.go, render.go (+ tests, goldens)          [WP04]
internal/cli/commands.go, internal/cli/ready.go (+ tests)    [WP05]
internal/service/manager.go, exec.go, systemd.go, launchd.go, taskscheduler.go,
  record.go, wait.go, linger.go (+ tests; build-tagged where OS-specific)        [WP06]
internal/install/controller_service.go, restart.go, render.go, handlers.go (+ tests) [WP07]
internal/install/apply.go, plan.go, approval.go, journal.go, live.go, service_steps.go (+ tests) [WP08]
internal/install/rollback_cmd.go, rollback.go, verify.go, status.go (+ tests)   [WP09]
internal/e2e/service_smoke_test.go, internal/e2e/service_helpers_test.go,
  .github/workflows/ci.yml                                   [WP10]
```

**Structure decision:** a new package `internal/service` with its own budget row (research R-2 item 1). It imports `internal/cli` (readiness), `internal/storage` (the lock probe), `internal/platform` and `internal/contract`. `internal/install` imports it. `cmd/agent-bus` is unchanged: `install.Handlers()` adds `controller.start` and `controller.stop`.

## Contract (WP01 definitions, WP03 vectors; first)

### `controller.start` and `controller.stop` (`schemas/cli/*.response.schema.json`)

```
agent-bus controller start --root P [--install-root P] [--wait-seconds N] [--restart]
agent-bus controller stop  --root P [--install-root P] [--wait-seconds N]
```

`--wait-seconds` is 1-300 (default 30); outside that, `usage_invalid`. `--install-root` defaults to 6a's `<ClientStateDir>/install`.

| Code | Status, exit | `controller.start` | `controller.stop` | `data` |
|---|---|---|---|---|
| `ok` | ok, 0 | registered or refreshed, started, ready | stopped, disabled, store free | `unit`, `registered` (`new`, `refreshed`, `current`), `ready` `{generation}` (start), `linger` (Linux), `log` |
| `unchanged` | ok, 0 | already active, current and ready | not active and store free | `unit` or null, `linger` (start, Linux) |
| `service_unverified` | uncertain, 3 | readiness not confirmed in the wait, or the unit failed | store still held at the end of the wait | `unit`, `action` (`start`, `stop`), `observed` (`absent`, `inactive`, `activating`, `active`, `failed`, `unknown`), `waited_seconds`, `log` |
| `service_unavailable` | refused, 2 | the user's manager cannot be reached; nothing registered | same; nothing stopped | `manager`, `reason` (`no_user_manager`, `no_gui_domain`, `scheduler_unavailable`, `manager_missing`) |
| `controller_unmanaged` | refused, 2 | store held and no active unit of ours | same | `root` |
| `update_incomplete` | uncertain, 3 | an install operation is open (start only) | — | 6a's `update_incomplete` data |
| `release_invalid` | refused, 2 | no active release, or it fails the pointer and digest checks | — | null |
| `root_not_found` | refused, 2 | no `endpoint.json` in the bus root | same | slice-1 shape |
| `usage_invalid`, `unsafe_location` (role `install_root`), `unsupported` (OS), `internal_error` | as slice 1 | | | slice-1 shapes |

`unit` is `{name, manager, file, bus_root, install_root}`. `log` is `journalctl --user -u <unit>` (Linux), the log path (macOS) or null (Windows). `linger` is `{enabled, command}` with `command` = `loginctl enable-linger <user>`.

### Unit record (`schemas/local/service-unit.schema.json`, `local.service-unit:1`)

`{schema_version: 1, unit, manager, bus_root, install_root, file, content_sha256, registered_at}`; owner-only; strict durable replace. See data-model.md.

### New codes (CR-2; slice-1 catalogue and envelope, delegated to `slice-6-contracts`)

| Code | Status | Exit | Retry | Message | Next step | Owner |
|---|---|---|---|---|---|---|
| `service_unavailable` | refused | 2 | no | The user's service manager could not be reached; nothing was registered or stopped. | Fix the cause in data.reason (on Linux, a user session or linger), then run the command again. | install |
| `service_unverified` | uncertain | 3 | no | The service manager accepted the request, but the controller's state was not confirmed. | Read data.observed and the log in data.log, then run the command again. | install |
| `controller_unmanaged` | refused | 2 | no | A controller for this bus root runs outside install's service unit; nothing was stopped or started. | Stop that controller where it was started, then run the command again. | install |

The catalogue count moves from 51 to 54 (`internal/schemacheck` `TestCatalogueEnvelope`).

### Surfaces text (WP01, `slice-6-contracts/surfaces.md`, new "Slice 6b" section)

- the two commands, options and results above; how `controller start` (the bus service) differs from `agent-bus start` (an agent), as the help text says (target-design.md:956);
- unit naming, the test prefix rule, unit locations, the exact unit contents below;
- readiness (`health.ready`), the stop wait, ownership, refresh;
- the journal steps and the E4 rules; the live read for plan and verify; linger;
- the E1 rule: "A controller that finds its store held at start-up exits 2 with `busy`, and a systemd unit does not restart it (`RestartPreventExitStatus=2`). launchd and Task Scheduler cannot filter exit codes; their throttle and restart count bound the retries. Transient start-up failures exit 3 and are restarted."
- the harness additions: `unit_inspect` (unit record, manager state, rendered file digest), the variables `unit.prefix` and `service.runtime_dir`, the supported reason `service:ci-only`, and teardown removal of every unit with the run's prefix.

### Vectors (WP03; ids `svc-*` and `in-*`; owner WP in brackets)

`vectors/service.json`:
- `svc-start-stop` [WP07] start `ok`, start again `unchanged`, stop `ok` (then the harness takes the store lock), stop again `unchanged`. Real manager (`service:ci-only`).
- `svc-start-refresh` [WP07] start under install root A, then under install root B: `ok` with `registered: "refreshed"`; `unit_inspect` shows B. Real manager.
- `svc-start-not-ready` [WP07] a bus root whose `listen` is taken by the fixture server: start with `--wait-seconds 3` gives `service_unverified` (`action: "start"`). Real manager.
- `svc-start-unmanaged` [WP07] fixture `root` (harness server) and no unit record: `controller_unmanaged`; the manager is never called.
- `svc-stop-unmanaged` [WP07] the same for stop: `controller_unmanaged`.
- `svc-stop-none` [WP07] no record, store free: `unchanged`.
- `svc-start-manager-unavailable` [WP07] Linux with `XDG_RUNTIME_DIR` set to `missing.root`: `service_unavailable` (`no_user_manager`); supported reason `os:linux` elsewhere.
- `svc-start-update-open` [WP07] an apply left open by `run_until_marker`: `update_incomplete` with the resume command; no unit record written.
- `svc-start-no-release` [WP07] empty install root: `release_invalid`.
- `svc-start-root-missing` [WP07] `missing.root`: `root_not_found`.
- `svc-start-prefix-invalid` [WP07] `AGENT_BUS_TEST_UNIT_PREFIX=agent-bus-` : `usage_invalid`.
- `svc-start-wait-invalid` [WP07] `--wait-seconds 0`: `usage_invalid`.
- `svc-run-listen-taken` [WP03] E1 exit 3: `controller run` on a root whose `listen` is the fixture server's: `internal_error`, exit 3. (`cl-run` already pins exit 2 for `busy`.)

`vectors/install-service.json`:
- `in-plan-live` [WP08] our unit active: `install plan --root` returns `ok`, the plan has `controller` and `store.generation: null`.
- `in-apply-service-restart` [WP08] our unit active, scoped apply: `ok`; `install_inspect` shows the four controller steps; `health.ready` answers afterwards. Real manager.
- `in-apply-service-unmanaged` [WP08] fixture `root` (harness server), scoped apply: `busy` with `data.reason: "controller_running"`; nothing staged past the journal.
- `in-apply-binary-unit-active` [WP08] binary-only apply with our unit active: `restart_required` with `data.restart.units`. Real manager.
- `in-rollback-service-restart` [WP09] our unit active, scoped `install rollback`: the four controller steps and `restart_required`-free `ok`. Real manager.
- `in-verify-live` [WP09] fixture `root` recorded as the install's bus root, server running: `install verify` `ok` with `data.live`.

Golden-file vectors (Go tests, ids recorded in `contract-tests.md`): `svc-golden-systemd`, `svc-golden-launchd`, `svc-golden-task` [WP04], comparing `Render` for the fixture unit with `units/*` on every OS.

Every new code has a CI vector: `service_unavailable` (`svc-start-manager-unavailable`, ubuntu), `service_unverified` (`svc-start-not-ready`), `controller_unmanaged` (`svc-start-unmanaged`). The delegation gate requires them in the slice-6 package.

## Unit contents (E6; WP01 goldens, WP04 renderer)

Inputs: `exe` = `<install-root>/current/agent-bus[.exe]` (6a's `restartCommand` path), `bus` = the bus root's physical path, `name`. A path with a control character, newline or NUL is `usage_invalid` before anything is written.

**Linux** (`<user unit dir>/<name>.service`; each `ExecStart` word double-quoted, with `\` and `"` escaped, `%` as `%%` and `$` as `$$`):

```ini
# Managed by agent-bus install. Changes are replaced by controller start.
[Unit]
Description=agent-bus controller <sha12>
StartLimitIntervalSec=300
StartLimitBurst=5

[Service]
Type=simple
ExecStart="<exe>" "controller" "run" "--root" "<bus>"
Restart=on-failure
RestartSec=5
RestartPreventExitStatus=2
UMask=0077

[Install]
WantedBy=default.target
```

**macOS** (`~/Library/LaunchAgents/<name>.plist`; XML-escaped strings):

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string><name></string>
	<key>ProgramArguments</key>
	<array><string><exe></string><string>controller</string><string>run</string><string>--root</string><string><bus></string></array>
	<key>RunAtLoad</key><true/>
	<key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
	<key>ThrottleInterval</key><integer>30</integer>
	<key>Umask</key><integer>63</integer>
	<key>ProcessType</key><string>Background</string>
	<key>StandardOutPath</key><string><install-root>/logs/<name>.log</string>
	<key>StandardErrorPath</key><string><install-root>/logs/<name>.log</string>
</dict>
</plist>
```

**Windows** (task `\<name>`; XML copy at `<install-root>\units\<name>.xml`, written as UTF-16LE with a BOM; `<Arguments>` quoted with the Windows argument rules; XML-escaped; `<sid>` is the current user's SID):

```xml
<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo><Description>agent-bus controller <sha12></Description></RegistrationInfo>
  <Triggers><LogonTrigger><Enabled>true</Enabled><UserId><sid></UserId></LogonTrigger></Triggers>
  <Principals><Principal id="Author"><UserId><sid></UserId><LogonType>InteractiveToken</LogonType><RunLevel>LeastPrivilege</RunLevel></Principal></Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <RestartOnFailure><Interval>PT1M</Interval><Count>5</Count></RestartOnFailure>
    <Enabled>true</Enabled>
  </Settings>
  <Actions Context="Author"><Exec><Command><exe></Command><Arguments>controller run --root <bus quoted></Arguments></Exec></Actions>
</Task>
```

The goldens use the fixture inputs `/example/install root/current/agent-bus`, `/example/bus root` (POSIX) and `C:\example\install root\current\agent-bus.exe`, `C:\example\bus root`, SID `S-1-5-21-1-2-3-1001` (Windows), so they cover a space. The renderer takes `goos` as a parameter; the golden test runs all three on every OS.

**Rate limits:** systemd 5 starts per 300 s, then the unit stays failed; launchd at most one start per 30 s; Task Scheduler 5 restarts at 1-minute intervals.

## Managers (WP06)

```go
package service
type Manager interface {
    Name() string                                  // "systemd", "launchd", "task_scheduler"
    Available(ctx context.Context) error           // *contract.Refusal service_unavailable
    Register(ctx context.Context, u Unit, content []byte) (file string, err error)
    Start(ctx context.Context, name string) error  // enable, then start
    Stop(ctx context.Context, name string) error   // stop, then disable
    Active(ctx context.Context, name string) (State, error)
    Remove(ctx context.Context, name string) error // 6c; used now only by test cleanup
}
```

| | Linux | macOS | Windows |
|---|---|---|---|
| program | `/usr/bin/systemctl` or `/bin/systemctl` | `/bin/launchctl` | `%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe -NoProfile -NonInteractive -Command` |
| Available | `systemctl --user show-environment` succeeds | `launchctl print gui/<uid>` succeeds | `Get-ScheduledTask -TaskPath '\'` succeeds |
| Register | write the unit file (owner-only, strict replace), `daemon-reload` | write the plist; `bootout` if loaded | write the XML copy; `Register-ScheduledTask -Xml ... -TaskName <name> -Force` |
| Start | `enable`, `start` | `enable gui/<uid>/<name>`, `bootstrap gui/<uid> <plist>` (or `kickstart` if loaded) | `Enable-ScheduledTask`, `Start-ScheduledTask` |
| Stop | `stop`, `disable` | `bootout gui/<uid>/<name>`, `disable gui/<uid>/<name>` | `Stop-ScheduledTask`, `Disable-ScheduledTask` |
| Active | `is-active` text | `print gui/<uid>/<name>`: `state = running` | `(Get-ScheduledTask).State` |
| Remove | `disable`, delete the file, `daemon-reload` | `bootout`, delete the plist | `Unregister-ScheduledTask -Confirm:$false`, delete the copy |

Every program call has a 20 s timeout and goes through one `runner` function that tests replace with a fake (the backends are unit-tested on every OS against recorded outputs). The real calls run only in the smoke and the `service:ci-only` vectors. The PowerShell script text contains only the validated unit name and single-quoted paths (`'` doubled).

Primitives on top (`wait.go`): `WaitReady(ctx, m, name, bus, wait)` polls `cli.RootReady(ctx, bus)` every 250 ms and `m.Active` every 1 s (2 s on Windows); it ends early on `failed` or on `inactive` after the first `active`. `WaitStopped(ctx, bus, wait)` probes `storage.LockRoot(bus)` every 250 ms. `record.go` reads and writes unit records; `Lookup(installRoot, bus)` returns the record for a bus root (the 6c lookup by suite); `List(installRoot)` returns all of them.

## Start and stop semantics (WP07)

**`controller start`:**
1. Validate options and the test prefix; resolve the install root (6a rules) and the bus root's physical path; OS not linux, darwin or windows: `unsupported`.
2. An open install journal: `update_incomplete` (6a's `pendingInstall`).
3. The active release passes 6a's pointer and digest checks, else `release_invalid`.
4. `endpoint.json` present, else `root_not_found`.
5. Ownership: if the store lock is held and there is no record, or the record's unit is not `active`: `controller_unmanaged`. The manager is not called when there is no record.
6. `Available`, else `service_unavailable`.
7. Render; if there is no record, the digest differs or the manager reports `absent`: `Register`, then write the record (`registered` = `new` or `refreshed`). A refreshed unit that is `active` is stopped first.
8. If the unit is `active` and was not refreshed and `--restart` is absent: poll readiness; ready gives `unchanged`. With `--restart`: `Stop`, `WaitStopped`, then step 9.
9. `Start`, then `WaitReady`: `ok` or `service_unverified`.

**`controller stop`:** steps 1, 4 and 6 as above (no release or journal check: stopping is always allowed). No record: store free gives `unchanged`, held gives `controller_unmanaged`. Record present: `Active` is `active` or `activating` → `Stop`, `WaitStopped` → `ok` or `service_unverified`; otherwise store free gives `unchanged` (it still disables), held gives `controller_unmanaged`.

**Idempotence:** both commands are safe to re-run; neither holds the install lock longer than the record write (start takes `install.lock` around steps 2, 3 and 7, so it never races an apply).

**The restart seam** (`restart.go`, `render.go`): `restartCommand` returns `<install-root>/current/agent-bus controller start --root <bus> --install-root <install-root>`, quoted for `sh` or PowerShell as today (CR-4).

## E4: stop and start around store-scoped updates (WP08 apply, WP09 rollback)

### When install stops the controller

At plan time and again at apply preflight: a record for the scoped bus root exists and the manager reports it `active` ("ours"). Then:
- **plan** reads the store stamp live: `controller status` through the operator's configured client (`cli.Client.Call` with `Root`), giving `format`; `hat` and `origin` from `endpoint.json` and `scope.origin`; `generation` null. The plan gains `controller: {unit, manager}`. If the status read fails, the result is `busy` as today, with `data.reason: "status_unreadable"`.
- **not ours and the store is held**: `busy` with `data.reason: "controller_running"`, before any effect (today's refusal, now explained).
- **no controller**: 6a's path unchanged, and success ends in `restart_required` with the new seam command.

### Journal steps (CR-1)

| # | Step | Effect | Recorded after |
|---|---|---|---|
| … | 6a `approved`, `staged` | — | as 6a |
| s1 | `controller_stopping` `{unit}` | intent; `effects` gains `controller` | before `Stop` |
| s2 | `controller_stopped` | `Stop` (stop and disable) | `WaitStopped` succeeded (store lock taken by the next 6a step) |
| … | 6a `switching` … `checked`, or the rollback steps | as 6a | as 6a; the plan's `store.generation` null means the under-lock check compares `format`, `hat` and `bus_origin` only |
| e1 | `controller_starting` `{unit}` | intent | before `Start`, after the store lock is released |
| e2 | `controller_started` | `Start` | `WaitReady` succeeded; `effects` drops `controller` |

### Results

- Success, ready: `ok` (scoped apply and rollback no longer return `restart_required` when ours).
- Success, not ready: the operation closes with `service_unverified` (`action: "start"`, next step the `controller start` command); the update stays applied.
- `Stop` cannot free the store in the wait: start the unit again (e1, e2) and close with `service_unverified` (`action: "stop"`); no 6a effect happened.
- 6a failure results (`post_switch_check_failed`, `rollback_unverified` with `store_written`, `staging_*` after s1): e1 and e2 run first; the 6a code is returned with `data.controller` `{code, command}` (`ok` or `service_unverified`).
- Results that leave the operation open (`rollback_unverified` `interrupted`/`store_busy`, `update_incomplete`): no start; `effects` contains `controller`, and `install status` shows it with the resume command.

### Recovery after a crash

- Between s1 and e2 the unit is disabled, so a reboot does not start it against a half-updated store.
- A re-run of the identical command reads the journal: if s1 is recorded and e2 is not, it calls `Stop` again when the unit is `active` (idempotent) before any store step, then continues from the last 6a step, and ends with e1 and e2.
- `controller start` refuses while the operation is open (`update_incomplete`), so the operator resumes the update instead of starting a controller in the middle of it.
- Crash tests use `applyCheckpoint` hooks at `before controller stop`, `after controller stopped`, `before controller start` and `after controller started`, in apply and rollback.

### Binary-only apply

Never stops or starts a unit. After closing, if any record under this install root has an `active` unit, the result is `restart_required` with `data.restart.units` `[{unit, bus_root, command}]`, where `command` is `controller start --root <bus> --install-root <install-root> --restart`; `next_step.command` is that command when there is one unit, else null (the 300-character rule of 6a applies too). Otherwise `ok`, as today. (Research R-2 item 19 records the precedent.)

```mermaid
flowchart LR
  P[preflight: plan, digest] --> A[approved] --> S[staged] --> O{our unit active?}
  O -- yes --> S1[controller_stopping] --> S2[controller_stopped] --> U[6a switch, migrate, check]
  O -- no, store held --> B[busy: controller_running]
  O -- no controller --> U6[6a steps] --> R[restart_required: controller start]
  U -- pass --> E1[controller_starting] --> E2[controller_started] --> OK[ok]
  U -- fail, closed --> RB[6a rollback] --> E1f[controller_starting] --> F[6a failure code + data.controller]
  E2 -- not ready --> SU[service_unverified]
```

## E5: live verify (WP09)

`install verify` with a recorded bus root: if `storage.LockRoot` succeeds, today's strict read-only check. If the store is held, read `controller status` through the operator's configured client (endpoint from the bus root, operator bearer from the client's store): `ok` with `data.live` `{format, binary_format, generation, version}` when `format` and `binary_format` equal the active release's `store_format`; `release_invalid` when they differ; `busy` (retry 1 s, as today) when the status cannot be read. The same helper (`live.go`, WP08) serves the live plan.

## E3: linger (WP06 probe, WP09 status)

`service.Linger()` on Linux: the user name from `os/user`, `enabled` = `/var/lib/systemd/linger/<user>` exists, `command` = `loginctl enable-linger <user>`. `install status` adds `data.linger` on Linux (both `ok` and `update_incomplete`). `controller start` reports it too. Nothing ever runs `loginctl`.

## E1: exit codes and the freeze row (WP03)

No product change: `cl-run` pins `busy` with exit 2, and `svc-run-listen-taken` pins exit 3 for a transient failure. Freeze row text (allocate the next free row at integration, after D50; the 4a mission may take rows in parallel):

> E1 (lead ruling 2026-12-01 17:40Z). A controller that finds its store lock held at start-up returns `busy` (refused, exit 2), and its unit does not restart it (`RestartPreventExitStatus=2` on systemd; launchd's `ThrottleInterval` and Task Scheduler's restart count bound the others). This resolves research-brief.md:376-392, which listed lock contention as transient (exit 3). Other transient start-up failures exit 3 and are restarted. | `../slice-6-contracts/surfaces.md` (Slice 6b), `cl-run`, `svc-run-listen-taken` | Lock contention at start-up means another controller owns the store; restarting cannot help and would fight it.

## CI (E7; WP10)

- The `test` job already runs `go test ./...` on 3 OSes, so the three golden tests run everywhere.
- `vectors-slice6` gains, before the vector gate:
  - ubuntu: `sudo loginctl enable-linger "$USER"`, then export `XDG_RUNTIME_DIR=/run/user/$(id -u)` and wait (up to 10 s) for `systemctl --user show-environment` to succeed;
  - every runner: `AGENT_BUS_SERVICE_SMOKE=1` and a per-run `AGENT_BUS_TEST_UNIT_PREFIX=agent-bus-test-<run id>-` for the harness.
- A new step runs `go test -count=1 -v -run '^TestServiceSmoke$' ./internal/e2e` and requires `--- PASS: TestServiceSmoke/register_start_stop (` on each runner. The smoke installs a release into a temporary install root, configures a temporary bus, runs `controller start`, reads `health.ready`, runs `controller stop`, checks the store lock is free, and removes the unit with `Remove`.
- **Gap rule:** a runner where a real manager cannot run (for example no `gui/<uid>` domain) makes the smoke print `SERVICE-GAP: <os>: <reason>` and skip; the CI step then requires that line instead of the PASS line, appends it to the job summary, and the gap is recorded in `contract-tests.md` with the evidence. Nothing is faked: the `service:ci-only` vectors on that runner are reported unsupported with the same reason, never passed.
- The ordinary-user Windows check (the runner is an administrator) and any live check stay manual, under Kent's go.

## Size gate per component

Measured at 70f03056 (`go test ./internal/buildgate -run TestSizeGate -v`):

| Component | Now | Gate | 6b estimate | After (low to high) | Fits |
|---|---|---|---|---|---|
| service (new, `internal/service`) | 0 | **none; propose 1,200** | +690 to +1,020 (names and render 230-330, three backends 300-430, runner and availability 40-60, wait and records 120-200) | 690 to 1,020 | needs a ruling (Q1) |
| install | 4,620 | 5,200 | +445 to +735 (start/stop handlers 120-180, apply E4 and live plan 200-320, rollback E4 60-110, verify 40-70, status 20-40, seam 5-15) | 5,065 to 5,355 | **fits only at the low end** |
| cli | 4,225 | 4,450 (shared with 4a) | +30 to +55 (two `define` rows, help text, `RootReady`) | 4,255 to 4,280 | yes, 170-195 left for 4a |
| contract | 1,138 | 1,200 | +6 to +10 (3 codes) | 1,144 to 1,148 | yes |
| platform | 1,429 | 1,500 | 0 (`os/user` gives the Windows SID and the user name) | 1,429 | yes |
| storage, api, status | — | — | 0 | — | yes |
| total (tracking) | 27,623 | — | +1,171 to +1,820 | 28,794 to 29,443 | reported |

Install crosses its gate at the high estimate, and the lead notes estimates run 2-4x low; at 2x, install would need about 5,900. Placing the service code under `internal/install` instead would need install at 5,755 to 6,375. **These need a ruling before WP04 (Q1).** Every product WP reports its measured lines per component in its handoff and stops before crossing a gate; nothing is squeezed. Gate rows land in WP04, the first WP that needs one, as its first edit.

## Change requests (for the lead)

- **CR-1, widen 6a's frozen slice-6 schemas** (E3, E4, E5): journal step names (four), `effects` `controller`, journal `result` `service_unverified`; the plan's optional `controller` member with `store.generation` nullable only when it is present (both apply and rollback plans; the digest covers them); `install.apply`/`install.rollback` code `service_unverified`, `data.controller`, `data.restart.units`; `install.status` `data.linger`; `install.verify` `data.live`; `busy` `data.reason` (`controller_running`, `status_unreadable`) where the envelope constrains it. All optional members (the ARCH-12 surfaces line covers optional widening by ruling; these are machine files and CLI results, not store records). Freeze row and pin in WP03. *Reason:* E4 needs journalled stop and start and a stable digest across the stop; E3 and E5 need somewhere to report.
- **CR-2, three new codes** in the slice-1 catalogue and envelope with delegation to `slice-6-contracts` (E8; mandated, still a freeze row): `service_unavailable`, `service_unverified`, `controller_unmanaged` (texts above). *Reason:* no existing code says "the manager cannot be reached", "accepted but not confirmed" or "someone else's controller" truthfully.
- **CR-3, the E1 freeze row** (mandated): text above.
- **CR-4, the restart seam's command text**: `restart_required` now names `controller start ... --install-root ...` instead of `controller run`; the slice-6 surfaces text that says "Slice 6b supplies the service restart" is replaced. The 6a vectors bind the command to a variable (`in-apply-migrate`, `in-verify-ok`); if any 6a vector asserts the literal text, WP03 updates it under the same freeze row. *Reason:* the seam was built for exactly this replacement.

## Open questions for the operator

1. **Gates (before WP04).** Approve a `service` budget row of 1,200 for `internal/service`, and raise install to 5,600 now (or rule at WP08 from measurements)? Recommendation: yes to both; the alternative (everything under install) needs install near 6,400.
2. **Real units in tests only on CI.** The plan registers test-prefixed units only where `AGENT_BUS_SERVICE_SMOKE=1` (CI). Implementers' local runs report those vectors as `service:ci-only`. Recommendation: keep; it keeps every unit registration off any machine that runs a live bus.
3. **Live plan and verify use the operator's configured client.** On a machine whose client is configured for another bus, both return `busy` (`status_unreadable`). Recommendation: accept for 6b; multi-suite credential lookup belongs with suite registration (6c).
4. **Windows logs.** A Scheduled Task cannot redirect output without a shell, which E6 forbids; 6b captures no controller log on Windows. Recommendation: accept, and open a follow-up issue (an in-binary log file option would fix it).
5. **macOS log growth.** launchd does not rotate `<install-root>/logs/<unit>.log`. Recommendation: accept for 6b; rotation with the Windows log follow-up.
6. **Binary-only apply.** Confirm `restart_required` with the unit list rather than an automatic restart (research R-2 item 19).

## Implementation Concern Map

### IC-01 — Contracts

- **Purpose**: the schemas, codes, goldens, surfaces, vectors and freeze rows everything else builds against.
- **Relevant requirements**: FR-001, FR-010, NFR-003
- **Affected surfaces**: `docs/design/slice-1-contracts/`, `docs/design/slice-6-contracts/`, `docs/design/contract-standard.md`, `internal/contract`, `internal/contracttest`
- **Sequencing/depends-on**: none
- **Risks**: freeze rows taken in parallel by 4a (allocate at integration); the 6a vectors that may assert the seam's literal text.

### IC-02 — Units and managers

- **Purpose**: render the three unit formats and drive the three managers behind one interface, with readiness and stop waits.
- **Relevant requirements**: FR-002, FR-011, FR-012, FR-014
- **Affected surfaces**: `internal/service`, `internal/cli` (`RootReady`), `internal/buildgate`
- **Sequencing/depends-on**: IC-01
- **Risks**: runner differences (linger, `gui/<uid>`, the admin token); PowerShell start-up time on Windows.

### IC-03 — Operator commands

- **Purpose**: `controller start` and `controller stop`, ownership, refresh, the restart seam.
- **Relevant requirements**: FR-003, FR-004, FR-005, FR-013
- **Affected surfaces**: `internal/install`, `internal/cli/commands.go`
- **Sequencing/depends-on**: IC-02
- **Risks**: two install roots naming one bus root.

### IC-04 — Updates and reads on a running bus

- **Purpose**: E4 journal steps in apply and rollback, the live plan, E5 verify and E3 linger.
- **Relevant requirements**: FR-006, FR-007, FR-008, FR-009
- **Affected surfaces**: `internal/install`
- **Sequencing/depends-on**: IC-03
- **Risks**: the digest across a stop; recovery between stop and start; install's size gate.

### IC-05 — CI proof

- **Purpose**: the real smoke per runner and the gap rule.
- **Relevant requirements**: FR-014, NFR-002, SC-001
- **Affected surfaces**: `internal/e2e`, `.github/workflows/ci.yml`
- **Sequencing/depends-on**: IC-04
- **Risks**: a runner that cannot host a user manager; it must show as a recorded gap.

## Proposed work-package split (10)

Each WP is one Codex run. Acceptance always includes `gofmt -l .` empty and `GOTOOLCHAIN=go1.27.4 go test ./...`. Product WPs run the per-id runner from WP07 on (`go run ./cmd/contract-test run --cli <bin> --secondary-bin <bin2> --only <ids> docs/design/slice-6-contracts`); `service:ci-only` ids are proven on PR CI. Every product WP reports measured lines per component.

| WP | Component(s) | Owns (literal paths) | Size budget | Depends | Shared contract files | Acceptance (commands; vector ids) |
|---|---|---|---|---|---|---|
| WP01 | Contract definitions | `docs/design/slice-1-contracts/catalogue.json`, `docs/design/slice-1-contracts/schemas/envelope.schema.json`, `docs/design/slice-1-contracts/coverage-delegation.json`, `docs/design/contract-standard.md`, `docs/design/slice-6-contracts/README.md`, `docs/design/slice-6-contracts/surfaces.md`, `docs/design/slice-6-contracts/schemas/**`, `docs/design/slice-6-contracts/units/**`, `internal/contract/codes.go` (+ test), `internal/schemacheck/check_test.go` | contract +6 to +10; docs | none | **slice-1 catalogue, envelope and delegation list; slice-6 surfaces.md** | `go run ./cmd/contract-test validate docs/design/slice-1-contracts`; slice-5 validates; slice-6 schemas compile (vector coverage gaps allowed until WP03); `go test ./internal/contract ./internal/schemacheck` |
| WP02 | Contract tooling and harness | `internal/contracttest/validate/**`, `internal/contracttest/run/service.go`, `internal/contracttest/run/service_test.go`, `internal/contracttest/run/registry.go`, `internal/contracttest/run/cli.go` | not gated, 250-400 | WP01 | none | `go test ./internal/contracttest/...`; `unit_inspect`, `unit.prefix`, `service.runtime_dir`, `service:ci-only` and prefix teardown have self-tests |
| WP03 | Vectors and freeze | `docs/design/slice-6-contracts/vectors/service.json`, `docs/design/slice-6-contracts/vectors/install-service.json`, `docs/design/slice-6-contracts/contract-tests.md`, `docs/design/slice-1-contracts/freeze.md`, `internal/contracttest/gates/testdata/freeze-rows.txt`, `internal/contracttest/gates/testdata/frozen-vector-ids.txt`, `internal/contracttest/gates/frozen_ids_test.go` | docs, 19 vectors | WP01, WP02 | **freeze.md and its pin; the frozen-id list; contract-tests.md** | slices 1, 5, 6 validate; delegation gate; `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows`, commit the pin; `go test ./internal/contracttest/...`; per-id runner on HEAD: `svc-run-listen-taken` |
| WP04 | Service core: names, prefix, rendering; gate rows | `internal/buildgate/gates_test.go`, `internal/service/doc.go`, `internal/service/name.go`, `internal/service/unit.go`, `internal/service/render.go` (+ tests) | service +230 to +330 | WP01 | gate rows (only owner of `gates_test.go`) | `go test ./internal/service ./internal/buildgate`; Go-test vectors `svc-golden-systemd`, `svc-golden-launchd`, `svc-golden-task` |
| WP05 | CLI: commands, help, readiness read | `internal/cli/commands.go`, `internal/cli/ready.go` (+ tests) | cli +30 to +55 | WP01 | none | `go test ./internal/cli ./cmd/agent-bus`; help test for `start` against `controller start`; `RootReady` against a test TLS server |
| WP06 | Managers and primitives | `internal/service/manager.go`, `internal/service/exec.go`, `internal/service/systemd.go`, `internal/service/launchd.go`, `internal/service/taskscheduler.go`, `internal/service/record.go`, `internal/service/wait.go`, `internal/service/linger.go` (+ tests) | service +460 to +690 | WP04, WP05 | none | `go test ./internal/service` on 3 OSes (fake runner); `GOOS=windows go vet ./internal/service`; `GOOS=darwin go vet ./internal/service` |
| WP07 | `controller start`, `controller stop`, restart seam | `internal/install/controller_service.go`, `internal/install/restart.go`, `internal/install/render.go`, `internal/install/handlers.go` (+ tests) | install +125 to +195 | WP03, WP06 | none | `go test ./internal/install`; per-id runner `svc-start-unmanaged,svc-stop-unmanaged,svc-stop-none,svc-start-manager-unavailable,svc-start-update-open,svc-start-no-release,svc-start-root-missing,svc-start-prefix-invalid,svc-start-wait-invalid`; on PR CI `svc-start-stop,svc-start-refresh,svc-start-not-ready` |
| WP08 | E4 apply, live plan, journal steps, binary-only units | `internal/install/apply.go`, `internal/install/plan.go`, `internal/install/approval.go`, `internal/install/journal.go`, `internal/install/live.go`, `internal/install/service_steps.go` (+ tests) | install +200 to +320 | WP07 | none | `go test ./internal/install` (crash tests at the four checkpoints; a fake manager); per-id runner `in-apply-service-unmanaged`; on PR CI `in-plan-live,in-apply-service-restart,in-apply-binary-unit-active`; every 6a `in-apply-*` and `in-plan-*` id still passes |
| WP09 | E4 rollback, E5 verify, E3 status | `internal/install/rollback_cmd.go`, `internal/install/rollback.go`, `internal/install/verify.go`, `internal/install/status.go` (+ tests) | install +120 to +220 | WP08 | none | `go test ./internal/install`; per-id runner `in-verify-live`; on PR CI `in-rollback-service-restart`; every 6a `in-rollback-*`, `in-status-*`, `in-verify-*` id; then `vectorgate --select all-ci --require-zero-gaps docs/design/slice-6-contracts` |
| WP10 | Service smoke and CI | `internal/e2e/service_smoke_test.go`, `internal/e2e/service_helpers_test.go`, `.github/workflows/ci.yml` | e2e not gated, 200-320; CI ~40 | WP09 | none | `go test -count=1 -v -run '^TestServiceSmoke$' ./internal/e2e` (skips locally without the opt-in); CI green on 3 OSes with a PASS line or a recorded `SERVICE-GAP` per runner; every earlier vectorgate |

Notes:
- Shared contract files have one owner each: the slice-1 catalogue, envelope and delegation list and slice-6 `surfaces.md` are WP01's; `freeze.md`, its pin, the frozen-id list and `contract-tests.md` are WP03's; `internal/buildgate/gates_test.go` is WP04's. A later change to any of them goes back through a WP the lead assigns that file.
- WP04 lands every ruled gate row (the `service` row, its `allowedEdges` entry, install's `internal/service` edge, and any install change) as its first edit.
- WP02 and WP04 can run in parallel with each other after WP01; WP05 can run in parallel with WP02 to WP04.
- Owned files are disjoint and path-specific; `finalize-tasks --validate-only` checks them at tasks time.
- The real-binary per-id runner runs from WP03 (`svc-run-listen-taken` on HEAD) and in every product WP, not only at the end (lesson 11).

## Post-plan review R1 revision (2026-12-01)

Source: the Codex gpt-6.2-astra post-plan review, round 1 (REVISE: 10 high, 3 medium), and the lead's rulings of 18:01Z and 18:05Z. This section governs wherever it differs from the text above. Research R-6 items 26-39 hold each decision with its alternative.

### Lead rulings applied

- **Gates (18:01Z):** service 1,200 (new row for `internal/service`, with its `allowedEdges` entry) and install 5,800. Reason text: `lead recalibration 2026-12-01 (7): 6b after plan`. Platform 1,500, api 1,750 and cli 4,450 (shared) are unchanged. The rows land in WP05, the first WP that needs them, as its first edit.
- **Q2 (18:01Z):** binary-only apply returns `restart_required` with `data.restart.units` and the `controller start` command, and restarts nothing.
- **CR-1 to CR-4 accepted (18:01Z):** WP03 records each in a freeze row with its pin. CR-1 is narrowed by R1-1 and R1-6 (below). Follow-up kentonium3/agent-bus#88 covers the Windows log and macOS rotation.
- **F2 refined (18:01Z):** OS-consumed paths in 6b contracts use `native_abs_path` from kentonium3/agent-bus#87, which is open at the time of writing. **Dependency:** WP02 needs that definition on the base. If kentonium3/agent-bus#87 has not merged when WP02 starts, WP02 stops and reports to the lead; it does not define its own.
- **R1-3 and R1-10 (18:05Z):** full ADOPT, strict. R1-10 is a secrets issue under the hygiene rule.

### Dispositions

| R1 | Disposition | Change |
|---|---|---|
| R1-1 | ADOPT-LEAN | The plan binds the live generation from the authenticated `controller status`. Under the lock after the stop, the format, hat and origin must be equal and the generation at least the approved one, else `approval_stale` through the finalizer (controller started first). Exact equality is rejected: a running bus writes in normal use. The full locked stamp stays in 6a's `migrating` intent. Tests: a write during staging is accepted; a store replaced by a lower generation is stale. A higher-generation replacement put in place by the operator mid-apply is a documented limit. |
| R1-2 | ADOPT | Disable, then stop, then confirm: the unit is quiescent (systemd `ActiveState` inactive or failed, with no `auto-restart` substate; launchd label not loaded; the task not `Running`) and the store lock is free. Resume re-runs the whole stop sequence when `controller_stopping` is recorded without `controller_stopped`, and the whole start sequence when `controller_starting` is recorded without `controller_started`, whatever state it observes. Fake-manager tests interrupt between disable and stop, between stop and confirm, and with a pending restart. |
| R1-3 | ADOPT | `controller start` and `controller stop` hold `install.lock` from the journal check through the manager mutation and its readiness or stop confirmation. Store-lock probes are try-and-release. Tests: paused fake-manager interleavings of start against apply, and stop against apply's final start. |
| R1-4 | ADOPT | One finalizer (`internal/install/finalize.go`) records `finalizing {code}`, runs the start steps, then closes. Every terminal decision after `controller_stopping` goes through it: `refuseStoreWrite` (`rollback_store.go`), post-stop `approval_stale`, `post_switch_check_failed`, `previous_release_incomplete`, `snapshot_unusable`, `store_written` and `staging_*`. Only `interrupted`, `store_busy` and `update_incomplete` leave the operation open with the controller stopped and `controller` in `effects`. Crash tests run after each decision and before the start outcome is durable. |
| R1-5 | ADOPT-LEAN | Lean refusal, no takeover machinery. Ownership needs this install root's record and a manager-registered executable equal to this install's `current` binary (read back per manager). Otherwise `controller_unmanaged` (`other_install`); a same-name unrelated unit is refused the same way. A stale record whose executable does not match authorizes nothing. Moving a unit between install roots is documented: remove it first (6c). The record gains `exec`. |
| R1-6 | ADOPT-LEAN | No new journal members (6a decodes with `RejectUnknownMembers`); the step-level `unit` is withdrawn. A rollback retains its own executable (`retainInstaller`) as its resume and service-control writer. Restart and resume commands name the retained installer, so CR-4's command is `<retained installer> controller start --root <bus> --install-root <root>`. The unit still runs `current/agent-bus controller run`, which every release has. Test: CI builds 70f03056 and runs its `install status` and `install verify` over a closed 6b journal. Rollback to a pre-6b release with our unit active is a documented limit. |
| R1-7 | ADOPT | The PowerShell source is a constant, with data passed through the child's environment and `-LiteralPath`. `%` in either root is refused on Windows (`usage_invalid`, `unrepresentable_path`). The Windows smoke reads back `Execute` and `Arguments` and runs that command line, with a space and a typographic apostrophe in both roots. |
| R1-8 | ADOPT | Graceful stop. The controller honours `<bus>/controller.stop` on every OS by cancelling its run context, which writes the carry file and exits 0 (`internal/api/stoprequest.go`, about 30 lines). Install uses it on Windows, and forces `Stop-ScheduledTask` only after the wait (`data.stop: "forced"`). Linux and macOS rely on the managers' SIGTERM, which the CLI already handles gracefully. Windows CI: stop with pending counters, check the process ended and the lock is free, restart, and check the counts survived exactly once. |
| R1-9 | ADOPT | Before launch: a `health.ready` answer is refused as `controller_unmanaged` (`listener_in_use`). After launch, success needs a validated `health.ready` with the root's trust, server name and origin, plus a held store lock, plus `active` read from the manager after the probe. Test: a valid-TLS occupied listener as well as the port conflict. |
| R1-10 | ADOPT (strict) | The product accepts a test prefix only with both roots under the OS temporary directory. The harness runs real-manager steps only with `AGENT_BUS_SERVICE_SMOKE=1` and `GITHUB_ACTIONS=true`, using a prefix it generated and injected itself (it fails closed when the child would not receive it). It cleans up the exact units named in results, then sweeps its prefix. Manager output and environment values never reach results, errors, logs or CI output. Tests: the smoke flag alone; a missing child prefix; a secret marker through the fake runner, absent from every envelope, stderr and log. |
| R1-11 | ADOPT | Re-split below:<br>• the codes, delegation and vectors land together (WP03), so `go test ./...` passes at every WP;<br>• the CI enablement lands early (WP04);<br>• every product WP depends on the completed contracts;<br>• `rollback_store.go` and `compensate.go` are assigned (WP12);<br>• the managers and the primitives are separate WPs. |
| R1-12 | ADOPT | A typed `capability_absent` outcome, decided only by the harness's prerequisite probe before any step. `vectorgate --allow-capability service-manager` accepts only that outcome. CI allows it on macOS and fails if Linux or Windows report it. A failure after the probe fails. |
| R1-13 | ADOPT | One invocation deadline (wait plus 5 s); each manager call gets `min(remaining, 20 s)`. Test: a stalled fake manager returns `service_unverified` (`observed: "unknown"`) within the bound. The smoke measures NFR-005 on Linux. |
| Note E1 | ADOPT | The freeze row states the actual guarantees: systemd suppresses restart on exit 2; launchd spaces restarts by 30 s; Task Scheduler makes 5 retries, 1 minute apart. The Linux smoke checks that a unit whose store is held ends `failed` with `NRestarts=0`. |
| Note unit files | ADOPT | A new `platform.PublishUserFile`: a 0600 file published into an existing directory that the user owns and that is not writable by group or other. It never changes the directory's mode and refuses an unsafe parent. The install-root `logs/` directory is owner-only. |
| Note per-user | — | No change. |
| Note E5 | ADOPT | Only lock contention selects the live path. The 6a pointer, digest and after-read checks are kept. `data.live` adds `current` (the version equals the active release). |
| Note size/CRs | — | Ruled (above). |

### Amended contract (deltas to "Contract" above)

- **CR-1, narrowed:**
  - Journal: step names `controller_stopping`, `controller_stopped`, `finalizing`, `controller_starting`, `controller_started`; effect `controller`; result `service_unverified`. No new members.
  - The plan's `controller` member is kept; `store.generation` stays required (a floor when `controller` is present).
  - `install.apply` and `install.rollback`: `service_unverified`, `data.controller`, `data.restart.units`.
  - `install.status`: `data.linger`. `install.verify`: `data.live` (`format`, `binary_format`, `generation`, `version`, `current`).
  - `busy`: `data.reason`.
- **New members:**
  - `controller.stop`: `data.stop` (`graceful`, `forced`).
  - `controller_unmanaged`: `data.reason` (`not_ours`, `other_install`, `listener_in_use`).
  - `usage_invalid`: `data.reason: "unrepresentable_path"` on Windows.
  - The unit record gains `exec` (`native_abs_path`).
- **Vectors:**
  - `svc-start-refresh` is withdrawn; refresh within one install root is a Go test.
  - Added `svc-start-other-install` [WP10] (real manager).
  - Added `svc-start-listener-in-use` [WP10] (a second root sharing the fixture's endpoint files).
  - Added `svc-start-path-unrepresentable` [WP10] (supported reason `os:windows`).
  - Added `in-apply-service-stale-store` [WP11] (real manager).
  - 22 vectors in all.

### Revised WP split (12)

Each WP is one Codex run. Acceptance always includes:
- `gofmt -l .` empty;
- `GOTOOLCHAIN=go1.27.4 go test ./...`;
- from WP10 on, the per-id runner for the WP's own ids.

Real-manager ids are proven on PR CI, through the WP04 job, with only the macOS capability allowance. Every product WP reports measured lines per component and stops before crossing a gate.

| WP | Scope | Owns (literal paths) | Size | Depends | Shared contract files | Vector ids / acceptance |
|---|---|---|---|---|---|---|
| WP01 | Harness and tooling: actions, prefix injection, opt-in, exact cleanup, `capability_absent`, redaction | `internal/contracttest/validate/**`, `internal/contracttest/run/service.go`, `internal/contracttest/run/service_test.go`, `internal/contracttest/run/registry.go`, `internal/contracttest/run/cli.go`, `docs/design/slice-6-contracts/schemas/vector.schema.json` | 300-450 (not gated) | none | slice-6 `vector.schema.json` | `go test ./internal/contracttest/...` (self-tests: smoke flag alone, missing child prefix, secret marker) |
| WP02 | Definitions without codes | `docs/design/slice-6-contracts/README.md`, `docs/design/slice-6-contracts/surfaces.md`, `docs/design/slice-6-contracts/schemas/cli/**`, `docs/design/slice-6-contracts/schemas/local/**`, `docs/design/slice-6-contracts/units/**` | docs | WP01; kentonium3/agent-bus#87 on the base | slice-6 `surfaces.md` | the new schemas compile; slices 1, 5 and 6 validate |
| WP03 | Codes, vectors and freeze | `docs/design/slice-1-contracts/catalogue.json`, `docs/design/slice-1-contracts/schemas/envelope.schema.json`, `docs/design/slice-1-contracts/coverage-delegation.json`, `docs/design/contract-standard.md`, `internal/contract/codes.go`, `internal/contract/codes_test.go`, `internal/schemacheck/check_test.go`, `docs/design/slice-6-contracts/vectors/service.json`, `docs/design/slice-6-contracts/vectors/install-service.json`, `docs/design/slice-6-contracts/contract-tests.md`, `docs/design/slice-1-contracts/freeze.md`, `internal/contracttest/gates/testdata/freeze-rows.txt`, `internal/contracttest/gates/testdata/frozen-vector-ids.txt`, `internal/contracttest/gates/frozen_ids_test.go` | contract +6-10; 22 vectors | WP02 | catalogue, envelope and delegation; `freeze.md` and its pin; frozen-id list; `contract-tests.md` | slices 1, 5, 6 validate; delegation gate; `-update-freeze-rows`, pin committed; per-id `svc-run-listen-taken` |
| WP04 | CI enablement | `.github/workflows/ci.yml`, `internal/buildgate/vectorgate/**`, `internal/e2e/service_prereq_test.go` | CI ~60; vectorgate 40-80 | WP01, WP03 | none | linger and runtime-dir setup (output discarded); opt-in and prefix; the 70f03056 build; a generic `^Test(Service\|InstallCompat)` step that needs a PASS for each listed test; `--allow-capability` on macOS only; CI green |
| WP05 | Gate rows; platform publication; service core | `internal/buildgate/gates_test.go`, `internal/platform/userfile.go`, `internal/platform/userfile_unix.go`, `internal/platform/userfile_windows.go`, `internal/service/doc.go`, `internal/service/name.go`, `internal/service/unit.go`, `internal/service/render.go` (+ tests) | platform +30-45; service +240-340 | WP03 | gate rows (only owner of `gates_test.go`) | `go test ./internal/service ./internal/platform ./internal/buildgate`; `svc-golden-systemd`, `svc-golden-launchd`, `svc-golden-task` |
| WP06 | CLI | `internal/cli/commands.go`, `internal/cli/ready.go` (+ tests) | cli +30-55 | WP03 | none | `go test ./internal/cli ./cmd/agent-bus`; help; `RootReady` validates origin and server name |
| WP07 | Graceful stop request | `internal/api/run.go`, `internal/api/stoprequest.go` (+ tests) | api +25-40 | WP03 | none | `go test ./internal/api` (carry written, exit 0, stale request removed) on 3 OSes |
| WP08 | Managers | `internal/service/manager.go`, `internal/service/exec.go`, `internal/service/systemd.go`, `internal/service/launchd.go`, `internal/service/taskscheduler.go` (+ tests) | service +380-540 | WP05 | none | fake-runner tests on 3 OSes (deadline, redaction, constant PowerShell source, executable read-back); `GOOS=windows` and `GOOS=darwin go vet ./internal/service` |
| WP09 | Service primitives | `internal/service/record.go`, `internal/service/wait.go`, `internal/service/linger.go`, `internal/service/guard.go` (+ tests) | service +200-300 | WP06, WP08 | none | `go test ./internal/service` (readiness identity, quiescence, stop wait, test-prefix guard) |
| WP10 | `controller start` and `controller stop`; seam | `internal/install/controller_service.go`, `internal/install/restart.go`, `internal/install/render.go`, `internal/install/handlers.go` (+ tests) | install +170-260 | WP04, WP07, WP09 | none | `svc-start-unmanaged,svc-stop-unmanaged,svc-stop-none,svc-start-manager-unavailable,svc-start-update-open,svc-start-no-release,svc-start-root-missing,svc-start-prefix-invalid,svc-start-wait-invalid,svc-start-listener-in-use,svc-start-path-unrepresentable`; on CI `svc-start-stop,svc-start-other-install,svc-start-not-ready`; lock interleaving tests |
| WP11 | E4 apply, finalizer, live plan, journal | `internal/install/apply.go`, `internal/install/plan.go`, `internal/install/approval.go`, `internal/install/journal.go`, `internal/install/live.go`, `internal/install/service_steps.go`, `internal/install/finalize.go` (+ tests) | install +260-400 | WP10 | none | `in-apply-service-unmanaged`; on CI `in-plan-live,in-apply-service-restart,in-apply-binary-unit-active,in-apply-service-stale-store`; crash tests; every 6a `in-apply-*` and `in-plan-*` id |
| WP12 | E4 rollback, E5, E3, smoke, compatibility | `internal/install/rollback_cmd.go`, `internal/install/rollback.go`, `internal/install/rollback_store.go`, `internal/install/compensate.go`, `internal/install/verify.go`, `internal/install/status.go` (+ tests), `internal/e2e/service_smoke_test.go`, `internal/e2e/install_compat_test.go` | install +150-260; e2e not gated | WP11 | none | `in-verify-live`; on CI `in-rollback-service-restart`, `TestServiceSmoke` (Windows: counters survive a graceful stop; systemd: no restart on 2), `TestInstallCompat`; every 6a id; `vectorgate --select all-ci --require-zero-gaps`, with the macOS allowance only |

Notes:
- Shared contract files have one owner each:
  - slice-6 `vector.schema.json`: WP01;
  - slice-6 `surfaces.md`: WP02;
  - the slice-1 catalogue, envelope and delegation list, `freeze.md` and its pin, the frozen-id list and `contract-tests.md`: WP03;
  - `gates_test.go`: WP05.
- WP04's generic test step needs no later edit, because WP12's tests join it by name pattern.
- WP06 and WP07 run in parallel with WP05 and WP08.

### Sizes (measured at 70f03056, plus the R1 estimates; gates as ruled)

| Component | Now | Gate | 6b estimate | After (low to high) | Spare at high |
|---|---|---|---|---|---|
| service | 0 | 1,200 (new) | +820 to +1,180 | 820 to 1,180 | 20 |
| install | 4,620 | 5,800 | +580 to +920 | 5,200 to 5,540 | 260 |
| cli | 4,225 | 4,450 (shared with 4a) | +30 to +55 | 4,255 to 4,280 | 170 (shared) |
| platform | 1,429 | 1,500 | +30 to +45 | 1,459 to 1,474 | 26 |
| api | 1,691 | 1,750 | +25 to +40 | 1,716 to 1,731 | 19 |
| contract | 1,138 | 1,200 | +6 to +10 | 1,144 to 1,148 | 52 |
| total (tracking only) | 27,623 | — | +1,491 to +2,250 | 29,114 to 29,873 | — |

Every component fits at the high estimate. Service, platform and api are tight (20, 26 and 19 spare). At the lead's 2x caution, service, platform and api would cross their gates. The per-WP measurement and stop rule catch that; nothing is squeezed.

## Post-plan review R2 revision (2026-12-01)

Source: the Codex gpt-6.2-astra post-plan review, round 2 (REVISE), and the lead's ruling of 18:10Z. This section governs wherever it differs from the R1 revision and the earlier text. Research R-7 items 40-47 give each decision with its alternative.

### Lead rulings applied (18:10Z)

- **R2-1 is rejected by lead ruling.** The generation floor stands. **A normal write between approval and stop is accepted by design (lead 18:10Z).** The approval covers the release, the scope, the store format and the store identity, not the absence of ordinary writes.
- **Q1:** OS-consumed path members use the existing encoding, marked "native_abs_path after kentonium3/agent-bus#87", and switch at integration with a freeze note. **WP02 no longer depends on kentonium3/agent-bus#87.**
- **Q2, documented limits with no machinery:**
  - a higher-generation replacement store mid-apply;
  - moving a unit between install roots (6c);
  - rollback to a pre-6b release while our unit is active. The manual step: `controller stop` with the 6b installer first, `controller start` after; surfaces.md states it.
- **Q3, gates:** service 1,300, platform 1,550 and api 1,800 (`lead recalibration 2026-12-01 (8): 6b after the R1 fold`). install stays 5,800 and cli 4,450. All the rows land in WP04 (the first WP that touches `gates_test.go`).

### Dispositions

| R2 | Disposition | Change |
|---|---|---|
| R2-1 | REJECT (lead ruling 18:10Z) | The floor stands, as above. |
| R2-2 | ADOPT | systemd `auto-restart` and `activating`, and Windows `Queued`, map to `activating`. Ownership treats `activating` as `active`, and the stop sequence quiesces it before any effect. Quiescence excludes `activating`. Test: a retry already pending when apply enters. |
| R2-3 | ADOPT | `finalizing` keeps the code in `code` and the reason in `outcome`. `controller_started` keeps the restart outcome in `code`. The journal `result` enum is completed from every close call site (at least `busy`, `approval_stale`, `previous_release_incomplete`, `service_unverified`). Tests close a journal through each terminal path, validate it against the schema, and check the recovered operator response after a crash at `finalizing`. |
| R2-4 | ADOPT | The run record `controller.run` and a stop request bound to its `run_id`, both written through the verified bus-root handle, regular files only. `graceful` only when the run record is gone (the carry write succeeded), the lock is free and the process ended; otherwise `unclean` or `forced`. Tests: a delayed request for an older run; a failed carry write. |
| R2-5 | ADOPT | Ready means a fresh run record whose `pid` matches the manager's main pid (`run_id` new since launch on Windows), together with `health.ready` and the held lock. The listener pre-check applies only to a fresh launch. Recovery confirms a running instance that matches. Tests cover both orderings. |
| R2-6 | ADOPT | The product guard requires the harness's allocation marker, with the run's prefix, in both roots. Harness cleanup removes only names computed from its own allocation. Tests: sibling fixture roots, a missing child prefix and a forged cleanup name, each with **zero manager mutations** (counted by the fake runner). Redaction and the secret-marker test are kept. |
| R2-7 | ADOPT | Re-sequenced (below):<br>• the coverage-bearing schemas land with their vectors (WP03);<br>• each product WP runs its own ids;<br>• the aggregate gate and the CI changes are in the last WP;<br>• the shared close paths (`rollback.go`, `rollback_store.go`, `compensate.go`) and the apply-final-start interleaving test belong to the apply WP (WP10). |
| R2-8 | ADOPT | `vectorgate --select all-ci-local` excludes the real-manager ids. CI passes `--require-opt-in`; on macOS only a verified missing `gui/<uid>` domain is a gap. |
| Notes | ADOPT | Each note is applied in the WP named:<br>• the same-name check compares the arguments (WP07, WP09);<br>• the retained installer's exact `controller start` command runs in the compatibility test (WP12);<br>• the E1 row and the systemd exit-2 smoke assertion (WP03, WP12);<br>• E5 checks kept (WP11). |

### Contract deltas (R2)

- New `schemas/local/controller-run.schema.json` (`local.controller-run:1`) (WP02).
- `controller.stop` `data.stop` gains `unclean`.
- The journal `result` enum is completed (WP03).
- One new vector, `svc-stop-unclean`, is a Go test rather than a JSON vector: a failed carry write cannot be triggered black-box. The JSON vector count stays at 22.

### Revised WP split (12, R2)

Acceptance always includes `gofmt -l .` empty, `GOTOOLCHAIN=go1.27.4 go test ./...`, and the per-id runner on the WP's own ids. Local runs use `--select all-ci-local`. Every product WP reports measured lines per component and stops before a gate.

| WP | Scope | Owns (literal paths) | Size | Depends | Acceptance (ids) |
|---|---|---|---|---|---|
| WP01 | Harness, tooling, vectorgate: actions, allocation marker, injection, exact cleanup, capability outcomes, local selection, redaction | `internal/contracttest/validate/**`, `internal/contracttest/run/service.go`, `internal/contracttest/run/service_test.go`, `internal/contracttest/run/registry.go`, `internal/contracttest/run/cli.go`, `internal/buildgate/vectorgate/**`, `docs/design/slice-6-contracts/schemas/vector.schema.json` | 350-500 (not gated) | none | self-tests, including the zero-mutation cases |
| WP02 | Definitions without coverage | `docs/design/slice-6-contracts/README.md`, `docs/design/slice-6-contracts/surfaces.md`, `docs/design/slice-6-contracts/schemas/local/service-unit.schema.json`, `docs/design/slice-6-contracts/schemas/local/controller-run.schema.json`, `docs/design/slice-6-contracts/units/**` | docs | WP01 | slices 1, 5 and 6 validate |
| WP03 | Codes, response schemas, CR-1 widenings, vectors, freeze | `docs/design/slice-1-contracts/catalogue.json`, `docs/design/slice-1-contracts/schemas/envelope.schema.json`, `docs/design/slice-1-contracts/coverage-delegation.json`, `docs/design/contract-standard.md`, `docs/design/slice-6-contracts/schemas/cli/**`, `docs/design/slice-6-contracts/schemas/local/update-journal.schema.json`, `docs/design/slice-6-contracts/vectors/service.json`, `docs/design/slice-6-contracts/vectors/install-service.json`, `docs/design/slice-6-contracts/contract-tests.md`, `docs/design/slice-1-contracts/freeze.md`, `internal/contracttest/gates/testdata/freeze-rows.txt`, `internal/contracttest/gates/testdata/frozen-vector-ids.txt`, `internal/contracttest/gates/frozen_ids_test.go`, `internal/contract/codes.go`, `internal/contract/codes_test.go`, `internal/schemacheck/check_test.go` | contract +6-10; 22 vectors | WP02 | validate; delegation gate; freeze pin; `svc-run-listen-taken` |
| WP04 | Gate rows, platform publication, service core | `internal/buildgate/gates_test.go`, `internal/platform/userfile.go`, `internal/platform/userfile_unix.go`, `internal/platform/userfile_windows.go`, `internal/service/doc.go`, `internal/service/name.go`, `internal/service/unit.go`, `internal/service/render.go` (+ tests) | platform +30-45; service +240-340 | WP03 | `svc-golden-systemd`, `svc-golden-launchd`, `svc-golden-task` |
| WP05 | CLI | `internal/cli/commands.go`, `internal/cli/ready.go` (+ tests) | cli +30-55 | WP03 | help; `RootReady` |
| WP06 | Run record and stop request | `internal/api/run.go`, `internal/api/stoprequest.go` (+ tests) | api +45-70 | WP03, WP04 (gate row) | delayed request, failed carry, unsafe entry, on 3 OSes |
| WP07 | Managers | `internal/service/manager.go`, `internal/service/exec.go`, `internal/service/systemd.go`, `internal/service/launchd.go`, `internal/service/taskscheduler.go` (+ tests) | service +390-560 | WP04 | fake-runner tests; `activating` mapping; executable and argument read-back |
| WP08 | Service primitives | `internal/service/record.go`, `internal/service/wait.go`, `internal/service/linger.go`, `internal/service/guard.go` (+ tests) | service +245-365 | WP05, WP06, WP07 | readiness correlation; quiescence; allocation guard (zero mutations) |
| WP09 | `controller start` and `stop`; seam | `internal/install/controller_service.go`, `internal/install/restart.go`, `internal/install/render.go`, `internal/install/handlers.go` (+ tests) | install +180-270 | WP08 | `svc-start-unmanaged,svc-stop-unmanaged,svc-stop-none,svc-start-manager-unavailable,svc-start-update-open,svc-start-no-release,svc-start-root-missing,svc-start-prefix-invalid,svc-start-wait-invalid,svc-start-listener-in-use,svc-start-path-unrepresentable`; start against start and stop against start interleavings |
| WP10 | E4 apply, finalizer, live plan, journal, shared close paths | `internal/install/apply.go`, `internal/install/plan.go`, `internal/install/approval.go`, `internal/install/journal.go`, `internal/install/live.go`, `internal/install/service_steps.go`, `internal/install/finalize.go`, `internal/install/rollback.go`, `internal/install/rollback_store.go`, `internal/install/compensate.go` (+ tests) | install +300-460 | WP09 | `in-apply-service-unmanaged`; crash tests; apply-final-start interleaving; every 6a `in-apply-*`, `in-plan-*`, `in-check-failed-*`, `in-first-install-compensated` id |
| WP11 | `install rollback` E4, E5, E3 | `internal/install/rollback_cmd.go`, `internal/install/verify.go`, `internal/install/status.go` (+ tests) | install +125-230 | WP10 | `in-verify-live`; every 6a `in-rollback-*`, `in-status-*`, `in-verify-*` id |
| WP12 | CI, smoke, compatibility, aggregate gate | `.github/workflows/ci.yml`, `internal/e2e/service_smoke_test.go`, `internal/e2e/service_helpers_test.go`, `internal/e2e/install_compat_test.go` | CI ~60; e2e not gated | WP11 | on PR CI: `svc-start-stop,svc-start-other-install,svc-start-not-ready,in-plan-live,in-apply-service-restart,in-apply-binary-unit-active,in-apply-service-stale-store,in-rollback-service-restart`; `TestServiceSmoke` (graceful Windows counters, systemd exit 2); `TestInstallCompat` (70f03056 status and verify, the retained installer's `controller start`); `vectorgate --select all-ci --require-zero-gaps --require-opt-in`, with the macOS allowance only |

Shared contract files have one owner each:
- `vector.schema.json`: WP01;
- `surfaces.md`: WP02;
- the slice-1 catalogue, envelope and delegation list, `freeze.md` and its pin, the frozen-id list and `contract-tests.md`: WP03;
- `gates_test.go`: WP04 (all the 18:10Z rows: service 1,300, platform 1,550, api 1,800).

Parallel runs: WP05, WP06 and WP07 after WP04.

### Sizes (measured at 70f03056, plus the R2 estimates; gates as ruled at 18:10Z)

| Component | Now | Gate | 6b estimate | After (low to high) | Spare at high |
|---|---|---|---|---|---|
| service | 0 | 1,300 | +875 to +1,265 | 875 to 1,265 | 35 |
| install | 4,620 | 5,800 | +605 to +960 | 5,225 to 5,580 | 220 |
| cli | 4,225 | 4,450 (shared) | +30 to +55 | 4,255 to 4,280 | 170 (shared) |
| platform | 1,429 | 1,550 | +30 to +45 | 1,459 to 1,474 | 76 |
| api | 1,691 | 1,800 | +45 to +70 | 1,736 to 1,761 | 39 |
| contract | 1,138 | 1,200 | +6 to +10 | 1,144 to 1,148 | 52 |
| total (tracking only) | 27,623 | — | +1,591 to +2,405 | 29,214 to 30,028 | — |

Every component fits at the high estimate. Service, at 35 spare, is the tightest.

## Post-plan review R3 revision (final, 2026-12-01)

Source: the Codex gpt-6.2-astra round 3 (REVISE). By the lead's ruling of 18:13Z, round 3 is the last plan round. Its three defects are normal-use and are folded here as plan edits. This section governs wherever it differs from the earlier text.

| R3 | Disposition | Change |
|---|---|---|
| R3-1 | ADOPT (WP07, WP10) | A loaded, owned launchd job with no running pid and an unsuccessful last exit (a throttled retry is pending) maps to `activating`, and is quiesced like any other activation-pending unit. A state the adapter cannot classify maps to `unknown`, and an update refuses on it before any effect (`service_unverified`, `action: "stop"`, nothing changed). Tests: a fake-runner `print` during the throttle interval (WP07); apply entering during the throttle interval (WP10). |
| R3-2 | ADOPT (WP08, WP10) | `controller_starting.outcome` records `prior_run:<run_id>` or `prior_run:none`; replay reuses that baseline. Task Scheduler's `EnginePID` is never used. Tests: an already-healthy run B after a crash before `controller_started` (confirmed); a fresh launch replacing a stale run A (A is not accepted as ready). |
| R3-3 | ADOPT (WP01) | quickstart.md uses `--select all-ci-local --require-zero-gaps`, and its comment says the real-manager vectors are excluded. |
| Note WP06 | ADOPT | Goes into WP06's Review notes: the verified-root, regular-file and owner checks apply on read and on remove too, for both `controller.run` and `controller.stop`. |
| Note WP08 | ADOPT | Goes into WP08's Review notes: a missing, unreadable, linked, reparse-point, wrong-owner or mismatched allocation marker is refused before the first manager mutation, with no fallback to the production prefix. |

The WP split and the sizes of the R2 revision stand. R3-1 adds about 10 lines (service) and R3-2 about 10 to 15 (service and install), within the spare reported there.
