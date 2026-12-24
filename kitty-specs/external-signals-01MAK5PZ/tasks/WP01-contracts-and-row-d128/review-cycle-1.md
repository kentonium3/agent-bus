---
affected_files: []
cycle_number: 1
mission_slug: external-signals-01MAK5PZ
reproduction_command:
reviewed_at: '2026-12-24T05:54:00Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP01
---

# WP01 review, round 1: changes requested

Reviewer: Claude Opus 5.6, 2026-12-24. Implementer: Claude Fable 5.2.

## 1. The signal vectors spend their logical waits in real time (blocking)

`sig-expired-then-clear` waits 962 s and 121 s. `waitLogical` in `internal/contracttest/run/timing.go` moves the clock and then pauses for the same real time, so the vector needs 1083 s and the slice-1 gate allows 900 s. It can't pass, whatever the product does. The 14 vectors together add about 34 minutes of idle waiting per operating system.

**Fix:** for the signal vectors, skip the real pause and go straight to `sweepClock`. No attach child or heartbeat runs in them. Change no other vector's timing. Add a small runner test that shows a long logical wait in a signal vector returns quickly and still sweeps.

## 2. Align the contract with two rules settled in the mission files

Both were settled on 2026-12-24 after the review.

- `contracts/signals.md`: a refusal's reason tells the admin what to fix. The next step's text is the catalogue's own. `surfaces.md` already says this, so it needs a change only if it says otherwise.
- `data-model.md`, "What is saved and answered": every accepted report saves its observed time once the type has a record. The answer is `unchanged` when the signal in it is the same as before the report. The 60-second expiry threshold is gone. Correct any schema, vector or prose that still encodes the threshold.

## Notes, no action

- `lead_step_ends` and `raised_at` aren't compared exactly by any vector. WP05 and WP06 assert them in Go tests.
- WP02 must add the new family to the list in `internal/status/types_test.go`.
