---
affected_files: []
cycle_number: 1
mission_slug: keep-join-recovery-01MAEFH1
reproduction_command:
reviewed_at: '2026-12-22T13:16:36Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

# WP03 review, round 1

- Codex gpt-6.2-astra, high: REJECT, five blockers, by reading.
- reviewer-renata on Claude Opus 5.6: REJECT, one blocker, reproduced with the real client and server. Five notes.

## Fix

1. **A store that can't be read for a moment lets the discard through** (both reviewers; `unfinishedJoin` in `recovery.go`, `acknowledgementOwner` in `enroll_recover.go`). The failed read counts as a mark of an earlier session, and the discard then reads the store successfully and deletes the only record. Read the store once in `unfinishedJoin`, return its error, and decide ownership and the saved session on that copy. Split `acknowledgementOwner` so that its body takes a loaded store; its other callers don't change. Red test first: hold the store lock, make the store unreadable, start the discard, restore it, release the lock. The discard must be refused or return the error, and the record must stay.
2. **The help names commands that don't run as printed** (both). Write `agent-bus enroll advance --conversation C` and `agent-bus session cancel --intent J`.
3. **Operator page** (both), wording only:
   - `<A>` is the reference that was given to `--attempt`. With `--json`, the refusal also shows it in `attempt`.
   - After a new registration of the machine, the discard isn't refused any more. If the bus was reset and the machine registered again, try `--discard` before deleting a file. Check this in the code first (`secrets.go`, the base credential's replacement).
   - The copy goes with the client's next join write, or a later one that cleans up; not with every write.
4. **A refused cancel, in the contract** (both). D117 says "a refused one names `enroll advance`". Make it exact: a first send that is refused with a bare `state_conflict`. A replayed cancel names its own `--attempt`, as the general replay rule says; discard that attempt and send the cancel again to get the way on. Align `surfaces.md` if it says more. No code.
5. **Known limits in D117**, one short clause each, and regenerate the pin:
   - A discard with a config folder that doesn't belong to the state folder finds no copy, and deletes the record.
   - A saved session of an older join of the conversation allows the discard of a newer join's record.
6. **Shorter code**: build the reply in `refusedCancel` with `localReply` and `contract.Refuse(...).WithCommand(...)`, without the envelope map. Skip `unfinishedJoin` for a marked record instead of throwing its result away.

## Not to change

- **Codex 2**, a missing copy while the join's entry exists: D117 allows this discard on purpose. Renata found no normal case in which a clean-up leaves the record and the entry but not the copy, and nothing is sent before the copy is saved.
- **Codex 3**, a session saved for another join: D117's rule is for the whole conversation. It takes a replay of an older record by hand, and then an explicit discard of the newer one. Known limit, point 5.
- **Codex 4**, test failures that print the reply: the fixtures hold only made-up values. No real credential can appear.
- **Codex**, a conversation that starts with `--`, and a cancel for a record without any entry: rare, and the first is the same in every printed command.
