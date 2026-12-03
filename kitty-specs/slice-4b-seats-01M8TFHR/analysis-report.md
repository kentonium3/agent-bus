---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: slice-4b-seats-01M8TFHR
mission_id: 01M8TFHR5ZNW2PSK19KPGN23CM
generated_at: '2026-12-02T04:44:29.525760+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/slice-4b-seats-01M8TFHR-coord/kitty-specs/slice-4b-seats-01M8TFHR/spec.md
    sha256: 8c38d6c16f9bfc394d599842bad06e65d5b2d566642b0bddf85baabd767d211d
  plan.md:
    path: .worktrees/slice-4b-seats-01M8TFHR-coord/kitty-specs/slice-4b-seats-01M8TFHR/plan.md
    sha256: 54a61dd5023fe22f6b19c46ebd509298514fc14dcf6db9ade6bfcd7e21c18bd6
  tasks.md:
    path: .worktrees/slice-4b-seats-01M8TFHR-coord/kitty-specs/slice-4b-seats-01M8TFHR/tasks.md
    sha256: 9be90867dea846206f807347b5b9c4caaba2c6e1edf9d1f4f09298268b23c33f
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  high: 0
  medium: 3
  low: 1
  critical: 0
  info: 0
findings:
- id: C1
  severity: medium
  category: coverage
  summary: Stop tests cover a late result, but do not exercise a retry of the original stop after its reply is lost and a replacement starts.
- id: C2
  severity: medium
  category: coverage
  summary: Deadline coverage does not explicitly prove that a starting seat becomes uncertain after the waiting CLI exits.
- id: U1
  severity: medium
  category: underspecification
  summary: The occupied-seat decision table does not assign a result to a fresh live probe and fresh readiness when the bound lease has expired but the seat still reads ready.
- id: I1
  severity: low
  category: inconsistency
  summary: The requirement matrix cites T011 for WP02 size evidence and omits T012, which actually measures the component deltas.
---

## Specification Analysis Report

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|---|---|---|---|---|---|
| C1 | Coverage | MEDIUM | `spec.md:64`, `plan.md:106`, `WP01:T003`, `WP03:T017` | The late-stop case delivers an old report after replacement. It does not exercise the earlier local side effect on retry. If the first stop commits and its reply is lost, repeating the initial seat lookup could select the replacement before the server sees the original key. The plan already requires the replacement to survive replay. | Exercise the same logical stop twice with a lost reply and a ready replacement between calls. Assert zero stop invocations against the replacement and verify its lease remains live. |
| C2 | Coverage | MEDIUM | `spec.md:60`, `plan.md:103`, `WP02:T008–T009`, `WP03:T017` | The tasks cover the deadline while a CLI waits and the responses for a seat already in uncertainty. They do not explicitly exercise the transition after that CLI exits. A seat left in `starting` would return `busy` to a fresh key past the deadline. | Exit the waiter, advance past the deadline, and exercise the normal server expiry path. Verify pure status reports `uncertain` with the original launch ID, the owner key remains `busy`, and a fresh key gets `could_not_check`. |
| U1 | Underspecification | MEDIUM | `spec.md:60`, `plan.md:110–125`, `WP02:T008` | A current lease is required for `unchanged`. If the lease has just expired, the stored seat still reads `ready`, and both probe and readiness are fresh and positive, none of the ready-seat rows gives the response. T008 calls for a lease-boundary test without specifying its expected result. | State the expected result at lease expiry before the sweep runs, and use it in the T008 boundary test. |
| I1 | Inconsistency | LOW | `tasks.md:33`, `tasks.md:135`, `WP02:T011–T012` | The NFR-001 row points to the format-3 reopen subtask. T012 explicitly measures WP02 component deltas but appears in no requirement row. The work itself has an owner. | Reference T012 in the NFR-001 row and retain T011 under FR-016 for reopen evidence. |

**Coverage Summary Table:**

Task ranges are inclusive. “Yes” means the requirement has at least one implementing or verifying subtask. C1, C2 and U1 identify limits of that coverage.

