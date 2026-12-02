---
work_package_id: WP06
title: Controller run record and run-bound graceful stop request
dependencies:
- WP03
- WP04
requirement_refs:
- FR-004
- FR-003
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: 3d04e7a9f62eb99564f8e85d6c343b2085735ee3
created_at: '2026-12-01T20:33:52.102786+00:00'
subtasks:
- T022
- T023
- T024
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent:
- internal/api/stoprequest.go
- internal/api/stoprequest_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/api/run.go
- internal/api/stoprequest.go
- internal/api/stoprequest_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP06: Controller run record and run-bound graceful stop request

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

Give every running controller a run record that proves which process is serving a bus root, and a stop request bound to that run. Install can then stop the controller gracefully on every OS (counters kept) and recognise its own controller when it checks readiness.

## Context

Why this WP exists:
- **R1-8:** a Windows `Stop-ScheduledTask` ends the controller without a graceful signal, so `app.Status.WriteCarry()` never runs and pending counters are lost.
- **R2-4:** a stop request must name the run it is for, so a delayed writer for run A cannot stop run B. "Graceful" must mean the carry write really succeeded.
- **R2-5:** readiness must be correlated with the manager's running instance. The run record is written only after the listener is bound, so a competing listener cannot satisfy readiness.
- **R3-2:** install keeps the prior `run_id` (or its absence) as its readiness baseline. The record format must therefore be stable and readable before and after a launch.

This WP builds only the controller side, in `internal/api`. Install writes the request and reads the record; that is WP08 (`internal/service/wait.go`) and WP09/WP10. Linux and macOS install stops still rely on the managers' SIGTERM, which the CLI already turns into a context cancel (`internal/cli/render.go`). The controller honours the request on every OS, so one code path is tested everywhere.

Schema: `docs/design/slice-6-contracts/schemas/local/controller-run.schema.json` (`local.controller-run:1`, from WP02). Neither file is a store record.

**Depends on:** WP03 (the completed contracts). WP04 is a dependency only because it lands the api gate row (api 1,800).

### Subtask T022: Run record `<bus>/controller.run`

**Purpose:** prove which process serves the bus, and give the stop request something to bind to.

**Steps:**
1. In `internal/api/stoprequest.go`, define the record `{schema_version: 1, run_id, pid, started_at}`:
   - `run_id` is 128 random bits from `crypto/rand`, as 32 lowercase hex characters;
   - `pid` is `os.Getpid()`;
   - `started_at` uses the contract time format.
2. In `Run` (`internal/api/run.go`), publish the record after the store is open, the start-up rules have run and `net.Listen` has succeeded, and before `serve`. Write it through the verified owner-only bus-root handle that `Run` already holds (`platform.OpenOwnerRoot`, `root.Name()`), with the strict durable replace (`platform.WriteAtomicStrict` or its root-relative equivalent). Never resolve a path outside the root handle.
3. At start-up, before publishing, replace any stale record from an earlier run. The new write replaces it, but first check the existing entry: it must be a regular file owned by the user. A link, directory or reparse point is refused as `unsafe_location` (role `root`), and the controller does not serve.
4. On exit, remove the record only when `WriteCarry()` returned nil on a clean exit (context cancelled, serve returned without error). If the carry write failed, leave the record. `Run` then returns the error and the process exits non-zero, as today. Remove the record through the root handle, after the same regular-file and owner check.

**Files:** `internal/api/stoprequest.go` (new), `internal/api/run.go` (edit). About api +25-40.

**Validation:**
- The record appears only after the listener accepts connections.
- Its `run_id` changes on each start.
- After a clean stop it is gone; after a failed carry write it remains.

### Subtask T023: Stop request `<bus>/controller.stop`

**Purpose:** a graceful stop on every OS, bound to one run.

**Steps:**
1. Add a loop to `serve`'s list (or a goroutine started next to it) that polls `controller.stop` every 500 ms through the root handle.
2. On each poll, `Lstat` the entry:
   - It must be a regular file owned by the current user (on Windows, a regular file that is not a reparse point, with the owner check the platform already provides).
   - Anything else (a link, directory or reparse point) is deleted when it can be deleted safely without following it; otherwise it is logged by its kind only and ignored. No path, owner name or content is logged.
3. Decode `{run_id}` strictly and act on it:
   - If `run_id` equals this run's id, delete the request and cancel the run context. The existing shutdown path then runs `WriteCarry()` and exits 0.
   - If it is any other id, or malformed, delete it and keep serving.
4. At start-up, before the record is published, delete any request found. Never act on it.
5. Add one registered log event for an honoured request (component `api`) without the run id, or reuse `shutdown` if that is enough. Do not add an unregistered event.

**Files:** `internal/api/stoprequest.go`, `internal/api/run.go`. About api +20-30.

**Validation:**
- A request with this run's id stops the controller with exit 0 and the carry written.
- A request with another id is removed and ignored.

