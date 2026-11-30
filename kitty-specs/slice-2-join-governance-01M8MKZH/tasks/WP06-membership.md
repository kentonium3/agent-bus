---
work_package_id: WP06
title: 'Membership: offer, cancel, workspace choice, acknowledgement standing, digest recheck, own readiness'
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-004
- FR-005
- FR-008
- FR-009
- FR-009a
- FR-011
- FR-012
- FR-019
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: 4422d9d35a12b8dbc82d11dd5a9f4e38b9dad68b
created_at: '2026-11-30T00:41:34.771367+00:00'
subtasks:
- T029
- T030
- T031
- T032
- T033
- T034
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/offer.go
- internal/membership/offer_test.go
- internal/membership/cancel.go
- internal/membership/cancel_test.go
- internal/membership/standing.go
- internal/membership/standing_test.go
- internal/membership/readiness.go
- internal/membership/readiness_test.go
execution_mode: code_change
owned_files:
- internal/membership/acknowledge.go
- internal/membership/acknowledge_test.go
- internal/membership/api.go
- internal/membership/choices.go
- internal/membership/choices_test.go
- internal/membership/expiry.go
- internal/membership/expiry_test.go
- internal/membership/floor.go
- internal/membership/floor_test.go
- internal/membership/helpers_test.go
- internal/membership/intents.go
- internal/membership/intents_test.go
- internal/membership/join.go
- internal/membership/join_test.go
- internal/membership/presence.go
- internal/membership/presence_test.go
- internal/membership/remove.go
- internal/membership/remove_test.go
- internal/membership/rules.go
- internal/membership/sessions.go
- internal/membership/sessions_test.go
- internal/membership/offer.go
- internal/membership/offer_test.go
- internal/membership/cancel.go
- internal/membership/cancel_test.go
- internal/membership/standing.go
- internal/membership/standing_test.go
- internal/membership/readiness.go
- internal/membership/readiness_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP06 - Membership: offer, cancel, workspace choice, acknowledgement standing, digest recheck, own readiness

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Complete the membership side of join and governance: `session offer`, `session cancel`, the
workspace choice step in the join flow, acknowledgement standing (stale marking, program
scope, re-acknowledgement, digest recheck at mint and continuity rejoin), the caller's own
readiness in `session.status`, and `program.status`. All of it lives in `internal/membership`,
tested against WP01's contracts and fakes only.

## Context

Slice 2 finishes the join state machine that slice 1 stopped short of. `internal/membership`
(1,845 non-test lines at `main` 8df45d9f; expected about 2,495 after slice 2, gate 3,200) owns
join intents, acknowledgements and session status (P3: one writer per piece of state). Today
the intent states are `available`, `awaiting_approval`, `awaiting_acknowledgement` and
`joined` (constants in `internal/membership/intents.go:13-18`) plus the closing states
`cancelled`, `expired` and `superseded` already in the family enum. `acknowledge.go` mints a
session with an acknowledgement under the fixed scope `"project"`; `sessions.go` `status`
returns session views with no readiness.

**What depends on this WP.** WP05 (governance) calls the stale-marking interface this WP
declares and implements the workspace-mapping lookup this WP consumes. WP08 (messaging)
reads acknowledgement standing through the read interface declared here. WP09 wires the real
implementations and the new routes. WP07 owns `renew.go` in the same package.

**Binding design decisions** (from `plan.md`, "Engineering Alignment" and "Contract changes"):

- **D5.** `offered` and `choosing_workspace` join the intent state enum; acknowledgement scope
  widens from `project` to `project` or `program:<id>`; the intent gains `offer` (by, project,
  role) and `workspace` (reference, mapping id) members; record `schema_version` stays 1. New
  choice commands fit CR-6's 400-character command limit (the `choice` shape's `command`
  `MaxLen` is 400 in `membershipFamilies` in `rules.go`).
- **D6, alignment 17.** `session.status` carries `readiness` for the caller's own session only,
  through a status-only item definition; `session_view` is unchanged; peers carry no readiness
  member; `project.roster` stays the one readiness authority.
- **D15, alignment 9.** Governance records a workspace mapping keyed by (authenticated base,
  project, workspace reference); machine labels are self-declared and never the binding;
  membership looks the mapping up through an interface; an omitted reference never matches.
- **D17, alignment 10.** `session.offer` takes the roster selection handle that the lead's own
  `project.roster` read shows for a waiting agent; this WP resolves it server-side to the
  displayed intent. The handle's production is WP08's roster; its resolution is here.
- **Alignment 5, 6, 8.** Republication asks membership (through an owner interface, in the same
  store transaction) to mark affected acknowledgements `stale`; the gate read is a membership
  interface that messaging calls inside its write transaction; program scope uses key
  `program:<id>`, disjoint from `project`; a missing program row reads `none`.
