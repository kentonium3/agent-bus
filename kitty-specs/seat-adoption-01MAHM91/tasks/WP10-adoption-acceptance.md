---
work_package_id: WP10
title: Adoption acceptance on a scratch bus (Office4) and the lean audit
dependencies:
- WP09
requirement_refs:
- SC-001
- SC-002
- SC-003
- NFR-003
- NFR-004
- C-001
- C-002
- C-003
- C-006
planning_base_branch: feat/seat-adoption
merge_target_branch: feat/seat-adoption
branch_strategy: Planning artifacts for this mission were generated on feat/seat-adoption. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-adoption unless the human explicitly redirects the landing branch.
subtasks:
- T050
- T051
- T052
- T053
phase: Phase 7 - Acceptance
history:
- at: '2026-12-24T04:52:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/acceptance/
create_intent:
- docs/acceptance/seat-adoption-stage-a.md
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/acceptance/seat-adoption-stage-a.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP10 - Adoption acceptance on a scratch bus (Office4) and the lean audit

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-adoption-01MAHM91`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP10 --note "..."`.

---

## Objective

Prove adoption live on a scratch bus on Office4, terminal backend, Linux (C-001), following `quickstart.md` steps 1 to 6, and record the measured line counts against the plan (NFR-004). Adoption ships from here. This WP writes one document and no code.

