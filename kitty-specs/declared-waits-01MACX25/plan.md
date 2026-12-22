# Implementation Plan: Declared waits

**Branch**: `kitty/mission-declared-waits-01MACX25`, target `feat/waits` | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/declared-waits-01MACX25/spec.md`

## Summary

A wait is a new manager-owned record (`manager/waits`). It holds one subject (a commitment, or one request held by its assignee) until one awaited event happens, it is cleared, or its deadline passes.
- **On a commitment,** the hold is **derived**: the ladder treats the commitment as held while its operator `pause` is set or any open wait names it. The commitment record does not change.
- **On a request,** the hold suspends that delivery's `inactive` rule through a seam that messaging calls.
- **Expiry and failure** re-enter the existing alerts: the commitment's quiet stage, or the request's `inactive` alert in a new episode. No alert rule is added.
- **Events:** a member reports an external event with `event.report`, which meets only open waits in the reporter's project whose ref is exactly equal. Commitment `keep`/`withdraw` and request completion meet or fail waits on them in the same transaction.
- **Renewals** are bounded and counted across replacement waits. Past the limits only the operator extends.
- **Also in this mission:** #250 (capacity follows D97), the #244 cleanup under the lean rule, and skill text that includes the long-gate-run lesson.

Implementation starts after PR #243 (part 1) and mission A are on `main` (spec C-008). This plan is written against `feat/commitments` at 20b91b0.

## Planning alignment

Lead answers on 2026-12-21. Each is a resolved Decision Moment in `decisions/`.
- **Specify:**
  - waits on commitments and on requests (Q1);
  - #250 option 2 (Q2);
  - long gate runs use the external kind, with skill text only (Q3);
  - #244 under the lean rule (Q4).
- **Plan, `commitment_hold`:** (A) derived hold. Alignment points 1–8 were accepted as written (research R-01 to R-08), plus one addition: `event.report` matches its ref **exactly**, never by prefix or partial match (C-003, research R-04).

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`), standard library only.

**Primary Dependencies**: none new. Touched packages:
- `internal/manager`: most of the work;
- `messaging`: the inactive suspension and completion seams, `work.read`, and capacity;
- `governance`: the cap members;
- `core`: one internal rule constant and the cap fields;
- `roster`, `cli`, `api` (wiring and routes), `status` (the family table), `storage/migrate` (frozen format-3 shapes);
- the `contracttest` gates, `buildgate`, and the `install` skill text.

**Storage**: the embedded bus store at format 3.
- One new additive family, `manager/waits`, keyed `{project, id}`, with ids `wt-<ulid>`.
- Widened in place: `governance/policies` (`expiry` gains three optional members).
- No migration step. The part 1 downgrade note applies unchanged: recovery is a pre-candidate snapshot (D85).

**Testing**:
- **Owning checks:** black-box contract vectors against the built binary, one per behaviour. Timed vectors run on the contract clock (`--logical-time`).
- **Go tests** only where no vector reaches: the governance digest table rows, and the agent-instruction parse minimum.
- **Gate:** `go test ./...` locally (lead ruling). The PR's Linux, macOS and Windows checks are the gate (NFR-005).

**Target Platform**: Linux, macOS and Windows.

**Project Type**: a single Go module (`cmd/`, `internal/`, `docs/design/`).

**Performance Goals**:
- Expiry is applied within one sweep (250 ms) plus 1 s of its deadline (NFR-007).
- A sweep with nothing due writes nothing (NFR-008). That is already true: `Sweep` returns after a read-only `View`, and must stay true.
- `Due` additionally scans open waits. That is fine at tens to hundreds of waits.

**Constraints**:
- C-002: waits never act on work. C-003: refs are opaque and matched by exact equality. C-004: no polling and no host helper.
- Every write is keyed, and replay re-checks authority.
- Size caps rise only by measured deltas.
- Two review rounds per checkpoint.

**Scale/Scope**: about 650–850 production Go lines across six work packages, plus schemas, vectors, freeze pins and skill text. Project experience: pre-review estimates run 2–4× low.

