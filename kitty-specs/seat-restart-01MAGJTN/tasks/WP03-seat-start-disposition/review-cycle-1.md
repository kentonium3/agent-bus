---
affected_files: []
cycle_number: 1
mission_slug: seat-restart-01MAGJTN
reproduction_command:
reviewed_at: '2026-12-23T20:20:53Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

# WP03 review round 1: REJECT (Codex gpt-6.2-astra medium, 2026-12-23)

Reviewer: codex:gpt-6.2-astra:reviewer-renata. Implementer: claude:claude-fable-5-2:implementer-ivan.
Reviewed: diff 8767fd2b..37047548. The roleOccupancy room check was deliberately absent (lead m-fe5bfh2h7ksju43uxuulm1xgbd). The reviewer judged WP03 without it. The review record is wp03-review-r1.md in the orchestrator's notes.

## Fix in round 2 (the cap; keep it narrow, red-first)

1. **Unknown retirement history gives `fresh`.** This is the blocker. It meets bar (b): it can overwrite a conversation.
   - resume.go:71 `resumeWindowOpen` returns false when `Retirement` is nil. seat_join.go:141 inverts that into fresh-eligible, and seats.go:387 accepts the same answer for the fenced configure.
   - surfaces.md:473-483 (WP01 S2) says unknown history gets B's refusal with no disposition. The CLI then sends `seat questions`.
   - Fix: a retired session with nil `Retirement` is not fresh-eligible. Fresh needs positive evidence: deliberate cause, or a rule retirement past the window. Keep B's own refusal for this case, with no disposition. The fenced configure refuses `not_fresh_eligible`.
   - Tests: extend the owning tests. Add a seat.start case named `removed-unknown-history` (refusal with no disposition), and a configure case for `not_fresh_eligible`. Both must be red first.
2. **Resume redemption checks ownership too late.** The reviewer rated this plausible; it discloses another session's state.
   - seat_join.go:215-221: `resumeSeat` evaluates the seat's session, and the principal is compared only when `err == nil`. A B refusal (retirement or holder state) therefore reaches a different principal that matches on machine and provider.
   - Fix: on a resume launch, check the session principal against the selected row before advancing or evaluating it. A mismatch gets a plain `state_conflict`.
   - Test: extend seat_join_test.go with a wrong session on the SAME conversation. The existing case at :62 uses another conversation, so boundJoinBody rejects it before this check.

## Known limits (no change, no test)

- **A live competing holder masks B's refusal** (seat_start.go:95 returns `session_live` before B is asked). The operator gets a safe and true refusal with a different next step. Nothing is lost.
- **`fresh` on a `--new` start after a manual configure** (seat_start.go:196). An operator-configured, never-joined conversation on a used seat reports `fresh`, where the catalogue says the field is absent. It is an extra field only, not destructive.
- **Two rule-retired resumes can race for the last slot** (seat_start.go:224). This belongs to the deferred roleOccupancy room-check commit after landing.

## Accepted as recorded

- Code before tests, with the ten mutations: WP03 only.
- The stricter revoked check.
- The WP01 recover-wording correction.
- The three out-of-map edits.
- The away hint: confined to the caller's current binding, per review point E.
- gofmt is clean.
