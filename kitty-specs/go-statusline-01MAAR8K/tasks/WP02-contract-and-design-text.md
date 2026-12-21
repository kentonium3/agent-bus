---
work_package_id: WP02
title: Contract package and design text for wake.self and statusline (IC-01 contract, IC-03 docs)
dependencies: [WP01]
requirement_refs:
- FR-008
planning_base_branch: feat/go-statusline
merge_target_branch: feat/go-statusline
branch_strategy: Planning artifacts for this mission were generated on feat/go-statusline. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/go-statusline unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-go-statusline-01MAAR8K
base_commit: 81e5087ee2cb154aec82fb4a053fb22a5831203f
created_at: '2026-12-20T22:42:34.977838+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
- T011
phase: Phase 2 - Contract text
history:
- at: '2026-12-20T22:27:17Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/design/slice-4a-contracts/schemas/http/wake.self.request.schema.json
- docs/design/slice-4a-contracts/schemas/http/wake.self.response.schema.json
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/design/slice-4a-contracts/surfaces.md
- docs/design/slice-4a-contracts/contract-tests.md
- docs/design/slice-4a-contracts/schemas/http/wake.self.request.schema.json
- docs/design/slice-4a-contracts/schemas/http/wake.self.response.schema.json
- docs/design/slice-4a-contracts/vectors/wake-status.json
- docs/design/slice-5-contracts/schemas/local/log-line.schema.json
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/target-design.md
- docs/roadmap.md
- internal/contracttest/gates/frozen_ids_test.go
- internal/contracttest/gates/active_ids_test.go
- internal/contracttest/gates/slice4b_pins_test.go
- internal/contracttest/gates/testdata/freeze-rows.txt
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 – Contract package and design text

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Make the frozen contract and the design documents describe `wake.self` and `agent-bus statusline`, and keep every contract gate green: frozen IDs, active IDs, coverage, the slice-4b pins and the freeze rows.

Read first:
- `plan.md`: Design 5 and IC-01's gate risks.
- `contracts/wake-self.md` and `data-model.md`.
- The post-plan review record at the end of plan.md.

## Properties to keep (name them in your hand-off)

- **P1 Never renews.** No status-line run moves the session's lease deadline or changes its session record. A seat polled past its deadline lapses on schedule. Shared authentication bookkeeping and telemetry are unchanged; the only local write is the FR-010 back-off marker.
- **P2 Caller-only.** `wake.self` returns only the calling session's records. Its subject comes only from the bearer, and it accepts no selector and offers no existence oracle.
- **P3 Honest line.** The line never claims a live standing for a dead seat.
- **P4 No secrets.** No bearer, key, nonce or challenge appears in output or diagnostics. The bearer goes only to the destination it was provisioned for.

## Branch Strategy

- Planning/base branch: `feat/go-statusline`. Final merge target: `feat/go-statusline`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP02 --agent claude:claude-opus-5-5:implementer-ivan --mission go-statusline-01MAAR8K`

## Subtasks

### T006 slice-4a operation text and schemas
- `surfaces.md`:
  - an operation-table row: `wake.self` | `GET /v1/wake/self` | session | no | 200;
  - a `wake.self` section stating that it is a pure read, renews no session and changes no session or lease record, with the shared bookkeeping and telemetry stated;
  - the refusals: `unauthenticated`, `session_expired`, `not_member`, wrong-kind `forbidden`, `request_invalid` (pointer `""`, reason `unknown_member`), `busy`, `method_not_allowed`, `request_too_large`, `internal_error`;
  - the `agent-bus statusline` command text: stdin, the line states and the back-off.
- `schemas/http/wake.self.request.schema.json`: an empty closed object.
- `schemas/http/wake.self.response.schema.json`: a success that requires a scope with `origin` and `project`, plus the refusal envelopes.

### T007 Vectors and ID gates
- In `vectors/wake-status.json`, add literal `wake.self` cases:
  - success (own presence and readiness);
  - `busy`;
  - an extra member, with a foreign id and a missing id giving identical `request_invalid`;
  - an expired caller (`session_expired`);
  - a departed caller (`not_member`).
- Add rows in `contract-tests.md`.
- Update the sorted frozen IDs (`frozen_ids_test.go`) and the exact active IDs (`active_ids_test.go`).

### T008 slice-5 enums and slice-4b pins
- Add `wake.self` to the operation enums in `log-line.schema.json` and the HTTP `controller.status.response.schema.json`.
- Regenerate the two affected hashes in `slice4b_pins_test.go`, following its documented update path.

### T009 slice-1 text and D94
- `surfaces.md`:
  - a command-table row for `agent-bus statusline` (near line 1606);
  - in the read-renewal paragraph (near lines 402-412), add: "`wake.self` is a pure read: it renews no session and changes no session or lease record."
- `freeze.md`: add row D94 directly after D93 (from #192, if merged, otherwise after D92), with the D-table header `| Item | Change | Location | Reason |`. Regenerate the pin: `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` prints FAIL by design, and the normal run must then pass.

### T010 Design documents
- `target-design.md:992`: split `statusline` out of the `restart, statusline, wake launch` row into its own row, `` `statusline` | `agent-bus statusline` ``.
- `roadmap.md:25`: mark the Go status line delivered (agent-bus#223).

### T011 Verify
- `go test ./internal/contracttest/... -count=1`.
- The slice-4a vector runner, through whatever test executes the vectors; find it with `grep -rn wake-status.json internal`.
- One untagged `go test ./... -count=1`, plus `gofmt -l`.
- Save evidence to `~/agent-notes/agent-bus-go-p5/fix223/green-wp02.txt`.

## Definition of Done
Every contract gate and vector passes. The text matches WP01's code exactly. D94 and its pin are in place, and no code outside the gates' test data is changed.

## Risks
- D94's position depends on whether #192 (PR #235, D93) has merged into main. Rebase only through the workflow. If the order is ambiguous, tell the lead.
- The coverage rules need literal `ok` and `busy` cases for each operation.

## Reviewer guidance
Check that the text and schemas match the code (WP01), that P1 is worded exactly as agreed (no overclaim), that caller isolation is in the vectors, and that the pins were regenerated rather than hand-edited.

## Posture (lean-delivery@1, quoted verbatim)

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
