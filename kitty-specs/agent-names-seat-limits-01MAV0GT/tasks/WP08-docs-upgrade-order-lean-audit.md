---
work_package_id: WP08
title: Docs, upgrade order and lean audit (IC-08)
dependencies:
- WP03
- WP05
- WP06
- WP07
requirement_refs:
- FR-008
- FR-013
- C-001
- C-004
- C-006
planning_base_branch: feat/agent-names-seat-limits
merge_target_branch: feat/agent-names-seat-limits
branch_strategy: Planning artifacts for this mission were generated on feat/agent-names-seat-limits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/agent-names-seat-limits unless the human explicitly redirects the landing branch.
subtasks:
- T050
- T051
- T052
- T053
- T054
phase: Phase 5 - Docs and audit
agent: claude
history:
- at: '2026-12-27T07:00:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/admin-settings.md
- docs/concepts.md
- docs/deployment.md
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP08 - Docs, upgrade order and lean audit (IC-08)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

## Objective

Write FR-013 into the admin and operator docs, from the shipped behaviour (read the code and D135, not only the plan):
- which changes need a controller restart (a `seat_maximum` edit; the move to store format 9) and that nothing reloads live;
- the upgrade order: every client reinstalled and every `agent-bus attach` restarted **before** the controller; then stop the controller, install the binary, run the offline `agent-bus controller migrate --root <root>`, start (lead ruling m-juq3hzjb67m19bmhlvsb8cs3ur);
- the name rules, `<machine>-<project>-<role>-<N>`, how the three names add up against the 48-character seat-id limit, and that numbers are never reused;
- what a gone agent does to the project maximum, the `session remove` remedy, and beside it the rule-retired-resume limit with its follow-up agent-bus#438;
- that the form prevents accidents and is not a security boundary (C-006).

Then re-measure every cap on the integrated branch and run the lean audit. G3 (the full CI-faithful vectorgate) has run before this WP.

