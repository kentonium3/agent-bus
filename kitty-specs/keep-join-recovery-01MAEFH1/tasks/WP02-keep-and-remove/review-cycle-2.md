---
affected_files: []
cycle_number: 2
mission_slug: keep-join-recovery-01MAEFH1
reproduction_command:
reviewed_at: '2026-12-22T11:49:19Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

# WP02 review, round 2

- Codex gpt-6.2-astra, high: REJECT, three blockers, by reading.
- reviewer-renata on Claude Opus 5.6: APPROVE, one note. 815 random sequences lost nothing.
- Lead ruling, 2026-12-22 (`m-szj4xcezxg05pmlzuxwxwbdzkq`): make fixes 1 and 2, each with a test row that fails first. Opus checks only this change. Record the delayed request as a known limit in D117.

## Fix

1. **When a cancelled join's credential goes** (`internal/cli/secrets.go`, the cancelled branch of `dropCancelledJoin`). Replace `own.Intent == nil`. A `session.join` refusal ends the sent credential only if it names a cancelled join and its data has no `choices`: the bus's `cancelledJoin` has none, and a refusal that only names the newest join has them. Check that in the server code yourself first.
   - Too wide today: a join with `from_intent` gets `choice_required` that names cancelled X, while a second join has reused the same new credential and opened Y. Y's entry must stay.
   - Too narrow today: a role is chosen from menu W, the reply is lost, and join Z is cancelled. The entry names W, so every later join is refused, and `enroll advance` stays stuck.
   - The row `join/other_cancelled_intent` in `TestJoinConflictKeepsOrDropsPendingBearer` needs `choices` in its fake reply, as the real bus sends.
2. **Only entries from before the request** (same branch, the final removal). Another command's entry goes only if it was in `run.store` with the same intent. The caller's own entry is the exception. This is D117's existing rule. The case: a cancel reply is delayed, and meanwhile a replayed launch join opens Y with the same credential. Y's entry must stay.
3. **Known limit, in D117**: a join request that is delayed until a newer session was live and then lapsed can open a join whose record the live clean-up has removed. This client can't finish that join; it ends by cancel or expiry. No session is lost. Regenerate the pin.
4. **Wording, only if the row is open anyway**: D117 says that a record is "read again under the lock". It is now read once, under the lock.

Nothing else changes in this round.
