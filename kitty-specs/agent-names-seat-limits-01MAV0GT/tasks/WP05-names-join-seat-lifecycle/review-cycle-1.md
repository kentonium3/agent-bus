---
affected_files: []
cycle_number: 1
mission_slug: agent-names-seat-limits-01MAV0GT
reproduction_command:
reviewed_at: '2026-12-27T11:27:33Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP05
---

# WP05 review round 1 (2026-12-27)

Reviewers:
- reviewer-renata, Claude Opus 5.5 (same-vendor; the implementer was Fable 5.2): APPROVE, with F1 to fold. Full notes in reviews/wp05-review-1.md.
- Codex gpt-6.2-astra, medium effort, on the security property: CHANGES NEEDED. Full notes in reviews/wp05-codex.md.

Fix these three. Each one is a security boundary (seat binding) and is cheap.

1. **Codex 1 (plausible): a replacement conversation can inherit another conversation's join seat.**
   - The path: a worker owns a commitment through its join seat, then goes gone, so the seat is vacant. An operator runs `seat.configure` on that vacant join seat with a workspace and a new conversation reference; no `expected_conversation` is needed. `seat.start` then reserves the seat for the new conversation. The replacement session binds the seat and can keep the original worker's commitment.
   - The lead's rule forbids this: a name must not add authority that protects someone else's records.
   - Fix: refuse a new launch reservation at the `seat.start` boundary (internal/membership/seat_start.go, around :95) for any seat listed in `join_seats`. Use an existing refusal code; say which, and why.
   - Before you change it, check that no designed flow calls `seat.start` on a join seat: D-8 `seat add`, D-10 Codex join seats, the continuity rejoin, or a resume. If one does, stop and tell me. Don't work around it.
   - Add one owning test, with a Risk comment, that goes red without the guard.
2. **Codex 2 (rare, but it is the requested boundary): readiness without a reservation must require a join seat.**
   - internal/membership/seat_evidence.go:282: the branch that accepts a bound seat with no reservation must also require `isJoinSeat`.
   - One test row: an operator seat in that state is refused.
3. **Opus F1 (plausible): the mint's refusal when an operator seat records or reserves the conversation is untested** (internal/membership/names.go:110).
   - With the refusal disabled, membership stayed green.
   - Add one row: reserve conversation C on an operator seat, then a no-launch join and acknowledgement on C. Expect `state_conflict` with `data.seat`, and nothing written.

## Known limits (one line each in the plan's known limits; no code, no test)
- Codex 3: counter exhaustion. A matching operator suffix at 2^53-1 makes `join.choices` offer a name that no mint can persist.
- Opus F2: the rebind does not compare the seat's project and role. It is reachable only after an operator reconfigures a vacant join seat; fix 1 narrows that further.
- Opus F3 (a note for the lead, no change): waits.go:525. If the lease has moved to another session of the role, the old wait's end no longer resumes or raises the delivery.
- The seat-reading checks Opus found that the audit missed add no authority: seat_questions.go:136-200, roster eligibility.go:69 and handover.go:91 (`boundSeatForHold`), and the HostedSeatSnapshot rows. Add them to wp05/seat-authority-audit.md.

## Run before for_review
- the membership and manager tests;
- one untagged go test ./... (the same 12 expected D-9 reds, and no others);
- gofmt -l;
- the buildgate size gate. Raise caps by the measured delta.