Read first: `plan.md` "Restart and upgrade", "What a gone agent's seat does to the project maximum", "Known limits"; `research.md` 3a and 7 (with the r2 fold for 7: an old form shows an empty reason label, an old CLI accepts the new reasons, an old attach ends a join's binding with `state_conflict`); D135 in `docs/design/slice-1-contracts/freeze.md` (WP01).

Requirements: FR-008 (the docs half), FR-013, C-001, C-004, C-006.

## Placement note

`research.md` 9 placed the operator rollout section in `docs/design/slice-1-contracts/README.md`, a contract-harness document with no operator content. This WP puts it in `docs/deployment.md` ("Install, update and rollback", line 36, and "Adding a seat with one command", line 111), where operators already read about updates and `seat add`. If the lead wants the slice-1 README too, it is a one-paragraph pointer.

## Branch Strategy

- Planning/base branch: `feat/agent-names-seat-limits`. Final merge target: `feat/agent-names-seat-limits`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP08 --agent <name> --mission agent-names-seat-limits-01MAV0GT`

## Subtask T050 - `docs/design/admin-settings.md`

**Steps**:
1. "Inventory" (line 23) and "Schema" (line 60): add `projects.<P>.seat_maximum`, 1 to 64, unset meaning no limit; it counts holders and live reservations across every role, lead included, the same count role limits use.
2. "Activation: when a change takes effect" (line 142): a `seat_maximum` edit takes effect after `controller settings check` and `agent-bus controller start --restart`; lowering it below occupancy removes nobody and admits nobody new until occupancy drops.
3. "Surfaces and the admin role" (line 184): the maximum is readable through `agent-bus project limits` (operator credential, read only, admin class) and `controller settings check`; no agent surface changes it (P18). Add `project limits` to the "Command classification (today)" table (about lines 194-203) in the admin class (analysis U1 fold).
4. The name rule and the 48-character limit: `len(machine) + len(project) + len(role) + len(N) + 3 <= 48`; a worked example (`office4-vikunja-worker-2` is 24); a pair that would not fit is listed "name too long" in the form and refused `seat_name_too_long` by command.

## Subtask T051 - `docs/concepts.md`

**Steps**:
1. "Joining" (line 29): a join from a session names the agent; the name stays with its conversation (away, a continuity rejoin, a rule-retired resume inside the window); a fresh conversation is a new agent with the next number; numbers are never reused; there is no resume or takeover choice (Kent, 2026-12-27). The form lists a pair as not accepting with its reason: lead taken, full, project full, name too long, not open.
2. "A session's life" (line 55): the join seat goes vacant when its session is gone, and is retired when the session leaves, is retired deliberately or is removed.
3. The gone-seat note: a crashed agent holds its place in the role and the project until it is retired (the 72-hour away hold plus `retirement_seconds`, 7 days by default, so up to about 10 days); the remedy is `agent-bus session remove`. **Beside it**, the known limit: a rule-retired session that comes back to a full role or project gets `session_retired`, the CLI drops its session bearer, and the conversation re-enrols under the next number (follow-up agent-bus#438).
4. One sentence: the form prevents accidents; a model with a shell can still run the join command or drive the bus, so the form is not a security boundary.

## Subtask T052 - `docs/deployment.md`: restart and upgrade order

**Steps**:
1. In "Install, update and rollback" (line 36), a subsection "Upgrading to store format 9 (agent names)": the order (clients and attaches first; then stop, install, `controller migrate --root <root>`, which takes a snapshot, is refused while the server runs and reruns as `unchanged`; then start). Say what happens out of order: an old attach ends a new join's binding with `state_conflict`; an old form shows an empty reason label for "project full" and "name too long"; a new binary refuses a format-8 store with `migration_required`. A new client with an old controller is fine.
2. In "Adding a seat with one command" (line 111): without `--seat`, the seat is named `<machine>-<project>-<role>-<N>` from `seat list --all`; an interrupted add resumes its checkpoint; seats configured before this change keep their names. `seat list` hides join seats by default; `seat list --all` shows them.
3. Known limits, one line each: after `controller restore`, numbers given after the snapshot can be given again; two machines adding a seat for one pair at the same moment can take the same N with different prefixes.

## Subtask T053 - Re-measure every cap and run the full gates

**Steps**:
1. On the integrated branch, run `<GO> test -count=1 -v -run TestSizeGate ./internal/buildgate` and compare every row of `internal/buildgate/gates_test.go` with the measurement. Each row raised by WP01 to WP07 must equal its measured value (the `contract` and `launcher` rows exactly). Fix only a drift that integration caused, with a note; a row that was raised beyond its measurement is reported to the lead, not silently lowered.
2. Run the full gate set below.

## Subtask T054 - Lean audit and PR notes

**Steps** (posture rule 6):
1. List any machinery the mission added that no test covers or that normal operation never reaches, and propose cutting it; list any overrun of a planned size or test budget with its reason. Report in the hand-off; do not write a report file.
2. Draft the PR body notes for the lead: the upgrade order (clients and attaches before the controller, then the offline migrate); the D135 known limits; that agent-bus#338 gets a comment after merge (join seats now do what adoption was for; conversations joined before S3 are still not covered); that agent-bus#438 is the resume follow-up. The lead files and posts; you draft.

## Tests this WP owns

| Test | Risk it guards |
|---|---|
| `TestLinks` over the docs | a doc points at a moved section or file |
| `TestSizeGate` on the integrated branch | a cap row disagrees with the shipped code |

Docs carry no behaviour; their check is the reviewer's reading against the code.

## Standing rules for the implementer (every one applies)

- **gofmt before every commit**: `gofmt -l .` prints nothing.
- **Toolchain.** `<GO>` is

  ```sh
  PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go
  ```

  and every `go test` runs with `-p 16`.
- **Tests before `for_review`**: the targeted tests of what you changed, plus anything that counts it (caps, pins, frozen ids, links); the touched packages again with `-tags hostedintegration,contractclock` together (combined-tag files exist); then one untagged `<GO> test -p 16 ./...` over the module. A gate you cannot run is named with the reason, never reported as passed.
- **Test values** start with `example-`.
- **No live bus or host calls.** No live bus, controller, host, account, or real `~/.claude`, `~/.codex` or `~/.agents` file. Tests use `t.TempDir()` and `t.Setenv`. Never print the environment; never read credential, bearer or token files.
- **Freeze rows.** A WP that touches a `freeze.md` row runs `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commits the pin in the same commit. Never hand-edit a pin.
- **Issue references** are written `agent-bus#N`, never a bare number after a hash sign.
- **Workflow.** Run no Spec Kitty command beyond the WP lifecycle (claim, `mark-status`, move to `for_review`). Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command refuses or behaves unexpectedly, tell the lead the exact command and output before running even a printed remedy. Commit with a scoped `git add` of the files you changed (no `git add -A`). Never push to `main`; never `git stash`. Questions for Kent go to the lead.

## Gates before `for_review`

1. `gofmt -l .` prints nothing.
2. `<GO> test -count=1 ./internal/contracttest/gates/` (links, freeze rows); `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
3. The everyday-surface word scan, if docs fall under it (`go test ./internal/adminsettings/` names it).
4. `<GO> test -p 16 -count=1 -tags hostedintegration,contractclock ./internal/...`.
5. One untagged `<GO> test -p 16 ./...`, green.

Then `spec-kitty agent tasks mark-status T050 T051 T052 T053 T054 --status done --mission agent-names-seat-limits-01MAV0GT` and move the WP to `for_review`.

## Definition of Done

- [ ] admin-settings.md documents `seat_maximum`, its restart, the name arithmetic and the 48-character limit.
- [ ] concepts.md documents names, the join-seat lifecycle, the gone-seat note with `session remove`, the agent-bus#438 limit beside it, and the not-a-boundary sentence.
- [ ] deployment.md documents the upgrade order, the out-of-order symptoms, the `seat add` default and the restore and two-machine limits.
- [ ] Every cap row equals its measurement on the integrated branch.
- [ ] The lean audit and the PR notes are in the hand-off.

## Risks

- **A doc that promises a live reload (plausible).** Every admin setting needs `controller start --restart`.
- **Calling the form a boundary (plausible).** C-006 forbids it.
- **Writing from the plan, not the code (plausible).** Check each sentence against the shipped behaviour and D135.

## Reviewer guidance

- Check each doc sentence against the code (for example the upgrade order against `storage/format.go` and `wake/poller.go`).
- Check the agent-bus#438 limit sits beside the gone-seat note.
- Check no cap row was lowered without a lead decision.

## Review routing and posture

- **Implementer**: Fable 5.2 (`claude-fable-5-2`). **Per-WP reviewer**: Claude Opus 5.5 (reviewer-renata), a same-vendor review, recorded as such in the review record.
- Every reviewer and test-author prompt for this WP quotes the posture block below verbatim.

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

**Review bar (verbatim):** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
