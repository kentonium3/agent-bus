---
work_package_id: WP01
title: Wait record, declare, list, caps and both seams (IC-01)
dependencies: []
requirement_refs:
- FR-002
- FR-003
- FR-010
- FR-011
- NFR-001
- NFR-003
- NFR-004
- NFR-006
- C-002
- C-003
- C-008
planning_base_branch: feat/waits
merge_target_branch: feat/waits
branch_strategy: Planning artifacts for this mission were generated on feat/waits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/waits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-declared-waits-01MACX25
base_commit: 0a2dfcc481f506dcbfa9ec18685cf027696713a0
created_at: '2026-12-21T20:13:02.741608+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
phase: Phase 1 - Record, caps and seams
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/waits.go
create_intent:
- internal/manager/waits.go
- docs/design/slice-1-contracts/schemas/store/manager-waits.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.declare.request.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.declare.response.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.list.request.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.list.response.schema.json
- docs/design/slice-1-contracts/vectors/waits.json
execution_mode: code_change
model: ''
owned_files:
- internal/manager/waits.go
- internal/manager/api.go
- internal/manager/alerts.go
- internal/messaging/api.go
- internal/core/types.go
- internal/storage/keylayout/keylayout.go
- internal/storage/migrate/frozen.go
- internal/status/controller.go
- internal/status/types_test.go
- internal/api/wire.go
- internal/api/routes_test.go
- internal/api/logops_test.go
- internal/wake/tools_test.go
- internal/wake/testdata/tool-schema-bundles.json
- internal/buildgate/gates_test.go
- internal/contracttest/validate/validate_test.go
- internal/contracttest/gates/frozen_fields_test.go
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- .github/workflows/ci.yml
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/schemas/store/manager-waits.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.declare.request.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.declare.response.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.list.request.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.list.response.schema.json
- docs/design/slice-1-contracts/vectors/waits.json
- docs/design/slice-5-contracts/surfaces.md
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/local/log-line.schema.json
- docs/design/slice-5-contracts/vectors/status.json
- docs/design/slice-5-contracts/vectors/compact.json
- docs/design/slice-5-contracts/vectors/logs.json
- docs/design/slice-5-contracts/vectors/migrate-report.json
- docs/design/slice-5-contracts/vectors/retention.json
- docs/design/slice-5-contracts/vectors/snapshot.json
role: implementer
---
# Work Package Prompt: WP01 - Wait record, declare, list, caps and both seams (IC-01)

## Do This First: Load Agent Profile

Use the `spk-charter-profile-load` skill (in Codex, `$spk-charter-profile-load`) to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log (`spec-kitty agent tasks status`). Address every item.]*

---

## Objectives & Success Criteria

Lay the foundation every later WP builds on:

