# Implementation Plan · Slice 4b seats and terminal launch

**Branch**: `kitty/mission-slice-4b-seats-01M8TFHR` → `feat/slice-4b-seats` → PR to `main` | **Date**: 2026-12-02 UTC | **Spec**: [spec.md](spec.md)  
**Input**: Approved scope and lead rulings 1–7, 2026-12-02 03:50Z. Integration base `129ba4e`, the merge of PR #101.

## Summary

Deliver operator-managed seats and attended Claude Code start, resume and stop in detached tmux on Linux and macOS. Reserve before dispatch. Successful start requires verified join and fresh positive wake readiness. A confirmed release settles any pending start as a refusal. Holds survive stop and recovery. Activate 34 parked vectors in place and carry seven handover vectors to 4c.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod:3`).  
**Primary Dependencies**: Standard library, existing bbolt store and test-only JSON Schema validator. tmux is a host prerequisite and Claude Code is the sole provider.  
**Storage**: Format 3, with strict reopen and optional-only widening if needed.  
**Testing**: Targeted Go tests, strict contract validation, managed vectors with doubles, and native tmux smoke with a stub provider.  
**Target Platform**: Linux and macOS for terminal launch. Preserve existing three-OS regressions. Windows launch is a follow-up (see #65 B3).  
**Project Type**: Existing single Go binary with CLI, HTTP service and MCP attach.  
**Performance Goals**: One dispatch per reservation, bounded wait at the join deadline, and an in-transaction hold recheck on assignment.  
**Constraints**: Operator-only lifecycle writes, child-private proof, pure HTTP status read, invoking-user launch baseline and explicit dispatch-end evidence.  
**Scale/Scope**: Multiple seats per project and role, one reservation per seat and existing role concurrency. Hosted seats and handover, Codex, the controller setting and review routing stay in 4c.

## Charter Check

| Principles | Design check |
|---|---|
| P1 | Mechanical transitions, evidence checks and pins run through commands and transactions. Judgment and token estimates are below. |
| P2, P6, P9 | WP1 defines versioned schemas and failing black-box cases first. CLI uses the public HTTP operations and single envelope, with catalogued actions and distinct refusal versus uncertainty. |
| P3–P5, P7 | Membership owns the seat and lease transitions. Keyed writes and a durable dispatch journal fence replay. Status and observations distinguish live, absent and unknown. |
| P8, P10, P12–P13 | Keep local tmux and Claude behind the existing launcher seams. Retain one Go binary and existing dependencies. See the host prerequisite checks in [research.md](research.md). |
| P11, P14 | Separate operator and launch authority, scope proofs to a launch, and redact proof and authority from output. Preserve status views, observable stale reports and existing structured operation logging. |
| P15 | Strictly reopen format 3 before and after writes. Preserve the pre-cutover snapshot and use the existing restore rehearsal. After writes, recover by forward fix or restore the snapshot under the charter amendment. |
| P16 | 607 predecessor Python lines mapped to replaced behavior. Budget **0 Python lines deleted in this PR** and up to **607 candidate lines** reviewed for retirement after cutover. Preserve shared callers until retirement. |

Recheck after design with the post-plan reviewer. The lead must approve any component limit recalibration. Any added durable member triggers the format-3 notification rule below.

### P1 token estimates

Estimates are agent tokens per action. Per-WP reviews use an independent reviewer at the charter tier.

| Agent-facing step | Class | Tokens |
|---|---|---:|
| Specify and reconcile rulings | Judgment | 2,000 |
| Research, measure the base and author design | Judgment | 5,000 |
| Post-plan Codex review, findings fold and second review if needed | Judgment | 3,500 / 2,500 / 2,000 |
| Outline tasks, assign ownership and resolve coverage findings | Judgment | 3,500 |
| Finalize tasks, run coverage analysis and prepare handoffs | Mechanical | 1,200 + 500 per WP |
| Implement WP1 / WP2 / WP3 / WP4 / WP5 | Judgment | 5,000 / 8,000 / 8,000 / 5,000 / 5,000 |
| Run and capture local checks (per WP) | Mechanical | 800 |
| Review WP1 / WP2 / WP3 / WP4 / WP5, first round | Judgment | 3,000 / 4,500 / 4,500 / 3,500 / 3,000 |
| Apply findings / second review when needed (per WP) | Judgment | 2,500 / 2,500 |
| Accept and consolidate approved WPs | Mechanical | 800 |
| Review complete mission diff with Codex and fix significant findings | Judgment | 4,000 / 3,000 |
| Publish the PR, collect final-head CI and reconcile leg counts | Mechanical | 1,000 |
| Triage actual CI failures and review a fix if needed | Judgment | 2,500 per round |
| Record lead checkpoint and one Sonnet final judgment | Judgment | 2,000 |
| Run and record attended acceptance with Kent's go | Mechanical | 800 per host |
| Interpret acceptance and decide any cutover follow-up | Judgment | 1,500 |

### P16 deletion budget

The Python predecessor has a local seat roster, workspace mapping, launch/hold/resume operations, state refresh and a Claude wake-launch path. Membership and the terminal launcher replace that behavior for local terminal seats. The 607-line estimate counts scoped source ranges against the 61,572-line production Python baseline. It includes mixed ranges that need caller review. The bus lead owns the retirement decision at the first post-cutover check after both attended runs, with a dated removal item for any retained transition code. [Inventory and boundaries](research.md#predecessor-deletion-inventory-p16)

## Project Structure

### Documentation (this mission)

`kitty-specs/slice-4b-seats-01M8TFHR/` holds `spec.md`, `plan.md`, `research.md` and `meta.json`. Entity and flow design is below. Interface artifacts live in `docs/design/slice-4-contracts/` and use the live shared contract bases.

### Source Code (repository root)

| Component | Ownership and seam at `129ba4e` |
|---|---|
| `internal/membership` | Own seat configuration, hold/epoch, reservation, saved conversation, join and lease. Use existing shapes and join/mint/expiry paths. `api.go:171`, `shapes.go:83`, `join.go:82`, `acknowledge.go:129`, `expiry.go:49`. |
| `internal/api` | Register operations, authorize and handle keyed receipts through the transaction pipeline. Add an in-progress receipt branch and a replay projection for start. Use membership operations and narrow interfaces. `wire.go:95`, `routes.go:12`, `retry.go:38`. |
| `internal/storage` | Own format-3 persistence and retry records. Provide the in-progress/settled receipt primitive if existing methods need widening. `format.go:11`, `families.go:34`, `retry.go:44`. |
| `internal/cli`, `cmd/agent-bus` | Own operator commands, selection, typed choices, durable attempt and dispatch journal, reconciliation and stop orchestration. Use existing transport and attempt locking. Wire `launch-child` and launch-bound attach at the entry point. `internal/cli/commands.go:229`, `internal/cli/attempts.go:151`, `internal/cli/recovery.go:36`. |
| `internal/launcher` | Own tmux behavior, launch-child modes, process observation, Claude invocation and child-local handoff. Replace the terminal stub and Boolean probe with alive/absent/unknown. `api.go:10`, `backend.go:9`, `claude.go:19`. |
| `internal/install` | Own host configuration flags and validation. Keep the current conversation-only install config valid. `configure.go:59`, `wakeconfig.go:44`. |
| `internal/wake`, `internal/status` | Wake owns launch-bound attach, nonce confirmation and poll-time hold enforcement. Status still owns readiness and observation records. Join/readiness effects use narrow transactional callbacks into membership. `internal/wake/attach.go:57`, `poller.go:46`, `confirm.go:15`, `timers.go:128`. |
| `internal/roster`, `internal/messaging` | Roster obtains the current hold from a membership read interface in the assignment transaction. Messaging already calls eligibility before writing and leaves held delivery pending. `internal/roster/eligibility.go:12`, `internal/messaging/work.go:88`. |

**Structure Decision**: Reuse the current packages and interfaces. Package-internal seams in the table are relative to the named package. Server wiring injects read/transition interfaces so leaf packages retain current import direction.

## Lifecycle and data flow

A seat relates a project, role and registered machine to an approved workspace and zero or one current launch. A reservation contains launch ID, conversation, mode, deadline, proof digest and dispatch/process evidence. It references its reserving principal/seat retry receipt and the hold epoch at reservation. A session binds only after authenticated mint. Readiness belongs to the bound session and is evaluated at the current lease and observation time.

```mermaid
flowchart LR
    CLI["Operator CLI"] -->|"keyed reserve / stop / report"| M["Membership via API"]
    M -->|"seat + receipt in one write"| DB["Format 3"]
    CLI -->|"fenced attempt"| L["launch-child / tmux"]
    L -->|"conversation-local attach"| W["Wake"]
    W -->|"join, nonce-confirmed readiness"| M
    W -->|"scoped hold read before hint"| M
