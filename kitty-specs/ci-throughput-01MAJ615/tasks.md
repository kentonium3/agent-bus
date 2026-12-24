# Work Packages: CI throughput

**Mission** `ci-throughput-01MAJ615`. Planning base and merge target are `feat/ci-throughput`. The completed feature goes into `main` through one final PR.

**Inputs and prerequisites.** [Specification](spec.md), [approved plan](plan.md), [research](research.md), [data model](data-model.md), [job contract](contracts/jobs.md) and [quickstart](quickstart.md).

**Tests.** Each package starts with an observable red control and retains a positive control. Run local Go gates with `nice -n 19 env GOMAXPROCS=8` and no live agent-bus server. All hosted operations belong to the orchestrator. Implementers never push.

## Subtask Format: `[Txxx] [P?] Description`

Reference rows map tasks to prompts. `[P]` identifies work that can proceed in a separate file alongside another package. Keep the test-first sequence within a package. Progress and review feedback belong in the mission event log.

## Path Conventions

Owned files are literal repository-relative paths. New files are declared in `create_intent`. WP06 owns planning artifacts. The orchestrator records early probe decisions in the mission contract. Worktrees are allocated per finalized lane.

## Work Package WP01: A · Native shard execution (Priority: P1)

**Goal**: Partition the full expectation set and publish observed worker outcomes.  
**Independent Test**: The no-flag gate still runs whole. An exclusion-only shard executes no cases. Removing an expected pass prevents publication.  
**Prompt**: [WP01-native-shards.md](tasks/WP01-native-shards.md)  
**Requirement Refs**: FR-003, FR-004, FR-005, NFR-001, C-003, SC-002, SC-003

### Included Subtasks

T001 [P] Write failing shard and publication tests (WP01)
T002 [P] Partition the complete expectation map (WP01)
T003 [P] Integrate shard selection before running cases (WP01)
T004 [P] Publish classified worker evidence (WP01)
T005 [P] Demonstrate worker parity and preserve baseline behavior (WP01)

### Implementation Notes

Write fixtures, assign deterministic weights, then integrate classification, result writing and migration ownership.

### Parallel Opportunities

May start with WP02 and WP03. WP02 exclusively owns the existing exclusion test.

### Dependencies

None.

### Risks & Mitigations

An empty runner filter runs everything. Check the exclusion-only branch.

## Work Package WP02: B · Independent shard verifier (Priority: P1)

**Goal**: Verify each native OS from its frozen inventory and its latest slot outcomes.  
**Independent Test**: A passing mixed-attempt capture turns red on an equal-count duplicate or a latest failed retry.  
**Prompt**: [WP02-shard-verifier.md](tasks/WP02-shard-verifier.md)  
**Requirement Refs**: FR-003, FR-004, NFR-002, C-003, SC-003

### Included Subtasks

T006 [P] Write a failing black-box reducer matrix (WP02)
T007 [P] Give the approved exclusion pairs one home (WP02)
T008 [P] Enumerate expected active IDs independently (WP02)
T009 [P] Verify the latest slot records and command status (WP02)
T010 [P] Prove failures are observable to workflow callers (WP02)

### Implementation Notes

Use synthetic workers and independent inventory enumeration. Share only the approved exclusion data.

### Parallel Opportunities

May start with WP01 and WP03. It consumes the published contract through fixtures.

### Dependencies

None.

### Risks & Mitigations

A count can conceal a substitution. Compare IDs and dispositions.

## Work Package WP03: C · Base selector (Priority: P1)

**Goal**: Select whole families for eligible prose or test-only changes.  
**Independent Test**: All four replay fixtures yield their expected seven named values. Unknown inputs and production edits run full.  
**Prompt**: [WP03-base-selector.md](tasks/WP03-base-selector.md)  
**Requirement Refs**: FR-006, FR-007, FR-008, FR-011, NFR-003, SC-004, SC-005, SC-007

### Included Subtasks

T011 [P] Establish failing CLI and replay fixtures (WP03)
T012 [P] Read both Git comparisons without losing paths (WP03)
T013 [P] Classify prose and ordinary test files (WP03)
T014 [P] Resolve direct tested roots and active driver owners (WP03)
T015 [P] Emit the CLI decision and enforce standard-library imports (WP03)
T016 [P] Prove fallback and hand off the interface (WP03)

### Implementation Notes

Start with temporary two-parent Git repos. Classify both diffs, direct tested owners, active drivers and reader edges.

### Parallel Opportunities

May start with WP01 and WP02. Supply the root table as fixture data until WP04 lands.

### Dependencies

None.

