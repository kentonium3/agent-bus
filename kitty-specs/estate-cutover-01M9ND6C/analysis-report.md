---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: estate-cutover-01M9ND6C
mission_id: 01M9ND6CTP4XXYX8Z5AKT1XE61
generated_at: '2026-12-12T19:35:33.915585+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/estate-cutover-01M9ND6C-coord/kitty-specs/estate-cutover-01M9ND6C/spec.md
    sha256: 0c5163d9c6e85c2238a7576d620a6f8f6f24b1640ec01899ccc9f3b01ccaa3ff
  plan.md:
    path: .worktrees/estate-cutover-01M9ND6C-coord/kitty-specs/estate-cutover-01M9ND6C/plan.md
    sha256: a425fe63d65677285922bf99778f0c8161743e32feeb586d58e4786f6d05cc47
  tasks.md:
    path: .worktrees/estate-cutover-01M9ND6C-coord/kitty-specs/estate-cutover-01M9ND6C/tasks.md
    sha256: 72b355a884dd9ed591c16ff4f8e9fe9001b5ecf8354c0a32ef6d3c58a49e794a
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  low: 10
  high: 0
  medium: 1
  critical: 0
  info: 0
findings:
- id: I1
  severity: low
  category: inconsistency
  summary: Rehearsal timing is fixed by the dated quickstart notes and WP08 T038 (rehearsal on the T037 candidate, before the PR), but quickstart's rehearsal body and plan.md's schedule still say 'merged tranche-1 PR', and the WP08 DoD still names only SC-006(a, b).
