---
work_package_id: WP09
title: Help, the deployment guide, and the NFR-001/NFR-002 secret scan
dependencies: [WP08]
requirement_refs:
- FR-010
- NFR-001
- NFR-002
- C-003
planning_base_branch: feat/seat-adoption
merge_target_branch: feat/seat-adoption
branch_strategy: Planning artifacts for this mission were generated on feat/seat-adoption. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-adoption unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-adoption-01MAHM91
base_commit: ef4ab3e69f13f133a51fbe165215b0b35c4c2391
created_at: '2026-12-24T14:37:14.298093+00:00'
subtasks: [T046, T047, T048, T049]
phase: Phase 6 - Docs and the scan
agent: claude
history:
- at: '2026-12-24T04:52:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent:
- internal/api/seat_adoption_acceptance_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/api/seat_adoption_acceptance_test.go
- internal/cli/help.go
- internal/cli/help_test.go
- docs/deployment.md
- docs/concepts.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP09 - Help, the deployment guide, and the NFR-001/NFR-002 secret scan

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-adoption-01MAHM91`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP09 --note "..."`.

---

## Objective

Two things that need the whole flow in place:
1. **FR-010**: `seat add` and `start` help, and the operator guide, describe adoption as a terminal seat with the credential handover (plan AD-7). The contract surfaces were corrected by WP01 (`surfaces.md`).
2. **NFR-001 and NFR-002**: one end-to-end test, on a real server with the real CLI, that scans every output of an adoption and its first start for the three bearers and proves exactly one profile holds a usable credential afterwards (plan IC-06; quickstart step 6; research R-2 scope decision, Recommended).

Scope of the scan (C-003 as Kent decided 2026-12-23, the narrow scope): the adopted session's bearers only: the **source** bearer, the staged **replacement**, and the bearer after the first launch-bound join rotates it (**post-join**, `membership/join.go:617`). The launch proof and the readiness challenge are slice-1 launch protocol, out of this scan, and parked in kentonium3/agent-bus#352.

Read first: `internal/api/continuity_acceptance_test.go` and `internal/api/seat_lifecycle_test.go` (real server plus `cli` in one test); `internal/api/reset_integration_test.go` (an api test importing `install`); `internal/cli/attempts.go:76-80` (`published`, the publication hook) and `:195-197` (settlement removes attempt files, so read them at publication); `internal/membership/sessions.go:242-246` (an ordinary authenticated call brings an away session back, so never probe the new copy with one before the first start); `identity/issuer.go:35` (`Authenticator.Lookup`, side-effect free in a read transaction).

## Subtasks

### T046 - Help text (FR-010)

- `internal/cli/help.go` notes (`:73` holds `seat.start`'s): add a `seat.add` note and extend `seat.start`'s:
  - `seat.add`: "With --conversation C --workspace W, adopts a hand-started session on this machine as a terminal seat with the same session id. Its credential moves to the seat's launch profile only with --provider-exited, after its provider has stopped; a live session is recorded and left running."
  - `seat.start`: add "--provider-exited finishes a pending adoption once the hand-started provider has stopped."
- `help_test.go`: one test that `agent-bus seat add --help` shows `--conversation`, `--workspace` and `--provider-exited` with the adoption sentence, and `start --help` shows `--provider-exited`. Risk: FR-010's no-op check ("the help test must find the adoption usage and the corrected text").

### T047 - The guide (FR-010)

- `docs/deployment.md`, section "Adding a seat with one command" (`:109`): a subsection "Adopting a hand-started session" with the command, the three outcomes (moved, pending with `provider_exit_unconfirmed`, pending with `session_live`), the `start --seat S --provider-exited` step, and the refusal table (R-5 rows an operator can hit: `choice_required`, `usage_invalid`, `workspace_missing`, `workspace_mismatch`, `credential_missing`, `state_conflict`, `session_live`, `could_not_check`), each with its next step. Say that stopping a hand provider does not end its lease: wait until `seat status` shows the session away (`membership/expiry.go:153`, quickstart step 3).
- `:154` says `seat add` never makes an attended seat: keep it true, and add that adoption makes a terminal seat (C-005: attended adoption is unchanged).
- `docs/concepts.md:20` ("Seat"): one clause that `seat add --conversation` adopts an existing session.
- State the security property once, in plain words: after the credential step only the seat's launch profile holds a usable credential for the session; nothing secret is printed.
- No IP addresses, host names, tokens or token paths.

### T048 - The scan harness (inside the test file)

In `internal/api/seat_adoption_acceptance_test.go`, a small collector, kept local to this file:
- **Server replies**: wrap the CLI client's transport (or the test server's handler) to record every response body, fresh and replayed.
- **Retry receipts and the server journal**: after the run, read the store's receipt and journal families in a read transaction (`storage/api.go:43-47`).
- **CLI attempt files at publication**: set the `published` hook (`attempts.go:76-80`) to copy every attempt file as it is published, because settlement removes them.
- **Files**: `provision.json`, `adoption-source.sha256`, both profiles' `bearers.json` (expected to hold bearers: check only *which* profile holds which), the wake file, the server log.
- **Renders**: the text and the JSON rendering of every CLI reply.
- **Credential probe without side effects**: `Authenticator.Lookup(tx, op.Session, bearer)` in a read transaction, reporting whether a bearer is accepted for the session, without the session gate (so an away session is not revived).
- The matcher searches each artefact for each bearer **and** its SHA-256 hex, and fails naming the artefact and the bearer's role ("replacement in provision.json"), never printing the value.

