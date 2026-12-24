---
affected_files: []
cycle_number: 2
mission_slug: harness-logical-time-01MAKR1A
reproduction_command:
reviewed_at: '2026-12-24T11:52:29Z'
reviewer_agent: claude:claude-fable-5-2:reviewer-renata
wp_id: WP01
---

# WP01 review, round 2: changes requested

Reviewer: reviewer-renata on claude-fable-5-2, 2026-12-24. Builder: Opus. Reviewed commit 124b0e25 against 960cac6f.

The blocking finding of round 1 is closed. One new point blocks by the rule for this round: a tie that covers a real fault. It is small. This is the last round, so the project lead decides.

## Issue 1 (blocking): a tie is reported although the times differ

**Where:** `internal/contracttest/run/record.go:980-1000` (`messageTies`), with `peek` at `:648` and `instant` at `:1304`, which writes every time as `<time>` while peeking. The same holds for the ties of `numberStore` (`:599`) and `storeLines` (`:936`).

**What:** The comment says messages are tied when they "differ only in IDs and in their sequence number". The code also ignores every time, and it looks at all messages, not only alerts. The contract allows this only for "alerts that tie in class, rule and time".

**Why it is a real fault:** The product orders what is due by deadline first, then rule, then subject (`internal/core/due.go:24-38`). Only the subject is chance. Two alerts of one commit with different deadlines have a required order. "Alerts reordered" is one of the seeded faults.

**Failing case, shown by a test in a scratch copy:** two `session_away` alerts in one commit (same generation), same text except session ID and time, `away_at` one hour apart. Reference: sequence 5 is the earlier one. Fault: sequence 5 is the later one. Both recordings list `{"family":"messaging/messages","values":["<message:1>","<message:2>"]}` in `ties`. The records differ, but only in the way the tie declares to be chance. Nothing else in the recording marks the pair as ordered.

**How often today:** not in the 20 long-jump vectors. I recorded all 20 and four more on this commit. Only `commitment-away` has a tie, and that one is genuine (same rule, same time `263164042`). So this does not hurt a run of today's harness. It can hurt once a batch makes one commit handle several deadlines, which is what this mission builds.

**Smallest fix:** in `messageTies`, build the group from the text with exact times (`<time:N>` kept, only ID names and `sequence` replaced), and take only records that have an `alert`. For the ties of `numberStore` and `storeLines`: when two records are equal without times but differ with them, let the time decide the order and report no tie. Add the case above as a test. About ten lines.

**Other way, if the lead prefers no third change here:** approve as it is and bind WP02 to check class, rule and time itself before it accepts an entry of `ties`. The records hold all three, so WP02 can do it. Then `ties` is only a hint and must be documented as one.

## Not blocking

1. **Wrong recipient.** Two messages of one commit about two known commitments, sent to the exchanged sessions: the recordings differ, and exchanging the sequence numbers does not make them equal. So the fault stays visible if WP02 applies a tie as an exchange of numbers. It would be hidden only if WP02 skipped tied records altogether. Say this in the WP02 prompt.
2. **Two messages that differ only in the recipient** are reported as a tie. Exchanged, they are the same set with other sequence numbers. For alerts the contract allows it. For other messages it does not; the fix above (alerts only) closes it.
3. **Round-1 note 3** (the step's `bearer` shows the intent) stays open, as agreed.

## What held up

- **Round-1 finding closed.** `cm-`, `wt-`, `os-`, `cp-` have names. An unknown prefix is reported. Four recordings of `commitment-away`: two with each order of the two `commitment_quiet` alerts. Same order: only known noise differs (early store times, two reported hashes, durations). Exchanged order: in addition only sequence 5 and 6 of `<message:1>` and `<message:6>`, in `messaging/messages`, `messaging/inbox`, `messaging/message_ids`. No step line differs. Names are the same in both runs (`<message:1>` belongs to `<commitment:1>`).
- **Different rule:** two alerts of one commit with different rules give no tie.
- **Prefix test:** it reads `NewID('x')` calls, `"xx-" + id[2:]` and ID patterns. A mutant that renames `"wt-"` to `"zq-"` in `internal/manager/waits.go` makes it fail. All ten `NewID` calls in the product use a literal.
- **Beats:** in `lx-restart-floor`, `alert-session-away-restart`, `commitment-restart` and `work-stalled-resume`, 13,834 recorded beats. Each has a log line of its operation at its millisecond. Each refresh beat has a receipt with that time and the session of its actor. Overdue beats (unit probe): they share the effective time and keep the order of their due times, as the data model says. No real vector of these four has overdue beats.
- **`timing.go` with recording off:** `beat`, `jump` and `wait` return at the nil check. `timedPause` gives the plain `pause`. No clock read, no change of an error or wait.
- Recorder and gate tests pass, `go vet` and `gofmt` are clean on the two packages. All 24 recorded vectors passed and are `complete`.