### Subtask T024: Tests on 3 OSes (including the Go-test vector svc-stop-unclean)

**Purpose:** prove the four behaviours the plan relies on.

**Steps:** in `internal/api/stoprequest_test.go`, using a temporary bus root and the existing test helpers for `Run`:
1. **Delayed request for an older run:** start run A and read its record. Stop A; start run B. Then write a request with A's `run_id`. B keeps serving and the request file is gone.
2. **Matching request:** a request with the current `run_id` gives a clean exit (`Run` returns nil). The counters carry file is written and `controller.run` is removed.
3. **Failed carry write (`svc-stop-unclean`):** make the carry write fail, for example with a read-only carry target or the test hook the status package already offers. The record remains, and `Run` returns an error.
4. **Unsafe entries:**
   - `controller.stop` as a symlink, refused; the link target is untouched;
   - `controller.stop` as a directory, refused;
   - a stale `controller.run` that is a symlink at start-up, refused;
   - wrong ownership only where testable (skip with a stated reason elsewhere, never fake).
5. The tests run on Linux, macOS and Windows in the existing `test` job. Use temporary roots only. Wait on any child process by PID.

**Files:** `internal/api/stoprequest_test.go` (new).

**Validation:** `go test ./internal/api -run 'StopRequest|RunRecord' -count=1 -v` passes on all three OSes in PR CI.

## Exact vector ids

- `svc-stop-unclean`: a Go-test vector, test case 3 above. It is listed in `contract-tests.md` by WP03.
- No JSON vector ids. The run record and the stop request are exercised end to end by the WP09 to WP12 vectors and the smoke.

## Definition of Done

- The run record is published after bind, replaced at start-up, and removed only after a successful carry write.
- The stop request is honoured only for this run's id. It is read and removed through the verified root with the regular-file and owner checks.
- All four test groups pass on 3 OSes.
- The size is reported for api (gate 1,800) and the total (tracking).
- Each subtask is recorded with `spec-kitty agent tasks mark-status T022 T023 T024 --status done`.

## Acceptance commands

```bash
gofmt -l .
GOTOOLCHAIN=go1.27.4 go test ./internal/api -count=1
GOOS=windows GOTOOLCHAIN=go1.27.4 go vet ./internal/api
GOTOOLCHAIN=go1.27.4 go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$' -v -count=1
GOTOOLCHAIN=go1.27.4 go test ./... -count=1
# earlier vectors unchanged (local selection, no units registered)
GOTOOLCHAIN=go1.27.4 go build -o <notes>/agent-bus-wp06 ./cmd/agent-bus
GOTOOLCHAIN=go1.27.4 go run ./internal/buildgate/vectorgate --bin <notes>/agent-bus-wp06 --select all-ci-local --require-zero-gaps docs/design/slice-1-contracts
GOTOOLCHAIN=go1.27.4 go run ./internal/buildgate/vectorgate --bin <notes>/agent-bus-wp06 --select all-ci-local --require-zero-gaps docs/design/slice-5-contracts
GOTOOLCHAIN=go1.27.4 go run ./internal/buildgate/vectorgate --bin <notes>/agent-bus-wp06 --secondary-bin <notes>/agent-bus-format2 --select all-ci-local --require-zero-gaps docs/design/slice-6-contracts
```

`<notes>` is a directory outside the repository. Build the format-2 binary as in quickstart.md.

## Size

| Component | Now (70f03056) | Gate | WP06 estimate | After (high) |
|---|---|---|---|---|
| api | 1,691 | 1,800 | +45 to +70 | 1,761 |

Report the measured api lines and the total (tracking only) in the handoff. Stop before crossing 1,800.

## Risks

- Publishing the record before bind would let a competing listener pass readiness. It must come after `net.Listen` succeeds.
- Removing the record before the carry write is confirmed would report `graceful` for a lost carry.
- The poll loop must end with the run context, and must not hold the store lock or block shutdown.
- On Windows, deleting a file the controller itself just opened needs share-delete or a closed handle. Close before removing.

## Reviewer Guidance

Check these in order:
1. Record ordering: after open, start-up rules and bind; removal only after `WriteCarry()` returned nil.
2. The run-id binding: a foreign or malformed request never cancels the run.
3. Every read, remove and publish goes through the verified root handle with the regular-file and owner checks.
4. Nothing logs a path, owner, run id or file content.
5. The tests run on 3 OSes and nothing is faked.

## Review notes

- **Post-plan R3 note for WP06:** the verified-root, regular-file and owner checks apply when reading and removing both `controller.run` and `controller.stop`, not only when publishing them. The OS access boundary is the owning account.

Notes from later reviews are appended here.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Never choose a base branch by hand, and never rebase a lane; if asked to rebase, merge the mission branch into the lane.

Implementation command:

```bash
spec-kitty agent action implement WP06 --agent <name> --mission slice-6b-service-01M8SBHG
```