| Requirement Key | Has Task? | Task IDs | Notes |
|---|---|---|---|
| FR-001 · Configure seats | Yes | WP01 T002 · WP02 T007 · WP03 T015 | Keyed configuration, first workspace approval and removal guards. |
| FR-002 · Set and release holds | Yes | WP02 T007, T009 · WP03 T015 · WP04 T020–T022 | Epoch replay, state transitions and downstream hold checks. |
| FR-003 · Apply current evidence | Yes | WP01 T002–T004 · WP02 T009 · WP03 T017 · WP05 T026 | Matching launch and epoch, unapplied stale reports, live recovery and release evidence. |
| FR-004 · Read and reconcile status | Yes | WP01 T002 · WP02 T007 · WP03 T015, T017 | Scoped pure GET and operator probe, keyed report and readback. |
| FR-005 · Start and reserve | Yes | WP01 T002–T004 · WP02 T008–T009 · WP03 T015–T017 · WP05 T027 | Reservation, capacity and occupied-start decisions. C2 and U1 concern deadline and lease boundaries. |
| FR-006 · Replay an attempt | Yes | WP01 T002–T004 · WP02 T008–T009 · WP03 T016–T017 · WP05 T026, T028 | Dispatch fencing, crash windows and historical owner-receipt replay after replacement. |
| FR-007 · Resume a conversation | Yes | WP01 T003 · WP02 T008, T010 · WP03 T016 · WP04 T020 · WP05 T028 | Saved conversation, title, slot reclamation, continuity refusal and fresh nonce. |
| FR-008 · Choose a seat | Yes | WP01 T002–T003 · WP02 T007 · WP03 T015 · WP05 T027 | Pure discovery, numbered selection and invalid-input fallback. |
| FR-009 · Stop a launch | Yes | WP01 T002–T004 · WP02 T009 · WP03 T013, T017 · WP05 T027 | Scoped local stop, evidence order, lease end and stale-result refusal. C1 concerns replay of the local stop. |
| FR-010 · Bind join and settle readiness | Yes | WP01 T001–T004 · WP02 T010 · WP03 T014–T015 · WP04 T019–T020 · WP05 T027 | Machine principal, child proof, mint checks, revival invalidation and launch-bound nonce. |
| FR-011 · Enforce holds at delivery | Yes | WP01 T004 · WP02 T010 · WP04 T021–T023 · WP05 T028 | Cached preferences, unreadable hold, assignment race and pending wake after release. |
| FR-012 · Run the terminal backend | Yes | WP01 T004–T005 · WP03 T013–T014, T016–T018 · WP05 T027 | Exact tmux target, private socket, tri-state probe, child authority and interactive modes. |
| FR-013 · Check launch prerequisites | Yes | WP01 T002, T005 · WP03 T013–T014 · WP05 T027 | Tested version floor, login, workspace, optional switch and pre-reservation choices. |
| FR-014 · Activate parked contracts | Yes | WP01 T001–T004 · WP05 T024, T027 | Live-base reconciliation, 34 original active IDs, seven parked IDs and added acceptance cases. |
| FR-015 · Freeze and pin changes | Yes | WP01 T001–T003 · WP05 T024–T025 | Changed-artifact inventory, freeze rows, deterministic pins and negative drift checks. |
| FR-016 · Reopen format 3 | Yes | WP01 T002 · WP02 T008, T011 · WP05 T025–T026 | Strict reopen of base and candidate records, pending receipts and optional-member handling. |
| NFR-001 · Size and import gates | Yes | WP01 T006 · WP02 T012 · WP03 T018 · WP04 T023 · WP05 T028 | Base estimates, per-component measurements and final gates. I1 identifies the matrix discrepancy. |
| NFR-002 · Blocking CI on both hosts | Yes | WP01 T005 · WP03 T018 · WP05 T024, T027–T029 | Each native leg checks tmux, production-path smoke, exact vector results and regressions. |
| NFR-003 · Attended acceptance | Yes | WP05 T029 | Orchestrator owns both post-merge runs with Kent’s go. A consent-free claim requires separate evidence. |
| C-001 · Evidence of dispatch end | Yes | WP01 T002, T004 · WP02 T009 · WP03 T016–T017 · WP05 T026 | Journal or explicit report establishes dispatch end after failure. Absence must follow it. |
| C-002 · Launch account baseline | Yes | WP01 T003, T005 · WP03 T013–T014 · WP05 T027, T029 | Invoking-user baseline on both hosts, with optional switch coverage recorded separately. |
| C-003 · Windows follow-up | Yes | WP01 T005 · WP03 T013 · WP05 T027 | Linux/macOS launch scope and preservation of existing Windows regressions. |
| C-004 · Slice 4c boundary | Yes | WP01 T001, T003 · WP05 T024–T025 | Schema classification and exact inactive IDs preserve the handover boundary. |
| C-005 · Lean review | Yes | WP01 T006 · WP02 T012 · WP03 T018 · WP04 T023 · WP05 T028–T029 | Per-WP evidence supports independent review. The orchestrator owns mission checkpoints and the final Sonnet judgment. |
| SC-001 · One verified start | Yes | WP01 T003–T004 · WP02 T010 · WP03 T016–T017 · WP04 T019–T020 · WP05 T027–T029 | Counts dispatch and conversation creation, withholds success until fresh nonce confirmation. |
| SC-002 · Hold, release and stop | Yes | WP02 T009 · WP03 T017 · WP04 T021–T022 · WP05 T027–T029 | Zero hints and assignments while held, eligible wake after release and seat reuse after stop. |
| SC-003 · Resume without creating a conversation | Yes | WP01 T003 · WP02 T008, T010 · WP03 T016 · WP04 T020 · WP05 T027–T028 | Checks saved identity, original title and zero new conversations. |
| SC-004 · Select exactly one seat | Yes | WP01 T003 · WP02 T007 · WP03 T015 · WP05 T027–T028 | Two choices, one selected launch and zero reservations on invalid input. |
| SC-005 · Recover without double dispatch | Yes | WP01 T003–T004 · WP02 T008–T009 · WP03 T016–T017 · WP05 T026–T028 | Counts spawns through lost reply and reopen, retains the reservation on absence alone, and verifies recovery or release. |

**Charter alignment.** No independent charter conflict found. WP01 supplies contracts and black-box expectations before the parallel WP02 and WP03 implementations. Their declared write paths are disjoint. WP04 consumes both packages’ interfaces, and WP05 follows integration. The task dependencies match the plan and the five-WP topology in `meta.json`. C1 concerns evidence for the charter’s P5 idempotency guarantee.

**Unmapped tasks.** T012 is the sole subtask absent from the written requirement matrix. Its instructions map it to NFR-001 and to the WP02 review evidence for C-005. All 29 subtasks have a substantive purpose.

**Metrics:**

- Total requirements — 29: 16 FR, 3 NFR, 5 constraints and 5 success criteria
- Total tasks — 29 subtasks across 5 work packages
- Coverage — 100% (29 of 29 requirements have at least one mapped subtask)
- Ambiguity count — 0 findings classified as ambiguity
- Duplication count — 0
- Critical issues count — 0
