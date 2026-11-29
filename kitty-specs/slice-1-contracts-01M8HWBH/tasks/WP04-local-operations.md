---
work_package_id: WP04
title: 'Local operations: install configure and controller'
dependencies:
- WP01
- WP02
requirement_refs:
- FR-007
- FR-017
- FR-009
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 8c1be005caac30d11b481148ef1417564b1626e9
created_at: '2026-11-28T21:55:11.176131+00:00'
subtasks:
- T019
- T020
- T021
- T022
- T023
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
- docs/design/slice-1-contracts/vectors/cli-local.json
- docs/design/slice-1-contracts/schemas/local/endpoint.schema.json
- docs/design/slice-1-contracts/schemas/cli/controller.configure.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/controller.run.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/install.configure.response.schema.json
- docs/design/slice-1-contracts/fragments/WP04-*
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - Local operations: install configure and controller

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Specify `agent-bus install configure` completely for slice 1: a provider version floor refused with
`prerequisite_missing` (FR-007), a per-conversation wake configuration with a locally minted
conversation reference (FR-017), and refusal of an operator bearer whose provisioning tuple differs from
the bearer store, before any write (R-08, R-25, R-33). Prove each with a vector in `cli-local.json`,
update the `install.configure` response schema, and hand WP14 the surfaces and contract-tests text as
fragments.

## Context

Mission `slice-1-contracts-01M8HWBH` freezes `docs/design/slice-1-contracts/`. WP04 is a **wave-2**
contract WP (lane group 1, in parallel with WP03, WP05 to WP10 and WP13). It depends on WP01 (shared
schemas, harness format, fixtures) and WP02 (slice-4 move); both are merged before you start. WP14
(wave 3) splices your fragments into `surfaces.md` and `contract-tests.md`, merges your freeze rows and
runs the whole-package gates. WP03 (attach) and WP06 (join, OI-32 exclusivity) consume the wake
configuration and conversation reference you specify, but they run in parallel with you, so your text
must be self-contained.

### Rulings and amendments that apply (copied from plan.md; later items win)

