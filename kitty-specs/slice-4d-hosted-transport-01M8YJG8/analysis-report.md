---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: slice-4d-hosted-transport-01M8YJG8
mission_id: 01M8YJG8DHJ5W61GW7ZVGZMG5H
generated_at: '2026-12-04T08:14:28.618366+00:00'
analyzer_agent: codex:gpt-6.2-astra
input_artifacts:
  spec.md:
    path: .worktrees/slice-4d-hosted-transport-01M8YJG8-coord/kitty-specs/slice-4d-hosted-transport-01M8YJG8/spec.md
    sha256: 16c36d1ba51c771f139bb654d151538c6042c9db33675e4fe10d4cb7c3dd52f4
  plan.md:
    path: .worktrees/slice-4d-hosted-transport-01M8YJG8-coord/kitty-specs/slice-4d-hosted-transport-01M8YJG8/plan.md
    sha256: ad829dd5f9c171ff3b3318e1bc827546adaa7ea88e84eccccbfa0133bbe7fe66
  tasks.md:
    path: .worktrees/slice-4d-hosted-transport-01M8YJG8-coord/kitty-specs/slice-4d-hosted-transport-01M8YJG8/tasks.md
    sha256: d6b21cbd119ce01dfa7aa5e3ef918239d1904c5c123aacb1f514158ea50a1198
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: blocked
issue_counts:
  low: 1
  high: 1
  medium: 1
  critical: 0
  info: 0
findings:
- id: I16
  severity: high
  category: inconsistency
  summary: The 4d task manifest still assigns T029 to WP05, and the quickstart still gates 4d acceptance on the live run transferred to 4e.
- id: I13
  severity: medium
  category: inconsistency
  summary: The quickstart still checks the step-3 size ceilings and would reject the final measurements accepted by the lead.
- id: I12
  severity: low
  category: inconsistency
  summary: The frozen lost-reply vector title still claims hook-return coverage that its note assigns to WP04.
---

## Specification Analysis Report

Run 11 confirms that amended SC-004, the plan’s scope ruling and the WP05 amendment agree. Slice 4d proves the hosted path offline through five managed vectors for both providers. Slice 4e owns the live harness, its offline barrier rehearsal, Kent’s live run and SC-004 completion. The generated task assignment and acceptance instructions still conflict with that decision.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|---|---|---|---|---|---|
| I16 | Inconsistency | HIGH | `spec.md:96–97`, `plan.md:136,171`, `wps.yaml:174–176,204`, `tasks.md:51–58`, `WP05:167,185`, `quickstart.md:119–133` | The scope ruling leaves T023–T028 in WP05. Its manifest and generated outline still assign T029 and the live harness files to 4d. The quickstart still places the live run before acceptance. A driver following those instructions would hold 4d open for a 4e deliverable. | Reconcile the WP05 manifest through the workflow and regenerate `tasks.md`. Identify the live procedure and its acceptance gate as 4e work. |
| I13 | Inconsistency | MEDIUM | `plan.md:169`, `WP05:155,171`, `quickstart.md:113` | The final ruling accepts 914 product lines, 2,147 test and support lines, and 3,061 overall. The standalone quickstart still directs verification against 1,460 test lines and 2,380 overall. The accepted result exceeds both figures. | Make the quickstart’s integrated size check use the final ruling and its component-gate formula. |
| I12 | Inconsistency | LOW | Lane-a `docs/design/slice-4-contracts/vectors/hosted.json:5974,5978`, `WP05:197` | The frozen `hc-launch-lost-reply` title still claims hook-return coverage. Its note describes process interruption and concurrent reopen. WP04 T022 owns the confirmed and uncertain hook-return cases. This finding persists from run 10. | Align the vector title with its frozen note through WP01’s contract and pin workflow. |

The run-10 fixes for **I15** and **C4** hold. The plan explicitly permits representative T022 interruption and changed-input rows while retaining the individually required security and wire checks. T026 now requires unowned and failed receipts to reach the ownership check with the hook installed, for both providers, with zero T3 calls. The epoch-pin rule and the separate ownership of hook-return and barrier-rehearsal tests also remain intact. (`plan.md:58–60,83`, `WP04:147–149`, `WP05:149,167,182,197`)

The WP05 ruling identifies the implementers and authorizes the cross-WP file edits. It also records exactly which restore check was dropped. The cited component tests cover fence contention and coordinator handling. The combined end-to-end assertion that restore returns `busy` and leaves the pairing leaf present remains unverified. (`WP05:169–175`)

### Coverage Summary Table

| Requirement Key | Has Task? | Task IDs | Notes |
|---|---|---|---|
| FR-001–FR-003 | Yes | T002, T006–T008, T011–T015, T021, T025 | Discovery, pairing, credential binding and authenticated RPC |
| FR-004–FR-005 | Yes | T008–T010, T019–T022, T024–T025 | Provider eligibility, create-only payload and reply validation |
| FR-006–FR-007 | Yes | T017–T022, T024, T026 | Durable caller identity, epoch fencing, exact replay and projection |
| FR-008–FR-009 | Yes | T001–T005, T010, T017, T022–T026, T028 | Frozen vectors, recovery, closed admission and same-fixture positive controls |
| NFR-001 | Yes | T007, T011–T015, T025 | Credential protection, scanner controls, snapshot exclusion and restore |
| NFR-002 | Yes | T011, T016, T022, T027–T028 | Component measurement and build gates. I13 affects the written acceptance check. |
| C-001–C-005 | Yes | T001–T028 in 4d, T029 in 4e | The operator gate remains attached to live execution. I16 affects its recorded slice assignment. |

### Metrics

| Metric | Count |
|---|---:|
| Functional and non-functional requirements | 11 |
| Requirements with a mapped task | 11 of 11 (100%) |
| Additional numbered constraints mapped | 5 of 5 |
| Subtasks | 29 listed, 28 in 4d, 1 transferred to 4e |
| Unmapped tasks | 0 |
| Ambiguity findings | 0 |
| Duplication findings | 0 |
| Charter alignment issues | 0 |
| Critical issues | 0 |

### Next Actions

Record run 11. Reconcile T029’s assignment and the live acceptance instructions before re-claiming WP05, then refresh the analysis against the corrected planning artifacts.
