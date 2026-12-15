---
work_package_id: WP05
title: Front door, design pointer and newcomer pass (IC-05)
dependencies:
- WP01
- WP02
- WP03
- WP04
requirement_refs:
- FR-001
- FR-012
- NFR-002
- NFR-003
- NFR-004
planning_base_branch: feat/go-docs-phase1
merge_target_branch: feat/go-docs-phase1
branch_strategy: Planning artifacts for this mission were generated on feat/go-docs-phase1. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/go-docs-phase1 unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-go-docs-phase1-01M9W7K0
base_commit: 0a286d6403f6c621e2328222ab73f96361cd250e
created_at: '2026-12-15T08:43:11.674536+00:00'
subtasks:
- T023
- T024
- T025
- T026
- T027
phase: Phase 3 - Front door and polish
history:
- at: '2026-12-15T07:19:34Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: scribe-sally
authoritative_surface: README.md
create_intent: []
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- README.md
- docs/design/README.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 - Front door, design pointer and newcomer pass (IC-05)

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `scribe-sally` (neutral, traceable documentation)
- **Role**: `implementer`
- **Agent/tool**: `claude` (Claude Opus 5.5). The reviewer is Codex, a different vendor; the implementer never reviews its own work.

---

## Review Feedback

If this WP was returned from review, the reviewer's feedback reference is in the status event log (`spec-kitty agent tasks status --mission go-docs-phase1-01M9W7K0`). Every feedback item is a TODO. Record what you changed with `spec-kitty agent tasks add-history WP05 --note "..." --mission go-docs-phase1-01M9W7K0`.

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

Make the README the entry point. Point the design README at the new documents. Read the whole set cold and fix what a newcomer would trip on.

Done when:
- The README's top section says what agent-bus is, its status and a reading order. It embeds `docs/diagrams/system-at-a-glance.svg`. The existing build line, hygiene paragraph, `## Work` section and `## Windows attended participation` section follow it, unchanged except for T024 (FR-001).
- The README's two owner-handle issue references are relative links (D5).
- `docs/design/README.md` has exactly one added line and nothing else changed (FR-012).
- A newcomer pass by Claude Sonnet 5.5 (not the implementer's model) has run over all six documents. Each finding is fixed or answered (NFR-004).
- All whole-set checks pass (T027).

## Context & Constraints

- Sources:
  - the current `README.md` (122 lines at `267fc8d9`);
  - research.md D5 and D7;
  - the five documents from WP01-WP04, which are merged into this lane's base before you start.
- The README's `## Work` and `## Windows attended participation` headings must keep their exact text, because collaboration.md and deployment.md link their anchors.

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

### Subtask T023 - README front door

Replace lines 1-5 (the title, the one-paragraph description and the "See the design docs" sentence) with:
1. `# Agent Bus`, then 2-3 sentences: a local-first message bus and control suite for coordinating AI coding agents across machines, written in Go, as one binary. Agents join projects in roles, take assigned work, and talk through a bus server that owns the record.
2. **Status**: one short paragraph. In active development. Slices 1-6 are complete, and the cutover from the earlier Python bus is done. Link `docs/roadmap.md`. No dates other than what the roadmap already states.
3. Embed the system-at-a-glance diagram, with a one-line caption.
4. **Reading order**: a numbered list of the five documents, one line each, saying what each answers:
   - architecture, how it is built;
   - concepts, the model;
   - collaboration, how agents communicate;
   - deployment, what runs where;
   - roadmap, where it is going.
   Then one line: "The detailed target design and contracts are in `docs/design/`; the documents above describe what is built."
5. Then the existing content as it is: the build code block, the hygiene paragraph, `## Work` and `## Windows attended participation`.

Keep the whole new top section under about 40 lines.

### Subtask T024 - Relative issue links in the README

At `267fc8d9`, lines 102 and 116 contain `<owner>/agent-bus#119` and `<owner>/agent-bus#170`, with the owner handle written out. Replace each with a relative Markdown link: `[#119](../../issues/119)` and `[#170](../../issues/170)`. Grep the README afterwards for the owner handle. There must be no match.

Also check every other `#NNN` in the README. Bare `#171` and `#182` don't render as links in a file view, so make them relative links too. This is a cheap fold under the posture.

### Subtask T025 - docs/design/README.md (one line)

Add exactly one line after the first paragraph ("This is the design package for the agent bus control suite."):

```
It holds the target design and contracts; [the documents one level up](../architecture.md) describe what is built.
```

Change nothing else. `scope_check.sh` enforces `+1 -0`.

### Subtask T026 - Newcomer pass (Claude Sonnet 5.5)

1. The orchestrator spawns a reviewer subagent on model `sonnet` (Claude Sonnet 5.5; the implementer is Opus 5.5) with a prompt that:
   - gives the six documents and the diagram files, and nothing else: no research.md, no code;
   - asks it to read as an outside engineer new to the project, and to answer SC-001's five questions from the documents alone;
   - asks it to list every term used before it is defined or linked, every dead end, every contradiction between documents and every diagram whose caption does not match its picture;
   - quotes the lean-delivery posture verbatim and asks for each finding to be triaged as likely, plausible or rare.
2. Fix every "likely" finding; fold "plausible" ones when cheap. Fixes in WP01-WP04's files are out-of-map edits. Record each with a one-line rationale in this WP's history note (`spec-kitty agent tasks add-history WP05 --note ...`).
3. Keep the reviewer's report out of the repository: spec-kitty#7951 refuses mission-branch commits made outside a WP at consolidate, and this WP cannot own `kitty-specs/` paths. Record a summary in this WP's history note (`add-history`): the findings by triage class, and each fix with its file. The orchestrator carries the summary into the PR description.
4. This is a degraded check in one respect: same vendor, different model. The Codex WP review that follows supplies the cross-vendor check.

### Subtask T027 - Whole-set checks

```bash
python3 -I "$CHECKS/svg_lint.py" docs/diagrams/*.svg              # 12 files, all ok
python3 -I "$CHECKS/link_check.py" README.md docs/*.md            # all ok
"$CHECKS/scope_check.sh" origin/main                              # scope: ok
"$CHECKS/hygiene_gate.sh" "$PATTERNS" origin/main                 # hygiene: ok
go vet ./... && go test ./...                                     # unchanged code still green
```

## Branch Strategy

- **Planning branch:** `kitty/mission-go-docs-phase1-01M9W7K0`; planning base and final merge target `feat/go-docs-phase1`.
- **Workspace:** execution worktrees are allocated per computed lane from `lanes.json`. Don't choose a base branch by hand.
- **Implement command:** `spec-kitty agent action implement WP05 --agent claude --mission go-docs-phase1-01M9W7K0`
- **Never push.** Pushing happens once, after consolidate, behind the hygiene gate.

## Definition of Done

- README and the design README changed as specified. Any out-of-map newcomer-pass fixes are recorded with a rationale.
- The newcomer-pass summary (findings and fixes) is in this WP's history note.
- Every T027 check passes.

## Risks

- **Breaking anchors.** Keep the `## Work` and `## Windows attended participation` heading text exact.
- **Leaving an owner handle in the README.** The path scan scans the whole README file, so it will catch it.

## Reviewer Guidance (Codex, read-only)

- Check that the README top is accurate against research.md, that the existing sections are unchanged apart from the link fixes (`git diff` the README), that the design README diff is exactly one added line, and that every newcomer-pass fix in other files is factually right.
- Report WRONG, UNSUPPORTED or PRIVACY, with file:line.
