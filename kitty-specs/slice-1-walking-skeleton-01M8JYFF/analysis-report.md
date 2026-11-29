---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: slice-1-walking-skeleton-01M8JYFF
mission_id: 01M8JYFF35DZGKC520SBHP7E9V
generated_at: '2026-11-29T07:42:33.728024+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/slice-1-walking-skeleton-01M8JYFF-coord/kitty-specs/slice-1-walking-skeleton-01M8JYFF/spec.md
    sha256: 5ba83c03dbc3092795b7809f32aa3d43df30bef5f498c42c67e79eaaaf989bff
  plan.md:
    path: .worktrees/slice-1-walking-skeleton-01M8JYFF-coord/kitty-specs/slice-1-walking-skeleton-01M8JYFF/plan.md
    sha256: 269d4cf4e22b57f3b5c87d5707a84fee746aa85178cd4c43896b71137a029ad4
  tasks.md:
    path: .worktrees/slice-1-walking-skeleton-01M8JYFF-coord/kitty-specs/slice-1-walking-skeleton-01M8JYFF/tasks.md
    sha256: 5ddd346ff552a828585368af6bda6e85e119c4357c4eda55dc705faefbbf1f7f
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  high: 0
  critical: 0
  medium: 2
  low: 4
  info: 0
findings:
- id: I1
  severity: medium
  category: inconsistency
  summary: plan.md still gives 213 vectors / 209 CI (lines 58, 700, 706, 708, 733, 734, 962, 1007) and lists CR-5 as proposed, not taken (line 790); the lead approved CR-5, so the package is 214 vectors with 210 in CI.
- id: I2
  severity: medium
  category: inconsistency
  summary: spec.md SC-002 says 209 CI vectors, the Trigger and Assumptions say 213/209, Assumptions say CR-5 awaits the lead, and C-002 names only CR-1 and CR-2; all stale after CR-5's approval (214 / 210 CI).
- id: I3
  severity: low
  category: inconsistency
  summary: research.md (lines 144-145, 190) and quickstart.md:18 still say 213/209; contracts/README.md:14 says CR-5 awaits the lead.
- id: I4
  severity: low
  category: inconsistency
  summary: docs/design/slice-1-contracts/README.md:49 says 213 vectors; no WP owns that file, so it stays stale after WP01 applies CR-5 (WP01 T010 already says to report it).
- id: I5
  severity: low
  category: terminology
  summary: plan.md names the CR-5 vector hc-register-other-bearers in http-common.json; the approved form, used by WP01/WP04/WP13/WP15, is id-register-other-bearer in vectors/identity.json.
- id: I6
  severity: low
  category: underspecification
  summary: "issue-matrix.json holds a row for #17, picked up from spec.md's 'post-plan round 1 #17' (a review-finding number, not a GitHub issue); it will need a not-applicable verdict before its owning WP can be approved."
---

## Specification Analysis Report

