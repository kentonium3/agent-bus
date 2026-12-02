---
work_package_id: WP12
title: CI, service smoke, mixed-version compatibility test and the aggregate gate
dependencies:
- WP11
requirement_refs:
- FR-014
- NFR-001
- NFR-002
- NFR-004
- NFR-005
- SC-001
- SC-006
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: a6a4a8b0ed4fe10db2fa09d82256c0dd9e83a8c2
created_at: '2026-12-02T02:30:19.408372+00:00'
subtasks:
- T049
- T050
- T051
- T052
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/e2e/
create_intent:
- internal/e2e/service_smoke_test.go
- internal/e2e/service_helpers_test.go
- internal/e2e/install_compat_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- .github/workflows/ci.yml
- internal/e2e/service_smoke_test.go
- internal/e2e/service_helpers_test.go
- internal/e2e/install_compat_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP12: CI, service smoke, mixed-version compatibility test and the aggregate gate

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

Prove slice 6b on real service managers, on Linux, macOS and Windows, in CI:
- a register, start and stop smoke on each runner;
- a check that a pre-6b release still reads 6b journals;
- the aggregate slice-6 vector gate, with zero gaps except a verified missing macOS GUI domain.

This is the last WP, and the only one that touches `.github/workflows/ci.yml`. It runs after every implementation (post-plan R2-7): the aggregate gate and the CI changes land here and nowhere earlier.

## Context

**Depends on:** WP11 (and through it, every earlier WP).

- WP01 built the harness pieces this WP relies on:
  - the opt-in gate (`AGENT_BUS_SERVICE_SMOKE=1` plus `GITHUB_ACTIONS=true`);
  - the per-run prefix and the `.agent-bus-test-allocation` marker;
  - explicit child-env injection of the prefix;
  - exact-unit cleanup from the harness's own allocation;
  - the typed prerequisite probe (`capability_absent` with reason `opt-in`, `gui_domain`, `no_user_manager` or `scheduler_unavailable`);
  - the vectorgate options `--select all-ci-local`, `--require-opt-in` and `--allow-capability service-manager` (accepted only for darwin `gui_domain`).
- WP09 to WP11 implemented the service vectors. Each WP proved only the ids it could run locally. The **real-manager ids** (supported reason `service:ci-only`) are proven only here, on PR CI.
- The service smoke in `internal/e2e` is not the contract harness. It does its own allocation: a fresh prefix matching `^agent-bus-test-[a-z0-9]{6,16}-$` and the allocation marker in each temporary root, the same rule the product guard (WP08) enforces. It passes the prefix to the child explicitly.
- E7 and the lead's rulings: golden units run in the existing `test` job (`go test ./...`, already on 3 OSes). A smoke that proves impossible on a runner is recorded as a gap, never faked. The ordinary-user Windows check (the runner is an administrator) and any live check stay manual, under Kent's go. kentonium3/agent-bus#88 holds the Windows log and macOS rotation follow-up; that work is not part of this WP.
- The secrets rule (R1-10, lead 18:05Z): manager output and environment values never reach CI logs. `systemctl --user show-environment` is called only with its output discarded.

### Subtask T049: ci.yml: service setup, opt-in, the pre-6b build, the generic test step, the vectorgate flags

**Purpose**: give the `vectors-slice6` job (`.github/workflows/ci.yml`, currently at about lines 186-250) what the real-manager vectors and the smoke need, without printing secrets.

**Steps**:
1. In `vectors-slice6`, before the vector gate, add a step `Prepare the user service manager (Linux)` with `if: runner.os == 'Linux'`:
   ```bash
   sudo loginctl enable-linger "$USER"
   uid=$(id -u)
   printf 'XDG_RUNTIME_DIR=/run/user/%s\n' "$uid" >> "$GITHUB_ENV"
   for i in $(seq 1 20); do
     if XDG_RUNTIME_DIR="/run/user/$uid" systemctl --user show-environment >/dev/null 2>&1; then ok=1; break; fi
     sleep 0.5
   done
   test "${ok:-0}" = 1 || { echo 'user manager did not start' >&2; exit 1; }
   ```
   Linger is changed **only** in this CI job (E3: install never enables it). The wait loop's output is discarded. Do not use `set -x` in any service step.
