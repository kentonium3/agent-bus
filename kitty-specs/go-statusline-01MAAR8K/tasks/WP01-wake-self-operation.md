---
work_package_id: WP01
title: Non-renewing self read wake.self (IC-01)
dependencies: []
requirement_refs:
- C-002
- C-003
- FR-007
- NFR-001
- NFR-005
- SC-002
planning_base_branch: feat/go-statusline
merge_target_branch: feat/go-statusline
branch_strategy: Planning artifacts for this mission were generated on feat/go-statusline. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/go-statusline unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-go-statusline-01MAAR8K
base_commit: 338bb79c341a111763df89e9205639d7046fc56d
created_at: '2026-12-20T22:29:53.660552+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
phase: Phase 1 - Server operation
history:
- at: '2026-12-20T22:27:17Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/status/
create_intent:
- internal/status/wake_self.go
- internal/status/wake_self_test.go
- internal/api/wake_self_lease_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- internal/status/wake_self.go
- internal/status/wake_self_test.go
- internal/status/api.go
- internal/api/wake_self_lease_test.go
- internal/api/routes_test.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 – Non-renewing self read

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Add the GET operation `wake.self` (`/v1/wake/self`). Bearers: session only. OK 200. `PureRead: true`. It returns the caller's presence and wake readiness without renewing its lease or changing its session record. Prove both claims through the real HTTP pipeline, including that a polled seat still lapses on schedule.

Read first:
- `kitty-specs/go-statusline-01MAAR8K/spec.md`: FR-007, NFR-001, NFR-005, C-002.
- `plan.md`: Design 1, 2 and 4, and IC-01.
- `research.md`: R-1, R-5 and R-6.
- `data-model.md`.

## Properties to keep (name them in your hand-off)

- **P1 Never renews.** No status-line run moves the session's lease deadline or changes its session record. A seat polled past its deadline lapses on schedule. Shared authentication bookkeeping and telemetry are unchanged; the only local write is the FR-010 back-off marker.
- **P2 Caller-only.** `wake.self` returns only the calling session's records. Its subject comes only from the bearer, and it accepts no selector and offers no existence oracle.
- **P3 Honest line.** The line never claims a live standing for a dead seat.
- **P4 No secrets.** No bearer, key, nonce or challenge appears in output or diagnostics. The bearer goes only to the destination it was provisioned for.

## Branch Strategy

- Planning/base branch: `feat/go-statusline`. Final merge target: `feat/go-statusline`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP01 --agent claude:claude-opus-5-5:implementer-ivan --mission go-statusline-01MAAR8K`

## Subtasks

### T001 Operation `wake.self` (internal/status/wake_self.go, registered in api.go `Ops()`)
- The request shape is a closed empty object. Any query member is refused by the shared decoder as `request_invalid` (pointer `""`, reason `unknown_member`).
- Handler, with exactly two point reads:
  - `s.deps.Wake(c.Tx, c.Principal.SessionID)` for presence. If it is not found, return `not_member`.
  - `s.Readiness(c.Tx, caller, c.Now)`.
- Data is `{"presence": ..., "readiness": ReadinessView|null}`, with an explicit `Scope: &contract.Scope{Project: own.Project}`. Policy: header forbidden, no key, `RenewNever`. Follow `wake.status`'s style.

### T002 Unit tests (internal/status/wake_self_test.go)
- Own record: presence, and readiness both present and absent.
- One test covers caller isolation: a foreign session id and a missing session id as a query member produce identical refusals. Each test names its risk.

### T003 Pipeline tests (internal/api/wake_self_lease_test.go)
Follow `TestReadRenewalPreservesSessionLastChange` (renew_test.go) and the sweep-clock fixtures (handover_sweep_clock_test.go).
- (a) N `wake.self` reads before deadline D leave the session record byte-identical, including `lease_deadline` and `last_change`.
- (b) With a seeded prior authentication failure for the same peer, bookkeeping may write, but the session record is still byte-identical. This is the agreed write boundary.
- (c) A read past D returns 401 `session_expired`, and the session record is unchanged.
- (d) End to end: poll across D, then run the sweep. The session lapses with `retire_deadline = D + retirement` and `last_change` by rule `session_lease`.
- Red evidence: setting `PureRead: false` must fail (a) and (d). Capture it in `~/agent-notes/agent-bus-go-p5/fix223/red-wp01.txt`.

### T004 Route table and size budget
- Add `{"wake.self", "GET", "/v1/wake/self", 200}` to `TestTransportTable` (internal/api/routes_test.go) and raise its route count from 51 to 52.
- Measure the `status` component (13 lines of headroom today) and any other touched component. Raise a cap only by the measured amount, with a comment in the style of the existing ones.
- WP03 will also edit `internal/buildgate/gates_test.go` for the CLI cap, as a recorded out-of-map edit.

### T005 Verify
- `gofmt -l`, and `go vet` on the touched packages.
- `go test ./internal/status/ ./internal/api/ -count=1`.
- `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire`.
- One untagged `go test ./... -count=1`. Expect contract gates that enumerate operations to fail until WP02 lands. Record which ones fail, and do not fix them here.
- Save green evidence to `~/agent-notes/agent-bus-go-p5/fix223/green-wp01.txt`.

## Definition of Done
- `wake.self` is served and registered, and T002 and T003 pass.
- The mutation (`PureRead: false`) fails T003 (a) and (d).
- The route table is updated and the budgets are measured.
- No contract documents are edited (that is WP02).

## Risks
- A real-pipeline lapse test needs the sweep, so reuse the existing fixtures rather than inventing a clock.
- If the read-only expiry path refuses with something other than `session_expired`, stop and tell the lead. The plan assumed it, and a Sonnet experiment confirmed it for `seat.status`.

## Reviewer guidance
Check P1 and P2 at code level: there is no renewal path, there is no selector, and the handler makes exactly two point reads. Check that T003 (d) really runs the sweep at D, and that the mutation evidence exists.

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
