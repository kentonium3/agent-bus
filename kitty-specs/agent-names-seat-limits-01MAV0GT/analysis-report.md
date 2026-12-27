---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: agent-names-seat-limits-01MAV0GT
mission_id: 01MAV0GTH1JEK80S9QS72BP9EQ
generated_at: '2026-12-27T07:08:15.569194+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/agent-names-seat-limits-01MAV0GT-coord/kitty-specs/agent-names-seat-limits-01MAV0GT/spec.md
    sha256: ad6ff3a301c3ac2cf60c3d0a86dacf3c37c7164afd8b488f9492fe1c2ffb374f
  plan.md:
    path: .worktrees/agent-names-seat-limits-01MAV0GT-coord/kitty-specs/agent-names-seat-limits-01MAV0GT/plan.md
    sha256: 3a058775d863c580b6ca1afa79015ca4a03faf962264a46228d3302df41446d4
  tasks.md:
    path: .worktrees/agent-names-seat-limits-01MAV0GT-coord/kitty-specs/agent-names-seat-limits-01MAV0GT/tasks.md
    sha256: 470356c461e074529cd3ccabe72ab8f98b0ba1456fd8d8e2e0cb0523509bc05d
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: blocked
issue_counts:
  high: 1
  critical: 0
  medium: 2
  low: 3
  info: 0
findings:
- id: I1
  severity: high
  category: inconsistency
  summary: Class M (controller.status families rewrite) stays in WP01 while the two controller.status schemas moved to WP02, so WP01's slice-5 contract-test validate gate cannot pass.
- id: C1
  severity: medium
  category: charter
  summary: Plan Charter Check P2 says WP01 lands every schema; four schemas now land in WP02, and WP02 writes them (T014) after the code (T012-T013).
- id: U1
  severity: medium
  category: underspecification
  summary: project.limits has no CLI surface class in WP06 (classes map) or WP08 (admin-settings.md classification table); research 5 says operator, which sits uneasily with P18.
- id: U2
  severity: low
  category: underspecification
  summary: WP03 T022 may edit lockout_test.go or another per-route table that is not in its owned_files nor in the sanctioned out-of-map list.
- id: I2
  severity: low
  category: inconsistency
  summary: Plan size-cap table has no status row and omits WP02's membership raise; tasks.md corrects both.
- id: I3
  severity: low
  category: inconsistency
  summary: WP01 T008 says project-limits vectors turn green in WP03 and WP05; the project_full vectors also need WP04.
---

## Specification Analysis Report

Mission `agent-names-seat-limits-01MAV0GT`, analysed 2026-12-27 on the coordination worktree at `afe58b4a` ("Add tasks for mission agent-names-seat-limits-01MAV0GT"). `check-prerequisites` is valid (one warning: no `research/` directory, which is expected because research is a single file). Reviewer: Claude Opus 5.5 (reviewer-renata), independent of the planner. This is a read-only analysis. The plan.md rulings, the FR-004 withdrawal, and the r1 and r2 folds were taken as settled.

Posture applied (verbatim from `slice2/posture.txt`):

> **Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
> 1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
> 2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
> 3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
> 4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
> 5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
> 6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
> Project charters may tighten or relax this; say so explicitly.
>
> **Amendments in force:**
> - Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
> - Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
> - Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.
>
> posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

Review bar (verbatim): "Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round."

