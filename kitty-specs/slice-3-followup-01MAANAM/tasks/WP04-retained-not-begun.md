---
work_package_id: WP04
title: Retained not_begun alert after an assignee returns (IC-03)
dependencies:
- WP03
requirement_refs:
- FR-008
planning_base_branch: feat/slice-3-followup
merge_target_branch: feat/slice-3-followup
branch_strategy: Planning artifacts for this mission were generated on feat/slice-3-followup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-followup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-3-followup-01MAANAM
base_commit: 2b8a3d296a398b55523a57ebd09ea2d12fc1ff0e
created_at: '2026-12-20T22:45:18.754159+00:00'
subtasks:
- T016
- T017
- T018
- T019
phase: Phase 2 - Work-read facts
history:
- at: '2026-12-20T22:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- internal/messaging/inactive.go
- internal/manager/alerts.go
- internal/manager/publish.go
- internal/manager/api.go
- docs/design/slice-1-contracts/vectors/work-stall.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 – Retained not_begun alert after an assignee returns (IC-03)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log. Address every item.]*

---

## Objectives & Success Criteria

Fix the case from #182's post-merge review comment: a `not_begun` alert that fired while no lead was present is retained. The assignee leaves and returns, which restarts the not-begun clock. A lead that arrives before the restarted deadline must **not** receive the earlier alert, and when the restarted deadline passes with the work still unbegun, the lead receives **exactly one** `not_begun` alert.

Out of scope (documented limit, F-06): if the earlier alert was already **published**, the restarted deadline still dedupes on the same key.

Done when the new steps in `work-assignee-gone` pass, every existing work-stall and work vector stays green, and the README line states only the remaining limit.

## Context

- Research F-06 and fold PP-1 (rule-specific currency; required reading).
- Mechanism today (2026-12-20 survey; confirm):
  - Alert key `[rule, subject, episode]` (`internal/manager/alerts.go` ~41, record struct ~32–39). `not_begun`'s episode is `ClaimEpoch+1`; an assignee return does not change `ClaimEpoch`.
  - `internal/manager/api.go` `workStallState` (~29–42) asks the publisher's `WorkStallState(tx, id)` for `(episode_seq, live)` and uses `live` as "current" for every rule except `delivery_stalled`.
  - `internal/messaging/inactive.go` `WorkStallState` (~142–149) returns the assignee's liveness.
  - Retained records (`Message == nil`) are republished by `publishOpen` (`internal/manager/publish.go` ~102–145) at `LeadArrived` and at startup, after re-checking `workStallState` and `episodeOpen` (~147–159).
  - `stall()` (`alerts.go` ~68–104) returns early when the key already exists, so the restarted deadline is deduped.
  - `RestoreStalled` (`api.go` ~81–105) is precedent for resetting `Message`/`RaisedAt` on an existing record.
- WP03 added the delivery member `stall {rule, since}`: messaging stamps `not_begun` when that rule applies and clears it on the assignee's return.

## Subtasks & Detailed Guidance

### Subtask T016 – Rule-specific currency in the seam (PP-1)

**Steps.**
1. Change messaging's `WorkStallState` (and the manager's `WorkPublisher` interface) so it reports membership liveness and not_begun currency separately: for example return a small struct `{EpisodeSeq uint64; AssigneeLive bool; NotBegunCurrent bool}`, where `NotBegunCurrent = AssigneeLive && d.Stall != nil && d.Stall.Rule == "not_begun"` (plus pending). Update every implementation and test double.
2. In `manager/api.go` `workStallState`, use `NotBegunCurrent` for `core.RuleNotBegun` only. `assignee_gone`, `inactive` and `delivery_stalled` keep exactly their current checks. Do not change `not_begun`'s episode value (`ClaimEpoch+1`; frozen event contract).

### Subtask T017 – Refresh a never-published record

**Steps.** In `stall()`, when the key already exists **and** its `Message` is nil (never published), refresh it instead of returning early: set `RaisedAt` to the new firing time, save, and queue it for publication exactly as a new record is queued. When `Message` is non-nil, keep today's dedupe (the documented limit). Follow `RestoreStalled` for how an existing record is updated.

### Subtask T018 – Owning steps in `work-assignee-gone`

Extend the existing `work-assignee-gone` vector in `docs/design/slice-1-contracts/vectors/work-stall.json` (one owning check per behaviour; this vector already owns assignee departure and retained not_begun going stale; its step 6 and step 10 are the closest precedent). Add, naming the risk:
1. with no lead present, let a pending request pass its not-begun deadline (alert retained);
2. the assignee departs and returns (restarted deadline);
3. a lead arrives before the restarted deadline → the lead receives **no** `not_begun` alert for that request (read its inbox with a bounded wait);
4. the restarted deadline passes with the work unbegun → the lead receives **exactly one** `not_begun` alert.
If the existing step order makes this awkward, add the steps as a new vector `work-not-begun-return` in the same file instead; either way, add any new ID to `frozen-vector-ids.txt`. Check the vector harness supports what you need (`wait`, `heartbeat_stop`, `server_stop`/`server_start`, lead leave/join) before designing the steps; if it does not, stop and report.

