---
affected_files: []
cycle_number: 1
mission_slug: seat-restart-01MAGJTN
reproduction_command:
reviewed_at: '2026-12-23T21:15:58Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

# WP05 review round 1: REJECT (Codex gpt-6.2-astra medium, 2026-12-23)

Reviewer: codex:gpt-6.2-astra:reviewer-renata. Implementer: claude:claude-fable-5-2:implementer-ivan. Reviewed diff: a32dc866..8865cb69. The review record is wp05-review-r1.md in the orchestrator's notes.

## Fix in round 2 (the cap; keep it narrow, red-first)

1. **The check-only fallback drops the server's refusal.** The reviewer rated this likely on a stale launch profile.
   - `askDisposition` (internal/cli/seat_attempt.go:365, :415) discards every refusal with no `disposition` and returns the local continuity error. B's own refusals are lost that way: unknown history (`not_member`/`session_retired`, which should become the `seat questions` step via refusedResume, start_decision.go:330), and an in-window slot-taken refusal with its own next step.
   - Fix: tell apart the check-only reply that means "resume may go ahead once local prerequisites pass", where the local continuity error is right, from an actual server refusal. Pass an actual refusal through the normal refusal handling (refusedResume).
   - Test, red first: the existing unknown-history case with a missing local bearer (stale profile) gives the seat questions step. If cheap, one slot-taken case keeps B's next step.
2. **Wording only.** Describe check-only as "reserves no launch and records no local attempt", not "side-effect free". The server may apply due membership transitions, and the client takes the attempt lock. Change the comment or help text that claims more.

## Known limits (no change, no test)

- **`start --attempt REF` after a lost reply does not restore an implicit resume decision** (attempts.go:609, seat_attempt.go:60-141). A `fresh` refusal then reaches the operator unautomated. Its next step is `agent-bus start --seat S`, which then completes normally. Nothing is overwritten or lost.
- **KL-1:** two false tmux absences can release a binding while the process survives. This is already documented.
- **Lead ruling m-aq3nyyhh6e9xwcwzhg5zfxzlis:** the frozen `agent-bus seat questions --seat <S>` step is not a parsed CLI command yet. It is reachable only from an older store's unrecorded retirement, and is tracked as CAP-SEAT-QUESTIONS in the journey catalogue (no public issue). docs/deployment.md:154 is fixed in WP06.

## Accepted

- Decisions 1-5:
  - the explicit/implicit resume split, with the fallback revised per fix 1;
  - the client retirement fence dropped;
  - old-server passthrough;
  - the out-of-map edits;
  - unserved-state sessions left alone.
- Provider safety: two absent probes, a probe error doesn't count, and the stop carries release "restart" with its pins.
- Conversation fence holds.
- No client window arithmetic.
- gofmt and diff --check are clean.

## Process note

At the WP05 claim, an `implement` re-run while the dependency merge was still open refused "DESTRUCTIVE_OP_ONLY_COPY" from its self-heal. The refusal protected the worktree, and nothing was lost (lead m-n9b8k1ildvfd0xjjaal32pgpqp).
