---
work_package_id: WP01
title: Frozen contracts and early gate
dependencies: []
requirement_refs:
- FR-002
- FR-006
- FR-008
- FR-009
- NFR-001
- NFR-002
- C-001
- C-003
- C-004
- C-005
planning_base_branch: feat/slice-4d-hosted-transport
merge_target_branch: feat/slice-4d-hosted-transport
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4d-hosted-transport. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4d-hosted-transport unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4d-hosted-transport-01M8YJG8
base_commit: ca828f03e964ec3eb1afb70fbc903a7d43ce6652
created_at: '2026-12-04T03:16:28.137779+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/design/slice-4-contracts/schemas/local/t3-pairing.schema.json
- internal/contracttest/validate/hosted_create_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-4-contracts/README.md
- docs/design/slice-4-contracts/contract-tests.md
- docs/design/slice-4-contracts/surfaces.md
- docs/design/slice-4-contracts/vectors/hosted.json
- docs/design/slice-4-contracts/schemas/vector.schema.json
- docs/design/slice-4-contracts/schemas/local/launch-dispatch-journal.schema.json
- docs/design/slice-4-contracts/schemas/local/t3-pairing.schema.json
- internal/contracttest/gates/move_test.go
- internal/contracttest/gates/slice4b_pins_test.go
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
- internal/contracttest/validate/hosted_create_test.go
- internal/contracttest/validate/vars.go
- .github/workflows/ci.yml
role: implementer
tags: []
tracker_refs: []
---

# WP01: Frozen contracts and early gate

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Read the mission [specification](../spec.md), [plan](../plan.md), [data model](../data-model.md), [research](../research.md) and [quickstart](../quickstart.md).
Use the amended D74 and the post-plan review requirements. Contract changes precede the implementation train.

## Standing rules (binding for this WP)

- Implement only what the plan names. The size budget is a ceiling. Reuse the existing schema, pin generators and vector gate, with no speculative abstraction. The WP02 double covers only the RPCs used and uses one fault hook, one map and JSON literals, with no fault framework.
- Stay within the frontmatter's `owned_files`. In `.github/workflows/ci.yml`, edit only `vectors-slice4`. Use `vars.go` only if validator-only recognition is needed. WP05 owns runner registration and test composition.
- Contract and freeze-row changes belong exclusively to WP01. Generate the freeze rows with `go test ./internal/contracttest/gates -run TestFreezeRows$ -update-freeze-rows` and the pins with `go test ./internal/contracttest/gates -run TestSlice4bContractPins$ -update-slice4b-pins`. Re-run both tests without the flags.
- Run `gofmt` on owned Go files and check formatting before finishing. In commit text use `kentonium3/agent-bus#N` for issue references. No bare `#N`.
- Never print the process environment. Keep secrets, secret paths, machine endpoints, tailnet names, IPs and absolute local paths out of evidence. Use offline inputs and synthetic values. Follow C-001, C-003 and C-004.
- Under C-005, Codex implements and Sonnet reviews in at most two rounds per WP. Rank findings likely, plausible or rare, and apply likely findings and those involving security or data loss. Keep the independent post-plan and post-merge reviews and lean slice-end audit.

## Objective

Freeze D74 and both local schemas, define and pin the five hosted vectors and verify that the current binary still passes the 66 existing vectors.
Stage the final CI acceptance for the completed train. The early gate separately demonstrates that only the five new managed actions remain pending.

## Context

D74 extends the D63 v1 journal used by WP04, and the suite-local pairing schema defines the record WP03 publishes.
The integration-local result symbols connect WP02's typed errors and WP04's mapping to WP05's runner. The release admission policy is still closed.
Use the Slice 4 package and existing Slice 1 freeze ledger. D72 remains withdrawn and D69–D73 remain in force.

## Detailed Subtasks

### Subtask T001: Establish the existing 66-vector baseline

**Purpose.** Preserve the already-working 4c suite before making contract edits (FR-008, FR-009, C-001).

- Use the genuine format-2 executable at `7e40c52ca0e811e298ecc13864478b6ed42851e0` and 4c reopen's pinned format-3 executable at `8a5cd96cbad2478d309cbda7bc40f8cc616a75a1`. Use the real candidate and the existing repository helpers for their respective roles.
- Build the candidate with `contractclock` and capture a logical-time `all-ci` run showing 66 passes, zero failures, zero gaps and zero OS exclusions. Retain D64 HTTP pipeline step outcomes 25–40.
- Preserve all 66 vector objects and all seven existing parked IDs: `ho-case-f`, `ho-guards`, `ho-uncertain`, `ho-retry-same-key`, `ho-reconcile-scope`, `st-i` and `sr-claim-paused`. Keep the earlier 60-vector format-3 baseline check in the CI leg.

