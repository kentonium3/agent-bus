---
work_package_id: WP08
title: Work and roster
dependencies:
- WP01
- WP02
requirement_refs:
- FR-006
- FR-007
- FR-002
- FR-009
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 8c1be005caac30d11b481148ef1417564b1626e9
created_at: '2026-11-28T21:55:11.181609+00:00'
subtasks:
- T042
- T043
- T044
- T045
- T046
- T047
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
- docs/design/slice-1-contracts/vectors/work.json
- docs/design/slice-1-contracts/vectors/roster.json
- docs/design/slice-1-contracts/schemas/events/alert.schema.json
- docs/design/slice-1-contracts/schemas/http/project.roster.request.schema.json
- docs/design/slice-1-contracts/schemas/http/project.roster.response.schema.json
- docs/design/slice-1-contracts/schemas/http/work.assign.request.schema.json
- docs/design/slice-1-contracts/schemas/http/work.assign.response.schema.json
- docs/design/slice-1-contracts/schemas/http/work.begin.request.schema.json
- docs/design/slice-1-contracts/schemas/http/work.begin.response.schema.json
- docs/design/slice-1-contracts/schemas/http/work.cancel.request.schema.json
- docs/design/slice-1-contracts/schemas/http/work.cancel.response.schema.json
- docs/design/slice-1-contracts/schemas/http/work.finish.request.schema.json
- docs/design/slice-1-contracts/schemas/http/work.finish.response.schema.json
- docs/design/slice-1-contracts/schemas/http/work.read.request.schema.json
- docs/design/slice-1-contracts/schemas/http/work.read.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/project.roster.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.assign.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.begin.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.cancel.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.finish.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.read.response.schema.json
- docs/design/slice-1-contracts/fragments/WP08-*
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP08 - Work and roster

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Close the work and roster contract items of the slice-1 freeze: cancel of un-begun work (FR-006), the
narrow wake-readiness override on `work assign` (FR-007, F3), the non-deduplicating destination and
failure-receipt evidence (R-06, R-11), the effect key on `work finish` (R-29), `waiting_since` restart
(OI-37) and the documented assignment recheck (OI-53). Deliver the vectors, the schema changes in your
own files, and fragments that WP14 splices into `surfaces.md` and `contract-tests.md`.

## Context

- Mission: freeze `docs/design/slice-1-contracts/` (61 ids closed or retired) and move headless launch
  to `docs/design/slice-4-contracts/`. **Wave 2.** You run after WP01 (shared groundwork) and WP02
  (slice-4 move) have merged, in parallel with WP03 to WP07, WP09, WP10 and WP13. WP14 (wave 3) splices
  your fragments, applies change requests and runs the whole-package gates.
- Nobody depends on WP08 except WP14.

### Rulings and amendments that apply (copied from plan.md; later items win)

- **F3.** The poll-only override is a flag on `work assign` (`--allow-not-wake-ready`, request member
  `allow_not_wake_ready`). The provider floor is WP04's; readiness counting only after nonce
  confirmation is WP03's (K-19, OI-63; the OI-63 row is WP04's).
- **F8.** Freeze rows hold id, status, a one-line disposition and a location only. No links, no
  evidence, no reviewer text.
- **F10.** Retired with a reason counts as frozen.
- **A1, as narrowed by A14.** The effect key (hex SHA-256 of `["handover", <delivery id>]`), the rule
  that external effects for a delivery carry it, and the `message.reconcile` consumption rows stay in
  slice 1 in Messages (WP07). Only the `wake.handover_*` operations, the handover facet states and the
  handover rows of the reconcile table move to slice 4. `work-reconcile-destination` and R-06, R-11 and
  R-29 rely on the retained text.
- **A4.** OI-37 is WP08's (the plan's WP table still lists it under WP06; A4 wins, and WP06's prompt
  writes no OI-37 row).
- **A12 (B12) The override is narrow (spec FR-007).** `--allow-not-wake-ready` waives only the
  wake-readiness reason. Project, grant, lead and capacity checks still apply. WP08 adds the vector with
  an ineligible assignee plus the override.
- **A14 (wins over the WP table, the shared-file rule, A1, A3, R2-1, R2-8).** One owner per file.
  `surfaces.md`, `contract-tests.md`, `README.md` and `freeze.md` are WP14's; you change them only
  through fragments. `work.json` (including the `work-reconcile-destination` rewrite) is yours; WP02
  copied the moved vectors from the base tree and never edits it. Pre-decided by WP01 (do not edit
  WP01 files):
  - **R-02.** `message.send.request` has required members `session` (a `session_id`) and `project` (a
    `slug`). Each wave-2 owner adds them to every send in its own files; `work.json` is yours.
  - **R-30.** `session.remove.request` requires `expected_effects_sha256` when `dry_run` is false (and
    still forbids it when `dry_run` is true). Each owner adds the digest to its own non-dry-run
    removals; `work.json` is yours. WP05 keeps the removal rule text.
  - **R-11.** `common` `$defs.evidence` admits `recovered_result` for a delivery finished as `failed`,
    carrying the destination failure receipt (WP01 documented this on the `reference` member; it added
    no outcome conditional and left the pairing to WP08).
  - **Harness (WP01 T006).** `provider_handover` args: `effect_key`, `expect` (`accepted`,
    `duplicate`), optional `note`, optional `dedup` (boolean, default true; `false` is the
    **non-deduplicating destination double** of R-06: it applies every effect it receives and never
    answers `duplicate`), optional `result` (`applied` default, or `failed`: the double records the
    effect as failed and issues a failure receipt, R-11), optional `into` (binds the reference the
    double issued). Per-action `args` are strict (`additionalProperties: false`).
