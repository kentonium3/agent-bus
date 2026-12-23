# Implementation Plan: Complete next-step commands

**Branch**: `feat/next-step-commands` (working branch `kitty/mission-next-step-commands-01MAD7JA`, PR into `main`) | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/next-step-commands-01MAD7JA/spec.md`

## Summary

Seven places return a command that is incomplete or loses the caller's identity, one notice names a bare command, one refusal suggests deleting evidence, and one enrolment path deletes it. The bus already holds the missing ids at each place.

1. **One file builds the commands.** `internal/contract/nextcommands.go` has one small function per returned command, and the short list of placeholders. The messaging and wake packages call it.
2. **Each refusal passes in what it knows.** The program-address refusal is raised during decoding, before the handler runs. The pipeline has already authenticated the caller by then, so the operation gets an optional step that completes the refusal.
3. **`membership_changed` stops suggesting `--discard`.** The CLI returns a null command and `data.actor: "operator"`. The attempt is recorded as it is today.
4. **One test checks the commands against the real grammar**, from two sources: every builder, and every next-step command in the contract vectors.

## Technical Context

**Language/Version**: Go 1.27
**Primary Dependencies**: Go standard library only; no dependency is added
**Storage**: No store change. No format step, no migration
**Testing**: `go test ./...`; `contract-test validate` on each contract package; `vectorgate --logical-time` for slices 1 and 4a, against a `contractclock` build
**Target Platform**: Linux, macOS and Windows (CI runs all three)
**Project Type**: single Go module (one binary)
**Performance Goals**: 0 extra bus requests per refusal or wake (NFR-002). At most one extra session read inside a transaction that is already open
**Constraints**: closed schemas, frozen vectors and freeze rows (charter P2); mission B and D6 foundations edit nearby code (C-002, C-003)
**Scale/Scope**: about 13 production files, 6 vector files, 4 contract documents, the skill and one guide

## Directive 6 split

| Agent-facing step | Before | After | Class | Tokens |
|---|---|---|---|---|
| Find the conversation, delivery, request or program id for the next command | Agent looks it up | Filled in by the bus | Mechanical, in Go | about +25 to 45 per refusal; saves one read |
| Choose the work outcome | Agent | Agent, shown as `<outcome>` | Judgment | 0 |
| Choose an assignee and write the subject | Agent | Agent, shown as `<assignee>` and `<subject>`; a single addressed session is filled in | Judgment | 0 |
| Choose which message to reply to, when the bus can't know | Agent | Agent, shown as `<message>` | Judgment | 0 |
| Write the body | Agent | Agent, through standard input (`--body-file -`) | Judgment | 0 |
| Know not to run the offered discard | Skill rule | Not offered; `data.actor` is `operator` | Mechanical, in Go | about -20 in the skill |
| Notice an incomplete command | Reviewer | Test | Mechanical, in Go | 0 |

## Design decisions

- **AD-1, builders in `internal/contract`.** Both `internal/messaging` and `internal/wake` import it already, and the CLI test can import it. Alternatives are in research R-1.
- **AD-2, placeholders.** `contract.Placeholders` lists `<outcome>`, `<assignee>`, `<subject>` and `<message>`. Builders write them in single quotes, for example `--outcome '<outcome>'`, because an unquoted one is a shell redirection that can create a file named `--body-file` (reproduced 2026-12-21). The skill tells the agent to replace each one with a single quoted argument. The existing operator placeholders, such as `ROOT` and `<workspace>`, stay as they are and are listed separately in the test.
- **AD-3, completing a decode refusal.** `op.Op` gets an optional `Explain func(*Call, *contract.Refusal) error`. The pipeline calls it when decoding refuses the body, after authorization. Only `message.send` sets it, and it acts only on the `/to/<n>` `program_address` refusal, which is raised after the body's structure has been validated. It runs in `snapshot`, never inside `authorize`, which mission B is rewriting. The order of refusals doesn't change. The result depends on the send: with `relates_to`, no command; for a kind or alias that a program can publish, the program send; for `request`, `reply` or `response`, the same command as the wrong-kind refusal; otherwise no command.
- **AD-4, no caller text.** Builders take ids, a program id and a kind, all already checked against closed patterns or lists. Subject and body are never passed in. An assignee is filled in only after the same visibility checks `work assign` makes: another session, in the caller's project, not departed. The wake reply tool doesn't echo the id it was given.
- **AD-5, `membership_changed`.** `recovery.go` builds this reply itself: the attempt id is set, the command is null and `data.actor` is `operator`. `withAttempt` keeps its signature (C-002). The plain-text output prints the attempt id when a reply has an attempt and no command; until now the discard command was its only printed copy.
- **AD-6, schema.** `refusal_data` is closed, so it gains one optional member, `actor`, with the single value `operator`. The tool schema mirror and its golden file follow. Mission B adds `session_retired` and `fresh_conversation`, and D6 foundations adds `full_roles`, to the same object; whoever lands second combines them.
- **AD-7, project notice.** The notice names the full inspect command, then says to acknowledge the digest that inspect shows. It carries no acknowledge command. The program-scope notice is unchanged.
- **AD-8, `hosted pair`.** Its usage refusal joins two commands with "or", so it can't be run. It becomes one command with both options, `agent-bus hosted pair --root '<root>' --model '<provider>=<model>'`, which the existing shipped-binary test still accepts.
- **AD-9, grammar test.** `parseReturnedCommand` in `internal/cli/returnedcommand_test.go` replaces declared placeholders, splits the command as a shell would and calls the real parser. Mission B reuses it. Parsing alone can't catch a missing optional option that matters, such as `--program`, or a missing `--conversation` that would switch to the operator's credential. So each builder case also names the options that must be present, and each producer's own test asserts the exact command.
- **AD-10, enrolment recovery.** `enrollRecover` skips an acknowledgement that belongs to an earlier session, before it picks the newest candidate. There are two forms: the journal's scope names a session, or the attempt has a continuity predecessor file (`Local.predecessor`), because a rejoin's acknowledgement records no session in the journal. If the predecessor file can't be read, the attempt is skipped too. First-join acknowledgements recover as they do today. *(second form added 2026-12-21, review round 2)*
- **AD-11, removal preview.** For a session caller, the `approval_stale` command includes the caller's `--conversation`. For the operator it stays as it is.

## Charter Check

*Checked before research and again after design. No violations.*

| Principle | Result |
|---|---|
| P1 Deterministic core | The mission moves lookups from the agent into the bus. See the split above |
| P2 Contracts first | `surfaces.md`, `contract-standard.md`, the schema, the vectors and freeze row D111 change with the behaviour |
| P3 One writer | No state is added |
| P6 Honest results | The refusal says who must act. Codes and catalogue text are unchanged |
| P8 Small surfaces | One new file, one optional operation field, one optional schema member |
| P11 Least privilege | NFR-001. Operator commands keep `ROOT`, so no server path is shown to a session |
| P12 Few dependencies | None added |
| P15 Fix forward | No compatibility code is needed. Only the CLI sets `data.actor`, on its own local reply |
| Lean rule | See the test budget |

## Test budget

| Risk | Owning test | Layer |
|---|---|---|
| A returned command misses a required option or has an undeclared placeholder | `returnedcommand_test.go`: every builder, plus every `next_step.command` in the vectors | CLI unit |
| A refusal names the wrong delivery, request, program or conversation | The existing refusal tables in `internal/messaging`, with exact commands | Package unit |
| The wake reply tool or hint names the wrong conversation, or echoes caller text | Existing tables in `internal/wake` | Package unit |
| Following the bus deletes evidence | `recovery_test.go`: null command, `actor`, attempt still pending, id printed in plain text; the existing discard test stays | CLI unit |
| Enrolling again deletes evidence | The existing enrolment recovery fixture, with both forms of an earlier session's attempt | CLI unit |
| A private related message is widened to a program | One case through the HTTP layer: `relates_to` with a program address has no command | API |
| A preview runs as the operator | The existing removal test and `session` vector, for a session caller | Package unit, contract |
| The built binary differs from the contract | The changed vectors, run by `vectorgate` | Contract |

Must-cover security cases: a reply to a request the caller doesn't hold still returns no command; a caller-supplied id or subject never appears in a command. No other tests are added.

## Project Structure

### Documentation (this mission)

```
kitty-specs/next-step-commands-01MAD7JA/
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
internal/contract/nextcommands.go        # new: builders and placeholder list
internal/api/op/op.go, api/pipeline.go   # optional Explain on a decode refusal
internal/messaging/ack.go                # work begin
internal/messaging/messages.go           # work finish, wrong kind, program address
internal/messaging/instruction.go        # project notice
internal/wake/notify.go, tools.go        # wake hint; reply tool; schema mirror
internal/membership/remove.go            # removal preview
internal/cli/recovery.go, render.go      # membership_changed; attempt id in text
internal/cli/enroll_recover.go           # keep session-bound attempts
internal/cli/commands.go                 # hosted pair usage
internal/cli/returnedcommand_test.go     # new: grammar check
internal/install/skills/agent-bus/shared.md
docs/design/, docs/collaboration.md
```

**Structure Decision**: the existing single-module layout. One production file and one test file are new.

## Implementation Concern Map

### IC-01 — Contract text, schema and vectors

- **Purpose**: State the new commands and the `membership_changed` result in the contract before the code changes.
- **Relevant requirements**: FR-001 to FR-007, FR-012 to FR-014, C-001
- **Affected surfaces**: `docs/design/slice-1-contracts/` (`surfaces.md`, `freeze.md` D111, `schemas/common.schema.json`, vectors `messaging`, `program-messaging`, `governance-republish`, `cli`, `session`); `docs/design/state-machines.md`; `docs/design/slice-4a-contracts/` (`surfaces.md`, vector `wake-notify`); `docs/design/contract-standard.md`; the gates in `internal/contracttest/gates`
- **Sequencing/depends-on**: none
- **Risks**: Peers edit `governance-republish`, `program-messaging` and the end of `freeze.md`. Frozen vectors need a recorded gate exception, as D103 did, including the separately pinned `gov-republish-key-reuse`. D111 also needs its generated pin in `freeze-rows.txt`.

### IC-02 — Builders and the grammar check

- **Purpose**: Put the commands and placeholders in one place, with the test that keeps them complete.
- **Relevant requirements**: FR-009, FR-010, NFR-003
- **Affected surfaces**: `internal/contract/nextcommands.go`, `internal/cli/returnedcommand_test.go`, `internal/cli/commands.go`
- **Sequencing/depends-on**: none
- **Risks**: Mission B owns the bare `session join`. The test names it as the only exemption, and fails once it is no longer needed.

### IC-03 — Messaging refusals and the project notice

- **Purpose**: Fill in the ids where messaging refuses or notifies.
- **Relevant requirements**: FR-001, FR-002, FR-004, FR-005, FR-012, NFR-001, NFR-002
- **Affected surfaces**: `internal/messaging/ack.go`, `messages.go`, `instruction.go`; `internal/api/op/op.go`, `internal/api/pipeline.go`
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: `Explain` must not change the order of refusals or run before authorization.

### IC-04 — Wake hint and reply tool

- **Purpose**: Fill in the conversation where the wake channel names a command.
- **Relevant requirements**: FR-003, FR-006
- **Affected surfaces**: `internal/wake/notify.go`, `tools.go`, `testdata/tool-schema-bundles.json`
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: D6 foundations changes `notifyPending`, and both peers regenerate the golden file. Whoever lands second regenerates it.

### IC-05 — Keep the evidence of an uncertain write

- **Purpose**: Stop suggesting the deletion of evidence, and stop enrolment deleting it.
- **Relevant requirements**: FR-007, FR-008, FR-013
- **Affected surfaces**: `internal/cli/recovery.go`, `render.go`, `enroll_recover.go` and their tests
- **Sequencing/depends-on**: IC-01
- **Risks**: Mission B builds on `withAttempt`; its signature stays.
- **Security note for the review brief**: FR-013 fixes a path that deletes evidence. The reviewer must confirm that enrolment never settles an earlier session's attempt in either form, and that first-join recovery still works. *(lead ruling m-u9vqgk9kmwc2rzcs27jk4sp3nc, 2026-12-21: FR-013 and FR-014 stay in this mission; quoted placeholders and `<message>` approved)*

### IC-07 — Removal preview

- **Purpose**: Keep the caller's identity in the preview command.
- **Relevant requirements**: FR-014
- **Affected surfaces**: `internal/membership/remove.go`, vector `session`
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: Mission B also edits `remove.go`.

### IC-06 — Skill and guide

- **Purpose**: Make the agent's text match the bus.
- **Relevant requirements**: FR-011
- **Affected surfaces**: `internal/install/skills/agent-bus/shared.md` (the discard warning, one line on placeholders), `docs/collaboration.md`
- **Sequencing/depends-on**: IC-03, IC-04, IC-05
- **Risks**: Both peers edit other paragraphs of `shared.md`.
