---
work_package_id: WP09
title: HTTP pipeline
dependencies:
- WP01
- WP02
requirement_refs:
- FR-009
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 8af4aa081a3003f8c29668c9ad2f25dbe0f55e56
created_at: '2026-11-28T21:55:22.229581+00:00'
subtasks:
- T048
- T049
- T050
- T051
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
- docs/design/slice-1-contracts/vectors/http-common.json
- docs/design/slice-1-contracts/schemas/http/error.schema.json
- docs/design/slice-1-contracts/schemas/http/health.live.request.schema.json
- docs/design/slice-1-contracts/schemas/http/health.live.response.schema.json
- docs/design/slice-1-contracts/schemas/http/health.ready.request.schema.json
- docs/design/slice-1-contracts/schemas/http/health.ready.response.schema.json
- docs/design/slice-1-contracts/schemas/http/http.unresolved.response.schema.json
- docs/design/slice-1-contracts/fragments/WP09-*
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP09 - HTTP pipeline

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Pin the shared HTTP request pipeline of the slice-1 contract package: bearer kind before session state
(OI-27), duplicate array items (OI-45), the request `Content-Type` check (OI-46), and the `session.join`
precedence decode -> `unsupported` -> scope (A10, R2-8). Migrate `vectors/http-common.json` to the R-02
`message.send` members, remove the launch residues from the five surfaces sections you own, and hand all
prose to WP14 as fragments.

## Context

Mission `slice-1-contracts-01M8HWBH` freezes `docs/design/slice-1-contracts/` (61 ids closed or
retired), moves headless launch to `docs/design/slice-4-contracts/` (WP02), and ships the Go runner
`cmd/contract-test` (WP11 to WP13). WP09 is a **wave-2** contract WP (lane group 1). It starts after
WP01 and WP02 have merged and runs in parallel with WP03 to WP08, WP10 and WP13. WP14 (wave 3) splices
your fragments into `surfaces.md` and `contract-tests.md`, merges your freeze rows and runs the
package-wide gates. Nothing else depends on WP09 directly, but WP06's Join flow text and WP12's matcher
read the rules you pin (see Risks).

### Rulings and amendments that apply (copied from plan.md; later items win)

- **F2.** `launch_id` stays as a seam; a non-null value is `unsupported`. `join-launch-and-scope` and
  `join-unknown-launch` are rewritten (by WP06).
- **F10.** Retired with a reason counts as frozen. **F8.** The public freeze table holds the id, status,
  a one-line disposition and the location only.
- **A8 (WP01 did the shared half).** `refusal_data.reason` gains `duplicate_item` and `content_type`; an
  HTTP step can omit the default `Content-Type` with `omit_content_type: true`, "for WP09's OI-46
  vector". The README "Running a step" text for it is WP01's.
- **A10.** WP06 makes a non-null `launch_id` on `session.join` refused as `unsupported` before the proof
  and scope rules; the request schema stops requiring proof alongside `launch_id`. "WP09 states the
  precedence (decode, then `unsupported`, then scope) in the Request pipeline section."
- **R2-5.** WP06 removes both schema exclusions (launch with project, launch with `from_intent`) from
  `session.join.request`. A15 note: the project/role pairing rule applies only to launch-free joins.
- **R2-8.** Pre-decided cross-section edits are owned directly, not by change request: "WP09 owns the
  A10 precedence text in Request pipeline (decode, then `unsupported`, then scope) from the start."
- **R2-1 as changed by A14 and A15.** `message.send.request` has members `session` (a `session_id`)
  and `project` (a `slug`), both **required** (WP01 made the schema change). Every owner of a
  `message.send` request inspects every retained send in its own files, unlabelled negatives included,
  and supplies the expected session and project. `http-common.json` is yours.
- **A14 (wins over everything earlier).** One owner per file. `surfaces.md`, `contract-tests.md` and
  `README.md` are WP14's; you change them only through `fragments/WP09-*`. Your acceptance is
  `validate --files` on your own files, schemacheck tests, hygiene, and a target check for every
  fragment heading. Whole-package checks (coverage, index, cross-references, scope gates, zero errors)
  are WP14 gates, not yours.
