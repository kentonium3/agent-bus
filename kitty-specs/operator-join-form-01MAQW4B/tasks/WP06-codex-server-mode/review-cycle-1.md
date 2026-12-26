---
affected_files: []
cycle_number: 1
mission_slug: operator-join-form-01MAQW4B
reproduction_command:
reviewed_at: '2026-12-26T10:21:41Z'
reviewer_agent: claude:claude-opus-5-5:reviewer-renata
wp_id: WP06
---

# WP06 review, cycle 1: changes needed

Reviewers:
- Codex gpt-6.2-astra at medium effort, a cross-vendor identity review. Verdict: CHANGES NEEDED.
- renata on Claude Opus 5.5. Verdict: APPROVE, with F1 as a cheap fold.

Implementer: Claude Fable 5.2. Date: 2026-12-26. Full reviews: wp06-codex.md and wp06-review.md.

## Fix (normal operation reaches these)

1. **Bind before a join reports success.** This is Codex 1, likely.
   - The problem: join_acknowledge, and a join_form that recovers a join, return a joined result while the server is still unbound. Binding happens only on the next call. So a BindSession refusal reaches the next message_read and not the join caller, and T032 requires the join caller to get it.
   - The fix: in Codex mode, bind the session id from the joined result before returning, through BindSession for the fixed conversation. If BindSession refuses, return that refusal to the join caller in place of the success.
   - Use WP05's `joined` hook if it fits; that also settles renata's F6, the hook with no caller. Keep the pre-call lookup for sessions saved before startup or by command.
   - Test: a row in TestCodexModeBindsAfterJoin in which the BindSession refusal reaches the join_acknowledge caller. Show it failing first.

2. **Rebind when the saved session changes.** This is renata F1 and Codex Q4, plausible and reachable.
   - The problem: `m.bound` is cached (codex.go:166-168). After a resume past the 72-hour away hold, a retirement, or a rejoin made outside the server, every bound tool returns not_member until Codex restarts.
   - The fix: drop the cache. On each call, re-read the saved session for the fixed conversation and rebind when its id differs from the bound one. Never bind a session saved for another conversation; BindSession already checks this, so keep that check.
   - Test: one row in which the saved session is replaced, the next call is served bound to the new session, and the old context is not used. Show it failing first.

## Known limits (one line each in the hand-off, no test)
- **Codex 3 / renata F3 (rare):** a malformed first tools/call with a well-formed `_meta.threadId` can fix the thread before the peer rejects the line. Nothing foreign binds. Codex's alternative, admitting the call in mcp.go's validated branch, is out of this WP's map. Keep the stdin gate (Q3).
- **renata F4 (rare):** a saved session that BindSession refuses leaves every call at not_member. The Claude path has the same case.
- **Codex rare / renata F5 (rare):** a fresh `ready` boundary passes through without the hand_polling rewrite.
- **Gate coupling:** the stdin gate relies on mcp.go decoding lines the same way. If batches are ever accepted, the gate must move.

## Deferred to WP08 (do not do here)
- **Codex 2 / renata F2 (plausible):** state_conflict and conversation_held are missing from the 22 bound tools' output schemas. In WP08, add both to the schemas, or record the real-Codex check.
- **Q1:** the frozen "restart Codex" step goes in next_step.command. A contract amendment can let it go in the text instead.
- **Q5 / T-10:** Codex's working directory.

## Scope and gates
- Edits stay in codex.go, codex_test.go and the cap row. If the fix needs a hook edit in tools.go or joinform.go, stop and report it with the diff.
- Re-run the full WP06 gate set from your brief on the final commit. The untagged suite and TestCoverageDelegation must be fully green.
- Raise the cap only by the measured delta.

This is review cycle 1 of a maximum of 2.
