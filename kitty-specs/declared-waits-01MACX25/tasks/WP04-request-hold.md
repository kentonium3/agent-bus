---
work_package_id: WP04
title: 'Request hold: inactive suspension, release and work.read (IC-04)'
dependencies:
- WP03
requirement_refs:
- FR-002
- FR-005
- FR-007
- FR-008
- FR-009
- FR-011
- NFR-001
- NFR-002
- NFR-003
- NFR-004
- NFR-007
- C-002
- SC-001
- FR-017
planning_base_branch: feat/waits
merge_target_branch: feat/waits
branch_strategy: Planning artifacts for this mission were generated on feat/waits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/waits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-declared-waits-01MACX25
base_commit: 139d1abd10edca25fe64333b47bfca77b0b67dbd
created_at: '2026-12-21T23:18:13.296742+00:00'
subtasks:
- T021
- T022
- T023
- T024
- T025
- T026
- T027
- T043
phase: Phase 4 - Request hold
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/inactive.go
create_intent:
- docs/design/slice-1-contracts/vectors/work-wait.json
execution_mode: code_change
model: ''
owned_files:
- internal/messaging/inactive.go
- internal/messaging/related.go
- internal/messaging/obligations.go
- internal/messaging/defer.go
- internal/messaging/reconcile.go
- docs/design/slice-1-contracts/schemas/http/work.read.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.read.response.schema.json
- docs/design/slice-1-contracts/vectors/work-wait.json
- docs/design/slice-1-contracts/schemas/http/message.send.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.send.response.schema.json
- docs/design/slice-1-contracts/vectors/commitment-progress.json
role: implementer
---
# Work Package Prompt: WP04 - Request hold: inactive suspension, release and work.read (IC-04)

## Do This First: Load Agent Profile

Use the `spk-charter-profile-load` skill (in Codex, `$spk-charter-profile-load`) to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log (`spec-kitty agent tasks status`). Address every item.]*

---

## Objectives & Success Criteria

Make a wait on a request suspend that delivery's `inactive` rule, and end the suspension correctly (R-06, folds 3, 4 and 7):

