# Mission Specification: agent-bus docs phase 1

**Mission Branch**: `kitty/mission-go-docs-phase1-01M9W7K0` (consolidates into `feat/go-docs-phase1`, then a PR into `main`)
**Created**: 2026-12-15
**Status**: Draft
**Input**: The mission brief "agent-bus docs, phase 1 (front door, as built, with diagrams)", written by the program lead on 2026-12-15, carrying the operator's decisions of 2026-12-15, together with the operator-approved plan page it cites. The requirement set below was extracted from the brief and confirmed by the lead on 2026-12-15, including the three assumptions.

## Intent Summary

- **Primary actor:** a newcomer to agent-bus (an outside engineer or a new colleague), and an AI agent that needs a solid reference to work from.
- **Trigger:** they open the public repository and want to understand the system without access to private notes.
- **Desired outcome:** from the repository alone they can say what agent-bus is, how it is built, how agents live on it and work together, how it is deployed across machines, and where it is going.
- **Rule that must always hold:** the documents describe what the code does at one pinned commit, not what the design intends. Where they differ, the document says so and links to the target design.
- **Boundary:** six documents and their diagrams in one pull request. The role guides (phase 2) and the RFCs (phase 3) are out of scope. No product code, contract or test changes.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Understand the system from the front door (Priority: P1)

A newcomer opens the repository README, learns what agent-bus is and its status, and follows a reading order into the five other documents.

**Why this priority**: without a front door nothing else gets read; it is the entry point for every other story.

**Independent Test**: give the README and the five linked documents to a reader who has never seen the project. They answer the five questions in SC-001 without opening any other file.

**Acceptance Scenarios**:

1. **Given** a reader who has only the public repository, **When** they read the README top section, **Then** they can state what agent-bus is, its current status, and which document to read next.
2. **Given** the existing work and Windows sections of the README, **When** the README is rewritten, **Then** that content is still present in the README or reachable by a link from it.

---

### User Story 2 - See how the running system is built (Priority: P1)

An engineer reads the architecture document to learn the containers (one binary, three roles), the components by package, who owns which record, and where the seams are, with every claim citing the package or command it comes from.

**Why this priority**: outside engineers need an accurate structural picture before they can contribute or review.

**Independent Test**: pick any component, command or rule named in the architecture document; the cited package or command exists at the pinned commit and does what the document says.

**Acceptance Scenarios**:

1. **Given** the architecture document, **When** a reviewer checks each component against the code at the pinned commit, **Then** each one names a package or command that exists and matches the description.
2. **Given** a place where the target design and the code differ, **When** the document describes that area, **Then** it says the two differ and links to the target design.

---

### User Story 3 - Learn the model and how agents work together (Priority: P2)

A newcomer or agent reads the concepts and collaboration documents to learn who is on the bus, where definitions live, a session's life, the work lifecycle, one work request as events, and the channels and protocols agents use.

**Why this priority**: this is the gap the plan identified: nothing yet shows the bus from an agent's side.

**Independent Test**: a reader uses only these two documents to explain how one work request goes from assignment to the lead being woken by the reply, and what closes it.

**Acceptance Scenarios**:

1. **Given** the collaboration document, **When** a reader follows diagram B, **Then** they can name the call that closes the obligation (a guarded work finish) and the things that never close it (reads, discussion, progress, wake, stall alerts).
2. **Given** the concepts document, **When** a reader follows diagram D, **Then** they can say what happens to acknowledgements when an instruction source changes.

---

### User Story 4 - See how it is deployed and where it is going (Priority: P3)

An operator or colleague reads the deployment document to see the controller host per hat and the environments that run agents, and the roadmap to see what is done, next and later, each item linked to its public issue or RFC.

**Why this priority**: useful context once the model is understood; the roadmap lanes are a proposal the operator confirms in PR review.

**Independent Test**: every roadmap item either links a public issue or RFC in this repository or says that none exists yet; the deployment document draws planned parts dashed and labelled as planned.

**Acceptance Scenarios**:

1. **Given** the deployment document, **When** a reader looks at diagram F, **Then** what exists is drawn solid and the resource pool is drawn dashed and labelled as planned.
2. **Given** the roadmap, **When** a reader follows any item's link, **Then** it opens a public issue or RFC in this repository and never a private repository.

---

### Edge Cases

