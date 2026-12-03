---
work_package_id: WP03
title: Fenced admission and launch policy
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-003
- FR-004
- NFR-001
- NFR-003
- C-001
- C-002
- C-004
- C-005
planning_base_branch: feat/slice-4c-hosted
merge_target_branch: feat/slice-4c-hosted
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4c-hosted. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4c-hosted unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4c-hosted-01M8XF22
base_commit: 963efc975f66850e7e49c6b45dd7b582544dd4f9
created_at: '2026-12-03T10:37:43.106255+00:00'
subtasks:
- T012
- T013
- T014
- T015
- T016
- T017
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/api/hosted_admission_test.go
- internal/core/hosted_launch.go
- internal/membership/hosted_launch_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/api/api.go
- internal/api/hosted_admission_test.go
- internal/api/logops_test.go
- internal/api/longpoll.go
- internal/api/observe.go
- internal/api/op/op.go
- internal/api/pipeline.go
- internal/api/run.go
- internal/api/wire.go
- internal/core/hosted_launch.go
- internal/membership/acknowledge.go
- internal/membership/api.go
- internal/membership/hosted_launch_test.go
- internal/membership/join.go
- internal/membership/seat_evidence.go
- internal/membership/seat_join.go
- internal/membership/seat_start.go
- internal/membership/seats.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: Fenced admission and launch policy

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Read `spec.md`, `plan.md`, `data-model.md`, `research.md` and `quickstart.md` under `kitty-specs/slice-4c-hosted-01M8XF22/`. The binding 08:50Z re-scope governs the retained scope. Use D68–D70 and the admission and snapshot port contracts delivered by WP01.

## Standing rules (binding for this WP)

- **Lean rule** — working code first, sized for normal use, data loss and security. Extend the existing 4b paths and use existing modules and package boundaries. Keep format 3 and the 4a inbox and wake paths.
- Use a cached local Go toolchain with `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. Use offline doubles, temporary suites and synthetic values. Leave live T3, provider accounts and service configuration alone.
- Never print the process environment in commands, tests or logs. Avoid `env`, `printenv`, bare `set`, `export -p`, full `go env` and dumps of `os.Environ()`.
- Format touched Go files with `gofmt` and require empty `gofmt -l .` output. Cite issues as `kentonium3/agent-bus#N` in commit text and notes. Keep credentials and private paths out of fixtures, logs and output.
- Work within the literal `owned_files` above. WP01 owns contract sources, embedded wake schema, shared vector fixtures and pins. WP02 owns `internal/install/` and `internal/status/`. WP04 owns CLI, trusted child and binary composition, size-gate configuration and Slice 4 CI. Route a needed contract change to WP01, the owning WP.
- Report measured net production Go lines for touched components and the total. Review follows the 08:06Z assignments, with Codex sol implementing, Codex astra reviewing and a two-round cap. Record per-subtask evidence through `mark-status`.

## Objective

Allow the two planned hosted seat configurations and route eligible hosted start and resume through the controller's trusted admission path. Preserve existing 4b read and retry behavior, and protect both fresh reservation writes and legacy launch mutations behind the one closed policy.

## Context

- **WP01 is the dependency.** Implement the consuming Go seams from its port contract and prove fenced refusal with doubles. WP02 supplies the protected feature read and suite fence. WP04 wires local target checks at the binary boundary and owns integrated acceptance.
- `seat.start` uses the operator-scoped HTTP pipeline and 4b keyed receipts. Request-time auth, receipt replay, hold, occupancy, policy, workspace, capacity and continuity come from the current path. The start proof digest and check-only header are request inputs with no authority over local target validation.
- `core.HostedLaunchAllowed()` is the sole decision for effectful hosted launch paths. A feature value of on permits local program and home metadata checks before refusal. This mission keeps dispatch, attach/readiness activation, managed stop, resume closeout, visibility and queueing deferred.

### Subtask T012: Configure and project the supported seat pairs

**Purpose** — stage the two hosted pairs through 4b's configure operation and fix the workspace-approval command (FR-004, C-001, C-005).

**Steps**

1. Update `configureSeat` in `internal/membership/seats.go` to admit `(hosted,claude_code)` and `(hosted,codex)` alongside `(terminal,claude_code)`. Keep terminal/Codex's existing `unsupported` result, and keep the rest of the body, removal, idempotency and conflict checks. Pair configuration is allowed whether the feature setting is on or off.
2. Keep persisted configuration projected as saved. Remove the terminal-only filtering from the seat menu while preserving existing scope selection, sort and retired-seat rules. Reuse `seatMenu` and `scanSeats` to make a coherent unfiltered snapshot available to the switch through composition. The snapshot must expose the information needed to identify live hosted sessions, outstanding dispatches and unresolved hosted reservations, independent of project and role filters. Propagate snapshot failure to the consumer.
3. In `startSeat`, render the workspace-approval command from the record, including its backend and provider. Preserve existing safe command rendering, required operator approval and the return before local target validation. Running the returned command with an approved workspace must keep the rest of the seat configuration unchanged.