- **declare** deletes the delivery's inactive deadline (`Requests.Suspend`), and while any open wait holds the delivery, `armInactive` does not arm, so activity cannot re-arm it (FR-002, SC-001);
- **met** resumes the clock from the event (`Resume(d, event time)`); **clear** resumes it from now (`Resume(d, now)`) (FR-007);
- **expiry or failure** raises the `inactive` alert at once, in a **new** episode, to the holder and the lead (`Requests.Raise`) (FR-008, US1 scenario 3), so the `(rule, delivery, episode)` de-dup does not swallow it;
- the **last-hold rule** for deliveries: each wait goes terminal at once, but resume or raise happens only when no other open wait holds the delivery (fold 3);
- **release** by the holder (`work.defer`, reconciliation's return to pending) clears that delivery's open waits with no alert (`Waits.Released`, fold 4). Every hold-end callback first checks that the obligation is open and the delivery still leased; otherwise the wait is just cleared;
- `work.read` shows `waits`: every open wait on the delivery, as an array of `{id, awaited, deadline, renewals}`, `omitempty` (FR-011, fold 3).

Done when `work-wait` passes, the T043 steps pass, and part 1's and slice 3's work vectors (`work-stall`, `work-defer`, `work-related`, `work-read-facts`, `work-cancel`) stay green.

Requirement refs: FR-002, FR-005, FR-007, FR-008, FR-009, FR-011, FR-017, NFR-001, NFR-002, NFR-003, NFR-004, NFR-007, C-002, SC-001.

## Context

- **Ordering (C-008):** implementation starts only after PR #243 and mission A are on `main` and `feat/waits` has merged `main`. Re-check every `file:line` below; the survey was on `feat/commitments` at 20b91b0.
- Research R-06 and **folds 3, 4 and 7**; data model "Request hold-end (delivery)" and "Derived hold"; spec US1 scenarios 1-4, the edge cases "a request completed by its holder" and "overlapping waits".
- Code map at 20b91b0 (confirm before editing):
  - `internal/messaging/inactive.go`: `inactiveDeadline` (`:11`, from `LastActivityAt` plus `core.InactiveSeconds`), `armInactive` (`:24-33`), `deleteInactive` (`:35-39`), `applyInactive` (`:41-77`: re-checks `last_activity + window` and re-arms instead of alerting when it is not yet due; the reason `Raise` must not write a deadline key at now);
  - `internal/messaging/related.go:125-132` `onActivity` (bumps `EpisodeSeq`, clears `Stall`, then `armInactive`);
  - `internal/messaging/defer.go:59` and `internal/messaging/reconcile.go:79` (both call `d.enterPending`; `deliveries.go:77` is delivery creation and is not a release);
  - `internal/messaging/obligations.go:42-77` `readView` (the `work.read` facts);
  - `internal/messaging/stall.go` `markStalled`; `StallHook.Stalled` (`api.go:52`); manager's alert de-dup (`internal/manager/alerts.go:42`);
  - WP01's placeholders: messaging `Suspend`, `Resume`, `Raise` (in `internal/messaging/api.go`) and manager `Released` (in `waits.go`); WP01's `Held` and `OpenWaits`; WP02's `endWait`; WP03's `applyWaitExpired`, which already writes `expired` for request-subject waits.
  - `common.schema.json`: the `work.read` item lives in a `$defs` entry (the one that holds `last_defer`); the HTTP and CLI `work.read.response` schemas may only reference it.

## Branch Strategy

- **Planning base branch**: feat/waits
- **Merge target branch**: feat/waits
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.
- **Implementer effort**: Codex gpt-6.2-astra at xhigh (hold, ladder and concurrency code).

## Subtasks & Detailed Guidance

### Subtask T021 - Contracts first: `work.read` waits, D-W clause

**Steps.**
1. The `work.read` item `$def` in `common.schema.json` (find it by `last_defer`) gains `waits`: an array of `{id: wait_id, awaited: wait_awaited, deadline, renewals}`, `additionalProperties: false`, **not required** (absent when there are none). Edit `work.read.response` (HTTP and CLI) only if they inline the item rather than reference it.
2. D-W clause: "2026-12-2x, declared-waits WP04: request hold (inactive suspension), release clears waits, work.read waits". Add `work-wait` to `frozen-vector-ids.txt` and index the file in `contract-tests.md`. Regenerate pins.

### Subtask T022 - Messaging: fill `Suspend`, `Resume`, `Raise`; no arming while held

**Steps.**
1. Move WP01's three placeholders from `api.go` into `inactive.go` and fill them:
   - `Suspend(tx, delivery)`: `deleteInactive(tx, delivery)`;
   - `Resume(tx, delivery, from)`: delete any key, then put the deadline key at `from + core.InactiveSeconds(expiry)` for the delivery's project. It takes an explicit start because `armInactive` anchors on `LastActivityAt`: a clear re-arms from now, a met from the event time;
   - `Raise(tx, delivery)`: load the delivery and its obligation (return nil unless the obligation is `open` and the delivery `leased`); `d.EpisodeSeq++`; `d.markStalled(core.RuleInactive, now)`; save; `deliveryRef`; `deps.StallHook.Stalled(tx, ref, core.RuleInactive, now)`. It does **not** write a deadline key at now (R-06: `applyInactive` would re-arm instead of alerting). The fresh episode keeps the manager de-dup (`alerts.go:42`) from swallowing the alert when an `inactive` alert was raised earlier in the request.
2. `armInactive`: if `deps.Waits` is set and `Held(tx, d.ID)` is true, delete any key and return without arming. This covers `onActivity` (`related.go`), begin and progress: activity during a wait cannot re-arm it. Keep `onActivity`'s other effects (`LastActivityAt`, `EpisodeSeq`, `Stall = nil`).
3. `applyInactive`: if the delivery is held when an old key fires, delete the key and return (a key armed before the declare and not yet deleted must not alert).

### Subtask T023 - Manager: suspend on declare; the delivery branch of `endWait`

**Steps.**
1. `wait.declare` on a request subject (`waits.go`): after writing the record, call `deps.Requests.Suspend(tx, delivery)` in the same transaction. Replays return the saved result and do not suspend again.
2. `endWait`, request subject, after the state write:
   - **validity check first (fold 4):** `Requests.Leased(tx, delivery)` (declared in WP01; expiry, report and close have no caller session, so not `Holder`) (analysis fix, 2026-12-21) must still report this delivery as open and leased to the holder. For a session-declared wait, `Leased` returns the declarer's seat (or, when the wait recorded no seat, the declarer's role). For an operator-declared wait, it is enough that the delivery is still leased and open (tasks.md "Calls made"). If not, the wait is just recorded terminal: nothing else.
   - **last-hold rule (fold 3):** if `Held` still finds another open wait on the delivery, do nothing more;
   - otherwise: **met** -> `Resume(d, end.at)` (the report time); **cleared** -> `Resume(d, now)`; **expired** or **failed** -> `Raise(d)`.
