---
work_package_id: WP01
title: Refuse a cancelled credential at launch
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-009
- FR-010
- FR-014
- NFR-001
- NFR-002
- NFR-003
- NFR-004
- C-001
- C-002
- C-003
- C-004
- C-005
- C-006
- SC-001
- SC-002
- SC-003
- SC-004
planning_base_branch: fix/304-launch-cancelled-credential
merge_target_branch: fix/304-launch-cancelled-credential
branch_strategy: Planning artifacts for this mission were generated on fix/304-launch-cancelled-credential. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/304-launch-cancelled-credential unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/cancelled_credential_test.go
- internal/api/cancelled_credential_acceptance_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/membership/join.go
- internal/membership/seat_join.go
- internal/membership/acknowledge.go
- internal/membership/cancelled_credential_test.go
- internal/membership/hosted_attach_integration_test.go
- internal/wake/supervisor.go
- internal/wake/supervisor_test.go
- internal/wake/launch_attach_test.go
- internal/api/cancelled_credential_acceptance_test.go
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Refuse a cancelled credential at launch

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Objective

A seat launch refuses the credential of a cancelled join, as an ordinary join does. The seat then joins with a new credential, by itself where attach has no saved session. Freeze row: **D118**, reserved by the lead. This package also writes the contract text and row **D119** for WP02 (T002).

**The security property.** Within one conversation and agent:

1. the credential of a cancelled join never opens another join; and
2. no refusal ever makes the client delete the only credential of a join that is still open, or of a session.

The second half needs care because of what the client does. A refused `session.join` with `data.intent.state` `cancelled` and no `choices` tells the client that the credential it sent is dead, and the client deletes every copy of it for the conversation (D117). That reply is a delete order. Below it is called the **named refusal**. A **bare** `state_conflict` has no `data` and no command, and the client deletes nothing.

## Context

Read, in this order: `data-model.md` (the table is the rule), `plan.md` sections 1 to 5, `contracts/launch-join-refusal.md`, and `research.md` R2 to R8.

Names and line numbers in this prompt are from `main` at `c6042ea5`. agent-bus#273 and mission C can move lines. Find the code by name.

## Branch strategy

- Do T002 first and commit it by itself, so that WP02 can be checked against the contract.
- Planning branch and merge target: `fix/304-launch-cancelled-credential`.
- `spec-kitty` allocates the workspace from `lanes.json`. Work only in the workspace that the implement command prints.
- Start: `spec-kitty agent action implement WP01 --agent claude --mission launch-cancelled-credential-01MAF71H`

## Rules for this work package

- `spec.md`, `plan.md`, `data-model.md` and the contract text are ruled. Don't redesign. If one is wrong or can't be built, stop and report it.
- Don't change the client's rule for dropping a credential (`internal/cli/secrets.go`, `internal/cli/join_over.go`), and don't touch seat start, launch or readiness code. If a test shows that one of them must change, stop and report it.
- No new flag, code, schema, vector, stored field or dependency.
- Test first. Show each new test failing for the intended reason before the change, and quote that failure in your report. Tests marked **guard** pass before and after, so say so.
- Order tests by events, not sleeps. No real sleep longer than 1 second.
- On Windows a test must create client state folders with `platform.CreateOwnerOnlyDir`, not `os.MkdirAll`. The `ownerOnlyDirs` helper in `internal/api/attach_wait_acceptance_test.go` does this. A held lock file can't be read there.
- Size rows in `internal/buildgate/gates_test.go` are measured. Run `go test ./internal/buildgate/ -count=1`, set the row to the measured number, and add a short note. Don't golf code to fit.
- Load on this machine: `export GOMAXPROCS=8`, and prefix every suite with `nice -n 19`. Don't repeat a run without a reason.
- Read the exit code and the result line of every package before you call a run green. Never judge from truncated output.
- Don't edit `kitty-specs/` or `.kittify/`. Never touch the live bus, its files or any credential file.
- Stay within `owned_files`. If a test helper elsewhere must change, keep it small and give a one-line reason in the commit body.

---

## Subtask T001: Check the base and write the failing tests

**Purpose**: prove that the base has agent-bus#273, and prove the defect before the fix.

**Steps**:

