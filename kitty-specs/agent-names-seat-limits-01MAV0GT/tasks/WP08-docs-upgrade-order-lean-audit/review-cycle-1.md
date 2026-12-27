---
affected_files: []
cycle_number: 1
mission_slug: agent-names-seat-limits-01MAV0GT
reproduction_command:
reviewed_at: '2026-12-27T13:20:09Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP08
---

# WP08 review round 1 (2026-12-27): docs-only round

Verdict: APPROVE from reviewer-renata (Claude Opus 5.5, a same-vendor review; the implementer was Fable 5.2). Notes are in reviews/wp08-review-1.md. Every checked claim matches the code.

The WP comes back for one docs-only round. The lead's ruling on the attended-adoption regression (m-3ypuseukfz2y2x9dgvt562zvg8) adds doc requirements, and WP05 was reopened to fix the code first. Do this round only after WP05's fix is approved, so the sentences describe the code as built.

1. **Adoption (lead ruling).** In docs/concepts.md beside the join seat's life, and in docs/operator/admin-settings.md or the seat docs where adoption is described:
   - An operator can adopt a live joined conversation into an attended seat.
   - The adopted agent is then known by the seat's name, not its join name.
   - The old join seat ends with its session as usual and is never rebound.
   - Commitments owned by the old join name still alert the lead (owner_unreachable) and stay withdrawable.
   - Keeping the join name on adoption is agent-bus#442.
   - Check each sentence against WP05's fix.
2. **Plausible.** docs/design/admin-settings.md:205: `settings check` lists `seat_maximum` only when the file sets one (findings.go:156). Write: "…which lists a project's `seat_maximum` with its other effective values when the file sets one. An unset maximum is not listed."
3. **Rare.** docs/concepts.md:45: "full" (another role is at its limit) becomes "full" (a role other than the lead is at its limit).
4. **The real gap: docs/operator/admin-settings.md:67.** This is a sanctioned out-of-map edit.
   - Add `seat_maximum` to the key list.
   - Add one row: "`projects.<project>.seat_maximum`: optional; the most agents across all roles, lead included, 1 to 64; unset means no maximum; `agent-bus project limits` (operator credential) reads it back."
5. **Lean-audit decision.** Keep the untested two-checkpoint refusal as a known limit: it is rare and loses no data. The PR notes say so.

Run gofmt -l and the TestSizeGate and TestLinks tests, then move to for_review.
