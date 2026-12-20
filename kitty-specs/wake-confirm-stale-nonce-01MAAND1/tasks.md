# Tasks: Stale wake confirmations no longer loop

**Mission**: wake-confirm-stale-nonce-01MAAND1
**Planning/base branch**: feat/wake-confirm-stale-nonce
**Merge target**: feat/wake-confirm-stale-nonce, then a PR into main
**Scope**: FR-001 to FR-009, NFR-001 to NFR-003, C-001 to C-004, SC-001 to SC-003. Out of scope: stale-answer reporting from `attach --channel-nonce` (follow-up agent-bus#234).

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Amend surfaces.md wake step 3, append freeze.md D93, regenerate the freeze-row pin | WP01 | |
| T002 | Add a bounded "no further message" helper to the wake test harness | WP01 | |
| T003 | Extend TestWrongNonce to own the backlog case (red against the old rule) | WP01 | |
| T004 | Add the confirmed-stays-confirmed test (red against the old rule) | WP01 | |
| T005 | Rewrite TestLiveWorkersWhileReadIsHeld and TestLaunchReadinessKeepsChallengePrivate to the new rule | WP01 | |
| T006 | Drop the `found` term from live()'s re-prompt condition (green) | WP01 | |
| T007 | Verify: gofmt, wake package, freeze gate, full untagged suite; record red and green evidence | WP01 | |
| T008 | Add the newest-prompt-only paragraph to the Claude skill | WP02 | [P] |
| T009 | Assert the rendered Claude skill contains the rule; update any golden or digest pin | WP02 | [P] |
| T010 | Verify: skill parse test, install tests, gofmt | WP02 | |

## WP01 — Listener discards non-matching answers, with the contract amendment (IC-01, IC-02)

- **Goal**: a non-matching answer is discarded before and after confirmation; fresh prompts only at start and on launch-bound expiry; the frozen text and D93 match.
- **Priority**: P1.
- **Independent test**: `go test ./internal/wake/ -count=1 -timeout 300s` passes; the backlog and confirmed-stays-confirmed tests fail within their bounded windows when the `found` term is restored; `TestFreezeRows` passes with the D93 pin.
- **Prompt**: [tasks/WP01-listener-discards-stale-answers.md](tasks/WP01-listener-discards-stale-answers.md)
- **Dependencies**: none.

T001 Contract amendment and D93 (WP01)
T002 Bounded quiet helper (WP01)
T003 Backlog case in TestWrongNonce (WP01)
T004 Confirmed-stays-confirmed test (WP01)
T005 Rewrite the two remaining old-rule tests (WP01)
T006 The rule change (WP01)
T007 Verification and evidence (WP01)

## WP02 — Skill guidance: answer only the newest prompt (IC-03)

- **Goal**: the installed Claude skill tells seats to answer only the newest confirmation prompt and how to recover.
- **Priority**: P2.
- **Independent test**: the rendered Claude skill contains the rule; `TestAgentInstructionCommandsParse` passes.
- **Prompt**: [tasks/WP02-skill-newest-prompt-only.md](tasks/WP02-skill-newest-prompt-only.md)
- **Dependencies**: none (parallel with WP01).

T008 Skill paragraph (WP02)
T009 Rendered-rule assertion (WP02)
T010 Verification (WP02)