1. Check that the branch contains the row `| D117 |` in `docs/design/slice-1-contracts/freeze.md`, and that the client drops a credential on a refused `session.join` whose intent is `cancelled` and whose data has no `choices`, even when no saved entry has that intent's ID. If either is missing or different, stop and report it (C-001).
2. Create `internal/membership/cancelled_credential_test.go`. Build seats, launches and intents with the package's existing helpers (`joinStore`, `callMembership`, `mustUpdate`, `mustView`, `refuseMembership`, `saveSeat`, `saveIntent`). Write these tests:

   | # | State | Request | Expected |
   |---|---|---|---|
   | a | A cancelled, no open join | launch join with A's hash, without and with `from_intent` A | named refusal of A; no intent created |
   | b | the same, on a resumed launch with the session's principal | launch join with A's hash | named refusal of A; no intent created |
   | c | A and B cancelled, one hash; both creation orders | poll of B | named refusal of B |
   | d | A cancelled, B open with A's hash, launch waiting | launch join without `from_intent`, and poll of B | `ok` with B |
   | e | as d | poll of A | bare `state_conflict`; A and B unchanged |
   | f | as d, then B is acknowledged | acknowledge | session created |
   | g | as d, then B is cancelled | launch join | named refusal |
   | h | as d, then the launch is released | ordinary join for another role with the hash | bare `state_conflict`; the ID, state and hash of every stored intent unchanged |
   | i | A cancelled; B, an open continuity join with A's hash, waits for approval on a resumed launch | poll, approve, poll | B goes on and finishes |
   | j | the hash belongs to a session (**guard**) | launch join | `state_conflict` that names no cancelled intent |
   | k | A was opened with another base of the same agent | launch join | bare `state_conflict`; no intent created |

   Today's server can create state d by itself: cancel A, then launch again with A's hash. The fixed server can't, so write B to the store.
3. Run them. Expected before the change: a, b, c, h and k fail because the request opens a join or gets no name. State which of the others already pass.

**Files**: `internal/membership/cancelled_credential_test.go` (new).

**Validation**:
- [ ] Each failure is quoted and is for the intended reason.
- [ ] Test h compares stored records, not only the reply.

---

## Subtask T002: Put the contract text and rows D118 and D119 in place

**Purpose**: the contract states the behaviour before the code has it (P2).

**Steps**:

