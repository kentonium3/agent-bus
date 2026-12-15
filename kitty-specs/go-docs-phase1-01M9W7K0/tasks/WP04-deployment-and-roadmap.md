---
work_package_id: WP04
title: Deployment and roadmap (IC-04)
dependencies:
- WP01
requirement_refs:
- FR-005
- FR-006
- FR-008
- FR-009
- FR-010
- NFR-002
- NFR-004
- NFR-005
planning_base_branch: feat/go-docs-phase1
merge_target_branch: feat/go-docs-phase1
branch_strategy: Planning artifacts for this mission were generated on feat/go-docs-phase1. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/go-docs-phase1 unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-go-docs-phase1-01M9W7K0
base_commit: 0c4c5428d3201c8d90202ba9768205c387891e7a
created_at: '2026-12-15T07:50:44.302246+00:00'
subtasks:
- T018
- T019
- T020
- T021
- T022
phase: Phase 2 - Reader-facing views
history:
- at: '2026-12-15T07:19:34Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: scribe-sally
authoritative_surface: docs/
create_intent:
- docs/deployment.md
- docs/roadmap.md
- docs/diagrams/f-environments-and-controller.svg
- docs/diagrams/roadmap-lanes.svg
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/deployment.md
- docs/roadmap.md
- docs/diagrams/f-environments-and-controller.svg
- docs/diagrams/roadmap-lanes.svg
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 - Deployment and roadmap (IC-04)

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `scribe-sally` (neutral, traceable documentation)
- **Role**: `implementer`
- **Agent/tool**: `claude` (Claude Opus 5.5). The reviewer is Codex, a different vendor; the implementer never reviews its own work.

---

## Review Feedback

If this WP was returned from review, the reviewer's feedback reference is in the status event log (`spec-kitty agent tasks status --mission go-docs-phase1-01M9W7K0`). Every feedback item is a TODO. Record what you changed with `spec-kitty agent tasks add-history WP04 --note "..." --mission go-docs-phase1-01M9W7K0`.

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

Show what runs where (the controller host per hat, and the environments that run agents) and where the project is going.

Done when:
- `docs/deployment.md` covers:
  - the controller host;
  - install, update and rollback;
  - agent machines and their files;
  - launching sessions;
  - platforms;
  - the planned resource pool (FR-005).
- `docs/roadmap.md` shows the Done, Next and Later lanes as proposed, each item with a relative public-issue link or "no public issue yet" (FR-006).
- Diagram F and the roadmap-lanes diagram pass `svg_lint.py`.
- All checks pass.

## Context & Constraints

- Sources: research.md rows A3, A5, A13-A20, A22, A23 and the "Roadmap sources" section. The roadmap sketch comes from the plan page.
- **Environments (operator decision, 2026-12-15).** Today an environment is just a machine with an OS. In code, a session's agent record carries the machine, provider and capabilities (M1). The resource pool (physical resources plus agent attributes) is a future feature: draw it only dashed and labelled planned, and put it on the roadmap.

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

### Subtask T018 - f-environments-and-controller.svg (diagram F)

- **Claim**: one controller host per hat runs the server, manager and status page. Each environment (a machine and OS) runs provider CLIs, agents, wake channels and workspaces. Sessions are started by the operator's launch line or by `seat start`. The resource pool is planned.
- **Boxes (8)**:
  1. Controller host, "bus server, manager, status page; one per hat" (orange)
  2. Store, "store.db in the bus root" (grey)
  3. Linux server, "provider CLI, agents, wake channels, workspaces" (teal)
  4. Windows desktop, "attended sessions only" (teal)
  5. macOS laptop (teal)
  6. Launch line, "launch print: operator pastes it" (grey)
  7. Seat start, "operator: detached terminal session on linux/macOS" (grey)
  8. Resource pool, PLANNED, dashed outline, "machines plus agent attributes" (purple)
