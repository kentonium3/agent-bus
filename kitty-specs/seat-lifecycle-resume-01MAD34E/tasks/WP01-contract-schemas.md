---
work_package_id: WP01
title: Schemas, catalogue, freeze row and prose (contract side of IC-01..IC-07)
dependencies: []
requirement_refs:
- FR-002
- FR-009
- FR-013
- C-001
- C-005
planning_base_branch: feat/seat-lifecycle-resume
merge_target_branch: feat/seat-lifecycle-resume
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-resume. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-resume unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-resume-01MAD34E
base_commit: 0326e8ba2aa1de24dd072e5cf1e10f242c1add78
created_at: '2026-12-21T21:18:26.292925+00:00'
subtasks: [T001, T002, T003, T004, T005]
phase: Phase 1 — Contracts first
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent: []
execution_mode: code_change
model: ''
owned_files: [docs/design/slice-1-contracts/schemas/**, docs/design/slice-1-contracts/catalogue.json, docs/design/slice-1-contracts/freeze.md, docs/design/slice-1-contracts/surfaces.md, docs/design/slice-1-contracts/contract-tests.md, docs/design/slice-4a-contracts/schemas/**, docs/design/slice-5-contracts/schemas/**, docs/design/state-machines.md, internal/contract/**, internal/contracttest/gates/testdata/**, internal/wake/tools.go, internal/wake/tools_test.go, internal/wake/testdata/tool-schema-bundles.json, docs/design/contract-standard.md]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 – Schemas, catalogue, freeze row and prose (contract side of IC-01..IC-07)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter (or any user-defined profile), and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

**Read this first if you are implementing this task!**

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete. Feedback items are your implementation TODO list.
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP01 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `` `<div>` ``, `` `<script>` ``
Use language identifiers in code blocks: ````go`,````bash`

---

## Delivery posture (quoted verbatim from postures/lean-delivery@1.md)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

The source posture has no digest line; this recorded line is copied verbatim from the style template:

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Done when:

- [ ] Every schema, catalogue entry, freeze row, prose rule and code mirror this mission changes (K-1, K-2, K-5..K-10, K-12, K-14, K-16) exists before its behaviour (charter P2, C-005).
- [ ] The away state, its since and held-until detail and the away note are representable on every read surface that shows a session or an alert (FR-002, FR-009).
- [ ] The `session_expired` and resume `not_member` next steps are specified as exact commands, with `session_retired` and `fresh_conversation` in the shared refusal data (FR-013, A-6).
- [ ] "Admin" names the two windows and "operator" names approval decisions in every new sentence (C-001); no new operation, refusal code or decision-record family is added (C-005).
- [ ] `go run ./cmd/contract-test validate` passes on slices 1, 4a and 5, and `go test ./internal/contracttest/gates/` passes with the D109 pin.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments A-1..A-6.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Precedence when artifacts disagree: the newest ruling wins (A-n, then research.md R-17, then R-16, then R-14, then the rest).
- Implementation uses Go 1.27.4 and the existing modules in `go.mod`. No new dependency or compatibility reader (P12, P15).
- **Rulings that touch this WP:**
  - A-1: no past-window resume and no approval path. Past 7 days the bus refuses `not_member` with the enrol command. Write no approval prose.
  - A-2: a resume from rule retirement needs the role slot and the conversation free; otherwise the same refusal.
  - A-3: SC-005 is per command. Forced cancel withdraws the named delivery; `session remove` ends the session and its claims stall as today.
  - A-4: an explicit `session join` on an away session rotates the credential and bumps incarnation. Only the ordinary-call return keeps it in place.
  - A-5: the format-5 migration records every format-4 `retired` session as `deliberate`.
  - A-6: `not_member` with `data.reason = "session_retired"`, `next_step.command` = `agent-bus enroll advance --conversation <C> --project <P> --role <R>`, and `data.fresh_conversation: true` when the old conversation is taken. Revoked base or stale epoch goes to credential recovery.
- **Directive 6 (Kent, 2026-12-21):** the bus decides away, the hold's end, resumability and the next step, and returns exact commands. Skill text carries no logic. Every prose rule you write describes what the bus returns, never what an agent should infer.
- **Mission C** (`seat-entry-point-01MACZKV`) consumes the documented resume seam ("resume within the window through `agent-bus session join --conversation <C>`; past it, enrol fresh"). Document it; do not edit `internal/membership/seat_join.go` or `internal/membership/seat_start.go`, which are mission C's.
- **Other owners:** WP02 owns every vector and the runner; WP03 owns runtime stored shapes and the migration; WP04..WP09 own behaviour. Do not edit their files to make a future behaviour vector pass.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP01 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- **Expected out-of-map edits** (tasks.md WP01; record each one you make):
  - the `not_member` catalogue text is asserted verbatim by existing vectors in slices 1, 4, 4a and 5 (`git grep -c "Ask the project lead to add this session" -- docs/design` lists 12 vector files) and by `docs/design/contract-standard.md`. `contract-test validate` matches expected envelopes against the catalogue, so a rewording breaks validation unless those vector texts change in the same commit.
- gofmt before every push: `gofmt -l .` must print nothing.
- This WP adds freeze row D109. Run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the regenerated pin in `internal/contracttest/gates/testdata/freeze-rows.txt`.
- No bare issue references: write `agent-bus#231`, never `#231`, in prose, commits and freeze rows.
- Use temporary fixtures and generic references. Never print credentials, bearers or launch proofs in diagnostic evidence.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-resume`.
- Merge target: `feat/seat-lifecycle-resume`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP01 --agent codex --mission seat-lifecycle-resume-01MAD34E
```

## Subtasks & Detailed Guidance

### Subtask T001 – Session state, record and view schemas; store schemas (K-1, K-2; the format pin moves in WP03, D-1)

**Purpose**

Publish the `away` state, the four new session record members and the away view detail, so WP03 can mirror them exactly (FR-009, NFR-004; K-1, K-2; data-model.md "Session record").

**Steps**

1. `docs/design/slice-1-contracts/schemas/store/membership-sessions.schema.json`: add `away` to the `state` enum (`:69-76`), between `working` and `gone` (data-model.md order).
2. In the same schema add four members (names fixed by data-model.md):
   - `away_since`: `null` or `common#/$defs/time`. Set at the lapse to the lease deadline that lapsed; cleared on any exit from away.
   - `away_episode`: integer, `minimum: 0`, never null. Incremented at each lapse; it is the `session_away` alert episode.
   - `retirement`: `null` or a closed object `{cause: enum ["rule", "deliberate"], at: time}`, both required.
   - `returned_at`: `null` or `common#/$defs/time`. Set on every in-place return; the leased-claim inactivity baseline (tasks.md D-2).
   The artifacts leave required-ness open. Recommended: list all four in `required` (`:142-160`), because the migration backfills every row (WP03) and the record stays closed (`:162`); this matches how `retire_deadline` and `seat` are required-nullable today. Record the choice in the hand-in so WP03 mirrors it.
3. Update the `retire_deadline` description (if any) and the Session prose to say: when a lapse ends in `gone` at the hold's end, `retire_deadline = held_until + retirement_seconds`; `held_until` is derived (`away_since + AwayHold`), never stored.
4. `common.schema.json` `session_view` (`:510`) and `session_status_item` (`:1758`): add `away` to each `state` enum and an optional closed `away` object `{since: time, held_until: time}` (both required inside it). Data-model.md "Views and readers".
5. **Format pin, decision required before you commit.** tasks.md T001 says "storage-meta format pin 5" (`schemas/store/storage-meta.schema.json:57-59`, `format_version.const`). That const is the contract anchor: `internal/contracttest/load/anchor.go:14-28` reads it and `internal/contracttest/run/run.go:170-181` refuses to run any managed vector when the candidate binary's format differs. Until WP03 sets `storage.CurrentFormat = 5`, every vectorgate run (including WP02's independent test) would fail at setup. Mission A raised the anchor in its migration WP, together with the code and every format pin (commit 90bd31d7). **Decided by the orchestrator (tasks.md "Decisions at tasks time", D-1):** leave the const at 4 here. WP03 raises it together with `CurrentFormat`, as mission A's 90bd31d7 did. Only the session record and view schemas change in this WP.
6. Index nothing new in `contract-tests.md` here; WP02 adds rows for its vectors. Update only rows whose wording you change.

**Files**

- `docs/design/slice-1-contracts/schemas/store/membership-sessions.schema.json`, `schemas/store/storage-meta.schema.json`, `schemas/common.schema.json`.

**Validation**

- [ ] `away` appears in the store, `session_view` and `session_status_item` state enums.
- [ ] `away_episode` cannot be null; `retirement.cause` admits only `rule` and `deliberate`.
- [ ] `held_until` is a view member only, never a stored one.
- [ ] The format-pin decision is recorded with the lead's message id.

**Edge cases / notes**

- `away` is neither live nor departed (data-model.md); do not touch `presence` (still `idle|working`).
- A rule-retired row's `retirement.at` is the stored `retire_deadline`, not the transaction clock. Say so in the schema description.

### Subtask T002 – Alert, commitment, roster, controller.status, wake and log-line schemas; rule names (K-5, K-6, K-12, K-16)

**Purpose**

Make every enum and projection that must carry `away`, `away_hold` or `session_away` accept it, and publish the operator roster's away-only projection (FR-002, FR-009; round-3 fix 2).

**Steps**

1. `schemas/store/manager-alerts.schema.json`: add `session_away` to `rule`. Its key is `(session_away, session id, away_episode)` and, unlike delivery alerts, the record stores its own subject `{session, project, role, seat, since, held_until}` (data-model.md "Alert"). The artifacts leave member names open. Recommended: `subject` admits a session id when `rule` is `session_away` (an `if/then` on `rule`), and a new member `away {project, role, seat (slug or null), since, held_until}` is required exactly when `rule` is `session_away`. WP03 freezes and WP06 writes this shape, so state the final names in the hand-in.
2. `schemas/events/alert.schema.json` (rule enum at `:8-9`; K-5 cites `:56` and `:103-105`, which are the end of the member list and the `if/then/else` subject branches at `:57-106`): add `session_away` and a branch requiring the session subject members. `schemas/store/messaging-messages.schema.json:128-135` references this event, so it follows without its own edit; confirm.
3. Commitments: `schemas/store/manager-commitments.schema.json:128-132` and `common.schema.json:2149-2153` (public `pause.source`): add `away` beside `operator` (K-6).
4. Roster (K-16): widen the closed exclusion row (`common.schema.json:1452-1478`) with optional `away {since, held_until}`; `lease_expired` stays the reason. Add the operator away-only projection (round-3 fix 2) to both operator forms: HTTP `schemas/http/project.roster.response.schema.json` (operator branch `:88-117`; K-16 cites `:102`) and CLI `schemas/cli/project.roster.response.schema.json` (operator branch `:104-131`; K-16 cites `:116`). Recommended member: `away: [{session, since, held_until}]`, optional, closed. WP05 makes `internal/cli/shapes.go:73` accept it.
5. Slice 5 (K-12, K-16): `schemas/http/controller.status.response.schema.json:133-140` adds a required `away` counter; the rule enum (`:449-499`) and `schemas/local/log-line.schema.json:150-164` add `away_hold` and `session_away`.
6. Slice 4a: `schemas/local/wake.schema.json:157-165` status item `state` adds `away`.
7. Rule names and change metadata: `last_change.name` patterns already admit both names; check every enumerated list of rule names you find in the owned schemas (`git grep -n '"handover_uncertain"' docs/design/*/schemas`) and add both where the list is closed.

**Files**

- `docs/design/slice-1-contracts/schemas/**`, `docs/design/slice-4a-contracts/schemas/**`, `docs/design/slice-5-contracts/schemas/**`.

**Validation**

- [ ] A delivery alert record and a `session_away` record both validate; a `session_away` record without its subject detail does not.
- [ ] `pause.source: "away"` validates in store and view.
- [ ] HTTP and CLI operator roster schemas both admit the away-only projection.
- [ ] `controller.status` requires the `away` counter.

**Edge cases / notes**

- `internal/api/observe.go:53-54` holds the runtime log rule allowlist (K-12). WP04 owns it and adds `away_hold`; this WP doesn't edit it.
- Lead absence opens once at the lapse (IC-03); no schema change is needed for that.

### Subtask T003 – Refusal data `session_retired` and `fresh_conversation`; CLI join admits `not_member`; catalogue wording; alert-rule table (K-7, K-10)

**Purpose**

Give every refusal on the way back a machine-readable reason and an exact command (FR-013, A-6; round-3 fix 4).

**Steps**

1. `common.schema.json` `refusal_data.reason` enum (`:1559`): add `session_retired` (R-17 #4). Add an optional `fresh_conversation` member (const `true`) to the same refusal-data variant, defined as "the old conversation is held by another session; enrol in a new conversation". The command itself is unchanged by it.
2. `schemas/cli/session.join.response.schema.json:15-42` admits `not_member` (K-7); check the HTTP join response already does.
3. Rotated continuity join results keep `data.expiry` (D103); state it in the join prose.
4. Catalogue `not_member` (`catalogue.json:198-207`), mirrored by `schemas/envelope.schema.json:857-865`: reword so it fits both the enrol case and the wrong-project case (K-10). No artifact fixes the text. Recommended, following the `disabled` entry's pattern: keep the message "The session is not a member of this conversation." and set next_step text to "Run next_step.command when one is given; otherwise ask the project lead to add this session." Confirm the wording with the lead before regenerating mirrors.
5. Update every existing vector that asserts the old text (out-of-map, see Context), `docs/design/contract-standard.md` and the MCP envelope mirror (T005).
6. Exact commands in `surfaces.md`:
   - `session_expired`: `agent-bus session join --conversation <C>` (supersedes `sessions.go:232-236`'s bare `agent-bus session join`).
   - resume refusal: `agent-bus enroll advance --conversation <C> --project <P> --role <R>`.
   - say a rule-retired session that would resume answers `session_expired`, and one whose resume would be refused answers `session_retired` on every call (R-17 #4).
7. Alert-rule table (`surfaces.md:1713-1718`): add `session_away`. Condition: a session's lease lapses. Text (past tense, R-16 item 5): "Session <S> (<role>, seat <seat or none>) went away at <T>; its claims are held until <T+hold>." Command, rendered for the receiving lead at publication: `agent-bus session status --project <P> --conversation <lead's C> --session <S> --include-departed`. It is informational and needs no action.

**Files**

- `schemas/common.schema.json`, `schemas/cli/session.join.response.schema.json`, `schemas/envelope.schema.json`, `catalogue.json`, `surfaces.md` (slice 1).

**Validation**

- [ ] `data.reason: "session_retired"` and `data.fresh_conversation: true` validate; an unknown reason still fails.
- [ ] The CLI join response schema accepts `not_member`.
- [ ] Catalogue, envelope schema, MCP mirror and vectors carry one identical `not_member` text.
- [ ] No new code is added to the catalogue (C-005).

**Edge cases / notes**

- A revoked base or stale epoch is `unauthenticated` with the existing credential-recovery path, never `session_retired` (A-6).
- The enrol command must carry `--project` (round-3 fix 4).

### Subtask T004 – Freeze row D109; superseded guarantees; D6, D10 and session prose (K-9, K-14)

**Purpose**

Record every changed guarantee in one freeze row and amend the state machines (AD-7, K-9, K-14).

**Steps**

1. Append **D109** as the last row of the decision table in `freeze.md` (today the table ends at D104, `:351`; rows D105..D108 belong to other missions and may arrive from `main`). Do not renumber. If a gate objects to the sequence, stop and tell the lead.
2. D109 names: every K-row surface; that it keeps D97, D100 and D103; and each superseded guarantee with its new text:
   - `freeze.md:41` R-38 (request-time expiry makes the session gone and stalls work);
   - `freeze.md:52` OI-36 (deadline ties; `away_hold` sorts before `commitment_abandoned`);
   - `freeze.md:73` OI-61 (restart floor; only stored live rows keep it, away rows keep `held_until`);
   - `freeze.md:154` (removing an already retired session answers `unchanged`; now `rule → deliberate` is an effect);
   - `freeze.md:185` N1 (request-time stall);
   - `freeze.md:341` D94 (`wake.self` stays a read but may apply the away return);
   - `freeze.md:351` D104 (operator pause unchanged when already paused; the away source);
   - `surfaces.md:1613-1618` (commitment pause and resume) and `surfaces.md:1883-1903` (base-bearer retransmission after `not_member`, now handled before the join fallback);
   - `surfaces.md:351` and `:2554` (`session_lease` rule effect and deadline key);
   - `state-machines.md:349` D3, `:352` D6, `:356` D10, `:473` O6 and the timer table `:763-770`.
3. `state-machines.md` Session section (`:66`): replace the transitions with data-model.md "Session transitions", including the three call kinds of "Admission".
4. D6 (`:352`): a claim may stay `leased` while its holder is `away` with `now < held_until`. D10 (`:356`) and O6 (`:473`): forced cancel accepts an `away` assignee. Timer table: add the away hold (72 h, admin setting) and the resume window (7 days, admin setting); the stale-session retirement row counts from `held_until`.
5. `surfaces.md:373-407` (expiry, rules and timing): the lapse gives `away`; `gone` follows at `held_until`; retirement at `held_until + retirement_seconds`; restart applies `away_hold` and `retirement` due during downtime before readiness.

**Files**

- `docs/design/slice-1-contracts/freeze.md`, `surfaces.md`, `docs/design/state-machines.md`.

**Validation**

- [ ] D109 is the final row and lists every superseded line above.
- [ ] D6, D10 and O6 agree with data-model.md "Delivery".
- [ ] The windows are called admin settings and approvals operator decisions (C-001).
- [ ] The freeze-row pin is regenerated and committed.

**Edge cases / notes**

- K-14 labels `freeze.md:73` "base retransmission after not_member"; the line is OI-61 (restart floor). The retransmission rule is `surfaces.md:1883-1903`. Cite both correctly.
- "Retirement shorter than the hold" is a one-line note, not a rule (plan.md "Lean rule").

### Subtask T005 – Code constants in `internal/contract`, the MCP schema bundle and golden, gate pins

**Purpose**

Make the executable mirrors agree with the published contract (P2, C-005).

**Steps**

1. `internal/contract`: this mission adds no code (C-005), so expect no new `Code` constant in `codes.go`. Refusal reasons are string literals in the owning package today (`internal/messaging/messages.go:344`); add no reason constant unless a later WP asks for one. Update only tests that pin catalogue text or counts.
2. `internal/wake/tools.go` MCP mirrors: the envelope (`:568`, `not_member` text), the alert event (`:569`, `session_away`), the wake status result (`:572`, `away` state) and the `work_cancel` help (`:534`, "use force only when the assignee is gone or …": add away, per D10).
3. Regenerate `internal/wake/testdata/tool-schema-bundles.json`. `TestToolSchemaBundles` (`tools_test.go:64-100`) has no update flag: marshal each advertised tool's input and output schema from a throwaway helper and replace the golden; do not hand-edit entries. `TestToolSchemaDefinitionsMatchContracts` (`:102`) must pass against the new schemas.
4. Gate pins under `internal/contracttest/gates/testdata/**`: freeze rows (Context), and any slice-4b or frozen-field pin a schema edit moves. Use each gate's own update mechanism.

**Files**

- `internal/contract/**`, `internal/wake/tools.go`, `internal/wake/tools_test.go`, `internal/wake/testdata/tool-schema-bundles.json`, `internal/contracttest/gates/testdata/**`.

**Validation**

- [ ] `go test -count=1 ./internal/contract/... ./internal/wake ./internal/contracttest/gates/` passes.
- [ ] MCP mirrors equal the published schemas.
- [ ] No constant or code is added that no catalogue entry needs.

**Edge cases / notes**

- If a contract size gate trips, record the measured increase in the commit as mission A did (`internal/buildgate/gates_test.go`, out-of-map).

## Test Strategy

- Contracts first: these schemas and the prose land before any behaviour. The owning behaviour tests are WP02's vectors and the WP03..WP09 Go tests.
- Red-first Go tests: where a Go mirror changes (MCP bundle, catalogue tests), change the expectation first and watch it fail against the old mirror.
- Vectors this WP makes pass: none. WP01 removes no pending marker. The marker mechanism, mirrored from mission A's WP01, is a sentence at the end of a vector's "What the test asserts" cell in `contract-tests.md`: "Expected red until WPnn." (or "Expected red until WP04 (admission) and WP06 (note)."). The runner and vectorgate do not read it: a marked vector stays CI-selected and appears under "product failures" until its owner lands; the owning WP deletes the sentence.
- Vectorgate (run on the candidate to confirm the schema edits introduced no harness gap):

```bash
go build -tags contractclock -o "$TMPDIR/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMPDIR/agent-bus" --secondary-bin "$TMPDIR/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
```

  Repeat for `docs/design/slice-4a-contracts` and `docs/design/slice-5-contracts`. Build the format-2 binary from `FORMAT2_PIN` in `.github/workflows/ci.yml:12`. Expect product failures only where the schemas deliberately moved ahead of behaviour; list them by ID.
- Targeted: `go run ./cmd/contract-test validate` on `docs/design/slice-1-contracts`, `slice-4a-contracts` and `slice-5-contracts`; `go test -count=1 ./internal/contracttest/gates/ ./internal/contract/... ./internal/wake`.
- Then one untagged `go test ./...` before calling the WP done.

## Definition of Done

- [ ] Every listed subtask is complete and the Done when checks are backed by evidence.
- [ ] The format-pin decision (T001 step 5) and the `not_member` wording (T003 step 4) are recorded with the lead's answer.
- [ ] Contract validate passes on slices 1, 4a and 5; gates and MCP mirror tests pass; one untagged `go test ./...` passes.
- [ ] Any deliberate downstream red is named by vector ID and owning WP.
- [ ] No unrelated refactor, new module, compatibility shim or unrecorded out-of-map edit.
- [ ] `gofmt -l .` prints nothing; the freeze-row pin is committed.
- [ ] Hand-in records checks run, failures, limitations, the final member names (alert subject, operator projection, required-ness) and the exact review subject.

## Risks

- The format anchor: raising it before WP03 stops every managed vector at setup (T001 step 5).
- The catalogue rewording touches many WP02-owned vectors; doing it in pieces leaves validate red.
- D109 position: if `main` brings D105..D108 later, D109 still goes last; never renumber.
- Triage findings as likely, plausible or rare under the posture. Rare cases get one limitation line, not speculative machinery.

## Reviewer Guidance

Reviewer: Fable 5.2 at the lead's assigned effort, or Opus 5.5 if Fable is unavailable. Never the implementing model (Codex `gpt-6.2-astra`). The review record names the reviewing model and its effort.

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- **Round-3 fix 2 (research.md R-17 #2):** the operator roster has its own branch, and the CLI rejected `excluded` in operator responses. Check the away-only projection is in **both** the HTTP and CLI operator `project.roster.response` schemas.
- **Round-3 fix 4 (R-17 #4):** `refusal_data.reason` rejected `session_retired`, and an in-window heartbeat with a taken slot had two answers. Check `session_retired` is in the shared `refusal_data.reason` enum, `fresh_conversation` is defined, and the prose gives every call the answer the join would give.
- Check D109 is last and names each superseded line in T004; check D97, D100 and D103 are kept.
- Check every new sentence uses "admin" for the windows and "operator" for approvals (C-001), and that no new code or operation was added (C-005).
- Check the format-pin and catalogue-wording decisions were taken by the lead, not by the implementer.
- Apply the two-round cap.

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.
