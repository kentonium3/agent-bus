# Implementation Plan: Keep what recovers a committed join

**Branch**: `feat/keep-join-recovery` (working branch `kitty/mission-keep-join-recovery-01MAEFH1`, one PR into `main`) | **Date**: 2026-12-22 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/keep-join-recovery-01MAEFH1/spec.md`

## Summary

All code changes are in the client (`internal/cli`). The server doesn't change.

1. **Facts, not guesses.** One function reads a reply and says which joins are over. Records are removed only on that.
2. **Keep on refusal.** A refused replay keeps the record, and enrolment goes on with the join.
3. **Try all.** Enrolment replays every unfinished acknowledgement of the join that this client acknowledged last, newest first.
4. **Follow the current join.** When a poll names another open join, enrolment checks that it is ours and continues with it.
5. **Refuse a risky discard**, with two exact commands.

## Technical Context

**Language/Version**: Go 1.27
**Primary Dependencies**: Go standard library only; no dependency is added
**Storage**: Local client files. No format change, no migration
**Testing**: `go test ./...` on Linux, macOS and Windows; `contract-test validate` on the slice-1 package; tests that need a server run the real server code in process
**Target Platform**: Linux, macOS and Windows (CI runs all three)
**Project Type**: single Go module (one binary)
**Performance Goals**: recovery adds at most 1 request for each unfinished acknowledgement after the first, and 1 to follow the current join (NFR-004)
**Constraints**: closed schemas and freeze rows (charter P2); no server change (C-001); no new stored state (C-002)
**Scale/Scope**: about 6 production files, 1 schema, 3 contract documents, 1 operator page

**Base (C-006).** #260 (context only) has not merged: WP01 to WP04 are approved and WP05 is in progress. This plan is made against its code at 8bc775bb (lane d) and against `main` at 72e2a622. #260 changes `enroll_recover.go`, `client.go` and the attach supervisor, and doesn't touch `secrets.go`, `recovery.go` or `attempts.go`. *(Changed 2026-12-22, lead ruling `m-ij161lrf768wlrzw4nc8upil2b`.)* All packages are built without #260. After consolidate, `main` is merged into `feat/keep-join-recovery` once, and the two versions of the journal scan are joined there. The attach test for FR-014 is written after that merge, before the post-merge review. If #260 isn't on `main` by then, the lead decides.

## Directive 6 split

| Agent-facing step | Before | After | Class |
|---|---|---|---|
| Find out whether a lost acknowledgement created a session | Agent, from repeated refusals | `enroll advance` | Mechanical, in Go |
| Work out which record recovers it | Agent, by trying attempts | `enroll advance` tries them all | Mechanical, in Go |
| Work out which join is current | Agent, from `data.choices` | `enroll advance` follows it | Mechanical, in Go |
| Give up a join | Agent, with a discard that can lose the session | Agent, with `session cancel`, named by the refusal | Judgment, with an exact command |

Token cost: no agent-facing text grows, except one refusal with two commands.

## Design decisions

- **AD-1, which joins are over.** One function takes a complete reply and returns the facts in it (research R-1). It decides this for records and for join entries, with one exception that already exists (`AdoptJoinCandidate`, see AD-9):
  - `data.intent` is `cancelled`, `expired` or `superseded`: that join is over;
  - `data.intent` is in one of the five open states (`offered`, `available`, `choosing_workspace`, `awaiting_approval`, `awaiting_acknowledgement`) and the reply is fresh: every other first join of the conversation is over;
  - anything else, also a state that the client doesn't know: nothing.

  A reply is fresh when the bus didn't mark it as `replayed`. The client's own replay flag isn't enough, because a first send with a reused retry key also gets a saved reply. The function runs in `finish`, for `session.join`, `session.cancel` and a base-bearer `governance.acknowledge`.
- **AD-2, only what was there before.** A fact applies only to a record or an entry that is in `run.store`, the store as the command read it before it sent the request. #285's fix (context only) uses the same snapshot.
- **AD-3, removing another command's record.** The caller holds its own attempt lock, so it tries the other one once (`platform.LockWithin` with a zero timeout). If that fails, another command is working on the record, and it stays. Under the lock it reads the record again, then calls `settle(ref, true)`: record first, then copy.
- **AD-4, recognizing the record.** A record counts as a first join's when its journal scope names no session, it has no proof file, its own copy exists, and no join entry for its intent carries a D111 mark. The join's entry may be gone. The copy gets no new field: `retainAcknowledgement` already saves the proof file when a join replaces the current session, and other code (`replayRotation`, `prepareSecret`, `promote`) would misread a mark on a copy.
- **AD-5, joins that are over.** `dropCancelledJoin` uses the facts from AD-1 instead of reading the reply again. The order is: remove the records (AD-3), then change the entries in one store change by today's rules, which skips every copy whose record still exists. `settle` takes the store lock itself, so it can't run inside that change. `session cancel` gets the same clean-up. It takes only the intent, so the client finds the conversation and the credential from the entry or the record that names it. If neither does (the join's reply was lost, or the join isn't ours), nothing is cleaned up: the next join reuses the credential once, is told that it was cancelled, and that reply cleans up.
- **AD-6, a replay that names its own join as over.** `finish` settles the record and returns the refusal without an attempt. Every other refused replay keeps the record, as today. A first send that is refused is settled as today (research R-6).
- **AD-7, enrolment replays the records of one join.** `enrollRecover` takes the join of the newest record and replays that join's records, newest first, through `replayThen`. A newer record means that this client went on to a newer join, so an older join's record is never replayed while one of a newer join exists.
  - `ok`: save the session, then go to the session step.
  - `choice_required` or `state_conflict`: keep the record (unless AD-6 removed it) and try the next one. The list is read again after each replay, because the reply may have removed other records.
  - Any other reply: end the run with it, as D114 says today.
  - Gone when its lock is free, and not removed by this run: `busy` with the same command, as D114 says today.

  After the last one, enrolment reads the conversation again and goes on to its pending-join step. A list function does the journal scan. #260 moves the same scan into `newestAttempt`; at the merge, `newestAttempt` is built on the list function.
- **AD-8, follow the current join (#298).** If the poll of A is refused and names another open join J, enrolment reads the store again.
  1. An entry for J exists: poll J.
  2. Otherwise poll J with the credential of A's entry. A new internal option on the shared join writer names that entry, as `attach-intent` does for attach. The candidate selection in `prepareSecret` stays in one place. If J is in the workspace step, the poll also carries `choice: use_approved_clone`, which is what tells our credential from another one there (research R-5).
  3. `ok`: the entry gets J's intent, and the run goes on. A refusal: return the first refusal, as today.

  Both requests name J in `from_intent`, so they can never start or replace another client's join. From a different clone, the workspace choice replaces our own join, as the workspace step does today. The run therefore takes the intent from the reply. This happens once per run, within the limit of 5 requests.

  *Changed 2026-12-22 after WP04's review.* Step 2 uses the newest unanswered first `session.join` of the conversation with the same scope as J, if there is one, and otherwise A's entry: a lost join can have a new credential. The later workspace requests of the run name the join in `from_intent` too. The new known limits are in D117.
- **AD-9, remove a replaced entry (#291).** When a join returns `ok` with a fresh "open" fact for J, entries of other first joins of the conversation go, if they were in the snapshot and their record is gone. An entry with `replaces_session` stays, because it can be the only mark of an earlier session *(added 2026-12-22, WP02 review)*. An entry whose record remains stays, because that record needs it. A saved reply or a refusal never removes an entry this way. `AdoptJoinCandidate` stays as it is: attach uses it after a refusal, and only when an entry for the named join exists.
- **AD-10, after the session is saved.** One function, two moments:
  - `finish`, after an acknowledgement returns `ok`: the other records of the same join go. The reply may be a saved one, so it says nothing about other joins.
  - `enrollSession`, once the saved session is live. That means that `wake.status` returned `ok` with a row for this session; a lapsed or retired session gets a refusal, and the run ends there. Every remaining record of a first join of that conversation goes, both acknowledgements and unanswered `session.join` records, with their entries. A live session means that no first join of the conversation is open. The store is read before the request, only what was in it goes, and the same session must still be saved when the entries are changed.

  It costs nothing when there are no such records.
- **AD-11, discard.** In the discard branch of `replayThen`, under the attempt lock: if the record is an unfinished acknowledgement of a first join and no session is saved for the conversation, refuse (see [contract-deltas.md](contracts/contract-deltas.md)). There is no check for "the join is over", because AD-1 has already removed such a record. A record that is already marked `discarded` is cleaned up as today. The internal discard of a recovered join isn't affected: it is a join, not an acknowledgement.
- **AD-12, attach.** No change to attach's code is planned. While it waits, attach sends nothing. The wait ends when the session is saved, the record is gone or the deadline passes, and all three still happen. The replay command that attach shows is still right (research R-4). One test on #260's fixture proves it.
- **AD-13, a refused `session cancel`.** The bus gives the same bare conflict for a join that has joined, expired or been replaced. The refusal then names `enroll advance` for the conversation, which settles all three. If this client has no entry or record for the join, it returns the bare refusal, as today.

*Revised 2026-12-22 after round 1 of the post-plan review (see [review-record.md](review-record.md)).*

## Known limits

- If a newer join is open, an older join's record goes even if that join had a session that has since lapsed. The agent started a new join.
- If the bus's clock moves back, `enroll advance` can follow the wrong join until the clock catches up (#170, context only). The record is kept.
- An older join's record stays while the bus names no open join. The next join removes it.
- If the bus is gone for good or was reset, the record can only be deleted by hand. The operator page says how.
- Recovery can save an older join's lapsed session only if that join's record was locked when the bus named the newer join, and the newer join has no record yet. Rare. `enroll advance` then reports that the session isn't live.
- A record or copy can stay behind when its lock was busy at the moment of the clean-up. The next `enroll advance` with a live session removes it.
- A record without its copy (after a new registration) can't recover anything. Discard removes it, as today.
- An acknowledgement of a join that replaced a session counts as a first join's if its proof file and its join entry are both missing. Rare, for example after `session leave` during such a join. The operator page covers it.
- If this machine's clock steps back between two joins, the older join's record can look like the newest. If the older join is over but no fresh reply has said so, `enroll advance` keeps trying the wrong record. Replaying the right one by hand recovers the session: `governance acknowledge --attempt A`.
- When only a record's copy is left, `enroll advance` with another role is refused, because the copy still shows the old role. Without `--role` it goes on, and that join's reply removes the record.
- If a join succeeds and is saved, and the credential store can't be read right after that, the command reports the local error. Nothing is lost: run the command again.
- A join request that is delayed until a newer session was live and then lapsed can open a join whose record the live clean-up has removed. This client can't finish that join; it ends by cancel or expiry. No session is lost *(lead ruling 2026-12-22, `m-szj4xcezxg05pmlzuxwxwbdzkq`)*.
- An acknowledgement's copy can hold a credential that a later, cancelled join reused. WP04 removes such a record when the bus refuses that credential, so `enroll advance` and `session join` don't stay refused *(added 2026-12-22, WP02's last check)*.
- A retired session that is still saved for the conversation blocks the recovery of a newer join. `session leave` doesn't clear it, and the discard of the newer record is then allowed. Filed as agent-bus#305 *(lead ruling 2026-12-22, `m-d4ir6lcisl10ohk3g2i2cod8b5`)*.
- With two records of one join, attach names only the newest one's replay (#260, context only). `enroll advance` tries both.

## Charter Check

*Checked before research and again after design. No violations.*

| Principle | Result |
|---|---|
| P1 Deterministic core | Every step moves from the agent to the command. See the split above |
| P2 Contracts first | D117, `surfaces.md` and the schema change with the behaviour |
| P3 One writer | The shared writer stays the only one that removes records and entries |
| P4 State machines | No attempt state is added |
| P5 Idempotent | A replay uses the stored key and body. No new acknowledgement is made (C-003) |
| P6 Honest results | A refusal that keeps the record names the attempt; one that removes it doesn't |
| P8 Small surfaces | No new command or option for users |
| P11 Least privilege | No refusal shows a credential, nonce or key (NFR-003) |
| P15 Fix forward | No conversion of old records |
| Lean rule | See the test budget |

## Test budget

Each new test is committed before its fix and fails without it. A row that checks that nothing is removed already passes on `main`, so it shares its fixture with a row where the removal must happen. Tests drive the real commands.

| Risk | Owning test | Layer |
|---|---|---|
| A refused replay loses a session | One table with the real server: held original; refusals for approval and for conflict; one `enroll advance` afterwards | `internal/api` |
| The older of two records is never tried | One case, one run | `internal/api` |
| A stale or replayed reply deletes a newer join's record | One table, checking records **and** join entries: a late "open" reply; `session join --attempt` that gets a saved reply; a first send with a reused retry key; an older cancelled join named after the clock went back; a saved acknowledgement of an older join whose session lapsed | `internal/cli` |
| A record without its credential, or the reverse | One table over the paths in the research (cancel, expiry, same-role rejoin, adoption), each checking both files, plus one row where the record's lock is busy | `internal/cli` |
| An older join's record is replayed, or blocks a later join | One case each: a newer open join; leave and join again after a saved session | `internal/api` |
| The clean-up for a live session removes too much, or nothing | One case with two halves: a live session removes a leftover acknowledgement of another join and an unanswered `session.join` with its entry; a lapsed one removes nothing | `internal/api` |
| Discard loses a session | One table: session not saved, saved, earlier session, other operations. The refused row checks 0 requests and unchanged files | `internal/cli` |
| Giving up a join leaves a record behind, or loses a session | One case each: cancel accepted (record, copy and entry are gone); cancel refused because it joined, then recovered; cancel refused because it expired, with `enroll advance` named | `internal/api` |
| Enrolment repeats a refusal | One table: lost rejoin, lost role choice, workspace step, a join with another credential as the control, and J replaced between the refusal and the check. Each row checks that no join was created or replaced | `internal/api` |
| The old menu entry stays, or one that is needed goes | One case: an entry whose record is gone is removed, one whose record remains stays, and a refusal removes nothing | `internal/cli` |
| Attach stops too early or never | One case on #260's fixture, written after `main` is merged. Before that, WP05 tests what attach relies on: the record stays, and its replay command works | `internal/api` |
| A stop between steps loses something | One table over the published steps of recovery, clean-up and cancel | `internal/cli` |
| Something nobody thought of | One random test with the real client and server and fixed seeds: 200 sequences in CI, 1,000 or more in review. `main` must lose at least one | `internal/api` |

The research tests are kept outside the repository. The random test takes its idea from them, not their code.

## Project Structure

### Documentation (this mission)

```
kitty-specs/keep-join-recovery-01MAEFH1/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/contract-deltas.md
└── tasks.md             # created by /spec-kitty.tasks
```

### Source Code (repository root)

```
internal/cli/
├── attempts.go          # finish: facts, settle, clean-up
├── secrets.go           # joins that are over, replaced entries
├── recovery.go          # discard refusal
├── enroll.go            # follow the current join
├── enroll_recover.go    # replay every record
├── unfinished_ack.go    # from #260, joined with the list function at the merge
└── help.go
docs/design/slice-1-contracts/   # surfaces, freeze, schema
docs/design/                     # state-machines, contract-standard
docs/operator/                   # bus gone for good
internal/api/                    # tests with the real server
```

**Structure Decision**: no new package. One new file in `internal/cli` holds the facts and the removal, if that keeps `secrets.go` readable.

## Implementation Concern Map

### IC-01 — Contract

- **Purpose**: State the rules before the code changes.
- **Relevant requirements**: FR-015, and the text for FR-001 to FR-013
- **Affected surfaces**: `docs/design/slice-1-contracts/`, `docs/design/state-machines.md`, `docs/design/contract-standard.md`, the generated tool schemas
- **Sequencing/depends-on**: none
- **Risks**: D117 must still be free. #260 changes `surfaces.md` and the schema too, so merge it first if it has landed

### IC-02 — Keep, protect and remove

- **Purpose**: Records and copies live and go together, and only on facts.
- **Relevant requirements**: FR-001 (the shared writer), FR-002, FR-003, FR-004, FR-006, FR-007, FR-013, and the clean-up after `session cancel` (FR-009)
- **Affected surfaces**: `internal/cli/attempts.go`, `internal/cli/secrets.go`. It owns the AD-10 function; IC-03 only calls it
- **Sequencing/depends-on**: IC-01
- **Risks**: A wrong or stale fact deletes the wrong record. This is the credential-critical part

### IC-03 — Enrolment

- **Purpose**: Recover from every record, then follow the current join.
- **Relevant requirements**: FR-001 (enrolment), FR-005, FR-008, FR-011, FR-012
- **Affected surfaces**: `internal/cli/enroll.go`, `internal/cli/enroll_recover.go`, `internal/cli/join.go`, and `prepareSecret` in `internal/cli/secrets.go`
- **Sequencing/depends-on**: IC-02
- **Risks**: Keeping records without IC-02 would block enrolment. A join of another client must stay refused

### IC-04 — Discard, help and operator docs

- **Purpose**: Close the last way to lose the session with one command.
- **Relevant requirements**: FR-009 (with AD-13), FR-010, FR-015
- **Affected surfaces**: `internal/cli/recovery.go`, `internal/cli/help.go`, `docs/operator/`
- **Sequencing/depends-on**: IC-02
- **Risks**: Other discards must not change

### IC-05 — Proof across the system

- **Purpose**: Show that nothing is lost in random use, after a stop, and with a running attach.
- **Relevant requirements**: FR-014, NFR-001, NFR-002, NFR-003, NFR-004, NFR-005
- **Affected surfaces**: tests in `internal/api`, `internal/cli` and `internal/wake`
- **Sequencing/depends-on**: IC-03, IC-04
- **Risks**: Slow or unstable tests on Windows runners
