---
work_package_id: WP02
title: Shared first-join writer Client.EnrollJoin (IC-02)
dependencies:
- WP01
requirement_refs:
- FR-010
- C-003
planning_base_branch: feat/windows-attended-participation
merge_target_branch: feat/windows-attended-participation
branch_strategy: Planning artifacts for this mission were generated on feat/windows-attended-participation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/windows-attended-participation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-attended-participation-01M9MAJF
base_commit: 07a8a8f9510c0e8cb9526bbb1035f266f9d0a182
created_at: '2026-12-12T07:02:53.177583+00:00'
subtasks:
- T007
- T008
- T009
phase: Phase 2 - Foundation
history:
- at: '2026-12-12T05:40:11Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/join.go
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- internal/cli/join.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 – Shared first-join writer Client.EnrollJoin (IC-02)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter (or any user-defined profile), and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

**Read this first if you are implementing this task!**

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete. Feedback items are your implementation TODO list.
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP02 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `` `<div>` ``, `` `<script>` ``
Use language identifiers in code blocks: ````go`,````bash`

---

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

## Objectives & Success Criteria

Extract one exported first-join writer, `Client.EnrollJoin(ctx, conversation, scope, fromIntent)`, and make `Client.AttachJoin` call it. Afterwards attach and `enroll advance` (WP03) share one first-join implementation and one pending-entry writer (lead D-01 ruling 05:27Z: "one shared first-join implementation (Client.EnrollJoin used by attach and enroll advance), attach contract unchanged").

Done when:
- `EnrollJoin` exists in `internal/cli/join.go` and is `Client.join` with a `fromIntent` parameter: it builds the request with `c.boundJoinRequest(ctx, conversation, scope, fromIntent, true)` and runs `c.executeWriteMode(ctx, w, firstAttachJoin)`.
- `AttachJoin(ctx, C, scope)` is exactly `EnrollJoin(ctx, C, scope, "")`, and its wire request is **byte-identical** to today's.
- Managed-launch binding is kept: under `WithLaunch`, `EnrollJoin` sends the launch ID and proof, as `AttachJoin` does today (post-plan review F-02).
- The existing attach and managed-launch tests pass unchanged. No test is edited and none is added.

## Context & Constraints

- Today (`internal/cli/join.go:19-33,294-298`): `Join` → `join(ctx, C, scope, ordinaryWrite)`; `AttachJoin` → `join(ctx, C, scope, firstAttachJoin)`; `join` calls `boundJoinRequest(ctx, C, scope, "", mode != continuityAttachJoin)` and `executeWriteMode`. `boundJoinRequest` reads the `WithLaunch` context value and, when present, adds the launch ID and proof (`join.go:59-69`).
- **Do not** use bare `joinRequest(..., "", "", true)`: it drops the launch binding, and the server refuses an unbound join for a launched conversation (`internal/membership/join.go:115-119`). That was review finding F-02.
- The pending-join entry is written only by the CLI bearer store under its lock (`writeRun.prepareSecret`, `internal/cli/secrets.go:106-251`), which reuses the prospective bearer for the same conversation and scope or the same `from_intent`. `EnrollJoin` must reach it through `executeWriteMode` exactly as `join` does. No second writer (charter P3, C-003).
- `firstAttachJoin` refuses with `state_conflict` when the conversation already has a session (`attempts.go:362-364`). Keep that.
- Do not change `continuityAttachJoin`, `ordinaryWrite`, `Join`, `AttachPollRequest` or `AttachLaunchPollRequest`.

## Subtasks & Detailed Guidance

### Subtask T007 – Extract `EnrollJoin`

- **Steps**:
  1. Change `join` so the intent argument it passes to `boundJoinRequest` comes from a parameter, or add `EnrollJoin` as a thin method that duplicates nothing: the cleanest shape is a private `join(ctx, C, scope, fromIntent, mode)` used by `Join` (with `""`), `EnrollJoin` and any continuity caller.
  2. Export `func (c *Client) EnrollJoin(ctx context.Context, conversation string, scope *JoinScope, fromIntent string) (Reply, error)` with a doc comment: "EnrollJoin sends the first join for a conversation with no session: attach's first join and every enroll advance join. It is the only first-join writer."
  3. Keep the `attachIntentKey` handling only on the continuity path, as today.
- **Files**: `internal/cli/join.go`.

### Subtask T008 – `AttachJoin` delegates

- **Steps**: `AttachJoin(ctx, C, scope)` returns `c.EnrollJoin(ctx, C, scope, "")`. Keep its doc comment. Check every caller of `join` still passes the same arguments as before (`grep -n "\.join(" internal/cli/*.go`).
- **Files**: `internal/cli/join.go`.

### Subtask T009 – Guard runs and size

- **Steps**:
  1. Run the existing owners of this behaviour: `go test -count=1 ./internal/cli ./internal/wake ./internal/api`. The attach acceptance suite (`internal/api/attach_acceptance_test.go`) and the managed-launch attach tests are the regression guard (plan IC-02 risk).
  2. Measure `cli` with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`. If the count rose above the budget, raise the `cli` budget line by exactly the delta with reason `// WP02: EnrollJoin extraction, measured +N` (sanctioned out-of-map edit of your own budget line). If it fell or stayed, leave the budget alone.