### T049 - The owning test: `TestAdoptionSecretScan`

Driver of vector `adopt-secret-scan`, one subtest per case name. Use the real server, `install`'s `seat add` and the CLI's `start` with the launcher's stub provider, as the existing acceptance tests do.

| Case | Risk | Expect |
|---|---|---|
| `pending-then-start` | a secret leaks on the deferred path (US2) | hand join; `seat add --conversation` without the flag (pending); session lapses away; `start --seat S --provider-exited`; first launch-bound join. 0 hits for source, replacement and post-join bearers across every artefact |
| `moved-then-start` | a secret leaks on the direct path (US1) | `seat add … --provider-exited` on an away session, then `start`: 0 hits |
| `lost-reply-rerun` | the lost-reply rerun journals or prints a bearer (FR-005) | drop the first `seat.adopt` reply after commit, rerun the same command: 0 hits, and no second `bearer_sha256` reached the server |
| `one-usable-credential` | two profiles hold usable credentials (NFR-002) | after the first start, `Lookup` accepts exactly one profile's copy for the session (the seat profile's post-join bearer); the default profile has no entry for C; the source bearer is refused |

Remove the "Expected red until WP09." marker for `adopt-secret-scan` once green. If the stub provider path cannot complete a launch-bound join in this package, stop and report: do not fake the join.

## Test strategy

`TestAdoptionSecretScan` is the only test of NFR-001 and NFR-002 end to end. It does not re-test any behaviour the earlier WPs own; it only scans what they produce. The help test is FR-010's no-op check. Estimate: about 25 non-test lines (help) and about 120 test lines (scan, research R-7) plus about 20 for the help test.

## Definition of Done

- Help and guide describe adoption; `help_test` passes.
- `TestAdoptionSecretScan` passes all four cases; its marker is removed; the slice-4 vectorgate is fully green (zero "Expected red" left in `seat-adoption.json`'s index rows).
- All gates pass; `cli` cap raised by the measured delta in the same commit if `help.go` grew it.
- No file outside `owned_files` changed without an `add-history` rationale.

## Risks

- A scan that misses the attempt files (removed at settlement) passes vacuously; read them at publication.
- Probing the new copy with an ordinary call before the first start revives the away session and makes `start` refuse `session_live` (quickstart step 4).

## Reviewer guidance

- Check the collector covers each artefact class in T048; a missing class is a finding (it would hide a leak).
- Mutate once by hand (not committed): put `bearer_sha256` into the `seat.adopt` reply and confirm the scan fails. Record that you did.
- Security property (C-003): after the credential step, only the seat's launch profile holds a usable credential for that session, and nothing secret is ever returned, journaled, replayed or printed. This WP is its end-to-end check.
- **Review bar:** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
- Review routing: Fable 5.2 builds; a different model (Opus) reviews, with the security lens named. Record the model in the review record.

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
- **Out-of-map rule.** Stay inside `owned_files`. A file owned elsewhere gets only the smallest edit, recorded with `spec-kitty agent tasks add-history WP09 --note "<path and reason>"`.
- **Sanctioned shared edits** (no other WP owns these lines, so they need only the add-history note):
  - `internal/buildgate/gates_test.go`: raise the cap of a package this WP grew, **by exactly the measured delta**, with a reason comment naming this WP (`// seat-adoption WP09: measured +N for ...`), **in the same commit** as the growth (posture amendment). Measure with `nice -n 19 go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The `contract` budget is exact: set it to the measured value whenever `internal/contract` or the embedded contracts change.
  - Generated pins: `internal/contracttest/gates/testdata/freeze-rows.txt` (`go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`) and `slice4b-contract-pins.txt` (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), regenerated, never hand-edited, whenever this WP changes a file a freeze row or pin covers.
  - `docs/design/slice-4-contracts/contract-tests.md`: remove only the "Expected red until WP09." sentences that name this WP, once the driver test passes.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **The format number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8): 8, or 9 if mission agent-bus#354 merges first. Code reads `storage.CurrentFormat`; never write the literal outside the places data-model.md lists under "Where the format number appears".
- **Integration check.** Every new function and seam must be reached from a live entry point (an op in `seatOps()`, a CLI command row, or `seat add`'s handler `seatAdd` in `internal/install/seatadd.go:68`). Code reachable only from tests is a review rejection. Name the entry point in the commit message.

## Branch Strategy

- **Planning base**: `feat/seat-adoption`. **Merge target**: `feat/seat-adoption`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP09 --agent claude --mission seat-adoption-01MAHM91`