| ID | Category | Severity | Triage | Location(s) | Summary | Recommendation |
|----|----------|----------|--------|-------------|---------|----------------|
| I1 | Inconsistency (placement) | HIGH | likely (certain on the first gate run) | tasks.md "Deviations" 2; WP01 T006 class M, T009, gate 2 and gate 6; WP02 T015; slice-5 `controller.status.response.schema.json:452-457` | The planner moved both slice-5 `controller.status` response schemas to WP02 but left class M, which rewrites the 30 `families` arrays in 7 slice-5 vector files to 38 rows, in WP01. The schema pins `families` with `items: false`, `minItems: 36` and positional `prefixItems` name consts. The vector expectations carry that schema (`vectors/status.json:26`, 146) and hold full 36-row arrays (verified). After WP01, inserting two rows after `membership/join_intents` makes every one of those expectations invalid against the unchanged schema. So WP01 gate 2 (`contract-test validate` on slice-5) fails, and WP01 cannot reach `for_review` as written. The r2 fold had the schemas and class M together in WP01 (research-postplan-r2.md:55-56); the move split them. | Keep the three things `TestStatusDataContract` ties together in one WP: the schemas, `familyReads` and the class M vectors. Move the application of class M to WP02. The script stays WP01's, with class M behind a flag that WP02 runs, or as a WP02 table. In WP02, record the slice-5 status vector edits, the class M part of the D135 frozen-fields allowance and any slice-4b pin that moves as sanctioned out-of-map edits. Exclude class M from WP01 gate 6 and from its per-class counts in D135, with WP02 adding them. No scope change. |
| C1 | Charter alignment (P2) | MEDIUM | plausible | plan.md Charter Check P2 row; tasks.md "Deviations" 2; WP02 T011-T014 | P2 requires a schema and a black-box test before the implementation. The plan's P2 row says WP01 lands every schema, and the deviation contradicts that row. The move is forced: `TestSchemaLayouts`, `TestFrozenCurrentFormatMatchesLiveFamilies` and `TestStatusDataContract` tie the schemas to live code. P2 can still be met inside WP02, but WP02 sequences the store schemas (T014) after the families and step code (T012-T013). This is not a contradiction, because ordering inside the WP fixes it. | In WP02, write the four schemas, and the class M vectors after the I1 fix, with or before T011, ahead of the code. Note the deviation in D135 item 5 and in the plan's P2 row for traceability. |
| U1 | Underspecification (surface class) | MEDIUM | likely (a test fails until it is chosen) | WP06 T042; WP08 T050 step 3; research.md 5 ("Class operator"); `internal/cli/commands.go:160-172`; `docs/design/admin-settings.md:194-203`; charter P18 | Every CLI command must be listed in exactly one class in `classes`, or `classFaults` (`commands_test.go:345`) and `TestEverydaySurfacesNameNoAdminCommandOrSetting` (`wake/surface_test.go:93`) fail. T042 never says to add `project.limits` or which class to use. The read returns admin-settings values with their source. P18 says admin settings stay off operator surfaces. There is a precedent: `controller.status` shows settings and is classed for both roles. So this is a tension, not a clear contradiction, but the choice should be explicit rather than left to the implementer. WP08 does not add the command to the classification table. | WP06 T042: add `project.limits` to the `classes` map, either `admin` (like `controller.settings.check` and `signal.status`) or operator/"both" (like `controller.status`), and name the reason. WP08 T050: add the row to the "Command classification (today)" table. The bearer stays `op.Operator` either way, so FR-009 and NFR-005 are unchanged. |
| U2 | Underspecification (ownership) | LOW | plausible | WP03 T022 step 2; tasks.md "Ownership" | "If `lockout_test.go` or another per-route table needs a row for green, add only that." Those files are not in WP03's `owned_files`, and the sanctioned out-of-map list does not mention them. | Add a sentence to the Ownership list (WP03, per-route test tables in `internal/api`, recorded in the hand-off), or list `internal/api/lockout_test.go` under WP03. |
| I2 | Inconsistency (size caps) | LOW | rare impact | plan.md "Size caps" table; tasks.md "Deviations" 4 and "Order of shared cap rows" | The plan's cap table has no `status` row (the cap is 1807 today, `gates_test.go:41`), and its `membership` +200 covers only WP04 and WP05, not WP02's ~+15 in `shapes.go`. tasks.md names both, and WP08 T053 re-measures every row. | Known limit, one line: tasks.md governs; WP08's audit records the `status` and WP02 `membership` deltas. |
| I3 | Inconsistency (wording) | LOW | rare impact | WP01 T008 step 4 | It says the `project-limits.json` vectors turn green in WP03 and WP05. `limits-project-full-join` and `limits-project-full-choices` need WP04's `project_full`. G2 runs after WP03-WP05, so the gate schedule is right. | Wording only: "WP03, WP04 and WP05 (G2)". |

### Placement changes the planner made (requested coherence check)

- **WP04 depends on WP02 (shared `membership` row).** Coherent. lanes.json matches (lane-d depends on lane-a and lane-b; lane-e on lane-b and lane-d). Cost: WP04 is serialized behind WP02, which WP05 needed anyway.
- **Four schemas moved from WP01 to WP02.** The move is justified by the three Go tests, but incomplete: see I1 (class M must move with them) and C1 (write them first).
- **`internal/wake/tools.go` in WP01.** Coherent. `TestToolSchemaDefinitionsMatchContracts` and `TestToolSchemaBundles` compare the embedded copies with the slice-4a schema that WP01 edits, so both must change in one WP. WP06 is told not to touch it, and WP06 needs nothing in it.
- **WP04 edits `joinRoleOpen` in `join.go` (owned by WP05).** Coherent. WP05 depends on WP04 and starts after it is approved, the edit is one function body, and it is on the sanctioned list. Anchors verified (`join.go:372-382` counts holders only today).
- **Rollout docs in `docs/deployment.md`.** Coherent. The "Install, update and rollback" (line 36) and "Adding a seat with one command" (line 111) anchors exist. The slice-1 README has no operator section. FR-013's "admin and operator docs" is met by `admin-settings.md` plus `concepts.md` plus `deployment.md`.
- **Gaps the planner flagged:** the missing `status` row and WP02's `membership` raise are real but low. Both are handled in tasks.md (I2).

