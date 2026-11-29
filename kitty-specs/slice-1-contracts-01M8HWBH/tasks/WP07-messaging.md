---
work_package_id: WP07
title: Messaging
dependencies:
- WP01
- WP02
requirement_refs:
- FR-009
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 8c1be005caac30d11b481148ef1417564b1626e9
created_at: '2026-11-28T21:55:11.186502+00:00'
subtasks:
- T037
- T038
- T039
- T040
- T041
history:
- at: '2026-11-28T20:43:01Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: architect-alphonso
authoritative_surface: docs/design/slice-1-contracts/
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- docs/design/slice-1-contracts/vectors/messaging.json
- docs/design/slice-1-contracts/schemas/http/message.ack.request.schema.json
- docs/design/slice-1-contracts/schemas/http/message.ack.response.schema.json
- docs/design/slice-1-contracts/schemas/http/message.delivery.request.schema.json
- docs/design/slice-1-contracts/schemas/http/message.delivery.response.schema.json
- docs/design/slice-1-contracts/schemas/http/message.plan.request.schema.json
- docs/design/slice-1-contracts/schemas/http/message.plan.response.schema.json
- docs/design/slice-1-contracts/schemas/http/message.read.request.schema.json
- docs/design/slice-1-contracts/schemas/http/message.read.response.schema.json
- docs/design/slice-1-contracts/schemas/http/message.reconcile.request.schema.json
- docs/design/slice-1-contracts/schemas/http/message.reconcile.response.schema.json
- docs/design/slice-1-contracts/schemas/http/message.reply.request.schema.json
- docs/design/slice-1-contracts/schemas/http/message.reply.response.schema.json
- docs/design/slice-1-contracts/schemas/http/message.send.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.ack.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.delivery.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.plan.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.read.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.reconcile.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.reply.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.send.response.schema.json
- docs/design/slice-1-contracts/fragments/WP07-*
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP07 - Messaging

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Close or retire the messaging ids (R-02, R-15, R-17, R-31, R-36, OI-54, OI-55, OI-58) in
`vectors/messaging.json` and the `message.*` schemas, migrate every send and every non-dry-run removal
in `messaging.json` to WP01's tightened request schemas, re-home the retained effect-key and
reconciliation text (A1) into Messages, and hand WP14 the Messages, `message *` CLI-row and
contract-tests text as fragments.

## Context

Mission `slice-1-contracts-01M8HWBH` freezes `docs/design/slice-1-contracts/`. WP07 is a **wave-2**
contract WP (lane group 1), in parallel with WP03 to WP06, WP08 to WP10 and WP13. It starts after
**WP01** (shared schemas, catalogue, harness format) and **WP02** (slice-4 move) have merged. WP11's
runner (`cmd/contract-test validate --files`) merged in wave 1. WP14 (freeze, splice, gates) depends
on you.

### Rulings and amendments that apply (copied from plan.md; later items win)

- **F5 / C-004.** WP01 pre-decided every shared schema and catalogue change. You never edit
  `common.schema.json`, `envelope.schema.json`, `vector.schema.json`, `catalogue.json` or
  `message.send.request.schema.json`. A need there is a change request in `WP07-freeze.md`.
- **F6.** The runner executes HTTP and CLI steps and simple harness actions (`wait`,
  `heartbeat_stop`, `schedule`, ...). Your vectors must validate; they need not run in phase 3.
- **F10.** Retired with a reason counts as frozen.
- **A1 (B1), as narrowed by A14 and WP02.** Handover is split. The effect key (the hex SHA-256 of the
  RFC 8785 form of `["handover", <delivery id>]`), the rule that external effects for a delivery carry
  it, and the `message.reconcile` consumption rows stay in slice 1 and move into the Messages section
  (WP07), because `work-reconcile-destination`, R-06, R-11 and R-29 (WP08) rely on them. Only the
  `wake.handover_*` operations, the handover facet states and the handover rows of the reconcile table
  move to slice 4. **WP02's fragment `WP02-surfaces-removals.md` removes `## Handover` whole**; R2-8's
  stub section "Effect key and reconciliation" is superseded (no stub is written). So your Messages
  fragment is the only place the retained text survives: copy it from the **base-tree** `## Handover`
  (surfaces.md lines 716 to 756 today; it is still in the file because WP14 has not spliced yet).
- **A3 (as changed by A14).** `lease_not_held`, `operator_stopped` and `channel_not_ready` are gone from
  the slice-1 catalogue and envelope. A wave-2 owner removes any of them from its own files. Verified:
  none of your 21 files names any of the three today; keep it so.
- **R2-1 as replaced by A14, and A15.** WP01 made `message.send.request` require `session` (a
  `session_id`) and `project` (a `slug`), and made `session.remove.request` require
  `expected_effects_sha256` exactly when `dry_run` is false. Each owner migrates its own files: for
  `messaging.json` that is you, for both. "WP07 keeps the send rule and WP05 the removal rule." WP14's
  gate checks the whole package.
