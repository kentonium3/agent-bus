---
work_package_id: WP08
title: 'Service primitives: unit records, test-prefix guard, readiness and stop waits, linger'
dependencies:
- WP05
- WP06
- WP07
requirement_refs:
- FR-003
- FR-004
- FR-009
- FR-011
- FR-012
- NFR-004
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: 53484afb80bbae370eaeb6860b0df5a5d314bc76
created_at: '2026-12-01T21:19:34.104043+00:00'
subtasks:
- T030
- T031
- T032
- T033
- T034
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/service/
create_intent:
- internal/service/record.go
- internal/service/record_test.go
- internal/service/guard.go
- internal/service/guard_test.go
- internal/service/wait.go
- internal/service/wait_test.go
- internal/service/linger.go
- internal/service/linger_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/service/record.go
- internal/service/record_test.go
- internal/service/guard.go
- internal/service/guard_test.go
- internal/service/wait.go
- internal/service/wait_test.go
- internal/service/linger.go
- internal/service/linger_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP08: Service primitives: unit records, test-prefix guard, readiness and stop waits, linger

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

Build the shared service primitives that `controller start`, `controller stop` and the E4 update steps (WP09 to WP11) call:
- the unit record: install's lookup by suite, which 6c also uses;
- the fail-closed test-prefix guard;
- the readiness and stop waits, which tie a ready answer to the manager's own running instance;
- the Linux linger probe.

## Context

- **Depends on:**
  - WP05: `cli.RootReady(ctx, bus)`, the bearer-free `health.ready` read through the bus root's own endpoint, trust root, server name and origin.
  - WP06: the controller's run record `<bus>/controller.run` (`local.controller-run:1`: `run_id`, `pid`, `started_at`). It is written after the listener binds and removed after a successful carry write on a clean exit. WP06 also provides the run-bound stop request `<bus>/controller.stop`.
  - WP07: `service.Manager` (`Available`, `Register`, `Start`, `Stop`, `Active`, `Remove`), the runner with a deadline and redaction, the state mapping (systemd `auto-restart` and Windows `Queued` mean `activating`; a launchd throttled retry means `activating`; anything unclassifiable means `unknown`), and the read-back of the main pid and the registered executable.
  - WP04: unit names, the `Unit` type and the prefix grammar.
