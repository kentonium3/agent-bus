---
affected_files: []
cycle_number: 3
mission_slug: keep-join-recovery-01MAEFH1
reproduction_command:
reviewed_at: '2026-12-22T12:33:20Z'
reviewer_agent: claude:claude-opus-5-6:reviewer-renata
wp_id: WP02
---

# WP02, check of the last fix

- reviewer-renata on Claude Opus 5.6: REJECT, one blocker. Both round 2 fixes work. 840 ordinary random sequences lost nothing; 1 of 840 with a real seat launch lost the credential of an open join.
- Cause: a cancelled credential isn't dead for a launch join (`joinLaunch` in `internal/membership/seat_join.go` has no check like `join.go:155-159`). A relaunch can open Y with the credential of cancelled X.
- Lead ruling, 2026-12-22 (`m-l774oopjfhkqui3qqrl35vinz3`): add the client condition with a failing test row for each case. The server cause becomes its own issue; that is the real fix, and this condition is defence in depth.

## Fix

1. **The final removal in the cancelled branch of `dropCancelledJoin`** (`internal/cli/secrets.go`). For operations other than `session.join`, another command's entry goes only if it names the cancelled join, on top of the present conditions. In Opus's words: `before != nil && sameString(before.Intent, old.Intent) && (a.Operation == "session.join" || sameString(old.Intent, &over.ID))`.
2. **Two rows in `TestRecordAndCopyGoTogether`, red first**
   - Case A: a launch join's reply is lost, X is cancelled, the relaunch opens Y with the same credential, `session join --attempt <first>` returns the saved reply, and `governance acknowledge` for X is refused naming cancelled X. Y's entry must stay.
   - Case B: a saved `session cancel` reply is replayed while Y's entry is in the store and names no intent. Y's entry must stay.
   - If it's cheap, let one row fail when `sameString(before.Intent, old.Intent)` is removed. No test covers that today.
3. **Known limit in D117**: an acknowledgement is lost and its join expires; a rejoin with a lost reply reuses the credential, and that join is cancelled. `session join` is then refused each time, because the acknowledgement's copy stays. `enroll advance` gets out of it. Nothing is lost. Regenerate the pin.

Don't change the server. Nothing else changes in this round.