2. Job-level `env`: `AGENT_BUS_SERVICE_SMOKE: "1"`. Do not set `AGENT_BUS_TEST_UNIT_PREFIX`; the harness and the smoke generate their own prefix per run.
3. Add a step that builds the last pre-6b build (main at `70f03056b482ba30ddbc0edbf721338e241dd0e9`) as `$RUNNER_TEMP/agent-bus-pre6b$EXE`:
   - add a workflow-level env `PRE6B_PIN: 70f03056b482ba30ddbc0edbf721338e241dd0e9`;
   - check it out to `pre6b-source` with `actions/checkout@v5`, `ref: ${{ env.PRE6B_PIN }}` and `persist-credentials: false`;
   - run `go build`, as the format-2 build does.
4. Change the slice-6 vector gate step:
   - Linux and Windows: `--select all-ci --require-zero-gaps --require-opt-in`.
   - macOS: the same, plus `--allow-capability service-manager`.

   Use one bash step with `extra=; if [[ "$RUNNER_OS" == macOS ]]; then extra=--allow-capability=service-manager; fi`. After the run, if `$RUNNER_OS` is Linux or Windows and the log contains `capability_absent`, fail the job. On macOS, append every `capability_absent: gui_domain` line to `$GITHUB_STEP_SUMMARY` as the recorded gap.
5. Add a step `Service smoke and mixed-version compatibility`:
   ```bash
   set -o pipefail
   export AGENT_BUS_FORMAT3_BIN="$RUNNER_TEMP/agent-bus$EXE"
   export AGENT_BUS_PRE6B_BIN="$RUNNER_TEMP/agent-bus-pre6b$EXE"
   log="$RUNNER_TEMP/service-slice6b.txt"
   go test -count=1 -list '^Test(Service|InstallCompat)' ./internal/e2e | grep '^Test' > "$RUNNER_TEMP/service-tests.txt"
   go test -count=1 -v -run '^Test(Service|InstallCompat)' ./internal/e2e | tee "$log"
   while read -r name; do
     if grep -Fq -- "--- PASS: $name (" "$log"; then continue; fi
     if [[ "$RUNNER_OS" == macOS ]] && grep -Fq -- "capability_absent: gui_domain" "$log"; then continue; fi
     echo "missing PASS for $name" >&2; exit 1
   done < "$RUNNER_TEMP/service-tests.txt"
   if grep -Fq -- '--- FAIL' "$log"; then exit 1; fi
   ```
   The macOS gap is accepted only when the smoke printed the verified `capability_absent: gui_domain` line (T050 prints it only after `launchctl print gui/<uid>` fails). Any subtest that skips for another reason fails the step on Linux and Windows. The step needs no edit when new `TestService*` tests are added.
6. Extend the existing `Slice-6 vector and rehearsal summary` step to include the service log's PASS lines and any `capability_absent` lines. Never include environment values or manager output.

**Files**: `.github/workflows/ci.yml` (+50-70).

**Validation**: the workflow parses (`actionlint` if available locally, else review); CI on the PR is green on 3 OSes.

### Subtask T050: The service smoke (`internal/e2e/service_smoke_test.go`, `service_helpers_test.go`)

**Purpose**: a real register, start and stop per runner, plus the guarantees vectors cannot show.

**Steps**:
1. Helpers (`service_helpers_test.go`):
   - `serviceSmokeEnv(t)` skips unless `AGENT_BUS_SERVICE_SMOKE` equals `1` and `GITHUB_ACTIONS` equals `true`. Read each named variable alone and never print it. It skips locally with the message `service smoke runs only in CI`.
   - It generates a fresh prefix (`agent-bus-test-<8 random lowercase hex>-`) and creates temporary install and bus roots with `t.TempDir()`.
   - It writes `.agent-bus-test-allocation` (owner-only, holding the prefix) into each root.
   - It builds the child environment explicitly: PATH, HOME, the XDG variables, SystemRoot and `AGENT_BUS_TEST_UNIT_PREFIX`. It never copies `os.Environ()` wholesale, and fails the test if the child's prefix is missing.
   - Prerequisite probe: on darwin, `launchctl print gui/<uid>` with output discarded. On failure, `t.Log("capability_absent: gui_domain")` and `t.Skip`. On Linux and Windows a probe failure is `t.Fatal`.
   - Reuse `installRehearsalBinaries` and the release helpers in `install_helpers_test.go` to install a release into the temporary install root.
   - `t.Cleanup` removes exactly the unit computed from the allocation, `<prefix>controller-<sha12>`, through `service.Manager.Remove` (the 6c seam), and checks with `Active` that it is `absent`.
