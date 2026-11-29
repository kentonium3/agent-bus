---
work_package_id: WP01
title: 'Shared groundwork: schemas, catalogue, harness and README fragment'
dependencies: []
requirement_refs:
- FR-014
- FR-015
- FR-003
- FR-007
- FR-017
- FR-019
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 9a12c25c957f1f3864a4ebcc7fe5bf52ddb508a0
created_at: '2026-11-28T21:44:29.456836+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
history:
- at: '2026-11-28T20:43:01Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: architect-alphonso
authoritative_surface: docs/design/slice-1-contracts/
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/schemas/vector.schema.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/schemas/local/wake-config.schema.json
- docs/design/slice-1-contracts/schemas/local/client-config.schema.json
- docs/design/slice-1-contracts/schemas/http/message.send.request.schema.json
- docs/design/slice-1-contracts/schemas/http/session.remove.request.schema.json
- docs/design/slice-1-contracts/vectors/fixtures/root.json
- docs/design/slice-1-contracts/vectors/fixtures/project.json
- docs/design/slice-1-contracts/vectors/fixtures/team.json
- docs/design/slice-1-contracts/vectors/fixtures/team_cli.json
- internal/schemacheck/**
- docs/design/slice-1-contracts/fragments/WP01-*
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Shared groundwork: schemas, catalogue, harness and README fragment

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make, once and before any parallel contract work, every cross-cutting change to the slice-1 shared
schemas, the catalogue, the envelope, the harness format (`vector.schema.json`) and the four base
fixtures, and remove the `compilePattern` shim from `internal/schemacheck`. Write the README and
`contract-tests.md` intro text for these changes as fragments that WP14 splices in later.

## Context

Mission `slice-1-contracts-01M8HWBH` freezes `docs/design/slice-1-contracts/`, moves headless launch to
a new `docs/design/slice-4-contracts/` (WP02), and ships a Go runner `cmd/contract-test` (WP11 to WP13).
WP01 is in **wave 1** (lane group 0, in parallel with WP02, WP11 and WP12). Every wave-2 contract WP
(WP03 to WP10) depends on WP01 and must never edit a WP01 file. So anything they need from the shared
files must be decided here. Under-deciding forces change requests later. Over-deciding pre-empts the
owning WP's design. Where this prompt makes a call that a later WP owns semantically, it says so.

### Rulings and amendments that apply (copied from plan.md; later items win)

- **F3.** `install configure` refuses an old provider with `prerequisite_missing` and `data.minimum`.
  The poll-only override is a flag on `work assign` (WP08).
- **F4.** `install configure` mints a random conversation reference into the per-conversation MCP
  config. The server mints none. The wake-config argument shape is decided by WP01.
- **F5.** WP01 pre-decides the shared schemas and catalogue. Parallel WPs own disjoint files.
- **F6.** The runner executes HTTP and CLI steps plus simple harness actions. Fake provider, terminal,
  relay and fault actions report `pending`. (Your harness changes are contract text, not runner code.)
- **F12.** OI-43 accepted (`client.json` `response_timeout_seconds`). OI-47 retired (help is text only).
- **Shared-file list (plan "Shared-file rule").** WP01 makes: `abs_path` (FR-014);
  `refusal_data.minimum` (FR-007); `common.expiry` caps of 3600 on `heartbeat_seconds` and
  `observation_interval_seconds` (OI-39); launch-free `local/wake-config` arguments carrying the
  conversation reference minted by `install configure`, no `--launch-id` (FR-003, FR-017);
  `local/client-config` `response_timeout_seconds`, integer 1 to 3600, default 30 (OI-43); harness
  changes: a `fake_provider` `version` argument, the fake provider starting attach from the wake
  configuration `install configure` wrote, a destination double with no deduplication (R-06), a relay
  `partial_write` mode (OI-42), and removal of the launch-only actions `on_launch`, `fake_terminal*`
  and `write_cli_state.launch_account`.
- **A3.** `lease_not_held`, `operator_stopped` and `channel_not_ready` leave the slice-1 catalogue and
  envelope. `prerequisite_missing` stays; its vector is WP04's provider-floor vector.
- **A8.** Add `duplicate_item` and `content_type` to the `refusal_data` reason enum; a step-level
  `omit_content_type: true` on HTTP steps (for WP09's OI-46 vector); a typed substitution
  `unix_ms:<variable>` turning an RFC 3339 variable into integer Unix milliseconds (WP10's R-40 and
  OI-5). The README "Running a step" text for these is WP01's.
- **A11 / R2-6.** `--retry-key` is withdrawn. WP01 adds a harness action `stderr_assert` (`step`: the
  label of an earlier CLI step, `not_contains_vars`). It checks that step's captured stderr after
  `read_attempt` has bound the retry key. WP05 uses it; WP13 executes it.
- **R2-4.** For R-13, `choice.command` is a string. WP01 adds the typed substitution `argv:<variable>`,
  which splits the documented join command grammar on single spaces (its tokens never contain spaces).
  The runner substitutes the configured binary for `agent-bus`, with no shell. WP12 implements it,
  WP06 writes the vector.
- **Round-2 note.** The `root` fixture runs `install configure` for an account only, with no
  conversation destination. It configures the account and mints no conversation reference.
- **A14 (wins over everything earlier).** One owner per file for the whole mission. WP01 only:
  `catalogue.json`, `schemas/{vector,envelope,common}.schema.json`,
  `schemas/local/{wake-config,client-config}.schema.json` (whole files),
  `schemas/http/message.send.request.schema.json`, `schemas/http/session.remove.request.schema.json`,
  `vectors/fixtures/{root,project,team,team_cli}.json`, `internal/schemacheck/**`. `surfaces.md`,
  `contract-tests.md` and `README.md` are WP14's: you change them only through fragments. No `freeze/`
  directory or template is created; `fragments/WPnn-freeze.md` replaces it. A14 also pre-decides, for
  WP01: **R-02** `message.send.request` gets `session` (a `session_id`) and `project` (a `slug`), both
  **required** (this replaces R2-1's wave-3 step and A3's "optional"); **R-30**
  `session.remove.request` requires `expected_effects_sha256` when `dry_run` is false; `refusal_data`
  gets `minimum`, `intent`, `duplicate_item`, `content_type`; **R-36** `delivery_detail` becomes a
  `oneOf` of the full detail (party) and a receipt-metadata-only view with no `evidence` or `notes`
  (nonparty); **R-11** `evidence` admits `recovered_result` for a delivery finished as `failed`,
  carrying the destination failure receipt; **A3** removal of the three codes; the round-2 fixture note.
  Each wave-2 owner then migrates its own vector files.
- **A15 narrow-check fixes for WP01** (each is an acceptance criterion below): R2-1 (removal digest
  required only when `dry_run` is false), R2-4 (`argv:` expansion wording), R2-6 (`label`, and
  `stderr_assert.step` names exactly one unique earlier CLI step), and note R2-8 (WP01 owns the README
  Timing edit: OI-19 and the A6/R2-3 deadline floor; WP10 writes no README fragment).
- **A6 / R2-3 deadline floor text** (for your README Timing fragment): for a session not yet `gone` at
  startup, including a live lease with seconds left, the sweep and request-time expiry both use
  max(lease deadline, ready + one session lease) (K-17, spec FR-005). WP10 owns the rule in surfaces.md
  and the vectors; you own the README sentence.
- **OI-19 disposition:** monotonicity applies to the harness clock base; `offset_seconds` may go back.
- **OI-44 disposition:** the literal `example` infix is reserved for vectors and never minted by a
  conforming server; the runner's run-time check is WP12's.

### Repository facts you build on (verified against the base tree)

- `internal/schemacheck/check.go`: `Check(contractsDir)` builds a loader keyed by `$id` and by a
  `https://schemas.invalid/<relative path>` address, compiles every `*.schema.json` with Draft 2020-12,
  calls `compiler.UseRegexpEngine(compilePattern)`, and only **parses** `catalogue.json` and every
  `vectors/**/*.json` (it does not validate vectors against the vector schema). `compilePattern`
  special-cases the exact string `^/.{0,4095}$`. `check_test.go` has `TestContracts`,
  `TestCheckLocalReferencesAndErrors` and `TestAbsolutePathPattern` (the shim test).
- `common.schema.json` (`urn:agent-bus:contract:common:1`): `$defs.abs_path` is
  `{"type":"string","pattern":"^/.{0,4095}$"}`. `$defs.expiry` caps all eight members at 31536000.
  `$defs.refusal_data` (a `oneOf` of null and an object with `additionalProperties: false`) **already
  has** `minimum` (`["string","null"]`, maxLength 64), `program` and `intent` (`$ref` `intent_view`);
  its `reason` enum lacks `duplicate_item` and `content_type`. `$defs.evidence.kind` **already lists**
  `recovered_result`; `reference` is described as "required with destination_idempotent".
  `$defs.delivery_detail` is a single object with 11 required members including `evidence`; there is
  no `notes` member (the "notes" of R-36 are the `note` members of the evidence items).
- `catalogue.json` has 40 codes (an array under `codes`). `envelope.schema.json`
  (`urn:agent-bus:contract:envelope:1`) lists every code in `properties.code.enum` and has one
  `allOf` `if`/`then` branch per code binding status, message and next-step text.
- The three removed codes are cited only by files that move or are rewritten: `store.json` vector
  `st-i` (`lease_not_held`; WP10 removes it), `cli-start.json` vectors `start-attempt-paused` and
  `start-paused` (`operator_stopped`; WP03), the seat and handover schemas and vectors (WP02 deletes
  them), and the Seats, Handover and start text of `surfaces.md` and `contract-tests.md`.
- `prerequisite_missing` vectors today carry `data` `{"program": "terminal", "minimum": null}`.
- `local/wake-config.schema.json` `args` is `prefixItems` `["attach", "--launch-id", <launch_id>,
  "--conversation", <conversation_ref>]`, `items: false`, `minItems: 5`; `env` has `maxProperties: 0`.
- `local/client-config.schema.json` has no `response_timeout_seconds`; it still requires the launch
  members `terminal_program`, `launch_account` and `account_switch_program`.
- `vector.schema.json` (`urn:agent-bus:contract:vector:1`): `$defs` `http_step`, `cli_step`,
  `harness_step`, `store_step`, `store_write_step`, `expect_fields`. `harness.action` is an enum of 38
  actions; `harness.args` is only `{"type":"object"}`. `subst` values are free strings.
- `message.send.request` has `schema_version`, `kind`, `to`, `subject`, `body`; required
  `schema_version`, `kind`, `to`, `body`. `session.remove.request` has `session`, `dry_run`,
  `expected_effects_sha256` and a `not` that forbids the digest when `dry_run` is `true`.
- Fixtures: `root` (5 steps; step 4 is `install configure` with no conversation destination and a
  response with no conversation reference), `project`, `team` (uses `set_time`, `heartbeat`),
  `team_cli` (three `write_cli_state` with `actor` and `conversation` only). None uses `on_launch`,
  `fake_terminal*`, `launch_account`, `message.send` or `session.remove`.

## Owned files

Edit only these files. A change anywhere else goes as a change request in your
`fragments/WP01-freeze.md`.

- `docs/design/slice-1-contracts/catalogue.json`
- `docs/design/slice-1-contracts/schemas/vector.schema.json`
- `docs/design/slice-1-contracts/schemas/envelope.schema.json`
- `docs/design/slice-1-contracts/schemas/common.schema.json`
- `docs/design/slice-1-contracts/schemas/local/wake-config.schema.json`
- `docs/design/slice-1-contracts/schemas/local/client-config.schema.json`
- `docs/design/slice-1-contracts/schemas/http/message.send.request.schema.json`
- `docs/design/slice-1-contracts/schemas/http/session.remove.request.schema.json`
- `docs/design/slice-1-contracts/vectors/fixtures/{root,project,team,team_cli}.json`
- `internal/schemacheck/**`
- `docs/design/slice-1-contracts/fragments/WP01-*` (new: `WP01-readme.md`,
  `WP01-contract-tests-intro.md`, `WP01-freeze.md`)

Read but never edit: `README.md`, `surfaces.md`, `contract-tests.md` (WP14), every other schema and
vector file (their wave-2 owners), `kitty-specs/**`.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| OI-19 | closed | Monotonicity applies to the harness clock base; `offset_seconds` may go back | README.md "The harness" (Harness clock) and "Timing" |
| OI-44 | closed | The literal `example` infix is reserved for vectors and never minted by a conforming server; the runner's run-time check is WP12's | README.md "Variables" |

FRs delivered: FR-014 (whole), FR-015 (README text half; the CI half is WP11), and the shared schema
halves of FR-003, FR-007, FR-017 and FR-019. Schema halves of ids whose rows belong to other WPs:
OI-39 (row WP03), OI-43 (WP05), R-02 and R-36 (WP07), R-06 and R-11 (WP08), R-30 (WP05), OI-42 (WP05),
OI-45 and OI-46 (WP09), R-40 and OI-5 (WP10), R-13 (WP06), R-32 (WP05). Do not write rows for them.

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by
  hand.
- Implementation command:
  `spec-kitty agent action implement WP01 --agent <name> --mission slice-1-contracts-01M8HWBH`

### Subtask T001: Bounded `abs_path` and removal of the `compilePattern` shim (FR-014, research R1)

**Purpose.** Replace the counted repeat that Go RE2 cannot compile with a bound that both ECMA-262
and RE2 accept, then delete the special case.

**Steps.**
1. In `common.schema.json`, set `$defs.abs_path` to exactly this JSON (the `\u2028` and `\u2029` are
   JSON string escapes, so the decoded pattern holds the literal characters; `\\r` and `\\n` decode
   to the regex escapes `\r` and `\n`):
   `{"type": "string", "maxLength": 4096, "pattern": "^/[^\\r\\n\u2028\u2029]*$"}`
2. In `internal/schemacheck/check.go`, delete `compilePattern` and the
   `compiler.UseRegexpEngine(compilePattern)` call. Remove the now-unused `regexp` import. Do not add
   another engine: the library's default (Go `regexp`) is the required dialect (research R2).
3. Refactor only as needed so tests can compile a single `$def` through the same local loader (for
   example extract `loadDocuments(contractsDir)` and `newCompiler(documents)` helpers used by `Check`).
   Keep `Check`'s signature and its error text (`no local schema for %q`).
4. In `check_test.go`, delete `TestAbsolutePathPattern`. Add `TestAbsPathSchema`, which compiles
   `urn:agent-bus:contract:common:1#/$defs/abs_path` from the real package and asserts:
   valid: `/`, `/` + 4095 x `x` (4,096 code points), `/` + 4095 x `e-acute` (4,096 code points, more
   than 4,096 bytes: proves code points, not bytes); invalid: `/` + 4096 x `x` (4,097 code points),
   `relative`, `/a\nb`, `/a\rb`, `/a` + U+2028 + `b`, `/a` + U+2029 + `b`.
   Build the U+2028/U+2029 strings with Go escapes (`"\u2028"`), so the test file stays ASCII.

**Files.** `common.schema.json`, `internal/schemacheck/check.go`, `internal/schemacheck/check_test.go`.

**Validation.** `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes;
`grep -n 'compilePattern\|UseRegexpEngine' internal/schemacheck/*.go` prints nothing;
`grep -nE '\{[0-9]*,?[0-9]{4,}\}' docs/design/slice-1-contracts/schemas/common.schema.json` prints
nothing (no counted repeat over 1000; SC-006 runs the same scan package-wide at WP14).

### Subtask T002: `common.schema.json` shared `$defs` (OI-39, FR-007, OI-29, A8, R-36, R-11)

**Purpose.** Every cross-cutting `$def` change the wave-2 WPs rely on.

**Steps.**
1. `$defs.expiry`: set `maximum` to `3600` on `heartbeat_seconds` and `observation_interval_seconds`
   (OI-39). Leave the other six members' bounds unchanged. The `project` fixture's short values (2 s)
   stay valid.
2. `$defs.refusal_data` (object branch):
   - add `"duplicate_item"` and `"content_type"` to `reason.enum` (A8; WP09 uses them for OI-45 and
     OI-46);
   - `minimum` (FR-007) and `intent` (OI-29) are already present: keep them, and add a `description`
     to `minimum`: "The lowest accepted version of data.program; null when the program is absent."
     Do not change their types.
3. `$defs.delivery_detail` (R-36): turn it into `{"oneOf": [<party>, <nonparty>]}`.
   - `<party>` is the current object, unchanged (11 required members, `evidence` included).
   - `<nonparty>` is the same `properties` minus `evidence`, `required` the same list minus
     `evidence`, `additionalProperties: false`. It therefore carries no evidence and no evidence
     notes. Add `"description": "Receipt metadata only: the view a caller who is not a party to the
     delivery gets (R-36)."` to the branch.
   - The two branches are mutually exclusive (one requires `evidence`, the other forbids it), so
     `oneOf` is decidable. WP07 owns the rule text and the vector that fills evidence and notes and
     asserts their absence; if WP07 needs a narrower nonparty member set it raises a change request.
4. `$defs.evidence` (R-11): keep `recovered_result` in `kind.enum`. Replace the `reference`
   description with: "The destination's own record under this effect key: its receipt or job id.
   Required with destination_idempotent (WP17 XV-16). With recovered_result on a work finish whose
   outcome is failed, the destination's failure receipt (R-11)." Do not add an outcome-dependent
   conditional here (the outcome is not visible in this `$def`); WP08 enforces that pairing in its own
   `work.finish` request schema if it wants a schema-level check.
5. Leave the slice-4-only `$defs` (`seat_view`, `launch_proof`, `backend`, `handover`,
   `reservation_view`, `launch_id`) in place (plan change 7). Do not rename or remove any `$def`.

**Files.** `common.schema.json`, `check_test.go` (new instance tests).

**Validation.** Add `TestSharedDefs` in `check_test.go`, instance checks through the local loader:
`expiry` with `heartbeat_seconds: 3600` valid, `3601` invalid (same for
`observation_interval_seconds`); `refusal_data` `{"reason": "duplicate_item", "pointer": "/to/1"}`
valid; `{"minimum": "1.0.0", "program": "provider"}` valid; `delivery_detail` full valid, the same
minus `evidence` valid (nonparty), the nonparty form plus `evidence` but minus `effect_key` invalid.
Each new case fails on the old schema text (check by reasoning, and state which in the test comment).

### Subtask T003: Catalogue and envelope: remove three codes, tighten `prerequisite_missing` (A3, FR-007)

**Purpose.** After WP02's move, these codes have no slice-1 vector; the coverage rule would fail.

**Steps.**
1. `catalogue.json`: delete the entries for `lease_not_held`, `operator_stopped` and
   `channel_not_ready` from `codes`. 37 codes remain. Keep array order otherwise.
2. `envelope.schema.json`: remove the three codes from `properties.code.enum`, and delete their three
   `allOf` `if`/`then` branches. Keep every other branch byte-for-byte.
3. `prerequisite_missing` stays (FR-007, F3). In its envelope `then`, add
   `"data": {"type": "object", "required": ["program", "minimum"]}` so every refusal carries both
   (FR-007: `data.program` and `data.minimum`, `minimum` null only when the program is absent). The
   catalogue message and next-step text ("Install data.program at version data.minimum or later.")
   already match; do not change them.
4. Grep the retained files for the removed codes and list each in `WP01-freeze.md` Known-red:
   `grep -rn 'lease_not_held\|operator_stopped\|channel_not_ready' docs/design/slice-1-contracts`.
   Expected owners: `vectors/store.json` `st-i` (WP10, removes it), `vectors/cli-start.json`
   `start-attempt-paused`, `start-paused` (WP03), the seat and handover schemas and vectors (WP02,
   deleted from slice 1), `surfaces.md` and `contract-tests.md` (WP14 via the owners' fragments).
5. Add a change request: README "Layout" (owner WP14) says "The 40 catalogue codes"; it becomes 37.

**Files.** `catalogue.json`, `envelope.schema.json`, `WP01-freeze.md`.

**Validation.** In `check_test.go`, a test that decodes `catalogue.json`, asserts the three codes are
absent and `prerequisite_missing` present, and that the envelope's `code.enum` equals the catalogue's
code set exactly (a cheap guard that the two files stay in step). An envelope instance with
`code: prerequisite_missing` and `data: {"program": "provider"}` is invalid; with
`{"program": "provider", "minimum": "2.0.0"}` it is valid.

### Subtask T004: Local schemas: launch-free wake config, client response deadline (FR-003, FR-017, F4, OI-43, F12)

**Purpose.** The wake channel is started from a per-conversation MCP config that `install configure`
writes, with the conversation reference it minted and no launch id.

**Steps.**
1. `local/wake-config.schema.json`: `args` becomes `prefixItems`
   `[{"const": "attach"}, {"const": "--conversation"}, {"$ref": "urn:agent-bus:contract:common:1#/$defs/conversation_ref"}]`,
   `"items": false`, `"minItems": 3`. Keep `command` (`abs_path`) and `env` (`maxProperties: 0`).
   Update the title to say it is written by the operator or by `install configure`. The reference is
   minted locally (F4): `conversation_ref` already admits a random UUID-style value
   (`^[A-Za-z0-9._:-]{1,128}$`); do not change that `$def`.
2. `local/client-config.schema.json`: add `"response_timeout_seconds": {"type": "integer",
   "minimum": 1, "maximum": 3600, "default": 30, "description": "Client response deadline for
   non-wait calls; a long poll waits wait_seconds plus a margin (OI-43)."}`. Do **not** add it to
   `required` (absent means 30), so every existing `client.json` the harness writes stays valid.
3. Leave the launch members (`terminal_program`, `launch_account`, `account_switch_program`) as they
   are: removing them is not pre-decided by the plan, and `write_cli_state` still writes them (with
   `launch_account` always null after T006). Record this under Risks in your freeze fragment as a note
   for WP14's freeze review, not as a change.

**Files.** the two local schemas; `check_test.go`.

**Validation.** Tests: `{"mcpServers": {"agent-bus": {"command": "/usr/local/bin/agent-bus", "args":
["attach", "--conversation", "00000000-0000-4000-8000-000000000012"], "env": {}}}}` valid; the old
five-element form with `--launch-id` invalid; a client config with `response_timeout_seconds` 0 and
3601 invalid, 30 valid, absent valid.

### Subtask T005: Request schemas: `message.send` membership, `session.remove` digest (R-02, R-30)

**Purpose.** Pre-decide the two request changes so wave-2 owners migrate their own vectors (A14).

**Steps.**
1. `http/message.send.request.schema.json`: add
   `"session": {"$ref": "urn:agent-bus:contract:common:1#/$defs/session_id"}` and
   `"project": {"$ref": "urn:agent-bus:contract:common:1#/$defs/slug"}`, and add both to `required`
   (R-02; A14 replaces R2-1's wave-3 step and A3's optional form). Add a `description` on each:
   "The session the sender expects to send from" and "The project the sender expects to send in".
2. `http/session.remove.request.schema.json`: keep the existing `not` (no digest on a dry run) and add
   `"if": {"properties": {"dry_run": {"const": false}}, "required": ["dry_run"]}, "then":
   {"required": ["expected_effects_sha256"]}` (R-30). Description on the member: "SHA-256 of the
   effects of the preview the operator saw; required when dry_run is false."
3. Do not touch any vector file. List in Known-red every retained file that has a schema-labelled send
   or a non-dry-run removal, with its owner (A14 names them): sends in `cli-start.json` (WP03),
   `http-common.json` (WP09), `messaging.json` (WP07), `work.json` (WP08), `lease-expiry.json` and
   `store.json` (WP10); non-dry-run removals in `cli.json` and `session.json` (WP05),
   `messaging.json` (WP07), `work.json` (WP08), `store.json` (WP10). Confirm with
   `grep -rln 'op.message.send.request:1\|op.session.remove.request:1' docs/design/slice-1-contracts/vectors`.

**Files.** the two request schemas; `check_test.go`; `WP01-freeze.md`.

**Validation.** Tests: a send without `session` invalid, with both valid; a removal
`{"schema_version": 1, "session": "s-...", "dry_run": false}` invalid, the same plus a 64-hex digest
valid, `dry_run: true` without the digest valid, `dry_run: true` with the digest still invalid.

### Subtask T006: Harness format in `vector.schema.json`, and the fixtures (R-06, OI-42, A8, R2-4, R2-6)

**Purpose.** Give the wave-2 WPs every harness construct they need, and remove the launch-only ones.

**Steps.**
1. `harness.action` enum: remove `on_launch`, `fake_terminal`, `fake_terminal_assert`,
   `fake_terminal_release`; add `stderr_assert`.
2. Add per-action argument schemas as `allOf` `if`/`then` branches on `harness_step.properties.harness`
   (`if` `action` const X, `then` `args` is the object below with `additionalProperties: false`). Only
   for these actions; every other action's `args` stays `{"type": "object"}`:
   - `fake_provider`: `channel` (`consented` default, `declined`, `consent_pending`), `version`
     (string, maxLength 64: the version the fake provider reports when `install configure` checks the
     provider floor; default the recorded floor; WP04 owns the floor and where it is recorded),
     `actor`, `wake_config` (an absolute path: the per-conversation wake configuration that
     `install configure` wrote), `into`. With `wake_config`, the harness starts the fake provider now,
     as `actor`, with `--mcp-config <wake_config>`; it starts the `command` and `args` named there (the
     `agent-bus attach` process) and binds `<into>.conv` (the conversation reference from the args)
     and, from the first channel notification, `<into>.intent`, `<into>.digest`, `<into>.nonce`.
     Without `wake_config`, it only sets the behaviour for the next start. WP03 builds on this.
   - `fake_provider_assert`: `mcp_initialized`, `wake_config_args`, `notification_deliveries_include`,
     `notification_deliveries_exclude` (all optional, as today).
   - `provider_handover`: `effect_key`, `expect` (`accepted`, `duplicate`), optional `note`, optional
     `dedup` (boolean, default true; `false` is the **non-deduplicating destination double** of R-06:
     it applies every handover it receives and never answers `duplicate`), optional `result`
     (`applied` default, or `failed`: the double records the effect as failed and issues a failure
     receipt, R-11), optional `into` (binds the reference the double issued as the variable `<into>` itself, and
     the failure receipt, when `result` is `failed`, as `<into>.receipt`; pinned by the orchestrator
     2026-11-28 for WP08). Check 8 counts both as defined. WP08 builds on this.
   - `relay`: `mode` (`drop_reply`, `respond`, `forward_then_respond`, `hold_then_drop`, `hold_reply`,
     `partial_write`), `match`, `times`, `response`, `release_after_seconds`, `after_bytes`.
     `partial_write` (OI-42): read `after_bytes` (integer, minimum 1, default 1) bytes of the matching
     request from the client, forward none, and close the client connection with no reply. WP05
     builds on this.
   - `write_cli_state`: `actor`, `conversation`, `include`, `programs` (`fake`, `logged_out`),
     `session_bearer`. `launch_account` is gone; `missing_terminal` and `probe_denied` go with the
     fake terminal.
   - `stderr_assert` (R2-6): required `step` (a label, same pattern as below) and `not_contains_vars`
     (array of variable names, `minItems: 1`). Effect: the captured stderr of the earlier CLI step with
     that label contains none of the variables' values.
3. `cli_step.properties.label`: optional, `{"type": "string", "pattern": "^[a-z0-9][a-z0-9_.-]{0,63}$"}`,
   vector-local.
4. `http_step.properties.omit_content_type`: optional `{"const": true}` (A8): the harness sends the
   POST with no `Content-Type` header.
5. `subst`: add a `description` naming the source forms: a variable name, `sha256:<secret>`,
   `template:<text>`, `unix_ms:<variable>`, `argv:<variable>`. Keep the value type a free string.
6. In `internal/schemacheck`, extend `Check` with a structural label check over every vector (nested
   step lists inside `background`, `schedule` and similar `args.steps` included): CLI-step labels are
   unique within a vector, and each `stderr_assert.step` names exactly one unique earlier CLI step in
   the same vector (R2-6). Report `file: vector <id>: ...`. Add a negative-control test in a temp
   directory (duplicate label; forward reference; unknown label).
7. Add `TestHarnessSchema`: compile `urn:agent-bus:contract:vector:1` and validate (a) the four WP01
   fixtures from the real tree; (b) a minimal synthetic suite using `label`, `stderr_assert`,
   `omit_content_type`, `relay` `partial_write`, `provider_handover` `dedup: false`, `fake_provider`
   `version` and `wake_config`, and `unix_ms:`/`argv:` subst values (valid); (c) negatives that fail on
   the old text: `on_launch`, `fake_terminal`, `write_cli_state` with `launch_account`,
   `stderr_assert` without `step`. Do not validate other WPs' suite files in a test (they are
   known-red until their owners run, and `go test ./...` must stay green).
8. Fixtures: confirm `root.json` step 4 (`install configure`) stays account-only: no conversation
   destination in argv, and no conversation reference in the expected `data`. `team_cli.json` passes
   only `actor` and `conversation`. No fixture uses a launch-only action or `launch_account` (verified
   in the base tree). Edit a fixture only if your schema change makes it invalid; otherwise leave it.

**Files.** `vector.schema.json`, fixtures (only if needed), `internal/schemacheck/*`.

**Validation.** `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes and the new tests
fail if you revert the schema (try it once locally).

### Subtask T007: Fragments: README, `contract-tests.md` intro, freeze (FR-015, OI-19, OI-44, A6/R2-3, R2-8)

**Purpose.** All README text for T001 to T006, which WP14 splices into WP14-owned files.

**Fragment protocol (A14).** Files `docs/design/slice-1-contracts/fragments/WP01-<topic>.md`, only your
own. One fragment file may hold several blocks, each with header lines `Target: <file>`,
`Section: "<exact heading>"`, `Mode: replace | add-after "<heading>" | remove`, and
`Builds on: <fragment>` when relevant; the body is the complete new text. For a `##` section that has
a `###` child you do not own, add a line `Scope: body up to the next heading of any level` so WP14
does not overwrite the child. Never write under `kitty-specs/`.

**Steps.** Write `fragments/WP01-readme.md` (target `README.md`; WP01 owns every README section except
"Layout", the "Launch host prerequisites" subsection, and the Contents list, which are WP02/WP14):
1. `## What a test runs against` (Scope note; keep `### Launch host prerequisites` untouched): attach
   is started by the fake provider from the wake configuration `install configure` wrote; drop
   "the terminal backend" from Platform.
2. `## The harness` (Scope note; `### Variables` is a separate block): Harness clock row becomes "The
   harness clock base is UTC with millisecond precision and strictly later than every value it
   produced before in the same vector; a `set_time` value is that base plus `offset_seconds`, so a
   negative offset may be earlier than an earlier harness time" (OI-19). Remove the Fake account switch
   and Fake terminal program rows. Rewrite Fake provider program as launch-free (started by
   `fake_provider` with `wake_config`; reports its `version`; no launch id, no `on_launch`). Provider
   double row gains the `dedup: false` destination double and `result: failed`.
3. `### Variables`: drop the `on_launch` bindings and the `<launch>.proof` sentence; bound values from
   `fake_provider` `into`; add the OI-44 rule: "The literal `example` infix is reserved for vector
   placeholders. A conforming server or CLI never mints an identifier, reference or secret containing
   it; the runner checks every bound value at run time." Replace "launched conversations, whose
   reference the server mints" (in `## Vector files`, its own block) with the `install configure` rule
   (F4), add `label` to the step description there, and remove the `seated` fixture row.
4. `## Running a step`: `unix_ms:<variable>` (an RFC 3339 variable as an integer of Unix
   milliseconds); `argv:<variable>` with this exact wording (R2-4): "`argv:<variable>` expands in place
   of exactly one array element and keeps the arguments after it. The variable holds a command in the
   documented join grammar (`agent-bus session join --conversation <C> --project <P> --role <R>
   --from-intent <J>`, surfaces.md); the runner validates it against that grammar, splits it on single
   spaces (its tokens never contain spaces), and calls the configured binary directly in place of
   `agent-bus`, with no shell."; `omit_content_type: true` sends the POST with no `Content-Type`.
5. `## Matching an expectation`: CLI stderr is compared only through `stderr_not_contains` and
   `stderr_assert`.
6. `## Harness actions`: remove `on_launch`, `fake_terminal`, `fake_terminal_release`,
   `fake_terminal_assert`; rewrite `fake_provider`, `provider_handover`, `relay` (`partial_write`),
   `write_cli_state` (no `launch_account`, no terminal program modes); add `stderr_assert` ("`step`
   must name exactly one unique earlier CLI step's `label` in the same vector").
7. `## Timing`: keep the fixture values; replace "and before it reports ready after a start" with the
   K-17 floor: "For every session not yet `gone` when the server starts, including one whose lease
   still has seconds left, both the sweep and request-time expiry use max(lease deadline, ready + one
   session lease)." Add the OI-19 sentence on offsets.
8. `## Offline validation`: replace the current command block (a Python validator run from a tooling
   path outside this repository) with `go run ./cmd/contract-test validate docs/design/slice-1-contracts`
   and `--deferred docs/design/slice-4-contracts`; list the eight checks plus the index check; no
   private path, no tool versions (FR-015).

Write `fragments/WP01-contract-tests-intro.md`: target `contract-tests.md`, `Section: "# Slice-1
contract tests"`, `Mode: replace`, Scope note; the intro says the index check of
`go run ./cmd/contract-test validate` enforces one row per vector id, and names no private path.

Write `fragments/WP01-freeze.md` with `## Rows` (`| Id | Status | Disposition | Location |`, rows
OI-19 and OI-44 from the table above), `## Known-red` (from T003 and T005, plus `cli-start.json`
(WP03) for `on_launch`, `fake_terminal*`, `launch_account` and the five-element wake-config args), and
`## Change requests` (`- CR-WP01-1 | target: README.md "Layout" (owner WP14) | change: the catalogue
row says 37 codes, not 40 | reason: A3`).

**Validation.** One `grep -nF` per target heading, all must print a line:
`grep -nF '## What a test runs against' docs/design/slice-1-contracts/README.md`,
and likewise `'## The harness'`, `'### Variables'`, `'## Vector files'`, `'## Running a step'`,
`'## Matching an expectation'`, `'## Harness actions'`, `'## Timing'`, `'## Offline validation'` in
`README.md`, and `grep -nF '# Slice-1 contract tests' docs/design/slice-1-contracts/contract-tests.md`.

## Acceptance criteria

- `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- `GOTOOLCHAIN=go1.27.4 go test ./...` passes.
- `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes, including the new tests
  `TestAbsPathSchema`, `TestSharedDefs`, `TestHarnessSchema`, the catalogue/envelope test, the request
  schema tests and the label negative controls. (WP01 cannot use `cmd/contract-test`; WP11 runs in
  parallel.)
- `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (the operator may supply a private pattern list
  with `--patterns <file>`; never print or copy that file's contents).
- `compilePattern` and `UseRegexpEngine` are gone from `internal/schemacheck`.
- The fragment heading greps in T007 each print a line.
- `git diff --name-only` against the base lists only owned files.
- **Narrow-check fix (R2-1, 2026-11-28):** the removal-digest requirement applies only when `dry_run`
  is false: `session.remove.request` requires `expected_effects_sha256` exactly when `dry_run` is
  false, and still forbids it when `dry_run` is true (tested both ways).
- **Narrow-check fix (R2-4, 2026-11-28):** `WP01-readme.md` "Running a step" says: "`argv:<variable>`
  expands in place of exactly one array element and keeps the arguments after it", states that the
  documented join grammar is validated, and that the configured binary is called directly.
- **Narrow-check fix (R2-6, 2026-11-28):** CLI steps have an optional vector-local `label`;
  `stderr_assert.step` must name exactly one unique earlier CLI step (schema plus the schemacheck
  label check, with negative controls).
- **Narrow-check note (R2-8, 2026-11-28):** `WP01-readme.md` holds the README Timing edit (OI-19 and
  the A6/R2-3 deadline floor).

## Definition of Done

- T001 to T007 done, each recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- All acceptance criteria hold; the three fragments exist and follow the protocol.
- Commits touch only owned files and end with the attribution line your harness requires.

## Risks

- **Over-deciding.** The `fake_provider` start (`wake_config`, `into`), the `provider_handover`
  `dedup`/`result`/`into` arguments, and `relay` `after_bytes` are WP01 calls that WP03, WP08 and WP05
  build on. If one does not fit, the owner raises a change request against WP01's file (WP14 applies
  it); do not anticipate more than listed.
- **Strict per-action args** break `cli-start.json` (launch arguments) until WP03 lands. That is the
  expected known-red; every other retained file's harness args were checked to fit.
- **Already-present members.** `refusal_data.minimum`, `refusal_data.intent` and
  `evidence.kind: recovered_result` already exist in the base tree; T002 only documents them. The
  failing-on-old-text evidence for FR-007, OI-29 and R-11 lives in WP04, WP06 and WP08 vectors.
- **Client-config launch members** stay (T004 step 3). Flag them for WP14's freeze judgment.
- **Windows.** Tests must not use file modes, signals or POSIX paths on disk; `abs_path` cases are
  pure string instances.
- **Owned-files glob.** `authoritative_surface` is `docs/design/slice-1-contracts/`, although
  `internal/schemacheck/**` is also owned; no common prefix covers both.

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14 for a wave-1 WP that cannot use the runner):
1. `go vet ./...` and `go test ./...` pass.
2. `go test ./internal/schemacheck/...` passes (in place of `contract-test validate --files`); the new
   tests fail on the old schema text.
3. The WP touched only its owned files and its own `fragments/WP01-*`.
4. OI-19 and OI-44 each have a row in `WP01-freeze.md`; Known-red names every retained file broken by
   the R-02, R-30, A3 and harness changes, with its owner.
5. Hygiene passes on the changed files; the README fragment names no private tooling path.

Also check: the `abs_path` JSON uses `\u2028`/`\u2029` escapes; `delivery_detail` branches are mutually
exclusive; the envelope code enum equals the catalogue code set; no `$def` was removed.

## Standing rules

```
- Lean rule (C-005): a review finding blocks only if it is likely in normal use, or could lose or
  corrupt data, leak a secret or break security. At most 2 review rounds per checkpoint.
- Never print the process environment: no env, printenv, set, export -p, or os.environ dumps. To check
  one variable, test whether that single named variable is set, without printing its value.
- Public-repository hygiene (C-001): no host, machine or account names, IPs, personal paths, emails,
  session ids, secrets or token paths in any file, commit message or PR text, and do not name the
  private sibling repository. Use generic placeholders.
- Stay inside owned_files. Never write under kitty-specs/.
- No new third-party Go modules (NFR-005). No server, store or launch implementation (C-002, NFR-003).
- Commit messages end with the attribution line your harness requires.
```
