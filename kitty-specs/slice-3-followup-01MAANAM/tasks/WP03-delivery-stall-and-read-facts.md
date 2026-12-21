---
work_package_id: WP03
title: Delivery stall record and work-read facts (IC-02)
dependencies:
- WP02
requirement_refs:
- FR-005
- FR-001
- NFR-006
planning_base_branch: feat/slice-3-followup
merge_target_branch: feat/slice-3-followup
branch_strategy: Planning artifacts for this mission were generated on feat/slice-3-followup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-followup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-3-followup-01MAANAM
base_commit: c5865d72c38df1b7192731dbcca56326d5bd77a6
created_at: '2026-12-20T22:14:13.260177+00:00'
subtasks:
- T010
- T011
- T012
- T013
- T014
- T015
phase: Phase 2 - Work-read facts
history:
- at: '2026-12-20T22:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/obligations.go
create_intent:
- docs/design/slice-1-contracts/vectors/work-read-facts.json
execution_mode: code_change
model: ''
owned_files:
- internal/messaging/obligations.go
- internal/messaging/deliveries.go
- internal/messaging/stall.go
- internal/messaging/related.go
- internal/messaging/defer.go
- internal/messaging/reset.go
- internal/messaging/work.go
- internal/storage/migrate/frozen.go
- docs/design/slice-1-contracts/schemas/store/messaging-deliveries.schema.json
- docs/design/slice-1-contracts/vectors/work-read-facts.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 – Delivery stall record and work-read facts (IC-02)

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

Make `work.read` show the facts slice 3 published but never filled in `obligation_view`:

- `cancellation {requested_by, requested_at, reason?}`;
- `last_defer {at}`;
- `stall {rule, since}`, with an honest `since`.

`since` is only derivable today for `inactive`, so add one optional delivery member, `stall {rule, since}`, that messaging stamps where each work stall rule applies and clears at the episode-reset points (research F-04, PP-4, PP-6, PP-7, PP-8).

Done when the `work-read-facts` vector passes, every existing work vector stays green (FR-001 ratchet), and the store reopen tests still pass with records lacking the new member (NFR-006).

## Context

- Research F-04, F-05 and folds PP-4, PP-6, PP-7, PP-8 (read them; they override F-04 where they differ). Data model: `data-model.md`.
- `obligation_view` in `docs/design/slice-1-contracts/schemas/common.schema.json` already has the optional `cancellation`, `last_defer` and `stall` members (`stall.rule` enum includes `handover_uncertain`, which this mission does not produce; see F-04). Do not change that definition.
- Code map (2026-12-20 survey; confirm line numbers):
  - `internal/messaging/api.go`: `deliveryRecord` (~142), `obligationRecord` (~173) with `CancelRequestedBy/At`, `CancelReason`; `deferRecord`.
  - `internal/messaging/deliveries.go`: runtime `deliveryStoreShape` (~17), `deliveryView` (~88).
  - `internal/messaging/obligations.go`: `obligationView` (~35), `readWork` (~51).
  - `internal/messaging/stall.go`: not_begun Apply (~183–212, fires with `at = due.Deadline`), `StallHeldBy` (~45–76), `expireHandover` (~222).
  - `internal/messaging/inactive.go`: inactive Apply (~41–78), `NoteAssigneeGone` (~95–110, `at` = departure), assignee return (~112–134, `EpisodeSeq++` and re-arm), `WorkStallState` (~142–149).
  - `internal/messaging/related.go`: `onActivity` (~110–118, `EpisodeSeq++`, re-arm inactive).
  - `internal/messaging/defer.go`: defer (~53–68, `EpisodeSeq++`, `last_defer`).
  - `internal/messaging/work.go`: begin (~171–195, deletes the not-begun key).
  - `internal/messaging/reset.go`: `StallOpenWork` (~39–71), used by snapshot restore.
  - `internal/storage/migrate/frozen.go`: the format-3 delivery shape widened in place by slice 3 (search for `episode_seq`).
- **Sanctioned out-of-map edits**: `internal/messaging/api.go` (the `deliveryRecord` struct member only; WP01 owns the file) and `internal/messaging/inactive.go` (stamp/clear points only; WP04 owns the file); `README.md` known-limitations line (T015); the shared contract files named in the common rules (D89 note, contract-tests.md, frozen-vector-ids.txt).

## Subtasks & Detailed Guidance

### Subtask T010 – The member, in every shape

