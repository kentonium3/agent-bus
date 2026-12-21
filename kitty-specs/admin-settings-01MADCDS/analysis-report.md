---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: admin-settings-01MADCDS
mission_id: 01MADCDSJ659S1RY0ZVXPFYM3A
generated_at: '2026-12-21T23:26:19.578500+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/admin-settings-01MADCDS-coord/kitty-specs/admin-settings-01MADCDS/spec.md
    sha256: 3573523953a6d8fe1e1f35af457536300d5f984f93a2adbd243fb8741d165adc
  plan.md:
    path: .worktrees/admin-settings-01MADCDS-coord/kitty-specs/admin-settings-01MADCDS/plan.md
    sha256: 3cd126522aed88db4f5edf3d8662595ed3cb92f1211c96932bfa2f36299475b9
  tasks.md:
    path: .worktrees/admin-settings-01MADCDS-coord/kitty-specs/admin-settings-01MADCDS/tasks.md
    sha256: 5fa5bd2bffba7c09f4a738ba03fb4a599e8e96c5e486e0a4d3d8c066d3caa50d
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: blocked
issue_counts:
  critical: 1
  low: 2
  high: 1
  medium: 3
  info: 0
findings:
- id: D1
  severity: critical
  category: charter
  summary: The restore record is a new on-disk surface, but no artifact or package gives it a versioned JSON schema (charter P2).
- id: F1
  severity: high
  category: inconsistency
  summary: WP02's surface test covers the MCP schemas, which still contain the program floors until WP05 removes them, so WP02 can't pass.
- id: F2
  severity: medium
  category: inconsistency
  summary: WP02 points at the wrong directory for the skill text.
- id: F3
  severity: medium
  category: inconsistency
  summary: NFR-003 cites the design's Step 2 table, which lead decision 1 replaced with the table in data-model.md.
- id: C1
  severity: medium
  category: underspecification
  summary: User Story 6 needs version 1, 2 and 3 exports converted; WP05 names only an old export.
- id: E1
  severity: low
  category: coverage
  summary: The two help lists and the surface classes have no contract text assigned to a package.
- id: F4
  severity: low
  category: inconsistency
  summary: The plan orders IC-02 after IC-01, while tasks.md starts WP01 first. tasks.md states the reason.
---

## Specification Analysis Report

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| D1 | Charter | CRITICAL | plan.md AD-7, data-model.md "Related files", WP11 | `restore.pending.json` has no schema | WP11 adds the schema before the behaviour |
| F1 | Inconsistency | HIGH | WP02, WP05, plan.md IC-10 | The MCP bundle still has `program_floors`, `lead_absent_seconds` and `commitment_unresponsive_windows` | WP02 covers skill, help and commands. WP05 adds the MCP part when it removes floors |
| F2 | Inconsistency | MEDIUM | WP02 "Context" | The skill text is in `internal/install/skills/` | Correct the path |
| F3 | Inconsistency | MEDIUM | spec.md NFR-003 | It cites a table that amendment A-1 replaced | Cite data-model.md |
| C1 | Underspecification | MEDIUM | spec.md User Story 6, WP05 | Versions 1 and 3 aren't named as converter inputs | Name them in WP05 |
| E1 | Coverage | LOW | WP02, WP03 | No package owns the contract text for help and classes | Add it to WP03 |
| F4 | Inconsistency | LOW | plan.md IC-02, tasks.md "Order" | Different start order | None needed |

**Coverage Summary:** all 27 functional and 6 non-functional requirements have a package. C-006 and the rebase are the orchestrator's; C-008 to C-010 are process rules carried by the prompts.

**Charter Alignment Issues:** D1.

**Unmapped Tasks:** none.

**Metrics:** 33 requirements, 69 tasks, 100% coverage, 0 ambiguities, 0 duplications, 1 critical issue.

Analysed by Claude Opus 5.6, which also wrote the artifacts. This is a consistency check, not an independent review.
