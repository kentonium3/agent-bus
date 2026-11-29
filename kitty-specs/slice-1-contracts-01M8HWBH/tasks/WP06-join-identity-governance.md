---
work_package_id: WP06
title: Join, identity and governance
dependencies:
- WP01
- WP02
requirement_refs:
- FR-004
- FR-018
- FR-002
- FR-009
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 73b03f38a364c33c0a77355c0bf3afacfe31d637
created_at: '2026-11-28T21:55:06.749436+00:00'
subtasks:
- T031
- T032
- T033
- T034
- T035
- T036
history:
- at: '2026-11-28T20:43:01Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: architect-alphonso
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- docs/design/slice-1-contracts/vectors/cli-join.json
execution_mode: code_change
model: ''
owned_files:
- docs/design/slice-1-contracts/vectors/join.json
- docs/design/slice-1-contracts/vectors/identity.json
- docs/design/slice-1-contracts/vectors/project.json
- docs/design/slice-1-contracts/vectors/governance.json
- docs/design/slice-1-contracts/vectors/cli-join.json
- docs/design/slice-1-contracts/schemas/inputs/**
- docs/design/slice-1-contracts/schemas/http/governance.acknowledge.request.schema.json
- docs/design/slice-1-contracts/schemas/http/governance.acknowledge.response.schema.json
- docs/design/slice-1-contracts/schemas/http/governance.plan.request.schema.json
- docs/design/slice-1-contracts/schemas/http/governance.plan.response.schema.json
- docs/design/slice-1-contracts/schemas/http/governance.publish.request.schema.json
- docs/design/slice-1-contracts/schemas/http/governance.publish.response.schema.json
- docs/design/slice-1-contracts/schemas/http/identity.issue.request.schema.json
- docs/design/slice-1-contracts/schemas/http/identity.issue.response.schema.json
- docs/design/slice-1-contracts/schemas/http/identity.register.request.schema.json
- docs/design/slice-1-contracts/schemas/http/identity.register.response.schema.json
- docs/design/slice-1-contracts/schemas/http/identity.revoke.request.schema.json
- docs/design/slice-1-contracts/schemas/http/identity.revoke.response.schema.json
- docs/design/slice-1-contracts/schemas/http/project.configure.request.schema.json
- docs/design/slice-1-contracts/schemas/http/project.configure.response.schema.json
- docs/design/slice-1-contracts/schemas/http/session.join.request.schema.json
- docs/design/slice-1-contracts/schemas/http/session.join.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/governance.acknowledge.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/governance.plan.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/governance.publish.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/identity.issue.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/identity.register.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/identity.revoke.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/project.configure.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.join.response.schema.json
- docs/design/slice-1-contracts/fragments/WP06-*
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP06 - Join, identity and governance

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Close the join, identity and governance ids of the slice-1 freeze: state the OS-account trust boundary
(K-16), make the `launch_id` seam refuse a non-null value as `unsupported` (F2, FR-018), and add the
vectors that pin R-13, R-19, OI-29, OI-31, OI-32 and OI-48. Every prose change to `surfaces.md` and
`contract-tests.md` goes into WP06 fragments that WP14 splices later.

## Context

Mission `slice-1-contracts-01M8HWBH` freezes `docs/design/slice-1-contracts/`. Owner decision K-01 moved
headless launch (seats, the external handover facet, the launching command, the terminal backend) to the
deferred package `docs/design/slice-4-contracts/` (WP02). WP06 is a **wave-2** contract WP (lane group 1,
in parallel with WP03 to WP05 and WP07 to WP10). It depends on WP01 and WP02, which have merged into your
base: rely on their outputs, never edit their files. WP14 (wave 3) depends on you; it splices your
fragments, merges your freeze rows and runs the whole-package gates.

### Rulings and amendments that apply (copied from plan.md; later items win)

- **F2.** `launch_id` stays as a seam; a non-null value is `unsupported`. `join-launch-and-scope` and
  `join-unknown-launch` are rewritten (they are 2 of the 9 rewritten vectors of FR-002).
- **F4.** `install configure` (WP04) mints a random conversation reference into the per-conversation
  MCP configuration. The server mints none. OI-32 exclusivity is keyed by (agent, conversation).
- **F8.** Freeze rows hold the id, status, a one-line disposition and a location only. No links.
- **F10.** Retired with a reason counts as frozen.
- **A4.** OI-37 is WP08's, not WP06's (the plan's WP table still lists OI-37 under WP06; A4 wins).
- **A10.** WP06 edits `session.join` so that a non-null `launch_id` is refused as `unsupported` before
  the proof and scope rules, and adds `unsupported` to the join response schema. The request schema
  stops requiring proof alongside `launch_id`; the refusal is semantic. The vectors cover a non-null id
  alone and with scope.
- **R2-4 / A15 (R2-4).** For R-13, `choice.command` is a string. WP01 added the typed substitution
  `argv:<variable>`; WP12 implements it; **WP06 writes the vector**. WP01's README text (merged, in
  `fragments/WP01-readme.md`, "Running a step"): "`argv:<variable>` expands in place of exactly one array
  element and keeps the arguments after it. The variable holds a command in the documented join grammar
  (`agent-bus session join --conversation <C> --project <P> --role <R> --from-intent <J>`, surfaces.md);
  the runner validates it against that grammar, splits it on single spaces (its tokens never contain
  spaces), and calls the configured binary directly in place of `agent-bus`, with no shell." WP12's
  grammar check: `agent-bus session join` followed by flag/value pairs, flags only from
  `--conversation`, `--project`, `--role`, `--from-intent`, each at most once, every value non-empty
  and not starting with `--`. `["<choice>", "--json"]` with `/cli/argv/0` expands to
  `["agent-bus","session","join","--conversation","C","--project","P","--role","R","--from-intent","J","--json"]`.
- **R2-5.** WP06 removes both schema exclusions (launch with project, launch with `from_intent`) from
  `session.join.request`, adds `unsupported` to both the HTTP and the CLI join response enums, and
  gives the scoped vector a schema label. The CLI's proof-file precheck is skipped when no proof is
  given, so the server's `unsupported` reaches the caller.
- **A15 note (R2-5).** The `session.join.request` project/role pairing rule applies only to
  launch-free joins, so FR-018's precedence also holds for partial scope.
- **R2-7.** WP06 adds an unknown-`from_intent` join vector, so `session.join` keeps a `not_found`
  assertion after `join-unknown-launch` is rewritten.
- **R2-8.** The A10 precedence text in "The request pipeline" (decode, then `unsupported`, then scope)
  is **WP09's** from the start. Do not write it, and do not raise a change request for it.
- **A14 (wins over everything earlier).** One owner per file for the whole mission. `surfaces.md`,
  `contract-tests.md` and `README.md` belong to WP14; you change them only through fragments.
  `join.json` is yours: you remove `join-launch-wrong-principal` (WP02 copied it into the slice-4
  package from the base tree and never edits `join.json`). A14 also put `refusal_data.intent` (OI-29)
  in WP01's pre-decided list; it is present in `common.schema.json`.

### What WP01 and WP02 pinned (rely on these; do not change them)

- WP01: `common.schema.json` `$defs.refusal_data` (object branch) has `pointer`, `reason`, `supported`,
  `choices`, `intent` (`intent_view`), and no `policy` member. `catalogue.json` keeps `unsupported`
  (refused, exit 2, HTTP 422, next step "Choose a supported value from data.supported.") and
  `state_conflict` (409); `lease_not_held`, `operator_stopped`, `channel_not_ready` are gone.
  `vector.schema.json` has `argv:<variable>` in the `subst` description, an optional CLI-step `label`,
  and no `on_launch` or `fake_terminal*`. The `root` fixture's `install configure` is account-only.
- WP02: `fragments/WP02-freeze.md` lists `vectors/join.json` as known-red (`join-launch-wrong-principal`
  names `op.seat.configure.*` and `op.seat.start.*`) and raises `CR-WP02-5 | target: surfaces.md "Join
  flow" (owner WP06) | change: remove the launch-redemption rules, the mint-time launch-authority step
  and the Seats link, consistent with FR-018`. Your Join flow fragment does this and is authoritative;
  WP14 marks CR-WP02-5 as applied by the owner. WP02 also fixed the fragment format (below).

### Repository facts you build on (verified against the base tree)

- `surfaces.md` sections you own: `## Identity operations`, `## Governance and project operations`,
  `## Join flow`, and the CLI table rows `agent-bus identity issue`, `identity register`,
  `identity revoke`, `governance plan`, `governance publish`, `project configure`, `session join`,
  `governance acknowledge`. (`project roster` is WP08's; the CLI prose is WP05's.)
- Keep `[--channel-nonce N]` on the `governance acknowledge` row unchanged; WP03's attach
  confirmation relies on it (WP03 CR-WP03-1, orchestrator note 2026-11-28).
- Identity operations says today: "A seat's redemption is bound by the child-private launch proof, with
  the declared machine as a second check ([Join flow](#join-flow)); an operator-issued machine binding
  on the key and a per-base grant ceiling come with `identity configure` in a later slice (open item,
  WP17 XV-03)." It holds no trust-boundary statement (FR-004 is red today).
- Join flow `session.join` step 1 is the launch redemption (`launch_id` requires `launch_proof`,
  reservation checks, machine binding); step 2 forbids `from_intent` with `launch_id`
  (`request_invalid`, `/from_intent`, `not_allowed`); step 5 returns a same-scope non-terminal intent
  "(the request's `bearer_sha256` must equal the intent's; the CLI reuses its pending bearer)" with no
  stated result when it differs. `governance.acknowledge` mint guard 3 says the approval is "(consumed
  now)" before guard 4 (open slot); guard 5 is "Launch authority, rechecked in the mint transaction";
  the success paragraph sets `seat` from a launch id and links `[Seats](#seats)`.
- `session.join.request` (`urn:agent-bus:contract:op.session.join.request:1`) is an `allOf` of: the
  object (members `schema_version`, `conversation_ref`, `bearer_sha256`, `project`, `role`,
  `launch_id`, `launch_proof`, `from_intent`); a `dependentRequired` block (`project`->`role`,
  `role`->`project`, `launch_id`->`launch_proof`, `launch_proof`->`launch_id`); `not required
  [launch_id, project]`; `not required [from_intent, launch_id]`.
- Response code enums today: `op.session.join.response` and `cli.session.join.response` lack
  `unsupported`; `op.identity.issue.response`, `op.identity.register.response` and their `cli.*`
  twins lack `state_conflict`. `op.governance.publish.response` already lists `unsupported`.
- `vectors/join.json` (suite `join`, surface `http`, setup `project`) has 14 vectors: `join-menu`,
  `join-stale-choice`, `join-bad-params`, `join-role-only`, `join-replay`, `join-approval-gate`,
  `join-ack-unknown`, `join-slot-full`, `join-live-conflict`, `join-superseded`,
  `join-launch-and-scope` (no `request_schema` label; expects 400 `request_invalid` `/launch_id`
  `not_allowed`), `join-one-live-session`, `join-unknown-launch` (launch id plus proof; expects 404
  `not_found`, the only `not_found` for `session.join`), `join-launch-wrong-principal`.
- The `project` fixture issues `reg.bearer` and registers `lead`, `worker`, `reviewer`; roles `lead`
  (limit 1, `needs_approval: true`), `reviewer` (limit 1), `worker` (limit 3). In `team`/`team_cli`
  all three are joined; `team_cli` writes CLI state for `example-conv-lead`, `example-conv-worker`,
  `example-conv-reviewer`. Existing CLI join steps look like
  `{"cli": {"actor": "worker", "argv": ["agent-bus", "session", "join", "--conversation", ...,
  "--json"]}, "expect": {"exit": 0, "schema": "urn:agent-bus:contract:cli.session.join.response:1", ...}}`.
- Store records: `governance/approvals` (`urn:agent-bus:contract:store.governance.approvals:1`) has
  `bound_to` (intent id) and `state` `approved` or `consumed`. A `store` step needs a preceding
  `{"harness": {"action": "server_stop", "args": {}}}` (see `vectors/store.json`).
- Coverage (README "Coverage rules", enforced by WP14): every code an operation's response schema lists
  needs a vector step for that operation (shared-layer codes excepted); a CLI schema's server codes are
  covered by the HTTP vector. So every code you add to an enum needs a vector step.

## Owned files

Edit only these files. A change anywhere else goes as a change request in your
`fragments/WP06-freeze.md`.

- `vectors/join.json`, `vectors/identity.json`, `vectors/project.json`, `vectors/governance.json`, new
  `vectors/cli-join.json` (all under `docs/design/slice-1-contracts/`)
- `schemas/inputs/**` (today only `inputs/governance-export.schema.json`)
- `schemas/http/{governance.acknowledge,governance.plan,governance.publish,identity.issue,identity.register,identity.revoke,project.configure,session.join}.{request,response}.schema.json`
- `schemas/cli/{governance.acknowledge,governance.plan,governance.publish,identity.issue,identity.register,identity.revoke,project.configure,session.join}.response.schema.json`
- `fragments/WP06-*` (new: `WP06-surfaces.md`, `WP06-contract-tests.md`, `WP06-freeze.md`)

Read but never edit: `surfaces.md`, `contract-tests.md`, `README.md` (WP14), `catalogue.json`,
`schemas/{common,envelope,vector}.schema.json`, fixtures (WP01), other WPs' fragments, every other
schema and vector file, `docs/design/slice-4-contracts/**`, `kitty-specs/**`.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| R-01 | closed | Launch half retired by K-01; rest closed by the OS-account trust boundary statement (FR-004) | surfaces.md "Identity operations" |
| R-13 | closed | Verbatim CLI vector running the displayed menu command | vector `cli-join-menu-verbatim` |
| R-19 | closed | The stale-answer branch returns the exact read command before asking for acknowledgement | surfaces.md "Join flow"; vector `join-stale-awaiting-ack` |
| R-24 | closed | As R-01 (K-16) | surfaces.md "Identity operations" |
| OI-29 | closed | A fresh key with a different prospective hash on a pending same-scope intent is `state_conflict` with `data.intent` | vector `join-pending-hash-conflict` |
| OI-31 | closed | An approval is consumed only on a successful mint; a failed slot check leaves it intact | vector `join-approval-kept-on-slot-failure` |
| OI-32 | closed | Live-session exclusivity is keyed by (agent, conversation); the conversation reference comes from `install configure` (F4) | vector `join-conversation-per-agent` |
| OI-48 | closed | A proposed hash belonging to a different credential is `state_conflict` with no mapping change | vectors `id-hash-taken`, `join-hash-taken` |
| OI-52 | retired | The machine binding and grant ceiling land with `identity configure` in slice 2; K-16 makes the OS account the slice-1 boundary | surfaces.md "Identity operations" |
| OI-60 | closed | K-16 (FR-004) | surfaces.md "Identity operations" |

FRs delivered: FR-004 (whole), FR-018 (whole except WP09's Request pipeline precedence sentence),
FR-002 (the two join rewrites), and FR-009 for the ten rows above. R-19 uses the "exact read command"
branch of its disposition because `refusal_data` has no `policy` member and WP01's file is closed to you.

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by
  hand.
- Implementation command:
  `spec-kitty agent action implement WP06 --agent <name> --mission slice-1-contracts-01M8HWBH`

### Subtask T031: OS-account trust boundary and identity text (FR-004, K-16; R-01, R-24, OI-60, OI-52)

**Purpose.** State the slice-1 trust boundary where FR-004's grep looks for it, and retire OI-52.

**Steps.**
1. Draft the replacement body of `## Identity operations` for `fragments/WP06-surfaces.md` (T036). Keep
   `identity.issue`, `identity.register` and `identity.revoke` text as is, except as below.
2. Add, as the section's first paragraph, exactly this rule (FR-004 greps the first sentence):
   "**Trust boundary (K-16).** The OS account is the slice-1 trust boundary. Every conversation run
   under one OS account shares that account's bearer store (its base bearer and every conversation's
   session entries), so any of them can act as any other. Per-conversation approval and
   acknowledgement are policy, recorded and enforced for conforming clients, not a security control
   between conversations of one OS account."
3. Replace the sentence beginning "A seat's redemption is bound by the child-private launch proof"
   through "(open item, WP17 XV-03)." with: "A machine binding on the registration key and a per-base
   grant ceiling land with `identity configure` in slice 2; until then the OS account is the boundary."
   (This removes the launch half of R-01: K-01 moved it out, and nothing in slice 1 redeems a launch.)
4. Add a paragraph **Hash uniqueness (OI-48)** (wording fixed in T034 step 4).
5. No schema change for T031.

**Files.** `fragments/WP06-surfaces.md` (Identity operations entry).

**Validation.** `grep -nF 'The OS account is the slice-1 trust boundary' docs/design/slice-1-contracts/fragments/WP06-surfaces.md`
prints one line; the entry body contains no `seat`, `#seats` or `launch proof`.

### Subtask T032: Non-null `launch_id` is `unsupported` (FR-018, F2, A10, R2-5, R2-7)

**Purpose.** Make the seam reachable and refused before every other join rule.

**Steps.**
1. `schemas/http/session.join.request.schema.json`:
   - delete both `not` blocks (`[launch_id, project]` and `[from_intent, launch_id]`);
   - replace the `dependentRequired` block with two `allOf` items:
     `{"dependentRequired": {"launch_proof": ["launch_id"]}}` and
     `{"if": {"required": ["launch_id"]}, "else": {"dependentRequired": {"project": ["role"], "role": ["project"]}}}`
     so `launch_id` no longer requires `launch_proof`, and the project/role pairing applies only to
     launch-free joins (A15 note R2-5);
   - add to `launch_id` the description "Seam for the deferred launch package. A non-null value is
     refused as unsupported in slice 1 (FR-018)." Keep `launch_proof` (a proof without an id stays
     `request_invalid`).
2. Add `"unsupported"` to `code.enum` in `schemas/http/session.join.response.schema.json` and
   `schemas/cli/session.join.response.schema.json` (after `choice_required`). The refusal branch is
   already `refusal_data`.
3. Join flow text (into the T036 fragment): replace step 1 with: "1. A `launch_id` is present (the
   seam for the deferred launch package): `unsupported`, `data` `{"pointer": "/launch_id",
   "supported": []}`, checked after decoding and before every rule below, with or without `project`,
   `role`, `from_intent` or `launch_proof`; nothing changes." Delete the step-2 parenthesis about
   `launch_id` with `from_intent`. Remove the step-5 "Launch authority" guard of
   `governance.acknowledge` and renumber; in the success paragraph `seat` is null, "Warning
   `wake_not_observed` is added" (drop "when the intent carries no launch id"), and delete the sentence
   with the `[Seats](#seats)` link. No slice-4 operation name, no `#seats` link may remain (SC-006).
4. Rewrite `join-launch-and-scope` (title "A launch id with scope is unsupported before the scope
   rules", cites keep `SM-join`, add `F2`): three keyed steps, each with
   `"request_schema": "urn:agent-bus:contract:op.session.join.request:1"`, each expecting 422:
   (a) `project` + `role` + `launch_id`; (b) `project` + `launch_id`, no `role` (partial scope, R2-5);
   (c) `from_intent` `j-example0000000000000000099` (unknown) + `launch_id`. Expected body:
   `status` `refused`, `code` `unsupported`, `message` "This build does not support the requested
   option, platform or provider.", `data` `{"pointer": "/launch_id", "supported": []}`, `next_step`
   `{"text": "Choose a supported value from data.supported.", "command": null}`, `warnings` `[]`,
   `exclusions` `[]`. Step (c) proves precedence over `not_found`.
5. Rewrite `join-unknown-launch` (title "A launch id alone is unsupported, with no proof required"):
   one labelled step with only `launch_id` `l-example0000000000000000099` (no `launch_proof`, drop the
   `unknown.proof` subst), same expected refusal.
6. Remove `join-launch-wrong-principal` from `join.json` (it lives in the slice-4 package now).
7. Add `join-unknown-from-intent` (R2-7; cites `SM-join`, `D6-L-01`): worker join with `project`,
   `role` `worker` and `from_intent` `j-example0000000000000000099`, labelled, expecting 404
   `not_found`, `data` null, next step "List the scope with the matching read command and check the id."
8. Copy the CLI half (R2-5) into T033's second vector, and raise `CR-WP06-1` (T036) for the CLI prose.

**Files.** the two join schemas (HTTP request and response) and the CLI join response schema;
`vectors/join.json`; `fragments/WP06-surfaces.md`.

**Validation.** `validate --files` on the three schemas and `vectors/join.json` reports no error;
`grep -c 'join-launch-wrong-principal\|op.seat\.' docs/design/slice-1-contracts/vectors/join.json`
prints `0`. Each rewritten step fails on the old text (the old request schema rejects (a) to (c), and
the old response enum rejects `unsupported`).

### Subtask T033: Verbatim CLI join vector (R-13; narrow-check fix R2-4)

**Purpose.** Prove a displayed menu command runs verbatim through the CLI.

**Steps.**
1. Create `vectors/cli-join.json`: `{"schema_version": 1, "suite": "cli-join", "title": "Join from
   the command line: verbatim menu commands and the launch-id seam", "surface": "cli", "setup":
   "team_cli", "vectors": [...]}`.
2. Vector `cli-join-menu-verbatim` (cites `D6-L-01`, `R-13`), actor `worker`, a new conversation
   `example-conv-worker-menu` (the worker's other conversation keeps its live session; OI-32 keys
   exclusivity per (agent, conversation)):
   - step 1, `label` `menu`: argv `["agent-bus", "session", "join", "--conversation",
     "example-conv-worker-menu", "--json"]`; expect `exit` 0, schema
     `urn:agent-bus:contract:cli.session.join.response:1`, intent `available`, scope null. In `team`
     only `worker` has an open slot (lead and reviewer are full), so the choices are
     `Join example-project as worker` then `Wait to be assigned`; confirm against the fixture before
     you write the body. `bind` `/data/intent/id` to `menu.intent` and `/data/choices/0/command` to
     `menu.choice`; `templates` `/data/choices/0/command`: `agent-bus session join --conversation
     example-conv-worker-menu --project example-project --role worker --from-intent {menu.intent}`.
   - step 2, `label` `choice`: argv `["<choice>", "--json"]`, `"subst": {"/cli/argv/0":
     "argv:menu.choice"}`. Expect `exit` 0, the join envelope: intent `awaiting_acknowledgement`,
     scope `{"project": "example-project", "role": "worker"}`, the worker policy (copy the expected
     policy body from `join-replay`), the acknowledge choice with a template naming
     `example-conv-worker-menu`. Add a `note`: "The expansion is
     `["agent-bus","session","join","--conversation","example-conv-worker-menu","--project","example-project","--role","worker","--from-intent","<menu.intent>","--json"]`."
3. Vector `cli-join-launch-id-unsupported` (cites `F2`, `FR-018`): actor `worker`, argv
   `["agent-bus", "session", "join", "--conversation", "example-conv-worker-launch", "--launch-id",
   "l-example0000000000000000099", "--json"]`, no proof-file variable in the environment. Expect
   `exit` 2, schema `cli.session.join.response:1`, code `unsupported`, `data` `{"pointer":
   "/launch_id", "supported": []}`. A note says the CLI sends no proof and runs no proof-file
   precheck, so the server's refusal reaches the caller instead of `credential_missing` (R2-5).

**Files.** `vectors/cli-join.json` (new).

**Validation.** `validate --files vectors/cli-join.json` reports no error (check 8: `menu.choice` is
bound before use). Fails on the old text: R-13 had no vector; the old CLI enum lacks `unsupported`.

### Subtask T034: Stale answers, pending hashes, approvals and hash uniqueness (R-19, OI-29, OI-31, OI-48)

**Purpose.** Pin four join and identity rules with text and vectors.

**Steps.**
1. **R-19 (Join flow step 2 and the Choices table).** Add to step 2: "When the newest intent is
   `awaiting_acknowledgement`, `data.choices` lists first the read choice: label `Read the presented
   instructions`, command `agent-bus session join --conversation <C> --project <project> --role
   <role>` (a join for that scope returns the intent with its `policy`, step 5), approver `agent`;
   then the acknowledge choice, numbered 2. An agent is never asked to acknowledge a policy it was not
   shown." Add the same as a row "Stale answer, newest awaiting acknowledgement" in the Choices table.
   Vector `join-stale-awaiting-ack` (cites `D6-L-01`, `R-19`): worker menu join (bind `worker.intent`);
   worker join for `worker` scope with no `from_intent` (new intent awaiting acknowledgement, bind
   `worker.intent2`, vars digest `worker.digest`; the menu intent is superseded); worker answers the
   old menu (`from_intent` `worker.intent`, scope `worker`): 409 `choice_required`, `data.intent` is
   `worker.intent2`, `data.choices` the two choices above (templates for both commands); then run the
   read choice's join (same hash, fresh key): 200 with the same intent and its `policy`.
2. **OI-29 (step 5).** Replace the parenthesis with: "If the request's `bearer_sha256` differs from the
   intent's prospective hash, the result is `state_conflict` with `data` `{"intent": <that intent's
   view>}`, and nothing changes. The CLI reuses its pending bearer, so a conforming CLI does not hit
   this." Vector `join-pending-hash-conflict` (cites `SM-join`, `OI-29`): worker join `worker` scope,
   key A, hash `sha256:worker.session_bearer` (bind `worker.intent`); key B, same scope, hash
   `sha256:worker.session_bearer2`: 409 `state_conflict`, `data` `{"intent": ...}` with `vars`
   `/data/intent/id` `worker.intent`; key C, the original hash: 200, the same intent; acknowledge:
   200 `joined`.
3. **OI-31 (mint guards).** Guard 3 becomes "A role that needs approval has an approval bound to this
   intent in state `approved`. It is consumed only by a successful mint, in the mint transaction."
   Guard 4 adds "and the approval stays `approved`." Add to `project.configure` in Governance and
   project operations: "An approval stays `approved` until the mint that consumes it (OI-31)." Vector
   `join-approval-kept-on-slot-failure` (cites `mint-guard-2`, `mint-guard-3`, `OI-31`): worker joins
   `lead` (bind `worker.intent`); operator approves (bind `worker.approval`); lead joins `lead`,
   operator approves (bind `lead.approval`), lead acknowledges (minted; the slot is full); worker
   re-reads its intent's policy (same-scope join, same hash: vars digest) and acknowledges: 409
   `choice_required` with the menu; `server_stop`; `store` `governance`/`approvals` where `/id` is
   `worker.approval`: one record, `state` `approved`, `bound_to` `worker.intent`; a second `store`
   step: `lead.approval` is `consumed`. (Store steps report `pending` in phase 3; the vector still
   validates offline.)
4. **OI-48 (Identity operations, Hash uniqueness).** Text: "**Hash uniqueness (OI-48).**
   `identity.issue`, `identity.register` and `session.join` each propose the SHA-256 of a new secret.
   When that hash already belongs to a different credential (a registration key, a base credential or
   a session bearer, revoked ones included), the result is `state_conflict`, `data` null, and nothing
   changes: the existing credential keeps working and no mapping is replaced. It is checked after the
   retry-key registry and before any other rule of the operation (for `session.join`, right after the
   `launch_id` rule)." A pending intent's prospective hash is not a credential (that case is OI-29).
   Add `"state_conflict"` to `code.enum` of `op.identity.issue.response`,
   `op.identity.register.response` and their `cli.*` twins. Vectors: `id-hash-taken` in
   `identity.json` (cites `TD-identity`, `OI-48`): operator issue with
   `sha256:worker.base_bearer`: 409; register with `reg.bearer` proposing `sha256:lead.base_bearer`:
   409; worker and lead each still authenticate (a menu join with their base bearer: 200).
   `join-hash-taken` in `join.json`: worker join proposing `sha256:lead.base_bearer`: 409
   `state_conflict`; lead's menu join with its base bearer: 200.
5. Check every retained vector in your four HTTP files still holds under these rules (for example no
   existing step proposes another credential's hash). Fix your own files only.

**Files.** `vectors/{join,identity}.json`; the four identity response schemas; `fragments/WP06-surfaces.md`.

**Validation.** `validate --files` on the touched files reports no error. Each vector fails on the old
text: the old stale branch returns only the acknowledge choice; step 5 had no conflict result; guard 3
consumed before guard 4; the old identity enums lack `state_conflict`.

### Subtask T035: Live-session exclusivity per (agent, conversation) (OI-32, F4)

**Purpose.** Key the one-live-session rule by agent and conversation reference.

**Steps.**
1. Join flow intro: replace "**A conversation holds at most one live session** (`idle` or `working`),
   in any scope." with: "A **conversation** is the pair (agent, `conversation_ref`); its reference is
   minted locally by `install configure` into the per-conversation configuration, or chosen by the
   operator, and the server never mints one for an interactive join (F4). **A conversation holds at
   most one live session** (`idle` or `working`), in any scope. Two agents that use the same
   `conversation_ref` are two conversations." Keep "conversation" with that meaning in steps 2 to 6.
2. Vector `join-conversation-per-agent` (cites `SM-session`, `OI-32`), setup `project`: worker joins
   `worker` with `conversation_ref` `example-conv-shared` and acknowledges (minted); reviewer joins
   `reviewer` with the same reference and acknowledges: 200 `joined` (not `state_conflict`); worker
   joins `lead` with `example-conv-shared`: 409 `state_conflict` (its own live session).
3. `join-one-live-session` and `join-live-conflict` stay as they are (same agent).

**Files.** `vectors/join.json`; `fragments/WP06-surfaces.md`.

**Validation.** `validate --files vectors/join.json` reports no error. Fails on the old text: the old
rule keys by conversation reference alone, so the reviewer step would be `state_conflict`.

### Subtask T036: Fragments and freeze rows

**Purpose.** Hand WP14 the complete new text of your sections and your freeze rows.

**Fragment protocol (A14, WP02's conventions).** Files `docs/design/slice-1-contracts/fragments/WP06-*`,
only your own. Several entries in one file are separated by a line containing only `---`. Each entry
starts with `Target: <file>`, then `Section: "<exact heading text without #>"` or `Row: <CLI command>`,
then `Mode: replace | add-after "<heading>" | remove`, then `Builds on: <earlier fragment>` if any. The
body is the complete new text; a partial removal or replacement inside a section uses
`From: "<exact first line>"` and `Through: "<exact last line>"`. **SC-006:** no body may name
`seat.<operation>`, `wake.handover_*`, `agent-bus start` or `launch-child`, or link to `#seats` or
`#terminal-backend`. Never write under `kitty-specs/`.

**Steps.**
1. `fragments/WP06-surfaces.md`, target `docs/design/slice-1-contracts/surfaces.md`, `Mode: replace`
   entries for `Section: "Identity operations"` (T031, T034), `Section: "Governance and project
   operations"` (T034 step 3), `Section: "Join flow"` (T032, T034, T035; note in the header "Applies
   CR-WP02-5"). CLI rows: the `session join` row keeps `[--launch-id L]` as the seam; write a `Row:`
   entry only for a row whose text you change (expected: none).
2. `fragments/WP06-contract-tests.md`, target `contract-tests.md`, `Mode: replace` for `Section:
   "Registration keys and bare-agent registration"` (add `id-hash-taken`), `Section: "Policy plan and
   publish"` (only if changed; otherwise omit), `Section: "Project configuration and join approval"`
   (only if changed), `Section: "Controller-driven join flow, acknowledgement and mint guards"`
   (remove `join-launch-wrong-principal`; new rows for `join-launch-and-scope` and
   `join-unknown-launch` with codes `unsupported`; add `join-unknown-from-intent`,
   `join-stale-awaiting-ack`, `join-pending-hash-conflict`, `join-approval-kept-on-slot-failure`,
   `join-conversation-per-agent`, `join-hash-taken`), and one `Mode: add-after "Controller-driven join
   flow, acknowledgement and mint guards"` entry: `## Join from the command line`, "File
   `vectors/cli-join.json`, surface `cli`, setup `team_cli`.", a `| Vector | What the test asserts |
   Codes asserted | Cites |` table with the two CLI vectors. Each row's codes are exactly the expected
   `code` values of its steps.
3. `fragments/WP06-freeze.md`: `## Rows` (`| Id | Status | Disposition | Location |`, the ten rows of
   "Ids closed by this WP", one line each, no links); `## Known-red`; `## Change requests` with:
   `- CR-WP06-1 | target: surfaces.md "CLI", the paragraph beginning "`session join --launch-id` also
   reads the launch proof" (owner WP05) | change: replace it with "`session join --launch-id L` sends
   `launch_id` with no `launch_proof` and runs no local proof-file check; the server refuses a
   non-null launch id as `unsupported` (Join flow)." | reason: FR-018 (R2-5)`.
   Known-red bullets: `contract-tests.md` index (your new ids lack rows, and the
   `join-launch-wrong-principal` row remains, until WP14 splices `WP06-contract-tests.md`); the CLI
   proof-file paragraph until CR-WP06-1 or WP05's own CLI fragment lands; any cross-WP breakage you
   observe in files you do not own, with the owner named.

**Validation (fragment target check; each command prints at least one line).**
```text
S=docs/design/slice-1-contracts
grep -nF '## Identity operations' $S/surfaces.md
grep -nF '## Governance and project operations' $S/surfaces.md
grep -nF '## Join flow' $S/surfaces.md
grep -nF '| `agent-bus session join` |' $S/surfaces.md
grep -nF 'session join --launch-id` also reads the launch proof' $S/surfaces.md
grep -nF '## Registration keys and bare-agent registration' $S/contract-tests.md
grep -nF '## Policy plan and publish' $S/contract-tests.md
grep -nF '## Project configuration and join approval' $S/contract-tests.md
grep -nF '## Controller-driven join flow, acknowledgement and mint guards' $S/contract-tests.md
```
Scope check (must print nothing):
`grep -nE 'agent-bus start|launch-child|seat\.(configure|start|report|pause|status)|wake\.handover_|#seats|#terminal-backend' docs/design/slice-1-contracts/fragments/WP06-surfaces.md docs/design/slice-1-contracts/fragments/WP06-contract-tests.md`

## Acceptance criteria

- `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- `GOTOOLCHAIN=go1.27.4 go test ./...` passes.
- `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes.
- `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (the operator may supply a private pattern list
  with `--patterns <file>`; never print or copy that file's contents).
- Per-file validation exits 0 (whole-package coverage, index, cross-reference and scope gates are WP14's,
  A14):
  ```text
  F=vectors/join.json,vectors/identity.json,vectors/project.json,vectors/governance.json,vectors/cli-join.json
  F=$F,schemas/inputs/governance-export.schema.json
  for o in governance.acknowledge governance.plan governance.publish identity.issue identity.register identity.revoke project.configure session.join; do
    F=$F,schemas/http/$o.request.schema.json,schemas/http/$o.response.schema.json,schemas/cli/$o.response.schema.json
  done
  GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --files $F docs/design/slice-1-contracts
  ```
- The fragment target greps in T036 each print a line; the scope check prints nothing.
- `git diff --name-only` against the base lists only owned files and `fragments/WP06-*`.
- New vector ids exist exactly once: `join-unknown-from-intent`, `join-stale-awaiting-ack`,
  `join-pending-hash-conflict`, `join-approval-kept-on-slot-failure`, `join-conversation-per-agent`,
  `join-hash-taken`, `id-hash-taken`, `cli-join-menu-verbatim`, `cli-join-launch-id-unsupported`;
  `join-launch-wrong-principal` is absent from slice 1 vectors.
- `fragments/WP06-freeze.md` has exactly the ten rows R-01, R-13, R-19, R-24, OI-29, OI-31, OI-32,
  OI-48, OI-52 (retired), OI-60, and CR-WP06-1.
- **Narrow-check fix (R2-4, 2026-11-28):** the vector expands `/cli/argv/0` in `["<choice>",
  "--json"]` and asserts the returned join envelope (`cli-join-menu-verbatim` step 2, subst
  `"/cli/argv/0": "argv:menu.choice"`, expected schema `cli.session.join.response:1`).
- **Narrow-check note (R2-5, 2026-11-28):** the `session.join.request` project/role pairing rule
  applies only to launch-free joins, so FR-018's precedence also holds for partial scope
  (`join-launch-and-scope` step (b), `project` without `role`, is schema-valid and `unsupported`).

## Definition of Done

- T031 to T036 done, each recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- All acceptance criteria hold; the three fragment files exist and follow the protocol.
- Commits touch only owned files and end with the attribution line your harness requires.

## Risks

- **CLI precheck text is WP05's.** R2-5 assigns the CLI proof-file precheck to WP06, but the paragraph
  sits in the CLI prose WP05 owns. CR-WP06-1 carries it; if WP05's own CLI fragment already removes
  it, WP14 marks the CR applied by the owner. Your CLI vector pins the behaviour either way.
- **R-19 branch choice.** `refusal_data` has no `policy` member, so the stale result carries the read
  command, not the policy. If a reviewer requires the policy inline, that is a change request against
  WP01's `common.schema.json` (WP14 applies it), not an edit by you.
- **OI-31 is observable only in the store.** The intent returns to `available` with scope null, so the
  kept approval is not reusable through the menu; whether a later same-scope answer may reuse it is not
  decided in slice 1 (it may not). The vector's store steps report `pending` in phase 3.
- **OI-48 placement.** Checking hash uniqueness right after the `launch_id` rule could change an
  existing vector whose step proposes an existing credential's hash; T034 step 5 asks you to check.
  The refusal reveals only that a 256-bit secret's hash exists, which needs the secret to matter.
- **Menu contents in `team`.** `cli-join-menu-verbatim` assumes only `worker` has an open slot; verify
  the fixture's limits and live sessions before fixing the expected choices.
- **Plan inconsistency.** The WP table lists OI-37 under WP06; A4 gave it to WP08. Write no OI-37 row.

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14):
1. `go vet ./...` and `go test ./...` pass.
2. `contract-test validate --files` on WP06's own vector and schema files reports no error (in place
   of a whole-package validate; the index, coverage and scope gates are WP14's).
3. The WP touched only its owned files and its own `fragments/WP06-*`.
4. Every id WP06 owns has a row in `WP06-freeze.md`, and each `closed` row that changes behaviour names
   a vector or schema change that fails on the old text (check the "Fails on the old text" lines).
5. Hygiene passes on the changed files; the fragments carry no SC-006 strings.

Also check: the `unsupported` refusal precedes `from_intent`, scope and live-session rules in text and
vectors; `cli-join-menu-verbatim` uses `argv:` on exactly `/cli/argv/0`; every code added to an enum
has a vector step; the trust-boundary sentence is verbatim.

## Standing rules

```
- Lean rule (C-005): a review finding blocks only if it is likely in normal use, or could lose or
  corrupt data, leak a secret or break security. At most 2 review rounds per checkpoint.
- Never print the process environment: no env, printenv, set, export -p, or os.environ dumps. To check
  one variable, test whether that single named variable is set, without printing its value.
- Public-repository hygiene (C-001): no host, machine or account names, IPs, personal paths, emails,
  session ids, secrets or token paths in any file, commit message or PR text, and do not name the
  private sibling repository. Use generic placeholders.
- Stay inside owned_files. Never write under kitty-specs/.
- No new third-party Go modules (NFR-005). No server, store or launch implementation (C-002, NFR-003).
- Commit messages end with the attribution line your harness requires.
```
