---
work_package_id: WP04
title: 4b CLI and closed hosted admission
dependencies:
- WP01
- WP02
- WP03
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- NFR-001
- NFR-002
- NFR-003
- C-001
- C-002
- C-004
- C-005
- C-006
planning_base_branch: feat/slice-4c-hosted
merge_target_branch: feat/slice-4c-hosted
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4c-hosted. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4c-hosted unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4c-hosted-01M8XF22
base_commit: 86bb11817ca2dd332ccb394a20445c614ce4532d
created_at: '2026-12-03T11:19:38.973656+00:00'
subtasks:
- T018
- T019
- T020
- T021
- T022
- T023
- T024
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- .github/workflows/ci.yml
- cmd/agent-bus/dispatch.go
- cmd/agent-bus/dispatch_test.go
- internal/buildgate/gates_test.go
- internal/cli/attempts_test.go
- internal/cli/client.go
- internal/cli/commands.go
- internal/cli/grammar.go
- internal/cli/grammar_test.go
- internal/cli/help.go
- internal/cli/hosted_create.go
- internal/cli/hosted_create_test.go
- internal/cli/launch_child.go
- internal/cli/launch_child_test.go
- internal/cli/recovery.go
- internal/cli/recovery_test.go
- internal/cli/seat.go
- internal/cli/seat_attempt.go
- internal/cli/seat_evidence.go
- internal/cli/seat_evidence_test.go
- internal/cli/seat_start_test.go
- internal/launcher/child.go
- internal/launcher/hosted_preflight.go
- internal/launcher/hosted_preflight_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: 4b CLI and closed hosted admission

**2026-12-03 scope note.** The original title covered trusted preflight and lost-create recovery. **Deferred to seam-flip work (lead ruling 2026-12-03).** The former creation targets are `internal/cli/hosted_create.go`, `internal/cli/hosted_create_test.go`, `internal/launcher/hosted_preflight.go` and `internal/launcher/hosted_preflight_test.go`. The ownership inventory retains these paths for traceability. T020 retains local target metadata validation.

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Read the mission's [specification](../spec.md), [plan](../plan.md), [data model](../data-model.md), [research](../research.md) and [quickstart](../quickstart.md). The binding 08:50Z re-scope governs delivery. WP0's T3 findings at `0775dc450fcf4a6f85cc7db955f3c5b5f7d4f42a` are source evidence. This WP supplies the executed 4b journal reopen.

## Standing rules (binding for this WP)

- **Lean rule.** Working code first, sized for normal use, data loss and security. Extend the existing Go binary, 4b launch-child boundary, attempt/launch locking and format-3 stores. Use existing dependencies and keep the switch idempotent with no switch journal.
- **Stay within the frontmatter's `owned_files`.** In `.github/workflows/ci.yml`, edit only the `vectors-slice4` job. WP01 alone edits the shared Slice 1/4/5 contracts, catalogue, freeze/pin files, wake envelope and shared harness. WP02 owns install and status. WP03 owns API, membership and `internal/core/hosted_launch.go`. Send contract changes to the owning WP.
- **Run gofmt.** Format touched Go files and require empty `gofmt -l .` output before handoff or push.
- **Never print the process environment.** Keep the child environment allowlisted. Keep environment values, bearer, proof, raw target paths and private transport payloads out of output, fixtures and CI logs. Inspect only named variables as needed and report presence only.
- Use isolated suites and offline doubles. Live T3 writes, provider accounts, service changes and the shipping binary's access to test transport are out of scope (C-004). Preserve approved launch UID, owner, bearer and verdict-authority boundaries.
- Use repo-qualified issue references such as `kentonium3/agent-bus#118` in commit text and notes. Never use a bare `#N`.
- Use the lead's review assignments. Codex Sol implements, Codex Astra reviews with a two-round cap and likely/plausible/rare ranking. Final judgment is one Claude Sonnet review if the budget allows, with Astra high as the fallback. Record the relaxed cross-vendor rule in the eventual PR.

## Objective

Wire hosted switch/status and checked admission into the existing binary. Route both configured hosted pairs through controller admission and retain receipt/status reads with all hosted launch effects closed. Run the integrated Linux and macOS gates after WP01–WP03 land.

## Context

