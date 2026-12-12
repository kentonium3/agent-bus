---
work_package_id: WP03
title: enroll advance command and boundary test N3 (IC-03)
dependencies:
- WP02
requirement_refs:
- FR-009
- FR-011
- FR-012
- FR-013
- FR-014
- NFR-003
planning_base_branch: feat/windows-attended-participation
merge_target_branch: feat/windows-attended-participation
branch_strategy: Planning artifacts for this mission were generated on feat/windows-attended-participation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/windows-attended-participation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-attended-participation-01M9MAJF
base_commit: 3028e06d781d0bb682bd5a123f86091818b5ff48
created_at: '2026-12-12T07:22:29.866218+00:00'
subtasks:
- T010
- T011
- T012
- T013
- T014
- T015
- T016
phase: Phase 3 - Enrollment
history:
- at: '2026-12-12T05:40:11Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/enroll.go
create_intent:
- internal/cli/enroll.go
- internal/api/enroll_advance_acceptance_test.go
execution_mode: code_change
model: ''
owned_files:
- internal/cli/enroll.go
- internal/cli/render.go
- internal/api/enroll_advance_acceptance_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 – enroll advance command and boundary test N3 (IC-03)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP03 --note "..."` (stored in the status event log).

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

Implement `agent-bus enroll advance`, the resumable command an agent runs inside a conversation to go from no membership to ready (User Story 2). It stops only at a real boundary (project or role choice, operator approval or workspace mapping, instructions to acknowledge, channel confirmation) and acknowledges only the exact digest it showed.

Done when:
- The handler for operation `enroll.advance` implements algorithm steps **0, 1, 3, 4, 5 and 6** of `kitty-specs/windows-attended-participation-01M9MAJF/contracts/enroll-advance.md`. Step 2 (replay a retained acknowledgement) and the server-side convergence fix belong to WP04; do not implement them here.
- It is registered in `internal/cli/render.go`'s local handler map, so `agent-bus enroll advance …` no longer returns not-built.
- Vectors `cl-enroll-wait-range` and `cl-enroll-boundary` pass.
- New owning test **N3 `TestEnrollAdvanceBoundaries`** passes with rows (a)–(h) from the plan.
- The `cli` budget is raised by exactly the measured delta, with the reason, in the same commit.

## Context & Constraints

- **Normative:** `contracts/enroll-advance.md` (grammar, algorithm, result table, `data` shape, secrets). `data-model.md` boundary-mapping table and invariants I-1 to I-9. Read both fully before coding.
- **Writes only through `Client.EnrollJoin`** (WP02), the shared first-join writer. Pinned reads use `AttachPollRequest(C, intent)` (`internal/cli/join.go:35-38`), as attach does (`internal/wake/supervisor.go:636`). Local state comes from `Local.ReadConversation(C)` (`internal/cli/bearers.go:193-217`). Acknowledge through the existing `governance.acknowledge` request path (grammar row in `commands.go`, the same request `governance acknowledge --conversation C --intent J --digest D` sends; see how `internal/wake/supervisor.go:336` names it). Readiness comes from `wake.status --conversation C`.
- **First join is always unscoped (F-04):** with no pending entry and no session, send `EnrollJoin(ctx, C, nil, "")`, the same request attach's first join sends, even when `--project` and `--role` are both given. Scope is chosen only by answering the menu intent: `EnrollJoin(ctx, C, &JoinScope{Project: P, Role: R}, menuIntentID)`.
- **No rejoin (I-2):** once a session entry exists for C, send no `session.join` at all. Attach owns every rejoin.
- **Lead only by explicit choice (I-3, FR-011):** the automatic role choice is `worker` only. `lead` is taken only with an explicit `--role lead`.
- **No self-approval (I-4, FR-011):** never send `project.configure`, `session.cancel`, or an acknowledgement without `--digest`.
- **Exact digest (I-5, FR-012):** acknowledge only when `--digest D` equals the digest read in this same run. Otherwise refuse with `acknowledgement_required` and show the current instructions; send nothing. If the server refuses the acknowledgement with its committing `choice_required` (the policy changed after the read, F-06), send exactly one pinned reread and return `acknowledgement_required` with the new instructions and digest; never acknowledge twice in one run.
- **Bounded wait (I-6, FR-013):** `--wait` is an integer 0–30 (default 0); anything else is `usage_invalid`. Poll only at `approval` and `workspace`, at least 1 s apart, until the deadline; stop at the first changed state, choices or digest, at any refusal, and at `outcome_unknown`. Use an **injectable clock and sleeper** (the CLI already carries a `platform.Clock`; see `NewClient(local, clock)` in `internal/cli/client.go:21`) so N3 can run the wait deterministically. No real sleeps in tests: Windows runners have known timing flakes (#132).
- **Request cap:** at most 5 automatic requests per run (first join, menu answer, workspace re-send, acknowledgement, one reread), plus wait polls.
- **Scope check (F-05, I-8):** before sending anything, if `--project` or `--role` differs from the session's scope or from a scoped pending entry's scope, refuse `state_conflict` with `next_step.command` = `agent-bus enroll advance --conversation C` (no scope flags). A pending unscoped (menu) entry matches any requested scope.
- **Usage refusals:** bad conversation reference, slug or digest form; `--wait` outside 0–30; `--digest` together with `--project` or `--role` → `usage_invalid`, nothing sent.
- **Output:** `instructions.quoted` uses `internal/wake/instructions.Quote`, the same rendering attach uses (`internal/cli` already imports `wake/instructions`). At `project` and `role`, `choices[].command` holds `enroll advance` commands; lead appears only as an explicit `--role lead` command. At `approval` and `workspace`, `choices` repeats the server's operator commands verbatim with `approver` `operator`. At `channel`, `choices` names `agent-bus attach --conversation C --channel-nonce <from the prompt>`; the nonce itself is never in output. Human output: one status line, the quoted instructions when present, and the next command.
- **Never print** a bearer, prospective secret, registration secret, launch proof or channel nonce (I-7).
- **Out-of-map note:** WP04 later adds one call (step 2) into `internal/cli/enroll.go`. Structure `enroll.go` so step 2 is one clear call site before step 3, with a comment `// Step 2 (retained acknowledgement replay): WP04.`

