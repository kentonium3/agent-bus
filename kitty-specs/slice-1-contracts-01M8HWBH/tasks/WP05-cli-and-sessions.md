---
work_package_id: WP05
title: CLI grammar, attempts and sessions
dependencies:
- WP01
- WP02
requirement_refs:
- FR-019
- FR-009
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 455307a7b2b6cfbbf8cf380e73017db0b2913c48
created_at: '2026-11-28T21:55:12.331288+00:00'
subtasks:
- T024
- T025
- T026
- T027
- T028
- T029
- T030
history:
- at: '2026-11-28T20:43:01Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: architect-alphonso
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- docs/design/slice-1-contracts/vectors/cli-recovery.json
execution_mode: code_change
model: ''
owned_files:
- docs/design/slice-1-contracts/vectors/cli.json
- docs/design/slice-1-contracts/vectors/session.json
- docs/design/slice-1-contracts/vectors/cli-recovery.json
- docs/design/slice-1-contracts/schemas/local/attempt.schema.json
- docs/design/slice-1-contracts/schemas/local/bearer-store.schema.json
- docs/design/slice-1-contracts/schemas/http/session.leave.request.schema.json
- docs/design/slice-1-contracts/schemas/http/session.leave.response.schema.json
- docs/design/slice-1-contracts/schemas/http/session.refresh.request.schema.json
- docs/design/slice-1-contracts/schemas/http/session.refresh.response.schema.json
- docs/design/slice-1-contracts/schemas/http/session.remove.response.schema.json
- docs/design/slice-1-contracts/schemas/http/session.status.request.schema.json
- docs/design/slice-1-contracts/schemas/http/session.status.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/cli.unresolved.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.leave.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.refresh.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.remove.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.status.response.schema.json
- docs/design/slice-1-contracts/fragments/WP05-*
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP05 - CLI grammar, attempts and sessions

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Close the CLI-recovery and session-removal ids (R-05, R-10, R-20, R-26, R-30, R-32, R-35, OI-20, OI-42,
OI-43) and retire OI-47, each with a vector or schema change that fails on the old text. Deliver the
contract text as fragments for the surfaces "CLI" (the paragraphs WP05 owns) and "Sessions" sections and
for two `contract-tests.md` sections, plus a new suite `vectors/cli-recovery.json`.

## Context

Mission `slice-1-contracts-01M8HWBH` freezes `docs/design/slice-1-contracts/`. WP05 is a **wave-2**
contract WP (lane group 1), in parallel with WP03, WP04, WP06 to WP10 and WP13. It runs after **WP01**
(shared schemas, harness format) and **WP02** (slice-4 move) have merged, and WP14 (freeze, splice,
gates) depends on it. WP11's runner (`cmd/contract-test validate --files`) has merged in wave 1.

### Rulings and amendments that apply (copied from plan.md; later items win)

- **F12.** OI-43 is accepted: `client.json` `response_timeout_seconds`. OI-47 is retired: help is text
  only, never JSON (FR-019). WP01 added the schema field; WP05 writes the text and the vector.
- **F6.** The runner executes HTTP and CLI steps and simple harness actions; fake provider, relay and
  fault actions report `pending` in phase 3. Your vectors must still validate.
- **F2 / A10 / R2-5 (WP06 owns them; your text must agree).** `launch_id` stays as a seam; a non-null
  value is refused `unsupported` by the server before proof and scope rules. "The CLI's proof-file
  precheck is skipped when no proof is given, so the server's `unsupported` reaches the caller."
  The launch-proof sentence sits in WP05's CLI section, so WP05 owns that edit directly (exit 2, code
  `unsupported`); WP06's prompt raised it as CR-WP06-1, which WP14 marks applied by the owner.
- **A3 (R-30 part, ownership changed by A14).** WP05 owns the `session.remove` rule; the non-dry-run
  removals in `session.json` and `cli.json` are WP05's to migrate.
- **A11 is withdrawn by R2-6.** No `--retry-key` option exists (it would put the key in argv).
- **R2-1 as changed by A14 (R-30).** WP01 made `session.remove.request` require
  `expected_effects_sha256` when `dry_run` is false (and still forbid it when `dry_run` is true). Each
  owner adds the digest to its own non-dry-run removals: `cli.json` and `session.json` (WP05),
  `messaging.json` (WP07), `work.json` (WP08), `store.json` (WP10). WP05 keeps the removal rule text.
- **R2-6 (R-32).** WP01 added a harness action `stderr_assert` (`step`: the `label` of an earlier CLI
  step; `not_contains_vars`). It checks that step's captured stderr after `read_attempt` has bound the
  retry key. "WP05 uses it on the original lost send, and checks the supplied root path separately on
  the unkeyed read." WP13 executes it.
- **A14 (wins over everything earlier).** One owner per file. `surfaces.md`, `contract-tests.md` and
  `README.md` are WP14's; you change them only through fragments under
  `docs/design/slice-1-contracts/fragments/WP05-*`. Freeze rows, known-red entries and change requests go
  in `fragments/WP05-freeze.md`. WP05's acceptance is per file (`validate --files`); coverage, index,
  cross-reference and scope checks of the whole package are WP14 gates.
- **A15 narrow-check fixes for WP05** (each is an acceptance criterion below): R2-1 (bind successful
  non-dry-run removals to their preview digest; digest required only when `dry_run` is false) and R2-6
  (label the lost send, check its stderr for `lostatt.retry_key` after `read_attempt`, check the root
  path separately on the unkeyed read).
- **Plan risk "WP03 and WP05 coupling".** Attach restart and rotation recovery span both. WP05 defines
  the recovery rule in Sessions and CLI attempts; WP03 references it without restating it. R-05's attach
  vector stays in `cli-recovery.json` (IC-03).
- **Scope-gate hygiene (SC-006).** Text your fragments insert, and your own vectors and schemas, must
  not name `seat.<op>`, `wake.handover_*`, `agent-bus start` or `launch-child`, and must not link to
  `#seats` or `#terminal-backend`. Your known residues (from the WP02 survey): the CLI "no CLI command"
  sentence (WP02 raised it as CR-WP02-4; you apply it) and any start or launched-child mention in the
  CLI paragraphs you own.

