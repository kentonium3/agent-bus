---
work_package_id: WP03
title: Codes, response schemas, CR-1 widenings, vectors and freeze (shared-contract-file owner)
dependencies:
- WP02
requirement_refs:
- FR-001
- FR-010
- NFR-003
- C-007
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: 56a028864b875be364e85256e0316e30c10a105e
created_at: '2026-12-01T19:25:59.449674+00:00'
subtasks:
- T010
- T011
- T012
- T013
- T014
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/design/slice-6-contracts/schemas/cli/controller.start.response.schema.json
- docs/design/slice-6-contracts/schemas/cli/controller.stop.response.schema.json
- docs/design/slice-6-contracts/vectors/service.json
- docs/design/slice-6-contracts/vectors/install-service.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/coverage-delegation.json
- docs/design/contract-standard.md
- docs/design/slice-6-contracts/schemas/cli/**
- docs/design/slice-6-contracts/schemas/local/update-journal.schema.json
- docs/design/slice-6-contracts/vectors/service.json
- docs/design/slice-6-contracts/vectors/install-service.json
- docs/design/slice-6-contracts/contract-tests.md
- docs/design/slice-1-contracts/freeze.md
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/frozen_ids_test.go
- internal/contract/codes.go
- internal/contract/codes_test.go
- internal/schemacheck/check_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: Codes, response schemas, CR-1 widenings, vectors and freeze (shared-contract-file owner)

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

Complete the slice-6b contract so that every product WP builds against a frozen target. Land the following, together, so that `go test ./...` and every package validation pass at the end of this WP:
- the three new codes (CR-2), with their CI vectors;
- the two new response schemas;
- the CR-1 widenings of 6a's schemas;
- all 22 JSON vectors and the vector index;
- the freeze rows (E1, CR-1, CR-2, CR-4, the Q1 path note, the 6b package freeze), with the pin and the frozen-id list.

## Context

- **Why the codes, schemas and vectors land in one WP (post-plan R2-7).** A delegated code without a CI vector fails the repo-level delegation gate under `go test ./...`. A response schema that names a code without a covering vector fails `contract-test validate`. So the codes, the coverage-bearing schemas and their vectors land together here. WP02 landed only the definitions that need no coverage: surfaces.md, the unit and run-record schemas, and the goldens.
- **The vectors are written first (P2) and exercised by their implementing WPs with `--only`.** Most of them will not pass on HEAD until WP09 to WP12 land. Do not run `vectorgate --select all-ci --require-zero-gaps` as acceptance here; WP12 runs that aggregate gate. The one id that must pass on HEAD now is `svc-run-listen-taken`: the E1 exit-3 ratchet, which needs no product change.
- **Delegation (E8, 6a CR-1 (b) precedent).** The codes live in the slice-1 catalogue and envelope enum. `coverage-delegation.json` lists `{code, owner: "slice-6-contracts"}`. The repo gate (`internal/contracttest/gates/delegation_test.go`) needs a literal CI vector in the owner package for each delegated code.
- **Paths (lead ruling 18:10Z, Q1).** Contract members that carry an OS-consumed path use the existing contract encoding (`abs_path`), with a description that reads "native_abs_path after kentonium3/agent-bus#87". Those members are `data.unit.file`, `data.unit.exec`, `data.log` (macOS), the task XML copy and the unit record's `file` and `exec`. Do not define a new path type. The freeze note records the switch at integration.
- **Lead rulings:** CR-1 to CR-4 are accepted (18:01Z); the floor generation stays required (18:10Z, R2-1 rejected); the documented limits need no machinery (18:10Z).

## Subtasks

### Subtask T010: The three codes (CR-2)

**Purpose:** catalogue `service_unavailable`, `service_unverified` and `controller_unmanaged` once, in the runtime catalogue, delegated to slice 6.

**Steps:**
1. Add three entries to `docs/design/slice-1-contracts/catalogue.json`, with the exact texts from plan.md ("New codes"):

   | Code | Status | Exit | Retry | HTTP | Owner |
   |---|---|---|---|---|---|
   | `service_unavailable` | refused | 2 | false | null | install |
   | `service_unverified` | uncertain | 3 | false | null | install |
   | `controller_unmanaged` | refused | 2 | false | null | install |

   The messages and next steps are verbatim from the plan's table. Local codes take `http: null`, as 6a's install codes do.
2. Add the three codes to the `code` enum in `docs/design/slice-1-contracts/schemas/envelope.schema.json`.
3. Append three `{code, owner: "slice-6-contracts"}` rows to `docs/design/slice-1-contracts/coverage-delegation.json`, keeping its order rule (sorted by code).
4. Add the three rows to the catalogue table in `docs/design/contract-standard.md`, in the same format as the install rows from 6a.
5. Add the three constants to `internal/contract/codes.go` and cover them in `codes_test.go` (each resolves its catalogue entry, with status and exit).
6. In `internal/schemacheck/check_test.go`, move the catalogue and envelope count from 51 to 54.

**Validation:** `go test ./internal/contract ./internal/schemacheck`; `go run ./cmd/contract-test validate docs/design/slice-1-contracts`. The delegated codes are exempt locally; the repo gate checks them after T012.

### Subtask T011: Response schemas and the CR-1 widenings

**Purpose:** give `controller.start` and `controller.stop` their contracts, and widen 6a's frozen schemas only as far as CR-1 (narrowed in R1 and R2) allows.

**Steps:**
1. New `schemas/cli/controller.start.response.schema.json` (`urn:agent-bus:contract:cli.controller.start.response:1`) and `controller.stop.response.schema.json`, modelled on 6a's install response schemas (envelope `allOf`, a code enum, data by code).
   - **start codes:** `ok`, `unchanged`, `service_unverified`, `service_unavailable`, `controller_unmanaged`, `update_incomplete`, `release_invalid`, `root_not_found`, `usage_invalid`, `unsafe_location`, `unsupported`, `internal_error`.
   - **stop codes:** the same set, without `update_incomplete` and `release_invalid`.
   - **`ok` and `unchanged` data:** `unit` (`{name, manager, file, exec, bus_root, install_root}`; `manager` is one of `systemd`, `launchd`, `task_scheduler`), `registered` (`new`, `refreshed`, `current`; start only), `ready` (`{generation}`; start only), `stop` (`graceful`, `forced`, `unclean`; stop `ok` only), `linger` (`{enabled, command}`; optional, Linux), `log` (string or null).
   - **`service_unverified` data:** `{unit, action: start|stop, observed: absent|inactive|activating|active|failed|unknown, waited_seconds, log}`.
   - **`service_unavailable` data:** `{manager, reason: no_user_manager|no_gui_domain|scheduler_unavailable|manager_missing}`.
   - **`controller_unmanaged` data:** `{root, reason: not_ours|other_install|listener_in_use}`.
   - **`usage_invalid` data:** the slice-1 shape, widened to also allow `{reason: "unrepresentable_path"}` (Windows `%`).
   - **`update_incomplete` data:** 6a's shape, by `$ref`.
2. Widen `schemas/local/update-journal.schema.json`. **No new members anywhere: 6a decodes with `RejectUnknownMembers` (R1-6).**
   - Step `name` adds `controller_stopping`, `controller_stopped`, `finalizing`, `controller_starting`, `controller_started`.
   - `effects` adds `controller`.
   - `result` is completed from every journal close call site. Grep `u.close(` and `close(refusal` in `internal/install/*.go`, and list each reachable terminal code, including the `refusal.Code` paths (the staging and source codes). The enum must include at least `busy`, `approval_stale`, `previous_release_incomplete` and `service_unverified`, as well as 6a's values (R2-3). Record the derived list in the schema's `description`.
   - Describe the R2-3 and R3-2 conventions in descriptions only: `finalizing` keeps the terminal code in `code` and its reason in `outcome`; `controller_started` keeps the restart outcome in `code`; `controller_starting.outcome` is `prior_run:<run_id>` or `prior_run:none`.
3. Widen `schemas/cli/install.plan.response.schema.json` `plan_members` with an optional `controller` (`{unit, manager}`). `store.generation` stays **required**: it is a floor when `controller` is present (lead 18:10Z). The rollback plan in the journal gains the same optional `controller`.
4. Widen `install.apply` and `install.rollback`:
   - the code `service_unverified` (its data: `{unit, action, observed, waited_seconds, log, operation_id?, effects?}` plus a command in `next_step`);
   - optional `data.controller` (`{code: ok|service_unverified, command}`) on the 6a failure results that can follow a stop;
   - optional `data.restart.units` (`[{unit, bus_root, command}]`) on `restart_required`;
   - for `busy`, `data.reason` (`controller_running`, `status_unreadable`) where the schema constrains busy data.
5. `install.status`: optional `data.linger` `{enabled, command}` on `ok` and `update_incomplete`. `install.verify` `ok`: optional `data.live` `{format, binary_format, generation, version, current}`.

**Validation:** every schema compiles; validate slices 1, 5 and 6. Every 6a vector still validates against the widened schemas, because each widening is optional or adds an enum value.

### Subtask T012: `vectors/service.json`

**Purpose:** the black-box contract for `controller start`, `controller stop` and the E1 exit-3 ratchet.

**Steps:** write the 15 vectors listed under "Exact vector ids". Follow plan.md "Vectors" as amended by R1 (svc-start-refresh withdrawn; three added) and R2/R3. Rules:
- Real-manager steps carry the supported reason `service:ci-only` (WP01's vector extension) and use the harness variables `unit.prefix` and `service.runtime_dir`. They never hard-code a unit name: match the name with a bind on `/data/unit/name` and a pattern check against the injected prefix.
- `svc-start-manager-unavailable` sets `env` `XDG_RUNTIME_DIR` to `missing.root`. It is supported on `os:linux` only.
- `svc-start-path-unrepresentable` uses a root containing `%` and is supported on `os:windows` only.
- `svc-start-listener-in-use` uses a second root sharing the fixture's endpoint files, so a valid TLS listener already answers.
- `svc-start-unmanaged` and `svc-stop-unmanaged` use the `root` fixture (the harness's own server) with no unit record, so the manager is never called.
- `svc-run-listen-taken`: `controller run` on a root whose `listen` equals the fixture server's address gives `internal_error`, exit 3 (E1). The existing `cl-run` pins `busy` with exit 2.
- Assertions are only what the product promises (6a lesson): codes, data shapes and unit records. Never timing, and never the manager's own text.

### Subtask T013: `vectors/install-service.json` and the vector index

**Steps:**
1. Write the 7 `in-*` vectors listed below. `in-plan-live` asserts the plan's `controller` member and a numeric `store.generation` (the floor). `in-apply-service-stale-store` replaces the store with a lower generation between plan and apply, and expects `approval_stale` with the controller started again. `in-apply-service-unmanaged` expects `busy` with `data.reason: "controller_running"` and nothing staged beyond the journal.
2. Add a "Slice 6b" section to `docs/design/slice-6-contracts/contract-tests.md`. Give one row per JSON vector (suite, codes asserted, owner WP), plus a "Go-test vectors" table for `svc-golden-systemd`, `svc-golden-launchd`, `svc-golden-task` (WP04) and `svc-stop-unclean` (WP06). Mark the real-manager ids "proven on PR CI (WP12)". State the macOS capability allowance and the local `all-ci-local` selection (R2-8, R3-3).

### Subtask T014: Freeze rows, pin and frozen ids

**Steps:**
1. In `docs/design/slice-1-contracts/freeze.md`, append rows after D50. Use the next free numbers at integration, because the 4a mission may take rows in parallel; renumber then.
   - **E1 (CR-3):** the plan's row text, with the actual guarantees: systemd does not restart on exit 2 (`RestartPreventExitStatus=2`); launchd spaces restarts by 30 s (`ThrottleInterval`) and cannot filter exit codes; Task Scheduler retries 5 times, 1 minute apart. It resolves research-brief.md:376-392. Evidence: `cl-run` and `svc-run-listen-taken`.
   - **CR-2:** the three codes in the slice-1 catalogue and envelope, delegated to `slice-6-contracts`.
   - **CR-1:** the widenings of T011, listed exactly: no new journal members; the result enum derived from the close sites; the plan's generation floor (lead 18:10Z).
   - **CR-4:** `restart_required` names the retained installer's `controller start --root <bus> --install-root <root>` instead of `controller run`. Update any 6a vector that asserts the literal text (check `in-apply-migrate` and `in-verify-ok`, which bind it to a variable). If a 6a vector file must change, stop and report: those files are not in this WP's owned files.
   - **Q1 path note:** the OS-consumed path members use `abs_path` until kentonium3/agent-bus#87, then switch to `native_abs_path` at integration.
   - **6b freeze:** the slice-6b additions to the package (the two response schemas, the unit and run-record schemas, the goldens, the 22 JSON vectors) after independent validation and the delegation gate.
2. Run `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows` and commit the regenerated `testdata/freeze-rows.txt`.
3. Append the 22 ids to `testdata/frozen-vector-ids.txt`, and adjust `frozen_ids_test.go` only if its package list or counts need it.
4. If the frozen-fields gate (`testdata/frozen-fields/**`, not owned here) needs a change, stop and report it.

## Exact vector ids

`vectors/service.json` (15):
- svc-start-stop (WP09; real manager, PR CI in WP12)
- svc-start-other-install (WP09; real manager, PR CI in WP12)
- svc-start-not-ready (WP09; real manager, PR CI in WP12)
- svc-start-unmanaged (WP09)
- svc-stop-unmanaged (WP09)
- svc-stop-none (WP09)
- svc-start-manager-unavailable (WP09; Linux)
- svc-start-update-open (WP09)
- svc-start-no-release (WP09)
- svc-start-root-missing (WP09)
- svc-start-prefix-invalid (WP09)
- svc-start-wait-invalid (WP09)
- svc-start-listener-in-use (WP09)
- svc-start-path-unrepresentable (WP09; Windows)
- svc-run-listen-taken (WP03; passes on HEAD now)

`vectors/install-service.json` (7):
- in-plan-live (WP10; real manager, PR CI in WP12)
- in-apply-service-restart (WP10; real manager, PR CI in WP12)
- in-apply-service-unmanaged (WP10)
- in-apply-binary-unit-active (WP10; real manager, PR CI in WP12)
- in-apply-service-stale-store (WP10; real manager, PR CI in WP12)
- in-rollback-service-restart (WP11; real manager, PR CI in WP12)
- in-verify-live (WP11)

**Count:** 15 + 7 = 22 JSON vectors, matching the plan's R1 amendment. Go-test vectors are not in the JSON count: svc-golden-systemd, svc-golden-launchd, svc-golden-task (WP04), and svc-stop-unclean (WP06).

**Coverage of each new code by a CI vector:**
- `service_unavailable`: svc-start-manager-unavailable (ubuntu);
- `service_unverified`: svc-start-not-ready;
- `controller_unmanaged`: svc-start-unmanaged.

## Definition of Done

- The three codes are in the catalogue, the envelope, the delegation list, contract-standard.md and `internal/contract`. The schemacheck count is 54.
- The two response schemas and the CR-1 widenings compile. The journal adds no new member, and its result enum matches every close call site.
- 22 JSON vectors are written; contract-tests.md indexes them and the Go-test vectors, with owner WPs.
- The freeze rows are appended, the pin is regenerated and committed, and the frozen-id list is updated.
- Slices 1, 5 and 6 validate independently. The delegation gate and `go test ./...` pass.
- `svc-run-listen-taken` passes with the per-id runner on a HEAD build.
- Each subtask is recorded with `spec-kitty agent tasks mark-status`.

## Acceptance commands

```bash
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-5-contracts
go run ./cmd/contract-test validate docs/design/slice-6-contracts
go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows -count=1
go test ./internal/contracttest/... ./internal/contract ./internal/schemacheck -count=1
go test ./... -count=1
go build -o <notes>/agent-bus-head ./cmd/agent-bus
go run ./cmd/contract-test run --cli <notes>/agent-bus-head --only svc-run-listen-taken docs/design/slice-6-contracts
go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1
```

`<notes>` is a durable notes directory outside the repository, never a temporary directory that a cleanup may remove.

## Size

- contract: +6 to +10 lines (1,138 now; gate 1,200).
- Docs and vectors are not gated.
- Report the measured contract figure and the total (tracking only).

## Risks

- **The journal result enum misses a close site:** a recovered journal then fails schema validation. Derive the list mechanically from the grep, and say so in the handoff.
- **A widening that is not optional breaks a frozen 6a vector.** Re-validate slice 6 after each schema edit.
- **Real-manager vectors that hard-code unit names or timing** would fail on other runners or leak names. Bind and pattern-match instead.
- **A 6a vector asserting the seam's literal text** (CR-4) is outside this WP's owned files: stop and report it.
- **Freeze-row numbers can collide with the 4a mission.** Renumber at integration, and regenerate the pin after renumbering.

## Reviewer Guidance

Check the following:
- the code texts match plan.md exactly;
- the delegation rows name `slice-6-contracts`;
- no journal member was added;
- the result enum list matches the close-site grep;
- `store.generation` is still required;
- every real-manager step carries `service:ci-only`;
- vector assertions avoid manager text and timing;
- the E1 row states per-manager guarantees and no more;
- the 22-id count and the owner WPs agree with plan.md (R1 and R2 tables);
- the pin is regenerated.

## Review notes

None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Never choose a base branch by hand, and never rebase a lane: if asked to rebase, merge the mission branch into the lane.

Implementation command:

```bash
spec-kitty agent action implement WP03 --agent <name> --mission slice-6b-service-01M8SBHG
```