## Charter Check

*GATE: passed before research; re-checked after design (2026-12-21).*

| Principle | Status |
|---|---|
| P1 Deterministic core | Holding, expiry, matching, renewal counting and resume are mechanical and run in the controller. Agents keep judgment: whether to wait, on what, until when, and whether an event happened. Agent-facing steps are listed below. |
| P2 Contracts first | Each WP lands its schemas, its clause on the mission's freeze row and its owning vector, with its code and before approval. |
| P3 One writer | Manager alone writes `manager/waits`. Messaging asks manager through a seam (wired in `api/wire.go`) whether a delivery is held, and tells manager when a request closes. It never writes waits. The commitment record is still written only by manager's existing writers. The derived hold adds no writer (R-01). |
| P4 Explicit state machines | Wait `state`: open → met, cleared, expired or failed, all terminal. Enforced in manager (data-model diagram). |
| P5 Idempotent | All five writes are keyed, and replays re-check authority. Expiry writes `state=expired` in the transaction that applies it, so the sweep never repeats it (NFR-002). |
| P6 Honest results | Refusals use catalogue codes. A renewal past the limit says the operator can extend. A report that matches nothing returns `met: []`, not an error. |
| P7 Nothing hidden | `wait.list` shows every open wait. Commitment and request reads show their waits, and the roster shows each member's. |
| P8 Deep modules | Five ops in one component. No new alert rule, no MCP tool. |
| P10 Seams named | `messaging.Waits` is the only new seam: held(delivery), plus closed(request, outcome). |
| P11 Least privilege | Only the operator bearer may extend past the limits or meet an operator wait. Cross-project ids are `not_found`. |
| P15 Fix forward | Additive family, optional members. |
| Review rule | Claude implements; Codex (gpt-6.1-sol) reviews every WP, the plan and the merged diff (C-007). *Superseded 2026-12-21 until 2026-12-26: Codex gpt-6.2-astra implements, Fable 5.2 (else Opus 5.5) reviews each WP; post-plan and post-merge reviews stay on Codex.* |
| Lean rule | One owning vector per behaviour. Rare cases are notes (research "Calls recorded"). |
| Boundary | No mission state. Refs are opaque. |

**Agent-facing steps (P1)**

| Step | Who | Class | Est. tokens per use |
|---|---|---|---|
| `wait declare` | holder, owner or lead | judgment (what, until when) | ~250 in, ~350 out |
| `event report --ref` | any member | mechanical once the event is seen | ~120 |
| `wait renew` / `wait clear` | declarer, owner or holder, lead | judgment | ~150 |
| `wait list` | anyone | mechanical | ~300–1,200 out |
| Declare before a long gate run | the agent launching a sub-agent | mechanical, taught by the skill | ~250 |

No violations, so Complexity Tracking is empty.

## Project Structure

### Documentation (this mission)

```
kitty-specs/declared-waits-01MACX25/
├── spec.md  plan.md  research.md  data-model.md  quickstart.md
├── contracts/surfaces.md
├── checklists/  decisions/
└── tasks.md, tasks/  (from /spec-kitty.tasks)
```

### Source Code (repository root)

```
internal/manager/      waits.go (new: record, ops, matching), ladder.go (derived hold, resume, expiry),
                       lifecycle.go (keep/withdraw meet or fail waits), api.go (Ops, seams), commitments.go (view)
internal/messaging/    api.go (Waits seam), inactive.go (suspend, raise at expiry), related.go (no re-arm while held),
                       work.go (close hook), obligations.go (work.read wait field), capacity gate (FR-012)
internal/governance/   shapes.go (expiry cap members)
internal/core/         due.go (rule constant), types.go (Expiry cap fields)
internal/roster/       api.go, roster.go (waits per candidate)
internal/cli/          commands.go, help.go, shapes.go (wait and event commands)
internal/api/          wire.go, routes_test.go
internal/status/       controller.go (family table)
internal/install/skills/agent-bus/shared.md
docs/design/slice-1-contracts/  schemas (http, cli, store, common), surfaces.md, freeze.md (new D-row), vectors/
```

