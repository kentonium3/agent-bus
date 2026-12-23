# Tasks: Keep what recovers a committed join

**Mission**: keep-join-recovery-01MAEFH1
**Merge target**: `feat/keep-join-recovery`, then a PR into `main`
**Implementer**: Claude Fable 5.2 (`claude-fable-5-2`). **Reviewer**: Codex `gpt-6.2-astra`, and for WP02 to WP04 also reviewer-renata on Opus. If Codex stops on its safety filter or usage limit, reviewer-renata on Opus takes its place (lead rulings of 2026-12-22). At most two review rounds per package.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Change the join, enrolment and attempt passages in surfaces.md | WP01 |  |
| T002 | Add unfinished_join to the schema | WP01 |  |
| T003 | Change the attempt states | WP01 |  |
| T004 | Add freeze row D117 | WP01 |  |
| T005 | Verify the contract | WP01 |  |
| T006 | Read the facts from a reply (AD-1, AD-2) | WP02 |  |
| T007 | Remove another command's record safely (AD-3) | WP02 |  |
| T008 | Recognize the record by itself (AD-4) | WP02 |  |
| T009 | Clean up joins that are over (AD-5, AD-6) | WP02 |  |
| T010 | Remove a replaced entry (AD-9) | WP02 |  |
| T011 | Clean up after a saved session (AD-10) | WP02 |  |
| T012 | Verify the shared writer | WP02 |  |
| T013 | Refuse the discard (AD-11) | WP03 |  |
| T014 | Name the way on when a cancel is refused (AD-13) | WP03 |  |
| T015 | Change the help | WP03 |  |
| T016 | Write the operator page | WP03 |  |
| T017 | Verify the discard | WP03 |  |
| T018 | Keep the record when a replay is refused | WP04 |  |
| T019 | Replay every record of one join (AD-7) | WP04 |  |
| T020 | Follow the current join (AD-8, agent-bus#298) | WP04 |  |
| T021 | Clean up when the session is live (AD-10) | WP04 |  |
| T022 | Verify enrolment | WP04 |  |
| T023 | Random use of client and server | WP05 |  |
| T024 | A stop between two steps | WP05 |  |
| T025 | What attach relies on (FR-014) | WP05 |  |
| T026 | Run everything and record the results | WP05 |  |

## Order

WP01 → WP02 → WP03 → WP04 → WP05. They run one after another, because WP02 to WP04 change code that calls each other. None of them waits for #260 (context only). After consolidate, `main` is merged into `feat/keep-join-recovery` once, and the attach test for FR-014 is written there (lead ruling `m-ij161lrf768wlrzw4nc8upil2b`).

The smallest useful result is WP01 to WP04 together. WP02 alone keeps records that enrolment would still delete.

## WP01 — Contract text, schema and freeze row

- **Goal**: State in the contract when a record is kept, when it goes, and when a discard is refused, before any product code changes.
- **Priority**: P1
- **Independent test**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `go test ./internal/contracttest/... ./internal/wake/` pass.
- **Prompt**: [tasks/WP01-contract.md](tasks/WP01-contract.md)
- **Dependencies**: none
- **Risks**: #260 changes `surfaces.md`, `freeze.md`, the schema and the tool bundles too, and may land in the middle of this mission. Keep each hunk small and add at the end where the format allows.

T001 Change the join, enrolment and attempt passages in surfaces.md (WP01)
T002 Add unfinished_join to the schema (WP01)
T003 Change the attempt states (WP01)
T004 Add freeze row D117 (WP01)
T005 Verify the contract (WP01)

## WP02 — Keep and remove records on facts

- **Goal**: Make the shared writer remove a record and its credential copy together, and only when the bus has shown that they are no longer needed.
- **Priority**: P1
- **Independent test**: `go test ./internal/cli/` passes, and each new test failed before its fix.
- **Prompt**: [tasks/WP02-keep-and-remove.md](tasks/WP02-keep-and-remove.md)
- **Dependencies**: WP01
- **Risks**: A wrong or stale fact deletes the only way to recover a session. If a reply or a state isn't covered by AD-1, it gives no fact. If you find a case that the plan doesn't have, stop and report it.

T006 Read the facts from a reply (AD-1, AD-2) (WP02)
T007 Remove another command's record safely (AD-3) (WP02)
T008 Recognize the record by itself (AD-4) (WP02)
T009 Clean up joins that are over (AD-5, AD-6) (WP02)
T010 Remove a replaced entry (AD-9) (WP02)
T011 Clean up after a saved session (AD-10) (WP02)
T012 Verify the shared writer (WP02)

## WP03 — Refuse a risky discard and guide the way out

- **Goal**: Refuse the discard that can lose a session, and give the exact command for each way out.
- **Priority**: P1
- **Independent test**: `go test ./internal/cli/` passes. The refused discard sends 0 requests and changes no file.
- **Prompt**: [tasks/WP03-discard-and-cancel.md](tasks/WP03-discard-and-cancel.md)
- **Dependencies**: WP02
- **Risks**: Other discards must not change. Only an acknowledgement of a first join without a saved session is refused.

T013 Refuse the discard (AD-11) (WP03)
T014 Name the way on when a cancel is refused (AD-13) (WP03)
T015 Change the help (WP03)
T016 Write the operator page (WP03)
T017 Verify the discard (WP03)

## WP04 — Recover from every record and follow the current join

- **Goal**: `enroll advance` recovers the session from whichever record created it, and continues with the join that is current on the bus.
- **Priority**: P1
- **Independent test**: The three losses in R-3 of `research.md` recover with one `enroll advance`, against the real server code.
- **Prompt**: [tasks/WP04-enrolment.md](tasks/WP04-enrolment.md)
- **Dependencies**: WP03
- **Risks**: A join of another client must never be continued, replaced or cancelled. The same check must work in every open state.

T018 Keep the record when a replay is refused (WP04)
T019 Replay every record of one join (AD-7) (WP04)
T020 Follow the current join (AD-8, agent-bus#298) (WP04)
T021 Clean up when the session is live (AD-10) (WP04)
T022 Verify enrolment (WP04)

## WP05 — Proof across client, server and attach

- **Goal**: Show that no session is lost in random use or after a stop between two steps.
- **Priority**: P1
- **Independent test**: The random test loses at least one session on `main` and none here.
- **Prompt**: [tasks/WP05-proof.md](tasks/WP05-proof.md)
- **Dependencies**: WP04
- **Risks**: Slow or unstable tests on Windows runners. Use fixed seeds and no real waiting.

T023 Random use of client and server (WP05)
T024 A stop between two steps (WP05)
T025 What attach relies on (FR-014) (WP05)
T026 Run everything and record the results (WP05)
