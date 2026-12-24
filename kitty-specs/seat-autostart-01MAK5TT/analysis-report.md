---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: seat-autostart-01MAK5TT
mission_id: 01MAK5TT2E0EH9XDR18S1G1BGT
generated_at: '2026-12-24T07:38:04.775739+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/seat-autostart-01MAK5TT-coord/kitty-specs/seat-autostart-01MAK5TT/spec.md
    sha256: 124facdb5d42e44eee83b1013f0078acac38ad54e9f342d77151b1a6c441d602
  plan.md:
    path: .worktrees/seat-autostart-01MAK5TT-coord/kitty-specs/seat-autostart-01MAK5TT/plan.md
    sha256: f3f705347e4d48aacd19cad15319baed8742c7eccb093d283600ed1cfd9d55e4
  tasks.md:
    path: .worktrees/seat-autostart-01MAK5TT-coord/kitty-specs/seat-autostart-01MAK5TT/tasks.md
    sha256: 08aceeb524c4144eb3c4cae453d9ebfe0022b8bfd7420125425fbbd0b70bf2e1
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  low: 3
  high: 0
  medium: 1
  critical: 0
  info: 0
findings:
- id: E1
  severity: medium
  category: coverage
  summary: NFR-005's 60 s / 10-seat bound has no owning measurement; only the consent bound is reasoned.
- id: C1
  severity: low
  category: underspecification
  summary: Edge case 'machine without tmux' (spec Edge Cases) has no named subcase; the existing start path refusal is relied on.
- id: D1
  severity: low
  category: charter
  summary: C-003 (client calls only, no controller store lock) has no explicit check; it holds by construction (autostart uses only CLI client calls).
- id: F1
  severity: low
  category: inconsistency
  summary: spec Key Entities lists action 'fresh', while the frozen result enum has leave|new|resume with reason resume_window_expired.
---

> **Re-analysis 2026-12-24.** The only input change since the first analysis is one dated sub-bullet under plan.md AD-5, which records lead ruling m-ux88ssooe0zm0akwasxc5gn5ny (the refusals vector keeps `next_step/command` ignored and also ignores `data/profile`; contractclock candidate). It agrees with spec FR-008/FR-010 and with D125, so it adds no findings. spec.md, tasks.md and the charter are unchanged. All four findings carry over unchanged.


## Specification Analysis Report

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| E1 | Coverage | MEDIUM | spec.md NFR-005; tasks WP03 T012 | The reconcile-time bound has no owning measurement. | WP03's reconciliation test records elapsed time for a 10-seat stub run with prompts; WP05's native job notes elapsed time. |
| C1 | Underspecification | LOW | spec.md Edge Cases; WP03 | No subcase for a machine without tmux. | Rely on the shared start path's existing refusal; note it in WP03's hand-in. |
| D1 | Charter | LOW | plan.md C-003 | Client-calls-only holds by construction. | Reviewer checks WP03 imports no controller or store package. |
| F1 | Inconsistency | LOW | spec.md Key Entities | "fresh" listed as an action. | Read as action `new` with reason `resume_window_expired` (frozen enum governs). |

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 enable | yes | T003, T004, T005 | |
| FR-002 disable | yes | T004, T005 | |
| FR-003 windows refusal | yes | T003, T004, T007 | |
| FR-004 controller unchanged | yes | T001, T002 | ratchet |
| FR-005 wait then reconcile | yes | T008, T009 | |
| FR-006 reconciliation table | yes | T010, T012 | |
| FR-007 per-seat results | yes | T011 | |
| FR-008 refusals | yes | T008, T016 | |
| FR-009 consent | yes | T013-T015, T017 | |
| FR-010 contracts in CI | yes | T016 | D125 |
| FR-011 marking | yes | T009, T019 | existing seat configure |
| NFR-001 no duplicates | yes | T012, T018 | |
| NFR-002 native survival | yes | T018 | |
| NFR-003 no false alerts | yes | T018 | |
| NFR-004 lean budget | yes | T019 | |
| NFR-005 bounded wait | partial | T008, T013 | see E1 |

**Charter Alignment Issues:** none. P2 (frozen contracts), P3 (one writer: service records in internal/service), P17 (host script deletable), P18 (constants off agent surfaces), review rule (Fable build, different-model review) are reflected.

**Unmapped Tasks:** T020 (full gate) maps to the mission as a whole.

**Metrics:**
- Total Requirements: 11 FR, 5 NFR, 8 C, 4 SC
- Total Tasks: 20
- Coverage: 100% of FR and NFR have at least one task (NFR-005 partial)
- Ambiguity Count: 0
- Duplication Count: 0
- Critical Issues Count: 0

**Next Actions:** no CRITICAL or HIGH findings; proceed to implementation. E1 is folded into WP03's hand-in as a measured elapsed time.
