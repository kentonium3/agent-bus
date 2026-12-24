---
work_package_id: WP01
title: 'Adoption contracts: seat.adopt, seat views, catalogue, vectors and freeze row D122'
dependencies: []
requirement_refs:
- C-004
- C-005
- FR-001
- FR-002
- FR-003
- FR-005
- FR-010
planning_base_branch: feat/seat-adoption
merge_target_branch: feat/seat-adoption
branch_strategy: Planning artifacts for this mission were generated on feat/seat-adoption. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-adoption unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-adoption-01MAHM91
base_commit: 9631bcf5f450b1a44cefea2be3a3b143ed944fab
created_at: '2026-12-24T05:23:45.040141+00:00'
subtasks: [T001, T002, T003, T004, T005, T006]
phase: Phase 1 - Contracts first
agent: claude
history:
- at: '2026-12-24T04:52:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-4-contracts/
create_intent:
- docs/design/slice-4-contracts/schemas/http/seat.adopt.request.schema.json
- docs/design/slice-4-contracts/schemas/http/seat.adopt.response.schema.json
- docs/design/slice-4-contracts/vectors/seat-adoption.json
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-4-contracts/schemas/http/seat.adopt.request.schema.json
- docs/design/slice-4-contracts/schemas/http/seat.adopt.response.schema.json
- docs/design/slice-4-contracts/schemas/http/seat.status.response.schema.json
- docs/design/slice-4-contracts/schemas/http/seat.configure.request.schema.json
- docs/design/slice-4-contracts/schemas/http/seat.configure.response.schema.json
- docs/design/slice-4-contracts/schemas/http/seat.start.response.schema.json
- docs/design/slice-4-contracts/schemas/cli/seat.start.response.schema.json
- docs/design/slice-4-contracts/schemas/cli/seat.status.response.schema.json
- docs/design/slice-4-contracts/schemas/cli/seat.configure.response.schema.json
- docs/design/slice-4-contracts/schemas/cli/seat.add.response.schema.json
- docs/design/slice-4-contracts/vectors/seat-adoption.json
- docs/design/slice-4-contracts/vectors/seat-entry.json
- docs/design/slice-4-contracts/contract-tests.md
- docs/design/slice-4-contracts/surfaces.md
- docs/design/slice-4-contracts/README.md
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/vectors/cli-local.json
- docs/design/slice-1-contracts/freeze.md
- docs/design/contract-standard.md
- internal/contracttest/run/seat_entry.go
- internal/contracttest/gates/move_test.go
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
- internal/wake/tools.go
- internal/wake/testdata/tool-schema-bundles.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 - Adoption contracts: seat.adopt, seat views, catalogue, vectors and freeze row D122

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-adoption-01MAHM91`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP01 --note "..."`.

---

## Objective

Pin every adoption surface before any behaviour changes (charter P2, spec C-004). This WP lands the HTTP and CLI schemas, the catalogue change, the vectors with their drivers, the `surfaces.md` correction and freeze row D122, for contract deltas CD-1 to CD-6, CD-8 to CD-10, CD-13 and CD-16 (`contracts/contract-deltas.md`, including its "Revisions" table dated 2026-12-24).

Four contract files are **not** in this WP, on purpose: each is bound to a Go runtime shape by an existing test, so changing it here would turn the tree red with no WP to blame. Each lands red-first in the WP that changes its shape, in the same commit series (contracts first inside that WP):

| Delta | File | Lands in |
|---|---|---|
| CD-7 | `slice-1-contracts/schemas/store/membership-seats.schema.json`, `storage-meta.schema.json` (`format_version`, read by `internal/contracttest/load/anchor_test.go:10-36`) | WP03 |
| CD-11 | `slice-1-contracts/schemas/local/bearer-store.schema.json` (runtime shape `internal/cli/bearers.go:71`) | WP06 |
| CD-12 | `slice-4-contracts/schemas/local/seat-provision.schema.json` (runtime read `internal/install/seatadd.go:131-140`) | WP07 |
| CD-14, CD-15 | slice-5 `log-line.schema.json` (`internal/platform/log_test.go:44`) and `controller.status.response.schema.json` (`internal/status/types_test.go:70`) | WP04 |

D122 (T006) still names all of them; the later WP only edits the file.

Read first: `plan.md` AD-1 to AD-7 and IC-01; `contracts/contract-deltas.md`; `research.md` R-2 step 5, R-3, R-4 and R-5; `data-model.md` "`seat.adopt` reply" and "Seat configuration".

## Subtasks

