---
work_package_id: WP03
title: 'How agents communicate: collaboration (IC-03)'
dependencies:
- WP01
requirement_refs:
- FR-004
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
base_commit: 7331d95a46f31d1e5849f5957617ca54f9012957
created_at: '2026-12-15T07:49:47.434188+00:00'
subtasks:
- T014
- T015
- T016
- T017
phase: Phase 2 - Reader-facing views
history:
- at: '2026-12-15T07:19:34Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: scribe-sally
authoritative_surface: docs/collaboration.md
create_intent:
- docs/collaboration.md
- docs/diagrams/b-one-work-request.svg
- docs/diagrams/c-channels-and-protocols.svg
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/collaboration.md
- docs/diagrams/b-one-work-request.svg
- docs/diagrams/c-channels-and-protocols.svg
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 - How agents communicate: collaboration (IC-03)

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `scribe-sally` (neutral, traceable documentation)
- **Role**: `implementer`
- **Agent/tool**: `claude` (Claude Opus 5.5). The reviewer is Codex, a different vendor; the implementer never reviews its own work.

---

## Review Feedback

If this WP was returned from review, the reviewer's feedback reference is in the status event log (`spec-kitty agent tasks status --mission go-docs-phase1-01M9W7K0`). Every feedback item is a TODO. Record what you changed with `spec-kitty agent tasks add-history WP03 --note "..." --mission go-docs-phase1-01M9W7K0`.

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

Show how agents communicate: one work request as events, and the channels and protocols, with the message kinds each scope allows.

Done when:
- `docs/collaboration.md` covers:
  - message kinds by scope;
  - addressing;
  - replies and work;
  - delivery and retries;
  - wake and the channel handshake;
  - MCP tools versus the CLI;
  - the envelope;
  - program messaging (FR-004).
- It states fact 4 of FR-013: only a guarded `work finish` replies to a work request, and `message reply` naming a request is refused by design (`reply_target_invalid`). It cites public issue 191 as related.
- Diagrams B and C pass `svg_lint.py` (FR-008, FR-009).
- All checks pass.

## Context & Constraints

- Sources: research.md rows C1-C16, D4, and M15/M16 for work. The diagram B sample comes from the plan page.
- Link the README's Work section (`../README.md#work`) for the full table of work actions. Don't duplicate it.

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

### Subtask T014 - b-one-work-request.svg (diagram B, from the plan-page sample)

- The orchestrator supplies the sample. Keep the lifelines and the "control suite" frame around server and manager. Fix:
  - Step 2 label: "2. long poll returns (any committed write wakes it)" (D4). Remove "wake hint" wording.
  - Step 3: "3. channel notice: deliveries pending".
  - Step 4: "4. message read, then work begin: claim".
  - Step 5: "5. progress relates_to the request; resets inactivity".
  - The unnumbered lead wake: "lead woken if it has pending deliveries". Keep it dashed.
  - Step 6: "6. alert, only if stalled: not_begun, inactive". Keep it dashed, from the manager.
  - Step 7: "7. work finish: reply with outcome (guarded)".
  - Step 8: "8. reply delivered; lead's long poll returns".
  - Caption: keep the sample's two lines, but say "only the worker's finish (7) or an authorized cancel closes the obligation".
- Lifeline boxes count as boxes: lead, server, manager, wake channel, worker, plus "obligation closed" makes 6.

### Subtask T015 - c-channels-and-protocols.svg (diagram C)

- **Claim**: three planes. Agents call the server over HTTPS through the CLI or MCP tools. The server wakes the wake channel by long poll, and the channel reaches the provider over stdio. The operator configures and reads status. Project scope and program scope allow different kinds.
- **Boxes (8)**:
  1. Provider conversation (teal)
  2. Wake channel, "agent-bus attach: MCP on stdio; 21 tools" (purple)
  3. CLI, "agent-bus <group> <verb>" (teal)
  4. Bus server, "/v1/<noun>/<verb> over HTTPS, one envelope" (orange)
  5. Operator CLI, "controller, governance, project, program, seat" (teal)
  6. Status page, "operator bearer" (grey)
  7. Project scope, "send: question, progress, blocker" (purple)
  8. Program scope, "send: question, blocker, note, proposal, decision" (purple)
- **Arrows**:
  - provider to wake channel: "stdio (MCP)"
  - wake channel to provider: "channel notice", dashed purple
  - CLI to server and wake channel to server: "HTTPS calls"
  - server to wake channel: "long poll returns", dashed purple
  - operator CLI to server: "configure"
  - operator to status page: "reads"
- Three thin grey frames label the planes: "agent calls", "wake", "operator".
- **Caption**: "Requests come only from work assign, replies to requests only from work finish, and alerts only from the manager."

### Subtask T016 - docs/collaboration.md

Sections:
1. Scope sentence.
2. **One work request, as events**: embed B and narrate the steps, citing commands. Mention the cooperative and force cancel paths in one sentence and link concepts.md.
3. **Channels and protocols**: embed C. Then:
   - the envelope (C14), as a field list;
   - exit codes 0, 2 and 3;
   - routes (C15);
   - retry keys and attempts (C8).
4. **Message kinds**: a table of kind, who creates it, and which scope allows it (C1-C3). State the aliases: `blocked` becomes `blocker`; program `progress` becomes `note`; `response` is refused (T7, with a link to the target design).
5. **Replies and work**: C4 and C5. Fact 4 of FR-013, plus "Related: see issue 191 (`../../../issues/191`)."
6. **Addressing**: C6 and C7, including requester succession and `role_vacant`.
7. **Delivery**: one delivery per recipient; the consumption states; `message ack`; at least once (C8).
8. **Wake**:
   - D4 and C9-C12: what wakes, what the channel shows, the confirm-nonce handshake, preferences (project-only filters; program deliveries are always presented while wake is on);
   - "a wake never changes work" (C11).
9. **MCP tools and the CLI**: C13, gaps stated plainly.
10. **Program messaging**: C16.
11. "Read next" line and footer.

## Branch Strategy

- **Planning branch:** `kitty/mission-go-docs-phase1-01M9W7K0`; planning base and final merge target `feat/go-docs-phase1`.
- **Workspace:** execution worktrees are allocated per computed lane from `lanes.json`. Don't choose a base branch by hand.
- **Implement command:** `spec-kitty agent action implement WP03 --agent claude --mission go-docs-phase1-01M9W7K0`
- **Never push.** Pushing happens once, after consolidate, behind the hygiene gate.

## Definition of Done

- Three files as listed in `owned_files`; no other file changed.
- Checks pass.
- Diagram B has no "wake hint". The kinds table matches `internal/messaging/messages.go:35,65-68`.

## Risks

- **Overstating MCP.** `message_send` lacks `relates_to` and program sends; there is no MCP program read or work defer (C13).
- **Implying human routing.** `role:operator` is refused (C6). Don't suggest agents can message the operator through the bus.

## Reviewer Guidance (Codex, read-only)

Check every claim and label against research.md and the code at `267fc8d9`. Report WRONG, UNSUPPORTED or PRIVACY, with file:line.

Specifically check:
- the kinds table against `messages.go`;
- the wake preference wording against `internal/wake/notify.go:22-91`;
- the handshake against `internal/wake/confirm.go`.