- the additive store family `manager/waits` (keyed `{project, id}`, ids `wt-<ulid>`) with its final record shape (data-model.md);
- `wait.declare` on a commitment (its owner, the current lead or the operator; FR-003) and on a request (the delivery's holder or the operator; FR-002), with a deadline bounded by the caps (FR-010) and a replay that re-runs authority (NFR-003);
- `wait.list` for a project, filterable by state and kind (FR-011, the list part);
- the caps as **named Go constants** in `internal/manager/waits.go`: 86400 s, 259200 s for an operator wait, and 1 renewal. They are admin settings pending the agent-bus#252 admin config file (Kent's ruling, relayed by the lead on 2026-12-21). They are **not** policy members: no `core.Expiry` field, no governance shape, no digest row, no policy-schema edit, and no CLI flag, MCP tool or skill text that sets them;
- **both** cross-package seams, declared with their final method sets and wired in `internal/api/wire.go` (post-plan fold 7): `manager.Requests` (manager -> messaging) and `messaging.Waits` (messaging -> manager);
- freeze row **D-W** created.

Out of scope here: the hold itself. In this WP a declared wait is a record only. The commitment hold is WP03 and the request hold (suspending `inactive`) is WP04. Renew, clear, report and automatic meeting are WP02.

Done when the `waits` vector passes, the route table grows by two, every existing suite is green, and D-W exists with its first clause.

Requirement refs: FR-002, FR-003, FR-010, FR-011, NFR-001, NFR-003, NFR-004, NFR-006, C-002, C-003, C-008.

## Context

- **Ordering (C-008):** start only after PR #243 (part 1) and mission A are on `main` and `feat/waits` has merged `main`. Re-check every `file:line` below against the then-current code before editing. The survey was on `feat/commitments` at 20b91b0.
- **Caps ruling (agent-bus#252, 2026-12-21):** this replaces research R-07 and post-plan fold 5 wherever they still mention policy members or `*int`. The orchestrator is amending spec, plan and research; if your copy still says "policy member", this prompt wins. tasks.md records the gap.
- Plan: IC-01, Test budget, WP guidance row WP01. Research: R-01 (derived hold: the commitment record does not change), R-04 (refs are opaque and matched exactly), and **folds 1 and 7**. Data model: the record, `subject`, the `awaited` table, `declared_by`, `renewals`, `spell_start`, `state`, invariants 3-5. Surfaces: the `wait.declare` and `wait.list` rows and the refusal list.
- Code map at 20b91b0 (confirm before editing):
  - `internal/manager/commitments.go`: `member` (`:223`, membership plus standing), `operatorProject` (`:240`), `asOperator` (`:333`, the `"operator"` actor helper), `exactlyOne` (`:49`), `writePolicy`/`readPolicy` (`:204`, `:208`), the op table `commitmentOps` (`:212`), and the id-minting precedent for `cm-` ids (after `internal/messaging/capacity.go:69-77`);
  - `internal/manager/lifecycle.go`: `loadCommitment` (`:41`), `findCommitment` (`:56`), `authorizeKeep` (`:108`, the owner test: role equal, or seat equal);
  - `internal/manager/ladder.go:19-25`: the precedent for threshold constants at the use site (P3);
  - `internal/manager/api.go`: `Deps` (`:89`), `Ops()` (`:107`), `Members.CurrentLead` (`:71`);
  - `internal/manager/alerts.go:29` `managerFamilies()`;
  - `internal/messaging/api.go`: the `Commitments` interface (`:59`) and `SetCommitments` (`:106`) are the pattern for the new seam; `internal/messaging/obligations.go` `loadObligation` (`:17`) and `obligationDelivery` serve `Holder`;
  - `internal/api/wire.go`: `manager.New(... manager.Deps{...})` (`:102`), `messageService.SetCommitments(managerService)` (`:125`), and the compile assertions (`:245-263`);
  - `internal/storage/keylayout/keylayout.go:70-75` (the `manager` families); `internal/storage/migrate/frozen.go` (edit only if the format-3 frozen shapes enumerate manager families);
  - `internal/status/controller.go:44-47` (the family -> read op table); `internal/status/types_test.go` (family list and read mapping);
  - `internal/contracttest/gates/frozen_fields_test.go`: `applyFrozenCommitmentFamilies` (`:756-760`) and the count-pointer comment (`:934`);
  - `internal/api/routes_test.go:15` (route count, 60 at 20b91b0); `internal/contracttest/validate/validate_test.go` (transport rows and the want map);
  - `internal/wake/tools_test.go:139` (the common-schema definition count pin, 74 at 20b91b0).

## Branch Strategy

- **Planning base branch**: feat/waits
- **Merge target branch**: feat/waits
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.
- **Implementer effort**: Codex gpt-6.2-astra at high.

## Subtasks & Detailed Guidance

### Subtask T001 - Contracts first: common, store and HTTP schemas; slice-5 rows; D-W created; pins

**Purpose.** Every surface this WP adds is written down, frozen and pinned before the code (NFR-001).

**Steps.**
1. `docs/design/slice-1-contracts/schemas/common.schema.json`, in place. The `expiry` def is **not** touched (caps ruling). New `$defs`:
   - `wait_id` (`^wt-[0-9a-z]{26}$`);
   - `wait_subject`: `oneOf` `{commitment: commitment_id}` | `{request: message_id, delivery: delivery_id}`, `additionalProperties: false`;
   - `wait_awaited`: `{kind: enum operator|commitment|obligation|external, ref: string 1-512}`;
   - `wait_view`: every member of the data-model record (`id, project, subject, awaited, reason, declared_by, declared_at, deadline, renewals, spell_start, state, end`). `declared_by` is `oneOf` `{seat?: slug, role: slug}` | `const "operator"`. `end` is `null` or `{at, by, event_ref?, decision_ref?, reason?}` (`reason` 1-512, written by WP02's clear; data-model (analysis re-check, 2026-12-21)), where `by` is a slug, `"operator"` or `"rule"`. `state` is the five-value enum.
   - If `internal/wake/tools_test.go` pins the common definition count, it moves by the number of defs you add (four). Update the pin and, if the embedded bundle changes, `internal/wake/testdata/tool-schema-bundles.json`. No MCP tool is added (R-08).
2. Store schema `schemas/store/manager-waits.schema.json` (new): copy the envelope of `store/manager-commitments.schema.json` and put the record under it.
3. HTTP schemas (new), following `commitment.create` and `commitment.read`:
   - `wait.declare.request`: `{schema_version, project (slug), subject, awaited, reason (1-512), deadline (RFC3339 date-time)}`, all required;
   - `wait.declare.response`: `ok` -> `{wait: wait_view}`, with `next_step` null as the envelope requires on `ok`. ~~The envelope's `next_step` names the exact command that ends the wait.~~ (Withdrawn 2026-12-21 after WP01's first Codex run: the shared envelope requires `next_step` to be null on `ok`, and a 512-character ref would exceed the 300-character command cap. Success results carry no command; the returned `wait_view` holds the id and ref. Refusals keep `next_step`.) List exactly the refusals the op can return: `request_invalid`, `not_found`, `forbidden`, `state_conflict`, `retry_key_reused` and, if not in the shared-code list of `internal/contracttest/validate/coverage.go`, `busy`;
   - `wait.list.request`: query `{project?, state? (open|all, default open), kind? (the four kinds)}`;
   - `wait.list.response`: `ok` -> `{items: [wait_view]}`, ordered by `declared_at` then `id`; refusals `not_found`, `request_invalid`. Both responses carry the D99 `acknowledgement_stale` warning for a session with a stale acknowledgement, the way mission A's D97 responses list it (lead ruling 2026-12-21: waits and commitments follow D97/D99).
   - `deadline_too_far` is a `reason` inside `request_invalid` data, at pointer `/deadline` (surfaces). It is not a new code.
4. Slice-1 `surfaces.md`: Transport rows `| wait.declare | POST /v1/wait/declare | session or operator | yes | 201 |` and `| wait.list | GET /v1/wait/list | session or operator |  | 200 |`, plus a short "Waits" section: who may declare on each subject; the cap rule, naming the three constants as admin settings pending agent-bus#252; `not_found` for anything in another project; no bearer material in any record or view. `validate_test.go`: transport rows +2 and the want map. `routes_test.go`: route count +2 (60 -> 62 at 20b91b0; use the current number) and the two rows.
5. Slice-5, in place (freeze deltas recorded on D-W):
   - the `families` table in both `controller.status.response` schemas gains `manager/waits` (read `wait.list`); the `read` enum gains `wait.list`;
   - the `last_change.name` enum (both schemas) and the log-line `operation` enum (`schemas/local/log-line.schema.json`) gain `wait.declare` and `wait.list` (part 1 added `commitment.read` to both; follow that precedent);
   - `docs/design/slice-5-contracts/surfaces.md` where it lists families;
   - the six slice-5 vectors that list families (`status`, `compact`, `logs`, `migrate-report`, `retention`, `snapshot`) gain the `manager/waits` row in family order, with count pointers shifted. `TestFrozenFields` compares them with frozen baselines: add a delta function next to `applyFrozenCommitmentFamilies` that inserts exactly this row and shifts the pointers, commented `// D-W (2026-12-2x, declared-waits WP01)`. Do **not** edit the baselines.
6. `freeze.md`: create row **D-W** (**D108**, allocated by the lead; append it at the end of the table): "Add declared waits (agent-bus#114 part 2)." List every file above. First clause: "2026-12-2x, declared-waits WP01: `manager/waits`, `wait.declare`, `wait.list`, slice-5 family row; caps are code constants pending agent-bus#252". Regenerate the pins (`-update-freeze-rows`).

**Validation.** `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `docs/design/slice-5-contracts`; `go test ./internal/contracttest/...` (check 7 tells you which listed codes still lack an owning step; T005 supplies them).

### Subtask T002 - The `manager/waits` family and the cap constants

**Steps.**
1. New `internal/manager/waits.go`: `waitRecord`, with JSON names exactly as the data model (`schema_version, id, project, subject{commitment | request, delivery}, awaited{kind, ref}, reason, declared_by, declared_at, deadline, renewals, spell_start, state, end`). `declared_by` marshals as `{seat?, role}` for a session and as the string `"operator"` for the operator. It never carries a session or credential id (NFR-003).
2. The caps, as named constants at the top of `waits.go`:
   ```go
   // Wait caps (FR-010). These are admin settings, kept as code defaults until
   // the agent-bus#252 admin config file exists; nothing in this mission sets them.
   const (
       waitMaxSeconds         = 86400  // a non-operator wait's deadline, at most this far ahead
       waitOperatorMaxSeconds = 259200 // a wait on the operator (awaited.kind operator)
       waitRenewals           = 1      // non-operator renewals per subject and awaited event
   )
   ```
   `waitRenewals` is used by WP02's renew. Nothing else reads a cap from policy.
3. Register `manager/waits` (key `[project, id]`, `Additive: true`) by appending a `waitFamilies()` to `managerFamilies()` (`alerts.go:29`). Its runtime shape enforces what a shape can: the `wt-` pattern, the kind and state enums, exactly one subject form (reuse `exactlyOne`), and refs and reasons of 1-512 bytes.
4. `internal/storage/keylayout/keylayout.go`: `"waits": {PartString, PartString}` under `manager`.
5. `internal/status/controller.go`: `"manager/waits": "wait.list"`. Update `internal/status/types_test.go` (family list and read mapping).
6. Id minting: `"wt-" + contract.NewID(<letter>)[2:]`, as part 1 mints `cm-`.
7. NFR-006: the family is additive and needs no format step. A store without it opens unchanged; WP06 rehearses this.

### Subtask T003 - Both seams, declared and wired (fold 7)

**Purpose.** Fix the seam shapes now, so WP02 and WP04 add callers rather than interfaces.

**Steps.**
1. `internal/manager/api.go`: declare
   ```go
   // Requests is messaging's side of a request-subject wait (fold 7).
   type Requests interface {
       Holder(tx *storage.Tx, request, session string) (delivery, seat string, leasedOpen bool, err error)
       Leased(tx *storage.Tx, delivery string) (seat, role string, leasedOpen bool, err error) // for callbacks with no caller session (analysis fix, 2026-12-21)
       Suspend(tx *storage.Tx, delivery string) error
       Resume(tx *storage.Tx, delivery string, from time.Time) error
       Raise(tx *storage.Tx, delivery string) error
   }
   ```
   and add `Requests Requests` to `Deps`. `Holder` takes the declaring session (empty for the operator; see step 4). The `session` parameter is an addition to fold 7's listed signature (tasks.md, "Calls made in this breakdown").
2. `internal/messaging/api.go`: declare
   ```go
   // Waits is manager's side of a request-subject wait (fold 7).
   type Waits interface {
       Held(tx *storage.Tx, delivery string) (bool, error)
       OpenWaits(tx *storage.Tx, delivery string) ([]core.WaitSummary, error)
       Closed(tx *storage.Tx, request, delivery, outcome string) error
       Released(tx *storage.Tx, delivery string) error
   }
   ```
   with `Deps.Waits` and a `SetWaits` next to `SetCommitments`. `core.WaitSummary` (in `internal/core/types.go`; contract budget exact) is `{ID; Awaited{Kind, Ref}; Deadline; Renewals}` with the data-model JSON names; it feeds `work.read.waits` in WP04. `OpenWaits`, `Held`'s error result and `Closed`'s `delivery` argument are additions to fold 7's list (tasks.md, "Calls made"). If the orchestrator has overruled them, stop and ask.
3. `internal/api/wire.go`: pass `Requests: messageService` in `manager.Deps`, call `messageService.SetWaits(managerService)`, and add the two compile assertions.
4. Implement now, completely:
   - messaging `Holder`: load the obligation `(request, session)`. Return its delivery, the session's seat, and `leasedOpen` = the obligation is `open` and the delivery's `Consumption == "leased"` (begun). An unknown request, or one in another project than the caller's, is `not_found`. For the operator (`session == ""`): the request's single leased open obligation; more than one -> `state_conflict` (a lean note in tasks.md);
   - messaging `Leased` (analysis re-check, 2026-12-21): load the delivery; return the leasing session's seat and role (role is what WP04 compares when the wait recorded no seat, the slice-1 case) and `leasedOpen` as for `Holder`. An unknown delivery is `leasedOpen=false`, not an error. First called in WP04; name it in the hand-in note;
   - manager `Held` and `OpenWaits`: a scan of open waits whose `subject.delivery` equals the delivery.
5. **Placeholders, the one sanctioned exception to the integration check:** messaging `Suspend`, `Resume` and `Raise` (filled by WP04), and manager `Closed` (WP02) and `Released` (WP04), return `nil` with a one-line comment `// Filled by declared-waits WP0n: <behaviour>.` None has a caller until its WP. `Held` and `OpenWaits` are complete but first called in WP04. Name all seven in the hand-in note, with the WP that calls each.

### Subtask T004 - `wait.declare` and `wait.list`

**Steps.**
1. `wait.declare`: `POST`, session **or** operator, owner `manager`, `writePolicy`, no grant, `OK: 201`, with `Handle` and `Replay` both calling one `authorizeDeclare(c, request)` (precedent: `authorizeCreate`). Order:
   - **session:** membership only: a stale project acknowledgement never refuses a wait op (D97); a successful call by a stale session carries the D99 `acknowledgement_stale` warning. Do not reuse part 1's `member` helper as is, since it still gates on standing until WP06 changes it (lead ruling 2026-12-21: waits and commitments follow D97/D99); a body `project` other than the caller's -> `not_found` (must-cover 1);
   - **operator:** `operatorProject` (`request_invalid` `/project` when absent, `not_found` when unknown); the write runs under `asOperator`;
   - **subject commitment:** `findCommitment(bucket, project, id)` -> `not_found`; a state other than `active` -> `state_conflict`; a session must be the owner (the `authorizeKeep` test) or `CurrentLead`, else `forbidden` with `capability: "owner"`;
   - **subject request:** `deps.Requests.Holder(tx, request, session)`. Unknown or another project -> `not_found`; the caller holds no obligation on it -> `forbidden` (US1 scenario 4); it holds one that is not begun -> `state_conflict`. Store `{request, delivery}`;
   - **awaited:** `commitment` -> `ref` must be a commitment of this project (`not_found`); `obligation` -> a request of this project (`not_found`); `operator` and `external` -> opaque, 1-512 bytes, stored as given (C-003);
   - **deadline:** must be after now. For a session it is at most `now + waitMaxSeconds` (`waitOperatorMaxSeconds` for kind `operator`), else `request_invalid` with pointer `/deadline` and reason `deadline_too_far`. The operator may declare past the cap, but not in the past.
2. Write `state: open`, `renewals: 0`, `declared_at = now` and `declared_by` (session `{seat?, role}`; operator `"operator"`). Nothing is inherited: the renewal budget is a summed scan in WP02 (fold 2).
   - `spell_start` (fold 1): for a commitment subject that is already held (its `pause != nil`, or any open wait names it), use the current spell start, which is the minimum of `pause.since` and the open waits' `spell_start`. Otherwise use `declared_at`. For a request subject, use `declared_at`.
3. `Replay` re-runs `authorizeDeclare` before returning the saved result (must-cover 3: a holder that deferred or lost the request is refused).
4. `wait.list`: `GET`, `readPolicy`, session or operator. A session must pass membership (a stale acknowledgement only warns, D97/D99) and sees its own project only. For the operator, `project` is optional; if it is omitted, open waits across every project are listed (the operator's queue, US4; tasks.md "Calls made"). Filters: `state` (default `open`; `all` includes terminal waits) and `kind`. Reads write nothing.
5. Add both ops to `Ops()` (`internal/manager/api.go:107`).
6. In this WP the declare writes the record only: no `inactive` suspension (WP04) and no ladder hold (WP03).

### Subtask T005 - Owning vector `waits`

Create `docs/design/slice-1-contracts/vectors/waits.json` (structure of `vectors/commitments.json`; `setup: "team"`) with one vector, **`waits`**. Copy the commitment setup from `commitment-end` (role-owned in slice 1; seat ownership is slice 4). Steps, each naming its risk:
1. The owner declares on its commitment C1: kind `operator`, ref `decision:design-x`, deadline +1 h -> 201, a `wt-` id, `state: open`, `renewals: 0`, `spell_start == declared_at`, `declared_by: {role}`.
2. The lead declares on C1, kind `commitment` awaiting C2 -> ok; `spell_start` equals step 1's (fold 1 at declare: C1 is already held).
3. The operator declares on C1 with `project`, kind `external` -> `declared_by: "operator"`. A `store_record_members` step shows that `declared_by` and `last_change.actor` are `"operator"`, never a `c-` id (must-cover 5).
4. A worker begins a request the lead assigned and declares on it, kind `external`, ref `ci:run-1` -> ok, `subject: {request, delivery}`.
5. A second worker declares on that request -> `forbidden` (US1 scenario 4). A worker declares on a commitment it does not own -> `forbidden`.
6. A session of another project declares on C1, or names project A -> `not_found` (must-cover 1). An awaited commitment of another project -> `not_found`.
7. A session's deadline at +25 h -> `request_invalid` `/deadline` `deadline_too_far` (the 86400 s constant); kind `operator` at +72 h -> ok, at +73 h -> refused; a deadline in the past -> refused.
8. A kept commitment as subject -> `state_conflict`.
9. The holder defers its request, then replays step 4's declare with the same key -> refused (must-cover 3).
10. Same key and same body -> the original id and no second record; same key, different body -> `retry_key_reused`. A member whose acknowledgement went stale declares -> `ok` with the `acknowledgement_stale` warning (D97/D99; copy the stale setup from `capacity-proposal` step g) (lead ruling 2026-12-21: waits and commitments follow D97/D99).
11. `wait.list`: by default it lists only open waits, each with subject, kind, ref, reason, declared_by, deadline and renewals (US4 scenario 1). `kind=operator` lists only the operator waits. Another project's session sees none of project A's waits. The operator without `project` sees project A's waits.

Index the file in `contract-tests.md`; add `waits` to `frozen-vector-ids.txt`.

### Subtask T006 - Size gate and validation

Measure, and raise only the caps that grew, by the measured delta, in the same change set as the growth. Estimates (plan, less the dropped policy work): manager +150-200 (0 headroom), contract +1-3 (exact, for `core.WaitSummary`), status +2, api +4-6, messaging +15-25 (`Holder`, the interface and the placeholders). Governance does not change. Run the full validation list in "Rules", including the all-ci vector gate for slice-1 and slice-5 (a new family and changed slice-5 vectors).

## Sanctioned shared edits

None. WP01 is the first editor of every shared file in this mission (tasks.md, "Shared-file ownership"). It calls part 1's helpers in `internal/manager/commitments.go` and `internal/manager/lifecycle.go` without editing them; if one must change (for example, to export a helper), record why in the hand-in note.

## Definition of Done

- `waits` passes under `--logical-time`.
- D-W exists with this WP's clause; pins are regenerated; `waits` is in `frozen-vector-ids.txt`; the file is indexed in `contract-tests.md`.
- The caps are the three named constants with the #252 comment. No policy member, governance shape, digest row, CLI flag, MCP tool or skill text sets them.
- Both seams are declared with their final method sets and wired. The placeholders are exactly the five named, each nil-returning with its WP comment.
- Every existing slice-1, 4a, 5 and 6 suite is green (FR-001 ratchet).
- Size caps are raised only by measured deltas; the contract budget is exact.

## Risks & Mitigations

- **Seam churn later:** both interfaces land complete now (fold 7). The reviewer checks that no later WP changes a signature.
- **Authority drift on replay:** one `authorizeDeclare` serves `Handle` and `Replay`.
- **Spell start reset by replacement:** computed at declare from the current holds (fold 1). WP03's vector owns the end-to-end check.
- **Caps drifting back into policy:** the reviewer checks that `core.Expiry`, `internal/governance` and the policy schemas are untouched.
- **Zero headroom** in manager and api: raise by the measured delta only.

## Review Guidance

Addressed to the reviewer: the strongest available Claude model (Fable 5.2, else Opus 5.5). Codex implemented this WP, so the review is cross-vendor. Verify what is likely in normal use, data loss and security:
- **Directive 6:** no step leaves the agent to infer state, rebuild a rule from prose, or pick a next step the bus could return; refusals carry exact `next_step` commands (never on `ok`, which the envelope forbids; 2026-12-21); the skill text adds no rule the bus already enforces.
- Authority order (membership, then authority; a stale acknowledgement only warns, D97) for each subject, in `Handle` **and** `Replay`; anything in another project is `not_found`.
- The deadline cap per kind for sessions, from the constants. The operator may exceed it, but never declare in the past.
- No bearer, credential id or session id in the record, the view, or `last_change.actor` for operator writes.
- The caps are code constants only (agent-bus#252); no policy or governance file changed.
- `spell_start` at declare follows fold 1.
- Refs are stored as given and never parsed.
- The two seams match this prompt. The placeholders are exactly the five named and unreachable until their WP.
- Lean rule: plausible or rare findings go into notes (a README limitation line via WP06, or a follow-up issue), not into code, unless they could lose data or weaken security.

## Rules that apply to every work package in this mission

- **Ordering (C-008), checked before the first edit:** implementation starts only after PR #243 (commitments, part 1) and mission A are both on `main`, **and** `feat/waits` has merged `main`. If either is missing from `feat/waits`, stop and tell the orchestrator; do not start. Every `file:line` reference in this prompt was surveyed on `feat/commitments` at 20b91b0 (research.md header). Line numbers **will** have moved: re-locate each cited function by name in the then-current code before editing, and if a cited function no longer exists or behaves differently from what this prompt says, stop and report rather than guess.
- **Read first:** `kitty-specs/declared-waits-01MACX25/spec.md`, `plan.md` (Implementation Concern Map, Test budget, WP guidance, Post-plan review), `research.md` (the **"Post-plan review folds" 1-7 at the end override** any earlier decision they contradict: per-wait `spell_start`, summed renewal budget, last-hold rule for deliveries with `work.read.waits` as an array, release clears waits, `commitment_view.waits` `omitempty`, both seams declared in WP01; fold 5 is withdrawn by the #252 ruling below), `data-model.md`, `contracts/surfaces.md` and `quickstart.md`. Kent's 2026-12-20 rulings on agent-bus#114 stand over the background research (C-001). If code and a contract disagree, stop and report; do not silently pick one.
- **Terminology and caps (agent-bus#252; Kent's ruling relayed by the lead, 2026-12-21):** the wait caps (86400 s, 259200 s for an operator wait) and the renewal limit (1) are **admin** settings. They are **not** policy members: they are named Go constants in `internal/manager/waits.go`, commented as admin settings pending the agent-bus#252 admin config file, which this mission does not build. Add no policy member, CLI command or flag, MCP tool or skill text that sets them. FR-010 still holds: the caps are enforced with these code defaults. Post-plan fold 5 (`wait_renewals` as `*int`) no longer applies. Say "operator" only for waits on a human decision (`awaited.kind: operator`), the decision ref, extension past the limits, and pause/resume.
- **Directive 6, deterministic detection, AI interpretation (Kent, 2026-12-21, relayed by the lead; kg-automation FELIX-CONSTITUTION Directive 6):** the bus decides everything checkable mechanically, in Go: deadlines, caps, the renewal budget, exact ref matching, holds and the last-hold rule, expiry, release, eligibility, and the next step after a refusal. An agent calls a command and interprets the result. Every wait refusal carries the exact `next_step` command where one exists, for example the operator's `wait renew` after `renewal_limit`. A successful result carries none (the envelope requires `next_step` null on `ok`; withdrawn 2026-12-21); its `wait_view` holds the id and ref. Skill text never restates a rule the bus enforces. A one-line step needs no new machinery (plan, "Directive 6 split").
- **Start now; #257 lands later (lead, 2026-12-21):** emit `acknowledgement_stale` on wait ops through the existing warning helper, the one mission A's D99 reads use. When #257 lands, merging main gives wait ops its `command` field with no rework. Do not wait for #257 and do not pre-build its type.
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed.
- **One lane, one chain.** WP01 -> WP02 -> WP03 -> WP04 -> WP05 -> WP06 run in order in a single lane; each builds on the previous one's merged code. Every WP touches the shared contract files, so none can run in parallel.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Sandbox and hand-in (Codex implements, 2026-12-21 to 2026-12-26):** you run sandboxed. Do **not** commit, stage, stash, rebase, push or run any Spec Kitty command (no safe-commit, mark-status or move-task); the orchestrator does all of those. Leave your changes in the lane worktree and end with a **hand-in note** that lists: every changed file (from `git status --porcelain`), each sanctioned or out-of-map edit with its reason, each seam's live entry point, every size-cap change with its measured delta, the validation commands you ran with their results, any evidence this prompt asks you to record, and any check the sandbox blocked (for example socket tests or `strace`), so the orchestrator runs it. The orchestrator writes the commit message from your note.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets and authority (NFR-003):** nothing you add may put a bearer, credential or credential id into a wait record, a view, a result, an alert or a log. Operator actions record the literal `"operator"` in `declared_by`, `end.by` and the record's `last_change.actor` (reuse part 1's `asOperator` helper in `internal/manager/commitments.go`). Every session op checks project membership, then authority, in that order. A stale project acknowledgement never refuses: success carries the D99 `acknowledgement_stale` warning (D97; lead ruling 2026-12-21), and every keyed op's `Replay` hook re-runs the same checks before returning the saved result. A wait, subject or awaited record of another project is `not_found`, never `forbidden`.
- **Waits never act on work (C-002), refs are opaque (C-003), no polling (C-004):** waits only hold, resume, record and alert. They never assign, reassign, cancel or transition an obligation, delivery, seat or session. `awaited.ref`, event refs, decision refs and reasons are stored as given (up to 512 bytes) and compared byte for byte for equality only: no prefix, case-folding, trimming or parsing. Nothing calls GitHub or any outside system; outside events arrive only through `event.report`.
- **One writer (P3):** manager alone writes `manager/waits`. Messaging reaches waits only through `messaging.Waits` (declared in WP01) and manager reaches deliveries only through `manager.Requests` (declared in WP01). The commitment record is still written only by part 1's writers; the hold is derived (R-01).
- **Contract discipline (P2, NFR-001) - contracts first:**
  - For each new or changed surface, write its schema, its refusal codes and its **owning black-box vector before the implementation**, and land them in the same change set as the code. Validator check 7 (`internal/contracttest/validate/coverage.go`) needs an owning vector step for every operation/result pair a response schema lists: list a code only if the op can return it, and drop it rather than add an artificial step.
  - The freeze row for this mission is written **D-W** in every prompt: the next free D-number in `docs/design/slice-1-contracts/freeze.md` at the moment `feat/waits` takes `main` (C-008). **D-W is D108**, allocated by the lead on 2026-12-21. The lead now allocates freeze numbers; D105-D107 and D109-D110 belong to other missions, so never take the "next free" number. If a second row is needed, ask the lead. When `feat/waits` merges `main`, keep D108 **at the end of the table**, even if a higher number is already there. If the freeze-row gate objects to the order, stop and tell the orchestrator (who tells the lead); never renumber (lead, 2026-12-21). WP01 creates the row under that number; every WP appends its schema and vector files and a dated clause ("2026-12-2x, declared-waits WPnn: ...") to it, then regenerates the pins with `go test ./internal/contracttest/gates -run '^TestFreezeRows' -update-freeze-rows`.
  - `internal/contracttest/gates/testdata/frozen-vector-ids.txt` is edited **by hand**: add each new vector ID (`frozen_ids_test.go` fails until it is listed). Index each new vectors file in `docs/design/slice-1-contracts/contract-tests.md` like the existing ones, with the risk sentence, the result codes and the requirement ids.
  - Edit JSON in place: no reserialization churn; unchanged lines stay byte-identical. Use only catalogued result codes (`docs/design/slice-1-contracts/catalogue.json`).
  - Before relying on a new vectors file, check the harness loads and runs it: `go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus` then `go run ./cmd/contract-test run --logical-time --cli "$W/agent-bus-cc" --only <id> docs/design/slice-1-contracts`. If it does not load, stop and report.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds per-component ceilings of non-test `.go` lines. If your change takes a component past its cap, raise that one cap **by exactly the measured delta**, with a one-line reason comment naming this WP (follow the existing `commitments WP05: measured +316 (+316 over prior cap) for ...` style), **in the same change set** as the growth. Lower nothing that did not shrink. The `contract` budget (`internal/contract`, `internal/core` and the embedded contracts package) is **exact**: set it to the measured value whenever you touch `internal/core` or a contract file it embeds. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`. Survey values at 20b91b0 (re-measure after the merge with `main`): contract 1390 exact, manager 1795/1795, messaging 3671/3671, api 2144/2144, cli 8035 cap, governance 1407 cap, roster 359 cap, status 1737 cap, storage 3424 cap. Manager, messaging and api have no headroom.
- **Lean posture (NFR-004):** one owning check per behaviour, at one layer. The owning checks are black-box vectors (plan, Test budget); Go tests only where no vector reaches (the agent-instruction parse minimum). This mission adds **no new top-level Go `Test` function**; extend existing tables. Every test or vector step names the risk it guards. A rare internal fault gets a clear catalogue refusal or one known-limitation line, unless it threatens data or security (C-006). No speculative machinery: no MCP tools for waits (R-08), no new alert rule (R-05), no `manager/episodes`, no program floors on caps, no CI watcher (plan, "Not in this mission").
- **Integration check:** every new function, interface and seam must be called from a live entry point: an op returned by `Ops()`, the sweeper's rule sources, a hook or setter wired in `internal/api/wire.go`, or a CLI row. Name the entry point for each new seam in your hand-in note. Code reachable only from tests is a review rejection. The one sanctioned exception is WP01's seam placeholders (WP01 T004), each filled by the WP it names.
- **Validation before handing in:**
  - `gofmt -l .` is empty;
  - `go build ./... && go vet ./...` and `go test -count=1 ./...` (socket tests run in this environment);
  - `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...`;
  - `go test -count=1 -tags contractclock ./...` for packages with clock-tagged tests you touched;
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and `docs/design/slice-4-contracts`, `docs/design/slice-4a-contracts`, `docs/design/slice-5-contracts` when you touched them);
  - **whenever a store shape, a frozen shape or a vector changes**, the all-ci vector gate, which mirrors CI (`.github/workflows/ci.yml`, the slice-1 vectorgate step near `:144`). `vectorgate` takes exactly one contracts directory, so run it once per directory:

    ```bash
    W=$(mktemp -d)
    go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus
    mkdir "$W/format2-src"
    git archive "$(sed -n 's/^  FORMAT2_PIN: //p' .github/workflows/ci.yml)" | tar -x -C "$W/format2-src"
    (cd "$W/format2-src" && go build -o "$W/agent-bus-format2" ./cmd/agent-bus)
    for dir in docs/design/slice-1-contracts docs/design/slice-4a-contracts docs/design/slice-5-contracts; do
      go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus-cc" \
        --secondary-bin "$W/agent-bus-format2" --select all-ci --require-zero-gaps "$dir" || break
    done
    ```

    Every run must report `product failures (0)` and `harness gaps (0)`. Remove `$W` afterwards. Bound every wait or poll you add to a script; stop any process you started by its PID.
- **Out-of-map edits:** stay inside `owned_files` plus the "Sanctioned shared edits" listed in this prompt. Anything else needs a one-line rationale in the hand-in note.

## Delivery posture (quoted verbatim; you write tests in this WP, so it applies to you)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Progress & Status

Progress and status live in the status event log (`status.events.jsonl`), never in this file. The orchestrator records them, commits your changes and runs every Spec Kitty command.

Implementation command (the orchestrator runs it):

```bash
spec-kitty agent action implement WP01 --mission declared-waits-01MACX25 --agent codex --profile implementer-ivan
```