### What WP01 and WP02 pinned that you build on (name them in your work)

- **WP01 `vector.schema.json`:** optional vector-local CLI-step `label`
  (`^[a-z0-9][a-z0-9_.-]{0,63}$`); harness action `stderr_assert` with required `step` and
  `not_contains_vars` (`minItems: 1`); `internal/schemacheck` rejects duplicate labels and a
  `stderr_assert.step` that does not name exactly one unique earlier CLI step in the same vector (nested
  `background`/`schedule` steps included). `relay` mode `partial_write`: read `after_bytes` (integer,
  minimum 1, default 1) bytes of the matching request, forward none, close the client connection with no
  reply. `fake_provider` gains `version`, `actor`, `wake_config`, `into` (binds `<into>.conv`,
  `<into>.intent`, `<into>.digest`, `<into>.nonce`). Per-action `args` are strict
  (`additionalProperties: false`) for `fake_provider`, `fake_provider_assert`, `provider_handover`,
  `relay`, `write_cli_state` (`actor`, `conversation`, `include`, `programs`, `session_bearer`) and
  `stderr_assert`; `read_attempt` args stay a free object (`actor`, `into`, optional `expect_state`).
  `on_launch`, `fake_terminal*` and `write_cli_state.launch_account` are gone.
- **WP01 `session.remove.request`:** `if` `dry_run` const false `then` required
  `expected_effects_sha256`; the existing `not` still forbids the digest when `dry_run` is true.
- **WP01 `client-config`:** `response_timeout_seconds`, integer 1 to 3600, default 30, not required.
  The launch members `terminal_program`, `launch_account`, `account_switch_program` stay.
