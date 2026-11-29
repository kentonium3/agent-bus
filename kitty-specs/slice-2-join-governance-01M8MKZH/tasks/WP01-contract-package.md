---
work_package_id: WP01
title: Slice-2 contract package, whole, with the gate-pinned Go
dependencies:
- WP11
requirement_refs:
- FR-001
- FR-017
- FR-018
- FR-019
- FR-020
- FR-021b
- C-001
- C-008
- C-009
- SC-001
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: 0ebabac327e88ae6926d94f04cd6ed32943d447b
created_at: '2026-11-29T23:07:15.413700+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
- T008
- T009
- T010
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- internal/contracttest/gates/frozen_fields_test.go
- internal/membership/shapes.go
execution_mode: code_change
owned_files:
- docs/design/slice-1-contracts/README.md
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/schemas/http/**
- docs/design/slice-1-contracts/schemas/cli/**
- docs/design/slice-1-contracts/schemas/store/**
- docs/design/slice-1-contracts/schemas/inputs/**
- docs/design/slice-1-contracts/vectors/**
- docs/design/state-machines.md
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/frozen_fields_test.go
- internal/contracttest/gates/testdata/pre-slice-2/**
- internal/contracttest/gates/testdata/frozen-fields/**
- internal/contracttest/run/registry_test.go
- internal/contracttest/validate/validate_test.go
- internal/schemacheck/check_test.go
- internal/contract/catalogue.json
- internal/contract/codes.go
- internal/contract/codes_test.go
- internal/contract/intent.go
- internal/storage/keylayout/keylayout.go
- internal/storage/keylayout/keylayout_test.go
- internal/storage/families_test.go
- internal/governance/shapes.go
- internal/governance/shapes_test.go
- internal/identity/shapes.go
- internal/identity/shapes_test.go
- internal/membership/shapes.go
- internal/membership/rules_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Slice-2 contract package, whole, with the gate-pinned Go

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Land every slice-2 contract change at once in `docs/design/slice-1-contracts` (schemas, catalogue, surfaces text, new vector suites, supersessions, recorded expectation changes, index and frozen-id rows, the migration fixture) together with the Go that the contract gates pin (key layouts, decoder shapes, count tests, the runner's pending snapshot, a new field-level frozen-assertion gate), so `go test ./...` and offline validate pass after this WP alone (R1-1). Nothing in this WP implements behaviour; new vectors are pending until later WPs implement them.

## Context

Slice 2 completes join and governance on `main` 8df45d9f (the merged migration seam, 216 vectors, 212 in CI, 37 codes, 28 routes, 28 store families). Contracts come first (charter P2, FR-001): WP02 to WP10 build against what this WP freezes. WP11 (dependency) has already added the `load_store_fixture` harness action to `schemas/vector.schema.json` and the runner, so `validate` accepts vectors that use it. This WP does not edit `vector.schema.json`.

Design inputs to read before starting (all under the mission directory
`kitty-specs/slice-2-join-governance-01M8MKZH/`): `plan.md` ("Engineering Alignment" 1-17, "Contract changes" D1-D18, "Post-plan review disposition", "WP criteria (folded findings)", "Size budget"), `spec.md` (FR-001, FR-017 to FR-020, FR-021b, C-001, C-008, C-009, SC-001), `data-model.md`, `contracts/slice-2-surfaces.md`, `research.md` R1 to R3.

Binding decisions and folded criteria (each is a checkable acceptance point):

1. **R1-1 (atomic gates).** This WP owns the runner's pending snapshot `internal/contracttest/run/registry_test.go`, the store key layouts `internal/storage/keylayout/keylayout.go`, and the decoder shapes the shape gates check (join and acknowledge request shapes, the membership family shapes, governance export and policy shapes, the identity lockout shape, the storage-meta example). `go test ./...` and offline validate pass with WP01 alone. The managed vector run is NOT a WP01 gate.
2. **R1-2 / D7.** The reworded `wake_not_observed` text (names `project.roster`) lands in the catalogue and its embedded copy, the envelope warning-text `const` (`envelope.schema.json:179`), the catalogue text in `surfaces.md`, 29 literals in 27 frozen vectors and 3 literals in `vectors/fixtures/team.json`: 32 in all, under unchanged ids.
3. **R1-6 / D9.** `governance-policies.schema.json` accepts the v1 or v2 embedded export; a new vector pins a digest computed independently from the slice-1 canonical form, so an unchanged v1 policy keeps its digest.
4. **R1-7 / R1-9 / N2-3 / D16.** Lockout key is a bounded, server-observed peer key, the same across fresh connections, never the bearer hash; `busy` joins the code enum of the 26 authenticated HTTP response schemas that lack it; `Retry-After` equals `retry_after_seconds`; a coverage check proves every authenticated route has `busy`. Renew replays with the pending new bearer and the original key and body, for both bearer kinds.
5. **R1-10 / D15.** Mappings are keyed by authenticated base, project and workspace reference, never by the self-declared machine label. The frozen team join fixtures gain the workspace reference under unchanged ids; the `freeze.md` row says machine labels are self-declared and never the binding. Vectors cover reuse, a different reference, a second base with the same label, the omitted reference, and an upgraded store.
6. **R1-3 / N2-5.** A fixture store written by the pinned slice-1 binary (build 860db905) with its SHA-256 and recorded generation recipe; `store-migrate.json` loads it with `load_store_fixture`, runs `controller migrate`, strict-reopens, and reads the same pending delivery and open obligation by id.
7. **R1-17 / D2.** `gov-republish-key-reuse` commits export A under key K, then sends B under K (`retry_key_reused`, revision and notification count unchanged), then B under a fresh key; the refusal-leaves-key-free check moves to an `approval_stale` step.
8. **R1-18 / FR-017.** A new additive vector: a question to `role:operator` returns the human handoff although a verified live session holds a role named `operator`; approver `operator`, original `/to/<index>`, zero new deliveries to either recipient, never `role_vacant`. `msg-operator-handoff` and `join-bad-params` stay as frozen.
9. **R1-19 / FR-021b.** A format-2 control vector (one unknown member, otherwise valid) refused at reopen beside `st-corrupt`; `st-newer-format-3` runs both server start and `controller migrate`, with source, journal and prior backup unchanged.
10. **N2-1.** The field-level frozen-assertion gate (T008).
11. **N2-2 / D4.** `acknowledgement_required` (refused, exit 2, HTTP 409, owner `membership`) in the catalogue, the shared envelope code enum, the 10 gated-write response schemas, and a real CLI write vector expecting it with exit 2. The CLI's own code list (`internal/cli/client.go:113`) is WP02's.
12. **N2-4 / D17.** The roster waiting-agent entry gains a selection handle; `session.offer`'s request takes it; the offer vector is built only from the lead's own `project.roster` read.
13. **N2-6 / D6.** `session.status` carries the readiness member for the caller's own session only (a status-only item definition; `session_view` unchanged); peer readiness stays roster-only behind the `roster` grant; a two-session vector pins that peers carry no readiness member.
14. **C-001, C-008.** Every change is recorded with its reason in this mission's own `freeze.md` section "Phase-5 contract changes (slice-2)". Appends (own vectors, index rows, frozen ids, catalogue entries, own README row, own freeze section) need no announcement. In-place edits of existing shared text are announced (T001) and small.
15. **C-009.** In `docs/design/state-machines.md` edit only the join-intent machine. No edit to `docs/design/contract-standard.md` or `target-design.md`.
16. **Size.** The contract component stays at or under 1,100 non-test lines (1,087 now). Stop and report before passing it.

Folded plan IDs for reference: D1 `gov-republish`; D2 `gov-republish-key-reuse`; D3 `st-newer-format-3`; D4 `acknowledgement_required`; D5 intent states and scope; D6 readiness (21 ids); D7 `wake_not_observed` (27 ids plus `team.json`); D8 three new families; D9 export v2; D10 storage-meta 2; D11 agent-bus#12 items 1-6; D12 route table 28 to 36; D13 `controller.migrate` (seam, unchanged); D14 counts; D15 workspace ref; D16 `busy`; D17 roster selection; D18 `load_store_fixture` (WP11, README row here).

## Owned files

See the frontmatter `owned_files` (copy kept verbatim there). Notes:

- `internal/contracttest/gates/frozen_fields_test.go`, `internal/contracttest/gates/testdata/pre-slice-2/**` and `internal/membership/shapes.go` are new files.
- `docs/design/slice-1-contracts/schemas/vector.schema.json` is NOT owned (WP11). The runner sources under `internal/contracttest/run/` other than `registry_test.go` are WP11's.
- `docs/design/state-machines.md`: the join-intent section only (the "Join flow" section and its summary-table row if the states list needs it). Slice 5 edits the SESSION and DELIVERY machines.
- **Sanctioned out-of-map edit** (plan.md "Move-only shape edits", open question 3), one-line reason: "move the gate-checked decoder shapes so WP01 owns them (R1-1)". It touches `internal/membership/join.go` (`joinShape`, line ~15), `internal/membership/acknowledge.go` (`acknowledgeShape`, line ~12) and `internal/membership/rules.go` (`membershipFamilies()`, line ~90, with its helper closures) only to delete the moved declarations. WP06 owns those files afterwards and must not re-declare the moved names. Nothing else in them is touched.

Anything this WP needs that is not listed above: STOP and ask the orchestrator.

## Branch Strategy

Planning base `feat/slice-2-join-governance`; final merge target `feat/slice-2-join-governance`. Execution worktrees are allocated per computed lane from `lanes.json`. Never move the mission branch by hand. Never rebase a lane: on "rebase before review", merge the mission branch into the lane (spec-kitty#7927).

Start with:

`spec-kitty agent action implement WP01 --agent codex --mission slice-2-join-governance-01M8MKZH`

## Subtask checkpoints (do in this order)

T001 (announcement, freeze skeleton) first; T002, T003, T004 together because the schemas, catalogue and counts must agree; T005 to T007 vectors and supersessions; T008 gate; T009 fixture and state machine; T010 Go. Run offline validate and `go test ./...` after each pair, not only at the end. Commits use `spec-kitty agent safe-commit` with each path as a separate argument; never `git add -A`.

### Subtask T001: Announcement and freeze record

**Purpose**: Make the in-place shared edits visible before they happen (C-008), and open the freeze section that records every change with its reason (C-001, FR-020).

**Steps**:
1. Checklist item, owner orchestrator: at WP01 start the orchestrator posts on the bus the exact file and id list of this WP's in-place edits: `schemas/common.schema.json`; `schemas/envelope.schema.json` (code enum and warning const); D4's 10 gated-write response schemas; D16's 26 HTTP response schemas (the list computed in T003); store schemas `membership-join_intents`, `membership-acknowledgements`, `governance-policies` and `storage-meta` (D5, D9, D10); `surfaces.md` wording for agent-bus#12 items 1 to 6 plus the Join, Sessions and storage-meta text; D6's 21 vector ids; D7's 27 vector ids and `vectors/fixtures/team.json`; D15's team join fixtures and the joins built on them; the `wake_not_observed` catalogue entry. Do not start the in-place edits until this item is ticked; record the post's message id in the WP's commit message.
2. In `docs/design/slice-1-contracts/freeze.md` append, after the seam's section "Phase-5 contract changes (migrate seam)" (line ~191), a new section titled exactly `## Phase-5 contract changes (slice-2)`. Use the same table or list layout the slice-1 sections use (read lines 121-190 first and copy their form; confirm at WP start).
3. Add one row per D-item D1 to D18 (D13 as "seam, unchanged"), each with its reason (copy the Reason column of plan.md "Contract changes"). D15's row must state that machine labels are self-declared and never the binding. D6, D7 and D15 rows list the affected ids (filled in by T007). D3's row names the format-2 control vector.
4. Add a short closing paragraph with the package counts after slice 2 (filled last, from the real count).
5. Add the folded review refs R1-1, R1-2, R1-6, R1-7, R1-9, R1-10, R1-17, R1-18, R1-19, N2-1 to N2-6 in prose as `R1-<k>` or `N2-<k>`; never a bare `#N`.
6. Cite GitHub issues only as `agent-bus#12`.

**Files**: `docs/design/slice-1-contracts/freeze.md`.

**Validation**: the existing freeze gate (`internal/contracttest/gates/freeze_test.go`) passes; section order is seam then slice-2; every D-item has a row; `go test ./internal/contracttest/gates` green.

### Subtask T002: New schemas

**Purpose**: Write the normative request and response schemas for the new surface.

**Steps**:
1. Read `contracts/slice-2-surfaces.md` and an existing pair of schemas (for example `schemas/http/session.join.request.schema.json` and its response, and `schemas/cli/`) to copy the id, `$schema`, closed-object and `schema_version` conventions exactly.
2. Create HTTP request and response schemas for the 8 new operations: `session.offer` (POST `/v1/session/offer`), `session.cancel` (POST `/v1/session/cancel`), `governance.inspect` (GET), `governance.status` (GET), `program.configure` (POST), `program.status` (GET), `identity.renew` (POST), `identity.list` (GET). Request bodies of keyed writes carry the retry-key conventions the existing keyed operations use. `identity.list` returns no hash (P11, NFR-004). Name files `schemas/http/<operation>.request.schema.json` and `<operation>.response.schema.json`.
3. Create the matching `schemas/cli/<operation>.response.schema.json` for the 8 new CLI commands (the CLI schema set also includes the existing `controller.migrate`; copy its form). The CLI code enum of every new schema already includes `busy`.
4. `session.offer` request: names the waiting intent by the roster selection handle (N2-4), never by a raw intent id the lead cannot read. Document in the schema description that the caller is the operator or a live lead session of the target project (R1-11).
5. Add three closed store schemas under `schemas/store/`: `governance-programs.schema.json` (program id; `projects`, `directives`, `digest`, `revision`), `governance-exceptions.schema.json` (key (scope, name); `scope` project, role or base; `rule`; `valid_until`), `identity-lockouts.schema.json` (key: the server-observed peer key; `failures`, `window_start`, `until`; no bearer or hash member). Each keeps record `schema_version` 1 and follows `data-model.md`.
6. Add `schemas/inputs/governance-export-v2.schema.json` (v2 export: additive `exceptions` and program directives; v1 file stays unchanged and accepted). Decide the v2 file naming from the existing `governance-export.schema.json` (confirm at WP start whether a version member discriminates inside one file or a second file is cleaner; either way v1 stays valid byte for byte).
7. In `common.schema.json` add the roster selection handle definition used by the roster waiting-agent entry and by `session.offer` (D17, N2-4), and a status-only readiness member definition for the caller's own session (D6, N2-6) reusing the existing `readiness_view` without altering `session_view`.
8. In `envelope.schema.json` add `acknowledgement_required` to the code enum (D4) and change the `wake_not_observed` warning-text `const` to the new catalogue text (D7).
9. Decide whether the workspace mapping needs its own family or is a `kind: workspace_mapping` approval (data-model.md: "WP01 decides, no new family unless needed"); prefer the approval kind (extend `governance-approvals.schema.json`'s kind enum) and say so in the D5/D15 freeze rows.
10. Add the roster response schema member (waiting-agent entry selection handle) in `schemas/http/project.roster.response.schema.json` and the CLI twin.
11. Add a typed roster exclusion reason for a candidate whose acknowledgement standing is not current (FR-008a, R1-13; `work.assign` returns it even with the wake-readiness override) to the roster exclusion-reason enum in `common.schema.json`, and record it in the D17 row of the freeze section. WP08 consumes it; confirm the exact word in the WP01 hand-back.

**Files**: `schemas/http/**`, `schemas/cli/**`, `schemas/store/**`, `schemas/inputs/**`, `schemas/common.schema.json`, `schemas/envelope.schema.json`.

**Validation**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` has no schema findings; `go test ./internal/schemacheck ./internal/contracttest/...` green once T004 counts land.

### Subtask T003: In-place enum and store widenings

**Purpose**: Widen the closed enums that existing records and responses already use, without bumping record versions (every existing family keeps `schema_version` 1; store format 2 fences old binaries).

**Steps**:
1. D4: add `acknowledgement_required` to the closed code enums of the 10 gated-write response schemas: `message.send`, `message.reply`, `work.assign`, `work.begin`, `work.finish`, in both `schemas/http` and `schemas/cli`. Do not edit the seam's text in `freeze.md`.
2. D16: compute the exact list of authenticated HTTP response schemas whose code enum lacks `busy` at 8df45d9f with a small script (read each `schemas/http/*.response.schema.json`, select authenticated operations from the Transport table in `surfaces.md`, test for `"busy"` in the code enum). Expect 26. Record the list (operation names) in the T001 announcement and in the D16 freeze row; add `busy` to each. The CLI schemas already have it.
3. D5: `membership-join_intents.schema.json` state enum gains `offered` and `choosing_workspace` (`cancelled` already exists); add the `offer` (by, project, role) and `workspace` (reference, mapping id) members as nullable; `membership-acknowledgements.schema.json` scope widens from const `project` to `project` or `program:<id>` with the disjoint-key pattern (R1-15), `state` stays `current` or `stale`. New join choice commands must fit CR-6's 400-character limit.
4. D5: `governance-approvals.schema.json` kind gains `workspace_mapping` (with the `approved_by` and `approved_at` members as the T002 decision requires).
5. D9: `governance-policies.schema.json` embedded export accepts either the v1 export (pre-slice-2 rows, kept byte for byte) or the v2 export; the `digest` description says it is the scoped digest over the canonical form and equals the slice-1 digest for an unchanged v1 policy.
6. D10: `storage-meta.schema.json` `format_version` const 1 to 2 (lines ~57-58); update the matching sentence in `surfaces.md` (line ~1303) and the format-1 older-binary wording as T006 needs.
7. `governance-policy_current`, `identity-credentials` (`renewed_at`) per `data-model.md`; keep each closed.
8. Add a validation test or script note proving the computed D16 list equals the set of schemas edited (a Go test under an owned `_test.go` is acceptable only in an owned file; if none fits, put the check in `frozen_fields_test.go` T008 as an extra test).

**Files**: the schemas named above under `docs/design/slice-1-contracts/schemas/`.

**Validation**: offline validate; `go test ./internal/schemacheck`; a coverage check (script or test) that every authenticated route's response schema has `busy`; the computed list recorded.

### Subtask T004: Catalogue and counts

**Purpose**: Make every count, pin and index row agree with the new surface.

**Steps**:
1. `internal/contract/catalogue.json`: add `acknowledgement_required` (status refused, exit 2, HTTP 409, owner `membership`, retry never, fixed message and next-step text; copy the form of `approval_stale`). Reword the `wake_not_observed` warning to name `project.roster`. There is one embedded catalogue; the docs copy `docs/design/slice-1-contracts/catalogue.json` must stay equal (confirm at WP start which file is embedded and which is mirrored, and keep both identical; the docs copy is within the package).
2. `internal/contract/codes.go`: add the code constant `CodeAcknowledgementRequired` in the existing style; `internal/contract/intent.go`: add the intent default for it if the defaults table lists catalogue codes (confirm at WP start); `internal/contract/codes_test.go`: update the count pins (37 to 38).
3. `internal/schemacheck/check_test.go:198`: change 37 to 38 (and the message text).
4. `README.md`: codes 37 to 38; server operations 28 to 36 (line ~39); families 28 to 31 (line ~45); suite and vector counts (line ~49) from the real count; add a harness-table row for `load_store_fixture` (arguments, effect; copy WP11's final wording); add the new fixture to the fixture list.
5. `internal/contracttest/validate/validate_test.go:377` and `:404`: the Transport route counts 28 to 36 and the `want` table gains the 8 new routes with their operation names and OK statuses (session.offer 200 or 201 per surfaces text; fix from the surfaces rows you write).
6. `surfaces.md`: add Transport rows for the 8 routes; add operation text for each new operation and each changed operation in `contracts/slice-2-surfaces.md` ("Changed operations" table); state that `Retry-After` equals `retry_after_seconds` (N2-3); that `session.status` shows readiness for the caller's own session only and peer readiness is roster-only behind the `roster` grant (N2-6); the narrower agent-bus#12 item 1 reading (a non-join command keeps the stored entry and returns `unauthenticated`); agent-bus#12 items 2 to 5 as written there; that `project.roster` is the one readiness authority; join intent states are intent-only; `acknowledgement_required` only from writes and gates; the join-intent states `offered` and `choosing_workspace`; the `instruction_changed` system message body; the storage-meta format 2 sentence. Edit existing wording in place only where it contradicts the new text and only on the announced list.
7. `contract-tests.md`: add index rows for every new vector and new suite, update rows for superseded ids (T006), and the line referencing `gov-publish-second` (~line 65).
8. Check `go test ./internal/contract ./internal/schemacheck ./internal/contracttest/validate` after each file.

**Files**: `internal/contract/catalogue.json`, `codes.go`, `codes_test.go`, `intent.go`, `internal/schemacheck/check_test.go`, `internal/contracttest/validate/validate_test.go`, package `README.md`, `surfaces.md`, `contract-tests.md`.

**Validation**: `go test ./internal/contract ./internal/schemacheck ./internal/contracttest/validate`; contract component line count (T010 stop rule).

### Subtask T005: New vector suites

**Purpose**: Give every new operation and code at least one vector (SC-001), shaped by the existing vector schema and the real harness actions.

**Steps**:
1. Read two existing suites for form (`vectors/join.json`, `vectors/identity.json`) and `vectors/fixtures/*` for the setup chain. Use placeholders only (`bus.example.test`, opaque workspace references; no machine paths, no secrets, no tailnet names).
2. `vectors/join-workspace.json`: workspace choice and mapping vectors (R1-10, D15): `choosing_workspace` result with workspace choices; map this clone approves a mapping bound to the authenticated base, project and reference; reuse of an approved reference; a different reference refused or choosing again; a second base with the same self-declared machine label does not match; the omitted reference never matches; an upgraded store (a mapping-less intent cannot mint); digest recheck at mint and rejoin (R1-12, intent keeps approvals and returns to `awaiting_acknowledgement`); choice commands under 400 characters.
3. `vectors/session-offer.json`: the lead reads its own `project.roster`, takes the selection handle for the waiting agent, runs `session offer`; the intent resolves to the one the roster displayed (N2-4); the offer from a non-lead refused; the operator offer; accept and decline paths; `session cancel` from `available`, `offered`, `choosing_workspace` (the `offered` to `cancelled` edge, T009). No step may use an intent id the lead could not have read.
4. `vectors/governance-republish.json`: `gov-republish`, `gov-republish-key-reuse` (D2 design, T006), republication marking acknowledgements stale and one `instruction_changed` system message per affected live session in the same transaction, the acknowledge flow, the v1/v2 export vectors with the independently computed v1 digest (R1-6), exceptions with `valid_until` taking effect without a publish (R1-14), `governance inspect` and `governance status`, the v2 export with `exceptions`.
5. `vectors/program.json`: `program configure`, `program status`, program-scope acknowledgement keyed `program:<id>` disjoint from `project` (R1-15), a missing program row reads `none`, program change marks stale.
6. `vectors/identity-lockout.json`: five authentication failures within 15 minutes using DIFFERENT invalid bearers across fresh connections lock the one peer key (not the bearer hash); a second peer is still admitted; every authenticated route answers `busy` during the lockout; the `Retry-After` header equals `retry_after_seconds`; expiry through an expired persisted counter written by `store_write` (confirm the action's args at WP start).
7. `vectors/identity-renew.json`: renew for a base credential and a session credential (target from authentication, grants and audience kept); a revoked bearer refused; hash uniqueness refusal; lost reply recovered by replaying with the pending new bearer and the original key and body, saved result returned, for both bearer kinds (R1-9); `identity list` with no hash.
8. The D6-L-10 operator-role vector (R1-18, FR-017): put it in `vectors/messaging.json` as an append (new id, additive; `msg-operator-handoff` untouched). Assert approver `operator`, original `/to/<index>`, zero new deliveries to either recipient, never `role_vacant`.
9. The agent-bus#12 item 1 vector: a non-join command with a stored entry keeps it and returns `unauthenticated` (rotation recovery); append to the suite where the rotation vectors live (`vectors/cli-recovery.json`, confirm at WP start).
10. A two-session readiness vector (N2-6): session A reads its own `session.status` and sees the readiness member; B's member is absent from A's view; roster shows peer readiness behind the `roster` grant.
11. A CLI write vector (N2-2): a gated `message send` through the real CLI with a stale acknowledgement expects code `acknowledgement_required` and exit 2, not `outcome_unknown`. Put it in `vectors/cli.json` as an append.
12. Every new vector sets `ci` explicitly as the suite convention does; new vectors that need unimplemented behaviour are still `ci: true` (WP10 turns the managed run green); the runner's pending snapshot in T006 covers only harness-pending vectors.
13. The three new store schemas each need a store-conformance step somewhere (st-style vector or a `store_write` and strict-reopen step); add `st-` vectors in `vectors/store.json` for programs, exceptions and lockouts.

**Files**: `vectors/join-workspace.json`, `session-offer.json`, `governance-republish.json`, `program.json`, `identity-lockout.json`, `identity-renew.json` (new), appends to `vectors/messaging.json`, `cli.json`, `cli-recovery.json`, `store.json`; `contract-tests.md` rows.

**Validation**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` clean (it checks step shapes, id uniqueness, transport coverage); every new code has a vector; count after = 216 - 3 + 3 + about 45.

### Subtask T006: Supersessions D1-D3

**Purpose**: Retire the three vectors whose behaviour slice 2 changes and replace each with a positive vector under a new id.

**Steps**:
1. D1: remove `gov-publish-second` (`vectors/governance.json:~678`); add `gov-republish` in `vectors/governance-republish.json` with the same intent turned positive (revision 2 accepted, notification count). `gov-publish-stale` and `gov-publish-forbidden` stay (they are refused earlier).
2. D2: remove `gov-publish-key-reuse`; add `gov-republish-key-reuse` as in plan D2: export A under key K; export B under K (`retry_key_reused`, revision and notification count unchanged); export B under a fresh key; the refusal-leaves-key-free check moves to an `approval_stale` step (R1-17).
3. D3: remove `st-newer-format` from `vectors/store-reopen.json`; add `st-newer-format-3` running BOTH server start and `controller migrate` against a format-3 store, asserting source, journal and prior backup unchanged (R1-19); add the format-2 unknown-member control vector beside `st-corrupt` (one unknown member, otherwise valid, refused at strict reopen). Keep `st-older-format` and `st-corrupt`.
4. Edit `internal/contracttest/gates/testdata/frozen-vector-ids.txt`: delete the three retired ids, insert the three replacements and the control id in sorted order (the file is strictly sorted, no duplicates, one id per line; `readFrozenIDs` enforces it). New unfrozen ids also go in this list if the gate demands every id be listed (`checkFrozenIDs` fails on "vector id not in frozen list", so add every new vector id).
5. Edit `internal/contracttest/run/registry_test.go`: in `want` (line ~74 area) replace `"st-newer-format": "store"` with the replacement ids and their pending reasons; add pending entries for any new vector that needs an unimplemented harness reason (`store` for store-family vectors; run the test to see actual reasons and do not invent them). Update `wantHistogram` and the total count `len(got) != 55` (line ~120) to the measured values; report the measured numbers in the commit message.
6. Update `contract-tests.md` rows (~line 65 for the governance row) and the freeze rows (D1 to D3) with reasons.
7. Do not touch `internal/storage/reopen_test.go:219` (WP03's) and do not change the seam's `cl-migrate-*` vectors (C-002).

**Files**: `vectors/governance.json`, `vectors/store-reopen.json`, `vectors/governance-republish.json`, `frozen-vector-ids.txt`, `registry_test.go`, `contract-tests.md`, `freeze.md`.

**Validation**: `go test ./internal/contracttest/gates ./internal/contracttest/run ./internal/contracttest/validate`; offline validate; no retired id remains anywhere (grep the package and `internal/`).

### Subtask T007: Recorded expectation changes under unchanged ids

**Purpose**: Change exactly the approved expectations in frozen vectors, keep their ids and step counts, and list them (FR-020).

**Steps**:
1. D6 readiness (21 ids): attach-wake-hint, attach-restart, attach-restart-expired, attach-channel-unconfirmed, attach-muted-replacement, attach-readiness-timing, attach-last-notified, rec-attach-rotation-lost, cli-root-read, lx-gone, lx-retired, lx-lead-reads-renew, lx-restart-floor, lx-restart-floor-live, ses-status, ses-remove, st-b, st-e, st-c1, st-g, st-request-expiry (ci:false). In each `session.status` ok expectation, add the readiness member with the value the own-session rule produces (derive it per vector from the surfaces text; where the value depends on harness state, use the existing matcher conventions and a binding rather than a literal; confirm at WP start by reading each vector's preceding attach steps).
2. D7 wording (29 literals in 27 vectors): replace the old `wake_not_observed` text with the new catalogue text exactly (cli-attach 8, cli-recovery 3, cli 2, join 8, messaging 4, roster 1, work 3). Produce the list with a script: grep for the old text in `vectors/*.json`, expect 29 hits over 27 ids; record the id list in the D7 freeze row. Also 3 literals in `vectors/fixtures/team.json`: 32 in all. Validation forces each literal to equal the catalogue text.
3. D15 workspace reference: in `vectors/fixtures/team.json` (and `team_cli.json` if its join steps are frozen team joins; confirm at WP start) add the workspace reference to the team join steps, and to each `vectors/join.json` (and CLI join) vector that starts from them. List the ids (script: every vector whose setup chain includes `team` and has a `session join` step) in the D15 freeze row.
4. D6 and D7 touch 41 distinct ids (7 in both). Cross-check the union count with the script and record it.
5. Change nothing else in these vectors: no step added, removed or reordered; no other field. T008 enforces this.
6. `msg-operator-handoff` and `join-bad-params` stay exactly as frozen.

**Files**: the vector files above and `vectors/fixtures/team.json`, `freeze.md` rows.

**Validation**: offline validate; T008's gate green against the pre-slice-2 copy; the id lists in `freeze.md` equal the lists the gate derives.

### Subtask T008: N2-1 field-level frozen-assertion gate

**Purpose**: Prove mechanically that only the approved fields changed in surviving frozen vectors and shared fixtures.

**Steps**:
1. Create `internal/contracttest/gates/testdata/pre-slice-2/**`: a verbatim copy of the 8df45d9f package's vectors and fixtures (`vectors/*.json`, `vectors/fixtures/*.json`), made BEFORE any T005 to T007 edit (use `git show 8df45d9f:<path>` or `git archive`; never move branches or stash). Record the source commit in a short `testdata/pre-slice-2/SOURCE` line.
2. Create `internal/contracttest/gates/frozen_fields_test.go` in the style of `frozen_ids_test.go` (read it first: `readFrozenIDs`, `checkFrozenIDs`, `checkRealTree`, `checkControl` with control trees under testdata). Provide a pure function `checkFrozenFields(root string) []string` returning sorted failure strings, and `TestFrozenFields` calling `checkRealTree`.
3. Behaviour: load both packages with `load.Load`; for every id present in the frozen list that survives (not retired), compare the old and new vector by id, step index and field (recursively over the JSON). Fail if: any id changed or vanished unexpectedly; the per-vector step count differs; or any field differs outside the allowed set.
4. Allowed differences, and only on the ids D6, D7 and D15 touch (hard-code the three id lists in the test; they are the lists from T007): (a) D6 ids: the added readiness member (and its bindings) inside a `session.status` ok expectation; (b) D7 ids: a string equal to the old warning text replaced by exactly the new text (exact substitution, nothing else in the string); (c) D15 ids: the added workspace reference member and its binding in a join step. Any other difference fails with `id`, step index and JSON path in the message.
5. For every id outside those lists, require byte-equal JSON after load (including fixtures `root.json`, `project.json`, `team_cli.json`; `team.json` only for D7 literals and D15 refs).
6. Control tests: add small control trees under `testdata/frozen-fields/` (a pass tree, a tree with an extra changed field, a tree with a lost step, a tree with a changed id) and use `checkControl` to assert the exact failure text, as the other gates do.
7. Include the D16 coverage check from T003 here only if no owned `_test.go` fits it better.
8. Keep the test fast (no managed run, no network).

**Files**: `internal/contracttest/gates/frozen_fields_test.go`, `internal/contracttest/gates/testdata/pre-slice-2/**`, `internal/contracttest/gates/testdata/frozen-fields/**` (control trees; an owned path of this WP).

**Validation**: `go test -count=1 ./internal/contracttest/gates`; temporarily altering an unrelated frozen field makes the gate fail (do not commit the alteration).

### Subtask T009: Migration fixture and join-intent machine

**Purpose**: Produce the format-1 store written by the real slice-1 binary and the vectors that migrate it; document the join-intent states.

**Steps**:
1. Build the pinned slice-1 binary (build 860db905) in a SCRATCH worktree (for example `git worktree add --detach /tmp-scratch/agent-bus-860db905 860db905` under the scratchpad directory); never move or check out branches in the main checkout, never stash. Build with `go build -o <scratch>/bin/agent-bus ./cmd/agent-bus`. Remove the scratch worktree when done.
2. Write the recipe first (a short `vectors/fixtures/store-slice1.README` or similar plain file beside the db; name it `store-slice1.recipe.md` only if the package's file-type gate accepts `.md` there; confirm at WP start): configure a root with the SAME placeholder hat and origin the vector's configured root uses (`vectors/fixtures/root.json`; root metadata must match the vector's configured placeholder hat/origin, IC-02 risk), run the server, create one pending delivery and one open obligation by the same steps a vector would use (a `message send` with `work assign`, no consumption), stop the server cleanly, copy `store.db`.
3. Store the file under `vectors/fixtures/` (for example `store-slice1.db`). Record its SHA-256 in the recipe and in the vector. The vector states the same SHA-256 (WP11's action refuses on mismatch).
4. Verify the fixture opens under the 860db905 binary (strict reopen) and that the pending delivery and open obligation read back by id there. Record the ids (they are deterministic only if the recipe pins them; otherwise record the actual ids and use them in the vector as literals).
5. `vectors/store-migrate.json` (new suite): steps use WP11's `load_store_fixture` with the fixture name and checksum, run `controller migrate` (offline, server stopped), strict-reopen, then read the pending delivery and the open obligation by id and assert they are unchanged. Add a second vector if the recipe needs a refusal case (confirm with the plan: "two vectors" is the seam's; slice 2 adds its own).
6. README harness-table row for `load_store_fixture` (T004 step 4; ensure no duplicate).
7. `docs/design/state-machines.md` join-intent section only: add the `offered` and `choosing_workspace` text where missing, the `cancelled` state, and the edge `offered --> cancelled : session cancel` (decision `offered_cancel`) beside the existing cancel edges at lines ~486-487; keep the summary-table row (line 64) consistent. The diagram already has `available --> offered` and `offered --> choosing_workspace`; add only what is missing. Do not touch SESSION, DELIVERY or any other section.
8. Check that the public-repo hygiene gate accepts the binary fixture (no tokens or real hostnames inside the db; the recipe uses placeholder origin and hat; grep the db bytes for `/home/`, `.ts.net` and 100.x addresses before committing).

**Files**: `vectors/fixtures/store-slice1.db` (name confirmed at WP start), its recipe file, `vectors/store-migrate.json`, `README.md`, `docs/design/state-machines.md`.

**Validation**: `sha256sum` equals the recorded value and the vector's value; offline validate; the fixture's presence does not break the `load` gate (confirm file-type handling in `internal/contracttest/load` at WP start; if a binary is refused STOP and ask the orchestrator).

### Subtask T010: Gate-pinned Go so `go test ./...` passes with WP01 alone

**Purpose**: Make the Go-side pins agree with the new package, exactly, so WP01 merges green (R1-1).

**Steps**:
1. `internal/storage/keylayout/keylayout.go`: add layouts to `layouts` for the three new families: `governance/programs` {PartString}, `governance/exceptions` {PartString, PartString} (scope, name), `identity/lockouts` {PartString} (peer key). `TestSchemaLayouts` in `keylayout_test.go` requires a layout per store schema and vice versa; add test cases for the new families (round trip, empty part refused, as for neighbours).
2. `internal/governance/shapes.go` (+`shapes_test.go`): `exportShape` accepts the v2 export (additive `exceptions`, program directives) beside v1; add the program and exception request/record shapes the gate needs only if `TestShapeConformance` maps their schema ids (`op.governance.plan.request:1`, `op.governance.publish.request:1`, `input.governance-export:1`, the family shapes via `Families()`); the policy family shape accepts the v1 or v2 embedded export (R1-6). Add shape entries for the new store schemas where the gate iterates `Families()`. Shapes only: no handler, no storage code. If a new family must be registered in `Families()` so the gate sees it, that registration lives in `governance/api.go` (WP05's file): STOP and ask the orchestrator rather than editing it; the shape gate may instead take the family shape from `shapes.go` directly (decide at WP start by reading the gate).
3. `internal/identity/shapes.go` (+`shapes_test.go`): add the lockout record shape (peer key, `failures`, `window_start`, `until`), the renew and list request shapes if the gate maps them; the credentials record gains `renewed_at` (nullable). Same rule: shapes only.
4. `internal/membership/shapes.go` (NEW, sanctioned out-of-map edit; reason: "move the gate-checked decoder shapes so WP01 owns them (R1-1)"). Step A, move-only: cut `joinShape` (`join.go:15`, with its `shape.Check` closure), `acknowledgeShape` (`acknowledge.go:12`) and `membershipFamilies()` with its helper closures (`rules.go:90`, including the `join_intents` and `acknowledgements` family shapes) into `shapes.go` UNCHANGED, together with any package-level helpers used only by them (`intentIDShape`, `pattern`, `strEnum`, `required`, `nullable`, `object`, `versioned` stay where other files use them; confirm by compiling). Commit this step alone with the one-line reason as the commit message body and show `go build ./... && go test ./internal/membership` green, so reviewers can diff it as a pure move. Step B, then update in `shapes.go`: join request gains the optional workspace reference member and the offer/choice members; the `join_intents` family state enum gains `offered` and `choosing_workspace`, and gains the `offer` and `workspace` members; the `acknowledgements` family scope becomes `project` or `program:<id>` (pattern `^(project|program:[a-z0-9][a-z0-9-]{0,63})$`, confirm the program id pattern from the schema you wrote); add the `session.offer`, `session.cancel` request shapes only if `rules_test.go` (the gate) maps them.
5. `internal/membership/rules_test.go` (`TestMembershipStoreShapes`, line ~88): update fixtures for the widened families.
6. `internal/storage/families_test.go`: the `storage.meta` example (line ~53) becomes `"format_version":2`; keep `hat` and `bus_origin` placeholders.
7. Then run: `go vet ./...`, `go test ./...`, `gofmt -l .`. The contract component: run `go test -count=1 -v -run TestSizeGate ./internal/buildgate` and read the `contract` line. It is 1,087 now and expected ~1,095 (code constant, intent default). If it would pass 1,100, STOP and report to the orchestrator.
8. Do not edit `internal/membership/join.go`, `acknowledge.go` or `rules.go` beyond deleting the moved declarations; do not edit `internal/storage/format.go` (WP03's), so storage meta format stays what WP03 sets; the families test example only changes the example string, and the real `CurrentFormat` check is WP03's (if `families_test.go` reads `CurrentFormat` and fails, STOP and ask).

**Files**: `internal/storage/keylayout/keylayout.go` and `_test.go`, `internal/governance/shapes.go` and `_test.go`, `internal/identity/shapes.go` and `_test.go`, `internal/membership/shapes.go` (new), `internal/membership/rules_test.go`, `internal/storage/families_test.go`; the out-of-map move in `join.go`, `acknowledge.go`, `rules.go`.

**Validation**: `go test ./...` green; `go vet ./...`; `gofmt -l .` empty; the TestSizeGate contract figure recorded.

## Acceptance commands

Run from the worktree root:

```
go vet ./...
go test ./...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go test -count=1 ./internal/contracttest/gates
go run ./cmd/hygiene
```

WP-specific:

- `go test -count=1 -run 'TestFrozenFields|TestFrozenIDs' ./internal/contracttest/gates`
- `go test -count=1 ./internal/contracttest/run ./internal/contracttest/validate ./internal/schemacheck ./internal/contract ./internal/storage/... ./internal/governance ./internal/identity ./internal/membership`
- `sha256sum docs/design/slice-1-contracts/vectors/fixtures/<fixture>.db` equals the value in the recipe and in `store-migrate.json`.
- The managed vector run (`go run ./internal/buildgate/vectorgate ...`) is NOT a WP01 gate: new vectors are pending until WP02 to WP09 implement them. Do not run it as acceptance and do not mark new vectors `ci: false` to make it green.
- `go run ./cmd/hygiene` before any push.

## Size budget

Component `contract` is measured by `TestSizeGate` (non-test `.go` lines): 1,087 now, expected about 1,095 after the code constant and intent default, gate 1,100 (5 lines of headroom). If a change would pass 1,100, stop and report to the orchestrator before passing it. The product total gate (30,000) and other components are unaffected by this WP (shape files in governance, identity and membership count toward those components: governance 588, identity 578, membership 1,845; expected additions here are small, under 60 lines combined; report the measured figures). `cli` is a shared budget: this WP adds no cli code; any cli growth needs the lead's answer first.

## Definition of Done

- All ten subtasks are marked done, each with `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced, not a checkbox): T001 to T010.
- T001's bus post exists (orchestrator ticked) before the in-place edits.
- `go vet ./...`, `go test ./...` and `gofmt -l .` are clean; offline validate is clean; the size gate shows contract <= 1,100.
- `freeze.md` has the slice-2 section with D1 to D18 rows, the id lists for D6, D7 and D15, and the after-slice-2 counts equal to the measured counts.
- `frozen-vector-ids.txt` is sorted, has no retired ids and lists every new vector id; the field-level gate is green and its controls fail as expected.
- `registry_test.go` pending snapshot and histogram match the measured run.
- Every new catalogue code and operation has at least one vector (SC-001); `acknowledgement_required` has a real CLI vector with exit 2.
- The state-machines.md diff touches only the join-intent section; no edit to `contract-standard.md`, `target-design.md`, `vector.schema.json` or the runner sources.
- The membership move commit is a pure move, the update a separate commit.
- Hygiene: only placeholders; `go run ./cmd/hygiene` clean.
- Commits use `spec-kitty agent safe-commit` (or the runbook's commit command) with each path as a separate argument.

## Risks

| Risk | Handling |
|---|---|
| In-place edits beyond the announced list | Post the exact list at start (T001); anything else: stop and ask. |
| Contract component past 1,100 | Measure after T004 and T010; stop and report before passing. |
| Field-level gate too lenient or too strict | Hard-coded id lists from T007 plus control trees; exact string substitution only. |
| The pre-slice-2 copy made after an edit | Make it first, from `git show 8df45d9f:<path>`, before T005 to T007. |
| Fixture root metadata mismatches the vector's configured root | Recipe uses the vector's placeholder hat and origin; verify with the pinned binary before recording the checksum. |
| Binary fixture refused by the load or hygiene gate | Check at WP start; stop and ask if the package forbids it. |
| The shape gate needs a family registered in a file another WP owns | Stop and ask; do not edit `api.go` files of other WPs. |
| New vectors fail the managed run | Expected until WP02 to WP09; not a WP01 gate. |
| Moving shapes breaks WP06's later edits | Pure-move commit, then update; tell WP06 via the lead which names moved. |
| Slice 5 appends to the same package | Append only your own rows and suites; integrate `main` once on the feature branch (C-008). |

## Reviewer Guidance

The Claude Sonnet per-WP reviewer checks:

1. Scope: only files in `owned_files` plus the declared out-of-map move in `join.go`, `acknowledge.go`, `rules.go`; no change to `vector.schema.json`, `contract-standard.md`, `target-design.md`, the runner sources, or SESSION and DELIVERY machines.
2. Atomicity (R1-1): `go test ./...`, `go vet ./...`, offline validate pass with only WP11 as a base; run them, do not trust the report. The managed vector run is not a gate.
3. Counts agree everywhere: codes 38, routes 36, families 31, vectors per measured; README, `validate_test.go`, `check_test.go`, `codes_test.go`, `registry_test.go`.
4. D16 list is exactly the computed one (26 at 8df45d9f); every authenticated route's response schema has `busy`; the surfaces text says `Retry-After` equals `retry_after_seconds`.
5. T007/T008: only approved field changes in the 41 D6/D7 ids and D15 ids; step counts unchanged; all 32 `wake_not_observed` literals equal the catalogue text and the envelope const; the gate's controls fail on tampering.
6. Supersessions: three retired ids gone everywhere; replacements match D1 to D3 and R1-17, R1-19.
7. New vectors: the offer vector uses only the lead's own roster read (N2-4); the lockout vectors use different bearers across fresh connections and a second admitted peer (R1-7, N2-3); renew covers both bearer kinds with the pending-bearer replay (R1-9); the readiness vector shows own-only (N2-6); the CLI write vector expects `acknowledgement_required` with exit 2 (N2-2); the D6-L-10 vector asserts no new deliveries and never `role_vacant`.
8. Fixture: SHA-256 matches the recipe and the vector; written by the 860db905 build in a scratch worktree; no branch moved, no stash; hygiene clean.
9. Membership shapes: the first commit is a pure move; names unchanged; the second updates them.
10. `freeze.md`: every D-item has a row with its reason; D15 says machine labels are self-declared and never the binding; review refs are written `R1-<k>` or `N2-<k>`, never a bare `#N`; issues cited as `agent-bus#12`.
11. The WP's tests need only the declared dependency WP11; no test depends on WP02 to WP10.
12. Contract size <= 1,100 and the measured figure reported.
