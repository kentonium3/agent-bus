---
work_package_id: WP05
title: 'CLI: controller start and stop commands, help text, bearer-free readiness read'
dependencies:
- WP03
requirement_refs:
- FR-003
- FR-013
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: c440db60a52f61c9af720b8b70c40ddce3de0a45
created_at: '2026-12-01T20:23:19.652092+00:00'
subtasks:
- T019
- T020
- T021
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/ready.go
- internal/cli/ready_test.go
- internal/cli/service_help_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/commands.go
- internal/cli/help.go
- internal/cli/ready.go
- internal/cli/ready_test.go
- internal/cli/service_help_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP05: CLI: controller start and stop commands, help text, bearer-free readiness read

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

Give the CLI the two new local commands, `controller start` and `controller stop`, with help text that tells the bus service apart from an agent. Add one exported, credential-free readiness read, `cli.RootReady`, that the service primitives (WP08) use to confirm a controller is serving.

## Context

- The plan's "Contract" section defines the commands and their options:
  - `controller start --root P [--install-root P] [--wait-seconds N] [--restart]`
  - `controller stop --root P [--install-root P] [--wait-seconds N]`
- Both are local operations owned by install. Their handlers come from `install.Handlers()` (WP09), so `cmd/agent-bus` is not changed.
- Readiness (research items 8 and 31; R1-9) is `health.ready` (`GET /v1/health/ready`, no bearer, slice-1 surfaces "Health"). It is read from the bus root's own `endpoint.json` listen address, verified against the root's trust root, with the origin's host name as the TLS server name. It never depends on the operator's client configuration (`client.json`), so it works on a machine whose client points at another bus.
- The identity checks R1-9, R2-5 and R3-2 need (run record, pid match, baseline) live in WP08 (`internal/service/wait.go`). This WP supplies only the validated HTTPS read.
- `target-design.md:956` requires the help text to name both `agent-bus start` (an agent) and `controller start` (the server service). The parallel 4a mission may add `agent-bus start`; this WP writes only the `controller start` and `controller stop` side.
- **Depends on:** WP03, for the response schemas `controller.start.response` and `controller.stop.response`, which the CLI's result validation may look up by operation name.

## Subtask T019: `define` rows and help text

**Purpose**: register the two commands with the exact option grammar, and make `--help` distinguish the bus service from an agent.

**Steps**:
1. In `internal/cli/commands.go`, add next to the other `controller.*` rows:
   ```go
   define("controller.start", "", noBearer, 0, false, "root:P [install-root:P] [wait-seconds:N] [restart]", ""),
   define("controller.stop", "", noBearer, 0, false, "root:P [install-root:P] [wait-seconds:N]", ""),
   ```
   Check `define`'s option kinds: `install-root` and `root` are paths (see `installRootOption`), `wait-seconds` is an integer, and `restart` is a flag like `yes`. Range validation (1-300) belongs to the handler (WP09), not to the grammar, unless `define` already supports bounds.
2. Help text. Today `printHelp` (`internal/cli/help.go`) prints only usage and options. Add the smallest mechanism that prints one description line for these two commands:
   - `controller start`: "Start the bus controller as a supervised service for --root (the bus service; to start an agent, use agent-bus start)."
   - `controller stop`: "Stop the bus controller service for --root and wait until its store is free."

   Prefer a small map in `commands.go` (operation to description) that `printHelp` prints when present. Printing it requires a 2-4 line change in `help.go`. `help.go` is owned by this WP.
3. Do not reorder or reformat other rows. 4a edits the same file, so keep the diff to the added lines.

**Files**: `internal/cli/commands.go` (+6-12), `internal/cli/help.go` (+2-4).

**Validation**:
- `agent-bus controller start --help` lists `--root (required)`, `--install-root`, `--wait-seconds`, `--restart`, `--json`, `--help`, plus the description naming `agent-bus start`.
- `agent-bus controller stop --help` likewise, without `--restart`.
- `agent-bus --help` lists both paths.
- Before WP09 lands, an unknown handler gives the usual not-built result, not a panic.

## Subtask T020: `cli.RootReady`

**Purpose**: one bearer-free, client-config-free, validated `health.ready` read against a bus root.

**Steps**:
1. Create `internal/cli/ready.go`:
   ```go
   // Ready is a validated health.ready answer from the controller serving root.
   type Ready struct {
       Generation uint64
       Origin     string
   }
   // RootReady reads <root>/endpoint.json, dials its listen address with the
   // root's trust root and the origin's host as the TLS server name, sends
   // health.ready without a bearer and validates the reply.
   func RootReady(ctx context.Context, root string) (Ready, error)
   ```
2. Reuse, don't duplicate:
   - `readEndpoint(root)` (`connect.go`) for the endpoint and the trust-root path.
   - Build a `Config{Origin: ep.Origin, Hat: ep.Hat, TrustRootFile: ep.TrustRootFile}` and call `connectTarget(cfg, ep, nil)`. With a nil tuple, `connectTarget` reads the trust root, sets `ServerName` to the origin's host name and dials `ep.Listen`. Give the target a short per-attempt timeout (2 s) when the config carries none.
   - Send through `callTarget(ctx, healthCmd, Request{Operation: "health.ready"}, dst, "")`, using the command from `commandFor("health.ready")` (noBearer), which validates the envelope as for any other read.