**Steps.**
1. `deliveryRecord` gains `Stall *stallRecord \`json:"stall,omitempty"\`` with `stallRecord{Rule string \`json:"rule"\`; Since string \`json:"since"\`}`, placed with the other optional slice 3 members.
2. Runtime shape (`deliveryStoreShape`, PP-4): optional object `{rule: enum not_begun|inactive|delivery_stalled|assignee_gone, since: time}`, `additionalProperties` false, as the shape helpers express it.
3. Frozen format-3 delivery shape in `internal/storage/migrate/frozen.go`: widen in place exactly like slice 3's members (copy how `last_defer` was added).
4. Store JSON schema `docs/design/slice-1-contracts/schemas/store/messaging-deliveries.schema.json`: the same optional member. D89 dated note; regenerate `freeze-rows.txt`.
5. Confirm a record without `stall` still validates (existing reopen tests in `internal/storage`).

### Subtask T011 – Stamp where each rule applies

Set `d.Stall = &stallRecord{Rule, Since}` and save the delivery, in the same transaction, at exactly these points, using the same time the alert carries:
- not_begun Apply, after its guards pass: `since = due.Deadline`;
- inactive Apply, when it fires (not when it re-arms): `since` = the deadline that fired;
- `StallHeldBy`: `delivery_stalled`, `since` = the stall time passed in;
- `NoteAssigneeGone`: `assignee_gone`, `since` = departure time;
- `StallOpenWork` (PP-6): `delivery_stalled`, `since` = the restore instant, for every delivery it stalls.
A later rule replaces an earlier one (not_begun → assignee_gone).

### Subtask T012 – Clear at the episode-reset points (PP-7)

Clear (`d.Stall = nil`) inside the code that already resets the episode, not as a separate call somewhere else:
- begin (a real transition; a replayed begin that returns the stored result must not clear);
- defer;
- related activity from the assignee (`onActivity`);
- assignee return (the path that increments `EpisodeSeq` and re-arms not_begun);
- restore from stalled (find the path that takes a delivery out of `stalled`: grep `"stalled"` transitions in messaging);
- obligation close (finish and cancel), so a closed obligation never shows a stall.

### Subtask T013 – Fill `obligation_view`

In `obligations.go`, `obligationView` adds, only when present:
- `cancellation` from the obligation's `CancelRequestedBy`/`CancelRequestedAt`/`CancelReason` (reason omitted when empty); shown for open and closed obligations;
- `last_defer: {at}` from the delivery's `LastDefer.At`;
- `stall: {rule, since}` from `d.Stall`, only while the obligation is `open` and the live condition holds (F-04): not_begun → pending and assignee current; inactive → leased; delivery_stalled → consumption `stalled`; assignee_gone → pending and assignee not current. "Assignee current" uses the same membership check messaging already uses (`liveSession`).
Reads stay nonconsuming: no writes, no change to cursors. Successor-lead visibility is unchanged.

### Subtask T014 – Owning vector `work-read-facts`

Create `docs/design/slice-1-contracts/vectors/work-read-facts.json` with one vector `work-read-facts` (follow `vectors/work-stall.json` and `vectors/work-defer.json` for setup, the inactivity policy and `wait`/`heartbeat_stop` harness steps). Steps, each naming its risk:
1. Assign two requests to the worker. Begin request A; the lead requests cooperative cancellation with a reason → `work read` (as the worker, and as the lead) shows `cancellation {requested_by, requested_at, reason}`.
2. Begin and defer request B → its view shows `last_defer {at}` and no stall.
3. Begin B again and let it go inactive past the threshold → `stall {rule: inactive, since}`; `since` equals `last_activity_at + threshold`.
4. Send related progress on B → the stall disappears (clear on activity, PP-7).
5. A successor lead (the original lead leaves, a new lead joins) reads and sees the same facts.
6. Two consecutive reads return identical bodies (nonconsuming).
Add one step (in this vector, not a new one) that makes the assignee leave and return with pending work and checks `assignee_gone` shows while away and is gone after the return (clear on return, PP-7). Index the file in `contract-tests.md` and add the ID to `frozen-vector-ids.txt`.

### Subtask T015 – Known limitation (PP-8)

`README.md` known limitations: one line — a delivery already stalled when this version is installed shows no `stall` in `work read` until its next begin, progress or return. Also remove or narrow the existing line saying work-read facts are not in this release (#182) to what is still missing after this WP (MCP; WP05 removes the rest).

## Test Strategy

Owning vector `work-read-facts`. Existing work, work-stall, work-defer, work-cancel and work-related vectors are the FR-001 ratchet; run them all.

## Risks & Mitigations

- **Missed clear shows a stale stall**: clear inside the reset points; the vector exercises progress and return.
- **Replayed begin hides inactivity**: only a real begin clears.
- **Older binaries**: a store holding `stall` is refused by an older binary with `record_corrupt` (slice 3 precedent; `install apply` snapshots first). Say so in the D89 note.

## Review Guidance

- Every stamp uses the alert's own time; no estimate from `updated_at` or `pending_since`.
- Every episode reset clears; replays do not.
- `handover_uncertain` is not produced as `stall`.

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
spec-kitty agent action implement WP03 --agent claude --mission slice-3-followup-01MAANAM
```