**Files** — `internal/membership/seats.go`, `internal/membership/seat_start.go` and owned tests.

**Validation** — configure and project each hosted pair and the existing terminal/Claude pair. Assert terminal/Codex is still refused. Exercise the actual returned workspace-approval command for each hosted pair in `hc-seat-configure-reopen`. Confirm the approved workspace and original pair survive strict reopen. Test an unfiltered snapshot with hosted seats across scopes and independent live and unresolved blockers.

### Subtask T013: Keep authorization and receipt replay ahead of local target checks

**Purpose** — restrict local target checks to eligible hosted requests carrying normal authenticated 4b start intent (FR-003, FR-004, C-004, C-005).

**Steps**

1. Reuse the existing `/v1/seat/start` path, bearer checks, strict request decoder, `Idempotency-Key` validation, `seatStartScope`, retry digest and `replaySeatResult`. Before requesting hosted work, replay authenticated historical and own pending receipts and preserve retry-key-reuse and other existing outcomes. Preserve receipt projection and replay warnings.
2. Keep hold, occupied-seat checks, role lookup, workspace approval, scoped capacity, and saved-conversation resume continuity in membership. Check-only stays non-reserving and cannot supply trusted local target evidence. Ordinary terminal operations use their existing flow.
3. For a fresh eligible non-check-only hosted request, have membership return a server-owned candidate for local target validation. Bind it to the saved seat, workspace, machine, provider, launch account and requested mode. End the eligibility transaction before acquiring the fence. At this point there is no new launch ID, reservation, deadline or pending start receipt.
4. Keep the candidate and result within the HTTP request. Never decode either from the request body or headers, pass a live transaction across the boundary, or treat a caller-supplied identity, probe or proof digest as trusted prerequisite evidence.

**Files** — `internal/membership/seat_start.go`, `internal/membership/api.go`, `internal/api/pipeline.go`, `internal/api/longpoll.go`, and `internal/api/op/op.go` only if needed for the request-local handoff.

**Validation** — test valid historical and pending replay, reused key with a changed body, unauthenticated and forbidden requests, check-only, held and occupied seats, missing workspace, exhausted capacity and invalid continuity. Use counters to show replay and ineligible requests make zero prerequisite or provider calls and allocate no fresh reservation.

### Subtask T014: Hold the suite fence through closed-policy refusal

**Purpose** — serialize admission with disable and check the protected feature and local target metadata before refusal (FR-003, FR-004, NFR-001, C-002, C-004).

**Steps**

