---
work_package_id: WP05
title: Membership join flow
dependencies:
- WP06
requirement_refs:
- FR-008
- FR-016
- FR-019
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: 6b9f24f2f5154beb5a68a40234bf841e62c35b28
created_at: '2026-11-29T09:47:06.462781+00:00'
subtasks:
- T029
- T030
- T031
- T032
- T033
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/join.go
- internal/membership/join_test.go
- internal/membership/acknowledge.go
- internal/membership/acknowledge_test.go
- internal/membership/intents.go
- internal/membership/intents_test.go
- internal/membership/choices.go
- internal/membership/choices_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/join.go
- internal/membership/join_test.go
- internal/membership/acknowledge.go
- internal/membership/acknowledge_test.go
- internal/membership/intents.go
- internal/membership/intents_test.go
- internal/membership/choices.go
- internal/membership/choices_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP05 - Membership join flow

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Implement the join half of `internal/membership`: agent and join-intent records, `session.join`
steps 1 to 6 with its numbered choices, `governance.acknowledge` with its five mint guards and the
mint itself, rejoin with continuity, the `intent_deadline` rule, and the cross-component methods
`CreateAgent`, `ApproveIntent`, `Intent` and `ConversationOfIntent`. Mint and rejoin call WP06's
shared session helpers (already merged). Delete `internal/membership/stub_wp05.go` and replace it
with working code, proven by unit tests against the frozen fakes and shape conformance tests.

## Context

- **Why this WP exists.** FR-008 (join flow: menu, approval, acknowledgement, mint guards, rejoin
  with continuity, one live session per conversation), FR-016 (a `launch_id` on a join answers
  `unsupported`, the launch seam) and FR-019 (N6, amended by CR-1: the step-3 `state_conflict`
  carries `next_step.command` `agent-bus session leave --conversation <C>`). Plan IC-03 "Server
  components"; plan WP row WP05.
- **Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
  I-15); treat every `api.go`, `internal/core`, `internal/api/op` and every `helpers_test.go` as
  frozen. WP02 (decoder, shapes, `contract.Canonical`, `shapetest`, `platform`), WP03 (`storage`)
  and **WP06** (membership sessions) are merged into your base. CR-1 is already applied to
  `docs/design/slice-1-contracts/` by WP01, so `vectors/join.json` steps `join-one-live-session` 3,
  `join-live-conflict` 2 and `join-conversation-per-agent` 4 expect the command instead of `null`.
