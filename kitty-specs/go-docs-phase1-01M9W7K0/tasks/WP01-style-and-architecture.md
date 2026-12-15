---
work_package_id: WP01
title: Diagram style and the architecture view (IC-01)
dependencies: []
requirement_refs:
- FR-002
- FR-007
- FR-008
- FR-010
- FR-011
- FR-013
- NFR-001
- NFR-002
- NFR-005
planning_base_branch: feat/go-docs-phase1
merge_target_branch: feat/go-docs-phase1
branch_strategy: Planning artifacts for this mission were generated on feat/go-docs-phase1. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/go-docs-phase1 unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-go-docs-phase1-01M9W7K0
base_commit: 86dd44de214e452af3c2f05b53f15e66b6fb9102
created_at: '2026-12-15T07:29:54.091265+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
phase: Phase 1 - Foundation
history:
- at: '2026-12-15T07:19:34Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: scribe-sally
authoritative_surface: docs/
create_intent:
- docs/diagrams/STYLE.md
- docs/architecture.md
- docs/diagrams/system-at-a-glance.svg
- docs/diagrams/one-binary-three-roles.svg
- docs/diagrams/component-map.svg
- docs/diagrams/record-ownership.svg
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/diagrams/STYLE.md
- docs/architecture.md
- docs/diagrams/system-at-a-glance.svg
- docs/diagrams/one-binary-three-roles.svg
- docs/diagrams/component-map.svg
- docs/diagrams/record-ownership.svg
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 - Diagram style and the architecture view (IC-01)

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `scribe-sally` (neutral, traceable documentation)
- **Role**: `implementer`
- **Agent/tool**: `claude` (Claude Opus 5.5). The reviewer is Codex, a different vendor; the implementer never reviews its own work.

---

## Review Feedback

If this WP was returned from review, the reviewer's feedback reference is in the status event log (`spec-kitty agent tasks status --mission go-docs-phase1-01M9W7K0`). Every feedback item is a TODO. Record what you changed with `spec-kitty agent tasks add-history WP01 --note "..." --mission go-docs-phase1-01M9W7K0`.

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

Write down the shared diagram rules, then describe how the running system is built: containers, components by package, record ownership and seams. Every later WP uses this WP's rules and vocabulary.

Done when:
- `docs/diagrams/STYLE.md` records every rule in data-model.md's Diagram table (FR-007).
- `docs/architecture.md` covers:
  - the containers (one binary, three roles);
  - components by package;
  - record ownership;
  - seams;
  - the differences from the target design, T1-T8 (FR-002, FR-010, FR-011).
- It states facts 1-3 of FR-013 in D2's wording, and cites issue 214 for the release-compare gap.
- Four SVGs exist and pass `svg_lint.py`: system-at-a-glance, one-binary-three-roles, component-map and record-ownership (FR-008, NFR-005).
- All checks pass.

## Context & Constraints

- Sources: research.md D1, D2, D5, D6, rows A1-A23 and T1-T8; data-model.md (the Document and Diagram tables); spec.md FR-002, FR-007, FR-008, FR-010, FR-011 and FR-013.
- Vocabulary this WP fixes, which the other WPs reuse:
  - **bus server** (`controller run`)
  - **manager** (the sweeper inside it)
  - **store**
  - **bus root**
  - **CLI**
  - **wake channel** (`attach`)
  - **control suite**: one store per controller root, stamped with a hat and an origin (A23). Say "hat" only as the concept, never a hat's name.
  - **status page**
  - **install root**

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

### Subtask T001 - docs/diagrams/STYLE.md

- **Purpose**: One place that says how every diagram is drawn (FR-007).
- **Steps**:
  1. Sections: Ground and frame; Colours (a table of the four colours with stroke, fill and meaning, exactly as in data-model.md); Boxes; Arrows (light labelled verbs; dashed purple means a signal or feedback, not a call); Grouping (thin grey `#4a4a4a` frame with a plain label); Planned parts (dashed outline plus the word "planned"); Size (one figure, one claim, 5-9 boxes; split if more); Text (13 px bold title top left; 1-2 caption lines in `#9a9a9a` bottom left; `font-family="Instrument Sans,sans-serif"`; GitHub shows the sans-serif fallback because an SVG shown as an image loads no web fonts); Files (hand-written SVG in `docs/diagrams/`, `role="img"`, an `aria-label` stating the claim, no script, style, foreignObject, image or external href, a full-size `#000` panel as the first drawn element); Embedding (Markdown image plus a one-line italic caption).
  2. Add a short "Checking a diagram" section that points to `svg_lint.py` by its mission path. Don't copy the script.
  3. Include a minimal skeleton SVG in a fenced code block: panel, title, one box, one arrow and one caption line, so authors can copy it.
- **Validation**: every rule in data-model.md's Diagram table appears in STYLE.md.

### Subtask T002 - system-at-a-glance.svg (the README embeds it)