- **A14 (wins over the WP table, the shared-file rule and A1/A3/R2-1/R2-8 where they differ).** One
  owner per file. `surfaces.md`, `contract-tests.md` and `README.md` are WP14's: you change them only
  through fragments `docs/design/slice-1-contracts/fragments/WP07-*`. The WP table's "WP07 owns the
  `delivery_detail` and `delivery_view` `$defs`" is superseded: `common.schema.json` is WP01's.
  Acceptance is per file (`validate --files`); index, coverage, cross-reference and scope checks of the
  whole package are WP14 gates.
- **Scope-gate hygiene (SC-006).** Text your fragments insert, and your own vectors and schemas, must
  not name `seat.<op>`, `wake.handover_*`, `agent-bus start` or `launch-child`, and must not link to
  `#seats`, `#terminal-backend` or `#handover`. The word "handover" alone is allowed (the effect-key
  literal and the delivery's `handover` member keep it).

### What WP01, WP02 and WP05 pinned that you build on

- **WP01 `message.send.request`:** `session` (`common#/$defs/session_id`, "The session the sender
  expects to send from") and `project` (`common#/$defs/slug`, "The project the sender expects to send
  in"), both **required**, `additionalProperties: false`.
- **WP01 `session.remove.request`:** `if` `dry_run` const false `then` required
  `expected_effects_sha256`; the existing `not` still forbids the digest when `dry_run` is true.
- **WP01 `delivery_detail` (R-36):** a `oneOf` of `<party>` (the old object: 11 required members,
  `evidence` included) and `<nonparty>` (the same properties minus `evidence`, `required` minus
  `evidence`, `additionalProperties: false`). There is no separate `notes` member: R-36's "notes" are
  the `note` members of the evidence items, so they go with `evidence`.
- **WP01 `refusal_data`:** already has `reason` `membership_changed`, `pointer`, `choices`
  (`common#/$defs/choice`: `number`, `label`, `command` string or null, `approver` `agent` or
  `operator`). `common#/$defs/effect` is `{kind, target, result}` with `kind` including `delivery` and
  `result` including `applied` and `kept`.
- **WP02 fragment conventions:** several entries in one fragment file are separated by a line holding
  only `---`; a partial removal or replacement inside a section uses `From: "<exact first line>"` and
  `Through: "<exact last line>"` anchor lines; change-request ids are `CR-WPnn-k`.
- **WP05 removal-binding convention (R-30):** before a non-dry-run removal, a dry run by the same
  caller (`dry_run: true`, `idempotency_key: null`, `request_schema`
  `urn:agent-bus:contract:op.session.remove.request:1`, expect 200 `ok` with the preview) **binds**
  `/data/effects_sha256` to a variable; the removal step carries `"expected_effects_sha256": "<64-hex
  placeholder>"` with subst `/http/body/expected_effects_sha256` from that variable. Copy the dry-run
  shape from `vectors/session.json` `ses-remove-preview-bound` step 0 (effects `will_apply`,
  `will_apply`, `will_keep`; a placeholder `effects_sha256`).
- **WP11 runner:** `go run ./cmd/contract-test validate --files <p1,p2,...> <pkg>` runs checks 1 to 6
  and 8, reports only the named package-relative files, and skips check 7 and the index check.

### Repository facts (verified against the base tree)

- `vectors/messaging.json`: suite `messaging`, surface `http`, setup `team`, 32 vectors, 6,700 lines.
- **Sends.** 38 HTTP `POST /v1/message/send` steps, **all labelled**
  `urn:agent-bus:contract:op.message.send.request:1`; one is nested inside a `schedule` harness step
  (`msg-held-read` step 1, `args.steps[0]`). None has `session` or `project` today. Senders: `lead`
  (most), `worker` (`msg-synonym`, `msg-delivery-party-view`), `reviewer` (`msg-forbidden`,
  `msg-not-member`), `lead2` in project `example-other` (`msg-recipient-project-scope` steps 8 and 9;
  `lead2.session` is bound at step 7). Negatives that must still decode up to their asserted check:
  `msg-kind-request`, `msg-kind-reply`, `msg-kind-program`, `msg-self`, `msg-recipient-unknown`,
  `msg-forbidden`, `msg-not-member`, `msg-expired`, `msg-key-changed`, `msg-role` step 2.
- **Non-dry-run removals.** `msg-role` step 1 and `msg-not-member` step 0 (lead removes
  `reviewer.session`, `ok`, no digest, no preceding dry run).
- **Ack.** `op.message.ack.response:1` `ok`/`unchanged` data is `{"effects": [{"delivery", "result"}],
  "cursor"}`; the CLI schema adds the `discard_result` branch. Asserted in `msg-send-read-ack` steps 3
  (`applied`) and 5 (`unchanged`, `kept`), `msg-filtered-read` steps 3 and 5 (vars
  `/data/effects/0/delivery`). Outside your files: `store.json` `st-b` step 11 (WP10) asserts an `ok`
  ack in the old form; `handover.json` moved to slice 4.
- **Delivery views.** `msg-delivery-party-view` step 1: the lead (roster, neither sender nor recipient)
  gets the message header and a delivery **with** `"evidence": []`. Outside your files: `store.json`
  `st-c1` step 8 (operator, nonparty) also expects `"evidence": []` (WP10). Every other `ok`
  `message.delivery` in the package is read by a party.
- **Reconcile.** `op.message.reconcile.request:1` has `facet` enum `["handover", "consumption"]`.
  Only `store.json` `st-i` (moved to slice 4, removed by WP10) uses `facet: "handover"`;
  `work.json` (WP08) uses `consumption` only. WP02's slice-4 snapshot keeps its own copy of the
  reconcile schemas, so narrowing slice 1's does not touch slice 4.
- **Codes.** `http/message.send.response` enum lacks `choice_required`; `cli/message.send.response`
  likewise. Catalogue `choice_required`: refused, 409, exit 2, next-step text "Re-run with one of the
  commands in data.choices.". `not_member`: 403, next-step text "Ask the project lead to add this
  session, then send again.".
- **The `role:operator` address** matches `common#/$defs/address` (`role:[a-z][a-z0-9-]{0,47}`) and is
  today resolved like any role (no policy role named `operator`, so `recipient_unknown`).
- `msg-reply-work` already asserts R-15's remainder: a `message.reply` to a work request is
  `reply_target_invalid` with command `agent-bus work finish`.
- Secret variables end in `bearer` or `proof`, optionally followed by digits (README Variables), so a
  second session bearer for the worker is `worker.session_bearer2`. Use idempotency keys of the form
  `example-key-wp07-<n>` (check them against the key pattern used by existing steps).

## Owned files

Edit only these files. A change anywhere else goes as a change request in your
`fragments/WP07-freeze.md`.

- `vectors/messaging.json`
- `schemas/http/message.{ack,delivery,plan,read,reconcile,reply}.{request,response}.schema.json`
  and `schemas/http/message.send.response.schema.json` (13 files)
- `schemas/cli/message.{ack,delivery,plan,read,reconcile,reply,send}.response.schema.json` (7 files)
- `fragments/WP07-*` (new: `WP07-surfaces-messages.md`, `WP07-surfaces-cli-rows.md`,
  `WP07-contract-tests.md`, `WP07-freeze.md`)

All paths are under `docs/design/slice-1-contracts/`. Read but never edit: `surfaces.md`,
`contract-tests.md`, `README.md` (WP14), `schemas/common.schema.json`,
`schemas/http/message.send.request.schema.json`, `schemas/http/session.remove.request.schema.json`,
`catalogue.json`, `schemas/envelope.schema.json`, `schemas/vector.schema.json` (WP01), every other
vector and schema file (their owners), other WPs' fragments, and `kitty-specs/**`.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| R-02 | closed | `message.send` carries the expected session and project; a retry under different membership is refused before recipient resolution | surfaces.md "Messages"; vector `msg-send-membership-switch` |
| R-15 | retired | Remainder accepted as OI-54; a wrong reply to a work parent is refused with `work finish` | OI-54; vector `msg-reply-work` |
| R-17 | closed | `message send` to `role:operator` is slice 1's explicit human handoff | surfaces.md "Messages"; vector `msg-operator-handoff` |
| R-31 | closed | The `message.ack` success schema and vector use the standard `{kind,target,result}` effects form | `op.message.ack.response`, `cli.message.ack.response`; vector `msg-send-read-ack` |
| R-36 | closed | A nonparty gets a receipt-metadata-only delivery view (`oneOf`); evidence and its notes are absent | surfaces.md "Messages"; vector `msg-delivery-nonparty-evidence` |
| OI-54 | retired | Accepted: a wrong choice is refused with the `work finish` command | surfaces.md "Messages" (`message.reply`); vector `msg-reply-work` |
| OI-55 | retired | A lost local record is resolved by the recipient; sent-history read is a later slice | later slice |
| OI-58 | closed | After the worker left, `message delivery` on an acknowledged reply returns the full reply to the lead | surfaces.md "Messages"; vector `msg-reply-after-leave` |

FR delivered: FR-009 for these 8 ids. You also carry the messaging half of FR-001 (the A1 re-homing)
and the `messaging.json` half of the R-02 and R-30 migrations.

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by
  hand.
- Implementation command:
  `spec-kitty agent action implement WP07 --agent <name> --mission slice-1-contracts-01M8HWBH`

### Subtask T037: R-02 send membership: rule, migration of every send, switch vector

**Purpose.** A send names the membership it expects, so a retry carried into another session (and
another project) can never resolve recipients there.

**Steps.**
1. **Rule (goes into the Messages fragment, T041).** Insert into the `message.send` paragraph, as the
   first check after the request pipeline's session checks: "`session` and `project` name the
   membership the sender expects. Either differing from the caller's current session or its project
   is `not_member` (403) with `data` `{"reason": "membership_changed"}`, checked before the kind rule
   and before any `to` entry is resolved; nothing is written. A retry carried into another session
   (after a leave, removal or retirement, in this project or another) is therefore refused, never
   delivered. The CLI fills both members from the conversation's current session entry and its
   attempt retains the body, so `--attempt` resends the original expectation; the CLI's own
   membership binding ([CLI](#cli), attempts) refuses first, and this check is the independent server
   half." Order of the `message.send` checks becomes: membership, kind rule, then each `to` entry.
2. **Migrate every send in `messaging.json`** (all 38, the nested `schedule` one included): add
   `"session": "<the sender's literal placeholder session id>"` and `"project": "<project slug>"` to
   the body, plus subst `/http/body/session`: `<actor>.session` (`lead.session`, `worker.session`,
   `reviewer.session`, `lead2.session`). `project` is the literal `example-project` (or
   `example-other` for `lead2`). Use the same placeholder session literal the vector already uses for
   that actor elsewhere (for example `s-example0000000000000000020` for the lead). Keep member order
   `schema_version`, `session`, `project`, `kind`, `to`, `subject`, `body`.
3. Check each negative still fails at its asserted check: the kind and self-address refusals keep
   their `data`; `msg-not-member` (removed reviewer, its own retired session) stays `not_member` with
   `data` null from the pipeline; `msg-expired` stays `session_expired`; `msg-key-changed` changes
   only content, never `session`/`project`.
4. **New vector `msg-send-membership-switch`** ("A retried send under another membership is refused
   before recipient resolution; nothing is delivered in the new project"; cites `R-02`,
   `TD-messaging`, `CS-RK`). Steps:
   - 0: `worker` sends `question` to `["role:lead"]` with key `example-key-wp07-1`, `session`
     `worker.session`, `project` `example-project`: 201 `ok`, one delivery to `lead.session`; bind the
     message id.
   - 1 to 3: create project `example-other` and publish its policy (copy `msg-delivery-other-project`
     steps 1 to 3; in the plan step also bind `/data/roles/2/digest` to `other.worker.digest`).
   - 4 to 7: `lead2` registers and joins `example-other` as `lead` (copy that vector's steps 4 to 7;
     bind `lead2.session` at the acknowledge step). The new project now has a live `role:lead`, so the
     old text would deliver there.
   - 8: `worker` `POST /v1/session/leave` (shape of `departures.json` `dep-leave` step 2).
   - 9 and 10: the worker's conversation joins `example-other` as `worker` with a new session bearer
     `worker.session_bearer2` (join with the base bearer, `bearer_sha256` subst
     `sha256:worker.session_bearer2`, then `governance.acknowledge` with `other.worker.digest`; shape
     of `team` fixture steps 4 and 5); bind `/data/session/id` to `worker.other_session`.
   - 11: the retry: `worker` with bearer `worker.session_bearer2`, **the same key and the same body**
     as step 0 (`session` `worker.session`, `project` `example-project`): 403 `not_member`, `data`
     `{"reason": "membership_changed"}`, catalogue message and next step, `command` null.
   - 12: a fresh key, `session` `worker.other_session`, `project` `example-project` (stale project
     only): the same refusal.
   - 13: `lead2` `GET /v1/message/read`: 200 `ok`, `items` `[]`, `more` false (zero deliveries in the
     new project). Copy the empty-read body shape from `msg-wait-empty`.
   Every step names its `request_schema` and `expect.schema`.

**Files.** `vectors/messaging.json`.

**Validation.** `validate --files vectors/messaging.json` reports no error (WP01's required members
make a missed send fail check 4/5); a script over the JSON (nested `args.steps` included) counts 0
sends lacking `session` or `project`.

### Subtask T038: R-31 ack effects form; R-36 nonparty view

**Purpose.** Acknowledgement results look like every other effects list, and a nonparty never sees
evidence or its notes.

**Steps.**
1. `http/message.ack.response.schema.json`: in the `ok` branch, `effects.items` becomes
   `{"allOf": [{"$ref": "urn:agent-bus:contract:common:1#/$defs/effect"}, {"properties": {"kind":
   {"const": "delivery"}, "target": {"$ref": "urn:agent-bus:contract:common:1#/$defs/delivery_id"},
   "result": {"enum": ["applied", "kept"]}}}]}`. Keep `cursor` (integer, minimum 0) and both required.
2. `cli/message.ack.response.schema.json`: the same change in the first `oneOf` branch; keep the
   `discard_result` branch.
3. Vectors: `msg-send-read-ack` steps 3 and 5 and `msg-filtered-read` steps 3 and 5: each effect
   becomes `{"kind": "delivery", "target": "<delivery id>", "result": "applied"|"kept"}`; rename vars
   pointers `/data/effects/<i>/delivery` to `/data/effects/<i>/target`.
4. Rule text (T041): "`effects` are `{kind: "delivery", target: <delivery id>, result}` in request
   order" in the `message.ack` paragraph.
5. **R-36.** `msg-delivery-party-view` step 1 (lead, nonparty): delete `"evidence": []` from the
   delivery, so the exact-match comparison asserts its absence (README body comparison: no extra
   members). Update that step's `note`.
6. **New vector `msg-delivery-nonparty-evidence`** ("Evidence and its notes reach the parties only; a
   nonparty sees receipt metadata"; cites `R-36`, `XV-07`, `ARCH-02`, `D9`). Model it on `work.json`
   `work-reconcile` steps 0, 1, 2, 3, 6 and 7 (assign, begin, heartbeat stop, wait 8, the worker's
   rejoin with continuity as `worker.session_bearer3`, the holder's reconcile), with the reconcile
   evidence `{"kind": "holder_no_effect", "note": "Example note: the holder made no effect."}` (200
   `ok`, the recorded evidence in `data.delivery.evidence`). Then:
   - `operator` `GET /v1/message/delivery` for the request: 200 `ok`, `message` is the header (no
     `subject`, no `body`), the delivery has **no** `evidence` member (and so no note);
   - `lead` (the sender, a party) the same read: full message, delivery `evidence` holding the one item
     with its `note`.
7. Rule text (T041) in `message.delivery`: "A party (the sender, or the recipient for its own
   delivery) gets each delivery whole, `evidence` included. A nonparty (the operator, or a roster
   reader that is neither sender nor recipient) gets receipt metadata only: the message header and
   each delivery without `evidence`, so no evidence `note` is disclosed
   (`common#/$defs/delivery_detail`, nonparty branch)."
8. `message.delivery.response` (http and cli) and `message.reconcile.response` already reference
   `delivery_detail`; no change is needed there. Do not add a local copy of either branch.

**Files.** the two ack response schemas; `vectors/messaging.json`.

**Validation.** `validate --files` on the two ack schemas and `messaging.json` reports no error. The
old ack form now fails the schema (check by validating one old body once, by reasoning or a
throwaway instance outside the repo).

### Subtask T039: R-17 operator handoff, OI-58 reply after leave, retirements

**Purpose.** A message for a human never lands in an agent's inbox, and a recipient keeps its reply
after the other party leaves.

**Steps.**
1. **R-17 rule (T041), in the `to` resolution list, before the `role:<role>` item:** "`role:operator`
   is reserved and never resolves to a project role, even one named `operator`. Slice 1 has no
   verified route to a human, so a send naming it is slice 1's explicit human handoff: `choice_required`
   (409) with `data` `{"pointer": "/to/<i>", "choices": [{"number": 1, "label": "Ask the operator
   directly; the bus has no verified route to a human in slice 1", "command": null, "approver":
   "operator"}]}`, and nothing is written." The pointer preserves the addressee.
2. Add `choice_required` to the `code` enum of `http/message.send.response` and
   `cli/message.send.response`.
3. **New vector `msg-operator-handoff`** ("A send to role:operator returns the explicit human
   handoff and writes nothing"; cites `R-17`, `D6-L-10`, `TD-messaging`): step 0, `lead` sends
   `question` to `["role:operator"]`: 409 `choice_required` with the `data` above and the catalogue
   message and next step (`command` null). Step 1, `lead` sends to `["role:worker", "role:operator"]`:
   the same refusal with pointer `/to/1`. Step 2, `worker` `message.read`: `ok`, `items` `[]` (the
   first entry was not delivered either).
4. **OI-58 rule (T041), in `message.delivery`:** "A party's departure (leave, removal, retirement or
   `gone`) changes no visibility: a recipient still gets the full message of its delivery, whatever
   its consumption."
5. **New vector `msg-reply-after-leave`** ("After the worker left, message delivery on an
   acknowledged reply returns the full reply to the lead"; cites `OI-58`, `kinds`, `SEM-6`): `lead`
   sends a `question` to `worker.session`; `worker` `message.reply` (shape of `msg-reply` step 1);
   `lead` `message.ack` the reply's delivery (new effects form, `applied`); `worker`
   `session.leave`; `lead` `GET /v1/message/delivery` for the reply: 200 `ok`, the full `message`
   (`kind` `reply`, `body` present), one delivery with `recipient` `lead.session`, `consumption`
   `acknowledged`, `evidence` `[]`.
6. **Retirements (T041 text and freeze rows).** R-15 and OI-54: add to the `message.reply` paragraph
   "A reply to a work request is refused with the `agent-bus work finish` command; choosing between the
   two commands is the caller's (OI-54, accepted)". OI-55: add to `message.send` "The sender keeps no
   sent history in slice 1: a sender that lost its local record asks the recipient, which holds the
   delivery; a sent-history read is a later slice."
7. Update the `msg-reply-work` row's cites in the contract-tests fragment to add `R-15` and `OI-54`
   (the vector's own `cites` array may gain them too).

**Files.** the two send response schemas; `vectors/messaging.json`.

**Validation.** `validate --files` on the send response schemas and `messaging.json` reports no error;
check 6 (codes consistent with the catalogue) passes for `choice_required`.

### Subtask T040: A1 re-homing, removal digests, A3 sweep

**Purpose.** The effect key and the consumption reconciliation stay in slice 1 under Messages, the
handover facet leaves, and every confirmed removal is bound to its preview.

**Steps.**
1. **Effect key text (A1/R2-8), into Messages (T041) as a paragraph "Effect key and reconciliation"
   placed before `message.reconcile`:** "Every delivery has a stable **effect key**: the hex SHA-256 of
   the RFC 8785 form of `["handover", <delivery id>]` (the literal keeps its name so keys stay stable
   across slices). Every external effect made for the delivery (work the assignee submits to a
   destination) carries this key as its idempotency key, and `work finish` accepts it ([Work](#work)).
   `external_effect` is null, or `unknown` once a forced cancel withdrew the delivery without knowing
   whether its effect happened. The delivery's `handover` member is a named seam: in slice 1 it is
   always `not_handed` and `handover_epoch` stays 0; the handover facet is specified in the deferred
   slice-4 package."
2. **`message.reconcile` (A1), into Messages:** copy the base-tree paragraph (checks: grant
   `reconcile`, delivery exists, caller is the recipient or the lead of the delivery's own project;
   accepted evidence is recorded on the delivery), the table header and **only** the `consumption`,
   `safe_to_retry` row verbatim, and the evidence paragraph with the bare-key clause reworded to "bare
   `destination_idempotent` is never enough". Add: "`facet` is `consumption` in slice 1; any other value
   is a decoding error (pointer `/facet`, reason `format`)." Drop both `handover` rows and every
   provider-evidence mention.
3. `http/message.reconcile.request.schema.json`: `facet` becomes `{"enum": ["consumption"]}`; keep it
   required. Leave `evidence` as `common#/$defs/evidence` (WP01's; the slice-4 kinds there are
   "of the wrong kind" in slice 1 and refused `state_conflict` by the existing rule).
4. **R-30 digests (narrow-check fix R2-1).** `msg-role` step 1 and `msg-not-member` step 0: insert a
   lead dry run of the same removal immediately before each (WP05 convention above), binding
   `/data/effects_sha256` to `role.digest` and `notmember.digest`; add `expected_effects_sha256` with
   subst from that variable to the removal. Give the dry run its own `note`. The digest is required
   only when `dry_run` is false: the dry runs carry none.
5. **A3 sweep.** `grep -n 'lease_not_held\|operator_stopped\|channel_not_ready'` over your 21 files
   prints nothing (it prints nothing today; keep it so).
6. **Scope sweep.** `grep -nE 'seat\.(configure|start|report|pause|status)|wake\.handover_|agent-bus
   start|launch-child'` over your files and fragments prints nothing (anchor lines excepted).

**Files.** `http/message.reconcile.request.schema.json`; `vectors/messaging.json`.

**Validation.** `validate --files` on the reconcile request schema and `messaging.json` reports no
error; a script counts every non-dry-run `session.remove` in `messaging.json` carrying
`expected_effects_sha256` with a subst from a variable bound by an earlier dry run in the same vector.

### Subtask T041: Fragments: Messages, `message *` rows, contract-tests, freeze

**Purpose.** Hand WP14 the exact text to splice.

**Fragment protocol (A14).** Files `docs/design/slice-1-contracts/fragments/WP07-<topic>.md`, only
your own. Each entry: `Target: <file>`, `Section: "<exact heading text without #>"` or `Row: <CLI
command>`, `Mode: replace | add-after "<heading>" | remove`, `Builds on: <earlier fragment>` if any,
then the complete new text. Several entries in one file are separated by a line holding only `---`.
Partial spans use `From:`/`Through:` anchors. New vectors' index rows go in your contract-tests
fragment. Never write under `kitty-specs/`.

**Steps.**
1. `WP07-surfaces-messages.md`: `Target: docs/design/slice-1-contracts/surfaces.md`,
   `Section: "Messages"`, `Mode: replace`, `Builds on: WP02-surfaces-removals.md (Section "Handover",
   Mode remove)`. Body: the whole new section: the kinds paragraph (unchanged); `message.send` with the
   R-02 rule (T037), the R-17 item (T039) and the OI-55 sentence; `message.reply` with the R-15/OI-54
   sentence; `message.read` (unchanged); `message.ack` with the R-31 effects sentence; `message.plan`
   (unchanged); `message.delivery` with the R-36 and OI-58 rules; then "Effect key and reconciliation"
   and `message.reconcile` (T040). Keep `## Messages` as the only `##` heading; use bold run-in labels
   as the section does today. No link to `#handover`, `#seats` or `#terminal-backend`.
2. `WP07-surfaces-cli-rows.md`: one entry, `Row: agent-bus message reconcile`, `Mode: replace`, body
   `| \`agent-bus message reconcile\` | \`message.reconcile\` | \`--conversation C --delivery D --facet
   consumption --outcome O --evidence K [--effect-key E] [--reference R] [--note-file F]\` |`. The other
   six `message *` rows are unchanged (the CLI fills `session`/`project`; no new option); write no entry
   for them.
3. `WP07-contract-tests.md`: `Target: docs/design/slice-1-contracts/contract-tests.md`,
   `Section: "Send, read, acknowledge, reply and kinds"`, `Mode: replace`: the file line and the whole
   `Vector`-headed table: all 32 existing rows (`msg-send-read-ack` adds R-31; `msg-delivery-party-view`
   adds R-36; `msg-reply-work` adds R-15, OI-54; `msg-role` and `msg-not-member` note the preview
   digest) plus the 4 new rows `msg-send-membership-switch` (`ok`, `not_member`), `msg-operator-handoff`
   (`choice_required`, `ok`), `msg-delivery-nonparty-evidence` (`ok`, ...), `msg-reply-after-leave`
   (`ok`). "Codes asserted" lists every code the vector asserts.
4. `WP07-freeze.md`: `## Rows` (`| Id | Status | Disposition | Location |`, the 8 rows of "Ids closed by
   this WP"), `## Known-red`, `## Change requests`:
   - Known-red: `vectors/store.json` `st-b` step 11 (WP10): its `ok` ack uses the old
     `{delivery, result}` effects form and fails `op.message.ack.response` until CR-WP07-1 is applied.
     Add any other cross-WP breakage you find.
   - `CR-WP07-1 | target: vectors/store.json st-b, the message.ack step (owner WP10) | change: each
     effect becomes {"kind": "delivery", "target": <delivery id>, "result": ...} and the vars pointer
     /data/effects/0/delivery becomes /data/effects/0/target | reason: R-31`
   - `CR-WP07-2 | target: vectors/store.json st-c1, the operator's message.delivery step (owner WP10) |
     change: delete the evidence member from each delivery of the operator's view (nonparty) | reason:
     R-36`
   - `CR-WP07-3 | target: surfaces.md "Contents" (owner WP14) | change: drop the Handover entry when
     rebuilding the list | reason: A1`
   - Any narrower nonparty member set you want in `delivery_detail` is a CR to WP01's
     `common.schema.json`, not a local schema.

**Validation (each command prints at least one line).**
```text
S=docs/design/slice-1-contracts
grep -nF '## Messages' $S/surfaces.md
grep -nF '## Handover' $S/surfaces.md
grep -nF '| `agent-bus message reconcile` |' $S/surfaces.md
grep -nF '## Send, read, acknowledge, reply and kinds' $S/contract-tests.md
grep -nF '`consumption`, `safe_to_retry`' $S/surfaces.md
grep -nF 'Evidence without the effect key where one is required' $S/surfaces.md
```
Scope-string check of inserted text:
`grep -nE 'agent-bus start|launch-child|seat\.(configure|start|report|pause|status)|wake\.handover_|#handover|#seats|#terminal-backend' docs/design/slice-1-contracts/fragments/WP07-*.md`
prints nothing.

## Acceptance criteria

- [ ] `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (the operator may supply a private pattern
      list with `--patterns <file>`; never print or copy that file's contents).
- [ ] Per-file validation exits 0 (A14; whole-package checks are WP14 gates):
      ```text
      GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --files vectors/messaging.json,schemas/http/message.ack.request.schema.json,schemas/http/message.ack.response.schema.json,schemas/http/message.delivery.request.schema.json,schemas/http/message.delivery.response.schema.json,schemas/http/message.plan.request.schema.json,schemas/http/message.plan.response.schema.json,schemas/http/message.read.request.schema.json,schemas/http/message.read.response.schema.json,schemas/http/message.reconcile.request.schema.json,schemas/http/message.reconcile.response.schema.json,schemas/http/message.reply.request.schema.json,schemas/http/message.reply.response.schema.json,schemas/http/message.send.response.schema.json,schemas/cli/message.ack.response.schema.json,schemas/cli/message.delivery.response.schema.json,schemas/cli/message.plan.response.schema.json,schemas/cli/message.read.response.schema.json,schemas/cli/message.reconcile.response.schema.json,schemas/cli/message.reply.response.schema.json,schemas/cli/message.send.response.schema.json docs/design/slice-1-contracts
      ```
- [ ] The fragment target greps in T041 each print a line, and the scope-string check prints nothing.
- [ ] `git diff --name-only` against the lane base lists only owned files.
- [ ] Four new vectors exist: `msg-send-membership-switch`, `msg-operator-handoff`,
      `msg-delivery-nonparty-evidence`, `msg-reply-after-leave`, each with a row in
      `WP07-contract-tests.md`; `WP07-freeze.md` has exactly the 8 rows.
- [ ] Each `closed` row names a vector or schema change that fails on the old text:
      R-02 (`msg-send-membership-switch` step 11 would deliver to `lead2`), R-17 (`role:operator` was
      `recipient_unknown`), R-31 (old effects form fails the new ack schema), R-36 (the old operator
      and lead views carried `evidence`), OI-58 (new assertion; the visibility sentence is new text).
- [ ] **Narrow-check fix (R2-1, 2026-11-28):** every retained `message.send` in `messaging.json` was
      inspected, schema-labelled and unlabelled, nested `schedule`/`background` steps included (all 38
      are labelled today; there are no unlabelled sends in this file), and each carries the expected
      `session` and `project`; a script reports 0 sends without them.
- [ ] **Narrow-check fix (R2-1, 2026-11-28):** each successful non-dry-run removal in `messaging.json`
      (`msg-role`, `msg-not-member`) is bound to its preview digest by a preceding dry run; the digest
      is present only when `dry_run` is false.

## Definition of Done

- T037 to T041 done, each recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- All acceptance criteria hold; the four fragments exist and follow the protocol.
- Commits touch only owned files and end with the attribution line your harness requires.

## Risks

- **Cross-WP schema drift (known coupling).** R-31 changes `op.message.ack.response`, which WP10's
  `store.json` `st-b` asserts (CR-WP07-1, Known-red); R-36 makes WP10's `st-c1` operator view
  semantically wrong while still schema-valid (CR-WP07-2). WP14 applies or forwards both. If WP10's
  prompt already rewrites those steps, WP14 marks the CRs applied by the owner.
- **Parallel schema owners.** `messaging.json` also asserts `session.join` (WP06 adds `unsupported` and
  drops launch exclusions), `session.remove` and `session.leave` (WP05), `work.assign`/`work.begin`
  (WP08), `governance.*` and `project.configure` (WP06) and `observation.report` (WP10). Your lane
  validates against WP01 + WP02 only; list any break you can foresee in Known-red. WP14's whole-package
  run is authoritative.
- **R-17 semantics are a design call in this prompt.** The plan names only "explicit human handoff".
  This prompt pins `choice_required` with an `operator` approver and the addressee's pointer, following
  slice-plan D6-L-10 ("`role:operator` can be vacant or held by an agent ... an explicit human
  handoff, `choice_required` with the operator as approver and the addressee preserved"). The catalogue
  message for `choice_required` ends "no session or launch was created", which is true but generic;
  changing it is WP01's file (raise a CR only if a reviewer insists).
- **R-02 code choice.** `not_member` with `membership_changed` mirrors the CLI's membership binding in
  surfaces "CLI" (WP05's text), so one code means one thing on both sides. A reviewer may prefer
  `state_conflict`; keep `not_member` unless WP05's text changes.
- **Reconcile facet narrowing** (`facet` enum `["consumption"]`) is consistent with A1 but changes a
  request schema no id names. Only the moved `st-i` used `handover`.
- **Vector volume.** `msg-send-membership-switch` is long (14 steps); copy step bodies from the cited
  vectors rather than writing them fresh, and keep placeholder ids unique within the vector.
- **Brief contradictions found.** The WP table gives WP07 the `delivery_detail`/`delivery_view` `$defs`;
  A14 gives `common.schema.json` to WP01 (followed). A1/R2-8 describe a WP02 stub or change request;
  WP02 instead removes Handover whole, so you copy from the base tree (followed). The plan estimates +3
  vectors for WP07; this prompt adds 4 (one per closed behaviour id needing new evidence).

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14):
1. `go vet ./...` and `go test ./...` pass.
2. `contract-test validate --files` on WP07's 21 files reports no error (in place of whole-package
   validation, which is a WP14 gate).
3. The WP touched only its owned files and its own `fragments/WP07-*`.
4. Every id the WP owns (R-02, R-15, R-17, R-31, R-36, OI-54, OI-55, OI-58) has a row in
   `WP07-freeze.md`, and each `closed` row that changes behaviour names a vector or schema change that
   fails on the old text.
5. Hygiene passes on the changed files.

Also check: every send (nested ones included) carries `session` and `project`; the membership check
precedes the kind rule and recipient resolution in the text; the Messages fragment carries the effect
key, the consumption reconciliation row and the evidence paragraph, with no handover row and no
scope-gate string; nonparty delivery views carry no `evidence`; the ack effects use `common#/$defs/effect`.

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