2. `TestServiceSmoke` subtests:
   - `register_start_stop`:
     - `controller configure` a temporary bus; `install apply` a release; `controller start --root <bus> --install-root <root> --wait-seconds 30` is `ok`;
     - `cli.RootReady` answers; `controller stop` is `ok` with `data.stop` `graceful`;
     - `storage.LockRoot` succeeds (the lock is free), then release it;
     - a second `controller stop` is `unchanged`.
   - `systemd_no_restart_on_2` (Linux only; otherwise `t.Skip("linux only")`, which counts as a PASS of the parent):
     - hold the store lock in the test, then `controller start` (`service_unverified` is expected);
     - poll `systemctl --user show -p ActiveState,NRestarts <unit>`, parsing only those two values, for up to 15 s;
     - require `ActiveState=failed` and `NRestarts=0` (E1, `RestartPreventExitStatus=2`).
   - `windows_graceful_counters` (Windows only):
     - start, drive one counted operation so a counter is pending, then `controller stop` gives `data.stop: "graceful"`;
     - check the process has ended (by the pid in the run record, which is now gone) and the lock is free;
     - start again, read `controller status` and check the counter appears exactly once (R1-8, R2-4).
   - `windows_action_readback` (Windows only):
     - roots whose names contain a space and a typographic apostrophe (U+2019);
     - after `controller start`, read the task's `Actions[0].Execute` and `Arguments` through the WP07 read-back;
     - check the executable equals `<install-root>\current\agent-bus.exe` and the arguments are `controller run --root <bus>`;
     - run that command line with `--help` appended and check exit 0 (R1-7).
   - `downtime` (Linux only, NFR-005): with our unit active, a store-scoped apply with no migration; measure from the journal's `controller_stopping` to `controller_started` timestamps and log the value. It must not exceed the switch and check plus 10 s.
3. Every subtest uses the allocation's unit name only, and stops its unit in `t.Cleanup` before removal.

**Files**: `internal/e2e/service_smoke_test.go` (180-260), `internal/e2e/service_helpers_test.go` (100-160).

**Validation**: locally the test skips; on CI it passes on Linux and Windows, and on macOS it passes or logs the verified gap.

### Subtask T051: Mixed-version compatibility (`internal/e2e/install_compat_test.go`)

**Purpose**: R1-6. A pre-6b installer still reads 6b journals, and the retained 6b installer's restart command works.

**Steps**:
1. `TestInstallCompat` skips unless `AGENT_BUS_PRE6B_BIN` and `AGENT_BUS_FORMAT3_BIN` are set. In CI both are set, so the skip never happens; the step in T049 requires the PASS.
2. With the HEAD installer, produce an install root that holds a **closed 6b journal with controller steps**. The simplest real path is a store-scoped apply with a fake or real unit active. If a real unit is not available in this test, write the journal by running a HEAD apply whose controller steps are exercised through the WP10 test hook (`applyCheckpoint`). Never hand-write journal JSON.
3. Run the pre-6b binary's `install status --install-root <root> --json` and `install verify --install-root <root> --json`. Both must exit with their documented codes (no decode failure, no `internal_error`).
4. From a 6b `restart_required` result (a binary-only apply with our unit active, or a scoped apply with no controller), take `data.restart.command` and run it exactly as rendered: through `sh -c` on POSIX, and through `powershell -NoProfile -Command` on Windows. It must succeed. This is the retained installer's `controller start` (R1-6, R2 note).

**Files**: `internal/e2e/install_compat_test.go` (120-200).

**Validation**: it passes in CI on 3 OSes; on macOS without a GUI domain the controller-start part logs the verified gap.

### Subtask T052: The aggregate gate and the final report

**Purpose**: close slice 6b with every vector green.

