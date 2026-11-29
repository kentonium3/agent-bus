---
work_package_id: WP03
title: Launch-free attach
dependencies:
- WP01
- WP02
requirement_refs:
- FR-003
- FR-002
- FR-007
- FR-009
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 455307a7b2b6cfbbf8cf380e73017db0b2913c48
created_at: '2026-11-28T21:55:12.323775+00:00'
subtasks:
- T014
- T015
- T016
- T017
- T018
history:
- at: '2026-11-28T20:43:01Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: architect-alphonso
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- docs/design/slice-1-contracts/vectors/cli-attach.json
execution_mode: code_change
model: ''
owned_files:
- docs/design/slice-1-contracts/vectors/cli-start.json
- docs/design/slice-1-contracts/vectors/cli-attach.json
- docs/design/slice-1-contracts/fragments/WP03-*
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Launch-free attach

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Specify `agent-bus attach` as slice 1's only wake path with no launch: started by the provider from
the per-conversation MCP configuration that `install configure` (or the operator) wrote, joining with
the conversation's own bearer, keeping the session alive, hinting pending mail, and reporting readiness
only after a nonce-verified channel confirmation. Replace `vectors/cli-start.json` with
`vectors/cli-attach.json` (5 rewritten + 4 new vectors) and write the surfaces, CLI-row,
contract-tests and freeze fragments.

## Context

Mission `slice-1-contracts-01M8HWBH` freezes `docs/design/slice-1-contracts/`. Owner decision K-01
moved headless launch (seats, handover, `start`, the launching helper, the terminal backend) to the
deferred `docs/design/slice-4-contracts/` (WP02, merged). WP03 is **wave 2** (lane group 1, in
parallel with WP04 to WP10 and WP13). It depends on WP01 and WP02, which have merged into your base;
WP14 (wave 3) splices your fragments and gates the whole package.

### What WP01 and WP02 pinned (merged; rely on them, never edit their files)

- **WP01 `local/wake-config.schema.json`:** `args` is exactly
  `["attach", "--conversation", <conversation_ref>]` (`items: false`, `minItems: 3`); `command` is an
  `abs_path`; `env` has `maxProperties: 0`. No `--launch-id`.
- **WP01 `common.schema.json`:** `$defs.expiry` caps `heartbeat_seconds` and
  `observation_interval_seconds` at 3600 (OI-39 schema half). WP01 removed `channel_not_ready`,
  `operator_stopped` and `lease_not_held` from `catalogue.json` and the envelope (A3): **your file may
  assert none of them.**
- **WP01 `message.send.request`:** `session` (a `session_id`) and `project` (a `slug`) are **required**
  (R-02, A14).
- **WP01 `vector.schema.json` harness changes:** `on_launch`, `fake_terminal`, `fake_terminal_assert`,
  `fake_terminal_release` are gone; `write_cli_state` has no `launch_account`, and `programs` is
  `fake` or `logged_out` only. Strict per-action args (`additionalProperties: false`):
  - `fake_provider`: `channel` (`consented` default, `declined`, `consent_pending`), `version`,
    `actor`, `wake_config` (absolute path of the wake configuration `install configure` wrote), `into`.
    With `wake_config` the harness starts the fake provider now, as `actor`, with
    `--mcp-config <wake_config>`; it starts the `agent-bus attach` process named there and binds
    `<into>.conv` and, from the first channel notification, `<into>.intent`, `<into>.digest`,
    `<into>.nonce`. Without `wake_config` it only sets the behaviour for the next start.
  - `fake_provider_assert`: `mcp_initialized`, `wake_config_args`, `notification_deliveries_include`,
    `notification_deliveries_exclude`.
  - `attach_restart` keeps free args (`actor`, `down_seconds`).
  - CLI steps may carry an optional vector-local `label`.
  Read WP01's merged `fragments/WP01-readme.md` "Harness actions" block for the exact return semantics
  of `fake_provider` (whether the step returns before or after the first notification). If it returns
  before, put a `wait` of 2 s before the first step that uses `<into>.nonce`.
- **WP01 Known-red** names `cli-start.json` (yours) for `on_launch`, `fake_terminal*`,
  `launch_account`, the five-element wake-config args, the removed codes and the R-02 sends.