- **Used by:** WP09 (`controller start` and `stop`), WP10 (apply's stop, start and finalizer), and WP11 (rollback, and linger in status).
- **Design decisions in force** (plan.md R1, R2 and R3 revisions; research items 29, 31, 35, 37, 42-44 and 49):
  - Readiness identity (R1-9, R2-5) and the persisted baseline (R3-2): the baseline is the prior run id, or none. The caller records it in the journal before `Start` and passes it in; WP08 never re-observes it.
  - One deadline for everything (R1-13).
  - Quiescence counts `activating` as running (R2-2, R3-1), and an `unknown` state is refused before any effect.
  - The guard is fail-closed (R1-10 and R2-6 under the lead's 18:05Z secrets ruling, plus the R3 WP08 note).
  - The graceful Windows stop is bound to the observed run (R1-8, R2-4).
  - The store lock is only ever probed (taken and released at once), never held during a wait (R1-3).

### Subtask T030: Unit records and the lookup by suite

**Purpose:** install's own record of a unit it registered. It is the first half of ownership: no record means install never asks the manager to stop anything.

**Steps:**
1. Implement `type Record struct` matching `docs/design/slice-6-contracts/schemas/local/service-unit.schema.json` (WP02): `schema_version` (1), `unit`, `manager`, `bus_root`, `install_root`, `file`, `exec`, `content_sha256`, `registered_at`.
   - Paths use the contract encoding (`platform.ToContractPath`).
   - `file` and `exec` are the members marked "native_abs_path after kentonium3/agent-bus#87"; use the existing encoding.
2. `WriteRecord(installRoot string, r Record) error`:
   - writes `<install-root>/units/<unit>.json`;
   - creates `units/` owner-only if it is missing;
   - publishes with the strict durable replace (`platform.WriteAtomicStrict`, as 6a's machine files).
3. `ReadRecord(installRoot, unit string) (*Record, error)`:
   - `nil, nil` when the file is absent;
   - strict decode, rejecting unknown members;
   - checks the owner-only directory;
   - refuses a record whose `unit` does not equal the file's name, or does not equal the name derived from `bus_root`.
4. `Lookup(installRoot, busRoot string) (*Record, error)`: derive the unit name from the bus root (WP04 `Name`), then read the record. This is the lookup by suite 6c needs.
5. `List(installRoot string) ([]Record, error)`: every valid record in `units/`, sorted by unit name. WP10 uses it to list active units after a binary-only apply.

**Files:** `internal/service/record.go` (~70-100 lines), `record_test.go`.

**Validation:**
- round trip;
- an unknown member refused;
- a name mismatch refused;
- a group-readable directory refused on POSIX;
- `List` ignores non-`.json` entries.

### Subtask T031: The test-prefix guard (fail-closed)

**Purpose:** a test unit can never land on a machine by accident, or on another run's roots (R1-10, R2-6, R3 WP08 note).

**Steps:**
1. `ResolvePrefix(installRoot, busRoot string) (prefix string, err error)`:
   - `AGENT_BUS_TEST_UNIT_PREFIX` unset: return the production prefix `agent-bus-`.
   - Set: it must match `^agent-bus-test-[a-z0-9]{6,16}-$`. Both roots must also contain `.agent-bus-test-allocation`, and each marker must be:
     - a regular file (not a link and not a reparse point, checked with `Lstat` and then on the opened handle);
     - owned by the current user and owner-only (platform's checks);
     - readable;
     - exactly the prefix (trailing newline allowed).
   - Any failure is `usage_invalid`. **Never fall back to the production prefix when the variable is set.**
2. Read the variable through one named-variable lookup (`os.LookupEnv`), never an environment dump. Never echo its value or the marker content in an error or log.
3. Every manager mutation in WP09 to WP11 calls `ResolvePrefix` before `Register`, `Start`, `Stop` or `Remove`. Document this in the package doc comment, and expose a single entry point that returns the resolved unit name, so callers cannot skip it.

**Files:** `internal/service/guard.go` (~50-70 lines), `guard_test.go`.

**Validation (zero-mutation tests):** use a counting fake runner from WP07's test seam. Each of these cases is refused, and the runner records **zero** mutating calls:
- marker missing;
- unreadable;
- symlinked;
- wrong content;
- present in only one root;
- the variable alone, with no markers;
- a sibling run's roots carrying another prefix;
- a malformed prefix.

### Subtask T032: Readiness, pre-launch check, quiescence and graceful stop

**Purpose:** "ready" and "stopped" have to mean the intended instance, not whatever answers on the port (R1-9, R2-5, R3-2), within one deadline (R1-13).

**Steps:**
1. `PreLaunchCheck(ctx, bus) error`: if `cli.RootReady` already answers before a **fresh** launch (the unit was not active), return `controller_unmanaged` with `data.reason: "listener_in_use"`. Callers skip it on recovery (see 2).
2. `WaitReady(ctx, m Manager, unit, bus string, baseline *string, deadline time.Time) (Observed, error)`. Poll every 250 ms (the manager every 1 s; every 2 s on Windows) until every one of these holds in one round:
   - a. `cli.RootReady(ctx, bus)` returns `ok` (WP05 validates the origin and server name).
   - b. A try-and-release `storage.LockRoot(bus)` fails as held.
   - c. `<bus>/controller.run` exists, is read through the verified owner-only bus-root handle as a regular file, and decodes. Its `run_id` differs from `baseline`; a nil baseline means any record counts.
   - d. The record's `pid` equals the manager's main pid (`m.MainPID`: systemd `MainPID`, launchd `pid`). On Windows there is no controller pid (never use `EnginePID`): require the task `Running` and the fresh `run_id` only.
   - e. `m.Active` read **after** the successful probe reports `active`.

   End early with `service_unverified` (`observed` set) on `failed`, or on `inactive` after `active` was once seen. At the deadline, return `service_unverified` with the last observed state (`unknown` if never read). Replay passes the persisted baseline, so a healthy instance B that started before a crash is confirmed (R3-2).
3. `WaitStopped(ctx, m, unit, bus string, deadline) (Observed, error)`, the quiescence:
   - `m.Active` is neither `active` nor `activating`, and a try-and-release probe of the store lock succeeds.
   - `unknown` is returned immediately as a refusal (`service_unverified`, `action: "stop"`) so callers stop before any effect (R3-1).
4. `GracefulStop(ctx, m, unit, bus string, deadline) (stop string, err error)`, used on Windows (on Linux and macOS the manager's SIGTERM is graceful, and the result is `graceful` when `WaitStopped` succeeds and the run record is gone, else `unclean`). On Windows:
   - a. Read the current run record; no record means there is no live run, so return `graceful` once quiescent.
   - b. Write `controller.stop` holding `{run_id}` through the verified bus-root handle, as a regular file, with the strict replace. Links and reparse points are refused (WP06 consumes it).
   - c. Poll until the task is not `Running` and not `Queued`, the lock is free and the run record is gone: `graceful`.
   - d. Task stopped and lock free, but the record still present: `unclean`.
   - e. At the deadline: `Stop-ScheduledTask` through `m.Stop`, then `WaitStopped` within the remaining grace: `forced`.
5. Every manager call receives `min(remaining, 20 s)` from the one deadline (wait plus 5 s, computed by the caller). No store lock is held between polls.
6. `Observed` carries `{state, waited_seconds}`. Nothing from manager output goes into it beyond the mapped state.

**Files:** `internal/service/wait.go` (~110-160 lines), `wait_test.go`.

**Validation:** a fake manager, a fake run record and a test TLS endpoint (from WP05's test helpers), with these orderings:
- B healthy with baseline A or none: ready.
- A fresh launch with a stale A still on disk: not ready until B appears.
- A competing listener ready while our process holds the lock but has not bound: no run record, so not ready.
- An activation-pending state (`activating`) at stop: the wait continues; `unknown`: refused at once.
- A stalled manager: `service_unverified` within the deadline plus 1 s.
- Windows graceful, unclean and forced paths (build-tagged, or through the fake manager on every OS).

### Subtask T033: Linger probe

**Purpose:** E3. `install status` and `controller start` report whether the user's services survive logout. Install never enables linger.

**Steps:**
1. `Linger() (*LingerInfo, error)`: on Linux, return `{enabled bool, command string}`. `enabled` means `/var/lib/systemd/linger/<user>` exists; `command` is `loginctl enable-linger <user>`. The user name comes from `os/user.Current()`. On other OSes return `nil, nil`.
2. Never run `loginctl`. The command text is data only.

**Files:** `internal/service/linger.go` (~20-30 lines), `linger_test.go`. Make the linger directory a package variable so tests can point it at a temporary directory.

**Validation:** enabled and disabled through a temporary linger directory; `nil` on non-Linux builds.

### Subtask T034: Tests and measurement

**Purpose:** prove the primitives on all 3 OSes without a real manager.

**Steps:**
1. Collect the tests from T030 to T033. They must not touch a real service manager or the real linger directory; use WP07's fake runner.
2. A redaction check: a secret marker in the fake runner's output never appears in any `Observed`, any error string or any log line.
3. `GOOS=windows` and `GOOS=darwin` vet.
4. Measure the service component and report it.

**Validation:** the acceptance commands below.

## Exact vector ids

None. WP08 is proven by Go tests. Its behaviour reaches the JSON vectors through WP09 to WP12.

## Definition of Done

- `record.go`, `guard.go`, `wait.go` and `linger.go` implement T030 to T033 as specified.
- Each guard refusal is shown with zero manager mutations.
- Readiness needs the run record, the pid match (no pid on Windows, never `EnginePID`), the held lock, `health.ready`, and active after the probe. Replay with a persisted baseline confirms a healthy instance; a stale record never counts.
- Quiescence treats `activating` as running and refuses on `unknown`.
- One deadline bounds every call; no store lock is held during a wait.
- `go test ./internal/service` passes on Linux, macOS and Windows (PR CI).
- The measured size is in the handoff.
- Each subtask is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Acceptance commands

```bash
gofmt -l .
GOTOOLCHAIN=go1.27.4 go test ./internal/service -count=1
GOTOOLCHAIN=go1.27.4 GOOS=windows go vet ./internal/service
GOTOOLCHAIN=go1.27.4 GOOS=darwin go vet ./internal/service
GOTOOLCHAIN=go1.27.4 go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$' -v -count=1
GOTOOLCHAIN=go1.27.4 go test ./... -count=1
```

## Size

- service: +245 to +365 lines against the 1,300 gate, shared with WP04 (+240-340) and WP07 (+390-560). The plan's R2 total for service is 875-1,265, with 35 spare at the high end.
- No other gated component changes.

Report the measured service lines and the tracking total. If the service gate would be crossed, stop and report; do not squeeze.

## Risks

- **Readiness races.** A probe and a manager read in different rounds can pair the wrong observations. Require every condition in one round, with the manager read after the probe.
- **The Windows pid gap.** Without a controller pid, Windows relies on the fresh `run_id` and the task state. Do not substitute `EnginePID`.
- **Lock probes.** A probe that forgets to release would deadlock the caller's next step. Test release on every path.
- **Guard bypass.** Any code path that computes a unit name without `ResolvePrefix` defeats isolation. Keep one entry point.

## Reviewer Guidance

- Check that the guard refuses before any mutation in every failure case, and never falls back to the production prefix when the variable is set.
- Check that `WaitReady` uses the caller's baseline and never re-reads one.
- Check that the store lock is only ever probed.
- Check that no manager output or variable value reaches errors or logs.
- Check that one deadline bounds the whole operation.

## Review notes

Notes from later reviews are appended here.

- **Post-plan R3 (final), WP08 note:** a missing, unreadable, linked, reparse-point, wrong-owner or mismatched allocation marker is a refusal before the first manager mutation, including any fallback to the production prefix.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Never choose a base branch by hand, and never rebase a lane: if asked to rebase, merge the mission branch into the lane.

Implementation command:

```bash
spec-kitty agent action implement WP08 --agent <name> --mission slice-6b-service-01M8SBHG
```
