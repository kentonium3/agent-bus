---
affected_files: []
cycle_number: 2
mission_slug: agent-names-seat-limits-01MAV0GT
reproduction_command:
reviewed_at: '2026-12-27T11:51:22Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP05
---

# WP05 round 2, one small fix pass (lead m-n5llrnno8vvsibeupr97z4bjxf, 2026-12-27)

The round-2 verdicts:
- Opus: APPROVE (reviews/wp05-review-2.md).
- Codex: CHANGES NEEDED, 2 findings (reviews/wp05-codex-r2.md). The route is confirmed closed.
The lead allows one small pass, after which Opus reviews only the delta.

1. **Codex 1 (likely).** internal/membership/seats.go:296: a valid non-remove `seat.configure` of an attended Codex join seat returns `unsupported` from the provider check before the join-seat guard runs. D135 promises `state_conflict` with `data.seat`.
   - Fix: move the existing non-remove join-seat guard to immediately after the seat lookup, before role and provider validation.
   - Add the refusal assertion to the Codex fixture at internal/membership/names_test.go:520, beside its creation and removal checks.
2. **Codex 2 (plausible).** internal/membership/names_test.go:453: the mint test covers an operator seat that records the conversation in conversation_ref, but not one whose RESERVATION alone names it.
   - Add one row to the same test: a pending no-launch acknowledgement, and an operator seat whose reservation alone names that conversation.
   - Reuse the existing assertions: state_conflict, the owning seat id, zero sessions, and an unchanged store generation.
   - Confirm the row goes red with only the reservation comparison at names.go:105 removed (in a scratch copy).

Change nothing else. Run the membership tests, the new api test, gofmt -l, one untagged go test ./... (only the 12 expected D-9 reds) and the size gate (raise by the measured delta, if any).