### Risks & Mitigations

A missing base, driver or source reader can silently omit work. Prove conservative fallback.

## Work Package WP04: D1 · Full workflow and early probes (Priority: P1)

**Goal**: Wire full-only CI, nine workers, three reducers and full scheduled/manual events.  
**Independent Test**: Deleting a test command fails the drift test. A failed selector starts all nine slots. The orchestrator supplies early cancellation and name receipts.  
**Prompt**: [WP04-full-workflow.md](tasks/WP04-full-workflow.md)  
**Requirement Refs**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-009, NFR-001, NFR-002, C-001, C-002, C-003, SC-001, SC-002, SC-003, SC-006

### Included Subtasks

T017 Write the red workflow conformance cases (WP04)
T018 Reconcile the family roots with executable commands (WP04)
T019 Extract the native slice-1 worker (WP04)
T020 Wire nine calls and three OS reducers (WP04)
T021 Add full scheduled and manual events (WP04)
T022 Run the early hosted probes through the orchestrator (WP04)
T023 Lock the proven status function and hand off (WP04)

### Implementation Notes

Move the native gate with its diagnostics, verify command/root matches both ways, then settle the waiting-row and slot-call predicate.

### Parallel Opportunities

May proceed while WP03 finishes. Owns CI wiring until handoff.

### Dependencies

WP01, WP02.

### Risks & Mitigations

Implicit upstream success may skip every slot. Capture all 20 names and judge the 19 CI-owned cancellation outcomes.

## Work Package WP05: D2 · Selection, guards and verdicts (Priority: P1)

**Goal**: Enable validated main-target omissions while retaining all required names.  
**Independent Test**: Crossed outputs trigger full work. Suppressing a new step on a selected row fails its named check.  
**Prompt**: [WP05-selection-workflow.md](tasks/WP05-selection-workflow.md)  
**Requirement Refs**: FR-006, FR-007, FR-008, FR-009, FR-010, FR-011, NFR-003, C-002, SC-004, SC-005, SC-006, SC-007

### Included Subtasks

T024 Write the red selection integration cases (WP05)
T025 Enforce the event and self-edit preflight (WP05)
T026 Validate and publish seven family outputs (WP05)
T027 Wire the native guards and slice-1 decisions (WP05)
T028 Invert the step verdict (WP05)
T029 Verify full fallback and hand off hosted controls (WP05)

### Implementation Notes

Wire the inline preflight and publisher, then compute one own-family guard per job and check all prior step outcomes.

### Parallel Opportunities

Sole CI workflow owner after WP04.

### Dependencies

WP03, WP04.

### Risks & Mitigations

Expression coercion can silently authorize a skip. Validate exact named strings and reuse the D1-proven scheduling predicate.

## Work Package WP06: E · Hosted evidence and operating notes (Priority: P1)

**Goal**: Demonstrate actual job scopes, completeness, speed and the main safety net.  
**Independent Test**: The receipt checks reject missing slots, a 2,401-second maximum or a displaced main tip and pass with authentic qualifying evidence.  
**Prompt**: [WP06-hosted-evidence.md](tasks/WP06-hosted-evidence.md)  
**Requirement Refs**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-009, FR-010, FR-011, NFR-001, NFR-002, NFR-003, C-001, C-002, C-003, C-004, SC-001, SC-002, SC-003, SC-004, SC-005, SC-006, SC-007

### Included Subtasks

T030 Establish the acceptance record and its red controls (WP06)
T031 Demonstrate reduced, full and retargeted PRs (WP06)
T032 Verify complete shards, partial retries and native timings (WP06)
T033 Apply the main merge gate and publish pre-shipping evidence (WP06)
T034 Record the post-landing rollout handoff (WP06)

### Implementation Notes

Implementer prepares fixture diffs and offline comparisons. Orchestrator runs probes and publishes receipts. Project lead owns the post-landing observations.

### Parallel Opportunities

Freeze the candidate before comparing hosted runs.

### Dependencies

WP05.

### Risks & Mitigations

Record native setup-inclusive times separately from queue delays. Tie every observation to its run ID, attempt and tested SHA.

## Dependency & Execution Summary

```text
WP01 + WP02 → WP04
WP03 + WP04 → WP05 → WP06
```

WP01, WP02 and WP03 start in parallel. WP04 hands sole workflow ownership to WP05. Only the existing `ci.yml` and `internal/buildgate/gates_test.go` have sequential shared ownership. This follows the owner’s explicit sequential-ownership exception to the task runbook’s general no-overlap rule. Packages that can run at the same time have disjoint files.

