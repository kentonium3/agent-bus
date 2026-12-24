---
affected_files: []
cycle_number: 1
mission_slug: seat-restart-01MAGJTN
reproduction_command:
reviewed_at: '2026-12-23T15:40:41Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

# WP02 review round 1: changes requested

Reviewer: Codex gpt-6.2-astra at medium effort, 2026-12-23. Implementer: Claude Fable 5.2. This was a cross-vendor review, run because the WP releases state. The full review is in ~/agent-notes/agent-bus-go-p5/slice2/wp02-review-r1.md. The release transition itself satisfies AD-3: it advances first, moves the stored key, sets lease_deadline == away_since at the same canonical millisecond, calls lapse once, and keeps the conversation and the session-seat link.

## Fix 1 (BLOCKER, likely on a stale request): a refused restart overwrites the seat's last evidence
The handler sets `Applied = false`, calls `SeatEvidence`, then returns a committing `state_conflict` (internal/membership/seat_evidence.go, about :82). In production that hook writes to a fixed per-seat key (internal/status/observations.go, about :211). So an old launch's `absent` report can replace the newer launch's observation. The restart contract (slice-4 surfaces.md, about :453) says a pin mismatch changes nothing.
Fix:
- For a MARKED restart (`release: "restart"`), return the `state_conflict` immediately after a failed fence, before calling `SeatEvidence`.
- Keep the existing observation behaviour for unmarked stops and for reports.
- Extend the existing `stale-pins` test (restart_release_test.go, about :235) with a recording `SeatEvidence` hook, and assert it is called zero times for each stale-pin variant.

## Fix 2 (SHOULD-FIX, likely): two tests own the same assertion
`TestRestartReleaseKeepsClaims` (about :111) duplicates the marked half of `TestSeatRestartRelease/release-to-away` (about :196): the same fixture, marked stop, wantAway check and no-stall assertion. Remove the standalone duplicate.
Keep:
- the named vector case;
- the exact deadline-key test;
- the once-only effects test.
The messaging test at internal/messaging/stall_test.go (about :468) already covers a real delivery's claim after HoldAway.

## Notes (no change; record as known limits in your final report)
- Rare: a witnessed attended stop with a valid launch proof can reach restartRelease even when `bound_session` names a different session. Attended restart is out of scope (C-002). When it is supported, require a matching binding for marked releases.
- The restart release's session write carries the `rule/session_lease` stamp, which shows in status. Retirement cause and resume decisions read the recorded retirement cause, not this stamp, so neither is affected. Known audit limit; expiry.go stays unchanged.

## Pre-existing failures (not WP02)
Under `-tags hostedintegration,contractclock` on base 0e6b638b: the launcher import cycle (agent-bus#348) and internal/api TestHostedRenewGate/stopped (409).
