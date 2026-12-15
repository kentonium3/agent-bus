---
work_package_id: WP02
title: 'The model: concepts (IC-02)'
dependencies:
- WP01
requirement_refs:
- FR-003
- FR-008
- FR-009
- FR-010
- FR-013
- NFR-002
- NFR-005
planning_base_branch: feat/go-docs-phase1
merge_target_branch: feat/go-docs-phase1
branch_strategy: Planning artifacts for this mission were generated on feat/go-docs-phase1. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/go-docs-phase1 unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-go-docs-phase1-01M9W7K0
base_commit: 7b1325ad9128bf0657a41212e4e8b7c936866905
created_at: '2026-12-15T07:48:51.692612+00:00'
subtasks:
- T008
- T009
- T010
- T011
- T012
- T013
phase: Phase 2 - Reader-facing views
history:
- at: '2026-12-15T07:19:34Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: scribe-sally
authoritative_surface: docs/concepts.md
create_intent:
- docs/concepts.md
- docs/diagrams/work-lifecycle.svg
- docs/diagrams/a-who-is-on-the-bus.svg
- docs/diagrams/d-where-definitions-live.svg
- docs/diagrams/e-a-sessions-life.svg
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/concepts.md
- docs/diagrams/work-lifecycle.svg
- docs/diagrams/a-who-is-on-the-bus.svg
- docs/diagrams/d-where-definitions-live.svg
- docs/diagrams/e-a-sessions-life.svg
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 - The model: concepts (IC-02)

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `scribe-sally` (neutral, traceable documentation)
- **Role**: `implementer`
- **Agent/tool**: `claude` (Claude Opus 5.5). The reviewer is Codex, a different vendor; the implementer never reviews its own work.

---

## Review Feedback

If this WP was returned from review, the reviewer's feedback reference is in the status event log (`spec-kitty agent tasks status --mission go-docs-phase1-01M9W7K0`). Every feedback item is a TODO. Record what you changed with `spec-kitty agent tasks add-history WP02 --note "..." --mission go-docs-phase1-01M9W7K0`.

---

## Delivery posture (quoted verbatim from `postures/lean-delivery@1.md`)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

The project charter (`.kittify/charter/charter.md`) caps review rounds at two per checkpoint and does not relax this posture. This WP writes documentation, not tests. "Test" here means the checks in `kitty-specs/go-docs-phase1-01M9W7K0/checks/`.

## Objectives & Success Criteria

Explain the model a newcomer needs: who is on the bus, where definitions live, a session's life and the work lifecycle.

Done when:
- `docs/concepts.md` explains:
  - projects, programs, roles, sessions and conversations;
  - governance and acknowledgement;
  - grants;
  - work obligations and their states;
  - stall alerts;
  - wake, briefly, linking to collaboration.md (FR-003).
- It states facts 5 and 6 of FR-013: stall alerts never close, reassign or re-execute work, and open work never expires.
- Four SVGs pass `svg_lint.py`: work-lifecycle, A, D and E (FR-008, FR-009).
- All checks pass.

## Context & Constraints

- Sources: research.md rows M1-M19, M16a and D3, and A23 for "control suite". The lifecycle sample comes from the plan page.
- Use WP01's vocabulary (see `docs/architecture.md`) and `docs/diagrams/STYLE.md`.

## Rules for every document and diagram in this mission

1. **As built, at `267fc8d9`.** State only what `research.md` (claim inventory rows A*, M*, C*, T*, decisions D1-D7) supports. If you need a fact that is not there, read the code at that commit yourself, then add a row to your WP's history note with `file:line`. Never write from the target design or from memory.
2. **Cite in the text.** Every component, command or rule names its package (`internal/<pkg>`) or command (`agent-bus <group> <verb>`). File and line numbers stay in research.md, not in the documents.
3. **Design differences.** Where `docs/design/target-design.md` says otherwise, say so in one sentence and link it (`design/target-design.md#<anchor>` from `docs/`).
4. **Privacy (public repository).** Never write the repository owner's handle, a machine, tailnet or host name, an IP address, a personal path, a person's name or quote, a private project name, or an account or hat name. Use placeholders: `<home>`, `<bus root>`, "a Linux server", "project-a", `bus.example.test`. Issue links are relative only: `../../../issues/N` from `docs/`, `../../issues/N` from the root. Never link a private repository.
5. **Style.** Plain, direct sentences. Define a term the first time you use it, or link where it is defined. Each document starts with one sentence saying what it covers. It ends with the "Read next" line from the tasks.md link map, then a horizontal rule and `Describes main at 267fc8d9.`
6. **Diagrams.** Hand-written SVG following `docs/diagrams/STYLE.md` (WP01). Embed each as `![<claim>](diagrams/<file>.svg)`, followed on the next line by a one-line italic caption. 5-9 boxes. The dark panel is built in. No script, style, foreignObject, image or external href.
7. **The four samples on the approved plan page** (one binary with three roles, work lifecycle, roadmap sketch, diagram B; the orchestrator holds the page) are starting points, not truth. Correct every label against the claim inventory. The orchestrator gives the sample's SVG source to the WP that redraws it.

