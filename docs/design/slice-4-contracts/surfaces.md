# Slice-4 surfaces: headless launch (deferred)

**Status: deferred.** This is slice 4’s headless-launch contract, parked at the slice-1 freeze. CI validates it with `contract-test validate --deferred`, which prints errors as warnings and never fails the build. Slice 1 does not implement this package.

## Contents

- [Seats](#seats)
- [Handover](#handover)
- [Terminal backend](#terminal-backend)
- [CLI: agent-bus start and launch-child](#cli-agent-bus-start-and-launch-child)
- [Launch rules carried from slice 1 (snapshot)](#launch-rules-carried-from-slice-1-snapshot)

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
published policy (`not_found`); `backend` is `terminal`, else `unsupported`
with `data.supported` `["terminal"]`; `provider` is `claude_code`, else
`unsupported` with `["claude_code"]`. A new seat is created `vacant`; giving
`workspace` approves it. The same configuration again is `unchanged`. **The
first workspace:** on a `vacant` seat whose `workspace` is null, the same
configuration plus `workspace` sets it (`ok`); this is how the operator answers
the start's workspace choice. Any other difference is `state_conflict`,
including a different workspace once one is approved. `remove: true` retires a `vacant` seat;
any other state is `state_conflict`; an unknown seat is `not_found`.

**`seat.start`** (operator; `mode: resume` is `unsupported` with
`data.supported` `["new"]`; an unknown or retired seat is `not_found`). The
request carries `launch_proof_sha256`, which a reservation stores. The
retry-key scope is the operator and the seat.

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
| `vacant`, no hold, `workspace` null | `choice_required`, `data` `{"seat": <id>, "choices": [{1, "Operator approves a workspace for this seat: run the command with the approved absolute directory", "agent-bus seat configure --seat <id> --project <project> --role <role> --machine <machine> --backend terminal --provider claude_code --workspace <workspace>", operator}, {2, "Wait", null, agent}]}`; every value is the seat's own except the placeholder `<workspace>`, which the operator fills |
| `vacant`, no hold, the role needs approval per conversation | `choice_required`, `data` `{"seat": <id>, "choices": [{1, "Join interactively; this role needs operator approval per conversation", "agent-bus session join --project <project> --role <role>", agent}, {2, "Wait", null, agent}]}` |
| `vacant`, no hold, the role has no open slot | `choice_required`, choices `[{1, "Wait", null, agent}]` |
| `vacant`, no hold, otherwise | **Reserve:** a new launch id and conversation reference; `dispatch` `outstanding`, `process` `unknown`, `join_deadline` now plus the launch join deadline; state `starting`. `ok` with `data` `{"seat", "launch", "current": null}`. The key is **in progress**. |
| `vacant` or `paused` with the hold set | `operator_stopped`, `data` `{"seat": <id>}`, command `agent-bus seat pause --seat <id> --release` |
| `starting` | `busy`, `data` `{"seat": <id>, "launch": <reservation view>, "own_reservation": false}`: the launch belongs to another start |
| `uncertain` | `could_not_check` (503), `data` `{"seat": <id>}`, command `agent-bus seat status --seat <id>` |
| `ready` | Verified now: the bound session is live, its readiness is fresh and `ready`, no hold: `unchanged` with `data` `{"seat", "launch": <current reservation>, "current": null}`. Fresh and `not_ready`: `channel_not_ready`, `data` `{"seat": <id>}`. No fresh readiness, or the session not live: `could_not_check` as above. |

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

## Handover

A delivery has a second facet, **handover** (`not_handed`, `handing`,
`handed`, `handover_uncertain`), and a stable **effect key**: the hex SHA-256
of the RFC 8785 form of `["handover", <delivery id>]`. Every external effect
made for the delivery (a provider handover, or work the assignee submits to a
destination) carries this key as its idempotency key. A handover never changes
consumption. `external_effect` is null, or `unknown` once a forced cancel
withdrew the delivery without knowing whether its effect happened.

**`wake.handover_claim`.** Checks: the caller is the delivery's recipient
(else `not_found`); grant `wake` (else `forbidden` capability `wake`); the
caller's seat holds an operator hold: `operator_stopped` with `data.seat`;
consumption `acknowledged` or `withdrawn`, or handover `handed` or
`handover_uncertain`: `state_conflict`; handover `handing` with its lease
unexpired: `busy` with the lease's remaining seconds. Otherwise: `handing`,
`handover_epoch` + 1, lease deadline now plus the handover lease, holder the
caller. `data`: the delivery, the lease (`epoch`, `deadline`) and the
`effect_key`.

**`wake.handover_confirm`.** The caller must be the recipient (else
`not_found`). An epoch other than the current one, a handover not `handing`,
or a caller that is not the lease holder is `lease_not_held`. Otherwise
`handed`, lease cleared.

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

The terminal lifecycle backend runs the launch account's configured
`terminal_program` (tmux compatible), always as the launch account and only
from `launch-child` (a dispatch; `--probe` through the account switch,
`<account_switch_program> -n -u <launch_account> -- <absolute path of
agent-bus> launch-child --probe --launch-id <id>`; `--attach` for the
operator), so the tmux server and every process in it belong to that account
and the switch rule names one command:

- **Dispatch:** `new-session -d -s ab-<launch id> -c <workspace> -n
  "<project> <role> @<machine> · <seat>" -e AGENT_BUS_LAUNCH_ID=<launch id> -e
  AGENT_BUS_ORIGIN=<origin> -e AGENT_BUS_LAUNCH_PROOF_FILE=<launch proof
  file> -- <provider_program> --session-id <conversation
  ref> --mcp-config <wake configuration file>
  --dangerously-load-development-channels server:agent-bus`. The last option
  is the provider's **channel enablement** for this conversation only: it lets
  the provider deliver the `agent-bus` server's channel notifications as turns.
  The provider then asks for the operator's **consent** in the terminal (its
  development-channel confirmation); the bus never answers that prompt. The
  provider gets no prompt argument: its first instructions arrive through the
  channel ([below](#the-wake-channel-agent-bus-attach)). Exit 0 means the
  dispatch completed; any other exit means abandoned.
- **Probe:** `has-session -t ab-<launch id>`, run by `launch-child --probe`,
  which exits with its code: exit 0 is `alive`, 1 is `absent`, anything else
  `unknown`. **A denied probe is `unknown`** (WP18 round 2): when the account
  switch refuses, prompts or fails to start `launch-child`, the process
  fact is `unknown`, never `absent`, so a denial can never release a
  reservation.
- **Attach (operator):** `launch-child --attach --launch-id <id>` runs
  `attach -t ab-<id>` as the launch account, for the consent prompt only.
- The wake configuration file is `{"mcpServers": {"agent-bus": {"command":
  <absolute path of agent-bus>, "args": ["attach", "--launch-id", <launch id>,
  "--conversation", <conversation ref>], "env": {}}}}`. The wake channel is
  attached to this conversation only, never through user-level settings.

## CLI: agent-bus start and launch-child

Slice 4 adds the `install configure` options `--terminal-program F`,
`--launch-account U` and `--account-switch-program F` for headless launch.
The corresponding client settings default to `tmux`, null and `sudo`,
respectively.

| Command | Operation | Options |
|---|---|---|
| `agent-bus seat configure` | `seat.configure` | `--seat S --project P --role R --machine M --backend B --provider V [--workspace W] [--remove]` |
| `agent-bus start` | `seat.start` | `--seat S` and one of `--new`, `--resume` |
| `agent-bus seat report` | `seat.report` | `--seat S --launch-id L --hold-epoch N [--dispatch D] [--process P]` |
| `agent-bus seat pause` | `seat.pause` | `--seat S [--release]` |
| `agent-bus seat status` | `seat.status` | `--seat S [--conversation C]` |

**`agent-bus start`.** **The credential boundary** (WP17 ARCH-01, XV-02):
slice 1 supports one Linux launch path. The launched provider runs as the
configured **launch account**, a separate OS account on the seat's machine
whose own `$XDG_CONFIG_HOME` holds only that agent's client configuration and
bearer store (its base credential; its sessions once joined). The launcher's
account, which holds the operator bearer, never shares a bearer store, a
process environment or a file with the child: the launcher reaches the launch
account only through `account_switch_program` (`sudo -n -u <launch_account>
--`, which must not prompt), and hands the launch proof over that program's
stdin.

**Host prerequisites** (WP18 FR-02). A headless start works only on a seat
machine that already has all four of these. Creating them changes OS accounts
and privilege rules, so it is a host decision for the program owner, never a
step `agent-bus` takes:

- **P1, a launch account:** a second OS account on the seat's machine,
  `<launch_account>`, distinct from the operator's account, with its own home
  and `$XDG_CONFIG_HOME`, and the `agent-bus` binary on its `PATH`;
- **P2, a non-prompting account switch:** a rule for the default
  `account_switch_program` (a sudoers rule for `sudo`) that lets the
  operator's account run, as `<launch_account>` and without a password,
  **one command only: `<absolute path of agent-bus> launch-child`** (WP18
  round 2). Every launch-account action goes through it, so the rule never
  names the terminal or provider program: `launch-child` (dispatch),
  `launch-child --check` (the pre-reservation check), `launch-child --probe
  --launch-id <id>` (the `has-session` probe), `launch-child --attach
  --launch-id <id>` (attaches the operator's terminal to that launch's
  terminal session, the only way to reach the provider's channel consent
  prompt) and `launch-child --sign-in` (runs the provider interactively as
  the launch account so the operator can sign it in, P3). `--attach` and
  `--sign-in` are interactive and refuse to run without a terminal on stdin;
  `--attach` accepts only a launch id whose session the launch account
  owns;
- **P3, a provider login for the launch account:** the provider keeps its
  authentication under the launch account's own home, which the operator's
  login does not cover, so the provider must have been signed in once as
  `<launch_account>`;
- **P4, a usable workspace:** the seat's `workspace` is a directory that
  `<launch_account>` can enter, read and write.

The launch account's client configuration names its terminal and provider
programs. The start checks every prerequisite before it reserves anything
(steps 1 and 2), and each missing one is refused with its own catalogued code,
so a missing login never surfaces later as a misleading consent choice at the
join deadline.

1. `launch_account` must be set and differ from the invoking account, else
   `unsafe_location` with `data` `{"role": "launch_account"}`, and nothing is
   sent. The `account_switch_program` must exist and be executable, else
   `prerequisite_missing` with `data` `{"program": "account_switch",
   "minimum": null}`, and nothing is sent.
2. **Pre-reservation check.** Read `seat.status` for the seat (unkeyed).
   - **A failed lookup is a `seat.start` result** (WP18 round 2): a refusal
     (`not_found`, `forbidden`, `session_expired` and the rest) or a
     transport failure is written with `operation` `seat.start` and the read's
     own `status`, `code`, `message`, `data` and `next_step`, so the result
     always validates as a `start` result; nothing is sent after it.
   - **Nothing to probe:** when the seat view shows the start cannot reserve
     (`workspace` null, `hold` set, or a state other than `vacant`), the
     check is skipped and `seat.start` is sent at once (step 3), so its own
     refusal is returned unchanged: the workspace `choice_required` with the
     executable `seat configure` command, `operator_stopped`, `busy` or
     `could_not_check` ([Seats](#seats)). A null workspace is never probed.
   - Otherwise run, through the account switch, `<account_switch_program> -n
     -u <launch_account> -- <absolute path of agent-bus> launch-child --check
     --workspace <workspace>`. `launch-child --check` (internal, no envelope)
     runs as the launch account, reserves and writes nothing, and prints one
     line of JSON, `{"missing": null | "terminal" | "provider" |
     "probe" | "provider_login" | "workspace"}`, the first missing item in
     that order: its own `terminal_program` and `provider_program` exist and
     are executable; **the probe works**: it runs the terminal program's
     `has-session -t ab-check-<random>` exactly as `launch-child --probe`
     would, and an exit other than 1 (no such session) is `probe`; the
     provider adapter's **login probe** reports the account signed in (a
     fixed, non-interactive provider command owned by the adapter; its exact
     form is pinned with the provider version, open item OI-59); the
     workspace is a directory the account can enter, read and write. Because
     the dispatch, the probe, the attach and the sign-in all run through the
     same `launch-child` rule, a switch that runs `--check` also permits the
     later probe. The CLI maps the result, and nothing is reserved:
   - an account switch that fails, prompts, or prints no such line (P1 or
     P2 missing): `prerequisite_missing`, `data` `{"program":
     "account_switch", "minimum": null}`;
   - `terminal` or `provider`: `prerequisite_missing`, `data` `{"program":
     "terminal" | "provider", "minimum": null}` (slice 1 checks presence
     only);
   - `probe`: `prerequisite_missing`, `data` `{"program": "terminal",
     "minimum": null}` (the terminal program is present but cannot answer
     its probe as the launch account);
   - `provider_login` (P3): `choice_required` (WP18 round 2), `data` `{"seat":
     <id>, "choices": [{1, "Operator signs the provider in as the launch
     account, in a terminal, then retries the start",
     "<account_switch_program> -u <launch_account> -- <absolute path of
     agent-bus> launch-child --sign-in", operator}, {2, "Wait", null,
     agent}]}`: the recovery is an operator action, so it gets the code whose
     catalogued next step runs a numbered command, not the install text;
   - `workspace` (P4): `unsafe_location`, `data` `{"role": "workspace",
     "path": <workspace>}`. **The two codes stay distinct on purpose**: an
     unusable workspace is a path to repair (`unsafe_location`, "Repair or
     move data.path"), a missing login is an operator decision
     (`choice_required`), and a missing program is an install
     (`prerequisite_missing`).

   The check runs on a first run only; `--attempt` after a reservation goes
   straight to the dispatch fence.
3. Generate the launch proof and publish it durably, like the attempt
   record, to the launcher's own `$XDG_STATE_HOME/agent-bus/launches/<attempt>.proof`
   (mode 0600, in a directory under the attempts directory's rule); `--attempt`
   reuses the same file, and it is removed when the attempt settles or is
   discarded. Send `seat.start` (keyed) with the proof's SHA-256. Any result other than a reservation, or `busy`
   for this attempt's own reservation (below), is written out as is.
4. Republish the attempt record durably with `dispatch` `{"launch_id": <id>,
   "state": "dispatching"}` **before** dispatching, then dispatch through the
   account switch: `<account_switch_program> -n -u <launch_account> --
   <absolute path of agent-bus> launch-child --launch-id <id> --conversation
   <ref> --workspace <workspace> --title <title>`, writing the launch proof to
   its stdin and closing it. `launch-child` (internal, no envelope) runs as the
   launch account: it publishes the proof durably to that account's own
   `$XDG_STATE_HOME/agent-bus/launches/<launch id>.proof` (mode 0600), writes
   the wake configuration file there (owner-only,
   `urn:agent-bus:contract:local.wake-config:1`), runs the launch account's
   `terminal_program` `new-session` ([Terminal backend](#terminal-backend))
   and exits with its exit code. The attempt is republished with `state`
   `dispatched` once it exits. A launch is dispatched at most
   once per attempt, and only by the attempt whose key reserved it.
5. When `new-session` exits, run the probe and send one `seat.report` with
   `dispatch` `completed` (exit 0) or `abandoned` (otherwise) and that
   probe's `process`, with the seat's current hold epoch.
6. Poll `seat.status` each second. When the seat is `ready`, write `ok` with
   `data` `{"seat": <seat view>, "launch": <its reservation>, "current":
   null}`. When it becomes `uncertain` or `vacant` instead, write
   `could_not_check` with `data.seat` and command `agent-bus seat status
   --seat <id>`; when `paused`, `operator_stopped` as in [Seats](#seats).
   **A provider waiting for a human** (WP17 D6-L-13): when the seat became
   `uncertain` at its join deadline with `dispatch` `completed`, `process`
   `alive` and no join at all under the launch id (the provider is at its
   development-channel consent prompt, which the bus never answers), write
   `choice_required` with `data` `{"seat": <id>, "choices": [{1, "Operator
   answers the provider's channel consent prompt in the launched terminal",
   "<account_switch_program> -u <launch_account> -- <absolute path of
   agent-bus> launch-child --attach --launch-id <launch id>", operator}, {2, "Wait", null, agent}]}`. Slice 1 therefore
   claims an **attended** launch: a start from SSH or a scheduler with nobody
   at the terminal ends with this choice, never with a silent wait or a
   readiness claim.

**The dispatch fence** (WP17 XV-10). Immediately before any dispatch (step 4,
first run or retry), the CLI reads `seat.status` and dispatches only when the
seat is `starting` under this attempt's launch id with no hold and the hold
epoch the reservation was made under. A hold, or a changed epoch, is
`operator_stopped` (exit 2) with command `agent-bus seat pause --seat <id>
--release` and the attempt kept; another launch, another state or a failed
read is `could_not_check`; neither dispatches.

`agent-bus start --attempt A` after a lost reply: the CLI dispatches only when
the replay is `busy` with `own_reservation: true` (this attempt's key reserved
the launch) **and** the attempt record has no `dispatch`, and the fence
passes. Then it dispatches
now (step 4) and continues, and the final `ok` carries `replayed: true`. With
`dispatch` present (`dispatching` or `dispatched`) it never dispatches again
and only polls (step 6): a dispatch that may have run is never repeated. With
`own_reservation: false` the launch belongs to another start: the CLI writes
the `busy` envelope with `attempt` (exit 2) and dispatches nothing, whatever
its own record says.

## Launch rules carried from slice 1 (snapshot)

These passages are a snapshot from the move to slice 4.

### Transport

| Operation | Route | Bearer kind | Keyed | `ok` status |
|---|---|---|---|---|
| `seat.configure` | `POST /v1/seat/configure` | operator | yes | 200 |
| `seat.start` | `POST /v1/seat/start` | operator | yes | 200 |
| `seat.report` | `POST /v1/seat/report` | operator | yes | 200 |
| `seat.pause` | `POST /v1/seat/pause` | operator | yes | 200 |
| `seat.status` | `GET /v1/seat/status` | session (grant `roster`) or operator | | 200 |
| `wake.handover_claim` | `POST /v1/wake/handover-claim` | session (grant `wake`) | yes | 200 |
| `wake.handover_confirm` | `POST /v1/wake/handover-confirm` | session | yes | 200 |

- **Launch proof.** `agent-bus start` also generates a **launch proof**, a
  secret of the same form (32 random bytes, base64url without padding),
  sends only its SHA-256 (`launch_proof_sha256` on `seat.start`) and hands the
  secret only to the launched child: over the account switch's stdin into an
  owner-only file of the launch account ([CLI](#cli-agent-bus-start-and-launch-child), `agent-bus start`). The reservation stores the hash; no view, replay or read ever
  returns it. A join that redeems a launch must present the secret
  ([Join flow](#join-flow)). Seeing the launch id and the minted conversation
  reference (any roster reader can) is never enough to bind the seat.

### Retry keys

| Caller | Scope array |
|---|---|
| Operator bearer | `["operator", <operator credential id>]`; for `seat.start`, `["launcher", <operator credential id>, <seat id>]` |

- The same operation and intent, in progress: only `seat.start` has
  in-progress reservations ([Seats](#seats)).

### Join flow

**`session.join`.**

1. With `launch_id` (which requires `launch_proof`): no reservation has that
   launch id: `not_found`. The reservation is already bound to a session or
   to another conversation, the seat is not `starting` or `uncertain`,
   `conversation_ref` differs from the conversation reference minted for the
   launch, the SHA-256 of `launch_proof` differs from the reservation's
   `launch_proof_sha256`, or the caller's agent is not registered with the
   seat's `machine`: `state_conflict`, the same for each cause, and nothing
   changes. Both bindings are required: the proof is private to the launched
   child, and the machine ties the redemption to the principal the operator
   configured for the seat. Otherwise the intent's scope is the seat's
   project and role.

**`governance.acknowledge`.**

5. **Launch authority, rechecked in the mint transaction** (an intent that
   carries a launch id; WP17 ARCH-05, XV-10): the seat's current reservation
   has exactly that launch id and the intent's conversation reference, is not
   bound, and the seat is `starting` or `uncertain`. Otherwise
   `state_conflict`: nothing is minted, the intent becomes `expired`, and a
   replacement launch's reservation is left exactly as it was. The join's
   checks are never relied on alone, since a reservation can be released and
   replaced between join and acknowledgement.

### The wake channel: agent-bus attach

`agent-bus attach --launch-id L --conversation C` is started by the provider
for one conversation, from the wake configuration the launcher wrote. Its
stdin and stdout are the MCP stdio transport (JSON-RPC 2.0, one message per
line), so it writes **no envelope**; diagnostics go to stderr. It runs as the
launch account and uses that account's own bearer store and client
configuration, never the launcher's.

1. **MCP handshake.** To `initialize` it answers `{"protocolVersion":
   "2025-06-18", "capabilities": {"experimental": {"claude/channel": {}}},
   "serverInfo": {"name": "agent-bus", "version": <release>}}`; it accepts
   `notifications/initialized` and `ping`; `tools/list` answers `{"tools":
   []}` (slice 1 has no tools).
2. **Launch, reconnect or rejoin** (WP17 ARCH-03, XV-12), chosen by local
   state for `C`, because a provider may restart attach alone at any time and
   the launch proof is deleted once the start succeeds:
   - **Reconnect:** the bearer store holds a session entry for `C`. Attach
     sends `session.refresh` (no presence) with it. `ok`: the session is
     live; attach skips the join and the instructions, and continues at step 3
     when the channel confirmation file for its launch holds a nonce (written
     at the first acknowledgement), else it reports no readiness, as for an
     unconfirmed channel. `session_expired`: **rejoin** with continuity, by
     the CLI's `session join` rule (the gone session's own bearer, the new
     secret pending first, installed on the verified `joined` result), then
     step 3 under the same confirmation. `not_member` or `unauthenticated`:
     the session ended; attach exits 2 and never redeems the launch again.
   - **Resume a first join:** no session entry, but a pending session secret
     for `C` (the first join was sent but not acknowledged): it re-sends that
     join under its retained attempt and continues with the notification
     below.
   - **First launch:** neither. It sends `session.join` with the launch id,
     conversation `C` and
   the launch proof read from the file `AGENT_BUS_LAUNCH_PROOF_FILE` names
   (base bearer), storing the prospective secret as a pending entry. It then
   generates a **channel nonce** (32 random bytes, base64url, held only in
   memory) and sends the provider one channel notification that carries
   everything the conversation needs, so it runs nothing it was not given:
   `{"jsonrpc": "2.0", "method": "notifications/claude/channel", "params":
   {"content": "agent-bus: your instructions as <role> in <project>
   follow. <the role's instructions, verbatim> Acknowledge them by running:
   agent-bus governance acknowledge --conversation <C> --intent <intent id>
   --digest <role digest> --channel-nonce <nonce>", "meta": {"intent":
   <intent id>, "digest": <role digest>, "channel_nonce": <nonce>}}}`. The
   conversation runs that command. `--channel-nonce` is local to the CLI and
   never sent: after an `ok` acknowledgement it writes the nonce, owner-only,
   to `$XDG_STATE_HOME/agent-bus/channel/<launch id>.confirm`. The attach
   process waits until the bearer store holds the session entry for `C`
   **and** that file holds its nonce. **That pair is the channel's
   confirmation**: the nonce exists only in the delivered notification, so an
   acknowledgement made any other way (an ordinary `governance acknowledge`
   while the channel drops notifications) mints the session but never
   certifies the channel (WP17 ARCH-04, XV-11). Until it
   arrives the attach process reports no readiness at all; a completed MCP
   handshake is never a readiness claim. A conversation whose channel was not
   enabled or not consented never acknowledges, the seat reaches its join
   deadline in `starting` and becomes `uncertain`, and `agent-bus start` ends
   `could_not_check`.
3. **Heartbeat** (only after step 2 confirmed the channel). Every `heartbeat_seconds` it sends `session.refresh` with no
   presence (keyed; the only heartbeat call with an Idempotency-Key) and
   `observation.report` of `wake_readiness` `ready` (no Idempotency-Key), with
   `interval_seconds` equal to `heartbeat_seconds`.
4. **Wake.** It long-polls `message.read` with `wait_seconds` 30, and while
   `more` is true it continues with `after` set to the last item's sequence, so
   a backlog of already-hinted deliveries never hides a newer one (WP17
   ARCH-10). When a read returns pending deliveries not yet hinted by this
   process, it first reads
   `seat.status` for its session's seat (when the session has one). **When the
   seat holds an operator hold, or that read fails, it sends nothing and
   reports nothing**: the deliveries stay `pending` and un-hinted, and the
   first read after the hold is released hints them. Otherwise it sends the
   provider one notification `{"jsonrpc": "2.0", "method":
   "notifications/claude/channel", "params": {"content": "agent-bus: new
   deliveries are pending; run agent-bus message read.", "meta":
   {"deliveries": [<delivery ids>]}}}` and reports `observation.report` of
   `wake_notification` `notified`. A hint changes no delivery; a restarted
   process may hint again. When a read returns only deliveries already hinted,
   or the hold suppressed the hint, the next read waits `heartbeat_seconds`
   first, so pending mail never turns the long poll into a busy loop.
5. It exits 0 when stdin closes, and 2 after a refused join (stderr says why).
