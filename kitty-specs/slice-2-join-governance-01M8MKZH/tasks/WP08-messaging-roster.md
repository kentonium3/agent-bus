---
work_package_id: WP08
title: 'Messaging and roster: acknowledgement gate, instruction_changed, handoff, roster exclusion and selection'
dependencies:
- WP01
requirement_refs:
- FR-006
- FR-008
- FR-008a
- FR-017
- FR-004
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: bc8ab4e87c7b4e5a4cfea81356d01ba231ee1ee6
created_at: '2026-11-30T00:43:30.719409+00:00'
subtasks:
- T038
- T039
- T040
- T041
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent: []
execution_mode: code_change
owned_files:
- internal/messaging/**
- internal/roster/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP08 - Messaging and roster: acknowledgement gate, instruction_changed, handoff, roster exclusion and selection

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make the two read-and-write components that sit beside membership honour acknowledgement standing:
`internal/messaging` refuses the five gated writes with `acknowledgement_required` inside each
write's own transaction, publishes the `instruction_changed` system message when governance
republishes, and keeps the human handoff for `role:operator`; `internal/roster` rechecks standing
on assignment and gives each waiting agent an opaque selection handle for `session.offer`.

## Context

Slice 2 completes governance. A republication marks affected acknowledgements `stale`
(membership), and from then on a session must not act under a policy it has not acknowledged.
Messaging owns the writes that act under the policy, so it owns the gate. It does not own
membership's acknowledgement records (P3: one owner per record family), so it reads standing
through an interface it declares itself, faked in its tests. WP06 implements the membership side
and WP09 wires the real one. No test in this WP may import `internal/membership` or
`internal/governance`.

Design decisions that bind this WP (plan.md "Contract changes" and "Engineering Alignment"):

- **R4 / D4**: gated writes are `message.send`, `message.reply`, `work.assign`, `work.begin`,
  `work.finish`. The check runs inside each write's transaction. The code is
  `acknowledgement_required`: refused, exit 2, HTTP 409, owner `membership`. WP01 adds the Go
  constant in `internal/contract/codes.go` and the code to the 10 response schemas; this WP only
  uses it. The api receipt recheck before a saved receipt is released is WP09's, not this WP's.
- **D6-L-10 / FR-017**: a question to `role:operator` stays the explicit human handoff. The
  frozen vector `msg-operator-handoff` stays unchanged; the new vector (an `operator`-named
  role held by a verified live session) is WP01's.
- **D17 / N2-4**: `project.roster`'s waiting-agent entry carries a selection handle that resolves
  server-side to the displayed waiting intent. Membership resolves it in `session.offer` (WP06).
- **R8 / N2-6**: `project.roster` is the one readiness authority. Peer readiness is visible only
  through the roster behind the `roster` grant. This WP adds no readiness anywhere else.

Folded review criteria for this WP (plan.md "WP criteria (folded findings)", WP08):

1. **Gate in the transaction (R1-13, FR-008).** The standing check runs in each gated write's own
   transaction, so a republication between check and commit cannot slip a write through. Reads,
   `governance.inspect` and `governance.acknowledge` stay allowed, and no read operation ever
   returns the code.
2. **`instruction_changed`, handoff, typed roster exclusion (R1-13, R1-18, FR-006, FR-008a,
   FR-017).** One system message per affected live session, the handoff with zero deliveries,
   and `work.assign` rechecking the assignee's eligibility (current standing included) even with
   the wake-readiness override.
3. **Roster selection handle (N2-4, D17, FR-004).** Opaque, stable for the displayed intent,
   resolved server-side by membership.

Also bound: R1-12 and R1-14 (effective grants and digest are computed at authorization time, so
the interface returns standing computed now, never a cached value); NFR-004 (no secret in any
body or log); public-repo hygiene (placeholders such as `bus.example.test`, no secrets, tokens,
tailnet names or IPs).

## Owned files

- `internal/messaging/**`
- `internal/roster/**`

No sanctioned out-of-map edit is planned for this WP. `internal/core/types.go`
(`core.AgentWaiting`, `core.EligibilityOptions`, `core.NewMessage`), `internal/contract/**`,
`internal/api/**` and every other package are not owned. If something this WP needs is not in the
two owned trees, STOP and ask the orchestrator. In particular do not add a field to
`core.AgentWaiting`; wrap it inside `internal/roster` (T041).

## Branch Strategy

- Planning base: `feat/slice-2-join-governance`. Final merge target: `feat/slice-2-join-governance`.
- Execution worktrees are allocated per computed lane from `lanes.json`; use the worktree the
  implement command prints.
- Never move the mission branch by hand. Never rebase a lane. If asked to "rebase before review",
  merge the mission branch into the lane instead (spec-kitty#7927).
- Implement with:
  `spec-kitty agent action implement WP08 --agent codex --mission slice-2-join-governance-01M8MKZH`

## Read first (WP start)

Confirm each of these in the lane before writing code, because WP01 lands first and may name things
differently than this prompt:

1. `internal/contract/codes.go`: the constant WP01 added for `acknowledgement_required` (this
   prompt writes `contract.CodeAcknowledgementRequired`; use the real name) and its catalogue
   entry in `internal/contract/catalogue.json`.
2. `docs/design/slice-1-contracts/schemas/common.schema.json`: the roster `available_agent`
   definition and the selection-handle definition WP01 added (the member name used in this prompt
   is `selection`; use the real one), the roster exclusion `reasons` enum (the closed list near
   `wake_unknown`), and the `message_sender` component enum.
3. `docs/design/state-machines.md` lines ~100-125 (project acknowledgement text) and the join-intent
   section WP01 edited.
4. How `internal/api/op` runs `Op.Grant` and `Op.Handle`, and whether a handler's refusal rolls the
   transaction back (the `Notifier` comment in `internal/messaging/api.go` mentions "a committing
   refusal"). The tests in T038 assert that a refused gated write leaves no row behind; if a
   refusal can commit partial writes, put the gate first (as planned) and report.

## Subtasks

### Subtask T038: The acknowledgement gate inside each gated write's mutation transaction

**Purpose**: Refuse a gated write from a session whose acknowledgement is not current, atomically
with the write, writing nothing (FR-008, R1-13).

**Steps**:

1. In `internal/messaging/api.go`, declare the standing read interface the same way `Members`,
   `Policy`, `Eligibility` and `StallHook` are declared (consumer-declared, faked in tests):

   ```go
   // Standing is membership's read of one session's acknowledgement standing,
   // computed at the time of the call, never cached (R1-12, R1-14).
   type Standing interface {
       Standing(tx *storage.Tx, sessionID string) (SessionStanding, error)
   }
   type SessionStanding struct {
       Current bool     // effective digest acknowledged and not stale
       Grants  []string // effective grants now (exceptions already applied)
   }
   ```

   Add `Standing Standing` to `Deps` and a `SetStanding(Standing)` beside `SetEligibility` and
   `SetStallHook`. Confirm the exact shape with the orchestrator's WP06 prompt at WP start; if WP06's
   read returns something richer, keep this interface to what messaging needs and let WP09 adapt.
   A nil `Standing` fails closed: the gate returns an internal error ("standing not wired"); it
   never skips the check.

2. Add one helper in a new file `internal/messaging/gate.go`:
   `func (s *Service) requireStanding(c *op.Call, grant string) error`. It calls
   `s.deps.Standing.Standing(c.Tx, c.Principal.SessionID)`. If `!Current`, return
   `contract.Refuse(contract.CodeAcknowledgementRequired)`; the command text comes from the
   catalogue, so do not invent copy here (confirm at WP start whether the refusal needs
   `WithCommand("agent-bus governance inspect")`; take it from the catalogue entry). If `grant` is
   non-empty and not in `Grants`, return `contract.Refuse(contract.CodeForbidden).WithData(data{"capability": grant})`
   (same shape as `msg-forbidden`). Check how `op` already applies `Op.Grant` first; if the pipeline
   already refuses a missing grant before the handler, drop the grant half and keep only the
   standing half so the two cannot diverge.

3. Call the helper as the first mutation-relevant step of each handler, in the same transaction,
   before any record is written and before request-specific refusals that depend on state the gate
   protects, but after the membership check that already returns `not_member`:
   - `send` (`internal/messaging/messages.go` ~252): after the `caller` lookup and
     `membership_changed` check, before the `kind` switch and `resolveRecipients`.
   - `reply` (~340): immediately after `json.Unmarshal`, before the target checks that return
     `reply_target_invalid`, so a stale session learns about standing first. State the choice in the
     commit message and cover it with a test.
   - `assign` (`internal/messaging/work.go` ~51): after the lead check, before the eligibility
     recheck.
   - `begin` (~143) and `finish` (~291): immediately after `json.Unmarshal`, using
     `c.Principal.SessionID`. `begin` and `finish` use `activityPolicy` (`RenewByHandler`); make sure
     a refused gate does not call `workActivity` (no lease renewal for a refused write).
   Do not touch `message.read`, `message.plan`, `message.delivery`, `message.ack`,
   `message.reconcile`, `work.read` or `work.cancel`. (`message.ack` and `work.cancel` are not in
   the gated list; leave them as they are and note it in the commit message.)

4. `replayBegin` (~202) releases a saved result. The api receipt recheck is WP09's. Do not add a
   second gate there; instead read `replayBegin` at WP start and, if it can release a saved
   `begin` result without passing through the api recheck, report it to the orchestrator in the
   hand-back so WP09 covers it.

5. Update the existing tests' wiring: `helpers_test.go` gains `fakeStanding` (same embedded-interface
   pattern as `fakeMembers`) whose default answers `Current: true` with the grants each test already
   uses; every existing test constructs `Deps` with it. No existing assertion changes.

6. Write `internal/messaging/gate_test.go`:
   - one table test over the five gated writes with a stale standing: each returns
     `acknowledgement_required` and, afterwards, the `messages`, `deliveries`, `obligations` and
     inbox rows are byte-for-byte what they were (read via the existing test helpers);
   - the same five with current standing succeed (guards against an always-refuse gate);
   - a standing that flips to stale between two calls in one test refuses the second (the fake
     reads at call time, which pins "computed at authorization time");
   - `message.read`, `message.plan`, `message.delivery` and `work.read` return `ok` for a stale
     session (no read returns the code);
   - a refused `work.begin` or `work.finish` renews nothing (`ActivityFunc` is not called);
   - a nil `Standing` returns an error, not a pass;
   - a missing effective grant in `Standing.Grants` refuses `forbidden` (only if step 2 kept the
     grant half).

**Files**: `internal/messaging/api.go`, `internal/messaging/gate.go` (new, under the owned glob),
`internal/messaging/messages.go`, `internal/messaging/work.go`, `internal/messaging/helpers_test.go`,
`internal/messaging/gate_test.go` (new).

**Validation**: `go test ./internal/messaging/...` passes using only fakes and WP01's code constant;
every pre-existing messaging test is unchanged except for the `Deps` wiring.

### Subtask T039: `instruction_changed`: one system message per affected live session

**Purpose**: When governance republishes, each affected live session receives one system message in
the same transaction (FR-006, R4). The kind `instruction_changed` already exists in the common
schema's message-kind enum.

**Steps**:

1. In a new file `internal/messaging/instruction.go`, add an exported method modelled on
   `PublishAlert` (`internal/messaging/messages.go` ~203):

   ```go
   // PublishInstructionChanged commits one instruction_changed system message
   // for one affected live session inside the caller's transaction.
   func (s *Service) PublishInstructionChanged(tx *storage.Tx, project, session, scope, digest string) (string, error)
   ```

   Governance (WP05) declares the consumer interface it needs and calls this once per affected live
   session; membership (WP06) supplies the affected list. This WP declares nothing in governance
   and imports nothing from it. Use plain strings (no new type in `internal/core`, which is not
   owned). `scope` is `project` or `program:<id>` (the acknowledgement scope key, R1-15).

2. Build the message exactly like `PublishAlert`: `core.NewMessage{Project: project, Kind:
   "instruction_changed", Sender: core.MessageSender{Kind: "system", Component: <component>},
   To: []string{session}, Recipients: []string{session}, Subject: &subject, Body: body}` and
   call `s.publish(tx, ...)`. The sender component must be a value the common schema's
   `message_sender` accepts: read the enum at WP start (`PublishAlert` uses `manager`) and use the
   governance component name if it is there; if the enum lacks one, use the existing value that
   fits and report it, because adding an enum value is a WP01 in-place edit, not yours.

3. Preserve the transaction's change attribution the way `PublishAlert` does:
   `defer tx.Change(tx.CurrentChange())` then `tx.Change(storage.Change{By: "rule", Name:
   "instruction_changed"})` (confirm the `By` vocabulary at WP start; reuse an existing value, do
   not invent one).

4. Body text (short, fixed, no secret): states the scope, the new digest and the inspect command, for
   example `"The instructions for <scope> changed (digest <digest>). Run \"agent-bus governance
   inspect\" to read them, then acknowledge with \"agent-bus governance acknowledge\"."` Confirm the
   inspect command's exact name and flags against WP05/WP09's CLI shapes (`schemas/cli/` from
   WP01); if the CLI form takes required flags, include them. The subject is a short fixed string,
   for example `"Instructions changed"`. Keep the body within the common schema's body bound.

5. Reject a call with an empty session, scope or digest (programming error, return an error; never
   write a half-formed message). Deduplicate nothing here: "one per affected live session" is the
   caller's list; a repeated session in two calls is two messages, and a test says so.

6. `reply` to an `instruction_changed` message must still refuse (`target.Sender.Session == ""`
   path in `reply`); add a test pinning `reply_target_invalid` for it. `send` with kind
   `instruction_changed` stays `request_invalid` (`msg-kind-program`); do not widen `sendKinds`.

7. Tests in `internal/messaging/instruction_test.go`:
   - a publish creates one message of kind `instruction_changed` with sender kind `system`, the one
     recipient, one pending delivery, and a body containing the scope, the digest and the inspect
     command;
   - three sessions published in one transaction give three messages and three deliveries, one each;
   - a transaction that returns an error after the publish rolls the message back (the all-or-nothing
     half of "same transaction"; use the storage test helpers the existing `reconcile_test.go`
     uses);
   - the new message is readable by its recipient through `message.read` and carries no bearer,
     secret or retry key (NFR-004), and the message does not appear for another session;
   - empty arguments are rejected with nothing written.

**Files**: `internal/messaging/instruction.go` (new), `internal/messaging/instruction_test.go` (new).

**Validation**: `go test ./internal/messaging/...` passes with a fake only; the vector for
`gov-republish` (WP01) is exercised end to end by WP10, not here.

### Subtask T040: Human handoff (D6-L-10) and typed roster exclusion on `work.assign`

**Purpose**: Keep the question-to-operator handoff exactly, including when a session holds a role
named `operator`, and make `work.assign` refuse a stale assignee even with the wake-readiness
override (FR-017, FR-008a, R1-13, R1-18).

**Steps (handoff)**:

1. Read `resolveRecipients` (`internal/messaging/messages.go` ~298-312). Today the `role:operator`
   branch returns `choice_required` before `Policy.Role` or `Members.LiveInRole` is consulted, so a
   project role named `operator` with a verified live session cannot change the answer. Keep that
   ordering. The work is to pin it with tests, not to restructure it. Do not change the choice
   payload (`number 1`, the label, `command: nil`, `approver: "operator"`), the pointer
   (`/to/<index>` of the address that named `role:operator`), or `msg-operator-handoff`.

2. Add `internal/messaging/handoff_test.go`:
   - a fake `Policy` that returns an `operator` role entry as found and a fake `Members.LiveInRole`
     returning one verified live session for `operator`; a question to `role:operator` still
     returns `choice_required` with approver `operator` and pointer `/to/0`; the fake `Policy.Role`
     records its calls and the test fails if it was asked about `operator`;
   - the same with the address at index 1 (`[<worker id>, "role:operator"]`), pointer `/to/1`, and
     with `["role:operator", <worker id>]`, pointer `/to/0`;
   - `role_vacant` is never returned for `role:operator`, whether the fake role is vacant, live or
     absent;
   - after each refusal, the messages, deliveries and inbox rows are unchanged (zero new deliveries
     to either recipient, including the worker named alongside the operator);
   - the sender with a stale standing and `role:operator` gets `acknowledgement_required`, not the
     handoff (the gate comes first; this pins the order from T038).

3. If any of these tests fails against the current code, the cause is a real defect: fix it in
   `resolveRecipients` with the smallest change that keeps the existing vectors passing, and say so
   in the commit message. If none fails, record in the commit message that the existing behaviour
   already satisfied FR-017 and the tests are the evidence.

**Steps (roster exclusion)**:

4. Eligibility lives in `internal/roster/eligibility.go`: `Service.Check` calls `evaluate`
   (shared by the roster snapshot and by assignment revalidation). `evaluate` skips the three wake
   reasons when `opts.AllowNotWakeReady` is set. Standing must not be skippable: add a roster-declared
   interface in `internal/roster/api.go`:

   ```go
   // Standing is membership's read of whether a session's acknowledgement is current now.
   type Standing interface {
       Current(tx *storage.Tx, sessionID string) (bool, error)
   }
   ```

   Add `Standing Standing` to `roster.Deps` (nil fails closed with an error, as in T038).

5. In `evaluate`, after the wake block and independent of `AllowNotWakeReady`, append the typed
   reason when `Current` is false. The reason must be a member of the closed exclusion-reason enum in
   `common.schema.json`. WP01 does not name a standing reason in its task list, so at WP start read
   the enum: if a standing reason (for example `acknowledgement_stale`) is present, use it
   verbatim; if the enum has no such value, STOP and ask the orchestrator, because adding one is an
   in-place WP01 schema edit and the exact word is a contract decision. Do not invent a value.
   Keep the reasons slice order deterministic (append after `requirement_unmet`'s position only if
   the enum order says so; the roster tests assert reasons by value, so confirm at WP start whether
   they compare order).

6. In `internal/messaging/work.go` `assign`, the call `s.deps.Eligibility.Check(...,
   AllowNotWakeReady: request.AllowNotWakeReady)` already refuses with `state_conflict` and
   `data.reasons`. Do not add a second standing path in messaging: roster stays the one eligibility
   authority. The only change here is a test (below); the refusal shape stays `state_conflict` with
   `reasons`.

7. Tests:
   - `internal/roster/eligibility_test.go`: with `AllowNotWakeReady: true` and a stale standing,
     `Check` returns the standing reason; with current standing and a ready session it returns none;
     with stale standing and a not-ready session and the override, it returns only the standing reason
     (the override still waives wake, never standing); a gone session still reports `lease_expired`;
   - `internal/roster/roster_test.go`: a stale session appears in `excluded` with the reason and not
     in `eligible`, and the sort of `excluded` is unchanged;
   - `internal/messaging/work_test.go` (or a new `assign_standing_test.go`): `work.assign` to a
     stale worker with `allow_not_wake_ready: true`, using a fake `Eligibility` that returns the
     standing reason, returns `state_conflict` with that reason and writes no message, delivery,
     obligation or not-begun deadline.

**Files**: `internal/messaging/messages.go` (only if a handoff test exposes a defect),
`internal/messaging/handoff_test.go` (new), `internal/roster/api.go`, `internal/roster/eligibility.go`,
`internal/roster/eligibility_test.go`, `internal/roster/roster_test.go`,
`internal/roster/helpers_test.go`, `internal/messaging/work_test.go`.

**Validation**: `go test ./internal/messaging/... ./internal/roster/...` passes; `msg-operator-handoff`'s
expectation (its choice text and pointer) is untouched in `docs/design/slice-1-contracts/vectors/messaging.json`
(you do not edit it; a diff there is a defect in this lane).

### Subtask T041: Roster selection handle for waiting agents (N2-4, D17)

**Purpose**: Let a lead name the waiting intent it saw on its own `project.roster` read, without ever
holding a raw intent id (FR-004, N2-4). The handle is opaque, stable for the displayed intent, and
resolved server-side by membership in `session.offer` (WP06).

**Steps**:

1. Read `internal/roster/roster.go` `roster` (~53-120) and `internal/core/types.go` `AgentWaiting`.
   Today `available` is `[]core.AgentWaiting` from `Sessions.Available(tx, project)`. `core.AgentWaiting`
   has `agent` and `waiting_since` only and is not owned by this WP. Do not edit it.

2. In `internal/roster/api.go`, declare the new read next to the existing interfaces (consumer-declared):

   ```go
   // Selections is membership's read of the project's waiting agents, each with the
   // opaque selection handle that session.offer resolves to the displayed intent.
   // The handle is minted and resolved by membership; roster only carries it.
   type Selections interface {
       Waiting(tx *storage.Tx, project string) ([]WaitingSelection, error)
   }
   type WaitingSelection struct {
       Agent        core.AgentView
       WaitingSince string
       Handle       string
   }
   ```

   Add `Selections Selections` to `Deps`. Remove `Available` from the `Sessions` interface and from
   the `fakeSessions` test helper (the roster no longer calls it), unless WP06's prompt says
   membership still exposes `Available`; confirm at WP start and keep the interface to what roster
   uses. Roster must not compute, parse, hash or validate the handle, and must not know what an
   intent id is.

3. In `internal/roster/roster.go`, replace the `Available` call with `Selections.Waiting` and emit
   each entry with the new member:

   ```go
   type waitingEntry struct {
       Agent        core.AgentView `json:"agent"`
       WaitingSince string         `json:"waiting_since"`
       Selection    string         `json:"selection"` // use WP01's member name
   }
   ```

   The JSON member name must match the `available_agent` definition WP01 wrote exactly (the schema
   is closed: `additionalProperties: false`). Keep the empty-array behaviour (`[]`, not `null`) and
   the order `Selections.Waiting` returned (membership orders it; roster does not re-sort it).

4. Keep `project.roster` the one readiness authority (R8, N2-6): do not add readiness to waiting
   entries, do not add a readiness read anywhere else, and leave `evaluate`'s readiness handling
   exactly as it is. The selection handle appears only in `available`, never in `eligible` or
   `excluded`.

5. Update `rosterShape` only if WP01 changed the request shape (it should not; the roster request is
   `role`, `machine`, `provider`, `capability`). `TestRosterRequestShape` stays green.

6. Tests in `internal/roster/roster_test.go` plus a new `internal/roster/selection_test.go`:
   - the response's `available` entries carry the fake's handle verbatim, per agent, in the fake's
     order;
   - two reads over the same fake data return identical handles (stable for the displayed intent) and
     two different waiting agents carry different handles;
   - the handle appears nowhere outside `available` (marshal the whole result and check `eligible` and
     `excluded` entries have no such member);
   - an empty waiting list yields `[]`;
   - roster does not call anything on the handle: the fake returns a string with characters a parser
     might choke on (still a valid opaque value) and it is passed through untouched;
   - the result validates against WP01's roster response schema with the shape-check helper the
     existing `TestRosterSnapshot` uses (look for `shapetest` / `rosterSchemaBase` in
     `roster_test.go`); confirm the schema id at WP start.

**Files**: `internal/roster/api.go`, `internal/roster/roster.go`, `internal/roster/roster_test.go`,
`internal/roster/selection_test.go` (new), `internal/roster/helpers_test.go`.

**Validation**: `go test ./internal/roster/...` passes with fakes only; the lead-side offer vector
(WP01) and the membership resolution (WP06) are joined by WP09 and exercised by WP10.

## Acceptance commands

Run from the lane worktree:

```
go vet ./...
go test ./...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go run ./cmd/hygiene
```

`gofmt -l .` must print nothing. Run `go run ./cmd/hygiene` before every push. WP-specific:

```
go test -count=1 ./internal/messaging/... ./internal/roster/...
```

`go test ./...` passes with WP01 merged in and without WP05, WP06 or WP09: every cross-owner call is a
fake in these two packages. Note that `go test ./...` can show failures in packages other WPs own while
they are in flight; report them, do not edit them.

## Size budget

Measured on `main` 8df45d9f with `TestSizeGate` (non-test `.go` lines):

- messaging: 1,806 now; this WP adds about 120; expected about 1,926; gate 3,200.
- roster: 258 now; this WP adds about 40; expected about 298; gate 500.

Both fit with room. If either would pass its gate, stop and report to the orchestrator before
pushing. This WP does not touch cli, api, contract or storage, so it does not draw on the shared cli
budget; any request to grow cli goes to the lead first.

## Definition of Done

- T038, T039, T040 and T041 are each complete, recorded with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced, not a checkbox).
- Every gated write refuses a non-current standing with `acknowledgement_required` inside its own
  transaction and writes nothing; reads, `governance.inspect` and `governance.acknowledge` are not
  touched, and no read returns the code (tests prove it).
- `PublishInstructionChanged` commits one system message per call in the caller's transaction and
  nothing on rollback.
- `role:operator` still returns the handoff with zero deliveries, never `role_vacant`, with an
  `operator`-named live role present; `msg-operator-handoff` is untouched.
- `work.assign` refuses a non-current assignee even with `allow_not_wake_ready`, through roster's
  one eligibility path.
- `project.roster`'s `available` entries carry the opaque handle membership minted, matching the
  WP01 schema member exactly; no readiness added elsewhere.
- Every acceptance command above passes; sizes are within their gates; `go run ./cmd/hygiene` is clean.
- Only files under `internal/messaging/` and `internal/roster/` changed (`git diff --stat` against the
  mission branch shows nothing else).
- Commits use `spec-kitty agent safe-commit` (or the runbook's commit command) with each path as a
  separate argument; never `git add -A`.
- The hand-back lists: the real names of the code constant, the selection member and the exclusion
  reason used; any enum value that was missing; the `replayBegin` finding from T038 step 4; and the
  exact method signatures WP06 and WP09 must implement (`Standing`, `Selections`, roster `Standing`,
  `PublishInstructionChanged`).

## Risks

- **Interface names drift from WP05, WP06 or WP09.** Each consumer declares its own interface (P3), so
  a mismatch costs an adapter in WP09, not a compile error here. Mitigation: list the exact
  signatures in the hand-back; keep them minimal.
- **Gate ordering.** Placing the gate before request-specific refusals changes which code a stale
  session sees first. Mitigation: gate immediately after membership, tests pin the order, and the
  choice is stated in the commit message.
- **Missing exclusion reason in the closed enum.** The standing reason is a contract word WP01's task
  list does not name. Mitigation: STOP and ask if absent; never invent.
- **Nil wiring skipping the check.** A forgotten `SetStanding` must fail closed. Mitigation: nil
  returns an error and a test pins it.
- **Handoff regression.** A later reorder of `resolveRecipients` would let an `operator` role capture
  the question. Mitigation: the T040 tests assert `Policy.Role` is never asked about `operator`.
- **A refused write that commits.** If the op pipeline can commit on refusal, a gate placed late could
  leave rows. Mitigation: the gate runs before any write and the tests compare stored rows.

## Reviewer Guidance

The Claude Sonnet per-WP reviewer checks:

1. Every one of the five writes calls the standing check in its own handler before any write, with the
   same transaction (`c.Tx`), and none of the read handlers, `message.ack`, `message.reconcile` or
   `work.cancel` does.
2. A refused gated write leaves messages, deliveries, obligations, inbox and deadline rows exactly as
   they were, and a refused `begin` or `finish` renews no lease.
3. Nil `Standing` fails closed in both packages.
4. `PublishInstructionChanged` mirrors `PublishAlert` (same transaction, change attribution restored),
   uses an enum-valid sender component, carries scope, digest and the inspect command, and exposes no
   secret; `sendKinds` is not widened.
5. `resolveRecipients` still answers `role:operator` before consulting policy or live members; the
   handoff payload, pointers and `msg-operator-handoff` are unchanged; no `role_vacant` for the
   operator; zero deliveries.
6. Roster adds the standing reason after, and independent of, the `AllowNotWakeReady` branch; the
   reason value comes from WP01's enum (not invented); messaging has no second eligibility path.
7. The selection handle is passed through opaquely, appears only in `available`, matches WP01's
   schema member name, and no readiness was added outside `project.roster`.
8. No file outside `internal/messaging/**` and `internal/roster/**` changed; `core.AgentWaiting` is
   untouched; no import of `internal/membership` or `internal/governance`; no new Go module or
   dependency.
9. The WP's tests need only WP01 (code constant, roster schema) and fakes; run `go test
   ./internal/messaging/... ./internal/roster/...` in a lane that has WP01 merged and nothing else.
10. Sizes are within the gates quoted above and the hygiene check is clean (placeholders only, no
    secrets, tokens, tailnet names or IPs).