- **Offer decision `offered_cancel`.** `session cancel` ends any non-terminal intent of the
  caller's conversation, `offered` included; nothing is minted and no membership ends.

**Folded review criteria for this WP** (from `plan.md` "WP criteria (folded findings)"):

1. **R1-10** (and D15): an unmapped intent cannot mint, also after the format-2 store upgrade.
   An intent with no approved mapping, whether it was created before or after the upgrade,
   reaches `mint` only through the mapping or the per-intent mint approval path defined in
   subtask T031; test an intent record shaped as the upgrade leaves it (no `workspace`
   member) and prove it cannot mint.
2. **N2-4**: the offer resolves the roster selection to the displayed intent, so a vector can
   offer using only what the lead can read.
3. **N2-6**: `session.status` shows readiness for the caller's own session only; peers carry
   no readiness member.
4. Offer, cancel, stale and program acknowledgements, and the digest recheck, each have a
   test (R1-11, R1-12, R1-15).

**Other review refs this WP carries.** R1-11 (offer authority: operator or a live lead
session of the target project; the lead role, not a `lead` capability; another project's
lead is `forbidden`). R1-12 (re-acknowledgement binds to the authenticated session and its
own scope; mint and rejoin recheck the effective digest, keep approvals, present the
replacement policy). R1-13 (the read interface messaging uses for the gate). R1-15 (program
keys disjoint from `project`; a program named `project` leaves project standing unchanged).
FR-009a (replacement policy presented before any acknowledgement).

**What your tests need (and nothing more).** WP01's join and acknowledgement schemas, shapes
and the `acknowledgement_required` code constant; fakes for the workspace-mapping lookup, the
readiness read and the existing `Credentials`, `Policies`, `Holds`, `LeadHook` and
`Notifications` interfaces (in `internal/membership/api.go`; see the existing
`fakeCredentials` pattern in `helpers_test.go`). No test may import `internal/governance`,
`internal/messaging` or `internal/roster`.

## Owned files

```
internal/membership/acknowledge.go          internal/membership/acknowledge_test.go
internal/membership/api.go
internal/membership/choices.go              internal/membership/choices_test.go
internal/membership/expiry.go               internal/membership/expiry_test.go
internal/membership/floor.go                internal/membership/floor_test.go
internal/membership/helpers_test.go
internal/membership/intents.go              internal/membership/intents_test.go
internal/membership/join.go                 internal/membership/join_test.go
internal/membership/presence.go             internal/membership/presence_test.go
internal/membership/remove.go               internal/membership/remove_test.go
internal/membership/rules.go
internal/membership/sessions.go             internal/membership/sessions_test.go
internal/membership/offer.go (new)          internal/membership/offer_test.go (new)
internal/membership/cancel.go (new)         internal/membership/cancel_test.go (new)
internal/membership/standing.go (new)       internal/membership/standing_test.go (new)
internal/membership/readiness.go (new)      internal/membership/readiness_test.go (new)
```

**Not yours (do not edit, do not stub):**

- `internal/membership/shapes.go` and `internal/membership/rules_test.go` are WP01's. WP01
  moved `joinShape`, `acknowledgeShape` and the `membership/join_intents` and
  `membership/acknowledgements` family shapes there, move-only, and then updated them for the
  slice-2 contract. You consume them. Because the shapes left `join.go`, `acknowledge.go` and
  `rules.go`, an edit to those three files must not re-declare them.
- `internal/membership/renew.go` and `renew_test.go` are WP07's.
- If a new request shape (for `session.offer`, `session.cancel`, `program.status`) is not in
  WP01's `shapes.go`, STOP and ask the orchestrator which owner declares it. Do not edit
  `shapes.go` and do not declare a shape in your files that WP01 also declares.
- Nothing in `internal/governance`, `internal/messaging`, `internal/roster`, `internal/api` or
  `internal/cli`. Routes and real wiring are WP09's.

No sanctioned out-of-map edit exists for this WP. If you need a file outside the list, STOP
and ask the orchestrator.

## Branch Strategy

- Planning base branch: `feat/slice-2-join-governance`.
- Final merge target: `feat/slice-2-join-governance`.
- Execution worktrees are allocated per computed lane from `lanes.json`; work only in the
  worktree `spec-kitty agent action implement` gives you.