- **F3.** `install configure` refuses an old provider with `prerequisite_missing` and `data.minimum`.
  The poll-only override is a flag on `work assign` (WP08's, not yours).
- **F4.** `install configure` mints a random conversation reference into the per-conversation MCP
  config. The server mints none. The wake-config argument shape is decided by WP01.
- **F10.** Retired with a reason counts as frozen (all your ids are `closed`).
- **FR-007 (spec).** The minimum provider version is a floor, not a pin. `install configure` refuses an
  older provider with `prerequisite_missing`, `data.program` `provider` and `data.minimum` set, and has
  a vector. The floor is the oldest version the vectors pass on, and the surfaces name where it is
  recorded. (Override: WP08. Readiness only after nonce confirmation: WP03. K-19, OI-63.)
- **N4.** WP04 records where the provider floor's evidence lives, and tests below, at and above it.
- **FR-017 (spec) / A9.** `install configure` takes a per-conversation configuration destination,
  mints a random conversation reference on first write, and reuses it when repeated against the same
  destination (`unchanged`), so a repeat never replaces a conversation's identity. Two destinations
  under one bearer store get distinct references. The server mints none for interactive joins. OI-32
  exclusivity is keyed by (agent, conversation). WP04 tests two destinations sharing one bearer store.
- **Round-2 note.** The `root` fixture runs `install configure` for an account only, with no
  conversation destination. WP04 documents that form: it configures the account and mints no
  conversation reference.
- **A3.** `prerequisite_missing` stays in the slice-1 catalogue, and its slice-1 vector is WP04's
  provider-floor vector (the launch vectors that carried it moved to slice 4). Until you land, the
  coverage check for that code is known-red.
- **Dispositions (plan table; you may refine wording, not status).** R-08: `install configure` refuses
  an operator bearer whose provisioning tuple differs from the store, before any write; vector. R-25
  and R-33: same fix as R-08. OI-63: K-19 (FR-007): floor WP04, override WP08, readiness after nonce
  WP03; OI-63 is WP04's row.
- **A14 (wins over everything earlier).** One owner per file for the whole mission. `surfaces.md`,
  `contract-tests.md` and `README.md` are WP14's; you change them only through fragments under
  `docs/design/slice-1-contracts/fragments/WP04-*`. `schemas/local/client-config.schema.json` and
  `schemas/local/wake-config.schema.json` are WP01's whole files (the WP table's "WP04 owns
  client-config" is superseded). A wave-2 WP's acceptance is `validate --files` on its own files,
  `go test ./internal/schemacheck/...`, hygiene, and fragment targets that exist. The index, coverage,
  cross-reference and scope checks are WP14 gates.
- **A15.** No narrow-check fix is assigned to WP04. Verified: `cli-local.json` has no `message.send`
  or `session.remove` step and no removed code, so R2-1's migration does not touch your files.

### What WP01 and WP02 pinned (merged; build on these, do not edit them)

- **WP01 `local/wake-config`** (`urn:agent-bus:contract:local.wake-config:1`): `mcpServers.agent-bus`
  with `command` (`abs_path`), `args` = `prefixItems` `[{"const": "attach"}, {"const":
  "--conversation"}, {"$ref": ".../common:1#/$defs/conversation_ref"}]`, `items: false`,
  `minItems: 3`, and `env` with `maxProperties: 0`. No `--launch-id`. Written by the operator or by
  `install configure`. `conversation_ref` is `^[A-Za-z0-9._:-]{1,128}$`, so a lowercase UUID fits.
- **WP01 `local/client-config`** keeps `terminal_program`, `provider_program`, `launch_account` and
  `account_switch_program` required, and adds optional `response_timeout_seconds` (1 to 3600,
  default 30). WP01 flagged the launch members for WP14's freeze judgment; you do not change them.
- **WP01 `refusal_data`**: `minimum` (`["string","null"]`, maxLength 64, described as the lowest
  accepted version of `data.program`), `program` (string), `role` (enum includes `config`,
  `bearer_store`, `output_file`). The envelope's `prerequisite_missing` branch now requires `data`
  to be an object with both `program` and `minimum`.
- **WP01 harness (`vector.schema.json`)**: `fake_provider` args are strict: `channel` (`consented`
  default, `declined`, `consent_pending`), `version` (string, maxLength 64: the version the fake
  provider reports when `install configure` checks the provider floor; default the recorded floor),
  `actor`, `wake_config` (absolute path of a wake configuration `install configure` wrote), `into`.
  With `wake_config` the harness starts the fake provider now, with `--mcp-config <wake_config>`,
  and binds `<into>.conv` from the args; without it, the args set behaviour for the next start or
  check. `fake_provider_assert` `wake_config_args` checks the args list and validates the file against
  `local.wake-config`. Other actions you use (`make_dir`, `read_file`, `loosen_config_dir`,
  `server_stop`) keep free-form args.
- **WP01 root fixture** (`vectors/fixtures/root.json`, step 5): account-only `install configure` as
  `operator` with `--operator-bearer-file` and `--connect`, expecting `ok` with `data` exactly
  `{config_file, origin, hat, machine}`. Your schema changes must keep it valid (additions optional).
- **WP02 fragment conventions** (WP14 applies them): one fragment file may hold several entries
  separated by a line containing only `---`; each entry starts with `Target:`, then `Section: "<exact
  heading text without #>"` or `Row: <CLI command>`, then `Mode: replace | add-after "<heading>" |
  remove`, then `Builds on: <fragment>` if any; a partial removal or replacement inside a section uses
  `From: "<exact first line>"` and `Through: "<exact last line>"` anchors. WP02's change requests are
  CR-WP02-1 to CR-WP02-7; none targets your sections. WP02's known-red list does not name your files.
- **WP11 runner**: `go run ./cmd/contract-test validate --files <p1,p2,...> <pkg>` runs checks 1 to 6
  and 8 and reports only for the named package-relative files.

### Repository facts (verified against the base tree)

- `vectors/cli-local.json`: suite `cli-local`, surface `cli`, setup `root`, three vectors:
  `cl-configure` (`unchanged`, `ok`, `state_conflict`, `unsafe_location`, `usage_invalid`),
  `cl-run` (`busy`, `root_not_found`, `usage_invalid`, `ok`), `cl-install` (`unchanged`,
  `unsafe_location` with `data.role` `config`, `usage_invalid`). None uses a launch-only action.
- `schemas/cli/install.configure.response.schema.json`: `code` enum `ok`, `unchanged`,
  `unsafe_location`, `usage_invalid`, `internal_error`; ok `data` is `{config_file, origin, hat,
  machine}`, all required, `additionalProperties: false`; else `refusal_data`.
- `controller.configure.response`, `controller.run.response` and `local/endpoint` need no change for
  any WP04 id. Leave them byte-identical unless `validate --files` reports a finding in them.
- `surfaces.md` "## Local operations" (three paragraphs: `controller configure`, `controller run`,
  `install configure`); the `install configure` paragraph ends "The same content again is
  `unchanged`." The CLI table row is ``| `agent-bus install configure` | `install.configure` |
  `--origin URL --hat H --machine M --trust-root-file F [--operator-bearer-file F] [--connect
  HOST:PORT] [--terminal-program F] [--provider-program F] [--launch-account U]
  [--account-switch-program F]` |``.
- `surfaces.md` "## CLI" (WP05's): **Local files** says `install configure` writes `terminal_program`
  `tmux` and `provider_program` `claude` when not given; **Connection** says the bearer store records
  `origin`, `hat` and `trust_root_sha256`, and any later difference is `insecure_endpoint` before
  dialing. `vectors/cli.json` `cli-bearer-bound` (WP05's) runs `install configure` as `worker` with a
  different origin and **no** `--operator-bearer-file`, expecting `ok`, then `insecure_endpoint` at use
  time. Your R-08 rule must leave that vector's expectations true.
- Catalogue: `prerequisite_missing` (exit 2, "A required program is missing or below its minimum
  version.", next step "Install data.program at version data.minimum or later."); `state_conflict`
  (exit 2, "The object's current state does not allow this change.", next step "Read the current
  state, decide, and send a new request.").
- No provider version evidence exists anywhere in the repository.

## Owned files

- `docs/design/slice-1-contracts/vectors/cli-local.json`
- `docs/design/slice-1-contracts/schemas/local/endpoint.schema.json`
- `docs/design/slice-1-contracts/schemas/cli/controller.configure.response.schema.json`
- `docs/design/slice-1-contracts/schemas/cli/controller.run.response.schema.json`
- `docs/design/slice-1-contracts/schemas/cli/install.configure.response.schema.json`
- `docs/design/slice-1-contracts/fragments/WP04-*` (new: `WP04-surfaces.md`,
  `WP04-contract-tests.md`, `WP04-freeze.md`)

Edit only these files. A change anywhere else goes as a change request in your `fragments/WP04-freeze.md`.

Read but never edit: `surfaces.md`, `contract-tests.md`, `README.md` (WP14); `catalogue.json`,
`schemas/{common,envelope,vector}.schema.json`, `schemas/local/{wake-config,client-config}.schema.json`,
`vectors/fixtures/*` (WP01); `vectors/cli.json` (WP05); every other WP's files; `kitty-specs/**`.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| R-08 | closed | `install configure` refuses an operator bearer whose provisioning tuple differs from the bearer store, before any write | surfaces.md "Local operations"; vector `cl-install-tuple` |
| R-25 | closed | Same fix as R-08 | surfaces.md "Local operations"; vector `cl-install-tuple` |
| R-33 | closed | Same fix as R-08 | surfaces.md "Local operations"; vector `cl-install-tuple` |
| OI-63 | closed | K-19 (FR-007): provider floor in `install configure` (WP04), assignment override (WP08), readiness after nonce (WP03) | surfaces.md "Local operations" (Provider floor); vector `cl-provider-floor` |

FRs delivered: FR-007 (the floor half), FR-017 (whole, contract side), FR-009 (for the four rows).

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by
  hand.
- Implementation command:
  `spec-kitty agent action implement WP04 --agent <name> --mission slice-1-contracts-01M8HWBH`

### Decision needed before T019: the floor value

The floor is a real provider version string (dotted numeric, for example `X.Y.Z`). It cannot be
derived from this repository. **Use the value the lead gives in the implement hand-off. If none is
given, stop before T019 and ask the lead; do not invent one.** Below, `<FLOOR>` is that value,
`<BELOW>` is a version strictly lower than it under the comparison rule (T019 step 2), and `<ABOVE>`
is `<FLOOR>` with its second component incremented and later components set to 0.

### Subtask T019: Provider floor (FR-007, F3, N4, OI-63)

**Purpose.** A conversation configured to start the wake channel needs a provider that supports it.
`install configure` checks the provider version against a recorded floor and refuses below it.

**Steps.**
1. Contract text (for `WP04-surfaces.md`, T023). Add to "Local operations" a paragraph headed
   **Provider floor.** stating:
   - The floor is `<FLOOR>`. It is recorded in this paragraph only; vectors and the harness default
     (`fake_provider` `version`) use the same value. It is a floor, not a pin: any later version is
     accepted.
   - Evidence: the floor is the oldest provider version on which the slice-1 vectors pass against the
     real provider adapter. The phase-4 conformance run is that evidence; raising the floor is a
     change to this paragraph and to `cl-provider-floor`, in the same commit.
   - The check runs only in the per-conversation form (with `--wake-config`, T020), because only
     that form prepares the provider to start the wake channel. The account-only form checks no
     provider.
2. Mechanism: `install configure` runs `<provider_program> --version` (the configured or given
   program; default `claude` looked up on `PATH`), with no shell, reads the first line of stdout and
   takes its first token matching `^[0-9]+(\.[0-9]+)*`. Versions compare component by component as
   integers; a missing component counts as 0. A program that is absent or not executable, exits
   non-zero, or prints no such token is treated as below the floor.
3. Refusal: below the floor is `prerequisite_missing`, `data` `{"program": "provider", "minimum":
   "<FLOOR>"}`, exit 2, before any write (no `client.json`, bearer store or wake configuration is
   created or changed).
4. Vector `cl-provider-floor` in `cli-local.json` (setup `root`, actor `operator`, cites
   `["FR-007", "OI-63", "K-19"]`):
   - `make_dir` `{path, mode: "0700"}` with `subst` `/harness/args/path` =
     `template:{root}.conv` (a fresh sibling of the bus root; use this pattern, it needs no new
     harness variable).
   - `fake_provider` `{"version": "<BELOW>"}`; then `install configure` with the root fixture's
     account options (origin `https://bus.example.test:8443`, `--hat example-hat`, `--machine
     example-machine-operator`, `--trust-root-file` from `trust_root_file`, `--connect` from
     `relay.connect`) plus `--provider-program` (`subst` from `provider.program`) and
     `--wake-config` (`subst` `template:{root}.conv/floor.json`). Expect exit 2, schema
     `cli.install.configure.response`, `prerequisite_missing`, `data` `{"program": "provider",
     "minimum": "<FLOOR>"}`, the catalogue message and next step (`command` null).
   - `fake_provider` `{"version": "<FLOOR>"}`; the same command; expect `ok` with the
     per-conversation `data` (T022). `ok`, not `unchanged`, also proves the refusal wrote nothing.
     `bind` `/data/conversation_ref` to `floor.conv`; `ignore` `/data/config_file` and
     `/data/wake_config_file`.
   - `fake_provider` `{"version": "<ABOVE>"}`; the command with `--wake-config`
     `template:{root}.conv/floor-above.json`; expect `ok`.
   - A `note` on the first refusal: the vector fails on the old text, whose `install configure` had
     no floor and no `prerequisite_missing` code.

**Files.** `vectors/cli-local.json`; text for `fragments/WP04-surfaces.md`.

**Validation.** `validate --files vectors/cli-local.json` exits 0; the refusal body validates against
the envelope's `prerequisite_missing` branch (both `program` and `minimum` present).

### Subtask T020: Per-conversation destination and the conversation reference (FR-017, A9, F4)

**Purpose.** Each conversation gets its own wake configuration with its own reference, minted
locally, stable across repeats.

**Steps.**
1. Grammar. Add `[--wake-config F]` to the `install configure` row: `F` is the absolute path of the
   per-conversation MCP configuration to write. Pin this exact option name; WP03 and WP06 rely on it.
   Keep every other option of the row as it is (see Risks for the launch-only options).
2. Contract text (T023), two named forms:
   - **Account-only form** (no `--wake-config`; the `root` fixture uses it): writes `client.json` and,
     with `--operator-bearer-file`, the bearer store, as today. It mints no conversation reference,
     writes no wake configuration and checks no provider. `data` is `{config_file, origin, hat,
     machine}`.
   - **Per-conversation form** (`--wake-config F`): also checks the provider floor (T019), then
     writes `F` (mode 0600) so that it validates against `urn:agent-bus:contract:local.wake-config:1`:
     `command` the absolute path of the running `agent-bus` binary, `args` `["attach",
     "--conversation", <ref>]`, `env` `{}`. On first write `<ref>` is freshly minted: a random UUID
     version 4 in lowercase (122 random bits), which never contains the reserved `example` infix.
     When `F` already exists and validates, its `<ref>` is reused and never replaced; the result is
     `unchanged` when `client.json`, the bearer store and `F` all already hold the requested content,
     else `ok`. When `F` exists and does not validate, the command refuses `state_conflict` and leaves
     it as it is. `data` adds `wake_config_file` and `conversation_ref`.
   - Two destinations under one bearer store get distinct references. The server mints no
     conversation reference for an interactive join (F4); the reference reaches the server only
     through attach's join, and OI-32 exclusivity is keyed by (agent, conversation) (WP06's text).
3. Vector `cl-install-conversation` (setup `root`, actor `operator`, cites `["FR-017", "F4",
   "OI-32"]`):
   - `make_dir` `template:{root}.conv`, mode `0700`.
   - `fake_provider` `{"version": "<FLOOR>"}`; `install configure` per-conversation form with
     `--wake-config` `template:{root}.conv/a.json`: expect `ok`, `bind` `/data/conversation_ref` to
     `conv.a`.
   - Same command again: expect `unchanged`, `vars` `/data/conversation_ref` = `conv.a` (reused).
   - Same account options with `--wake-config` `template:{root}.conv/b.json` (same bearer store):
     expect `ok`, `differs` `/data/conversation_ref` = `conv.a`.
   - `fake_provider` `{"actor": "operator", "channel": "consent_pending", "wake_config":
     <subst template:{root}.conv/a.json>, "into": "prov.a"}` (reads the file, never starts attach),
     then `fake_provider_assert` `{"wake_config_args": ["attach", "--conversation",
     "00000000-0000-4000-8000-000000000012"]}` with `subst` `/harness/args/wake_config_args/2` =
     `conv.a`. This asserts the reference inside the written file, and the file's validity.
   - Placeholders: argv paths `/example/path`; `conversation_ref` placeholders
     `00000000-0000-4000-8000-000000000012`. Every `ignore` names `/data/config_file` and
     `/data/wake_config_file`.
4. Leave `cl-install` as it is (account-only `unchanged`, unsafe config directory, usage): it stays
   valid under the new schema.

**Files.** `vectors/cli-local.json`; text for `fragments/WP04-surfaces.md` (paragraph and CLI row).

**Validation.** `validate --files vectors/cli-local.json` exits 0. Each new step's expected body
validates against the updated `cli.install.configure.response`.

### Subtask T021: Provisioning tuple refused before any write (R-08, R-25, R-33)

**Purpose.** An operator bearer must never be stored under another bus's provisioning tuple, where
a later request could offer it to the wrong receiver.

**Steps.**
1. Contract text (T023), appended to the `install configure` paragraph:
   - The **provisioning tuple** is the bearer store's `origin`, `hat` and `trust_root_sha256`.
   - With `--operator-bearer-file`, when a bearer store exists and holds any credential (operator,
     base, session or pending), and the requested origin, hat or the SHA-256 of the given trust-root
     file differs from the stored tuple, the command refuses `state_conflict` (`data` null) before any
     write: `client.json`, the bearer store and any `--wake-config` destination stay as they were.
     Re-provisioning is the operator's (a fresh configuration directory, or removing the old store).
   - A store with no credential is re-recorded under the new tuple. Without
     `--operator-bearer-file`, a tuple change writes `client.json` only, and a stored bearer is then
     refused at use time by the Connection rule (`insecure_endpoint`; WP05's text, unchanged).
   - Order of checks, all before any write: usage; locations (`unsafe_location`); provider floor
     (per-conversation form only); provisioning tuple; destination validity; then the writes.
2. Vector `cl-install-tuple` (setup `root`, actor `operator`, cites `["R-08", "R-25", "R-33",
   "XV-05"]`). The root fixture provisioned the operator's store under origin
   `https://bus.example.test:8443`, hat `example-hat` and the bus root's trust root.
   - `install configure` with `--hat example-other-hat` and `--operator-bearer-file` (subst from
     `operator_bearer_file`), other options as in the root fixture: expect exit 2, `state_conflict`,
     `data` null, the catalogue message and next step (`command` null).
   - Same with `--origin https://other.example.test:8443` and `--hat example-hat`: the same refusal.
   - The root fixture's exact step-5 argv again (same options, same operator bearer file): expect
     `unchanged`. This proves neither refusal wrote `client.json` or the bearer store; on the old text
     the first step would have written the new hat (`ok`), so this vector fails on the old text.
   - A `note` on the last step saying so.
3. Confirm `cli-bearer-bound` (WP05's `cli.json`, read only) is unaffected: it passes no
   `--operator-bearer-file`.

**Files.** `vectors/cli-local.json`; text for `fragments/WP04-surfaces.md`.

**Validation.** `validate --files vectors/cli-local.json` exits 0.

### Subtask T022: Schemas (install.configure; controller and endpoint reviewed)

**Purpose.** The response schema admits exactly the new outcomes, and the root fixture stays valid.

**Steps.**
1. `cli/install.configure.response.schema.json`:
   - `code` enum: add `prerequisite_missing` and `state_conflict`. Result: `ok`, `unchanged`,
     `unsafe_location`, `prerequisite_missing`, `state_conflict`, `usage_invalid`, `internal_error`.
   - ok `data`: add optional `wake_config_file` (`$ref` `urn:agent-bus:contract:common:1#/$defs/abs_path`)
     and `conversation_ref` (`$ref` `urn:agent-bus:contract:common:1#/$defs/conversation_ref`), with
     `"dependentRequired": {"wake_config_file": ["conversation_ref"], "conversation_ref":
     ["wake_config_file"]}`. Keep the four required members and `additionalProperties: false`.
   - Add a `description` on each new member: "The per-conversation wake configuration written or
     kept (FR-017)" and "The conversation reference minted locally on first write and reused after
     (F4)".
   - Leave the else branch (`refusal_data`) alone; the envelope already constrains
     `prerequisite_missing` data.
2. `controller.configure.response`, `controller.run.response`, `local/endpoint`: no id requires a
   change. Review them against "Local operations" and the `cl-configure` and `cl-run` vectors; change
   nothing unless `validate --files` reports a finding. Do not ask for `client-config` changes; if one
   is unavoidable, raise `CR-WP04-n` against WP01's file (WP14 applies it).
3. Negative self-checks (not committed): an ok body with `conversation_ref` but no
   `wake_config_file` fails; the root fixture's account-only body passes.

**Files.** `schemas/cli/install.configure.response.schema.json` (and the other three only if needed).

**Validation.** `validate --files` on the four schema files and `vectors/fixtures/root.json`
(read only; it must still pass) exits 0.

### Subtask T023: Fragments (surfaces, contract-tests, freeze)

**Purpose.** Hand WP14 the exact text to splice, and the freeze rows.

**Fragment protocol (A14).** Files `docs/design/slice-1-contracts/fragments/WP04-<topic>.md`, only
your own. Header lines per entry: `Target: <file>`, `Section: "<exact heading>"` or `Row: <CLI
command>`, `Mode: replace | add-after "<heading>" | remove`, `Builds on: <earlier fragment>` (if any).
Body: the complete new text. Entries in one file are separated by a line containing only `---`.
New vectors' `contract-tests.md` index rows go in your contract-tests section fragment. Never write
under `kitty-specs/`. Scope-gate hygiene (SC-006): no inserted text names `seat.<op>`,
`wake.handover_*`, `agent-bus start` or `launch-child`, or links to `#seats` or `#terminal-backend`.

**Steps.**
1. `fragments/WP04-surfaces.md`, `Target: docs/design/slice-1-contracts/surfaces.md`:
   - Entry 1: `Section: "Local operations"`, `Mode: replace`. Body: the `controller configure` and
     `controller run` paragraphs as they are, then the rewritten `install configure` paragraph (the
     account-only and per-conversation forms, T020; the provisioning tuple and check order, T021),
     then the **Provider floor.** paragraph (T019).
   - Entry 2: `Row: agent-bus install configure`, `Mode: replace`. Body: the row with
     `[--wake-config F]` inserted after `[--connect HOST:PORT]`, every other option unchanged.
   - The `controller configure` and `controller run` rows are unchanged: no entry for them.
2. `fragments/WP04-contract-tests.md`, `Target: docs/design/slice-1-contracts/contract-tests.md`,
   `Section: "Local commands: controller configure and run, install configure"`, `Mode: replace`.
   Body: the file line, then the table with the three existing rows unchanged plus:
   - `cl-provider-floor` | below, at and above the provider floor | `prerequisite_missing`, `ok` |
     FR-007, OI-63, K-19
   - `cl-install-conversation` | per-conversation wake configuration: minted reference, reused on
     repeat, distinct per destination | `ok`, `unchanged` | FR-017, F4, OI-32
   - `cl-install-tuple` | an operator bearer under a different provisioning tuple is refused before
     any write | `state_conflict`, `unchanged` | R-08, R-25, R-33, XV-05
3. `fragments/WP04-freeze.md`: `## Rows` (`| Id | Status | Disposition | Location |` with the four
   rows from "Ids closed by this WP"), `## Known-red` (expected: none in WP04's files; list
   `contract-tests.md` index rows for the three new vectors as pending WP14's splice), `## Change
   requests` (none expected; add `- CR-WP04-k | target: <file/section> (owner WPmm) | change: <one
   paragraph> | reason: <id>` only for a real need).

**Files.** the three fragment files.

**Validation.** Each prints a line:
```text
S=docs/design/slice-1-contracts
grep -nF '## Local operations' $S/surfaces.md
grep -nF '| `agent-bus install configure` | `install.configure` |' $S/surfaces.md
grep -nF '## Local commands: controller configure and run, install configure' $S/contract-tests.md
```
Scope-string check, which must print nothing:
`grep -nE 'agent-bus start|launch-child|seat\.(configure|start|report|pause|status)|wake\.handover_|#seats|#terminal-backend' $S/fragments/WP04-*.md`

## Acceptance criteria

- [ ] `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --files vectors/cli-local.json,schemas/local/endpoint.schema.json,schemas/cli/controller.configure.response.schema.json,schemas/cli/controller.run.response.schema.json,schemas/cli/install.configure.response.schema.json,vectors/fixtures/root.json docs/design/slice-1-contracts`
      exits 0. (Whole-package checks are WP14 gates, A14.)
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (the operator may supply a private pattern
      list with `--patterns <file>`; never print or copy that file's contents).
- [ ] `cli-local.json` holds six vectors: the three existing ones plus `cl-provider-floor`,
      `cl-install-conversation` and `cl-install-tuple`.
- [ ] `cl-provider-floor` covers below, at and above `<FLOOR>`, and its refusal carries
      `data.program` `provider` and `data.minimum` `<FLOOR>`.
- [ ] `cl-install-conversation` asserts the reference in the written file (`fake_provider_assert`
      `wake_config_args`), its reuse (`unchanged` with `vars`) and a distinct reference for a second
      destination (`differs`).
- [ ] `cl-install-tuple` refuses before any write, proven by the `unchanged` rerun.
- [ ] Each fragment target `grep -nF` in T023 prints a line; the scope-string check prints nothing.
- [ ] `WP04-freeze.md` has exactly the rows R-08, R-25, R-33, OI-63, status `closed`, each with a
      location.
- [ ] `git diff --name-only feat/slice-1-contracts...HEAD` lists only owned files.
- [ ] No narrow-check fix (A15) is assigned to WP04.

## Definition of Done

- T019 to T023 done; completion evidence is `spec-kitty agent tasks mark-status <Txxx> --status done`
  for each.
- All acceptance criteria hold; the three fragment files exist and follow the protocol.
- Commits touch only owned files, name FR-007, FR-017 and R-08, and end with the attribution line your
  harness requires.

## Risks

- **Floor value.** It is a product fact with no evidence in this repository. Ask the lead; never
  invent it. If the lead later moves it, the paragraph and `cl-provider-floor` change together.
- **Parallel consumers.** WP03 (attach vectors) and WP06 (OI-32) run in parallel and may call the
  per-conversation form. The option name `--wake-config F` and the `data` members
  `wake_config_file` and `conversation_ref` are pinned here. If you must change either, raise a CR
  naming WP03 and WP06 so WP14 reconciles.
- **Reliance on WP01's harness.** The `consent_pending` + `wake_config` start that reads the file
  without starting attach, and `fake_provider` `version` applying to the `--version` check, are WP01's
  definitions. If WP01's merged README fragment says otherwise, follow it and adjust the vector; if no
  existing construct fits, raise a CR against README.md (owner WP14), and do not invent harness
  arguments.
- **`{root}.conv` destination.** It relies on `template:` substitution in harness args and argv (used
  elsewhere in the package) and on `make_dir`. It is outside the bus root on purpose, so
  `controller configure` never sees a non-empty root.
- **Launch-only options.** The row keeps `--terminal-program`, `--launch-account` and
  `--account-switch-program`, and `client-config` still requires their members (WP01 left them for
  WP14's freeze judgment). Removing them is not pre-decided; do not remove them. Note it in your
  report.
- **`state_conflict` versus `insecure_endpoint`.** The tuple refusal uses `state_conflict` because no
  connection is attempted and the operator must decide; `insecure_endpoint` stays the use-time code.
- **Phase 3 runs nothing.** All three new vectors use `fake_provider` or the server and are `pending`
  in phase 3; the failing-on-old-text argument is by the schema (the old enum lacks both new codes and
  the new `data` members) and by the vectors' expectations.

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14 for a wave-2 contract WP):
1. `go vet ./...` and `go test ./...` pass.
2. `contract-test validate --files` on WP04's own vector and schema files (and the read-only root
   fixture) reports no error. Whole-package validation, the index and coverage checks are WP14's.
3. The WP touched only its owned files and its own `fragments/WP04-*`.
4. R-08, R-25, R-33 and OI-63 each have a row in `WP04-freeze.md`, and each `closed` row names a
   vector that fails on the old text.
5. Hygiene passes on the changed files; the fragments contain no scope-gate string.

Also check: the floor value matches the lead's, in exactly one surfaces paragraph and the vector; the
account-only form mints nothing and checks no provider; the refusals happen before any write; the
root fixture's response still validates; the CLI row changes only by `[--wake-config F]`.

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
