---
work_package_id: WP10
title: Rules, leases and store
dependencies:
- WP01
- WP02
requirement_refs:
- FR-005
- FR-002
- FR-009
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 73b03f38a364c33c0a77355c0bf3afacfe31d637
created_at: '2026-11-28T21:55:06.933648+00:00'
subtasks:
- T052
- T053
- T054
- T055
- T056
- T057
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
- docs/design/slice-1-contracts/vectors/lease-expiry.json
- docs/design/slice-1-contracts/vectors/store.json
- docs/design/slice-1-contracts/vectors/store-reopen.json
- docs/design/slice-1-contracts/vectors/observation.json
- docs/design/slice-1-contracts/vectors/departures.json
- docs/design/slice-1-contracts/vectors/rehearsal.json
- docs/design/slice-1-contracts/schemas/store/**
- docs/design/slice-1-contracts/schemas/http/observation.report.request.schema.json
- docs/design/slice-1-contracts/schemas/http/observation.report.response.schema.json
- docs/design/slice-1-contracts/fragments/WP10-*
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP10 - Rules, leases and store

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Freeze the slice-1 rules for expiry, leases, observations and stored records: one effective lease
deadline after a restart (K-17), request-time expiry that stores the whole lease transition, exact
deadline-index keys, the equal-deadline rule order and the message intent digest. Migrate your six
vector files and the store schemas to WP01's pre-decided shapes, remove the moved slice-4 vectors from
`store.json`, and hand WP14 your section text as fragments.

## Context

WP10 is a wave-2 contract WP. It runs after WP01 (shared groundwork) and WP02 (slice-4 move) have merged,
in parallel with WP03 to WP09 and WP13. WP14 (wave 3) splices your fragments into `surfaces.md` and
`contract-tests.md`, merges your freeze rows into `freeze.md`, applies your change requests and runs the
whole-package gates.

### What WP01 and WP02 pinned (merged; rely on them, never edit their files)

- **`unix_ms:<variable>`** (A8, WP01 README "Running a step", WP12 implementation): a `subst` source
  that turns an RFC 3339 variable into an integer of Unix milliseconds (`2000-01-01T00:00:00.000Z` ->
  `946684800000`). A store step carries a step-level `subst`, so `"/store/key_parts/0":
  "unix_ms:lease.read"` asserts an exact deadline key part. WP11's check 8 counts `unix_ms:<name>` as a
  use of `<name>`, so bind the variable in an earlier step.
- **README Timing is WP01's** (A15 note R2-8). WP01's fragment already carries the K-17 sentence: "For
  every session not yet `gone` when the server starts, including one whose lease still has seconds
  left, both the sweep and request-time expiry use max(lease deadline, ready + one session lease)."
  **WP10 writes no README fragment.** Your surfaces text must agree with that sentence.
- **Removed codes (A3).** `lease_not_held`, `operator_stopped` and `channel_not_ready` are gone from
  `catalogue.json` and `envelope.schema.json`. In your files only `store.json` `st-i` names
  `lease_not_held`, and `st-i` leaves slice 1 (T053).
- **R-02 send members.** `op.message.send.request:1` has `session` (a `session_id`) and `project` (a
  `slug`), both required: the session the sender expects to send from and the project it expects to
  send in. Every schema-labelled send in `lease-expiry.json` and `store.json` must carry both.
- **R-30 removal digest.** `op.session.remove.request:1` requires `expected_effects_sha256` when
  `dry_run` is false and forbids it when `dry_run` is true. WP05's convention for a successful
  non-dry-run removal: a preceding dry run `bind`s `/data/effects_sha256` (for example to
  `remove.digest`), and the removal carries `"expected_effects_sha256"` with subst
  `/http/body/expected_effects_sha256` from that variable. A refused removal carries a literal digest
  (64 x `a`).
- **WP02 fragment conventions.** One fragment file may hold several entries separated by a line that
  holds only `---`. Header lines: `Target: <file>`, `Section: "<exact heading text without #>"`,
  `Mode: replace | add-after "<heading>" | remove`, `Builds on: <fragment>` when relevant. A partial
  removal or replacement inside a section uses `From: "<exact first line>"` and `Through: "<exact last
  line>"`.
- **WP02 Known-red for you:** `vectors/store.json` (WP10): `st-c1` names `op.wake.handover_claim.*`;
  `st-c2` and `st-i` name moved schemas until WP10 removes them. The `contract-tests.md` index rows of
  `st-c2` and `st-i` stay until WP14 splices your section fragment.
- **CR-WP02-6** (targets you): `surfaces.md "Stored records" (owner WP10) | change: reword the
  seat-report content-hash example without the operation name; keep the seat store seam text`. Your
  own fragment is authoritative; WP14 marks the CR applied by its owner.
- **WP07 change requests that you apply as owner** (WP07 is parallel; its prompt pins the shapes):
  - `CR-WP07-1 | target: vectors/store.json st-b, the message.ack step (owner WP10) | change: each
    effect becomes {"kind": "delivery", "target": <delivery id>, "result": ...} and the vars pointer
    /data/effects/0/delivery becomes /data/effects/0/target | reason: R-31`. WP07 lists `st-b` as
    known-red until you do this.
  - `CR-WP07-2 | target: vectors/store.json st-c1, the operator's message.delivery step (owner WP10) |
    change: delete the evidence member from each delivery of the operator's view (nonparty) | reason:
    R-36`.
  - WP07 narrows `op.message.reconcile.request:1` `facet` to `["consumption"]`. In your files only
    `st-i` uses `facet: "handover"`, and `st-i` leaves (T053); no retained vector may use it.
- **Seat and handover store schemas stay as the named seam (FR-001).** Do not delete or rename
  `schemas/store/membership-seats.schema.json`, the `seat`, `handover`, `handover_lease` and
  `handover_epoch` members, the `seat_report` observation branch or the `launch_id` members. Describe
  them without naming the moved operations.

### Rulings and amendments that apply (copied from plan.md; later items win)

- **K-17 / FR-005 (spec):** "the `session_lease` sweep deferred by one session lease after the server is
  ready. A vector stops the server for longer than the lease and restarts it. One effective deadline
  governs both the sweep and request-time expiry: for every session not yet `gone` when the server
  starts (whether its lease ran out during the downtime or is still running), the deadline is max(lease
  deadline, ready + one session lease), so a refresh inside that window renews it. The vector asserts
  that no session is `gone` and no stall alert is raised before ready + lease, that one session
  refreshing in the window stays live, and that another, unrefreshed, is `gone` after it. `st-c1` is
  rewritten to match (K-17; OI-61)."
- **A6 (B6):** both the sweep and request-time expiry use max(lease deadline, ready + one session lease).
  WP10 rewrites `st-c1`, whose meaning was "restart applies expired rules before ready", so that it
  asserts the deferral. The new vector refreshes one session in the window and lets another expire.
- **R2-3 (B6):** the floor applies to every session not yet `gone` at startup, including a live lease
  with seconds left. WP10 adds that case to the K-17 vectors.
- **FR-002:** `st-c1` is one of the 9 rewritten vectors, with no handover steps.
- **A3 / A14:** `st-c2` and `st-i` move to slice 4 (WP02 copied them there from the base tree). Under
  A14 `store.json` is WP10's file, so WP10 removes them and their index rows (in your contract-tests
  fragment) and rewrites `st-c1`.
- **A14 R-02 / R-30:** each owner adds the R-02 members to every schema-labelled send in its files
  (`lease-expiry.json`, `store.json` are yours) and the digest to its non-dry-run removals (`store.json`
  is yours).
- **A15 narrow-check fix R2-1:** every owner of a `message.send` request inspects every retained send in
  its own files, unlabelled negatives included, and supplies the expected session and project;
  successful non-dry-run removals are bound to their preview digest (digest required only when
  `dry_run` is false).
- **A15 note R2-8:** WP01 owns the README Timing edit (OI-19 and the A6/R2-3 floor). WP10 writes no
  README fragment.
- **A14 fragments:** you never edit `surfaces.md`, `contract-tests.md` or `README.md`; you write
  fragments, WP14 splices them.

### Design pinned by this prompt (the mechanism; you may refine wording, not substance)

1. **Restart floor (K-17).** Let R be the time of the server's startup transaction; the server reports
   ready only after it commits and admits no request before. In that transaction the server (a)
   applies every rule other than `session_lease` whose deadline passed while it was stopped, in deadline
   order (equal deadlines in the OI-36 order), with the missed deadline as the transition time; (b) for
   every session in `idle` or `working`, sets `lease_deadline` to max(`lease_deadline`, R + session
   lease) and replaces its `membership/deadlines` entry, recording `last_change` `{"by": "rule",
   "name": "session_lease_floor", "actor": null}` on each session it actually moves. The stored
   `lease_deadline` is then the one effective deadline for the sweep, for request-time expiry and for
   `session.status`. No `session_lease` transition ever runs at catch-up, so nothing goes `gone` and no
   departure stall alert is raised before R + lease. A session already `gone` at the stop still
   retires at catch-up when its `retire_deadline` passed.
2. **Whole lease transition at request time (R-38).** When authorization finds a passed
   `lease_deadline`, the request's transaction stores the whole `session_lease` transition, exactly as
   the sweep would: the session becomes `gone` with `retire_deadline` = `lease_deadline` + retirement
   and `last_change` by rule `session_lease`; its `session_lease` deadline entry is replaced by its
   `retirement` entry; every delivery it holds `leased` becomes `stalled` with `last_change` by rule
   `holder_gone`, claim kept. This replaces "Other rules' effects (stalls, seat states) follow the
   sweep." The alerts a stall raises follow the Stall alerts rules (WP08's section, unchanged).
3. **Deadline keys (OI-5).** The deadline key part of `membership/deadlines` and `messaging/deadlines`
   is the deadline the subject record carries at capture (for `session_lease` the session's
   `lease_deadline`, for `retirement` its `retire_deadline`) as integer Unix milliseconds, 8-byte
   big-endian unsigned. Vectors assert it with `unix_ms:`.
4. **Equal-deadline order (OI-36).** Rules due at the same instant apply in the order `session_lease`,
   `retirement`, `not_begun`, `delivery_stalled`, then by subject id. This is a contract order, not
   the byte order of the deadline keys (which would sort rule names alphabetically).
5. **Message intent digest (OI-51).** A message's `intent_sha256` is the `intent_sha256` of the keyed
   write that created it (the same value as its retry-key reservation's); it is null for a message a
   rule created (a stall alert, `last_change.by` `rule`).
6. **Slice-4 residue in your sections.** Remove from "Expiry, rules and timing" the `handover_lease` and
   `join_deadline` rule rows, "a bound seat becomes `uncertain`", and "any handover lease it relies on";
   keep the handover-lease and launch-join default values only as policy members that no slice-1 rule
   uses (they stay required in WP01's `common.expiry`). Remove from "Observations" the sentence about
   a stored `ready` observation making the reporter's seat `ready`.

## Owned files

- `docs/design/slice-1-contracts/vectors/lease-expiry.json`
- `docs/design/slice-1-contracts/vectors/store.json`
- `docs/design/slice-1-contracts/vectors/store-reopen.json`
- `docs/design/slice-1-contracts/vectors/observation.json`
- `docs/design/slice-1-contracts/vectors/departures.json`
- `docs/design/slice-1-contracts/vectors/rehearsal.json`
- `docs/design/slice-1-contracts/schemas/store/**`
- `docs/design/slice-1-contracts/schemas/http/observation.report.request.schema.json`
- `docs/design/slice-1-contracts/schemas/http/observation.report.response.schema.json`
- `docs/design/slice-1-contracts/fragments/WP10-*`

Read but never edit: `surfaces.md`, `contract-tests.md`, `README.md` (WP14), `schemas/common.schema.json`,
`schemas/vector.schema.json`, `schemas/envelope.schema.json`, `catalogue.json`, `vectors/fixtures/*`,
`schemas/http/message.send.request.schema.json`, `schemas/http/session.remove.request.schema.json`
(WP01), `vectors/lease-expiry.json`'s neighbours `work.json` (WP08) and `messaging.json` (WP07) for
alert and delivery shapes, `vectors/session.json` (WP05) for the removal convention, and
`docs/design/slice-4-contracts/vectors/store.json` (WP02) to confirm `st-c2` and `st-i` exist there.

Edit only these files. A change anywhere else goes as a change request in your
`fragments/WP10-freeze.md`.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| R-38 | closed | Request-time expiry applies the whole lease transition (session `gone`, held claims `stalled`) in one transaction; vector | surfaces.md "Expiry, rules and timing"; vector `st-request-expiry` |
| R-40 | closed | The `st-b` assertion checks the exact renewed deadline key and the absence of the old key, before ack | vector `st-b` |
| OI-5 | closed | The deadline-index key part equals the captured deadline in Unix milliseconds | surfaces.md "Stored records"; vectors `st-b`, `st-e`, `st-g`, `st-c1`, `st-request-expiry` |
| OI-36 | closed | Equal-deadline rule order: `session_lease`, `retirement`, `not_begun`, `delivery_stalled` | surfaces.md "Expiry, rules and timing" |
| OI-50 | retired | Counters are slice 5; no `status/counters` record is contractual in slice 1 | slice 5 |
| OI-51 | closed | `intent_sha256` is a digest for keyed sends and null for rule-created messages; `st-a1` asserts it | schema `store.messaging.messages:1`; vector `st-a1` |
| OI-56 | closed | A strict reopen-time bound is the pass criterion of the phase-4 load test ("not per-commit") | contract-tests.md "Strict reopen of the store at server start" |
| OI-61 | closed | K-17 (FR-005): one effective deadline, max(lease deadline, ready + one session lease), for every session not yet `gone` at startup | surfaces.md "Expiry, rules and timing"; vectors `lx-restart-floor`, `lx-restart-floor-live`, `st-c1` |

FRs delivered: **FR-005** (deferred lease sweep after ready), **FR-002** (the `st-c1` rewrite, 1 of 9),
and your part of **FR-009** (the eight rows above). Do not write rows for ids other WPs own.

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by
  hand.
- Implementation command:
  `spec-kitty agent action implement WP10 --agent <name> --mission slice-1-contracts-01M8HWBH`

Throughout, `$S` means `docs/design/slice-1-contracts`. The `project` fixture's expiry values (README
Timing) are: session lease 6 s, heartbeat 2 s, retirement 12 s, observation interval 2 s, work not
begun 8 s. Every `wait` leaves at least 1 s of margin. `server_start` returns once `GET
/v1/health/ready` answers `ok`, so its return time is just after R. Copy request and response shapes
from existing vectors in the same file (ids, placeholders, `ignore`, `vars`) rather than inventing them.

### Subtask T052: K-17 restart floor: two new vectors and the `st-c1` rewrite (FR-005, A6, R2-3, OI-61)

**Purpose.** Make the before-deadline assertion fail on the current "catch-up before ready" rule.

**Steps.**
1. `vectors/lease-expiry.json`: add `lx-restart-floor` (cites `K-17`, `FR-005`, `session_lease`,
   `SM-session`; no `ci` member). Steps:
   1. lead `POST /v1/work/assign` to the worker (shape of `lx-begin-before-expiry` step 0), bind
      `/data/message/id` to `m.f` and `/data/delivery/id` to `d.f`; worker `POST /v1/work/begin` on `d.f`.
   2. `heartbeat_stop` for `lead`, `worker` and `reviewer`.
   3. `server_stop`; `wait` 10 (longer than the 6 s lease plus margin); `server_start`.
   4. `wait` 2; lead `POST /v1/session/refresh` (fresh key) -> 200 `ok`.
   5. operator `GET /v1/session/status` with `project` only -> 200; all three sessions listed, none
      `gone` (worker `working`, lead and reviewer `idle`); `bind`
      `/data/sessions/<worker index>/lease_deadline` to `floor.worker`; ignore the other deadlines.
   6. lead `GET /v1/message/read` with `kind` `alert` -> 200 with `items` `[]` (no stall alert yet).
   7. `wait` 2; lead `POST /v1/session/refresh` -> 200 `ok` (the refreshing session).
   8. `wait` 4 (about R + 8: the worker's floored deadline R + 6 plus the 1 s sweep window plus margin).
   9. worker `POST /v1/session/refresh` -> 401 `session_expired`.
   10. operator `GET /v1/session/status` with `session` = worker -> state `gone`, `vars`
       `/data/sessions/0/lease_deadline`: `floor.worker`.
   11. lead `GET /v1/message/delivery` for `m.f` -> consumption `stalled`, claim epoch kept.
   12. lead `GET /v1/message/read` `kind` `alert` -> exactly one `delivery_stalled` alert for `d.f`
       (copy the system-sender alert shape from `work.json`; read-only); lead refresh -> 200 `ok`.
2. `vectors/lease-expiry.json`: add `lx-restart-floor-live` (R2-3, a live lease with seconds left; cites
   `K-17`, `FR-005`, `session_lease`). Steps: `heartbeat_stop` for all three; worker refresh -> 200;
   operator status for the worker, `bind` `lease_deadline` to `lease.before`; `server_stop`; `wait` 3
   (shorter than the remaining lease); `server_start`; `wait` 4 (at least 1 s past `lease.before`, at
   least 1 s before R + 6); operator status for the worker -> `idle`, `differs` `lease_deadline` from
   `lease.before`; worker refresh -> 200 `ok` (the floored lease is live, so a refresh renews it);
   `wait` 3; operator status for the reviewer (unrefreshed) -> `gone`.
3. `vectors/store.json` `st-c1`: rewrite (FR-002, A6). New title "V-c1: restart floors every live lease
   at ready plus one lease; nothing goes gone or stalls before it (K-17)"; cites `V-c1`, `C1`, `C2`,
   `D6`, `K-17`, `FR-005` (drop `H3`). Steps:
   1. keep the assign (`m.20`, `d.20`) and begin; delete the question send (old step 2), the
      `/v1/wake/handover-claim` step (old step 3) and the `d.21` store step (old step 12).
   2. `heartbeat_stop` worker; operator status for the worker, `bind` `lease_deadline` to `lease.before`.
   3. `server_stop`; `wait` 10; `server_start`.
   4. operator status for the worker -> `working`, `differs` from `lease.before`, `bind` to `floor.worker`.
   5. `GET /v1/message/delivery` for `m.20` -> consumption `leased`. Under R-36 a nonparty gets the
      receipt-metadata-only view (CR-WP07-2): either keep the operator and delete `evidence` from
      each delivery of its view, or read as the lead (a party, full view). Prefer the operator with
      `evidence` deleted, keeping the base step's nonparty note, so CR-WP07-2 applies literally.
   6. `server_stop` immediately (well inside R + 6).
   7. store `membership/sessions` worker: `state` `working`, `last_change` `{"by": "rule", "name":
      "session_lease_floor", "actor": null}`, `retire_deadline` null, `vars` `/lease_deadline`:
      `floor.worker`.
   8. store `messaging/deliveries` `d.20`: `consumption` `leased`, claim kept, `last_change` by command
      `work.begin`.
   9. store `membership/deadlines`: `key_parts` `[<floor>, "session_lease", <worker>]` with subst
      `/store/key_parts/0`: `unix_ms:floor.worker` -> count 1; the same with `unix_ms:lease.before` ->
      count 0.
   10. store `manager/alerts` `where` `{}` -> count 0 (no stall alert).

**Files.** `vectors/lease-expiry.json`, `vectors/store.json`.

**Validation.** `validate --files vectors/lease-expiry.json,vectors/store.json` reports no error (check
8: every `unix_ms:` and `vars` name is bound earlier). On the old rule, step 5 of `lx-restart-floor`
and the `working` assertions of `st-c1` would fail, because catch-up made the worker `gone` before ready.

### Subtask T053: `store.json`: moved vectors out, R-40, OI-5, OI-51

**Purpose.** Leave `store.json` slice-1 only, and make the store assertions exact.

**Steps.**
1. Delete `st-c2` and `st-i` from `vectors/store.json` (they live in
   `docs/design/slice-4-contracts/vectors/store.json`; confirm, do not edit that file). This also
   removes the only `lease_not_held` use in your files.
2. **R-40 `st-b`.** After the step whose note says "The worker's own filtered read renewed its lease"
   (the status with `differs` `lease.before`), add an operator `GET /v1/session/status` for the worker
   that `bind`s `/data/sessions/0/lease_deadline` to `lease.read` (operator reads renew nothing). Then,
   **before the `message.ack` step**: `server_stop`; store `membership/deadlines` with `key_parts`
   `[<ms>, "session_lease", <worker>]`, subst `/store/key_parts/0`: `unix_ms:lease.read` and
   `/store/key_parts/2`: `worker.session` -> count 1; the same with `unix_ms:lease.before` -> count 0;
   `server_start` (the restart floor of T052 may move the lease; nothing later depends on `lease.read`).
   After the ack, add an operator status binding `lease.ack`, and change the final deadlines store step
   to `unix_ms:lease.ack` (count 1), keeping a `null` wildcard step with count 1 (exactly one entry).
   Update the last note accordingly. **R-31 (CR-WP07-1):** in the `st-b` `message.ack` step change
   each expected effect to `{"kind": "delivery", "target": <delivery id>, "result": "applied"}` and the
   `vars` pointer `/data/effects/0/delivery` to `/data/effects/0/target` (`d.11`); check the result
   against WP07's `op.message.ack.response:1` once merged, and list it in Known-red if WP07 is not.
3. **OI-5 `st-e`:** the deadlines step uses `unix_ms:lead.lease` at `/store/key_parts/0` (count 1).
   **`st-g`:** add operator status steps binding the worker's `lease_deadline` before the begin
   (`lease.assigned`) and after it (`lease.begun`); the deadlines step asserts `unix_ms:lease.begun`
   count 1 and `unix_ms:lease.assigned` count 0.
4. **OI-51 `st-a1`:** in the `messaging/messages` record move `/intent_sha256` from `ignore` to `bind`
   (`intent.k`); in the `storage/retry_keys` record move `/intent_sha256` from `ignore` to `vars`
   (`intent.k`). The message's digest is then non-null and equals its reservation's.
5. **OI-51 schema:** `schemas/store/messaging-messages.schema.json`: add an `allOf` with two branches:
   `if` `sender.kind` is `session` (`{"properties": {"sender": {"properties": {"kind": {"const":
   "session"}}, "required": ["kind"]}}, "required": ["sender"]}`) `then` `intent_sha256` is the
   common `sha256` (not null); `if` `last_change.by` is `rule` `then` `intent_sha256` is `{"type":
   "null"}`. Add a `description` on `intent_sha256`: "The intent digest of the keyed write that created
   the message (equal to its reservation's); null for a message created by a rule."
6. **st-a2 (consistency with R-02 and the Retry keys scope).** Today `st-a2` removes the worker
   (`retired`), rejoins it as a new session (`worker.session2`) and expects the old send key to
   replay. That contradicts the Retry keys rule (a later session is a new scope) and R-02 (a retry
   under different membership is refused). Rewrite it on continuity, which keeps the session id and so
   the scope: after the worker's keyed send (`m.k`, `d.k`), `heartbeat_stop` all three, `wait` 8,
   operator `GET /v1/health/ready` binding `gen.before`, the same send replayed with
   `worker.session_bearer` -> 401 `session_expired`, health `vars` generation `gen.before` ("not even
   the replay count was written"), then the continuity rejoin exactly as `lx-rejoin` steps 3 and 5
   (gone session's own bearer, new bearer `worker.session_bearer3`), then the replay under
   `worker.session_bearer3` -> 201 `replayed: true` with the original ids, and the retry-key store
   step with `replays` 1 and `/last_change/actor` `worker.session`. Title unchanged; codes become
   `ok`, `session_expired`. This removes `store.json`'s only non-dry-run removal (old step 4).

**Files.** `vectors/store.json`, `schemas/store/messaging-messages.schema.json`.

**Validation.** `validate --files vectors/store.json,schemas/store/messaging-messages.schema.json`
reports no error; `grep -nE '"st-c2"|"st-i"|lease_not_held|handover-claim|handover_claim|seat\.'
$S/vectors/store.json` prints nothing.

### Subtask T054: Request-time expiry stores the whole lease transition (R-38)

**Purpose.** A request that finds a passed lease leaves the same records the sweep would, in one
transaction.

**Steps.**
1. Add `st-request-expiry` to `vectors/store.json`, `"ci": false` (it needs the fault injector), title
   "Request-time expiry stores the whole lease transition in the request's transaction: session gone,
   held claim stalled", cites `R-38`, `XV-15`, `session_lease`, `D6`. Steps:
   1. `rule_sweep_hold` `{"hold": true}` (note: the sweep is paused).
   2. assign to the worker (`m.x`, `d.x`), worker begin; `heartbeat_stop` worker.
   3. `wait` 8.
   4. worker `GET /v1/message/read` -> 401 `session_expired` (copy `lx-expired-before-sweep` step 3).
   5. operator status for the worker -> `gone`, `bind` `/data/sessions/0/retire_deadline` to
      `retire.w` and `/data/sessions/0/lease_deadline` to `lease.w`.
   6. lead `GET /v1/message/delivery` for `m.x` -> consumption `stalled` (the sweep is still held, so
      only the request's transaction can have stalled it).
   7. `server_stop` (the hold ends with the process).
   8. store `membership/sessions` worker: `state` `gone`, `last_change` `{"by": "rule", "name":
      "session_lease", "actor": null}`, `vars` `/retire_deadline`: `retire.w`, `bind` `/generation`
      to `gen.x`.
   9. store `messaging/deliveries` `d.x`: `consumption` `stalled`, claim kept, `last_change` by rule
      `holder_gone`, `vars` `/generation`: `gen.x` (same transaction, so same generation).
   10. store `membership/deadlines` `[null, "session_lease", <worker>]` -> count 0; `[<ms>,
       "retirement", <worker>]` with `unix_ms:retire.w` -> count 1.
2. Leave `lx-expired-before-sweep` as it is (it asserts the responses; the new vector asserts the
   records).

**Files.** `vectors/store.json`.

**Validation.** `validate --files vectors/store.json` passes. On the old text ("Other rules' effects
(stalls, seat states) follow the sweep") step 6 and the delivery record would read `leased`.

### Subtask T055: Rule order, counters retirement, reopen bound (OI-36, OI-50, OI-56)

**Purpose.** Close the three text-level items and retire OI-50.

**Steps.**
1. OI-36: the equal-deadline order (design item 4) goes into your "Expiry, rules and timing" fragment
   (T057), under **Application**, with the sentence that the order is not the key byte order.
2. OI-50 (retired): in `schemas/store/status-counters.schema.json` add a top-level `description`
   "Reserved for slice 5 (counters). Slice 1 writes no record of this family." Keep the file (the
   bucket layout stays stable). In your Stored records fragment, the `status/counters` row reads
   `| status/counters | name | same; reserved for slice 5, slice 1 writes none |`. No vector.
3. OI-56: your "Strict reopen of the store at server start" fragment adds, after the table: "No vector
   here bounds the reopen time. A strict reopen-time bound is the pass criterion of the phase-4 load
   test, not a per-commit check (OI-56)."
4. Raise CR-WP10-1 for `docs/design/data-model.md` (owner WP14): the `status/counters` row's "Slice 1"
   cell `yes` becomes `no (slice 5)` (OI-50).

**Files.** `schemas/store/status-counters.schema.json`, fragments (T057).

**Validation.** `validate --files schemas/store/status-counters.schema.json` passes;
`grep -nF '| \`status/counters\` | name |' docs/design/data-model.md` prints the CR target line.

### Subtask T056: R-02 members, R-30 digests, removed codes, store and observation schemas

**Purpose.** Migrate every one of your files to WP01's shapes (R2-1 narrow-check fix).

**Steps.**
1. Inventory, in the base tree, the schema-labelled sends in your files: `lease-expiry.json`
   `lx-retired` step 0 (worker); `store.json` `st-a1` steps 0 and 1 (lead), `st-b` steps 3 and 4
   (lead), `st-a2` (worker sends, all retained), `st-e` step 3 (lead), `st-d` steps 0 and 1 (lead,
   including the 422 changed-content retry), and `st-c1` step 2 (deleted by T052). Re-run the inventory
   after your edits (command below) and check every hit, unlabelled negatives included.
2. Add to each send body `"session": "<the sender's placeholder s-example id>"` with subst
   `/http/body/session`: `<actor>.session` (for example `lead.session`), and `"project":
   "example-project"`. A replay must carry the same members as the original, so the intent is equal.
3. R-30: after T053 step 6, `store.json` holds no non-dry-run `session.remove`. If you keep or add one
   anywhere in your files, bind it to its preview digest with WP05's convention (dry run binds
   `/data/effects_sha256`; the removal substitutes it); dry runs carry no digest.
4. Removed codes: `grep -n 'lease_not_held\|operator_stopped\|channel_not_ready'` over your six vector
   files and `schemas/store/**` prints nothing.
5. `schemas/store/**`: besides T053 and T055, change nothing structural. Keep the seat, handover and
   launch members as the named seam. If a `description` names a moved operation (`seat.<op>`,
   `wake.handover_*`), reword it without the name.
6. `schemas/http/observation.report.*`: verify only. `interval_seconds` is already capped at 3600
   (OI-39); the response codes need no change. Edit only if `validate --files` reports an error.
7. `observation.json`, `departures.json`, `rehearsal.json`, `store-reopen.json`: verify they validate
   against WP01's vector schema (`write_cli_state`, `fault_injector`, `reboot_client`,
   `attempt_files_assert`, `relay_assert`, `store_write`). Under R-36, any `message.delivery` read by a
   nonparty expects the metadata-only view; `departures.json` reads it as the lead (a party), so no
   change is expected.

**Files.** your six vector files, `schemas/store/**`, the two observation schemas.

**Validation.**
`grep -n '/v1/message/send' $S/vectors/lease-expiry.json $S/vectors/store.json` and a look at each hit
confirms both members; `grep -c '"session.remove"\|/v1/session/remove' $S/vectors/store.json` matches
your expectation (0 after the st-a2 rewrite).

### Subtask T057: Fragments and `WP10-freeze.md`

**Purpose.** Hand WP14 your complete section text, index rows, freeze rows and change requests.

**Steps.**
1. `fragments/WP10-surfaces.md`, `Target: docs/design/slice-1-contracts/surfaces.md`, three entries
   separated by `---`, each `Mode: replace` with the complete new section body:
   - `Section: "Expiry, rules and timing"`: defaults paragraph (design item 6); the rule table with
     `session_lease` (design item 2 effects, no seat clause), `holder_gone`, `retirement`,
     `intent_deadline`; **Application** (request-time expiry stores the whole transition, R-38; the
     OI-36 order); **Catch-up and the restart floor** (design item 1, replacing "Catch-up"); **Lease
     renewal**, **Freshness**, **Retry hints** kept. Every `wait` sentence keeps "at least 1 s of
     margin".
   - `Section: "Observations"`: the base text minus the seat sentence.
   - `Section: "Stored records"`: the base text with: Keys (design item 3); the `status/counters` row
     (T055); Content hashes reworded as "for a seat-report observation, the report body" (CR-WP02-6);
     Field rules: `claim` kept while `stalled`; `handover`, `handover_lease` and `handover_epoch` stay
     `not_handed`, null and 0 in slice 1 (the seam for the deferred handover facet); the
     `membership/seats` family, `seat_report` observations and the sessions' `seat` member are the named
     seam for slice 4, slice 1 writes no seat record and `seat` stays null; the one-entry-per-live-session
     rule, now also replaced by the restart floor; and a **Message intent** rule (design item 5).
2. `fragments/WP10-contract-tests.md`, `Target: docs/design/slice-1-contracts/contract-tests.md`,
   `Mode: replace` entries for:
   - `Section: "Leases, gone, rejoin with continuity, retirement and freshness"`: the table plus rows
     `lx-restart-floor` (`ok`, `session_expired`; K-17, FR-005, session_lease, SM-session) and
     `lx-restart-floor-live` (`ok`; K-17, FR-005, session_lease).
   - `Section: "Persisted-record vectors (server stopped before every store assertion)"`: rows without
     `st-c2` and `st-i`; updated `st-c1` (title, `ok`, cites), `st-a2` (`ok`, `session_expired`), `st-b`
     (title mentions the exact deadline key before the acknowledgement), and new `st-request-expiry`
     (`ok`, `session_expired`; R-38, XV-15, session_lease, D6; "(rehearsal, not CI)").
   - `Section: "Strict reopen of the store at server start"`: the table plus the OI-56 paragraph.
   For "Wake readiness observations keyed by observation id", "Leave and base-credential revocation
   stall held claims in the same transaction" and "Fault rehearsals that need a fault injector; not part
   of the per-commit CI run" write an entry only if a row changes; otherwise list them as unchanged in
   `WP10-freeze.md`.
3. `fragments/WP10-freeze.md`: `## Rows` with the eight rows of the table above (the
   `| Id | Status | Disposition | Location |` header, dispositions one line, no links); `## Known-red`;
   `## Change requests` with CR-WP10-1 (T055); a line recording `CR-WP07-1` and `CR-WP07-2` as applied
   by owner WP10 (`st-b` ack effects; `st-c1` nonparty delivery view); and any CR you find necessary, for example to WP08 if
   "Stall alerts" needs a sentence on request-time stalls. Write each CR as
   `- CR-WP10-k | target: <file/section> (owner WPmm) | change: <one paragraph> | reason: <id>`.
4. Scope-gate hygiene (SC-006): no fragment body and none of your vectors or schemas may contain
   `seat.<op>`, `wake.handover_`, `agent-bus start`, `launch-child`, `#seats` or `#terminal-backend`.

**Files.** `fragments/WP10-surfaces.md`, `fragments/WP10-contract-tests.md`, `fragments/WP10-freeze.md`.

**Validation.** Every target heading exists:
```
S=docs/design/slice-1-contracts
grep -nF '## Expiry, rules and timing' $S/surfaces.md
grep -nF '## Observations' $S/surfaces.md
grep -nF '## Stored records' $S/surfaces.md
grep -nF '## Leases, gone, rejoin with continuity, retirement and freshness' $S/contract-tests.md
grep -nF '## Persisted-record vectors (server stopped before every store assertion)' $S/contract-tests.md
grep -nF '## Strict reopen of the store at server start' $S/contract-tests.md
grep -nF '## Wake readiness observations keyed by observation id' $S/contract-tests.md
grep -nF '## Leave and base-credential revocation stall held claims in the same transaction' $S/contract-tests.md
grep -nF '## Fault rehearsals that need a fault injector; not part of the per-commit CI run' $S/contract-tests.md
```
and the scope-string check
`grep -nE 'agent-bus start|launch-child|seat\.(configure|start|report|pause|status)|wake\.handover_|#seats|#terminal-backend' $S/fragments/WP10-*.md $S/vectors/{lease-expiry,store,store-reopen,observation,departures,rehearsal}.json $S/schemas/store/*.json`
prints nothing.

## Acceptance criteria

- `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- `GOTOOLCHAIN=go1.27.4 go test ./...` passes.
- `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes.
- `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --files vectors/lease-expiry.json,vectors/store.json,vectors/store-reopen.json,vectors/observation.json,vectors/departures.json,vectors/rehearsal.json,schemas/store/messaging-messages.schema.json,schemas/store/status-counters.schema.json,schemas/http/observation.report.request.schema.json,schemas/http/observation.report.response.schema.json docs/design/slice-1-contracts`
  exits 0 (add any other `schemas/store/*` file you edit). Whole-package checks (coverage, index,
  cross-references, scope gates) are WP14 gates and are NOT this WP's acceptance (A14).
- `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (the operator may supply a private pattern list
  with `--patterns <file>`; never print or copy that file's contents).
- `store.json` holds `st-a1`, `st-b`, `st-a2`, `st-e`, `st-c1`, `st-d`, `st-f`, `st-g`,
  `st-request-expiry` and no `st-c2` or `st-i`; `lease-expiry.json` holds the seven base vectors plus
  `lx-restart-floor` and `lx-restart-floor-live`.
- Every T057 `grep -nF` prints a line, and the scope-string check prints nothing.
- No vector in your files names a seat or handover operation, schema or route, `lease_not_held`,
  `operator_stopped` or `channel_not_ready`.
- `git diff --name-only feat/slice-1-contracts...HEAD` lists only owned files.
- `st-b`'s ack uses the `{kind,target,result}` effects form (CR-WP07-1); `st-c1`'s nonparty delivery
  view has no `evidence` (CR-WP07-2); `grep -n '"facet"' ` over your vector files prints nothing.
- **Narrow-check fix (R2-1, 2026-11-28):** every retained `message.send` request in
  `vectors/lease-expiry.json` and `vectors/store.json`, unlabelled negatives included, carries the
  expected `session` (substituted from the sender's session variable) and `project`; a replay carries
  the same members as its original.
- **Narrow-check fix (R2-1, 2026-11-28):** every successful non-dry-run `session.remove` in your files
  is bound to its preview digest (preceding dry run binds `/data/effects_sha256`, the removal
  substitutes it), the digest is present only when `dry_run` is false, and a refused removal carries a
  literal digest. After the `st-a2` rewrite there is none in `store.json`; state that in
  `WP10-freeze.md` under Known-red as "R-30 in store.json: no removal remains".
- **Narrow-check note (R2-8, 2026-11-28):** WP10 writes no README fragment; the K-17 README Timing
  sentence is WP01's, and your surfaces text agrees with it.

## Definition of Done

- T052 to T057 done, each recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- All acceptance criteria hold; the three fragment files exist and follow the protocol.
- Commits touch only owned files and end with the attribution line your harness requires.

## Risks

- **The restart floor is stored (design item 1, pinned here).** The spec says "one effective
  deadline"; storing it, with the new rule name `session_lease_floor`, is this prompt's reading. It
  changes the session record and the generation at startup. Flag it in the freeze review; if WP14 or
  the reviewer prefers a computed floor, `st-c1` step 7 and `st-b`'s mid-vector restart change.
- **`st-b` restarts mid-vector (R-40 "before ack").** A store step needs the server stopped, so
  checking the read's key before the acknowledgement needs a stop and a start. The floor may move the
  worker's lease at that restart, which is why the final check binds `lease.ack` afresh.
- **`st-a2` was inconsistent in the base tree** (a new session replaying an earlier session's key). The
  continuity rewrite removes the store.json removal that A14 expected WP10 to digest-bind. Record it in
  Known-red; if a reviewer wants a removal kept, use WP05's convention and make the post-removal send
  the R-02 refusal (WP07 owns that code, so coordinate through a CR).
- **`not_begun` at catch-up.** FR-005 defers only `session_lease`. A work delivery left `pending`
  through a long downtime can still raise `not_begun` at startup. The K-17 vectors avoid it (the worker
  begins); if that reads as a gap, raise a CR to WP08, do not widen the floor yourself.
- **Parallel owners.** WP05 (`session.status`, `session.refresh` shapes), WP06 (`session.join`, used by
  the continuity rejoin), WP07 (`message.delivery` R-36 view, `message.send` response), WP08
  (`work.assign`, alert body), WP09 (Retry keys scope text that `st-a2` relies on). Your vectors validate
  against your base; list any shape you depend on that is changing in Known-red.
- **Timing.** The new vectors rely on 1 s margins against a 6 s lease and a 1 s sweep window. Keep the
  waits as stated, or recompute every margin if you change one.
- **Store and fault steps** report `pending` in phase 3 (`store`, `harness:rule_sweep_hold`), so the
  runner cannot catch a wrong expectation now; review the records by hand against the store schemas.

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14):
1. `go vet ./...` and `go test ./...` pass.
2. `contract-test validate --files <your files> docs/design/slice-1-contracts` reports no error.
   Whole-package validation is WP14's.
3. The WP touched only its owned files and its own `fragments/WP10-*`.
4. Each of R-38, R-40, OI-5, OI-36, OI-50, OI-51, OI-56, OI-61 has a row in `WP10-freeze.md`, and each
   `closed` row that changes behaviour names a vector or schema change that fails on the old text
   (OI-36 and OI-56 are text-only clarifications).
5. Hygiene passes on the changed files.

Also check: the floor applies to every session not yet `gone` at startup, including a live lease with
seconds left; no `session_lease` transition runs at catch-up; request-time expiry and the sweep leave
identical records; every deadline key assertion uses `unix_ms:` of a bound variable; the message
digest equals the reservation's; no slice-4 operation name appears in any fragment body or owned file;
the seat and handover store members remain as the seam.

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
