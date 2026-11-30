---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: slice-5-status-operations-01M8MM1N
mission_id: 01M8MM1NJ5AM8V40Q9TXP3XNNF
generated_at: '2026-11-29T22:15:47.848338+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: kitty-specs/slice-5-status-operations-01M8MM1N/spec.md
    sha256: 76cf3596379554607dd8fb063189e9a958a589b4a50bd283483a748763c79f65
  plan.md:
    path: kitty-specs/slice-5-status-operations-01M8MM1N/plan.md
    sha256: 0994a7103cf19c41e51feb5a44fa21b6090c91faa5b2391addb566aaad76379d
  tasks.md:
    path: kitty-specs/slice-5-status-operations-01M8MM1N/tasks.md
    sha256: 48a14b322e549f2cdc73853c8d0644f7042a3b6cdfe55f5e1be6ce599a0deed5
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  critical: 0
  low: 7
  high: 0
  medium: 3
  info: 0
findings:
- id: A1
  severity: medium
  category: coverage
  summary: FR-015 end-to-end apply of a synthetic step cannot be tested outside the seam package at format 1 (plan S-10); WP15 tests plan logic, fake run and seeded journal; real-step apply deferred to slice 5b.
- id: A2
  severity: medium
  category: inconsistency
  summary: WP01's copied fixtures and schemas are snapshots at 8df45d9f of files slice 2 edits in place, and the fixtures differ in expect.schema (envelope); the second mission to merge must reconcile them.
- id: A3
  severity: medium
  category: underspecification
  summary: "OP-8: snapshot naming literals are inline in the seam; WP14's snapshot_read.go repeats them under a drift test until worker A exports a constant."
- id: A4
  severity: low
  category: terminology
  summary: Spec and plan cite program-charter numbering (9.x, item 15) while the project charter uses P1-P16.
- id: A5
  severity: low
  category: underspecification
  summary: Sweeper transactions cannot call status.FlushCounters (manager may not import status); counts flush on the next writing request or retention pass.
- id: A6
  severity: low
  category: inconsistency
  summary: WP08's own estimate (~88 lines) exceeds its 70-line plan budget; status stays far inside its 1,600 gate.
- id: A7
  severity: low
  category: coverage
  summary: WP04 adds a slice-5 vectorgate CI step that stays red on the mission branch until WP16-WP18 land; WP04 acceptance does not run it.
- id: A8
  severity: low
  category: coverage
  summary: cli projected 3,693 of 3,700 with the budget shared with slice 2; WP16 recounts at claim and stops and reports if over.
- id: A9
  severity: low
  category: inconsistency
  summary: WP04 extends frozen_ids_test.go in place (a gate test, not a listed shared contract file); slice 2 may append to the same frozen-id list, so the second merger reconciles.
- id: A10
  severity: low
  category: underspecification
  summary: "Minor wording: WP19 e2e step placement vs its reviewer note; WP14 names no explicit accessor for the candidate's last_sequence (feasible via messaging LastKey)."
---

## Specification Analysis Report