- id: I4
  severity: low
  category: inconsistency
  summary: Sanctioned cross-WP edits (WP02 to gates_test.go serverEdges; WP08 to freeze.md, freeze-rows.txt, both surfaces.md, and now WP07's docs/design/fresh-start.md step 7) lie outside the editing WP's owned_files and lanes.json write_scope; tool enforcement is unverified for WP08.
- id: I5
  severity: low
  category: inconsistency
  summary: Active spec text and meta.json purpose fields still carry watchdog, observer and 'installation' wording after both amendments (title, intent summary, two edge cases, NFR-001's watchdog and observation clauses, 'Watchdog is repointed' assumption, purpose_context).
- id: I6
  severity: low
  category: inconsistency
  summary: data-model.md keeps the tranche-2 observer entities and the 'observer' line in Admits as active text, marked only 'tranche 2'.
- id: I7
  severity: medium
  category: inconsistency
  summary: WP01's slice-6 surfaces.md lists 'install skill' in the install Commands table and documents it as a current command, and freeze row D89 names TestInstallSkill as the owning check; after the deferral the shipped binary has neither, and no follow-on marker is in the public contract text.
- id: I8
  severity: low
  category: inconsistency
  summary: data-model.md 'Skill installation target (tranche 1)' and 'WP06 embeds and renders' text was not covered by the evening corrections and still reads as this mission's scope.
- id: C3
  severity: low
  category: coverage
  summary: agent-bus#173 to agent-bus#176 are cited throughout, but the mission has no issue-matrix rows for them (non-gating heads-up).
- id: A1
  severity: low
  category: ambiguity
  summary: NFR-006 (about 800 to 1,500 added lines) has no pass or fail edge; after the deferral tranche 1 expects about +30 to +125, and an under-run needs no action.
- id: U1
  severity: low
  category: underspecification
  summary: "acceptance-matrix.json is auto-generated: every criterion reads 'TODO: replace with a real acceptance criterion', it lists only FRs (no NFR or SC rows), and it still has an FR-002 row for a requirement this mission no longer owns."
- id: U3
  severity: low
  category: underspecification
  summary: Canceled WP06's frontmatter still carries requirement_refs FR-002, NFR-002 and SC-002, which spec.md now defines only as moved text; acceptance or requirement-mapping tooling may flag the dangling refs.
- id: G2
  severity: low
  category: charter
  summary: The cutover installs the skill by a hand-run plain-copy assembly, a mechanical step the design rule says becomes a command; it is a dated deferral under the lead's 19:04Z ruling and Kent's D5, with the command in the follow-on, but no charter-amendment note is cited.
---

## Specification Analysis Report

Mission `estate-cutover-01M9ND6C`, tranche 1, re-run on 2026-12-12 (evening) against the coord worktree with the dated corrections "Correction 2026-12-12 (evening), per the lead's ruling 19:04Z (WP06 deferred)" applied, before they are committed. Analyst: Claude Opus 5.5 (subagent; not the tasks author's session). Non-remediating. Structural verdict `ready`: no high or critical finding.

Lane state at analysis (status.json): WP02, WP03, WP04, WP05 and WP07 approved; WP01 planned (review cycle 1, changes requested); WP06 canceled; WP08 planned.

**Closed by the evening corrections:** the deferral gaps in WP08 (merge set, T035 size expectations, T038 step 2, T039 limitation, NFR-001 evidence, the fresh-start step 7 sanctioned edit, branch strategy); quickstart rehearsal step 2 and the `TestInstallSkill` offline row (a plain-copy assembly now replaces them); spec User Story 2, its independent test, the FR-002 owning-verification bullet, the skill-target edge case, the "Skill installation target" entity and NFR-001's installer clause; the tasks.md WP06 passages (section, T024-T030, critical path, WP08 dependency line, WP05 references); the plan.md and research.md FR-002, ED-11, old WP07 row, test-budget row, installer limitation and R-8; and the install-skill contract status line.

**Resolved since the previous recorded report (2026-12-12 16:16Z):** U2 (install-skill contract step numbering versus WP06) and G1 (the P2 deviation for the `TestInstallSkill` Go fixture) both moved to the follow-on mission with FR-002 and no longer apply here.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| I1 | Inconsistency | LOW | quickstart.md "Isolated rehearsal, tranche 1" body; plan.md "Schedule, tranche 1" and "Critical path"; WP08 Definition of Done | The dated quickstart notes and WP08 T038 put the rehearsal on the T037 candidate, before the PR; the quickstart body and plan still say "merged tranche-1 PR", and the DoD names only SC-006(a, b). The dated notes take precedence; T038 step 5 keeps an escape. | Optionally align the body sentence and the DoD line in a later dated note. |
| I4 | Inconsistency | LOW | WP02 "Sanctioned out-of-map edit" (T008); WP08 "Sanctioned out-of-map edits" plus its evening correction (f); lanes.json lane-b and the WP08 lane | Cross-WP hunks sit outside the editing WP's owned_files and write_scope. WP02's hunk has passed review (WP02 approved), so the ownership check accepted that one; WP08's four, now including WP07's `docs/design/fresh-start.md`, are not yet exercised. | Confirm at WP08 review that the ownership check accepts the hunks, and that `TestFR016` stays green after the fresh-start edit. |
| I5 | Inconsistency | LOW | spec.md title, intent summary, two edge cases, NFR-001, "Watchdog is repointed" assumption; meta.json purpose_context ("installation", "watchdog", "restricted observation"); checklists/requirements.md | Watchdog, observer and installation wording remains in active, non-declared text after both amendments. | Trim or mark as follow-on scope when the spec is next touched; meta.json changes go through the workflow. |
| I6 | Inconsistency | LOW | data-model.md observer sections and `Admits` observer line | Tranche-2 entities remain as active text, marked only "tranche 2". | Add a one-line dated follow-on note. |
| I7 | Inconsistency | MEDIUM | WP01 lane: `docs/design/slice-6-contracts/surfaces.md` (Commands table row and "Skill installation" section); `docs/design/slice-1-contracts/freeze.md` D89; contracts/install-skill.md (now marked contract-first) | After the deferral, the public slice-6 contract presents `install skill` as a command of the install family with no marker that it ships later, and D89 names `TestInstallSkill`, which this mission does not create. The same reasoning that gave WP08 the fresh-start step 7 edit (C-012, no command the binary lacks) applies to this text, but no correction covers it. The lead ruled that WP01 keeps the D89 contract; that ruling covers the contract, not the missing marker. No gate is known to fail (WP01's lane was green without WP06). | While WP01 is back in implementation (review cycle 1 changes requested), add one sentence to the slice-6 "Skill installation" section and to D89's check column: "contract-first; implemented in a later release; `TestInstallSkill` lands with it". Or have the lead rule that the unmarked text is acceptable. |
| I8 | Inconsistency | LOW | data-model.md "Participation skill" ("WP06 embeds and renders" context) and "Skill installation target (files on the operator's machine; tranche 1)" with its state table | data-model.md was not in the correction set and still describes the installer's targets, staging, backup and state transitions as tranche-1 scope. | Add a dated data-model note matching the plan amendment. |
| C3 | Coverage | LOW | artifacts citing agent-bus#173 to agent-bus#176 | No issue-matrix rows yet (non-gating). | Add rows at WP approval. |
| A1 | Ambiguity | LOW | spec.md NFR-006; WP08 T035 step 5 (evening correction b) | No pass or fail edge; tranche 1 now expects about +30 to +125 against an 800 to 1,500 two-tranche estimate. | Treat as an estimate; record the under-run in the lean audit. |
| U1 | Underspecification | LOW | acceptance-matrix.json | Placeholder criteria; no NFR or SC rows; an FR-002 row remains although FR-002 moved to the follow-on. | Fill before accept, and record FR-002 as moved through the workflow. |
| U3 | Underspecification | LOW | tasks/WP06-install-skill.md frontmatter (canceled WP) | requirement_refs FR-002, NFR-002 and SC-002 point at requirements this spec carries only as "Former" text. Frontmatter is registered text and is not edited here. | Check at accept that the requirement mapping ignores canceled WPs; otherwise surface it as a workflow finding. |
| G2 | Charter | LOW | charter "Design rules: Mechanical steps become commands"; quickstart.md evening note (plain-copy assembly); plan.md evening amendment | The cutover's skill install is a hand-run shell assembly rather than a command. It is a dated, owner-sanctioned deferral (lead 19:04Z under Kent's D5), and the follow-on supplies the command, so this is an observation, not a violation. | Cite the ruling in the PR body's known limitations (WP08 T039, evening correction d already adds the line). |

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 | Yes | T019-T023 (WP05) | Positive control in T022. WP05 approved. |
| FR-002 | Moved | - | Follow-on mission (evening amendment); WP06 and T024-T030 canceled. Contract kept by WP01 (T004). |
| FR-003 | Evidence only | T038 (WP08) | Private PR A. |
| FR-004 | Evidence only | T038 (WP08) | Private PR A. |
| FR-007 | Yes | T006-T009 (WP02) | |
| FR-008 | Yes | T010-T013 (WP03) | |
| FR-009 | Yes | T014-T018 (WP04) | |
| FR-010 | Yes | T001-T005 (WP01), T031-T034 (WP07) | Plus the WP08 fresh-start step 7 hunk. |
| NFR-001 | Yes | T023 (WP05), T038 step 3 (WP08) | Installer clause moved to the follow-on. |
| NFR-004 | Yes | T018 (WP04) | |
| NFR-005 | Yes | T012 (WP03) | |
| NFR-006 | Yes | T035 (WP08) | See A1. |
| SC-001 | Yes | T022 | |
| SC-003 | Evidence only | T038 | |
| SC-005 | Yes | WP02-WP04 checks, T039 step 3 | |
| SC-006 | Yes | T038 steps 2 and 3 | Step 2 now uses the plain-copy assembly. |
| C-001 to C-012 | Yes | Standing rules in each WP, plus T031, T035, T036, T038 | C-012 also served by the fresh-start step 7 edit. |

**Charter Alignment Issues:** none at MUST level. G2 is an observation.

**Unmapped Tasks:** none. T001 to T023 and T031 to T039 map to WPs; T024 to T030 are canceled with WP06.

**Metrics:**

- Total Requirements: 7 FR, 4 NFR, 12 C, 4 SC (FR-002, NFR-002 and SC-002 moved to the follow-on)
- Total Tasks: 32 active in 7 WPs (39 defined; T024-T030 canceled with WP06)
- Coverage %: 100 (active requirements with at least one task or evidence step)
- Ambiguity Count: 1
- Duplication Count: 0
- Critical Issues Count: 0

**Next Actions:** No critical or high findings; implementation may proceed. I7 (medium) is best folded into WP01's current rework or ruled on by the lead before WP08 renumbers D89. Fill acceptance-matrix.json before accept (U1, including the FR-002 row). The remaining low items wait for the mission review.