## Subtasks & Detailed Guidance

### Subtask T010 – Handler skeleton, usage validation and result shape

- **Steps**:
  1. Create `internal/cli/enroll.go` with the handler `func(ctx, opts map[string]string, stdin io.Reader) (contract.Result, error)` for `enroll.advance`, and register it in the local handler map in `internal/cli/render.go` (next to `"install.configure"`). If the handler needs the client configuration and a `*Client`, build them the way other local commands that call the bus do; find the existing helper rather than writing a new loader.
  2. Validate options (usage refusals listed above). Use existing shapes: conversation-reference shape, project and role slug shapes, and the 64-hex digest shape (find them in `internal/cli/shapes.go` or `internal/contract`).
  3. Define one result builder that produces the `data` shape of the contract (`conversation_ref`, `boundary`, `actor`, `intent`, `session`, `choices`, `instructions`, `waited_seconds`) and sets `next_step.command` to the agent's next `enroll advance` command when there is one.
- **Files**: `internal/cli/enroll.go`, `internal/cli/render.go`.

### Subtask T011 – Steps 0 and 1: scope check and session present

- **Steps**:
  1. Step 0: read `ReadConversation(C)`; apply the scope check above.
  2. Step 1: with a session entry, send no join. Read `wake.status --conversation C`; return `channel` until readiness is `ready` for this session, then `ready`.
- **Notes**: Row N3(h) owns the scope check.

### Subtask T012 – Steps 3 and 4: first join, pinned read, lost-reply re-send

- **Steps**:
  1. No pending entry: `EnrollJoin(ctx, C, nil, "")`.
  2. Pending entry with its intent: send the pinned read `AttachPollRequest(C, intent)`.
  3. Pending entry with no intent (lost reply): re-send `EnrollJoin` with the entry's scope; `prepareSecret` reuses its bearer.

### Subtask T013 – Step 5: menu choice, workspace re-send, approval, cancelled

- **Steps**:
  1. Menu (`available`): project = `--project`, else the only project offering an open role, else stop at `project`. Role = `--role`, else `worker` if offered, else stop at `role`. Answer with `EnrollJoin(ctx, C, &JoinScope{P, R}, menuIntentID)`.
  2. `choosing_workspace`: one scoped re-send with the current `workspace_ref`; if unchanged, stop at `workspace` (actor `operator`).
  3. `awaiting_approval`: stop at `approval` (actor `operator`); never approve.
  4. `cancelled` or expired: stop at `restart` (next step: rerun `enroll advance`).
- **Notes**: Rows N3(a) and N3(b) own the worker default and the explicit-lead positive control.

### Subtask T014 – Step 5 acknowledgement and step 6 bounded wait

- **Steps**:
  1. `awaiting_acknowledgement` without `--digest`: stop at `acknowledgement` with `instructions` (`project`, `role`, `digest`, `quoted`).
  2. With `--digest D`: equal → acknowledge (`intent`, `digest`; no nonce); on `ok` go to step 1. Different → `acknowledgement_required`, nothing sent. Server committing `choice_required` → one pinned reread → `acknowledgement_required` with the new digest.
  3. `--wait S` > 0 at `approval` or `workspace`: poll as described, using the injected clock; set `waited_seconds`.