### T001 - `seat.adopt` schemas (CD-1), the seat view's `adoption` (CD-3) and `if_conversation` (CD-13)

**Purpose**: the new operator operation and the two seat-shape additions every later WP builds against.

**Steps**:
1. Create `schemas/http/seat.adopt.request.schema.json`, modelled on `seat.configure.request.schema.json` (same `$id` style, `schema_version` const 1, closed object):
   - required: `schema_version`, `seat`, `conversation_ref`, `session`, `agent`, `bearer_sha256` (64 lowercase hex), `provider_exited` (boolean);
   - optional seat configuration, all-or-none as the **add form**: `project`, `role`, `machine`, `backend` (const `terminal`), `provider`, `autostart`, `workspace`, `workspace_ref`, `operator_profile`, `role_approval` (const `true`);
   - the **deferred form** omits the seat configuration and carries `workspace_ref` (research R-2 step 5, "Deferred form"). Express the two forms with `oneOf` or `if/then`, whichever the slice-4 validator already accepts elsewhere (look at `seat.configure.request` for the pattern).
   - Description text states: the session's current bearer travels only in `Agent-Bus-Session-Authorization`, never in the body; `bearer_sha256` is the **replacement's** digest, never accepted as proof.
2. Create `schemas/http/seat.adopt.response.schema.json`: OK data `{seat: <seat view>, adoption: {session, credential: "moved"|"unchanged", reason: null|"session_live"|"provider_exit_unconfirmed", candidate}}`. `candidate` is 64 hex: `SHA-256("agent-bus seat.adopt candidate\0" + bearer_sha256)`. Codes: research R-5's table plus `request_invalid`, `retry_key_reused`, `busy`, `unauthenticated`, `forbidden`, `not_found`, `not_member`, `state_conflict`, `session_live`, `workspace_mismatch`; warning `workspace_unverified`.
3. Seat view (`seat.status` and `seat.configure` responses, HTTP and CLI, four files): add `adoption: null | {session, credential: "source"|"seat"}`. Optional in the schema so older replies still validate; the server (WP04, `seatView`) always writes it. (analyze fold, 2026-12-24) Was "WP03"; WP03 adds only the stored member.
4. `seat.configure.request`: add optional `if_conversation` (same conversation-ref format as `conversation_ref`). Description: refused `state_conflict`, reason `conversation_changed`, unless the seat's conversation is null or equal; never together with `expected_conversation` (`request_invalid`).

**Validation**: `go run ./cmd/contract-test validate docs/design/slice-4-contracts` reports 0 findings.

### T002 - `seat.start` (CD-4), `seat add`'s CLI reply (CD-5) and `refusal_data` (CD-6 part)

