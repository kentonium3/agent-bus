---
work_package_id: WP04
title: Agent-facing delivery and pairing
dependencies:
- WP03
requirement_refs:
- FR-006
- FR-007
- NFR-003
planning_base_branch: feat/slice-4e2b-hosted-live-flip
merge_target_branch: feat/slice-4e2b-hosted-live-flip
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2b-hosted-live-flip. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2b-hosted-live-flip unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2b-hosted-live-flip-01M94920
base_commit: b316e06dd524f5453dec5abd04c1260c5eaf68ae
created_at: '2026-12-06T06:48:49.051662+00:00'
subtasks:
- T015
- T016
- T017
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/hosted_pair.go
- internal/cli/hosted_pair_test.go
- internal/cli/hosted_tty.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/hosted_pair.go
- internal/cli/hosted_pair_test.go
- internal/cli/hosted_tty.go
- cmd/agent-bus/hosted_tty_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: Agent-facing delivery and pairing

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
The hosted agent sees its role instructions before the acknowledgement is recorded, and the shipped `agent-bus hosted pair` pairs the CLI home without echo.

## Subtasks
### T015 — FR-006 (kentonium3/agent-bus#154)
- Today the attach turn carries only the command and handle (`cli/hosted_attach_integration.go:63`). The helper decodes expiry and digest at `:123`, acknowledges at `:149` and returns readiness at `:187`.
- Join already supplies `policy.policy.role.instructions` (`membership/join.go:375`). Deliver that role text **to the agent** (its output stream, using D68's quoted rendering from `internal/wake/confirm.go:23`) **before** acknowledging the same digest.
- Authorized out-of-map: `internal/cli/hosted_attach_integration.go` and its test (WP03-owned), rationale: delivery lives in the attach helper.
- **Owning test:** extend `TestHostedAttachAgentWire`. Delivery is observed before the ACK. Printing after the ACK, or buffering until exit, must fail it.
### T016 — FR-007 `agent-bus hosted pair` (PD-2; P5)
- Promote the bounded reader from `cmd/agent-bus/hosted_tty_test.go:34,56` into `internal/cli/hosted_tty.go`, with **echo disabled** for the code (today it sets `echo echonl`). Keep the bounded read, the restoration and the native flush and wait.
- Exchange over the bound origin and publish through `install/t3_pairing_integration.go:39` (stopped-suite lock, recheck, publish).
- `--model <provider>=<model>` (repeatable) writes the **owner-only** local hosted config. Either value can be re-set later without re-pairing. **There is no `--t3-project`** (P5).
- Register the noun-verb command beside `hosted attach` (`cli/commands.go:131`). The `cmd/agent-bus` wiring is an out-of-map edit of WP03's `dispatch.go`.
### T017 — Tests
- Extend `TestHostedTTY` (`:86,221`). The shipped `hosted pair` under a PTY: echo off, and the planted code, bearer and token path are absent from the PTY, stdout and stderr. Cancellation and restoration are kept. The config file is 0600. Re-setting `--model` works without re-pairing.

## Definition of Done
- [ ] T015–T017; suites and vectorgates green; cli cap by measured delta within the slice ceiling.


## Implementation command

```bash
spec-kitty agent action implement WP04 --agent codex --mission slice-4e2b-hosted-live-flip-01M94920
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2b-hosted-live-flip`. Execution worktrees are allocated per computed lane from `lanes.json`.
