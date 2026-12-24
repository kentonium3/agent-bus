---
work_package_id: WP02
title: 'A second credential on one request: the session subject header'
dependencies: [WP01]
requirement_refs:
- FR-002
- FR-005
- NFR-001
- C-003
planning_base_branch: feat/seat-adoption
merge_target_branch: feat/seat-adoption
branch_strategy: Planning artifacts for this mission were generated on feat/seat-adoption. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-adoption unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-adoption-01MAHM91
base_commit: f4823e93101a74abb9b1f7577c29c51abf42542a
created_at: '2026-12-24T06:47:09.206113+00:00'
subtasks: [T007, T008, T009, T010, T011]
phase: Phase 2 - Server foundations
agent: claude
history:
- at: '2026-12-24T04:52:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent:
- internal/api/session_subject_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/contract/intent.go
- internal/api/intake.go
- internal/api/pipeline.go
- internal/api/op/op.go
- internal/api/op/op_test.go
- internal/api/session_subject_test.go
- internal/cli/transport.go
- internal/cli/transport_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 - A second credential on one request: the session subject header

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-adoption-01MAHM91`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP02 --note "..."`.

---

## Objective

Let one operation authenticate the operator **and** prove possession of a session's current bearer, with the session bearer never reaching a journal, a receipt or its digest (plan AD-2 "Why a second header", IC-02; research R-2 step 5 "Authentication order"; contract delta CD-2, frozen by WP01 in `contract-standard.md`).

Today the pipeline accepts exactly one `Authorization` value (`internal/api/pipeline.go:274-280`), and the only extra request header is the check-only flag (`internal/contract/intent.go:12`, read at `internal/api/intake.go:32`, sent at `internal/cli/transport.go:86`). Headers reach neither the client attempt journal (it stores bodies, `cli/attempts.go:41-45, 486-495`) nor the server journal (`storage/api.go:43-47`). That is why the second credential is a header.

This WP builds the mechanism only. `seat.adopt` (WP04) is its one user; here an operation opts in with a declaration, and the tests use a test-only operation (`api/pipeline_test.go:209` shows `app.Ops = []op.Op{operation}`).

## Subtasks

### T007 - The header name and intake

- `internal/contract/intent.go`: add `const SessionAuthorizationHeader = "Agent-Bus-Session-Authorization"` beside `SeatStartCheckOnlyHeader` (`:12`), with a one-line comment: "carries a session's current bearer as a subject proof; never journaled".
- `internal/api/intake.go` `requestInput` (`:25-40`): add `sessionAuthorization []string`, read with `r.Header.Values(contract.SessionAuthorizationHeader)` so the pipeline can count values (two values must refuse, not pick one).
- Nothing else in intake reads or logs it. Check that the request logger (`api/observe.go`) logs no request header values; if it logs headers, exclude this one and say so in `add-history`.

### T008 - Declaring a session subject

- `internal/api/op/op.go` `Op` (`:99`): add `SessionSubject bool // the request proves a session's current bearer in SessionAuthorizationHeader`.
- `Call` (`:38`): add `Subject *Principal // set only for SessionSubject operations, after both credentials authenticate`.
- `op_test.go`: if the package has a table of `Op` field invariants, extend it; otherwise add nothing here.

### T009 - Authentication order in the pipeline

In `internal/api/pipeline.go` `authorize` (`:250`):

1. After the operator principal authenticates as today (`:272-295`), and only when `operation.SessionSubject`:
   - require exactly one `sessionAuthorization` value with scheme `Bearer` and `bearerSyntax` (`:276-278`); anything else is `unauthenticated` with `WWW-Authenticate: Bearer`;
   - resolve it with `h.app.Authenticator.Lookup(call.Tx, op.Session, secret)` (`identity/issuer.go:35`). `Lookup` also returns operator, base and registration kinds (`issuer.go:75-80`): anything but `op.Session` is `unauthenticated`;
   - **never** call `SessionGate.Authorize` for the subject (`:351`): it would bring an away session back in place (`membership/sessions.go:242-246`), which is exactly what adoption must not do;
   - set `call.Subject`.
2. A failure of either credential counts toward lockout, as today (`updateLockout`, `:253-266`); use the session-kind lockout key (`identity.LockoutKey(input.peer, op.Session)`) for a subject failure, so the operator's own counter is not the only one.
3. `clearFailures` (`:303-315`, called at `:340-344`) runs only after **both** pass for a `SessionSubject` operation.
4. The subject's agent and session must equal the body's `agent` and `session` members. Do this check before `findRetry` can serve a saved receipt (`:458-466`), so a replay never answers a caller that proved a different session. If the raw body is not yet decoded at that point, decode just those two members from `call.Body`; a mismatch is `unauthenticated`.
5. Operations without `SessionSubject` must ignore the header entirely, and a `SessionSubject` operation must never accept the subject in `Authorization`.

### T010 - The client transport sends it

- `internal/cli/transport.go` `request` (`:34-40`): add `sessionBearer string`. When non-empty, set `httpReq.Header.Set(contract.SessionAuthorizationHeader, "Bearer "+req.sessionBearer)` next to `:80-86`.
- The field must never be copied into an attempt record, a journal or a log line. `request` is built from `attemptIntent` in `attempts.go:504-505`; WP06 adds the caller that fills `sessionBearer` from memory, not from the intent. Add a comment on the field saying so.
- `transport_test.go`: one test that the header is on the wire and that the serialized request body does not contain the bearer.

