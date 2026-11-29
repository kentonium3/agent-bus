---
work_package_id: WP02
title: 'Slice-4 move: headless launch package'
dependencies: []
requirement_refs:
- FR-001
- FR-002
- SC-002
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 6e69b89f77f47557e485115d85898ad2f7930f3b
created_at: '2026-11-28T21:44:24.739366+00:00'
subtasks:
- T008
- T009
- T010
- T011
- T012
- T013
history:
- at: '2026-11-28T20:43:01Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: architect-alphonso
authoritative_surface: docs/design/
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- docs/design/slice-4-contracts/**
- docs/design/slice-1-contracts/vectors/seat.json
- docs/design/slice-1-contracts/vectors/seat-ready.json
- docs/design/slice-1-contracts/vectors/store-seat.json
- docs/design/slice-1-contracts/vectors/handover.json
- docs/design/slice-1-contracts/vectors/fixtures/seated.json
- docs/design/slice-1-contracts/schemas/http/seat.configure.request.schema.json
- docs/design/slice-1-contracts/schemas/http/seat.configure.response.schema.json
- docs/design/slice-1-contracts/schemas/http/seat.pause.request.schema.json
- docs/design/slice-1-contracts/schemas/http/seat.pause.response.schema.json
- docs/design/slice-1-contracts/schemas/http/seat.report.request.schema.json
- docs/design/slice-1-contracts/schemas/http/seat.report.response.schema.json
- docs/design/slice-1-contracts/schemas/http/seat.start.request.schema.json
- docs/design/slice-1-contracts/schemas/http/seat.start.response.schema.json
- docs/design/slice-1-contracts/schemas/http/seat.status.request.schema.json
- docs/design/slice-1-contracts/schemas/http/seat.status.response.schema.json
- docs/design/slice-1-contracts/schemas/http/wake.handover_claim.request.schema.json
- docs/design/slice-1-contracts/schemas/http/wake.handover_claim.response.schema.json
- docs/design/slice-1-contracts/schemas/http/wake.handover_confirm.request.schema.json
- docs/design/slice-1-contracts/schemas/http/wake.handover_confirm.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/seat.configure.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/seat.pause.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/seat.report.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/seat.start.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/seat.status.response.schema.json
- docs/design/slice-1-contracts/fragments/WP02-*
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Slice-4 move: headless launch package

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Move the headless-launch surface (seats, the external handover facet, `agent-bus start`, `launch-child`,
the terminal backend) out of `docs/design/slice-1-contracts/` into a new, self-contained, deferred package
`docs/design/slice-4-contracts/` in the same layout, holding exactly 41 vectors plus the `seated` fixture.
Record every slice-1 text removal as fragments for WP14 to splice; edit no slice-1 prose file yourself.

## Context

- **Why.** Owner decision K-01 moved headless launch out of slice 1. Slice 1 must not reference any
  slice-4 operation or command (spec invariant; the SC-006 scope gate, written by WP14, greps the slice-1
  package for `seat.*` and `wake.handover_*` operations and for `agent-bus start` and `launch-child`).
  Slice 4 must keep its work intact.
- **Wave 1**, in parallel with WP01 (shared groundwork), WP11 (runner load/validate) and WP12 (matcher).
  WP03 to WP10 depend on WP01 and WP02; WP14 depends on everyone.
- **Fork F1 (copied).** The slice-4 package is validated in CI as deferred: warnings, never a failure
  (`contract-test validate --deferred docs/design/slice-4-contracts`, CI step owned by WP11).
- **Plan change 7, "Slice-4 snapshot" (copied).** WP02 copies the bootstrap `common`, `envelope` and
  `vector` schemas, the `catalogue.json`, and the fixtures that `seated` extends into
  `slice-4-contracts/`, so the package is self-contained. Slice-1 shared `$defs` that only slice 4 uses
  (`seat_view`, `launch_proof`, `backend`, and so on) are left in place in slice 1. Pruning them is not
  in scope. The seat and handover **store** schemas stay in slice 1 as the named seam (FR-001).
- **A1 (copied, as narrowed by A14).** Handover is split. The effect key (hex SHA-256 of the RFC 8785
  form of `["handover", <delivery id>]`), the rule that external effects for a delivery carry it, and the
  `message.reconcile` consumption rows stay in slice 1 and are re-homed into Messages by WP07's own
  Messages fragment. Only the `wake.handover_*` operations, the handover facet states and the handover
  rows of the reconcile table move to slice 4. Because WP07 re-homes the retained text, WP02's slice-1
  fragment **removes the Handover section whole**. (R2-8's "stub section Effect key and reconciliation"
  is superseded by A14: no stub is written, since WP02 cannot edit `surfaces.md`.)
- **A2 (copied).** The slice-4 package is closed under its dependencies: every fixture in the moved
  vectors' chains (`root`, `project`, `team`, `team_cli`, `seated`) and every schema those vectors and
  fixtures name, transitively through `$ref`, is copied as a snapshot, with research R1 applied to the
  copied `abs_path`. WP14's gate checks directly that the moved vector ids are exactly the 41 and that
  none is left in slice 1.
- **A3 (copied, ownership changed by A14).** The index rows of `join-launch-wrong-principal`, `st-c2`
  and `st-i` leave slice 1's `contract-tests.md`. Under A14 their removal is done by the owners of the
  sections that list them (WP06 for the join section, WP10 for the persisted-record section), not by
  WP02.
- **A14 (copied; wins over the WP table, the shared-file rule, A1, A3 and R2-8 where they differ).**
  One owner per file for the whole mission. WP02 owns only `docs/design/slice-4-contracts/**`, the
  slice-1 files that move whole (`seat.json`, `seat-ready.json`, `store-seat.json`, `handover.json`,
  `fixtures/seated.json`, and the 14 HTTP and 5 CLI seat and handover schemas), which it deletes from
  slice 1, and its own `fragments/WP02-*`. Files that keep some vectors belong to their wave-2 owner, who
  removes or rewrites the moved vectors there: `cli-start.json` (16 moved, 5 rewritten) is WP03's;
  `store.json` (`st-c2` and `st-i` removed, `st-c1` rewritten) is WP10's; `work.json`
  (`work-reconcile-destination`) is WP08's; `join.json` (`join-launch-wrong-principal` removed) is
  WP06's. **WP02 copies those vectors into the slice-4 package from the base tree and never edits these
  files.** The WP table's older "in wave 1 only, `store.json` ... `work.json` ... `join.json`" ownership
  and the `st-c1` / `work-reconcile-destination` rewrites are therefore NOT WP02's work.
- **A14 fragments (copied).** A change to a WP14-owned file (`surfaces.md`, `contract-tests.md`,
  `README.md` of slice 1) is written as a fragment, `docs/design/slice-1-contracts/fragments/WPnn-<topic>.md`.
  WP14 splices every fragment, applies change requests, records them in `freeze.md`, then deletes
  `fragments/`. Fragments never go under `kitty-specs/`.
- **Plan change 6, known-red handoff (copied).** WP02 moves seat schemas that `cli-start.json` still
  references and WP01 removes `on_launch` and `fake_terminal*` from the slice-1 vector schema, so after
  wave 1 `vectors/cli-start.json` fails validation until WP03 lands. WP02's freeze fragment lists it.
- No A15 narrow-check fix is assigned to WP02.

### Verified facts (base tree, checked while writing this prompt)

- Moved-whole suites: `seat.json` 7 (`seat-configure`, `seat-decisions`, `seat-workspace-approval`,
  `seat-overlap`, `seat-late-dispatch`, `seat-report-guards`, `seat-stale-launch-ack`, setup `team`);
  `seat-ready.json` 9 (`sr-unchanged`, `sr-negative-wake`, `sr-stale-wake`, `sr-hold-epoch`,
  `sr-case-g`, `sr-release-uncertain`, `sr-launch-taken`, `sr-remove-busy-seat`, `sr-claim-paused`,
  setup `seated`); `store-seat.json` 1 (`st-h`, setup `seated`); `handover.json` 5 (`ho-case-f`,
  `ho-guards`, `ho-uncertain`, `ho-retry-same-key`, `ho-reconcile-scope`, setup `team`).
- `cli-start.json` (setup `team_cli`) has 21 vectors. The 16 that move: `start-happy`,
  `start-launch-boundary`, `start-launch-account-required`, `start-overlap`, `start-attempt`,
  `start-attempt-paused`, `start-paused`, `start-no-multiplexer`, `start-provider-logged-out`,
  `start-workspace-unusable`, `start-probe-denied`, `start-workspace-unset`, `start-unknown-seat`,
  `start-consent-pending`, `start-hint-held`, `start-attempt-competing`. The 5 that stay (WP03 rewrites):
  `start-wake-hint`, `start-attach-restart`, `start-attach-restart-expired`, `start-channel-unconfirmed`,
  `start-ack-out-of-band`.
- `store.json` (setup `team`): `st-c2` and `st-i` move. `join.json` (setup `project`):
  `join-launch-wrong-principal` moves. Total 7 + 9 + 1 + 5 + 16 + 2 + 1 = **41**.
- HTTP schema `$id`s are `urn:agent-bus:contract:op.<operation>.<request|response>:1` (for example
  `urn:agent-bus:contract:op.seat.start.request:1`); CLI ones are
  `urn:agent-bus:contract:cli.<operation>.response:1`.
- No retained slice-1 schema `$ref`s a moved schema (only the 19 moved files contain the moved `$id`s).
  The moved schemas' own closure adds only `common`, `envelope` and `events/alert`.
- The schema closure of the 41 vectors plus the five fixtures (explicit `schema`/`request_schema` names,
  store family schemas implied by `store` steps, `local.wake-config` implied by `fake_provider_assert`,
  plus `vector.schema.json`, transitively through `$ref`) is **68** schemas: 15 of the moved ones
  (the 14 HTTP plus `cli.seat.start.response`) and **53** shared ones. Adding the 4 CLI seat schemas no
  vector names gives **72** schemas in slice 4. Slice 1 drops from 144 schemas to 125.
- Retained slice-1 vectors that reference moved schemas: every vector of `cli-start.json`;
  `store.json` `st-c1` (`op.wake.handover_claim.*`), `st-c2` (`op.seat.configure.*`, `op.seat.start.*`),
  `st-i` (`op.wake.handover_claim.*`, `op.wake.handover_confirm.*`); `join.json`
  `join-launch-wrong-principal` (`op.seat.configure.*`, `op.seat.start.*`). `work.json` references no
  moved schema and calls no moved route.
- Base `common.schema.json` `abs_path` is `{"type": "string", "pattern": "^/.{0,4095}$"}`.

## Owned files

Edit only these files. A change anywhere else goes as a change request in your `fragments/WP02-freeze.md`.

- Create: everything under `docs/design/slice-4-contracts/`.
- Move (git mv slice 1 to slice 4, so they are deleted from slice 1): `vectors/seat.json`,
  `vectors/seat-ready.json`, `vectors/store-seat.json`, `vectors/handover.json`,
  `vectors/fixtures/seated.json`, the 14 HTTP schemas
  `schemas/http/seat.{configure,start,report,pause,status}.{request,response}.schema.json` and
  `schemas/http/wake.handover_{claim,confirm}.{request,response}.schema.json`, and the 5 CLI schemas
  `schemas/cli/seat.{configure,start,report,pause,status}.response.schema.json`.
- Create in slice 1: `fragments/WP02-surfaces-removals.md`, `fragments/WP02-contract-tests-removals.md`,
  `fragments/WP02-readme.md`, `fragments/WP02-freeze.md`.

Read but do not edit: slice-1 `surfaces.md`, `contract-tests.md`, `README.md`, `catalogue.json`,
`schemas/**` (other than the 19), `vectors/cli-start.json`, `vectors/store.json`, `vectors/join.json`,
`vectors/work.json`, `vectors/fixtures/{root,project,team,team_cli}.json`, `internal/schemacheck/**`,
and this mission's `kitty-specs/` files.

## Ids closed by this WP

WP02 owns no freeze id.

| Id | Status (closed/retired) | Disposition | Location to record |
|---|---|---|---|
| (none) | - | WP02 owns no row of the 61-id freeze list | - |

Requirements delivered:

- **FR-001** (whole): the 7 operations (14 HTTP, 5 CLI schemas), the 41 vectors, the `seated` fixture,
  the surfaces sections Seats, Handover (slice-4 half) and Terminal backend, the `agent-bus start` and
  `launch-child` text, the README launch prerequisites and their `contract-tests.md` sections, moved to
  `docs/design/slice-4-contracts/` in the same layout.
- **FR-002** (move half): the slice-4 copies of the 19 partially moved vectors exist, so the wave-2 owners
  (WP03, WP06, WP10) can remove them from slice 1 and rewrite the 9 kept vectors. WP02 rewrites none of
  the 9.

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by hand.
- Implementation command:
  `spec-kitty agent action implement WP02 --agent codex --mission slice-1-contracts-01M8HWBH`
- "Base tree" below means the files as they are at your lane's start commit (before any of your edits).
  Read them with `git show HEAD:<path>` if you have already changed the working copy.

### Subtask T008: Create the slice-4 package skeleton, marked deferred

**Purpose.** Give slice 4 the same layout as slice 1 so the Go runner (WP11) loads it unchanged.

**Steps.**
1. Create `docs/design/slice-4-contracts/` with `README.md`, `surfaces.md`, `contract-tests.md`,
   `catalogue.json`, `schemas/` (subdirectories `http/`, `cli/`, `store/`, `local/`, `events/`,
   `inputs/` as the closure needs), `vectors/` and `vectors/fixtures/`.
2. Every prose file opens with a status line that says the package is **deferred** (fork F1): it is
   slice 4's headless-launch contract, parked at the slice-1 freeze, validated in CI with
   `contract-test validate --deferred` (errors are printed as warnings and never fail the build), and
   not implemented in slice 1.
3. Keep every schema `$id` exactly as in slice 1 (`urn:agent-bus:contract:...:1`). Each package is
   validated with its own local registry, so equal `$id`s in two packages do not collide.
4. Do not add a `freeze.md` or `fragments/` to slice 4; slice 4 has no freeze table in this mission.

**Files.** `docs/design/slice-4-contracts/**` (new).

**Validation.** `ls docs/design/slice-4-contracts docs/design/slice-4-contracts/vectors/fixtures` shows
the layout; the deferred status line is present in all three prose files (`grep -n -i deferred`).

### Subtask T009: Move the whole files from slice 1 to slice 4

**Purpose.** Files that are entirely slice 4 leave slice 1 with their history.

**Steps.**
1. `git mv` each of these from `docs/design/slice-1-contracts/` to the same relative path under
   `docs/design/slice-4-contracts/`:
   - `vectors/seat.json` (7), `vectors/seat-ready.json` (9), `vectors/store-seat.json` (1),
     `vectors/handover.json` (5), `vectors/fixtures/seated.json`;
   - `schemas/http/seat.configure.request.schema.json`, `...seat.configure.response...`, and likewise
     `seat.start`, `seat.report`, `seat.pause`, `seat.status` (10 files);
   - `schemas/http/wake.handover_claim.{request,response}.schema.json` and
     `schemas/http/wake.handover_confirm.{request,response}.schema.json` (4 files);
   - `schemas/cli/seat.{configure,start,report,pause,status}.response.schema.json` (5 files).
2. Do not change their content (no `$id` change, no edit). The 4 CLI seat schemas that no moved vector
   names still move: they are slice-4 surface.
3. Do not move, copy-delete or edit any `schemas/store/*` file: `membership-seats`,
   `messaging-deliveries` and the rest stay in slice 1 as the named seam (they are copied, not moved,
   in T011).
4. Do not touch the slice-1 `common.schema.json` `$defs` `seat_view`, `launch_proof`, `backend`,
   `handover` (plan change 7; WP01 owns that file).

**Files.** The 24 slice-1 paths in `owned_files` (5 vector files, 19 schemas).

**Validation.**
- `git status --short` shows 24 renames into `docs/design/slice-4-contracts/`.
- `grep -rlE 'contract:(op\.seat\.|op\.wake\.handover_|cli\.seat\.)' docs/design/slice-1-contracts/schemas`
  prints nothing.
- `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes (slice-1 schemas still compile; it
  only parses vector files, so `cli-start.json`'s now-dangling schema names do not fail it).

### Subtask T010: Copy the partially moved vectors into slice-4 suite files

**Purpose.** Slice 4 gets the 19 launch vectors that live in files other WPs own, without touching
those files (A14).

**Steps.**
1. Read each source from the base tree. Do **not** edit the slice-1 source files.
2. `docs/design/slice-4-contracts/vectors/cli-start.json`: same top-level members as the source
   (`schema_version` 1, `suite` `cli-start`, `surface` `cli`, `setup` `team_cli`; the title may stay
   "agent-bus start, the terminal backend and the per-conversation wake channel" or drop "and the
   per-conversation wake channel"). `vectors`: the 16 listed under "Verified facts", in their source
   order, each copied byte-for-byte as a JSON value (no member changes). Leave out the 5 attach vectors.
3. `docs/design/slice-4-contracts/vectors/store.json`: `suite` `store`, `surface` `store`, `setup`
   `team`, title "Persisted-record vectors moved with headless launch (server stopped before every store
   assertion)"; `vectors`: `st-c2`, `st-i`, unchanged.
4. `docs/design/slice-4-contracts/vectors/join.json`: `suite` `join`, `surface` `http`, `setup`
   `project`, title "Launch-bound join"; `vectors`: `join-launch-wrong-principal`, unchanged.
5. Write the files with a JSON tool that preserves member order and value types (for example a short
   script that decodes the source, filters `vectors` by id and re-encodes with 2-space indent, as the
   package files use). Keep the trailing newline.
6. Confirm the moved set: the union of ids over all slice-4 suite files is exactly the 41, with no
   duplicate. The A14 removals from slice 1 belong to WP03 (`cli-start.json`), WP10 (`store.json`) and
   WP06 (`join.json`); list them in your Known-red (T013).

**Files.** `docs/design/slice-4-contracts/vectors/{cli-start,store,join}.json` (new).

**Validation.** A count script prints 41 ids, set-equal to the list in "Verified facts"; `git diff
--stat HEAD -- docs/design/slice-1-contracts/vectors/{cli-start,store,join,work}.json` is empty.

### Subtask T011: Snapshot the shared schemas, fixtures and catalogue (A2, plan change 7)

**Purpose.** Make slice 4 self-contained: every `$ref` and every named schema resolves inside it, and
later slice-1 changes (WP01 removes `on_launch`, `fake_terminal*`, `write_cli_state.launch_account`, three
catalogue codes, and so on) do not reach it.

**Steps.**
1. Copy from the base tree (pre-WP01 content; never from another lane) into the same relative paths:
   `catalogue.json`; `schemas/vector.schema.json`, `schemas/common.schema.json`,
   `schemas/envelope.schema.json`; fixtures `vectors/fixtures/{root,project,team,team_cli}.json`
   (`seated` arrived in T009).
2. Compute the schema closure with a throwaway script (outside the repo): seeds are every
   `urn:agent-bus:contract:...` string in the slice-4 vectors and fixtures, the store family schema
   `urn:agent-bus:contract:store.<bucket>.<family>:1` of every `store` and `store_write` step,
   `urn:agent-bus:contract:local.wake-config:1` (implied by `fake_provider_assert`),
   `urn:agent-bus:contract:local.attempt:1` if any `read_attempt` appears (none does in the base tree),
   `urn:agent-bus:contract:vector:1`, and the 19 moved schemas; then follow every `$ref`'s non-fragment
   part transitively. Expect 72 schemas (53 shared copied + 19 moved). The shared set includes
   `events/alert`, `inputs/governance-export`, `local/wake-config`, `store/{membership-seats,
   messaging-deliveries,status-observations,storage-retry_keys}`, `http/health.ready.response`, and the
   `op.governance.*`, `op.identity.{issue,register}.*`, `op.message.{ack,delivery,read,reconcile,send}.*`,
   `op.observation.report.*`, `op.project.{configure,roster}.*`, `op.session.{join,status}.*` and
   `op.work.{assign,begin,finish,read}.*` pairs, and `cli.{controller.configure,
   governance.acknowledge,identity.issue,install.configure}.response`. If your computed set differs from
   72, trust the computation and record the actual number in the slice-4 README Layout.
3. Copy each shared schema unchanged, except research R1 in the copied `common.schema.json`:
   `"abs_path": {"type": "string", "maxLength": 4096, "pattern": "^/[^\\r\\n\u2028\u2029]*$"}`
   (in the JSON file `\u2028` and `\u2029` are JSON escapes, so the decoded pattern holds the literal
   characters; `\\r` and `\\n` are regex escapes). This is valid in ECMA-262 and in Go RE2.
4. Copy only the closure: no schema outside it goes into slice 4 (snapshot, not a mirror).
5. Copy `catalogue.json` whole, including `lease_not_held`, `operator_stopped` and `channel_not_ready`,
   which the slice-4 vectors assert and slice 1 drops.

**Files.** `docs/design/slice-4-contracts/{catalogue.json,schemas/**,vectors/fixtures/*.json}`.

**Validation.** The throwaway check (see Acceptance criteria) reports every `$ref`, every named schema
and every fixture `setup`/`extends` resolving inside slice 4, and the abs_path pattern compiles with Go
`regexp` (a `go run` of a 5-line program in the OS temp dir, or the runner if WP11 has merged).

### Subtask T012: Slice-4 prose: surfaces.md, contract-tests.md, README.md

**Purpose.** A slice-4 author finds the seat, handover, `start` and `launch-child` contracts intact.

**Steps.**
1. **`surfaces.md`** (title "Slice-4 surfaces: headless launch (deferred)"), copying text verbatim from
   the base-tree slice-1 `surfaces.md` and fixing only intra-package links:
   - `## Contents`.
   - `## Seats`: the whole base section (from "A seat has a `state`" to the line before `## Observations`).
   - `## Handover`: the facet states and the effect-key sentence, `wake.handover_claim`,
     `wake.handover_confirm`, and from the `message.reconcile` table **only the two `handover` rows**
     (`handover, done` and `handover, safe_to_retry`) with the evidence paragraph that follows. Add one
     sentence: the effect key and the `message.reconcile` consumption rules remain slice 1's (its Messages
     section).
   - `## Terminal backend`: the whole base section.
   - `## CLI: agent-bus start and launch-child`: the five CLI table rows (`seat configure`, `start`,
     `seat report`, `seat pause`, `seat status`) under the same table header, and the base text from the
     paragraph beginning "**`agent-bus start`.** **The credential boundary**" through the paragraph
     beginning "`agent-bus start --attempt A` after a lost reply" (the dispatch fence included).
   - `## Launch rules carried from slice 1 (snapshot)`: verbatim copies of the slice-1 passages the
     launch path needs and that slice-1 owners will remove: the 7 Transport route rows (`seat.*`,
     `wake.handover_*`) with the table header, the Transport "Launch proof" bullet, the Retry keys
     `seat.start` text (the `launcher` key scope row and the in-progress bullet), the Join flow
     `launch_id` step 1 and step 5 "Launch authority", and the base section "The wake channel:
     agent-bus attach" (the launch form `--launch-id L --conversation C`). Mark it as a snapshot at the
     move.
   - Replace links that pointed at sections not in slice 4 with `../slice-1-contracts/surfaces.md#<anchor>`.
2. **`contract-tests.md`** (title "Slice-4 contract tests (deferred)"): an intro naming the Go runner
   (`go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`) and **no** script
   path outside this repository. Then the base sections, rows verbatim: "Seats: configure, start, report,
   pause, status"; "A seat-launched worker: readiness, hold epochs and case G"; "External handover
   facet: claim, confirm, lease end and reconciliation"; "agent-bus start and the terminal backend"
   (the 16 moved `start-*` rows only, `File vectors/cli-start.json`); "Persisted seat vectors" (`st-h`);
   a section for `vectors/store.json` with the `st-c2` and `st-i` rows; a section for
   `vectors/join.json` with the `join-launch-wrong-principal` row; and "Fixtures" with all five rows
   (`root`, `project`, `team`, `team_cli`, `seated`). Every one of the 41 ids appears in exactly one row
   of a table whose first column header is `Vector` (the index check, A7).
3. **`README.md`** (title "Slice-4 contract package (deferred)"): status and deferred line; Contents;
   `## Layout` as a table in the slice-1 style with this package's real counts (schemas, 7 operations,
   suites `seat`, `seat-ready`, `store-seat`, `handover`, `cli-start`, `store`, `join`, 41 vectors,
   5 fixtures); `## Launch host prerequisites` copied verbatim from the base `### Launch host
   prerequisites (WP18 FR-02)`; `## Harness and matching rules`: one paragraph saying they are the slice-1
   README's rules as at the move commit, plus the launch-only Harness actions rows copied verbatim
   (`fake_terminal`, `fake_terminal_release`, `fake_terminal_assert`, `fake_provider`,
   `fake_provider_assert`, `attach_restart`, `on_launch`, `write_cli_state`, `provider_handover`,
   `provider_assert`), because slice 1 drops or changes them; `## Offline validation` naming only the Go
   runner with `--deferred`. Do not copy the slice-1 "Offline validation" command: it names a tooling
   path outside this repository.

**Files.** `docs/design/slice-4-contracts/{surfaces.md,contract-tests.md,README.md}`.

**Validation.** Every relative link target in the three files exists (`grep -o '](\([^)#]*\)' ...`);
the 41-id index check in the throwaway script passes; hygiene passes on the three files.

### Subtask T013: Slice-1 fragments

**Purpose.** Hand WP14 the exact slice-1 text removals, and record known-red files and change requests.

**Fragment format (A14, applies to all four files).** One fragment file may hold several entries,
separated by a line `---`. Each entry starts with header lines: `Target: <file>`, then
`Section: "<exact heading text without #>"` or `Row: <CLI command>`, then `Mode: replace |
add-after "<heading>" | remove`, then `Builds on: <earlier fragment>` if any. The body is the complete
new text (`replace`, `add-after`) or, for `remove` of part of a section, `From:` and `Through:` lines
quoting the exact first and last lines of the removed span. **No body in a slice-1 fragment may contain
`agent-bus start`, `launch-child`, a `seat.<operation>` name or `wake.handover_`** (SC-006 would hit it
after the splice); describe removals by their quoted anchor lines only in `From:`/`Through:`, which WP14
deletes, not inserts.

**Steps.**
1. `fragments/WP02-surfaces-removals.md`, `Target: docs/design/slice-1-contracts/surfaces.md`:
   - `Section: "Seats"`, `Mode: remove`.
   - `Section: "Handover"`, `Mode: remove` (whole; the retained effect-key and reconciliation
     paragraphs are re-homed by WP07's Messages fragment, A1 as narrowed by A14).
   - `Section: "Terminal backend"`, `Mode: remove`.
   - Five entries `Row: agent-bus seat configure`, `Row: agent-bus start`, `Row: agent-bus seat report`,
     `Row: agent-bus seat pause`, `Row: agent-bus seat status`, each `Mode: remove`.
   - `Section: "CLI"`, `Mode: remove`, `From:` the line beginning "**`agent-bus start`.** **The
     credential boundary**", `Through:` the last line of the paragraph beginning "`agent-bus start
     --attempt A` after a lost reply" (the line ending "its own record says.").
   - `Section: "Not in slice 1"`, `Mode: replace`: the base paragraph minus the clause "`seat.start`
     with `mode: resume`;", plus one sentence: headless launch (seats, the external handover facet, the
     launching command and the terminal backend) is specified in the deferred slice-4 package,
     [`../slice-4-contracts/`](../slice-4-contracts/README.md).
   - Do not write a Contents entry; WP14 rebuilds the final Contents lists.
2. `fragments/WP02-contract-tests-removals.md`, `Target: docs/design/slice-1-contracts/contract-tests.md`:
   `remove` sections "Seats: configure, start, report, pause, status", "A seat-launched worker:
   readiness, hold epochs and case G", "External handover facet: claim, confirm, lease end and
   reconciliation", "Persisted seat vectors"; and `Section: "Fixtures"`, `Mode: remove`, `From:`/`Through:`
   the `seated` row. Do **not** touch "agent-bus start, the terminal backend and the per-conversation
   wake channel": WP03's fragment replaces it wholly. Do not touch the `st-c2`, `st-i` or
   `join-launch-wrong-principal` rows (WP10 and WP06).
3. `fragments/WP02-readme.md`, `Target: docs/design/slice-1-contracts/README.md`:
   `Section: "Layout"`, `Mode: replace`: the base Layout table with the `surfaces.md` row no longer
   naming the terminal backend, "35 server operations" changed to 28, "Five setups" changed to four, and
   a new last row `| ../slice-4-contracts/ | The deferred headless-launch package (seats, handover,
   terminal backend), moved out of slice 1 |`; state in the fragment header note that WP14 recomputes
   the catalogue, suite and vector counts. And `Section: "Launch host prerequisites (WP18 FR-02)"`,
   `Mode: remove`.
4. `fragments/WP02-freeze.md` with `## Rows` (the table header `| Id | Status | Disposition | Location |`
   and no rows: WP02 owns no id), `## Known-red`, `## Change requests`, exactly as below.

Known-red (one bullet each, owner named):
- `vectors/cli-start.json` (WP03): all 21 vectors name moved schemas (`cli.seat.start.response`,
  `op.seat.*`); the 16 copied vectors are still present until WP03 removes them.
- `vectors/store.json` (WP10): `st-c1` names `op.wake.handover_claim.*`; `st-c2` and `st-i` name moved
  schemas until WP10 removes them.
- `vectors/join.json` (WP06): `join-launch-wrong-principal` names `op.seat.configure.*` and
  `op.seat.start.*` until WP06 removes it.
- `contract-tests.md` index: rows for the moved vectors remain until WP14 splices WP02's, WP03's, WP06's
  and WP10's fragments.
- `work.json`: not known-red from the move (it names no moved schema and calls no moved route).

Change requests (unforeseen slice-1 references outside WP02's sections; WP14 applies or forwards):
- `CR-WP02-1 | target: surfaces.md "Transport" (owner WP09) | change: remove the 7 route-table rows of
  the moved operations and the "Launch proof" bullet | reason: FR-001`
- `CR-WP02-2 | target: surfaces.md "Retry keys" (owner WP09) | change: remove the launcher key scope,
  the in-progress reservation bullet and its Seats link, the seat-report refusal exception and the
  start replay member | reason: FR-001`
- `CR-WP02-3 | target: surfaces.md "The request pipeline" (owner WP09) | change: replace the seat-report
  example of the missing-member rule with a slice-1 operation | reason: FR-001`
- `CR-WP02-4 | target: surfaces.md "CLI" paragraph listing operations with no CLI command (owner WP05)
  | change: drop the two handover operations from that sentence | reason: FR-001`
- `CR-WP02-5 | target: surfaces.md "Join flow" (owner WP06) | change: remove the launch-redemption
  rules, the mint-time launch-authority step and the Seats link, consistent with FR-018 | reason: FR-001`
- `CR-WP02-6 | target: surfaces.md "Stored records" (owner WP10) | change: reword the seat-report
  content-hash example without the operation name; keep the seat store seam text | reason: FR-001`
- `CR-WP02-7 | target: README.md "What a test runs against", "Vector files", "Harness actions" (owner
  WP01) | change: drop the launched-conversation and seated-fixture text and the launch-only actions not
  already removed | reason: FR-001`
- If WP03's rewrite is known to leave launch text in "The wake channel: agent-bus attach", add a CR to
  WP03; otherwise omit.

Write the CR change paragraphs in the same discipline: no scope-gate strings in the change text.

**Files.** `docs/design/slice-1-contracts/fragments/WP02-{surfaces-removals,contract-tests-removals,readme,freeze}.md`.

**Validation.** Fragment target check (each command prints at least one line):
```text
S=docs/design/slice-1-contracts
grep -nF '## Seats' $S/surfaces.md
grep -nF '## Handover' $S/surfaces.md
grep -nF '## Terminal backend' $S/surfaces.md
grep -nF '## Not in slice 1' $S/surfaces.md
grep -nF '## CLI' $S/surfaces.md
grep -nF '| `agent-bus seat configure` |' $S/surfaces.md
grep -nF '| `agent-bus start` |' $S/surfaces.md
grep -nF '| `agent-bus seat report` |' $S/surfaces.md
grep -nF '| `agent-bus seat pause` |' $S/surfaces.md
grep -nF '| `agent-bus seat status` |' $S/surfaces.md
grep -nF '**`agent-bus start`.** **The credential boundary**' $S/surfaces.md
grep -nF 'its own record says.' $S/surfaces.md
grep -nF '## Seats: configure, start, report, pause, status' $S/contract-tests.md
grep -nF '## A seat-launched worker: readiness, hold epochs and case G' $S/contract-tests.md
grep -nF '## External handover facet: claim, confirm, lease end and reconciliation' $S/contract-tests.md
grep -nF '## Persisted seat vectors' $S/contract-tests.md
grep -nF '| `seated` | `team` |' $S/contract-tests.md
grep -nF '## Layout' $S/README.md
grep -nF '### Launch host prerequisites (WP18 FR-02)' $S/README.md
```
- Scope-string check of inserted text:
  `grep -nE 'agent-bus start|launch-child|seat\.(configure|start|report|pause|status)|wake\.handover_' docs/design/slice-1-contracts/fragments/WP02-*.md`
  may match only `Row:`, `From:`, `Through:` and CR target lines, never replacement body text.

## Acceptance criteria

- [ ] `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes (slice-1 schemas compile after the
      move; no retained slice-1 schema `$ref`s a moved one).
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (the operator may supply a private pattern list
      with `--patterns <file>`; never print or copy that file's contents).
- [ ] Throwaway slice-4 check, written OUTSIDE the repository (OS temp dir; Python stdlib run with
      `python3 -I`, or Go), run on `docs/design/slice-4-contracts`, reports zero problems for: every
      `*.json` parses; schema `$id`s unique; every `$ref` target resolves to a local `$id` and its
      fragment JSON pointer resolves; every `urn:agent-bus:contract:...` string in vectors and fixtures
      resolves; every store family schema implied by a `store`/`store_write` step exists; every suite
      `setup`, vector `setup` and fixture `extends` names a slice-4 fixture; the union of vector ids is
      exactly the 41 (count 41, no duplicate); every vector id appears in exactly one `Vector`-headed
      table row of slice-4 `contract-tests.md`. Delete the script afterwards; never commit it.
- [ ] If WP11 is already merged when you finish:
      `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`
      exits 0 and reports 41 vectors (warnings allowed; list them in your report, not in a file).
- [ ] None of the 41 ids remains in a WP02-owned slice-1 file (those files are gone); the 19 schemas and
      `fixtures/seated.json` are absent from slice 1.
- [ ] `git diff --stat HEAD -- docs/design/slice-1-contracts/surfaces.md docs/design/slice-1-contracts/contract-tests.md docs/design/slice-1-contracts/README.md docs/design/slice-1-contracts/vectors/cli-start.json docs/design/slice-1-contracts/vectors/store.json docs/design/slice-1-contracts/vectors/join.json docs/design/slice-1-contracts/vectors/work.json`
      is empty.
- [ ] Every `grep -nF` fragment target check in T013 prints at least one line, and the scope-string check
      matches no inserted body text.
- [ ] Slice-4 `common.schema.json` `abs_path` has `maxLength` 4096 and the R1 pattern, and it compiles
      with Go `regexp`.

## Definition of Done

- All six subtasks done; completion evidence is
  `spec-kitty agent tasks mark-status <Txxx> --status done` for each of T008 to T013.
- Acceptance criteria all checked; the four fragment files exist; `git status` shows changes only under
  `owned_files`.
- Commit on the lane branch with a message that names FR-001 and FR-002 and ends with the attribution line
  your harness requires.

## Risks

- **Parallel WP01.** WP01 changes slice-1 `common`, `envelope`, `vector`, `catalogue.json` and the four
  fixtures in another lane. Copy from your own lane's base tree only; the snapshot is intentionally the
  pre-WP01 state (plus R1).
- **Closure miscount.** The plan says "roughly 47 shared" schemas; the base tree gives 53 (72 in total).
  Trust the computation and record the real number in the slice-4 Layout.
- **Implicit schema names.** `store` steps name their family schema only through `bucket`/`family`, and
  `fake_provider_assert` implies `local.wake-config`. A closure built only from `urn:` strings misses
  them.
- **Sub-section removal.** The `agent-bus start` text has no heading of its own inside "CLI", and WP05
  also writes a CLI fragment. The `From:`/`Through:` anchors are the contract with WP14; quote them
  exactly. If WP05 replaces the CLI section wholly, WP14 must apply WP02's removal to WP05's text, so
  name WP05's fragment in a `Builds on:` note only if you know it exists; otherwise WP14 orders them.
- **Scope-gate strings in fragments.** A replacement body that names a moved operation or command makes
  SC-006 fail after the splice. Keep such names only in removal anchors and CR targets.
- **Hygiene.** The base slice-1 README "Offline validation" section and `contract-tests.md` intro name a
  tooling path outside this repository; do not carry either into slice 4.
- **Dangling links.** Slice-1 links to `#seats` and `#terminal-backend` remain in sections other WPs own
  (Retry keys, Join flow, CLI); CR-WP02-2, CR-WP02-5 and the CLI removal cover them.
- **Ambiguities found while writing this prompt.** R2-8's stub section and the WP table's wave-1
  ownership of `store.json`/`work.json`/`join.json` are superseded by A14 (followed here). The plan
  leaves the Transport, Retry keys, request-pipeline and Stored-records launch references unassigned;
  they are raised as CR-WP02-1 to CR-WP02-6.

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14 for a wave-1 WP that cannot use the runner):

1. `go vet ./...` and `go test ./...` pass.
2. In place of whole-package `contract-test validate` on slice 1: `go test ./internal/schemacheck/...`
   passes, and the throwaway slice-4 check reports zero problems (and `validate --deferred` on slice 4
   if WP11 has merged). Whole-package slice-1 checks are WP14 gates.
3. The WP touched only its owned files and its own `fragments/WP02-*`; the slice-1 prose files and the
   four partially moved suite files are byte-identical to the base.
4. WP02 owns no freeze id; its fragment's Rows table is empty, and Known-red and Change requests are
   complete as listed in T013.
5. Hygiene passes on the changed files.

Also check: the 41 ids, set-equal; 19 moved schemas with unchanged content; the R1 `abs_path` only in the
slice-4 copy; no slice-1 fragment body naming a slice-4 operation or command; slice-4 prose naming no
tooling path outside this repository.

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