## Checks (run before marking the WP for review)

```bash
CHECKS=kitty-specs/go-docs-phase1-01M9W7K0/checks
python3 -I "$CHECKS/svg_lint.py" <your SVGs>
python3 -I "$CHECKS/link_check.py" <your documents>
"$CHECKS/scope_check.sh" origin/main
"$CHECKS/hygiene_gate.sh" "$PATTERNS" origin/main   # PATTERNS = the private pattern file, kept outside the clone
```

All must pass. Fix and rerun; don't explain a failure away.

## Subtasks & Detailed Guidance

### Subtask T008 - work-lifecycle.svg (from the plan-page sample)

- The orchestrator supplies the sample. Keep its layout. Fix:
  - **The states are delivery and obligation states, not a fifth state.** Relabel:
    - "Assigned": "Request sent", with the line "lead: work assign opens an obligation".
    - "Pending": "Pending", with the line "obligation open, delivery pending".
    - "Begun": "Leased", with the line "assignee holds the claim (work begin)".
    - "Closed": "Closed", with the line "completed, failed or cancelled".
  - Add a small grey box "Stalled", with the line "holder's session ended" (M8). Arrows:
    - Leased to Stalled: "holder gone", dashed purple.
    - Stalled back to Leased: "begin or finish with evidence" (M16a).
    - Stalled to Pending: "reconcile safe_to_retry" (M16a).
  - Keep "work defer" (Leased to Pending) and "work cancel (pending)" (Pending to Closed).
  - Stall-alerts box: keep, with "to the first live lead". Inbound dashed arrows from Pending ("not_begun"), Leased ("inactive") and Stalled ("delivery_stalled"). Mention assignee_gone in the caption.
  - Caption: "Only a guarded finish or an authorized cancel closes an obligation; reads, discussion, progress and wake never do. Stall alerts inform the lead and change nothing. Open work never expires."
- Must stay within 9 boxes: request, pending, leased, stalled, closed and alerts makes 6.

### Subtask T009 - a-who-is-on-the-bus.svg (diagram A)

- **Claim**: the operator runs one control suite per hat; programs group projects; a project has lead and worker roles; each live session is one conversation in one project, backed by an agent.
- **Boxes (8)**:
  1. Operator (teal)
  2. Control suite, "one bus server and store per hat" (orange)
  3. Program, "groups projects; role filter" (purple)
  4. Project, "roles: lead, worker" (teal)
  5. Lead session (teal)
  6. Worker session (teal)
  7. Agent, "machine, provider, model, capabilities" (grey)
  8. Provider conversation, "one live session at a time" (grey)
- **Arrows**:
  - operator to suite: "configures"
  - suite to program and project: "holds"
  - program to project: "groups"
  - project to sessions: "admits by role"
  - session to agent: "runs as"
  - agent to conversation: "speaks through"
- **Caption** (M3): "A conversation has at most one live session, in one project and role; the agent record carries machine, provider and capabilities."
- Don't draw environments as records; they aren't (deployment.md covers that).

### Subtask T010 - d-where-definitions-live.svg (diagram D)

- **Claim**: definitions flow from the operator's sources, through compile and publish, to sessions that acknowledge the exact digest; a new digest marks acknowledgements stale.
- **Boxes (7)**:
  1. Operator (teal)
  2. Charter export, "project, roles with instructions and grants, exceptions; role pack content travels inside" (purple, D3)
  3. Program directive, "program configure" (purple)
  4. Compile and publish, "governance plan, governance publish (digest, revision)" (orange)
  5. Served policy, "effective digest per role" (grey)
  6. Session, "governance inspect, acknowledge exact digest" (teal)
  7. Stale acknowledgement, "instruction_changed sent once per digest" (purple)