- **Arrows**: each environment to the controller: "HTTPS"; launch line and seat start to the environments: "starts a session"; resource pool to the environments: dashed, "planned".
- **Caption**: "Today an environment is a machine and OS; a session's agent carries machine, provider and capabilities. The resource pool is planned, not built."
- **Windows box**: say "attended (operator starts the provider); no managed seat". Check this against `internal/launcher/backend.go:48` and the README's Windows section.

### Subtask T019 - docs/deployment.md

Sections:
1. Scope sentence.
2. **Controller host**:
   - one control suite per hat (A23): `controller configure`, `controller run` as an OS service (launchd, systemd or Task Scheduler, A22);
   - the bus root files (A17);
   - the status page and health (A13).
3. **Install, update, rollback**: A14 and A15, in the corrected order (the pointer swap, then migrate). `install plan` then `install apply --approve <digest>`; `install rollback`.
4. **Agent machines**: embed F. Then:
   - `install configure`;
   - client files (A16), with generic paths (`<home>/.config/agent-bus/`);
   - the trust root pinning (A20).
5. **Starting sessions**: `launch print` (A18); `seat start` and terminal seats; hosted seats described generically (A19); the Windows attended path (link `../README.md#windows-attended-participation`).
6. **Platforms**: A22.
7. **Planned: the resource pool**: two sentences and a link to roadmap.md.
8. "Read next" line and footer.

### Subtask T020 - roadmap-lanes.svg (from the plan-page sketch)

- The orchestrator supplies the sketch. Keep its lanes.
- Title: "Roadmap (proposal; the operator confirms it in review)".
- **Done** lane: "Slices 1-6: join, governance, work lifecycle, wake, status, install and update; cutover from the Python bus".
- **Next**: Stall detection; Promises and waits; Desired Outcomes RFC; Decisions RFC.
- **Later**: Hosted suites for colleagues; Codex parity; Capability-aware assignment; Resource pool.
  - With the resource pool that's 4 boxes in Later. The Done banner and 8 lane boxes make 9 filled boxes, which is fine.
- Caption: "Each item links to its public issue where one exists. Order within a lane is not a commitment."

### Subtask T021 - docs/roadmap.md

- Scope sentence; embed the lanes diagram.
- Then three sections (Done, Next, Later), each a table: item, one-line description, link.
- **Links** (relative, from `docs/`):
  - Stall detection: `../../../issues/114`.
  - Hosted suites for colleagues: `../../../issues/204`.
  - Codex parity: `../../../issues/200`.
  - Capability-aware assignment: `../../../issues/202`.
  - Release compare (a Next-lane line item, not a diagram box): `../../../issues/214`.
  - Promises and waits; Desired Outcomes RFC; Decisions RFC; resource pool: "no public issue yet".
  - Done: link `design/slice-plan.md`.
- Add one sentence saying the lanes are a proposal the operator confirms.
- "Read next" line (back to `../README.md`) and footer.

### Subtask T022 - Checks and self-review

Run the checks. Confirm with `gh issue view <n>` that every issue link is a public issue in this repository. Re-read both documents against the claim rows.

## Branch Strategy

- **Planning branch:** `kitty/mission-go-docs-phase1-01M9W7K0`; planning base and final merge target `feat/go-docs-phase1`.
- **Workspace:** execution worktrees are allocated per computed lane from `lanes.json`. Don't choose a base branch by hand.
- **Implement command:** `spec-kitty agent action implement WP04 --agent claude --mission go-docs-phase1-01M9W7K0`
- **Never push.** Pushing happens once, after consolidate, behind the hygiene gate.

## Definition of Done

- Four files as listed in `owned_files`; no other file changed.
- Checks pass; every issue link resolves.
- Diagram F's resource pool is dashed and labelled planned.

## Risks

- **Machine names.** Examples like "a Linux server" only; never a real host.
- **Implying automatic starts.** No server-side process starts sessions (A18).

## Reviewer Guidance (Codex, read-only)

Check every claim and label against research.md and the code at `267fc8d9`. Report WRONG, UNSUPPORTED or PRIVACY, with file:line.

Specifically check:
- the install order against `internal/install/apply.go:306-325`;
- the Windows box against `internal/launcher/backend.go:48`;
- every roadmap link's depth and issue number.