- **Scope-gate hygiene (SC-006).** Text your fragments insert into slice 1, and your own vectors and
  schemas, must not name `seat.<op>`, `wake.handover_*`, `agent-bus start` or `launch-child`, and must
  not link to `#seats` or `#terminal-backend`. WP02's survey named your residues: the Transport route
  rows for the seat and handover routes, the Transport "Launch proof" bullet, the Retry keys `seat.start`
  text, and the Request pipeline launch references. WP02 also raised them as `CR-WP02-1` (Transport),
  `CR-WP02-2` (Retry keys) and `CR-WP02-3` (Request pipeline: replace the seat-report example of the
  combination rule with a slice-1 operation). Your fragments are authoritative for those sections and
  WP14 marks the three CRs as applied by the owner.

### What WP01, WP02 and WP06 pinned (rely on these; do not change them)

- **WP01:** `refusal_data` reasons `duplicate_item`, `content_type`; `refusal_data.header` already
  admits `Content-Type`; `omit_content_type` is an optional `{"const": true}` on the HTTP step, placed by
  WP01 T006 as `http_step.properties.omit_content_type` (a sibling of `http`, `request_schema`, `subst`).
  Confirm the placement with `grep -n omit_content_type docs/design/slice-1-contracts/schemas/vector.schema.json`
  and follow the merged schema if it differs. R-02 members on `message.send.request` are required.
  `session.remove.request` requires `expected_effects_sha256` when `dry_run` is false and forbids it
  when `dry_run` is true (R-30).
- **WP02:** the seat and handover schemas and vectors are gone from slice 1. Fragment conventions:
  several entries in one file are separated by a line containing only `---`; a partial removal or
  replacement uses `From: "<exact first line>"` and `Through: "<exact last line>"`.
- **WP06 (in parallel; its prompt fixes these):** a present `launch_id` on `session.join` is
  `unsupported` (422), `data` `{"pointer": "/launch_id", "supported": []}`, "checked after decoding and
  before every rule below, with or without `project`, `role`, `from_intent` or `launch_proof`".
  Hash uniqueness (OI-48) "is checked after the retry-key registry and before any other rule of the
  operation (for `session.join`, right after the `launch_id` rule)". WP06's `session.join.request`
  keeps `dependentRequired` `launch_proof: [launch_id]` and applies `project`/`role` pairing only when
  `launch_id` is absent.
- **WP11:** `contract-test validate --files <path>[,<path>...] <pkg>` reports only the named files and
  skips coverage and the index check.

### Repository facts you build on (verified against the base tree)

- `surfaces.md` headings you own: `## The envelope in slice 1` (line 39), `## Transport` (79),
  `## The request pipeline` (148), `## Retry keys` (210), `## Health` (879).
  `contract-tests.md`: `## HTTP rules shared by every route` (line 9), 17 rows.
- Transport route table rows to remove: `seat.configure`, `seat.start`, `seat.report`, `seat.pause`,
  `seat.status`, `wake.handover_claim`, `wake.handover_confirm` (7 rows). The "**Launch proof.**"
  bullet names `agent-bus start`, `seat.start` and the launched child.
- Pipeline step 3 today says a gone session's bearer is `session_expired` "on every route except
  `session.join`" and a left or retired session's bearer is `not_member`, unqualified, while the
  wrong-kind `forbidden` bullet comes last. That is the OI-27 ambiguity.
- Pipeline step 4 "combinations" today: "`launch_id` together with `project` or `role` is pointer
  `/launch_id`, reason `not_allowed`; `project` without `role` or the reverse is the missing one,
  reason `missing`; a `seat.report` with neither `dispatch` nor `process` is pointer `/dispatch`, reason
  `missing`." The first and third clauses must go.