1. Use the consumer-owned port at the API boundary to acquire WP02's non-waiting shared suite lock and read the protected record before local target validation. Lock contention uses existing `busy` with its retry header. Missing or explicit off returns `disabled` before checking a launch target.
2. Match D70's exact off contract: HTTP 409, refused, CLI exit 2, retry false, owner `any`, null data. Use the message “The feature is turned off by configuration.” and next-step literal “Enable it with the command in `next_step.command`, if the operator agrees.” The first-use command is `agent-bus controller configure --root ROOT --hosted-backend on --hosted-program <absolute-t3-program> --hosted-home <absolute-t3-home>`. For a configured suite omit both path operands. Use a root placeholder over HTTP and let the CLI render the known root as specified by the contract.
3. Unsafe record or target returns `unsafe_location` (HTTP 500) with only an existing symbolic role and zero calls through the rejected target. Unreadable, corrupt or inconclusive state returns `could_not_check` with scoped inspection guidance. After a safe enabled read, check the configured executable and home metadata, including trusted ancestry and ownership under the approved launch UID. Keep the checked target request-local.
4. With a safe enabled record and valid local metadata, consult `core.HostedLaunchAllowed()` while holding the shared fence. Return `could_not_check` (HTTP 503) with scoped controller-status guidance and no enable command. Refuse before any child or T3 call, ID allocation, reservation, deadline or pending start receipt. Release the fence on all refusal, error and cancellation paths.
**Deferred to seam-flip work (lead ruling 2026-12-03).** Child T3 preflight covered the paired endpoint, environment identity, workspace, provider instance/model and login under the launch UID, with the suite bearer and record kept from the child. The second admission transaction covered rechecking authorization, retry state, eligibility and the saved seat, provider, workspace, machine and mode. Target revalidation before use and fence lifetime through commit or rollback move with that transaction. Preserve ordinary raced-receipt and occupancy outcomes and fail closed on a changed candidate. See [Seam-flip work](../research.md#seam-flip-work).

**Files** — `internal/api/pipeline.go`, `internal/api/longpoll.go`, `internal/api/api.go`, `internal/membership/seat_start.go`, and the owned API tests.

**Validation** — test both modes of both hosted pairs against off, unsafe, unreadable/corrupt, indeterminate and safe local metadata doubles. Exercise raw authenticated HTTP without check-only. Assert that safe enabled admission reaches refusal with zero child or T3 calls and creates no reservation or pending start receipt. Verify fence release after the refusal and on error or cancellation.

### Subtask T015: Close legacy hosted-launch mutation paths

**Purpose** — make the shared policy authoritative on seeded and existing hosted state (FR-001, NFR-001, C-002, C-005).

**Steps**

1. Define `core.HostedLaunchAllowed()` in `internal/core/hosted_launch.go`. Return false for both hosted providers without an override. Expose the same decision to WP04 so the CLI can guard a recorded hosted attempt before terminal launch, probe or stop effects.
2. Apply the policy in membership before the legacy launch join can create or bind a hosted intent, before acknowledgement can approve/bind it, and before launch-channel confirmation or readiness can mutate a hosted launch. Keep checks for credential, proof, launch ID, session, conversation and nonce. Use `state_conflict` on closed launch paths that carry that refusal. Keep the inherited observation report's no-effect readiness verdict and guard readiness settlement itself.
3. In ordinary authenticated `rejoin`, resolve the retained seat through the existing session binding even if the body has no launch ID. Refuse a retained hosted launch with `state_conflict` before any intent or readiness change, credential replacement, incarnation update or lease restart. Preserve the terminal path and receipt replay.
4. Guard `seat.report` and `session.stop` before recording 4b evidence or changing a hosted reservation. Matching legacy evidence cannot settle a receipt, confirm dispatch/readiness or release a hosted seat. Preserve status, pause, reads and normal authenticated terminal/inbox activity.

**Files** — `internal/core/hosted_launch.go`, `internal/membership/join.go`, `internal/membership/seat_join.go`, `internal/membership/acknowledge.go`, `internal/membership/seat_evidence.go` and owned tests.

**Validation** — submit valid-looking proof and evidence for a seeded hosted reservation. Check that intent, binding, nonce, dispatch, hold epoch and pending receipt remain intact. Exercise ordinary authenticated continuity with no launch ID for a retained hosted seat and read back credential, incarnation, lease and challenge. Run the same terminal continuity as a success control.

### Subtask T016: Wire consumer ports and the disabled log code

**Purpose** — give the binary the narrow composition hooks it needs and keep logs in schema parity (FR-003, FR-004, NFR-003, C-004).

**Steps**

1. Thread the injection for the suite read, shared fence and trusted checker through the existing API entry and wire paths. Supply WP02's status dependency through composition. Membership remains the source of typed seat facts. Keep feature-record IO and status projection with WP02 and local target checks and binary setup with WP04.
2. In `internal/api/observe.go`, register `disabled` in the runtime log code allowlist so authenticated HTTP refusals are logged using an existing operation and rule vocabulary. Keep the status counters in WP02. Keep status and log schema changes with WP01.
3. Use the existing log harness in `internal/api/logops_test.go` to assert `disabled` is emitted as a real code and private target details are absent.

**Files** — `internal/api/api.go`, `internal/api/run.go`, `internal/api/wire.go`, `internal/api/observe.go`, `internal/api/logops_test.go`.

**Validation** — construct the HTTP handler with offline ports, exercise a disabled request and check a schema-valid log line. Exercise absent or failing injected prerequisites to demonstrate that no reservation write can proceed.

### Subtask T017: Verify the admission and protected-state regressions

**Purpose** — establish proof of safe refusals and existing 4b behavior before integrated acceptance (FR-001, FR-003, FR-004, NFR-001, NFR-003, C-005).

**Steps**

1. In `internal/api/hosted_admission_test.go`, exercise raw HTTP and persisted state with deterministic offline fence and local metadata doubles. Assert zero child and T3 calls and zero fresh reservations or pending start receipts. Verify admission-first holds the fence through refusal and releases it afterward. Verify disable-first returns `busy` and then `disabled` on retry.
2. In `internal/membership/hosted_launch_test.go`, exercise the saved pair, menu snapshot, workspace approval, legacy hosted effects, ordinary continuity without launch ID, and terminal controls. Seed hosted records through fixtures rather than opening the closed policy. Assert stored state before and after each refusal.
3. Hand off `hc-hosted-preflight` and `hc-seat-configure-reopen` to WP04 T024 for integrated verification, including reopen of the original terminal seat and receipt before adding candidate hosted records. Keep existing `seat-configure`, `seat-http-pipeline` and `seat-report-guards` expectations apart from the approved pair amendment.

**Files** — `internal/api/hosted_admission_test.go` and `internal/membership/hosted_launch_test.go`. WP01 owns the shared harness and vector files.

**Validation** — run the owned API and membership tests before handoff. Record their results and the exact vector IDs that WP04 T024 runs on Linux and macOS.

## Exact vector ids

WP03 targeted IDs: `seat-configure`, `hc-seat-configure-reopen`, `hc-hosted-preflight`, `seat-http-pipeline` and `seat-report-guards`. WP01 owns their shared fixture files and pins. WP02's `hc-switch-disabled`, `hc-switch-refused` and `hc-switch-unsafe` cover the integrated fence and refusal behavior from the switch side.

## Definition of Done

- Configuration and status project the exact supported pairs. The approval command safely round-trips each saved pair and workspace.
- A fresh eligible hosted request validates local target metadata under the shared fence and refuses before any child or T3 call or reservation allocation.
- Historical and pending replay, terminal behavior and ordinary inbox processing retain their 4b/4a paths. Seeded hosted launch mutations and ordinary continuity without a launch ID remain blocked with their established refusal formats.
- Existing HTTP refusal envelopes and counters/logs match the WP01 contracts and have no private target details.
- Owned API and membership tests and applicable import and module gates pass. WP04 T024 owns integrated vector passes. Report measured production line counts and component deltas at handoff. WP04 owns ceiling recalibration and the passing size gate. Per-subtask completion is recorded with `spec-kitty agent tasks mark-status T012 T013 T014 T015 T016 T017 --status done`.

## Acceptance commands

Run from the repository root. The targeted vector command is a reference for WP04 T024 and needs the integrated candidate and the pinned format-2 and format-3 binaries from quickstart. Use the size test to measure against current ceilings. Record its exit status, per-component counts and deltas. Ceiling overages are allowed at handoff if measurement completes. Investigate any other measurement failure.

```sh
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
gofmt -l .
go test -count=1 ./internal/api ./internal/membership
go test -count=1 -v -run '^(TestImportGraph|TestLinkedModules|TestEmbeddedContractImports)$' ./internal/buildgate
size_rc=0
go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate || size_rc=$?
printf 'Size measurement exit %s\n' "$size_rc"
```

```sh
work4c="$(mktemp -d /tmp/agent-bus-4c.XXXXXX)"
bin4c="$work4c/agent-bus"
format2_bin='/absolute/path/to/agent-bus-format2-7e40c52'
export AGENT_BUS_4C_BASE_BIN='/absolute/path/to/agent-bus-4c-base-8a5cd96'
go build -o "$bin4c" ./cmd/agent-bus
go run ./cmd/contract-test run --cli "$bin4c" --secondary-bin "$format2_bin" \
  --only 'seat-configure,hc-seat-configure-reopen,hc-hosted-preflight,seat-http-pipeline,seat-report-guards' \
  docs/design/slice-4-contracts
```

## Size

Expected net production Go is 175 lines (140–215). Measure with `internal/buildgate/gates_test.go` before any ceiling recalibration. Report the touched component counts and their net change against the plan. WP04 owns any gate edits. Preserve existing import and linked-module gates.

## Risks

- An early fence release can let disable publish before admission decides. Verify the shared fence stays held through the refusal and is released afterward.
- Applying the feature decision before authenticated replay can break old receipts. Verify a refused suite still permits legitimate historical replay and its existing pending result.
- A caller can send plausible 4b evidence or omit the launch ID. Test against complete seeded state and read back both seat and session records to catch effects that an HTTP code alone misses.

## Reviewer Guidance

- Inspect the check order from operator auth and receipt lookup through lock acquisition, local target validation and the sole policy check. Walk cancellation and both fence race orders.
- Follow each seedable legacy call through membership and verify it cannot mutate a hosted launch while the policy is closed. Include ordinary authenticated continuity and a terminal success control.
- Confirm this WP stays within `owned_files` and preserves the existing contract and storage owners. Review measured size and the D69 runtime logger allowlist against WP01's schema.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-4c-hosted-01M8XF22`. They consolidate into `feat/slice-4c-hosted`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Never choose a base branch by hand or rebase a lane. If asked to rebase, merge the mission branch into the lane.

Implementation command:

```bash
spec-kitty agent action implement WP03 --agent <name> --mission slice-4c-hosted-01M8XF22
```