- **Claim**: agents on many machines talk to one bus server per control suite over HTTPS; the server owns the store; the operator reads the status page.
- **Boxes (7)**:
  1. Operator (teal).
  2. Agent machine (grey frame) holding Provider CLI (grey), CLI (teal) and Wake channel (purple). The frame is not a box.
  3. Bus server (orange).
  4. Manager (purple, drawn inside the server's frame).
  5. Store (grey).
  6. Status page (grey).
- **Arrows**:
  - CLI to server: "HTTPS".
  - Server to wake channel: "long poll returns", dashed purple.
  - Server to store: "only writer while running".
  - Operator to status page: "reads".
- **Caption**: "Agents call one bus server over HTTPS; the server alone writes its store while it runs." Keep it general; detail belongs in the next diagram.

### Subtask T003 - one-binary-three-roles.svg (from the plan-page sample)

- The orchestrator supplies the sample SVG. Keep its layout and colours. Change these labels:
  - Server box line: `agent-bus controller run` (correct as is).
  - Wake channel box line: `agent-bus attach` (correct).
  - Machine-files box: `client config, credentials, attempts` (A16).
  - Dashed purple arrow label: "long poll; channel confirm". The sample's "claim, ack" is the handover facet and too detailed here.
  - Server group frame label: "Controller host, one control suite per hat".
  - **Caption line 1 must be replaced.** "a version mismatch is refused, never negotiated" is wrong (D2). Use: "Client and server are the same binary; releases aren't compared, only the schema version and the store format (D2)."
  - Caption line 2: "The provider starts the wake channel for one conversation only." (A4)
  - aria-label: state that claim.
- Box count must be 5-9 (the sample has 7 filled boxes).

### Subtask T004 - component-map.svg

- **Claim**: the server is a few owner packages behind one API; each owns its records.
- **Boxes (9)**:
  - api (orange: "HTTPS routes, auth, retry keys")
  - identity
  - governance
  - membership
  - messaging (teal: the main path)
  - manager (purple: "deadline sweeper, alerts")
  - status
  - roster (grey: "eligibility view, owns nothing")
  - storage (grey: "bbolt, one handle per owner")
- **Arrows**: api to each owner, "calls"; owners to storage, "own families"; manager to messaging and membership, "drives deadlines through their own rules" (dashed purple, A12).
- **Caption**: "Each package owns its record families; others read through its API (P3). The manager's sweeper drives other owners' deadline rules through their own code."
- If 9 boxes plus arrows get crowded, drop status and say so in the caption.

### Subtask T005 - record-ownership.svg

- **Claim**: one writer per record family.
- **Layout**: 6-7 owner boxes, each listing its families in the plain line, abbreviated:
  - identity: "credentials, registration keys, lockouts"
  - governance: "projects, roles, policies, programs"
  - membership: "agents, intents, sessions, seats, acks"
  - messaging: "messages, deliveries, obligations, inbox"
  - manager: "alerts"
  - status: "observations, counters"
  - storage: "meta, migrations, retry keys"
- Group them all inside a grey frame "store.db (one per bus root)".
- **Caption**: "Every record family has exactly one owner package; the store lock keeps a second server out (A8, A9)."

### Subtask T006 - docs/architecture.md

Sections, in order:
1. One-sentence scope.
2. **The system at a glance**: embed T002, followed by 3-5 sentences.
3. **One binary, three roles**: embed T003.
   - CLI (local or HTTPS operations, A2), wake channel (A4) and server (A3).
   - The manager runs inside the server (A5).
   - The command groups (A6) as a compact list.
   - Facts 1 and 3 of FR-013 in D2's wording, citing issue 214.
4. **Components**: embed T004, then a table of package and responsibility (A10).
5. **Record ownership**: embed T005. Fact 2 of FR-013 in D2's store-writer wording (offline maintenance included), and the in-process one-handle-per-owner rule (A8, A9).
6. **Transport and identity**: A20, plus credential kinds (operator, base, session; registration keys) without paths.
7. **Seams**: A21 as a short list. Name only what exists; the provider adapter has Claude Code only.
8. **Where this differs from the target design**: T1-T8 as a table: "the target design says" / "the code does" / link. T1 links `../../../issues/214`. T8 is one sentence noting the design document marks itself superseded.
9. "Read next" line and footer.

Keep it to roughly 200-350 lines of Markdown. Prefer tables to long prose.

### Subtask T007 - Checks and self-review

1. Run the four checks above on your files.
2. Re-read architecture.md against research.md row by row. Every claim maps to a row or to a new citation in your history note.
3. Confirm none of these appear: owner handle, host names, IPs, personal paths. The gate checks the patterns; you check meaning.
4. `go vet ./...` must still pass. Nothing in Go changed, so this is a ratchet.

## Branch Strategy

- **Planning branch:** `kitty/mission-go-docs-phase1-01M9W7K0`; planning base and final merge target `feat/go-docs-phase1`.
- **Workspace:** execution worktrees are allocated per computed lane from `lanes.json`. Don't choose a base branch by hand.
- **Implement command:** `spec-kitty agent action implement WP01 --agent claude --mission go-docs-phase1-01M9W7K0`
- **Never push.** Pushing happens once, after consolidate, behind the hygiene gate.

## Definition of Done

- Six files exist as listed in `owned_files`, and no other file changed.
- All checks pass, and the lint shows 5-9 boxes for each SVG.
- No sentence states the brief's original facts 1 or 2.
- History note lists any claim added beyond research.md, with `file:line`.

## Risks

- **Over-claiming the manager.** It writes only alerts; it drives other owners' rules through their code (A12, T2).
- **Status page.** It is one HTML page needing an operator bearer, not "status pages" a browser can open (A13, T6).
- **Hosted seats** are linux/darwin and switched per suite. Describe them generically ("a supported local coding-agent host"); no product names are needed (A19).

## Reviewer Guidance (Codex, read-only)

Check every factual sentence and every diagram label against research.md and the code at `267fc8d9`. Report each finding as:
- WRONG (the code says otherwise; file:line), or
- UNSUPPORTED (no row and no citation), or
- PRIVACY.

Also check:
- STYLE.md covers data-model.md's Diagram table.
- T003's caption no longer says a version mismatch is refused.
- The T1 row links issue 214 relatively.
