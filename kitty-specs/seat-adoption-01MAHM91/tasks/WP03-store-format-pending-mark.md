---
work_package_id: WP03
title: 'Store format N: the seat record gains pending_adoption'
dependencies: [WP01]
requirement_refs:
- FR-004
- C-004
planning_base_branch: feat/seat-adoption
merge_target_branch: feat/seat-adoption
branch_strategy: Planning artifacts for this mission were generated on feat/seat-adoption. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-adoption unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-adoption-01MAHM91
base_commit: f8dd5881e31bd3eb8665c2a71d4c80ac1a25a771
created_at: '2026-12-24T06:47:26.889839+00:00'
subtasks: [T012, T013, T014, T015]
phase: Phase 2 - Server foundations
agent: claude
history:
- at: '2026-12-24T04:52:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent:
- internal/storage/migrate/step8.go
- internal/storage/migrate/step8_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/storage/format.go
- internal/storage/migrate/frozen.go
- internal/storage/migrate/frozen_test.go
- internal/storage/migrate/step8.go
- internal/storage/migrate/step8_test.go
- internal/membership/api.go
- internal/membership/shapes.go
- docs/design/slice-1-contracts/schemas/store/storage-meta.schema.json
- docs/design/slice-1-contracts/schemas/store/membership-seats.schema.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 - Store format N: the seat record gains pending_adoption

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-adoption-01MAHM91`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP03 --note "..."`.

---

## Objective

Give the stored seat record its new optional member `pending_adoption {session, credential: "source"|"seat", recorded_at}` and move the store to the next format, as a pure widening of format 7 (plan AD-3 last bullet, IC-03; data-model.md "Seat record" and "Where the format number appears"; research R-3 "Format"; contract delta CD-7).

**The number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8, 2026-12-24): 8 if this mission merges before agent-bus#354 (signals), otherwise 9. Build it as 8. Write the literal only in the places data-model.md lists (format.go, the frozen-shape slot and its step, the step test and file name, `storage-meta.schema.json`). Everything else uses `storage.CurrentFormat`. If the lead says 9 before you start, use 9 and rename `step8*` to `step9*` (record it with `add-history`; the frontmatter file names follow).

This WP adds the data only. Nothing writes the member yet (WP04 does), nothing reads it (WP04, WP05). That is safe: an absent member decodes as null.

Read first: `internal/storage/format.go:11`; `internal/storage/migrate/frozen.go:30-40` (the format list and `frozenFamilies`), `:445-470` (`format6Changes`, the widening pattern with `opt(...)` members); `internal/storage/migrate/step6.go` (a step that rewrote rows: **do not** copy its row rewrite) and `step7.go`; `internal/membership/api.go:225-238` (`seatRecord`) and `internal/membership/shapes.go:123-133` (the stored seat shape).

## Subtasks

### T012 - Contracts first: the two store schemas

1. `docs/design/slice-1-contracts/schemas/store/membership-seats.schema.json` is closed (`additionalProperties: false`, `:243`). Add the optional member `pending_adoption`: `null` or a closed object with required `session` (session id pattern, reuse the schema's existing `$ref` or pattern for session ids), `credential` (`enum ["source", "seat"]`) and `recorded_at` (the schema's timestamp format). Add a one-line description: "D122; the session this seat will take over at its first launch. Not a binding: wake, readiness and seat approval never read it."
2. `docs/design/slice-1-contracts/schemas/store/storage-meta.schema.json:58`: `format_version` const 7 → 8. The contract harness reads it as the anchor (`internal/contracttest/load/anchor.go:14-28`, `docs/design/contract-standard.md:739-760`), and vectors use the reserved `current_format` variable, so no vector literal changes. Check with `grep -rn '"format_version": 7\|format-7\|f7-' docs/design` and change only literals that mean "the current format" (a literal that names a historical version keeps its meaning, standard `:755-757`).
3. `controller.migrate.response`'s consts 6 and 7 belong to #252's settings step and do not change (data-model.md, last paragraph of "Where the format number appears").

### T013 - The record and its shape

1. `internal/membership/api.go` `seatRecord` (`:225-238`): add

   ```go
   // Store format N (D122): the session this seat adopts at its first launch.
   PendingAdoption *pendingAdoption `json:"pending_adoption,omitempty"`
   ```

   with `type pendingAdoption struct { Session string `json:"session"`; Credential string `json:"credential"`; RecordedAt string `json:"recorded_at"` }`. Use `omitempty` so a seat with no mark writes exactly the bytes it writes today (the frozen format-7 shape and existing fixtures stay valid; a widening means old rows are already valid new rows).
2. `internal/membership/shapes.go:123-133`: add `contract.Member{Name: "pending_adoption", Shape: nullable(object(RequiredMember("session", sessionIDShape), RequiredMember("credential", strEnum("source", "seat")), RequiredMember("recorded_at", ts))))}` as an **optional** member, with a comment "Store format N (D122)". Seat shapes are enforced on every write (`storage/records.go:113-116`), so this is what lets WP04 save a mark.
3. Add a shape check to `seatEntryChecked` (`shapes.go:151`) only if cheap: a mark requires `bound_session == null` (data-model invariant 1). If it needs more than a few lines, skip it and note it; WP04's writers enforce it.

### T014 - Format N: frozen shapes and the step

