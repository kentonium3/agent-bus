# Mission Specification: Operator join form

**Mission Branch**: `kitty/mission-operator-join-form-01MAQW4B` (lands on `feat/operator-join-form`, PR into `main`)
**Created**: 2026-12-26
**Status**: Draft
**Input**: The lead's mission brief (request m-11osf44kspaop9e853amqtbah7), relaying the operator's rulings of 2026-12-25. The extracted requirement set was confirmed by the lead on 2026-12-26 (reply m-de2gosu3mqlo5o3rmvl11bmoe7), with three additions, folded in below.

Outcome served: a bare agent joins a project from `/agent-bus` with numbered choices (Promised Outcomes). Join only.

## Domain Language

- **Bare agent**: a Claude Code or Codex session that the bus knows about but that has not joined a project.
- **Join form**: a form that the operator's client shows to the operator on behalf of the bus. The operator answers it. The model can trigger it but cannot see it or answer it.
- **Not accepting**: a project or role that exists but cannot take another agent now (for example a taken lead, or a full worker role). It is shown as not accepting, never dropped.
- **Ready**: joined, with the project instructions acknowledged and the wake channel confirmed.

In Codex the entry is `$agent-bus`, Codex's skill mention; Codex has no `/agent-bus` slash command. Wherever this spec says `/agent-bus`, Codex means `$agent-bus` (ruling, 2026-12-26, m-edao8x268ab4v74n8uurpib9ej, confirmed in a scratch TUI during the mission).

Avoid "menu" for the join form, because a numbered menu that the model relays is the old behaviour.

```mermaid
flowchart LR
  A[Operator types /agent-bus] --> B[Model runs the one join step]
  B --> C{Form possible?}
  C -- no --> N[Nothing joined; result says how to proceed]
  C -- yes --> F[Operator answers: project, role]
  F -- cancel / decline --> X[Nothing joined; result names it]
  F -- submit --> J[Joined chosen project and role]
  J --> R[Instructions acknowledged, wake confirmed: ready]
```

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Operator joins a bare agent from /agent-bus (Priority: P1)

The operator starts a bare Claude Code or Codex session and types `/agent-bus`. A form asks for the project and role in one question, listed in project order (plan D1). Every project and role is listed, including any that are not accepting more agents. The operator picks, submits, and the session reaches ready with no further step.

**Why this priority**: It is the outcome the mission serves.

**Independent Test**: In a scratch profile, start a bare session, type `/agent-bus`, answer the form, and observe the session joined in the chosen project and role and ready.

**Acceptance Scenarios**:

1. **Given** a bare session and two projects, **When** the operator types `/agent-bus` and picks project B and worker, **Then** the session is a worker in B and ready, and the model reports the deterministic result.
2. **Given** only one project and one role available, **When** the operator types `/agent-bus`, **Then** the form still appears and nothing joins until the operator submits.
3. **Given** a project whose lead is taken, **When** the form appears, **Then** lead is shown as not accepting in that project, and the operator cannot join as lead there.
4. **Given** the operator picks lead in a project with a vacant lead, **When** they submit, **Then** the session joins as lead with no second approval question.

---

### User Story 2 - Nothing joins without the operator's answer (Priority: P1)

If the operator cancels or declines, or no form can be shown, nothing joins and the model is told what happened and how to proceed. The model never picks.

**Why this priority**: The operator ruled that the model cannot choose. Without this, the form does not hold.

**Independent Test**: Run the join step with a cancel, with a decline, with a client that declares no form support, and in a session without the bus's server. Check that each joins nothing, and that each returns the outcome for the signal the server receives, with a next step. A non-interactive client shows no form and answers cancel or decline, and gets that outcome; its next step covers "no form appeared" (clarified 2026-12-26, post-plan round 2).

**Acceptance Scenarios**:

1. **Given** the form is open, **When** the operator presses Esc, **Then** nothing joins and the result names a cancel.
2. **Given** a non-interactive client (for example `claude -p` or `codex exec`), **When** the join step runs, **Then** no form appears, nothing joins, and the result says how to proceed.
3. **Given** a plain session without the bus's server (for example plain `claude`), **When** the operator types `/agent-bus`, **Then** nothing joins and the operator is told to start with `agent-bus claude`.
4. **Given** Codex, **When** the model ends its turn while the form is open, **Then** nothing joins, no partial state remains, and the next `/agent-bus` works on the first try.

---

### User Story 3 - Existing seats keep working (Priority: P2)

Scripted and attended seats that join by command today keep working. A session started under `agent-bus claude` still gets no join offer before `/agent-bus`.

**Why this priority**: Regressing them breaks running automation.

**Independent Test**: The existing join-by-command tests and the no-offer-before-/agent-bus tests pass unchanged.

**Acceptance Scenarios**:

1. **Given** a scripted seat that joins with explicit command arguments, **When** it runs, **Then** it joins exactly as before, with no form.
2. **Given** a session started under `agent-bus claude`, **When** nothing has been typed, **Then** nothing is offered or joined.

### Edge Cases