- **WP01 `message.send.request`:** `session` and `project` are required (R-02, WP07's rule).
- **WP01 catalogue:** `lease_not_held`, `operator_stopped`, `channel_not_ready` removed (37 codes).
- **WP02 fragment conventions:** several entries in one fragment file are separated by a line holding
  only `---`; partial removal or replacement inside a section uses `From: "<exact first line>"` and
  `Through: "<exact last line>"` anchor lines (anchors may contain scope-gate strings because WP14 deletes
  them; bodies may not). Change-request ids are `CR-WPnn-k`.
- **WP02 removals inside your section.** `WP02-surfaces-removals.md` removes, from `## CLI`, the span
  `From:` "**`agent-bus start`.** **The credential boundary** (WP17 ARCH-01, XV-02):" `Through:` the line
  ending "its own record says." (the whole start text to the end of the section), and the five seat and
  start table rows. Do not touch that span or those rows. **CR-WP02-4** (target: CLI paragraph listing
  operations with no CLI command, owner WP05): drop the two handover operations. You apply it (T030).
- **WP02 known-red:** `cli-start.json` (WP03), `store.json` (WP10), `join.json` (WP06) and the
  `contract-tests.md` index; none of your files.

### Repository facts (verified against the base tree)

- `vectors/cli.json`: suite `cli`, surface `cli`, setup `team_cli`, 30 vectors. `vectors/session.json`:
  suite `session`, surface `http`, setup `team`, 9 vectors. Neither names a moved schema or operation,
  nor `lease_not_held`, `operator_stopped`, `channel_not_ready`, and neither holds an HTTP `message.send`
  step (the `/v1/message/send` matches are relay `match` paths only), so R-02 needs nothing here.
- Non-dry-run `session.remove` HTTP steps (all labelled `op.session.remove.request:1`, none with a
  digest except one): `session.json` `ses-remove` steps 1 (`ok`, key `example-key-auto-0075`) and 2
  (`unchanged`, `example-key-auto-0076`); `ses-remove-forbidden` step 0 (worker, `forbidden`);
  `ses-remove-unknown` step 0 (lead, `s-example0000000000000000099`, `not_found`);
  `ses-remove-preview-bound` step 3 (already carries the digest, subst `preview.digest`, `approval_stale`);
  `cli.json` `cli-replay-not-ok` step 8 (lead removes `worker.session`, `ok`, `example-key-auto-0299`, no
  preceding dry run). `ses-remove` step 0 is the dry run; it lists `/data/effects_sha256` in `ignore`.
  `ses-remove-preview-bound` step 0 instead `bind`s `/data/effects_sha256` to `preview.digest`.
- `cli-lost-reply`: relay `drop_reply` on `POST /v1/message/send`, the send (exit 3, binds `/attempt`
  to `att`), `read_attempt` `{"actor": "worker", "into": "lostatt", "expect_state": "unknown"}`, the
  `--attempt` replay (`replayed: true`), a `message.delivery` check and `server_log_assert`
  `not_contains_vars: ["lostatt.retry_key"]`. Its CLI steps have no `label` and no stderr check.
- `cli-root-not-found`: `message read --root /example/path ...` with subst `/cli/argv/4`:
  `missing.root`; exit 2 `root_not_found`; `stderr_not_contains: []` (empty: the path is never checked).
- `cli-kill-after-send`: relay `hold_reply`, the send with `signal {"name": "SIGKILL", "on":
  "relay_reply"}` and `expect {"killed": true}`, then `read_attempt` with `expect_state: "sent"`, then
  `--attempt` ok.
- `schemas/local/attempt.schema.json` (`urn:agent-bus:contract:local.attempt:1`): members
  `schema_version`, `attempt`, `operation`, `state` (`recorded`, `sent`, `settled`, `unknown`,
  `pending_reconciliation`, `discarded`), `retry_key`, `scope` (origin, conversation_ref, project,
  session), `intent` (method const POST, path, body), `intent_sha256`, `dispatch` (launch-only:
  `launch_id`, `dispatching|dispatched`), `created_at`, `updated_at`; `additionalProperties: false`.
  It has no member for a channel nonce, an issuance output path or a registration-secret file.
- `schemas/local/bearer-store.schema.json`: `pending[]` items have `attempt`, `kind`
  (`registration|base|session`), `intent`, `conversation_ref`, `scope`, `bearer`, all required,
  `additionalProperties: false`; nothing marks a pending session secret as a rotation of a stored one.
- The session CLI response schemas share one CLI code list (it still contains `could_not_check`,
  `prerequisite_missing`, `busy`); `cli.cli.unresolved.response` allows only `usage_invalid`, `data` null.
- Harness variables available: `missing.root`, `worker.keyfile`, `worker.keyfile2`, `worker4.regfile`;
  any name ending in `bearer` or `proof` is a generated secret (32 random bytes, base64url, never printed).
- `project` fixture timing: session lease 6 s, retirement 12 s after `gone`, heartbeat 2 s.

## Owned files

Edit only these files. A change anywhere else goes as a change request in your `fragments/WP05-freeze.md`.

- `vectors/cli.json`, `vectors/session.json`, `vectors/cli-recovery.json` (new)
- `schemas/local/attempt.schema.json`, `schemas/local/bearer-store.schema.json`
- `schemas/http/session.{leave,refresh,status}.{request,response}.schema.json`,
  `schemas/http/session.remove.response.schema.json`
- `schemas/cli/session.{leave,refresh,remove,status}.response.schema.json`,
  `schemas/cli/cli.unresolved.response.schema.json`
- `fragments/WP05-*` (new: `WP05-surfaces-cli.md`, `WP05-surfaces-sessions.md`,
  `WP05-contract-tests.md`, `WP05-freeze.md`)

(All paths are under `docs/design/slice-1-contracts/`.) Read but never edit: `surfaces.md`,
`contract-tests.md`, `README.md` (WP14), `schemas/http/session.remove.request.schema.json`,
`schemas/vector.schema.json`, `schemas/common.schema.json`, `schemas/local/client-config.schema.json`,
`catalogue.json`, the fixtures (WP01), every other schema and vector file, `kitty-specs/**`.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| R-05 | closed | On `unauthenticated`, CLI rejoin and restarted attach first replay a pending rotation attempt; vectors in `cli-recovery.json` | surfaces.md "Sessions" and "CLI" (Which bearer); `cli-recovery.json` |
| R-10 | closed | The attempt keeps the local nonce through a lost acknowledgement, so `--attempt` finishes the confirmation; vector | surfaces.md "CLI" (Attempts); `local.attempt` schema; `cli-recovery.json` |
| R-20 | closed | Covered by R-10 | as R-10 |
| R-26 | closed | The attempt record keeps the issuance output path and the registration-secret file association; vectors for a lost issue reply and a lost register reply | surfaces.md "CLI" (Attempts); `local.attempt` schema; `cli-recovery.json` |
| R-30 | closed | `--confirm` carries the digest of the preview seen; the digest is required when `dry_run` is false, and successful removals are bound to their preview digest | surfaces.md "Sessions", "CLI" (Destructive commands); `session.json`, `cli.json` |
| R-32 | closed | The lost-write vector checks the labelled send's stderr for the retry key after `read_attempt`; the root vector checks the supplied path on the unkeyed read | `cli.json` `cli-lost-reply`, `cli-root-not-found` |
| R-35 | closed | Covered by R-05 | as R-05 |
| OI-20 | closed | After a crash at the relay reply, `recorded` and `sent` are both admissible and `--attempt` resolves either | surfaces.md "CLI" (Attempts); `cli.json` `cli-kill-after-send` |
| OI-42 | closed | Any request bytes written means `outcome_unknown` and the attempt is retained; vector with the relay partial-write mode | surfaces.md "CLI" (Attempts); `cli.json` `cli-partial-write` |
| OI-43 | closed | Client response deadline: `client.json` `response_timeout_seconds` (default 30) for non-wait calls, wait plus that deadline for long polls; vectors | surfaces.md "CLI" (Connection); `cli.json` `cli-response-deadline`, `cli-long-poll-deadline` |
| OI-47 | retired | Help is text only, never JSON (F12) | surfaces.md "CLI" (Grammar) |

FRs delivered: **FR-019** (the text and vector half; WP01 owns the field) and the **FR-009** rows above.
The R-30 schema rule (FR-009 evidence) is WP01's; your vectors are the bindings.

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by
  hand.
- Implementation command:
  `spec-kitty agent action implement WP05 --agent <name> --mission slice-1-contracts-01M8HWBH`

### Subtask T024: Rotation recovery on `unauthenticated` (R-05, R-35)

**Purpose.** A rejoin with continuity rotates the session bearer. If its reply is lost, the stored old
bearer is dead, and the current rule (CLI "Which bearer": remove the stale entry and re-join with the
base bearer) or attach's reconnect (exit 2 on `unauthenticated`) throws the committed rotation away.

**Rule to write (T030 carries it into the fragments).** "**Rotation recovery** (R-05). When a stored
session bearer for conversation C answers `unauthenticated` and the bearer store holds a pending
`session` entry for C whose `replaces_session` is that session (a rejoin whose reply was lost), the CLI
and a restarted `agent-bus attach` first replay that entry's attempt, exactly as `session join
--attempt` does (old bearer first, then once with the base bearer, whose replay returns the saved
`joined` result), and promote the pending secret on the verified result. Only when no such entry
exists, or its replay is refused, does the stale-entry rule apply (the CLI removes the entry and
re-joins with the base bearer; attach exits 2). The replay settles that attempt; the triggering command
then proceeds with the promoted bearer." This is the rule WP03's attach section references.

**Steps.**
1. Bearer store (T029): add `replaces_session` to `pending[]` items: `oneOf` null or `session_id`,
   required, description "The session whose bearer this pending secret replaces when the join returns
   joined with that session (a rejoin with continuity); null for a first join and for other kinds."
2. Create `vectors/cli-recovery.json`: `schema_version` 1, `suite` `cli-recovery`, `title` "CLI
   recovery: rotation, acknowledgement and issuance attempts", `surface` `cli`, `setup` `team_cli`.
3. Vector `rec-rejoin-rotation-lost` (cites `R-05`, `R-35`, `rule-b`): `heartbeat_stop` worker; `wait`
   8 (lease 6 s, so `gone`, still inside the 12 s retirement window); relay `drop_reply` on
   `POST /v1/session/join`, times 1; `session join --conversation example-conv-worker --project
   example-project --role worker --json` -> exit 3 `outcome_unknown`, bind `/attempt`; relay
   `relay_reset_count`; the same `session join` command again (not `--attempt`) -> exit 0, `ok`,
   `replayed: true`, the same session id as `worker.session` (continuity; `vars`), proving the pending
   rotation was replayed rather than a fresh base-bearer join; `message read --conversation
   example-conv-worker --json` -> exit 0 (the promoted bearer works). Copy the join envelope shapes from
   `cli-lost-begin` (its rejoin step) and `cli-join-lost-first-reply`.
4. Vector `rec-attach-rotation-lost` (cites `R-05`, `R-35`; attach half, pending at run time under
   F6): the wake channel started by WP01's `fake_provider` with `wake_config` for the worker's
   conversation; `attach_restart` with `down_seconds` long enough for the lease to lapse; relay
   `drop_reply` on `POST /v1/session/join` so the restarted attach's rejoin reply is lost;
   `attach_restart` again; then an HTTP `session.status` (lead) showing the worker's session live with
   the same id, and `fake_provider_assert` `mcp_initialized: true`. The wake configuration comes from
   WP04's per-conversation `install configure` form and WP03's attach vectors: read
   `kitty-specs/slice-1-contracts-01M8HWBH/tasks/WP04-*.md` and `WP03-*.md` (read only) and use the
   argv and harness shape they pin. If they do not pin it, write the step with the form WP04's prompt
   names and record the vector in Known-red ("argv pending WP04/WP03 merge") with CR-WP05-3.
5. Use the existing envelope texts from the catalogue verbatim (`unauthenticated`: "The credential is
   not valid for this bus.").

**Files.** `vectors/cli-recovery.json`, `schemas/local/bearer-store.schema.json`.

**Validation.** `validate --files vectors/cli-recovery.json,schemas/local/bearer-store.schema.json`
reports no error; the CLI vector fails on the old text (old rule: the second join would be a base-bearer
join, not a replay with `replayed: true` and the same session).

### Subtask T025: Local-only inputs survive a lost reply (R-10, R-20, R-26)

**Purpose.** `--attempt A` takes no other option, so anything the first run needed that the request
body does not carry must live in the attempt record.

**Steps.**
1. Attempt schema (T029): add a required member `local`: an object, `additionalProperties: false`, all
   four members required and nullable:
   - `channel_nonce`: null or string `^[A-Za-z0-9_-]{16,128}$`; description "The --channel-nonce of
     governance acknowledge: local, never sent, never printed (R-10)";
   - `secret_out`: null or `abs_path` (`urn:agent-bus:contract:common:1#/$defs/abs_path`); "The
     identity issue --secret-out path the pending registration secret is promoted to (R-26)";
   - `registration_secret_file`: null or `abs_path`; "The identity register
     --registration-secret-file the request authenticated with (R-26)";
   - `registration_secret_sha256`: null or `sha256`; "SHA-256 of that file's content at the first
     send; a retry re-reads the file and refuses when it is missing or differs".
2. Text (T030, Attempts): the record also holds `local`. On `--attempt`: a `governance acknowledge`
   replay that ends `ok` writes the channel confirmation with the retained nonce, exactly as a first
   `ok` does (the wake channel section says where); an `identity issue` replay that ends `ok` promotes
   the pending registration secret to `secret_out`; an `identity register` replay authenticates with the
   recorded file, and a file that is missing or whose SHA-256 differs is `credential_missing` (exit 2),
   nothing sent, attempt kept. The nonce is never written to stderr.
3. Vector `rec-ack-nonce-lost` (cites `R-10`, `R-20`): set up a fresh pending intent as
   `cli-join-lost-first-reply` does (register `worker3` over HTTP, `write_cli_state` worker3 with
   `include: ["base"]`, `session join` ok binding the intent); relay `drop_reply` on
   `POST /v1/governance/acknowledge`; `governance acknowledge --conversation example-conv-worker3
   --intent <intent> --digest <digest> --channel-nonce <nonce> --json` with `label` `lost-ack`, the
   nonce substituted from the secret variable `worker3.channel_proof` -> exit 3 `outcome_unknown`;
   `read_attempt` into `ackatt`, `expect_state` `unknown` (the record validates with `local.channel_nonce`
   set); `governance acknowledge --attempt <att> --json` with `label` `ack-replay` -> exit 0 `ok`,
   `replayed: true`; `stderr_assert` for each label with `not_contains_vars: ["worker3.channel_proof",
   "ackatt.retry_key"]`.
4. Vector `rec-issue-lost` (cites `R-26`): relay `drop_reply` on `POST /v1/identity/issue`;
   operator `identity issue --max-registrations 1 --expires-in-seconds 600 --secret-out <path> --json`
   with the path substituted from `worker4.regfile` -> exit 3 `outcome_unknown`; `identity issue
   --attempt <att> --json` -> exit 0 `ok`, `replayed: true`; `write_cli_state` worker4 `include: []`;
   `identity register --registration-secret-file <worker4.regfile> --provider claude_code --model
   example-model --json` -> exit 0 `ok` (the promoted file holds the committed secret). Shapes: copy the
   `identity issue` CLI step from `cli-start.json` (read only) and the register step from
   `cli-register-wrong`.
5. Vector `rec-register-lost` (cites `R-26`): obtain a registration secret file as in step 4 (without
   the relay), then relay `drop_reply` on `POST /v1/identity/register`; `identity register ...` ->
   exit 3 `outcome_unknown`; `identity register --attempt <att> --json` -> exit 0 `ok`, `replayed: true`,
   the same agent id; then a command that uses the promoted base bearer (`session join --conversation
   example-conv-worker4 --project example-project --role worker --json` -> `ok`).

**Files.** `vectors/cli-recovery.json`, `schemas/local/attempt.schema.json`.

**Validation.** `validate --files vectors/cli-recovery.json,schemas/local/attempt.schema.json` reports
no error; check 8 (variables defined before use) passes for every `stderr_assert`.

### Subtask T026: Removals bound to their preview digest (R-30)

**Purpose.** A confirmed removal removes exactly what was previewed or nothing.

**Steps.**
1. `session.json` `ses-remove`: in step 0 (dry run) move `/data/effects_sha256` from `ignore` to `bind`
   as `remove.digest` (mirror `ses-remove-preview-bound` step 0). Steps 1 and 2: add
   `"expected_effects_sha256": "<64-hex placeholder>"` to the body and subst
   `/http/body/expected_effects_sha256`: `remove.digest`.
2. `ses-remove` step 2 (`unchanged`): state in the Sessions text that an already retired session is
   `unchanged` with `effects` `[]` **before** the digest comparison, so it reuses `remove.digest`.
3. `ses-remove-forbidden` and `ses-remove-unknown`: add a literal digest (64 x `a`, no subst; it is not
   a variable position). State in the text that the grant check and the target lookup come before the
   digest comparison, so these refusals are unchanged.
4. `cli.json` `cli-replay-not-ok`: insert before step 8 a lead dry run (`dry_run: true`,
   `idempotency_key: null`, `request_schema` `op.session.remove.request:1`, expect 200 `ok` with the
   preview, `bind` `/data/effects_sha256` to `replay.digest`); in step 8 add the digest with subst from
   `replay.digest`. Keep every later step unchanged.
5. `ses-remove-preview-bound` step 3 already binds; leave it.
6. Text (T030): Sessions: "may carry `expected_effects_sha256`" becomes "carries
   `expected_effects_sha256` (required when `dry_run` is false; never with a dry run:
   `request_invalid`, reason `not_allowed`)". CLI "Destructive commands": `--confirm` sends the
   digest of the preview it wrote to stderr, and `--attempt` resends the retained body with that digest.

**Files.** `vectors/session.json`, `vectors/cli.json`.

**Validation.** `validate --files vectors/session.json,vectors/cli.json` reports no error (WP01's
conditional requires the digest on every non-dry-run removal, so a missed step fails);
`grep -c expected_effects_sha256 docs/design/slice-1-contracts/vectors/session.json` is at least 5.

### Subtask T027: stderr exclusions, crash and partial-write attempts (R-32, OI-20, OI-42)

**Purpose.** R-32's checks cannot pass while leaking; the attempt states after a crash and after a
partial write are stated and tested.

**Steps.**
1. `cli-lost-reply` (R-32): add `"label": "lost-send"` to the first CLI step (the lost send) and
   `"label": "send-replay"` to the `--attempt` step. After the `read_attempt` step (which binds
   `lostatt.retry_key`) insert `{"harness": {"action": "stderr_assert", "args": {"step": "lost-send",
   "not_contains_vars": ["lostatt.retry_key"]}}, "note": "The lost send's stderr never holds its retry
   key (R-32)."}`; after the replay insert the same for `send-replay`. Keep `server_log_assert`. Add
   `R-32` to `cites`.
2. `cli-root-not-found` (R-32): add `"label": "root-read"` to the read, replace the empty
   `stderr_not_contains: []` by omitting it, and add after the step `stderr_assert` `{"step":
   "root-read", "not_contains_vars": ["missing.root"]}` with a note that the supplied path is checked
   separately on the unkeyed read (no retry key exists for a read). Add `R-32` to `cites`.
3. `cli-kill-after-send` (OI-20): drop `expect_state` from the `read_attempt` step and add a note "The
   kill can land before or after the sent republication: recorded and sent are both admissible
   (OI-20)." The `--attempt` step stays `ok` with `replayed: true`. Add `OI-20` to `cites`.
4. New `cli.json` vector `cli-partial-write` (OI-42): relay `{"mode": "partial_write", "match":
   {"method": "POST", "path": "/v1/message/send"}, "times": 1, "after_bytes": 1}`; the send as in
   `cli-lost-reply` -> exit 3 `outcome_unknown`, `attempt`, `data` null; `read_attempt` `expect_state`
   `unknown`; `--attempt` -> exit 0 `ok` with **no** `replayed` member (the server never received a
   complete request, so this is the first commit); a `message.delivery` read showing exactly one
   delivery. Cites `OI-42`, `rule-b`.
5. Text (T030, Attempts): "**Any byte written counts as sent** (OI-42): once any byte of the request
   has been written, only a complete envelope settles or removes the attempt; a partial write, a lost
   or timed-out reply, or an interruption is `outcome_unknown` (exit 3) with the attempt kept `unknown`."
   And for OI-20: "`sent` is republished after the last byte is written; a crash in between leaves
   `recorded`. A record found `recorded` or `sent` after a crash may have been delivered, and
   `--attempt` treats both alike: it resends the retained intent under the retained key." Update the
   outcome table: the "Sent, then the reply was lost..." row starts "Any byte written, then the reply
   was lost, cut short, timed out (Connection, client response deadline), ..."; the "Interrupted"
   row says "before any byte was written".

**Files.** `vectors/cli.json`.

**Validation.** `validate --files vectors/cli.json` reports no error; `go test
./internal/schemacheck/...` passes (WP01's label check over the real tree: labels unique, every
`stderr_assert.step` names one earlier labelled CLI step).

### Subtask T028: Client response deadline and text-only help (OI-43, OI-47)

**Purpose.** A hung server never hangs the CLI forever, and `--help` stays outside the envelope
contract.

**Steps.**
1. Text (T030, Connection): "**Client response deadline** (OI-43). A non-wait call waits at most
   `response_timeout_seconds` from `client.json` (default 30) for the complete reply; a long poll
   (`message read --wait S`) waits S plus that value. A deadline that passes is a lost reply: for a
   write `outcome_unknown` with the attempt kept; for a read `bus_unreachable` (3)." Add the read case
   to "Reads after a transport failure".
2. New `cli.json` vector `cli-response-deadline` (cites `OI-43`, `rule-b`): relay `hold_reply` on
   `POST /v1/message/send`, times 1; the send -> exit 3 `outcome_unknown`, `attempt`,
   `elapsed_min_seconds: 30` (the harness writes no `response_timeout_seconds`, so the default
   applies); `--attempt` -> exit 0 `ok`, `replayed: true` (the held request was committed).
3. New `cli.json` vector `cli-long-poll-deadline` (cites `OI-43`): relay `hold_reply` on
   `GET /v1/message/read`, times 1; `message read --conversation example-conv-worker --wait 2 --json`
   -> exit 3 `bus_unreachable`, `elapsed_min_seconds: 32`. Check whether the relay `match` takes a GET
   (it matches on `method` and `path`).
4. OI-47 (retired, no vector): Grammar text adds "`--help` writes human-readable text and exits 0; it
   is never an envelope or any JSON, with or without `--json` (OI-47 retired, F12)." In
   `cli/cli.unresolved.response.schema.json` add a `description`: "usage_invalid for an unresolved
   command path. Help output is text only and has no schema (FR-019)."

**Files.** `vectors/cli.json`, `schemas/cli/cli.unresolved.response.schema.json`.

**Validation.** `validate --files vectors/cli.json,schemas/cli/cli.unresolved.response.schema.json`
reports no error.

### Subtask T029: Owned schemas

**Purpose.** Land the schema halves of T024 to T028 and clean launch-only text from WP05 schemas.

**Steps.**
1. `local/attempt.schema.json`: add `local` (T025) and to `required`; add descriptions to `state`
   ("recorded until the last request byte is written, then sent; after a crash either may stand
   (OI-20)") and to `retry_key` ("Never printed (R-32)"). Keep `dispatch` optional and give it the
   description "Reserved for the deferred headless-launch package; a slice-1 CLI never writes it." Do
   not remove it (the slice-4 prose describes it; pruning is WP14's freeze judgment).
2. `local/bearer-store.schema.json`: `replaces_session` (T024).
3. `http/session.remove.response` and `cli/session.remove.response`: description on
   `effects_sha256`: "Present exactly on a dry run; a real removal must send it back as
   expected_effects_sha256 (R-30)". No structural change: `outcome_unknown` `data.effects` already
   validates through `refusal_data.effects`.
4. `http`/`cli` `session.refresh`, `session.leave`, `session.status`: check for launch-only or removed
   codes and for scope-gate strings; expected result: no change. Leave `could_not_check`,
   `prerequisite_missing` and `busy` in the CLI code lists (still catalogued; pruning is not
   pre-decided).
5. `cli/cli.unresolved.response`: description (T028).

**Files.** the 14 schemas in `owned_files`.

**Validation.** `go test ./internal/schemacheck/...` passes (every schema compiles); the `validate
--files` command in Acceptance criteria reports no error.

### Subtask T030: Fragments and freeze rows

**Purpose.** Hand WP14 the exact text for the sections WP05 owns, and the freeze rows.

**Fragment protocol (A14).** Files `docs/design/slice-1-contracts/fragments/WP05-<topic>.md`, only your
own. Each entry: `Target: <file>`, `Section: "<exact heading>"` or `Row: <CLI command>`, `Mode: replace |
add-after "<heading>" | remove`, `Builds on: <earlier fragment>` if any, then the complete new text.
A partial replacement uses `From: "<exact first line>"` and `Through: "<exact last line>"`. Entries are
separated by a line holding only `---`. New vectors' index rows go in your contract-tests fragment.
`WP05-freeze.md` holds `## Rows` (`| Id | Status | Disposition | Location |`), `## Known-red`,
`## Change requests` (`- CR-WP05-k | target: <file/section> (owner WPmm) | change: <one paragraph> |
reason: <id>`). Dispositions are one line, no links. Never write under `kitty-specs/`.

**Steps.**
1. `WP05-surfaces-cli.md`, `Target: docs/design/slice-1-contracts/surfaces.md`, `Section: "CLI"`. Do
   **not** replace the whole section (other WPs own table rows; WP02 removes the start span). One
   `Mode: replace` entry per paragraph you change, each with exact `From:`/`Through:` lines:
   - Grammar: From "**Grammar.** `agent-bus <command> [<subcommand>] [options] [--] [operands]`."
     Through "`--json`, `--root <path>`, `--help`." (add the OI-47 sentence).
   - No-CLI-command sentence (CR-WP02-4): From "`health.live`, `health.ready`, `observation.report`,
     `wake.handover_claim`" Through "and the service manager, and the others are the wake channel's own
     writes." New body: "`health.live`, `health.ready` and `observation.report` have no CLI command: the
     health reads serve probes and the service manager, and `observation.report` is the wake channel's
     own write."
   - Write controls: From "Every keyed command also takes the write controls `--retry-key-file F|-`,"
     Through "At most one option may read stdin: two `-` values are `usage_invalid`." (`--channel-nonce`
     stays local and is kept in the attempt record, R-10).
   - Which bearer: From "**Which bearer.** A command with `--conversation C` uses the session bearer"
     Through "second answer." (R-05: on `unauthenticated`, rotation recovery first; link
     `[Sessions](#sessions)`).
   - Prospective secrets: From "**Prospective secrets are durable before they are sent** (every command
     that" Through "`credential_missing` (exit 2), with nothing sent." Add `replaces_session`; R-26
     promotion to `secret_out`. **Launch-proof sentence (R2-5; satisfies CR-WP06-1).** Replace the
     sentences from "`session join --launch-id` also reads the launch proof" through "it is
     `credential_missing` and nothing is sent." with: "`session join --launch-id L` sends `launch_id`.
     The CLI's proof-file precheck is skipped when no proof is given: it attaches `launch_proof` only
     when the file that `AGENT_BUS_LAUNCH_PROOF_FILE` names exists, and a missing proof is never refused
     locally, so the server's `unsupported` refusal of a non-null `launch_id` ([Join
     flow](#join-flow)) reaches the caller unchanged (exit 2, code `unsupported`)." The paragraph must
     not mention a launched child, the terminal backend, `agent-bus start`, `launch-child` or any seat
     operation. Record under Change requests in `WP05-freeze.md`: "CR-WP06-1 applied by owner WP05".
   - Attempts: From "**Attempts** (every keyed command). Before sending, the CLI writes an attempt"
     Through "| Could not connect, before any byte was sent | `bus_unreachable` (exit 3) | removed |"
     (paragraph plus table: `local`, OI-20, OI-42).
   - Attempt replay: From "`<command> --attempt A` resends the retained intent with the retained key; it"
     Through "[{\"kind\": \"attempt\", \"target\": A, \"result\": \"applied\"}]}`; nothing is sent." (the
     `local` uses on replay, R-10, R-26; copy the Through line exactly as it is in the file).
   - Destructive commands: From "**Destructive commands.** `session remove` needs `--dry-run` or
     `--confirm`;" Through "exit 3, with `data.effects` in preview order." (R-30).
   - Reads after a transport failure: From "**Reads after a transport failure** keep their own code: a
     redirect is" Through "is `response_invalid` (3), a failed connection is `bus_unreachable` (3)."
     (deadline case).
   - Connection: From "**Connection.** The CLI dials `connect` (or the origin's host and port when"
     Through "(any case) and system proxy configuration never route a request." (OI-43 paragraph after
     it).
   Leave "Output", "Retry-key files", "Local files" and "`--root P`" unchanged. Your four rows
   (`session refresh`, `leave`, `status`, `remove`) are unchanged; write no `Row:` entry.
2. `WP05-surfaces-sessions.md`, `Section: "Sessions"`: `Mode: replace` with From "**`session.remove`**
   (operator, or a session with grant `remove` in the same" Through "An already retired session is
   `unchanged` with `effects` `[]`." The body is the new `session.remove` paragraph (digest carried and
   required when `dry_run` is false; check order: grant and lookup, then already-retired `unchanged`,
   then the digest comparison in the removal transaction) followed by the **Rotation recovery**
   paragraph (T024). Leave the state, `last_notified_at`, refresh, leave and status paragraphs alone
   (WP03 may change `last_notified_at` for OI-1).
3. `WP05-contract-tests.md`, `Target: docs/design/slice-1-contracts/contract-tests.md`:
   - `Section: "The command line: grammar, streams, attempts, transport and pass-through"`,
     `Mode: replace`: the whole section (file line, table) with every `cli.json` vector, updated rows for
     `cli-lost-reply` (R-32), `cli-root-not-found` (R-32), `cli-kill-after-send` (OI-20),
     `cli-replay-not-ok` (R-30), and new rows `cli-partial-write`, `cli-response-deadline`,
     `cli-long-poll-deadline`. "Codes asserted" lists every code the vector asserts.
   - `Section: "Session refresh, status and removal"`, `Mode: replace`: same table, rows for `ses-remove`
     and `ses-remove-forbidden`/`-unknown` note the digest.
   - `Mode: add-after "The command line: grammar, streams, attempts, transport and pass-through"`: a new
     section `## CLI recovery: rotation, acknowledgement and issuance attempts`, "File
     `vectors/cli-recovery.json`, surface `cli`, setup `team_cli`.", a `Vector`-headed table with the
     five `rec-*` rows.
4. `WP05-freeze.md`: `## Rows` with the 11 rows of "Ids closed by this WP"; `## Known-red` (see Risks;
   list any `rec-attach-rotation-lost` dependency and any cross-WP schema change you know of);
   `## Change requests`:
   - `CR-WP05-1 | target: surfaces.md "The wake channel: agent-bus attach" (owner WP03) | change: the
     reconnect step answers unauthenticated by the Sessions rotation-recovery rule before it exits 2;
     apply only if WP03's fragment does not already reference it | reason: R-05`
   - `CR-WP05-2 | target: README.md "Matching an expectation" (owner WP14, builds on WP01-readme) |
     change: elapsed_min_seconds also applies to CLI steps (the vector schema already admits it) |
     reason: OI-43`
   - `CR-WP05-3` only if step 4 of T024 needed it (target WP04/WP03 attach argv).
   - Record "CR-WP02-4 applied by owner WP05" and "CR-WP06-1 applied by owner WP05" as one-line notes
     under Change requests.

**Validation.** Every target exists (each command prints at least one line):
```text
S=docs/design/slice-1-contracts
grep -nF '## CLI' $S/surfaces.md
grep -nF '## Sessions' $S/surfaces.md
grep -nF '**Grammar.** `agent-bus <command> [<subcommand>] [options] [--] [operands]`.' $S/surfaces.md
grep -nF 'and the service manager, and the others are the wake channel' $S/surfaces.md
grep -nF 'Every keyed command also takes the write controls' $S/surfaces.md
grep -nF '**Which bearer.**' $S/surfaces.md
grep -nF '**Prospective secrets are durable before they are sent**' $S/surfaces.md
grep -nF '**Attempts** (every keyed command).' $S/surfaces.md
grep -nF '| Could not connect, before any byte was sent |' $S/surfaces.md
grep -nF '`<command> --attempt A` resends the retained intent' $S/surfaces.md
grep -nF '**Destructive commands.**' $S/surfaces.md
grep -nF '**Reads after a transport failure**' $S/surfaces.md
grep -nF '**Connection.** The CLI dials' $S/surfaces.md
grep -nF '**`session.remove`** (operator, or a session with grant' $S/surfaces.md
grep -nF 'An already retired session is `unchanged` with `effects` `[]`.' $S/surfaces.md
grep -nF '## The command line: grammar, streams, attempts, transport and pass-through' $S/contract-tests.md
grep -nF '## Session refresh, status and removal' $S/contract-tests.md
```
Then confirm each `From:`/`Through:` line in your fragments occurs exactly once in `surfaces.md`
(`grep -cF '<line>'` prints 1). Scope-string check:
`grep -nE 'agent-bus start|launch-child|seat\.(configure|start|report|pause|status)|wake\.handover_|#seats|#terminal-backend' $S/fragments/WP05-*.md $S/vectors/cli.json $S/vectors/session.json $S/vectors/cli-recovery.json`
may match only `From:`/`Through:` lines.

## Acceptance criteria

- [ ] `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./...` passes.
- [ ] `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes (schemas compile; WP01's label
      check accepts every label and `stderr_assert` in your files).
- [ ] `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (CI-equivalent; the operator may supply a
      private pattern list with `--patterns <file>`; never print or copy that file's contents).
- [ ] Per-file validation exits 0 (one line):
      `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --files vectors/cli.json,vectors/session.json,vectors/cli-recovery.json,schemas/local/attempt.schema.json,schemas/local/bearer-store.schema.json,schemas/http/session.leave.request.schema.json,schemas/http/session.leave.response.schema.json,schemas/http/session.refresh.request.schema.json,schemas/http/session.refresh.response.schema.json,schemas/http/session.remove.response.schema.json,schemas/http/session.status.request.schema.json,schemas/http/session.status.response.schema.json,schemas/cli/cli.unresolved.response.schema.json,schemas/cli/session.leave.response.schema.json,schemas/cli/session.refresh.response.schema.json,schemas/cli/session.remove.response.schema.json,schemas/cli/session.status.response.schema.json docs/design/slice-1-contracts`
      Whole-package coverage, index, cross-reference and scope checks are WP14 gates (A14), not yours.
- [ ] Every fragment target `grep -nF` in T030 prints a line; every `From:`/`Through:` anchor occurs
      exactly once; the scope-string check matches only anchor lines.
- [ ] `cli-recovery.json` exists with the five `rec-*` vectors; `cli.json` has the three new vectors.
- [ ] Each `closed` row in `WP05-freeze.md` names a vector or schema change that fails on the old text.
- [ ] `git diff --name-only feat/slice-1-contracts...HEAD` lists only owned files.
- [ ] **Narrow-check fix (R2-1, 2026-11-28):** every successful non-dry-run removal in `session.json`
      and `cli.json` (`ses-remove` steps 1 and 2, `cli-replay-not-ok`'s removal) carries
      `expected_effects_sha256` substituted from the digest bound by its preceding dry run; the digest is
      required only when `dry_run` is false (dry runs carry none), and the refusal removals carry a
      literal digest.
- [ ] **Narrow-check fix (R2-6, 2026-11-28):** label the original lost send (`cli-lost-reply`, label
      `lost-send`) and check its stderr for `lostatt.retry_key` with `stderr_assert` after
      `read_attempt`; check the supplied root path (`missing.root`) separately on the unkeyed read
      (`cli-root-not-found`, label `root-read`).

## Definition of Done

- T024 to T030 done, each recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- All acceptance criteria hold; the four fragment files exist and follow the protocol.
- Commits touch only owned files and end with the attribution line your harness requires.

## Risks

- **WP03/WP04 coupling for `rec-attach-rotation-lost`.** The attach argv and the per-conversation
  `install configure` form are decided in parallel lanes. Use their prompts; if the merged form
  differs, WP14 reconciles through CR-WP05-3 or your Known-red entry. The rule itself lives in your
  Sessions text; WP03 only references it (CR-WP05-1 is a safety net).
- **Decisions this prompt makes** (flag them in the freeze fragment for WP14's review): read
  timeouts are `bus_unreachable`; the long-poll margin is `response_timeout_seconds` itself (no new
  constant); an already retired session is `unchanged` before the digest check; grant and lookup
  refusals precede the digest; a changed registration-secret file on replay is `credential_missing`;
  `local` and `replaces_session` are required, nullable members (no record instance exists in the
  package, so nothing else breaks).
- **Slow vectors.** The harness cannot set `response_timeout_seconds` (WP01's strict
  `write_cli_state` args have no such member), so the OI-43 vectors take about 30 s and 32 s. A future
  `write_cli_state` member would be a WP01-file change; do not add one.
- **The nonce as a `proof` secret.** `worker3.channel_proof` uses the secret-name rule only to get a
  random base64url value that is never printed; it is not a launch proof. Say so in the step note.
- **Launch residue left in place.** "Local files" still says `install configure` writes
  `account_switch_program` and `launch_account` defaults (WP04 owns install configure; WP01 kept the
  client-config members), and the attempt schema keeps `dispatch`. Neither names a scope-gate string.
  Note both for WP14's freeze judgment.
- **Cross-WP schema drift.** `cli.json` asserts envelopes whose schemas other wave-2 WPs change
  (`cli.session.join.response` by WP06, `cli.message.*` by WP07, `cli.work.*` by WP08). Your lane
  validates against WP01+WP02 only; after the merge WP14's whole-package run is authoritative. List any
  change you know of in Known-red.
- **`elapsed_min_seconds` on CLI steps** is admitted by the schema but described for HTTP only in the
  README; CR-WP05-2 asks for the sentence.

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14 for a wave-2 contract WP):
1. `go vet ./...` and `go test ./...` pass.
2. `contract-test validate --files` on WP05's own vector and schema files reports no error (in place of
   the whole-package run; known-red files elsewhere are not this WP's).
3. The WP touched only its owned files and its own `fragments/WP05-*`.
4. Every id the WP owns (R-05, R-10, R-20, R-26, R-30, R-32, R-35, OI-20, OI-42, OI-43, OI-47) has a row
   in `WP05-freeze.md`, and each `closed` row that changes behaviour names a vector or schema change that
   fails on the old text.
5. Hygiene passes on the changed files.

Also check: no fragment replaces the whole CLI section or touches WP02's start span or another WP's
row; the `From:`/`Through:` anchors are exact; the rotation-recovery rule appears once (Sessions) and
the CLI paragraphs link to it; no inserted text names a slice-4 operation or command; the nonce,
retry keys and the root path appear in no expected stdout or stderr.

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