- **Arrows**:
  - operator to export: "exports"
  - operator to directive: "configures"
  - export to compile: "plan"
  - compile to served: "publish"
  - served to session: "inspect"
  - session to served: "acknowledge"
  - compile to stale: "new digest", dashed purple
  - stale to session: "re-read and re-acknowledge"
- **Caption**: "Until a session acknowledges the current digest, sends, work and program access are refused with acknowledgement_required (M13)."

### Subtask T011 - e-a-sessions-life.svg (diagram E)

- **Claim**: joining is an intent flow that ends in a session; a session is idle or working while its lease is live, gone when the lease lapses, and can rejoin with continuity until its retire deadline.
- **Boxes (8)**:
  1. Join intent, "project or role, workspace, approval, acknowledgement, channel" (purple)
  2. Idle (teal)
  3. Working (teal); idle and working share a frame labelled "live: lease renewed by refresh and reads"
  4. Gone, "lease lapsed; claims stall" (orange)
  5. Rejoined, "same session, incarnation + 1, new credential" (teal)
  6. Left, "session leave" (grey)
  7. Retired, "retire deadline passed, or removed" (grey)
  8. Restart keeps, "server restart extends live leases; store is durable" (grey note box, M10)
- **Arrows**:
  - intent to idle: "ready"
  - idle to working: "presence"
  - live to gone: "lease expires"
  - gone to rejoined: "rejoin before retire deadline"
  - rejoined to idle
  - live to left: "leave"
  - gone to retired: "retire deadline"
- There is **no "joining" session state** (M7); the intent box is not a session state. Say so in the caption.

### Subtask T012 - docs/concepts.md

Sections:
1. Scope sentence.
2. **Who is on the bus**: embed A. Covers the operator, the control suite (A23), programs (M5), projects and roles (M4), sessions and conversations (M2, M3) and agents (M1).
3. **Joining**: the enrolment boundaries in order (M6) as a numbered list. Name the actors: the operator approves workspace and approval; the agent acknowledges and confirms the channel.
4. **A session's life**: embed E. Covers M7-M10.
5. **Where definitions live**: embed D. Covers M11-M13 and D3. Give the grants list (M19) in one sentence.
6. **Work obligations**: embed the work lifecycle. Cover:
   - M14-M17 and M16a;
   - who may assign (M15);
   - the six FR-013 facts that belong here: only a guarded finish replies to a request (link collaboration.md for the detail); stall alerts never close, reassign or re-execute work; open work never expires.
7. **Stall alerts**: M18 as a small table: rule, when it fires, default.
8. **Wake, briefly**: two sentences, linking to collaboration.md.
9. "Read next" line and footer.

## Branch Strategy

- **Planning branch:** `kitty/mission-go-docs-phase1-01M9W7K0`; planning base and final merge target `feat/go-docs-phase1`.
- **Workspace:** execution worktrees are allocated per computed lane from `lanes.json`. Don't choose a base branch by hand.
- **Implement command:** `spec-kitty agent action implement WP02 --agent claude --mission go-docs-phase1-01M9W7K0`
- **Never push.** Pushing happens once, after consolidate, behind the hygiene gate.

## Definition of Done

- Five files as listed in `owned_files`; no other file changed.
- Checks pass.
- The lifecycle diagram shows exactly the delivery states pending, leased and stalled, plus closed. The text names the obligation states open, completed, failed and cancelled.

## Risks

- **Mixing delivery and obligation states.** Name both, and say which is which (M14).
- **Overstating admission.** The role filter applies only when the program lists one for that project (M5).

## Reviewer Guidance (Codex, read-only)

Check every claim and label against research.md and the code at `267fc8d9`. Report WRONG, UNSUPPORTED or PRIVACY, with file:line.

Specifically check:
- diagram D does not present "role pack" as a separate compiled source;
- diagram E has no joining state;
- the lifecycle diagram's transitions match `internal/messaging/work.go`, `defer.go`, `cancel.go` and `reconcile.go`.