**Operator rules for the live run** (the standing Go-only isolated live-check go, Kent 2026-12-12, covers this):
- An **isolated scratch root, hat and ports only**. Never the live controller, the live bus root, `client.json`, systemd units or the live pointer. Never open `~/.local/share/agent-bus` or `~/agent-bus-go`.
- Open, print or copy no credential file by hand. Check credentials only through bus commands (`seat status`, a refused call with the old copy).
- Run builds and repeat work with `nice -n 19`.
- One HOME for every command. Pin `--terminal-program` to the absolute tmux path (agent-bus#329).

## Subtasks

### T050 - Scratch bus setup

- Build `agent-bus` from this branch's merged tip (`nice -n 19 go build -o "$W/agent-bus" ./cmd/agent-bus`, with the toolchain export from "Gates"). Record the commit SHA and the build's provenance (the SHA, not a version string).
- Follow the slice-1 Stage A sheet's setup steps (baseline, scratch root, controller, profiles, project with a worker role, lead enrol), as slice 2's run did (`docs/acceptance/seat-restart-stage-a.md`). Record the store format the binary wrote (`storage.CurrentFormat`, 8 or 9 by lead ruling m-yx340ybl69mlptj1qt4co2ehx8).
- Confirm nothing outside the Go binary was added or needed: no host script, unit or hand-kept file (C-006).

### T051 - Quickstart steps 1 to 6

Run each step exactly as `quickstart.md` says. For every step record: the command (with placeholders for paths), the session id before and after, the seat's `adoption` from `seat status`, the code and reason of each reply, and pass or fail.

| Step | What it proves | Pass when |
|---|---|---|
| 1 Hand join | the input | a session on C from the default profile, provider acknowledging |
| 2 Live adoption (US2) | SC-003, FR-006 | `seat add --conversation C --workspace W`: `adoption.credential: pending`, reason `session_live`, one launch line; the provider keeps answering a work item sent to it; `start --seat <slug>` refuses `session_live` |
| 3 Stop and finish | FR-006, FR-007, SC-001 | after the provider stops and the session is **observed away**: `start --seat <slug>` without the flag refuses `could_not_check`, reason `provider_exit_unconfirmed`, and reserves nothing; `start --seat <slug> --provider-exited` resumes the **same session id**, the seat reaches enrolled, and the old profile's copy is refused with the credential-recovery step |
| 4 Stopped adoption (US1) | FR-001, SC-001, NFR-003 | `seat add … --seat P-R-stopped --provider-exited`: `moved`; before the first start check only the old copy (refused) and `seat status` (`adoption.credential: seat`); then `start --seat P-R-stopped` resumes the same session id |
| 5 Lost reply (US3) | FR-008 | the release binary has no fault injection. Record that this step is covered by the owning Go tests, naming them and their results on this tip: `TestSeatAdoptClient/lost-reply-staged-first`, `TestSeatAddAdoption/rerun-same-seat`, `TestAdoptionSecretScan/lost-reply-rerun` |
| 6 Secret scan (NFR-001, NFR-002, SC-002) (analyze fold, 2026-12-24) | C-003 | A release build gives no way to record a bearer from the run's own client outputs, because no client output prints a bearer or `bearer_sha256` by design. The live check therefore opens no credential file and relies on the digests the CLI already prints. Save every reply (`--json`) the run produces. Then scan those replies, `provision.json` and the other seat-dir files, any attempt files still present, the server log and the scratch root's journal export for 64-hex strings. Every hit must equal a digest the run's own outputs printed (each `adoption.candidate` tag, and other non-credential digests the replies carry), except `adoption-source.sha256`. That file is a digest of the source entry's JSON, not of a bearer (data-model.md); exclude it by name and check only that it holds exactly one 64-hex line. Any other 64-hex string fails the step, and its location is recorded; print counts and locations, never values. Expect 0 unexplained hits. Then run one ordinary command from each profile after the first start: exactly one is accepted (the old copy gets `unauthenticated`). Attempt files at publication are covered by the Go tests, not here, because the release build has no publication hook. **The full bearer scan, for the source bearer, the replacement and the post-join bearer, is WP09's `TestAdoptionSecretScan`.** Record its result on this tip as SC-002's bearer evidence |

Teardown follows the Stage A sheet. Record that the scratch root is gone and nothing live was touched.

### T052 - Lean audit (NFR-004, posture item 6)

- Measure non-test Go lines added per package against the mission base (`git diff --numstat <base>..HEAD -- '*.go' ':!*_test.go'`, grouped by package), and test lines likewise.
- Compare with plan R-7: about 925 non-test (api 58, membership 225 + configure 25, storage 35, cli flow 285 + recovery 120 + start 45, seat add 105, help 25) and about 1,930 test lines. Within +20% passes; otherwise record each overrun with its reason (NFR-004).
- List any machinery that no normal-use path or test reaches, and propose cutting it (one line each).
- Confirm every cap change in `internal/buildgate/gates_test.go` was made by the measured delta with its WP named (`git log -p -- internal/buildgate/gates_test.go`).

### T053 - The run record

Write `docs/acceptance/seat-adoption-stage-a.md` (model: `docs/acceptance/seat-restart-stage-a.md`):
- the steps table with codes, session ids (they are not secrets), times and the binary SHA;
- the measured line counts against R-7 and the verdict;
- known limits KL-1 to KL-11 from plan.md, one line each, unchanged in substance;
- the C-003 scope as decided (adopted session's bearers; launch proof and readiness challenge parked in kentonium3/agent-bus#352);
- the review models used for each WP (from the review records), and any same-model review flagged as degraded.
No IP addresses, tailnet names, tokens or token paths.

## Test strategy

No new test. The live run is the acceptance of SC-001 to SC-003 and NFR-003; NFR-001 and NFR-002 are owned by `TestAdoptionSecretScan` (WP09) and spot-checked live. Step 5's lost reply is owned by the Go tests named in T051.

## Definition of Done

- Steps 1-4 and 6 pass live; step 5 is recorded against its Go tests.
- The lean audit is recorded, with overruns explained.
- The run record is committed; the scratch bus torn down; nothing live touched.
- The full gate list in "Gates" passes on the merged tip; record vectorgate's counts.

## Risks

- Stopping a hand provider does not end its lease; step 3 must wait for the observed lapse (`membership/expiry.go:153`), or `start` correctly refuses `session_live`.
- Any authenticated probe with the seat profile's new copy before the first start revives the away session (quickstart step 4).

## Reviewer guidance

- Every step has evidence; step 5's substitution is stated, not hidden.
- The record carries no secret and no host detail.
- Security property (C-003): after the credential step, only the seat's launch profile holds a usable credential for that session, and nothing secret is ever returned, journaled, replayed or printed. Step 6 and `TestAdoptionSecretScan` are its evidence.
- **Review bar:** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
- Review routing: Fable 5.2 runs; a different model (Opus) reviews. Record the model in the review record.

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
- **Out-of-map rule.** Stay inside `owned_files`. A file owned elsewhere gets only the smallest edit, recorded with `spec-kitty agent tasks add-history WP10 --note "<path and reason>"`.
- **Sanctioned shared edits** (no other WP owns these lines, so they need only the add-history note):
  - `internal/buildgate/gates_test.go`: raise the cap of a package this WP grew, **by exactly the measured delta**, with a reason comment naming this WP (`// seat-adoption WP10: measured +N for ...`), **in the same commit** as the growth (posture amendment). Measure with `nice -n 19 go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The `contract` budget is exact: set it to the measured value whenever `internal/contract` or the embedded contracts change.
  - Generated pins: `internal/contracttest/gates/testdata/freeze-rows.txt` (`go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`) and `slice4b-contract-pins.txt` (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), regenerated, never hand-edited, whenever this WP changes a file a freeze row or pin covers.
  - `docs/design/slice-4-contracts/contract-tests.md`: remove only the "Expected red until WP10." sentences that name this WP, once the driver test passes.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **The format number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8): 8, or 9 if mission agent-bus#354 merges first. Code reads `storage.CurrentFormat`; never write the literal outside the places data-model.md lists under "Where the format number appears".
- **Integration check.** Every new function and seam must be reached from a live entry point (an op in `seatOps()`, a CLI command row, or `seat add`'s handler `seatAdd` in `internal/install/seatadd.go:68`). Code reachable only from tests is a review rejection. Name the entry point in the commit message.

## Branch Strategy

- **Planning base**: `feat/seat-adoption`. **Merge target**: `feat/seat-adoption`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP10 --agent claude --mission seat-adoption-01MAHM91`
