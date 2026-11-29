---
work_package_id: WP05
title: Provider double
dependencies:
- WP01
requirement_refs:
- FR-005
- FR-009
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: 49f35ce1b885f47c9146fcb5e4fbc97969be3b45
created_at: '2026-11-29T07:08:43.743372+00:00'
subtasks:
- T024
- T025
- T026
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/double.go
- internal/contracttest/run/double_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/double.go
- internal/contracttest/run/double_test.go
- internal/contracttest/run/testdata/doublepkg/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP05 - Provider double

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the in-process provider double (the "destination" a worker hands its effect to) and
register its two harness actions, `provider_handover` and `provider_assert`, through the WP01
registry, so the two frozen vectors that are pending `harness:provider_handover` today
(`work-reconcile-destination`, `work-destination-no-dedup`) become runnable. Prove the double
with self-tests that fail against a deliberately wrong double (global counter, receipt never
bound, duplicate answered `accepted`).

## Context

- **Contract.** `docs/design/slice-1-contracts/README.md`:
  - line ~83, "Provider double": by default it applies an effect the first time it receives an
    effect key and answers `duplicate` on later handovers with that key; with `dedup: false`
    it applies every handover and never answers `duplicate`; it counts effects per key; with
    `result: failed` it records a failed effect and issues a failure receipt.
  - line ~248, `provider_handover`: `effect_key`, `expect` (`accepted` or `duplicate`),
    optional `note`, optional `dedup` (default true), optional `result` (`applied`, default,
    or `failed`), optional `into`. When `into` is given, bind the issued reference as `<into>`
    and, on failure, the receipt as `<into>.receipt`.
  - line ~249, `provider_assert`: `effect_key`, `effects`: the double applied exactly that
    many effects for the key.
  - Argument schema: `schemas/vector.schema.json` ~line 595 (`provider_handover`,
    `additionalProperties: false`, `effect_key` is `common#/$defs/sha256`).
  - The validator already defines `<into>` and `<into>.receipt` for this action
    (`internal/contracttest/validate/vars.go` ~line 161), so a later `subst` of
    `job.receipt` passes offline validation.
- **Frozen use** (`docs/design/slice-1-contracts/vectors/work.json`):
  - `work-reconcile-destination` (~line 5299): handover `expect: accepted`, `into: job`
    (~line 5591); later a handover of the same key `expect: duplicate` (~line 5857); then
    `provider_assert` `effects: 1` (~line 5870). The reference bound as `job` is later
    compared with the delivery's evidence reference (~line 5850).
  - `work-destination-no-dedup` (~line 9562): handover `dedup: false`, `result: failed`,
    `expect: accepted`, `into: job` (~line 9854); a later `work.finish` HTTP step substitutes
    `job.receipt` into `/http/body/evidence/reference` (~line 10029); then `provider_assert`
    `effects: 1` (~line 10207).
  - Two facts follow and must hold: a failed handover still answers `accepted`, and a failed
    effect counts as an effect (one failed handover, `effects: 1`).
  - The issued reference and receipt reach a product schema field
    (`common.schema.json` ~line 887: `reference` is a string, 1 to 200 characters), so both
    values must be non-empty, at most 200 characters, and distinct from each other.
- **Why a WP of its own.** plan.md: WP03 and WP05 are small; they stay separate so each review
  covers one part. Measured baseline (plan.md Summary): `harness:provider_handover` accounts
  for 2 of the 54 pending vectors.
- **Dependency.** WP01 (registry, `register(registration{...})` from this file's `init`,
  per-vector `x.state(key, init)`, `x.bind`, `runWithRegistry`, `builtinRegistry()`,
  `defaultRegistry()`). Read WP01's merged `run/registry.go` before starting and follow its
  actual API; if it cannot express what this prompt needs, raise a change request to WP01
  instead of editing `run/registry.go`, `run/harness.go`, `run/run.go` or `run/preflight.go`.
- **What depends on it.** WP10 (conformance count: both vectors above must grade by outcome,
  not `pending`, in the managed run against the stub). FR-005, FR-009 (negative self-test per
  part).
- **Lean rule.** Only the arguments the frozen vectors use. No persistence, no network, no
  process: the double is an in-memory ledger that lives for one vector. Target well under 150
  non-test lines in `run/double.go`.

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never pick a
  base branch.
