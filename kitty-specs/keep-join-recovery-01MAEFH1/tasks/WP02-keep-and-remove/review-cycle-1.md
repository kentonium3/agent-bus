---
affected_files: []
cycle_number: 1
mission_slug: keep-join-recovery-01MAEFH1
reproduction_command:
reviewed_at: '2026-12-22T11:07:51Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

# WP02 review, round 1

- Codex gpt-6.2-astra, high: REJECT, by reading.
- reviewer-renata on Claude Opus 5.6: APPROVE. 840 random sequences with the real client and server lost nothing.

The orchestrator checked each finding against the code. A join that is over never opens again, and a cancelled credential is refused for ever, so removing something of such a join can't lose a session.

## Fix

1. **The live-session clean-up can remove an entry that learned a new intent** (Codex 2, third path; `join_over.go`, the last store change of `dropFirstJoins`). It only checks that the reference existed before. Remove an entry only if its intent is still the one in `before`, as the AD-9 removal does. Red test first.
2. **A copy can go while its record's deletion isn't confirmed** (Codex 3; `copyKept`). A missing file isn't proof on Unix after a failed directory flush. Use `attemptGone`, which confirms it. Add one row to an existing failure table, not a new test function.
3. **Marks of an earlier session** (Codex 4, Renata N3). The snapshot guard in `dropAcknowledgements` works for one reply only, and not for the caller's own record. Instead, let the AD-9 removal skip entries with `replaces_session`, and delete the guard. The mark then stays, and one rule covers both. Say so in D117 and in the prospective-secrets text of `surfaces.md` ("pending entries of other first joins"), and regenerate the pin. These files belong to WP01, which is approved; this edit is expected.
4. **A cancel after a lost join reply** (Codex 5). The entry has no intent, so the cancel finds nothing. The plan says that the next join is told about the cancelled join and cleans up. Codex says that it isn't cleaned up, and that every later join gets the same refusal. Reproduce this first, against the real server code. If it's real, fix it when the bus's reply shows that the refused credential is the cancelled one, without removing anything when the reply names an unrelated join. If that takes more than a few lines, stop and report.
5. **No test for "same join only" after a saved acknowledgement** (Renata N1; `attempts.go`, the intent passed to `dropFirstJoins`). Add the test from the finding. It must fail when the argument is empty.
6. **`TestDiscardKeepsWaitingJoinEntry` lost its protection** (Renata N2). Mark the choice's reply as `replayed` in the fixture and restore the old count. It must fail when the intent check in `discardAttempt` is removed.
7. **Smaller** (Codex 10). Read the facts once in `finish` and pass them to `promote` and the clean-up, if that makes the code shorter.

## Not to change

- **Codex 1**, the saved session changes during the clean-up: the bus showed the session as live after the snapshot was read. So every other first join in the snapshot is over for good, and a record of the session's own join can only return that session. State this in the function's comment.
- **Codex 2**, first path: a join in flight with the cancelled credential is the cancelled join, or is refused. Second path: the acknowledgement's session is saved, so the join's entries are no longer needed. That code is older than this package.
- **Renata N4**: goes to the known limits.