Mission `slice-5-status-operations-01M8MM1N`; artifacts spec.md, plan.md, tasks.md (19 WPs), WP prompts,
wps.yaml, research.md, data-model.md, quickstart.md, contracts/, charter. A first pass (independent reviewer,
Claude Sonnet, read-only) found 9 HIGH and 8 MEDIUM issues; all were fixed in the planning artifacts and WP
prompts before this report (commits 1ba0514, 13b98a9, 2e8fda9), and a second pass confirmed 0 CRITICAL and
0 HIGH remain. Fixed before recording: WP13 dependency on WP07; the `api` heartbeat source (Deps.Ready);
single owners for `server.starts` and failure counters; one RetentionRules declaration and one BeatState
precedence; the log-line schema as the authority for WP05 (member order, `unregistered` token, all core
rule names); the status section list (top-level `migrations`, `sessions`); WP15/WP03 member names; a
`file_mutate` harness action for the restore refusal vectors; a binding restore check order; family-read
table; status query refusal codes; re-run confirm digest; harness argument names; result members.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| A1 | Coverage | MEDIUM | plan.md S-10; spec FR-015; WP15 | Real-step migrate apply untestable at format 1 outside the seam | Accept; vectors with a real step are slice 5b (already deferred) |
| A2 | Inconsistency | MEDIUM | plan.md Documentation; WP01 | Copied fixtures/schemas snapshot files slice 2 edits | Second merger reconciles; WP01 README says so |
| A3 | Underspecification | MEDIUM | plan.md OP-8; WP14 T061 | Naming literals duplicated | Ask worker A for an exported constant; drift test meanwhile |
| A4 | Terminology | LOW | spec.md, plan.md Charter Check | 9.x numbering vs P1-P16 | Note only |
| A5 | Underspecification | LOW | WP13 Maintenance | Sweeps do not flush counters | Accepted; documented |
| A6 | Inconsistency | LOW | WP08 T034 | Estimate above 70 | Within gate |
| A7 | Coverage | LOW | WP04 T019 | Slice-5 vectorgate red until WP18 | Expected; mission PR CI gates it |
| A8 | Coverage | LOW | plan.md Size gate; WP16 | 7 lines of cli headroom, shared | Stop-and-report rule in WP16 |
| A9 | Inconsistency | LOW | WP04 T018 | Gate test edited in place | Announce with the frozen-id list owner |
| A10 | Underspecification | LOW | WP19, WP14 | Minor wording | Note only |

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 contracts-first | yes | WP01, WP04 | gate wiring in WP04 |
| FR-002 controller-status | yes | WP02, WP08, WP12, WP13, WP16 | |
| FR-003 every-family-read | yes | WP02, WP06, WP09, WP12 | family-reads table in WP01 |
| FR-004 status-page | yes | WP02, WP12, WP13 | |
| FR-005 heartbeats | yes | WP02, WP08, WP11, WP13 | |
| FR-006 counters | yes | WP02, WP11, WP17 | |
| FR-007 structured-logs | yes | WP02, WP05, WP13, WP17 | |
| FR-008 online-snapshot | yes | WP03, WP13, WP16 | |
| FR-009 restore-safety | yes | WP03, WP07, WP14, WP16 | |
| FR-010 restore-epoch-reset | yes | WP03, WP09, WP10, WP13, WP14, WP18 | |
| FR-011 compaction | yes | WP03, WP07, WP14, WP16, WP18 | |
| FR-012 retention-rules | yes | WP04, WP06, WP11 | |
| FR-013 retention-timing | yes | WP04, WP11, WP17 | |
| FR-014 post-restore-runbook | yes | WP19 | quickstart.md |
| FR-015 migrate-extension | yes | WP03, WP06, WP15, WP16 | A1 |
| FR-016 oi56-reopen-time | yes | WP07, WP18 | |
| FR-017 stalled-pending | yes | WP02, WP10, WP12 | |
| NFR-001 size-gates | yes | WP16 (+ every product WP's common acceptance) | |
| NFR-002 linked-modules | yes | WP19 (+ common acceptance) | |
| NFR-003 platforms | yes | WP19 | |
| NFR-004 status-read-cost | yes | WP12, WP18 | |
| NFR-005 reopen-under-1s | yes | WP18 | |

**Charter Alignment Issues:** none. Contracts precede code (P2: WP01-WP04 first); one writer per record
(P3: reset runs each owner's function); structured logs and counters (P14); restore never regresses
security (P15 fix forward with data loss accepted, lead ruling); review rule: implementer Codex
gpt-6.2-sol, reviewer Claude Sonnet (different models), WP14 also Codex astra.

**Unmapped Tasks:** none (T001-T086 each belong to one WP; every WP carries requirement refs).

**Metrics:**

- Total Requirements: 22 (17 FR, 5 NFR; plus 5 constraints and 6 success criteria)
- Total Tasks: 86 subtasks in 19 work packages
- Coverage: 100% (requirements with at least one WP)
- Ambiguity Count: 0 open
- Duplication Count: 0
- Critical Issues Count: 0

**Next Actions:** ready for the first claim (WP01). Before claiming WP01 and WP04, the orchestrator
announces the shared-file starts (freeze.md, target-design.md, state-machines.md session and delivery
machines, contract-standard.md; frozen-vector-ids.txt and frozen_ids_test.go; ci.yml). Raise OP-8 with
worker A.
