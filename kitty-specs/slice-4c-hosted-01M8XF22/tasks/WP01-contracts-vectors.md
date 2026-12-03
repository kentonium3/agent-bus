---
work_package_id: WP01
title: Contracts and vectors for hosted launch foundations
dependencies: []
requirement_refs:
- FR-001
- FR-003
- FR-004
- NFR-001
- NFR-002
- NFR-003
- C-001
- C-002
- C-003
- C-004
- C-005
- C-006
planning_base_branch: feat/slice-4c-hosted
merge_target_branch: feat/slice-4c-hosted
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4c-hosted. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4c-hosted unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4c-hosted-01M8XF22
base_commit: 16cc88a2c32d66e3b4ae48c9b84f8dd19a722afe
created_at: '2026-12-03T09:31:27.469117+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/design/slice-1-contracts/schemas/local/hosted-feature.schema.json
- docs/design/slice-4-contracts/vectors/hosted.json
- internal/contracttest/run/hosted.go
- internal/contracttest/run/hosted_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/coverage-delegation.json
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/schemas/cli/controller.configure.response.schema.json
- docs/design/slice-1-contracts/schemas/local/hosted-feature.schema.json
- docs/design/slice-4-contracts/surfaces.md
- docs/design/slice-4-contracts/contract-tests.md
- docs/design/slice-4-contracts/schemas/vector.schema.json
- docs/design/slice-4-contracts/schemas/http/seat.configure.request.schema.json
- docs/design/slice-4-contracts/schemas/http/seat.configure.response.schema.json
- docs/design/slice-4-contracts/schemas/cli/seat.configure.response.schema.json
- docs/design/slice-4-contracts/schemas/http/seat.start.response.schema.json
- docs/design/slice-4-contracts/schemas/cli/seat.start.response.schema.json
- docs/design/slice-4-contracts/schemas/local/launch-dispatch-journal.schema.json
- docs/design/slice-4-contracts/vectors/seat.json
- docs/design/slice-4-contracts/vectors/hosted.json
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/local/log-line.schema.json
- internal/contract/catalogue.go
- internal/contract/catalogue_test.go
- internal/contract/codes.go
- internal/contract/codes_test.go
- internal/contract/envelope_test.go
- internal/contracttest/gates/freeze_rows_test.go
- internal/contracttest/gates/move_test.go
- internal/contracttest/gates/slice4b_pins_test.go
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
- internal/contracttest/model/model.go
- internal/contracttest/model/model_test.go
- internal/contracttest/run/cli.go
- internal/contracttest/run/harness.go
- internal/contracttest/run/harness_test.go
- internal/contracttest/run/hosted.go
- internal/contracttest/run/hosted_test.go
- internal/contracttest/run/preflight.go
- internal/contracttest/run/registry.go
- internal/contracttest/run/registry_test.go
- internal/contracttest/run/server.go
- internal/contracttest/run/storefixture.go
- internal/contracttest/validate/semantic.go
- internal/contracttest/validate/vars.go
- internal/contracttest/validate/validate_test.go
- internal/buildgate/vectorgate/main.go
- internal/buildgate/vectorgate/vectorgate_test.go
- internal/wake/tools.go
- internal/wake/tools_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP01: Contracts and vectors for hosted launch foundations

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Read this mission's `spec.md`, `plan.md`, `data-model.md`, `research.md` and `quickstart.md`. The 08:50Z lead re-scope governs. WP0 is completed source evidence at T3 source pin `0775dc450fcf4a6f85cc7db955f3c5b5f7d4f42a`, a prerequisite already satisfied outside the four implementation WPs. An executed 4b journal reopen is candidate acceptance evidence.

## Standing rules (binding for this WP)

- Lean rule: working code first, sized for normal use, data loss and security. Reuse existing Go, harness and package boundaries. Use the local toolchain and cached modules with `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`.
- Never print the process environment in commands, tests, logs or CI. Keep fixture bearers, launch proofs, private paths and account data out of evidence.
- Run `gofmt -l .` and ensure its output is empty. In commit text cite issues as `kentonium3/agent-bus#N`.
- Contract changes belong exclusively to WP01. This WP owns the contract sources, shared harness and pins, runtime catalogue registration and wake schema parity. WP02 owns install/status; WP03 owns API/membership and launch policy; WP04 owns CLI/launcher, binary composition, local target checks and the Slice 4 CI job. Stay within the frontmatter `owned_files`.
- Use offline doubles and isolated suites. Keep production hosted create, dispatch, attach, readiness, visibility, stop/resume closeout and queue activation behind the closed policy.
- Review uses Codex sol implementation and Codex astra independent review with the two-round cap and likely/plausible/rare ranking. The final judgment follows the 08:06Z Sonnet fallback rule in the mission input.

