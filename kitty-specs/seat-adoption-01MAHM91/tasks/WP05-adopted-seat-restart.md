---
work_package_id: WP05
title: 'Server: an adopted seat restarts through slice 2 (selection, source guard, departure first, consumption)'
dependencies: [WP04]
requirement_refs:
- FR-004
- FR-006
- FR-007
planning_base_branch: feat/seat-adoption
merge_target_branch: feat/seat-adoption
branch_strategy: Planning artifacts for this mission were generated on feat/seat-adoption. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-adoption unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-adoption-01MAHM91
base_commit: 9ba879570f7a11d44eea708970d93a2395c94d7c
created_at: '2026-12-24T11:30:34.323471+00:00'
subtasks: [T022, T023, T024, T025, T026]
phase: Phase 3 - Server adoption
agent: claude
history:
- at: '2026-12-24T04:52:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/seat_adopt_restart_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/membership/seat_join.go
- internal/membership/seat_join_test.go
- internal/membership/seat_start.go
- internal/membership/seat_start_test.go
- internal/membership/seat_adopt_restart_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 - Server: an adopted seat restarts through slice 2 (selection, source guard, departure first, consumption)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-adoption-01MAHM91`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP05 --note "..."`.

---

## Objective

Make slice 2's restart path (frozen D121) serve an adopted seat, with as few lines as possible, all in `seat_join.go` and `seat_start.go` (plan "New base" bullets, AD-3 bullets 6-8, AD-4 "Where the start guard sits"; research R-3 "Where the hook lives" and "`seat.start` backstop", R-4 "Departure first, as built"; data-model.md invariants; contract delta CD-4 and its 2026-12-24 revision):

1. `seatOwnSession` also returns the session a seat's mark names, in either credential state.
2. `resumeSeat` waives the launch-id intent requirement for that session only.
3. `restartSeat` refuses resume while the mark is `source` (the **source guard**), but only **after** slice 2's `fresh`/`recover` switch: **departure first**.
4. `freshEligible` treats a marked session that **left** as fresh, for marked seats only.
5. `bindSeat` consumes the mark at the first launch-bound join.

**Lead ruling m-ca2lecsvexxvf86hi0odusjpbg (2026-12-24): departure first applies to adopt-marked seats only, as a D122 amendment of D121.** WP01 records the amendment text in `freeze.md`. This WP must prove both sides with two named tests (T025):
1. an adopt-marked hand session that **left** goes to `fresh`;
2. an ordinary (unmarked) seat session that left still gets D121's plain `not_member`, with no disposition.

Read first: `internal/membership/seat_join.go:20-73` (`resumeSeat`), `:77-86` (`seatOwnSession`), `:95-122` (`restartSeat`), `:130-159` (`freshEligible`), `:225-245` (`joinLaunch`'s resume principal check), `:352-356` (`bindSeat`); `internal/membership/join.go:589-592` (where the launch-bound rejoin calls `bindSeat`) and `:617` (its `ReplaceSession`); `internal/membership/seat_start.go:85-145` (the live refusal at `:91-101`, `restartSeat`'s call, the check-only return at `:138-141`), `:199-205` (`newStartDisposition`, KL-10); `internal/membership/seats.go:376-394` (`freshFence`, which also calls `seatOwnSession`).

## Subtasks

### T022 - `seatOwnSession` returns the marked session