Mission `slice-1-walking-skeleton-01M8JYFF`. Inputs: spec.md, plan.md (the "Post-plan review
round 1/2" sections override earlier text), research.md, data-model.md, contracts/, tasks.md and
the WP01-WP15 prompts, and the project charter. Analysis only; no artifact was edited.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| I1 | Inconsistency | MEDIUM | plan.md:58, 700-708, 733-734, 790, 962, 1007 | 213/209 counts and "CR-5 proposed, not taken" predate the lead's CR-5 approval (214 vectors, 210 CI). | Amend plan.md with a dated line recording CR-5 as taken and the 214/210 counts. The WP01/WP15 prompts already say to read 209 as "every CI vector (210 with CR-5)" and not to hard-code it, so implementation is not misled. |
| I2 | Inconsistency | MEDIUM | spec.md:14, 241 (SC-002), 257-264, C-002 | SC-002's measurable count (209) and the Assumptions/C-002 text predate CR-5. | Amend SC-002 to "every CI vector (210 with CR-5)" and the Assumptions/C-002 to list CR-5 as taken, so acceptance checks the right number. |
| I3 | Inconsistency | LOW | research.md:144-145, 190; quickstart.md:18; contracts/README.md:14 | Same stale counts / CR-5 status in supporting docs. | Fold into the I1/I2 amendment. |
| I4 | Inconsistency | LOW | docs/design/slice-1-contracts/README.md:49 | Frozen-package README says 213 vectors; no WP owns it. | Report it in the PR text (WP01 T010 already flags it); a follow-up change, not part of this mission's ownership. |
| I5 | Terminology | LOW | plan.md:790-797 vs tasks/WP01-freeze-interfaces.md:223-225, 709 | CR-5 vector named differently (id and file) in plan vs WPs. | WP01's form is authoritative (lead-approved); fold into the I1 amendment. |
| I6 | Underspecification | LOW | issue-matrix.json row `#17`; spec.md:16, 27 | Review-finding number picked up as an issue citation. | Record it `not-applicable` at WP review time, or write the spec's citation as "round 1 finding 17". |

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 server-operations | Yes | WP10 | |
| FR-002 request-pipeline | Yes | WP02, WP10 | |
| FR-003 one-envelope | Yes | WP01, WP02 | |
| FR-004 retry-keys | Yes | WP03, WP10 | |
| FR-005 expiry-rules-restart-floor | Yes | WP06, WP09, WP10 | |
| FR-006 identity | Yes | WP04 | |
| FR-007 governance-and-project | Yes | WP04 | |
| FR-008 join-flow-and-sessions | Yes | WP05, WP06 | |
| FR-009 messaging-and-work | Yes | WP07, WP08 | |
| FR-010 roster | Yes | WP08 | |
| FR-011 stall-alerts | Yes | WP09 | |
| FR-012 observations-and-health | Yes | WP09, WP10 | |
| FR-013 cli | Yes | WP11, WP12 | |
| FR-014 local-operations | Yes | WP03, WP13 | controller run's serving side in WP10 |
| FR-015 wake-channel | Yes | WP12, WP14 | |
| FR-016 seams-and-unsupported | Yes | WP01, WP04, WP05, WP13 | |
| FR-017 n1-decision | Yes | WP01, WP06, WP08, WP09 | |
| FR-018 n4-lock-mode | Yes | WP02, WP11 | |
| FR-019 n6-live-session-join | Yes | WP01, WP05, WP12 | |
| FR-020 mission-state-opaque | Yes | WP08 | |
| FR-021 live-check-runbook | Yes | WP15 | |
| NFR-001 size-gate | Yes | WP01 | |
| NFR-002 linked-modules | Yes | WP01 | |
| NFR-003 three-os-ci | Yes | WP15 | |
| NFR-004 hygiene | Yes | WP15 | |
| NFR-005 no-network-in-tests | Yes | WP13 | |
| NFR-006 vector-pass-rate | Yes | WP15 | |
| NFR-007 import-graph | Yes | WP01 | |
| SC-001 .. SC-007 | Yes | WP01, WP08, WP15 | SC-002's count is stale (I2) |

**Charter Alignment Issues:** none. Contracts first (P2) holds: WP01 applies the approved
contract changes and validates the package before any implementation. One writer (P3) and the
mission-state boundary are carried by C-006, FR-020 and SC-006. Size, module and import gates
(P8, P12) are NFR-001/002/007. The review rule (different implementer and reviewer models, capped
rounds) is in C-005 and the WP01 interface review gate. The live-check runbook (FR-021) is generic,
in line with the hygiene rule on machine-specific runbooks.

**Unmapped Tasks:** none. No owned file is claimed by two WPs. Constraints C-001, C-003, C-004
and C-005 are cross-cutting and named by no single WP, which is expected.

**Metrics:**

- Total Requirements: 28 (21 FR, 7 NFR), plus 7 SC and 7 C
- Total Tasks: 15 work packages, 92 subtasks (T001-T092)
- Coverage %: 100 (28 of 28 requirements have at least one WP)
- Ambiguity Count: 0 (no unresolved placeholders in spec, plan or tasks)
- Duplication Count: 0
- Critical Issues Count: 0

### Next Actions

- No CRITICAL or HIGH findings: implementation may proceed.
- Before acceptance, amend spec.md SC-002 and plan.md for CR-5 (I1, I2) through a dated
  in-mission correction, so mission acceptance checks the 210 CI count; fold I3 and I5 into the
  same pass. Note that editing the planning inputs makes this report stale and needs a fresh
  `/spec-kitty.analyze`.
- I4: record the README count in the PR text. I6: give the `#17` row a not-applicable verdict at
  review time.
