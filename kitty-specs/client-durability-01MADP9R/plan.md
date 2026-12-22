# Implementation Plan: Client durability follow-ups

**Branch**: `fix/client-durability` (working branch `kitty/mission-client-durability-01MADP9R`, PR into `main`) | **Date**: 2026-12-22 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/client-durability-01MADP9R/spec.md`

## Summary

All changes are in the client (`internal/cli`), plus one refusal text in `internal/contract`.

1. **Use the durable save** (`platform.WriteAtomicStrict`, from PR #279) for the secret file and the recovery proofs.
2. **Flush before accepting.** When the store lock is released without a write, the store's folder is flushed first. That one place covers every credential that is already there. The secret file, the attempts folder on recovery, and the "record is absent" checks get their own flush.
3. **Refuse the client's own folders** for `--secret-out`, with one check used before sending, on recovery and before the write.
4. **Judge clean-up by the record.** After a failed settlement, the client offers the attempt only if its record is still there. A discard first makes its pending entry collectable, so a later sweep can always finish the job.

## Technical Context

**Language/Version**: Go 1.27
**Primary Dependencies**: Go standard library only; no dependency is added
**Storage**: Local client files. No format change, no migration
**Testing**: `go test ./...` on Linux, macOS and Windows; `contract-test validate` on the slice-1 package; `vectorgate --logical-time` for slice 1
**Target Platform**: Linux, macOS and Windows (CI runs all three)
**Project Type**: single Go module (one binary)
**Performance Goals**: 0 added bus requests (NFR-003). One folder flush for each locked store access that changes nothing
**Constraints**: closed schemas and freeze rows (charter P2); no code before PR #281 is on `main` (C-003)
**Scale/Scope**: about 5 production files, 1 schema, 2 contract documents

## Directive 6 split

| Agent-facing step | Before | After | Class |
|---|---|---|---|
| Choose where the secret file goes | Operator, with no warning | Operator; a client folder is refused with the reason and an allowed place | Judgment, with a mechanical check |
| Work out whether an offered attempt still exists | Agent, after a failed command | Offered only when it exists | Mechanical, in Go |
| Finish a partly failed discard | Not possible in one case | Run the same command again | Mechanical, in Go |

## Design decisions

- **AD-1, durable saves.** `promote` saves the secret file with `WriteAtomicStrict`. The three proof writes in `secrets.go` go through one helper, `Local.savePredecessor(ref, value)`, which also uses it. A failed save already keeps the attempt or stops before sending.
- **AD-2, flush an unchanged store.** `withBearersLockedThen` returns early when the callback changes nothing. It will flush the config folder first, through the existing `syncAttemptDirectory` seam (a no-op on Windows, where a failed durable save leaves the old file). A callback error returns as it does today, with no flush. This covers renewal, registration, join and acknowledgement promotion, `retainAcknowledgement` and `InstallOperator`. Alternatives are in research R-2.
- **AD-3, flush the secret file.** When an issuance is recovered and its pending entry is gone, `promote` checks the file as today, then flushes its folder before it returns.
- **AD-4, flush the attempts folder on recovery.** The `sent` state is saved only after the last byte is written. If the first save of a record failed at its flush, a recovery would send before the record is safe. `replay` flushes the attempts folder after it reads the record and before it sends. A failed flush refuses with `unsafe_location` (`attempts`), and sends nothing.
- **AD-5, one test for "the record is gone".** `Local.attemptGone(ref)` is true only if the record is absent and the attempts folder was flushed. `sweepPending` already does this inline. `AdoptJoinCandidate` and `prepareSecret` will use the same helper. If it is false, the old candidate stays.
- **AD-6, protected folders.** `Local.checkSecretOutput(path)` first applies today's owner-only check. It then compares the file's folder, and each folder above it, with the config and state folders by file identity (`os.Stat` and `os.SameFile`). It does this along the path as given and along the path with links resolved. Identity handles letter case and links. A folder that doesn't exist yet is skipped, and its existing parents are still checked. `prepareSecret`, `replay` and `promote` all call it. In `replay` it runs before anything is sent, and the attempt is unchanged.
- **AD-7, the refusal.** Code `unsafe_location`, with `data` `{"role": "output_file", "path": <path>, "reason": "client_directory"}`. The plain-text output doesn't show `data`, so the reason and the allowed place must also be in the next-step text. `RefusalEnvelope` chooses that text from the reason, as it already does for `restart_required`:
  > data.path is inside the client's config or state folder. Use a file outside both, such as one in your home folder. For a saved attempt, repair the folder link. Then re-run.

  On recovery the reply also carries the attempt and its command. `withAttempt` keeps this text.
- **AD-8, role name.** Today's `--secret-out` refusals send `role: "secret_out"`, which the frozen schema doesn't list. They change to `output_file`, which it does.
- **AD-9, failed settlement.** `settle` keeps its order and its errors. After an error, `finish` and discard look for the record:
  - record present: as today, `outcome_unknown` with the attempt (or the discard's error);
  - record absent: the result is saved and only clean-up is left, so the command returns its own result. The pending entry stays until a later sweep confirms that the record is gone.
- **AD-10, discard.** A sweep never collects an entry that carries a join intent. So a discard first clears the intent in the store while the record still exists, then settles as today. If that first save fails, the record is still there and the same command works again. No new state is needed. Running discard on an attempt that settled earlier is still refused as unknown, so it can't remove a join that is waiting for approval.

## Charter Check

*Checked before research and again after design. No violations.*

| Principle | Result |
|---|---|
| P1 Deterministic core | The client decides whether an attempt can be offered. See the split above |
| P2 Contracts first | `surfaces.md`, the schema and freeze row D115 change with the behaviour |
| P3 One writer | No state is added |
| P4 State machines | No attempt state is added |
| P6 Honest results | Success is reported only for a confirmed save, and uncertainty only when it is real |
| P8 Small surfaces | Three small unexported helpers; no new option |
| P11 Least privilege | Refusals name a path, never a secret or its hash (NFR-002) |
| P15 Fix forward | No compatibility path |
| Lean rule | See the test budget |

## Test budget

Each new test is committed before its fix and fails without it.

| Risk | Owning test | Runs on |
|---|---|---|
| The secret file or a proof is reported saved through the weak fallback | Two rows added to the table in `durable_windows_test.go` | Windows |
| A credential already in place is accepted without a flush | One table: stop at `promoted`, recover with the config-folder flush failing, expect an uncertain result and the record kept; then recover with it working. Rows: base renewal, session renewal, registration, join | Linux, macOS |
| `InstallOperator` reports success without a flush | One case in the same file | Linux, macOS |
| A secret file already in place is accepted without a flush | One case: stop after the pending entry is dropped, with the file's folder flush failing | Linux, macOS |
| A recovery sends before its record is safe | One case: the attempts-folder flush fails, 0 requests are sent | Linux, macOS |
| A join candidate is retired on an unconfirmed deletion | One table with both callers | Linux, macOS |
| `--secret-out` reaches a client folder | One table: `bearers.json`, an attempt record, a new file in each folder, through a link, in a folder that doesn't exist yet; different letter case where the file system ignores case; an outside path as the control. Checks 0 requests, unchanged files, the reason and the text | All |
| The same on recovery | One case: the folder becomes a link after the attempt is recorded | Linux, macOS |
| A deleted attempt is offered | One case: the store save fails after the record is deleted. The command returns `ok` with no attempt, and a later sweep removes the entry | Linux, macOS |
| A discard can't be finished | One case with a join intent, failing at each step | Linux, macOS |

The existing `TestAttemptUnlinkSyncsBeforeDroppingSecret` covers FR-013. No vector is added: the harness can't make a flush fail, and the folder refusal is owned by the CLI table. A power loss isn't simulated.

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
internal/cli/secrets.go              # AD-1, AD-3, AD-5, AD-6, AD-8
internal/cli/bearers.go              # AD-2
internal/cli/attempts.go             # AD-5, AD-9, AD-10
internal/cli/recovery.go             # AD-4, AD-6, AD-9, AD-10
internal/contract/envelope.go        # AD-7
internal/cli/durable_unix_test.go, durable_windows_test.go, secrets_test.go
docs/design/slice-1-contracts/       # surfaces.md, freeze.md, common.schema.json
```

