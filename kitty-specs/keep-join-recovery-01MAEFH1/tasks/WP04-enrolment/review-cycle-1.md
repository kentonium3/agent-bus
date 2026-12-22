---
affected_files: []
cycle_number: 1
mission_slug: keep-join-recovery-01MAEFH1
reproduction_command:
reviewed_at: '2026-12-22T14:53:03Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

# WP04 review, round 1

- Codex gpt-6.2-astra, high: REJECT, four blockers, by reading.
- Claude Sonnet 5.6: APPROVE, with notes. 1,200 random sequences with a second client: no session lost, no foreign join continued or cancelled. It confirms Codex's second blocker and recommends the fix.
- Fable 5.2 makes these fixes. Codex and Sonnet check them.

## Fix, red test first where a behaviour changes

1. **A lost join with a new credential isn't followed** (both; FR-011). `enrollFollow` checks the current join with the polled entry's credential only. Choose the source in this order:
   1. an entry that names the current join;
   2. the newest entry of an unanswered first `session.join` of this conversation: no intent, no `replaces_session`, and the same scope as the join that the bus named (both without a scope counts as the same). Not an acknowledgement's copy;
   3. the polled entry.

   Name the source by its attempt reference, chosen again under the store lock. If it's gone by then, stop the check: never send the new credential that `prepareSecret` made. Sonnet tried the rule with the scope; "newest without an intent" alone breaks a working case. Rows: no role, another role, and Sonnet's case (a lost rejoin with the same role that arrived, then a join for another role that never arrived).
2. **The workspace requests don't name the join** (Codex 1; older than this package). After the first reply, the automatic workspace request and the `--wait` poll send our scope without `from_intent`. If another client opened a join in between, they replace it. Send both with `from_intent` of the last good reply, `choice: use_approved_clone` and that join's credential. One helper for these two and for the check in `enrollFollow`, which must also carry the choice when an entry names the join. Row: the other client's join opens during the wait and stays open.
3. **Our own join in the workspace step** (Sonnet C). A second `enroll advance` answers `choice_required` without a next command until the operator approves the clone. If the helper of point 2 makes it possible in a line or two, report the workspace boundary instead (FR-008). If not, leave it and say so; it becomes its own issue.
4. **A newer join that appears between two replays** (Codex 3). When the list is read again and its newest record is newer than the chosen join's and names another join, stop with `busy` and the rerun command. If this run removed the chosen join's records and only older ones remain, go on as today.
5. **`busy` from the check is hidden** (Sonnet A). Keep the first refusal only for `choice_required` and `state_conflict`. Return any other refusal of the check as it is. Align `surfaces.md`.
6. **Two rules have no test that fails** (Sonnet):
   - An older join's record is never replayed: in the existing case, replace the changed instructions with a lost plain `session join`, and assert that the older request isn't sent.
   - The store is read before `wake.status`: one row in the clean-up test.
7. **Shorter**: `replayThen` has only one callback left and it does nothing. Replace it if that saves lines.

## Contract, one edit with the pin

- D117 names the source of the check (point 1) and the pinned workspace requests (point 2).
- Known limits, one short clause each:
  - The delayed join request: "or left" next to "lapsed".
  - The `restart` loop: if another join replaced ours and was cancelled, `enroll advance` keeps answering `restart`; `session join` with project and role ends it.
  - If two unanswered joins of the same scope have different credentials, only the newest is tried.
  - Our own offered join isn't followed after a lost reply; accept or decline it.
  - A plain first join replaces another client's open join of the conversation, as before.
  - Each refused run leaves one more entry while an unanswered join record exists; a live session removes them.

## Not to change

- **Codex 4**, a first join without a name: that is how a join works by contract (`surfaces.md` step 4), and `main` does it at the same rate. FR-012 is about a current join that the client follows. Known limit.
- **Codex**, `session join` as the next command of `restart`: `surfaces.md` says that the next command of a boundary is an `enroll advance` command. Known limit.
- **Codex**, the growing number of entries: harmless and older than this package. Known limit.