- **You depend on WP06, same package.** WP06 owns the shared membership session code and has
  already built it in its own files (`internal/membership/{sessions,expiry,floor,remove,rules,presence}.go`):
  the session record writes, the complete `core.SessionView` builder (with `last_notified_at`),
  the `membership/sessions` and `session_by_conversation` writers, the `session_lease`
  deadline-entry writer, and the registration of **every** membership family (yours included) in
  `Families()`. The record types and these helpers' signatures (package-internal funcs) are frozen
  in WP01's `membership/api.go`. **Mint and rejoin call those helpers**; you define no second
  session type, view builder or deadline writer, and you never edit WP06's files. If a helper
  you need is missing or misbehaves, STOP and report (it is WP06's fix or an amendment).
- **Who depends on you.** identity (WP04) calls `CreateAgent` from `identity.register`; governance
  (WP04) calls `ApproveIntent` and `Intent` from `project.configure` approve_intent; api (WP10) calls
  `ConversationOfIntent` to build the retry scope of `governance.acknowledge`; WP06's `Apply`
  dispatches `intent_deadline` entries to your hook; WP12 (CLI) runs your choice commands verbatim;
  WP13 and WP15 run the frozen `join` and `cli-join` vectors against the real binary.

### Stub convention (plan "Stub convention")

WP01 wrote `internal/membership/api.go` (exported types, consumer interfaces, `Service`,
constructor, `Ops`, `Families`; frozen) and `stub_wp05.go` holding exactly the methods this WP
implements, each returning `contract.ErrNotBuilt`. Per the WP01 prompt (T005 step 3) the stub
holds: **`CreateAgent`, `ApproveIntent`, `Intent`, `ConversationOfIntent`, the ops `session.join`
and `governance.acknowledge` (through the unexported `s.joinOps()` that `Ops()` concatenates), and
the `intent_deadline` apply hook.** Those are your exact scope. Deleting `stub_wp05.go` is a
sanctioned out-of-plan edit (it is WP01's file, not yours; spec-kitty may print an
ACTIVE_WP_SCOPE_VIOLATION warning; record the deletion in the hand-off). Add your own files so
every intermediate state compiles. A change to a frozen `api.go` (or to any other
WP's file, WP06's included) is an interface amendment: STOP and report to the orchestrator, who
approves and records it in this WP. Never edit it unilaterally. Where this prompt and WP01's
`api.go` differ in a detail, `api.go` wins; report the difference.

### Interfaces you implement (plan "Cross-component interfaces", copied)

All methods take `*storage.Tx` first and return `error` last; types come from `internal/core`.

| Consumer | Interface | Method(s) you implement | Satisfied by |
|---|---|---|---|
| `api` | `SessionGate` | `ConversationOfIntent(tx, intentID) (agent, conv string, ok bool, error)` (the rest of `SessionGate` is WP06's) | `membership.Service` |
| `identity` | `Agents` | `CreateAgent(tx, core.AgentSpec) (agentID, error)` (`RetireAgentSessions` is WP06's) | `membership.Service` |
| `governance` | `Intents` | `ApproveIntent(tx, project, intentID, approvalID) (core.IntentView, error)` (sets `presented_digest`); `Intent(tx, project, intentID) (core.IntentView, bool, error)` (read without a move, for the `unchanged` path) | `membership.Service` |
| `manager` | `RuleSource` | only the `intent_deadline` branch of `Apply`, as the hook WP01 declared in `stub_wp05.go`; WP06 owns `Due`/`Apply` and calls your hook | `membership.Service` |

### Interfaces you consume (declared in membership's `api.go`; fakes in `helpers_test.go`)

| Interface | Methods | Satisfied by |
|---|---|---|
| `Credentials` | `HashTaken(tx, hash) (bool, error)`; `CreateSession(tx, hash, agent, sessionID) (credID, error)`; `ReplaceSession(tx, oldCredID, hash) (credID, error)`; `RevokeSession(tx, credID)` | `identity.Service` |
| `Policies` | `Current(tx, project) (core.PolicyView, bool, error)`; `Role(tx, project, role) (core.RoleEntry, bool, error)` (WP01 gave it roster's `Roles.Role` signature); `Roles(tx) ([]core.ProjectRole, error)` (every published project's roles by project id then role name, with `limit` and `needs_approval`, **no** open flag: you compute open slots from membership's own sessions, round 2 #3); `Approval(tx, intentID) (core.ApprovalView, bool, error)`; `ConsumeApproval(tx, id)` | `governance.Service` |
| `LeadHook` | `LeadArrived(tx, project, sessionID, at)` | `manager.Service` |
| `Notifications` | `LastNotified(tx, sessionID) (*time.Time, error)` (for `last_notified_at` in a session view) | `status.Service` |

`Holds` (messaging) is WP06's concern; you do not call it.

### Operation descriptors (plan "Operation descriptor"; surfaces.md "Transport")

| Operation | Route | `Bearers` | Keyed | `OK` | `Policy` | `Grant` | `Owner` |
|---|---|---|---|---|---|---|---|
| `session.join` | `POST /v1/session/join` | Base and Session (api step 3b admits a session bearer only when its state is `gone`) | yes | 200 | `{HeaderRequired, KeyFromHeader, RenewNever}` | `""` | `"membership"` |
| `governance.acknowledge` | `POST /v1/governance/acknowledge` | Base | yes | 200 | `{HeaderRequired, KeyFromHeader, RenewNever}` | `""` | `"membership"` |

`RenewNever` because the renewal rule gives it to "every operator- or base-bearer call"; a gone
session's bearer on join is a continuity proof, not a live session acting. `Scope`: leave nil
(api's default) unless WP01's `op` doc comments say otherwise; the plan's default base scope is
`["base", agent, conversation]` with the conversation from the join body, or for acknowledge from
the intent through your `ConversationOfIntent`, "so a continuity join and its base-bearer recovery
share one scope". `Replay` stays nil (neither operation names current-state members). `Warnings`
is required for both (receipts store no warnings; see T032/T033). `Wait` stays nil.

### Refusals and the commit rule (plan "The refusal and result types")

Handlers return `(contract.Result, error)`; an error that `errors.As` to `*contract.Refusal` is
rendered from the catalogue, anything else is `internal_error` and rolls back. **Exactly one WP05
refusal sets `Refusal.Commit`: `choice_required` from acknowledge mint guard 5** (the intent
returns to `available`). Every other refusal in this WP rolls back, so check before you write.
Catalogue HTTP statuses: `state_conflict` 409, `choice_required` 409, `not_found` 404,
`unsupported` 422.

### Stored records you own (surfaces.md "Stored records"; data-model.md)

| Family | Kind | Key parts | Record `id` | Schema |
|---|---|---|---|---|
| `membership/agents` | Record | agent id | agent id (`a-` + 26) | `store.membership.agents:1`: `machine`, `provider`, `model`, `capabilities_declared`, `base` (base credential id `c-...`) |
| `membership/join_intents` | Record | intent id | intent id (`j-` + 26) | `store.membership.join_intents:1`: `state` (available, awaiting_approval, awaiting_acknowledgement, joined, cancelled, expired, superseded), `principal` {`agent`, `base`}, `conversation_ref`, `hat`, `origin`, `scope` (null or {project, role}), `presented_digest`, `approval`, `choices`, `deadline`, `launch_id` (always null in slice 1), `bearer_sha256` (the prospective session hash), `session` |
| `membership/acknowledgements` | Record | session id, `"project"` | `<session id>/project` | `store.membership.acknowledgements:1`: `session`, `scope` `"project"`, `digest`, `state` `current`, `acknowledged_at` |
| `membership/seats` | Record | seat id | same | shape only (slice-4 seam; nothing writes it) |

At mint and rejoin you also cause writes to `membership/sessions` (`agent`, `conversation_ref`,
`project`, `role`, `state`, `presence`, `restriction` `"none"`, `lease_deadline`,
`retire_deadline`, `incarnation`, `seat`), the `membership/session_by_conversation` index (key agent
id, conversation ref, project, role; `target` session id) and the `session_lease` entry in
`membership/deadlines` (key `[unix_ms(deadline), rule name, subject id]`, value
`{"schema_version": 1}`), **always through WP06's helpers**. You write `intent_deadline` entries
for every new intent yourself (WP06's deadline-key helper may be reused). `last_change` is stamped by
`PutRecord` from `Tx.Change` (set per request by api); rule writes (`intent_deadline`) record
`{"by": "rule", "name": "intent_deadline", "actor": null}` through the storage API WP03 provides.

## Owned files

Exactly these eight new files (the frontmatter's `owned_files`):

- `internal/membership/join.go`, `internal/membership/join_test.go`
- `internal/membership/acknowledge.go`, `internal/membership/acknowledge_test.go`
- `internal/membership/intents.go`, `internal/membership/intents_test.go`
- `internal/membership/choices.go`, `internal/membership/choices_test.go`

Sanctioned out-of-plan edit: **delete `internal/membership/stub_wp05.go`** (WP01's file; record it
in the hand-off). A further file in this package is a small out-of-map edit, recorded with a
one-line rationale in the hand-off. No other edit to a WP01 or WP06 file is allowed.

- Split: `intents.go` (agent and intent records, ids, `CreateAgent`, `ApproveIntent`, `Intent`,
  `ConversationOfIntent`, the `intent_deadline` hook), `choices.go` (menu, open-slot
  count, every choice list), `join.go` (`session.join` handler, its request shape and Check hook,
  rejoin), `acknowledge.go` (`governance.acknowledge`, mint guards, mint).
- Test-file rule: you own the `_test.go` of each source you own. `helpers_test.go` (temp store,
  neighbour fakes) is WP01's and frozen: reuse it, and put extra test helpers in your own
  `_test.go` files.

**Read but do not edit:** `internal/membership/api.go`, `internal/membership/helpers_test.go`,
WP06's files (`sessions.go`, `expiry.go`, `floor.go`, `remove.go`, `rules.go`, `presence.go`
and their tests), `internal/core/*`,
`internal/api/op/*`, `internal/contract/**`, `internal/storage/**`, `internal/identity/api.go`
(`Agents`), `internal/governance/api.go` (`Intents`), `internal/api/api.go` (`SessionGate`),
`internal/api/wire.go`, and everything under `docs/design/`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP05-specific additions:

- WP05 changes nothing under `docs/design/` (CR-1 was applied by WP01).
- Never store or log a raw bearer: only `bearer_sha256` values reach the store. Test fixtures use
  obviously fake values (`example-...`, `0000...15`).
- Imports: `membership` may import only `core`, `storage`, `contract`, `platform` and `api/op`
  among internal packages (`TestImportGraph`). Never import `identity`, `governance`, `manager`,
  `status`, `messaging` or `api`; reach them through the consumer interfaces. Tests may import
  `internal/contract/shapetest`.

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- The orchestrator (not you) runs
  `spec-kitty agent action implement WP05 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`.
  The implementer runs no spec-kitty commands.

## Open points to confirm with the orchestrator before coding

Check WP01's `api.go` doc comments first; if they settle a point, follow them. If not, report the
point and use the stated default only once the orchestrator agrees.

Settled by the orchestrator (2026-11-29), no longer open: the shared session code and the
registration of every membership family are WP06's (see Context); `ApproveIntent` returns
`core.IntentView` and sets `presented_digest`, with `Intent` as the read for the `unchanged` path.

1. **`core.AgentSpec` and the agent's `base`.** The agent record requires `base` (the base
   credential id), but WP04 calls `CreateAgent` before writing the base credential. Default: the
   spec carries the pre-allocated base credential id (and machine, provider, model,
   capabilities_declared). If `AgentSpec` has no base id, STOP and report.
2. **Bus origin and hat** for the intent record: from the configuration WP01's constructor passes
   to membership. If none is passed, STOP and report.
3. **Scope-less repeat joins.** Step 5 matches a non-terminal intent "for the same scope". Default:
   only a request with `project` and `role` matches step 5; a request without them always creates
   a new menu intent by step 6 (superseding the previous one).
4. **A gone session's bearer used for another conversation or scope.** Default: it is only a
   continuity proof; for anything other than step 4's own gone session, steps 3, 5 and 6 run for
   the session's agent exactly as for the base bearer (the retry scope is the base scope anyway).

## Subtasks

### Subtask T029: agents and intents records, families, `intent_deadline` entries

**Purpose.** The two record families this WP introduces, the id formats, and the deadline entry
that lets the sweeper expire a join intent (surfaces.md "Expiry, rules and timing", rule
`intent_deadline`: "a non-terminal join intent's deadline passes: the intent becomes `expired`").

**Steps.**
1. Use the record types frozen in `api.go` for `membership/agents`, `join_intents`,
   `acknowledgements` and `seats`. Their families and shapes are registered by WP06's
   `Families()`; you register nothing. If a shape disagrees with
   `schemas/store/membership-*.schema.json`, report it to the orchestrator (WP06's fix).
2. Ids through WP01's id helper: intent `j-` + 26, session `s-` + 26, agent `a-` + 26 (patterns
   from `schemas/common.schema.json`).
3. `CreateAgent(tx, spec) (agentID, error)`: allocate the id, `PutRecord` the agent with
   `machine`, `provider`, `model`, `capabilities_declared`, `base`. Return the id. No uniqueness
   rule on machine labels.
4. Intent helpers (used by T030 to T032): load, put, "conversation's intents" (scan
   `join_intents`, filter by `principal.agent` and `conversation_ref`; slice-1 volume is tiny),
   "newest intent" = greatest (`created_at`, `id`), and the non-terminal set {`available`,
   `awaiting_approval`, `awaiting_acknowledgement`}.
5. Intent deadline: `deadline = now + join_intent_seconds`, from the project's published policy
   (`Policies.Current`) when the scope is non-null, else the default 1800 s (surfaces.md: "An intent
   with no project scope, and anything before a policy exists, uses the production defaults ...
   join intent 1800 s"). Write the entry `PutIndex(deadlines, [unix_ms(deadline),
   "intent_deadline", intentID], nil)` when the intent is created. Delete it whenever the intent
   becomes terminal (`joined`, `superseded`, `expired`). Guard 5's return to `available` keeps the
   intent's deadline and entry.
6. The `intent_deadline` apply hook (signature as declared in `stub_wp05.go`; WP06's `Apply` calls
   it with the `core.Due`): load the intent; if it no longer exists, is terminal, or its `deadline`
   no longer equals the entry's deadline, delete the entry and do nothing else; otherwise set
   `expired` with `last_change` `{"by": "rule", "name": "intent_deadline", "actor": null}` and
   delete the entry. Equal-deadline order (D-10): `intent_deadline` applies after `session_lease`,
   `retirement`, `not_begun`, `delivery_stalled`; the sweeper owns that ordering, not you.
7. `ConversationOfIntent(tx, intentID)`: return the intent's `principal.agent` and
   `conversation_ref` with `ok` true; `ok` false (no error) for an unknown id. Read-only.

**Files.** `intents.go`, `intents_test.go`.

**Validation.** Tests on a real temp store (frozen helper): `CreateAgent` record decodes with the
family shape; intent create writes exactly one `intent_deadline` key at `unix_ms(deadline)`; the
hook expires a due awaiting intent, ignores a joined one and a moved deadline, and leaves exactly
no entry behind; `ConversationOfIntent` for known and unknown ids writes nothing (generation
unchanged).

### Subtask T030: `session.join` steps 1 to 6

**Purpose.** surfaces.md "Join flow", `session.join` ("Checks and results, in order"), and pipeline
step 7. The pipeline has already done steps 1 to 6 (route, size, authentication, bearer kind,
decoding with your shape, Idempotency-Key, the retry-key registry), so a replay never reaches you.

**Steps.**
1. Request shape for `op.session.join.request:1`: `schema_version` 1, `conversation_ref`,
   `bearer_sha256` required; optional `project`, `role`, `launch_id`, `launch_proof`,
   `from_intent`. Its `Check` hook (plan "Owner checks the schemas express as branches"): without
   `launch_id`, `project` without `role` or the reverse is the missing one, reason `missing`
   (pointer `/role` or `/project`); `launch_proof` without `launch_id` is pointer `/launch_id`,
   reason `missing`. A well-formed `launch_id` is never a decoding error.
2. Handler, in this exact order:
   - **launch seam**: `launch_id` present -> `unsupported`, `data` `{"pointer": "/launch_id",
     "supported": []}`, nothing changes, with or without `project`, `role`, `from_intent`,
     `launch_proof` (vectors `join-launch-and-scope`, `join-unknown-launch`,
     `cli-join-launch-id-unsupported`; FR-016).
   - **hash uniqueness (OI-48)**: `Credentials.HashTaken(tx, bearer_sha256)` true ->
     `state_conflict`, `data` null, nothing changes (`join-hash-taken`). A pending intent's
     prospective hash is not a credential.
   - **step 2, `from_intent`**: an unknown intent, or one of another conversation (another agent
     or another `conversation_ref`) -> `not_found` (`join-unknown-from-intent`). When it is not the
     conversation's newest intent, or the newest is no longer `available`: `choice_required`,
     `data` `{"choices": <stale-answer choices, T031>, "intent": <newest intent's view>}`, nothing
     created or superseded (`join-stale-choice` step 3, `join-stale-awaiting-ack` step 3).
     Otherwise continue with the request's scope.
   - **step 3, one live session per conversation**: any session of (agent, `conversation_ref`) in
     any scope with state `idle` or `working` -> `state_conflict`, `data` null, **command
     `agent-bus session leave --conversation <C>`** (CR-1; C is the request's
     `conversation_ref`). Use the session_by_conversation prefix `[agent, conversation_ref]`.
     Vectors `join-one-live-session` step 3, `join-live-conflict` step 2,
     `join-conversation-per-agent` step 4 (two agents with the same reference are two
     conversations).
   - **step 4, gone session for that scope**: if the request has `project`/`role` and the
     conversation's session for that scope is `gone`: with that session's own bearer
     (`Principal.Kind` Session and `Principal.SessionID` equal to it) -> rejoin with continuity
     (T032); with the base bearer -> `state_conflict`, `data` null, command null ("continuity is
     not proven", `lx-rejoin` step 3).
   - **step 5, existing non-terminal intent for the same scope**: hash equal to its
     `bearer_sha256` -> return it unchanged: `ok`, its stored `choices`, `policy` (presented policy
     when `awaiting_acknowledgement`, else null), `session` null. Hash differs -> `state_conflict`,
     `data` `{"intent": <view>}`, nothing changes (`join-pending-hash-conflict`).
   - **step 6, new intent**: allocate the id, supersede every other non-terminal intent of the
     conversation (`superseded`, entry deleted), then by case: no `project`/`role` -> `available`,
     scope null, the menu; unknown project or role (`Policies.Role` not ok) or no open slot ->
     `available`, scope null, the menu, **warning `scope_not_found`** (`join-bad-params`); role
     `needs_approval` -> `awaiting_approval`, awaiting-approval choices, policy null; otherwise
     `awaiting_acknowledgement`, the acknowledge choice, `presented_digest` = role digest and
     `policy` `{"digest": <role digest>, "policy": <role policy>}` (from `core.PolicyView`).
3. Result `data` always `{"intent": <intent_view: id, state, scope, deadline, launch_id null>,
   "choices": [...], "policy": ..., "session": null}` except in the rejoin case. Store the intent's
   `choices` on its record so step 5 and stale answers return them verbatim.

**Files.** `join.go`, `join_test.go`.

**Validation.** One test per step and branch, asserting the refusal code, `data`, command and
that a refusal leaves generation unchanged. Name tests after the vectors: `TestJoinMenu`,
`TestJoinStaleChoice`, `TestJoinStaleAwaitingAck`, `TestJoinOneLiveSession` (asserts the CR-1
command exactly), `TestJoinBadParams`, `TestJoinPendingHashConflict`, `TestJoinHashTaken`,
`TestJoinLaunchIDUnsupported`, `TestJoinSuperseded`, plus the Check-hook pointers.

**Edge cases.** A `from_intent` answer for an unknown role still lands in step 6's
`scope_not_found` menu. Step 5 precedes the open-slot check, so a pending same-scope intent is
returned even when the role has since filled (`join-approval-kept-on-slot-failure` step 6).

### Subtask T031: choices, menu and open slots

**Purpose.** surfaces.md "Join flow", **Choices**: "Every join result lists numbered choices
(`number` from 1), each with a fixed `label`, a `command` (or null) and its `approver`. A command is
executable verbatim: an agent's command carries `--conversation <C>` ... and a menu choice also
`--from-intent <intent id>`; only `--root` and `--json` are left to the caller."

**Steps.**
1. Open slot: "a role whose `limit` exceeds the number of its sessions that are `idle`, `working` or
   `gone`". Count membership's own `membership/sessions` records per (project, role), through
   WP06's session record reads (or an empty-prefix scan with the frozen record type).
2. Menu, from `Policies.Roles(tx)` (already ordered by project id then role name): one choice per
   open slot, label `Join <project> as <role>`, command `agent-bus session join --conversation <C>
   --project <project> --role <role> --from-intent <intent id>`, approver `agent`; then label
   `Wait to be assigned`, command null, approver `agent`.
3. Awaiting approval: 1 `Operator approves this join`, command `agent-bus project configure
   --project <project> --approve-intent <intent id>`, approver `operator`; 2 `Wait for approval`,
   command null, approver `agent`.
4. Awaiting acknowledgement: 1 `Acknowledge the presented instructions`, command `agent-bus
   governance acknowledge --conversation <C> --intent <intent id> --digest <role digest>`,
   approver `agent`.
5. Stale answer: the newest intent's stored choices; when the newest is `awaiting_acknowledgement`,
   first `Read the presented instructions`, command `agent-bus session join --conversation <C>
   --project <project> --role <role>` (no `--from-intent`), approver `agent`, then the acknowledge
   choice numbered 2. "An agent is never asked to acknowledge a policy it was not shown."
6. Labels and command templates are constants in `choices.go`; numbers are assigned by position.

**Files.** `choices.go`, `choices_test.go`.

**Validation.** `TestChoiceCommandsVerbatim`: every command string equals, byte for byte, the
template filled from the vectors (`join-menu`, `join-slot-full`, `join-stale-awaiting-ack`,
`join-stale-choice` templates), and each command parses with only `--root`/`--json` missing.
Open-slot tests: a `gone` session occupies a slot; `left`/`retired` do not; a full role is absent
from the menu (`join-approval-kept-on-slot-failure` guard-5 menu lists only reviewer and worker).
`cli-join-menu-verbatim` checks the same end to end in WP13/WP15.

### Subtask T032: `governance.acknowledge`, mint, rejoin, `LeadArrived`, `wake_not_observed`

**Purpose.** surfaces.md "`governance.acknowledge`" (mint guards in order) and join step 4 (rejoin
with continuity).

**Steps.**
1. Request shape `op.governance.acknowledge.request:1`: `schema_version`, `intent`, `digest`, all
   required.
2. Lookup: unknown intent, or `principal.agent` not the caller's `Principal.AgentID` ->
   `not_found` (`join-ack-unknown`).
3. Guards, in order:
   1. state `awaiting_approval` -> `choice_required`, `data` `{"choices": <awaiting-approval
      choices>, "intent": <view>}` (no commit); any state other than `awaiting_acknowledgement` ->
      `state_conflict` (`join-superseded`).
   2. `digest` != `presented_digest` -> `state_conflict`.
   3. role `needs_approval`: `Policies.Approval(tx, intentID)` must exist in state `approved`,
      else `state_conflict`. Consumed only by a successful mint.
   4. `Credentials.HashTaken(tx, intent.bearer_sha256)` true (revoked credentials included) ->
      `state_conflict`, `data` null, before consuming the approval or changing anything.
   5. no open slot (T031 count) -> no session; the intent returns to `available`, scope null,
      `presented_digest` null, `choices` the fresh menu (with `--from-intent` this intent);
      `choice_required`, `data` `{"choices": <menu>, "intent": <view>}`, **`Commit` true**; the
      approval stays `approved` (`join-approval-kept-on-slot-failure`, `join-slot-full`).
4. Mint, all in this transaction: session id; `Credentials.CreateSession(tx, bearer_sha256, agent,
   sessionID)`; then, **through WP06's helpers**, the session record (`state` and `presence`
   `idle`, `restriction` `none`, incarnation 1, `lease_deadline` = now + `session_lease_seconds`
   (policy), `retire_deadline` null, `seat` null), the `session_by_conversation` index (replacing a
   target left by an earlier departed session of the same scope) and the `session_lease` deadline
   entry; then the acknowledgement record (`current`,
   digest, `acknowledged_at` now); `ConsumeApproval` when an approval was used; intent `joined`
   with `session` set and its `intent_deadline` entry deleted; when the role is `lead`,
   `LeadHook.LeadArrived(tx, project, sessionID, now)`.
5. Result `ok`, `data` `{"intent": <view>, "session": <complete session_view from WP06's
   builder, `last_notified_at` null for a new session>, "acknowledgement": {"digest",
   "state": "current", "acknowledged_at"}}`, warnings `[wake_not_observed]`.
6. Rejoin with continuity (join step 4, called from T030), through WP06's helpers: the gone
   session returns to `idle` (state and presence), `incarnation` + 1, `retire_deadline` null,
   `lease_deadline` = now + lease; its `retirement` deadline entry is replaced by a
   `session_lease` entry; `Credentials.ReplaceSession(tx, Principal.CredentialID, bearer_sha256)` (the old bearer then
   answers `unauthenticated`, `lx-rejoin` step 5). Create a new intent in state `joined` for the
   scope with `session` set, `choices` `[]` (no deadline entry). Result `ok`, `data` `{"intent":
   <view>, "choices": [], "policy": null, "session": <view>}`. In the lead role call
   `LeadArrived` in the same transaction (`work-lead-rejoin-alert`).
7. `ApproveIntent(tx, project, intentID, approvalID) (core.IntentView, error)` (for governance):
   unknown intent or another project's -> `not_found` refusal; `awaiting_approval` -> set
   `approval`, move to `awaiting_acknowledgement` with the acknowledge choice and
   **`presented_digest` = the current role digest** (so guard 2 compares with it and a same-scope
   join, step 5, then returns that policy; vector `join-approval-kept-on-slot-failure`), return
   the complete `core.IntentView` (every `intent_view` member of `schemas/common.schema.json`);
   already `awaiting_acknowledgement` with an approval -> return the view unchanged; any other
   state -> `state_conflict`.
8. `Intent(tx, project, intentID) (core.IntentView, bool, error)`: the same view, read-only;
   `false` for an unknown intent or another project's. Governance uses it for the `unchanged`
   path. Build both views with one helper (also used for every `intent` in join results).

**Files.** `acknowledge.go`, `acknowledge_test.go` (rejoin may live in `join.go`).

**Validation.** One test per guard with its code, `data` and generation (unchanged for guards
1-4; advanced for guard 5 with the intent back to `available` and the approval still approved via
the fake). Mint test: every record written, one `session_lease` entry at `unix_ms(lease_deadline)`,
`wake_not_observed` present, `LeadArrived` called exactly once for a lead and never otherwise.
Rejoin test: incarnation 2, same session id, entry swap, `ReplaceSession` called with the old
credential id. `ApproveIntent` test: the returned view equals the stored intent, and
`presented_digest` is the role digest; `Intent` writes nothing. Commit test: guard 5 is the only
WP05 refusal with `Commit` set.

### Subtask T033: `ConversationOfIntent`, Ops and shape conformance, the plan's tests

**Purpose.** Hand the components their descriptors and hold every shape to its schema.

**Steps.**
1. `s.joinOps()` returns the two descriptors in the table above, with `Shape`, `Handle`, `Policy`
   and `Warnings` filled.
2. `Warnings(body, saved)` rebuilds replay warnings from the same intent and saved data:
   `session.join` -> `[scope_not_found]` exactly when the body has `project` and `role` and the
   saved `data.intent.scope` is null; `governance.acknowledge` -> `[wake_not_observed]` for a saved
   `ok`. Use the same function for the original answer so the two cannot drift (`join-replay`).
3. Shape conformance with `shapetest.AssertMatches(t, shape, schemaID)` for
   `urn:agent-bus:contract:op.session.join.request:1` and
   `urn:agent-bus:contract:op.governance.acknowledge.request:1`. The store family shapes are
   registered and tested by WP06; your record tests decode what you write with them.
4. The plan's WP05 test set, by name: menu (`TestJoinMenu`), stale answer
   (`TestJoinStaleChoice`, `TestJoinStaleAwaitingAck`), one live session
   (`TestJoinOneLiveSession`), choice commands verbatim (`TestChoiceCommandsVerbatim`).
5. Delete `stub_wp05.go`; `grep -n ErrNotBuilt internal/membership/{join,acknowledge,intents,choices}.go`
   is empty.

**Files.** spread across your four sources and their tests.

**Validation.** `go test ./internal/membership/...` passes with WP06's code in place, its tests
included.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/membership/...   # menu, stale answer, one live session, choice commands verbatim
```

## Size budget

- WP05: 900 lines; membership gate 3,200; WP05 + WP06 together at most 2,000 (plan WP rows and
  "Size gate per component"; raw lines of non-test `.go` files, including the frozen `api.go`).
- Measure: `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`.
- Rule (plan, Size gate): a WP whose package passes 90% of its gate stops and reports before
  adding more. Exceeding 1,000 lines in WP05's own files is also a reason to report and simplify.

## Definition of Done

- `stub_wp05.go` is deleted (recorded in the hand-off); `CreateAgent`, `ApproveIntent`, `Intent`,
  `ConversationOfIntent`, the `intent_deadline` hook and both ops are implemented; no
  `ErrNotBuilt` in WP05 files.
- T029: agent, intent and acknowledgement records with the frozen types; intent deadlines and
  their entries; the hook expires only due non-terminal intents.
- T030: join steps in the frozen order; CR-1 command on step 3; `unsupported` for `launch_id`;
  hash uniqueness before scope rules; tests named above.
- T031: every choice list byte-equal to the vector templates; open slots counted from
  membership's own sessions.
- T032: five guards in order; only guard 5 commits; mint, rejoin (through WP06's helpers) and
  `LeadArrived` as specified; `wake_not_observed` on every successful mint; `ApproveIntent` returns
  the view and sets `presented_digest`; `Intent` reads.
- T033: descriptors, `Warnings`, shape conformance for both request schemas.
- Open points 1 to 4 settled with the orchestrator and recorded.
- Common acceptance and the WP command pass; membership is under 90% of its gate.
- Per-subtask completion is recorded by the orchestrator with `spec-kitty agent tasks mark-status
  <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

| Risk | Mitigation |
|---|---|
| WP05 and WP06 drift on the session record or view | One frozen type in `api.go`; WP05 writes sessions only through WP06's helpers; WP13's vectors return product failures to the owning WP |
| A refusal writes (rollback skipped) | Check-then-write; generation-unchanged assertions on every refusal test; only guard 5 sets `Commit` |
| Choice commands drift from the vectors or the CLI grammar | Constants plus byte-equality tests against the vector templates; `cli-join-menu-verbatim` end to end |
| Stale menu displaces a newer choice | Step 2 creates and supersedes nothing; tested |
| Two live sessions for one conversation (an awaiting intent minted after a rejoin in another scope) | Step 6 supersedes other non-terminal intents; report if you find a reachable path, do not add an unspecified guard silently |
| A WP06 helper is missing or wrong | STOP and report; never patch WP06's files or write a second helper |
| Size overrun shared with WP06 | Measure after T032; stop at 90% |

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it
is likely in normal use, or if it could lose or corrupt data, leak a secret or break security.
Check:

1. Join step order exactly as surfaces.md "Join flow" (launch, hash, from_intent, live, gone,
   pending intent, new), and the CR-1 command on step 3 only (step 4 and 5 conflicts carry null).
2. Every choice label and command byte-equal to surfaces.md and the vector templates.
3. Mint guards in order; guard 4 before any write; `Commit` set on guard 5 only, nowhere else.
4. Mint and rejoin write each record once in the same transaction, sessions only through WP06's
   helpers; one `session_lease` entry per live session; the old credential replaced on rejoin;
   `LeadArrived` for the `lead` role.
5. Open slots counted over `idle`, `working` and `gone` sessions.
6. `Warnings` gives the same warnings for an original answer and its replay.
7. `ApproveIntent` returns the complete `core.IntentView` and sets `presented_digest`.
8. Only the eight owned files changed plus the sanctioned `stub_wp05.go` deletion; imports stay
   within the allowed table; no edit to `api.go`, `helpers_test.go` or WP06 files.
9. How open points 1 to 4 were settled, and that the orchestrator agreed.