**Structure Decision**: same layout as part 1. All new behaviour is in `manager`, with narrow seams into `messaging`.

## Complexity Tracking

None.

## Implementation Concern Map

### IC-01 — Wait record, declare, list and caps

- **Purpose**: the `manager/waits` family, `wait.declare` and `wait.list`, and the three cap members.
- **Requirements**: FR-002 and FR-003 (declare), FR-010 (caps, first renewal count), FR-011 (`wait.list`), NFR-003, NFR-006.
- **Surfaces**:
  - `manager/waits` store schema and keylayout;
  - `wait.declare` and `wait.list` HTTP and CLI schemas;
  - ~~`core.Expiry` gains the three caps~~ superseded 2026-12-21 (Kent's ruling on agent-bus#252, relayed by the lead 2026-12-21): the caps are named constants in `internal/manager/waits.go`; no policy, governance shape, digest or `frozen.go` expiry change, and no surface sets them (gap until #252);
  - the controller status family table;
  - the slice-5 family-count rows.
- **Owning checks**:
  - vector `waits` (`vectors/waits.json`):
    - declare on a commitment by its owner, by the lead and by the operator;
    - declare on a request by its holder;
    - refused for a non-holder (`forbidden`), for a cross-project subject (`not_found`), for a deadline over the cap (`request_invalid` with `deadline_too_far`), and for a subject that is not active;
    - list, with the operator filter;
  - governance digest table rows: omitted members leave the digest unchanged.
- **Depends on**: none.
- **Risks**: the renewal count must be inherited at declare, so a replacement wait carries the earlier count. Covered in IC-02.

### IC-02 — Renew, clear, event report, automatic meet and fail

- **Purpose**: `wait.renew`, `wait.clear` (operator `decision_ref` marks the wait met), and `event.report`, matched exactly within the reporter's project. Also `keep`/`withdraw` and request completion meeting or failing waits in the same transaction, and the CLI commands.
- **Requirements**: FR-004, FR-005, FR-006, FR-007, FR-010 (renewal limit, inheritance, operator extension), NFR-003.
- **Surfaces**:
  - `wait.renew`, `wait.clear` and `event.report` HTTP and CLI schemas;
  - `lifecycle.go` `end()`;
  - the messaging close hook (`work.go` `closeWork`) through the seam.
- **Owning checks**:
  - vector `wait-end`:
    - renew once; second renewal refused for the declarer (`limit_reached`, next command names the operator); a replacement wait inherits the count; operator extension accepted;
    - clear by each permitted role; operator `decision_ref` marks met;
    - `event.report` meets the exact ref, does not meet a prefix ref or another project's wait, and is a no-op on repeat;
    - keep meets; withdraw fails; request completed meets; request cancelled fails;
  - vector `wait-cli`: the CLI forms.
- **Depends on**: IC-01.
- **Risks**: a close hook that does not run in the same transaction. The data-model invariant and the vector cover it.

### IC-03 — Commitment hold: derived hold, resume and expiry

- **Purpose**: the ladder treats a commitment as held while `pause` is set or an open wait names it.
- **Behaviour**:
  - **Held:** no stage is due, except abandonment at the away limit. The spell starts at the earliest of `pause.since` and the open waits' `declared_at` (R-03).
  - **Hold ends** by clear, expiry or failure:
    - a stage of quiet or unresponsive is kept, with `entered_at` re-based to the resume (R-02);
    - from no stage, expiry or failure enters quiet now, with the existing quiet alerts;
    - a clear restarts the window.
  - **Met** is progress and closes the episode.
- **Wiring**: one internal sweep rule, `wait_expired`, in `core/due.go`. It is not an alert rule (R-05). The commitment view gains `waits`, a list of open wait ids.
- **Requirements**: FR-003, FR-008, FR-009, FR-011 (commitment view), NFR-002, NFR-007, NFR-008.
- **Owning checks**: vector `commitment-wait`:
  - held across 3 windows, with no stage;
  - expiry enters quiet with one owner prompt and one lead alert;
  - a wait declared at quiet, then cleared, resumes quiet with the re-based due time;
  - a wait and an operator pause together: operator resume leaves the wait's hold, and vice versa;
  - the away limit with waits reaches abandonment;
  - a restart in the middle of the spell repeats 0 alerts.
- **Depends on**: IC-02.
- **Risks**:
  - Mission 1's `SetAway(nil)` resets the ladder. Operator resume must therefore keep the stage while a wait still holds; this is covered by the coexist step.
  - A sweep loop if an expiry `Apply` does not write `state=expired`.

- **Added 2026-12-21 (Directive 6 review, findings 4 and 5):** FR-015 (`next_stage`, `next_due_at` on the commitment view) and FR-016 (alert `recipient_role`, `command`, `cause`, `owner_unreachable`; read `actions`), in WP03 T041 and T042.

### IC-04 — Request hold: inactive suspension

- **Purpose**: a `messaging.Waits` seam.
- **Behaviour**:
  - declare deletes the delivery's inactive deadline;
  - `armInactive` skips while the delivery is held, so activity cannot re-arm it;
  - clear re-arms from now;
  - expiry or failure bumps `EpisodeSeq` and raises the `inactive` stall and alert directly (R-06);
  - met restarts the clock from the event.
- **Also**: `work.read` shows the open waits on a request (an array). The last-hold rule applies, and a holder's release (defer, reconciliation) clears its waits (post-plan folds 3 and 4).
- **Requirements**: FR-002, FR-008, FR-011 (`work.read`), NFR-002.
- **Owning checks**: vector `work-wait`:
  - no `inactive` alert across 3 windows while held, including with activity during the wait;
  - exactly one at expiry, even when an `inactive` alert was raised earlier in the same request;
  - met by `event.report` restarts the clock;
  - a holder completing the request clears its wait with no alert.
- **Depends on**: IC-02.
- **Risks**: an `inactive` alert de-dup on `(rule, delivery, episode)`. A new episode at expiry handles it.

- **Added 2026-12-21 (Directive 6 review, finding 13):** FR-017 (`progress_recorded_for` on the send receipt), in WP04 T043.

### IC-05 — Capacity follows D97 (#250)

- **Purpose**: remove the restored standing gate, so `capacity.request`, its replay and `capacity.read` succeed with `acknowledgement_stale`. Amend the D97 row; update `capacity-proposal` steps 21–22.
- **Requirements**: FR-012, SC-006.
- **Owning checks**: the changed `capacity-proposal` steps. They fail before the change and pass after it.
- **Depends on**: mission A on `main` (the gate exists only there; C-008).
- **Risks**: the gate's exact location is known only after mission A lands. Re-survey at the start of the WP.

### IC-06 — Roster, skill text, #244 cleanup, compatibility

- **Purpose**:
  - the roster candidate gains `waits` (`omitempty`);
  - the skill text covers waits and the long-gate-run lesson;
  - docs wording (Kent, 2026-12-21, agent-bus#252): mission 1's text that ties thresholds and policy to the operator says **admin**-configurable instead, for example in `docs/collaboration.md`'s commitments thresholds paragraph and mission 1's spec FR-011 wording. "Operator" is kept for decisions and pause;
  - the #244 consolidations in the files this mission touches, and the coverage gaps that are likely in normal use (R-09);
  - NFR-006 store reopen, and the NFR-008 commit-count measurement.
- **Requirements**: FR-011 (roster), FR-013, FR-014, NFR-006, NFR-008.
- **Owning checks**:
  - vector `roster-waits`;
  - the agent-instruction parse minimum;
  - the existing commitments vectors stay green after each consolidation;
  - the store-reopen rehearsal and the strace commit count, recorded as evidence.
- **Depends on**: IC-03, IC-04 and IC-05.

## Test budget

- **New owning vectors:** `waits`, `wait-end`, `wait-cli`, `commitment-wait`, `work-wait`, `roster-waits` (6). Changed: `capacity-proposal` steps 21–22, and the slice-5 family-count rows.
- **Go tests:** governance digest rows and the agent-instruction minimum only.
- **Must-cover security cases (NFR-003):**
  1. **Cross-project:** a member of project B gets `not_found` declaring on, clearing or renewing a project-A wait. An `event.report` from B never meets an A wait.
  2. **Operator-only:** a session extending past the limits, or recording a `decision_ref`, is refused.
  3. **Replay standing:** a declare replayed after the holder lost the request is refused.
  4. **Exact match:** a report of `pr:x#1` does not meet `pr:x#10`, and does not meet `pr:x`.
  5. **No bearer material** in the wait record, the view or the alerts; operator actions record `"operator"`.

## WP guidance (for /spec-kitty.tasks)

**Lanes:** one lane, one chain (WP01 → WP06). Every WP touches the shared contract files.

**Sanctioned shared edits**, appended in WP order:
- `internal/buildgate/gates_test.go`;
- `docs/design/slice-1-contracts/{freeze.md, surfaces.md, contract-tests.md, schemas/common.schema.json}`;
- `internal/contracttest/gates/testdata/{freeze-rows.txt, frozen-vector-ids.txt}`;
- `internal/storage/migrate/frozen.go`, `internal/api/wire.go`, `internal/api/routes_test.go`;
- `.github/workflows/ci.yml`: vector-count pins only;
- the slice-5 status schemas.

| WP | Concerns | Owned files (beyond the shared set) | Est. production Go lines |
|---|---|---|---|
| WP01 Record, declare, list, caps, both seams | IC-01 | `internal/manager/waits.go` (new), `internal/manager/api.go` (`Requests` interface), `internal/messaging/api.go` (`Waits` interface and the `Requests` implementation's `Holder`), `internal/core/types.go` (Expiry), `internal/governance/shapes.go`, digest table, `internal/status/controller.go`, store and HTTP/CLI schemas for declare and list, `vectors/waits.json` | manager +170–220, governance +6–10, contract +3 (exact), status +2, api +4–6 |
| WP02 Renew, clear, report, meet and fail, CLI | IC-02 | `internal/manager/lifecycle.go`, `internal/messaging/work.go`, `internal/cli/{commands.go, help.go, shapes.go}`, renew/clear/report schemas, `vectors/wait-end.json`, `vectors/cli.json` (`wait-cli`) | manager +120–160, messaging +8–12, cli +35–50 |
| WP03 Commitment hold | IC-03 | `internal/manager/ladder.go`, `internal/manager/commitments.go` (view), `internal/core/due.go`, `common#commitment_view`, `vectors/commitment-wait.json` | manager +90–130, contract +1–2 (exact) |
| WP04 Request hold | IC-04 | `internal/messaging/{inactive.go, related.go, obligations.go, defer.go, reconcile.go}` (`Suspend`, `Resume`, `Raise`, the release hook), `work.read` response schemas, `vectors/work-wait.json` | messaging +35–50, manager +15–20 |
| WP05 Capacity D97 | IC-05 | the capacity gate file in `internal/messaging` (after mission A), `vectors/capacity.json` | messaging −10 to −25 |
| WP06 Roster, skill, #244, compatibility, admin wording | IC-06 | `docs/collaboration.md` (admin-configurable wording), `internal/roster/{api.go, roster.go}`, `internal/manager/owned.go`, `project.roster` schemas, `vectors/roster.json`, `internal/install/skills/agent-bus/shared.md`, `internal/cli/agent_instructions_test.go`, the #244 files that this mission touches, `internal/cli/shapes.go` (`oneOf`) | roster +8–12, manager −20 to −40 net (consolidation), cli +15–25 |

**Per-component totals** (estimates before review; manager, messaging and api are at 0 headroom):

| Component | Now / cap | Estimated delta |
|---|---|---|
| manager | 1795 / 1795 | +420–540 (after the post-plan folds) |
| messaging | 3671 / 3671 | +45–65 net |
| cli | ~7877 / 8035 | +50–75 |
| governance | (at its cap after part 1) | +6–10 |
| roster | (after part 1) | +8–12 |
| contract | 1390, exact | +4–5, set to the measured value |
| api | 2144 / 2144 | +4–6 |
| status | (after part 1) | +2 |

**Review order:** post-plan Codex review of spec, plan, research, data-model and surfaces before tasks. Each WP gets a Codex review, then the post-merge Codex review of the whole diff, including the lean audit, before `feat/waits` reaches `main`.

**Freeze row:** the next free D-number when `feat/waits` takes `main` (C-008). *Superseded 2026-12-21: the lead allocated **D108**.* It is written below as **D-W**, and each WP adds a dated clause.

## Directive 6 split (Kent, 2026-12-21, relayed by the lead)

Kent applied kg-automation Directive 6, "deterministic detection, AI interpretation", to every design from this phase on. Each flow, split by who owns each step:

| Flow | The bus decides (Go, stored state, catalogue codes, exact `next_step`) | The agent decides (judgment) |
|---|---|---|
| Declare | subject eligibility, caps by kind, the deadline in the future, spell start, `not_found` across projects; ~~`next_step` names the command that ends the wait~~ (withdrawn 2026-12-21: `next_step` is null on `ok`; the returned wait holds id and ref) | whether waiting is the right call, the awaited kind and ref, the reason text, the deadline within the cap |
| Renew | renewal budget (summed scan), the cap, the operator-only path past the limit; the refusal's `next_step` names the operator command | whether to renew or give up |
| Clear | authority, terminal state, re-arm from now under the last-hold rule | when the wait no longer applies |
| Meet | exact byte match of `event.report` refs; commitment and obligation waits met automatically by the bus; `met: []` when nothing matched | which ref to report, the one the declare result named |
| Expiry and failure | expiry at the deadline, the last-hold rule, the alert, release on defer or reconcile | what to do after the alert |
| Holds | the ladder pause, `inactive` suspension, the away-limit abandonment, all derived from stored waits | none |
| Visibility | `work.read.waits`, `commitment_view.waits`, roster waits as facts | how to read them |
| Long gate runs (skill) | once declared, everything above | remembering to declare before a long sub-agent run, with a ref naming the run |

Nothing in this design leaves the agent to infer state or rebuild a rule from prose. The skill text teaches when to declare and which command to run. It does not restate caps, the renewal budget or the last-hold rule, which the bus enforces and reports. The only step that is judgment by nature is the long-gate-run declaration, and it stays in the skill.

## Post-plan review

Codex (gpt-6.1-sol) reviewed on 2026-12-21. Verdict: ready-with-fixes, seven findings (four likely, three plausible), all folded. See research.md, *Post-plan review folds*:
1. the spell start persists across overlapping replacements;
2. the renewal budget is a summed scan;
3. the last-hold rule applies to deliveries, and `work.read.waits` is an array;
4. a holder's release clears its waits;
5. `wait_renewals` is a pointer (moot since 2026-12-21: the caps are code constants, #252);
6. `commitment_view.waits` is `omitempty`;
7. both seams are declared in WP01.

Estimates were re-checked after the folds: manager +420–540, messaging +45–65.

## Not in this mission

- A CI or GitHub watcher reporting events (C-004: a separate Go mission if wanted).
- New alert rules (`wait_expired` or `dependency_failed` as alerts). Expiry and failure use the existing alerts (R-05).
- MCP tools for waits (slice-4a's frozen list). The skill teaches the CLI.
- Waits across projects or programs; program floors on caps.
- Operator notification channels and quiet hours (Kent Q5, Q9).
- A shared `manager/episodes` for request rules.
