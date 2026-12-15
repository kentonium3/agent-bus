# Tasks: agent-bus docs phase 1

**Mission**: go-docs-phase1-01M9W7K0 | **Spec**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md) | **Claims**: [research.md](research.md)
**Planning base / merge target**: `feat/go-docs-phase1` (planning commits are on `kitty/mission-go-docs-phase1-01M9W7K0`, see spec-kitty#7909)
**Pinned commit described by every document**: `267fc8d9`

Five work packages:
- WP01 sets the drawing rules and the architecture vocabulary.
- WP02, WP03 and WP04 depend only on WP01 and can run in parallel lanes.
- WP05 writes the front door and runs the newcomer pass over everything, so it depends on all four.

Each WP owns its files outright. Cross-links between documents follow the link map below, so no WP edits another WP's files.

## Link map (every WP follows it)

Each new document starts with one sentence saying what it covers, and ends with a "Read next" line and the footer `Describes main at 267fc8d9.` The reading order is:
README -> architecture -> concepts -> collaboration -> deployment -> roadmap.

| From | Read next | Also links to |
|---|---|---|
| `docs/architecture.md` | `concepts.md` | `design/target-design.md` (differences), `deployment.md` |
| `docs/concepts.md` | `collaboration.md` | `architecture.md` (record ownership) |
| `docs/collaboration.md` | `deployment.md` | `concepts.md` (obligations), `../README.md#work` (work actions) |
| `docs/deployment.md` | `roadmap.md` | `architecture.md` (install files) |
| `docs/roadmap.md` | `../README.md` | public issues (relative links) |

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Write docs/diagrams/STYLE.md | WP01 | |
| T002 | Draw system-at-a-glance.svg | WP01 | [P] |
| T003 | Draw one-binary-three-roles.svg (from the plan-page sample, caption corrected) | WP01 | [P] |
| T004 | Draw component-map.svg | WP01 | [P] |
| T005 | Draw record-ownership.svg | WP01 | [P] |
| T006 | Write docs/architecture.md | WP01 | |
| T007 | Run checks and self-review WP01 against the claim inventory | WP01 | |
| T008 | Draw work-lifecycle.svg (from the plan-page sample, corrected) | WP02 | [P] |
| T009 | Draw a-who-is-on-the-bus.svg | WP02 | [P] |
| T010 | Draw d-where-definitions-live.svg | WP02 | [P] |
| T011 | Draw e-a-sessions-life.svg | WP02 | [P] |
| T012 | Write docs/concepts.md | WP02 | |
| T013 | Run checks and self-review WP02 | WP02 | |
| T014 | Draw b-one-work-request.svg (from the plan-page sample, corrected) | WP03 | [P] |
| T015 | Draw c-channels-and-protocols.svg | WP03 | [P] |
| T016 | Write docs/collaboration.md | WP03 | |
| T017 | Run checks and self-review WP03 | WP03 | |
| T018 | Draw f-environments-and-controller.svg | WP04 | [P] |
| T019 | Write docs/deployment.md | WP04 | |
| T020 | Draw roadmap-lanes.svg (from the plan-page sketch) | WP04 | [P] |
| T021 | Write docs/roadmap.md | WP04 | |
| T022 | Run checks and self-review WP04 | WP04 | |
| T023 | Rewrite the README front door | WP05 | |
| T024 | Turn the README's two owner-handle issue references into relative links | WP05 | |
| T025 | Add the one line to docs/design/README.md | WP05 | [P] |
| T026 | Newcomer-read pass (Claude Sonnet 5.5) over all six documents; fold findings | WP05 | |
| T027 | Whole-set checks (gate, scope, lint, links, go vet/test) | WP05 | |

## Phase 1 - Foundation

### WP01 - Diagram style and the architecture view (IC-01)

**Prompt**: [tasks/WP01-style-and-architecture.md](tasks/WP01-style-and-architecture.md)
**Goal**: The drawing rules are written down, and an engineer can learn how the running system is built.
**Priority**: P1 (everything else uses its rules and vocabulary)
**Independent test**: every component, command and rule in `docs/architecture.md` names a package or command that exists at `267fc8d9` and matches research.md rows A1-A23, D2 and T1-T8. `svg_lint.py` passes on its four SVGs.
**Requirements**: FR-002, FR-007, FR-008, FR-010, FR-011, FR-013, NFR-001, NFR-002, NFR-005

Included subtasks:
T001 Write docs/diagrams/STYLE.md (WP01)
T002 Draw system-at-a-glance.svg (WP01)
T003 Draw one-binary-three-roles.svg (WP01)
T004 Draw component-map.svg (WP01)
T005 Draw record-ownership.svg (WP01)
T006 Write docs/architecture.md (WP01)
T007 Run checks and self-review WP01 (WP01)

**Sketch**: STYLE.md first (T001). Then the four SVGs in parallel against it (T002-T005). Then the document embedding them (T006), then the checks (T007).
**Dependencies**: none
**Risks**:
- Facts 1 and 2 must use D2's wording, not the brief's original wording.
- The sample caption "a version mismatch is refused, never negotiated" must not survive.

## Phase 2 - The three reader-facing views (parallel after WP01)

### WP02 - The model: concepts (IC-02)

**Prompt**: [tasks/WP02-concepts.md](tasks/WP02-concepts.md)
**Goal**: A newcomer understands who is on the bus, where definitions live, a session's life and the work lifecycle.
**Priority**: P2
**Independent test**: a reader can say what happens to acknowledgements when instructions change (diagram D), and which actions close an obligation (lifecycle diagram), using only `docs/concepts.md`.
**Requirements**: FR-003, FR-008, FR-009, FR-010, FR-013, NFR-002, NFR-005

Included subtasks:
T008 Draw work-lifecycle.svg (WP02)
T009 Draw a-who-is-on-the-bus.svg (WP02)
T010 Draw d-where-definitions-live.svg (WP02)
T011 Draw e-a-sessions-life.svg (WP02)
T012 Write docs/concepts.md (WP02)
T013 Run checks and self-review WP02 (WP02)

**Dependencies**: WP01
**Risks**:
- Diagram D shows the charter export as the only compiled source; the role pack is content inside it (D3).
- Diagram E has no "joining" session state (M7).
- The lifecycle diagram must not imply a fifth obligation state.

### WP03 - How agents communicate: collaboration (IC-03)

**Prompt**: [tasks/WP03-collaboration.md](tasks/WP03-collaboration.md)
**Goal**: A reader can follow one work request as events and knows which channel carries what, with the message kinds each scope allows.
**Priority**: P2
**Independent test**: a reader names the one call that closes an obligation and the things that never do, using only `docs/collaboration.md` and diagram B.
**Requirements**: FR-004, FR-008, FR-009, FR-010, FR-013, NFR-002, NFR-005

Included subtasks:
T014 Draw b-one-work-request.svg (WP03)
T015 Draw c-channels-and-protocols.svg (WP03)
T016 Write docs/collaboration.md (WP03)
T017 Run checks and self-review WP03 (WP03)

**Dependencies**: WP01
**Risks**:
- Wake is a long-poll return, not a hint record (D4).
- Kind filters are for project deliveries only (C12).
- MCP gaps are stated (C13).

### WP04 - What runs where, and where it is going: deployment and roadmap (IC-04)

**Prompt**: [tasks/WP04-deployment-and-roadmap.md](tasks/WP04-deployment-and-roadmap.md)
**Goal**: A reader sees the controller host per hat and the environments that run agents, and the Done / Next / Later lanes with their public issues.
**Priority**: P3
**Independent test**: diagram F draws the resource pool dashed and labelled planned, and every roadmap item links a public issue in this repository or says none exists.
**Requirements**: FR-005, FR-006, FR-008, FR-009, FR-010, NFR-002, NFR-004, NFR-005

Included subtasks:
T018 Draw f-environments-and-controller.svg (WP04)
T019 Write docs/deployment.md (WP04)
T020 Draw roadmap-lanes.svg (WP04)
T021 Write docs/roadmap.md (WP04)
T022 Run checks and self-review WP04 (WP04)

**Dependencies**: WP01
**Risks**:
- No environment record exists in code.
- Roadmap links must be relative and public only.

## Phase 3 - Front door and polish

### WP05 - Front door, design pointer and newcomer pass (IC-05)

**Prompt**: [tasks/WP05-front-door-and-newcomer-pass.md](tasks/WP05-front-door-and-newcomer-pass.md)
**Goal**: The README is the entry point with a reading order. The design README points to the new documents. A cold read finds no undefined terms or dead ends.
**Priority**: P1 for the README, but it is sequenced last because it links to everything
**Independent test**:
- `scope_check.sh` passes, including `docs/design/README.md` at `+1 -0`.
- `link_check.py` passes on all six documents.
- The newcomer pass reports no open blocker.
**Requirements**: FR-001, FR-012, NFR-002, NFR-003, NFR-004

Included subtasks:
T023 Rewrite the README front door (WP05)
T024 Turn the README's two owner-handle issue references into relative links (WP05)
T025 Add the one line to docs/design/README.md (WP05)
T026 Newcomer-read pass over all six documents; fold findings (WP05)
T027 Whole-set checks (WP05)

**Dependencies**: WP01, WP02, WP03, WP04
**Risks**:
- The Work and Windows sections must stay intact.
- Newcomer-pass fixes to other WPs' documents are out-of-map edits; record each with a one-line rationale.

## Reviews (all WPs)

- Each WP is reviewed by Codex (`codex exec`, read-only sandbox, prompt on stdin, no `--full-auto`), which checks every claim against research.md and the code at `267fc8d9`. The implementer is Claude Opus 5.5.
- The orchestrator records the verdict through `spec-kitty agent tasks move-task`.
- At most two review rounds per WP (charter lean rule).
- The lean-delivery posture (`postures/lean-delivery@1.md`) is quoted verbatim in every review prompt.