- **Notes**: Windows CI has known attach timing flakes (#132). If one appears locally on Linux, rerun the single test alone once; if it still fails, report it, do not retry it away.

## Test Strategy

No new test (test budget: N1–N4 and E1 are owned elsewhere). The guard is the existing attach and managed-launch suites, unchanged. N4 (WP04) later proves the shared writer converges under a race.

## Risks & Mitigations

- **Behaviour change in attach's first join** (plan IC-02 risk): mitigated by keeping the request byte-identical for `fromIntent == ""` and running the existing suites unchanged.
- **Lost launch binding** (F-02): mitigated by building through `boundJoinRequest`, never bare `joinRequest`.

## Review Guidance

- Diff is small and confined to `internal/cli/join.go` (plus at most one budget line).
- `EnrollJoin` goes through `boundJoinRequest` and `executeWriteMode(..., firstAttachJoin)`.
- No test changed; attach and managed-launch suites green.

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/windows-attended-participation-01M9MAJF/spec.md`, `kitty-specs/windows-attended-participation-01M9MAJF/plan.md` (especially "Test budget", "Size-gate impact" and the Implementation Concern Map), `kitty-specs/windows-attended-participation-01M9MAJF/research.md`, `kitty-specs/windows-attended-participation-01M9MAJF/data-model.md`, `kitty-specs/windows-attended-participation-01M9MAJF/contracts/launch-print.md`, `kitty-specs/windows-attended-participation-01M9MAJF/contracts/enroll-advance.md`. The contracts are normative. If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). No dependency is added, upgraded or removed (charter P12, R-07).
- **No live host changes (C-005).** Do not install services, edit the user's real client configuration, or touch real wake files. Open no credential, token or account file on the host. Never print the process environment. Tests use temporary directories and fixtures only.
- **Git hygiene:** commit in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets (P11, FR-005, I-7):** nothing you add may print a bearer, prospective secret, registration secret, launch proof or channel nonce to stdout or stderr.
- **JSON discipline (P6, NFR-002):** under `--json`, stdout carries exactly one JSON document and nothing else, refusals included. Use only catalogued result codes (R-06): no new codes.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds the per-component line budgets (`countLines` counts non-test `.go` lines). If your change takes a component past its budget, raise that one budget by exactly the measured delta, with a one-line reason comment naming this WP, in the same commit as the code. `launcher` and `contract` are exact budgets: they must equal the measured count. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate` (the log prints `component lines limit`). `internal/buildgate/gates_test.go` is owned by WP01; every other WP may edit **only its own component's budget line** there, as a sanctioned out-of-map edit. Record it in your commit message.
- **Test budget (NFR-006):** the mission has exactly 4 new owning tests (N1–N4) and 1 extension (E1). Do not add any other new top-level `Test` function. Each table row names the risk it guards in its row name or a comment.
- **Contract vectors:** `TestConformanceFrozenPackage` (`internal/contracttest/run/conformance_test.go`) runs every slice-1 vector against a freshly built binary under `go test ./...`. WP01 publishes five new vectors before the code exists, so they fail until their owning WP lands: `cl-enroll-wait-range` and `cl-enroll-boundary` go green in WP03; `cl-launch-new` and `cl-launch-resume` in WP05; `cl-launch-unsafe` in WP06. Every other vector must stay green in every WP. Check with `go test -count=1 -run '^TestConformanceFrozenPackage$' -v ./internal/contracttest/run` and read the failing vector IDs.
- **Before handing in:** `gofmt -l .` is empty; `go build ./...`; `go vet ./...`; `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...` (cross-compile check: CI runs Linux, macOS and Windows); `go test ./...` for the packages you touched plus `./internal/buildgate`; `go run ./cmd/contract-test validate docs/design/slice-1-contracts`.
- **Out-of-map edits:** stay inside `owned_files`. The only sanctioned exceptions are named in this prompt. Anything else needs a one-line rationale in the commit message and a note via `spec-kitty agent tasks add-history WP02 --note "..."`.

## Branch Strategy

- **Strategy**: Planning artifacts were generated on `kitty/mission-windows-attended-participation-01M9MAJF`; completed changes merge into `feat/windows-attended-participation`.
- **Planning base branch**: feat/windows-attended-participation
- **Merge target branch**: feat/windows-attended-participation
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.

> These fields are populated automatically by `spec-kitty agent mission finalize-tasks`.
> Do NOT change them manually unless you are certain the branch topology has changed.

## Progress & Status

Progress, history, and status all live in the status event log
(`status.events.jsonl`) — never in this prompt file. Do **not** hand-edit a
history section here.

- **Record a progress note**: `spec-kitty agent tasks add-history WP02 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP02 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP02 --agent codex --mission windows-attended-participation-01M9MAJF
```
