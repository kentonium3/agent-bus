---
work_package_id: WP08
title: 'Client: start --seat finishes a pending adoption; attempt replay and discard hand off'
dependencies: [WP05, WP07]
requirement_refs:
- FR-006
- FR-007
- FR-008
- NFR-003
planning_base_branch: feat/seat-adoption
merge_target_branch: feat/seat-adoption
branch_strategy: Planning artifacts for this mission were generated on feat/seat-adoption. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-adoption unless the human explicitly redirects the landing branch.
subtasks: [T040, T041, T042, T043, T044, T045]
phase: Phase 5 - Commands
agent: claude
history:
- at: '2026-12-24T04:52:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/adopt_start.go
- internal/cli/adopt_start_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/adopt_start.go
- internal/cli/adopt_start_test.go
- internal/cli/start_decision.go
- internal/cli/start_decision_test.go
- internal/cli/seat_attempt.go
- internal/cli/seat_attempt_test.go
- internal/cli/recovery.go
- internal/cli/recovery_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP08 - Client: start --seat finishes a pending adoption; attempt replay and discard hand off

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-adoption-01MAHM91`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP08 --note "..."`.

---

## Objective

`start --seat S [--provider-exited]` finishes an adoption that `seat add` left pending, and then restarts the seat through slice 2's path with the same session id. `attempt replay` and `attempt discard` of a `seat.adopt` hand off to the seat flow under the provision lock (plan AD-4 "Where the start guard sits", AD-6, IC-04's 2026-12-24 revision; research R-2 step 0 "Discard", R-4 "Departure first, as built" and "`start --seat S`"; quickstart steps 2-4; contract delta CD-4).