1. `internal/storage/format.go:11`: `CurrentFormat = 8`.
2. `internal/storage/migrate/frozen.go:36-40`: add `format8 = widen(format7, format8Changes(format7))` with a comment in the house style ("Format 8 (step8.go, D122) adds the seat's optional pending_adoption. A later format widens format8 in the same way."), and append `format8` to `frozenFamilies`. Write `format8Changes` beside `format6Changes`, using `change(seats, opt("pending_adoption", nullable(object(...))))` so the frozen format-8 seat shape equals the live shape in T013.
3. Create `internal/storage/migrate/step8.go`: `Register(Step{From: 7, To: 8, Name: "format-8", Apply: applyFormat8})`. `applyFormat8` rewrites **no** row. Its only job is to validate the seats family against format 7 before the stamp moves, so the rollback snapshot never holds a row the format-7 reader refuses (`tx.ValidateMigrationSource`, as `step6.go:24-30` does for the families it does not rewrite). The snapshot carries the settings file automatically (`storage/migrate/snapshot.go:38-74`); install and restore change only at `SettingsFormat` (`install/apply.go:149`, `install/restore.go:425`), so neither needs an edit.
4. `frozen_test.go`: if it asserts the length of `frozenFamilies` or that the last frozen family equals the live families, it will now cover format 8; update only what is mechanically required.

### T015 - The owning test: `TestFormatAdoptMigrateReopenRestore`

Create `internal/storage/migrate/step8_test.go` with `TestFormatAdoptMigrateReopenRestore`, the driver of vector `adopt-format`. Model it on `TestFormat6MigrateReopenRestore` (`step6_test.go:19-20` and the test below them), with subtests named exactly as the vector's cases:

| Case | Risk guarded | Expect |
|---|---|---|
| `migrate` | the step rewrites or drops seat bytes | a format-7 store with a configured seat (and a bound one) migrates once; reopen strictly twice; stamp is `storage.CurrentFormat`; every seat row is byte-identical; a seat saved afterwards with a `pending_adoption` validates |
| `restore` | rollback loses the pre-migration store | restore the pre-migration snapshot before a format-N write; it reopens at format 7 with the original seat and the settings file |
| `corrupt` | a bad format-7 seat is carried into the rollback snapshot | a format-7 seat with an invalid member refuses `record_corrupt`; no format-N stamp, no partial migration |

Pin the format only through `storage.CurrentFormat` and the step's own `From: 7`. Remove the "Expected red until WP03." marker for `adopt-format` once green.

## Test strategy

One owning test (`TestFormatAdoptMigrateReopenRestore`) at the migrate layer, driven by the `adopt-format` vector, for "format N is a lossless widening with a working rollback". The shape itself is owned by the stored-seat schema plus the frozen-shape comparison already in `frozen_test.go`; add no separate shape test. Existing tests that use `storage.CurrentFormat` symbolically (`api/helpers_test.go:35`, `api/migrate_test.go:48`, `api/run_test.go:610-642`, `api/seat_lifecycle_test.go:200`) must pass unchanged; if one pins a literal 7 as "current", change it to `storage.CurrentFormat` and record it.

Estimate: about 50 non-test lines (35 format, 15 record and shape) and about 150 test lines (research R-7).

## Definition of Done

- `CurrentFormat` is 8, the frozen format-8 families equal the live ones, the step registers 7 → 8 and rewrites nothing.
- The two store schemas carry the change; `TestCurrentFormatRealPackages` (`internal/contracttest/load/anchor_test.go`) passes.
- `TestFormatAdoptMigrateReopenRestore` passes with the three cases; the `adopt-format` marker is removed; slice-1 and slice-4 vectorgates pass (the slice-1 harness probes the binary's format against the anchor before any step).
- All gates in "Gates" pass; the `storage` and `membership` caps are raised by the measured delta in the same commit if they grew; freeze pins regenerated if the store schemas are covered by a freeze row.
- No file outside `owned_files` changed without an `add-history` rationale.

## Risks

- A row rewrite in the step would change every seat's bytes and their revisions; the `migrate` case pins byte identity.
- If agent-bus#354 lands first, the number becomes 9: only the listed places change.
- KL-2 (rollback from format N drops marks made since) is accepted; do not add machinery for it.

## Reviewer guidance

- The literal 8 appears only in the places data-model.md lists; `git grep -n 'Format 8\|format8\|CurrentFormat = '` shows nothing else.
- The member is optional and `omitempty`, so an unmarked seat's stored bytes are unchanged.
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
- **Out-of-map rule.** Stay inside `owned_files`. A file owned elsewhere gets only the smallest edit, recorded with `spec-kitty agent tasks add-history WP03 --note "<path and reason>"`.
- **Sanctioned shared edits** (no other WP owns these lines, so they need only the add-history note):
  - `internal/buildgate/gates_test.go`: raise the cap of a package this WP grew, **by exactly the measured delta**, with a reason comment naming this WP (`// seat-adoption WP03: measured +N for ...`), **in the same commit** as the growth (posture amendment). Measure with `nice -n 19 go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The `contract` budget is exact: set it to the measured value whenever `internal/contract` or the embedded contracts change.
  - Generated pins: `internal/contracttest/gates/testdata/freeze-rows.txt` (`go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`) and `slice4b-contract-pins.txt` (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), regenerated, never hand-edited, whenever this WP changes a file a freeze row or pin covers.
  - `docs/design/slice-4-contracts/contract-tests.md`: remove only the "Expected red until WP03." sentences that name this WP, once the driver test passes.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **The format number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8): 8, or 9 if mission agent-bus#354 merges first. Code reads `storage.CurrentFormat`; never write the literal outside the places data-model.md lists under "Where the format number appears".
- **Integration check.** Every new function and seam must be reached from a live entry point (an op in `seatOps()`, a CLI command row, or `seat add`'s handler `seatAdd` in `internal/install/seatadd.go:68`). Code reachable only from tests is a review rejection. Name the entry point in the commit message.

## Branch Strategy

- **Planning base**: `feat/seat-adoption`. **Merge target**: `feat/seat-adoption`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP03 --agent claude --mission seat-adoption-01MAHM91`