### Anchor spot checks (all hold at `afe58b4a`)

`seat_join.go:262-266` (`role_full` reason); `join.go:372-382` and `589-602` (the continuity branch drops `session.Seat`); `cli/secrets.go:754-757` (the bearer entry saves `Seat`); `cli/client.go:189-195` (`responseCodes`); `install/seatadd.go:92-94` (today's default name); `install/hosted_feature.go:373` (backend check). `seatSessionEnded` is called only from `gone` and `depart`. Rule retirement (`expiry.go:272-277`) does not call it, so T033's "retire for `left` or `retired`" retires only deliberate departures, and a rule-retired seat stays vacant (FR-003 holds).

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 join-names-agent | Yes | WP01 (T002-T005), WP05 (T031), WP06 (T041) | |
| FR-002 numbers-never-reused | Yes | WP02 (T012-T013), WP05 (T030, T037) | |
| FR-003 same-conversation-keeps-name | Yes | WP05 (T033, T034) | Rule-retire path verified (see anchors) |
| FR-004 no-resume-choice (withdrawn) | Yes (traceability) | WP06 (T040) | Withdrawn by ruling; mapped for traceability only |
| FR-005 seat-maximum-setting | Yes | WP03 (T018-T020) | |
| FR-006 maximum-enforced-everywhere | Yes | WP04 (T024-T027) | One predicate in `roleOccupancy` |
| FR-007 form-shows-why | Yes | WP01 (T003, T005), WP04 (T026), WP05 (T036), WP06 (T040) | The server menu does not filter by length (ruled r2 #4) |
| FR-008 name-length-limit | Yes | WP01 (T002), WP05 (T032), WP08 (T050) | |
| FR-009 operator-limits-read | Yes | WP01 (T004), WP03 (T021-T022), WP06 (T042) | Surface class unspecified (U1) |
| FR-010 store-upgrade | Yes | WP02 (T011, T013) | |
| FR-011 seat-add-numbered | Yes | WP05 (T037), WP07 (T045-T047) | |
| FR-012 existing-seats-unchanged | Yes | WP01 (T006-T009), WP05 (T038) | Ratchet |
| FR-013 docs-restart | Yes | WP08 (T050-T052) | |
| NFR-001 deterministic-outcomes | Yes | WP01, WP05 | |
| NFR-002 no-duplicate-numbers | Yes | WP05 (`TestJoinNumbersRace`) | |
| NFR-003 lossless-upgrade | Yes | WP02 (`TestStep9`) | |
| NFR-004 limits-honest | Yes | WP04 (T024), WP05 (T036) | |
| NFR-005 read-operator-only | Yes | WP03 (T022) | |
| C-001 scope | Yes | WP08 | |
| C-002 rulings-stand | Yes | WP01 | |
| C-003 no-resume-choice | Yes | WP06 | |
| C-004 no-live-changes | Yes | WP08 and the standing rule in every prompt | |
| C-005 seat-id-limit | Yes | WP01 | |
| C-006 not-a-boundary | Yes | WP08 (T051) | |
| SC-001 to SC-005 | Yes | WP01, WP04, WP05, WP06 | |

**Charter Alignment Issues:** none contradict a MUST. C1 (P2 ordering inside WP02) and U1 (a P18 tension over the surface class of `project.limits`, with the `controller.status` precedent) are the two to settle. P1, P3-P8 and P11 are met as the plan's Charter Check states. Review routing (Fable implements, Opus reviews, Codex on WP03 and WP05) follows the lead's routing and the charter's different-model rule.

**Unmapped Tasks:** none. Every subtask, T001 to T054, belongs to a WP with requirement refs. The gate steps G1, G2 and G3 are orchestrator steps, not WPs, by design.

**Metrics:**

- Total Requirements: 29 (13 FR, 1 of them withdrawn; 5 NFR; 6 C; 5 SC)
- Total Tasks: 54 subtasks in 8 work packages
- Coverage %: 100% (29 of 29 have at least one WP)
- Ambiguity Count: 0
- Duplication Count: 0
- Critical Issues Count: 0
- Findings: 0 critical, 1 high, 2 medium, 3 low

### Next Actions

- **Blocked on I1 (high).** Before any claim, amend the WP01 and WP02 prompts and tasks.md "Deviations" 2 so that class M, its allowance and its pins land in WP02 together with the two `controller.status` schemas and `familyReads`. Then re-run `/spec-kitty.analyze`, because the edits make this report stale. No scope change.
- Fold C1 and U1 at the same time, since each is a sentence in WP02, WP06 and WP08. U2, I2 and I3 are wording, cheap enough to fold in the same edit or leave as known limits.