3. Validate, returning an error (not a refusal the CLI would print) on any mismatch:
   - `Code == ok`;
   - `data.store == "ready"`;
   - `data.generation` is a non-negative integer;
   - `Scope.Origin == ep.Origin`.

   A transport failure, a TLS verification failure or a non-ok code is an error that says not ready. The error must not include response bodies, headers or certificate details (hygiene: nothing the caller might log verbatim beyond "not ready: <short reason>").
4. Never read `client.json`, the bearer store or any environment variable.

**Files**: `internal/cli/ready.go` (new, +25-45).

**Validation**:
- Unit tests (T021).
- Compiles on Windows: `GOOS=windows go vet ./internal/cli`.

## Subtask T021: Tests

**Purpose**: prove the readiness read accepts only the intended controller, and that the help text says what the spec requires.

**Steps**:
1. `internal/cli/ready_test.go`. Build a temporary bus root with a self-signed CA, a server certificate for `bus.example.test`, an `endpoint.json` (owner-only, as `readEndpoint` requires) whose `listen` is an `httptest` TLS server bound to `127.0.0.1:0`, and whose `origin` is `https://bus.example.test:<port>`. Cases:
   - ready: the server answers a valid `health.ready` envelope; expect the generation and origin back;
   - wrong origin: `scope.origin` differs from the endpoint's; expect an error;
   - non-ok reply (for example a `busy` envelope); expect an error;
   - untrusted certificate (signed by another CA); expect an error;
   - unreachable: `listen` points at a closed port; expect an error within the context deadline;
   - no client config: `XDG_CONFIG_HOME` points at an empty temporary directory (set with `t.Setenv`, never printed); the ready case still passes.
2. `internal/cli/service_help_test.go`: run the CLI entry point with `controller start --help` and `controller stop --help`; assert the option lines and the description lines from T019, including the literal `agent-bus start`.
3. The tests use temporary directories only and never touch a real bus root.

**Files**: `internal/cli/ready_test.go` (new, 120-180), `internal/cli/service_help_test.go` (new, 30-50). Tests are not gated.

**Validation**: `go test ./internal/cli -run 'RootReady|ServiceHelp' -count=1 -v`.

## Exact vector ids

None. This WP's behaviour is proven by the Go tests above. The `svc-*` vectors exercise these commands end to end once WP09 lands the handlers.

## Definition of Done

- Both commands are registered with the exact option grammar, and their help prints the description lines; `agent-bus --help` lists them.
- `cli.RootReady` validates code, store, generation and origin, uses the root's own trust and endpoint, and reads no client configuration or bearer.
- All T021 tests pass on Linux. `GOOS=windows go vet ./internal/cli` and `GOOS=darwin go vet ./internal/cli` are clean.
- The measured cli size and the margin left for the 4a mission are reported.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Acceptance commands

```bash
gofmt -l .
GOTOOLCHAIN=go1.27.4 go test ./internal/cli ./cmd/agent-bus -count=1
GOTOOLCHAIN=go1.27.4 GOOS=windows go vet ./internal/cli
GOTOOLCHAIN=go1.27.4 GOOS=darwin go vet ./internal/cli
GOTOOLCHAIN=go1.27.4 go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$' -v -count=1
GOTOOLCHAIN=go1.27.4 go test ./... -count=1
```

## Size

- The cli budget covers `internal/cli` and `cmd/agent-bus`: 4,225 lines at 70f03056, gate 4,450, **shared with the 4a mission**.
- Estimate: +30 to +55 (rows +6-12, help +2-4, `ready.go` +25-45), giving 4,255 to 4,280.
- Report the measured line and the margin left for 4a (about 170 at the high estimate).

## Risks

- **`internal/cli/commands.go` is also edited by the parallel 4a mission.** Integration may conflict. Keep this WP's rows minimal and adjacent to the existing `controller.*` rows, and touch nothing else in the file.
- `connectTarget` checks the endpoint's origin and hat against the config. Building the config from the endpoint itself keeps that check trivially true. Do not bypass the trust-root read.
- A `health.ready` from a different controller with the same trust material would pass this read alone. WP08 adds the identity checks (the run record and pid). Do not claim identity here.
- Keep error text short and free of response content.

## Reviewer Guidance

- `RootReady` never reads `client.json`, the bearer store or the environment, and never sends an `Authorization` header.
- The origin and server name come from the endpoint file and are verified against the root's trust root.
- The help text names `agent-bus start` for agents.
- The diff in `commands.go` is only the added rows (and the description map).

## Review notes

None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Never choose a base branch by hand, and never rebase a lane: if asked to rebase, merge the mission branch into the lane.

Implementation command:

```bash
spec-kitty agent action implement WP05 --agent <name> --mission slice-6b-service-01M8SBHG
```
