---
work_package_id: WP07
title: 'seat add --conversation: the adoption recipe, its checkpoint, and the FR-009 re-read'
dependencies: [WP04, WP06]
requirement_refs:
- FR-001
- FR-003
- FR-008
- FR-009
- NFR-003
- C-006
planning_base_branch: feat/seat-adoption
merge_target_branch: feat/seat-adoption
branch_strategy: Planning artifacts for this mission were generated on feat/seat-adoption. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-adoption unless the human explicitly redirects the landing branch.
subtasks: [T034, T035, T036, T037, T038, T039]
phase: Phase 5 - Commands
agent: claude
history:
- at: '2026-12-24T04:52:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/seatadopt_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/install/seatadd.go
- internal/install/seatadd_test.go
- internal/install/seatadd_recovery_test.go
- internal/install/seatadopt_test.go
- internal/cli/seat_add.go
- internal/cli/seat_add_test.go
- internal/cli/join.go
- internal/cli/join_test.go
- docs/design/slice-4-contracts/schemas/local/seat-provision.schema.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP07 - seat add --conversation: the adoption recipe, its checkpoint, and the FR-009 re-read

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-adoption-01MAHM91`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP07 --note "..."`.

---

## Objective

One operator command, `agent-bus seat add --project P --role R --conversation C --workspace W [--provider-exited] [--seat S]`, makes a hand-joined conversation a terminal seat with the same session id, and prints exactly one launch line (spec FR-001, FR-003, FR-008, FR-009; plan AD-1, AD-5 workspace rules, AD-6, IC-05; research R-5 table rows 1-4, R-6; data-model.md "`<seat dir>/provision.json`"; contract delta CD-5 and CD-12). Every `seat add`, new or adoption, also re-reads the seat before its final write and refuses to overwrite a different conversation (FR-009, the agent-bus#338 scope comment).

This WP is the first live caller of WP06's `Client.Adopt`. WP08 (start) reads the checkpoint this WP writes.

Read first: `internal/install/seatadd.go:30-46` (`seatProvision`), `:68-124` (`seatAdd`, `addSeat`: flag checks, the provision lock at `:118`, the launch-account refusal at `:108-111`), `:126-200` (`provisionSeat`: checkpoint, keys, `approved` answer at `:172-177`, `configure` key 0, wake at `:184`, final configure key 1 at `:194`), `:204-210` (`sameRecipe`), `:332-365` (`refused`, `configure`); `internal/install/wakeconfig.go:99` (`publishSeatWake`); `internal/cli/seat_add.go` (the command row); `internal/cli/join.go:152-166` (`workspaceReference`); `internal/install/seatadd_recovery_test.go` (the recovery fixtures to reuse).

## Subtasks

### T034 - The checkpoint: schema first, then the struct (CD-12)

1. `docs/design/slice-4-contracts/schemas/local/seat-provision.schema.json`: add `mode` (`new`|`adopt`), `adopt_session`, `provider_exited`, `outcome` (`{credential: moved|pending, reason, source_entry}`, bearer-free), `seat_profile_created`; `step` (`:61-67`) gains `adopted` and `promoted`; an `adopt` branch requires `workspace`, `adopt_session` and `conversation`. A checkpoint without `mode` is a new-seat recipe. The description says: never a bearer, a bearer's digest or the source proof.
2. `seatProvision` (`seatadd.go:30-46`) embeds `cli.AdoptCheckpoint` (WP06) so the JSON members are shared with `start`. A legacy file without `mode` reads as `mode: ""` ≡ new (finding 10); keep `omitempty` so a new-seat add writes the same bytes as today.
3. `sameRecipe` (`:204-210`) compares `mode`, `adopt_session` and `provider_exited` (and `conversation` for adopt: the requested C, not a generated one), and excludes `outcome`, `seat_profile_created` and `step`, as it excludes `Step` and `RetryKeys` today. So adopting C2 over a C1 checkpoint refuses `state_conflict`, and C1's result is never returned (US3 scenario 4).

### T035 - Flags, usage and the workspace checks (FR-003)

1. `internal/cli/seat_add.go`: grammar gains `[conversation:C] [provider-exited]`; the description adds one sentence on adoption (WP09 writes the full help text).
2. In `addSeat` (`:84-124`), with `--conversation`:
   - `--repo` too → `usage_invalid`, command `agent-bus seat add --help`;
   - no `--workspace` → `choice_required`, with the **exact** rerun as the command: every given argument plus `--workspace <path>`;
   - W not an existing directory → `workspace_missing`, `data.flag: "--workspace"`, command: the rerun with a corrected `--workspace`;
   - `C` must match the conversation-ref pattern, else `usage_invalid`.
3. `internal/cli/join.go:152-166`: `workspaceReference()` becomes `workspaceReference(dir string)` (current callers pass the working directory, unchanged behaviour), and an exported wrapper (`cli.WorkspaceReference(dir)`) lets install and WP08's start compute W's reference. About six lines.

### T036 - The adoption path in `provisionSeat` (FR-001, AD-6)

For `mode: adopt`, the steps are `resolved → adopted → promoted → approved` (no `requested`, no `workspace_ready`, no `seat.configure`: `seat.adopt` creates the seat with its workspace and approval, finding 5):

1. **resolved**: W is an existing directory (checked before the checkpoint, so a refusal writes nothing); `p.Conversation = C`; `p.Workspace = W`; generate both retry keys; `save("resolved")`.
2. **adopted**: call `client.Adopt` with the add form (seat configuration: project, role, machine, `backend: terminal`, `provider: claude_code`, autostart, workspace, `workspace_ref = cli.WorkspaceReference(W)`, operator profile, `role_approval: true`), `RetryKey: retry_keys[0]`, `ProviderExited` from the flag, and `save` bound to this checkpoint. `Adopt` reads the session and agent from the source entry for C. On acceptance (`moved` or `unchanged`), `save("adopted")`, then publish the wake configuration (`publishSeatWake(filepath.Join(dir, "wake.json"), C)`) **only now**, after acceptance.
3. **promoted** (`moved` only): `save("promoted")` after WP06's promotion and compare-delete.
4. **approved**: `save("approved")`; reply `ok` with `seatAddData` plus `adoption: {session, credential: moved|pending, reason, source_entry}` and exactly one launch line: `agent-bus start --seat S`, or `agent-bus start --seat S --provider-exited` when the outcome is pending with reason `provider_exit_unconfirmed`. For `session_live`, the launch line is the plain start and the text says the provider keeps running until it stops.
5. **Resume by step** (R-6): `resolved` → reconcile, then send; `adopted` with no outcome → reconcile; `adopted` with an outcome → finish cleanup, send nothing; `promoted` → compare-delete; `approved` → repeat the checkpointed answer (`:172-177`), sending nothing.

### T037 - Initial refusal and reruns (FR-008)

- A **definite refusal** of the first `seat.adopt` (for example `workspace_mismatch`, or `session_live` with the flag) wrote no seat. Under the provision lock, remove the candidate (WP06), `adoption-source.sha256`, the attempt and `provision.json`, so a corrected command starts a new checkpoint with new keys instead of failing `sameRecipe` (research R-2 "Initial refusal"). Forward the refusal unchanged (`refused`, `:332-342`), after WP06's screen.
- An **inconclusive** reply keeps everything; the same command again reconciles (WP06) and completes the same seat, with no second seat and no second credential.
- A rerun **with** `--provider-exited` of a finished add that was pending **without** it: refuse `state_conflict` with the command `agent-bus start --seat S --provider-exited` (the move belongs to `start`, `retry_keys[1]`). Say so in the reply text.
- `seat add`'s new-seat path is unchanged apart from T038.

### T038 - FR-009: re-read before the final write, for every `seat add`

1. Before the final write of a **resumed** add (new: the key-1 `seat.configure` at `:194`; adoption: the first `seat.adopt` send after `resolved`), read `seat status --seat S` with the operator credential and refuse `state_conflict` (command `agent-bus seat status --seat S`) when the seat's conversation is set and differs from the checkpoint's. This is the earlier, friendlier refusal.
2. The final write itself checks in its transaction (separate operator profiles hold separate provision locks, `cli/operator_profile.go:36`): the new-seat final `configure` (`:349-365`) sends `if_conversation: p.Conversation` (WP04), and `seat.adopt` checks "null or C" itself.
3. KL-7 (a client upgraded between a legacy add's final configure and its reply gets `retry_key_reused`, `internal/api/retry.go:64`) is accepted; add no handling.

### T039 - The owning test: `TestSeatAddAdoption`

`internal/install/seatadopt_test.go`, driver of vector `adopt-seat-add`, one subtest per case name. Reuse `seatadd_recovery_test.go`'s fixtures and fault points.

| Case | Risk | Expect |
|---|---|---|
| `adopt-moved` | the one command doesn't make a seat (FR-001) | with the flag, an away hand session: `ok`, `adoption.credential: moved`, one launch line, wake file for C, seat profile holds the entry, default profile doesn't |
| `adopt-pending` | a live or undeclared session is cut off (FR-006) | without the flag: `pending`, reason named, launch line names `--provider-exited` (away) or the plain start (live) |
| `missing-workspace` | the seat starts in the wrong place (FR-003) | `choice_required`, command is the exact rerun with `--workspace <path>` |
| `workspace-path-missing` (analyze fold, 2026-12-24) | a seat is recorded with a workspace that no longer exists (FR-003, edge case) | W is not an existing directory: `workspace_missing`, `data.flag: "--workspace"`, command is the rerun with a corrected `--workspace`; no checkpoint, nothing sent |
| `repo-with-conversation` | two workspace sources | `usage_invalid` |
| `initial-refusal-clean` | a refused adoption blocks the corrected command | `workspace_mismatch`: no checkpoint, no wake file, no candidate, no new child profile; the corrected command then succeeds |
| `rerun-same-seat` | an interrupted add makes a second seat or credential (FR-008) | crash after the server commits, rerun: same seat, one credential, `approved` |
| `other-conversation-refused` | adopting C2 returns C1's result (US3 scenario 4) | `state_conflict` |
| `legacy-checkpoint` | a part-way slice-1 add can't resume (finding 10) | a checkpoint with no `mode` resumes as a new-seat add |
| `interleaved-profile-refused` | a second operator profile's seat is overwritten (FR-009, US3 scenario 5) | another profile completed the seat with a different conversation: the resumed add refuses `state_conflict` and the seat keeps its conversation (both for new and for adoption) |
| `wake-after-acceptance` | a wake file is published for an adoption the server refused | no `wake.json` before `adopted` |

Remove the "Expected red until WP07." marker for `adopt-seat-add` once green. The existing `seatadd_test.go` and `seatadd_recovery_test.go` pass unchanged except where T038 adds `if_conversation` to an expected request body.

## Test strategy

`TestSeatAddAdoption` owns the command, recipe, checkpoint and FR-009 rules at the install layer. Handover internals are WP06's; the server's checks are WP04's. Must-cover cases: `initial-refusal-clean`, `rerun-same-seat`, `interleaved-profile-refused`. Estimate: about 105 non-test lines and about 180 test lines (research R-7).

## Definition of Done

- `seat add --conversation C --workspace W [--provider-exited]` produces the seat, the outcome and one launch line; all four refusals in T035 behave as stated.
- The checkpoint carries the adopt members (schema and struct), never a secret; resume works from every step; initial refusal cleans up.
- Every resumed `seat add` re-reads the seat, and the new-seat final configure sends `if_conversation`.
- `TestSeatAddAdoption` passes; its marker is removed; all gates pass; `install` and `cli` caps raised by the measured delta in the same commit; pins regenerated for the provision schema.
- No host script, unit or hand-kept file is added (C-006).
- No file outside `owned_files` changed without an `add-history` rationale.

## Risks

- Publishing wake before acceptance points a wake file at a conversation the seat never got.
- `sameRecipe` comparing `outcome` would refuse every rerun after the first reply.
- Changing `workspaceReference`'s behaviour for existing callers would break join's workspace checks; the signature change must be behaviour-neutral.

## Reviewer guidance

- Run the command by hand against the fake bus in the test and read the text and JSON output once: one launch line, no bearer.
- Security property (C-003): after the credential step, only the seat's launch profile holds a usable credential for that session, and nothing secret is ever returned, journaled, replayed or printed. This WP's share: `provision.json` and the reply carry no secret, and a refused adoption leaves no credential copy behind.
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
- **Out-of-map rule.** Stay inside `owned_files`. A file owned elsewhere gets only the smallest edit, recorded with `spec-kitty agent tasks add-history WP07 --note "<path and reason>"`.
- **Sanctioned shared edits** (no other WP owns these lines, so they need only the add-history note):
  - `internal/buildgate/gates_test.go`: raise the cap of a package this WP grew, **by exactly the measured delta**, with a reason comment naming this WP (`// seat-adoption WP07: measured +N for ...`), **in the same commit** as the growth (posture amendment). Measure with `nice -n 19 go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The `contract` budget is exact: set it to the measured value whenever `internal/contract` or the embedded contracts change.
  - Generated pins: `internal/contracttest/gates/testdata/freeze-rows.txt` (`go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`) and `slice4b-contract-pins.txt` (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), regenerated, never hand-edited, whenever this WP changes a file a freeze row or pin covers.
  - `docs/design/slice-4-contracts/contract-tests.md`: remove only the "Expected red until WP07." sentences that name this WP, once the driver test passes.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **The format number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8): 8, or 9 if mission agent-bus#354 merges first. Code reads `storage.CurrentFormat`; never write the literal outside the places data-model.md lists under "Where the format number appears".
- **Integration check.** Every new function and seam must be reached from a live entry point (an op in `seatOps()`, a CLI command row, or `seat add`'s handler `seatAdd` in `internal/install/seatadd.go:68`). Code reachable only from tests is a review rejection. Name the entry point in the commit message.

## Branch Strategy

- **Planning base**: `feat/seat-adoption`. **Merge target**: `feat/seat-adoption`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP07 --agent claude --mission seat-adoption-01MAHM91`
