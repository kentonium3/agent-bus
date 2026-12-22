# Tasks: Mission A follow-ups

**Mission**: mission-a-followups-01MAD107
**Planning/base branch**: feat/mission-a-followups
**Merge target**: feat/mission-a-followups, then a PR into main
**Scope**: FR-001 to FR-004, FR-007 to FR-009, NFR-001, NFR-002, C-001, C-002, C-004 to C-007, SC-001, SC-003. Amended 2026-12-21 (m-z034cd3iyiuf79fvqgpumhjeag): the warning text left the mission, and T006 and T007 with it.
**Implementer**: Codex `gpt-6.2-astra`, effort high. **Reviewer**: Fable 5.2, with Opus 5.5 as fallback. At most two review rounds (C-007).

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Rewrite the startup-replay test end to end through attach (red) | WP01 | |
| T002 | Add the loop-caller, live-wait-after-saved and no-spin tests; replace TestSavedReceiptStalledNotice (red where new) | WP01 | |
| T003 | Make both callers of resumeContinuity continue after a replayed saved wait (green) | WP01 | |
| T004 | Amend the three contract paragraphs in slice-1 and slice-4a surfaces.md | WP01 | [P] |
| T005 | Verify WP01 and record red and green evidence | WP01 | |
| T008 | Change the wake vector's numbers | WP02 | [P] |
| T009 | Add the freeze row and regenerate pins | WP02 | |
| T010 | Verify WP02: gates, validators, vector runs, full suite | WP02 | |

## WP01 — A replayed saved wait resumes the session (IC-01)

- **Goal**: attach continues into its ordinary refresh and rejoin after replaying a saved `awaiting_acknowledgement` receipt. It never exits for it and never shows the saved digest.
- **Priority**: P1.
- **Independent test**: `go test -count=1 ./internal/wake ./internal/membership` passes; the rewritten startup test exits 2 on the old code.
- **Prompt**: [tasks/WP01-saved-wait-resumes.md](tasks/WP01-saved-wait-resumes.md)
- **Dependencies**: none.

T001 End-to-end startup test (WP01)
T002 Loop, live-wait and no-spin tests (WP01)
T003 The rule change (WP01)
T004 Contract paragraphs (WP01)
T005 Verification and evidence (WP01)

## WP02 — Wake vector and freeze row (IC-02)

- **Goal**: the wake vector has a margin of at least 6 seconds; one freeze row records the mission's frozen changes.
- **Priority**: P2.
- **Independent test**: the wake vector passes as committed and with 4 seconds of added delay; the validators and gates pass.
- **Prompt**: [tasks/WP02-warning-text-vector-freeze-row.md](tasks/WP02-warning-text-vector-freeze-row.md) (the file keeps its original name)
- **Dependencies**: WP01. The freeze row describes both packages.

T008 Vector numbers (WP02)
T009 Freeze row and pins (WP02)
T010 Verification (WP02)
