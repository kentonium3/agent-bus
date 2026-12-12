---
work_package_id: WP03
title: Request-related messages and activity stamp (IC-03)
dependencies:
- WP02
requirement_refs:
- FR-005
- NFR-003
planning_base_branch: feat/slice-3-work-lifecycle
merge_target_branch: feat/slice-3-work-lifecycle
branch_strategy: Planning artifacts for this mission were generated on feat/slice-3-work-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-work-lifecycle unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-3-work-lifecycle-01M9MWX3
base_commit: 85d0ffca251233ba31f0fe49784fd0b02d0d9b7a
created_at: '2026-12-12T14:57:52.753642+00:00'
subtasks:
- T011
- T012
- T013
- T014
phase: Phase 3 - Behaviour
history:
- at: '2026-12-12T11:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent:
- internal/messaging/related.go
- docs/design/slice-1-contracts/vectors/work-related.json
execution_mode: code_change
model: ''
owned_files:
- internal/messaging/messages.go
- internal/messaging/related.go
- internal/cli/commands.go
- docs/design/slice-1-contracts/vectors/work-related.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 – Request-related messages and activity stamp (IC-03)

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

Implement request-related discussion: validation, two-party delivery, the uniform `not_found`, and successor-lead routing. Also implement the assignee-progress activity stamp.

Done when `msg-work-related` passes against the built binary and all existing messaging vectors stay green.

## Context & Constraints

- `research.md` R-04, plus folds PP-5 (the notice helper) and PP-6 (D42 lead check).
- **Sanctioned out-of-map edit:** `work.go` `begin`, the activity stamp only.

## Subtasks & Detailed Guidance

### Subtask T011 – relates_to validation and parties

**Purpose.** Bind discussion to one request, and stop it from leaking (FR-005, research R-04 with the post-plan folds).

**Steps.**
1. `internal/messaging/messages.go`: add the optional `relates_to {request}` to `sendShape` (around :60).
2. Put the relation logic in a new file, `internal/messaging/related.go`, and keep `send` (around :240) a thin caller. If `relates_to` is present:
   - **Kind.** It must be `question`, `progress` or `blocker`. Any other kind gives `request_invalid` with pointer `/relates_to` and reason `kind`.
   - **Request lookup.** Load the request's obligation and delivery. If the request is unknown, belongs to another project, or the caller is not a party, refuse with `not_found` and the same data, so the refusal reveals nothing.
   - **Parties.** The assignee's current session is one party. The requester side is the requesting session if it is current; otherwise it is the project's current lead, using membership's `CurrentLead`/`LeadStanding`, never a role comparison (freeze row D42).
   - **Recipient.** It is the other party. If `to` is present, it must name exactly that session; otherwise refuse `request_invalid` with pointer `/to` and reason `relates_to_recipients`.
3. A related message never touches the obligation. This is the existing rule; assert it in the vector.

### Subtask T012 – Publish and store the relation

**Purpose.** Delivery goes only to the resolved party, and readers see the relation.

**Steps.**
1. Publish through the existing `publish` (around :145) with exactly one recipient. Store `relates_to` on the message record (field added in WP02).
2. Make sure `message read` and its projection show `relates_to`; the schema was widened in WP01.
3. Export a helper that WP04 will call to publish the owner-composed cancellation notice: `publishRelated(c, request, sender, kind, subject, body)`. It must share the same party resolution, so the notice can never reach a third party.

### Subtask T013 – Activity stamp

**Purpose.** Record the only evidence of activity the lead ruling accepts (FR-007, part 1).

**Steps.**
1. When a related `progress` message comes from the **assignee** while the delivery is `leased`, update the delivery in the same transaction: `last_activity_at = now` and `episode_seq++`.
2. Add a hook point `onActivity(c, delivery)` in `related.go` that, for now, only stamps. WP06 extends it to re-arm the inactive deadline. Keep it a single function.
3. In `begin` (`internal/messaging/work.go` around :154), set `last_activity_at = now` and `episode_seq++`. This is a sanctioned out-of-map edit of a few lines; WP04 owns `work.go`.
4. Nothing else stamps: heartbeats, reads, other kinds, and messages from the requester side all leave it alone.

### Subtask T014 – CLI flag and owning vector

**Purpose.** Expose the relation, and own its behaviour black-box.

**Steps.**
1. `internal/cli/commands.go`: add `[relates-to:M]` to the `message.send` row (around :222). This WP owns `commands.go`; later WPs add their rows as sanctioned edits.
2. Create `docs/design/slice-1-contracts/vectors/work-related.json` with the vector `msg-work-related` (setup `team`, as in `work.json`). One vector with ordered steps:
   - the assignee sends related progress, and the requester receives it;
   - a third worker receives nothing (SC-004);
   - the obligation stays `open`;
   - a third-party caller and an unknown request both get an identical `not_found`;
   - an extra `to` gives `request_invalid` with reason `relates_to_recipients`;
   - the kind `request` with `relates_to` gives `request_invalid`;
   - after lead succession, the new lead receives the related message;
   - replay under the same retry key creates no second message.
