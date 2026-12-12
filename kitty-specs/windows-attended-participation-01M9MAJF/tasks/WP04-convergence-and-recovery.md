---
work_package_id: WP04
title: Convergence and recovery with join test N4 (IC-08)
dependencies:
- WP03
requirement_refs:
- FR-008
- FR-010
planning_base_branch: feat/windows-attended-participation
merge_target_branch: feat/windows-attended-participation
branch_strategy: Planning artifacts for this mission were generated on feat/windows-attended-participation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/windows-attended-participation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-attended-participation-01M9MAJF
base_commit: d70105cf9bc48f4b82461312fb6690a1aaf06fb9
created_at: '2026-12-12T08:20:09.751637+00:00'
subtasks:
- T017
- T018
- T019
- T020
- T021
- T022
phase: Phase 3 - Enrollment
history:
- at: '2026-12-12T05:40:11Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/enroll_recover.go
create_intent:
- internal/cli/enroll_recover.go
- internal/api/enroll_join_acceptance_test.go
execution_mode: code_change
model: ''
owned_files:
- internal/cli/enroll_recover.go
- internal/membership/join.go
- internal/api/enroll_join_acceptance_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 – Convergence and recovery with join test N4 (IC-08)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP04 --note "..."` (stored in the status event log).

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

Make `enroll advance` and attach converge on **one join per conversation** in either order and when they overlap, and make a lost acknowledgement reply recoverable. This WP owns the lead's required race test (D-01 ruling, 05:27Z) and the round-2 server fix (lead ruling 05:38Z).

Done when:
- **Step 2 (F-01, I-9):** with no session entry for C, `enroll advance` looks in the attempt journal for an unsettled `governance.acknowledge` attempt whose `scope.conversation_ref` is C and replays it with `Client.ReplayAttempt` **before** sending any join or new acknowledgement. On `ok`, continue at step 1 (session). A definite refusal settles the attempt and the run continues at step 3.
- **Round-2 fix:** in `internal/membership/join.go`, an **unscoped** `session.join` whose `bearer_sha256` equals a **pending scoped** intent's prospective hash returns that intent (the pending-join result) instead of superseding it. A request with a different hash keeps today's path unchanged.
- New owning test **N4 `TestEnrollAdvanceOneJoinPerConversation`** passes with rows (a), (b), (c), (d), (d2), (d3), (e).
- `cli` and `membership` budgets are within their caps, or raised by exactly the measured delta with the reason, in the same commit.

## Context & Constraints

- Read `kitty-specs/windows-attended-participation-01M9MAJF/contracts/enroll-advance.md` ("Algorithm" step 2, "Convergence rule", "Late unscoped join"), `kitty-specs/windows-attended-participation-01M9MAJF/plan.md` (IC-08, N4 row, "Post-plan review round 2") and `kitty-specs/windows-attended-participation-01M9MAJF/research.md` R-02 (all three corrections).
- **Why step 2 is needed:** once `governance.acknowledge` commits, `mint` binds the prospective bearer hash to the new session (`internal/membership/acknowledge.go:200`), and every later join for that hash fails `checkJoinHash` (`internal/membership/join.go:88-95,121`). The client has no session entry until it sees the reply. Only replaying the retained attempt recovers the same session and secret. `governance acknowledge --attempt` already does this (`internal/cli/join_test.go:123-145`, `Client.ReplayAttempt` in `internal/cli/recovery.go:14`).
- **Attempt journal:** records carry `operation` and `scope.conversation_ref` (`internal/cli/attempts.go:25-37`; `Local.attemptFile`, `readAttempt`). The lookup is **read-only** over the existing journal: no new writer, no new file, no parallel journal (C-003). Settling still happens through the existing replay path.
- **Why the server fix is needed (round 2):** the pending-intent reuse loop (`internal/membership/join.go`, around lines 180-185 at 06108e9) reuses a pending intent for an unscoped request only when that intent is also unscoped or `offered`:
  ```go
  if r.pending() && (body.Project == "" && (r.Scope == nil || r.State == intentOffered) ||
      r.Scope != nil && *r.Scope == scope) {
  ```
  So attach's unscoped first join, released after `enroll advance` has answered the menu (the intent is now scoped), falls through to `newJoin` and supersedes the scoped intent (`join.go:316-319`, `supersedeIntents`). Same bearer hash is the same writer, so adopting it widens nothing. Keep the existing `state_conflict` for a different hash on a matching scope, and keep the different-hash unscoped path exactly as today.
- `membership` has **4 lines of headroom** (5,228 / 5,232 at 06108e9). Keep the change to the condition (about +1 to +3 lines).
- **Sanctioned out-of-map edit:** one call site in `internal/cli/enroll.go` (owned by WP03), at the comment `// Step 2 (retained acknowledgement replay): WP04.` Put all the logic in your new file `internal/cli/enroll_recover.go`. Also, as usual, your own budget lines (`cli`, `membership`) in `internal/buildgate/gates_test.go`.
- Do not change `internal/wake` (D1: the attach contract is unchanged).

## Subtasks & Detailed Guidance

### Subtask T017 – Step 2: find and replay a retained acknowledgement

- **Steps**:
  1. In `internal/cli/enroll_recover.go`, add a read-only lookup: list the attempt journal, return the unsettled attempt (if any) whose `operation` is `governance.acknowledge` and whose `scope.conversation_ref` equals C. If more than one exists, take the newest and say so in a code comment; do not invent a merge rule.
  2. Add the step-2 function that calls `ReplayAttempt(ctx, ref)` and maps the outcome: `ok` → continue at step 1; definite refusal → continue at step 3; `outcome_unknown` → return `outcome_unknown` with `next_step.command` the same `enroll advance` command.
  3. Wire one call into `enroll.go` at the step-2 comment, only when there is no session entry for C.
- **Files**: `internal/cli/enroll_recover.go` (new), one call in `internal/cli/enroll.go`.

### Subtask T018 – Round-2 server fix in `internal/membership/join.go`

- **Steps**:
  1. Extend the reuse condition so that an unscoped request (`body.Project == ""`) also matches a pending scoped intent **when `r.BearerSHA256 == body.BearerSHA256`**. Return through the same branch (`pendingJoinResult`). Check the workspace sub-branch inside the loop still behaves sensibly for an adopted scoped intent (it compares `body.WorkspaceRef` with the intent's recorded reference, as for the scoped path).
  2. A different-hash unscoped request must not enter the branch (otherwise it would hit the `state_conflict` refusal inside it). It keeps falling through to `newJoin`, exactly as today.
  3. Run the existing membership and join suites: `go test -count=1 ./internal/membership ./internal/api`, and the slice-1 join vectors via the conformance test. None of their expectations may change. If one does, stop and report: the fix must widen nothing.
- **Files**: `internal/membership/join.go`.

### Subtask T019 – N4 rows (a), (b), (c)

- **Where**: new file `internal/api/enroll_join_acceptance_test.go`, one top-level test `TestEnrollAdvanceOneJoinPerConversation`, table rows each naming the risk. Use the `attachAcceptance` fixture (`internal/api/attach_acceptance_test.go`) and helpers WP03 left in `internal/api/enroll_advance_acceptance_test.go`. Do not edit either file.
- **Rows**:
  - (a) the join reply is dropped after the write (intercept) and a rerun gives one intent and one membership (risk: duplicate membership after a lost reply, FR-008).
  - (b) attach started after a pending `enroll advance` resumes that join, with no unpinned `session.join` (risk: attach mints a competing join).
  - (c) attach first, then `enroll advance` adopts attach's menu intent and gives one membership (risk: second intent when attach started first).

### Subtask T020 – N4 rows (d), (d2), (d3): the race and the round-2 rows

- **Rows**:
  - (d) **race (the lead's required test):** attach and `enroll advance --project P --role worker` start on one conversation. A barrier in the intercept holds each one's first `session.join` until **both** have arrived, so both have finished preparing before either dispatches, then releases them in reverse arrival order. A second barrier holds attach's pinned poll together with the menu answer. Assert: every `session.join` for C carried one `bearer_sha256`; the server holds exactly one pending intent after each release; after the acknowledgement there is exactly one membership for C, whose session entry's bearer hashes to that same value.
  - (d2) **dispatch order (round 2):** the menu answer commits first, then attach's unscoped first join is released, carrying the same `bearer_sha256`. Assert the scoped intent **stays current** (not superseded), its ID is returned to attach, and no new intent is created. This row fails without T018.
  - (d3) **negative control (round 2):** an unscoped join for C with a **different** bearer hash after the menu answer takes the existing path unchanged (today's result: a new intent that supersedes the scoped one). This shows the adoption is keyed on the hash and widens nothing.
- **Notes**: Barriers count arrivals at the intercept and release on count, never on time (Windows flakes, #132). Bound every barrier wait with a generous deadline that fails the test with a clear message instead of hanging. To send a different-hash join for (d3), use a second bearer source the fixture already supports, or build the request directly; never read real credentials.

### Subtask T021 – N4 row (e): lost acknowledgement reply

- **Row** (e): the acknowledgement reply is dropped after it commits (intercept). A rerun of `enroll advance` replays the retained attempt and recovers the same session and secret, sends **no** join, and leaves one membership (risk: a committed acknowledgement is lost and the conversation is stranded, F-01).

### Subtask T022 – Size gates and hand-in

- **Steps**:
  1. Measure `cli` and `membership`. Raise each only if over its budget, by exactly the delta, with reasons `// WP04: retained acknowledgement replay, measured +N` and `// WP04: round-2 same-hash adoption, measured +N`.
  2. Run the full checklist in "Rules that apply to every work package", including the conformance test (all slice-1 join vectors still green).

## Test Strategy

- Owning test: N4 only. It owns FR-008 and FR-010. Rows (d2) and (d3) were added by post-plan review round 2; they are rows, not new tests (budget unchanged).
- The existing membership and join suites are the guard that the server fix changes nothing else.

## Risks & Mitigations

- **Barrier flakiness on Windows**: count-based release, bounded waits, no sleeps.
- **Server fix widens reuse**: the different-hash negative row (d3) and the unchanged existing suites guard it.
- **Journal lookup becomes a writer**: keep it read-only; settlement goes through `ReplayAttempt`.
- **`membership` headroom is 4 lines**: keep the fix to the condition.

## Review Guidance

- Step 2 runs before any join or acknowledgement, and only with no session entry.
- The membership change adopts only on an equal bearer hash; different hash unchanged; no other membership expectation changed.
- N4 rows (a)–(e) including (d2) and (d3), each naming its risk; barriers count-based.
- Security property to check: a different bearer hash can never adopt another writer's intent.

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
- **Out-of-map edits:** stay inside `owned_files`. The only sanctioned exceptions are named in this prompt. Anything else needs a one-line rationale in the commit message and a note via `spec-kitty agent tasks add-history WP04 --note "..."`.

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

- **Record a progress note**: `spec-kitty agent tasks add-history WP04 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP04 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP04 --agent codex --mission windows-attended-participation-01M9MAJF
```
