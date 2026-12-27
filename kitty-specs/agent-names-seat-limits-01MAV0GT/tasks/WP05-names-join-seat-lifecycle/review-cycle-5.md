---
affected_files: []
cycle_number: 5
mission_slug: agent-names-seat-limits-01MAV0GT
reproduction_command:
reviewed_at: '2026-12-27T13:43:47Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP05
---

# WP05 adoption fix, review round 1 (2026-12-27)

Reviews of fe217ab6:
- reviewer-renata (Claude Opus 5.5, a same-vendor review): APPROVE, 1 rare finding (reviews/wp05-review-4.md).
- Codex gpt-6.2-astra, medium, the security review: CHANGES, no takeover, no data loss (reviews/wp05-fix4-codex.md).

The orchestrator folds all four points into one round. Each is cheap, and point 1 is reachable in normal operation.

1. **Likely (both reviewers).** internal/membership/seats.go:160 and :189-203: seatSession's widening also feeds the seat view. After a leave and a fresh rejoin with the same conversation, project and role, the retired first join seat's view picks the newer session on the second join seat. It shows `retired` with `session_state: idle`. Two agents sharing a conversation can also see each other's state.
   - Fix: admit a session on another join seat ONLY when the seat being evaluated is NOT itself a join seat. That means the adopting operator seat, in configure and in its own view. A join seat's view resolves only its own session history.
   - Add one assertion to the adoption test: after the fresh rejoin, the retired first join seat's view does not show the new session.
2. **Plausible.** internal/membership/join.go:331: the 48-character length preview refuses a join that the mint would leave unnamed, because an operator seat records the conversation with no reservation. Skip the preview in exactly that case, and keep the mint's authoritative reservation and capacity checks. One assertion.
3. **Likely test gap.** internal/api/names_adoption_test.go:77: the commitment test passes with zero lead alerts, because no lead is joined. Join a lead after `quiet`, and check its inbox for the retained alert carrying the commitment id and `owner_unreachable`, before the withdraw.
4. **Plausible test gap.** internal/membership/names_test.go:449 and :483:
   - Add a row where an operator seat both records and reserves the conversation: refused, no write.
   - In the recorded-only row, assert the seat_numbers counter is unchanged.

Raise the membership cap by the measured delta only. Run the same gates as before, plus entry-live-new on the real binary, then for_review.