### Subtask T015 – N3 `TestEnrollAdvanceBoundaries` (new owning test)

- **Where**: new file `internal/api/enroll_advance_acceptance_test.go`, one top-level test, table rows each naming the risk. Use the real-controller fixture `attachAcceptance` from `internal/api/attach_acceptance_test.go` (`newAttachAcceptance`, `newAttachAcceptanceWithIntercept`, `publishRole`, `approve`, `startClient`, `start`). Do not edit that file; if a small helper is missing, write it in your new file. Put helpers WP04 will reuse (for example "run enroll advance and decode the one JSON document") in your file with clear names.
- **Rows** (from the plan's test-budget table; each guards the named risk):
  - (a) project with worker and lead open → picks worker (risk: lead auto-selected).
  - (b) only lead open → stops at `role`; explicit `--role lead` joins as lead (positive control for (a)).
  - (c) approval granted at 10 s under `--wait 30`, fake clock → stops at the next boundary; no `project.configure` or `session.cancel` is ever sent (risk: self-approval, unbounded wait). Assert on the intercepted request log.
  - (d) policy republished after `enroll advance` reads it and before its acknowledgement reaches the server, via an intercept hook on `governance.acknowledge` → server's committing refusal, exactly one pinned reread, `acknowledgement_required` with the new digest, no second `governance.acknowledge`. Same row: a `--digest` differing from the presented one sends no acknowledgement (risk: acknowledging unseen instructions).
  - (e) no-choice path reaches readiness `ready` in exactly 3 agent commands (A1 `enroll advance`, A6 `enroll advance --digest`, A7 attach channel confirmation) (NFR-003).
  - (f) lead and worker conversations on one client configuration: distinct sessions in `wake status`, distinct acknowledgements in `governance status --conversation C`, and a wake sent to each conversation is delivered on its own attach channel only (FR-014).
  - (g) scan all stdout and stderr from the rows above for the planted bearer and nonce; positive control: the same scanner finds the planted bearer in the fixture's bearer file (risk: secret leak).
  - (h) a conversation enrolled as worker, rerun with `--project P --role lead` → `state_conflict` with the unscoped command, no request sent; a scoped pending intent for another role is refused the same way (risk: wrong-scope success, F-05).
- **Notes**: No sleeps for timing; drive the wait with the fake clock and the intercept. If a row cannot be made deterministic on Windows, stop and report rather than add retries.

### Subtask T016 – Size gate, vectors, hand-in

- **Steps**:
  1. Measure `cli`; raise its budget line by exactly the delta (`// WP03: enroll advance, measured +N`). The plan estimated +170 to +240 for this WP and warned estimates ran 2–4× low; the measured number rules.
  2. `go test -count=1 -run '^TestConformanceFrozenPackage$' -v ./internal/contracttest/run`: `cl-enroll-wait-range` and `cl-enroll-boundary` now pass; the three `cl-launch-*` remain red until WP05/WP06.
  3. Run the full checklist in "Rules that apply to every work package".

## Test Strategy

- Owning test: N3 only (one new top-level test). Shapes and the `--wait 31` refusal are owned by the vectors; do not repeat them in Go.
- Must-cover security cases owned here: S2 (N3(g), with positive control), S4 (N3(a,b)), S5 (N3(c)), S6 (N3(d)).

## Risks & Mitigations

- **Interleaving with a running attach**: WP04 and N4 own convergence; here, keep every join on `EnrollJoin` and the first join unscoped.
- **Windows timing flakes (#132)**: injectable clock, intercept-driven ordering, no sleeps.
- **Size**: `cli` has no headroom; the raise is expected and must be the measured delta.

## Review Guidance

- Every join goes through `EnrollJoin`; first join unscoped; no join once a session exists.
- No path sends `project.configure`, `session.cancel`, or an acknowledgement without a matching `--digest`.
- Wait uses the injected clock and stops on the first change.
- N3 rows (a)–(h) present, each naming its risk; secret scan has its positive control.
- One JSON document under `--json` on every path, refusals included.
- Security properties to check: FR-005 (no secrets out), FR-011 (explicit lead, no self-approval), FR-012 (exact digest).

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
- **Out-of-map edits:** stay inside `owned_files`. The only sanctioned exceptions are named in this prompt. Anything else needs a one-line rationale in the commit message and a note via `spec-kitty agent tasks add-history WP03 --note "..."`.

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

- **Record a progress note**: `spec-kitty agent tasks add-history WP03 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP03 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP03 --agent codex --mission windows-attended-participation-01M9MAJF
```