- Retry keys launch text: the Operator scope row's "for `seat.start`, `["launcher", ...]`"; the replay
  bullet's "(`seat.start` `current`, `work.begin` `current`)"; the bullet "The same operation and
  intent, in progress: only `seat.start` has in-progress reservations ([Seats](#seats))."; and the
  second refusal exception "a `seat.report` refused with `state_conflict` is kept as a seat-report
  observation (`applied: false`)".
- The envelope section says "`project` and `session` or `seat` as each read states": the `seat` scope
  belonged to the moved seat read.
- `http-common.json` (suite `http-common`, setup `team`) has 17 vectors. The `message.send` POSTs:
  `hc-unknown-member`, `hc-case-folded`, `hc-missing-member`, `hc-wrong-type-version`, `hc-version`,
  `hc-no-key` (the only one with `request_schema`), `hc-too-large`, `hc-unknown-kind` (JSON `body`);
  `hc-duplicate-member` (`body_text`); `hc-not-json` (`body_text` "not json"). `hc-method` is a GET with
  no body. No `session` or `project` member exists on any of them today.
- `hc-missing-member` omits `body`; `hc-unknown-kind` (actor `lead`) sends `kind` `example-bogus`. Once
  `session` and `project` are required, a send missing them answers `missing` at the first missing
  required member before any `format` check, so both vectors need the members to keep asserting
  `/body` `missing` and `/kind` `format`.
- `message.send.request` `to` has `uniqueItems: true`; so do `message.ack.request` and
  `identity.register.request` arrays, and arrays in `common.schema.json`.
- Variables from the fixtures: `worker.session`, `lead.session`, `worker.agent`, `worker.session_bearer`,
  `lead.session_bearer`, `operator.bearer`; the project slug is the literal `example-project`. A secret
  variable (name ending in `bearer`) is generated on first use. `lx-gone` (lease-expiry.json) makes the
  worker `gone` with `heartbeat_stop` (`actor` `worker`) then `wait` 8 seconds. `dep-leave`
  (departures.json) step 3 is a `session.leave` you can copy.
- Catalogue rows (verbatim): `request_invalid` 400 "The request does not match its schema." / "Correct
  the member named by data.pointer, then send again."; `forbidden` 403 "The credential does not allow
  this action on this resource." / "Ask the operator or lead for the capability in data.capability.";
  `session_expired` 401 "The session's lease has ended." / "Join again." (command `agent-bus session
  join`); `not_member` 403 "The session is not a member of this conversation." / "Ask the project lead
  to add this session, then send again."; `unsupported` 422.
- Response enums already admit what the new vectors assert: `message.send` (`request_invalid`),
  `identity.revoke` (`forbidden`), `session.status` and `message.read` (`session_expired`,
  `not_member`), `session.join` (`forbidden`). No vector in another WP's file expects `session_expired`
  or `not_member` on an operator or base route (checked), so OI-27 breaks nothing elsewhere.
- Your six schemas need no change for these ids: health routes are GETs with no bearer, and
  `error.schema.json` and the health response `else` branches use `refusal_data`, which WP01 extended.

## Owned files

Edit only these files. A change anywhere else goes as a change request in your `fragments/WP09-freeze.md`.

- `docs/design/slice-1-contracts/vectors/http-common.json`
- `docs/design/slice-1-contracts/schemas/http/error.schema.json`
- `docs/design/slice-1-contracts/schemas/http/health.live.request.schema.json`
- `docs/design/slice-1-contracts/schemas/http/health.live.response.schema.json`
- `docs/design/slice-1-contracts/schemas/http/health.ready.request.schema.json`
- `docs/design/slice-1-contracts/schemas/http/health.ready.response.schema.json`
- `docs/design/slice-1-contracts/schemas/http/http.unresolved.response.schema.json`
- `docs/design/slice-1-contracts/fragments/WP09-*` (new: `WP09-surfaces.md`, `WP09-contract-tests.md`,
  `WP09-freeze.md`)

Read but never edit: `surfaces.md`, `contract-tests.md`, `README.md` (WP14), `catalogue.json`,
`schemas/{common,envelope,vector}.schema.json`, `schemas/http/message.send.request.schema.json` (WP01),
every other vector and schema file (its owner), `kitty-specs/**`.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| OI-27 | closed | Pipeline order: bearer kind first, then `session_expired` or `not_member` on session routes only | surfaces.md "The request pipeline"; vectors `hc-bearer-kind-gone`, `hc-bearer-kind-left` |
| OI-45 | closed | A duplicate array item is `request_invalid` with the second occurrence's pointer and reason `duplicate_item` | surfaces.md "The request pipeline"; vector `hc-duplicate-item` |
| OI-46 | closed | A POST without `Content-Type: application/json` is `request_invalid` with a `content_type` diagnostic, after the method check and before the body | surfaces.md "Transport", "The request pipeline"; vector `hc-content-type` |

FRs delivered: FR-009 for these three ids, and the Request pipeline sentence of FR-018 (A10, R2-8; the
rest of FR-018 is WP06's). R-02's migration of `http-common.json` is your share of WP07's row; write no
R-02 row.

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by
  hand.
- Implementation command:
  `spec-kitty agent action implement WP09 --agent <name> --mission slice-1-contracts-01M8HWBH`

### Subtask T048: OI-27 pipeline order - bearer kind first, then session state on session routes only

**Purpose.** Decide which code a valid bearer of a departed session gets on a route that does not take
session bearers, and make it testable.

**Steps.**
1. Rule text for pipeline step 3 (goes into `WP09-surfaces.md`, T051). Step 3 becomes three ordered
   sub-steps; the first failure answers:
   - **3a. Bearer.** Keep today's first and third bullets as they are: a missing, malformed, unknown or
     wrong bearer is `unauthenticated` (401, `WWW-Authenticate: Bearer`) whatever the cause; a revoked
     base credential's bearer and an earlier incarnation's bearer are unknown; the registration route
     accepts only registration secrets (any other bearer there is unknown, so `unauthenticated`); a
     registration secret authenticates while its key is active and unexpired, even when used up.
   - **3b. Bearer kind (OI-27).** "A valid bearer of a kind the route does not accept is `forbidden`
     (403) with `data.capability` naming the kind needed: `operator` (operator routes), `session`
     (session routes), `base` (`session.join`, `governance.acknowledge`). A session bearer is of the
     session kind whatever its session's state, so this check comes before the session's state: on an
     operator route or on `governance.acknowledge`, the bearer of a `gone`, `left` or `retired` session
     is `forbidden` like any other session bearer. `session.join` accepts a session bearer only as a
     `gone` session's proof of continuity ([Join flow](#join-flow)); the bearer of a live, `left` or
     `retired` session there is `forbidden`, `data.capability` `base`. This check runs before decoding,
     so a wrong kind with an invalid body is `forbidden`."
   - **3c. Session state, on session routes only.** "A session route is one whose bearer kind in the
     Transport table includes `session` (`session or operator` included). There, a session bearer of a
     `gone` session is `session_expired` (401, `WWW-Authenticate: Bearer`, command `agent-bus session
     join`), and of a `left` or `retired` session is `not_member` (403)."
2. Health text (T051, Health entry): add "They take no bearer: step 3 of the pipeline does not apply,
   and an `Authorization` header on them is not examined." (Their response enums hold no
   `unauthenticated` or `forbidden`, so this is the only reading the schemas allow.)
3. Vector `hc-bearer-kind-gone` (title "A gone session's bearer is forbidden on an operator route and
   session_expired on a session route"; cites `CS-HTTP`, `OI-27`), appended after `hc-bearer-kind`:
   1. `harness` `heartbeat_stop` `{"actor": "worker"}`.
   2. `harness` `wait` `{"seconds": 8}` (the `lx-gone` timing; add a `note` saying so).
   3. `http` actor `worker`, `POST /v1/identity/revoke`, auth `{"bearer": "worker.session_bearer"}`,
      `idempotency_key` `example-key-wp09-oi27-01`, body `{"schema_version": 1, "agent":
      "a-example0000000000000000008"}`, subst `/http/body/agent`: `worker.agent`, `request_schema`
      `urn:agent-bus:contract:op.identity.revoke.request:1`. Expect 403, schema
      `urn:agent-bus:contract:op.identity.revoke.response:1`, `code` `forbidden`, `data`
      `{"capability": "operator"}`, catalogue message and next step (command null), `warnings` `[]`,
      `exclusions` `[]`.
   4. `http` actor `worker`, `GET /v1/session/status`, the same bearer, `query`
      `{"project": "example-project"}`, `request_schema` `urn:agent-bus:contract:op.session.status.request:1`.
      Expect 401, header `WWW-Authenticate: Bearer`, schema `op.session.status.response:1`, `code`
      `session_expired`, `data` null, `next_step` `{"text": "Join again.", "command": "agent-bus session join"}`.
4. Vector `hc-bearer-kind-left` (title "A left session's bearer is forbidden on session.join and
   not_member on a session route"; cites `CS-HTTP`, `OI-27`):
   1. Worker `session.leave`: copy `dep-leave` step 3 from `departures.json` (body
      `{"schema_version": 1}`, `request_schema` `op.session.leave.request:1`, `ignore`
      `["/data/session/lease_deadline"]`, the `vars`), with `idempotency_key`
      `example-key-wp09-oi27-02` and **only the first three effects** (`session_record` `applied`,
      `access` `applied`, `addressed_mail` `kept`; the `team` worker holds no claim) and their `vars`.
      Check the other members (`presence`, `last_notified_at`) against what the `team` fixture leaves;
      if one cannot be known exactly, add it to `ignore` rather than guess.
   2. Worker `POST /v1/session/join` with the left bearer, key `example-key-wp09-oi27-03`, body
      `{"schema_version": 1, "conversation_ref": "example-conv-worker", "bearer_sha256":
      "0000000000000000000000000000000000000000000000000000000000000091"}`, subst
      `/http/body/bearer_sha256`: `sha256:worker.z_bearer`, `request_schema`
      `op.session.join.request:1`. Expect 403, schema `op.session.join.response:1`, `forbidden`,
      `data` `{"capability": "base"}`.
   3. Worker `GET /v1/message/read`, same bearer, `query` `{}`, `request_schema`
      `op.message.read.request:1`. Expect 403, schema `op.message.read.response:1`, `not_member`,
      `data` null, the catalogue next step (command null).

**Files.** `vectors/http-common.json`; the T051 fragment.

**Validation.** `validate --files vectors/http-common.json` reports no error. Fails on the old text:
step 3 of `hc-bearer-kind-gone` was `session_expired` (401) under "every route except `session.join`",
and step 2 of `hc-bearer-kind-left` was the unqualified `not_member`.

### Subtask T049: OI-45 duplicate array items and OI-46 request Content-Type

**Purpose.** Two decoding-layer rules that today have no text and no vector.

**Steps.**
1. OI-45 text for pipeline step 4, members bullet (T051). After "then the first member in document
   order with the wrong type (`type`) or out of range, pattern or enumeration (`format`)" add: "; in the
   same pass, an item of an array whose schema requires unique items that equals an earlier item of
   that array (JSON equality) is reason `duplicate_item`, at the pointer of the second occurrence (for
   example `/to/1`), never by value". In Retry keys, after "the sets `to`, `deliveries` and
   `capabilities_declared` are sorted", add "(a set never holds a duplicate: decoding refuses it,
   reason `duplicate_item`)".
2. OI-46 text, pipeline step 1 (T051). Rename step 1 to "**Route, method and media type.**" and append
   after the `method_not_allowed` sentence: "Then a POST whose `Content-Type` header is missing, or
   names a media type other than `application/json`, is `request_invalid` (400) with `data`
   `{"header": "Content-Type", "reason": "content_type"}`, before the size check, authentication and
   any decoding (OI-46). The media type compares case-insensitively; parameters are allowed, except a
   `charset` other than `utf-8`, which is the same refusal. A GET's `Content-Type` is not examined."
   Keeping it inside step 1 keeps the step numbers that other sections cite.
3. OI-46 text, Transport (T051). Replace the last bullet with: "**Media type.** Every POST carries
   `Content-Type: application/json` ([pipeline](#the-request-pipeline) step 1). The server never
   redirects. Every response carries the envelope and `Content-Type: application/json`, optionally with
   `charset=utf-8`."
4. Vector `hc-duplicate-item` (title "A duplicate array item is request_invalid at the second
   occurrence"; cites `CS-DEC`, `OI-45`): actor `worker`, `POST /v1/message/send`, bearer
   `worker.session_bearer`, key `example-key-wp09-oi45-01`, body `{"schema_version": 1, "kind":
   "question", "to": ["s-example0000000000000000020", "s-example0000000000000000020"], "body":
   "Example question.", "session": "s-example0000000000000000023", "project": "example-project"}`,
   subst `/http/body/to/0` and `/http/body/to/1`: `lead.session`, `/http/body/session`:
   `worker.session`. No `request_schema` (the body is deliberately invalid). Expect 400, schema
   `op.message.send.response:1`, `request_invalid`, `data` `{"pointer": "/to/1", "reason":
   "duplicate_item"}`, next step text "Correct the member named by data.pointer, then send again.",
   command null.
5. Vector `hc-content-type` (title "A POST without Content-Type application/json is request_invalid
   before authentication and decoding"; cites `CS-HTTP`, `CS-DEC`, `OI-46`), two steps, each with
   `omit_content_type: true` placed as the merged `vector.schema.json` defines it, and the same valid
   body as step 4 but with one recipient `["s-example0000000000000000020"]` (subst `lead.session`) plus
   `session` and `project`; `request_schema` `op.message.send.request:1` (the body is valid; only the
   header is missing):
   - (a) bearer `worker.session_bearer`, key `example-key-wp09-oi46-01`;
   - (b) `auth` null, key `example-key-wp09-oi46-02`, `note` "Precedes authentication."
   Both expect 400, schema `op.message.send.response:1`, `request_invalid`, `data` `{"header":
   "Content-Type", "reason": "content_type"}`, the catalogue message and next step (command null).

**Files.** `vectors/http-common.json`; the T051 fragment.

**Validation.** `validate --files vectors/http-common.json` reports no error (the new reasons exist only
after WP01, so the old `refusal_data` enum rejects both expected bodies: that is the fail-on-old-text
evidence; under the old text a conforming server would also have answered 201 or 401).

### Subtask T050: Request pipeline precedence (A10, R2-8), launch residues, R-02 members (R2-1)

**Purpose.** State the `session.join` precedence that WP06's vectors exercise, remove every launch
reference from your sections, and keep every `message.send` in `http-common.json` valid and meaningful.

**Steps.**
1. Pipeline step 4, combinations bullet (T051). Replace it with: "combinations: on a `session.join`
   without `launch_id`, `project` without `role` or the reverse is the missing one, reason `missing`;
   `launch_proof` without `launch_id` is pointer `/launch_id`, reason `missing`; a `session.remove`
   with `dry_run` false and no `expected_effects_sha256` is pointer `/expected_effects_sha256`, reason
   `missing`, and one with `dry_run` true and that member is the same pointer, reason `not_allowed`. A
   well-formed `launch_id` is never a decoding error, with or without `project`, `role`, `from_intent`
   or `launch_proof`: it is refused at step 7." (This removes the old `launch_id`/`not_allowed` clause
   and replaces the seat-report example: CR-WP02-3. The removal wording matches WP05's Sessions text,
   "never with a dry run: `request_invalid`, reason `not_allowed`".)
2. Pipeline step 7 (T051). Replace it with: "7. **The operation's own checks**, in the order each
   section lists. For `session.join` the order starts with two rules, ahead of every scope rule: a
   present `launch_id` (the seam for the deferred launch package) is `unsupported` (422), `data`
   `{"pointer": "/launch_id", "supported": []}` ([Join flow](#join-flow)); then hash uniqueness
   ([Identity operations](#identity-operations)). So the precedence for a join carrying a launch id is
   decoding (step 4, where a malformed `launch_id` or any other decoding error answers first), then
   `unsupported`, then the scope rules (`project`, `role`, `from_intent`, live-session exclusivity),
   which it never reaches (A10, FR-018)." Do not restate WP06's hash-uniqueness rule beyond naming its
   place; WP06's Identity operations text is authoritative for it.
3. Transport (T051): delete the 7 route rows listed in "Repository facts" and the whole "**Launch
   proof.**" bullet (CR-WP02-1). Add one sentence after the Bearers bullet: "A **session route** is one
   whose bearer kind includes `session`; `session.join` is not one (it takes a `gone` session's bearer
   only as proof of continuity)." Keep the `session.join` row's wording. Do not touch the Grants list
   (see Risks on `wake`).
4. Retry keys (T051, CR-WP02-2): the Operator scope cell becomes `["operator", <operator credential id>]`
   only; the replay bullet's members become "(`work.begin` `current`)"; replace the in-progress bullet
   with "Slice 1 has no in-progress reservations: a reservation is written only together with its
   committed result."; "What a refusal writes" keeps only the `governance.acknowledge` exception, so
   "with exactly two exceptions, both recorded" becomes "with exactly one exception, recorded", and
   "after either" becomes "after it". Keep the `launch_proof` normalization clause (the member stays as
   a seam). Add the OI-45 parenthesis from T049 step 1.
5. Envelope (T051): "`project` and `session` or `seat` as each read states" becomes "`project` and
   `session` as each read states". No other change.
6. R-02 migration of `http-common.json` (Narrow-check fix R2-1). Add `"session"` and `"project":
   "example-project"` after `body` in every `message.send` JSON body, with a `subst`
   `/http/body/session` from the sender's own session:
   - actor `worker` (`worker.session`): `hc-unknown-member`, `hc-case-folded`, `hc-missing-member`,
     `hc-wrong-type-version`, `hc-version`, `hc-no-key`, `hc-too-large`, and the three new send steps of T049;
   - actor `lead` (`lead.session`): `hc-unknown-kind`;
   - `hc-duplicate-member` (`body_text`, never reaches the member checks): append
     `,"session":"s-example0000000000000000023","project":"example-project"` inside the literal text
     before the closing brace; keep the duplicated `kind`;
   - `hc-not-json`: no change to the body; add a step `note` "Not a JSON document, so it carries no
     members; R-02 does not apply.";
   - `hc-method` (GET, no body): no change.
   `hc-missing-member` must still assert `/body` `missing` and `hc-unknown-kind` `/kind` `format`;
   `hc-no-key` must now validate against its `request_schema`.
7. Your six schemas: change none unless `validate --files` reports a finding on one. If you do edit
   one, keep its `$id` and record why in your freeze fragment Known-red or Risks note.

**Files.** `vectors/http-common.json`; the T051 fragment.

**Validation.** `validate --files` on all seven owned JSON files reports no error.
`grep -c '"project": "example-project"' docs/design/slice-1-contracts/vectors/http-common.json` prints
at least 11 (8 migrated JSON-body sends plus 3 new sends; the session-status query and the leave
response add more). `hc-duplicate-member`'s `body_text` is checked by eye. No body in your fragments
names a moved operation (T051 check).

### Subtask T051: Fragments and freeze rows

**Purpose.** Hand WP14 the complete new text of your five surfaces sections and your contract-tests
section, and your freeze rows.

**Fragment protocol (A14, WP02's conventions).** Files `docs/design/slice-1-contracts/fragments/WP09-*`,
only your own. Several entries in one file are separated by a line containing only `---`. Each entry
starts with `Target: <file>`, then `Section: "<exact heading text without #>"`, then `Mode: replace |
add-after "<heading>" | remove`, then `Builds on: <earlier fragment>` if any. The body is the complete
new text of the section, heading line included. Never write under `kitty-specs/`.

**Steps.**
1. `fragments/WP09-surfaces.md`, `Target: docs/design/slice-1-contracts/surfaces.md`, five
   `Mode: replace` entries, each the base section text with only the edits of T048 to T050 applied:
   `Section: "The envelope in slice 1"`; `Section: "Transport"` (header note "Applies CR-WP02-1");
   `Section: "The request pipeline"` (header note "Applies CR-WP02-3"); `Section: "Retry keys"` (header
   note "Applies CR-WP02-2"); `Section: "Health"`. Copy the base text from your lane's tree and edit it;
   do not reflow untouched paragraphs, so WP14 and the reviewer can diff it.
2. `fragments/WP09-contract-tests.md`, `Target: docs/design/slice-1-contracts/contract-tests.md`,
   `Section: "HTTP rules shared by every route"`, `Mode: replace`: the heading, "File
   `vectors/http-common.json`, surface `http`, setup `team`.", and the table with the 17 base rows
   unchanged plus, in file order, `hc-bearer-kind-gone` (`forbidden`, `session_expired`; CS-HTTP,
   OI-27), `hc-bearer-kind-left` (`ok`, `forbidden`, `not_member`; CS-HTTP, OI-27),
   `hc-duplicate-item` (`request_invalid`; CS-DEC, OI-45), `hc-content-type` (`request_invalid`;
   CS-HTTP, CS-DEC, OI-46). Each row's "What the test asserts" is the vector's title; its codes are
   exactly the expected `code` values of its steps. Keep the table order equal to the file order.
3. `fragments/WP09-freeze.md`: `## Rows` (`| Id | Status | Disposition | Location |`, the three rows of
   "Ids closed by this WP", one line each, no links); `## Known-red`: the `contract-tests.md` index (the
   four new ids lack rows until WP14 splices `WP09-contract-tests.md`), plus any cross-WP breakage you
   observe in files you do not own, owner named, or "none" if there is none; `## Change requests`:
   "None raised. CR-WP02-1, CR-WP02-2 and CR-WP02-3 are applied by `WP09-surfaces.md`." Add a
   `CR-WP09-k` line only for a need nobody foresaw, in the form `- CR-WP09-k | target: <file/section>
   (owner WPmm) | change: <one paragraph> | reason: <id>`.

**Validation (fragment target check; each command prints at least one line).**
```text
S=docs/design/slice-1-contracts
grep -nF '## The envelope in slice 1' $S/surfaces.md
grep -nF '## Transport' $S/surfaces.md
grep -nF '## The request pipeline' $S/surfaces.md
grep -nF '## Retry keys' $S/surfaces.md
grep -nF '## Health' $S/surfaces.md
grep -nF '## HTTP rules shared by every route' $S/contract-tests.md
```
Scope-gate check on your fragments and vectors (must print nothing):
```text
grep -nE 'seat\.(configure|start|report|pause|status)|wake\.handover_|agent-bus start|launch-child|#seats|#terminal-backend|launcher' $S/fragments/WP09-*.md $S/vectors/http-common.json
```

## Acceptance criteria

- [ ] `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (the operator may supply a private pattern
      list with `--patterns <file>`; never print or copy that file's contents).
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --files vectors/http-common.json,schemas/http/error.schema.json,schemas/http/health.live.request.schema.json,schemas/http/health.live.response.schema.json,schemas/http/health.ready.request.schema.json,schemas/http/health.ready.response.schema.json,schemas/http/http.unresolved.response.schema.json docs/design/slice-1-contracts`
      exits 0.
- [ ] The six fragment target `grep -nF` commands in T051 each print a line; the scope-gate grep prints
      nothing.
- [ ] `http-common.json` holds 21 vectors: the 17 base vectors plus `hc-bearer-kind-gone`,
      `hc-bearer-kind-left`, `hc-duplicate-item`, `hc-content-type`.
- [ ] The Request pipeline fragment states the `session.join` precedence decode -> `unsupported` ->
      scope, with WP06's refusal `data` `{"pointer": "/launch_id", "supported": []}` and hash
      uniqueness right after the `launch_id` rule, and no longer contains the `launch_id`/`not_allowed`
      combination or the seat-report example.
- [ ] `WP09-freeze.md` has rows OI-27, OI-45, OI-46, each `closed` with a location naming a vector.
- [ ] `git diff --name-only` against the base lists only owned files.
- [ ] **Narrow-check fix (R2-1, 2026-11-28):** "`hc-unknown-kind` and `hc-missing-member` get the
      expected session and project, and assert `/kind` with `format` and `/body` with `missing`,
      respectively." Every other retained `message.send` in `http-common.json`, unlabelled negatives
      included, supplies the expected `session` and `project` (T050 step 6; `hc-not-json` is exempt and
      says why in its `note`).

## Definition of Done

- T048 to T051 done, each recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- All acceptance criteria hold; the three fragment files exist and follow the protocol.
- Commits touch only owned files and end with the attribution line your harness requires.

## Risks

- **Coupling with WP06 (parallel).** Your step-7 text must match WP06's Join flow and Identity
  operations text: `unsupported` after decoding (and after the Idempotency-Key and retry-key steps,
  which every WP06 launch vector passes with a valid key), then hash uniqueness, then scope. If WP06's
  merged text differs, follow the WP06 prompt's wording quoted above and record the difference as a
  `CR-WP09-k` against WP06's fragment rather than diverging.
- **Coupling with WP12.** WP12's matcher accepts parameters on a response `Content-Type`. Your Transport
  text allows only `charset=utf-8`; the matcher is more lenient, not contradictory. Mention it in the
  freeze fragment only if a reviewer asks for an exact match.
- **Content-Type placement.** OI-46 places the check "after the method check and before the body".
  Putting it before the size check and authentication is this prompt's reading (header framing with the
  route); step (b) of `hc-content-type` pins it. If the reviewer reads it as "just before decoding",
  that is a two-line change to the text and step (b).
- **Schema order of `required`.** WP01 appended `session` and `project` to `message.send.request`
  `required`; "first missing required member in schema order" is not yours to change. Supplying both
  members makes `hc-missing-member` independent of that order.
- **`hc-bearer-kind-left` exact body.** The leave response for a session with no claim is derived from
  `dep-leave`; if a member cannot be known exactly, `ignore` it and say so in a step `note`.
- **Residue outside the scope gates.** The Transport Grants list keeps `wake`, and
  `envelope.schema.json` (WP01) may still admit a `seat` scope; neither is a scope-gate hit. Note both
  under Known-red as "for WP14's freeze judgment", not as changes.
- **Timing.** `hc-bearer-kind-gone` relies on the `team` fixture's short session lease, as `lx-gone`
  does; if WP10 changes that timing, keep the wait equal to `lx-gone`'s.

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14 for a wave-2 contract WP):
1. `go vet ./...` and `go test ./...` pass.
2. `contract-test validate --files` on the seven owned JSON files reports no error (whole-package
   validation, coverage, the index check and the scope gates are WP14's).
3. The WP touched only its owned files and its own `fragments/WP09-*`.
4. OI-27, OI-45 and OI-46 each have a row in `WP09-freeze.md`, and each row names a vector that fails on
   the old text (OI-27: the old `session_expired`/unqualified `not_member`; OI-45 and OI-46: the old
   `refusal_data` reason enum and the old pipeline).
5. Hygiene passes on the changed files; the fragment target greps print lines and the scope-gate grep
   prints nothing.

Also check: the five surfaces entries change only what T048 to T050 list (diff each against the base
section); step numbers 1 to 7 are unchanged; the `session.join` precedence and the `unsupported` data
match WP06; every `message.send` body in `http-common.json` carries `session` and `project` except
`hc-not-json`; no vector in `http-common.json` names a moved schema.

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
