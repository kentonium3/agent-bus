---
affected_files: []
cycle_number: 1
mission_slug: attach-adopt-race-01MADDFZ
reproduction_command:
reviewed_at: '2026-12-22T08:07:02Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP04
---

# WP04 review round 1: changes requested

Reviewer: Codex (gpt-6.2-astra, high effort), on ac648f86. Triage: orchestrator (claude-opus-5-6), each finding checked against the code. Full report: 8 findings; 3 accepted, plus test gaps.

## Fix

1. **Start-up can erase another profile's deadline** (`ack_wait.go`, `resetAckWait`; the same delete in `settle`). Two profiles with different bus origins can share a state directory, and the wait file is keyed by conversation only. A start under profile Y finds no record for Y's origin and deletes X's expired file; back on X, a second 1800-second wait begins. This breaks point 2. Delete the file only when no unfinished acknowledgement remains for its intent on **any** origin. A small change to the lookup in `internal/cli/unfinished_ack.go` is allowed for this (for example, an empty origin matches any); keep every current caller's behaviour, and give the out-of-map edit a reason in the commit body.
   Also, when a record remains at start-up, set the file's attempt to that record and keep the deadline (T015: "move the file to that record"). Today reset leaves the finished record's reference.
   Tests: X expires, Y starts, X restarts and expires at once. Start-up with the file on finished B and A unfinished: the file names A, deadline unchanged.

2. **A session saved during the expiry look is discarded** (`look`, the `!next.Waiting` branch). `run` reads an empty conversation, finds the record, the session is saved, and `look` then reports expiry with the replay command. Read the conversation again just before committing to expiry; a saved session wins. Test: save the session after a successful lookup in the look that expires. It must fail on ac648f86.

3. **Clean-up uses a stale copy of the file** (`settle`). `WriteAtomic` can publish by rename and then return an error from the directory sync. `w.file` then holds the old, possibly later, deadline and `settle` writes it back; on a first write the file can stay `waiting=true`. Have `settle` read the file from disk and act on that, if it is for this intent, instead of the cached copy. Leave an unreadable file alone. Test it with a write that publishes and then fails.

## Tests to add or correct

4. Point 4, as the work package words it: B replaces A, B **finishes without a session**, and **then** attach restarts with a plain conflict. It waits on A until the saved deadline. The current test restarts before B arrives. Quote its failure with the intent-only rule off.
5. The retry test near `ack_wait_test.go:1166` would pass if the first offer stayed pending for ever. Observe the first offer time out before accepting the retry.
6. Guard the final conversation read before a notification: save the session there while the record is still unfinished; no notification, session adopted.

## Declined, don't build

- Endless `busy`: it needs records for the same intent to keep finishing four times per look, for ever. The package says busy means look again.
- The bearer-store lock in the pending-join probe: every join poll already takes it, and its holders do no network work.
- Disarming the provider's acknowledge tool during the wait: a tool call is the agent's own act, not attach sending one. If it leaves a record that finishes without a session, point 4 covers it.
- A reset stalled in one local write for over a second past exit, and an offered notification going stale within its 10-second limit.