- **WP02** copied the 16 launch vectors of `cli-start.json` into
  `slice-4-contracts/vectors/cli-start.json` and never edited your file. Its `WP02-freeze.md` lists
  `vectors/cli-start.json` (WP03) as known-red. Its `WP02-contract-tests-removals.md` deliberately
  leaves the section "agent-bus start, the terminal backend and the per-conversation wake channel" to
  you. Its `WP02-surfaces-removals.md` removes the `start` and `seat *` CLI rows and the start text in
  "CLI" (not your rows). WP02 may list a launch residue in your section as a CR-WP02-n; your own
  fragment is authoritative (WP14 marks it applied by you).
- **WP04 (parallel, prompt pinned; coordination note from the orchestrator):** `install configure`
  gains `[--wake-config F]` (F an absolute path). The per-conversation form checks the provider floor,
  writes F as a `local.wake-config` file with args `["attach", "--conversation", <ref>]`, mints `<ref>`
  as a lowercase UUIDv4 on first write and reuses it on a repeat (`unchanged`). The ok `data` of
  `cli.install.configure.response` gains `wake_config_file` and `conversation_ref` (both or neither).
  WP04's vectors use paths such as `template:{root}.conv/a.json`. **Use exactly these names.** WP04's
  schema change may not be in your base; validate against your base and record the dependency in
  Known-red (T018).
- **WP05 (parallel)** owns the recovery rule R-05: "On `unauthenticated`, CLI rejoin and restarted
  attach first replay a pending rotation attempt" (Sessions and CLI attempts; vector in
  `cli-recovery.json`). Reference it; do not restate it (plan Risks, IC-03).

### Rulings and amendments that apply (copied from plan.md; later items win)

- **FR-003.** The provider starts attach from a per-conversation MCP configuration written by the
  operator or by `install configure`, whose arguments validate against `local.wake-config` with no
  `--launch-id`. It joins, or rejoins with continuity, using the conversation's own bearer. It sends
  `session.refresh` every `heartbeat_seconds`, plus the readiness observation. It sends the wake hint
  for pending deliveries that are not held. It reports readiness only after the nonce comparison
  succeeds.
- **FR-002 (5 of 9).** Rewrite `start-wake-hint`, `start-attach-restart`,
  `start-attach-restart-expired`, `start-channel-unconfirmed`, `start-ack-out-of-band` to stand
  without the launch path.
- **FR-007 (readiness half), K-19, OI-63.** Readiness counts only after nonce confirmation (floor is
  WP04's, override WP08's).
- **FR-009 / F10.** Each closure that changes behaviour has a vector or schema change that fails on
  the old text.
- **F4 / FR-017.** `install configure` mints the conversation reference locally; the server mints none
  for interactive joins.
- **A3.** WP03 "may keep `channel_not_ready`" was superseded by A14: WP01 removed it. Do not assert it.
- **R2-1 / A14 R-02.** Every owner of a `message.send` request adds `session` and `project` to every
  send in its own files.
- **A14.** One owner per file. `surfaces.md`, `contract-tests.md`, `README.md` are WP14's: you change
  them only through fragments. `cli-start.json` (16 moved, 5 rewritten) is yours; you may rename it.
  Per-file acceptance is `validate --files`; index, coverage, cross-reference and scope checks are WP14
  gates.
- **A15 narrow-check fix (R2-1) for WP03:** inspect every retained `message.send` request in your
  file, unlabelled negatives included, and supply the expected session and project.
- **SC-006 scope-gate hygiene.** Text your fragments insert and your vector file must not name
  `seat.<op>`, `wake.handover_*`, `agent-bus start` or the launching helper's command name, and must
  not link to `#seats` or `#terminal-backend`.

### Design pinned by this prompt (the mechanism; you may refine wording)

The base section "The wake channel: agent-bus attach" (`surfaces.md` line 1276 to 1356) is
launch-bound: `--launch-id L`, a launch account, the launch proof, a confirmation file keyed by launch
id that is itself trusted as the confirmation (the R-21 / R-28 defect: written before any comparison
and reused by a replacement process, so a muted replacement reads as ready, R-04), a seat-hold lookup
before hinting, and `interval_seconds` equal to `heartbeat_seconds` (OI-39). The launch-free design:

1. **Start.** `agent-bus attach --conversation C`, started by the provider from the wake configuration.
   It runs as the OS account that owns the configuration and uses that account's bearer store and
   client configuration (K-16: the OS account is the slice-1 boundary). MCP handshake unchanged.
