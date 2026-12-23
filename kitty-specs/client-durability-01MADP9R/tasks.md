# Tasks: Client durability follow-ups

**Mission**: client-durability-01MADP9R
**Merge target**: `fix/client-durability`, then a PR into `main`
**Implementer**: Claude Fable 5.2 (`claude-fable-5-2`). **Reviewer**: Codex `gpt-6.2-astra`, and for WP04 also reviewer-renata on Opus. The implementer never reviews its own work. At most two review rounds per package.
**Start**: only after PR #281 is on `main` (C-003).

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Change the attempt and secret passages in surfaces.md | WP01 |  |
| T002 | Add client_directory to the schema | WP01 |  |
| T003 | Change the attempt states | WP01 |  |
| T004 | Add freeze row D115 | WP01 |  |
| T005 | Verify | WP01 |  |
| T006 | Save the secret file and the proofs durably (AD-1) | WP02 |  |
| T007 | Flush before accepting an unchanged store (AD-2) | WP02 |  |
| T008 | Retire a candidate only when its record is confirmed gone (AD-4) | WP02 |  |
| T009 | Keep a pending renewal when registering again (AD-5) | WP02 |  |
| T010 | Refuse the client's own folders (AD-6, AD-7, AD-8) | WP02 |  |
| T011 | Verify | WP02 |  |
| T012 | Lock before the record is visible (AD-11, agent-bus#283) | WP03 |  |
| T013 | Confirm a saved record before sending it again (AD-3) | WP03 |  |
| T014 | Offer an attempt only while its record exists (AD-9) | WP03 |  |
| T015 | Verify | WP03 |  |
| T016 | Discard in four steps (AD-10) | WP04 |  |
| T017 | Never send a marked record | WP04 |  |
| T018 | Keep the only entry of a waiting join | WP04 |  |
| T019 | Use the same routine for a recovered join | WP04 |  |
| T020 | Settle enrolment under one lock (AD-12) | WP04 |  |
| T021 | Say in the help what a discard gives up | WP04 |  |
| T022 | Run everything and record the results | WP04 |  |

## Order

WP01 → WP02 → WP03 → WP04. They run one after another, because WP02 to WP04 change code that calls each other.

## WP01 — Contract text, schema and freeze row

- **Goal**: State the folder refusal, the clean-up rules, the discard marker and the locking rule in the contract before any product code changes.
- **Priority**: P1
- **Independent test**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `go test ./internal/contracttest/... ./internal/wake/` pass.
- **Prompt**: [tasks/WP01-contract.md](tasks/WP01-contract.md)
- **Dependencies**: none
- **Risks**: Other missions add members to `refusal_data` and rows to the end of `freeze.md`. Keep each hunk small.

T001 Change the attempt and secret passages in surfaces.md (WP01)
T002 Add client_directory to the schema (WP01)
T003 Change the attempt states (WP01)
T004 Add freeze row D115 (WP01)
T005 Verify (WP01)

## WP02 — Durable saves and protected folders

- **Goal**: Save the secret file and the proofs durably, accept a credential already in place only after a flush, and refuse the client's own folders for `--secret-out`.
- **Priority**: P1
- **Independent test**: `go test ./internal/cli/` passes, and each new test failed before its fix.
- **Prompt**: [tasks/WP02-durable-saves-and-folders.md](tasks/WP02-durable-saves-and-folders.md)
- **Dependencies**: WP01
- **Risks**: The flush in T007 is on a path that every store access uses, so a new error can reach any caller. On Windows `syncAttemptDirectory` is a function that does nothing, so tests that replace it must be in the Unix-only file.

T006 Save the secret file and the proofs durably (AD-1) (WP02)
T007 Flush before accepting an unchanged store (AD-2) (WP02)
T008 Retire a candidate only when its record is confirmed gone (AD-4) (WP02)
T009 Keep a pending renewal when registering again (AD-5) (WP02)
T010 Refuse the client's own folders (AD-6, AD-7, AD-8) (WP02)
T011 Verify (WP02)

## WP03 — Attempt lock and honest offers

- **Goal**: Take the attempt lock before the record is visible, confirm a saved record before sending it again, and offer an attempt only while its record exists.
- **Priority**: P1
- **Independent test**: `go test ./internal/cli/` passes, including the replaced concurrency test.
- **Prompt**: [tasks/WP03-attempt-lock-and-offer.md](tasks/WP03-attempt-lock-and-offer.md)
- **Dependencies**: WP02
- **Risks**: Every write command uses this path, and a lock taken twice in one process hangs. If a test hangs, print the goroutine stacks and find the second lock; don't lengthen the time limit.

T012 Lock before the record is visible (AD-11, agent-bus#283) (WP03)
T013 Confirm a saved record before sending it again (AD-3) (WP03)
T014 Offer an attempt only while its record exists (AD-9) (WP03)
T015 Verify (WP03)

## WP04 — Safe discard and enrolment recovery

- **Goal**: Make a discard safe and repeatable at every step, and settle an enrolment recovery under one lock.
- **Priority**: P1
- **Independent test**: `go test ./...` passes, and every discard failure can be finished with the same command.
- **Prompt**: [tasks/WP04-discard-and-enrolment.md](tasks/WP04-discard-and-enrolment.md)
- **Dependencies**: WP03
- **Risks**: This package handles the only copy of a credential. If a case isn't in the plan or the discard table, stop and report it.

T016 Discard in four steps (AD-10) (WP04)
T017 Never send a marked record (WP04)
T018 Keep the only entry of a waiting join (WP04)
T019 Use the same routine for a recovered join (WP04)
T020 Settle enrolment under one lock (AD-12) (WP04)
T021 Say in the help what a discard gives up (WP04)
T022 Run everything and record the results (WP04)