**Depends on:** WP01, WP02 and WP03. WP01 specifies D68–D70, the injected port boundaries, exact vector IDs and fixture contract. WP02 supplies the protected reader, scoped projection and suite lock. WP03 supplies the server-owned seat ID, replay-first fenced admission and sole `HostedLaunchAllowed()` policy. Compose those ports at the existing binary boundary using `cmd/agent-bus/dispatch.go`.

FR-001 retains the closed launch policy. Create and recovery move to [seam-flip work](../research.md#seam-flip-work) per the 13:08Z ruling. FR-003 retains the switch/status and off refusals. FR-004 retains admission and local target validation. Both `(hosted,claude_code)` and `(hosted,codex)` are configurable only (C-001, C-002). FR-002 standing visibility is deferred by the binding lead ruling because provider pinning is behind the closed `HostedLaunchAllowed()` policy. Provider dispatch, hosted attach/readiness, closeout and Codex queue/result handling remain deferred. Handover and review-run vectors stay parked in 4d (C-006). Preserve ordinary wake/inbox, terminal launch and existing 4b authority (C-005).

### Subtask T018: Parse the suite switch and consume hosted status

**Purpose**: Expose the approved suite switch and status without changing bootstrap or exposing target details (FR-003, C-002).

**Steps**:

1. In the existing controller configure grammar and local handler wiring, retain bootstrap `--root ROOT --hat H --origin URL --listen HOST:PORT`. Support the provisioned suite form `--root ROOT --hosted-backend on|off` and protected operands `--hosted-program` and `--hosted-home`. Reject mixed bootstrap and hosted options and orphaned path operands. Let the provisioned switch require both paths on first enable and permit a short re-enable against stored paths. Keep help and existing usage behavior aligned.
2. Consume WP02's configure result alternatives and existing `controller status` result. Recognize `data.hosted_backend` as the closed object `{setting,source,health}`: on/off/unknown, default/feature_record, ok/unsafe/unreadable/corrupt. Keep the CLI and HTTP candidate projection identical. Preserve legacy response reads where the existing contract permits them.
3. Update CLI response validation for `disabled` and hosted start refusal handling in line with D69–D70. Do not introduce another refusal translation that changes catalogue literals, exit status or the symbolic role.

**Files**: `internal/cli/commands.go`, `grammar.go`, `grammar_test.go`, `help.go`, `client.go` and `cmd/agent-bus/dispatch*.go`.

**Validation**: Cover bootstrap, enable/disable, bad setting, mixed flags, first-use requirements and stored-path re-enable. Assert that responses have the closed projection and no credentials, paths or capability field. Exercise status and configure CLI against the D69 alternatives.

### Subtask T019: Route hosted seats through guarded 4b paths

**Purpose**: Keep normal start/resume through controller admission, and guard every existing hosted-attempt effect with the one policy (FR-001, FR-003, FR-004, NFR-001, C-001, C-002, C-005).

**Steps**:

1. Decode backend and provider from the saved seat view. Preserve existing seat selection and current eligibility/receipt rules. Route a fresh hosted start or resume to the normal controller request without the terminal `checkStart`, terminal proof creation or probe. Keep the existing request and retry-key discipline. A hosted request intended for real admission must reach the trusted server-side path, even with no terminal proof. Preserve check-only as a hint for non-reserving recovery.
2. Preserve controller outcomes, including historical and pending replay. Off produces `disabled`, refused, exit 2, HTTP 409, retry false, owner `any` and null data with message “The feature is turned off by configuration.” and next-step text “Enable it with the command in `next_step.command`, if the operator agrees.” First-use command is `agent-bus controller configure --root ROOT --hosted-backend on --hosted-program <absolute-t3-program> --hosted-home <absolute-t3-home>`. A configured suite gets `agent-bus controller configure --root ROOT --hosted-backend on`. CLI supplies the known root. Unsafe returns `unsafe_location` with the existing symbolic role. Inconclusive checks and safe enabled policy refusal use `could_not_check` with scoped inspection and no enable command.
3. Apply WP03's `core.HostedLaunchAllowed()` before existing hosted effects, including paths through dispatch, consent/probe, stop and reconciliation. Keep receipt/status reads usable without either terminal fallback or hosted write transport. Preserve terminal/Claude and the terminal/Codex refusal. Keep saved conversation, seat title, and 4b hold, proof and binding semantics on the paths that already support them.

**Files**: `internal/cli/seat.go`, `seat_attempt.go`, `seat_evidence.go`, `recovery.go` and their owned tests.

**Validation**: For both pairs, cover start and resume, safe enabled and off, historic and pending receipts, and a previously recorded hosted attempt. Instrument child/transport/report boundaries. Assert zero terminal preflight, provider dispatch, terminal probe/stop or hosted attach/queue effects for the guarded cases. Keep `start-attempt` and `accept-resume-capacity-and-title` green.

### Subtask T020: Check local target metadata before closed-policy refusal

Wire the protected feature read and shared fence, the unfiltered membership snapshot, and local target checks at the binary boundary. Use the suite owner for the record and the approved launch UID for program and home metadata. Preserve symbolic `unsafe_location` redaction. Safe enabled admission reaches the closed policy with zero child or T3 calls. Verify through `hc-switch-unsafe` and `hc-hosted-preflight`.

### Subtasks T021, T022 and T023: Hosted create and recovery deferred

**Deferred to seam-flip work (lead ruling 2026-12-03).** This includes the WebSocket client, `launchThread` and projection decoding, caller-keyed journal writes, lost-create recovery and its retry hook and restart tests under the 13:08Z ruling. The 14:04Z ruling also moves the D71 journal field. See [Seam-flip work](../research.md#seam-flip-work).

### Subtask T024: Run integrated gates and pin Slice 4 CI evidence

**Purpose**: Prove the full cut after WP01–WP03 and enforce the existing Go and vector gates (NFR-002, NFR-003, C-006).

**Steps**:

1. Use the `vectors-slice4` job's Linux and macOS matrix and existing D64 step coverage, exact active/parked gate and artifact logs. Build and supply the genuine pinned 4b format-3 baseline inputs from `8a5cd96c` using the WP01 harness contract, so old-to-candidate is distinct from candidate-to-candidate. Keep the pinned format-2 input and existing offline fixture isolation.
2. Require all 66 expected Slice 4 IDs, zero gaps and zero declared OS exclusions. Preserve the 60 baseline IDs, with `seat-configure` amended and repinned by WP01. Preserve the seven parked IDs and all existing D64 `seat-http-pipeline` step assertions. Retain existing Slice 1 attach, Slice 4a wake/inbox and native tmux stub-provider regressions. Only change the Slice 4 vector job.
3. Measure all touched Go components before updating ceilings, again at final acceptance, and record component line counts and total delta. Update touched ceilings only where measurement and the plan justify recalibration. Use existing imports, module links and test gates. Report regressions or unexecuted checks with their evidence.
4. Verify the FR-002 deferral boundary. While `HostedLaunchAllowed()` is closed, assert zero standing-thread pin and visibility writes. Check that CLI and HTTP status remain readable and that `data.hosted_backend` has exactly the three D69 keys `setting`, `source` and `health`.

**Files**: `.github/workflows/ci.yml` (only `vectors-slice4`), `internal/buildgate/gates_test.go`.

**Validation**: Both CI legs, all four contract packages, contract gates, size/import/link gates, Go suite and existing terminal smoke where CI supplies tmux. Verify old/candidate seat, receipt, inbox and journal data round trips.

## Exact vector ids

WP04's targeted run covers `hc-hosted-preflight`, `start-attempt` and `accept-resume-capacity-and-title`.

Require `seat-configure` and the six added IDs in the integrated run: `hc-seat-configure-reopen`, `hc-switch-disabled`, `hc-switch-refused`, `hc-switch-unsafe`, `hc-status-reopen`, `hc-hosted-preflight`. Keep `ho-case-f`, `ho-guards`, `ho-uncertain`, `ho-retry-same-key`, `ho-reconcile-scope`, `st-i` and `sr-claim-paused` parked.

## Definition of Done

- The normal binary parses provisioned switch options and preserves bootstrap. It reports exact hosted status and refusal behavior and produces zero hosted launch effects on public start/resume or existing attempt paths.
- Local target checks use the approved launch UID. Safe controls reach the closed policy. Unsafe targets are refused before use with symbolic roles.
- Retained receipts replay with no launch effects. The journal schema retains both original D63 forms.
- Both Linux and macOS prove the 66 Slice 4 IDs, zero gaps/exclusions, D64 evidence and the specified regressions. Go gates pass with measured lines and existing dependency boundaries.
- Record the completed and deferred subtasks through the workflow's subtask status command and submit the WP for independent review.

## Acceptance commands

Run these commands from the repository root using the cached toolchain and local binaries for the pinned baseline inputs. Supply the genuine `8a5cd96c` binary and its contracts to the format-3 fixture via WP01's harness seam as described in the quickstart and WP01 contract. The format-2 input must come from `7e40c52`.

```bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
work4c="$(mktemp -d /tmp/agent-bus-4c.XXXXXX)"
bin4c="$work4c/agent-bus"
format2_bin='/absolute/path/to/agent-bus-format2-7e40c52'
base4c_bin='/absolute/path/to/agent-bus-4c-base-8a5cd96'
export AGENT_BUS_4C_BASE_BIN="$base4c_bin"
test -x "$format2_bin"
test -x "$base4c_bin"
test -z "$(gofmt -l .)"
go build -o "$bin4c" ./cmd/agent-bus
run4c() {
  go run ./cmd/contract-test run --cli "$bin4c" --secondary-bin "$format2_bin" \
    --only "$1" docs/design/slice-4-contracts
}
run4c 'hc-hosted-preflight,start-attempt,accept-resume-capacity-and-title'
go test -count=1 ./internal/launcher ./internal/cli

go build -o "$bin4c" ./cmd/agent-bus
for slice in 1 4a 4 5
do
  go run ./cmd/contract-test validate "docs/design/slice-$slice-contracts"
done
go test -count=1 ./internal/contracttest/gates
go test -count=1 -v -run '^(TestSizeGate|TestImportGraph|TestLinkedModules|TestEmbeddedContractImports)$' ./internal/buildgate
go test -count=1 ./...

go run ./internal/buildgate/vectorgate --bin "$bin4c" --secondary-bin "$format2_bin" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  docs/design/slice-4-contracts | tee "$work4c/slice4-final.txt"
rg -Fx 'passed (66)' "$work4c/slice4-final.txt"
for id in seat-configure hc-seat-configure-reopen hc-switch-disabled hc-switch-refused \
  hc-switch-unsafe hc-status-reopen hc-hosted-preflight
do
  rg -F "  $id (" "$work4c/slice4-final.txt"
done
for step in {25..40}
do
  rg -Fx "step seat-http-pipeline /vectors/0/steps/$step passed" "$work4c/slice4-final.txt"
done

go run ./internal/buildgate/vectorgate --bin "$bin4c" --secondary-bin "$format2_bin" \
  --select all-ci --require-zero-gaps docs/design/slice-4a-contracts
go run ./cmd/contract-test run --cli "$bin4c" --secondary-bin "$format2_bin" \
  --only 'attach-wake-hint,attach-restart,attach-restart-expired,attach-wrong-nonce,attach-channel-unconfirmed,st-c1,work-reconcile-destination' \
  docs/design/slice-1-contracts
```

Where CI supplies tmux, use the existing stub provider and require a real pass:

```bash
go test -count=1 -timeout=1m -v -run '^TestNativeTerminalSmoke$' ./internal/cli | tee "$work4c/tmux.txt"
rg '^--- PASS: TestNativeTerminalSmoke \(' "$work4c/tmux.txt"
```

## Size

Plan estimate is 235 net production Go lines (195–285) for this package and 620 (500–755) for Slice 4c. Measure with `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` before changing touched ceilings and again at integrated acceptance. Report exact per-component lines and total.

## Risks

- **Terminal fallthrough.** A hosted attempt that reaches 4b terminal setup, probe or stop can cause an effect despite refusing fresh hosted start.
- **Fixture false positives.** Use genuine old data and per-leg harness evidence to verify reopen.

## Reviewer Guidance

- Inspect binary wiring and hosted attempt effect boundaries. Confirm the closed policy refuses before a child invocation or T3 call.
- Compare CI vectors, D64 steps, parked IDs, old/candidate inputs and size metrics with the plan and quickstart. Ensure all shared contracts and harness registrations remain with WP01.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on `kitty/mission-slice-4c-hosted-01M8XF22` and consolidate into `feat/slice-4c-hosted`, which lands on `main` by PR. Execution worktrees are allocated per computed lane from `lanes.json`. Use the allocated worktree and follow the workflow's branch strategy.

Implementation command:

```bash
spec-kitty agent action implement WP04 --agent <name> --mission slice-4c-hosted-01M8XF22
```
