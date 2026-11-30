---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: governance-staleness-01M8PZBP
mission_id: 01M8PZBPGAN1W750PX4G4EYFZC
generated_at: '2026-11-30T19:46:33.304341+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: kitty-specs/governance-staleness-01M8PZBP/spec.md
    sha256: 0ce10c40b85c35a04660221807be0fe04a6b6f4335a11dd500eb4bed70fb6cf3
  plan.md:
    path: kitty-specs/governance-staleness-01M8PZBP/plan.md
    sha256: f3012ca394a12c6504afb2691158bcaca398f9297d8993df762e14d3cee57959
  tasks.md:
    path: kitty-specs/governance-staleness-01M8PZBP/tasks.md
    sha256: c525c380953d51c159faba2911119ebb8f48d404baa73452c0be4f6f181dffde
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  high: 0
  low: 2
  medium: 0
  critical: 0
  info: 0
findings:
- id: C1
  severity: low
  category: coverage
  summary: R2-1, R1-22 and R1-23 are intentionally out of scope (S2 and S3, lead 19:44Z); handover notes exist.
- id: F1
  severity: low
  category: inconsistency
  summary: plan.md keeps the pre-split IC-01 and IC-03 text for history; the S1 shape section supersedes it, as its banner says.
---

## Specification Analysis Report

| ID | Category | Severity | Location | Summary | Recommendation |
|----|----------|----------|----------|---------|----------------|
| C1 | Coverage | LOW | spec.md scope note | S2 and S3 are out of scope | Tracked in handover notes and #31 |
| F1 | Inconsistency | LOW | plan.md | Pre-split text is kept | The banner and the S1 shape govern |

**Coverage:**
- FR-003: T001.
- FR-004: T002.
- FR-005: T005.
- FR-007: T003.
- FR-008: T006.
- FR-009: research R-3, with no code.
- NFRs and Cs: T004, T007.
- 100% covered.

**Charter:** no issues.

**Metrics:** 6 FR, 3 NFR, 3 C, 2 SC; 7 tasks; 0 critical.
