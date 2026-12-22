# Implementation Plan: Directive 6 foundations

**Branch**: `feat/d6-foundations` (working branch `kitty/mission-d6-foundations-01MAD2JM`) | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/d6-foundations-01MAD2JM/spec.md`

## Summary

Two places make agents work out facts the bus already holds. The bus will supply them instead.

1. **Warnings carry a command.** An envelope warning gains an optional `command`. The stale warning uses it: one warning per stale scope, each with the exact inspect command. The inspect reply gives the session its finished acknowledge command.
2. **The join menu is complete and current.** The server works the menu out on every read, and lists each full role with its limit, its holders and who can act. The enrol command keeps the requested role, and the wake menu shows everything the command line shows.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12); no new modules
**Storage**: no server format change and no migration. One new local file per conversation (AD-8). The menu stored on an open join intent is still written but no longer read.
**Testing**: `go test ./...`; contract vectors, schemas and freeze rows under `docs/design/slice-1-contracts/` and `docs/design/slice-4a-contracts/`; CI on Linux, macOS and Windows. Baseline on `6f20c2c5`, 2026-12-21, Linux: 39 packages pass, 0 fail, 2 minutes.
**Target Platform**: the `agent-bus` CLI, controller and wake channel on Linux, macOS and Windows
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: no new request per wake poll; the wake reminder makes one request fewer (NFR-003)
**Constraints**: contracts first (P2); no compatibility layer (P15, C-001); warning commands at most 300 characters, other commands at most 400 (NFR-001)
**Scale/Scope**: `internal/contract`, `internal/api`, `internal/cli`, `internal/membership`, `internal/governance`, `internal/roster`, `internal/messaging`, `internal/install`, `internal/wake` and the contract package

## Engineering Alignment (decisions)

Confirmed by the lead on 2026-12-21 (Decision Moment 01MAD2V0KWV9CDJ9FZ653SEYD3, m-wihqquovjhfmhqac3jgceyupan).

- **AD-1 Warning type.** `contract.Result.Warnings` changes from `[]Code` to `[]Warning{Code, Command string}`, as do the operation hook at `internal/api/op/op.go:117` and `cli.Reply.Warnings`. The envelope writes `command` only when it is not empty. The client's shape (`internal/cli/client.go:182`) accepts it as optional, non-null, at most 300 characters. All other warning producers keep their code and pass no command. The client stops comparing a warning's message with its own catalogue (`internal/cli/client.go:262-265`) and prints the message it received. Without this, a new client would reject an old server's stale warning because the text changes in AD-3, and updating clients first would fail (review B9). The code is still checked against the known list. The client-side warning keeps the received message, so a relayed old warning keeps its own text. The envelope schema stops fixing the stale warning's text, so a client that validates tool output also accepts an old server's reply; the catalogue and vectors still pin what the server sends (R2-5).
- **AD-2 One stale warning per scope.** `internal/api/pipeline.go:138-148` already computes the ordered stale list with each inspect command. It appends one warning per entry instead of one in total. `session.status` keeps `stale_acknowledgements` unchanged.
- **AD-3 Stale text.** The catalogue text becomes "Some of your instructions changed. Run the command to read them, then acknowledge the digest it shows." The same text is pinned in the places listed in K-2. This closes agent-bus#248.
- **AD-4 Inspect returns the acknowledge command.** For a session caller, `governance.inspect` data gains `acknowledge_command`: `agent-bus governance acknowledge --conversation <C> --scope <scope> --digest <digest>`. The scope is always written, including `project`. It is present for every session caller, current or stale. The operator gets no such member. The governance service needs the caller's conversation reference, so the session-scope dependency (`internal/governance/api.go:36`, `internal/api/wire.go:154`) supplies it.
- **AD-5 Reminder.** `internal/wake/poller.go` collects the stale warnings from the inbox read it already makes and builds one reminder line per warning: the message, then the command. `staleReminders` and its extra `session.status` request are deleted. If several pages are read in one poll, the last page's warnings are used. `enroll advance` for a joined session also passes on the warnings from its status read, in structured and text output (review B8). `launch print` is run by the operator and does not pass on a seat's stale warnings.
- **AD-6 Full roles.** Wherever a join menu is returned, the data gains `full_roles`, one entry per published role with holders at or above its limit, ordered like the menu: `{project, role, limit, holders, message, command, approver}`. `command` is `agent-bus session status --project <P>` and `approver` is `operator`. `message` is a fixed sentence: "All slots for <role> in <P> are held (<holders> of <limit>). The limit is an admin setting." The list is present, possibly empty, on every menu, and absent otherwise.
  - The command lists every session in the project that has not left or retired, with its role (`internal/membership/sessions.go:370-372`). The holders of the full role are the entries with that role: slots count idle, working and gone (`internal/membership/choices.go:27`). A two-role test compares session IDs (review B5).
  - The field is optional on the wire: the server sends it on every menu, vectors pin it, and the client treats a missing list as empty. A required field would make a new client reject an old server's join replies (review B6).
  - **Visibility (lead ruling, m-1k84zo09uot8limebjwiay88b7, 2026-12-21).** Any registered agent sees every full role, including in fully occupied projects: names, limits and holder counts only. Everyone on a bus is inside one hat and one trust boundary.
- **AD-7 The menu is always computed.** One function returns the menu (choices and full roles) for an open intent, and every path that returns such a menu calls it: the pinned read (`join.go:368`), a new join (`join.go:337`), a refused or outdated answer (`choices.go:75`, `:115`), a declined offer (`offer.go:172`) and a lost slot (`acknowledge.go:165-179`). Computed choices are not saved. The one exception is an identical keyed retry, which replays its recorded reply as every write does. The next read uses a new key and is current.
- **AD-8 Requested scope is kept.** `next_command` repeats the project and role the caller asked for. The one exception is a command with `--digest`, which cannot be combined with them (`internal/cli/enroll.go:103`); there the remembered scope applies. A caller that named a role is never moved to another one. A caller that named none still defaults to `worker`. *(Superseded 2026-12-22 by the lead's ruling m-bc5j4p5evd2hu29j9gqo8pkovg on the whole-diff review (D6-13): the acknowledgement command now carries the requested scope with `--digest`, and the guard compares the last named project and role; see D107 in slice-1 freeze.md.)*
  - **Requested scope** is the flags if given, each filled in separately, otherwise the scope remembered for the conversation. `enroll advance` records the project and role a caller names before its first request, in a new owner-only file per conversation (`enroll-request`, with its own schema). It survives a lost slot, a killed run, an expiry and a new process, and is removed once a session exists, and on `session leave` and `session cancel` (lead, m-jyqzheprj4vzigwygz17vf1mrc, 2026-12-21). Naming a different scope with no pending join replaces it (round 2, R2-1).
    - It is **not** added to `bearers.json`. That file is shared by every seat on the machine and its shape is closed (`internal/cli/bearers.go:55-79`), so a new member would stop listeners that are still on the old version from reading their credentials.
    - A run with only `--digest`, no remembered scope and a menu in reply stops at the role choice. It never defaults to worker.
  - **Every generated enrol command** carries the requested scope: the project and role boundaries, approval, workspace, restart and `outcome_unknown` (`internal/cli/enroll.go:223`, `:285`). Restart keeps `--wait` and drops the used digest. The first request on the wire stays unscoped (R2-2).
  - **Conflicting scope.** Asking for lead while a worker join is pending refuses with `state_conflict` and today suggests the unscoped command, which continues as worker. It now gives no single command. Its data has two choices: continue the pending join, labelled with its project and role, or cancel it (`session cancel --intent <J>`). For a live session in another role it gives no command. The check runs on the returned intent's scope before any reply is passed on, including a refusal that carries an offer. "Continue" names the project and role it continues. "Cancel" is offered only when the intent ID is known. Offer answers name the offered project and role in their commands, so an old command cannot accept a different offer; the server already refuses a mismatched pair (`internal/membership/join.go:258`) (R2-3).
  - **Cancel then enrol.** A successful `session cancel` clears that intent's local pending entry and remembered scope under the store lock, leaving newer entries alone. Today the entry stays and blocks the next enrolment (R2-4). This changes the frozen rule in `surfaces.md` step 0 (review B2).
  - **Unpublished request.** If the server sent `full_roles` and the requested project or role is neither open nor full, the reply carries the existing `scope_not_found` warning (review N1).
- **AD-9 Enrol output.** `enroll.advance` data gains `full_roles`, limited to the requested project and role when they were given. It also keeps the "Wait to be assigned" choice, which it drops today because it has no command (`enroll.go:338`). Text output prints each full role's message, command and approver.
- **AD-10 Wake menu.** Each choice is rendered as `<number>. <label> (<approver>)` with its command, if any, on the next line. Each full role's message, command and approver follow. An offer's title names the offered project and role. The approval state is shown once too, with the operator's approval command and the choice to wait; today attach shows nothing in that state (review B7). It keeps its present polling interval, which is separate from what decides whether to send again (`internal/wake/supervisor.go:448`, `:532`; R2-9). The acknowledgement state keeps its separate instructions notification. The listener compares only the intent, its scope and the choices when deciding whether to send again, so a changed holder count alone never wakes a seat.

## Charter Check

*GATE: passes. Re-checked after design: passes.*

| Principle | How this plan complies |
|-----------|------------------------|
| P1 Deterministic core | The split is in "Directive 6 split" below. |
| P2 Contracts first | Each changed surface is in [contracts/contract-deltas.md](contracts/contract-deltas.md) and changes before or with its code. |
| P3 One writer | Membership alone computes the menu and stale scopes. Clients render them. |
| P4 State machines | No state or transition is added. |
| P5 Idempotent | An identical retried join still replays its saved result. Each new read uses a fresh key. |
| P6 Honest results | A full role states its reason. A refused join answer returns the current menu. |
| P7 Nothing hidden | Limits and holders become visible where they block someone. |
| P11 Least privilege | A command grants nothing. The holder list needs the operator's own credential. |
| P15 Velocity | No compatibility layer. Clients are updated before the server; the lead plans the rollout. |
| P16 Deletion | Removes `staleReminders` and its request, and the parts of the skill that made agents assemble these commands. |
| Review rule | Codex implements. A Claude model reviews. |
| Lean rule | Edge cases are one-line notes in research.md. |

## Directive 6 split

| Agent-facing step | Bus decides | Agent decides | Tokens, estimated |
|---|---|---|---|
| Stale instructions on a read | Which scopes are stale, in what order, and the command for each | When to act | +40 to 70 per stale scope |
| Inspect | The digest and the finished acknowledge command | Reads and understands the instructions | +50 to 90 |
| Acknowledge | Whether the digest is still current | Whether to accept the instructions | 0; no command to assemble |
| Role is full | That it is full, limit, holders, who can act, and the command | Whether to wait or ask the operator | +60 to 90 per full role shown |
| Next enrol command | Keeps the requested project and role | Nothing | +5 to 10 |
| Wake menu | Numbers, labels, approvers, reasons, and whether anything changed | Which authorized choice to take | +10 to 20 per choice |

## Project Structure

### Documentation (this mission)

```
kitty-specs/d6-foundations-01MAD2JM/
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
internal/
├── contract/            # warning type, envelope, catalogue text
├── api/                 # stale warnings in the pipeline, retry, wiring
├── membership/          # menu, full roles, join paths
├── governance/          # inspect reply
├── cli/                 # client shape, rendering, enrol
├── wake/                # reminder, wake menu, MCP schema mirror
├── roster/ messaging/   # warning type only
├── install/             # warning type; skills/agent-bus/ text
└── contracttest/gates/  # frozen vector exceptions, freeze pins
docs/design/
├── slice-1-contracts/   # schemas, catalogue, surfaces, vectors, freeze
└── slice-4a-contracts/  # wake vectors
```

**Structure Decision**: the existing single Go module. No new package.

## Implementation Concern Map

### IC-01 — Warnings with commands

- **Purpose**: give warnings an exact command and use it for stale instructions, from the server through text output to the wake reminder.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-013, NFR-001, NFR-002, NFR-003
- **Affected surfaces**: `internal/contract/`, `internal/api/`, `internal/governance/inspect.go`, `internal/cli/client.go`, `internal/cli/render.go`, `internal/wake/poller.go`, `internal/wake/tools.go`, every warning producer; envelope, inspect and catalogue contracts; stale vectors
- **Sequencing/depends-on**: none
- **Risks**: the widest change, because the text is pinned in vectors, schemas, the MCP mirror and a gate. Text output for `launch print` sends warnings to stderr and must stay pasteable.

### IC-02 — Server join menu

- **Purpose**: compute the menu on every read and explain full roles.
- **Relevant requirements**: FR-006, FR-007, FR-008, NFR-001
- **Affected surfaces**: `internal/membership/choices.go`, `join.go`, `acknowledge.go`, `offer.go`, `api.go`; join, offer, acknowledge and refusal-data schemas; menu vectors
- **Sequencing/depends-on**: none in logic; shares schemas, the MCP mirror and the gate file with IC-01, so it follows it
- **Risks**: a path that still returns a stored menu. The test enumerates every path in AD-7.

### IC-03 — Enrol and wake menus

- **Purpose**: show the server's menu in full, and keep the requested role.
- **Relevant requirements**: FR-005, FR-009, FR-010, FR-011, SC-003, SC-004, SC-005
- **Affected surfaces**: `internal/cli/enroll.go`, `internal/wake/supervisor.go`; `enroll.advance` schema; `cli-join` and attach vectors
- **Sequencing/depends-on**: IC-02
- **Risks**: enrol and attach must still converge on one menu intent (surfaces.md, convergence rule).

### IC-04 — Skill, contract text and freeze rows

- **Purpose**: make the written contract and the installed skill match the product.
- **Relevant requirements**: FR-012
- **Affected surfaces**: `internal/install/skills/agent-bus/shared.md`, `docs/design/slice-1-contracts/surfaces.md`, `freeze.md`, freeze pins
- **Sequencing/depends-on**: IC-01, IC-02, IC-03
- **Risks**: the row is D107, allocated by the lead on 2026-12-21, and is appended at the end of the table. If the row gate objects to the order, ask the lead rather than renumber (C-005).
