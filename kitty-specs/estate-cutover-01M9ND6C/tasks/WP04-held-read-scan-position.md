---
work_package_id: WP04
title: Held program read without rescans (agent-bus#175)
dependencies: []
requirement_refs:
- FR-009
- NFR-004
- SC-005
planning_base_branch: feat/estate-cutover
merge_target_branch: feat/estate-cutover
branch_strategy: Planning artifacts for this mission were generated on feat/estate-cutover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/estate-cutover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-estate-cutover-01M9ND6C
base_commit: 28ee910815c377e77057dc362b0a0f3b3dabf3ca
created_at: '2026-12-12T16:32:47.041867+00:00'
subtasks:
- T014
- T015
- T016
- T017
- T018
agent: codex
history:
- at: '2026-12-12T15:57:40Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent:
- internal/api/held_program_read_test.go
execution_mode: code_change
owned_files:
- internal/api/op/op.go
- internal/api/longpoll.go
- internal/api/pipeline.go
- internal/api/intake.go
- internal/api/longpoll_test.go
- internal/api/held_program_read_test.go
- internal/messaging/program_read.go
- internal/messaging/program_read_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: Held program read without rescans (agent-bus#175)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

A held `program.read` re-runs the whole snapshot after every notifier wake. Each snapshot scans
`messaging/messages` from `after + 1`, across **every** conversation, so a busy bus makes a long
wait rescan the same unrelated records again and again (agent-bus#175).

Give each held request a **private scan position**, shared by that request's snapshots and never
visible on the wire:
- each later empty snapshot scans only records newer than the last one examined;
- the public `cursor` keeps today's value;
- access and eligibility are still checked on **every** snapshot, before any scan (FR-009, ED-5).

Then prove NFR-004 in a real held read: it returns within wait + 1 s with at least 100 unrelated
commits during the wait (Codex finding 5).

## Context

Read first, under `kitty-specs/estate-cutover-01M9ND6C/`:
1. `tasks.md`: the renumbering table. plan.md calls this WP "WP05".
2. `research.md`: the grounding facts "A held read reruns the whole snapshot" and "Pipeline
   order", decision R-5, and Codex finding 5.
3. `data-model.md`: "Held scan state (`op.HeldScan`)".
4. `plan.md`: ED-5, the "Test budget" rows for FR-009 and NFR-004, and the must-cover row "A
   revocation during a held read after the position advanced returns no content".
5. `spec.md`: FR-009, NFR-004.

Code anchors (base `main` `90ecc09a`):
- `internal/api/longpoll.go:29-66`, `execute`:
  - non-held operations call `h.snapshot` once;
  - held ones subscribe, take a snapshot, then loop: wait, then take another snapshot with
    `scanning = !expired`, until a result or expiry.
- `internal/api/pipeline.go:30`: `func (h *handler) snapshot(ctx, operation, input requestInput,
  scanning, admitted bool)`. At `pipeline.go:92` it builds
  `call := &op.Call{Tx: tx, Now: tx.Now(), Body: input.body, CheckOnly: input.checkOnly, HostedAdmitted: admitted}`.
- `internal/api/intake.go:17`: `type requestInput struct`, one per HTTP request, passed by value.
- `internal/api/op/op.go:29-42`: `op.Call`, with no per-request scan state today.
- `internal/messaging/program_read.go:29-83`, `programRead`:
  1. `s.access(c, program, true)`, then the `eligible` recheck (`session_expired`), then
     `caller`;
  2. it scans with `s.owned.In(c.Tx).ScanFrom("messages", []any{after + 1}, ...)`, skipping other
     conversations;
  3. the `cursor` is the key of the last returned item, or `after` when the page is empty.
- `internal/api/longpoll_test.go`:
  - `TestLongPollUnrelatedTrafficAndLeaseExpiry` (line 124) uses a synthetic `pollOperation`;
  - `TestLongPollDeadlineWithEmptyResult` (line 196) has no writes at all, so it does not prove
    NFR-004.
- `internal/api/wiring_test.go:35`: `newWiringFixture`, the real app wiring for API tests.
- Slice-1 vectors that already cover held program reads: `msg-program-listen` and
  `msg-program-held-revoked` in `vectors/program-messaging.json`.

## Standing rules (binding)

- Commit only in this WP's lane worktree. Never commit on `kitty/mission-*`. Run no Spec Kitty
  command yourself.
- No live host changes (C-011). Never touch the Python bus, a live Go root, an installed client,
  a provider home, any Codex home, or any bearer, token or state file. Never print the process
  environment.
- Write issues as agent-bus#NNN, never as a bare number. Public-repo hygiene: no local paths,
  hostnames, IPs or machine labels. Run `go run ./cmd/hygiene` before push.
- `gofmt -l .` must print nothing before every push.
- **Size caps (lead ruling):** never edit the budget lines.
  - Until WP08, `TestSizeGate` may fail only on `api` (cap 2,134; `main` measured 2,122) and
    `messaging` (cap 2,943; `main` measured 2,875).
  - WP02 also changes messaging, in other files. Measure against `main` and record your own delta.
- **Freeze rows:** none. The wire shape does not change.
- No change to any wire field, schema or vector.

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

### Subtask T014: `op.HeldScan` and `op.Call.Held`

**Steps:**
1. In `internal/api/op/op.go`, add:
   ```go
   // HeldScan is private to one held request: the last record key an empty
   // snapshot examined, so later snapshots scan only newer records. It never
   // reaches the wire.
   type HeldScan struct {
       Position uint64
       Examined int // records examined by the last snapshot; read by tests
   }
   ```
2. Add `Held *HeldScan` to `op.Call`, commented "set only for snapshots of a held request; nil
   otherwise".
3. No other operation reads it.

**Files:** `internal/api/op/op.go` (about +8 lines).

### Subtask T015: One `HeldScan` per held request

**Steps:**
1. Add `held *op.HeldScan` to `requestInput` (`intake.go`).
2. In `execute` (`longpoll.go`), after `operation.Wait != nil` is known and before the first
   `h.snapshot`, set `input.held = &op.HeldScan{}`.
   - `input` is a value, but the pointer is shared by every later snapshot of this request.
   - Non-held operations leave it nil.
3. In `snapshot` (`pipeline.go:92`), pass `Held: input.held` into the `op.Call`.
4. Do not change anything else in `execute`'s wait loop.

**Files:** `intake.go` (+1), `longpoll.go` (+1 or 2), `pipeline.go` (+1).

### Subtask T016: `programRead` uses the position

**Steps:**
1. Keep the access, eligibility and caller checks first, unchanged. They run on every snapshot.
2. Compute the scan start:
   ```go
   start := after
   if c.Held != nil && c.Held.Position > start {
       start = c.Held.Position
   }
   ```
   Scan from `start + 1`.
3. Inside the scan callback, track the last key examined, whatever its conversation, and count the
   records examined.
4. After the scan:
   - set `c.Held.Examined` to the count, if `Held` is non-nil;
   - if the page is **empty**, set `c.Held.Position` to the last examined key (if any);
   - if the page has items, the request returns now, so leave the position alone.
5. The public `cursor` keeps today's rule: the last returned item's key, or `after` when the page
   is empty. **Never** expose `Position`.
6. **Correctness argument** (put it in a two-line comment): message sequences only increase, and
   storage has one writer. So a record at or before `Position` cannot appear later. Access is
   rechecked before the scan, so a revocation after the position advanced still returns a refusal
   with no items.

**Files:** `internal/messaging/program_read.go` (about +10 to +15 lines).

### Subtask T017: The messaging held scenario and the wiring row

**Purpose:** one test owns FR-009's scan position and revocation. One row owns the API wiring.

**Steps:**
1. In `internal/messaging/program_read_test.go`, add `TestHeldProgramReadScansOnlyNewer`. Name
   the risk: "each wake of a held program read rescans the whole history (agent-bus#175); an
   advanced position must not bypass access".
   - Fixture: a program, an eligible reader, and some program history before `after` (so a full
     rescan would examine it).
   - Snapshot 1: with `Held: &op.HeldScan{}` and an empty page. Record the position.
   - Add 100 unrelated project messages in other conversations.
   - Snapshot 2, same `Held`: empty page, and `Examined == 100`. The cursor equals `after`.
   - Revoke the reader's access, for example by reconfiguring the program to drop its project,
     following `msg-program-held-revoked`.
   - Snapshot 3, same `Held`: the same refusal code the vector expects, and no items.
   - **Positive control:** with `Held` nil, snapshot 2 examines 100 plus the history. Assert it in
     the same test. This shows the counter measures what the fix reduces. On `main` the test does
     not compile, because there is no `Held`.
2. In `internal/api/longpoll_test.go`, add one row or subtest using `pollOperation` and a probe
   that records `c.Held` per snapshot:
   - every snapshot of one held request sees the **same** non-nil pointer;
   - a second request gets a **different** one;
   - a non-held operation gets nil.

**Files:** the two test files (about +70 and +30 lines).

**Validation:**

```sh
go test ./internal/messaging -run TestHeldProgramRead -v
go test ./internal/api -run TestLongPoll -v
```

### Subtask T018: NFR-004 in a real held read, and the held vectors

**Purpose:** own the "wait + 1 s with 100 unrelated writes" bound in a real held `program.read`
(Codex finding 5), not in the synthetic test.

**Steps:**
1. Create `internal/api/held_program_read_test.go` with
   `TestHeldProgramReadUnrelatedCommits`. Name the risk: "unrelated traffic during a held program
   read pushes the reply past its declared wait (NFR-004)".
   - Use the real wiring (`newWiringFixture` in `wiring_test.go`, or the closest existing helper)
     with a program and an eligible reader.
   - Start a held `program.read` with `wait_seconds` W, using the smallest W the route accepts
     that keeps the test fast.
   - While it waits, commit at least 100 unrelated project messages through the real handlers,
     each one waking the notifier.
   - Assert: the reply arrives no earlier than W and no later than W + 1 s; it is `ok` with
     `items: []`; and `cursor` equals `after`.
   - Use the test clock seam that `TestLongPollUnrelatedTrafficAndLeaseExpiry` and the lead-poll
     clock use, if it fits. Otherwise use wall time, with the bound checked as `elapsed <= W+1s`.
2. **Positive control:** the test must fail if the held read ignored its deadline. Use the
   existing control pattern if one fits. If none does, state in the test comment that the deadline
   is owned here, and that the `main` behaviour (rescans) is slower but within bound at this
   scale.
3. Build a candidate binary as in `quickstart.md`, and run the slice-1 vectorgate. Every
   `msg-program-*` vector must pass, especially `msg-program-listen` and
   `msg-program-held-revoked`.

**Files:** one new test file (about 80 to 120 lines).

## Verification (literal commands)

```sh
gofmt -l .
go test ./internal/api/... ./internal/messaging
go test ./internal/buildgate -run TestSizeGate -v
go run ./internal/buildgate/vectorgate --logical-time --bin "$BIN/agent-bus" --secondary-bin "$BIN/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go test ./...
go run ./cmd/hygiene
```

## Definition of Done

- The driver records T014 to T018 done.
- `op.HeldScan` exists. One is allocated per held request and shared across its snapshots, and
  non-held calls get nil.
- `programRead` scans from `max(after, Position)+1`, records the position on empty pages, and
  rechecks access first. The public cursor is unchanged.
- `TestHeldProgramReadScansOnlyNewer` (with `Examined == 100`, revocation and the nil-`Held`
  control), the `longpoll_test.go` wiring row and `TestHeldProgramReadUnrelatedCommits` all pass.
- The slice-1 vectorgate on the candidate is green.
- The untagged suite is green apart from `TestSizeGate` on api or messaging. The deltas are
  recorded.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| plausible | The position advances past a record that later becomes visible | Sequences only increase, with one writer; the comment states the argument |
| plausible | The position bypasses a revocation | Access is checked before the scan; the revocation step in T017 owns it |
| plausible | The NFR-004 test is flaky under CI load | Use the test clock seam where possible, and keep W small but not tiny |
| rare | `Position` leaks into the reply | The reviewer checks that the cursor rule is unchanged; no new field |

## Reviewer Guidance

- Confirm that the access and eligibility checks run before the scan on every snapshot, and that
  nothing short-circuits them when `Held` is set.
- Confirm that the cursor value is unchanged for every page shape.
- Confirm that only `programRead` reads `Held`, and that the pointer is per request, not per
  handler.
- Read the NFR-004 test. Check that it uses the real `program.read`, and that at least 100 commits
  happen during the wait.
- **Reviewer:** Claude (Opus or Sonnet, per the plan's routing), never the implementer's model.
  Record the model and the date. Paste the lean posture block verbatim into the review prompt. Two
  review rounds per checkpoint.

## Implementation command

```bash
spec-kitty agent action implement WP04 --agent codex --mission estate-cutover-01M9ND6C
```

## Branch Strategy

- **Planning base and final merge target:** `feat/estate-cutover`.
- **Worktrees:** allocated per computed lane from `lanes.json`. This WP is in plan lane B, the
  morning of day 2 (Mon 12-14).
- Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.
- **Cut order:** at the noon checkpoint on 12-15, if WP08 cannot start, this WP moves to the
  follow-on PR. That needs the lead's approval and the SC-005 edit (plan.md, "Critical path").