- Never move the mission branch by hand. Never rebase a lane: on "rebase before review",
  merge the mission branch into the lane (spec-kitty#7927).

Start with:

`spec-kitty agent action implement WP06 --agent codex --mission slice-2-join-governance-01M8MKZH`

## Before you start (read, do not edit)

1. Read WP01's `internal/membership/shapes.go` (declared `joinShape` with the workspace
   reference member and any choice member, `acknowledgeShape`, any offer/cancel/program-status
   shapes, the closed `join_intents` and `acknowledgements` family shapes). Record the exact
   member names (workspace reference, selection handle, program id, the intent `offer` and
   `workspace` members) from WP01's schemas under `docs/design/slice-1-contracts/schemas/`
   (`http/session.offer.*`, `http/session.cancel.*`, `http/program.status.*`,
   `http/session.status.response.schema.json`, `store/membership-join_intents.schema.json`,
   `store/membership-acknowledgements.schema.json`) and the vectors `join-workspace.json`,
   `session-offer.json`, `program.json`. Where this prompt says "confirm at WP start", the
   schemas are the authority, not this prompt.
2. Read `surfaces.md` "Join flow" and the session sections as WP01 updated them.
3. Read the current `join.go`, `acknowledge.go`, `intents.go`, `choices.go`, `sessions.go`
   and `api.go` fully; the steps below name their functions.

### Subtask T029: session.offer (new offer.go)

**Purpose.** Let the operator or the target project's live lead put one waiting intent in
`offered`, selected through the roster handle the lead can read, and complete the accept and
decline branches (FR-004, R1-11, N2-4).

**Steps.**

1. Add `internal/membership/offer.go` with `offerOps() []op.Op` returning the `session.offer`
   op (name `session.offer`, `POST`, `Owner: "membership"`, `OK: 200`, keyed: `op.HeaderRequired`
   / `op.KeyFromHeader`, `op.RenewNever` for the operator and `op.RenewOnSuccess`-style renewal
   for a session caller exactly as the existing session ops do; confirm the policy against
   `surfaces.md` at WP start). `Bearers: op.Session | op.Operator`. Use WP01's offer request
   shape; do not declare it here. Append `s.offerOps()` (and the ops of T030) in `Ops()` in
   `api.go` (`slices.Concat`).
2. Caller check inside the handler, before any change: an operator caller passes; a session
   caller must be live (`requireLive`, `sessions.go`/`presence.go`) with `Role == "lead"` and
   `Project` equal to the offered project. Any other session (a lead of another project, a
   non-lead role, a lead only by capability) returns `contract.Refuse(contract.CodeForbidden)`
   with nothing changed. The lead is the role, not a `lead` grant (R1-11): do not consult
   `Grants`.
3. Resolve the selection. Declare in `offer.go` a small interface the roster handle resolves
   through only if the handle is not self-describing; first determine from WP01's schema and
   WP08's criterion 3 what the handle is. Prefer a design where membership can resolve it with
   its own records alone (the handle encodes or maps to the intent id and is checked against
   the intent's project and `available` state). If resolution needs data owned elsewhere, STOP
   and ask the orchestrator; do not read roster internals. An unknown or no-longer-matching
   handle is `not_found` (or `state_conflict` for an intent that is no longer `available`);
   confirm the codes against WP01's vectors.
4. Move the resolved intent `available -> offered`: set `State`, record the `offer` member
   (by: operator or the lead session id, project, role), set choices 1 accept and 2 decline
   (new `offerChoices(r)` in `choices.go`, same shape as `approvalChoices`), refresh nothing
   else. Accept command: the join command for the offered scope with the intent id
   (`menuJoinCommand`-style constant, keep every command at or under 400 characters; assert it
   in a test with the longest legal conversation ref, project and role). Decline command: a
   new constant (confirm exact text from WP01's `session-offer.json`).
5. Accept path. The displayed accept command is the existing join command with `--from-intent`
   for an `offered` intent. Extend `checkMenuAnswer` (`join.go`) and `join` so that an
   `offered` intent answered with its own accept continues the join: workspace step if the
   mapping lookup says unmapped (T031), else the approval or acknowledgement step exactly as
   `newJoin` does today. The newest intent must be the answered one; a stale answer keeps the
   existing `staleChoices` behaviour. Keep `newJoin` and `rejoin` intact for the other paths.
6. Decline path. A decline answer returns the intent to `available` with scope null and menu
   choices (reuse `returnToMenu` in `acknowledge.go`, which already builds the menu and
   returns `choice_required` with `Committing()`; adapt only if the decline must return `ok`,
   confirm against the vector). Clear the `offer` member.
7. Idempotence and retry scope: the offer is keyed; add a `Scope` function returning the
   retry scope WP01's surfaces text names (confirm at WP start; slice-1 ops with base-bearer
   scopes use `["base", agent, conversation]`, an operator or lead offer is scoped by the
   target intent).

**Files.** `internal/membership/offer.go` (new), `choices.go`, `join.go`, `api.go`,
`offer_test.go` (new), `choices_test.go`.

**Validation.** `offer_test.go`: operator offers; the target project's live lead offers using
a handle built exactly as WP08's roster will display it (a test helper constructs it from the
same rule; if the rule is not yet visible, assert on the resolution function with the schema's
example handle); a lead of another project, a non-lead and a gone lead are `forbidden`; an
unknown handle; an intent that is not `available`; accept reaches `choosing_workspace` when
unmapped and `awaiting_acknowledgement` when mapped; decline returns `available`; commands
under 400 characters; no change on a refused offer (read back the intent record).

