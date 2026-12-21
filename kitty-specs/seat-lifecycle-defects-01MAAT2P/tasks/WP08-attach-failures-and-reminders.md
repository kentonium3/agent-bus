---
work_package_id: WP08
title: Operator-visible attach failures and wake reminders (IC-06, IC-05 client)
dependencies: [WP01, WP07]
requirement_refs:
- FR-004
- FR-006
- SC-003
planning_base_branch: feat/seat-lifecycle-defects
merge_target_branch: feat/seat-lifecycle-defects
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-defects. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-defects unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-defects-01MAAT2P
base_commit: cf6645ba908ed6992e0dacf6b22b999f8a092aaa
created_at: '2026-12-21T05:32:14.148739+00:00'
subtasks: [T035, T036, T037, T038]
phase: Phase 3 — Wake client and local surfaces
agent: claude
history:
- at: '2026-12-20T23:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: [internal/wake/attach_terminal_test.go]
execution_mode: code_change
model: ''
owned_files: [internal/wake/attach.go, internal/wake/mcp.go, internal/wake/poller.go, internal/cli/client.go, internal/wake/attach_terminal_test.go, internal/wake/poller_test.go, internal/cli/client_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP08 – Operator-visible attach failures and wake reminders (IC-06, IC-05 client)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter (or any user-defined profile), and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

**Read this first if you are implementing this task!**

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete. Feedback items are your implementation TODO list.
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP08 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `` `<div>` ``, `` `<script>` ``
Use language identifiers in code blocks: ````go`,````bash`

---

## Delivery posture (quoted verbatim from postures/lean-delivery@1.md)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

The source posture has no digest line; this recorded line is copied verbatim from the style template:

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Done when:

- [ ] Terminal attach refusal emits one final channel notification with code/message/next_step, full stderr, and exit 2 (FR-006, SC-003).
- [ ] CLI accepts/render acknowledgement_stale and workspace_unverified while JSON stdout stays one document (FR-004, NFR-003).
- [ ] Stale wake notifications include one inspect-command reminder per stale scope; current sessions do not carry reminders (FR-004).
- [ ] The one required supervisor_test.go assertion edit is recorded out of map and agrees with WP07 (FR-006).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-defects-01MAAT2P/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Later decisions in plan.md and research.md R-11/R-12 supersede the earlier marker-digest and workspace-precedence drafts in R-2/R-6.
- Implementation uses Go 1.27.4 and the standard library. No new dependency or compatibility reader.
- Use temporary fixtures and generic references. Never print credentials, launch proofs or confirmation handles in diagnostic evidence.
- AD-6/AD-7, IC-06/IC-05 client, K-6/K-7 govern this WP; K-8's workspace warning acceptance shares the CLI registry.
- Terminal supervisor result is returned at `internal/wake/supervisor.go:800` and handled around `internal/wake/supervisor.go:201`; attach currently writes the bare code at `internal/wake/attach.go:103` and `internal/wake/attach.go:157`.
- Channel write/handshake paths are at `internal/wake/mcp.go:69` and `internal/wake/mcp.go:147`; inbox poll drops warning context at `internal/wake/poller.go:130`.
- CLI warning shape/decoder/rendering are at `internal/cli/client.go:182`, `internal/cli/client.go:243`, `internal/cli/client.go:251` and `internal/cli/client.go:260`.
- **Recorded out-of-map edit:** WP07 owns `internal/wake/supervisor_test.go:482`, which pins attach exit code and stderr. Update only that obsolete assertion for full stderr, retain exit 2, and record its one-line rationale via `spec-kitty agent tasks add-history WP08 --note "internal/wake/supervisor_test.go:482: retain exit 2; expect full terminal refusal text"`.
- Refusal notification waits for MCP handshake only for a bounded time. The real Claude rendering check is manual and owned by WP10; CI proves emission and ordering.
- Warnings carry fixed catalogue messages only. Read session status for per-scope detail; do not stuff variable commands into the warning envelope.
- **Other owners:** WP07 owns supervisor/confirm/timers and supervisor_test.go except the recorded assertion; WP06 owns status/warning production; WP01 owns warning constants, MCP tool schemas and golden; WP09 owns workspace behavior. Do not edit those implementation files to complete this WP.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP08 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-defects`.
- Merge target: `feat/seat-lifecycle-defects`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP08 --agent claude --mission seat-lifecycle-defects-01MAAT2P
```

## Subtasks & Detailed Guidance

### Subtask T035 – Reproduce: terminal refusal leaves only a bare code on stderr

**Purpose**

Reproduce the silent terminal refusal with the existing exit status preserved (FR-006, SC-003).

**Steps**

1. Create `internal/wake/attach_terminal_test.go` using the existing fake-bus/MCP test fixture.
2. Return not_member at attach start with distinct code, message and next_step strings; collect channel frames, stderr and exit status.
3. Write the test, run it on base commit `1e2e6f27` and see it fail because stderr contains only the bare code and no final channel refusal is emitted.
4. Record the command, observed stderr/notification absence and failure reason in the commit message, then retain the test as the regression.
5. Exercise refusal both before the MCP handshake completes and after it is ready; use controlled handshake events rather than wall-clock delays.
6. Keep exit 2 asserted and add existing session_expired recovery as the control that must not take the terminal path.

**Files**

- `internal/wake/attach_terminal_test.go` (new).

**Validation**

- [ ] Base shows bare-code stderr/no final refusal.
- [ ] Final payload requires all three fields.
- [ ] Before/after handshake variants are covered.
- [ ] Exit 2 and recoverable lapse behavior are distinguished.

**Edge cases / notes**

- This test proves transport emission, not Claude conversation rendering.
- Use fake refusal text without secrets or real session references.

### Subtask T036 – Final channel notification and full stderr on terminal refusal

**Purpose**

Deliver the complete terminal refusal before attach shuts down (AD-7, K-7).

**Steps**

1. Locate terminal-result handling in `internal/wake/attach.go` and handshake/channel notification sending in mcp.go.
2. Retain the full refusal result through the attach exit path instead of reducing it to a code.
3. If handshake is incomplete, wait using the existing lifecycle/cancellation primitives for a bounded interval, then attempt the one final notification.
4. Emit the final channel notification with code, message and next_step before closing transport; write `agent-bus: <code>: <message> Next: <next_step>` to stderr and exit 2.
5. Update only the old assertion at `internal/wake/supervisor_test.go:482` under the recorded WP07 out-of-map exception; add the required history rationale.
6. Run the terminal fixtures and existing exit/recovery tests, checking no duplicate notification and no unbounded handshake wait.

**Files**

- `internal/wake/attach.go`, `internal/wake/mcp.go`, `internal/wake/attach_terminal_test.go`; `internal/wake/supervisor_test.go:482` as the recorded out-of-map assertion.

**Validation**

- [ ] Notification precedes transport shutdown.
- [ ] Stderr includes code, message and next step.
- [ ] Handshake wait is bounded.
- [ ] Only terminal refusal emits the final notification.

**Edge cases / notes**

- Do not redesign attach to stay alive in a refused state here; R-5 says that is a new design only if the manual check fails.
- Notification transport failure is a lean limitation with full stderr still available.

### Subtask T037 – CLI accepts and renders the new warnings

**Purpose**

Accept and render the two new catalogue warnings without changing JSON framing (FR-004, NFR-003).

**Steps**

1. Locate closed warning validation and decoding in `internal/cli/client.go` at the cited sites.
2. Accept acknowledgement_stale and workspace_unverified as catalogued code/message warnings from WP01.
3. Render the fixed catalogue text through the same human warning path used by existing warnings.
4. Keep warning data shape code/message only and preserve one JSON document on stdout under --json.
5. Extend `internal/cli/client_test.go` with successful results carrying each warning and an unknown-code/malformed-shape control consistent with the existing contract.
6. Run CLI tests and confirm launch print's plain-output stderr warning path can use the accepted workspace warning without editing WP09's files.

**Files**

- `internal/cli/client.go`, `internal/cli/client_test.go`.

**Validation**

- [ ] Both new codes decode successfully.
- [ ] Fixed warning text appears in human output.
- [ ] JSON stdout is exactly one document.
- [ ] Uncatalogued/malformed warnings retain the existing validation behavior.

**Edge cases / notes**

- Do not add variable scope fields to warning messages or shapes.
- The server warning source is WP06; the launch workspace warning source is WP09.

### Subtask T038 – Wake notifications carry per-scope reminder lines

**Purpose**

Turn the fixed stale warning into per-scope wake reminder lines (FR-004; AD-6, K-6).

**Steps**

1. Locate inbox-poll result processing in `internal/wake/poller.go` and preserve acknowledgement_stale alongside deliveries.
2. On that warning, read session status through the existing authenticated client path and parse stale_acknowledgements.
3. Append one reminder line per `{scope, next_step}` to the wake notification already being emitted for the polled result.
4. Keep the exact scope inspect command from status; do not regenerate a command from guessed project/program naming rules.
5. Extend `internal/wake/poller_test.go` for project-only, program-only, both stale and fully current responses.
6. Exercise a refused/unavailable status lookup with the existing error handling so inbox processing continues; record rare transport detail as a limitation instead of adding a second reminder service.

**Files**

- `internal/wake/poller.go`, `internal/wake/poller_test.go`, `internal/wake/mcp.go` only where existing notification formatting needs the reminder lines.

**Validation**

- [ ] Every stale scope appears in the notification.
- [ ] Commands exactly match session status.
- [ ] Current response carries no reminder.
- [ ] Status lookup failure does not withhold the message.

**Edge cases / notes**

- Keep one-time instruction_changed notice deduplication unchanged; reminders decorate reads/wakes.
- Do not synthesize a new message on every read solely to repeat the reminder.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- Contracts and vectors define the surface first (P2). Do not duplicate shape checks in several packages.
- Budget layers before coding: reproduce-first fake-bus terminal attach fixture; CLI decode/render rows; poller warning-to-status reminder fixture; WP10 manual provider acceptance.
- Quickstart rows proved here: fake bus not_member at attach start; stale session wake reminder; session-status scope lines forwarded; current-session no-reminder control.
- Use deterministic clocks and controlled fake responses for timers and interleavings. Do not add retries to hide failures.
- Run `go test -count=1 ./internal/wake ./internal/cli` and the K-6/K-7 vectors.
- Exercise terminal refusal before and after MCP handshake, bounded handshake failure, and existing recoverable session_expired behavior.
- Manual provider visibility is not replaced by a passing notification-emission test; hand off the exact scratch-bus check to WP10.

## Definition of Done

- [ ] Every listed subtask is complete and the Done when checks are backed by evidence.
- [ ] Changed surfaces match WP01's schemas, catalogue, vectors and freeze entries.
- [ ] Reproduce-first cases retain their regression test and record the observed base failure in the commit message.
- [ ] Relevant package tests and contract checks pass; any deliberate downstream red vector is named and assigned to its owning WP.
- [ ] No unrelated refactor, new module, compatibility shim or unrecorded out-of-map edit.
- [ ] Security and authority controls in this WP's negative cases still hold.
- [ ] Hand-in records checks run, failures, limitations and the exact review subject.
- [ ] Counted review is Codex `gpt-6.2-astra` on the implementing host. If unavailable, park the WP and tell the lead; a cheaper-model review alone does not count.

## Risks

- Canceling attach before notification flush can preserve the original silent failure despite correct payload construction.
- A failed reminder status read must not hide an inbox delivery or turn it into an acknowledgement gate.
- Unknown warning rejection can break successful commands if only rendering, not closed-shape validation, is updated.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Codex `gpt-6.2-astra`, on the implementing host (research.md R-12 ruling 6).

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- Check base-failure evidence for every reproduce-first case; passing only after the fix is insufficient.
- Check current-policy grants, admission and credential boundaries remain enforced where relevant.
- Inspect final-notification-before-close ordering and bounded handshake wait; code/message/next_step reach channel and stderr, exit remains 2.
- Check session_expired recovery and transient retry do not become terminal notifications.
- Require acknowledgement_stale and workspace_unverified decoder/render cases and one-document JSON stdout.
- Compare reminder lines with session status for every stale scope, and verify current sessions emit none.
- Confirm the internal/wake/supervisor_test.go:482 out-of-map change is exactly the obsolete assertion and has the required history rationale.
- Apply the two-round cap. If Codex is unavailable, park and tell the lead; do not substitute a cheaper-model approval.

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.