- **The code and the target design disagree.** The new document describes the code and states the difference, linking to the target design; it never silently adopts either.
- **`main` moves during the mission.** The pin is the `main` head when plan runs. If that is not 267fc8d9, the plan-done report says so. Later commits to `main` are not described.
- **A roadmap item has no public issue or RFC.** It is listed without a link and says so; it never links a private repository.
- **A diagram needs more than about nine boxes.** It is split into two figures, each making one claim.
- **An example would need a real machine, person, path or account name.** A generic placeholder is used instead.
- **A diagram is viewed on GitHub's light theme.** It looks the same as on the dark theme, because its dark panel is part of the image.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | README front door | As a newcomer, I want the top of the README to say what agent-bus is, its status and a reading order, with a "system at a glance" diagram, and the existing work and Windows sections kept (moved or linked), so that I know where to start. | High | Open | [build] | no |
| FR-002 | Architecture document | As an engineer, I want `docs/architecture.md` to describe the containers (one binary with three roles: CLI, wake channel, server), the components by package, record ownership and the seams, with diagrams of the three roles, the component map and record ownership, so that I understand how it is built. | High | Open | [build] | no |
| FR-003 | Concepts document | As a newcomer, I want `docs/concepts.md` to explain the model (projects, programs, roles, sessions and conversations, governance and acknowledgement, message kinds, work obligations, wake), with diagrams A, D and E and the work-lifecycle diagram, so that I understand the model. | High | Open | [build] | no |
| FR-004 | Collaboration document | As an agent or newcomer, I want `docs/collaboration.md` to explain how agents communicate, with diagrams B and C, so that I know how a request travels and which channels carry what. | High | Open | [build] | no |
| FR-005 | Deployment document | As an operator or colleague, I want `docs/deployment.md` to describe machines, the controller and agents, with diagram F, so that I know what runs where. Environments are described as different machines and operating systems today, and the resource pool is shown only as planned. | Medium | Open | [build] | no |
| FR-006 | Roadmap document | As a colleague, I want `docs/roadmap.md` to show Done, Next and Later lanes as proposed in the brief, each item linked to its public issue or RFC where one exists (relative links), with a roadmap-lanes diagram and no links to private repositories, so that I can see where the project is going. | Medium | Open | [build] | no |
| FR-007 | Diagram style guide | As a future author or agent, I want `docs/diagrams/STYLE.md` to record the ground, the four colours with their meanings, boxes, arrows, grouping, size and file rules, so that every diagram is drawn the same way. | Medium | Open | [build] | no |
| FR-008 | Accessible, self-contained diagrams | As a reader, I want every diagram to be a hand-authored SVG file in `docs/diagrams/` with real text, `role="img"` and an `aria-label` stating its claim, no script, no foreignObject and no external images, its dark panel built in, about five to nine boxes, and embedded in its document with a one-line caption, so that diagrams are searchable, accessible and consistent. | High | Open | [build] | no |
| FR-009 | Gap diagrams A-F | As a newcomer, I want diagrams A (who is on the bus), B (one work request as events), C (channels and protocols), D (where definitions live), E (a session's life) and F (environments, controller and agents) to carry the content the brief lists for each, so that the bus is shown from an agent's side. | High | Open | [build] | no |
| FR-010 | As built at a pinned commit | As a reviewer, I want each new document to describe `main` at the commit pinned at plan time, recorded in that document's footer, and to name the package or command each component, command or rule comes from, so that every claim can be checked. | High | Open | [build] | no |
| FR-011 | Differences from the target design | As an engineer, I want each place where `docs/design/target-design.md` differs from the code to be stated, with a link to the target design, so that I am not misled by either. | Medium | Open | [build] | no |
| FR-012 | Design README pointer | As a reader of `docs/design/`, I want its README to gain exactly one line saying it holds the target design and contracts and that the new documents describe what is built, with nothing else in `docs/design/` changed, so that the two document sets are not confused. | Medium | Open | [build] | no |
| FR-013 | Known facts stated correctly | As a newcomer, I want the documents to state correctly that: one binary has three roles; ~~only the server writes the store~~ only the running server writes the store, and offline maintenance (install apply and rollback, controller migrate, restore and compact) writes it only while the server is stopped; ~~a version mismatch is refused~~ the server refuses a write whose body is not schema_version 1 and a store in another format, while releases are not compared (amended 2026-12-15 per the lead's rulings on A1/A2 and F04, see research.md D2; release-compare gap tracked in public issue 214); only a guarded `work finish` replies to a work request, and `message reply` naming a request is refused by design (unified message kinds); stall alerts never close, reassign or re-execute work; and open work never expires, so that the core rules are not misremembered. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Privacy gate before every push | Before every push, the repository hygiene scan over the range from `origin/main` to `HEAD`, and over every file the change adds or modifies, run against the operator's private pattern file, reports 0 blocking hits. Positive control: the same scan reports at least 1 hit on a scratch file outside the repository that contains a known blocked pattern. | Security | High | Open |
| NFR-002 | No private identifiers | Files added or changed by this mission contain 0 occurrences of the repository owner's handle, machine, tailnet or IP names, personal paths, people's names or quotes, project names from the operator's estate, or account or hat names. Examples use generic placeholders such as `<home>`, "a Linux server" or "project-a". | Security | High | Open |
| NFR-003 | Every claim checked by another vendor | 100% of factual claims in the six documents are checked against the code at the pinned commit by a reviewer from a different vendor than the implementer. Every claim that could not be verified is listed in the pull request. | Reliability | High | Open |
| NFR-004 | Newcomer-readable | A newcomer-read pass finds 0 links to private repositories and 0 terms used before they are defined or linked. | Usability | Medium | Open |
| NFR-005 | Same look in both themes | 100% of diagrams carry their own dark background, so each renders the same on GitHub's light and dark themes. | Usability | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Public repository, docs only | The work is in the public repository and changes only documentation and diagram files: no product code, contract or test changes. | Technical | High | Open |
| C-002 | Design docs untouched | `docs/design/` is unchanged apart from the one README line in FR-012. Existing Mermaid blocks there stay where they are. | Technical | High | Open |
| C-003 | Operator reviews before merge | The pull request is opened but not merged; the operator reviews it. | Business | High | Open |
| C-004 | Independent review checkpoints | Two Codex reviews run read-only: after plan (spec and plan, before tasks) and after consolidate (the whole diff, before the PR). Codex is told to edit no file and run no spec-kitty command. If Codex is rate-limited, a Claude model different from the implementer's reviews instead; that is recorded as a degraded check, with the models named. | Business | High | Open |
| C-005 | No self-review by vendor | The vendor that implements does not review its own work. Claude implements here, so Codex checks the factual claims. | Business | High | Open |
| C-006 | Full mission arc | The mission runs specify, plan, tasks, implement, review, accept, consolidate, then the PR. Accept runs before consolidate. | Business | High | Open |

### Key Entities

- **Document**: one of the six Markdown files. It has a subject, the diagrams it embeds and a footer naming the pinned commit.
- **Diagram**: one SVG figure making one claim. It has a title, a caption rule, an accessible label and five to nine boxes in the shared style.
- **Pinned commit**: the single `main` commit every claim describes.
- **Claim**: a factual statement about the system. It names the package or command it comes from, and each claim is verified or listed as unverified.
- **Roadmap item**: an item in the Done, Next or Later lane, with a link to its public issue or RFC or an explicit note that none exists.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A newcomer answers all five questions (what is it, how is it built, how do agents work together, how is it deployed, where is it going) correctly using only the six documents --- [build] · no-op passable: no
- **SC-002**: All 6 documents and all 12 diagrams ship: system at a glance, 3 architecture diagrams, work lifecycle, A-F and roadmap lanes --- [build] · no-op passable: no
- **SC-003**: The pull request's range has 0 privacy-gate blocking hits, and the pull request has one line noting that the full-repository scan result predates this mission and is out of scope --- [build] · no-op passable: no
- **SC-004**: Every finding from the post-consolidate review is either fixed or listed in the pull request as unverified --- [build] · no-op passable: no

## Assumptions

- The work-lifecycle diagram goes in the concepts document alongside A, D and E, where the plan page placed it (confirmed by the lead, 2026-12-15).
- The role guides (phase 2) and the RFCs (phase 3) are out of scope (confirmed by the lead, 2026-12-15).
- The pinned commit is the `main` head when plan runs; if `main` has moved past 267fc8d9 by then, the new head is pinned and the plan-done report says so (confirmed by the lead, 2026-12-15).
- The privacy gate is the range scan plus the changed-file scan; the full-repository scan's result predates this mission and is out of scope (lead's ruling, 2026-12-15).
- The roadmap lanes are a proposal; the operator confirms them in PR review.