3. This completes WP03's `applyWaitExpired` for request subjects without touching it, and gives WP02's `Closed` failure path (an obligation wait whose subject is a request) the same raise.
4. C-002: `Resume` and `Raise` only arm a deadline or record a stall and an alert. They never change consumption, claims or obligations.

### Subtask T024 - Release clears waits (fold 4) [P]

**Steps.**
1. `internal/messaging/defer.go` (after `d.enterPending(c.Now)`, `:59`) and `internal/messaging/reconcile.go` (after `d.enterPending(c.Tx.Now())`, `:79`): call `s.deps.Waits.Released(tx, d.ID)` in the same transaction (nil-safe).
2. Fill manager `Released(tx, delivery)`: every open wait whose `subject.delivery == delivery` -> `endWait(cleared, end{by: "rule"})`. Because the obligation is no longer leased, the validity check in `endWait` stops there: no resume and no alert.
3. Other paths that take a lease away (lease expiry or handover) are covered by the validity check rather than a hook (fold 4's "every callback first checks"). Do not add hooks elsewhere.

### Subtask T025 - `work.read` shows the open waits

**Steps.**
1. `readView` (`obligations.go:42`): when `deps.Waits` is set and the obligation is open, call `OpenWaits(tx, d.ID)`; when non-empty, set `view["waits"]` to the list in `declared_at`, `id` order. Reads write nothing.
2. The array form is deliberate (fold 3): several waits can hold one delivery.

### Subtask T026 - Owning vector `work-wait`

New `vectors/work-wait.json`, HTTP, `setup: "team"`, under `--logical-time`, with a short `stall_inactive_seconds` policy (copy the setup from `work-stall`). Steps, each naming its risk:
1. **Held across windows (SC-001, US1 scenario 1):** the worker begins request R1 and declares W1 (external `ci:run-1`, deadline +2 h). Advance 3 inactive windows, with a related `progress` send from the holder in the middle: 0 `inactive` alerts (activity cannot re-arm).
2. **work.read:** R1's item shows `waits: [{id: W1, awaited, deadline, renewals: 0}]`.
3. **Met restarts the clock (US1 scenario 2):** any member reports `ci:run-1` -> W1 `met`. No alert at once; exactly one `inactive` alert one window after the report if R1 stays silent.
4. **Expiry raises once (US1 scenario 3):** R2 goes inactive once (one alert, as today); the holder resumes activity and declares W2; at W2's deadline exactly one new `inactive` alert reaches the holder and the lead (a new episode, not de-duplicated away), within one sweep plus 1 s (NFR-007).
5. **Overlap (fold 3):** R3 is held by W3a and W3b. W3a expires -> no alert (W3b holds). W3b is cleared -> no immediate alert, and the clock runs from the clear: one alert one window later.
6. **Defer and re-begin (fold 4):** R4 with W4 open; the holder defers -> W4 `cleared`, no alert, `work.read` shows no `waits`. Re-begin: normal arming; W4's old deadline passing raises nothing.
7. **Holder completes (edge case):** R5 with W5 open; the holder finishes `completed` -> W5 `cleared`, no alert.
8. **Failure of an awaited request (FR-005):** R6's holder waits on obligation R7 (kind `obligation`); R7 is cancelled -> the wait `failed` and R6's `inactive` alert is raised once to the holder and the lead.

### Subtask T043 - Send receipt: `progress_recorded_for` (FR-017; Directive 6 review, docs/reviews/directive-6-2026-12-21.md (PR #255), finding 13)

**Purpose.** A tagged send must say which clock it restarted.

**Steps.**
1. Add optional `progress_recorded_for` to the `message.send` result data (HTTP and CLI response schemas), **omitted** when nothing was recorded, never null, so replayed pre-upgrade receipts still validate (fold-6 rule) (analysis fix, 2026-12-21):
   - `{"request": <m->}` when the send restarted the request's inactivity clock (`onActivity`: tagged progress from the assignee on begun work);
   - `{"commitment": <cm->}` when it counted as commitment progress (`Commitments.Tagged`);
   - omitted otherwise, including a tagged send that did not count and any program send.
2. Set it from the same branch that restarts the clock (`internal/messaging/related.go` and the commitment branch of `send`). Never decide it a second way. Messaging holds the request answer. For the commitment answer, `Commitments.Tagged` must return whether it counted, so extend that seam's return value; don't recompute.
3. While a wait holds the delivery, tagged progress records activity, but the clock stays suspended. It still reports `request`, since progress was recorded and `inactive` resumes from it when the hold ends.
4. Vectors: assert all three values. Use `commitment-progress` for the commitment answer, and the related-progress steps in `work-wait` or `work-read-facts` for the request answer and null.

**Edge cases.** A replayed send returns its saved value (omitted on a pre-upgrade receipt). Program sends never carry it.

### Subtask T027 - Size gate and validation

Estimates (plan): messaging +35-50 (0 headroom), manager +15-20. Raise only what grew. Run the full validation list, including the all-ci vector gate for slice-1 (a widened common def and a new vectors file), and confirm `work-stall`, `work-defer`, `work-related`, `work-read-facts` and `work-cancel` stay green.

## Sanctioned shared edits

Out of map; record each in the hand-in note:
- `internal/messaging/api.go` (WP01): remove the three placeholders moved to `inactive.go`.
- T043 (analysis fix C2, 2026-12-21): `internal/messaging/api.go` (WP01) for the `Commitments.Tagged` return value; `internal/manager/progress.go` (WP03) for returning whether the progress counted; `internal/messaging/messages.go` (WP06 owns it later) for the send result; the wake MCP mirrors if `message_send`'s output schema embeds the send result.
- `internal/manager/waits.go` (WP01): the suspend call in declare, the delivery branch of `endWait`, and the `Released` body.
- `internal/messaging/work.go` (WP02): only if `closeWork`'s existing `deleteInactive` must be ordered relative to `Waits.Closed`; record why.
- `docs/design/slice-1-contracts/{schemas/common.schema.json, freeze.md, contract-tests.md}`, `internal/contracttest/gates/testdata/{freeze-rows.txt, frozen-vector-ids.txt}`, `internal/buildgate/gates_test.go` (WP01): this WP's item member, clause, id and caps.

## Definition of Done

- `work-wait` passes; the existing work vectors stay green.
- No arming while held; resume and raise only at the last hold's end; release clears waits silently.
- Every hold-end callback checks the obligation is open and the delivery leased.
- `work.read.waits` is an array, omitted when empty.
- D-W clause, pins, vector id and index updated; caps raised by measured deltas.

## Risks & Mitigations

- **De-dup swallowing the expiry alert:** `Raise` bumps `EpisodeSeq` (R-06); step 4.
- **Re-arming through activity:** the `armInactive` guard; step 1.
- **A stale wait raising on someone else's lease:** the validity check and the release hook; step 6.
- **An old key firing after declare:** the `applyInactive` guard.

## Review Guidance

Addressed to the reviewer: the strongest available Claude model (Fable 5.2, else Opus 5.5). Codex implemented this WP, so the review is cross-vendor. Verify what is likely in normal use, data loss and security:
- **Directive 6:** no step leaves the agent to infer state, rebuild a rule from prose, or pick a next step the bus could return; refusals carry exact `next_step` commands (never on `ok`, which the envelope forbids; 2026-12-21); the skill text adds no rule the bus already enforces.
- While a delivery is held, no path arms `inactive`; when the last hold ends, exactly one of resume or raise happens.
- `Raise` never changes consumption, claims or obligations (C-002), and never writes a deadline key at now.
- `Released` is called in the same transaction as the defer or reconcile.
- `work.read` is read-only and shows only the delivery's own open waits; no other project's data is reachable.
- Lean rule: plausible or rare findings go to notes, not code, unless they could lose data or weaken security.

## Rules that apply to every work package in this mission

- **Ordering (C-008), checked before the first edit:** implementation starts only after PR #243 (commitments, part 1) and mission A are both on `main`, **and** `feat/waits` has merged `main`. If either is missing from `feat/waits`, stop and tell the orchestrator; do not start. Every `file:line` reference in this prompt was surveyed on `feat/commitments` at 20b91b0 (research.md header). Line numbers **will** have moved: re-locate each cited function by name in the then-current code before editing, and if a cited function no longer exists or behaves differently from what this prompt says, stop and report rather than guess.
- **Read first:** `kitty-specs/declared-waits-01MACX25/spec.md`, `plan.md` (Implementation Concern Map, Test budget, WP guidance, Post-plan review), `research.md` (the **"Post-plan review folds" 1-7 at the end override** any earlier decision they contradict: per-wait `spell_start`, summed renewal budget, last-hold rule for deliveries with `work.read.waits` as an array, release clears waits, `commitment_view.waits` `omitempty`, both seams declared in WP01; fold 5 is withdrawn by the #252 ruling below), `data-model.md`, `contracts/surfaces.md` and `quickstart.md`. Kent's 2026-12-20 rulings on agent-bus#114 stand over the background research (C-001). If code and a contract disagree, stop and report; do not silently pick one.
- **Terminology and caps (agent-bus#252; Kent's ruling relayed by the lead, 2026-12-21):** the wait caps (86400 s, 259200 s for an operator wait) and the renewal limit (1) are **admin** settings. They are **not** policy members: they are named Go constants in `internal/manager/waits.go`, commented as admin settings pending the agent-bus#252 admin config file, which this mission does not build. Add no policy member, CLI command or flag, MCP tool or skill text that sets them. FR-010 still holds: the caps are enforced with these code defaults. Post-plan fold 5 (`wait_renewals` as `*int`) no longer applies. Say "operator" only for waits on a human decision (`awaited.kind: operator`), the decision ref, extension past the limits, and pause/resume.
- **Directive 6, deterministic detection, AI interpretation (Kent, 2026-12-21, relayed by the lead; kg-automation FELIX-CONSTITUTION Directive 6):** the bus decides everything checkable mechanically, in Go: deadlines, caps, the renewal budget, exact ref matching, holds and the last-hold rule, expiry, release, eligibility, and the next step after a refusal. An agent calls a command and interprets the result. Every wait refusal carries the exact `next_step` command where one exists, for example the operator's `wait renew` after `renewal_limit`. A successful result carries none (the envelope requires `next_step` null on `ok`; withdrawn 2026-12-21); its `wait_view` holds the id and ref. Skill text never restates a rule the bus enforces. A one-line step needs no new machinery (plan, "Directive 6 split").
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed.
- **One lane, one chain.** WP01 -> WP02 -> WP03 -> WP04 -> WP05 -> WP06 run in order in a single lane; each builds on the previous one's merged code. Every WP touches the shared contract files, so none can run in parallel.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Sandbox and hand-in (Codex implements, 2026-12-21 to 2026-12-26):** you run sandboxed. Do **not** commit, stage, stash, rebase, push or run any Spec Kitty command (no safe-commit, mark-status or move-task); the orchestrator does all of those. Leave your changes in the lane worktree and end with a **hand-in note** that lists: every changed file (from `git status --porcelain`), each sanctioned or out-of-map edit with its reason, each seam's live entry point, every size-cap change with its measured delta, the validation commands you ran with their results, any evidence this prompt asks you to record, and any check the sandbox blocked (for example socket tests or `strace`), so the orchestrator runs it. The orchestrator writes the commit message from your note.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets and authority (NFR-003):** nothing you add may put a bearer, credential or credential id into a wait record, a view, a result, an alert or a log. Operator actions record the literal `"operator"` in `declared_by`, `end.by` and the record's `last_change.actor` (reuse part 1's `asOperator` helper in `internal/manager/commitments.go`). Every session op checks project membership, then authority, in that order. A stale project acknowledgement never refuses: success carries the D99 `acknowledgement_stale` warning (D97; lead ruling 2026-12-21), and every keyed op's `Replay` hook re-runs the same checks before returning the saved result. A wait, subject or awaited record of another project is `not_found`, never `forbidden`.
- **Waits never act on work (C-002), refs are opaque (C-003), no polling (C-004):** waits only hold, resume, record and alert. They never assign, reassign, cancel or transition an obligation, delivery, seat or session. `awaited.ref`, event refs, decision refs and reasons are stored as given (up to 512 bytes) and compared byte for byte for equality only: no prefix, case-folding, trimming or parsing. Nothing calls GitHub or any outside system; outside events arrive only through `event.report`.
- **One writer (P3):** manager alone writes `manager/waits`. Messaging reaches waits only through `messaging.Waits` (declared in WP01) and manager reaches deliveries only through `manager.Requests` (declared in WP01). The commitment record is still written only by part 1's writers; the hold is derived (R-01).
- **Contract discipline (P2, NFR-001) - contracts first:**
  - For each new or changed surface, write its schema, its refusal codes and its **owning black-box vector before the implementation**, and land them in the same change set as the code. Validator check 7 (`internal/contracttest/validate/coverage.go`) needs an owning vector step for every operation/result pair a response schema lists: list a code only if the op can return it, and drop it rather than add an artificial step.
  - The freeze row for this mission is written **D-W** in every prompt: the next free D-number in `docs/design/slice-1-contracts/freeze.md` at the moment `feat/waits` takes `main` (C-008). **D-W is D108**, allocated by the lead on 2026-12-21. The lead now allocates freeze numbers; D105-D107 and D109-D110 belong to other missions, so never take the "next free" number. If a second row is needed, ask the lead. When `feat/waits` merges `main`, keep D108 **at the end of the table**, even if a higher number is already there. If the freeze-row gate objects to the order, stop and tell the orchestrator (who tells the lead); never renumber (lead, 2026-12-21). WP01 creates the row under that number; every WP appends its schema and vector files and a dated clause ("2026-12-2x, declared-waits WPnn: ...") to it, then regenerates the pins with `go test ./internal/contracttest/gates -run '^TestFreezeRows' -update-freeze-rows`.
  - `internal/contracttest/gates/testdata/frozen-vector-ids.txt` is edited **by hand**: add each new vector ID (`frozen_ids_test.go` fails until it is listed). Index each new vectors file in `docs/design/slice-1-contracts/contract-tests.md` like the existing ones, with the risk sentence, the result codes and the requirement ids.
  - Edit JSON in place: no reserialization churn; unchanged lines stay byte-identical. Use only catalogued result codes (`docs/design/slice-1-contracts/catalogue.json`).
  - Before relying on a new vectors file, check the harness loads and runs it: `go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus` then `go run ./cmd/contract-test run --logical-time --cli "$W/agent-bus-cc" --only <id> docs/design/slice-1-contracts`. If it does not load, stop and report.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds per-component ceilings of non-test `.go` lines. If your change takes a component past its cap, raise that one cap **by exactly the measured delta**, with a one-line reason comment naming this WP (follow the existing `commitments WP05: measured +316 (+316 over prior cap) for ...` style), **in the same change set** as the growth. Lower nothing that did not shrink. The `contract` budget (`internal/contract`, `internal/core` and the embedded contracts package) is **exact**: set it to the measured value whenever you touch `internal/core` or a contract file it embeds. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`. Survey values at 20b91b0 (re-measure after the merge with `main`): contract 1390 exact, manager 1795/1795, messaging 3671/3671, api 2144/2144, cli 8035 cap, governance 1407 cap, roster 359 cap, status 1737 cap, storage 3424 cap. Manager, messaging and api have no headroom.
- **Lean posture (NFR-004):** one owning check per behaviour, at one layer. The owning checks are black-box vectors (plan, Test budget); Go tests only where no vector reaches (the agent-instruction parse minimum). This mission adds **no new top-level Go `Test` function**; extend existing tables. Every test or vector step names the risk it guards. A rare internal fault gets a clear catalogue refusal or one known-limitation line, unless it threatens data or security (C-006). No speculative machinery: no MCP tools for waits (R-08), no new alert rule (R-05), no `manager/episodes`, no program floors on caps, no CI watcher (plan, "Not in this mission").
- **Integration check:** every new function, interface and seam must be called from a live entry point: an op returned by `Ops()`, the sweeper's rule sources, a hook or setter wired in `internal/api/wire.go`, or a CLI row. Name the entry point for each new seam in your hand-in note. Code reachable only from tests is a review rejection. The one sanctioned exception is WP01's seam placeholders (WP01 T004), each filled by the WP it names.
- **Validation before handing in:**
  - `gofmt -l .` is empty;
  - `go build ./... && go vet ./...` and `go test -count=1 ./...` (socket tests run in this environment);
  - `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...`;
  - `go test -count=1 -tags contractclock ./...` for packages with clock-tagged tests you touched;
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and `docs/design/slice-4-contracts`, `docs/design/slice-4a-contracts`, `docs/design/slice-5-contracts` when you touched them);
  - **whenever a store shape, a frozen shape or a vector changes**, the all-ci vector gate, which mirrors CI (`.github/workflows/ci.yml`, the slice-1 vectorgate step near `:144`). `vectorgate` takes exactly one contracts directory, so run it once per directory:

    ```bash
    W=$(mktemp -d)
    go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus
    mkdir "$W/format2-src"
    git archive "$(sed -n 's/^  FORMAT2_PIN: //p' .github/workflows/ci.yml)" | tar -x -C "$W/format2-src"
    (cd "$W/format2-src" && go build -o "$W/agent-bus-format2" ./cmd/agent-bus)
    for dir in docs/design/slice-1-contracts docs/design/slice-4a-contracts docs/design/slice-5-contracts; do
      go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus-cc" \
        --secondary-bin "$W/agent-bus-format2" --select all-ci --require-zero-gaps "$dir" || break
    done
    ```

    Every run must report `product failures (0)` and `harness gaps (0)`. Remove `$W` afterwards. Bound every wait or poll you add to a script; stop any process you started by its PID.
- **Out-of-map edits:** stay inside `owned_files` plus the "Sanctioned shared edits" listed in this prompt. Anything else needs a one-line rationale in the hand-in note.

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

## Progress & Status

Progress and status live in the status event log (`status.events.jsonl`), never in this file. The orchestrator records them, commits your changes and runs every Spec Kitty command.

Implementation command (the orchestrator runs it):

```bash
spec-kitty agent action implement WP04 --mission declared-waits-01MACX25 --agent codex --profile implementer-ivan
```