### Subtask T002: Freeze D74 and validate both local schemas

**Files.** Slice 1 `freeze.md`, the Slice 4 local schemas and `internal/contracttest/validate/hosted_create_test.go`.

- Append D74 using the plan's decision row. Document owner-only durable publication before launch, the three equality guards on replay and fresh pairing after restore (FR-002, FR-006, FR-008, NFR-001).
- Keep the launch-dispatch journal schema ID and existing root fields. Add optional closed `hosted_create` with exactly five required fields. The strings `command_id`, `thread_id` and `environment_id` are nonempty T3 identifiers. `target_fingerprint` and `request_sha256` are lowercase 64-hex SHA-256 strings.
- Explain that the normalized approved launch account/UID alone defines the fingerprint. The original environment is separate. The digest covers the exact launch payload bytes including instance/model. The hosted write omits terminal `target` and keeps `dispatch_end` null. Store and journal format versions stay unchanged.
- Add `urn:agent-bus:contract:local.t3-pairing:1` as a closed object with every field required: `schema_version` const 1, nonempty `environment_id`, nonempty opaque `access_token`, `scopes` exactly `["orchestration:read","orchestration:operate"]`, and `expires_at` in the shared UTC time shape. The suite root scopes the record.
- Add `TestHostedCreateSchemas` and `TestHostedSchemaClosure`. Exercise both D63 legacy forms with and without terminal `target`, the valid hosted form and pairing positives. Refuse missing required fields, null or extra hosted members, malformed IDs/digests, invalid pairing fields, and missing, repeated, reordered or extra scopes. Validate with an in-memory generated bearer, without printing the instance. Duplicate hosted member rejection in the byte-level runtime reader belongs to WP04.

### Subtask T003: Define the managed action and exact vectors

**Files.** Slice 4 `README.md`, `contract-tests.md`, `surfaces.md`, `vectors/hosted.json`, `schemas/vector.schema.json` and conditional validator-only recognition in `internal/contracttest/validate/vars.go`.

- Add the five vector IDs in the existing hosted suite, with D74 citations, active CI selection and symbolic expectations. Use the one `hosted_create_check` action with empty args. Keep its allowed action shape closed to command, path, credential, arbitrary arguments and RPC selection. WP05 binds the ID to a fixed named test and mandatory subcases.
- Keep vector definitions independent of credential, private fixture and executable values. Verify that an action with arguments or input-supplied executable/RPC selection fails validation where the action shape is defined.
- Document that `re_pair_required` with fixed guidance “Re-pair with T3.” is integration-local. It covers absent, expired or refused credentials, grant/auth exchange refusal and upgrade 401. The CLI bridge owns runtime mapping. Preserve shipped catalogue, response enums and historical receipt semantics.
- Record the plan's symbolic mapping in the contract handoff:

| Case | Result |
|---|---|
| Malformed successful exchange or config | `response_invalid` before any launch |
| Upgrade 426 | `version_unsupported`, with fixed protocol-2 guidance |
| Discovery exhaustion, pre-create timeout, unhealthy or unavailable provider, unknown provider auth | `could_not_check` |
| Driver/model absent, match only in disabled instances, selected provider signed out | `not_found`, `disabled`, `unauthenticated`, respectively |
| Ambiguous eligible selection, changed environment/fingerprint/ownership | `state_conflict` |
| Changed request digest, invalid or unsafe saved file | `retry_key_reused`, `record_corrupt` or `unsafe_location`, respectively |
| Possibly written create without trustworthy reply, wrong reply identity, missing or mismatched exact projection | `outcome_unknown`, fixed timeout reason as applicable, original fence retained |
| Contended feature fence | `busy`, one-second retry guidance, zero launches |

### Subtask T004: Update the inventory, regenerate pins and prove only expected gaps

