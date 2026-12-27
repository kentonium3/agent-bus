# Slice 4b seats and terminal launch

Slice 4b extends the live Slice 4a and Slice 1 contracts. Slice 4f.1 activates the handover contracts below under D75.

## Contents

- [Seats](#seats)
- [Hosted admission](#hosted-admission)
- [Managed hosted create and recovery](#managed-hosted-create-and-recovery)
- [Handover](#handover)
- [Terminal backend](#terminal-backend)
- [CLI: agent-bus start and launch-child](#cli-agent-bus-start-and-launch-child)
- [Launch binding and receipt settlement](#launch-binding-and-receipt-settlement)

## Seats

A seat has a `state` (`vacant`, `starting`, `ready`, `paused`, `uncertain`,
`retired`), an operator **hold** (a boolean separate from the state), a **hold
epoch** (starts at 0) and a `workspace`: the absolute path of the working
directory the operator approved for its launches (null until approved). A
reservation holds the launch id, the **conversation reference the server mints
for the launch** (a lowercase UUID, passed to the provider as the new
conversation's identity), the `launch_proof_sha256` the start carried (never
shown), mode, `reserved_at`, `join_deadline` and the last
reported `dispatch` (`outstanding` until reported) and `process` (`unknown`
until reported). `readiness` in the seat view is the bound session's latest
readiness observation, or null.

**`seat.configure`** (operator). Checks: project and role exist in the
published policy (`not_found`). The terminal and hosted configuration pairs are
`(terminal, claude_code)`, `(hosted, claude_code)` and `(hosted, codex)`.
Terminal/Codex returns `unsupported` with `data.supported` `["claude_code"]`
(kentonium3/agent-bus#118). The existing seat view and menu show the saved
pair. A new seat starts `vacant`. Supplying `workspace` approves it.
On creation, omitted `autostart` defaults to false and omitted `role_approval`,
`operator_profile` and `conversation_ref` default to null.

On an existing seat, `machine`, `backend` and `provider` are fixed. Only a
`vacant` seat may change `project`, `role`, `autostart`, `role_approval`,
`operator_profile` or an unbound `conversation_ref`, or fill a null
`workspace`. An approved workspace is fixed. In `starting`, `ready`, `paused`,
`uncertain` or `retired`, configuration changes return `state_conflict`.
An identical configuration returns `unchanged` in any state.

Omitting `workspace`, `autostart`, `role_approval`, `operator_profile` or
`conversation_ref` keeps its stored value, except that changing project or role
always clears the old approval. Approve the new scope in a subsequent configure.
Explicit `role_approval: true` records approval for a role requiring it and
`false` clears it. An explicit null clears the operator profile or unbound
conversation. Replacing or clearing a bound conversation returns `state_conflict`.
`remove: true` retires a vacant seat. Removal in any other state returns
`state_conflict`, and removal of an unknown seat returns `not_found`.

`seat.start` is a keyed operator write. An unknown or retired seat returns
`not_found`. `mode: resume` reuses the saved conversation and requires its
authenticated continuity through `session join --conversation C`. Away retains its slot. Rule retirement releases it. Only occupied capacity can be reclaimed. An unrelated new conversation gets the
existing wait choice at capacity. Missing or invalid continuity returns
`state_conflict` without opening a different conversation.

When the CLI has no usable launch preflight result, it sends the optional
header `Agent-Bus-Seat-Start-Check-Only: true`. This guard leaves the saved
key and request body intact, including on attempt recovery. The keyed write
can replay a receipt or evaluate the current seat and evidence. If it could
reserve, it returns `choice_required` with a fresh start command and a Wait
choice. The fresh start checks prerequisites under the launch account.

**The reserving key.** While the reservation it created is in progress (the
seat is `starting` or `uncertain` under that launch), replaying it is `busy`
with `data` `{"seat": <id>, "launch": <reservation view>, "own_reservation":
true}`, whatever the seat state. It never mints another launch. The key is committed when the seat
leaves `starting` and `uncertain`, so a successful start settles only after the
join under the launch id and fresh `ready` readiness are both verified; a committed key replays `ok`,
`replayed: true`, with the original `seat` and `launch` and `current` the
seat's view now, plus warning `seat_state_changed` when the current state
differs from the original's.

**A fresh key**, by the seat's state:

| State | Result |
|---|---|
| `vacant`, no hold, `workspace` null | `choice_required`, `data` `{"seat": <id>, "choices": [{1, "Operator approves a workspace for this seat: run the command with the approved absolute directory", "agent-bus seat configure --seat <id> --project <project> --role <role> --machine <machine> --backend <backend> --provider <provider> --workspace <workspace>", operator}, {2, "Wait", null, agent}]}`; every value is the seat's own except the placeholder `<workspace>`, which the operator fills |
| `vacant`, no hold, the role needs approval per conversation | `choice_required`, `data` `{"seat": <id>, "choices": [{1, "Join interactively; this role needs operator approval per conversation", "agent-bus session join --conversation <conversation> --project <project> --role <role>", agent}, {2, "Wait", null, agent}]}`. The command includes a newly minted UUIDv4 conversation reference and does not reserve the seat. |
| `vacant`, no hold, the role has no open slot | `choice_required`, choices `[{1, "Wait", null, agent}]` |
| `vacant`, no hold, otherwise | **Reserve:** a new launch id and conversation reference; `dispatch` `outstanding`, `process` `unknown`, `join_deadline` now plus the launch join deadline; state `starting`. `ok` with `data` `{"seat", "launch", "current": null}`. The key is **in progress**. |
| `vacant` or `paused` with the hold set | `operator_stopped`, `data` `{"seat": <id>}`, command `agent-bus seat pause --seat <id> --release` |
| `starting` | `busy`, `data` `{"seat": <id>, "launch": <reservation view>, "own_reservation": false}`: the launch belongs to another start |
| `uncertain` | `could_not_check` (503), `data` `{"seat": <id>}`, command `agent-bus seat status --seat <id>` |
| `ready` | Verified now: the bound session is live, its readiness is fresh and `ready`, no hold: `unchanged` with `data` `{"seat", "launch": <current reservation>, "current": null}`. Fresh and `not_ready`: `channel_not_ready`, `data` `{"seat": <id>}`. No fresh readiness, or the session not live: `could_not_check` as above. |

Unreadable readiness appears as `readiness: null` in the seat view and is
insufficient to verify an occupied start. A replay of `unchanged` includes
the current seat view alongside the historical result. A change in readiness
value or freshness can produce `seat_state_changed` even on the same launch.

The `busy` hint is the seconds until `join_deadline`.

**`seat.report`** (operator; unknown seat `not_found`). A `hold_epoch` other
than the current one, or a `launch_id` other than the current reservation's,
is `state_conflict`: the report is recorded as a seat-report observation
(`applied: false`) and nothing else changes. Otherwise the reported facts
replace the reservation's `dispatch` and `process`, the report is recorded
(`applied: true`), and:

- **release:** when **one report** says both `process` `absent` and
  `dispatch` `completed` or `abandoned` (the probe ran after the dispatch
  ended), and the seat is `starting` or `uncertain` or its bound session is
  not live, the seat becomes `vacant`: reservation, `bound_session` and
  readiness cleared; hold, hold epoch, workspace and `conversation_ref` kept.
  An absence reported earlier, or in a report without a dispatch end, never
  counts;
- **recover:** an `uncertain` seat whose report says `process` `alive`, with a
  live bound session and fresh `ready` readiness, becomes `ready` (or `paused`
  with the hold);
- otherwise the state is unchanged.

**Other seat transitions.** A `starting` seat with a live bound session and
fresh `ready` readiness becomes `ready` (or `paused` with the hold). A `ready`
or `paused` seat whose bound session becomes `gone`, `left` or `retired`
becomes `uncertain`, hold kept. `join_deadline` makes a `starting` seat
`uncertain`.

**`seat.pause`** (operator; unknown seat `not_found`). Every fresh command is a
new instruction: it sets (`release: false`) or clears (`release: true`) the
hold and **increments the hold epoch**, even when the hold already had that
value. A `ready` seat becomes `paused` when the hold is set; a `paused` seat
becomes `ready` when it is cleared; a seat in any other state (`starting`,
`uncertain`, `vacant`) keeps its state either way, so releasing the hold of an
`uncertain` seat leaves it `uncertain`, and its later recovery makes it
`ready`. A `starting` seat whose hold is set becomes `paused`, not `ready`,
when its join and readiness are verified. A new launch never inherits a hold:
a held `vacant` seat refuses `start` with `operator_stopped`.
Only a same-key replay returns the earlier result without a new epoch.

**`seat.status`** (operator, a session with grant `roster` in the seat's
project, or the seat's own bound session for its own seat, which the wake
channel uses to read the hold). A pure read. `scope`: origin, seat.

## Hosted admission

[Freeze decisions D69–D71](../slice-1-contracts/freeze.md#phase-5-contract-changes-slice-2)
and the [managed vectors](contract-tests.md#hosted-switch-and-admission)
pin the observable boundary.

Authenticate the operator, resolve keyed receipts and check seat eligibility
before fresh hosted admission. Outside the store writer, acquire the shared
suite fence and read the protected record. When enabled, check the configured
program and home metadata against the approved launch UID. Both supported
pairs reach the closed `HostedLaunchAllowed()` policy before any child
invocation, T3 call or reservation. The check-only header preserves the
existing non-reserving path.

Status reads the redacted feature projection. Disable acquires the exclusive
fence and reads one coherent, unfiltered membership menu snapshot covering
live hosted sessions, outstanding dispatches and unresolved reservations.
Hold the fence through publication or rollback.

Off returns `disabled` (HTTP 409, CLI exit 2) with null data and the fixed
catalogue literals. First use offers
`agent-bus controller configure --root ROOT --hosted-backend on --hosted-program <absolute-t3-program> --hosted-home <absolute-t3-home>`.
An existing record offers the shorter command through `--hosted-backend on`.
HTTP and CLI guidance use the ROOT placeholder, never a resolved path
(lead no-path ruling 2026-12-03). Unsafe fresh authenticated hosted admission returns
`unsafe_location` (HTTP 500, CLI exit 2) with only the existing symbolic
role. Malformed configure returns `record_corrupt` and malformed admission
returns `could_not_check`. A safe but policy-refused admission returns
`could_not_check` (HTTP 503) with scoped controller inspection. Teardown,
standing visibility changes and queue operations remain deferred.

`HostedLaunchAllowed()` stays false in shipped CLI and HTTP paths. Historical
keyed receipt replay retains its existing semantics.

## Managed hosted create and recovery

The D74 [launch-dispatch journal](schemas/local/launch-dispatch-journal.schema.json)
extends D63 version 1 with optional, closed `hosted_create`. Both D63 journal
forms, with and without terminal `target`, remain valid. Publish hosted caller
IDs durably and owner-only before sending launch. The hosted form omits terminal
`target` and keeps `dispatch_end` null. Before replay, compare the original
`environment_id`, `target_fingerprint` and `request_sha256` in order. The
fingerprint hashes only the normalized approved launch account and UID. The
request digest hashes the exact launch payload bytes, including the caller IDs,
provider instance and model. An exact replay uses the saved IDs and payload
under the original reservation fence. Store format 3 and journal version 1
carry forward.

The [pairing record](schemas/local/t3-pairing.schema.json) belongs to the
provisioned suite root. Publish it atomically and owner-only with the bound
environment, opaque bearer, exact read and operate grants and UTC expiry. The
bearer stays out of status, logs, journal, vector evidence and snapshots.
Completed restore requires a fresh pairing. A rejected unsafe or corrupt
pairing entry permits database and operator credential restore to continue.

The CLI bridge maps transport-owned errors to fixed symbols for the tagged
integration harness. The shipped catalogue and response enums carry forward.

| Case | Integration result |
|---|---|
| Absent, expired or refused pairing, auth or grant exchange refusal, or upgrade 401 | `re_pair_required` with “Re-pair with T3.” |
| Malformed successful exchange or config | `response_invalid` before launch |
| Upgrade 426 | `version_unsupported` with fixed protocol-2 guidance and no fallback |
| Discovery exhaustion, pre-create timeout, unhealthy or unavailable provider, or unknown provider auth | `could_not_check` |
| Missing driver or model, match only in disabled instances, or selected provider signed out | `not_found`, `disabled` or `unauthenticated`, respectively |
| Ambiguous eligible selection, or changed environment, fingerprint or ownership | `state_conflict` |
| Changed request digest, invalid saved file or unsafe saved file | `retry_key_reused`, `record_corrupt` or `unsafe_location`, respectively |
| Possibly written create without a trustworthy reply, wrong reply identity, or missing or mismatched exact projection | `outcome_unknown` with a fixed timeout reason when applicable. Keep the original fence. |
| Contended feature fence | `busy` with one-second retry guidance and zero launch calls |

## Handover

A delivery has a second facet, **handover** (`not_handed`, `handing`,
`handed`, `handover_uncertain`), and a stable **effect key**: the hex SHA-256
of the RFC 8785 form of `["handover", <delivery id>]`. Every external effect
made for the delivery (a provider handover, or work the assignee submits to a
destination) carries this key as its idempotency key. A handover never changes
consumption. `external_effect` is null, or `unknown` once a forced cancel
withdrew the delivery without knowing whether its effect happened.

Both keyed HTTP routes share the method, version, size, authentication and
lockout guards. Lockout returns HTTP 409 with `busy` and null data.

Program deliveries are excluded. `wake.handover_claim`, its replay and
`wake.handover_confirm` refuse a program delivery with `not_found` before
any other delivery check. Program deliveries stay `not_handed` with empty
evidence.

**`wake.handover_claim`.** Checks: the caller is the delivery's recipient
(else `not_found`); grant `wake` (else `forbidden` capability `wake`); the
caller's seat holds an operator hold: `operator_stopped` with `data.seat`;
consumption `acknowledged` or `withdrawn`, or handover `handed` or
`handover_uncertain`: `state_conflict`; handover `handing` with its lease
unexpired: `busy` with the lease's remaining seconds. Otherwise: `handing`,
`handover_epoch` + 1, lease deadline now plus the handover lease, holder the
caller. `data`: the delivery, the lease (`epoch`, `deadline`) and the
`effect_key`.

**`wake.handover_confirm`.** The caller confirms after provider acceptance
and must be the recipient (else `not_found`). Confirm requires a handover in
`handing`, the current lease holder and epoch, and server time strictly before
the lease deadline. A failed lease check, including server time at or after
the deadline, returns `lease_not_held`. On success, `handed`, lease cleared.

**`message.reconcile`.** Checks: grant `reconcile` (else `forbidden`,
capability `reconcile`); the delivery exists (else `not_found`); the caller is
the delivery's recipient or the lead of the delivery's own project (else
`forbidden`, `data` null). Accepted evidence is recorded on the delivery.

| Facet and outcome | Required state | Accepted evidence | Result |
|---|---|---|---|
| `handover`, `done` | `handover_uncertain` | `provider_received` with the delivery's `effect_key` | `handed` |
| `handover`, `safe_to_retry` | `handover_uncertain` | `provider_rejected` or `provider_idempotent`, each with the delivery's `effect_key` | `not_handed`; the next claim hands over under the same key |

Evidence without the effect key where one is required (bare
`provider_idempotent` or `destination_idempotent` is never enough), with
another key, or of the wrong kind is `state_conflict` and changes nothing. Process exit and a
missing history entry are never evidence.

The effect key and the `message.reconcile` consumption rules remain in slice 1’s [Messages section](../slice-1-contracts/surfaces.md#messages).

## Terminal backend

Linux and macOS dispatch through `launch-child` to the selected tmux binary on a
private socket in an owner-only directory. Use `-f /dev/null` and a sanitized
server environment. The detached session is named `ab-<launch-id>`. Pass the
workspace with `-c`, the provider command as arguments, and use
`<project> <role> @<machine> · <seat>` as the title in both launch modes.
Use the same socket with exact target `=ab-<launch-id>` for `has-session`,
`kill-session` and interactive `attach-session`. Probe maps successes to
`alive`, native-confirmed missing session or expected no-server diagnostics to
`absent`, and denied access, timeouts and ambiguous errors to `unknown`.
The version floor comes from native Linux and macOS evidence.

`install configure` accepts `--terminal-program`, `--launch-account` and
`--account-switch-program`. Defaults are tmux, the invoking user's account
(`null` in the client configuration) and sudo for an explicit different
account. A configured switch must run without prompts for check, dispatch,
probe and stop. Check terminal, probe access, provider login and workspace
under the selected launch identity before reservation. A missing prerequisite,
unusable workspace or required sign-in yields its typed refusal or choice.
Attach for consent and sign-in are interactive. The child gets its own
authority in both account modes. Deliver proof over private input into
owner-only launch material. Child config and argv carry no operator authority.

## CLI: agent-bus start and launch-child

| Command | Operation | Options |
|---|---|---|
| `agent-bus seat configure` | `seat.configure` | `--seat S --project P --role R --machine M --backend B --provider V [--workspace W] [--autostart] [--role-approval] [--conversation C] [--remove]` |
| `agent-bus start` | `seat.start` | `--seat S [--new / --resume] [--launch L --epoch E]`, existing project/role selection, or `--attempt A` |
| `agent-bus seat report` | `seat.report` | `--seat S --launch-id L --hold-epoch N [--dispatch D] [--process P]` |
| `agent-bus seat pause` | `seat.pause` | `--seat S [--release]` |
| `agent-bus seat status` | `seat.status` | `--seat S [--conversation C]` |
| `agent-bus seat list` | `seat.status` (menu) | `[--all]` |
| `agent-bus seat questions` | `seat.questions` | `--seat S [--conversation C]` |
| `agent-bus seat attach` | none (local) | `--seat S` |
| `agent-bus session stop` | `session.stop` | `--seat S [--launch L --epoch E]` |

`GET /v1/seat/status?menu=true&project=P&role=R` is a pure operator-only
lookup. For a valid pair return its eligible seats sorted by seat ID. Omitted or
invalid selectors return eligible seats sorted by project, role and seat ID,
with `fallback: true`. The response has consecutive 1-based `choices` with
`number` and `seat`. A valid pair with one seat can resolve directly. Multiple
matches, absent eligible matches, invalid selector or invalid choice show the
menu. Resolve an explicit valid number against the displayed choices before
issuing a start. Refresh or wait is available without reserving. The normal
scoped GET with `seat=S` retains its scope and session permissions. The
operator CLI may separately probe an unresolved launch, submit keyed evidence
and read back the result.

## Launch binding and receipt settlement

| Operation | Route | Bearer kind | Keyed | ok status |
|---|---|---|---|---|
| `seat.configure` | `POST /v1/seat/configure` | operator | yes | 200 |
| `seat.start` | `POST /v1/seat/start` | operator | yes | 200 |
| `seat.report` | `POST /v1/seat/report` | operator | yes | 200 |
| `seat.pause` | `POST /v1/seat/pause` | operator | yes | 200 |
| `seat.status` | `GET /v1/seat/status` | operator or scoped session | no | 200 |
| `seat.questions` | `GET /v1/seat/questions` | operator or the bound session | no | 200 |
| `session.stop` | `POST /v1/session/stop` | operator | yes | 200 |

- A fresh occupied start uses inline request `probe` with the observed
  launch ID, hold epoch, outcome and UTC observation time. A matching alive
  probe is fresh if its age on receipt is zero to five seconds inclusive.
  Test the lower and upper bounds with controlled clocks. Missing, mismatched,
  expired, future, absent or unknown proof gives `could_not_check`. A current
  live lease is required even if the cached seat is ready. An expired lease
  with a fresh probe and fresh readiness also gives `could_not_check`.
  Apply the readiness decision only after launch and lease checks. A held
  launch gives `operator_stopped` for a fresh start.
- Keep the existing format-3 seat, join intent, session, observation and
  retry-key families. The start key scope is launcher, operator ID and seat.
  Reserve and create the in-progress receipt in one transaction. Associate
  a pending receipt with the launch it reserved. WP02 verifies this using
  existing receipt payload and seat fields through close/reopen and escalates
  any required optional durable member before adding one.
- The local attempt stores the original method, path, body and key. Persist
  proof before the request and write `dispatching` with the same launch ID
  before invoking the child. Require the owning attempt, undispatched journal,
  unchanged epoch, clear hold and matching starting launch immediately before
  dispatch. Loss of the reservation reply permits recovery by the stored
  key. Loss after dispatch intent means the invocation might have succeeded.
  Only the invocation's durable end evidence or an explicit operator report
  establishes dispatch end. A probe of absence on its own retains the launch.
- Operator stop pins launch ID and hold epoch, runs scoped local stop and
  probes the same launch. Submit the result using the original key on retry.
  Confirmed dispatch end and subsequent absence allow the keyed write to end
  the lease and clear the binding while retaining hold, epoch and saved
  conversation. Incomplete evidence keeps the reservation uncertain. When
  the write applies and a terminal or attended seat still reserves the
  pinned launch, the CLI answers `could_not_check` (exit 3) with `data.seat`
  and the command `agent-bus seat status --seat <seat>` instead of `ok`,
  because the provider may still be running (D129). That attempt is settled
  and `--attempt` repeats its answer, so the operator runs a new stop. A stale
  fresh stop refuses `state_conflict` before changing a replacement. A retry
  after a lost stop reply checks the original receipt before checking launch
  equality and returns the historical result and the current seat view.
- Start settlement requires a join to the current launch and fresh positive
  readiness confirmed with its own server-issued challenge. In the
  observation write, compare the echoed launch nonce to the private
  challenge for the current launch and live bound session, then verify
  the existing MAC. A missing or mismatched challenge leaves the start
  pending, even when the supplied nonce has a valid MAC. Confirmed abandonment or
  stop-before-join atomically settles a still-pending start as
  `state_conflict` (HTTP 409, CLI exit 2). The waiter and `start --attempt`
  replay the original key even after a replacement reaches ready. The
  historical result contains the original launch and the current seat view
  with `seat_state_changed` when the seat changed. Settlement and replay
  create zero terminal dispatches.
- The child redeems `launch_id` using the private proof and the registered
  seat machine principal. Missing proof is `request_invalid` at
  `/launch_proof` (HTTP 400, CLI exit 2). The intent carries the launch ID.
  Recheck authority, scope, digest, approval, role limit and current
  reservation at acknowledgement and on continuity revival. Reusing a
  session invalidates its former readiness in the revival transaction.
  Ordinary reconnect and rejoin use the Slice 4a continuity path.
- The format-3 launch reservation has one optional private member,
  `readiness_challenge`. The server mints it when binding the session,
  rotates it on revival, and rotates it when starting a fresh channel
  confirmation. Rotation clears the previous readiness in the same write.
  Pre-change format-3 reservations reopen without the member. A strict
  pre-change binary refuses a reservation that contains it.
- Attach requests the challenge via keyed `POST /v1/session/join` with
  `conversation_ref`, `launch_id`, `launch_proof` and
  `channel_confirmation` (`current` after binding or revival, `fresh`
  for a new confirmation on an existing binding). This form uses the
  current session bearer and omits the prospective bearer hash. Only the
  live session bound to that reservation receives the optional
  `data.readiness_challenge` field. A retry of the same key reads the
  current binding without another rotation. Attach keeps the challenge in
  memory and presents an independently generated, single-use handle in the
  existing MCP channel notification and `attach --channel-nonce` command.
  Only the attach instance bound to that session and launch can redeem the
  handle, which lasts for the life of the attach process (slice 1 D102);
  the server challenge is read again for each binding. Attach then uses the private challenge for the
  authenticated readiness report. The command and provider transcript carry
  only the handle.
  The enrollment nonce is used for acknowledgement before binding.
  The readiness challenge is secret and is excluded from logs, retry
  receipts, status views, errors and other responses.
- Write the launch-bound wake configuration with
  `attach --launch-id L --conversation C`, preserving conversation-only
  attach, native absolute command paths and the Slice 4a preference and
  agent-only MCP tool contract. A heartbeat, title or handshake alone
  leaves the start pending. Reconnect issues a fresh channel confirmation
  when necessary. Suppress hints while held or while the hold is unreadable
  and recheck eligibility when assigning.

## Seat entry contract (D110)

### Configure and launch

The operator can record a conversation on a requested seat. Configuration and
reservation each check that another non-retired seat or outstanding reservation
does not own it. A conflict leaves both records unchanged. Binding must match the
recorded conversation. A bound seat refuses a different conversation. Changing
project or role clears the stamped role approval. The configure flag is boolean.
Only the server writes its author and time. Autostart requires a terminal backend.

`agent-bus start --seat S` reserves once and writes a launch proof. A never-joined
conversation starts new. An eligible session resumes. A live provider for this
launch returns exit 0 with outcome `already_running` and its reach information.
Explicit `--new` on a joined conversation returns `state_conflict`. Run the
plain start command. A live adopted session returns `session_live`. Close its
provider and run the plain command once the session is away.

The terminal backend uses the existing detached Child protocol. The attended
backend uses Foreground with the invoking terminal's stdin, stdout and stderr.
It refuses JSON output with `usage_invalid` and a noninteractive terminal with
`unsupported`, reason `terminal_required`. Both refuse before reservation and
name the exact plain command to run in a terminal. Before handover, print the
reservation and remind the operator to confirm dev channels if prompted. Print
one result line after exit.

Write the outstanding journal under the launch lock. Release the lock before
spawning. A completed attended dispatch identifies the provider by pid, process
start and boot id. A completed terminal dispatch records the boot id only.
The attended target has no tmux endpoint. A different start stamp
or boot proves absence. A denied probe is unknown and cannot release the launch.
Pre-upgrade attended journals lack `pid`, `process_start` and `boot_id`: until the seat
restarts, treat their evidence as `unknown` and leave the reservation in place.
Terminal journals keep the tmux probe.
A known foreground exit uses pinned explicit stop with completed dispatch and
absent process, even while the lease is current. Terminating just the launcher
leaves the provider observable.

Stop, resume and restart accept `--launch L --epoch E`. Compare the supplied
pins with the current launch before mutation. Mismatch returns `state_conflict`
and the command to read current seat status. The existing evidence-bearing
stop request still requires both evidence pins.

### Restart a stopped seat (D121)

`agent-bus start --seat S` is the restart. There is no separate restart
command. When two probes read absent, the dispatch is completed, the seat is
not held and the launch, epoch and session pins match, the command releases
the old launch itself, also for a bound session that is `idle` or `working`.
A live process still returns `already_running`, and an unknown probe still
returns `could_not_check`.

That release is a `session.stop` with `process: absent` and `release:
"restart"`. The server checks the launch, epoch and binding first and changes
nothing on a mismatch (`state_conflict`). It applies due transitions, then
leaves a live bound session `away` with `away_since` at the evidence time, its
claims held and no lease deadline key left behind. An away, gone or retired
session stays as it is. The seat becomes `vacant` and keeps its conversation.
`release` with any other `process` is `request_invalid`. A stop without
`release` is unchanged.

The server decides how the seat comes back, by the one resume decision of
D109, and says so in `disposition`. The CLI follows it and computes no window.

| `seat.start` reply | `disposition` | Next step |
|---|---|---|
| `ok`, a resumed launch | `resume` in `data` | none |
| `ok`, the new launch that follows a fresh decision | `fresh` in `data` | none |
| `ok`, any other start, including a seat's first start | absent | none. The reply is unchanged. |
| refused resume of a fresh-eligible seat: its session was removed, was retired by rule past the resume window, or belongs to a revoked agent while an unrevoked agent is registered for the seat's machine and provider | `fresh` in `data`. For the revoked agent, `data.replacement_agents` lists every such unrevoked agent, in id order | `agent-bus start --seat S`. The CLI records a new conversation with a fenced `seat.configure` and starts new, with `identity_resumed: false` and no handover. With `replacement_agents`, it does so only after the check below. |
| refused `unauthenticated`: the agent's base credential is revoked and nothing replaces it | `recover` in `data` | The message and `next_step.text` stay the fixed `unauthenticated` texts. `next_step.command` is `agent-bus identity issue --max-registrations 1 --expires-in-seconds 3600 --secret-out <FILE>`. The operator then runs `agent-bus identity register` on the seat's machine with that secret file. The next start is `fresh`. |
| any other refusal, including `not_member` with reason `session_retired` for a slot taken inside the window, a competing holder and a full role | absent | The refusal's own next step, unchanged. The resume decision's refusals inside the window are never remapped. |

The server cannot tell which registered agent the seat's launch account holds.
So before it replaces the conversation on a `fresh` refusal with
`replacement_agents`, the CLI checks that the base stored in the profile the
seat launches from is for one of those agents. It compares agent ids only:
through the launch child's check for a terminal seat, and in its own profile
for an attended seat. A hosted seat is not checked. When the base is for
another agent or is missing, the CLI records no new conversation, dispatches
nothing and returns `unauthenticated` with `disposition` `recover`.
`next_step.command` is then
`agent-bus identity register --registration-secret-file <FILE> --provider <provider> --model <MODEL>`,
to run in that profile after the operator's `agent-bus identity issue`; the
CLI's diagnostic names the profile's account and machine and the issue
command. Any other failed prerequisite of that check is refused as a start
refuses it, also before anything is replaced.

The CLI changes one refusal that carries no `disposition`. When the resume is
refused `not_member` with reason `session_retired` and the vacant seat's view
serves `session_state` `retired` with no `session_retirement`, the history is
unknown: the CLI returns `state_conflict` with the command
`agent-bus seat questions --seat S`, records no new conversation and
dispatches nothing. Every other such refusal passes through. That includes
the same code and reason for a slot taken inside the window, where the view
serves `session_retirement` with cause `rule`: the operator gets the server's
reply and its own next step.

**Amended 2026-12-24 (D126).** The operator leaves that unknown-history state
with an explicit `agent-bus start --seat S --new`.

- Only a command line that types both `--seat S` and `--new` takes this path.
  The choice is captured at the CLI entry and consumed once. A seat picked
  from the menu, an internal start and an attempt recovery never take it.
- Before any write, the CLI checks in this order: that it runs on the seat's
  machine (else `insecure_endpoint`); that the seat is not held (else
  `operator_stopped` with `agent-bus seat pause --seat S --release`); and that
  the launch prerequisites pass (else that prerequisite's own refusal).
- It then sends `seat.configure` with `expected_conversation` and
  `replace_unknown_history: true`, records a fresh conversation, enrols new
  and reports `identity_resumed: false`.
- The server treats `replace_unknown_history` as an exclusive branch: it never
  falls through to ordinary fresh eligibility. Without `expected_conversation`
  it is `request_invalid`. In the transaction that writes, it is accepted only
  when all of these hold: the principal is the operator; the seat is vacant
  and not held; the seat still records the expected conversation (else reason
  `conversation_changed`); the seat's own session is retired with no recorded
  cause; that session's agent base is not revoked; and no live session holds
  the old conversation anywhere. Any other case is `state_conflict` with
  reason `not_fresh_eligible` and the next step `agent-bus start --seat S`.
  **Amended 2026-12-24 (post-merge, lead ruling
  m-zluc70fj18j73mukenye0e2xsa).** A held seat is refused the same way,
  `state_conflict` with reason `not_fresh_eligible`, with the next step
  `agent-bus seat pause --seat S --release`. It is not `operator_stopped`:
  the frozen schemas have no such code or reason for `seat.configure`.
- **Amended 2026-12-24 (D126, post-merge review).** A saved
  `seat.configure` attempt that carries `replace_unknown_history` is never
  sent again from its record. `agent-bus seat configure --attempt A`, and
  every other replay of that record, refuses `usage_invalid` with the next
  step `agent-bus start --seat S --new`; `--discard` still removes it. Only
  the typed start may send the replacement.
- A plain `agent-bus start --seat S` is unchanged: it keeps the refusal above.
- **Autostart must never use `--new` or set `replace_unknown_history`.**

A resume launch attaches with `--launch-id`. When that launch is a reservation
that is not redeemed, attach sends the launch-bound `session.join`, with the
launch proof and the stored session bearer, before any other authenticated
call.

- When it is already the seat's verified binding, the one launch-bound join is
  refused `forbidden` (capability `base`) before any change, and attach then
  refreshes and reconnects.
- An away session on its own current binding gets the reconnect hint and
  continues through it.
- With no launch id, attach reconnects as before and sends no join.

The `seat.configure` that replaces the conversation for a fresh start carries
`expected_conversation`. In the transaction that writes, the server refuses
`state_conflict` with reason `conversation_changed` unless the seat still
records that conversation, and with reason `not_fresh_eligible` unless that
conversation's session is still fresh-eligible. Both carry the command
`agent-bus start --seat S`. A newer conversation is never overwritten.

Adoption of a hand-joined conversation is not part of D121 (agent-bus#338).

### Provision a seat

`seat add --project P --role R [--seat S] [--repo owner/name | --workspace DIR]
[--attended] [--no-autostart] [--conversation C]` runs on the seat's machine.
The default id is project-role-machine. Choose terminal where tmux dispatch is
supported, otherwise attended. Adoption uses attended and requires the existing
session credential in the invoking profile.

Resolve the repo choice, directory and launch account before taking an effect.
Several repos require a numbered choice. No matching repo returns `repo_unknown`.
An unmarked target returns `workspace_exists`. A separate launch account needs
an explicit workspace. An identical retry resumes under the provision lock.
Changed inputs return `state_conflict`, naming the checkpoint and the exact
discard command. Discard is allowed only before the first launch.

Checkpoint the resolved recipe, bus origin, conversation and two distinct retry
keys. With the first key record the requested seat without an approved workspace.
Clone into the empty `repo/` child of the marked staging directory. On retry,
reclone only in owned staging. Verify HEAD and origin. Exclude the workspace
marker through `.git/info/exclude`. Write the marker in the verified child
before its atomic rename. Both markers contain exactly seat and bus. After a
rename, revalidate the final marker and clone under the lock before applying
fresh-path checks. Use the second key to approve the workspace. A clone failure
leaves the requested seat without a workspace.

The add reply names seat, workspace, backend, autostart, conversation and
machine. Its single launch line uses the recorded operator profile. POSIX uses
`XDG_CONFIG_HOME=… XDG_STATE_HOME=…`. PowerShell uses
`$env:XDG_CONFIG_HOME='…'; $env:XDG_STATE_HOME='…';`. Quote for that shell.
A null profile has an empty prefix. On a missing operator credential, identify
the searched profile. In the seat's launch profile, discover the operator profile
by reading that seat with its session credential. Return the rendered retry.
The provisioning checkpoint is unnecessary for this read.

### Read, reach and restart

`GET /v1/seat/questions?seat=S` and `seat questions --seat S` return
`questions`. A session may read its own seat. An operator may read any seat.
All four current question kinds (`approval`, `workspace`, `late_launch` and
`session_lost`) require operator approval.
A question has id, seat, kind, prompt, numbered choices and since. Intent
questions use the intent id. A seat condition uses `<seat>:<launch_id>`.
Repeated reads preserve id and since. Approval and workspace come from a
pending intent. A missed deadline produces just late_launch. A lost bound or
removed session produces session_lost. Inspect the journal and probe before
describing the cause. Report unknown evidence as unknown.

Each choice carries label, number, command, runs_on, shell, profile_prefix,
approver and navigation. Attach opens a terminal and answers nothing. Seat
mutations pin the launch and epoch. An operator action requires operator
authority even when its command appeared in an agent's notification. A
remote CLI read adds the local form rendered with its authenticated profile.
D126 reconciles the choice format with D107 (agent-bus#256, agent-bus#257):
see the amendment below.

`seat list` is operator-only. It reads the status menu. `--all` sets
`all=true` and includes retired seats. Status and menu rows expose the phase,
nullable bound session state, pending question count and reach. Vacant maps to
requested, starting to launched and ready to enrolled. Paused, uncertain and
retired keep their names. Phase is derived. Away belongs to the session.
**Amended 2026-12-24 (D126, post-merge review).** A menu row without its
`questions` or `reach` comes from a server before D126: `seat list` guesses
nothing and answers `response_invalid`, which its response schema now lists.
That server also refuses the `all` member that `--all` sends, so
`seat list --all` answers its `request_invalid`, which the schema lists too.
A profile with no operator credential gets `credential_missing` before any
request is sent.
Detached reach is `agent-bus seat attach --seat S` on the recorded machine.
The wrapper uses the existing attach target. Live attended reach names the
machine and its terminal, with a null command. Otherwise attended reach is
the plain start command on that machine. **Added 2026-12-27 (D135):** a
join seat's reach is null, because `seat.start` refuses a join seat. Existing hosted reach is preserved.

**Amended 2026-12-24 (D126).** Where this differs from the three paragraphs
above, this text governs.

- **Access.** The operator reads any seat. A session reads only the seat it
  is bound to. Any other session is refused `forbidden` with capability
  `session`. An unknown seat is `not_found`. `seat.questions` has the same
  bearer mask as `seat.status`, and so the same authentication lockout.
- **Ownership.** A question shows an intent only when the seat owns it. The
  intent's launch is the seat's current reservation, or the intent is for the
  agent of the seat's own session on the seat's recorded conversation. A
  same-reference intent of a different agent is neither returned nor counted.
- **Conditions.** `late_launch` needs a missed join deadline while the seat is
  unbound. `session_lost` needs a bound session whose effective state is gone
  or retired. Its `since` is that session's `lease_deadline`, or
  `retirement.at` for a deliberate retirement while live. `uncertain` alone
  yields no seat-condition question. When `late_launch` applies, it is the
  only question.
- **Vacant seat with unknown history.** A vacant seat whose own session is
  retired with no recorded cause has one `session_lost` question. Its id is
  `<seat>:<retired session id>` and its `since` is that session's
  `updated_at`. It has one operator choice, `agent-bus start --seat S --new`.
  Its prompt says that the recorded conversation is replaced and the old one
  is not resumed.
- **Choice format.** Choices use D107's menu format: `N. Label (approver)`,
  then the command. An intent choice with approver `agent` is carried as
  `seat`. A choice with no command (a join "Wait") is dropped, and the others
  keep their numbers. agent-bus#257 is met by each choice's `command`. No
  warning code is added.
- **Remote reads.** A remote CLI adds `local` only to a server-only operator
  choice (`project configure --approve-intent` or `--approve-workspace`). A
  machine-bound choice (`start`, `session stop`, `seat attach`) and reach keep
  only the seat-machine form, labelled with the seat's machine.
- **`late_launch` cause.** The server says the cause is unknown. Only a CLI on
  the seat's machine adds what its launch journal records: whether a terminal
  target exists, and the dispatch outcome. It runs no probe and describes no
  consent prompt.
- **Count and reach.** `questions` and `reach` are on operator `seat.status`
  and menu reads only. A session's status read, and configure and start
  results, carry neither. `questions` is the length of that seat's questions
  read. A failed scan is an error, never zero. Terminal reach is `seat attach`
  when the seat has a reservation, is not vacant and its recorded process is
  not absent. Otherwise it is the plain start command. Hosted reach is an
  explicit `null`. **Amended 2026-12-24 (post-merge, lead ruling
  m-zluc70fj18j73mukenye0e2xsa).** A retired seat's reach is also an explicit
  `null`, since the server refuses a start of a retired seat `not_found`.
- **`seat attach --seat S`.** It is thin. After it releases the launch journal
  lock, it runs the existing launch child's interactive attach as an argv with
  the terminal's own streams. It writes no input, creates no launch and adds no
  authority. It refuses `unsupported` for a hosted or attended seat;
  `state_conflict` off the seat's machine (naming that machine) or with no live
  target; and `usage_invalid` with `--json`.

There is no `seat restart` command. `agent-bus start --seat S` is the restart:
see [Restart a stopped seat (D121)](#restart-a-stopped-seat-d121) for the
procedure, the server's `disposition` and each refusal. Adoption of a
hand-joined conversation into a seat is deferred (agent-bus#338). Autostart
leaves a removed or revoked session for the operator.

### Detached consent

On the exact tmux target, match the verified consent exchange in the visible
pane. Confirm once and verify it cleared. Journal `confirmed` or `not_seen`.
No prompt or stale scrollback sends zero keys. M3 verifies the actual provider
screen and keys. Without that observation the real exchange is deferred.