### Subtask T030: session.cancel (new cancel.go)

**Purpose.** An agent cancels any non-terminal intent of its own conversation, `offered`
included, with nothing minted and no membership ended (FR-005, decision `offered_cancel`).

**Steps.**

1. Add `internal/membership/cancel.go` with `cancelOps()` and a `cancel` handler for
   `session.cancel` (`POST`, `Bearers: op.Base`, keyed, retry scope
   `["base", agent, conversation]` as `joinRetryScope` computes it). Use WP01's cancel shape
   (an intent id and possibly the conversation ref; confirm at WP start).
2. Load the intent with `loadIntent`; refuse `not_found` when absent or not the caller's
   (`Principal.Agent` mismatch, mirroring `ownedAcknowledgementIntent` in `acknowledge.go`).
3. Non-terminal means `available`, `offered`, `choosing_workspace`, `awaiting_approval`,
   `awaiting_acknowledgement`. Extend `intentRecord.pending()` (`intents.go:46`) to include
   `offered` and `choosing_workspace` so the deadline index, supersession and the pending-join
   match in `join` treat them as pending; check every caller of `pending()` still behaves
   (`supersedeIntents`, `applyIntentDeadline`, `createIntent`, `join`'s pending loop).
4. Close with `closeIntent(tx, &r, "cancelled")` (`intents.go`), which also removes the
   `RuleIntentDeadline` entry. A terminal intent (`joined`, `cancelled`, `expired`,
   `superseded`) returns `state_conflict` with no change.
5. Nothing is minted and no session or credential is touched: do not call `Credentials`,
   `startSessionLease` or `ConsumeApproval`. A per-intent mint approval already recorded stays
   as recorded (governance owns it); the cancelled intent can never mint.
6. Result data: the intent view in `cancelled` (confirm exact members from WP01's
   `session.cancel` response schema).

**Files.** `internal/membership/cancel.go` (new), `intents.go`, `api.go`, `cancel_test.go`
(new), `intents_test.go`.

**Validation.** `cancel_test.go`: cancel from each non-terminal state (table test), including
`offered` and `choosing_workspace`; a terminal intent is `state_conflict`; another agent's
intent is `not_found`; after cancel there is no session record for the conversation, the
deadline row is gone, and a live session of the same agent in another conversation is
untouched; a repeat under the same key replays the saved result (op-level behaviour is the
pipeline's; test the handler idempotence only if the existing tests do).

### Subtask T031: Workspace choice in join.go

**Purpose.** Insert the `choosing_workspace` step with three choices, skipped when an approved
unambiguous mapping exists, and make an unmapped intent unable to mint (FR-002, R1-10, D15).

**Steps.**

1. Declare in `api.go` a consumer-side interface (membership declares, governance implements
   in WP05, WP09 wires, tests use a fake):

   ```go
   type Workspaces interface {
       // Mapped reports whether an approved mapping exists for the authenticated
       // base, project and workspace reference.
       Mapped(tx *storage.Tx, base, project, reference string) (mappingID string, ok bool, err error)
   }
   ```

   Confirm the exact name and signature at WP start against WP05's owned declaration in
   `internal/governance` (the plan says membership declares it; if WP05's prompt names a
   different method set, STOP and ask the orchestrator so the two agree). Add it to `Deps` and
   a `SetWorkspaces` setter beside `SetCredentials`. The `base` argument is the intent's
   `Principal.Base` (set in `newIntent`, `intents.go`), never the machine label.
2. Join request. `joinBody` (`join.go`) gains the workspace reference member named in WP01's
   `joinShape` (confirm the member name). Persist it on the intent as the `workspace` member
   (reference, mapping id) declared by WP01's `join_intents` family shape; add the matching
   field to `intentRecord` in `api.go`.
3. Decision in `newJoin` and when an accepted offer continues: for a scope with a role that is
   open, call `Workspaces.Mapped` only when a reference was sent; an omitted or empty
   reference is never a match (R1-10). Mapped: skip the step and fall through to the existing
   approval or acknowledgement logic (`role.NeedsApproval`, `present`). Unmapped:
   `State = intentWorkspace` (new constant `choosing_workspace` in `intents.go`) with
   `workspaceChoices(r)`.
4. `workspaceChoices` in `choices.go`: three choices in this order: 1 map this clone (approver
   operator, command `agent-bus project configure --project <p> --approve-intent <id>` style,
   the approval path that records the mapping; confirm exact command from WP01's vector), 2 use
   the approved clone (approver agent, the join command re-sent with the approved reference),
   3 cancel (the `session cancel` command from T030, approver agent). All commands at or under
   400 characters.
5. Transitions (data-model.md): `choosing_workspace -> awaiting_approval` (map this clone, or
   the role needs approval), `-> awaiting_acknowledgement` (approved clone). The approve step
   for "map this clone" is `ApproveIntent` (`intents.go:166`); extend it so an intent in
   `choosing_workspace` accepts the operator approval, records the approval id on the intent
   and moves to the acknowledgement step with `present`. The mapping itself is recorded by
   governance (WP05) in the same transaction through its own interface; membership only
   stores the mapping id the approval returns on the intent (confirm the `ApproveIntent`
   signature change with WP05's declared interface; STOP and ask if the two disagree).
6. Wrong-intent rule. A choice (join command with `--from-intent`, an approval, a cancel)
   naming an intent that belongs to another conversation, another scope or is not the newest
   returns `state_conflict` with the current choices (acceptance scenario 6): extend
   `checkMenuAnswer` and `ownedAcknowledgementIntent` accordingly; keep the existing
   `choiceRequired(newest, staleChoices(newest))` shape for a stale answer.
7. Mint gate (R1-10, D15). In `acknowledge` (`acknowledge.go`) before `mint`, refuse
   (`state_conflict`, nothing consumed) unless the intent either records a mapping id, or
   carries the operator's per-intent mint approval for that intent (the existing
   `role.NeedsApproval` path). An intent record that has no `workspace` member at all, as the
   format-2 upgrade leaves a slice-1 intent, is treated as unmapped and cannot mint; document
   this next to the check. Do not read the machine label anywhere.
8. Keep `menuChoices`, `occupiedSlots` and `returnToMenu` behaviour unchanged for the menu
   path (agent-bus#12 item 4: menu stability on a rejoin).

**Files.** `join.go`, `api.go`, `intents.go`, `choices.go`, `acknowledge.go`,
`join_test.go`, `choices_test.go`, `acknowledge_test.go`, `intents_test.go`, `helpers_test.go`
(a `fakeWorkspaces` with a per-(base, project, reference) map).

**Validation.** Table tests: unmapped reference gives `choosing_workspace` with exactly three
choices in order and each command under 400 characters; mapped reference skips the step; a
different reference in the same project and base does not match; a second base with the same
machine label and reference does not match; an omitted reference never matches; an intent
record with no `workspace` member (pre-upgrade shape) cannot mint; the choice of another
conversation or scope or a superseded intent is `state_conflict` with the current choices;
the existing join tests still pass unchanged.

### Subtask T032: Acknowledgement standing (new standing.go)

**Purpose.** Hold acknowledgement standing for project and program scope: the stale marking
interface governance calls, program keys, live re-acknowledgement, the digest recheck at mint
and continuity rejoin, and the read interface messaging uses for the gate (FR-008, FR-009,
FR-009a, FR-011, FR-012, R1-12, R1-13, R1-15).

**Steps.**

1. Add `internal/membership/standing.go`. Export methods on `*Service` that governance (WP05),
   messaging (WP08) and api (WP09) consume through interfaces they declare; membership declares
   none for them, it implements. Keep signatures plain (`tx *storage.Tx`, ids, digests) so a
   consumer's own interface is satisfied without import cycles. Names are WP05 and WP08's to
   confirm; use these unless their declarations differ (STOP and ask if they do):
   `MarkStale(tx *storage.Tx, project string, scope string, digests map[string]string, at time.Time) ([]string, error)` returning the affected live session ids (so governance can ask
   messaging for one `instruction_changed` message per session; governance and messaging own
   that message), and
   `Standing(tx *storage.Tx, sessionID, scope string) (state, digest string, ok bool, err error)` as the gate read.
2. Scope keys (R1-15). Project scope keeps key `project`; program scope is `program:<id>`.
   Add `projectScope = "project"` and `programScope(id string) string`. The acknowledgement
   store key is `[]any{sessionID, scope}` as in `mint` today; the keys are disjoint by
   construction, including for a program whose id is `project` (its key is `program:project`).
   Validate the program id against WP01's slug pattern at the shape, not here.
3. `MarkStale`: scan `acknowledgements` for the scope and affected live sessions of the
   project (`s.sessions(tx, ...)` with `live()`, and the role mapping to the new digest in
   `digests`), set `State = "stale"` only where the stored digest differs from the new digest
   for that session's role, and save. Unchanged-digest sessions stay `current` (an unchanged
   policy keeps its digest). Program scope: the same for each member project's live sessions
   under key `program:<id>`. Idempotent (a second call changes nothing).
4. Re-acknowledgement of a live session (FR-009, R1-12). Extend `acknowledge`
   (`acknowledge.go`) with a session form: when `Principal.Kind == op.Session`, the call
   updates the caller's own acknowledgement for the scope in the body (project when absent),
   bound to `Principal.SessionID` and that scope only; the body's digest must equal the
   current effective digest for the caller's role (project) or the program's digest (program),
   else `state_conflict`; no other session's record is writable. Result: acknowledgement
   `current` with the new digest and `acknowledged_at`. The base-bearer intent form is
   unchanged. The `acknowledge` op's `Bearers` widens from `op.Base` to `op.Base | op.Session`
   in `joinOps` (`join.go`); the shape comes from WP01 (a session form may carry an optional
   `scope` member; confirm at WP start). The reworded `wake_not_observed` warning
   (`acknowledgementWarnings`) stays on the intent form; confirm from WP01's vector whether
   the session form carries it.
5. Digest recheck at mint (FR-009a, R1-12). In `acknowledge` before `mint`, and in `rejoin`
   (`join.go`) before it reuses a policy, recompute the effective digest
   (`Policies.Current(tx, project).RoleDigests[role]`) and compare with the intent's
   `PresentedDigest`. On a mismatch: do not mint, do not consume the approval, keep
   `Approval` and the workspace member on the intent, call `r.present(policy)` with the
   replacement policy (this resets `PresentedDigest` and the acknowledgement choices), save
   the intent in `awaiting_acknowledgement`, and return a committing `choice_required` /
   joined-result-with-policy as WP01's vector names (reuse `pendingJoinResult` and
   `presentedPolicy` so the replacement policy is shown before any acknowledgement). The same
   recheck runs in `rejoin`: a continuity rejoin of a `gone` session whose policy changed
   returns the replacement policy and does not mint a current acknowledgement.
6. Effective digest at authorization time (alignment 6): compute through `Policies.Current`
   on each call; do not cache digests in membership.
7. `mint` (`acknowledge.go`) writes its project acknowledgement through the shared writer
   (`putAcknowledgement`) added here so there is one place that writes the record.

**Files.** `internal/membership/standing.go` (new), `acknowledge.go`, `join.go`, `api.go`,
`intents.go`, `standing_test.go` (new), `acknowledge_test.go`, `join_test.go`.

**Validation.** `standing_test.go` and `acknowledge_test.go`: marking stale only on a changed
digest; two sessions in different roles; program key disjoint (a program named `project`
leaves the project acknowledgement `current`); a session cannot re-acknowledge another
session's or another scope's record (`forbidden` or `state_conflict` per the vector); a wrong
digest is `state_conflict`; republish between presentation and mint: no session minted, the
intent keeps its approval, returns `awaiting_acknowledgement` with the replacement digest,
then a second acknowledgement of the new digest mints; the same for continuity rejoin; the
gate read returns `none` for a missing row; run with the race detector
(`go test -race ./internal/membership/...`).

### Subtask T033: Own readiness in session.status (new readiness.go)

**Purpose.** `session.status` shows readiness for the caller's own session only, matching
`project.roster`; peers carry no readiness member; `session_view` is unchanged (FR-019, D6,
N2-6).

**Steps.**

1. Add `internal/membership/readiness.go`. Declare the consumer interface in `api.go`:

   ```go
   type Readiness interface {
       Readiness(tx *storage.Tx, sessionID string, now time.Time) (core.ReadinessView, error)
   }
   ```

   This is the same call shape `internal/roster/eligibility.go:30` makes of its own
   `Readiness` dependency; confirm at WP start which package already implements it
   (`internal/wake` or `internal/observation`-side owner, read-only) and reuse the same
   semantics (`Value`, `ObservedAt`, `ReceivedAt`, `Fresh`). Add it to `Deps` with a
   `SetReadiness` setter. A nil `Readiness` dependency must not panic: treat it as a wiring
   error in tests only; WP09 wires the real one.
2. Define the status-only item type in `readiness.go`: a struct embedding `core.SessionView`
   plus `Readiness *core.ReadinessView `json:"readiness,omitempty"``. Use it only for the one
   element whose session id equals `c.Principal.SessionID`; every other element stays a bare
   `core.SessionView`. Do not add a field to `core.SessionView` (`internal/core` is not yours
   and `session_view` stays unchanged).
3. Edit `status` (`sessions.go`): after `sessionViews`, build the result list as `[]any` (or a
   small tagged slice) so the caller's own entry uses the status item and peers use the plain
   view. Operator callers see no readiness member on any element (the operator is not a
   session). A caller whose own session is `gone` still gets readiness for itself if the read
   works; confirm against the vector `session.status` own-readiness cases in WP01's package.
   Preserve the sort by role and every existing check (`not_found`, `not_member`).
4. The readiness member shape and presence rules follow WP01's `session.status` response
   schema (`readiness` required or optional, nullable `value`); confirm at WP start. When the
   server has no observation, the member carries `value: null` and `fresh: false` exactly as
   `project.roster` would (the roster omits a nil value from eligibility reasons; the status
   item must match the roster's `ReadinessView` field for field).
5. Two-session case: session A reads status for a project where B is also live; the result
   has `readiness` on A's element and none on B's; B reading gets the reverse.

**Files.** `internal/membership/readiness.go` (new), `sessions.go`, `api.go`,
`readiness_test.go` (new), `sessions_test.go`, `helpers_test.go` (a `fakeReadiness`).

**Validation.** `readiness_test.go`: the two-session test above; operator view has no member;
the member equals what the fake returned for that session id and the call's time; peers' JSON
has no `readiness` key (marshal and assert on keys); existing `sessions_test.go` expectations
for `status` change only by the own-member addition. Marshal a `core.SessionView` and assert
its JSON members are unchanged.

### Subtask T034: program.status

**Purpose.** Read a program record with each member session's program standing, `none` before
a first acknowledgement (FR-011, FR-012, R1-15).

**Steps.**

1. Declare in `api.go` the program read membership needs from governance (governance owns the
   program record and digest; the surface owner of `program.status` is membership per
   `contracts/slice-2-surfaces.md`):

   ```go
   type Programs interface {
       Program(tx *storage.Tx, id string) (core.ProgramView, bool, error)
   }
   ```

   `core.ProgramView` may not exist in `internal/core` (not yours). If it does not, declare a
   local `ProgramView` struct in `standing.go` (id, projects, digest, revision, directives as
   WP01's `governance-programs` store schema and the `program.status` response schema define)
   and STOP and ask the orchestrator if WP05 declares a different carrier type. Confirm at WP
   start.
2. Add the op in `standing.go`: `program.status` (`GET`, `Bearers: op.Session | op.Operator`,
   not keyed, `op.HeaderForbidden`, `op.KeyNone`; renewal as the other session reads).
   Callers: the operator, or a session whose project is a member project of the program; any
   other caller is `not_member` or `forbidden` per WP01's vector. Unknown program: `not_found`.
3. Result: the program record plus, per member session (live and non-departed sessions of
   member projects, in a stable order by project, role, session id), the program standing:
   `current` or `stale` from the acknowledgement stored under `program:<id>`, and `none` when no
   row exists. Standing for a session comes only from `Standing` (T032); never infer from the
   project acknowledgement (R1-15).
4. Digest shown is the program's current digest; a `stale` row is reported as `stale` even if
   its stored digest equals the old one. Do not return any other session's acknowledgement
   digest beyond what WP01's schema lists (NFR-004: no secret in output; digests are not
   secrets but follow the schema's members exactly).
5. Register the op in `Ops()` (`api.go`).

**Files.** `internal/membership/standing.go`, `api.go`, `standing_test.go`, `helpers_test.go`
(a `fakePrograms`).

**Validation.** `standing_test.go`: a program with two member sessions shows `none` for both
before any acknowledgement; after one acknowledges its program digest it shows `current` and
the other still `none`; after `MarkStale` for the program it shows `stale`; the project
acknowledgement of the same session stays `current` throughout; a program named `project`
yields independent standings; a non-member session and an unknown program are refused with the
codes WP01's vectors state.

## Acceptance commands

Run from the repository root in your lane worktree:

```
go vet ./...
go test ./...
go test -race ./internal/membership/...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go run ./cmd/hygiene
```

`gofmt -l .` must print nothing. The validate command runs offline. Run `go run ./cmd/hygiene`
before any push. WP-specific: `go test -count=1 ./internal/membership/...` must pass with only
WP01 merged and the fakes in this WP's tests (confirm by not importing `internal/governance`,
`internal/messaging` or `internal/roster` from any membership test file).

## Size budget

Membership is at 1,845 non-test lines on `main` 8df45d9f; the slice-2 plan adds about 650
(including readiness and WP07's N1 read), expected about 2,495, gate 3,200. This WP's share is
about 600. Measure with the size gate after each subtask. If the figure would pass 3,200, or
if WP07's lines plus yours would, STOP and report to the orchestrator before going further.
`cli` is a shared budget: this WP touches no cli file, and any growth there needs the lead's
answer first.

## Definition of Done

- Every subtask T029 to T034 is complete and each is recorded with
  `spec-kitty agent tasks mark-status T0NN --status done` (event-sourced; not a checkbox).
- `session.offer`, `session.cancel` and `program.status` ops are present in `Ops()`; the
  `session.status`, `session.join` and `governance.acknowledge` ops follow WP01's contracts
  (the contract vectors for them run only after WP09 wires the routes; this WP proves them at
  the handler level).
- The R1-10, N2-4, N2-6 criteria and the offer, cancel, stale, program and digest-recheck tests
  each exist and fail without the change (red then green).
- All acceptance commands pass; `gofmt -l .` is empty; membership stays at or under 3,200.
- No file outside the owned list changed (`git diff --stat` against the lane base shows only
  owned paths); `shapes.go`, `rules_test.go`, `renew.go` and `renew_test.go` are untouched.
- Public-repo hygiene: placeholders only (`bus.example.test`, `example` hats), no secrets,
  tokens, tailnet names or IPs in code, tests or comments.
- Commits use `spec-kitty agent safe-commit` (or the runbook's commit command) with each path
  as a separate argument; never `git add -A`.

## Risks

| Risk | Handling |
|---|---|
| Interface drift with WP05 and WP08 (membership declares `Workspaces`, `Programs`, stale marking and the gate read; they implement or call) | Confirm each signature against their prompts at WP start; STOP and ask the orchestrator on any mismatch. WP09 wires the real ones. |
| Extending `pending()` to `offered` and `choosing_workspace` changes supersession, deadline and pending-join matching | Check every caller; add a table test over all states for `supersedeIntents` and `applyIntentDeadline`. |
| Pre-upgrade intents have no `workspace` member | Treated as unmapped; test the shape explicitly (R1-10). |
| Menu stability on a rejoin (agent-bus#12 item 4) and intent supersession (item 5) must hold with the new states | Keep `menuChoices` and `checkMenuAnswer` semantics; keep the slice-1 join tests unchanged and green. |
| Digest recheck leaves a half-written intent on mismatch | The mismatch path saves the intent and returns a committing result (as `returnToMenu` does); test the stored record after the refusal. |
| Readiness member leaks to peers | A separate status-only item type used for one element only; a two-session JSON key test. |
| Choice commands exceed CR-6's 400 characters | Assert the limit with the longest legal inputs for every new command. |
| Membership size gate with WP07 landing in parallel | Report the figure after each subtask; stop before 3,200. |

## Reviewer Guidance

The Claude Sonnet per-WP reviewer must check:

1. **Ownership.** Only owned files changed; `shapes.go`, `rules_test.go`, `renew.go` and
   `renew_test.go` are untouched, and no shape that WP01 declares is re-declared. No stub in
   another WP's package.
2. **Tests need only declared dependencies.** WP01 and fakes; no membership test imports
   governance, messaging, roster, api or cli. `go test ./internal/membership/...` passes on
   a tree with only WP01 merged.
3. **R1-10.** An omitted workspace reference never matches; mappings are looked up by the
   intent's authenticated base, never by machine label; an intent with no workspace member
   cannot mint; the per-intent mint approval stays distinct.
4. **N2-4 and R1-11.** The offer resolves the roster selection to the displayed intent using
   only membership-visible data; the caller is the operator or a live lead (role, not grant)
   of the target project; another project's lead, a non-lead and a gone lead are `forbidden`
   with nothing changed.
5. **N2-6.** Own readiness only; operator and peers carry none; `core.SessionView` is
   unchanged.
6. **R1-12, R1-13, R1-15.** The recheck keeps approvals and presents the replacement policy
   before any acknowledgement, for mint and for continuity rejoin; re-acknowledgement is bound
   to the authenticated session and its own scope; program keys are disjoint from `project`;
   `none` before a first acknowledgement; the gate read has no side effect.
7. **Cancel.** `offered` and `choosing_workspace` cancel; no minting, no membership ends;
   deadline row removed.
8. **Choices.** Every new command is at or under 400 characters; the three workspace choices
   are in the specified order with the right approver.
9. **Size and gates.** Membership at or under 3,200 (report the figure); `go vet`, `gofmt -l`,
   tests (with `-race` on membership), offline validate and `go run ./cmd/hygiene` clean;
   public-repo hygiene holds.
10. **Honesty about "confirm at WP start".** Every such item in this prompt was resolved from
    WP01's schemas and recorded in a commit message or a code comment; none was guessed.
