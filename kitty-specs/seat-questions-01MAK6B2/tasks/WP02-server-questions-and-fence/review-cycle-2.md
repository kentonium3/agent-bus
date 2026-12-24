---
affected_files: []
cycle_number: 2
mission_slug: seat-questions-01MAK6B2
reproduction_command:
reviewed_at: '2026-12-24T07:02:45Z'
reviewer_agent: claude
wp_id: WP02
---

# WP02 review feedback: Codex medium security review (gpt-6.2-astra, 2026-12-24), S1

**Plausible, S1, reachable in normal operation: a bound session can see another agent's pending question.**
- `seatQuestionsRead` checks the caller against `r.BoundSession`, which is correct.
- But the question builder picks the intent owner with `seatSession` (internal/membership/seat_questions.go:164, seats.go:186). That function returns the newest same-project, same-role session on the recorded conversation, and that includes hand-joined sessions.
- Ordinary join admission lets different agents share a conversation reference (resume.go:102). So a newer hand-joined session of another agent becomes the owner. The bound caller then sees that agent's intents, and the operator's count includes them.

**Fix:**
- When the seat is bound, take the owner from `r.BoundSession`. Use `seatOwnSession` only for an unbound seat's history.
- Keep launch-id matching independent.
- Extend the ownership test in seat_questions_test.go (about line 120) with a newer, unseated session of another agent on the same project, role and conversation. That agent's intent must not appear and must not be counted.

renata (Opus 5.5) approved the rest. Her optional test gaps are welcome if cheap, with no new review round:
- the dedup of an intent matched both by launch and by own agent (a resume launch waiting on approval);
- an owning test for the fence's vacancy check.