**Structure Decision**: the existing single-module layout. No production file is added.

## Implementation Concern Map

### IC-01 — Contract text and schema

- **Purpose**: State the refusal and the clean-up rule before the code changes.
- **Relevant requirements**: FR-007, FR-008, FR-009, FR-011, FR-012, C-004
- **Affected surfaces**: `docs/design/slice-1-contracts/` (`surfaces.md`, `freeze.md` D115, `schemas/common.schema.json`), the tool schema mirror and the gates' frozen lists
- **Sequencing/depends-on**: none
- **Risks**: other missions add members to the same closed object and rows to the end of `freeze.md`.

### IC-02 — Durable saves and flushes

- **Purpose**: Accept a credential, secret file or deletion only when it is confirmed.
- **Relevant requirements**: FR-001 to FR-006, FR-013, NFR-001
- **Affected surfaces**: `internal/cli/secrets.go`, `bearers.go`, `recovery.go`
- **Sequencing/depends-on**: PR #281 on `main`
- **Risks**: the flush in AD-2 is on a shared path, so a new error can reach every caller. Research R-3 lists them.

### IC-03 — Protected folders

- **Purpose**: Refuse the client's own folders for `--secret-out`.
- **Relevant requirements**: FR-007 to FR-010, NFR-002
- **Affected surfaces**: `internal/cli/secrets.go`, `recovery.go`, `attempts.go` (`withAttempt`), `internal/contract/envelope.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: Windows junctions, covered in research R-4.

### IC-04 — Clean-up after deletion

- **Purpose**: Never offer a deleted attempt, and let a discard finish.
- **Relevant requirements**: FR-011 to FR-013, C-001
- **Affected surfaces**: `internal/cli/attempts.go`, `recovery.go`
- **Sequencing/depends-on**: IC-02 (shared helper)
- **Risks**: clearing the intent early must not affect an attempt that isn't being discarded.