### Subtask T019 – README

Rewrite the README known-limitations line about the retained not_begun alert (#182) to the remaining case only: "If a `not_begun` alert was already delivered in a pending period, an assignee's return restarts the clock but the re-armed alert for that period is deduplicated." (sanctioned shared edit).

## Test Strategy

Owning steps in `work-assignee-gone` (or the new `work-not-begun-return`). Existing manager unit tests are updated only where the seam's signature changed.

## Risks & Mitigations

- **Publishing a stale departure alert**: `assignee_gone` currency must not change (PP-1). The existing `work-assignee-gone` steps guard it.
- **Re-publishing an already-published alert**: refresh only when `Message == nil`.

## Review Guidance

- Only `not_begun` currency changed; the other rules' behaviour is byte-for-byte the same.
- Refresh never fires for a published record.

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/slice-3-followup-01MAANAM/spec.md`, `plan.md`, `research.md` (the **"Post-plan review folds" section at the end overrides** any earlier decision it contradicts), `data-model.md` and `contracts/surfaces.md`. Slice 3's record (`kitty-specs/slice-3-work-lifecycle-01M9MWX3/`) is background; where it disagrees with this mission's research F-08 corrections, this mission wins. If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed (charter P12).
- **One lane, one chain.** WP01→WP02→WP03→WP04→WP05 run in order in a single lane; each builds on the previous one's merged code.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Git hygiene:** commit in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`. Run no Spec Kitty command; the orchestrator runs every spec-kitty and git-lifecycle command.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets (P11, NFR-003):** nothing you add may put a bearer, credential or secret into a result, projection, descriptor, notice, alert or log.
- **Contract discipline (P2, NFR-001):**
  - Publish the schemas of your own surface in the same commit as its code. Validator check 7 (`internal/contracttest/validate/coverage.go`) needs an owning vector for every operation/result pair the response schema lists.
  - Freeze row for this mission's contract changes is **D89** in `docs/design/slice-1-contracts/freeze.md`: append your schema files and a dated one-line note ("2026-12-20, slice 3 follow-up WPnn: …"), then regenerate `internal/contracttest/gates/testdata/freeze-rows.txt` with `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` (check the exact test name in `freeze_rows_test.go`).
  - Edit JSON in place: no reserialization churn. Unchanged lines stay byte-identical.
  - Use only catalogued result codes; no new codes.
  - Every new or changed behaviour has exactly one owning black-box vector. Index a new vectors file in `docs/design/slice-1-contracts/contract-tests.md` like the existing ones, and add new vector IDs to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` by hand (there is no update flag; `frozen_ids_test.go` fails until they are listed).
  - Before relying on a new vectors file, check the harness loads and runs it: `go build -o /tmp/<dir>/agent-bus ./cmd/agent-bus` then `go run ./cmd/contract-test run --cli /tmp/<dir>/agent-bus --only <id> docs/design/slice-1-contracts`. If it does not load, stop and report.
- **Sanctioned shared-file edits for every WP** (out-of-map, record them in the commit message): your own row additions to `freeze.md` D89 and the regenerated `freeze-rows.txt`; `frozen-vector-ids.txt`; `contract-tests.md` index rows; budget lines in `internal/buildgate/gates_test.go` for components you grew; your own known-limitations or feature lines in `README.md`.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds per-component ceilings of non-test `.go` lines (`contract` and `launcher` are exact). If your change takes a component past its budget, raise that one budget by exactly the measured delta, with a one-line reason naming this WP, in the same commit as the code. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`.
- **Test budget (lean posture):** owning checks are vectors. The mission adds **no new top-level Go `Test` function**; extend an existing table only where a vector cannot reach the behaviour. Every test or vector names the risk it guards.
- **Before handing in:**
  - `gofmt -l .` is empty;
  - `go build ./...`, `go vet ./...`, `GOOS=windows go vet ./...`, `GOOS=darwin go vet ./...`;
  - `go test -count=1 ./...` (the full suite; socket tests run in this environment);
  - `go test -count=1 -tags contractclock ./...` for packages with clock-tagged tests you touched;
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and `docs/design/slice-5-contracts` if you touched it);
  - the full conformance run of every vector file you touched against the built binary.
- **Out-of-map edits:** stay inside `owned_files` plus the sanctioned edits above. Anything else needs a one-line rationale in the commit message.

## Delivery posture (quoted verbatim; you write tests in this WP, so it applies to you)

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

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Branch Strategy

- **Planning base branch**: feat/slice-3-followup
- **Merge target branch**: feat/slice-3-followup
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not create branches or worktrees yourself.

## Progress & Status

Progress and status live in the status event log. The orchestrator records them.

```bash
spec-kitty agent action implement WP04 --agent claude --mission slice-3-followup-01MAANAM
```