- Implementation command:
  `spec-kitty agent action implement WP05 --agent codex --mission slice-1-harness-01M8JXNS`

## Standing rules for this WP

- Paths are Windows-safe: build them with `path/filepath` (`filepath.Join`), never hard-code `/` or `\` separators in file-system paths.
- Every test path comes from `t.TempDir()`; no test writes outside its temp dir or reads the developer's home.
- No network beyond loopback (`127.0.0.1` / `localhost` listeners only); no DNS lookups of real hosts.
- Never print, log or dump the process environment (no `os.Environ()` in output, reports or test logs).
- Nothing committed contains a secret, token, token path, tailnet name or IP address other than loopback; docs and tests use placeholders such as `bus.example.test`.
- Generic wording in code, comments, docs and test names (no personal, host or organisation names).
- Stay inside `owned_files`. A small, justified out-of-map edit is allowed only with a one-line rationale in the commit; edits to a file another WP owns go to that WP as a change request.
- Contract package (`docs/design/slice-1-contracts`): the only lead-approved changes for this mission (2026-11-29) are (1) `schemas/vector.schema.json`: `read_attempt` gains `channel_nonce` and a new `channel_candidate_assert` action, with README rows (WP04 schema, WP08 README); (2) C17: `schemas/envelope.schema.json` tightening plus the one-success-status semantic check (WP07); no vector fix is expected - if implementation finds a frozen vector the stricter check rejects, the WP STOPS and reports it to the lead instead of editing the vector; (3) `freeze.md`: this mission's own rows (C15, C17, N2, N3, N5) and notes in its own new section headed `Phase-4 contract changes (slice-1-harness)`, including the OI-57 reason (WP08); (4) README N2/N3 text and the `vectors/cli-join.json` N5 note text only (WP08). Any other edit under `docs/design/slice-1-contracts` is out of bounds for every WP.
- `freeze.md` is shared with the parallel product mission (slice-1-walking-skeleton). Never touch its section `Phase-4 contract changes (slice-1-walking-skeleton)`. Mission A has approved changes to `vectors/join.json` (join-one-live-session) and `surfaces.md`; no WP in this mission edits those files.
- Lean rule: implement only the modes and arguments the frozen vectors use; production (non-test) harness code for the whole mission stays under 2,500 lines (NFR-004).
- Implementer: Codex (`codex:gpt-6.2-sol:implementer`). Reviewer: Claude Sonnet.

WP05 touches no file under `docs/design/slice-1-contracts`.

### Subtask T024: In-process double (ledger)

**Purpose.** One per-vector ledger that answers handovers and counts effects per effect key,
exactly as README line ~83 describes.

**Steps.**

1. Create `internal/contracttest/run/double.go` with an unexported ledger type, for example:
   - `type providerDouble struct { mu sync.Mutex; keys map[string]*doubleEntry; seq int }`
   - `type doubleEntry struct { effects int; reference string }`
   - `func (d *providerDouble) handover(key string, dedup, failed bool) (answer, reference, receipt string)`
   - `func (d *providerDouble) effects(key string) int`
2. `handover` semantics (one rule each, no other modes):
   - `dedup` true and the key already has at least one effect (applied or failed): answer
     `duplicate`, apply nothing, issue nothing new; return the key's first reference.
   - otherwise apply: increment that key's `effects`, issue a new reference, answer
     `accepted`. The first reference issued for a key is kept as the key's reference.
   - `failed` true: the effect is recorded and counted exactly like an applied one (frozen
     `work-destination-no-dedup` asserts `effects: 1` after one failed handover), the answer is
     still `accepted`, and a failure receipt is issued in addition to the reference.
   - `dedup` false never answers `duplicate`, even after earlier dedup-on handovers.
3. Issued values: per-vector sequence numbers, for example `example-job-<n>` for references and
   `example-receipt-<n>` for receipts (`n` from `seq`, increments per issued value). Both are
   non-empty, ASCII, at most 200 characters and never equal to each other. They are not secrets
   (do not use `bindSecret`); `match.IsSecretName` is false for `job` and `job.receipt`
   (suffix rule `(bearer|proof)[0-9]*$` in `match/value.go` ~line 50), so a never-bound
   `job.receipt` is an `undefined variable`, not a minted value.
4. Counting is per key: the map is keyed by the effect key string exactly as substituted
   (no case folding or trimming; the schema already requires lowercase hex). An unknown key has
   0 effects.
5. Concurrency: every method takes `d.mu`; background groups may call the double.
6. One ledger per vector: obtain it with `x.state("provider_double", func() any { return &providerDouble{...} })`
   (WP01 T003). A second vector gets a fresh ledger. No cleanup is needed (no resources).
7. A test seam for the negative controls in T026 (global counter, receipt never bound) is
   allowed but must be unreachable from vector input: an unexported option on a constructor
   (for example `newHandover(doubleFaults{globalKey: true})`) used only by tests through a
   test registry passed to `runWithRegistry`, or an unexported package variable that only
   `_test.go` files assign. The default registration uses the correct behaviour. Keep it to a
   few lines; say in a comment that it exists only for the negative self-tests.

**Files.** `internal/contracttest/run/double.go` (new).

**Validation.** Unit tests in `double_test.go` (T026 step 4): `TestDoubleLedgerDedup`,
`TestDoubleLedgerNoDedup`, `TestDoubleLedgerFailedCounts`, `TestDoubleLedgerPerKey`.

### Subtask T025: `provider_handover` and `provider_assert` actions and the preflight case

**Purpose.** Wire the ledger to the two harness actions through the WP01 registry and lift
`harness:provider_handover` without touching WP01's files.

**Steps.**

1. In `double.go`'s `init`, call `register(...)` twice (names `provider_handover`,
   `provider_assert`). `supported` is nil (or returns ""): the double is in-process, so it runs
   in managed and external mode and on every OS.
2. `provider_handover` handler:
   - decode `args` into `{EffectKey string "effect_key"; Expect string; Note string; Dedup *bool; Result string; Into string}`;
     invalid JSON, empty `effect_key`, `expect` not in {`accepted`,`duplicate`}, `result` not
     in {"", `applied`, `failed`} -> error `invalid provider_handover arguments`;
   - `dedup` defaults to true when absent; `note` is ignored;
   - call `handover`; if the answer differs from `expect`, return
     `provider answered <answer>, expected <expect>` (the effect, if applied, stays recorded:
     the destination did receive it);
   - otherwise, when `into` is set: bind `<into>` to the reference with `x.bind`, and when
     this handover applied a failed effect also bind `<into>.receipt` to the receipt. Bind
     only after the answer check passes.
   - Arguments arrive after substitution (the frozen vectors substitute `effect_key` from
     `eff.r`); use the substituted step the registry hands you, not `original`.
3. `provider_assert` handler: decode `{EffectKey string "effect_key"; Effects *int}`; missing
   either -> `invalid provider_assert arguments`; if `effects(key) != *Effects`, return
   `provider applied <got> effects for the key, expected <want>`. Read-only; never creates a
   ledger entry.
4. Error text carries no reference, receipt or effect key value (none is secret, but keep
   reasons short and stable so WP10 and the self-tests can match them exactly). The runner
   prefixes the step pointer, giving reasons such as
   `/vectors/2/steps/1: provider answered duplicate, expected accepted`.
5. Preflight case (in `double_test.go`, never in WP01's `preflight_test.go`):
   `TestDoublePreflight` loads `docs/design/slice-1-contracts` with `load.Load` (path from
   `filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts")`), finds
   `work-reconcile-destination` and `work-destination-no-dedup`, builds each one's fixture
   chain as WP01's snapshot test does, and asserts:
   - with `preflightWith(builtinRegistry(), ..., Managed, "linux")` each is pending
     `harness:provider_handover` (the WP01 baseline still holds);
   - with `Preflight(...)` (default registry, which includes this file's registrations) each
     returns not pending (reason "");
   - a synthetic vector whose only steps are `provider_handover` and `provider_assert` is not
     pending in `External` mode and with `goos` `"windows"`.

**Files.** `internal/contracttest/run/double.go`, `internal/contracttest/run/double_test.go`.

**Validation.** `TestDoublePreflight`; `go test ./internal/contracttest/run/`; WP01's
`TestFrozenPendingSnapshot` unchanged and green (it uses `builtinRegistry()` only).

### Subtask T026: `testdata/doublepkg` and self-tests

**Purpose.** Run the double end to end through `Run` on a synthetic package, with a positive
control and a failing control for each property, including both post-plan round-2 criteria.

**Steps.**

1. Create `internal/contracttest/run/testdata/doublepkg/`, modelled on `run/testdata/pkg/`:
   `catalogue.json`, `contract-tests.md` (one row per vector id), `schemas/common.schema.json`
   (only the `sha256` definition the handover schema references, plus whatever the echo
   step's schema needs), `vectors/fixtures/ext.json` (fixture `ext`, no steps) and
   `vectors/double.json` (suite `double`, setup `ext`). It must load with `load.Load` with
   zero findings. Effect keys are 64-hex placeholders such as
   `00000000000000000000000000000000000000000000000000000000000000a1` (key A) and
   `...b2` (key B).
2. Vectors in `vectors/double.json`, in this order (the order fixes the step pointers the
   tests assert):
   - `double-dedup-on`: handover A `expect: accepted`, `into: job`; handover A
     `expect: duplicate`; `provider_assert` A `effects: 1`.
   - `double-dedup-off`: handover A `dedup: false` `expect: accepted`; again; assert A
     `effects: 2`.
   - `double-duplicate-as-accepted`: handover A `expect: accepted`; handover A
     `expect: accepted` (the double answers `duplicate`). Expected `failed` at step 1.
   - `double-first-as-duplicate`: handover A `expect: duplicate` on a fresh ledger.
     Expected `failed` at step 0.
   - `double-interleave-dedup` (round 2): handover A accepted, handover B accepted, handover A
     duplicate, handover B duplicate (all dedup on); assert A 1; assert B 1.
   - `double-interleave-counts` (round 2): all `dedup: false`: handovers A, B, A, B, A (each
     `expect: accepted`); assert A `effects: 3`; assert B `effects: 2`.
   - `double-failure-receipt` (round 2): step 0 handover A `dedup: false`, `result: failed`,
     `expect: accepted`, `into: job`; step 1 an HTTP `POST /echo` (actor `operator`) whose
     body is `{"reference":"placeholder","receipt":"placeholder"}` with `subst`
     `/http/body/reference: job` and `/http/body/receipt: job.receipt`, expecting status 200
     and an echoed body whose `vars` bind `/reference` to `job` and `/receipt` to
     `job.receipt` (the same consume pattern as `work-destination-no-dedup` ~line 10029);
     step 2 `provider_assert` A `effects: 1`.
3. Target: external mode against the loopback `externalServer` helper from
   `selftest_test.go`, with `Preset` `trust_root_file` as in `TestExternalRun`. The handler
   answers `POST /echo` with status 200 and the request body unchanged, and records the last
   body it received in a test-local variable (mutex-guarded). No other route is needed.
4. Unit tests in `internal/contracttest/run/double_test.go`:
   - `TestDoubleLedgerDedup`, `TestDoubleLedgerNoDedup`, `TestDoubleLedgerFailedCounts`
     (failed handover answers `accepted`, counts 1, returns a non-empty receipt distinct from
     the reference), `TestDoubleLedgerPerKey` (A then B both `accepted` with dedup on).
5. Self-tests over `doublepkg` (each a `Run` call with `Only` and `assertResults`):
   - `TestDoubleRun`: outcomes `double-dedup-on` passed, `double-dedup-off` passed,
     `double-duplicate-as-accepted` failed with reason exactly
     `/vectors/2/steps/1: provider answered duplicate, expected accepted`,
     `double-first-as-duplicate` failed with reason
     `/vectors/3/steps/0: provider answered accepted, expected duplicate`,
     `double-interleave-dedup` passed, `double-interleave-counts` passed,
     `double-failure-receipt` passed. Use the pointer prefix the runner actually produces;
     if it differs in form from `/vectors/<i>/steps/<j>`, assert the real form and say so in
     the review evidence.
   - `TestDoubleFailureReceiptConsumed`: after the passing `double-failure-receipt` run, the
     echo handler's recorded body has a non-empty `receipt` that differs from its non-empty
     `reference` (so a double that bound the reference under `.receipt` cannot pass).
   - `TestDoubleGlobalCounterFails` (control, round 2): the same two interleave vectors run
     with the broken double (one global counter for all keys, via the T024 seam):
     `double-interleave-dedup` fails at `/vectors/4/steps/1` (B answered `duplicate`) and
     `double-interleave-counts` fails at `/vectors/5/steps/5` with
     `provider applied 5 effects for the key, expected 3`.
   - `TestDoubleReceiptNeverBoundFails` (control, round 2): `double-failure-receipt` run with
     a double that never binds `<into>.receipt` fails at `/vectors/6/steps/1` and the reason
     contains `undefined variable`; the echo handler records no request (the step fails before
     sending, or if the runner sends first, the reason still names step 1 - assert what the
     runner actually does and record it).
   - `TestDoubleReportsCarryNoIssuedValues`: in the JSON-marshalled report of the failing
     control runs, no `example-job-` or `example-receipt-` string appears.
6. Run timing-free tests once and the whole set 3 times to rule out flakiness from the shared
   echo server: `go test -count=3 -run 'Double' ./internal/contracttest/run/`.

**Files.** `internal/contracttest/run/double_test.go`,
`internal/contracttest/run/testdata/doublepkg/**`.

**Validation.** All tests above pass; each control fails for the stated reason when the
broken double is used and passes again with the real one.

## Acceptance criteria

- AC-1: `TestDoubleRun` vector `double-dedup-on` (two handovers of one key, dedup on) is
  `passed`: first answer `accepted`, second `duplicate`, `provider_assert` `effects: 1`.
- AC-2: `TestDoubleRun` vector `double-dedup-off` (two handovers, `dedup: false`) is `passed`
  with `provider_assert` `effects: 2`.
- AC-3: `TestDoubleRun` vector `double-duplicate-as-accepted` is `failed` with reason
  `<step 1 pointer>: provider answered duplicate, expected accepted` (FR-005 "a duplicate
  answered as accepted fails"); `double-first-as-duplicate` is `failed` at step 0 with
  `provider answered accepted, expected duplicate`.
- AC-4 (post-plan round 2, lead ruling 2026-11-29: item R2-new WP05, interleaved keys):
  `double-interleave-dedup` (A, B, A, B with dedup on; assert A 1, B 1) and
  `double-interleave-counts` (A, B, A, B, A with `dedup: false`; assert A 3, B 2) are both
  `passed` with the real double.
- AC-5 (post-plan round 2, lead ruling 2026-11-29: item R2-new WP05, global-counter control):
  `TestDoubleGlobalCounterFails`: with one global counter, `double-interleave-dedup` is
  `failed` at step 1 and `double-interleave-counts` is `failed` at step 5 with reason
  `provider applied 5 effects for the key, expected 3`.
- AC-6 (post-plan round 2, lead ruling 2026-11-29: item R2-new WP05, receipt consumed):
  `double-failure-receipt` is `passed`: a failed handover (`dedup: false`, `result: failed`)
  answers `accepted`, binds `job.receipt`, a SUBSEQUENT HTTP step substitutes `job.receipt`
  into its body and matches the echo, and `provider_assert` reports `effects: 1`.
  `TestDoubleFailureReceiptConsumed` sees non-empty, distinct `reference` and `receipt` in
  the echoed body.
- AC-7 (post-plan round 2, lead ruling 2026-11-29: item R2-new WP05, receipt control):
  `TestDoubleReceiptNeverBoundFails`: with a double that never binds `<into>.receipt`,
  `double-failure-receipt` is `failed` at step 1 and the reason contains `undefined variable`.
- AC-8: `TestDoublePreflight`: frozen `work-reconcile-destination` and
  `work-destination-no-dedup` are pending `harness:provider_handover` under
  `builtinRegistry()` and not pending (reason "") under `Preflight` (managed, linux); a
  synthetic handover/assert vector is not pending in `External` mode and on `"windows"`.
- AC-9: `TestDoubleLedgerFailedCounts`: one failed handover counts 1 effect, answers
  `accepted`, and returns a receipt that is non-empty, at most 200 characters and different
  from the reference. `TestDoubleLedgerPerKey`, `TestDoubleLedgerDedup`,
  `TestDoubleLedgerNoDedup` pass.
- AC-10: `TestDoubleReportsCarryNoIssuedValues`: the JSON report of the failing control runs
  contains no `example-job-` or `example-receipt-` substring.
- AC-11: `doublepkg` loads with `load.Load` with zero findings (asserted in the test helper).
- AC-12: Code checks for the reviewer: `provider_handover` and `provider_assert` are
  registered only from `double.go`'s `init`; `git diff --stat` touches only `owned_files`
  (no edit to `run/registry.go`, `run/harness.go`, `run/run.go`, `run/preflight.go`,
  `validate/vars.go` or any file under `docs/design/slice-1-contracts`); the negative-test
  seam is not reachable from vector JSON; `run/double.go` is under 150 non-test lines.
- AC-13: `go test -count=3 -run 'Double' ./internal/contracttest/run/` passes 3 times, output
  quoted in the review evidence.

## Notes

- Interpretation recorded for the reviewer: a failed effect counts toward `effects` and a
  failed handover answers `accepted`; both are forced by `work-destination-no-dedup`
  (~lines 9854 and 10207). With dedup on, a key whose only effect failed answers `duplicate`
  on its next handover (no frozen vector exercises this; it follows from "applies an effect
  the first time it receives an effect key").
- `into` on a `duplicate` answer binds the key's first reference; no frozen vector uses it, so
  it is not tested beyond the ledger unit test, and the lean rule says not to add more.
- The double does not check `note`. It does not reject a mix of dedup settings on one key.
- WP10 grades the two frozen vectors end to end against the stub (managed run). Keep the two
  failure reasons in T025 step 2 and 3 stable; WP10 may match them.
- If WP01's merged API differs from the names used here (`register`, `registration`,
  `x.state`, `x.bind`, `runWithRegistry`, `preflightWith`, `builtinRegistry`), follow the
  merged API and note the mapping in the review evidence.

## Definition of Done

- `go vet ./...` passes.
- `go test ./...` passes.
- Offline validation of both packages passes:
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and the deferred
  package if present: `go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`).
- `go run ./cmd/hygiene` passes.
- The negative self-tests are shown failing against a wrong target, with output quoted in the
  review evidence: AC-3 (duplicate answered `accepted`), AC-5 (global counter) and AC-7
  (receipt never bound).
- Self-tests run 3 times for flakiness (AC-13), output quoted.
- All acceptance criteria AC-1 to AC-13 met.
- Subtask completion recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`
  for T024, T025 and T026 (event-sourced, no checkboxes).

## Risks

- **False green from a global counter.** Single-key tests pass with one counter for all keys;
  closed by AC-4 and AC-5 (interleaved keys with different expected counts).
- **False green from an unbound receipt.** A receipt that is never bound, or bound to the
  reference value, could slip past a vector that only checks the handover answer; closed by
  AC-6, AC-7 and the distinct-value check in `TestDoubleFailureReceiptConsumed`.
- **Minted value instead of an undefined variable.** If a receipt name ever matched
  `match.IsSecretName`, `Lookup` would mint a random value and the control would pass; the
  chosen names (`job`, `job.receipt`) do not match, and AC-7 proves the failure path.
- **Registry API drift.** WP01 is a dependency; follow its merged API (Notes).
- **Scope creep.** No persistence, no failure modes beyond `result: failed`, no new schema
  fields.

## Reviewer Guidance

- Reviewer: Claude Sonnet. Lean rule: a finding is a blocker only if it is likely in normal
  use, or is a data, secret or security failure; a false green counts as likely in normal use.
  Two review rounds per checkpoint.
- Check first for false greens: do the controls in AC-5 and AC-7 actually swap in the broken
  double and fail at the stated step, and does the same vector pass with the real double? Is
  the receipt consumed by a later step (not just bound) and distinct from the reference?
- Check the counting rule: per key, failed effects counted, `dedup: false` never answers
  `duplicate`, the answer check happens before binding.
- Check `TestDoublePreflight` uses `builtinRegistry()` for the baseline and the default
  registry for the lifted case, and that WP01's `TestFrozenPendingSnapshot` was not edited.
- Check scope: only `owned_files`; the test seam is unexported and unreachable from vectors.
- Not blockers: names of unexported identifiers, reference/receipt string format (within the
  1 to 200 character rule), table formatting of `contract-tests.md`.