- Add all five IDs to the exact active inventory in `move_test.go`. Retain the existing parked list. Use the existing Slice 4 pin mechanism in `slice4b_pins_test.go` and extend its inputs only as needed for the owned schema and vector entries.
- Generate and read back both pin outputs. Review existing per-vector pins against the baseline. New IDs get pins, earlier IDs keep their object hashes, and changes to documentation, schema and freeze data correspond to D74.
- Run one strict validation dry run before runner registration. Require zero errors. Rebuild the real candidate and run the early logical-time gate. Require a gap exit with exactly the five new IDs, 66 passes, zero product failures and zero declared exclusions. Each gap comes from pending `hosted_create_check`. A missing prerequisite, malformed vector or unexpected gap fails this checkpoint.
- Leave execution unregistered here. WP05 will convert the five gaps into passes. Do not land an intermediate CI failure.

### Subtask T005: Stage the completed train's Slice 4 CI checks

- Retain Linux/macOS and both pinned predecessor binaries. Keep `contractclock` on the managed bus candidate and `vectorgate --logical-time` on its gate.
- Add the untagged release helper build and `go test -mod=readonly -c -tags hostedintegration,contractclock` command-test helper build. Supply the resulting inputs as `AGENT_BUS_4D_PRODUCT_BIN` and `AGENT_BUS_4D_TEST_BIN` to the final gate. The command test is the sole managed hook installer. The live test is never selected by CI.
- Require 71 active passes, zero failures, gaps and exclusions, all five new IDs and the D64 step assertions. Keep the legacy format-3 baseline check on its originally pinned fixtures and preserve the parked inventory check. Retain only symbolic vector/step diagnostics.
- Hand WP05 the exact action name, five IDs, CI expectations and early-gate evidence. The driver lands the completed train after integrated acceptance.

## Exact vector ids

| ID | Contract intent for WP05 |
|---|---|
| `hc-hosted-transport-pairing` | Discovery precedence and fallback, safe origin, exchange and expiry, 401/426 with exactly one protocol-2 upgrade request and zero retries on another version, scheme, host or address (analysis run 2 C3, 2026-12-04), provider selection for both drivers, config deadline and uncertain stalled create. |
| `hc-hosted-pairing-restore` | Authenticated secret canary, four separately detected plants per collection channel, clean success/refusal captures, snapshot exclusion, real restore and fresh pairing including unsafe/corrupt and interruption cases. |
| `hc-launch-lost-reply` | Real hosted `seatWrite` for both providers. Require committed-thread counts of 0 → 1 after durable caller-ID publication, after marker publication and after a pre-commit drop. Require 1 → 1 after a post-commit drop, a kill after valid reply and confirmed or uncertain post-commit hook return. Replay saved IDs and exact payload bytes through explicit recovery or retry-key reuse. Every recovered case ends with exactly one thread and zero messages. Include concurrent reopen and changed-payload refusal. |
| `hc-launch-lookup-reopen` | Same launch bytes before direct projection, miss and nested-ID mismatch, changed environment/account/UID/instance/model/payload zero writes, executable-upgrade reopen, both legacy forms and malformed/unsafe D74. |
| `hc-hosted-create-closed-control` | Same safe enabled fixture for CLI and authenticated raw HTTP start/resume refusals on the untagged release and `contractclock` candidate for both providers, with zero fresh reservations, child launches and T3 calls. On the seeded fixture, require zero hosted writes from the ordinary tagged command supplied by the WP05 managed test and a successful harness create for each provider. Verify historical receipt replay separately. |

Superseded for the two recovery rows (lead size ruling round 3, 2026-12-04; analysis run 9 I10): the `hc-launch-lost-reply` and `hc-launch-lookup-reopen` intents above are narrowed by the plan's "Layer assignment for the two recovery vectors". WP04 T022 proves the full matrices; the managed vectors assert only the listed process rows.

## Definition of Done

- D74 and closed local schemas are tested, documented and pinned. Both legacy journal forms still validate.
- Both stages of the early gate produce the specified counts, and the strict validation dry run gives zero errors.
- The active and parked inventory is exact. CI stages the completed train's helper builds, count and D64 trace evidence. No runner, catalogue, public route or product-policy change is part of this WP.

## Acceptance commands

Run the first gate before edits, then complete T002–T005 and run the second block. Use Bash pipefail and local tools with a staged cache. Preserve logs privately.

