---
work_package_id: WP04
title: 'CLI: resume behind both fences'
dependencies:
- WP03
requirement_refs:
- FR-004
- FR-012
- FR-016
- NFR-002
- C-011
- C-012
planning_base_branch: feat/slice-4e2a2-hosted-closeout
merge_target_branch: feat/slice-4e2a2-hosted-closeout
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a2-hosted-closeout. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a2-hosted-closeout unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a2-hosted-closeout-01M9230X
base_commit: a19215aedda5a876a49751c943f4d4128bc0ba7d
created_at: '2026-12-05T19:14:43.287832+00:00'
subtasks:
- T017
- T018
- T019
- T020
- T021
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/hosted_resume_integration.go
- internal/cli/hosted_resume_integration_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/hosted_resume_integration.go
- internal/cli/hosted_resume_integration_test.go
- internal/cli/hosted_attach_integration.go
- internal/cli/hosted_attach_integration_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: CLI: resume behind both fences

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

- [plan](../plan.md): "FR-004 resume, and FR-016 fences" (all five steps), round 1 (**R1-3, R1-4, R1-5, R1-8, R1-11, R1-12, R1-15**) and round 2 (**R2-1, R2-5**). The amendments win where they differ.
- [spec](../spec.md): Stories 5 and 6, FR-004, FR-016, and amendments **A1–A4** (the paused-work refusal, the kept own-run check, SC-002's new row, the race as a known limit).
- [data-model](../data-model.md): attach-handle states and hosted seat outcomes.
- WP02's controller steps (`hosted_step: claim | arm | abandon`, unarmed `busy`, resume redemption, `predecessor_launch_id`) and WP03's `hostedResumeHook` seam and `hostedEvidence` hook.
- Existing code: `dispatchHostedAttach` and `hostedAttachMain` (`internal/cli/hosted_attach_integration.go`), the create hook (`hosted_create_integration.go`), `readDispatchJournal` (`seat_evidence.go`).

## Standing rules (binding for this WP)

- **Build tag.** Everything here is tagged. In a shipped build, `start --resume` on a hosted seat refuses exactly as today (WP05 pins this).
- **Kent's ruling A-prime, plain (lead relay 2026-12-05 14:18Z).** Resume refuses before dispatch on paused queued work and **never** releases it. There is no flag to override.
- **Arm only after the own-run check passes.** This is the security-relevant step (lead 14:20Z). Without it, the agent could redeem before the check.
- **No reseeding (C-011).** Resume starts only from a seat released to `vacant` (plan PD-1).
- **Bounded waits (NFR-002).** The own-run poll and the attach `busy` retry each have explicit bounds. The attach retry must end before the join deadline, because handle expiry equals the deadline (R1-4).
- **Caps.** cli: raise by the **measured** delta in the same commit, with the number in the commit message. Ceiling for this WP: +120 (on top of WP03's). Out-of-map edit of `internal/buildgate/gates_test.go`, rationale: the cap rule.
- **Hygiene.** `gofmt`. Never print the process environment. Write `kentonium3/agent-bus#N`.

## Objective

A released hosted seat resumes on the same T3 thread under a new launch. Resume refuses before sending anything unless the predecessor's turn is positively terminal and no work is paused or running. After the single resume turn, the CLI confirms the started run is its own before arming the new handle, and otherwise abandons it.

## Subtasks

### T017 — Predecessor lookup and pre-dispatch fence

In `hosted_resume_integration.go`, install `hostedResumeHook` (WP03's seam):
1. **Predecessor.** Read the new reservation's `predecessor_launch_id` (a hint, R1-12). Open `launches/<predecessor>.journal` in **this home**. No journal → `state_conflict` (known limit 3). The journal must hold `hosted_create` and `hosted_turn`, and its seat and environment must match.
2. **Positive closeout evidence** for the predecessor's message (the C-005 rule, a single bounded `Lookup`, zero writes). An empty projection, a projection cut off by bounds, a missing or duplicate match, or an empty run ID refuses with zero turns.
3. **Paused work (A1).** If any queued run has `QueueHeld`, refuse with `state_conflict`, `data.reason = "t3_paused_work"`, `data.paused` = the held runs' `userMessageId`s, and a `next_step` telling the operator to release or cancel them in T3 and then resume. Zero turns.
4. **Any other non-terminal run** (running, or queued and not held) → refuse as uncertain, zero turns.

### T018 — New launch journal, unarmed mint, single dispatch

1. Write the new launch's journal: copy the predecessor's `hosted_create` (no `Launch` call), then send the two-homes claim (`hosted_step: claim`, same rule as WP03 T014).
2. Mint the handle through a1's `seat.report` mint. For a resume launch the controller mints it **unarmed** (WP02).
3. Journal a new `hosted_turn` (fresh `command_id` and `message_id`) **before** dispatch, as a1 does.
4. Dispatch exactly once, with no fresh context. Never re-dispatch to probe (C-006).

### T019 — Own-run check, then arm or abandon

1. Poll `Lookup` within the bound. **Pass** only when a unique run has `userMessageId` equal to the new journaled message ID, a non-empty ID, and status `starting` or `running`.
2. **Pass** → send `hosted_step: arm`. **Fail** (no match, another run started, or the bound ran out) → send `hosted_step: abandon`. The seat becomes `uncertain`, and nothing is delivered by the bus.
3. **On abandon**, send a best-effort `Interrupt` of the resume run by its exact run ID, only when no other queued run exists (R1-8, R1-2). Its outcome is never evidence.
4. A run that has already finished at the first read goes to abandon; the operator then reconciles.
5. **Settle from `seat status` (R1-5).** If arm or abandon returns `state_conflict`, or arm's reply is lost or replayed, read `seat status` and report what it shows. Note: abandon after arm can succeed (R2-1); the honest CLI never sends both.

### T020 — `hosted attach`: resume join, `busy` retry, recovery text

- `hostedAttachMain` joins a resume launch with the home's **retained session bearer** for the gone session.
- On `busy` (unarmed handle), retry with a **fresh retry key per attempt**, inside a bound that ends before the join deadline. Any other refusal stops at once.
- Report success only when `seat status` shows the seat ready, never on the arm reply alone (R1-5).
- **Recovery text.** The a1 attach output (`hosted_attach_integration.go:100`) points to `seat pause --release`. Change it to `agent-bus session stop --seat <seat>`, which is now the release path. `pause --release` stays a hold-lift only.

### T021 — Tests and cap

Tagged tests in `hosted_resume_integration_test.go`, for **both providers**, each refusal paired with its success row on the same fixture:
1. **Clean resume.** Released seat → resume → own run starting → arm → attach → ready. Same thread, no fresh context, new launch and handle. The old launch's proof and binding are refused.
2. **Two successive resumes** with the retained session credential (FR-004). The second's predecessor is the first resume's launch (check R1-15: `rejoin` sets the joined intent's `LaunchID` to the resume launch).
3. **Fence rows, zero turns each:** empty projection; cut-off projection; mismatch; missing journal (and another home); a running run; a queued unheld run; **paused work** (A1: the typed refusal with `data.reason` and `data.paused`).
4. **Not its own run** (SC-002): another run started → abandon → `uncertain`, nothing delivered, best-effort interrupt sent only when no other queued run exists.
5. **Agent ahead of arm** (R1-4): attach before arm gets `busy`, retries, then succeeds after arm.
6. **Abandon vs. arm.** Abandon then arm → `uncertain`; a lost arm reply → settled from `seat status`.
7. **NFR-002.** Blocked double replies return within the bound plus 2 s.

Then measure and raise the cli cap.

## Definition of Done

- [ ] T017–T021 implemented. `go test -tags hostedintegration ./internal/cli/...` passes. `gofmt` clean.
- [ ] Full untagged `./...`, full tagged set and the slice vectorgate pass.
- [ ] Every refusal row has zero unintended T3 writes (double counts).
- [ ] cli cap raised by the measured delta within the ceiling.

## Reviewer guidance (security-relevant)

- Arm is sent only after a passing own-run check. Nothing can redeem the handle before that.
- Paused work is never released, and its refusal names the paused items.
- Resume never re-dispatches and never reseeds seat state.

## Implementation command

```bash
spec-kitty agent action implement WP04 --agent codex --mission slice-4e2a2-hosted-closeout-01M9230X
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a2-hosted-closeout`. Execution worktrees are allocated per computed lane from `lanes.json`.