- **A15 (narrow-check fixes routed to owners).** R2-1: every owner of a `message.send` request inspects
  every retained send in its own files, unlabelled negatives included, and supplies the expected session
  and project; successful non-dry-run removals are bound to their preview digest (WP01 owns the schema
  rule, required only when `dry_run` is false; WP05, WP07, WP08 and WP10 bind in their own files).
- **Scope gate (SC-006).** Text your fragments insert into slice 1, and your own vectors and schemas,
  must not name `seat.<op>`, `wake.handover_*`, `agent-bus start` or `launch-child`, and must not link to
  `#seats` or `#terminal-backend`. Verified on the base tree: none of your files or sections does today;
  keep it so.

### What WP01, WP02 and WP05 pinned (rely on these)

- **WP02 fragment conventions.** One fragment file may hold several entries separated by a line
  containing only `---`. Each entry starts with `Target: <file>`, then `Section: "<exact heading text
  without #>"` or `Row: <CLI command>`, then `Mode: replace | add-after "<heading>" | remove`, then
  `Builds on: <earlier fragment>` if any. Partial removal or replacement inside a section uses `From:
  "<exact first line>"` and `Through: "<exact last line>"`.
- **WP02 Known-red.** `work.json` is not known-red from the move: it names no moved schema and calls no
  moved route (verified). WP02's CR-WP02-1 to CR-WP02-7 do not target your sections.
- **WP05 digest convention (T026).** In the preceding dry run, move `/data/effects_sha256` from `ignore`
  to `bind` (variable `remove.digest`); in the non-dry-run removal, add
  `"expected_effects_sha256": "<64-hex placeholder>"` to the body and subst
  `/http/body/expected_effects_sha256`: `remove.digest`. Refusal removals carry a literal digest.
- **WP11 runner.** `go run ./cmd/contract-test validate --files <p1,p2,...> <pkg>` runs load and checks
  1 to 6 and 8 and reports only on the named package-relative files.

### Repository facts you build on (verified against the base tree)

- `work.json`: suite `work`, surface `http`, setup `team`, 16 vectors (`work-happy` ...
  `work-lead-rejoin-alert`). `roster.json`: 4 vectors (`roster-eligible`, `roster-available`,
  `roster-requirement`, `roster-guards`).
- Sends in your files: exactly one, `work-happy` step 2 (`POST /v1/message/send`, labelled
  `op.message.send.request:1`, actor `worker`, to the lead). `roster.json` has none.
- Removals: `work-remove-holder` step 2 (`dry_run: true`, `/data/effects_sha256` ignored) and step 3
  (`dry_run: false`, no digest). No others.
- `work-reconcile-destination` has **no** `wake.handover_*` step; its two job submissions are
  `provider_handover` harness steps (3 `accepted`, 10 `duplicate`) and step 11 is `provider_assert`
  `effects: 1`. Step 9 uses the literal reference `example-destination-job-1` (body and expected
  evidence). **Bug:** step 2 (`message.delivery`, before `heartbeat_stop`) expects
  `"consumption": "stalled"` and compares it; at that point the delivery is `leased`.
- Team fixture: actors `lead`, `worker`, `reviewer` (bound `lead.session`, `worker.session`,
  `reviewer.session`, bearers `<actor>.session_bearer`); worker reports `wake_readiness` `ready` with
  `interval_seconds` 2 and heartbeats with readiness `ready`; reviewer heartbeats with readiness null.
  Project policy (`fixtures/project.json` step 6): `lead` limit 1, needs approval; `reviewer` limit 1,
  capacity 0, no approval, grants `[]`; `worker` limit 3, capacity 2, grants include `work`.
  `reg.bearer` allows 10 registrations (4 used after `roster-available` registers `worker3`).
- `work-assign-guards` step 2 (reviewer as assignee) refuses with `data.reasons`
  `["wake_unknown", "no_capacity", "requirement_unmet"]`; step 0 (worker as caller) is 403 with
  `data.capability` `assign`; `work-assign-not-ready` yields `["wake_not_ready"]`.
- `http/work.cancel.request`: `force` is `{"const": true}` and **required**. `http/work.finish.request`
  carries optional `evidence` (`common` `evidence`: `kind`, `effect_key`, `note`, `reference`).
  `http/work.assign.request` has `additionalProperties: false` and no override member.
- `events/alert.schema.json` (`urn:agent-bus:contract:event.alert:1`): `rule` enum
  `delivery_stalled`, `handover_uncertain`, `not_begun`. `common` `$defs` `exclusion` and
  `refusal_data` reasons include `seat_paused` (WP01's file; plan change 7 leaves slice-4-only shared
  values in place).
