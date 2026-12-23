---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-23T06:35:19Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP07
---

# WP07 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra, medium effort, on fad7646b..eebd52ff (implementer Claude Fable 5.2). The verdict was REJECT with three findings.

## Fix

**F1. A retired session can take another conversation's reserved slot.** `resumeDecision` (`internal/membership/resume.go:55`) leaves out the reservation of the session's former seat by seat id alone.
Sequence, limit 1: session A on seat S stops and is retired by rule; S is started with `--new`; A rejoins its own conversation within the resume window. A's comparison skips S's unexpired reservation, so A becomes a holder and the reserved launch can't redeem.
Leave a reservation out only when it is this session's own resume: same seat and the reservation's conversation is the session's conversation. Add one test of that sequence, seen failing first. If the rule fits inside the one count, keep it there and don't add a second rule.

## Not fixed here (orchestrator's disposition, sent to the lead)

**F2. `--resume` of a seat whose session was retired by rule is refused `state_conflict`.** `resumeSeat` was like this before the package, and mission C's plan and WP05 own its widening (kitty-specs/seat-entry-point-01MACZKV/plan.md, "start --resume"). That widening must use `roleOccupancy`.

**F3. Starting a seat, or offering a role, that has left the policy answers `not_found`, and an acknowledgement a bare `state_conflict`.** No path admits a holder. These are the existing replies for an unpublished role. The row on a role that left the policy covers a launch redemption, which answers `role_full` as written.

Everything else passed: expired reservations hold no slot, comparisons are in the writing transaction, conversation uniqueness, the hold at 1, and refusals.