```

**Start.** Resolve explicit seat or get a deterministic numbered menu from a pure operator seat lookup. WP1 freezes the lookup shape for project/role selection and invalid-input fallback. Membership supplies eligible menu entries for configured non-retired seats. The menu never reserves, and selection goes back through normal start. Validate project/role, pair, workspace, capacity, hold and launch-account prerequisites before reservation. Missing workspace offers the configure command, per-conversation approval offers interactive join, and a start that needs a new slot in a full role offers wait.

1. Publish the local attempt and private proof durably before posting `seat.start`. Key the reservation by operator principal and seat. In one write, commit the launch ID, conversation, deadline, proof digest, epoch and in-progress receipt. The CLI treats a reservation response as intermediate and retains its local attempt and proof through a lost reply.
2. Under the attempt lock, verify the key owns an undispatched attempt and the same launch is still `starting`, unheld and at the original epoch. Persist dispatch intent before invoking the child. A hold or epoch change before dispatch fences the attempt. Serialize local dispatch and stop/recovery evidence against the same launch journal, and keep any launch that may still dispatch reserved. An attempted invocation whose completion was lost is never reissued. A settled replay returns the historical result, current seat view and `seat_state_changed` when applicable. `docs/design/slice-4-contracts/surfaces.md:308–330,348–365`.
3. The child starts exact tmux target `ab-<launch-id>` detached with the title `<project> <role> @<machine> · <seat>`. Launch-bound attach joins using the reserved conversation, registered machine principal and child-private proof. At mint, recheck the matching unbound launch, principal, approvals, digest and role capacity and bind the new lease atomically. Reject late acknowledgement against a replaced launch.
4. Settle the start receipt successfully on verified join plus fresh positive nonce-bound readiness for that launch, applying the current hold when choosing ready or paused. Observe and report dispatch completion and a subsequent scoped probe. For a fresh start against an occupied seat, the CLI pins the launch ID and hold epoch, probes that target for this attempt and submits the observation (ID, epoch, outcome and observation time) inline with the keyed request. Membership checks the binding, current lease, current-launch readiness, and that the observation is live, within the WP1 freshness bound and matches the launch and epoch in the start transaction. Missing, stale, mismatched, absent or unknown observations yield `could_not_check` on a ready seat. Historical keyed replay uses its saved result. At the join deadline, move to uncertain and keep the ID. If dispatch completed, the process is alive and join never came, offer `launch-child --attach` for consent. A title, heartbeat or MCP handshake provides no readiness proof.
5. While waiting, resolve the original start receipt through keyed replay using the saved attempt. The receipt determines the outcome even if the current seat view shows a ready replacement. A settled `state_conflict` returns exit 2 through both the waiting CLI and `start --attempt`.

**Stop.** Operator CLI reads and pins launch ID and hold epoch, invokes scoped `launch-child --stop`, then probes that target. Submit a keyed `session.stop` write for the pinned launch with the evidence. Confirm both dispatch end and absence observed after it before atomically ending the old lease, clearing the binding and making the seat vacant. Use the continuity-retaining `gone` transition semantics, with the end time driving the retirement window and existing held-claim cleanup. Preserve hold, epoch and conversation. Incomplete evidence leaves the reservation uncertain. A stale launch or epoch records unapplied evidence and refuses with `state_conflict`. Replay cannot kill or commit against a replacement. `internal/membership/expiry.go:49–75`, `join.go:138`.

**Resume.** Preflight the saved conversation and role under a fresh launch ID and proof. Count the authenticated conversation's own `gone` session as its existing role slot at preflight and at mint or revival. Require both fresh launch binding and saved continuity, including origin/hat, principal, project/role, workspace and digest as applicable. When continuity revives the same session ID, validate the fresh launch proof and registered machine principal, verify and bind the current seat reservation, and invalidate the old readiness in the revival transaction. An invalid or missing continuation refuses without opening a replacement conversation. Reconnect and ordinary rejoin use 4a's refresh/continuity path and cannot redeem an old launch proof. Both launch modes use the same title and require nonce-confirmed readiness for the current launch. `internal/membership/join.go:138,438,525`, `internal/wake/supervisor.go:143`.

**Recovery and holds.** HTTP `seat.status` is pure, unkeyed and scoped to operator, same-project `roster` session or the seat's own bound session. Operator CLI status reads, probes unresolved launches, submits a keyed report with supported evidence and reads back. An uncertain launch recovers to ready or paused only on a live probe, verified join, current lease and fresh positive readiness. Release to vacant requires one matching report of completed/abandoned dispatch and subsequent absence. After launcher failure, only its journal or an explicit operator report establishes dispatch end. A denied probe is unknown. Expiry and leave can make a seat uncertain while preserving the reservation. A fresh hold instruction increments the epoch, replay preserves it, and release on uncertainty only clears the hold. Wake checks hold immediately before emitting any hint, including with cached preferences. An unreadable hold suppresses the hint. Assignment rechecks in its write transaction and leaves held work pending. `docs/design/slice-4-contracts/surfaces.md:68–107`, `internal/wake/poller.go:46–66`, `internal/messaging/work.go:88`.

### Occupied-seat decisions

The historical result of a settled key replays first. For an unresolved reservation the owner key stays busy, and the CLI still applies the hold/epoch dispatch fence.

| Current condition | Start response | Dispatch |
|---|---|---|
| Unknown or retired | `not_found` | None |
| Unresolved reserving key | `busy` (exit 2), `own_reservation: true` and retry hint | Only if initially undispatched, still starting and the fence passes |
| Held seat, fresh start | `operator_stopped` (exit 2), release choice | None |
| Starting, competing key | `busy` (exit 2), `own_reservation: false` and retry hint | None |
| Uncertain, fresh key | `could_not_check` (exit 3), status next step | None |
| Ready, live per-attempt probe, current lease and fresh positive channel | `unchanged` (exit 0) | None |
| Ready, live per-attempt probe, current lease and fresh negative channel | `channel_not_ready` (exit 2) | None |
| Ready, liveness unverified or current readiness unreadable/stale | `could_not_check` (exit 3), status next step | None |
| Vacant and unheld | Preflight choices or reserve | One fenced attempt when reserved |

## Contract activation and freeze

- WP1 inventories the 72 parked schemas and replaces obsolete shared snapshots with current definitions. Follow 4a's base-package pattern where inheritance works. The loader supports one sibling base and forbids duplicate inherited schema IDs except an explicit vector schema extension. Use the live 4a → slice-1 chain for unchanged definitions and fixtures and amend the owning live schema for shared changes. Give distinct local fixtures distinct names. Preserve current D51 nonce, continuity, preferences and MCP tools, and #89 slice-1 fixtures and exclusions. Check slice-5 operation logging and last-change enums for the new operations. `internal/contracttest/load/base.go:14,102`, `docs/design/slice-1-contracts/freeze.md:296–298`.
- Freeze four keyed seat writes and the pure status GET, their five CLI envelopes, the menu lookup mode, keyed `session.stop` HTTP/CLI, launch join and acknowledgement, install and local wake configuration, attempt/journal, relevant store records and catalogue codes/warnings. Align CLI/API runtime shapes and test parity. Keep `session.stop` scoped to the pinned launch, and preserve narrow operator/session permissions.
- Add `ci: true` to all seven `seat`, eight `seat-ready` through `sr-remove-busy-seat`, all 16 `cli-start`, `st-h`, `st-c2` and `join-launch-wrong-principal`. Amend the resume case in `seat-report-guards` and the launch-account vectors, including the old mandatory second-account case, while preserving the counted IDs. Keep five `ho-*`, `st-i` and `sr-claim-paused` visibly indexed as 4c and inactive. Implement launch-only fixture/double actions, including held dispatch, account boundary and provider consent. Add blocking acceptance for stop, late stop after replacement, resume continuity and title, and menu selection/fallback in addition to the 34-case cut. `docs/design/slice-4-contracts/contract-tests.md:11–99`.
- Record the `sr-negative-wake` and `sr-stale-wake` amendments under this mission's freeze row. Each request supplies a fresh live probe matching the current launch ID and hold epoch. Assert `channel_not_ready` for fresh negative readiness and `could_not_check` for stale readiness.
- WP5 changes the repository validator and CI from deferred to strict (`go run ./cmd/contract-test validate docs/design/slice-4-contracts`). Strictly check schema/reference closure, catalogue, vector/index/fixtures, and typed matches. Extend frozen-vector and exact active ID checks, and update `internal/contracttest/gates/move_test.go` to allow the exact new acceptance IDs while preserving the moved-ID and fixture checks. Assert the parked IDs remain inactive. Include canonical hashes for changed/activated vectors and contract artefacts, with a deterministic generator and a drift test. A removal, same-count rename, content change or silent activation must fail a pin check. `internal/contracttest/validate/validate_test.go:180`, `internal/contracttest/gates/frozen_ids_test.go:25`, `active_ids_test.go:15`.
- Append rows to `docs/design/slice-1-contracts/freeze.md` starting at **D54** after D53. Proposed grouping is D54 seat operations and menu, D55 stop/resume and continuity, D56 launch join/ack and wake/holds, D57 host/install/child and attempt, D58 store compatibility, D59 catalogue and shared schema deltas, D60 activation, acceptance and pins. Split rows as needed so each changed artifact is traced to a rationale and test. Regenerate the row pin with `go test ./internal/contracttest/gates -run '^TestFreezeRows$' -update-freeze-rows` and regenerate vector and artifact pins from the approved set. Land strict validation, freeze rows and pins together at integration. `internal/contracttest/gates/freeze_rows_test.go:25`.

## Store and reopen

Keep format **3**. Reuse `membership/seats`, join intents, session seat linkage and `storage/retry_keys`. Use one transaction for the reservation and in-progress receipt, and for each settlement and its receipt transition. When confirmed abandonment or stop-before-join frees a seat, settle its pending owner receipt as `state_conflict` (HTTP 409, CLI exit 2) in that write. Apply the same refusal to any pending start whose launch is conclusively released before readiness. Replay that result with the original launch and current seat view, with zero dispatches. Keep process and dispatch evidence separate and never merge independent reports into absence-after-end proof. WP2 confirms whether original hold epoch, receipt linkage or other evidence needs a durable extension. Any required widening is an optional member with conservative absent-value semantics, strict shape/schema parity, a freeze row and a reopen case. Tell the lead when the need is identified, before landing the change. `internal/membership/shapes.go:83–119`, `internal/storage/format.go:11`, `retry.go:44–68`.

WP2 exercises close/reopen of the seat transaction. WP5 runs the strict cross-build rehearsal from a format-3 store created at `129ba4e`, writes a seat/hold, reservation and in-progress receipt with the candidate, closes and reopens it with the candidate, then checks preserved epoch/conversation/binding, idempotent replay and late-dispatch uncertainty. Include a pre-existing record without any optional addition and new records with it if applicable. Keep the existing strict reopen and restore regression paths. `internal/e2e/reopen_test.go:244`.

## Native terminal and evidence model

- **Tmux.** WP1 tests candidate versions on Linux and macOS, records exact binaries and the oldest common passing version, and hands off a minimum for WP3 to enforce in `launch-child --check` and WP5 to enforce in CI. Test detached cwd and argv, exact-target probe and kill, no-server/last-session diagnostics, denied and failed probes, and a neighboring session that survives stop. Classify errors conservatively. Child proof travels on a private input and into owner-only conversation launch material. Provide `--attach` and `--sign-in` as interactive modes with diagnostics kept off MCP stdout. [Feasibility evidence](research.md#tmux-and-launch-account)
- **Launch account.** Default to the invoking user. Explicit switch is optional and must be non-prompting for preflight, dispatch, probe and stop. Probe tmux, provider login and workspace read/write/enter under the launch identity. Child receives only its own authority, including in same-user mode through an explicit input/config scope. Exercise the optional switch where supported and record gaps. macOS baseline acceptance uses the invoking user.
- **Production tmux isolation.** Use an explicit private bus socket in an owner-only directory for dispatch and its tmux controls. Start the server with sanitized environment and user config disabled. Pass the socket explicitly so dispatch never uses the user's default server.
- **WP approval** uses independent Codex code review and local commands/results against the WP head. Record commit, focused tests, vector IDs and gaps. Use the lean blocker rule and two rounds per checkpoint, then route any remaining blocker to the lead. The orchestrator owns post-plan and complete mission-diff Codex checkpoints and one Sonnet final judgment. Hosted CI is the final PR gate on the actual candidate head. `kitty-specs/slice1-gate-3os-01M8SJ76/plan.md` (Evidence model).
- **Hosted CI.** In `.github/workflows/ci.yml:50–59,266–311`, add an independently blocking Linux/macOS matrix. Explicitly install tmux via Ubuntu apt (`sudo apt-get update`, `sudo apt-get install -y tmux`) and macOS Homebrew (verify or install the `tmux` formula, then use the resolved binary). Print the resolved version and check the common minimum even if already installed. Use an isolated socket and no user tmux config for the real stub-provider dispatch/probe/stop smoke. Run `vectorgate --select all-ci --require-zero-gaps` against the built candidate and slice-4 package. Reconcile the exact 34 original IDs and additional acceptance evidence per host with zero gaps, failures or exclusions. Preserve existing Slice-1, 4a, 5 and 6 legs and hygiene, size and import checks. Capture both streams and raw step outcomes so unavailable evidence fails closed.
- **Live acceptance.** After merge and with Kent's go, run one attended Claude Code start, verified wake and stop on each OS. Capture host/tmux versions and outcome. An unattended claim requires its own verified consent-free path.

## Size budget

Measured from an archive of `129ba4e` using `go test -count=1 -v -run TestSizeGate ./internal/buildgate` (PASS). Deltas are net production Go line estimates. The limits below reflect the lead ruling at 2026-12-02 04:33Z. Refine the recalibrated limits at WP1 exit using measured numbers and remeasure after each owning WP. Keep seat state in `internal/membership` as part of the existing package. `internal/buildgate/gates_test.go:30–46,190–206`.

| Component | Base | Limit | Est. delta | Est. total | Lead recalibration |
|---|---:|---:|---:|---:|---|
| Contract/core | 1,166 | 1,250 | +45 | 1,211 | Within limit |
| Platform | 1,439 | 1,500 | 0 | 1,439 | Within limit |
| Storage | 3,270 | 3,350 | +45 | 3,315 | Recheck after any optional widening |
| Identity | 979 | 1,700 | 0 | 979 | Within limit |
| Governance | 1,296 | 1,600 | 0 | 1,296 | Within limit |
| Membership | 3,507 | 4,050 | +480 | 3,987 | Recalibrated, 63 lines of estimated headroom |
| Messaging | 2,064 | 3,200 | 0 | 2,064 | Reuse current assignment recheck |
| Roster | 324 | 500 | +45 | 369 | Within limit |
| Manager | 546 | 700 | 0 | 546 | Reuse current sweep orchestration |
| Status | 1,637 | 1,700 | +45 | 1,682 | Recheck observation output |
| API | 1,701 | 1,850 | +95 | 1,796 | Recalibrated, 54 lines of estimated headroom |
| CLI and binary entry | 4,366 | 4,900 | +460 | 4,826 | Recalibrated, 74 lines of estimated headroom |
| Install | 4,625 | 5,200 | +135 | 4,760 | Within limit |
| Launcher | 117 | 2,300 | +450 | 567 | Within limit |
| Wake | 1,938 | 2,200 | +210 | 2,148 | Recalibrated, 52 lines of estimated headroom |
| Harness and gate tooling | Outside component limits | — | +280 | — | Estimate only |

Reuse the existing CLI → launcher, install → CLI/launcher, wake → CLI and API → server-component edges. Launcher uses stdlib and existing contract types. Membership/roster/status exchange transaction-scoped views via injected interfaces and existing allowed core/storage/API-op edges. Keep harness and schema validator out of the binary. WP1 checks planned import edges and WP5 reruns `TestImportGraph|TestLinkedModules|TestSizeGate`. Any new edge goes to the lead with the concrete caller and dependency.

## Risks

| Failure mode | Check |
|---|---|
| Lost response, crash between journal and spawn, or late dispatch after a probe | Fence retry on owner, epoch and journal. Keep uncertainty through restart. Reproduce overlapping starts and both crash windows using a held fake terminal. |
| Stale stop/report/ack races with replacement | Compare launch and epoch in the write, recheck mint, record stale evidence, and show the replacement remains live and bound. |
| Same-user launch leaks operator authority or tmux mis-targets a session | Narrow child inputs, avoid proof in argv/logs, scope targets to exact IDs and test a neighboring session with real tmux. |
| Join, stale readiness or provider handshake mistaken for readiness | Test consent-pending, fresh negative, stale and nonce-confirmed paths separately. Keep the consent choice usable. |
| Cached wake preference or stale roster bypasses a hold | Hold check independent of preference cache, fail closed on read failure and rerun eligibility in the assignment transaction. |
| Parked snapshots regress 4a or a pin masks an absent case | Strictly reconcile dependencies, compare exact active IDs and keep the native regression matrix. |
| Unproven tmux floor, optional account switch or growing components | Require native floor evidence, record switch gaps and obtain lead decisions on projected overages before revising gates. |

## Work package outline

Ownership below is by write path. Interfaces are agreed in WP1, and dependent WPs consume them.

| WP | Depends on | Exclusive write ownership and local evidence |
|---|---|---|
| **1. Contract cut and feasibility** | — | Author contract source schemas, catalogue, docs, vectors and runtime catalogue constants in `internal/contract`. Own the targeted shared deltas in live slice-1/4a/5 packages, plus launch-specific harness actions in `internal/contracttest/run` and provider doubles in `internal/contracttest/fakeprovider`. Freeze operation/fixture shapes, including the menu read, dispatch fence and original receipt resolution. Record native tmux observations, pin proposal, import/size estimates and failing black-box cases. Refine the lead's recalibrated size limits at WP1 exit using measured numbers and hand them to WP5. |
| **2. Membership and API** | 1 | Own `internal/membership`, `internal/api`, `internal/storage`, `internal/status` and `internal/core`, including server wiring for typed roster/hold and readiness ports. Implement seat states, reservation/replay, mint, stop and expiry. Local transaction, guard, shape and reopen evidence and applicable WP1 vectors. |
| **3. Launcher and install** | 1 | Own `internal/launcher`, `internal/install`, `internal/cli` and `cmd/agent-bus`, including CLI join/status helpers consumed by WP4. Implement tmux modes, launch-account prerequisites, menu, attempt dispatch, receipt resolution for waiting starts, resume, stop and CLI recovery. Local doubles, applicable WP1 vectors and native smoke evidence where available. |
| **4. Wake integration** | 2, 3 | Own `internal/wake` and `internal/roster`. Connect launch-bound attach and readiness and add hold-aware hinting and assignment eligibility using the server ports delivered by WP2. Local nonce, reconnect, unreadable hold and assignment-race evidence with the integrated WP1 vectors. |
| **5. Acceptance and freeze** | 4 | Own `.github/workflows/ci.yml`, `internal/contracttest/gates`, strict-validation tests and vector gate tooling, integration tests in `internal/e2e`, `docs/design/slice-1-contracts/freeze.md` and its generated pins. Update the membership, CLI, API and wake size gates in `internal/buildgate/gates_test.go` using the lead's limits in the size table as refined at WP1 exit. Use the reason `lead recalibration 2026-12-02 (13): 4b after post-plan`. Run full local acceptance, strict reopen and pin verification. Integrate blocking hosted checks on the PR and record attended evidence after merge. |

## Complexity Tracking

No charter exception is proposed. Existing component size limits and the native tmux floor have evidence-dependent lead checkpoints.

## Post-plan review folds (Codex gpt-6.2-astra, medium, round 1)

1. **Resume capacity.** At role limit one, authenticated resume reclaims its conversation's `gone` slot. Test that resume succeeds and an unrelated `--new` still gets the wait choice.
2. **Resume revival.** Validate fresh proof, machine principal and seat binding and invalidate prior readiness atomically with revival. Stop and resume immediately while the old positive is fresh. Withhold the new nonce and assert the start receipt stays in progress.
3. **Unsuccessful start.** WP1 freezes the historical `state_conflict` result for an unsettled launch freed by confirmed abandonment or stop-before-join. For each path, free the seat and make the replacement ready before the waiting CLI resolves the original receipt. Assert that both the waiting CLI and `start --attempt` return the original `state_conflict` at exit 2 with zero dispatches on receipt resolution or replay.
4. **Fresh occupied start.** WP1 freezes the request-scoped probe fields and freshness bound. Amend the parked `sr-unchanged` fixture to confirm the current launch's nonce and supply a fresh probe for the fresh key. Activate the changed vector under this mission's freeze row. Cover a process that exits after an earlier alive report (`could_not_check`) and a joined child that never confirms its nonce (receipt remains in progress).
5. **Live slice-1 join.** WP1 freezes missing-proof refusal as HTTP 400 `request_invalid` at `/launch_proof` and the same CLI code at exit 2. Update the three steps of `join-launch-and-scope` (`join.json:2102`) and the single steps of `join-unknown-launch` (`join.json:2477`) and `cli-join-launch-id-unsupported` (`cli-join.json:249`), preserving their IDs. Remove the positive `request_schema` assertions from the four HTTP steps when updating their expected responses so strict validation lets the vectors exercise the refusal. WP5 owns the `move_test.go` update.
6. **Production tmux.** Exercise the production dispatch path with a harmless sentinel seeded into the default tmux server's environment. Assert it is absent from the stub provider launched on the private bus socket.

**NOTES**

- Plausible wrong-endpoint probe. Probes run on the seat's own machine and account.
- Plausible hold timing question for in-flight dispatch and wake actions.
- Plausible format-3 receipt API option. Prefer no store widening if reopen proves the existing shape sufficient.
- WP1 tests tmux on both hosts. Separate tested version floors are acceptable when recorded.

## Post-plan review round 2 (final; applied without a further round per the 2-round cap)

1. **Fold 3.** The waiting start CLI resolves its original receipt through keyed replay. After confirmed abandonment or stop-before-join and a ready replacement, both the waiting CLI and `start --attempt` must return the original `state_conflict` (exit 2) with zero dispatches on receipt resolution or replay.
2. **Fold 4.** Add a fresh, matching live probe to each of `sr-negative-wake` and `sr-stale-wake` so readiness determines the result. Expect `channel_not_ready` and `could_not_check` for stale readiness, respectively. Record both amendments under this mission's freeze row.
3. **Fold 5.** Remove the positive `request_schema` assertions from all four missing-proof HTTP steps as they switch to HTTP 400 `request_invalid`, allowing strict validation to reach the refusal.
4. **Lead ruling (2026-12-02 04:33Z).** Recalibrate membership to 4,050, CLI to 4,900, API to 1,850 and wake to 2,200 with reason `lead recalibration 2026-12-02 (13): 4b after post-plan`. Refine the limits at WP1 exit using measured numbers. WP5 owns the edits in `internal/buildgate/gates_test.go`. Seat state stays in the existing `internal/membership` package.

## Implementation Concern Map

| Concern | Purpose and requirements | Affected surfaces | Depends on | Principal risk |
|---|---|---|---|---|
| IC-01 · Contract closure | Activate and pin wire, local and store shapes (FR-014–015). | Slice-4 contracts, live shared schemas, contract gates | — | Stale snapshot overrides a live schema or silently widens CI. |
| IC-02 · Reservation, replay and evidence | Serialize seat state and recover across restart (FR-001–006, FR-009, FR-016). | Membership, API, storage, local attempt journal | IC-01 | Two launches can reach the same seat or one stale report clears the wrong reservation. |
| IC-03 · Terminal and operator flow | Preflight, select a seat and run exact tmux process controls (FR-005–009, FR-012–013). | CLI, launcher, install, binary entry | IC-01, IC-02 transaction interface | Permission errors look like absence, or an invalid selection starts a seat. |
| IC-04 · Authenticated binding and wake | Bind the launch, prove readiness and suppress held delivery/assignment (FR-002, FR-007, FR-010–011). | Membership mint, status, wake, roster | IC-02, IC-03 | Stale proofs, preference cache or a roster race bypass current state. |
| IC-05 · Reopen and acceptance | Prove strict persistence, exact IDs, native smoke and PR regressions (FR-014–016, NFR-001–003). | Harness, freeze/pins, CI, integration tests | IC-01–04 | A green job omits required cases or native smoke. |
