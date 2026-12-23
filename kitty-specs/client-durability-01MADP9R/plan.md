# Implementation Plan: Client durability follow-ups

**Branch**: `fix/client-durability` (working branch `kitty/mission-client-durability-01MADP9R`, PR into `main`) | **Date**: 2026-12-22 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/client-durability-01MADP9R/spec.md`

## Summary

All code changes are in the client (`internal/cli`). *Revised 2026-12-22 after the post-plan review; see research R-8.*

1. **Use the durable save** (`platform.WriteAtomicStrict`, from PR #279) for the secret file and the recovery proofs.
2. **Flush before accepting.** When the store lock is released without a write, the store's folder is flushed first. That one place covers every credential that is already there. A saved record is confirmed before it is sent again, and a record counts as gone only when that is confirmed.
3. **Refuse the client's own folders** for `--secret-out`, with one check used before sending, on recovery and before the write.
4. **Offer an attempt only while its record is usable.** A discard marks the record as `discarded` first, a state the contract already has.
5. **Lock first.** A command takes the attempt lock before its record becomes visible, and enrolment settles under the lock it recovered with.

## Technical Context

**Language/Version**: Go 1.27
**Primary Dependencies**: Go standard library only; no dependency is added
**Storage**: Local client files. No format change, no migration
**Testing**: `go test ./...` on Linux, macOS and Windows; `contract-test validate` on the slice-1 package; `vectorgate --logical-time` for slice 1
**Target Platform**: Linux, macOS and Windows (CI runs all three)
**Project Type**: single Go module (one binary)
**Performance Goals**: 0 added bus requests (NFR-003). One folder flush for each locked store access that changes nothing
**Constraints**: closed schemas and freeze rows (charter P2); no code before PR #281 is on `main` (C-003)
**Scale/Scope**: about 7 production files, 1 schema, 3 contract documents

## Directive 6 split

| Agent-facing step | Before | After | Class |
|---|---|---|---|
| Choose where the secret file goes | Operator, with no warning | Operator; a client folder is refused with the reason and an allowed place | Judgment, with a mechanical check |
| Work out whether an offered attempt still exists | Agent, after a failed command | Offered only when it exists | Mechanical, in Go |
| Finish a partly failed discard | Not possible in some cases | Run the same command again | Mechanical, in Go |

## Design decisions

- **AD-1, durable saves.** `promote` saves the secret file with `WriteAtomicStrict`. The three proof writes in `secrets.go` go through one helper, `Local.savePredecessor(ref, value)`, which also uses it. A failed save already keeps the attempt or stops before sending. The client drops its copy of an issued secret only after this save, so a missing entry means the file is confirmed (FR-005).
- **AD-2, flush an unchanged store.** `withBearersLockedThen` returns early when the callback changes nothing. It will flush the config folder first, through the existing `syncAttemptDirectory` seam (a no-op on Windows, where a failed durable save leaves the old file). A callback error returns as it does today. This covers renewal, registration, join and acknowledgement promotion, `retainAcknowledgement` and `InstallOperator`.
- **AD-3, confirm a record before sending it again.** `sent` is saved only after the last byte is written. If a record's first save failed at its flush, a recovery would send before the record is safe. One helper reads a saved attempt and flushes the attempts folder. `replay` and `seatWrite` both use it, under the attempt lock. If the flush fails, they refuse with `unsafe_location` (`attempts`) and send nothing.
- **AD-4, one test for "the record is gone".** `Local.attemptGone(ref)` is true only if the record is absent (`ErrNotExist`, no other error) or marked `discarded`, and the attempts folder was flushed. `sweepPending` already does this inline. `AdoptJoinCandidate` and `prepareSecret` will use the same helper. If it is false, the old candidate stays.
- **AD-5, registration keeps renewals.** When a registration replaces the base credential, `promote` deletes every pending `session` entry. It will delete only join candidates, which name a conversation. A renewal's entry names none.
- **AD-6, protected folders.** `Local.checkSecretOutput(path)` first compares the file's folder with the config and state folders, then applies today's owner-only check. It compares by file identity (`os.Stat`, `os.SameFile`) along two chains of parents: the path as given, and the deepest existing folder with links resolved. Identity handles letter case. A missing part of the path is skipped. A client folder that doesn't exist yet is compared by its path. Any other error is a refusal. The first run checks before it picks a reference, so a refusal leaves no new file. `replay` and `promote` check again. In `replay` it comes after the discard branch, so a refused attempt can still be discarded, and before anything is sent.
- **AD-7, the refusal.** Code `unsafe_location`. The schema fixes the next-step text to "Repair or move data.path, then re-run.", so the reason and the allowed place go in `data`, which plain output also prints:
  `{"role": "output_file", "path": P, "reason": "client_directory", "choices": [...]}`. The choices use the existing `choice` shape, with a null command and approver `operator`:
  - before sending: "Use a file outside the client's config and state folders, such as one in your home folder."
  - on recovery: "Repair the folder link, then run this attempt again." and "Discard this attempt, then issue a new secret to a file outside the client's config and state folders."

  On recovery the reply also carries the attempt and its command, and the record is unchanged. `path` is left out if it is over the schema's 4096 characters.
- **AD-8, role name.** Today's `--secret-out` refusals send `role: "secret_out"`, which the frozen schema doesn't list. They change to `output_file`, which it does. Other roles outside the list are reported separately.
- **AD-9, failed settlement of a finished command.** `settle` keeps its order: delete the record, confirm, then drop the entry. After an error, `finish` checks the record. If it is still there, the reply is `outcome_unknown` with the attempt, as today. If it is absent, the result is saved and only clean-up is left, so the command returns its own result, and a later sweep drops the entry. A proof file left behind is harmless and stays.
- **AD-10, discard.** One routine, used by `--discard` and for the triggering attempt of a recovered join. It holds the attempt lock:
  1. confirm the credential store (AD-2), so a credential that is already in place can't be lost once the record is marked;
  2. save the record as `discarded`, durably;
  3. drop the attempt's pending entry, unless the entry carries a join intent and is the only place its credential is kept;
  4. delete the record.

  If step 1, 2 or 3 fails, or the record can't be deleted, the discard returns an error, and the same command starts again from step 1. If only the last confirmation fails, it returns `ok`: a record that reappears is already marked.
  - **A marked record is never sent.** `--attempt` on it finishes the clean-up and answers as for an unknown attempt. Rotation, enrolment and handover treat it as missing, and don't change it.
  - **Which entry stays.** An entry with an intent is a join that is waiting for approval, and a poll can hold its only copy. Another place is a second entry with an intent and the same credential (a scoped choice leaves its menu entry there), or the conversation's stored session. If there is one, the discarded entry goes, as today. *(Corrected 2026-12-22, WP04 review: the second entry must also have the same intent. After a choice from the menu succeeds, the bus gives the choice a new intent, and the old menu entry keeps the same credential under the old one. An acknowledgement finds its entry by the intent, so that menu entry can't replace it.)*
  - **An installed credential is never offered to a new join.** `prepareSecret` skips a candidate whose credential is already the conversation's stored session credential, because the bus refuses its hash. This works even if the clean-up failed.
  - **A recovered join returns the older receipt**, unchanged, whatever happens to the clean-up: the result is known and saved. If the triggering record couldn't be marked, one line on stderr gives the `--discard` command. The bus refused that request, so the reply never offers to send it again.
  - **A discard is a decision to give up the attempt.** If the bus already accepted the request and the reply was lost, the discard can remove the only copy of the new credential, as today. The contract says so, and so does the `--help` of each command that creates a credential, so that the operator sees it before choosing (lead ruling m-nbyfh0qkzdm3b34e73144neljz).

- **AD-11, lock first (agent-bus#283).** `executeWriteMode` takes the attempt lock right after it picks the reference, before `prepareSecret` or `recordIntent` makes the record visible. The re-read that followed the old lock is removed, because nothing can change the record any more. The order is attempt lock, then store lock, which `replay` and `seatWrite` already use. Nothing takes an attempt lock while holding the store lock. The seat and hosted paths keep their own locking, including the points where they release the lock.
- **AD-12, enrolment.** `enrollRecover` takes the attempt lock, reads the record again, checks the owner, recovers, checks the owner again and settles, all under that lock. If the record is gone by then, it goes on as if there were none. `replay` is split so that its body can run under a lock its caller holds. *(Corrected 2026-12-22: PR #286, merged as 7796d25c with freeze row D114, already does this on `main`, through `replayThen` and its step that runs before the lock is released. Where the two differ, D114 stands: if another caller has settled the record, enrolment sends nothing and stops with `busy`. What is left for this mission is the marked record: one that is `discarded` when it is read under the lock counts as gone in the same way.)*

## Known limits

Accepted by the lead on 2026-12-22 (m-f32z3c1kw6vox5qsvbnahsq3gc).

- **A client folder whose creation was never confirmed.** If a crash or disk error hits just as the folder is first created, and power is lost before the disk writes it out, everything saved in that new folder is lost: its recovery records, or its credential store.
- **Two seat starts with the same reused retry key.** If a third process recovers the old reference at the same moment, both can run. One start's saved record and proof can then replace the other's, so that start can't be recovered. This exists today, in the seat code.

Accepted by the lead on 2026-12-22 after the WP02 review (m-at9189izqv2gh8jhmcctmwucv2).

- **A client state folder on a network share that drops out, on Windows.** If the share is gone when a record is read and back for the folder check, a record that still exists can count as deleted, and its credential can be dropped. An unreliable share isn't supported.
- **`--secret-out` and a client folder that doesn't exist yet.** The check before the first send misses an output folder that is a dangling link to it, or that names it in another letter case. The check before the write still refuses, the client keeps the secret, and no client file is overwritten.

Accepted by the lead on 2026-12-22 after the WP04 review (m-tox4mb1q5lhqlous659aq6pke2).

- **`enroll advance` can repeat a refusal after a lost menu choice.** It happens when a choice from the menu loses its reply and an unscoped `session join` takes over, whether or not the lost choice is discarded. `enroll advance` then returns `choice_required` (exit 2) with no `next_step.command`, every time. The way out is in `data.choices`: read the instructions with the first command, then run the listed `agent-bus governance acknowledge --conversation C --intent <data.intent.id> --digest <digest>`, then `enroll advance` again. If the choices ask for operator approval, wait for that first. Don't start another unscoped join: it gives up the waiting join. No credential is lost. Tested against the real server code. The cause is agent-bus issue 291.

Added on 2026-12-22 after round 1 of the pre-merge review (see `pre-merge-review.md`).

- **Registering again gives up waiting joins.** `identity register` makes a new agent. A join that is still waiting, including one whose acknowledgement lost its reply, can't be recovered afterwards. Run `agent-bus enroll advance --conversation C` first; the lost reply already offers that command. If it's too late, `enroll advance` starts a new join. If the role is full, the operator can remove the old session, or its lease ends. Same as before this mission.
- **Discarding an issued secret whose file save wasn't confirmed.** If the flush of the output folder failed, the attempt is then discarded and the power fails, the secret file can be lost. Issue a new secret.
- **A half-finished discard can lend its credential to a new join.** If the attempts folder fails one flush and works again, a new join of the same conversation can reuse the credential. The discarded request is never sent.

Added on 2026-12-22 after round 2 of the pre-merge review.

- **`--secret-out` and unusual links.** A link to a missing file in a client folder, or a chain of links through a client folder to a file outside it, is refused without the `client_directory` reason. Nothing is sent or written.
- **`--secret-out` on Windows, in a folder that can't be listed.** An existing output file there may be refused. Use another folder. Found by reading, not tested.

## Charter Check

*Checked before research and again after design. No violations.*

| Principle | Result |
|---|---|
| P1 Deterministic core | The client decides whether an attempt can be offered. See the split above |
| P2 Contracts first | `surfaces.md`, the schema and freeze row D115 change with the behaviour |
| P3 One writer | No state is added |
| P4 State machines | No attempt state is added. `discarded` is already in the schema and `state-machines.md`; the client starts to save it |
| P6 Honest results | Success is reported only for a confirmed save, and uncertainty only when it is real |
| P8 Small surfaces | A few small unexported helpers; no new option |
| P11 Least privilege | Refusals name a path, never a secret or its hash (NFR-002) |
| P15 Fix forward | No compatibility path |
| Lean rule | See the test budget |

## Test budget

Each new test is committed before its fix and fails without it. Tests drive the real commands, not the new helpers. One new seam is needed: a package variable for the store's save, so that a test can make it fail.

| Risk | Owning test | Runs on |
|---|---|---|
| The secret file or a proof is reported saved through the weak fallback | Two rows in the table in `durable_windows_test.go`: a real issuance and `retainAcknowledgement`, each with an existing, open destination. The secret stays recoverable, and the wait ends within 3 seconds | Windows |
| A credential already in place is accepted without a flush | One table: stop at `promoted`, then make the config-folder flush fail. Rows: base renewal, session renewal, registration, joined session, first-join acknowledgement (failure armed after the reply), and a **discard** of the renewal. Each keeps the record, then succeeds once the flush works. The pending list is otherwise empty, so no sweep writes the store | Linux, macOS |
| `InstallOperator` reports success without a flush | One case in the same file | Linux, macOS |
| A saved record is sent before it is confirmed | One table: `--attempt` and `seat start`; 0 requests | Linux, macOS |
| A join candidate is retired on an unconfirmed deletion | One table with both callers | Linux, macOS |
| Registering again deletes a pending renewal | One case: a session renewal loses its reply, the base is registered again, and the renewal is then recovered | All |
| `--secret-out` reaches a client folder | One table: `bearers.json`, an attempt record, a new file in each folder, a link to a **subfolder with a missing part below it**, another letter case where the file system ignores case, and an outside path as the control. Checks 0 requests and unchanged files | All |
| The refusal breaks the contract | The replies before sending and on recovery are validated against the `identity.issue` schema | All |
| The check is skipped on recovery | One case: the folder becomes a link after the attempt is recorded. The attempt is kept and can be discarded | Linux, macOS |
| A deleted attempt is offered | One case: a first-join acknowledgement whose store save fails after the record is deleted. It returns `ok` with no attempt, the session is saved, and a later sweep drops only the copy | Linux, macOS |
| A discard loses a credential, can't be finished, or is sent again | One table through the public `--discard`: a failure at each step, then the same command again. Restarts from the two store images that a power loss can leave after an unconfirmed renewal. Recovering a marked record: 0 requests | Linux, macOS |
| A discard ends a waiting join | One case: poll a waiting join, discard the poll, then acknowledge the same intent. One case: discard a scoped choice, and its menu entry is what stays | All |
| A recovered join hides its result, or blocks the next join | One table: marking fails, and the store clean-up fails. Each returns the older receipt, and the next join sends a new hash | All |
| Another process recovers a record too early | `TestConcurrentJoinDiscardInterrupts` is replaced: a second process starts at `recorded` and must wait. One case for enrolment | All |

The existing `TestAttemptUnlinkSyncsBeforeDroppingSecret` covers FR-013. It changes to a settlement without a discard. No vector is added: the harness can't make a flush fail, and the CLI table owns the folder refusal. A power loss isn't simulated.

## Project Structure

### Documentation (this mission)

```
kitty-specs/client-durability-01MADP9R/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/contract-deltas.md
├── checklists/requirements.md
└── tasks.md             # /spec-kitty.tasks
```

### Source Code (repository root)

```
internal/cli/secrets.go              # AD-1, AD-4, AD-6 to AD-8
internal/cli/bearers.go              # AD-2, the save seam
internal/cli/attempts.go             # AD-3, AD-4, AD-9 to AD-11
internal/cli/recovery.go             # AD-3, AD-6, AD-10, AD-12
internal/cli/enroll_recover.go       # AD-12
internal/cli/seat_attempt.go         # AD-3
internal/cli/help.go                 # AD-10, the --discard warning
internal/cli/*_test.go               # existing files, no new one
docs/design/slice-1-contracts/       # surfaces.md, freeze.md, common.schema.json
docs/design/state-machines.md
```

**Structure Decision**: the existing single-module layout. No production file is added.

## Implementation Concern Map

### IC-01 — Contract text and schema

- **Purpose**: State the refusal, the clean-up rule and the discard marker before the code changes.
- **Relevant requirements**: FR-007 to FR-009, FR-011, FR-012, FR-014, C-004
- **Affected surfaces**: `docs/design/slice-1-contracts/` (`surfaces.md`, `freeze.md` D115, `schemas/common.schema.json`), `docs/design/state-machines.md`, the frozen tool-bundle baseline and the freeze-row pin
- **Sequencing/depends-on**: none
- **Risks**: other missions add members to the same closed object and rows to the end of `freeze.md`. The envelope schema doesn't change.

### IC-02 — Attempt lock and discard

- **Purpose**: Lock before the record is visible, and make a discard safe at every step.
- **Relevant requirements**: FR-011 to FR-016, C-001
- **Affected surfaces**: `internal/cli/attempts.go`, `recovery.go`, `enroll_recover.go`
- **Sequencing/depends-on**: PR #281 on `main`; IC-01
- **Risks**: every write command uses this path. A trial of AD-11 on 2026-12-22 passed all of `internal/cli` except the one test that acts inside the gap.

### IC-03 — Durable saves and flushes

- **Purpose**: Accept a credential, record, folder or deletion only when it is confirmed.
- **Relevant requirements**: FR-001 to FR-006, FR-013, FR-017, NFR-001
- **Affected surfaces**: `internal/cli/secrets.go`, `bearers.go`, `attempts.go`, `recovery.go`, `seat_attempt.go`
- **Sequencing/depends-on**: IC-02 (same files)
- **Risks**: the flush in AD-2 is on a shared path, so a new error can reach every caller. Research R-3 lists them.

### IC-04 — Protected folders

- **Purpose**: Refuse the client's own folders for `--secret-out`.
- **Relevant requirements**: FR-007 to FR-010, NFR-002
- **Affected surfaces**: `internal/cli/secrets.go`, `recovery.go`
- **Sequencing/depends-on**: IC-01, IC-03 (same files)
- **Risks**: Windows junctions, covered in research R-4.
