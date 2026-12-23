---
affected_files: []
cycle_number: 3
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T10:24:29Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP08
---

Reviewer: Codex gpt-6.2-astra, effort high, 2026-12-22, WP08 narrow-pass confirmation

VERDICT (part A): APPROVE

1. **GONE clause confirmed.** Continuity passes `nil`, fresh join passes its destination, and fresh-intent redemption passes the intent’s scope. The tests cover same-scope resume with a free slot and both same-scope refusal and cross-scope redemption. `join.go:226`, `acknowledge.go:143`, `acknowledge.go:193`, `resume_test.go:130`, `resume_test.go:449`.
2. **Removal preview confirmed.** At `held_until`, preview omits the claims that confirmation stalls before computing its digest. If the hold ends *between* preview and confirmation, the changed effects still produce `approval_stale`. `remove.go:80`, `remove.go:95`, `expiry.go:230`, `remove.go:117`, `remove_test.go:273`.
3. **Contract and cap confirmed.** `surfaces.md:1041` agrees with the holder rule at `surfaces.md:815`. The extended D109 row matches its refreshed freeze pin. Production membership measures exactly **6,049 → 6,056 lines (+7)**, matching `internal/buildgate/gates_test.go:36`.

PART B: CONFIRMED

**Plausible.** Two live sessions can share one agent’s conversation. This is a static confirmation. The archived round-three membership and gate tests passed. I did not rerun them or reproduce the sequence.

1. `sessions.go:153` keys the index by agent, conversation, project and role. The session ID is its single target. `internal/storage/records.go:194` writes the replacement under that same key.
2. An eligible rule-retired predecessor can resume beside its GONE successor when the role has room. The holder check receives `nil`, and the slot check counts the GONE occupant against the role limit (`resume.go:48`, `resume.go:58`, `choices.go:44`). The predecessor replaces the successor’s index entry at `join.go:610`. Its later transition to GONE saves the session under its own ID (`expiry.go:208`, `expiry.go:215`).
3. While the successor is still GONE, its bearer selects its session by ID (`join.go:53`). Continuity sees only the indexed GONE predecessor (`resume.go:92`, `resume.go:110`). Rejoin restores the successor to `idle` and persists it, but `if !gone` skips the index write (`join.go:595`, `join.go:602`, `join.go:605`).
4. A fresh join into another open role and its redemption both consult that same index. The indexed GONE predecessor has a different scope, and the live successor is invisible. With ordinary admission requirements satisfied, redemption mints the second live session (`join.go:230`, `acknowledge.go:143`, `acknowledge.go:166`, `acknowledge.go:208`).

**Provenance.** WP08 introduced this path. WP04 `3659894e` already had the shared key, but `join.go:51` required a GONE caller and `join.go:197` required its ID to match the indexed candidate. `fba30dae` makes the same-scope first step reachable.

**Smallest fix for this trace:** re-put the index on every successful continuity join. **Smallest complete holder-rule fix:** have `conversationHeld` use the existing session scan at `presence.go:82`, filtering by agent and conversation, excluding self, then applying the existing effective-state rule. That also covers previously displaced rows without a store migration.