## Objective

Freeze D68–D70 against the inherited Slice 1/4a/4/5 surfaces and equip the Linux/macOS harness to verify closed admission. Preserve the baseline's 60 active cases, repin the amended `seat-configure` and add the six named active IDs. WP02 and WP03 can start after this package. WP04 owns the final integrated proof after all three predecessors land.

## Context

The feature setting authorizes a trusted local prerequisite check. A passing check reaches `core.HostedLaunchAllowed()`, closed for both configured pairs. Format 3, 4b receipt authorization and ordinary inbox behavior carry forward. WP1 records observable boundaries in the Slice 4 surfaces so consumer packages can write their Go interfaces without reverse imports.

## Detailed Subtasks

### Subtask T001: Capture the pinned baseline and freeze the seat pair matrix (D68)

**Purpose**: keep a baseline for candidate characterization and freeze seat configuration for the two approved hosted pairs (FR-004, C-001, NFR-002).

1. Run the 60-ID baseline command below with the genuine format-3 `8a5cd96c` binary and its contract package and the separate pinned format-2 binary.
2. In the owning Slice 4 contract sources, admit `(hosted,claude_code)` and `(hosted,codex)` for configuration and project the saved pair in the existing seat menu/view. Retain terminal/Claude support and terminal/Codex refusal (kentonium3/agent-bus#118).
3. Amend the existing `seat-configure` vector in place. In `hc-seat-configure-reopen`, exercise each hosted pair and a genuine reopened base terminal seat and keyed receipt, then reopen candidate writes. Exercise the returned workspace-approval command for each stored hosted pair and check that approval preserves both saved operands.
4. Validate inherited request/response references and unchanged format-3 delivery shape.

### Subtask T002: Freeze the protected record, configure grammar and status (D69)

**Purpose**: pin suite-scoped configuration and redacted status (FR-003, C-002, C-003, C-004).

1. Add the closed v1 `hosted-feature.json` schema with required `schema_version`, `hat`, `origin`, `enabled`, `program` and `home`. Reuse the inherited tuple and trusted absolute-path definitions.
2. Define and reference a closed projection with `setting: on|off|unknown`, `source: default|feature_record`, and `health: ok|unsafe|unreadable|corrupt` in the configure result and both status schemas. Missing is `off/default/ok`; safe records give on/off and `feature_record/ok`; degraded reads give `unknown/feature_record/<health>`. Exclude target paths, credentials and launch or visibility capabilities.
3. Extend the inherited Slice 1 command surface for `controller configure --root ROOT --hosted-backend on|off`, first-on `--hosted-program` and `--hosted-home`, exclusion of `--hat`, `--origin` and `--listen`, and unchanged bootstrap behavior. Keep stored paths on disable. Freeze hosted success `data.hosted_backend`, unchanged rerun, and blocked disable `state_conflict.data.choices` with seat-ID ordered pause and inspection guidance and deferred managed stop. Preserve existing command quoting.
4. Add `codes.disabled` to the HTTP counter definition used by CLI and counters carry, and `disabled` to the status log code enum. Keep operation and rule enums. Use `hc-status-reopen` to prove closed projections, current/old reopen and status parity.

### Subtask T003: Register start refusals and wake parity (D70)

**Purpose**: freeze explicit, actionable refusals across both entry points (FR-003, FR-004, C-003).

1. Register `disabled` as refused, exit 2, HTTP 409, retry false, owner `any`, with null data. Message is “The feature is turned off by configuration.” Next-step literal is “Enable it with the command in `next_step.command`, if the operator agrees.”
2. Use `agent-bus controller configure --root ROOT --hosted-backend on --hosted-program <absolute-t3-program> --hosted-home <absolute-t3-home>` for first use. Use `agent-bus controller configure --root ROOT --hosted-backend on` when configured already. CLI uses the known root; raw HTTP uses the placeholder. Closed policy is `could_not_check`/503 with scoped controller inspection, without an enable command. Malformed record is `record_corrupt` in configure and `could_not_check` in admission.
3. Update the Go catalogue registration, the Slice 1 shared envelope/catalogue, the Slice 4 CLI and HTTP start enums and the embedded envelope in `internal/wake/tools.go`. Delegate literal coverage to Slice 4 `hc-switch-disabled`. Cover exact code metadata and explicit HTTP statuses in Go tests and run wake schema parity.
4. Keep CR-4C-2 for raw authenticated fresh hosted admission. Admit `unsafe_location` in the closed start responses and register explicit HTTP 500, retaining the established literal and CLI exit. Its refusal data exposes only an existing symbolic role. Prove redaction and zero use of the unsafe target in `hc-switch-unsafe`.

### Subtask T004: Freeze the closed admission boundary (D70)

**Purpose**: freeze the closed admission contract (FR-001, FR-004, NFR-001, C-002, C-004, C-005).

1. Verify the original v1 D63 journal forms with and without the optional terminal target.
2. Describe the closed admission boundary in Slice 4 surfaces. Resolve keyed replay and seat eligibility first. Hold the shared suite fence across the protected feature read, local program and home ownership checks and the refusal decision. The request makes zero child or T3 calls and creates no reservation.
3. Describe the install read/fence port, redacted status and the coherent unfiltered membership menu snapshot for switching off. Use narrow injections owned by each consumer and compose them in the existing binary.
4. **Deferred to seam-flip work (lead ruling 2026-12-03).** The 14:04Z ruling withdraws the D71 journal field, journal writes and lost-create recovery from 4c. See [Seam-flip work](../research.md#seam-flip-work).

### Subtask T005: Add the managed hosted vectors and controls

**Purpose**: create executable evidence under existing fixture authority (FR-001, FR-003, FR-004, NFR-001, NFR-002, C-004, C-005, C-006).

1. Use public CLI and authenticated raw HTTP for start and resume refusals, with valid saved continuity for resume. Use isolated managed fixture steps for seed, barriers, failpoints and restart. Keep atomic publication and target replacement deterministic. No live account, provider service, or bypass in the released binary.
   - The managed harness accepts the old format-3 CLI through the explicit `AGENT_BUS_4C_BASE_BIN` fixture input. The candidate remains the primary CLI and the pinned format-2 binary remains the secondary CLI. Seed the old suite with the pinned 4b binary, shut it down, then reopen that suite using the candidate. Read the input explicitly at the harness boundary and keep it out of provider and launch-child environments and logs.
2. Implement `hc-switch-disabled` for default and configured off, both pairs and both entry points with exact literals and both command forms. A re-enabled safe target passes local path checks and reaches policy refusal with zero reservations.
3. Implement `hc-switch-refused` for admission-first through the refusal decision and fence release, and disable-first busy then disabled. Verify neither order creates a reservation or pending start receipt. Seed independent live-only and dispatch-only/unresolved blockers. Assert ordered choices, pause alone remains blocking, repeated disable after clearing, both interruption boundaries and preservation of the other suite, threads, rosters and deliveries.
4. Implement `hc-switch-unsafe` for wrong owner, unsafe modes and links, and program and home link replacement after enable. Exercise distinct suite and launch UIDs with safe controls, CLI and raw HTTP, the symbolic role, no path/secret leak and zero use of the rejected target.
5. Implement `hc-status-reopen` with default, on/off, unsafe, unreadable, corrupt, HTTP/CLI parity, disabled counter/log closure, and genuine old-to-candidate and candidate-to-candidate format-3 reopen. Verify earlier terminal seat, receipt and pending delivery are preserved.
6. Implement `hc-hosted-preflight` with a raw authenticated start omitting check-only, safe approved targets for both pairs and checks for zero child and T3 calls. Assert historical and pending receipts replay with no additional check or effects, and fresh/resumed or earlier hosted attempts invoke zero provider effects. Seed hosted reservation/binding; submit valid-looking legacy join, readiness, report and stop evidence and confirm no mutation. Ordinary authenticated hosted rejoin without launch ID returns `state_conflict` with credential, incarnation and lease unchanged. The equivalent terminal rejoin succeeds.

### Subtask T006: Append the freeze and pin the first candidate

**Purpose**: prove exact IDs, detect schema drift and hand off characterization (NFR-002, NFR-003, C-003).

1. Record D68–D70 and the D71 withdrawal in the freeze table, cross-link the contract index and add the six IDs at their exact suite path to `sliceFourVectors` in `internal/contracttest/gates/move_test.go` and extend the Slice 4 pin generator for the amended/new IDs and shared configure, journal, status and refusal schemas. Update the two generated pins via their tests. Keep all 60 existing active IDs and zero gaps or exclusions.
2. Keep the seven parked 4d cases inactive: `ho-case-f`, `ho-guards`, `ho-uncertain`, `ho-retry-same-key`, `ho-reconcile-scope`, `st-i`, `sr-claim-paused`. Keep `lease_not_held`, CR-4C-1, queue/delivery outcome schemas, `wake.queue` and standing visibility capability deferred.
3. Add harness tests proving the managed registration can run on both Linux and macOS with the correct fixture/binary inputs. Keep vector selection explicit, including unchanged D64 coverage. Build the first candidate and capture exact expected red IDs/reasons while other WPs are outstanding, separately from fixture faults. Every existing applicable control must pass; zero harness gaps and zero exclusions are required.

## Exact vector ids

Amend in place: `seat-configure`. Add: `hc-seat-configure-reopen`, `hc-switch-disabled`, `hc-switch-refused`, `hc-switch-unsafe`, `hc-status-reopen`, `hc-hosted-preflight`.

## Definition of Done

- D68–D70 and their source schemas, catalogue, literal delegation, vector index and regenerated pins agree. Closed-object/parity checks and the wake embedded envelope check pass.
- Baseline passes all 60 with no gaps or exclusions. First candidate records expected red IDs and reasons with passing controls, zero gaps/exclusions and a clear path to the 66-case integrated gate.
- Documented ports and managed fixtures can be consumed without contract edits in WP02–WP04.
- Record the measured size and test evidence in the handoff. Per-subtask completion is recorded with `spec-kitty agent tasks mark-status T001 T002 T003 T004 T005 T006 --status done`.

## Acceptance commands

Use locally staged pinned binaries and an unmodified base contract tree. Run with a shell supporting `pipefail`.

```bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
work4c="$(mktemp -d /tmp/agent-bus-4c.XXXXXX)"
bin4c="$work4c/agent-bus"
format2_bin='/absolute/path/to/agent-bus-format2-7e40c52'
base4c_bin='/absolute/path/to/agent-bus-4c-base-8a5cd96'
base4c_contracts='/absolute/path/to/base-source/docs/design/slice-4-contracts'

go run ./internal/buildgate/vectorgate --bin "$base4c_bin" --secondary-bin "$format2_bin" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  "$base4c_contracts" | tee "$work4c/slice4-baseline.txt"
rg -Fx 'passed (60)' "$work4c/slice4-baseline.txt"

go test ./internal/contracttest/gates -run '^TestFreezeRows$' -update-freeze-rows
go test ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins
go test -count=1 ./internal/contract ./internal/contracttest/... ./internal/buildgate/vectorgate
go test -count=1 ./internal/wake -run '^TestToolSchemaDefinitionsMatchContracts$'
for slice in 1 4a 4 5
do
  go run ./cmd/contract-test validate "docs/design/slice-$slice-contracts"
done
test -z "$(gofmt -l .)"
go test -count=1 -v ./internal/buildgate -run '^TestSizeGate$'

go build -o "$bin4c" ./cmd/agent-bus
export AGENT_BUS_4C_BASE_BIN="$base4c_bin"
early_rc=0
go run ./internal/buildgate/vectorgate --bin "$bin4c" --secondary-bin "$format2_bin" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  docs/design/slice-4-contracts | tee "$work4c/slice4-first-candidate.txt" || early_rc=$?
rg -Fx 'harness gaps (0)' "$work4c/slice4-first-candidate.txt"
rg -Fx 'declared OS exclusions (0)' "$work4c/slice4-first-candidate.txt"
printf 'First candidate exit %s\n' "$early_rc"
```

## Size

Plan estimate is 20 net production Go lines (15–30). Report current and candidate measurements from the existing size gate and distinguish harness changes. WP04 owns the size gate file and measures overall growth against about 620 lines (500–755).

## Risks

- Source schema reuse matters because Slice 4 inherits Slice 4a and Slice 1 while Slice 5 inherits Slice 1 directly. Locate a single shared projection in an inherited package.
- Baseline fixtures must come from the pinned old binary; candidate-created stand-ins cannot establish old-format reopen.
- An expected candidate red can describe missing product behavior. A setup error, harness gap or skipped vector is a fixture failure.

## Reviewer Guidance

Trace each freeze row to the exact schema and vector, verify parity and delegation, and inspect both replay-exit fixtures. Check active/parked counts and ownership, especially the shared envelope and pin files. Review the status and refusal goldens for absence of private paths and credentials.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts are on `kitty/mission-slice-4c-hosted-01M8XF22`, consolidating into `feat/slice-4c-hosted` for one PR to `main`. Execution worktrees are allocated per computed lane from `lanes.json`. Use the computed lane; the workflow owns base selection.

Implementation command:

```bash
spec-kitty agent action implement WP01 --agent <name> --mission slice-4c-hosted-01M8XF22
```
