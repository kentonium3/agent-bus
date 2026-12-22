# Tasks: Declared waits

**Mission**: `declared-waits-01MACX25` | **Target**: `feat/waits` | **Spec**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

All six work packages form one dependency chain in a single lane (plan, "WP guidance"): **WP01 -> WP02 -> WP03 -> WP04 -> WP05 -> WP06**. No WP can run in parallel with another, because every WP touches the shared contract files: the size-gate file, the slice-1 `freeze.md` row D-W and its pins, `surfaces.md`, `contract-tests.md`, `common.schema.json`, `frozen-vector-ids.txt`, `frozen.go`, `wire.go`, the route and transport counts, the slice-5 status schemas and the `ci.yml` vector-count pins. Each shared file is owned by the first WP that edits it; in this mission, WP01 owns all of them. A later WP lists each shared file it edits under "Sanctioned shared edits", with the reason, and names the edit in its hand-in note. Each WP raises only the size caps it grows, by the measured delta, in the same change set as the growth. The `contract` budget is exact. Codex gpt-6.2-astra implements (high effort; xhigh for WP03 and WP04, the hold/ladder and concurrency code); the strongest available Claude model reviews (Fable 5.2, else Opus 5.5); the actual model and effort of each implementation and review are recorded in the review records. Codex runs sandboxed, so the orchestrator commits and runs every Spec Kitty command.

**Ordering (C-008):** implementation starts only after PR #243 (part 1) and mission A are on `main` and `feat/waits` has merged `main`. Every prompt cites `file:line` from `feat/commitments` at 20b91b0; the implementer re-locates each reference in the then-current code before editing. WP05 also locates mission A's restored capacity standing gate in `internal/messaging` before touching anything.

**Freeze row:** written as **D-W** throughout. **D-W is D108**, allocated by the lead on 2026-12-21; the lead allocates freeze numbers now. WP01 creates it, and each WP adds a dated clause.

