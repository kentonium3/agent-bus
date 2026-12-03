---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: slice-4c-hosted-01M8XF22
mission_id: 01M8XF22EW599NG811FB18WCHQ
generated_at: '2026-12-03T15:02:50.178639+00:00'
analyzer_agent: codex:gpt-6.2-astra
input_artifacts:
  spec.md:
    path: .worktrees/slice-4c-hosted-01M8XF22-coord/kitty-specs/slice-4c-hosted-01M8XF22/spec.md
    sha256: 93e427d134c979c7d591922edf4e9b8904a169d1063429c0522955a9147cd958
  plan.md:
    path: .worktrees/slice-4c-hosted-01M8XF22-coord/kitty-specs/slice-4c-hosted-01M8XF22/plan.md
    sha256: a4308cb56461ea88dbd64dea8fa27ae95fc5702c48dd1f35fd80ae4c32421350
  tasks.md:
    path: .worktrees/slice-4c-hosted-01M8XF22-coord/kitty-specs/slice-4c-hosted-01M8XF22/tasks.md
    sha256: 187ecab2f5641b5f40b45b2c99e5bfe95d2ed77c944fb205027fa8f1f719aa31
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  medium: 1
  critical: 0
  high: 0
  low: 3
  info: 0
findings:
- id: I1
  severity: medium
  category: inconsistency
  summary: WP02 still describes the admission fence as spanning a database boundary that the lean cut removed.
- id: I2
  severity: low
  category: inconsistency
  summary: The WP04 title in wps.yaml still advertises trusted preflight and lost-create recovery.
- id: I3
  severity: low
  category: inconsistency
  summary: Research states the adopted D72 decision but links to a freeze table that contains no D72 entry in this checkout.
- id: A1
  severity: low
  category: ambiguity
  summary: The D68 plan row can be read as requiring refusal of terminal/Claude, which the work packages retain as a success control.
---

## Specification Analysis Report

**The cut is reflected in the active subtasks and acceptance criteria.** T020 retains local program and home metadata checks. The `hc-hosted-preflight` vector proves that safe enabled admission refuses with **zero child and T3 calls**. SC-002 and T021–T023 explicitly defer the WebSocket client, `launchThread`, projection decoding and lost-create recovery. T004 verifies the two original D63 journal forms, and T006 records the D71 withdrawal. Neither requires implementing the withdrawn field.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|---|---|---|---|---|---|
| I1 | Inconsistency | MEDIUM | WP02 prompt L83, L107; WP03 prompt L121, L137–138; plan.md L25–26 | WP02 says WP03 holds the shared fence “through the database boundary.” WP03 ends the eligibility transaction **before** acquiring the fence and defers the second transaction. The retained endpoint is the refusal decision. | Change WP02 L83 to say that admission holds the fence from the protected feature read through the refusal decision. T008 and T014 already specify that lifetime. |
| I2 | Inconsistency | LOW | wps.yaml L159; tasks.md L3, L39–47; WP04 prompt L73, L139–145 | The source manifest still names trusted preflight and lost-create recovery as WP04’s purpose. Regenerating the task summary from that title would reintroduce the old scope label. | Align the manifest title with “4b CLI and closed hosted admission.” The prompt already explains why the historical paths and task IDs remain. |
| I3 | Inconsistency | LOW | research.md L17; plan.md L66; `docs/design/slice-1-contracts/freeze.md` L312 | The mission states that D72 adopted T3’s same-UID boundary, but the linked freeze table in this checkout ends at D67. A reader following the decision citation cannot verify it there. | Point the citation to the lead’s decision record, or identify the dated ruling directly until a D72 permalink is available. |
| A1 | Ambiguity | LOW | plan.md L35, L53; WP01 prompt L139; WP03 prompt L111 | “Retain terminal/Claude and terminal/Codex refusal” leaves the terminal/Claude result unclear. T001 and T012 explicitly preserve terminal/Claude support and refuse terminal/Codex. | Use the explicit pair outcomes from T001 in the D68 row. |

**Coverage Summary Table**

| Requirement Key | Has Task? | Task IDs | Notes |
|---|---|---|---|
| FR-001 · Hosted launch refusal | Yes | T004, T014–T015, T017, T019, T024 | Fresh admission and legacy mutation paths refuse. Receipt and status reads remain available. |
| FR-002 · Standing visibility | Deferral boundary only | T024 | Verifies zero pin or visibility writes and the three-field status projection. Delivery of visibility remains deferred. |
| FR-003 · Suite switch and status | Yes | T002–T003, T005, T007–T011, T016, T018, T020, T024 | Covers protected reads, atomic publication, disable blockers, both fence orders and degraded status. |
| FR-004 · Hosted reservation admission | Yes | T001, T003–T005, T012–T014, T016–T017, T019–T020, T024 | Covers both saved pairs, workspace approval, CLI and raw HTTP, authenticated replay and zero fresh reservations. |
| NFR-001 · Closed launch and inbox preservation | Yes | T004–T005, T015, T017, T019, T024 | Verifies zero launch effects and preservation of reservations, receipts and pending deliveries. |
| NFR-002 · Linux and macOS verification | Yes | T001, T005–T006, T024 | Requires 60 existing plus six new active IDs on both legs, both reopen directions and ordinary terminal, attach, wake and inbox regressions. |
| NFR-003 · Size and dependency gates | Yes | T006, T011, T017, T024 | Package handoffs supply measurements. T024 owns final size, import and linked-module gates. |

**Ownership, dependencies and vectors.** The four WP file inventories are disjoint and agree with the lane write scopes. WP02 and WP03 can verify their consumer interfaces with doubles after WP01. WP04 owns binary composition and T024’s integrated acceptance after both land. The six new IDs agree across the plan, WP01 inventory and integrated gate. The two lost-create vectors appear only in deferred research. The seven parked 4d IDs stay inactive.

**Charter alignment.** No charter conflict identified in the retained scope. WP01 owns contract and vector changes before implementation. The suite owner reads the protected record, local target checks use the approved launch UID, and D72 grants no authority to open the launch policy.

**Unmapped tasks.** None among the 21 active subtasks. T021–T023 are explicitly deferred.

**Metrics**

| Measure | Count |
|---|---:|
| Functional and non-functional requirements | 7 total, 6 active, 1 deferred |
| Subtasks | 24 total, 21 active, 3 deferred |
| Active requirement coverage | 6/6 (100%) |
| Ambiguities | 1 |
| Duplications | 0 |
| Critical issues | 0 |

**Next Actions**

Implementation can proceed within the lean cut. Clarify WP02’s fence lifetime before the WP02/WP03 handoff. Align the WP04 manifest title before regenerating `tasks.md`, correct the D72 citation, and state both terminal pair outcomes explicitly in D68.