The server decides; the CLI follows (slice 2's rule, `cli/start_decision.go:366-409`). In particular **departure first is the server's** (WP05): the CLI never routes a departed session itself, it asks with a check-only `seat.start` and follows the answer.

This WP runs after WP07 because it reads the checkpoint `seat add --conversation` writes (`retry_keys[1]`, `workspace`, `conversation`, and WP06's `AdoptCheckpoint` members), and after WP05 because it relies on the server's guard and `fresh` answers.

Read first: `internal/cli/start_decision.go:44-77` (`decideStart`, the live-adoption row at `:72-74`), `:122-231` (`planStart`; the live-adoption refusal at `:174-176`; `--new` refusal at `:168-171`), `:266-284` (`freshStart`), `:373-409` (`refusedResume`); `internal/cli/seat_attempt.go:98-108` (the pinned reference), `:407-420` (`askDisposition`, the check-only ask); `internal/cli/recovery.go:93-120` (discard at `:95-100`, the hosted `seat.start` replay hand-off at `:113-118`); WP06's `Client.Adopt` and `AdoptCheckpoint` (`internal/cli/adopt.go`).

## Subtasks

### T040 - Read the checkpoint from `start` (`adopt_start.go`)

`internal/cli` cannot import `internal/install` (install imports cli). So `adopt_start.go` reads `<seat dir>/provision.json` (`Local.SeatDir`, `cli/operator_profile.go:36`) itself, **read-only except for the outcome**:
- take the provision lock first (`platform.Lock(filepath.Join(dir, "provision.lock"))`, the same file `install/seatadd.go:118` locks), so `seat add` and `start` never interleave (lock order: provision → attempt → one bearer store at a time);
- decode only the members it needs: `mode`, `adopt_session`, `provider_exited`, `conversation`, `workspace`, `retry_keys`, `step`, `outcome`, `seat_profile_created` (names fixed by WP07's `seat-provision.schema.json`);
- write back only `outcome` (and `seat_profile_created` if WP06's restore needs it), with a read-modify-write that keeps every other member byte-for-byte (decode into `map[string]json.RawMessage`, replace the members, `platform.WriteAtomic(..., 0600)`).
- A seat with no `provision.json`, or `mode` not `adopt`, has no adoption to finish: `start` is unchanged.

### T041 - `start` with a `source` mark: ask first, then the deferred move

In `planStart` (or the function it calls before any key or reservation exists), when the seat view's `adoption` is `{session: S, credential: "source"}`:

1. **Live**: the existing branch already refuses `session_live` with the plain command (`decideStart` `:72-74` and `planStart` `:174-176`). Keep it; it fires because the seat view's session state is the hand session's (WP04 T020.2). `--provider-exited` does not change this.
2. **Reconcile first**: under the provision lock, if a staged `adoption` candidate exists for either pinned attempt (`retry_keys[0]` from `seat add`, `retry_keys[1]` from an earlier start), run WP06's reconcile for it **before** interpreting `--provider-exited`. A committed move from a lost reply is promoted, never refused as "flag on a moved seat". This also runs before `initializeProfile` (research R-4, last bullet).
3. **Ask**: send a check-only `seat.start` (`askDisposition`'s pattern, `seat_attempt.go:407-420`: no reservation, no local attempt).
   - `fresh` or `recover`: follow it through `refusedResume` exactly as slice 2 does. A departed marked session gets `fresh` from the server (WP05), and the fenced fresh configure clears the mark (WP04).
   - the guard (`could_not_check`, `data.reason: "provider_exit_unconfirmed"`) **without** `--provider-exited`: return that refusal as it is, with its command `agent-bus start --seat S --provider-exited`. Nothing reserved, nothing staged.
   - the guard **with** `--provider-exited`: run `Client.Adopt` in the **deferred form** with `RetryKey: retry_keys[1]`, `ProviderExited: true` and `WorkspaceRef` recomputed from the checkpoint's `workspace` (WP07 makes `workspaceReference` take a directory). On a verified `moved`, re-read the seat and continue into the ordinary resume start; on anything else, return the outcome and stop.
4. **The flag elsewhere** (R-4): `--provider-exited` on a seat with no mark, or with a local dispatch journal (`startEvidence`, `:104-116`), refuses `state_conflict` naming the plain `agent-bus start --seat S`. On a seat whose mark is already `seat`, the flag is satisfied and ignored.
5. Grammar: `seat.start` gains `[provider-exited]`. The `define("seat.start", ...)` row is at `internal/cli/seat.go:24` (owned by WP06): make that one-line edit as a recorded out-of-map change.

### T042 - `start` with a `seat` mark: the first start resumes

With `adoption.credential == "seat"`, `start --seat S` is an ordinary resume: the seat profile holds the promoted session entry (WP06), `checkLaunchProfile`'s resume rule passes (`launch_child.go:148-159`, base agent equal, an entry for C), the server resumes the marked session (WP05), and attach sends the launch-bound join first (`wake/supervisor.go:140-147`), which consumes the mark. Change nothing in that path unless a test shows a refusal; if one does, record the exact refusal and stop for the orchestrator rather than widening the path.

The CLI prints `identity_resumed` as today. KL-10 (no `disposition: "fresh"` after a fresh start on an adopted seat) is accepted.

### T043 - `attempt replay` and `attempt discard` of a `seat.adopt`

In `recovery.go`:
- **Replay** (`:113-118` pattern): an attempt whose operation is `seat.adopt` releases the attempt lock and hands off to the seat flow (`seat add` recovery if the attempt's key is `retry_keys[0]`, the deferred move if `[1]`), which takes the provision lock first. Replay is **receipt-only**: it presents the candidate and, for a flagged body, nothing else (WP06's source-retry rule; no fresh declaration comes from `attempt replay`).
- **Discard** (`:95-100`): before the generic discard can erase the record, hand off under the provision lock. Read `seat status --seat S`: if the mark is `seat` for S, refuse `state_conflict`, command `agent-bus start --seat S` (the seat profile holds the only usable credential). Otherwise drop the candidate and the attempt (and restore an absent profile, WP06).

### T044 - The owning test: `TestAdoptRecoveryAndStart`

`internal/cli/adopt_start_test.go`, driver of vector `adopt-recovery-start`, one subtest per case name. Use a checkpoint written by the real `seat add --conversation` flow where the test package allows it; otherwise write the checkpoint in the exact schema shape and say so in a comment.

| Case | Risk | Expect |
|---|---|---|
| `replay-hand-off` | replay bypasses the provision lock and races `seat add` | `attempt replay <ref>` of a `seat.adopt` takes the provision lock and settles through the seat flow; a flagged body presents no source bearer |
| `discard-hand-off` | discard erases a recoverable candidate without cleanup | mark not `seat`: candidate and attempt dropped, created profile removed |
| `discard-refused-when-moved` | discard strands the only usable credential | mark `seat`: `state_conflict`, command `agent-bus start --seat S` |
| `start-live-refused` | start runs a second provider beside a live hand provider (US2) | `session_live`, plain command; with `--provider-exited` too |
| `start-guard-names-flag` | an away hand session is cut over without a declaration (FR-006) | `could_not_check`, reason `provider_exit_unconfirmed`, command `agent-bus start --seat S --provider-exited`; nothing reserved, nothing staged |
| `start-deferred-move` | the deferred move uses `seat add`'s key, or the start never continues (FR-007) | with the flag: one `seat.adopt` with `retry_keys[1]`, then a resume start of the same session id |
| `start-deferred-lost-reply` | a lost deferred reply is refused as "flag on a moved seat" | rerun with the flag reconciles first and continues |
| `start-fresh-on-departure` | the CLI computes departure itself, or follows the guard over `fresh` | the hand session left: the check-only answer is `fresh`; `freshStart` runs; the mark is cleared server-side |
| `start-after-moved` | a seat whose move already ran asks for the flag again (NFR-003) | mark `seat`: plain `start --seat S` resumes; no `seat.adopt` sent |
| `flag-refused-launch-record` (analyze fold, 2026-12-24) | the flag bypasses a launch fence (D2(a), edge case) | `--provider-exited` on a seat with a local dispatch journal (`startEvidence`): `state_conflict`, command the plain `agent-bus start --seat S`; no `seat.adopt` sent, nothing reserved |

Remove the "Expected red until WP08." marker for `adopt-recovery-start` once green. Run the existing `TestStartSeatModeDecision` (`entry-mode`) unchanged.

### T045 - Step count and the help line check (NFR-003)

In the same test file, one test that walks US2's sequence with the fake bus: `seat add` (pending) → `start` (guard) → `start --provider-exited` (moved and resumed): exactly one operator command plus `start --seat S` and one `--provider-exited` rerun, and no file written by hand. This is NFR-003's owning test.

## Test strategy

`TestAdoptRecoveryAndStart` owns the command-level rules for `start`, `attempt replay` and `attempt discard` on an adopted seat. The handover itself (stage, screen, promote, reconcile) is WP06's test; the server's answers are WP04's and WP05's. Must-cover security cases: `discard-refused-when-moved`, `replay-hand-off` (no source bearer on a flagged replay), `start-guard-names-flag`. Estimate: about 165 non-test lines and about 330 test lines (research R-7: durable recovery 120 and start 45; tests 230 and 100).

## Definition of Done

- `start --seat S` on a `source` seat refuses live, names the flag when away, moves and resumes with the flag, and follows `fresh` for a departed session; on a `seat` seat it resumes plainly.
- `attempt replay|discard` of `seat.adopt` hand off under the provision lock with the rules above.
- `TestAdoptRecoveryAndStart` and the NFR-003 walk pass; `entry-mode` unchanged; the marker is removed; all gates pass; `cli` cap raised by the measured delta in the same commit.
- No file outside `owned_files` changed without an `add-history` rationale (the `seat.go:24` grammar line is the expected one).

## Risks

- Interpreting `--provider-exited` before reconciling turns a lost reply into a refusal of the seat's own committed move.
- A replay that presents the source bearer for a flagged body bypasses the fresh-declaration rule.
- Writing `provision.json` whole from `cli` would drop install's members; only the outcome is written back.

## Reviewer guidance

- Confirm the order in `start`: live refusal → provision lock → reconcile → check-only ask → follow `fresh`/`recover` → guard → deferred move only with the flag.
- Security property (C-003): after the credential step, only the seat's launch profile holds a usable credential for that session, and nothing secret is ever returned, journaled, replayed or printed. This WP's share: no path presents the source bearer without a fresh declaration, and discard never strands the moved credential.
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
- **Out-of-map rule.** Stay inside `owned_files`. A file owned elsewhere gets only the smallest edit, recorded with `spec-kitty agent tasks add-history WP08 --note "<path and reason>"`.
- **Sanctioned shared edits** (no other WP owns these lines, so they need only the add-history note):
  - `internal/buildgate/gates_test.go`: raise the cap of a package this WP grew, **by exactly the measured delta**, with a reason comment naming this WP (`// seat-adoption WP08: measured +N for ...`), **in the same commit** as the growth (posture amendment). Measure with `nice -n 19 go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The `contract` budget is exact: set it to the measured value whenever `internal/contract` or the embedded contracts change.
  - Generated pins: `internal/contracttest/gates/testdata/freeze-rows.txt` (`go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`) and `slice4b-contract-pins.txt` (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), regenerated, never hand-edited, whenever this WP changes a file a freeze row or pin covers.
  - `docs/design/slice-4-contracts/contract-tests.md`: remove only the "Expected red until WP08." sentences that name this WP, once the driver test passes.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **The format number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8): 8, or 9 if mission agent-bus#354 merges first. Code reads `storage.CurrentFormat`; never write the literal outside the places data-model.md lists under "Where the format number appears".
- **Integration check.** Every new function and seam must be reached from a live entry point (an op in `seatOps()`, a CLI command row, or `seat add`'s handler `seatAdd` in `internal/install/seatadd.go:68`). Code reachable only from tests is a review rejection. Name the entry point in the commit message.

## Branch Strategy

- **Planning base**: `feat/seat-adoption`. **Merge target**: `feat/seat-adoption`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP08 --agent claude --mission seat-adoption-01MAHM91`
