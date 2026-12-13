---
work_package_id: WP03
title: Wake progress past oversized pages (agent-bus#174)
dependencies: []
requirement_refs:
- FR-008
- NFR-005
- SC-005
planning_base_branch: feat/estate-cutover
merge_target_branch: feat/estate-cutover
branch_strategy: Planning artifacts for this mission were generated on feat/estate-cutover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/estate-cutover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-estate-cutover-01M9ND6C
base_commit: 95f5bea972325d6c1f1a50344dbfcb1ca71d5c12
created_at: '2026-12-12T16:17:55.693302+00:00'
subtasks:
- T010
- T011
- T012
- T013
agent: codex
history:
- at: '2026-12-12T15:57:40Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: []
execution_mode: code_change
owned_files:
- internal/wake/poller.go
- internal/wake/poller_test.go
- internal/wake/supervisor.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: Wake progress past oversized pages (agent-bus#174)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

When the CLI transport refuses an inbox page with `response_too_large`, the wake poller today ends
the pass. It logs once per episode and retries the **same query** forever, so one large delivery
stalls every later wake for that binding (agent-bus#174).

Make the poller retry the same cursor with a smaller page, down to one, within the same pass, and
keep the candidates it already collected from earlier pages (FR-008, NFR-005; plan ED-2 to ED-4).
- It never skips a delivery.
- It never duplicates a wake.
- At page size 1, a further refusal is logged once per episode and retried every heartbeat. This
  was ruled by the lead (Q2) and is a known limitation; it needs no test.

## Context

Read first, under `kitty-specs/estate-cutover-01M9ND6C/`:
1. `tasks.md`: the renumbering table. plan.md calls this WP "WP04".
2. `research.md`: the grounding facts "The wake poller never sets a page size" and "One message is
   far below the CLI response cap", decisions R-2, R-3 and R-4, and Codex finding 5.
3. `data-model.md`: "Wake page state".
4. `plan.md`: ED-2, ED-3 and ED-4, the "Test budget" row for FR-008, and "Known limitations".
5. `spec.md`: FR-008, NFR-005, and the edge case "A single delivery alone exceeds the response
   limit".

Code anchors (base `main` `90ecc09a`):
- `internal/wake/poller.go:119-170`, `readInbox`:
  - the query starts as `{"wait_seconds": "30"}`, with no `limit`;
  - it pages with `after` set to the last item's sequence while `page.More`;
  - any non-OK code returns `nil, false, code`, which drops the candidates collected so far.
- `internal/wake/poller.go:95-115`, the pass loop in `poll`:
  - a non-OK code calls `s.logTransport(ctx, &episode, code)`, then waits a heartbeat and repeats;
  - `sessionFailure(code)` codes end the poller instead.
- `internal/wake/supervisor.go:29`: the `supervisor` struct (per binding).
- `internal/wake/supervisor.go:783`: `logTransport` writes `"<code>, retrying."` once per episode.
- `internal/messaging/read.go:14,34`: the server default page is 50, and `limit` is accepted.
- `internal/cli/transport.go:18,169-176`: the 4 MiB response cap produces `response_too_large`
  locally.
- `internal/wake/poller_test.go:361-388`, `TestPagingWithAfter`. It asserts
  `!req.Query.Has("limit")` (line 380), which must change.
- `internal/wake/fakes_test.go`: the `fakeBus` helpers (`setHandler`, `page`, `reply`, `await`,
  `normal`, `startPeer`) and `itemFixture`, `checkHint`.

## Standing rules (binding)

- Commit only in this WP's lane worktree. Never commit on `kitty/mission-*`. Run no Spec Kitty
  command yourself.
- No live host changes (C-011). Never touch the Python bus, a live Go root, an installed client,
  a provider home, any Codex home, or any bearer, token or state file. Never print the process
  environment.
- Write issues as agent-bus#NNN, never as a bare number. Public-repo hygiene: no local paths,
  hostnames, IPs or machine labels. Run `go run ./cmd/hygiene` before push.
- `gofmt -l .` must print nothing before every push.
- **Size caps (lead ruling):** never edit the budget lines. Until WP08, `TestSizeGate` may fail
  only on `wake` (cap 2,404; `main` measured 2,370). Record the measured delta in your handoff.
- **Freeze rows:** none.
- Do not edit `internal/wake/fakes_test.go`. Put any new helper in `poller_test.go`.

## Lean posture

Read `~/agent-notes/agent-bus-go-p5/pm-plan/posture.txt` before you start and apply it. The block,
verbatim:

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

## Go environment

```sh
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
go version   # must print go1.27.4
```

If the default `go` is older, put a Go 1.27.4 toolchain first on `PATH`, for example the one in
your module cache's toolchain directory. Never download one.

## Subtasks

### Subtask T010: `readInbox` with an explicit, reducible page size

**Purpose:** a refused page is retried at the same cursor with fewer items, in the same pass.

**Steps:**
1. Add a per-binding field to `supervisor` (`supervisor.go`), for example `pageLimit int`, where 0
   means "not yet set" and is treated as 50. Keep it unexported and documented: "page size for
   message.read; halves on response_too_large and only grows again when the attach process
   restarts" (ED-2).
2. In `readInbox`, always send `query["limit"] = strconv.Itoa(limit)`, starting from the binding's
   current limit.
3. When `codeOf(reply, err) == contract.CodeResponseTooLarge` and the limit is above 1:
   - halve the limit with integer division and a minimum of 1 (50, 25, 12, 6, 3, 1);
   - store it on the supervisor;
   - **retry the same request with the same `after`**, in the same loop, without returning.
   - Keep `seen`, `candidates` and `nonempty` from earlier pages. They are already
     function-scoped; the change is not to return early.
4. When the limit is already 1 and the page is still refused, return the code as today. The pass
   loop logs `response_too_large, retrying.` once per episode and retries next heartbeat at
   limit 1. Never skip.
5. Every other non-OK code keeps today's behaviour exactly: it returns `nil, false, code`.
   **Decide and state** whether the candidates from earlier pages should also be kept for other
   transport codes. **Recommended: no.** Keep the change scoped to `response_too_large`.
6. Keep the `last <= after` sanity check as it is.

**Files:** `internal/wake/poller.go` (about +15 to +25 lines) and `supervisor.go` (+1 or 2).

**Edge cases:**
- **Two oversized pages in one pass:** the halving continues from the reduced value, never resets
  mid-pass.
- **A page refused at 25 that succeeds at 12** with `more: true`: paging continues from that
  page's last sequence at 12.
- **The cursor resets after the pass** (`after` empty at the next pass, as today), but the limit
  stays reduced.

### Subtask T011: Visible state at page size 1

**Purpose:** the lead's Q2 ruling. The case cannot happen under today's caps, but if it does it is
visible and nothing is lost.

**Steps:**
1. Confirm that the existing `logTransport` line is the visible refusal: `response_too_large,
   retrying.`, once per episode. No new log text is needed.
2. Add a one-line comment at the limit-1 branch naming the known limitation: "If one delivery ever
   exceeds the CLI response cap, this binding logs response_too_large and stops waking until that
   delivery is read with a smaller page or acknowledged (lead ruling Q2, 2026-12-12)."
3. No test for this branch (posture rule 1: rare).

### Subtask T012: The owning test, and the paging assertion update

**Purpose:** one poller case owns FR-008 and NFR-005 (plan "Test budget").

**Steps:**
1. Add `TestOversizedLaterPageKeepsProgress` to `poller_test.go`. In its comment, name the risk:
   "one oversized inbox page stalls every later wake for the binding (agent-bus#174)". The handler
   for `message.read` does this:
   - **Page 1** (`after` empty): a normal page with `more: true` holding one pending delivery D1 at
     sequence 7.
   - **After 7:** if `limit` is above 3, answer as an oversized response. Otherwise serve a page
     with the large delivery D2 at sequence 9 and `more: true`.
   - **After 9:** a normal page with `more: false` holding a later pending delivery D3 at
     sequence 11.

   How to make the page "oversized": the realistic way is to make the transport produce
   `response_too_large`. Serve an item whose body pushes the response past the CLI cap
   (`internal/cli/transport.go:18`). If the fake bus can instead return an envelope whose code is
   `response_too_large`, and the client passes that code through unchanged, that is acceptable
   and lighter. **Check which way `codeOf` sees it**, and say which you used in a test comment.
   Either way, the code reaching `readInbox` must be `contract.CodeResponseTooLarge`.
2. **Assertions:**
   - The read requests in the first pass carry `after` as: empty, then `7` at limit 50, then `7`
     at 25, then `7` at 12, then `7` at 6, then `7` at 3, then `9` at 3. The cursor never moves on
     a refusal.
   - One wake hint names D1, D2 and D3 together, in the **same pass** as the first refusal
     (stricter than NFR-005's two cycles). D1, the page-1 candidate, must not be lost.
   - No delivery is hinted twice across two passes. Run a second pass and assert no new hint.
   - The second pass starts with `after` empty and `limit=3` (the reduced limit is kept).
3. **Positive control:** on `main`, this test fails with no hint after page 1. Run it once against
   the unmodified `poller.go` (for example, stash your poller change) and record the failure in
   your handoff.
4. Update `TestPagingWithAfter` (line 380): replace `req.Query.Has("limit")` with
   `req.Query.Get("limit") != "50"` in the failure condition, and keep the message. Every read now
   carries `limit=50` while nothing is refused.

**Files:** `internal/wake/poller_test.go` (about +60 to +90 lines).

**Validation:** `go test ./internal/wake -run 'TestOversizedLaterPageKeepsProgress|TestPagingWithAfter' -v -count=3`.

### Subtask T013: Verify and record

**Steps:**
1. `go test ./internal/wake` (all of it; the attach and program wake tests share `readInbox`).
2. `go test ./internal/buildgate -run TestSizeGate -v`: record the `wake` delta against 2,370.
3. The untagged `go test ./...` once. Only `TestSizeGate` on `wake` may fail.
4. Include in the handoff: the positive-control output, the delta, and the decision from T010
   step 5.

The CLI reader recovery for `message read` and `program read` (the same `--after`, a halved
`--limit`) is documented in the skill by WP05. Do not add docs here.

## Verification (literal commands)

```sh
gofmt -l .
go test ./internal/wake
go test ./internal/buildgate -run TestSizeGate -v
go test ./...
go run ./cmd/hygiene
```

## Definition of Done

- The driver records T010 to T013 done.
- Every `message.read` from the poller carries an explicit `limit`.
- A `response_too_large` page is retried at the same `after` with half the limit, in the same
  pass, keeping earlier candidates. The reduced limit persists for the binding.
- `TestOversizedLaterPageKeepsProgress` passes, and its positive-control failure on `main` is
  recorded.
- `TestPagingWithAfter` is updated and passes.
- The untagged suite is green apart from `TestSizeGate` on `wake`. The delta is recorded.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| plausible | The cursor advances on a refused page, which skips a delivery | The test asserts `after=7` on every retry |
| plausible | Earlier candidates are dropped on the retry path | The test asserts that D1 is hinted |
| plausible | The fake cannot produce `response_too_large` the way the real transport does | T012 step 1: prefer a real oversized body; state the method |
| rare | One delivery exceeds the cap at limit 1 | Known limitation; logged and retried |

## Reviewer Guidance

- Trace `readInbox` for a refusal on page 2. Check that the `after` cursor and the `seen` and
  `candidates` maps survive, and that only `response_too_large` changes behaviour.
- Check that the limit halves to a floor of 1, persists on the supervisor, and never increases.
- Check that the test really exercises a later page, not page 1, and that its positive control was
  run.
- **Reviewer:** Claude (Opus or Sonnet, per the plan's routing), never the implementer's model.
  Record the model and the date. Paste the lean posture block verbatim into the review prompt. Two
  review rounds per checkpoint.

## Implementation command

```bash
spec-kitty agent action implement WP03 --agent codex --mission estate-cutover-01M9ND6C
```

## Branch Strategy

- **Planning base and final merge target:** `feat/estate-cutover`.
- **Worktrees:** allocated per computed lane from `lanes.json`. This WP is in plan lane B, the
  afternoon of day 1 (Sun 12-13).
- Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.