- Every project is full: no form is shown, nothing joins, and the result lists every project and role with its reason, and says no project is accepting. (Reconciled 2026-12-26 after the post-plan review: a form with no selectable option cannot be submitted, so the operator sees the full list in the relayed result.)
- A project fills between the form appearing and submit: the join is refused with a catalogued code and nothing is half-joined.
- The operator closes the form without choosing: nothing joins (one question, plan D1; clarified 2026-12-26, analysis I8).
- A client that declares no form support: treated as "no form possible".
- Approvals set to never (Codex): treated as "no form possible".
- A session that has already joined runs `/agent-bus`: out of scope for switching. The result says the session is already joined. No form is shown.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | /agent-bus starts the join through a form | As the operator, I want `/agent-bus` in a bare Claude Code or Codex session to start the join with one model step that shows me a form from the bus's own server. In Codex the installer makes the form tool available, with no per-run options typed by the operator. | High | Open | [build] | no |
| FR-002 | Operator answers project then role | As the operator, I want the form to ask me for the project and role (one question, project order), so that only I choose and the model cannot answer or pick. | High | Open | [build] | no |
| FR-003 | Always ask; never join by default | As the operator, I want the form shown even when only one project or role is available, so that nothing ever joins by default (today's single-project auto-pick ends). | High | Open | [build] | no |
| FR-004 | Not-accepting projects and roles are shown | As the operator, I want full projects, a taken lead and a full worker role shown as not accepting rather than silently dropped, so that I see why an expected choice is not available. Where the form cannot disable an option, the marking may be in the form's text. | High | Open | [build] | no |
| FR-005 | Picking lead is the approval | As the operator, I want picking lead in the form to count as my approval, with no second question. | High | Open | [build] | no |
| FR-006 | Submit reaches ready | As the operator, I want a submitted form to join the chosen project and role and reach ready (instructions acknowledged, wake confirmed) without further steps from me. | High | Open | [build] | no |
| FR-007 | Cancel or decline joins nothing | As the operator, I want cancel or decline to join nothing and return a deterministic result that names what happened and the next step. | High | Open | [build] | no |
| FR-008 | No form possible joins nothing | As the operator, I want nothing joined when no form can be shown (a non-interactive client, approvals set to never, a client without form support, or a session without the bus's server). The result must say how to proceed (for a session without the bus's server, start with `agent-bus claude`), and the model never chooses instead. | High | Open | [build] | no |
| FR-009 | Status text is not numbered and carries no internal tags | As the operator, I want join results and status text never to number a status line as a choice or to show internal tags (agent-bus#430 items 1 and 2). | Medium | Open | [build] | no |
| FR-010 | Join-by-command seats unchanged | As the operator, I want scripted and attended seats that join by command today to keep working unchanged. | High | Open | [ratchet] | yes — paired with FR-003 on the same single-project fixture: the command join still succeeds while the form path asks |
| FR-011 | Nothing before /agent-bus | As the operator, I want nothing offered or joined before `/agent-bus` (the behaviour from agent-bus#428 is kept). | High | Open | [ratchet] | yes — paired with FR-001 on the same fixture: no offer before, form after `/agent-bus` |
| FR-012 | Docs state the limit | As the operator, I want the docs to say plainly that the form prevents accidents and is not a security boundary, because a model with a shell could still run the join command or drive the server itself, and a Claude Code `Elicitation` hook can answer a form with no form shown. | Medium | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Deterministic outcomes | 100% of join outcomes (joined, cancelled, declined, form unavailable, not accepting, refused, already joined) return a catalogued code and a next step. The model relays them and decides nothing (Directive 6). | Reliability | High | Open |
| NFR-002 | Abandoned form is harmless | In 100% of runs where the model ends its turn or the client cancels mid-form, nothing joins and no partial state remains, and the next `/agent-bus` succeeds on its first attempt. | Reliability | High | Open |
| NFR-003 | Few operator steps | From `/agent-bus` to ready takes at most 2 form submissions and 0 typed commands from the operator. | Usability | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Join only | Out of scope: status readout, leave, switching project, asking to join a full project, questions on the command line at launch, numbered agent names, program lead approval and role pages. | Business | High | Open |
| C-002 | Rulings stand | The operator's rulings of 2026-12-25 are not reopened: `/agent-bus` is the entry point for Claude and Codex; the join questions are an operator-answered form served by the bus's own server (MCP elicitation); always ask; full choices are shown; picking lead is the approval; nothing before `/agent-bus`. | Business | High | Open |
| C-003 | Sandbox path checks kept | Codex sandbox path checks are not loosened. | Technical | High | Open |
| C-004 | No live change | No change to the live bus or any live host. Testing on the operator's machine uses a scratch profile with full paths, never `~`. | Technical | High | Open |
| C-005 | Not a security boundary | The form prevents accidents. It is not a security boundary, and no requirement claims otherwise. | Technical | Medium | Open |
| C-006 | Choosing changes nothing | Reading the join choices writes nothing: no join starts, no intent changes and no waiting-pool entry appears until the operator submits (ruling, 2026-12-26). | Technical | High | Open |

### Key Entities

- **Join choice set**: the projects the session may see, each with its roles, and for each whether it is accepting and, if not, why.
- **Join outcome**: one catalogued code (joined, cancelled, declined, form unavailable, not accepting, refused, already joined) with a next step.

## Assumptions

- Both clients show the form when they run interactively. The 2026-12-25 spike confirmed this with Claude Code 2.1.358 and Codex 0.171.0.
- In Codex, a model can end its turn about 30 seconds into the form call, which cancels a form still open. The design keeps such a cancel harmless (NFR-002).
- The operator confirms on their own machine that Claude's real auto-mode check allows the form call and that the real models call the step and wait.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a scratch profile, an operator joins a bare Claude Code session from `/agent-bus` to a confirmed wake channel, and a bare Codex session from `$agent-bus` to a bound `hand_polling` session, with 0 typed commands in each. — [build] · no-op passable: no
- **SC-002**: Across the cancel, decline, non-interactive, approvals-never, no-form-support and no-bus-server cases, 0 sessions join and each gets the outcome for the signal the server receives, with a next step. — [build] · no-op passable: no
- **SC-003**: With one project and one role available, the form is shown in 100% of runs and no join happens before submit. — [build] · no-op passable: no
- **SC-004**: The existing join-by-command seat tests and the no-offer-before-/agent-bus tests pass unchanged. — [ratchet] · no-op passable: yes — paired with SC-003 on the same fixture