```bash
set -euo pipefail
: "${format2_bin:?set the pinned format-2 executable}"
: "${format3_bin:?set the pinned 4b format-3 executable}"
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
export AGENT_BUS_4C_BASE_BIN="$format3_bin"
work4d="$(mktemp -d)"
candidate="$work4d/agent-bus"
contracts=docs/design/slice-4-contracts
gate4d() {
  go run -mod=readonly ./internal/buildgate/vectorgate --logical-time \
    --bin "$candidate" --secondary-bin "$format2_bin" --select all-ci \
    --require-zero-gaps --require-zero-exclusions --trace-steps "$contracts"
}
go build -mod=readonly -tags contractclock -o "$candidate" ./cmd/agent-bus
gate4d | tee "$work4d/baseline.txt"
rg -Fx 'passed (66)' "$work4d/baseline.txt"
rg -Fx 'product failures (0)' "$work4d/baseline.txt"
rg -Fx 'harness gaps (0)' "$work4d/baseline.txt"
rg -Fx 'declared OS exclusions (0)' "$work4d/baseline.txt"
for step in {25..40}; do
  rg -Fx "step seat-http-pipeline /vectors/0/steps/$step passed" "$work4d/baseline.txt"
done
```

```bash
go run -mod=readonly ./cmd/contract-test validate "$contracts" | tee "$work4d/validate-dry-run.txt"
rg ' errors=0$' "$work4d/validate-dry-run.txt"
go test -mod=readonly ./internal/contracttest/validate -run '^TestHosted(CreateSchemas|SchemaClosure)$'
go test -mod=readonly ./internal/contracttest/gates -run '^TestFreezeRows$' -update-freeze-rows
go test -mod=readonly ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins
go test -mod=readonly -count=1 ./internal/contracttest/gates
go build -mod=readonly -tags contractclock -o "$candidate" ./cmd/agent-bus

early_status=0
gate4d | tee "$work4d/contract-first.txt" || early_status=$?
test "$early_status" -eq 1
rg -Fx 'passed (66)' "$work4d/contract-first.txt"
rg -Fx 'product failures (0)' "$work4d/contract-first.txt"
rg -Fx 'declared OS exclusions (0)' "$work4d/contract-first.txt"
rg -Fx 'harness gaps (5)' "$work4d/contract-first.txt"
awk '/^harness gaps / {gaps=1; next} /^product failures / {gaps=0} gaps && /^  / {print $1}' \
  "$work4d/contract-first.txt" | sort | diff -u <(printf '%s\n' \
  hc-hosted-create-closed-control hc-hosted-pairing-restore hc-hosted-transport-pairing \
  hc-launch-lookup-reopen hc-launch-lost-reply) -
```

## Size

NFR-002 allocates 15 Go lines to contract validation and build gate tests combined, shared by WP01 and WP05. Reuse existing validation and pin helpers. WP01 adds no product Go. Schemas, vector data and CI YAML have their own checks. Record actual Go deltas for the WP05 rollup. Superseded (lead size ruling round 3, 2026-12-04; analysis run 9 I14): the shared validation and build-gate pool is 55 lines, counted once in the mission total.

## Risks

- A successful schema dry run cannot prove an action executed. Check the exact early gap inventory and retain it separately from final execution evidence.
- The frozen journal and release schemas are compatibility boundaries. Check old instance validation and existing vector hashes before accepting changes.
- Runner registration and CI staging land together in the completed train. The early gap exit documents deliberate sequencing.

## Reviewer Guidance

Check exact ownership, version-1 closure, fixed symbols, existing vector preservation, both pin regenerations and the two early gate runs.
Confirm CI uses the intended Linux/macOS helpers and preserves the D64 and parked-case checks. Verify findings and evidence contain only symbolic data.

## Review notes

Notes from later reviews are appended here.

- 2026-12-04, analysis run 7 I7 (lead size ruling round 3). Amend the notes of `hc-launch-lost-reply` and `hc-launch-lookup-reopen` in `vectors/hosted.json` to the plan's "Layer assignment for the two recovery vectors", then regenerate the freeze and slice-4b pins. No other contract change.

## Branch strategy

Planning artifacts are on `kitty/mission-slice-4d-hosted-transport-01M8YJG8`, consolidating into `feat/slice-4d-hosted-transport` for one PR to `main`. Execution worktrees are allocated per computed lane from `lanes.json`. Use the computed lane and let the workflow select the base.

Implementation command:

```bash
spec-kitty agent action implement WP01 --agent <name> --mission slice-4d-hosted-transport-01M8YJG8
```
