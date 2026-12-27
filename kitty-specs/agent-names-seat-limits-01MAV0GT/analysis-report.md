---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: agent-names-seat-limits-01MAV0GT
mission_id: 01MAV0GTH1JEK80S9QS72BP9EQ
generated_at: '2026-12-27T07:12:34.363537+00:00'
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
    sha256: 302be362760d7cd0ff2d4dda48eb2070d20972fdf386b68b8ecc34986cb2cc57
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  low: 2
  medium: 0
  high: 0
  critical: 0
  info: 0
findings:
- id: I2
  severity: low
  category: inconsistency
  summary: Plan size-cap table has no status row and omits WP02's membership raise; tasks.md corrects both (carried as a known limit).
- id: T2
  severity: low
  category: coverage
  summary: tasks.md coverage rows for FR-012 and SC-005 and the proposed mapping JSON still omit WP02, and WP02's gate list does not repeat the -check run that its Definition of Done requires.
---

## Specification Analysis Report

Mission `agent-names-seat-limits-01MAV0GT`, full re-analysis on 2026-12-27 of the coordination worktree at `4a3eb1e4` ("Fold analysis findings I4, I5, T1 into the work packages"). `check-prerequisites` was valid on the prior runs (one expected warning: there is no `research/` directory). Reviewer: Claude Opus 5.5 (reviewer-renata), independent of the planner. This is a read-only analysis.

All artifacts were taken as a whole: spec.md, plan.md, tasks.md, tasks/WP01-WP08, research.md with its r1 and r2 folds, data-model.md, contracts/contract-changes.md and the charter. Since `032622ab`, only tasks.md, WP01 and WP02 changed. Spec, plan, research, data-model, contracts and WP03-WP08 are unchanged from the earlier full reads, and that analysis still holds. The plan.md rulings, the FR-004 withdrawal and the r1 and r2 folds were taken as settled.

The high bar applied is the coordinator's: a finding is high only if a WP would be unimplementable, a requirement would be uncovered, or something contradicts a ruling.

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
| I2 | Inconsistency (size caps) | LOW | rare impact | plan.md "Size caps"; tasks.md "Deviations" 4 | The plan's cap table has no `status` row and omits WP02's ~+15 `membership` raise. tasks.md and WP08 T053 cover both. | Known limit (accepted by the lead): tasks.md governs, and the WP08 audit records the deltas. |
| T2 | Coverage (traceability) | LOW | rare impact | tasks.md:241 (FR-012 row), :251 (SC-005 row), :260 (proposed mapping); WP02 "Gates before for_review" | WP02's frontmatter now maps SC-005 and FR-012, but these three tasks.md places still list WP01 (and WP05) only. WP02's gate list (items 1-5) also does not include the `-check` reproduction. The Definition of Done and the reviewer guidance do require it, so the check still runs. | Wording, one line each: add WP02 (class M) to the two coverage rows and to the mapping JSON, and add the `-check` run as a WP02 gate item. Otherwise leave it as a known limit. |

### Fold verification (findings of the previous run)

| Previous finding | Status at `4a3eb1e4` | Evidence |
|---|---|---|
| I4 (medium): no class M reproduction check | **Resolved** | WP02 T015 step 5: run from WP01's base, never in place; `-check` regenerates A to M from the pre-mission vectors and must reproduce the committed diff; there is a class M case in `TestAmendD135Classes`. There is also a DoD item and a reviewer step. The leftover gate-list wording is in T2. |
| I5 (low): "A to M" in WP01 | **Resolved** | tasks.md T006 row, the WP01 goal and WP01 T001 step 3 now say A to L, with M in WP02. The only "A to M" left is in WP02, where it is correct. |
| T1 (low): SC-005 and FR-012 not mapped to WP02 | **Resolved in the WP02 frontmatter** (map-requirements validated, per the coordinator). The tasks.md copies of the mapping are T2. |
| I2 (low): cap table | **Kept** as a one-line known limit. |