1. In `docs/design/slice-1-contracts/surfaces.md`, find `session.cancel` in the join flow. Add and replace the text exactly as `contracts/launch-join-refusal.md` says. If agent-bus#273 changed the sentences around it, keep its text and fit this text in.
2. Do the same with the text in `contracts/ended-saved-session.md` (agent-bus#305, row D119). WP02 builds that behaviour. This package only puts its text in place.
3. Add the D118 and D119 lines to `internal/contracttest/gates/testdata/freeze-rows.txt` first, and see the gate fail. Then add row D118 to `docs/design/slice-1-contracts/freeze.md` with the ruled text and the links its neighbours have. Add row D119 in the same way.
4. Run `go test ./internal/contracttest/gates ./internal/buildgate -count=1`, and the contract validators the way CI runs them (see `.github/workflows/ci.yml`).

**Validation**:
- [ ] No schema, vector, catalogue or pin changed.
- [ ] D118 cites D117 and doesn't restate its rules.

---

## Subtask T003: The shared refusal rule and the guard

**Purpose**: one rule for both joins, and no join is ever opened with a dead credential.

**Steps**:

1. In `internal/membership/join.go`, add one helper that decides the named refusal. It gets the principal, the conversation's intents, the hash and `from_intent`. In this order:
   1. if any intent with the hash is `pending()`, the answer is none, whatever the request asks for;
   2. otherwise it is a `cancelled` intent with the hash, if the principal is a session or the intent's `Principal.Base` is the caller's credential ID. Prefer the one `from_intent` names.
2. In `join`, replace the existing loop over cancelled intents with the helper. Keep its place: after `checkJoinHash`, before everything else.
3. Add the **guard**: if any `cancelled` intent of the conversation has the hash, refuse with a bare `state_conflict`. It ignores the base, because it names nobody.
   - In `newJoin`, call it first, before `newIntent`.
   - In `rejoin`, call it right after the loop that looks for an open intent to continue, and only if the loop found none (`r.Session == nil`). At the start of `rejoin` it would also refuse test i, because the older cancelled join has the same hash.
   - In both places it comes before any write: `supersedeIntents`, `createIntent`, `saveIntent`.
4. Leave `checkJoinHash` as it is. It covers a session's credential and a restore, and it must stay first: D117 depends on a session's credential never getting the named refusal.

**Edge cases**:
- An `expired` or `superseded` intent with the hash doesn't count. An expired join's credential may be used again (D116).
- `newJoin` is also reached when a pending join with another workspace is replaced. With a cancelled join on the same hash, that request now gets the bare refusal. That is intended.

**Validation**:
- [ ] Tests c, e, h and i pass.
- [ ] Every existing join and rejoin test passes unmodified.
- [ ] Neither the helper nor the guard scans the store again.

---

## Subtask T004: The check in the launch join, with the hosted case

**Purpose**: the defect itself.

**Steps**:

1. In `joinLaunch` (`internal/membership/seat_join.go`), call the helper right after the conversation's intents are loaded. That is after the proof, seat, principal and hash checks, and **before** the `from_intent` check, the resume check and `redeemHostedAttach`.
2. Keep the order of everything else.
3. Add a test to `internal/membership/hosted_attach_integration_test.go` (build tag `hostedintegration`):
   - a hosted seat resumes, and its continuity join waits for approval, so that it can be cancelled. An ordinary resume rotates the session at once and can't be;
   - cancel it, release that launch, and start another resume in the same conversation;
   - join with the cancelled credential and a valid, armed handle: named refusal, no command, handle still valid;
   - join again with the same handle and a new credential: `ok`;
   - the refusal and the stored receipts hold no handle, proof or credential. The successful join's private reply has a `launch_proof` by design.
4. Run it with `go test -tags hostedintegration ./internal/membership -run Hosted -count=1`. Check in `.github/workflows/ci.yml` how CI runs this tag.

**Validation**:
- [ ] Tests a, b, d, f, g, j and k pass, and the hosted test passes.
- [ ] The hosted test fails without the change, because the join is accepted.

---

## Subtask T005: The next command, also for acknowledgements

**Purpose**: every refusal of a cancelled join says something that works.

**Steps**:

1. Give `cancelledJoin` its command from one function. It calls `unboundLaunch(tx, "", conversation)`, which finds the launch that waits for a join in the conversation now:
   - none: `agent-bus session join --conversation <C>`, as today;
   - a terminal seat's: `agent-bus attach --launch-id <L> --conversation <C>`, with **that** launch's ID, in exactly this order (`attachArgs` in `internal/wake/attach.go` accepts no other);
   - a hosted seat's: no command.
   Pass a store error on. Don't turn it into a command.
2. In `acknowledge` (`internal/membership/acknowledge.go`), move the check for a cancelled intent up. It must come right after `ownedAcknowledgementIntent` and need `r.Principal.Base == c.Principal.CredentialID` for a launch intent, before `intentSeat`. Today `intentSeat` looks up the intent's own launch and returns a bare `state_conflict` once that launch is released or replaced. An ordinary intent keeps its present behaviour.
3. Test the commands of a refused join and a refused acknowledgement: terminal, hosted and ordinary; after the launch was released (the ordinary command); and after it was replaced by a resumed launch (the new launch's ID). Test that another base still gets no name.

**Validation**:
- [ ] An ordinary join's and acknowledgement's refusal is byte for byte what it was.
- [ ] A session's acknowledgement never reaches the changed code.

---

## Subtask T006: Attach: one fresh join, and the command in its final message

**Purpose**: nobody has to restart attach after a lost reply and a cancel.

**Steps**, all in `internal/wake/supervisor.go`:

1. In `join`, allow the restart when the conversation has a pending entry at the start, with or without a saved intent ID: `cancellationRestart := state.Pending`.
2. Let the branch for a cancelled join also take a reply to a join that was sent without an ID: `id == pin || pin == ""`. Without this the reply goes to `mintConflict` and `awaitMint`, and attach exits.
3. Keep the other conditions of the restart: the store was read without an error, no session was saved meanwhile (a saved session wins), and `!current.Pending`. D117 can keep an entry, for example while another process holds an acknowledgement's record. Then attach ends.
4. Keep `cancellationRestart = false` after the restart and after the first presented join, so there is one restart at most.
5. When attach ends in this branch, set `s.terminalStep` to the reply's command if it has one, and make the log line say the same. For a launch, no text may tell the reader to run `session join`.
6. In the path with a saved session (`resumeContinuity`, the `cancelled` case, and an initial rejoin that is refused in this way), only set `s.terminalStep` in the same way. Attach still ends there.

**Tests** in `internal/wake/supervisor_test.go` and `internal/wake/launch_attach_test.go`:
- no saved ID, the refusal drops the entry: exactly one more join, sent without `from_intent`;
- the entry is still there after the refusal: attach ends with no more joins (**guard**);
- the fresh join is cancelled too: attach ends, exactly one restart (**guard**);
- a saved session: attach ends, and the command is on stderr and in the final notification;
- the final message for a launch and for an ordinary conversation.

**Validation**:
- [ ] The existing test for a cancelled join with a saved ID passes unmodified.
- [ ] The number of `session.join` requests is asserted in every one of these tests.

---

## Subtask T007: Acceptance tests and the full checks

**Purpose**: prove it with the real client, the real attach and the real server code.

**Steps**:

1. Create `internal/api/cancelled_credential_acceptance_test.go` on the `attachAcceptance` fixture. To launch: configure and start a terminal seat with `f.post`, and write the launch proof to `launches/<launch id>/proof` beside the config file, in owner-only folders. The fixture's agent has machine `example-workstation` and provider `claude_code`. Lose a reply with `f.gate(false, …)` and its `lose` flag.
2. Write these tests:
   1. **Client, launch**: lost reply, cancel, join (one named refusal), join (a new credential hash and a new intent), acknowledge, session saved.
   2. **Client, open join**: the store has cancelled A and open B with one hash while the launch waits. Polling A is refused and B's credential is still saved. B is acknowledged and its session is saved.
   3. **Client, session** (**guard**): the acknowledgement's reply is lost after the session was created. A launch join with that credential is refused, the saved acknowledgement is still there, and replaying it recovers the session.
   4. **Attach, launch and ordinary**: lost reply, cancel, start attach. One refusal, one fresh join with a new hash, the instructions are presented, and after the acknowledgement attach is ready.
   5. **Attach, cancelled twice**: the fresh join is cancelled too. Attach ends, with the launch's command on stderr and in the final notification.
   6. **The command**: take the command from a real refusal, split it, and start attach through `wake.MainWithTiming` with exactly those arguments. Complete the handshake, and see the fresh join.
3. Scan every captured refusal, log line, notification, stderr and stored receipt for the fixture's secrets with the existing helpers (`noSecret`, `know`).
4. Run the full checks once at the end: the suite, `go vet` for Linux, Windows and macOS, `gofmt -l`, `-race` for `internal/membership`, `internal/wake` and the new `internal/api` tests, the `hostedintegration` tests, the contract validators, the vector runs that CI does, and the hygiene check.

**Validation**:
- [ ] Tests 1, 2 and 4 to 6 fail without the product change. Show it by restoring the product files from the base, not by reasoning.
- [ ] No existing test was changed to make room.

---

## Definition of Done

- [ ] All subtasks are done, and each is recorded with `spec-kitty agent tasks mark-status <ID> --status done --mission launch-cancelled-credential-01MAF71H`.
- [ ] Every row of `data-model.md` has a test.
- [ ] Only the four product files (`join.go`, `seat_join.go`, `acknowledge.go`, `supervisor.go`) and the contract text changed, apart from tests and the measured size row.
- [ ] The report lists each test with its failure before the change, or says that it is a guard.
- [ ] The report says what wasn't tested.

## Risks

- **The named refusal at the wrong time.** It deletes credentials. When in doubt, the bare refusal is the safe one.
- **The guard in `rejoin`.** Too early, it stops a resumed launch that waits for approval. Too late, it comes after a write.
- **The restart.** It must depend on the entry being gone, or attach loops on a dead credential.
- **Moved code.** agent-bus#273 and mission C edit nearby files. Merge their text, don't replace it.

## Reviewer guidance

Two reviewers: Codex at high, and reviewer-renata on Opus. Neither may be the model that built it. Name the security property in both briefs.

Check first the three points that no plan reviewer has seen:

1. An open join with the hash suppresses the named refusal for every request, also for a poll of the cancelled join.
2. The guard in `rejoin` comes after the loop, and before any write.
3. The early cancelled check in `acknowledge` keeps the checks of the agent and the base.

Then try to find a sequence of join, cancel, acknowledge, release and resume in which the client deletes the only credential of an open join or a session.