- `surfaces.md` CLI rows: `work finish` is `--conversation C --request M --outcome O --body-file F|-
  [--evidence K]` (no effect key); `work cancel` is `--conversation C --request M --force`.
- Freshness: a readiness observation is fresh while server time is before `received_at` plus three
  times its `interval_seconds` ("Expiry, rules and timing", WP10's).
- `join.json` `join-slot-full` step 4 is a `governance.acknowledge` that returns `choice_required`
  (409) when the role has no open slot; the intent returns to `available` (Join flow, mint guard 4).

## Owned files

Edit only these files. A change anywhere else goes as a change request in your `fragments/WP08-freeze.md`.

- `docs/design/slice-1-contracts/vectors/work.json`, `vectors/roster.json`
- `docs/design/slice-1-contracts/schemas/events/alert.schema.json`
- `docs/design/slice-1-contracts/schemas/http/{work.assign,work.begin,work.cancel,work.finish,work.read,project.roster}.{request,response}.schema.json`
  (12 files)
- `docs/design/slice-1-contracts/schemas/cli/{work.assign,work.begin,work.cancel,work.finish,work.read,project.roster}.response.schema.json`
  (6 files)
- `docs/design/slice-1-contracts/fragments/WP08-*` (you create `WP08-surfaces.md`,
  `WP08-contract-tests.md`, `WP08-freeze.md`)

Read but do not edit: `surfaces.md`, `contract-tests.md`, `README.md` (WP14); `catalogue.json`,
`schemas/{common,envelope,vector}.schema.json`, `schemas/http/message.send.request.schema.json`,
`schemas/http/session.remove.request.schema.json`, `vectors/fixtures/*` (WP01); every other vector and
schema file; WP01's and WP02's merged fragments.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| R-06 | closed | Non-deduplicating destination double; accepted once, finished as failed with evidence, executed once | surfaces.md "Work"; vector `work-destination-no-dedup` |
| R-11 | closed | `recovered_result` evidence allowed for `failed`, carrying the destination failure receipt; vector shared with R-06 | surfaces.md "Work" (`work.finish`); vector `work-destination-no-dedup` |
| R-29 | closed | `work finish` accepts the effect key; the retry vector uses a job reference the double issued | surfaces.md "CLI" row `agent-bus work finish`; vector `work-reconcile-destination` |
| OI-37 | closed | `waiting_since` restarts when the intent returns to `available`; `roster-available` asserts it after a return to `available` | surfaces.md "Roster"; vector `roster-available` |
| OI-53 | closed | The lead re-reads the roster before assigning; assignment rechecks project, grant, lead, capacity and readiness, and the override waives readiness only | surfaces.md "Work", "Roster"; vector `work-assign-override-ineligible` |
| OI-62 | closed | K-18 (FR-006): an un-begun pending request is cancelled without force and withdrawn with no external effect | surfaces.md "Work" (`work.cancel`); vectors `work-cancel-pending`, `work-cancel-begun` |

FRs delivered: FR-006 (whole); FR-007 (the override half; floor WP04, readiness after nonce WP03);
FR-002 (1 of 9: `work-reconcile-destination`); FR-009 (the six rows above).

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by
  hand.
- Implementation command:
  `spec-kitty agent action implement WP08 --agent <name> --mission slice-1-contracts-01M8HWBH`

Conventions for every new or edited step below: copy the nearest existing step of the same operation
in `work.json` as the template (same envelope, `ignore`, `vars`, `templates`); give every new keyed
request a fresh idempotency key `example-key-wp08-NN` (unique in the package); bind ids with `bind` and
reuse them with `subst`/`vars`; use `subst` for session ids (`reviewer.session`, not a literal).
Literal identifiers must keep the `example` infix (OI-44).

### Subtask T042: Cancel of un-begun pending work (FR-006, K-18, OI-62)

**Purpose.** A lead can withdraw work nobody has begun, with no external-effect question.

**Steps.**
1. `http/work.cancel.request.schema.json`: drop `force` from `required`; keep
   `"force": {"const": true}` and add its `description`: "Required unless the delivery is pending and
   was never begun (claim_epoch 0)." Keep `additionalProperties: false`. `cli/work.cancel.response` and
   `http/work.cancel.response` already admit the result (`delivery_detail` with `external_effect` null);
   do not change their shape.
2. New vector `work-cancel-pending` (title "A pending request nobody has begun is cancelled without
   force: withdrawn, no external effect"; cites `K-18`, `OI-62`, `O6`):
   - 0 `work.assign` lead to worker (template `work-reconcile-destination` step 0; bind `m.r`, `d.r`).
   - 1 `work.cancel` as lead, body `{"schema_version": 1, "request": <m.r>}` (no `force`), expect 200
     `ok`: `obligation.state` `cancelled`, `obligation.delivery.consumption` `withdrawn`;
     `delivery.consumption` `withdrawn`, `claim_epoch` 0, `evidence` `[]`, `external_effect` **null**;
     `effects` `obligation` (template `{m.r}/{worker.session}`) then `delivery` (`d.r`), each `applied`.
   - 2 `work.begin` as worker on `d.r`: 409 `state_conflict` (a withdrawn delivery is never begun).
   - 3 `work.read` `view=requested` as lead: the obligation is listed `cancelled` (template
     `work-happy` step 6).
   Fails on the old text: step 1's body is invalid against the old request schema (`force` required),
   and the old rule refused a pending delivery with a live assignee.
3. New vector `work-cancel-begun` (title "Once begun, a cancel without force is refused"; cites `K-18`,
   `OI-62`): assign, begin (template steps 0-1), then `work.cancel` without `force`: 409
   `state_conflict`, `data` null, nothing changed; then `work.read` `view=assigned` as worker shows the
   obligation still `open` with delivery `leased`.
4. Text (T047): the new `work.cancel` paragraph (verbatim below) and the CLI row
   `--conversation C --request M [--force]`.

**Files.** `http/work.cancel.request.schema.json`, `vectors/work.json`.

**Validation.** `validate --files` on both files reports no error; step 1 of `work-cancel-pending`
would fail request-schema validation if `force` were still required.

### Subtask T043: The narrow wake-readiness override (FR-007, F3, A12, OI-53)

**Purpose.** A lead may assign a poll-only worker deliberately; nothing but readiness is waived.

**Steps.**
1. `http/work.assign.request.schema.json`: add `"allow_not_wake_ready": {"type": "boolean",
   "description": "When true, the wake-readiness reasons (wake_not_ready, wake_stale, wake_unknown) do
   not make the assignee ineligible. Every other check still applies. Absent means false."}`. Not
   required.
2. New vector `work-assign-override` (title "A poll-only worker is refused without the override and
   assigned with it"; cites `F3`, `K-19`, `FR-007`):
   - 0 `heartbeat_stop` worker; 1 `heartbeat` worker `refresh: true`, `readiness: null`,
     `every_seconds: 1` (poll-only: the lease stays live, no readiness is reported); 2 `wait` 7
     (beyond three times the 2-second interval, so the last readiness observation is no longer fresh).
   - 3 `work.assign` lead to worker without the member: 409 `state_conflict`, `data.reasons`
     `["wake_stale"]`.
   - 4 the same with `"allow_not_wake_ready": true` (new key): 201 `ok`, the normal assign result
     (template `work-reconcile-destination` step 0).
   If WP01's merged README gives the heartbeat harness a readiness interval other than 2 seconds, size
   the wait to exceed three times it and say so in a `note`.
3. New vector `work-assign-override-ineligible` (title "The override waives readiness only: lead,
   grant, target and capacity still refuse"; cites `A12`, `OI-53`, `SEM-5`), every assign with
   `"allow_not_wake_ready": true`:
   - 0 caller `worker` (template `work-assign-guards` step 0): 403 `forbidden`, `data.capability`
     `assign`.
   - 1 lead to an unknown session `s-example0000000000000000099`: 422 `recipient_unknown`, pointer
     `/assignee`.
   - 2 lead to `reviewer.session`: 409 `state_conflict`, `data.reasons`
     `["no_capacity", "requirement_unmet"]` (the waived `wake_unknown` is not listed; capacity 0 and no
     `work` grant are not waived).
   - 3 and 4: two plain assigns lead to worker (201 each, filling capacity 2); 5 a third with the
     override: 409 `state_conflict`, `data.reasons` `["no_capacity"]`.
   Fails on the old text: the old request schema rejects the member (`additionalProperties: false`).
4. Text (T047): `work.assign` gains the override paragraph and the OI-53 paragraph (below); the CLI row
   gains `[--allow-not-wake-ready]`.

**Files.** `http/work.assign.request.schema.json`, `vectors/work.json`.

**Validation.** `validate --files` on both files reports no error. The reasons arrays follow the Roster
order.

### Subtask T044: Destinations, failure receipts and the effect key on finish (R-06, R-11, R-29, FR-002)

**Purpose.** Show that a non-deduplicating destination runs a job once, that a failed job can be
finished from its failure receipt, and that the retry path uses a reference the destination issued.

**Steps.**
1. New vector `work-destination-no-dedup` (title "A destination that does not deduplicate: accepted
   once, finished as failed from its failure receipt, executed once"; cites `R-06`, `R-11`, `XV-16`):
   - 0 assign (bind `m.r`, `d.r`); 1 begin (template `work-reconcile-destination` steps 0-1).
   - 2 `message.delivery` as lead, binding `/data/deliveries/0/effect_key` to `eff.r`; expect
     `consumption` `leased`.
   - 3 harness `provider_handover` `{"effect_key": <eff.r>, "expect": "accepted", "dedup": false,
     "result": "failed", "into": "job"}` with a `note`: the begun work submits its job to a destination
     that does not deduplicate; the destination records the job as failed and issues a failure receipt.
   - 4 `heartbeat_stop` worker; 5 `wait` 8; 6 rejoin with continuity (template
     `work-reconcile-destination` step 6: auth `worker.session_bearer`, body bearer hash
     `sha256:worker.session_bearer3`; later worker steps use `worker.session_bearer3`).
   - 7 `work.finish` `outcome` `failed`, `evidence` `{"kind": "recovered_result", "effect_key":
     <eff.r>}` (no reference): 409 `state_conflict`, note "a failed outcome from recovered evidence
     needs the destination's failure receipt".
   - 8 `work.finish` `outcome` `failed`, `evidence` `{"kind": "recovered_result", "effect_key":
     <eff.r>, "reference": <job>}`: 201 `ok`, reply `outcome` `failed`, obligation closed (template
     `work-stalled-finish` step 7).
   - 9 `message.delivery` as lead: the request's delivery is `acknowledged` and its `evidence` holds
     that `recovered_result` item (`vars` on `effect_key` and `reference`).
   - 10 `provider_assert` `{"effect_key": <eff.r>, "effects": 1}`: executed once; nothing resubmitted.
   Subst the reference from the variable that `into` binds. WP01's text says `into` "binds the
   reference the double issued"; read the merged `vector.schema.json` `provider_handover` branch and
   `fragments/WP01-readme.md` "Harness actions" row for the exact variable name (`job`, or a member
   form such as `job.reference`) and use that. If WP01 left it unpinned, use `job` and add a
   `CR-WP08-n` asking WP14 to state it in README "Harness actions".
   Fails on the old text: step 8 is refused by the old rule (`failed` needed `holder_no_effect` or
   `destination_absent`).
2. Rewrite `work-reconcile-destination` (FR-002; it stands without the launch path and keeps its two
   job submissions and its one-effect assertion):
   - step 2: fix the expected `consumption` to `leased` (the holder is still live; base-tree bug);
   - step 3: add `"into": "job"` (default `dedup`, so the double deduplicates);
   - step 9: replace the literal `example-destination-job-1` in the body with a subst from the bound
     job reference, and the expected `/data/delivery/evidence/0/reference` with a `vars` entry on it
     (R-29: the retry uses a job reference the double issued);
   - steps 3 and 10: notes describe destination job submissions under the delivery's effect key; keep
     steps 10 (`duplicate`) and 11 (`effects: 1`) as they are; keep the title and id.
3. `http/work.finish.request.schema.json`: add a `description` on `evidence`: "Required to finish a
   stalled delivery. completed needs recovered_result; failed needs holder_no_effect, destination_absent
   with the effect_key, or recovered_result with the effect_key and the destination's failure receipt
   as reference (R-11)." No conditional: the pairing is a semantic `state_conflict`, as for
   `message.reconcile`.
4. Text (T047): `work.finish` evidence rule, the destination paragraph, and the `work finish` CLI row
   `--conversation C --request M --outcome O --body-file F|- [--evidence K [--effect-key E] [--reference
   R] [--note-file F]]` (the same evidence options as `work begin` and `message reconcile`).

**Files.** `vectors/work.json`, `http/work.finish.request.schema.json`.

**Validation.** `validate --files vectors/work.json,schemas/http/work.finish.request.schema.json`
reports no error; `grep -c 'example-destination-job' docs/design/slice-1-contracts/vectors/work.json`
prints 0.

### Subtask T045: `waiting_since` restarts on a return to `available` (OI-37)

**Purpose.** The roster's wait order reflects how long an agent has been waiting this time.

**Steps.** Extend `roster-available` (keep its id; new title "Available agents are listed separately
and are not assignable; waiting_since restarts when an intent returns to available"; add cite `OI-37`):
1. Step 2 (roster read): move `/data/available/0/waiting_since` from `ignore` to `bind` `w3.waiting1`.
2. Append:
   - `wait` 2;
   - `session.leave` as `reviewer` (body `{"schema_version": 1}`, template `work-successor-lead` step 4):
     the reviewer slot opens;
   - `session.join` as `worker3` (base bearer) with `project` `example-project`, `role` `reviewer`,
     `from_intent` `worker3.intent`, the same `bearer_sha256` subst as step 1: 200 `ok`, intent
     `awaiting_acknowledgement` (bind its id `worker3.intent2` and `/data/policy/digest` `w3.digest`);
   - roster read (`role` `worker`): `available` is `[]` (worker3 is no longer waiting);
   - register `worker4` with `reg.bearer` (template step 0, machine `example-machine-worker4`), join it
     scoped to `reviewer`, acknowledge: the reviewer slot is full again;
   - `wait` 2;
   - `governance.acknowledge` as `worker3` for `worker3.intent2` with `w3.digest`: 409
     `choice_required` (template `join.json` `join-slot-full` step 4), the intent is back in
     `available` with scope null;
   - roster read: `available[0].agent.id` is `worker3.agent` and `available[0].waiting_since` is
     `differs` from `w3.waiting1`.
3. Text (T047), Roster: "`waiting_since` is the server time at which the intent last entered
   `available`: its creation in that state, or its return to it when a mint guard fails (OI-37). It
   restarts on every return."

**Files.** `vectors/roster.json`.

**Validation.** `validate --files vectors/roster.json` reports no error. The matcher has no ordering
comparison; `differs` catches the realistic wrong answer (the agent's original waiting time). Say so in
the vector's `note`.

### Subtask T046: R-02 sends, R-30 digests, alert schema (narrow-check fix R2-1)

**Purpose.** Migrate your own files to WP01's tightened request schemas, and mark slice-4-only values.

**Steps.**
1. Every `message.send` in `work.json` and `roster.json`, labelled or not (today exactly `work-happy`
   step 2, plus any you add): add `"session": "s-example0000000000000000023"` with subst
   `/http/body/session`: `worker.session` (the sender's own session) and `"project":
   "example-project"`. Re-scan with the command in Acceptance criteria.
2. `work-remove-holder`: step 2 (dry run) moves `/data/effects_sha256` from `ignore` to `bind`
   `remove.digest`; step 3 (`dry_run: false`) adds `"expected_effects_sha256":
   "00000000000000000000000000000000000000000000000000000000000000e5"` and subst
   `/http/body/expected_effects_sha256`: `remove.digest` (WP05's convention). Dry runs carry no digest.
3. `events/alert.schema.json`: keep `$id` and the enum (the store `manager/alerts` schema, WP10's, and
   the slice-4 snapshot use the same values). Add on `rule` the description: "handover_uncertain is
   reserved for the deferred handover facet and is never raised in slice 1." Add on `episode`: "1 for
   the first episode of a rule and delivery; the next episode is the previous plus 1."
4. Review your other 17 schema files for launch or handover-operation wording in `title`/`description`
   (none today) and leave shapes unchanged unless T042-T045 need them.

**Files.** `vectors/work.json`, `vectors/roster.json`, `schemas/events/alert.schema.json`.

**Validation.** `validate --files` on the three files reports no error (WP01's schemas make a send
without `session`/`project`, or a non-dry-run removal without the digest, an error).

### Subtask T047: Fragments and freeze rows

**Purpose.** Hand WP14 the exact text, index rows and freeze rows.

**Steps.**
1. `fragments/WP08-surfaces.md`, every entry `Target: docs/design/slice-1-contracts/surfaces.md`:
   - `Section: "Work"`, `Mode: replace`. The base section with these changes:
     - `work.assign`, after the self-address and `recipient_unknown` sentence: "**`allow_not_wake_ready`**
       (CLI `--allow-not-wake-ready`; F3): when true, the eligibility rule ignores the wake-readiness
       reasons `wake_not_ready`, `wake_stale` and `wake_unknown`, so a lead can assign a poll-only
       worker. It waives nothing else: the lead check, the grant, the assignee's project and state,
       `lease_expired`, `no_capacity` and `requirement_unmet` still apply, and `data.reasons` lists only
       the reasons not waived." Then OI-53: "The roster is a snapshot (`revision`, `observed_at`). A lead
       re-reads it before assigning, and the assignment transaction rechecks the project, the grant, the
       lead, the capacity and the readiness (unless waived), so a stale roster never assigns an
       ineligible session."
     - `work.finish`: "`failed` needs `holder_no_effect`, `destination_absent` with the `effect_key`, or
       `recovered_result` with the `effect_key` and the destination's failure receipt as `reference`
       (R-11)." The CLI carries `--effect-key` and `--reference` with `--evidence` (R-29).
     - After `work.finish`, a new paragraph: "**A destination that does not deduplicate** (R-06). The
       effect key lets a destination recognise a resubmission, but the bus cannot make it honour the
       key. An assignee whose destination does not deduplicate never resubmits after losing its claim:
       it finishes from what the destination recorded, `completed` with `recovered_result`, or `failed`
       with `recovered_result` and the destination's failure receipt. Claiming `destination_idempotent`
       for such a destination is false evidence; the reconcile rule's demand for the destination's own
       `reference` makes that claim checkable."
     - `work.cancel`, replacing the base paragraph: "**`work.cancel`** (grant `assign`). The request must
       be one the caller requested, **or the caller must be the project's current lead** (a successor
       lead disposes of work its departed predecessor requested); anyone else is `not_found`. Its
       obligation must be `open` (else `state_conflict`). **Without `force`** (K-18): allowed only while
       the delivery is `pending` and was never begun (`claim_epoch` 0); nothing external can have
       happened, so `external_effect` stays null. A delivery ever begun (`leased`, `stalled`, or
       `pending` again after a reconcile) is `state_conflict`. **With `force: true`:** allowed when the
       delivery is `pending` and never begun, the assignee session is `gone`, `left` or `retired`, or the
       delivery is `stalled`; otherwise `state_conflict`. In one transaction: the obligation becomes
       `cancelled`, the delivery `withdrawn`, and `external_effect` `unknown` when the delivery had been
       begun (else null)." Keep the base `effects`, original-requester and withdrawn-forever sentences.
     - "Only `work finish` discharges, apart from a forced cancel" becomes "apart from a cancel"; "a
       handover" in that list becomes "an external-effect submission".
   - `Section: "Roster"`, `Mode: replace`: the base section with the `seat_paused` row's "When" cell
     replaced by "reserved for the deferred slice-4 seats; never produced in slice 1 (a slice-1 session
     has `seat` null)", the OI-37 sentence after "by `waiting_since`, then agent id.", and one closing
     sentence: "`work.assign` applies the same rule in its own transaction ([Work](#work))."
   - `Section: "Stall alerts"`, `Mode: replace`: the base section with the `handover_uncertain` table row
     removed and, after the table: "The rule value `handover_uncertain` is reserved for the deferred
     handover facet and is never raised in slice 1." Keep every other sentence.
   - `Row: agent-bus work assign`, `Mode: replace`: `| \`agent-bus work assign\` | \`work.assign\` |
     \`--conversation C --assignee S --subject T --body-file F\|- [--work-ref R]
     [--allow-not-wake-ready]\` |`.
   - `Row: agent-bus work finish`, `Mode: replace`, and `Row: agent-bus work cancel`, `Mode: replace`,
     with the options from T044 and T042. Rows `work begin`, `work read` and `project roster` stay as
     they are (write no entry for them).
2. `fragments/WP08-contract-tests.md`, `Target: docs/design/slice-1-contracts/contract-tests.md`:
   - `Section: "Assignment, begin, finish, obligations and stall detection"`, `Mode: replace`: the base
     intro lines and table, plus rows for `work-cancel-pending` (`ok`, `state_conflict`; K-18, OI-62,
     O6), `work-cancel-begun` (`ok`, `state_conflict`; K-18, OI-62), `work-assign-override`
     (`ok`, `state_conflict`; F3, K-19, FR-007), `work-assign-override-ineligible` (`ok`, `forbidden`,
     `recipient_unknown`, `state_conflict`; A12, OI-53, SEM-5), `work-destination-no-dedup` (`ok`,
     `state_conflict`; R-06, R-11, XV-16). "What the test asserts" equals the vector title; "Cites"
     equals the vector `cites`.
   - `Section: "The lead roster and the assignment eligibility rule"`, `Mode: replace`: the
     `roster-available` row gets the new title, codes `ok`, `choice_required`, and cite `OI-37`.
3. `fragments/WP08-freeze.md`: `## Rows` with the six rows of "Ids closed by this WP" (header
   `| Id | Status | Disposition | Location |`); `## Known-red`; `## Change requests` with:
   - `CR-WP08-1 | target: surfaces.md "Not in slice 1" (owner WP02; builds on WP02-surfaces-removals.md)
     | change: in the list of deferred items, the cooperative work cancel becomes "cooperative work
     cancel of begun work", since slice 1 now cancels un-begun pending work without force | reason:
     OI-62`
   - any CR from T044 step 1 about the `into` variable name.
4. Known-red lists any cross-WP dependency you see, for example: `work.json` and `roster.json` assert
   envelopes whose schemas WP05 (`session.leave`, `session.remove`), WP06 (`session.join`,
   `governance.acknowledge`, `identity.register`, `project.configure`, `governance.plan`/`publish`) and
   WP07 (`message.*`) may change in parallel; your lane validates against WP01+WP02, and WP14's
   whole-package run is authoritative. Your own files must pass `validate --files`.
5. No fragment body may contain `agent-bus start`, `launch-child`, `seat.<operation>`,
   `wake.handover_`, `#seats` or `#terminal-backend`.

**Files.** the three fragment files.

**Validation.** The `grep -nF` commands in Acceptance criteria each print a line; the scope-string
check prints nothing.

## Acceptance criteria

- [ ] `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (the operator may supply a private pattern list
      with `--patterns <file>`; never print or copy that file's contents).
- [ ] Per-file validation exits 0:
      `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --files vectors/work.json,vectors/roster.json,schemas/events/alert.schema.json,schemas/http/project.roster.request.schema.json,schemas/http/project.roster.response.schema.json,schemas/http/work.assign.request.schema.json,schemas/http/work.assign.response.schema.json,schemas/http/work.begin.request.schema.json,schemas/http/work.begin.response.schema.json,schemas/http/work.cancel.request.schema.json,schemas/http/work.cancel.response.schema.json,schemas/http/work.finish.request.schema.json,schemas/http/work.finish.response.schema.json,schemas/http/work.read.request.schema.json,schemas/http/work.read.response.schema.json,schemas/cli/project.roster.response.schema.json,schemas/cli/work.assign.response.schema.json,schemas/cli/work.begin.response.schema.json,schemas/cli/work.cancel.response.schema.json,schemas/cli/work.finish.response.schema.json,schemas/cli/work.read.response.schema.json docs/design/slice-1-contracts`
      Whole-package coverage, index, cross-reference and scope checks are WP14 gates (A14), not yours.
- [ ] Fragment targets exist (each prints a line), with `S=docs/design/slice-1-contracts`:
      `grep -nxF '## Work' $S/surfaces.md`; `grep -nxF '## Roster' $S/surfaces.md`;
      `grep -nxF '## Stall alerts' $S/surfaces.md`; `grep -nxF '## Not in slice 1' $S/surfaces.md`;
      `grep -nF '| \`agent-bus work assign\` |' $S/surfaces.md`;
      `grep -nF '| \`agent-bus work finish\` |' $S/surfaces.md`;
      `grep -nF '| \`agent-bus work cancel\` |' $S/surfaces.md`;
      `grep -nxF '## Assignment, begin, finish, obligations and stall detection' $S/contract-tests.md`;
      `grep -nxF '## The lead roster and the assignment eligibility rule' $S/contract-tests.md`.
- [ ] Scope strings: `grep -nE 'seat\.[a-z]|wake\.handover_|agent-bus start|launch-child|#seats|#terminal-backend' $S/fragments/WP08-* $S/vectors/work.json $S/vectors/roster.json $S/schemas/events/alert.schema.json`
      prints nothing.
- [ ] New vector ids exist exactly once in the package: `work-cancel-pending`, `work-cancel-begun`,
      `work-assign-override`, `work-assign-override-ineligible`, `work-destination-no-dedup`.
- [ ] Each `closed` row in `WP08-freeze.md` names a vector or schema change that fails on the old text
      (T042-T045 state which step).
- [ ] `git diff --name-only feat/slice-1-contracts...HEAD` lists only owned files.
- [ ] **Narrow-check fix (R2-1, 2026-11-28):** every `message.send` in `work.json` and `roster.json`,
      unlabelled negatives included, carries the expected `session` and `project` (today only
      `work-happy` step 2). This prints nothing:
      `python3 -c "import json,sys;[print(f,v['id']) for f in sys.argv[1:] for v in json.load(open(f))['vectors'] for s in v['steps'] if s.get('http',{}).get('path')=='/v1/message/send' and not {'session','project'}<=set(s['http'].get('body') or {})]" $S/vectors/work.json $S/vectors/roster.json`
      (extend it to nested `args.steps` if you add background or scheduled sends).
- [ ] **Narrow-check fix (R2-1, 2026-11-28):** the successful non-dry-run removal in `work.json`
      (`work-remove-holder` step 3) carries `expected_effects_sha256` substituted from the digest bound
      by its preceding dry run (step 2, `remove.digest`); the dry run carries none.

## Definition of Done

- T042 to T047 done, each recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- All acceptance criteria hold; the three fragments exist and follow the protocol.
- Commits touch only owned files and end with the attribution line your harness requires.

## Risks

- **`into` variable name.** WP01 pinned that `provider_handover` `into` binds the issued reference but
  this prompt cannot verify the exact variable form; read WP01's merged schema and README fragment
  (T044 step 1).
- **OI-37 assertion strength.** No ordering matcher exists, so `roster-available` uses `differs`
  against the first waiting time. An implementation that reports the second intent's creation time
  would also pass; the surfaces text pins the rule. Do not invent a matcher.
- **Join-flow coupling.** The OI-37 steps use WP06's Join flow (menu answer `from_intent`, mint guard 4
  returning the intent to `available` with `choice_required`). If WP06's merged text changes the
  slot-failure result, WP14 reconciles; list it in Known-red.
- **Readiness timing.** `work-assign-override` relies on the 2-second interval and the 3x freshness
  rule (WP10's text). Size the wait from the merged text.
- **Slice-4 residue in shared values.** A1 moves the handover facet states to slice 4, but WP01's
  `delivery_detail` and `obligation_view` still carry `handover`/`handover_epoch`, and `common` reason
  enums keep `seat_paused` (plan change 7 leaves them). WP07's Messages text names `handover` a seam
  (always `not_handed`, `handover_epoch` 0 in slice 1). You mark `seat_paused` and the
  `handover_uncertain` alert rule reserved in text only; flag the rest for WP14's freeze judgment.
- **Base-tree bug.** `work-reconcile-destination` step 2 expected `stalled` while the claim was still
  leased; fixed in T044.
- **"Not in slice 1".** It lists cooperative work cancel as deferred; WP02 owns that section's fragment,
  so the wording fix goes as CR-WP08-1.

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14):
1. `go vet ./...` and `go test ./...` pass.
2. `contract-test validate --files` on WP08's own vector and schema files reports no error (in place
   of a whole-package validate; the index, coverage and scope gates are WP14's).
3. The WP touched only its owned files and its own `fragments/WP08-*`.
4. R-06, R-11, R-29, OI-37, OI-53 and OI-62 each have a row in `WP08-freeze.md`, and each `closed` row
   that changes behaviour names a vector or schema change that fails on the old text.
5. Hygiene passes on the changed files; the fragments carry no SC-006 strings.

Also check: the override waives exactly the three `wake_*` reasons and nothing else, in text and in
`work-assign-override-ineligible`; a cancel without `force` is refused for any delivery ever begun;
`work-destination-no-dedup` asserts `effects: 1` and the refusal without a reference; no literal job
reference remains in `work-reconcile-destination`; the one send and the one removal are migrated.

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

> Orchestrator note (2026-11-28): WP01 pins `provider_handover` `into` as binding the issued job
> reference to `<into>` and, when `result` is `failed`, the failure receipt to `<into>.receipt`.
> Use those names; no change request is needed for them.
