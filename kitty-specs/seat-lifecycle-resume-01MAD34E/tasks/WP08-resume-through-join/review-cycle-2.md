---
affected_files: []
cycle_number: 2
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T09:48:18Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP08
---

Reviewer: Codex gpt-6.2-astra, effort high, 2026-12-22, WP08 round 2 confirmation  
VERDICT: REJECT

1. **Blocker · plausible.** Seated rotation and continuity acknowledgement now refuse a competing LIVE or AWAY holder. The GONE rule still diverges in two places. Ordinary resume passes `resumeDecision`, then `join.go:225` supplies a fresh-join scope and rejects an otherwise eligible rule-retired caller whose same-scope successor is GONE, even with a free slot. Conversely, `acknowledge.go:192` supplies `nil` at fresh-intent redemption, so the mint guard cannot enforce same-scope GONE exclusion. Pass the destination scope for fresh admission and redemption only.
2. **Confirmed.** `occupiedSlotsAt` counts effective occupancy at admission time. Menu, offer, acknowledgement, and seat checks retain GONE occupants and release slots at effective retirement. Seat reservation and reclaim accounting remain intact.
3. **Confirmed.** `enroll advance` clears the exact refused entry and returns the original `fresh_conversation` refusal and command without retrying.
4. **Confirmed.** `firstJoinBody` restores the workspace default for the ordinary stale-session fallback and journals the revised body and digest before transmission. Explicit workspace and launch bodies are preserved.
5. **Confirmed at the requested locations.** The holder and workspace prose, CLI vector, contract-test row, state machine, D109 sentence, and refreshed pins agree.
6. **Confirmed.** The `forbidden` fixture now supplies `reason: session_retired`, isolating the code constraint.
7. **Confirmed.** The comment explains index replacement. `TestResumeDecisionOrder` covers a same-scope successor that left and checks that a fresh base join after resume gets `state_conflict` with the leave command.
8. **Blocker · plausible.** Removal and revocation advance due transitions first. Removal preview and confirmation disagree at `held_until` with an unswept leased claim. Preview projects GONE but still lists the claim at `remove.go:95`. Confirmation stalls it at `expiry.go:230` before computing the digest, then returns `approval_stale` at `remove.go:116`, even at the same instant. The preview must project the post-transition claim set.

**HoldReturn decision.** Correct to omit it. Lapse starts the hold at the lease deadline. Departure stalls claims, records assignee departure, and calls `SessionBack(retired)`. `HoldReturn` would rearm work timers for a departed session.

**Seated refusal decision.** Confirmed. A held AWAY or GONE caller gets noncommitting `state_conflict`. A held rule-retired caller gets committing `not_member` with `reason: session_retired` and `fresh_conversation: true`.

**Caps.** Measured exactly 6,049 membership lines (+1) and 8,158 CLI lines (+26). I checked the archived test and gate results without rerunning them.

**Notes for later WPs**

- **Likely documentation correction.** `surfaces.md:1041` still describes cross-scope GONE as a server conflict, contradicting the holder rule at line 815.