**Gap (agent-bus#252):** the wait caps (86400 s, or 259200 s for a wait on the operator) and the renewal limit (1) are **not admin-configurable yet**. Kent ruled, as relayed by the lead on 2026-12-21, that admin settings belong in a future admin JSON config file, which #252 designs and this mission does not build. The caps are therefore named Go constants in `internal/manager/waits.go`, commented as admin settings pending #252. Nothing sets them: no policy member, governance shape, digest row, `*int` pointer (post-plan fold 5 is withdrawn), CLI flag, MCP tool or skill text. FR-010 still holds: the caps are enforced with these code defaults.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Contracts first: common defs, store and HTTP schemas, slice-5 family row, D-W created, pins | WP01 | |
| T002 | The manager/waits family and the cap constants | WP01 | |
| T003 | Both seams (manager.Requests, messaging.Waits) declared and wired | WP01 | |
| T004 | wait.declare and wait.list | WP01 | |
| T005 | Owning vector waits | WP01 | |
| T006 | Size gate and validation | WP01 | |
| T007 | Contracts first: renew, clear and report schemas, CLI schemas, rows, counts, renewal-limit code | WP02 | |
| T008 | wait.renew and wait.clear through one endWait | WP02 | |
| T009 | event.report with exact matching | WP02 | |
| T010 | Automatic meet and fail (keep, withdraw, request close) | WP02 | |
| T011 | CLI rows, shapes and help | WP02 | [P] |
| T012 | Owning vectors wait-end and wait-cli | WP02 | |
| T013 | Size gate and validation | WP02 | |
| T014 | Contracts first: commitment_view.waits, wait_expired name, D-W clause | WP03 | |
| T015 | The internal rule wait_expired | WP03 | |
| T016 | The derived hold in the ladder; SetAway with waits | WP03 | |
| T017 | Expiry of every wait at its deadline | WP03 | |
| T018 | Hold-end transitions for a commitment subject; the view | WP03 | |
| T019 | Owning vector commitment-wait | WP03 | |
| T020 | Size gate and validation | WP03 | |
| T041 | Commitment read next_stage and next_due_at (D6 finding 4) | WP03 | |
| T042 | Commitment alerts: recipient_role, command, cause, owner_unreachable; read actions (D6 finding 5) | WP03 | |
| T021 | Contracts first: work.read waits, D-W clause | WP04 | |
| T022 | Messaging Suspend, Resume, Raise; no arming while held | WP04 | |
| T023 | Manager suspend on declare; delivery branch of endWait | WP04 | |
| T024 | Release clears waits (defer, reconcile) | WP04 | [P] |
| T025 | work.read shows the open waits | WP04 | |
| T026 | Owning vector work-wait | WP04 | |
| T027 | Size gate and validation | WP04 | |
| T043 | Send receipt progress_recorded_for (D6 finding 13) | WP04 | |
| T028 | Survey: mission A's capacity gate, D97, steps 21-22 | WP05 | |
| T029 | Contracts first: amend D97, response schemas, D-W clause | WP05 | |
| T030 | Change capacity-proposal steps 21-22 first (positive control) | WP05 | |
| T031 | Remove the gate | WP05 | |
| T032 | Size gate and validation | WP05 | |
| T033 | Contracts first: roster candidate waits, D-W clause, ids | WP06 | |
| T034 | Roster waits and the owning vector roster-waits | WP06 | |
| T035 | Skill text and the parse minimum | WP06 | [P] |
| T036 | #244: consolidations, two coverage gaps, notes | WP06 | |
| T037 | Admin wording, docs and known limitations | WP06 | [P] |
| T038 | Compatibility: CI mirror, store reopen with receipt replay, commit count | WP06 | |
| T039 | Size gate and validation | WP06 | |
| T040 | Commitments follow D97 and D99 (lead ruling 2026-12-21, with #250) | WP06 | |

## WP01 - Wait record, declare, list, caps and both seams (IC-01)

**Prompt**: [tasks/WP01-record-declare-list-seams.md](tasks/WP01-record-declare-list-seams.md)
**Dependencies**: none
**Requirements**: FR-002, FR-003, FR-010, FR-011, NFR-001, NFR-003, NFR-004, NFR-006, C-002, C-003, C-008
**Priority**: P1 (everything else builds on it)

**Summary**:
- **Builds:**
  - the additive `manager/waits` family;
  - `wait.declare` on a commitment (by its owner, the lead or the operator) or on a request (by its holder or the operator), with deadlines bounded by the cap constants;
  - `wait.list`, with state and kind filters;
  - both seams, declared with their final method sets and wired (fold 7), with five named placeholders that WP02 and WP04 fill.
- **Creates:** D-W.
- **Independent test:** declare on each subject, check the refusals for the wrong caller, for another project and for a deadline over the cap, then list the waits.

**Included subtasks**:
T001 Contracts first: common defs, store and HTTP schemas, slice-5 family row, D-W created, pins (WP01)
T002 The manager/waits family and the cap constants (WP01)
T003 Both seams (manager.Requests, messaging.Waits) declared and wired (WP01)
T004 wait.declare and wait.list (WP01)
T005 Owning vector waits (WP01)
T006 Size gate and validation (WP01)

**Implementation sketch**: schemas and D-W -> record, family and constants -> seams and wiring -> declare and list -> vector -> caps.
**Risks**: authority drift on replay; seam churn later; zero headroom in manager and api; caps drifting back into policy.

## WP02 - Renew, clear, event report, automatic meet and fail, and the CLI (IC-02)

**Prompt**: [tasks/WP02-renew-clear-report-cli.md](tasks/WP02-renew-clear-report-cli.md)
**Dependencies**: Depends on WP01
**Requirements**: FR-004, FR-005, FR-006, FR-007, FR-010, NFR-001, NFR-003, NFR-004, C-002, C-003, C-004, SC-003, SC-004
**Priority**: P1

**Summary**:
- **Builds:**
  - `wait.renew`, with the summed renewal budget (fold 2) and operator extension;
  - `wait.clear`, where the operator's `decision_ref` meets an operator wait;
  - `event.report`, which matches refs exactly within the reporter's project;
  - automatic endings: keep, withdraw and request close meet, fail or clear waits in the same transaction;
  - one `endWait` helper, through which every end passes;
  - CLI rows for five commands.
- **Independent test:**
  - the renewal limit holds through replacement and parallel waits;
  - reports match refs exactly;
  - keep, withdraw and request close meet and fail waits automatically.

**Included subtasks**:
T007 Contracts first: renew, clear and report schemas, CLI schemas, rows, counts, renewal-limit code (WP02)
T008 wait.renew and wait.clear through one endWait (WP02)
T009 event.report with exact matching (WP02)
T010 Automatic meet and fail (keep, withdraw, request close) (WP02)
T011 CLI rows, shapes and help (WP02)
T012 Owning vectors wait-end and wait-cli (WP02)
T013 Size gate and validation (WP02)

**Parallel opportunities**: T011 touches only `internal/cli` once T007 lands.
**Implementation sketch**: code ruling and schemas -> endWait, renew and clear -> report -> keep, withdraw and close hooks -> CLI -> vectors -> caps.
**Risks**:
- `limit_reached` is not a catalogued code; ruled: `forbidden` with `reason: renewal_limit`.
- Budget bypass.
- CLI `+DURATION` under the contract clock.

## WP03 - Commitment hold: derived hold, resume and expiry (IC-03)

**Prompt**: [tasks/WP03-commitment-hold.md](tasks/WP03-commitment-hold.md)
**Dependencies**: Depends on WP02
**Requirements**: FR-003, FR-005, FR-007, FR-008, FR-009, FR-011, FR-015, FR-016, NFR-001, NFR-002, NFR-004, NFR-007, NFR-008, C-002, SC-002, SC-005
**Priority**: P1

**Summary**:
- **Builds:**
  - the derived hold: the ladder treats a commitment as held while it is paused or any open wait names it, with the away limit counted from the spell start (fold 1);
  - the internal rule `wait_expired`, which expires every wait exactly once;
  - the hold-end table, applied only when the last hold ends: met is progress, clear re-bases, and expiry or failure enters quiet now or keeps the stage;
  - an operator resume that no longer resets a ladder held by a wait;
  - `commitment_view.waits`.
- **Independent test:** a held commitment enters no stage across three windows, then quiet fires once at expiry.

**Included subtasks**:
T014 Contracts first: commitment_view.waits, wait_expired name, D-W clause (WP03)
T015 The internal rule wait_expired (WP03)
T016 The derived hold in the ladder; SetAway with waits (WP03)
T017 Expiry of every wait at its deadline (WP03)
T018 Hold-end transitions for a commitment subject; the view (WP03)
T019 Owning vector commitment-wait (WP03)
T020 Size gate and validation (WP03)
T041 Commitment read next_stage and next_due_at, FR-015 (WP03)
T042 Commitment alert recipient_role, command, cause, owner_unreachable; read actions, FR-016 (WP03)

**Implementation sketch**: view and enums -> rule constant and order -> holdOf and nextStage -> expiry Due/Apply -> endWait commitment branch and enterStage -> vector -> caps.
**Risks**:
- A sweep loop.
- `SetAway(nil)` resetting a held ladder.
- Duplicate alerts after a restart.
- Unresponsive falling due at the instant a hold ends.

## WP04 - Request hold: inactive suspension, release and work.read (IC-04)

**Prompt**: [tasks/WP04-request-hold.md](tasks/WP04-request-hold.md)
**Dependencies**: Depends on WP03
**Requirements**: FR-002, FR-005, FR-007, FR-008, FR-009, FR-011, FR-017, NFR-001, NFR-002, NFR-003, NFR-004, NFR-007, C-002, SC-001
**Priority**: P1 (the 2026-12-02 CI case and the 2026-12-21 gate-run episodes)

**Summary**:
- **Builds:**
  - declaring a wait on a request deletes its `inactive` deadline, and nothing re-arms it while the delivery is held;
  - when the last hold ends, met resumes the clock from the event, clear resumes it from now, and expiry or failure raises the `inactive` alert at once, in a new episode;
  - a holder's release (defer, reconcile) clears its waits silently (fold 4);
  - `work.read.waits`, an array (fold 3).
- **Independent test:** no `inactive` alert across three windows while the request is held, and exactly one at expiry.

**Included subtasks**:
T021 Contracts first: work.read waits, D-W clause (WP04)
T022 Messaging Suspend, Resume, Raise; no arming while held (WP04)
T023 Manager suspend on declare; delivery branch of endWait (WP04)
T024 Release clears waits (defer, reconcile) (WP04)
T025 work.read shows the open waits (WP04)
T026 Owning vector work-wait (WP04)
T027 Size gate and validation (WP04)
T043 Send receipt progress_recorded_for, FR-017 (WP04)

**Parallel opportunities**: T024 touches only `defer.go` and `reconcile.go`.
**Implementation sketch**: schema -> messaging fills and guards -> manager calls and the last-hold rule -> release hook -> work.read -> vector -> caps.
**Risks**:
- The de-dup swallowing the expiry alert.
- Activity re-arming the deadline during a wait.
- A stale wait raising on another holder's lease.

## WP05 - Capacity follows D97 (#250) (IC-05)

**Prompt**: [tasks/WP05-capacity-d97.md](tasks/WP05-capacity-d97.md)
**Dependencies**: Depends on WP04, and on mission A being on `main` (C-008)
**Requirements**: FR-001, FR-012, NFR-001, NFR-003, NFR-004, C-008, SC-006
**Priority**: P2

**Summary**:
- **Builds:** `capacity.request`, its replay and `capacity.read` return `ok` with `acknowledgement_stale` to a member with a stale acknowledgement, instead of `acknowledgement_required`.
- **Removes:** mission A's restored standing gate.
- **Amends:** D97, with a dated clause.
- **Independent test:** `capacity-proposal` steps 21-22 fail before the change and pass after it.

**Included subtasks**:
T028 Survey: mission A's capacity gate, D97, steps 21-22 (WP05)
T029 Contracts first: amend D97, response schemas, D-W clause (WP05)
T030 Change capacity-proposal steps 21-22 first (positive control) (WP05)
T031 Remove the gate (WP05)
T032 Size gate and validation (WP05)

**Implementation sketch**: survey, and stop on any surprise -> D97 clause and schemas -> vector red -> gate removed -> vector green -> measurement.
**Risks**: mission A moved the gate; the membership check is removed by mistake.

## WP06 - Roster waits, skill text, #244 cleanup, admin wording and compatibility (IC-06)

**Prompt**: [tasks/WP06-roster-skill-cleanup-compat.md](tasks/WP06-roster-skill-cleanup-compat.md)
**Dependencies**: Depends on WP05
**Requirements**: FR-001, FR-011, FR-012, FR-013, FR-014, NFR-001, NFR-004, NFR-005, NFR-006, NFR-008, C-001, C-004, C-005, C-006, C-007, SC-006
**Priority**: P2

**Summary**:
- **Roster:** each candidate shows its open waits, as a fact.
- **Skill text:** how to use waits, plus the long-gate-run lesson: before a long sub-agent gate run, declare an external wait whose ref names the run, then report it or clear it afterwards.
- **#244:** the consolidations in files this mission touches and the two likely coverage gaps; the rest are recorded as notes for "Closes #244".
- **Wording:** mission 1's "operator" wording for thresholds becomes "admin".
- **README:** the known limitations.
- **Commitments follow D97** (lead ruling 2026-12-21): stale acknowledgement is advisory for create, keep and withdraw; reads get `acknowledgement_stale`. New wait ops follow D97 from WP01.
- **Compatibility evidence:**
  - the full CI mirror;
  - the NFR-006 store reopen, with one retained commitment receipt replayed;
  - the NFR-008 strace commit-count comparison, within 1% of `main`.

**Included subtasks**:
T033 Contracts first: roster candidate waits, D-W clause, ids (WP06)
T034 Roster waits and the owning vector roster-waits (WP06)
T035 Skill text and the parse minimum (WP06)
T036 #244: consolidations, two coverage gaps, notes (WP06)
T037 Admin wording, docs and known limitations (WP06)
T038 Compatibility: CI mirror, store reopen with receipt replay, commit count (WP06)
T039 Size gate and validation (WP06)
T040 Commitments follow D97 and D99: stale acknowledgement advisory for create, keep, withdraw and read (WP06)

**Parallel opportunities**: T035 and T037 are text, independent of T034 and T036.
**Implementation sketch**: schema -> roster -> skill -> #244 -> docs -> compatibility evidence -> caps.
**Risks**:
- Roster body drift.
- A consolidation changing behaviour.
- Evidence claimed without the commands that produced it.
- strace noise from the compiler.

## Requirement coverage

| Requirement | WP(s) | Owning check |
|---|---|---|
| FR-001 Existing contract preserved | WP05, WP06 (every WP runs the ratchet) | all existing slice-1, 4, 4a, 5, 6 suites |
| FR-002 Declare on a request | WP01 (record), WP04 (suspension) | `waits`, `work-wait` |
| FR-003 Declare on a commitment | WP01 (record), WP03 (hold) | `waits`, `commitment-wait` |
| FR-004 Report an external event | WP02 | `wait-end` |
| FR-005 Automatic meet and fail | WP02 (state), WP03 and WP04 (told once) | `wait-end`, `commitment-wait`, `work-wait` |
| FR-006 Operator decision | WP02 | `wait-end` |
| FR-007 Clear | WP02 (state), WP03 and WP04 (resume) | `wait-end`, `commitment-wait`, `work-wait` |
| FR-008 Expiry enters at quiet | WP03, WP04 | `commitment-wait`, `work-wait` |
| FR-009 Suspend, don't close | WP03, WP04 | `commitment-wait`, `work-wait` |
| FR-010 Bounded deadlines and renewals | WP01 (cap constants), WP02 (renewals) | `waits`, `wait-end` |
| FR-011 Read waits | WP01 (list), WP03 (commitment view), WP04 (work.read), WP06 (roster) | `waits`, `commitment-wait`, `work-wait`, `roster-waits` |
| FR-012 Capacity and commitments follow D97 | WP05 (capacity), WP06 T040 (commitments) | `capacity-proposal` steps 21-22; `commitments` and `commitment-end` stale steps |
| FR-013 Skill text | WP06 | `TestAgentInstructionCommandsParse` |
| FR-014 Commitments cleanup | WP06 | existing commitments vectors; the #244 coverage steps |
| FR-015 Commitment read shows what comes next | WP03 (T041) | `commitment-wait` / `commitment-quiet` read steps |
| FR-016 Alerts say who, why and what to run | WP03 (T042) | `commitment-ladder`, `commitment-end` |
| FR-017 Progress says which clock | WP04 (T043) | `commitment-progress`, `work-wait` |
| NFR-001 Contracts first | every WP | schema and vector before the code; D-W clauses |
| NFR-002 Exactly once | WP03, WP04 | `commitment-wait` restart step, `work-wait` |
| NFR-003 Scoped authority | WP01, WP02, WP04, WP05 | must-cover cases 1-5 in `waits` and `wait-end` |
| NFR-004 Lean posture | every WP | cap raises equal to measured deltas; one owning check per behaviour |
| NFR-005 Cross-platform CI | WP06 | PR checks (lead) |
| NFR-006 Store compatibility | WP01 (additive family), WP06 | reopen rehearsal with a receipt replay |
| NFR-007 Timing | WP03, WP04 | expiry within one sweep plus 1 s in the vectors |
| NFR-008 No added write cost | WP03 (read-only Due), WP06 | strace comparison |
| C-001 to C-008 | all; review | as noted in each prompt |
| SC-001 | WP04 | `work-wait` |
| SC-002 | WP03 | `commitment-wait` |
| SC-003 | WP02 | `wait-end` |
| SC-004 | WP02 | `wait-end` |
| SC-005 | WP03 | `commitment-wait` restart step |
| SC-006 | WP05, WP06 | changed capacity steps; full suites and PR CI |

## Shared-file ownership (first editor owns; later WPs edit as sanctioned shared edits)

| File | Owner | Later editors |
|---|---|---|
| `internal/buildgate/gates_test.go`; slice-1 `freeze.md`, `surfaces.md`, `contract-tests.md`, `schemas/common.schema.json`; `freeze-rows.txt`, `frozen-vector-ids.txt`; `internal/storage/migrate/frozen.go`; `internal/api/wire.go`, `internal/api/routes_test.go`, `internal/api/logops_test.go`; `internal/contracttest/validate/validate_test.go`; `.github/workflows/ci.yml` (vector-count pins only); slice-5 `controller.status.response` (HTTP, CLI) and `log-line` schemas | WP01 | WP02-WP06 as needed |
| `internal/manager/waits.go`, `internal/manager/api.go`, `internal/messaging/api.go` | WP01 | WP02, WP03, WP04, WP06 |
| `internal/manager/lifecycle.go`, `internal/messaging/work.go`, `internal/cli/shapes.go` | WP02 | WP03 (`SetAway`), WP04 (only if needed), WP06 (#244) |
| `internal/manager/ladder.go`, `internal/manager/commitments.go` | WP03 | WP06 (#244) |
| `kitty-specs/commitments-01MAB60T/spec.md` (one word in FR-011) | none (no WP owns a `kitty-specs/` path) | WP06, named out-of-map edit |

## Calls made in this breakdown (confirm or overrule)

The plan and research did not settle these points. Each is stated in its owning prompt, so the implementer stops if the orchestrator overrules it.

1. **Seam signatures beyond fold 7's list (WP01):**
   - `Requests.Holder` takes the declaring `session`, because a request can have several assignees and the bus needs the caller's delivery.
   - `Waits.Held` also returns an error, since fold 7 calls both interfaces error-returning.
   - `Waits.Closed` takes the `delivery`, so a close clears only that delivery's subject waits.
   - A fourth method, `Waits.OpenWaits`, feeds `work.read.waits`. Its type is `core.WaitSummary`.
2. **Placeholders (WP01):** `Suspend`, `Resume`, `Raise`, `Closed` and `Released` are nil-returning placeholders with no caller until WP02 or WP04. This is the one sanctioned exception to the integration check. It exists because Go needs every method for the wire assertions.
3. **`limit_reached` is not a catalogued code** at 20b91b0, although surfaces names it. Ruled 2026-12-21 by the orchestrator: `forbidden` with `reason: renewal_limit`; no new code.
4. **The declarer test uses `declared_by.seat` only.** A wait declared by an unseated session has no declarer match, so a role alone never authorizes: same-role workers cannot clear each other's waits. The owner, holder, lead and operator tests still apply.
5. **The operator's `wait.list` without `project`** lists open waits across every project (the operator's queue, US4).
6. **An operator declare on a request with several leased obligations** is `state_conflict` (lean note).
7. **Obligation waits on a request with several assignees:** the first obligation close decides (lean note).
8. **Operator-declared request waits** pass the hold-end validity check when the delivery is still open and leased, since there is no declarer seat to compare.
9. **Met counts as progress even while another hold remains.** Only clear, expiry and failure wait for the last hold. This is my reading of the last-hold rule, which lists resume, raise and quiet entry.
10. **Caps that shrink are not lowered** in WP05 and WP06. The shrink is recorded for the lean audit.
11. **The #244 shared exactly-one validator** goes in a new `internal/contract/exactlyone.go`, the one package both manager and messaging import. #244's merge of the quiet and abandoned lead publication stays a note, because R-09 did not fold it.
12. **`wait_expired` appears in the slice-5 change-name enums and the logger registry,** because `Apply` writes under `asRule`. It is still not an alert rule (R-05).
13. **The mission-1 FR-011 edit** is a named out-of-map edit in WP06, because no WP may own a `kitty-specs/` path.
