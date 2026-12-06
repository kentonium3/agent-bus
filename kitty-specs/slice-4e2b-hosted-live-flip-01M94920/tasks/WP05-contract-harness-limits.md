---
work_package_id: WP05
title: Contract, shipped scans, live-harness phases and known limits
dependencies:
- WP04
requirement_refs:
- FR-008
- FR-011
- FR-012
- NFR-001
- NFR-002
- NFR-003
- NFR-005
- SC-001
- SC-003
- SC-004
- SC-005
planning_base_branch: feat/slice-4e2b-hosted-live-flip
merge_target_branch: feat/slice-4e2b-hosted-live-flip
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2b-hosted-live-flip. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2b-hosted-live-flip unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2b-hosted-live-flip-01M94920
base_commit: e2a6b4976bec8e405f3bf7e85d614d824015c165
created_at: '2026-12-06T08:38:13.559605+00:00'
subtasks:
- T018
- T019
- T020
- T021
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-4-contracts/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-4-contracts/vectors/hosted.json
- docs/design/slice-4-contracts/contract-tests.md
- docs/design/slice-4-contracts/README.md
- internal/contracttest/run/hosted.go
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/cli/hosted_shipped_refusal_integration_test.go
- cmd/agent-bus/hosted_live_test.go
- cmd/agent-bus/hosted_live_guard_test.go
- cmd/agent-bus/hosted_create_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP05: Contract, shipped scans, live-harness phases and known limits

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Read first
- [plan](../plan.md): the Decisions table, the lead's PD rulings (23:47Z), the **post-plan review amendments (round 1)** with the P5 ruling, the test-budget table and the sizing table. Amendments win where they differ from earlier text.
- [research](../research.md): the grounding with file:line anchors at `81da9c7`.
- [spec](../spec.md) and [data-model](../data-model.md).

## Standing rules (binding)
- Run no Spec Kitty command yourself. The driver commits, moves the task and pushes.
- Offline only; no live T3 or provider call (the live run is a separate, gated step).
- Shipped (untagged) admission stays **closed** in every WP before WP06. Tests and the live harness exercise the open path through the `hostedintegration` tag.
- Caps: raise a budget in `internal/buildgate/gates_test.go` only by the **measured** delta, in the same commit, with the number in the budget comment. This is an out-of-map edit of WP01's file, rationale: the cap rule. Do not compress code to fit.
- Every test names the risk it guards: one owning test per behaviour, reusing the a2 lifecycle fixture and the 4e.1 harness.
- Secrets: synthetic only. No proof, handle, bearer or pairing code in output, logs, errors or stored results.
- Hygiene: `gofmt`, `go run ./cmd/hygiene`. Refer to findings as `R<n>-<k>`, P-numbers or IDs, never a bare `#N`; issues as `kentonium3/agent-bus#N`.
- Verification: the full untagged `./...`, the full tagged `./...`, the slice vectorgates.

## Objective
Finish all pre-live work: vectors, shipped-build scans, the live-harness phases worker B's runbook needs, and the known-limit reconciliation draft. This WP ends the pre-live work. The driver then stops for Kent's live-run go.

## Subtasks
### T018 — Vectors (PD-3: 80)
- Add `hc-hosted-create-open-control` (tagged or open path). Supersede, do not add, the enabled tails of `hc-switch-disabled`, `hc-switch-refused`, `hc-switch-unsafe` and the `hc-hosted-preflight` provider/mode matrix. Keep the off/unsafe refusals, historical replay and zero effects for closed providers.
- Update the runner allowlists (`internal/contracttest/run/hosted.go:206`), `frozen-vector-ids.txt`, pins, and the CI count and ID list (`ci.yml:394`, out-of-map in WP02's file) to **80**.
- Run the count check: grep for hard-coded counts.
### T019 — NFR-003 shipped scans
- Extend `TestHostedShippedRefusesAfterBootstrap` and the scan channels. On the shipped build, with planted pairing code, bearers, attach handle and proof, zero occurrences appear in every captured stream, and each scan's planted control is detected. Retarget the remaining closed controls (shipped admission is still closed here).
### T020 — Live-harness phases (record only; offline-tested)
- `cmd/agent-bus/hosted_live_test.go` Phase D records the FR-011 probe answers: does attach prompt under `untrusted`; the bus-call outcome under `readOnly`; whether a prefix allow suppresses the prompt (or why D3 was inapplicable).
- Recording rows for O1–O5, NFR-001 turn counts, the NFR-002 maximum own-run latency and the NFR-005 restart trial, per worker B's runbook (`live-run-draft.md` is B's; read it through the driver).
- Offline tests cover the harness logic only. **No live call in this WP.**
### T020a — Live-harness realignment to the plan (lead ruling 2026-12-06 07:53Z)
- **Phase A** uses the shipped `agent-bus hosted pair`: no `t3 pair` step, and the code is typed only at its no-echo prompt.
- **Project selection is workspace-resolved** (P5): remove the T3 project-ID prompt (`cmd/agent-bus/hosted_live_test.go` around :81). No T3 project ID is typed.
- Point the older `TestHostedTTY` rows and every other prompt at the shipped `cli.ReadHostedTTY`, so the shipped reader gets owning tests for EOF, SIGTERM, over-length and non-TTY. Then delete the old test reader `readHostedTTY`, `hostedFlushInput` and `hostedWaitReadable` (about −60 test lines).
- Offline tests only; no live call.

### T021 — Docs
- `contract-tests.md`: a dated "Slice 4e.2b known-limit reconciliation" draft. Each a1 and a2 known limit the flip affects is restated or retired, per `research.md`'s disposition list. a1 KL10 is retired citing WP03's PD-8 test. a1 KL14 is already retired by F1. The final per-provider dispositions are completed in WP06 and WP07.
- `README.md`: D78 and D79 summary; mark the 4e.2b obligations J1, J2 and the predecessor writer as met by WP01–WP03.
- FR-008: record that it is met by a2's `TestHostedResumeRetryAfterClearingPausedWork` (`queueHeld` fixture), and add no test.

## Definition of Done
- [ ] T018–T021 and T020a; slice-4 vectorgate **81** passed (80 + `hc-hosted-create-open-control`; WP03 added `hc-hosted-re-pair-required`), 0 gaps; suites green; shipped admission still closed.
- [ ] The live harness pairs through the shipped `hosted pair` (no `t3 pair`, no typed T3 project ID); the old test reader is deleted (lead ruling 07:53Z).
- [ ] Known-limit lines V5 (non-TTY stdin refused but reports `interrupted`), V6 (Ctrl-Z at the prompt suspends with echo off until `fg`), V7 (the `--model` slug is validated at create, not at pair), X5 and Z6, each dated.


## Implementation command

```bash
spec-kitty agent action implement WP05 --agent codex --mission slice-4e2b-hosted-live-flip-01M94920
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2b-hosted-live-flip`. Execution worktrees are allocated per computed lane from `lanes.json`.