3. Index the file in `contract-tests.md` and add the ID to `frozen-vector-ids.txt`.

## Test Strategy

Owning vector `msg-work-related`. No new Go test.

## Risks & Mitigations

- **Existence leak:** make every not-a-party path return the identical `not_found`.
- **Successor lead:** use membership's lead decision function, as `lead_guard_test.go` enforces.

## Review Guidance

- Delivery reaches exactly one party, and the third party receives nothing.
- Refusals are uniform.
- The activity stamp fires only on assignee progress while the delivery is leased, and at begin.
- `publishRelated` is shared with WP04.

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/slice-3-work-lifecycle-01M9MWX3/spec.md`, `plan.md` (the Implementation Concern Map, the test layers and the cross-mission store-format risk), `research.md`, `data-model.md` and `contracts/work-lifecycle.md`. The **"Post-plan review folds" section at the end of `research.md` overrides** any earlier decision it contradicts. The normative design is `docs/design/state-machines.md` (O1–O6, D1–D11 and serialisation) and `docs/design/target-design.md` (stall detection, roster, and the M5 kinds table). If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed (charter P12).
- **One lane, one chain.** All WPs run in order (WP01→…→WP08) in a single lane, so each WP builds on the previous one's merged code. Do not edit a later WP's files except through the sanctioned out-of-map edits named in your prompt.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Git hygiene:** commit in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets (P11, NFR-003):** nothing you add may put a bearer, credential or secret into a result, projection, notice, alert or log.
- **Contract discipline (P2, P6, NFR-001):**
  - **Each WP publishes the schemas of its own surface in the same commit as its code** (orchestrator ruling, 2026-12-12). Validator check 7 needs an owning vector for every operation/result pair, the route-count tests compare the published operations with the code, and the store schemas mirror the Go shapes. So a schema published without its code is red.
  - Sanctioned out-of-map edits for every WP: appending your schemas to freeze row D83 in `freeze.md`, regenerating `internal/contracttest/gates/testdata/freeze-rows.txt` with `-update-freeze-rows`, and adding the definitions your own surface needs to `schemas/common.schema.json`.
  - Edit JSON in place: no reserialization churn. Unchanged lines stay byte-identical.
  - Use only catalogued result codes: no new codes.
  - Every new or changed behaviour has exactly one owning black-box vector, in this WP's own vectors file. Index that file in `docs/design/slice-1-contracts/contract-tests.md`, as the existing files are, and add its IDs to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` using the gate's own update mechanism. Both edits are sanctioned out-of-map edits for every WP.
  - Before relying on a new vectors file, check that the harness loads it (`go run ./cmd/contract-test run --cli <bin> --only <id> docs/design/slice-1-contracts`). If it does not, stop and report.
  - Clock-dependent vectors follow the pattern of the existing `work-not-begun-alert` vector in `vectors/work.json`.
- **Socket tests:** your sandbox cannot open loopback sockets. Write the vectors and HTTP tests, and run what you can (`go build`, `go vet`, unit tests that need no listener, `contract-test validate`). The orchestrator runs the socket-dependent suites (`internal/api`, the conformance run and `-tags contractclock`) outside the sandbox and returns any failures to you. Say in your hand-in which checks you could not run.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds the per-component budgets of non-test `.go` lines.
  - If your change takes a component past its budget, raise that one budget by exactly the measured delta, with a one-line reason naming this WP, in the same commit as the code.
  - `contract` (contract + core + embed) and `cli` are exact budgets: they must equal the measured count.
  - Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`.
  - WP02 owns `gates_test.go`. Every other WP may edit only the budget lines of components it grew, as a sanctioned out-of-map edit, and must say so in the commit message.
- **Test budget (lean posture, plan "Test layers"):**
  - Owning checks are vectors.
  - The whole mission adds **no new top-level Go `Test` function** (plan amendment, 2026-12-12, dropped the two migration tests). Extend an existing table only where a vector cannot reach the behaviour.
  - Every test or vector names the risk it guards.
- **Before handing in:**
  - `gofmt -l .` is empty.
  - `go build ./...`, `go vet ./...`, `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...`.
  - `go test -count=1` on the packages you touched, plus `./internal/buildgate` and `./internal/contracttest/gates`.
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts`.
- **Out-of-map edits:** stay inside `owned_files`. The only exceptions are the sanctioned ones named here and in your prompt. Anything else needs a one-line rationale in the commit message and a note via `spec-kitty agent tasks add-history <WP> --note "..."`.
- **Run no Spec Kitty command yourself if you are the Codex implementer.** The orchestrator runs every spec-kitty and git-lifecycle command.

## Branch Strategy

- **Strategy**: Planning artifacts were generated on `kitty/mission-slice-3-work-lifecycle-01M9MWX3`; completed changes merge into `feat/slice-3-work-lifecycle`.
- **Planning base branch**: feat/slice-3-work-lifecycle
- **Merge target branch**: feat/slice-3-work-lifecycle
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
spec-kitty agent action implement WP03 --agent codex --mission slice-3-work-lifecycle-01M9MWX3
```
