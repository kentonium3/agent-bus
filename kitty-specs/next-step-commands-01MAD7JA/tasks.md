# Tasks: Complete next-step commands

**Mission**: next-step-commands-01MAD7JA
**Planning/base branch**: feat/next-step-commands
**Merge target**: feat/next-step-commands, then a PR into `main`
**Implementer**: Claude Fable 5.2 (`claude-fable-5-2`), with Opus 5.5 as fallback. **Reviewer**: Codex `gpt-6.2-astra`, high effort. The implementer never reviews its own work. At most two review rounds per package.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Rewrite the contract passages (K-1 to K-3, K-5, K-6, K-8 to K-10) | WP01 |  |
| T002 | Add the optional `actor` member to `refusal_data` (K-4) | WP01 |  |
| T003 | Change the vectors (K-7) | WP01 |  |
| T004 | Add freeze row D111, its pin and the gate exceptions | WP01 |  |
| T005 | Verify the contract packages and gates | WP01 |  |
| T006 | Write the grammar test (red) | WP02 |  |
| T007 | Write the builders and the placeholder list (green) | WP02 |  |
| T008 | Make the `hosted pair` usage command runnable | WP02 |  |
| T009 | Prove the test fails for a missing option | WP02 |  |
| T010 | Complete the begin, finish and wrong-kind commands | WP03 |  |
| T011 | Complete the program-address command after a decode refusal | WP03 |  |
| T012 | Name the full inspect command in the project notice | WP03 |  |
| T013 | Keep the caller's conversation in the removal preview | WP03 |  |
| T014 | Verify the package | WP03 |  |
| T015 | Complete the pending-deliveries hint | WP04 | [P] |
| T016 | Complete the reply tool's refusal | WP04 |  |
| T017 | Update the schema mirror and regenerate the bundle | WP04 |  |
| T018 | Verify the package | WP04 |  |
| T019 | Return no command after `membership_changed` | WP05 | [P] |
| T020 | Print the attempt id in plain text | WP05 |  |
| T021 | Stop enrolment settling an earlier session's attempt | WP05 |  |
| T022 | Verify the package | WP05 |  |
| T023 | Update the skill | WP06 |  |
| T024 | Update the guide | WP06 |  |
| T025 | Run the full suite and record the results | WP06 |  |

## Order

WP01 comes first. WP02 and WP05 can then run at the same time. WP03 and WP04 follow WP02 and can run at the same time. WP06 is last.

## WP01 — Contract text, schema and vectors

- **Goal**: State every new command and the `membership_changed` result in the contract before any product code changes.
- **Priority**: P1
- **Independent test**: `contract-test validate` passes for slices 1 and 4a, and `go test ./internal/contracttest/...` passes.
- **Prompt**: [tasks/WP01-contract.md](tasks/WP01-contract.md)
- **Dependencies**: none
- **Risks**: Peers edit `governance-republish.json`, `program-messaging.json`, `state-machines.md` and the end of `freeze.md`. Keep each hunk small.

T001 Rewrite the contract passages (K-1 to K-3, K-5, K-6, K-8 to K-10) (WP01)
T002 Add the optional `actor` member to `refusal_data` (K-4) (WP01)
T003 Change the vectors (K-7) (WP01)
T004 Add freeze row D111, its pin and the gate exceptions (WP01)
T005 Verify the contract packages and gates (WP01)

## WP02 — Command builders and the grammar check

- **Goal**: Put every returned command of this mission in one file, with a test that keeps them complete.
- **Priority**: P1
- **Independent test**: `go test ./internal/contract ./internal/cli` passes, and dropping an option from a builder fails with the command named.
- **Prompt**: [tasks/WP02-builders-and-grammar.md](tasks/WP02-builders-and-grammar.md)
- **Dependencies**: WP01
- **Risks**: A too-clever shell splitter. Plain words and single quotes are enough.

T006 Write the grammar test (red) (WP02)
T007 Write the builders and the placeholder list (green) (WP02)
T008 Make the `hosted pair` usage command runnable (WP02)
T009 Prove the test fails for a missing option (WP02)

## WP03 — Refusals and notice from the bus

- **Goal**: Fill in the ids at each place where the bus refuses a request or sends the project notice.
- **Priority**: P1
- **Independent test**: The refusal tables in `internal/messaging` and `internal/membership` assert the exact commands and pass.
- **Prompt**: [tasks/WP03-bus-refusals.md](tasks/WP03-bus-refusals.md)
- **Dependencies**: WP01, WP02
- **Risks**: Reading the caller in `Explain` must not renew a lease or write.

T010 Complete the begin, finish and wrong-kind commands (WP03)
T011 Complete the program-address command after a decode refusal (WP03)
T012 Name the full inspect command in the project notice (WP03)
T013 Keep the caller's conversation in the removal preview (WP03)
T014 Verify the package (WP03)

## WP04 — Wake hint and reply tool

- **Goal**: Give the seat complete commands on the wake channel.
- **Priority**: P2
- **Independent test**: `go test ./internal/wake` passes with the full commands asserted.
- **Prompt**: [tasks/WP04-wake-commands.md](tasks/WP04-wake-commands.md)
- **Dependencies**: WP01, WP02
- **Risks**: D6 foundations changes `notifyPending`, and all three missions regenerate the golden file.

T015 Complete the pending-deliveries hint (WP04)
T016 Complete the reply tool's refusal (WP04)
T017 Update the schema mirror and regenerate the bundle (WP04)
T018 Verify the package (WP04)

## WP05 — Keep the evidence of an uncertain write

- **Goal**: Stop the bus suggesting, or enrolment causing, the deletion of an uncertain write's record.
- **Priority**: P1
- **Independent test**: The recovery and enrolment tests show the attempt file still present and pending.
- **Prompt**: [tasks/WP05-keep-evidence.md](tasks/WP05-keep-evidence.md)
- **Dependencies**: WP01
- **Risks**: D6 foundations edits `render.go` and `enroll_recover.go`. Keep the skip self-contained.

T019 Return no command after `membership_changed` (WP05)
T020 Print the attempt id in plain text (WP05)
T021 Stop enrolment settling an earlier session's attempt (WP05)
T022 Verify the package (WP05)

## WP06 — Skill, guide and acceptance

- **Goal**: Make the text agents read match the bus, and show the whole mission working.
- **Priority**: P2
- **Independent test**: The full suite passes, and the skill contains no rule that the bus now makes unnecessary.
- **Prompt**: [tasks/WP06-skill-and-acceptance.md](tasks/WP06-skill-and-acceptance.md)
- **Dependencies**: WP02, WP03, WP04, WP05
- **Risks**: Skill text is easy to grow. The aim is fewer words, not more.

T023 Update the skill (WP06)
T024 Update the guide (WP06)
T025 Run the full suite and record the results (WP06)

