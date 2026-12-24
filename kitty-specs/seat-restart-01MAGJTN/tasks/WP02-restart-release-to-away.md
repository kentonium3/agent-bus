---
work_package_id: WP02
title: 'Server: the restart release makes a live session away and keeps its claims'
dependencies: [WP01]
requirement_refs: [FR-001, C-001]
planning_base_branch: feat/seat-restart
merge_target_branch: feat/seat-restart
branch_strategy: Planning artifacts for this mission were generated on feat/seat-restart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-restart unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-restart-01MAGJTN
base_commit: 59cae40059f3b90078a6e28abee8860b694a78a3
created_at: '2026-12-23T15:25:01.109947+00:00'
subtasks: [T007, T008, T009, T010]
phase: Phase 2 - Server restart
agent: claude
history:
- at: '2026-12-23T05:03:19Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: [internal/membership/restart_release.go, internal/membership/restart_release_test.go, internal/membership/seat_evidence_test.go]
execution_mode: code_change
model: fable
owned_files: [internal/membership/seat_evidence.go, internal/membership/seat_evidence_test.go, internal/membership/restart_release.go, internal/membership/restart_release_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 - Server: the restart release makes a live session away and keeps its claims

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-restart-01MAGJTN`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP02 --note "..."`.

---
## Objective

Today the `session.stop` release with absent evidence (`releaseLaunch`, `internal/membership/seat_evidence.go:111-125`) calls `s.stop`, which makes a live or away session **gone** and stalls its leased deliveries. A restart must keep the session's claims (spec FR-001 amendment, plan AD-3). This WP adds a restart-only release that makes a **live** session **away** through B's machinery and leaves away, gone and retired sessions as they are.

Read first:
- plan AD-3 and its round-2 note;
- MAIN `internal/membership/expiry.go:153-196` (`lapse`), `:93-118` (`heldUntil`, `pendingDeadline`) and `:120-150` (`advance` and `transitions`);
- C `internal/membership/seat_evidence.go:69-130`.

## Subtasks

### T007 - Red tests first

In `restart_release_test.go`, write three tests:
- **Claims kept.** A seat with a bound live session holding a claimed delivery gets two absent probes and a completed dispatch, then a restart release. Expect: the session is `away`, `away_since` equals the evidence time, the delivery is still leased to the same session, and the seat is `vacant` with `conversation_ref` and `session.seat` kept.
- **No stale key.** After the release, the `session_lease` deadline index has no key for the session at its **stored** deadline or at the evidence time. The `away_hold` key is at `away_since + AwayHold`.
- **B's effects.** One away note opened (`OpenAwayNote`), `SessionAway` called once, and the commitment hooks paused, as in B's lapse tests.

Each must fail today for the stated reason, because the session is `gone`.

### T008 - The restart-only release helper

- Add `restartRelease(tx, r *sessionRecord, at time.Time) error` in `restart_release.go`. Run `s.advance(tx, r, at)` first, so due transitions apply.
- If the session is still `live`:
  - delete the **stored** lease deadline key with `replaceDeadline(tx, core.RuleSessionLease, r.ID, &storedDeadline, nil)`;
  - set the effective lease end to `at`;
  - then apply B's lapse effects with `at` as both lapse time and lease end.

  The cleanest way is to call `lapse` after setting `r.LeaseDeadline = at` and replacing the stored key with one at `at`, so that `lapse`'s own delete at `at` finds it. This keeps B's frozen `away_since == lease_deadline` invariant.
- If the session is away, gone or retired, do nothing.
- Never call `stop`.

### T009 - Wire it into `releaseLaunch` for the restart path only

- `releaseLaunch` is reached from `session.stop` with absent evidence (the CLI's auto-stop in WP05). Use `restartRelease` there.
- Explicit `session stop` by the operator, reports and the hosted release keep today's `stop`. Distinguish them by the call's evidence source as the request carries it. If the request doesn't already carry a distinguishing field, **stop and ask the orchestrator**. Do not invent one: it would be a contract change outside D121.
- **Resolved** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis U1). The distinguishing field is the request's `release: "restart"`, added by WP01 and recorded in D121. `releaseLaunch` uses `restartRelease` only when it is present. Without it, `stop` behaves as today. MAIN's `TestSeatReleaseAfterUnsweptTransitions` calls `releaseLaunch` with no restart marker and still expects `gone`, unchanged.
- C's launch, epoch and binding checks stay **before** any change.
- Add the `release` member to the closed Go request shape for `session.stop` (`seat_evidence.go`, the `versioned(...)` stop shape at about line 26) (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I11).

### T010 - Keep MAIN's explicit-stop tests

- Run MAIN `internal/membership/expiry_test.go` (including the cases at about `:364-377` and `:411-421`) unchanged, plus `seat_evidence_test.go`.
- Remove WP01's pending marker on `release-to-away` (slice-1 `session-away.json`). `killed-lease-live` stays "Expected red until WP06."; prove it here with a named unit test in `restart_release_test.go` (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I2).

## Risks

- Calling `lapse` with the evidence time while the stored key holds a later deadline leaves a stale key (round-2 finding 1, verified). T007's second test pins this.
- The fences must run before the change. A stale-pin release must change nothing (`stale-pins` vector).

## Reviewer guidance

Check that no path from `restartRelease` can reach `stop` or `stall`, and that the explicit-stop path is unchanged.

## Definition of Done

- Release makes a live session away with claims held; no stale lease key; B's away effects once.
- Explicit stop unchanged (MAIN expiry tests pass).
- The pending marker for `release-to-away` is removed. `killed-lease-live` is proved by a named unit test and stays red until WP06 (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I2).
- Targeted tests, `go test ./...` untagged and with `-tags hostedintegration,contractclock`, `gofmt -l` and `go vet ./...` are all clean, with two exceptions (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I12): the buildgate cap test may fail by exactly this WP's recorded delta (Caps rule), and vectors may fail only on cases whose note says "Expected red until WPnn." for a later WP.
- No file outside `owned_files` changed without an `add-history` rationale.

## Branch Strategy

- **Planning base**: `feat/seat-restart`. **Merge target**: `feat/seat-restart`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP02 --agent <name> --mission seat-restart-01MAGJTN`
- **Base precondition.** `feat/seat-restart` must first be rebased onto main **after** mission C (seat-entry-point-01MACZKV) lands there, so that mission B's `resume.go`, `windows_test.go` and C's `start_decision.go` all exist in one tree (research R-1). The lead says when (m-kb1rtrgku9000s60w5rmab65w9). Do not start before then.

## Working rules (all WPs)

- **Toolchain**: `export PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`.
- **Tests red-first.** Write the owning test, watch it fail for the stated reason, then implement.
- **Before calling it done**:
  - run the targeted tests with their tags;
  - run `go test ./...` untagged and with `-tags hostedintegration,contractclock`;
  - run `gofmt -l` (it must be empty) and `go vet ./...`.
- **Freeze row D121.** Any WP that touches a surface covered by a freeze row runs `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` and commits the pin.
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch a file owned elsewhere, make the smallest edit and record a one-line rationale: `spec-kitty agent tasks add-history WP02 --note "<path and reason>"`.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **Caps** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I3). Every line cap is at its limit. Only WP06 edits `internal/buildgate/gates_test.go`: one owner per cap line, so no two parallel lanes edit the same line. Record this WP's measured line delta per capped package with `add-history`. In this lane the buildgate cap test may fail by exactly that recorded delta, and that is the only red allowed in `go test ./...`. WP06 raises each cap once, by the sum of the recorded deltas.

## Review bar (paste into every reviewer brief)

Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round. Reviewers' rare-sequence findings (double lost replies, overlapping concurrent runs, an exact crash between two writes) are notes unless they meet (b).

**Review routing**: Fable 5.2 builds and Codex gpt-6.2-astra reviews at medium effort. Never the same model on both sides. Record the reviewing model and effort in the review record.
