---
affected_files: []
cycle_number: 2
mission_slug: d6-foundations-01MAD2JM
reproduction_command:
reviewed_at: '2026-12-22T03:25:30Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP03
---

# WP03 review round 2: REJECT (Codex gpt-6.2-astra, high, read-only, 2026-12-21; implementer Claude Fable 5.2)

Full review: /tmp/claude-1000/s/114089230074/scratchpad/wp03-review2-out.md. The two-round cap was reached; the lead decided (m-48rq5tck3slt1s8eai48u1epvf, 2026-12-21): one narrow third round, limited to the items below. Anything new outside them becomes a note. The round is recorded in D107.

## Must fix, each with a test that fails first
- 3a. Attach creates an unscoped intent; an operator offers worker; the agent's first enrolment names lead, gets the conflict and declines worker; lead was never saved, so a later bare enrolment picks worker. A killed first pinned read loses the request at the same point. Save the first explicitly named scope before reading an existing unscoped intent. Do not replace an existing request just because the caller looks at a different offer. The test starts from an attach-created intent with no remembered scope.
- 5a. A cancel succeeds but its reply is lost; a bare enrolment before the replay rewrites the request; the verified replay then leaves the cancelled role remembered.
- 5b. Cancel cleanup and an enrolment replacing the request race; the newer request is deleted.

Fix 5a and 5b with this simplification (lead's decision): drop `cancel_intent` and the pre-dispatch marking in attempts.go entirely (remove the schema member too). Every write, read-for-selection and removal of the remembered request runs under the bearer-store lock. A verified cancel (or its replay) removes the remembered request only if its scope equals the cancelled intent's scope, rechecked while holding the lock. A newer request for the same role is also cleared; that cost is accepted.

## Fold (notes)
- 1. A state_conflict with an available intent and no choices must stay a refusal: convert to an ok boundary only when there are real menu choices. (enroll.go:220)
- 3b. A cached, unaccepted offer must not count as an active scoped join at the local conflict check, so the scoped decline still appears. (secrets.go:495, enroll.go:154)
- 4. Build an offer refusal's data from the full intent and the two local choices only; do not copy policy:null or session:null from an ok reply. (enroll_request.go:187)

## Known limitation
- 10. A failed unlink after a verified cancel leaves the scope readable; a later bare enrolment can select it. One line, no defence, no test.