### T011 - The owning test: `TestSeatAdoptSessionCredential`

Create `internal/api/session_subject_test.go` with `TestSeatAdoptSessionCredential`, the driver of vector `adopt-session-credential` (WP01, `internal/contracttest/run/seat_entry.go`). Use a keyed test-only operation with `Bearers: op.Operator, SessionSubject: true` and a body `{schema_version, agent, session}`. One subtest per vector case, each with a comment naming its risk:

| Case | Risk guarded | Expect |
|---|---|---|
| `digest-as-credential` | round-2 finding 4: a digest accepted as proof | `unauthenticated`; SHA-256(bearer) in the header is refused |
| `no-subject` | operator alone adopts another agent's session | `unauthenticated` |
| `two-subjects` | the pipeline picks one of two values | `unauthenticated` |
| `base-in-subject`, `operator-in-subject` | a non-session credential stands in for possession | `unauthenticated` |
| `other-session` | a bearer of session X proves session Y | `unauthenticated` |
| `no-receipt-before-subject` | a saved receipt is served to a caller without the subject | first call OK with key K; replay with K and a wrong subject is `unauthenticated`, and the saved data is not returned |
| `away-not-revived` | subject lookup brings an away session back | an away session's bearer authenticates; its stored state is still `away` after the call |
| `failures-clear-after-both` | a good operator clears counters while the subject fails | after N subject failures, one call with a good operator and a bad subject leaves the counter non-zero |

Name each subtest exactly as its vector case: the runner runs `-run ^TestSeatAdoptSessionCredential$` and checks one passing subtest per case name (`internal/contracttest/run/seat_entry.go:57-67`). Follow `TestSeatEntryAdmission`'s `entryCase` pattern (`internal/membership/occupancy_test.go:143-148`). Remove the "Expected red until WP02." marker for `adopt-session-credential` once green.

## Test strategy

One owning test, `TestSeatAdoptSessionCredential`, at the API layer, for every authentication rule (table above). The transport test owns "the header is sent and the body is clean". No membership or CLI test re-checks these rules. The must-cover security cases are `digest-as-credential`, `no-receipt-before-subject` and `away-not-revived`.

## Definition of Done

- A `SessionSubject` operation authenticates both credentials before any receipt, with the order and lockout rules above; other operations are unchanged (the full `internal/api` suite passes with no edits to existing tests).
- `TestSeatAdoptSessionCredential` passes; its vector's marker is removed; the slice-4 vectorgate shows it green.
- All gates in "Gates" pass; the `api` and `contract` caps are raised by the measured delta in the same commit if they grew (estimate: about 45 non-test lines, about 150 test lines).
- No file outside `owned_files` changed without an `add-history` rationale.

## Risks

- Calling the session gate for the subject would revive an away hand session and make the later `start` refuse `session_live`. `away-not-revived` pins it.
- Body-match after `findRetry` would serve a receipt to the wrong caller. `no-receipt-before-subject` pins it.

## Reviewer guidance

- Verify the subject bearer is never assigned to anything that is journaled, logged, digested or returned: search the diff for the field and every place it flows.
- Verify `findRetry` cannot run for a `SessionSubject` op before both credentials and the body match pass.
- Security property (C-003): after the credential step, only the seat's launch profile holds a usable credential for that session, and nothing secret is ever returned, journaled, replayed or printed. This WP's share: the proof of possession travels in a header that nothing records.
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
- **Out-of-map rule.** Stay inside `owned_files`. A file owned elsewhere gets only the smallest edit, recorded with `spec-kitty agent tasks add-history WP02 --note "<path and reason>"`.
- **Sanctioned shared edits** (no other WP owns these lines, so they need only the add-history note):
  - `internal/buildgate/gates_test.go`: raise the cap of a package this WP grew, **by exactly the measured delta**, with a reason comment naming this WP (`// seat-adoption WP02: measured +N for ...`), **in the same commit** as the growth (posture amendment). Measure with `nice -n 19 go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The `contract` budget is exact: set it to the measured value whenever `internal/contract` or the embedded contracts change.
  - Generated pins: `internal/contracttest/gates/testdata/freeze-rows.txt` (`go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`) and `slice4b-contract-pins.txt` (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), regenerated, never hand-edited, whenever this WP changes a file a freeze row or pin covers.
  - `docs/design/slice-4-contracts/contract-tests.md`: remove only the "Expected red until WP02." sentences that name this WP, once the driver test passes.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **The format number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8): 8, or 9 if mission agent-bus#354 merges first. Code reads `storage.CurrentFormat`; never write the literal outside the places data-model.md lists under "Where the format number appears".
- **Integration check.** Every new function and seam must be reached from a live entry point (an op in `seatOps()`, a CLI command row, or `seat add`'s handler `seatAdd` in `internal/install/seatadd.go:68`). Code reachable only from tests is a review rejection. Name the entry point in the commit message.

## Branch Strategy

- **Planning base**: `feat/seat-adoption`. **Merge target**: `feat/seat-adoption`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP02 --agent claude --mission seat-adoption-01MAHM91`