Earlier resolved findings (I1, C1, U1, U2, I3) stay resolved. None of the files that carry them changed in a way that reopens them.

### Placement coherence (full check)

- **WP04 after WP02** (shared `membership` row): coherent, and lanes.json matches.
- **Four schemas plus class M in WP02:** coherent. The schemas, `familyReads` and the status vectors land together, with schemas first (P2). WP02 gate 4 validates slice-5.
- **`internal/wake/tools.go` in WP01:** coherent.
- **WP04's edit of `joinRoleOpen` (file owned by WP05):** coherent (sequenced by dependency, sanctioned).
- **Rollout docs in `docs/deployment.md`:** coherent (the anchors exist).
- **`project.limits` in the admin class with an operator bearer:** coherent with P18 and the `signal.status` precedent. No surface-test collision.
- **Rule-retired seat path:** FR-003 holds (`seatSessionEnded` is called only from `gone` and `depart`).

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 join-names-agent | Yes | WP01, WP05 (T031), WP06 (T041) | |
| FR-002 numbers-never-reused | Yes | WP02 (T012-T013), WP05 (T030, T037) | |
| FR-003 same-conversation-keeps-name | Yes | WP05 (T033, T034) | |
| FR-004 no-resume-choice (withdrawn) | Yes (traceability) | WP06 (T040) | Withdrawn by ruling |
| FR-005 seat-maximum-setting | Yes | WP03 (T018-T020) | |
| FR-006 maximum-enforced-everywhere | Yes | WP04 (T024-T027) | |
| FR-007 form-shows-why | Yes | WP01, WP04 (T026), WP05 (T036), WP06 (T040) | The server menu does not filter by length (ruled r2 #4) |
| FR-008 name-length-limit | Yes | WP01, WP05 (T032), WP08 (T050) | |
| FR-009 operator-limits-read | Yes | WP01 (T004), WP03 (T021-T022), WP06 (T042) | Admin class, operator bearer |
| FR-010 store-upgrade | Yes | WP02 (T011, T013) | |
| FR-011 seat-add-numbered | Yes | WP05 (T037), WP07 (T045-T047) | |
| FR-012 existing-seats-unchanged | Yes | WP01 (T006-T009), WP02 (T015 class M), WP05 (T038) | Ratchet |
| FR-013 docs-restart | Yes | WP08 (T050-T052) | |
| NFR-001 deterministic-outcomes | Yes | WP01, WP05 | |
| NFR-002 no-duplicate-numbers | Yes | WP05 | |
| NFR-003 lossless-upgrade | Yes | WP02 | |
| NFR-004 limits-honest | Yes | WP04, WP05 | |
| NFR-005 read-operator-only | Yes | WP03 | |
| C-001 to C-006 | Yes | WP01, WP06, WP08, and the standing rule in every prompt | |
| SC-001 to SC-005 | Yes | WP01, WP02 (class M), WP04, WP05, WP06 | |

**Charter Alignment Issues:** none (P1-P8, P11 and P18 are met; review routing follows the lead's routing and the different-model rule).

**Unmapped Tasks:** none (T001-T054 all belong to WPs with requirement refs; G1, G2 and G3 are orchestrator steps by design).

**Metrics:**

- Total Requirements: 29 (13 FR, 1 of them withdrawn; 5 NFR; 6 C; 5 SC)
- Total Tasks: 54 subtasks in 8 work packages
- Coverage %: 100%
- Ambiguity Count: 0
- Duplication Count: 0
- Critical Issues Count: 0
- Findings: 0 critical, 0 high, 0 medium, 2 low

### Next Actions

- **Ready.** No high, critical or medium finding remains, so implementation may proceed once this report is recorded.
- T2 and I2 are one-line known limits. If T2 is folded, that edits tasks.md or a WP file and makes this report stale, so record it as a known limit, or re-run analyze after the fold.