1. `seat.start` response (HTTP and CLI): no new `disposition` value (the enum stays `fresh|recover`, D121). Document the guard refusal: `could_not_check` with `data.reason: "provider_exit_unconfirmed"` and command `agent-bus start --seat S --provider-exited`. CLI grammar gains `[provider-exited]` (the CLI schema's grammar text if it carries one).
2. `schemas/cli/seat.add.response.schema.json`: grammar gains `[conversation:C] [provider-exited]`; codes add `workspace_mismatch`, `workspace_missing`, `session_live`, `forbidden`, `not_member`, `outcome_unknown`, `could_not_check`; data adds `adoption: {session, credential: "moved"|"pending", reason, source_entry: "deleted"|"kept_changed"|null}`.
3. Slice-1 `schemas/common.schema.json` `refusal_data` (`:2019`, closed at `:2331`):
   - `reason` gains `provider_exit_unconfirmed` (allowed only on `seat.start` and `seat.adopt`, follow how D121 restricted `conversation_changed`);
   - a new member `workspace_ref`, allowed only with code `workspace_mismatch`.

### T003 - Catalogue, envelope text, the second header in the contract standard (CD-2, CD-6)

1. `slice-1-contracts/catalogue.json:740-747` (`workspace_mismatch`): `http: [409]` (today `null`, so `contract/envelope.go:83-91` would send 500), and a `seat.adopt` context whose next step is the exact corrected `agent-bus seat add … --conversation C --workspace <session workspace>`.
2. The code-wide next-step text becomes context-free: "Rerun with --workspace naming the recorded workspace." The client checks it exactly (`internal/cli/client.go:286`), so change every copy in this one commit. Find them with `grep -rn "Run from the seat workspace" docs internal`. Today there are six:
   - `slice-1-contracts/catalogue.json`;
   - `slice-1-contracts/schemas/envelope.schema.json:2461`;
   - `slice-1-contracts/vectors/cli-local.json:2767` and `slice-4-contracts/vectors/seat-entry.json:1968` (existing expectations of `launch print`'s refusal, `internal/install/launchprint.go:135`);
   - `internal/wake/tools.go` (the envelope copy in the MCP tool schemas) and `internal/wake/testdata/tool-schema-bundles.json` (its baseline, `internal/wake/tools_test.go:66`).
   The two vectors are frozen: their IDs stay, only the expected text changes, and D122 (T006) records the text change explicitly.
3. `docs/design/contract-standard.md`, sections "HTTP" (`:504`) and "Secrets and echo" (`:565`): the header `Agent-Bus-Session-Authorization: Bearer <session bearer>`. Accepted only by an operation that declares a session subject; exactly one value; it must resolve to a session-kind credential whose agent and session equal the body's; both credentials authenticate before any retry receipt is served; failure counters clear only after both pass; it is never journaled and is not part of the receipt digest; a digest is never proof.

**Validation**: `go test ./internal/wake ./internal/contract ./internal/cli -run 'ToolSchema|NextStep|Catalogue'` and the slice-1 vectorgate (its `cli-local` vector must still pass with the new text).

### T004 - `surfaces.md` (CD-9)

`docs/design/slice-4-contracts/surfaces.md`:
- `:521-525` ("Adoption uses attended"): replace with the terminal adoption command, its required `--workspace`, `--provider-exited`, the credential move, and the pending mark.
- `:414-416`: a live adopted session is recorded and left running; `start` refuses `session_live` until it stops.
- `:517` and `:584-586` (slice 2's "Adoption … is not part of D121 (agent-bus#338)" sentences): replace with the adoption text and a pointer to D122.
- Add the refusal table from research R-5, including the two 2026-12-24 rows (launch account, start guard), each with its exact next step.
- State the C-003 property in one sentence: after the credential step only the seat's launch profile holds a usable credential for the session, and nothing secret is ever returned, journaled, replayed or printed.
- Keep attended adoption (agent-bus#330) described as it is (C-005).

### T005 - Vectors, drivers and the index (CD-8, CD-16)

1. Create `vectors/seat-adoption.json` (copy `seat-entry.json`'s header: `suite`, `surface: cli`, `setup: ""`). Every vector is `ci: true` with one `seat_entry_check` step whose `args.cases` are named `given/when/expect` cases, as `entry-format-six` (`seat-entry.json:8-40`) is.
2. Register each vector's driver in `seatEntryDrivers` (`internal/contracttest/run/seat_entry.go:17`). The driver test is written by the owning WP:

| Vector | Driver (pkg, test) | Owner | Cases (each one `given/when/expect`) |
|---|---|---|---|
| `adopt-session-credential` | `internal/api`, `TestSeatAdoptSessionCredential` | WP02 | `digest-as-credential`, `no-subject`, `two-subjects`, `base-in-subject`, `operator-in-subject`, `other-session`, `no-receipt-before-subject`, `away-not-revived`, `failures-clear-after-both` |
| `adopt-format` | `internal/storage/migrate`, `TestFormatAdoptMigrateReopenRestore` | WP03 | `migrate`, `restore`, `corrupt` |
| `adopt-server` | `internal/membership`, `TestSeatAdoptServer` | WP04 | `pending-away`, `pending-gone`, `moved-away`, `moved-gone`, `live-recorded`, `live-flag-refused`, `wrong-role`, `already-seated`, `attended-taken`, `unknown-conversation`, `workspace-mismatch`, `refused-writes-nothing`, `replay-secret-free`, `seat-not-downgraded`, `other-candidate-refused`, `configure-pinned`, `removal-source`, `removal-seat-refused`, `deferred-needs-source`, `deferred-workspace-recheck`, `if-conversation`, `source-continuity-rejoin`, `not-operator` (analyze fold, 2026-12-24) |
| `adopt-restart` | `internal/membership`, `TestAdoptedSeatRestart` | WP05 | `source-guard`, `source-guard-check-only`, `marked-left-fresh`, `unmarked-left-not-member`, `marked-removed-fresh`, `rule-retired-keeps-guard`, `seat-resumes-same-session`, `first-join-consumes-mark` |
| `adopt-client` | `internal/cli`, `TestSeatAdoptClient` | WP06 | `staged-before-send`, `promote-on-moved`, `drop-on-unchanged`, `keep-on-inconclusive`, `screen-refuses-secret`, `old-bearer-refused`, `source-kept-changed`, `workspace-mismatch-rendered`, `launch-account-other-agent`, `restore-absent-profile`, `lost-reply-staged-first`, `unauthenticated-reads-status`, `source-retry-needs-declaration`, `rejoined-source-restarts`, `publication-states`, `no-source-entry` (analyze fold, 2026-12-24) |
| `adopt-recovery-start` | `internal/cli`, `TestAdoptRecoveryAndStart` | WP08 | `replay-hand-off`, `discard-hand-off`, `discard-refused-when-moved`, `start-live-refused`, `start-guard-names-flag`, `start-deferred-move`, `start-deferred-lost-reply`, `start-fresh-on-departure`, `start-after-moved`, `flag-refused-launch-record` (analyze fold, 2026-12-24) |
| `adopt-seat-add` | `internal/install`, `TestSeatAddAdoption` | WP07 | `adopt-moved`, `adopt-pending`, `missing-workspace`, `repo-with-conversation`, `initial-refusal-clean`, `rerun-same-seat`, `other-conversation-refused`, `legacy-checkpoint`, `interleaved-profile-refused`, `wake-after-acceptance`, `workspace-path-missing` (analyze fold, 2026-12-24) |
| `adopt-secret-scan` | `internal/api`, `TestAdoptionSecretScan` | WP09 | `pending-then-start`, `moved-then-start`, `lost-reply-rerun`, `one-usable-credential` |

   Write each case's `expect` from the research section it tests (cite it in `cites`, e.g. `["D122", "R-2"]`). The `adopt-restart` `marked-left-fresh` and `unmarked-left-not-member` cases encode the lead's 2026-12-24 ruling (m-ca2lecsvexxvf86hi0odusjpbg): departure first applies to adopt-marked seats only.
3. `contract-tests.md`: a new section "Seat adoption (D122)" with one row per vector and the sentence "Expected red until WPnn." naming its owner; update the count sentence at `:10` ("D122 adds eight adoption vectors (107)" — recount from the index; CI counts `ci != false` itself, `ci.yml:422`).
4. `internal/contracttest/gates/testdata/frozen-vector-ids.txt`: add the eight IDs by hand (no update flag). `internal/contracttest/gates/move_test.go` `sliceFourVectors` (`:15`) pins each slice-4 file's exact IDs (CI step `TestMoves`, `ci.yml:409`): add a `"seat-adoption.json"` entry listing the eight.
5. `README.md` (slice 4): the active-case count, if it states one.
6. Leave `entry-adopt-attended` parked (C-005, lead m-1sey3ugtvul93g8jz8fxf5ydg3).
7. Check the harness loads the new file before relying on it: build `-tags contractclock` and run `go run ./cmd/contract-test run --logical-time --cli "$W/agent-bus" --only adopt-server docs/design/slice-4-contracts`. Expect a red driver (no test yet), not a load error. If it fails to load, stop and report.

### T006 - Freeze row D122

In `docs/design/slice-1-contracts/freeze.md`, after D121 (`:365`), add row **D122**: "Seat adoption (2026-12-24, CD-1 to CD-16; mission seat-adoption-01MAHM91)". It covers:
- `seat.adopt` (both forms), the `Agent-Bus-Session-Authorization` header, the seat view's `adoption`, `seat.configure`'s `if_conversation`, `seat.start`'s guard refusal and `--provider-exited`, `seat add`'s grammar, codes and `adoption` data;
- `refusal_data.reason` `provider_exit_unconfirmed` and `refusal_data.workspace_ref`;
- `workspace_mismatch`'s HTTP 409, its `seat.adopt` context and its new code-wide text, including the changed expectation in the frozen vectors `cli-local.json` and `seat-entry.json`;
- the local `bearer-store` kind `adoption` and the `seat-provision` adopt members (landed by WP06 and WP07);
- the slice-5 log-line and controller-status names (landed by WP04);
- the stored seat's `pending_adoption` and **the next store format, N = 8 or 9** by lead ruling m-yx340ybl69mlptj1qt4co2ehx8 (landed by WP03); name it through the ruling, never as a fixed 8;
- the eight vectors in `vectors/seat-adoption.json`.

**Amendment of D121 (lead ruling m-ca2lecsvexxvf86hi0odusjpbg, 2026-12-24).** Put this text in D122's amendment column, verbatim in substance:

> Amends D121's `not_member` branch of the seat start reply for adopt-marked seats only. For a seat whose `pending_adoption` names the session, departure answers first: a marked session that left, was deliberately removed, or is rule-retired past its resume window is refused `not_member` with `data.disposition: "fresh"` and the plain start command, and the fenced fresh configure clears the mark. A seat with no mark is unchanged: a seat session that left still gets D121's plain `not_member` with null data and no disposition. The `source` guard (`could_not_check`, reason `provider_exit_unconfirmed`) is decided after the fresh and recover switch, so a departed marked session never reaches it.

Then regenerate pins: `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` and `-run '^TestSlice4bContractPins$' -update-slice4b-pins`, and commit both.

## Test strategy

This WP writes no Go test. Its owning checks are the existing contract gates: `contract-test validate` for every package, `TestMoves` (exact slice-4 IDs per file), `TestFreezeRows`, `TestSlice4bContractPins`, the frozen-ID gate and `TestToolSchemaBundles`. The risk each guards: a schema that the later WPs build against is malformed (validate), a vector ID that drifts (frozen IDs), a frozen row changed without a pin (freeze rows), and the client rejecting the server's `workspace_mismatch` because one copy of the text was missed (`client.go:286`; the slice-1 `cli-local` vector run).

## Definition of Done

- Every CD row named in the Objective table for WP01 is landed; the four deferred files are named in D122 with their WP.
- `seat-adoption.json` loads; each of its eight vectors fails only for a missing driver test and carries "Expected red until WPnn." naming its owner.
- The old next-step text appears nowhere (`grep -rn "Run from the seat workspace" docs internal` is empty).
- D122 present with the D121 amendment text; pins regenerated.
- All gates in "Gates" pass, except the eight new vectors (expected red) and nothing else. Record vectorgate's counts with `add-history`.
- No file outside `owned_files` changed without an `add-history` rationale.

## Risks

- Missing one copy of the `workspace_mismatch` text breaks `launch print`'s refusal on the client (`response_invalid`). T003's grep is the check.
- A vector whose cases are vague leaves its owner free to test the wrong thing. Each `expect` names the code, the reason and the state after.
- D122 must not change any D121 behaviour for unmarked seats.

## Reviewer guidance

- Every CD row has its schema text or a named later owner; every pending marker names a real later WP.
- The two departure-first cases are present and encode the 2026-12-24 ruling exactly (marked left → `fresh`; unmarked left → plain `not_member`, no disposition).
- Nothing in any schema lets a bearer, a bearer's digest as proof, or the source proof into a reply: `candidate` is the tagged hash, never `bearer_sha256`.
- The security property (C-003) is stated in `surfaces.md` and D122: "after the credential step, only the seat's launch profile holds a usable credential for that session, and nothing secret is ever returned, journaled, replayed or printed".
- **Review bar:** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
- Review routing: Fable 5.2 builds; the reviewer is a different model (Opus). Record the reviewing model in the review record.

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
- **Out-of-map rule.** Stay inside `owned_files`. A file owned elsewhere gets only the smallest edit, recorded with `spec-kitty agent tasks add-history WP01 --note "<path and reason>"`.
- **Sanctioned shared edits** (no other WP owns these lines, so they need only the add-history note):
  - `internal/buildgate/gates_test.go`: raise the cap of a package this WP grew, **by exactly the measured delta**, with a reason comment naming this WP (`// seat-adoption WP01: measured +N for ...`), **in the same commit** as the growth (posture amendment). Measure with `nice -n 19 go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The `contract` budget is exact: set it to the measured value whenever `internal/contract` or the embedded contracts change.
  - Generated pins: `internal/contracttest/gates/testdata/freeze-rows.txt` (`go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`) and `slice4b-contract-pins.txt` (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), regenerated, never hand-edited, whenever this WP changes a file a freeze row or pin covers.
  - `docs/design/slice-4-contracts/contract-tests.md`: remove only the "Expected red until WP01." sentences that name this WP, once the driver test passes.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **The format number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8): 8, or 9 if mission agent-bus#354 merges first. Code reads `storage.CurrentFormat`; never write the literal outside the places data-model.md lists under "Where the format number appears".
- **Integration check.** Every new function and seam must be reached from a live entry point (an op in `seatOps()`, a CLI command row, or `seat add`'s handler `seatAdd` in `internal/install/seatadd.go:68`). Code reachable only from tests is a review rejection. Name the entry point in the commit message.

## Branch Strategy

- **Planning base**: `feat/seat-adoption`. **Merge target**: `feat/seat-adoption`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- **Base precondition** (C-002): `feat/seat-adoption` is rebased onto main b00198d5 (slice 2, PR #376, and #252). Building waits for a free join-code slot; the lead says when.
- Implement with: `spec-kitty agent action implement WP01 --agent claude --mission seat-adoption-01MAHM91`