**Steps**:
1. On PR CI, the slice-6 vector gate (T049 step 4) must pass the real-manager ids: `svc-start-stop`, `svc-start-other-install`, `svc-start-not-ready`, `in-plan-live`, `in-apply-service-restart`, `in-apply-binary-unit-active`, `in-apply-service-stale-store`, `in-rollback-service-restart`.
2. Every earlier vector gate (slice 1, slice 5 and the 6a ids in slice 6) runs unchanged and passes. NFR-001: `go test ./...` passes and `gofmt -l .` is empty.
3. CI is green on Linux, macOS and Windows (NFR-002). A missing GUI domain on macOS is recorded in the job summary with its reason. It is never reported as a pass of the real-manager ids.
4. Write the final size report in the handoff, from `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1`:
   - service, against 1,300;
   - install, against 5,800;
   - cli, against 4,450 (shared with 4a);
   - platform, against 1,550;
   - api, against 1,800;
   - contract, against 1,200;
   - the total, as tracking only.
5. State in the handoff that the ordinary-user Windows check and any live check remain manual under Kent's go.

**Files**: none beyond T049 to T051.

## Exact vector ids

- Real-manager ids proven here, on PR CI: `svc-start-stop`, `svc-start-other-install`, `svc-start-not-ready`, `in-plan-live`, `in-apply-service-restart`, `in-apply-binary-unit-active`, `in-apply-service-stale-store`, `in-rollback-service-restart`.
- Every other slice-6 id, through the aggregate `--select all-ci --require-zero-gaps --require-opt-in`.
- Go tests: `TestServiceSmoke` (`register_start_stop`, `systemd_no_restart_on_2`, `windows_graceful_counters`, `windows_action_readback`, `downtime`) and `TestInstallCompat`.

## Definition of Done

- `ci.yml`:
  - prepares the Linux user manager with its output discarded, and changes linger only in CI;
  - sets the opt-in and builds the pre-6b pin;
  - runs the generic `^Test(Service|InstallCompat)` step and the vector gate with the flags above;
  - fails on any capability gap on Linux or Windows.
- The smoke and the compatibility test exist, skip locally, and pass in CI. The macOS gap is accepted only when verified.
- PR CI is green on 3 OSes, with the eight real-manager ids passing on Linux and Windows.
- No CI log line contains an environment value or manager output.
- The final measured size per component is reported against the gates, with the total as tracking only.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Acceptance commands

```bash
gofmt -l .
GOTOOLCHAIN=go1.27.4 go vet ./internal/e2e
GOTOOLCHAIN=go1.27.4 go test ./... -count=1
GOTOOLCHAIN=go1.27.4 go test -count=1 -v -run '^Test(Service|InstallCompat)' ./internal/e2e   # skips locally
GOTOOLCHAIN=go1.27.4 go run ./internal/buildgate/vectorgate --bin <bin> --secondary-bin <format2-bin> \
  --select all-ci-local --require-zero-gaps docs/design/slice-6-contracts
GOTOOLCHAIN=go1.27.4 go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1
# then, on the PR: CI green on ubuntu, macOS and Windows (the vectors-slice6 job and the service step)
```

## Size

- CI: about 50-70 lines of YAML.
- e2e: 400-620 lines, not gated (`internal/e2e` is excluded).
- No gated component changes in this WP. The handoff still reports the measured final sizes for every component, with the total as tracking only. Expected at the high estimate:
  - service 1,265 of 1,300;
  - install 5,580 of 5,800;
  - cli 4,280 of 4,450 (shared);
  - platform 1,474 of 1,550;
  - api 1,761 of 1,800;
  - contract 1,148 of 1,200.

## Risks

- **Runner capability:** macOS may lack a `gui/<uid>` domain. That is the only accepted gap, and only after the probe verifies it. If Linux or Windows cannot host the manager, stop and report with evidence; do not weaken the step.
- **Secret leakage:** the wait loop and every manager call must discard output. Review every `run:` block for `set -x`, `env`, or an echo of a variable.
- **Real-manager flakiness:** use the product's own deadlines (`--wait-seconds`). Do not add retries that could mask a regression.
- **Pre-6b build:** the pin must be the exact SHA; a branch name would drift.

## Reviewer Guidance

Check:
- no CI step can pass with a capability gap on Linux or Windows;
- the macOS gap needs the verified probe line;
- the smoke uses only its own allocation and removes exactly that unit;
- the compatibility test runs the real pre-6b binary and the exact rendered restart command;
- nothing prints environment values or manager output;
- the real-manager ids appear as PASS in the Linux and Windows vectorgate logs.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Never choose a base branch by hand, and never rebase a lane: merge the mission branch into the lane if asked to rebase.

Implementation command:

```bash
spec-kitty agent action implement WP12 --agent <name> --mission slice-6b-service-01M8SBHG
```