In `seatOwnSession` (`seat_join.go:77-86`), extend the filter: a session also matches when `r.PendingAdoption != nil && session.ID == r.PendingAdoption.Session` (and it is on the seat's recorded conversation, project and role, as the existing predicate requires). Keep "exactly one, else not found". Both credential states match, so a departed `source`-marked session still reaches `freshEligible` and gets `fresh` (R-3).

This one change reaches all three callers with no edits of their own: `resumeSeat`, `joinLaunch`'s resume principal check (`:231-245`) and `freshFence` (`seats.go:376-394`). Verify each by a case in T025; edit none of them unless a case fails, and record why if you must.

Slice 2's invariant "a seat resumes only the session whose `seat` is that seat" is widened for the marked session only; write that in the function's comment.

### T023 - The launch-id waiver in `resumeSeat`

In `resumeSeat`'s intent loop (`seat_join.go:51-66`), today an intent qualifies only with `intent.LaunchID != nil` (`:54`). A hand-joined session never had a launch, so for the marked session **only** (`r.PendingAdoption != nil && session.ID == r.PendingAdoption.Session`) accept a joined intent without a launch id. Every other condition stays: joined state, same session, same scope, same origin and hat, and `seatPrincipal` passes.

Resume while the mark is `source` is not decided here; the guard in T024 refuses it.

### T024 - The source guard and departure first in `restartSeat`

In `restartSeat` (`seat_join.go:95-122`), keep the order exactly:
1. `resumeSeat` (live returns early, `:97-99`; `seat_start.go:91-101` has already refused a live conversation `session_live`).
2. `freshEligible` and the `recovery` / `fresh` switch (`:100-119`): **departure answers first**.
3. **Then** the source guard: if `r.PendingAdoption != nil && r.PendingAdoption.Credential == "source"`, refuse

   ```go
   contract.Refuse(contract.CodeCouldNotCheck).
       WithData(map[string]any{"reason": "provider_exit_unconfirmed"}).
       WithCommand("agent-bus start --seat " + r.ID + " --provider-exited")
   ```

   It adds no `disposition` value (D121's enum stays `fresh|recover`).
4. Otherwise return as today.

The guard sits before `seat.start`'s check-only return (`seat_start.go:138-141`) because `restartSeat` runs at `:115` area, so a check-only `seat.start` reports it too. WP08's CLI depends on that: confirm it with `source-guard-check-only`.

**Departure first in `freshEligible`** (`:130-159`): today a session that **left** is not fresh (`session.State != "retired"` returns `nil` at `:151-153`), so D121 answers it with plain `not_member` and null data. Add a clause **for the marked seat only**: `if seat.PendingAdoption != nil && seat.PendingAdoption.Session == session.ID && session.State == "left" { return []string{}, false, nil }`. About three lines. A deliberately removed session (`Retirement.Cause == "deliberate"`) and a rule retirement past the window are already fresh (`:154-158`); a rule-retired session that can still resume keeps the guard (data-model invariant, round-2 item 5).

`freshFence` (`seats.go:376-394`) calls `freshEligible` too, so the fenced fresh configure accepts the same left session and clears the mark (WP04 T019.4).

### T025 - The owning test: `TestAdoptedSeatRestart`, with the two ruled cases

Create `internal/membership/seat_adopt_restart_test.go` with `TestAdoptedSeatRestart`, the driver of vector `adopt-restart`, one subtest per case name (`entryCase` pattern, `occupancy_test.go:143-148`). Build marks through the real `seat.adopt` (WP04), not by writing records, so the test exercises the same path production does.

| Case | Risk guarded | Expect |
|---|---|---|
| `source-guard` | a resume starts a second provider beside a hand provider the bus can't see (FR-006) | mark `source`, session away: `seat.start` resume refused `could_not_check`, `data.reason: "provider_exit_unconfirmed"`, command `agent-bus start --seat S --provider-exited`; no reservation written |
| `source-guard-check-only` | the CLI's check-only ask can't see the guard (AD-4) | the same refusal with the check-only flag; nothing reserved |
| **`marked-left-fresh`** | **lead ruling 2026-12-24, part 1**: a marked seat whose hand session left has no way out (removal is refused while `seat`) | mark `source` or `seat`, session `left`: refused `not_member`, `data.disposition: "fresh"`, command `agent-bus start --seat S`; the guard is **not** reported; a following fenced fresh `seat.configure` (`expected_conversation`) succeeds and clears the mark |
| **`unmarked-left-not-member`** | **lead ruling 2026-12-24, part 2**: the D122 amendment leaks into ordinary seats and changes frozen D121 | an ordinary seat (no mark, `session.seat == S`) whose session left: refused `not_member` with **null data and no `disposition`**, exactly as before this mission |
| `marked-removed-fresh` | deliberate removal is not treated as departure | `fresh`, as D121 already gives |
| `rule-retired-keeps-guard` | a rule-retired session in its window is cut over without a declaration | mark `source`, rule-retired within the window: the source guard, not `fresh` |
| `seat-resumes-same-session` | adoption loses the identity (FR-007) | mark `seat`, session away: `seat.start` resume reserves a launch for the **same** session id, with no launch-id intent |
| `first-join-consumes-mark` | the mark outlives the seat taking over (FR-004) | the launch-bound join (`join.go:589-592`) with the seat profile's bearer binds the seat (`session.seat == S`, `bound_session == S`), clears `pending_adoption`, and rotates the credential once more (`join.go:617`) |

Write the two **bold** cases first and watch them fail for the stated reason (part 1 fails before T024's clause; part 2 must pass before and after: run it on the base to prove it pins today's behaviour, and say so in the commit).

Also add one line to the existing D121 restart test file if it has a left-session case (`seat_restart_test.go`), or rely on `unmarked-left-not-member`; do not duplicate.

KL-10 (after a fresh start on an adopted seat, `newStartDisposition` omits `fresh`, `seat_start.go:199-205`) is accepted: do not change `newStartDisposition`.

### T026 - Wiring check and markers

- Confirm with `-race` (`go test -race ./internal/membership -run 'TestAdoptedSeatRestart|TestSeatRestart'`) that nothing shares state across the transaction.
- Remove the "Expected red until WP05." marker for `adopt-restart`; run the slice-4 vectorgate.
- `entry-restart` (D121) must stay green with its expectations unchanged.

## Test strategy

`TestAdoptedSeatRestart` owns the adopted-seat restart rules at the membership layer, one subtest per vector case. The two ruled cases are mandatory. Slice 2's own `TestSeatRestartUsesMissionB` (`entry-restart`) is the regression check for unmarked seats; do not copy its cases. Estimate: about 30 non-test lines and about 120 test lines.

## Definition of Done

- The five changes in the Objective are in, in `seat_join.go` (and `seat_start.go` only if a case proves it needs a change).
- `TestAdoptedSeatRestart` passes with all eight cases, including `marked-left-fresh` and `unmarked-left-not-member`; `entry-restart` unchanged and green; the `adopt-restart` marker is removed.
- All gates in "Gates" pass; `membership` cap raised by the measured delta in the same commit if it grew.
- No file outside `owned_files` changed without an `add-history` rationale.

## Risks

- Putting the guard before the `fresh`/`recover` switch would refuse a departed adopted session forever (no way out). The ordering is the whole design; `marked-left-fresh` pins it.
- A left clause without the mark condition changes D121 for every seat; `unmarked-left-not-member` pins it.
- Widening `seatOwnSession` could let a seat resume a session that only its mark names while `source`; the guard is what prevents it (`source-guard`).

## Reviewer guidance

- Read `restartSeat` top to bottom and confirm the order: live → `fresh`/`recover` → source guard.
- Confirm the left clause is conditioned on the seat's mark naming that session.
- Security property (C-003): after the credential step, only the seat's launch profile holds a usable credential for that session, and nothing secret is ever returned, journaled, replayed or printed. This WP's share: no resume or launch proceeds while the hand profile still holds the usable credential (`source`).
- **Review bar:** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
- Review routing: Fable 5.2 builds; a different model (Opus) reviews. Record the model in the review record.

## Lean delivery posture (quote verbatim to any test author or reviewer)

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

## Gates (CI-faithful; run every command under `nice -n 19`)

These mirror `.github/workflows/ci.yml` (the `test` job's steps at `:39-71`, the slice-1 vector job at `:129-157`, the hosted steps at `:360-394`, and the slice-4 job at `:409-424`). Run them from the lane worktree root.

```bash
export GOTOOLCHAIN=local PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH
test -z "$(gofmt -l .)"                                   # ci.yml:39
nice -n 19 go build ./...                                 # ci.yml:41
nice -n 19 go vet ./...                                   # ci.yml:42
GOOS=windows nice -n 19 go vet ./... && GOOS=darwin nice -n 19 go vet ./...   # CI's matrix builds both
nice -n 19 go test -count=1 <the packages this WP touches>   # targeted first, red-first
nice -n 19 go test ./...                                  # ci.yml:43, untagged
nice -n 19 go test -count=1 -tags hostedintegration ./internal/contract                 # ci.yml:45
nice -n 19 go test -tags contractclock ./internal/api ./internal/contracttest/clockwire  # ci.yml:50
nice -n 19 go test -count=1 -tags hostedintegration ./internal/api ./internal/cli ./internal/install ./internal/hostedtransport/... ./internal/membership   # ci.yml:394
nice -n 19 go test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate   # ci.yml:59
nice -n 19 go test -count=1 -run '^TestMoves$' ./internal/contracttest/gates             # ci.yml:409
for d in slice-1 slice-5 slice-6 slice-4 slice-4a; do nice -n 19 go run ./cmd/contract-test validate docs/design/$d-contracts || break; done   # ci.yml:63-71
```

**Vector gate**, whenever a schema, vector, catalogue entry, store shape or frozen shape changes (WP01, WP03, and any WP that removes a pending marker). `vectorgate` takes one contracts directory per run:

```bash
W=$(mktemp -d)
nice -n 19 go build -tags contractclock -o "$W/agent-bus" ./cmd/agent-bus                                  # ci.yml:135
nice -n 19 go build -o "$W/agent-bus-release" ./cmd/agent-bus                                               # ci.yml:362
nice -n 19 go build -tags hostedintegration,contractclock -o "$W/agent-bus-tagged" ./cmd/agent-bus          # ci.yml:373
nice -n 19 go test -c -tags hostedintegration,contractclock -o "$W/hosted-integration.test" ./cmd/agent-bus # ci.yml:371
for pin in 7e40c52ca0e811e298ecc13864478b6ed42851e0:format2 218db5506eb0c79b94e8ec4179a0628713f6fe15:format4; do  # FORMAT2_PIN, FORMAT4_PIN (ci.yml:12-14)
  mkdir "$W/${pin#*:}-src" && git archive "${pin%%:*}" | tar -x -C "$W/${pin#*:}-src"
  (cd "$W/${pin#*:}-src" && nice -n 19 go build -o "$W/agent-bus-${pin#*:}" ./cmd/agent-bus)
done
nice -n 19 go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus" --secondary-bin "$W/agent-bus-format2" \
  --secondary-format4-bin "$W/agent-bus-format4" --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts
AGENT_BUS_4D_PRODUCT_BIN="$W/agent-bus-release" AGENT_BUS_4D_TEST_BIN="$W/hosted-integration.test" \
AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN="$W/agent-bus-tagged" AGENT_BUS_4D_CANDIDATE_BIN="$W/agent-bus" \
  nice -n 19 go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus" --secondary-bin "$W/agent-bus-format2" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps docs/design/slice-4-contracts
for d in slice-4a slice-5; do nice -n 19 go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus" \
  --secondary-bin "$W/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/$d-contracts || break; done
rm -rf "$W"
```

Each run must report `product failures (0)` and `harness gaps (0)`, except slice-4 cases whose `contract-tests.md` cell says "Expected red until WPnn." for a later WP. Report the counts. CI's slice-4 *base* gate (`ci.yml:412-416`) runs the pinned format-3 contracts and is not affected by this mission.

## Working rules (all WPs)

- **Tests red-first.** Write the owning test, watch it fail for the stated reason, then implement. Name the risk each test guards in a one-line comment.
- **Secrets.** No bearer, no SHA-256 of a bearer, and no source proof may reach a response, retry receipt, attempt record, journal, log, checkpoint, refusal data, test log line (`t.Log`, `t.Fatalf` with the value) or rendered output (C-003, NFR-001). Test fixtures that print a value print its name, never the value.
- **Out-of-map rule.** Stay inside `owned_files`. A file owned elsewhere gets only the smallest edit, recorded with `spec-kitty agent tasks add-history WP05 --note "<path and reason>"`.
- **Sanctioned shared edits** (no other WP owns these lines, so they need only the add-history note):
  - `internal/buildgate/gates_test.go`: raise the cap of a package this WP grew, **by exactly the measured delta**, with a reason comment naming this WP (`// seat-adoption WP05: measured +N for ...`), **in the same commit** as the growth (posture amendment). Measure with `nice -n 19 go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The `contract` budget is exact: set it to the measured value whenever `internal/contract` or the embedded contracts change.
  - Generated pins: `internal/contracttest/gates/testdata/freeze-rows.txt` (`go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`) and `slice4b-contract-pins.txt` (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), regenerated, never hand-edited, whenever this WP changes a file a freeze row or pin covers.
  - `docs/design/slice-4-contracts/contract-tests.md`: remove only the "Expected red until WP05." sentences that name this WP, once the driver test passes.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **The format number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8): 8, or 9 if mission agent-bus#354 merges first. Code reads `storage.CurrentFormat`; never write the literal outside the places data-model.md lists under "Where the format number appears".
- **Integration check.** Every new function and seam must be reached from a live entry point (an op in `seatOps()`, a CLI command row, or `seat add`'s handler `seatAdd` in `internal/install/seatadd.go:68`). Code reachable only from tests is a review rejection. Name the entry point in the commit message.

## Branch Strategy

- **Planning base**: `feat/seat-adoption`. **Merge target**: `feat/seat-adoption`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP05 --agent claude --mission seat-adoption-01MAHM91`