WP01–WP06 cover the required scope. Kent dropped F on 2026-12-23 (relayed by the project lead), so there is no WP07. No reduction ships until the external main concurrency fix (see #357) is on main and three overlapping main pushes have each finished full verification. After landing and before first rollout, the project lead owns a real scheduled and a manual full receipt.

## Requirements Coverage Summary

| Requirement ID | Covered by work packages |
|---|---|
| FR-001 | WP04, WP06 |
| FR-002 | WP04, WP06 |
| FR-003 | WP01, WP02, WP04, WP06 |
| FR-004 | WP01, WP02, WP04, WP06 |
| FR-005 | WP01, WP04, WP06 |
| FR-006 | WP03, WP05, WP06 |
| FR-007 | WP03, WP05, WP06 |
| FR-008 | WP03, WP05, WP06 |
| FR-009 | WP04, WP05, WP06 |
| FR-010 | WP05, WP06 |
| FR-011 | WP03, WP05, WP06 |
| NFR-001 | WP01, WP04, WP06 |
| NFR-002 | WP02, WP04, WP06 |
| NFR-003 | WP03, WP05, WP06 |
| C-001 | WP04, WP06 |
| C-002 | WP04, WP05, WP06 |
| C-003 | WP01, WP02, WP04, WP06 |
| C-004 | WP06 |
| SC-001 | WP04, WP06 |
| SC-002 | WP01, WP04, WP06 |
| SC-003 | WP01, WP02, WP04, WP06 |
| SC-004 | WP03, WP05, WP06 |
| SC-005 | WP03, WP05, WP06 |
| SC-006 | WP04, WP05, WP06 |
| SC-007 | WP03, WP05, WP06 |

## Subtask Index (Reference)

| Subtask ID | Summary | Work Package | Priority | Parallel? |
|---|---|---|---|---|
| T001 | Write failing shard and publication tests | WP01 | P1 | [P] |
| T002 | Partition the complete expectation map | WP01 | P1 | [P] |
| T003 | Integrate shard selection before running cases | WP01 | P1 | [P] |
| T004 | Publish classified worker evidence | WP01 | P1 | [P] |
| T005 | Demonstrate worker parity and preserve baseline behavior | WP01 | P1 | [P] |
| T006 | Write a failing black-box reducer matrix | WP02 | P1 | [P] |
| T007 | Give the approved exclusion pairs one home | WP02 | P1 | [P] |
| T008 | Enumerate expected active IDs independently | WP02 | P1 | [P] |
| T009 | Verify the latest slot records and command status | WP02 | P1 | [P] |
| T010 | Prove failures are observable to workflow callers | WP02 | P1 | [P] |
| T011 | Establish failing CLI and replay fixtures | WP03 | P1 | [P] |
| T012 | Read both Git comparisons without losing paths | WP03 | P1 | [P] |
| T013 | Classify prose and ordinary test files | WP03 | P1 | [P] |
| T014 | Resolve direct tested roots and active driver owners | WP03 | P1 | [P] |
| T015 | Emit the CLI decision and enforce standard-library imports | WP03 | P1 | [P] |
| T016 | Prove fallback and hand off the interface | WP03 | P1 | [P] |
| T017 | Write the red workflow conformance cases | WP04 | P1 | — |
| T018 | Reconcile the family roots with executable commands | WP04 | P1 | — |
| T019 | Extract the native slice-1 worker | WP04 | P1 | — |
| T020 | Wire nine calls and three OS reducers | WP04 | P1 | — |
| T021 | Add full scheduled and manual events | WP04 | P1 | — |
| T022 | Run the early hosted probes through the orchestrator | WP04 | P1 | — |
| T023 | Lock the proven status function and hand off | WP04 | P1 | — |
| T024 | Write the red selection integration cases | WP05 | P1 | — |
| T025 | Enforce the event and self-edit preflight | WP05 | P1 | — |
| T026 | Validate and publish seven family outputs | WP05 | P1 | — |
| T027 | Wire the native guards and slice-1 decisions | WP05 | P1 | — |
| T028 | Invert the step verdict | WP05 | P1 | — |
| T029 | Verify full fallback and hand off hosted controls | WP05 | P1 | — |
| T030 | Establish the acceptance record and its red controls | WP06 | P1 | — |
| T031 | Demonstrate reduced, full and retargeted PRs | WP06 | P1 | — |
| T032 | Verify complete shards, partial retries and native timings | WP06 | P1 | — |
| T033 | Apply the main merge gate and publish pre-shipping evidence | WP06 | P1 | — |
| T034 | Record the post-landing rollout handoff | WP06 | P1 | — |