2. **Session, chosen by local state for C:**
   - **Reconnect:** a session entry for C: `session.refresh` (no presence). `ok`: live.
     `session_expired`: rejoin with continuity by the CLI `session join` rule (the gone session's own
     bearer). `unauthenticated`: first apply the recovery rule of Sessions/CLI attempts (R-05, WP05).
     A remaining `not_member` or `unauthenticated`: the session ended; exit 2, stderr says why.
   - **Resume a join:** no session entry but a pending join for C (sent, not yet minted): re-send it
     under its retained attempt (same retry key, so the server replays the stored intent), then
     deliver the instructions (step 3).
   - **First join:** neither: `session.join` with conversation C and the base bearer and no scope,
     storing the pending secret. The menu result is forwarded in one channel notification listing the
     choice commands verbatim (`params.meta` `{"intent": <id>}`). When the conversation runs a menu
     command, the CLI records that scoped join for C; attach notices it on its next local-state check
     (every `heartbeat_seconds`) and continues as **Resume a join**.
3. **Instructions and certification.** With an intent `awaiting_acknowledgement`, attach generates a
   **channel nonce** (32 random bytes, base64url, held only in memory) and sends one notification:
   the role's instructions verbatim plus "Acknowledge them by running: agent-bus governance acknowledge
   --conversation <C> --intent <id> --digest <digest> --channel-nonce <nonce>", `params.meta`
   `{"intent", "digest", "channel_nonce"}` (WP01's fake provider binds these). For a session that is
   already live (reconnect, rejoin, or one minted by an acknowledgement made outside the channel),
   attach instead sends a fresh nonce with "Confirm this wake channel by running: agent-bus attach
   --conversation <C> --channel-nonce <nonce>". Both commands write the nonce owner-only to
   `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce` as a **candidate** (the acknowledge form only after an
   `ok` acknowledgement; the attach form writes it and exits 0 with no output; `--channel-nonce` is
   never sent). **Attach compares the candidate with its in-memory nonce and deletes the file either
   way. Only on equality is the channel confirmed**, for this process only; nothing else persists it.
   A mismatch confirms nothing, reports nothing, and attach sends a new request with a fresh nonce.
   **A replacement process never inherits a confirmation:** every start needs a fresh verified one
   (R-21), so a replacement whose channel is muted is never ready (R-04).
4. **Heartbeat.** Once the session is live, `session.refresh` with no presence every
   `heartbeat_seconds` (keyed; the only heartbeat call with an Idempotency-Key), whether or not the
   channel is confirmed: the lease never depends on the channel. Readiness is separate and only after
   confirmation: the **first** `observation.report` of `wake_readiness` `ready` goes out immediately
   after the comparison succeeds (OI-22), then one every `observation_interval_seconds`, with
   `interval_seconds` equal to `observation_interval_seconds` (OI-39). Before confirmation it reports
   no readiness at all (never `not_ready`); a completed handshake is never a readiness claim.
5. **Wake.** Long-poll `message.read` (`wait_seconds` 30, `after` paging while `more`) as before. For
   deliveries still `pending` (not held by a claim) and not yet hinted by this process, send the hint
   notification (unchanged form) and report `observation.report` of `wake_notification` `notified`.
   No seat lookup and no hold check. The server sets `last_notified_at` to the `received_at` it stored
   for that observation (OI-1, OI-38). When only already-hinted deliveries are returned, the next read
   waits `heartbeat_seconds` first.
6. Exit 0 when stdin closes; 2 after a refused join or an ended session.

CLI row (yours): `| agent-bus attach | (none: the MCP stdio server, below) | --conversation C
[--channel-nonce N] |`. The CLI paragraph sentence "`--channel-nonce` is the one local option, never
sent; see the wake channel" (WP05's) stays true unchanged.

## Owned files

Edit only these files. A change anywhere else goes as a change request in your
`fragments/WP03-freeze.md`.

- `docs/design/slice-1-contracts/vectors/cli-start.json` (delete it in T014)
- `docs/design/slice-1-contracts/vectors/cli-attach.json` (create)
- `docs/design/slice-1-contracts/fragments/WP03-*` (create `WP03-surfaces.md`,
  `WP03-contract-tests.md`, `WP03-freeze.md`)

Read but never edit: `surfaces.md`, `contract-tests.md`, `README.md` (WP14); every schema
(`schemas/**`), `catalogue.json`, the fixtures (WP01, and their wave-2 owners); other suites
(`join.json`, `messaging.json`, `roster.json`, `observation.json` as shape templates); other WPs'
fragments; `docs/design/slice-4-contracts/**`; `kitty-specs/**`.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| R-04 | closed | Covered by R-21: a muted replacement attach is never ready; vector | surfaces.md "The wake channel: agent-bus attach"; vector `attach-muted-replacement` |
| R-21 | closed | Confirmation persisted only after the nonce comparison; reconnect needs a fresh verified confirmation; vector | surfaces.md "The wake channel: agent-bus attach"; vector `attach-wrong-nonce` |
| R-28 | closed | Same fix as R-21, plus a wrong-nonce negative vector | vector `attach-wrong-nonce` |
| OI-1 | closed | `last_notified_at` is the server `received_at` of the latest notification observation; asserted exactly | vector `attach-last-notified` |
| OI-22 | closed | Attach's first readiness report goes out right after nonce confirmation, then every interval | surfaces.md "The wake channel: agent-bus attach"; vector `attach-readiness-timing` |
| OI-38 | closed | As OI-1 | vector `attach-last-notified` |
| OI-39 | closed | `heartbeat_seconds` and `observation_interval_seconds` capped at 3600 (schema by WP01); attach uses each for its own purpose | `common.schema.json` `$defs.expiry`; vector `attach-readiness-timing` |

FRs delivered: FR-003 (whole), FR-002 (5 of 9 rewrites), FR-007 (readiness half), FR-009 (for these
seven ids).

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by
  hand.
- Implementation command:
  `spec-kitty agent action implement WP03 --agent <name> --mission slice-1-contracts-01M8HWBH`

### Subtask T014: Replace `cli-start.json` with `cli-attach.json`

**Purpose.** Nothing about `start` remains in slice 1; the 16 launch vectors live in slice 4 (WP02).

**Steps.**
1. Confirm the 16 are in `docs/design/slice-4-contracts/vectors/cli-start.json`: `start-happy`,
   `start-launch-boundary`, `start-launch-account-required`, `start-overlap`, `start-attempt`,
   `start-attempt-paused`, `start-paused`, `start-no-multiplexer`, `start-provider-logged-out`,
   `start-workspace-unusable`, `start-probe-denied`, `start-workspace-unset`, `start-unknown-seat`,
   `start-consent-pending`, `start-hint-held`, `start-attempt-competing`. If any is missing there, stop
   and raise it (do not copy it yourself; slice 4 is WP02's).
2. Create `vectors/cli-attach.json`: `schema_version` 1, `suite` `cli-attach`, `title`
   "The per-conversation wake channel: agent-bus attach", `surface` `cli`, `setup` `team_cli`,
   `vectors` (T015 and T016). Two-space indent, member order as the other suites, trailing newline.
3. `git rm docs/design/slice-1-contracts/vectors/cli-start.json`.
4. Renamed ids (record the mapping in the contract-tests fragment intro, T017):
   `start-wake-hint` -> `attach-wake-hint`, `start-attach-restart` -> `attach-restart`,
   `start-attach-restart-expired` -> `attach-restart-expired`, `start-channel-unconfirmed` ->
   `attach-channel-unconfirmed`, `start-ack-out-of-band` -> `attach-ack-out-of-band`.

**Files.** `vectors/cli-start.json` (deleted), `vectors/cli-attach.json` (new).

**Validation.** `git status --short` shows the deletion and the new file; `grep -c '"id"'` style
count of vector ids in `cli-attach.json` is 9; no id from the 16 appears in slice 1
(`grep -rn 'start-happy\|start-hint-held' docs/design/slice-1-contracts/vectors` prints nothing).

### Subtask T015: Rewrite the five attach vectors launch-free (FR-002, FR-003, R-02)

**Purpose.** Each keeps its meaning (wake hint; reconnect; rejoin after expiry; unconfirmed channel;
out-of-band acknowledgement) with no seat, handover, launch account, terminal or launch id.

**Common prefix** (every vector in the file; keep the base steps' placeholders, retry keys and the
`worker3` actor where they still apply; give new keys unused `example-key-auto-NNNN` values):
1. `POST /v1/identity/register` as `worker3` with `reg.bearer` (copied from the base vectors; binds
   `worker3.agent`, `worker3.base`).
2. `write_cli_state` `{"actor": "worker3", "conversation": null, "include": ["base"], "programs":
   "fake"}`. Delete the operator `write_cli_state` with `launch_account`, `fake_terminal` and
   `on_launch`.
3. CLI as `worker3`: `agent-bus install configure --origin https://bus.example.test:8443 --hat
   example-hat --machine example-machine-worker3 --trust-root-file <trust root> --connect <relay>
   --provider-program <provider> --wake-config <F> --json`, with `subst` from the `trust_root_file`
   variable (bound by `root`), `--connect` from `relay.connect`, `--provider-program` from
   `provider.program` (analyze F1, 2026-11-28: without it `install configure` assumes provider
   `claude` and the K-19 floor check returns `prerequisite_missing`; this is the WP04 per-conversation
   form), and `template:{root}.conv/worker3.json` for F. Expect exit 0, schema
   `urn:agent-bus:contract:cli.install.configure.response:1`, `ok`; `bind` `/data/conversation_ref` to
   `w3.conv`; `ignore` `/data/config_file` and `/data/wake_config_file`. Copy the remaining expected
   members from WP04's prompt / merged vectors when available; otherwise from the base `root` fixture
   step 4 plus the two new members.
4. CLI as `worker3`: `agent-bus session join --conversation <w3.conv> --project example-project --role
   worker --json` (worker needs no approval, so the intent is `awaiting_acknowledgement`). Copy the
   expected envelope shape from the `team` fixture's worker `session.join` step and the CLI join
   schema; `bind` `/data/intent/id` to `w3.intent` and the policy digest to `w3.digest` (or assert it
   with `vars` against `worker.digest`). The intent's `launch_id` is null.
5. `fake_provider` `{"actor": "worker3", "wake_config": <F>, "into": "w3"}` (plus `channel` where a
   vector needs it), `subst` `/harness/args/wake_config` = `template:{root}.conv/worker3.json`.
   Attach takes the **Resume a join** path and sends the instructions with the nonce.
6. `fake_provider_assert` `{"mcp_initialized": true, "wake_config_args": ["attach", "--conversation",
   "<placeholder>"]}` with `subst` `/harness/args/wake_config_args/2` = `w3.conv` (in
   `attach-wake-hint` at least).
7. Where the channel is consented: CLI as `worker3` `agent-bus governance acknowledge --conversation
   <w3.conv> --intent <w3.intent> --digest <w3.digest> --channel-nonce <w3.nonce> --json`; expect
   `ok`, `bind` `/data/session/id` to `worker3.session`; the expected session has `seat: null` and
   `last_notified_at: null`; the intent view has `launch_id: null`. Do not assert the
   `wake_not_observed` warning here unless the governance text (WP06) keeps it for this path; use
   `ignore` `/data/warnings` if unsure and say so in Risks.

Bind intent and digest from step 4, so only `<w3.nonce>` comes from `fake_provider` (see Risks, check
8). Use `w3.*` names only after their defining step.

**Per vector.**
- `attach-wake-hint` (cites `E5`, `attach`, `SEM-2`, `R2`): prefix; lead's `POST /v1/message/send`
  to `worker3.session` (body gains `"session"` and `"project": "example-project"`, `subst`
  `/http/body/session` = `lead.session`); `wait` 3; `fake_provider_assert`
  `notification_deliveries_include` the bound delivery (`subst` from `d.w`); `session.status` and
  `message.delivery` as in the base, with `seat` null and the `launch.c.conv` vars replaced by
  `w3.conv`. Delivery stays `pending`.
- `attach-restart` (cites `attach`, `ARCH-03`, `XV-12`): prefix; `attach_restart`
  `{"actor": "worker3", "down_seconds": 0}`; the send; `wait` 3; hint asserted; `session.status`
  shows the same `worker3.session`, `incarnation` 1 (no new session minted).
- `attach-restart-expired` (same cites): prefix; `attach_restart` with `down_seconds` 8 (beyond the
  6 s lease); the send to the rejoined session; hint asserted; `session.status` shows `incarnation` 2,
  state `idle`, same session id.
- `attach-channel-unconfirmed` (cites `TD-wake`, `channel`, `s2`): prefix with `fake_provider`
  `channel: "declined"`; no acknowledgement step (nothing arrives); `wait` 4; `fake_provider_assert`
  `mcp_initialized: true`; lead `GET /v1/project/roster` with query `role=worker` (as in
  `roster.json`): no `worker3` session among candidates, and `session.status` lists no session for
  `w3.conv`. Old text asserted `could_not_check` from the start command; the new assertion is that no
  session and no readiness exist.
- `attach-ack-out-of-band` (cites `channel`, `ARCH-04`, `XV-11`): prefix with `channel: "declined"`;
  step 7 **without** `--channel-nonce` (the choice command the CLI join printed) mints the session;
  `wait` 7 (longer than three observation intervals); roster for role `worker` lists `worker3.session`
  in `excluded` with reason `wake_unknown` (it never reported readiness).

**R-02 / R2-1.** Every `message.send` HTTP step in the file, whether or not it carries
`request_schema`, sends `session` and `project` set to the sender's session and project.

**Files.** `vectors/cli-attach.json`.

**Validation.** `validate --files vectors/cli-attach.json` (Acceptance) reports no error;
`grep -nE 'seat|launch|handover|fake_terminal|on_launch|agent-bus start' docs/design/slice-1-contracts/vectors/cli-attach.json`
prints only `"seat": null` members and `"launch_id": null` members.

### Subtask T016: Four new vectors (R-04, R-21, R-28, OI-1, OI-22, OI-38, OI-39)

**Purpose.** Each closure gets a vector that fails on the old text. Vectors that use
`fake_provider` report `pending: harness:fake_provider` in phase 3; they still must validate.

**Steps.**
1. `attach-wrong-nonce` (cites `channel`, `R-21`, `R-28`): prefix (consented); step 7 with
   `--channel-nonce` set to a fixed wrong literal (`example-channel-nonce-wrong000000000000000`,
   base64url, 43 characters); the acknowledgement itself is `ok` (the server never sees the nonce) and
   mints `worker3.session`; `wait` 7; roster: `worker3.session` excluded with `wake_unknown`;
   `server_stop`, then a `store` step on bucket `status`, family `observations`, `where` source
   `worker3.session` and subject `wake_readiness`, `count` 0 (nothing persisted). Fails on the old text,
   where the written file was the confirmation.
2. `attach-muted-replacement` (cites `channel`, `R-04`, `R-21`): prefix (consented) with the correct
   nonce; `wait` 1; roster shows `worker3.session` eligible (fresh `ready`); then `fake_provider`
   `{"channel": "declined"}` (no `wake_config`: behaviour for the next start) and `attach_restart`
   `{"actor": "worker3", "down_seconds": 0}`; `wait` 7 (beyond three observation intervals of 2 s);
   roster: excluded with `wake_stale` (the old observation aged out; the replacement never reported).
   `session.status` shows the session still `idle` (refresh continued). Fails on the old text, where the
   replacement read the old confirmation file and reported `ready`.
3. `attach-readiness-timing` (cites `attach`, `OI-22`, `OI-39`): before the prefix's join, publish
   policy revision 2 with `observation_interval_seconds` 4 and `heartbeat_seconds` 2 (copy the
   `project` fixture's `governance/plan` and `governance/publish` steps; bind the new digests, publish
   with `expected_revision` 1; every other value unchanged). Then the prefix with the correct nonce;
   `wait` 1 (shorter than both intervals); roster: `worker3.session` eligible (the first report went
   out right after confirmation); `wait` 7; `session.status` state `idle` (refresh kept the 6 s lease);
   `server_stop`; `store` on `status/observations` for `worker3.session` / `wake_readiness`: one record,
   `interval_seconds` 4. Fails on the old text (readiness only at the first heartbeat tick, with
   `interval_seconds` equal to `heartbeat_seconds`).
4. `attach-last-notified` (cites `attach`, `OI-1`, `OI-38`): prefix (consented, correct nonce); the
   lead's send (with `session` and `project`); `wait` 3; hint asserted; `server_stop`; `store` on
   `status/observations` for `worker3.session` / `wake_notification`, binding the record's
   `received_at` to `w3.notified_at` (`records[].bind`); `server_start`; `session.status` with
   `vars` `/data/sessions/0/last_notified_at` = `w3.notified_at` (exact, not ignored). Fails on the old
   text, which ignored the member.
5. Check every expected envelope against the schema it names at your base (WP07 owns
   `message.delivery`, WP08 roster, WP10 observation and store schemas; if one of them changes a shape
   in parallel, WP14 reconciles and you list the dependency in Known-red).

**Files.** `vectors/cli-attach.json`.

**Validation.** `validate --files vectors/cli-attach.json` reports no error; each of the four
"fails on the old text" claims is stated in the vector's `note`.

### Subtask T017: Fragments: surfaces section, CLI row, contract-tests section

**Purpose.** WP14 splices them into the WP14-owned files.

**Fragment protocol (A14).** Files `docs/design/slice-1-contracts/fragments/WP03-<topic>.md`, only
your own. Each entry has header lines `Target: <file>`, `Section: "<exact heading>"` or
`Row: <CLI command>`, `Mode: replace | add-after "<heading>" | remove`, and `Builds on: <earlier
fragment>` if any; the body is the complete new text. Partial removal or replacement inside a section
uses `From: "<exact first line>"` and `Through: "<exact last line>"`. Several entries in one file are
separated by a line containing only `---`. New vectors' index rows go in your contract-tests fragment.
Never write under `kitty-specs/`.

**Steps.**
1. `fragments/WP03-surfaces.md`, `Target: docs/design/slice-1-contracts/surfaces.md`:
   - `Section: "The wake channel: agent-bus attach"`, `Mode: replace`: steps 1 to 6 of the pinned
     design, written in the base section's style (keep the MCP handshake text and both notification
     JSON forms verbatim where unchanged). Reference R-05 as "the recovery rule in
     [Sessions](#sessions) and CLI attempts" without restating it. Name the expiry members as
     `heartbeat_seconds` and `observation_interval_seconds`. No launch id, launch account, launch proof,
     seat, hold, handover or terminal text.
   - `---`, then `Row: agent-bus attach`, `Mode: replace`: the row from "Design pinned" above.
2. `fragments/WP03-contract-tests.md`, `Target: docs/design/slice-1-contracts/contract-tests.md`,
   `Section: "agent-bus start, the terminal backend and the per-conversation wake channel"`,
   `Mode: replace`, body headed `## The per-conversation wake channel: agent-bus attach`:
   "File `vectors/cli-attach.json`, surface `cli`, setup `team_cli`."; one sentence giving the five
   renamed ids (old to new, FR-002); then a `| Vector | What the test asserts | Codes asserted | Cites |`
   table with exactly the 9 ids, one row each, codes as asserted (`ok` for most). Builds on: none (WP02
   leaves this section to you).
3. Do not write README text. If the harness wording you rely on is missing from WP01's merged README
   fragment, raise a change request (T018).

**Files.** `fragments/WP03-surfaces.md`, `fragments/WP03-contract-tests.md`.

**Validation.** Each prints a line:
```text
S=docs/design/slice-1-contracts
grep -nF '## The wake channel: agent-bus attach' $S/surfaces.md
grep -nF '| `agent-bus attach` |' $S/surfaces.md
grep -nF '## agent-bus start, the terminal backend and the per-conversation wake channel' $S/contract-tests.md
```
Scope-string check of inserted text (must print nothing except `Section:` / `Row:` header lines):
`grep -nE 'agent-bus start|launch-child|seat\.(configure|start|report|pause|status)|wake\.handover_|#seats|#terminal-backend' $S/fragments/WP03-*.md`

### Subtask T018: `fragments/WP03-freeze.md`

**Steps.** Write:
- `## Rows`: the table `| Id | Status | Disposition | Location |` with the seven rows of "Ids closed by
  this WP" (one-line dispositions, no links).
- `## Known-red`: the cross-WP dependencies still open at your merge, each with its owner, for example:
  `vectors/cli-attach.json` uses `install configure --wake-config` and the response members
  `wake_config_file` / `conversation_ref` (WP04), if WP04's schema is not in your base; the
  `contract-tests.md` index still lists the 21 `start-*` rows until WP14 splices WP02's and WP03's
  fragments; any check-8 finding from Risks.
- `## Change requests` (format `- CR-WP03-k | target: <file/section> (owner WPmm) | change: <one
  paragraph> | reason: <id>`), at least:
  - `CR-WP03-1 | target: surfaces.md "CLI" Commands table, governance acknowledge row (owner WP06) |
    change: none needed if the row keeps [--channel-nonce N]; confirm the row is unchanged | reason:
    FR-003` (drop this CR if WP06's prompt already keeps it).
  - `CR-WP03-2 | target: README.md "Harness actions" fake_provider and attach_restart (owner WP14, text
    by WP01) | change: state that a fake_provider channel setting given without wake_config also
    applies when attach_restart restarts the attach process, and that the fake provider accepts the
    live-session confirmation notification as well as the instructions | reason: R-04`.
  - `CR-WP03-3` (pre-applied: the WP11 prompt was amended on 2026-11-28 so check 8 counts
    `fake_provider` `into`; raise it only if the merged validator still reports the nonce): validate check 8 (owner WP11) must count `fake_provider` `into` as
    defining `<into>.conv`, `<into>.intent`, `<into>.digest` and `<into>.nonce` (see Risks).
- Remove from the lists anything that turned out not to apply.

**Validation.** The file has the three headings; every row id is one of the seven; hygiene passes.

## Acceptance criteria

- `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
- `GOTOOLCHAIN=go1.27.4 go test ./...` passes.
- `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes.
- `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --files vectors/cli-attach.json docs/design/slice-1-contracts`
  exits 0. Whole-package checks (coverage, index, cross-references, scope gates) are WP14 gates and
  are NOT this WP's acceptance (A14). The only tolerated exception is a check-8 finding on
  `<into>.nonce` from `fake_provider` (Risks), listed in Known-red with CR-WP03-3.
- `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (the operator may supply a private pattern list
  with `--patterns <file>`; never print or copy that file's contents).
- `vectors/cli-start.json` no longer exists; `vectors/cli-attach.json` holds exactly 9 vectors: the
  five renamed rewrites and `attach-wrong-nonce`, `attach-muted-replacement`,
  `attach-readiness-timing`, `attach-last-notified`.
- No vector in the file names a seat or handover schema or route, `agent-bus start`, `on_launch`,
  `fake_terminal*`, `launch_account`, `--launch-id`, `channel_not_ready`, `operator_stopped` or
  `lease_not_held`.
- The fragment target greps in T017 each print a line; the scope-string check matches no inserted text.
- `git diff --name-only` against the base lists only owned files.
- **Narrow-check fix (R2-1, 2026-11-28):** every retained `message.send` request in
  `vectors/cli-attach.json`, unlabelled negatives included, carries the expected `session` and
  `project`; `grep -n '/v1/message/send' docs/design/slice-1-contracts/vectors/cli-attach.json` and a
  look at each hit confirms both members.

## Definition of Done

- T014 to T018 done, each recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- All acceptance criteria hold; the three fragments exist and follow the protocol.
- Commits touch only owned files and end with the attribution line your harness requires.

## Risks

- **Check 8 versus `fake_provider` bindings (contradiction found while writing this prompt).** WP11's
  check 8 counts `into` only on `read_file`, `set_time`, `proxy_start`, `read_attempt` and `on_launch`;
  WP01's `fake_provider` `into` defines `<into>.conv`, `.intent`, `.digest`, `.nonce`. If the merged
  validator does not count it, `<w3.nonce>` is reported "used before it is defined". Bind everything
  else from CLI responses (as T015 does) so only the nonce is affected, and raise CR-WP03-3.
- **The design is WP03's call.** The live-session confirmation form (`agent-bus attach --conversation C
  --channel-nonce N`) is new CLI surface on your own row. It has no positive vector in phase 3, because
  the harness binds only the first notification; flag it for WP14's freeze review. Do not invent harness
  arguments outside WP01's schema.
- **Parallel owners.** WP04 (`install configure` per-conversation form), WP05 (R-05), WP06
  (`session.join` and `governance.acknowledge` text and schemas, including the `wake_not_observed`
  warning), WP07 (`message.delivery` shape), WP08 (roster), WP10 (observation and store schemas). Your
  vectors validate against your base; list any shape you depend on that is changing in Known-red.
- **"Not held."** FR-003's "pending deliveries that are not held" is read as deliveries still
  `pending` (not leased by a claim); the seat operator hold is slice 4's. If a reviewer reads it
  otherwise, record that in a CR rather than reintroducing seat text.
- **Timing.** Waits use the `project` fixture values (lease 6 s, heartbeat 2 s, observation interval 2
  s) with at least 1 s margin; `attach-readiness-timing` changes only the observation interval.
- **Store steps** need the server stopped, and they report `pending: store` in phase 3.

## Reviewer Guidance

Per-WP gate (plan.md, adapted by A14):
1. `go vet ./...` and `go test ./...` pass.
2. `contract-test validate --files vectors/cli-attach.json docs/design/slice-1-contracts` reports no
   error (save the check-8 exception named in Risks). Whole-package validation is WP14's.
3. The WP touched only its owned files and its own `fragments/WP03-*`.
4. Each of R-04, R-21, R-28, OI-1, OI-22, OI-38, OI-39 has a row in `WP03-freeze.md`, and each `closed`
   row names a vector or schema change that fails on the old text.
5. Hygiene passes on the changed files.

Also check: no slice-4 name or launch residue in the vector file or in fragment bodies; the confirmation
is never trusted from a file without the in-memory comparison; a replacement process never inherits a
confirmation; refresh is independent of confirmation while readiness is not; `interval_seconds` equals
`observation_interval_seconds`; R-05 is referenced, not restated; the `install configure` option and
response member names match WP04's.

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
