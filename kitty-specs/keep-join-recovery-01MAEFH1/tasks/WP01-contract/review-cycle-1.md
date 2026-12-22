---
affected_files: []
cycle_number: 1
mission_slug: keep-join-recovery-01MAEFH1
reproduction_command:
reviewed_at: '2026-12-22T09:54:56Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

# WP01 review, round 1: REJECT

Reviewer: Codex gpt-6.2-astra, high, 2026-12-22. Range cc874b7a..0abb85e5. It read the text and compared the schema, bundle and pin; it ran no Go tests.

## Blockers

1. **Recheck under the lock, and all D111 marks.** The clean-up text must say that the CLI reads the record again under its lock and checks again that it is an unfinished acknowledgement of a first join. The first-join rule must name every mark of an earlier session that enrolment step 2 has today, including the retained join journal that names a session, and evidence that can't be read. The same check comes before a discard changes anything.
2. **General rules against D117.** These still say that every refused replay keeps the record or returns an `attempt`: the envelope table and the replay rules in `contract-standard.md`, the new bullet there ("kept after every refused replay"), and the attempt diagram and the line near the end of `state-machines.md`. Qualify them with D117. The new bullet also leaves out the clean-up after another record of the join saves the session. In enrolment step 2, first decide from the "join is over" facts whether the record stays, then from the code whether the run goes on. A fresh reply that names another open join also proves that the record's join is over.

## Notes to fold in

3. The D116 expiry paragraph says that an acknowledgement's entry stays. Qualify it. State the order once for expiry and cancellation: records first, then all entries in one update, and a copy whose record remains stays.
4. Step 4: "never start a join" is too strong. From another clone, the workspace choice can replace this client's own join, so the run goes on with the ID in the reply. Say that the limit of 5 requests is for the automatic progression, not for the replays of step 2.
5. Prospective secrets: name attach's own adoption after a refusal as the exception. Leave attach's waiting text for the merge with agent-bus#260.
6. D117: "until it catches up" is right only for the bus's clock. For this machine's clock, name the manual replay (`governance acknowledge --attempt A`). Add the accepted case where an older join's record that was locked recovers a lapsed session. Instead of "closes the case" for agent-bus#272, say that it preserves the client's recovery after a refused replay, and that the server side stays open there.
7. From the implementer's report: "Losing the local attempt record never blocks restart or rejoin" in `state-machines.md` isn't true for a first join whose acknowledgement was committed. Correct that sentence.
