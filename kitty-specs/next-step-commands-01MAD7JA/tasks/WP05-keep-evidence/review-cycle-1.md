---
affected_files: []
cycle_number: 1
mission_slug: next-step-commands-01MAD7JA
reproduction_command:
reviewed_at: '2026-12-21T22:11:13Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

# WP05 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra, high effort, read-only, 2026-12-21.

1. **Blocker — plausible data loss when the old session has already been cleared.** At `internal/cli/enroll_recover.go:45`, an absent predecessor file makes an acknowledgement eligible for automatic replay. A stale join can clear the current session while leaving another pending candidate whose `ReplacesSession` still names it (`join.go:416`). An acknowledgement for that candidate clears its journal session (`attempts.go:323`). Because the old session is gone, `secrets.go:266` skips the predecessor write, then line 273 clears `ReplacesSession` on the acknowledgement’s retained copy. The request can be sent and its reply lost. On the next enrolment, a definite replay refusal deletes the journal at `enroll_recover.go:76`. **Smallest fix:** classify the acknowledgement from the original candidate’s `ReplacesSession`. For existing unmarked journals, require a matching first-join candidate before automatic replay. Extend the retention test to clear the session **before** acknowledgement and verify that enrolment sends nothing and preserves the journal.

2. **Blocker — rare overlap can delete evidence even when the predecessor is written correctly.** `internal/cli/attempts.go:426` publishes the journal before line 444 retains the acknowledgement and writes its predecessor. Enrolment can select the visible journal at `enroll_recover.go:45`, then wait for the writer’s attempt lock. If the writer creates the predecessor, sends, and loses its reply, enrolment proceeds using its earlier selection. `ReplayAttempt` takes the lock at `recovery.go:30` but never rechecks first-join eligibility. A definite refusal then reaches the same deletion at `enroll_recover.go:76`. **Smallest fix:** keep the scan filter so a newer protected attempt cannot hide an older first join, and revalidate the selected attempt under its lock before enrolment replays or settles it. Use the existing `recorded` publication hook for a deterministic regression.

The direct `membership_changed` path satisfies FR-007/008. It returns before dispatch, records `pending_reconciliation`, and emits the attempt ID, `data.actor = "operator"`, the catalogue text, and an explicit null command. Plain text prints the ID. Deliberate `--discard` still removes the journal locally. `withAttempt` and `finish` are unchanged. I found no other automatic caller that settles this local refusal.

The tests exercise the real CLI, journal, and request writer. Their request counts, journal comparisons, and reply assertions would catch the old behavior. They cover both fully written ownership markers, an unreadable predecessor, and selection of an older genuine first join. The existing API acceptance test checks recovery of the same committed first-join session. Neither fixture covers the two cases above. The CLI cap increase matches the measured 10 production lines.

**Verification.** I inspected `git diff b71c4092..HEAD`, traced the writers and settlement callers with `rg` and line-numbered source reads, and ran `git diff --check` and `gofmt -l`. Both checks were clean. I attempted offline `go test` and `go vet` for `internal/buildgate`, `internal/cli`, and `internal/api` with Go 1.27.4. Both stopped before execution because `/tmp/go-build…` was read-only, so I could not independently verify runtime results. I did not run `internal/wake`.

changes requested
Orchestrator: both confirmed in code. Fix with one shared check, used in the scan and again before settle.
