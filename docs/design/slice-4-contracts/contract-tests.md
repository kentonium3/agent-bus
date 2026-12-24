# Slice 4 contract tests

Run `go run ./cmd/contract-test validate docs/design/slice-4-contracts` from
the repository root. There are 107 active cases on Linux and macOS. They
were added as follows. The 66
Slice 4c cases include 60 inherited cases. D74 adds five hosted transport cases.
D75 activates the five `ho-*` cases, `st-i` and `sr-claim-paused`.
WP03 added `hc-hosted-re-pair-required` (80). WP05 adds
`hc-hosted-create-open-control` (81), superseding the enabled-policy tails
under their existing IDs. D84 adds `ho-program-excluded` (82). Commitments WP02 adds `commitment-create-seat` (83). Commitments WP07 adds `roster-commitments` (84). D113 adds `wake-status-ack-saving` (85). D121 turns on `entry-restart` and `entry-mode` (98). D112 adds `entry-admission` (99). D122 adds eight adoption vectors; the vector index now has 107 active cases, which CI counts itself. `ho-guards` owns literal coverage of
`lease_not_held`. See the
[freeze decisions D69–D75](../slice-1-contracts/freeze.md#phase-5-contract-changes-slice-2).

## Seats: configure, start, report, pause, status

File `vectors/seat.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `seat-configure` | Configure both hosted pairs and terminal/Claude, repeat, conflict, refuse terminal/Codex and remove | `ok`, `unchanged`, `state_conflict`, `unsupported`, `not_found`, `forbidden` | SM-seat, seams |
| `seat-decisions` | A start that needs a decision first is choice_required, and nothing is reserved | `ok`, `choice_required` | SM-seat, launch-binding, workspace |
| `seat-workspace-approval` | The workspace choice is executable: approving the vacant seat's first workspace lets the next start reserve | `ok`, `choice_required`, `state_conflict` | SM-seat, workspace, D6-L-03, XV-13 |
| `seat-overlap` | Overlapping start while starting: busy, never unchanged (required vector 6 on the wire, case E) | `ok`, `busy`, `state_conflict` | CS-RV6, rule-c, E, SM-seat |
| `seat-late-dispatch` | Late dispatch after the join deadline: uncertain until one report proves both facts | `ok`, `could_not_check`, `busy` | E, rule-1, SM-seat, V-c2 |
| `seat-report-guards` | Report and pause guards | `not_found`, `ok`, `state_conflict`, `request_invalid`, `forbidden`, `unsupported` | SM-seat, CS-DEC |
| `seat-stale-launch-ack` | A delayed acknowledgement for a released launch never binds the seat's replacement launch | `ok`, `state_conflict` | SM-seat, launch-binding, ARCH-05, XV-10 |

## Commitments owned by a seat (commitments WP02)

File `vectors/commitments-seat.json`, surface `http`, setup `seated`. The
other `commitment.create` and `commitment.read` cases are the Slice 1 vector
`commitment-create`. The roster fact lives here because the seated setup is
the one with a roster-eligible owner (commitments WP07).

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `commitment-create-seat` | The lead and the seated member itself create commitments owned by a configured seat, and the owner's live session is the seat's bound session in create and read, with the stored record metadata; a seat configured for another project, named by the lead or by the operator, is the same `/owner_seat` `unknown` refusal as an absent seat. Keep's seat-owner branch (agent-bus#244, declared-waits WP06): a member with no seat that holds the same role is `forbidden` with `capability: owner`, and the session in the owner seat keeps the commitment | `ok`, `request_invalid`, `forbidden` | FR-002, FR-012, D104 |
| `roster-commitments` | The lead's roster shows the seated worker2 with `commitments` holding the active commitment its seat owns, the unseated worker with no `commitments` member, and no member on any candidate after the owner keeps it. A wait the lead declares on that commitment shows as `waits` on worker2 alone and disappears with the keep (declared-waits WP06) | `ok` | FR-013, D104, D108 |

## A seat-launched worker: readiness, hold epochs and case G

File `vectors/seat-ready.json`, surface `http`, setup `seated`.

Seated fixtures echo a single-use handle through the attach channel.
Seat lifecycle tests cover valid-MAC fixed nonces, binding and rotation,
format-3 reopen, and the absence of the raw challenge from status and
controller request logs.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `sr-unchanged` | A verified ready seat is unchanged; both kinds of replay | `unchanged`, `ok` | rule-c, start-replay, SM-seat |
| `sr-negative-wake` | A fresh negative wake observation is channel_not_ready | `channel_not_ready` | rule-9, SM-seat |
| `sr-stale-wake` | Readiness that cannot be read fresh is could_not_check | `could_not_check` | rule-9, SM-seat |
| `sr-hold-epoch` | Every fresh pause or release advances the epoch; a late report of an older epoch is refused (V-h) | `ok`, `operator_stopped`, `state_conflict` | V-h, rule-6, hold-epoch, SM-seat |
| `sr-case-g` | Pause between the roster read and the assignment (case G) | `ok`, `state_conflict` | G, SEM-5, O1 |
| `sr-release-uncertain` | A seat stays bound and paused while its session is away and becomes uncertain at the hold's end; releasing the hold then clears the hold only. | `ok` | rule-6, SM-seat, release-while-uncertain, D109 |
| `roster-away-seated` | A seated away worker is misclassified: beside a live same-role peer, an overdue, unswept seated worker is refused as a direct assignee, excluded for the lead with `lease_expired` first and its away detail while the peer stays eligible, and shown to the operator CLI as the only away projection. | `ok`, `state_conflict` | D109, D40, SM-session, SM-seat |
| `sr-launch-taken` | A second conversation presenting the same launch id | `ok`, `state_conflict` | launch-binding |
| `sr-remove-busy-seat` | A seat that is not vacant cannot be removed | `state_conflict` | SM-seat |
| `sr-claim-paused` | No handover is claimed for a paused seat | `ok`, `operator_stopped` | H1, SM-seat |

## External handover facet: claim, confirm, lease end and reconciliation

File `vectors/handover.json`, setup `team`. The recipient reconcile step runs through the CLI.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `ho-case-f` | Assign, handover, begin, finish: a handover never consumes (case F) | `ok`, `busy`, `state_conflict` | F, H1, H2, D3, E6, R2 |
| `ho-guards` | Claim and confirm guards, including the D44 literal lease refusal | `ok`, `not_found`, `lease_not_held`, `forbidden` | H1, H2 |
| `ho-uncertain` | A handover lease that ends unconfirmed: equality refusal, explicit sweep, current-lead alert and recipient CLI attempt recovery | `ok`, `lease_not_held`, `state_conflict`, `outcome_unknown` | H3, H4, E13, E14, C2, SEM-4 |
| `ho-retry-same-key` | Handover retried under the same effect key; the provider applies one effect and confirmation replays after controller reopen (V-i, H5) | `ok`, `state_conflict`, `lease_not_held` | V-i, H5, R4, C2 |
| `ho-reconcile-scope` | Only the recipient or the lead of the delivery's project may reconcile it | `ok`, `forbidden` | H4, H5, rule-7 |
| `ho-program-excluded` | Hosted claim and confirm refuse program deliveries while a project claim succeeds | `ok`, `not_found` | D84, PD-11, NFR-001 |

## agent-bus start and the terminal backend

File `vectors/cli-start.json`, surface `cli`, setup `team_cli`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `start-happy` | start --new launches with attach, binds by launch id and conversation, returns once ready | `ok` | SM-seat, launch-binding, controller-driven-launch, session-titles, workspace, attach |
| `start-launch-boundary` | The launched child runs in its own account: it joins as the worker and holds no operator credential | `ok`, `credential_missing` | TD-lifecycle, launch-binding, ARCH-01, XV-02 |
| `start-launch-account-required` | The invoking user starts with child-only authority and no account switch | `ok` | TD-lifecycle, ARCH-01, XV-02 |
| `start-overlap` | Two starts through the terminal seam: the second is busy, exactly one backend session (required vector 6) | `ok`, `busy` | CS-RV6, rule-c, E, SM-seat |
| `start-attempt` | start --attempt after a lost reservation reply dispatches once, never twice | `ok`, `outcome_unknown`, `unchanged` | CS-RV6, start-replay, rule-b, SM-seat |
| `start-attempt-paused` | A lost reservation reply, then an operator pause: the retry never dispatches | `outcome_unknown`, `ok`, `operator_stopped` | SM-seat, launch-binding, XV-10 |
| `start-paused` | start on a paused seat is operator_stopped | `ok`, `operator_stopped` | rule-c, SM-seat |
| `start-no-multiplexer` | A launch account without its terminal program is prerequisite_missing and nothing is reserved | `ok`, `prerequisite_missing` | seams, SM-seat, FR-02 |
| `start-provider-logged-out` | A launch account whose provider is not signed in is choice_required with the sign-in command, before anything is reserved | `ok`, `choice_required` | seams, SM-seat, FR-02 |
| `start-workspace-unusable` | A seat workspace the launch account cannot use is unsafe_location before anything is reserved | `ok`, `unsafe_location` | seams, SM-seat, FR-02 |
| `start-probe-denied` | A terminal that cannot answer its probe as the launch account is prerequisite_missing before anything is reserved | `ok`, `prerequisite_missing` | seams, SM-seat, FR-02 |
| `start-workspace-unset` | A seat with no workspace gets the workspace choice from start, and no probe runs | `ok`, `choice_required` | SM-seat, workspace, FR-02 |
| `start-unknown-seat` | start for an unknown seat is a seat.start not_found result, and nothing is probed or sent after the lookup | `not_found` | SM-seat, FR-02 |
| `start-consent-pending` | A provider waiting at its channel consent prompt makes start return a typed operator choice, not a silent wait | `ok`, `choice_required` | SM-seat, channel, D6-L-13 |
| `start-hint-held` | An operator hold suppresses the wake hint; the delivery stays pending and is hinted after release | `ok` | TD-wake, SM-seat, E5, s3 |
| `start-attempt-competing` | A competing start whose reply was lost never dispatches the other start's launch | `ok`, `outcome_unknown`, `busy` | CS-RV6, SM-seat, rule-c, s4 |

## Attach waits on an unfinished acknowledgement

File `vectors/wake-wait.json`, surface `cli`, setup `team_cli`. The wait and
the `wake status` answer are defined in [slice 1](../slice-1-contracts/surfaces.md#the-wake-channel-agent-bus-attach)
and [slice 4a](../slice-4a-contracts/surfaces.md#wake-status) under D113. The
vector is here because it holds the replay at the relay's request barrier, and
only this package's vector schema allows `relay_wait_request` and
`relay_release_request`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `wake-status-ack-saving` | After a lost acknowledgement reply, `attach` waits and reports needs action. While the replay holds the record's lock at the relay barrier, the status read reports `saving` with the command for the same read, and the relay counts no bus request across the read. Once released, the replay ends `ok`. The vector does not show `attach` picking the session up. | `acknowledgement_unsettled`, `outcome_unknown`, `ok` | D113 |

## Persisted seat vectors

File `vectors/store-seat.json`, surface `store`, setup `seated`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `st-h` | V-h: hold epoch after pause, release and a late report | `ok`, `state_conflict` | V-h, hold-epoch |

## Persisted-record vectors moved with headless launch

File `vectors/store.json`, surface `store`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `st-c2` | V-c2: restart between seat reservation and dispatch | `ok`, `busy`, `could_not_check` | V-c2, E, rule-1 |
| `st-i` | V-i: one effect key across both claims, retried only with effect-key evidence; the epoch-2 confirmation won | `ok`, `state_conflict`, `lease_not_held` | V-i, H5 |

## Launch-bound join

File `vectors/join.json`, surface `http`, setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `join-launch-wrong-principal` | A launch binds only the seat machine principal holding the child-private launch proof | `ok`, `state_conflict` | TD-membership, SM-join, s1 |

## Slice 4b acceptance

File `vectors/seat-acceptance.json`, surface `http`, setup `seated`.

| Vector | What the test asserts |
|---|---|
| `accept-occupied-process-exited` | A previously live process has exited before an occupied start |
| `accept-occupied-probe-stale` | Probe just beyond the freshness window leaves the original launch alone |
| `accept-occupied-probe-future` | A future probe cannot prove the current launch live |
| `accept-stop-scope` | Only an operator can record stop for the pinned launch |
| `accept-stop-not-found` | A stop for an unknown seat is refused |
| `accept-stop-stale-launch` | A stale stop targets only the original launch |
| `accept-menu-order` | A scoped menu numbers individually selectable seats in ID order |
| `accept-menu-fallback` | Invalid role input shows the deterministic fallback without reserving |
| `accept-stop-lost-reply-replacement` | Replay the original stop after a replacement starts and refuse a fresh late stop |
| `accept-start-abandonment-receipt` | Abandonment settles the original pending receipt before a ready replacement |
| `accept-start-stop-receipt` | Stop-before-join settles the original pending receipt before a ready replacement |
| `accept-waiter-exit-deadline` | A stopped waiter leaves its original unjoined launch uncertain after the deadline |
| `accept-waiting-cli-abandonment` | Waiting start and attempt replay return original exit 2 after abandonment and a ready replacement |
| `accept-waiting-cli-stop` | Waiting start and attempt replay return original exit 2 after stop and a ready replacement |
| `accept-menu-select-cli` | Select the second seat and dispatch only its conversation |
| `accept-resume-capacity-and-title` | A saved conversation resumes at capacity with the same title and waits for its new nonce |

## Seat and stop protocol guards

File `vectors/seat-pipeline.json`.

| Vector | What the test asserts |
|---|---|
| `seat-http-pipeline` | Seat, stop and both handover routes apply the shared HTTP request guards, including lockout |
| `seat-cli-usage` | The session CLI returns the same own-status envelope |
| `seat-cli-server-error` | The CLI renders the server internal_error as uncertain |
| `seat-cli-transport` | An unkeyed status read reports invalid, redirected, oversized, and unreachable replies |
| `seat-cli-trust` | An untrusted endpoint receives no seat status request |
| `seat-cli-interrupt-control` | The shared CLI cancellation path emits interrupted before any request |
| `seat-http-retry-key-conflict` | The same key with a different intent is refused |
| `seat-status-not-member` | Seat status refuses a session without current membership |
| `seat-status-session-expired` | Past the away hold, seat status refuses a gone session's bearer with the join command naming its conversation. |
| `seat-cli-probe-unknown` | Seat status preserves could_not_check as an uncertain result |

## Fixtures

| Fixture | Extends | Establishes |
|---|---|---|
| `root` | none | A configured bus root with a running server and an operator CLI |
| `project` | `root` | Project example-project with a published policy and three registered agents |
| `team` | `project` | Lead, worker and reviewer joined; lead and worker heartbeating with fresh wake readiness |
| `team_cli` | `team` | The team fixture plus CLI state (client configuration and bearer store) for each actor |
| `seated` | `team` | The team fixture plus worker2 launched through seat example-seat, which is ready |

## Hosted switch and admission

File `vectors/hosted.json`, surface `rehearsal`. The candidate binary is the
primary CLI. `AGENT_BUS_4C_BASE_BIN` supplies the separately pinned
`8a5cd96c` format-3 binary to the two reopen cases. The format-2 input still
uses `--secondary-bin`. The stored workspace, receipt and pending delivery
fixtures stay isolated in the runner workspace.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `hc-seat-configure-reopen` | Reopen a base terminal seat and keyed receipt, approve a workspace using the returned command for each hosted pair, then reopen both saved pairs | `ok`, `choice_required` | D69 |
| `hc-switch-disabled` | First-use and configured-off refusals for new and resume across both entry points and pairs | `ok`, `disabled`, `could_not_check` | D71 |
| `hc-switch-refused` | Admission and disable fence order, live-only and dispatch-only blockers, ordered operator choices, pause, repeated disable and an unchanged second suite | `ok`, `unchanged`, `busy`, `disabled`, `state_conflict`, `could_not_check` | D70 |
| `hc-switch-unsafe` | Unsafe feature record and program/home link substitutions, independent target owner and launch UID, redacted refusal and zero rejected-target calls | `ok`, `unsafe_location`, `could_not_check` | D71 |
| `hc-status-reopen` | Format-3 reopen preserves a terminal receipt and pending delivery. Verify omitted, on, off and degraded hosted status, disabled counter and log schemas, and CLI/HTTP parity | `ok`, `disabled`, `record_corrupt` | D70 |
| `hc-hosted-preflight` | Retained receipt replay, launcher evidence for a redeemed seat, and unredeemed readiness, stop and rejoin refusals with a terminal control, with zero child and T3 invocations | `ok`, `unchanged`, `busy`, `state_conflict`, `could_not_check` | D71 |

The fixture records any T3 executable or launch-child invocation. The
closed-policy vector asserts that both logs stay empty on Linux and macOS.

## Managed hosted create and recovery

These vectors extend `vectors/hosted.json`. Each starts with an empty setup
and runs one `hosted_create_check` step with empty arguments. The managed runner
selects a fixed test and mandatory subcases by vector ID. The tagged command
test installs the hook. Action evidence uses fixed symbols and counts.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `hc-hosted-transport-pairing` | Safe discovery precedence and fallback, exchange and expiry, provider selection for both drivers, config deadline and stalled create. On 426 require exactly one protocol-2 upgrade and zero retries on another version, scheme, host or address | `re_pair_required`, `version_unsupported`, `response_invalid`, `could_not_check`, `not_found`, `disabled`, `unauthenticated`, `state_conflict`, `outcome_unknown` | D74 |
| `hc-hosted-pairing-restore` | Authenticated canary, separate detection of all four encodings per collection channel, clean success and refusal captures, snapshot exclusion, real restore through invalidation and DB publication, unsafe or corrupt pairing and fresh exchange | `re_pair_required`, `state_conflict` | D74 |
| `hc-launch-lost-reply` | Both drivers via genuine `seatWrite`. Require 0 → 1 committed threads after caller-ID publication, marker publication or pre-commit drop. Require 1 → 1 after post-commit drop, kill after valid reply or confirmed or uncertain post-commit hook return. Read back open attempt state and marker, and recover the original IDs and exact bytes with one thread and zero messages, including concurrent reopen | `outcome_unknown`, `retry_key_reused` | D74 |
| `hc-launch-lookup-reopen` | Same launch bytes before direct projection, typed miss and nested-ID mismatch, changed target or payload with zero writes, executable-upgrade reopen, fenced uncertainty, both legacy journal forms and malformed or unsafe D74 | `outcome_unknown`, `state_conflict`, `retry_key_reused`, `record_corrupt`, `unsafe_location`, `busy` | D74 |
| `hc-hosted-create-closed-control` | Codex on the same safely enabled fixture. Release and `contractclock` CLI and authenticated HTTP start and resume produce zero new reservations, child launches and T3 calls. Historical receipt replay and refusal of unowned and failed retries remain covered. A closed Codex retry with a published T3 descriptor is refused before any T3 write | `could_not_check`, `state_conflict` | D71, D74 |
| `hc-hosted-create-open-control` | The real start path writes a reservation on the tagged controller and creates one thread with the expected payload for each provider, with zero terminal children | `ok` | D79 |
| `hc-hosted-origin-mismatch` | For both providers, the installed create hook succeeds at the bound origin, refuses a second listener advertising the same environment ID before sending credentials or writing, then succeeds at the original origin with the same thread | `state_conflict` | D74 |
| `hc-hosted-re-pair-required` | A start with a discoverable environment and missing pairing returns the literal refusal and re-pair guidance | `re_pair_required` | D79 |

Before action registration, the 4d contract-first gate required 66 passes and
five pending `harness:hosted_create_check` results, with zero product failures
and OS exclusions. The combined candidate requires 81 passes and zero gaps,
failures and exclusions. CI retains the separately pinned format-3 baseline
of 60 passes and requires the `seat-http-pipeline` trace for steps 25–53 and
the D75 handover step evidence.

**Slice 4d known limit.** Separate CLI homes do not share local coordination.
For the same operator and retry key, both can pin the same epoch and each
create a hosted thread. The guard belongs to Slice 4e.2.

## Claude hosted pre-allow setup

Before launching a Claude hosted seat with pre-allow enabled, configure a
dedicated provider instance in T3 with instance ID `agent-bus-claude-code` and
driver `claudeAgent`. Set `config.launchArgs` to a single string and keep
the double quotes around the path.

```text
--settings "<absolute agent-bus config dir>/claude-hosted-settings.json"
```

Replace the placeholder with the launching agent-bus CLI's absolute config
directory. In the `launchArgs` string, escape each literal backslash in the
path as `\\` and each literal double quote as `\"`. Keep the surrounding
double quotes, including for paths with spaces. Use a path free of dollar
signs, backticks, quotes, and newlines. When editing raw JSON, apply JSON
string escaping to the entire `launchArgs` value as well. The config directory
is `$XDG_CONFIG_HOME/agent-bus` when set and
`$HOME/.config/agent-bus` by default. The CLI writes the settings file there
with mode `0600` under owner-only directories. The file's `permissions.allow`
contains exactly the seven rules below.

- `Bash(agent-bus hosted attach:*)`
- `Bash(agent-bus session refresh:*)`
- `Bash(agent-bus message read:*)`
- `Bash(agent-bus message ack:*)`
- `Bash(agent-bus message send:*)`
- `Bash(agent-bus message reply:*)`
- `Bash(agent-bus work finish:*)`

The offline tests verify the exact settings-file rule set, instance selection,
and refusal before any T3 write.

**4e.2b runbook.** Include this instance setup and the seven rules. Wire
`InstallHostedPreallow` into the tagged live path before running the probes.
The file inputs on `message send`, `message reply` and `work finish` stay as
known limit 19 (Kent, 2026-12-05, option (a)). 4e.2b records them as residuals
and does not narrow the rules; expansion or hardening will happen in a later
slice.

- At first contact with the pinned T3 build, verify the `server.getConfig` response
  path `settings.providerInstances[<instance ID>].config.launchArgs`. The
  offline double models this path. The path is unverified at the pin, and
  launch fails closed if the expected string cannot be read or does not match.
- Verify Claude's effective permissions. Run attach exactly as the agent
  runs it, including how it supplies stdin by pipe or redirection. Probe an
  out-of-list command, a chained command, an alternate
  `argv[0]` or `PATH` form, and a pre-existing user-level allow. Check whether
  any of these cases grants permission beyond the seven rules.
- For option (b) (narrow the three rules to the stdin form `--body-file -`), check whether the matcher can pin `--body-file` to `"-"`.
- Kent's L2 ruling must cover `--note-file` and cross-session selection via
  `--conversation` across all projects with a session on the CLI home.

## Slice 4e.2a1 known limits and boundary (2026-12-05)

Hosted launch admission stays closed in the shipped binary. The offline attach
flow uses the tagged controller and an explicit CLI hook installation.
For both providers, `hc-hosted-origin-mismatch` exercises one installed create
hook against two listeners with the same environment ID. The matching origin
creates the thread and remains usable after the second origin is refused with
`state_conflict`. The second listener gets zero credential-bearing requests and
zero writes. At 4e.2a1 the Slice-4 gate expected 79 passes, zero failures, zero gaps and
zero exclusions on Linux and macOS.

1. **Single-user hosts only.** C-003 limits hosted seats to single-user machines
   pending the listener peer-identity work in kentonium3/agent-bus#119.
2. **Turn visibility.** T3 guest share and orchestration MCP readers can see
   turns. The turn's only secret is the single-use, expiring attach handle.
3. **D1 first-reader residual.** A party holding a registration key and the
   attach handle can register an agent with matching machine and provider
   labels, then redeem using that agent's base credential. Binding the
   handle to a specific agent identity is future design. If another agent
   redeems first, the intended agent receives `state_conflict`. There is no
   a1 recovery:
   `agent-bus seat pause --seat <seat> --release` clears the hold and keeps the
   reservation, so a fresh start returns `busy` before the deadline and
   `could_not_check` after it. Slice 4e.2a2 adds release of an unbound hosted
   reservation. Handles and proofs are never reused for another launch. Track
   the residual in kentonium3/agent-bus#119.
4. **Thread check.** `T3CODE_THREAD_ID` prevents crosstalk. Authentication uses
   the agent's bus credential.
5. **In-memory handle.** A controller restart loses an unredeemed handle.
   Attach visibly refuses and the seat stays reserved until 4e.2a2 adds
   release. This limit applies to the tagged a1 flow while admission is closed.
6. **Origin binding.** The binding lasts for one hook installation in one
   process. Persistence across reopen is deferred with kentonium3/agent-bus#119.
   If T3 restarts on a new port, subsequent calls in the same installation
   refuse with `EnvironmentChanged`. The first create starts with no origin
   binding. If a different T3 process advertising the same environment ID
   answers at the same base URL between pairing and the first create, it can
   receive the pairing bearer. This is a same-host, same-UID swap (C-003, D73).
7. **Pre-allow scope.** Claude uses a dedicated instance with a `--settings`
   file allowing only the bus commands (WP05). T3's own `mcp__t3-code__*` tools
   stay available. Codex has no carrier in a1 and can still create subagents.
   Slice 4e.2b probes both providers live, including Codex's carrier, and keeps
   any failing provider closed.
8. **Crash between redemption and acknowledgement.** The handle is consumed
   and the proof is delivered before the session is bound. The agent can
   acknowledge normally. Otherwise the seat stays reserved until 4e.2a2
   adds release.
9. **Controller restart or lost reply after consumption.** The redeemed state
   is held in controller memory. A restart, or loss of the one live reply
   with the proof, makes the proof unrecoverable and prevents acknowledgement.
   The seat stays reserved and goes `uncertain` after the join deadline, with
   the reservation retained (T011). Channel-confirmation replay also refuses
   after restart. Release belongs to 4e.2a2.
10. **Unsettled attach join.** For byte-identical replay the CLI retains the
    full `session.join` request, including `attach_handle`, in the owner-only
    `attempts/<ref>.json` until the join settles. After a lost reply or crash,
    a usable handle can remain there until settlement or expiry. This is
    inside the D73 same-UID boundary. The normal hosted flow carries the proof
    in the live redeem reply, the 0600 launch-proof file under owner-only
    directories, and the channel-confirmation request body.

    If hosted attach stops after recording the join and before the controller
    receives it, an operator's generic `session join --attempt` replay can
    perform the first redemption. It prints the proof once and never saves
    it to the proof file, leaving the seat stranded.

    Hosted and terminal attach share the launch-proof file. After a crash
    between saving the proof and binding the session, an ordinary launch-bound
    attach on the same CLI home and launch can copy the raw proof into its
    own owner-only attempt record. Both paths are inside the D73 same-UID
    boundary.
11. **Crash after journal and before dispatch.** This window has no crash-point
    test. The launch lock protects the journal write, and a journaled turn
    blocks redispatch.
12. **Definite dispatch refusal.** Even a refusal before a write leaves a
    journaled turn. Retries return `outcome_unknown` under the no-reprobe rule.
    The operator reconciles, or uses release when 4e.2a2 adds it.
13. **Strict handle input.** `agent-bus hosted attach` accepts a 43-character
    handle on stdin with an optional `\n`. A `\r\n` ending or trailing
    whitespace yields `request_invalid`.
14. **T019 confirmation and readiness.** T019's confirm and readiness checks
    prove refusal. The tagged controller refuses the same requests on a copy
    of the store after restart because its redeemed-proof registry is
    process-local, so these checks cannot attribute the refusal to the build.
    The mint and redeem `unknown_member` checks distinguish the builds.
15. **Seeded reservation shape.** T019 seeds dispatch as `outstanding`, process
    as `unknown`, and `launch_proof_sha256` as the digest of an empty proof.
    This fixture may drift from what the product writes. The real tagged
    bootstrap verifies the redeemed proof digest and reads back the ready seat's
    bound session.
16. **Redemption deadline lower bound.** `TestHostedAttachRedemptionReplyDeadline`
    has no lower bound. A client that gives up immediately after sending the
    request would also pass.

17. **D66 status plant.** The planted control exercises only the fresh
    challenge. Removing the minted-challenge check would still pass the
    plant. The status check covers both challenges.
18. **D66 assignment checks.** The controller-log and retry-receipt checks
    have no planted controls of their own.
19. **Claude pre-allow file bodies (L2).** Accepted as a known limit: Kent
    ruled option (a) on 2026-12-05. With `--body-file` on `message send`,
    `message reply`, and `work finish`, any file readable by the user can be
    sent to bus peers without a prompt. `--conversation` selects from every
    session on the CLI home. A hosted agent that knows a conversation reference
    from another project can read or send there. The audience spans every
    project with a session on that home. `--note-file` on `work finish` and
    the delivery commands accepts any readable file and would still do so
    under option (b). `--retry-key-file` has limited value as a file input
    because it requires an owner-only file and a key of 16–128 characters
    from `[A-Za-z0-9_-]`. Generated keys are 43 characters.
    The options put to Kent (2026-12-05): (a) accept as this known limit; (b) narrow
    the three rules to the stdin form `--body-file -`, if 4e.2b shows the matcher can
    express it; (c) drop `message send`, `message reply` and `work finish` from the
    allow set so they prompt. Kent chose (a) on 2026-12-05; expansion or hardening
    of these rules will happen in a later slice.
20. **Claude settings path escaping (P4).** The CLI compares `launchArgs`
    byte for byte with its quoted settings path. It escapes backslashes and
    double quotes and leaves dollar signs, backticks, and newlines untouched.
    The pinned T3 build's interpretation of those characters is unverified.
21. **Claude settings check race (R1, D73).** The write and pre-dispatch
    check are separate operations. The check reads the owner-only file and
    compares its bytes. It does not re-verify the parent directory, leaving
    a time-of-check/time-of-use race within the D73 same-UID boundary.
22. **Claude provider configuration check (R2).** After selecting the
    dedicated instance, the pre-allow configuration check compares only
    `launchArgs`.
23. **Claude pre-allow wiring (R3).** `InstallHostedPreallow` has no non-test
    caller. Wiring the hook is a prerequisite in the 4e.2b runbook.
24. **Claude settings write errors (R4).** Every settings write failure
    reports `unsafe_location`.
25. **Approval required during attach.** If the role begins requiring approval
    between reservation and attach, join returns `awaiting_approval` after
    consuming the handle and delivering the proof. Hosted attach refuses
    before saving the proof, leaving the seat stranded. Recovery belongs
    to 4e.2a2.
26. **D65 readiness at the join deadline.** A readiness report arriving just
    after the deadline can store a positive observation while the launch
    stays `uncertain`. Eligibility does not check the seat state. Fixing
    the ordering of the report and the deadline is outside 4e.2a1.
27. **Hosted start replay after D65.** Replaying a successful hosted start
    after D65 settles its receipt returns `state_conflict` instead of the
    committed receipt, with no extra dispatch. Attempt settlement belongs
    to 4e.2a2.
28. **Fresh readiness after switching binaries.** When a store moves from
    the tagged controller to the shipped binary within the readiness
    freshness window, assignment can use the tagged controller's fresh
    positive observation. T019 clears the observation before the switch,
    so it does not cover this case.
29. **In-memory attach registries.** Successful redemption removes the handle
    entry. Expired unredeemed handles have no cleanup sweep and can accumulate.
    Redeemed proof digests accumulate on each redemption for the life of the
    process. Both registries are small, process-local and tagged-only.
30. **Launcher-side role acknowledgement.** On a hosted seat, the launcher-side
    attach acknowledges the role policy on the agent's behalf. The hosted
    agent does not see the instructions. Kent ruled on 2026-12-05 that this
    stays documented here. Showing the instructions to the hosted agent belongs
    to 4e.2b and is tracked in kentonium3/agent-bus#154.

### Secret coverage

Test names in the matrix refer to these owners.

- **Create restore** is `TestHostedCreateVector/hc-hosted-pairing-restore`.
- **Attach** is `TestHostedAttachTurnAndReadiness`.
- **Wire** is `TestHostedAttachAgentWire`.
- **Unsettled** is `TestHostedAttachUncertainJoinHandleOnlyInAttempt`.
- **Receipt** is `TestHostedAttachRedemption`.
- **D66 reopen** is `TestSeatLifecycleReopensAndFences`.
- **D66 assignment** is `TestSeatHoldBetweenRosterAndAssignment`.

| Secret | CLI output and process logs | Request log | Status | Snapshots | Evidence | Local files, journal and attempts | Double turn text | Controller retry receipts |
|---|---|---|---|---|---|---|---|---|
| Pairing code | Create restore, Attach | Create restore (controller), Attach (counters only) | Create restore | Create restore | Create restore | Attach | Attach | — |
| Pairing bearer | Create restore, Attach | Create restore (controller), Attach (counters only) | Create restore | Create restore | Create restore | Attach | Attach | — |
| Operator bearer | Create restore, Attach | Create restore (controller), Attach (counters only) | Create restore | Create restore | Create restore | Attach, allowed in the owner-only bearer store | Attach | — |
| Base bearer | Attach | Attach (counters only) | — | — | — | Attach, allowed in the owner-only bearer store | Attach | — |
| Session bearer | Attach | Attach (counters only) | — | — | — | Attach, allowed in the owner-only bearer store | Attach | — |
| Attach handle | Attach, Wire, Unsettled | Attach (counters only) | — | — | — | Attach, Wire, Unsettled. Allowed in the owner-only unsettled join attempt | Attach, allowed in the attach turn | Receipt |
| Raw launch proof | Attach, Wire | Attach (counters only) | — | — | — | Attach, Wire. Allowed in the 0600 proof file | Attach | Receipt |
| D66 challenge | Attach, Wire | D66 assignment (controller), Attach (counters only) | D66 reopen (seat), D66 assignment (seat, session, wake) | — | — | Attach | Attach | Receipt, D66 assignment |

Create restore covers the controller request log, maintenance and T3 process
logs, snapshot database and manifest, HTTP and CLI controller status, and
the status output converted to runner evidence. The double's request log
contains counters only. Wire and Unsettled scan captured CLI output.
Wire also checks that the hosted proof appears in the live redemption reply
and the channel-confirmation request, and checks the process output and local
files throughout the exchange. A dash denotes a channel without a check in
the named tests.

## Slice 4e.2a2 lifecycle coverage (2026-12-05)

The slice adds **0 shipped vectors**. Stop, closeout, release and resume require
the tagged controller and an installed CLI hook (a1 lead ruling, option b).
`TestHostedLifecycle` runs the offline chain for Claude Code and Codex.
`TestHostedShippedRefusesAfterBootstrap` checks the same-store shipped boundary.
The existing vectors, IDs and 79-pass gate count carry forward byte for byte.

| Refusal or release risk | Owning test and paired evidence |
|---|---|
| Uncertain stop could release live work | `TestHostedStopRequiresExactTerminalEvidence` checks exact-run terminal evidence and T3 write counts on the same journal. |
| Uncertain closeout could release a live binding | `TestHostedCloseoutReadsOnlyAndRequiresMatchingProjection` checks refusal and affirmative closeout with zero T3 writes. |
| Release without evidence could clear a redeemed seat (SC-007) | `TestHostedStopOrdersReleaseAgainstAttachRedemption` pairs redeemed-without-evidence refusal with case-2 release, handle pruning and admission of a new start at the membership boundary. |
| An old launch could reopen after resume | `TestHostedResumeHandleArmAndAbandonGate` checks stale launch evidence and the current handle at the controller boundary. |
| A second CLI home could create another thread | `TestHostedCreateClaimFencesSecondHome` checks one T3 create and rejects the second home before it sends another. |
| A resume fence miss could dispatch a turn | `TestHostedResumeFencesAndReadiness` checks zero unintended writes on fence misses and a single context-free turn on a clean resume. |
| Paused work could be unheld, or the refusal could strand the operator | `TestHostedResumeRetryAfterClearingPausedWork` checks the refusal and zero T3 writes, then cancels the held item and reaches ready on an immediate repeat. |
| Another run could open delivery | `TestHostedResumeFencesAndReadiness` checks abandon and the exact-run interrupt count, paired with own-run arm and readiness. |

### Slice 4e.2a2 secret-by-channel coverage

| Channel | Owning test and canary scope |
|---|---|
| Claim, arm and abandon request and reply bodies | `TestHostedResumeReportDeadlineAndSecrecy` scans the three report bodies and their generated replies for credentials and the raw create command ID. The claim fixture checks the expected digest. |
| Paused-work refusal | `TestHostedResumeRetryAfterClearingPausedWork` checks the named paused item, recovery text and the refusal canaries. |
| Interrupt body and resume turn | `TestHostedLifecycle` scans the captured interrupt body and resume instruction. Each turn admits its own attach handle in the a1 position. |
| Force-stop body | `TestHostedStopReplyBounds` checks the outbound body captured by its loopback fixture. |
| Resume journals, CLI output, logs, seat status, request counters and stored results | `TestHostedLifecycle` scans the resume journals, worker and command output, status, T3 counters, the durable seat and lifecycle retry records. |

The scans plant each synthetic canary in the captured channel and require
detection. The raw create command ID belongs to the owner-only create journal.
The report and durable claim carry its digest.

`TestHostedStopReplyBounds` owns the blocked interrupt and force-stop replies.
`TestHostedResumeFencesAndReadiness` owns the blocked own-run projection,
`TestHostedResumeBusyDeadline` owns attach's busy retry, and
`TestHostedResumeReportDeadlineAndSecrecy` owns blocked claim, arm and abandon
replies. `TestHostedStopBoundsBlockedDoubleReplyAndLaunchLock` owns the blocked
projection and launch-lock wait. The tagged integration job repeats the affected
packages three times on Linux and macOS.

## Slice 4e.2a2 known limits and boundary (2026-12-05)

1. Pausing work in T3 between the last projection read and the resume dispatch can let the `user`/`web` turn unhold that work.
2. Lost-handle release can leave a T3 attach run active. The T3 projection can change between the queue read and interrupt, and case-2 release can vacate an abandoned seat while its turn still runs (R2-5).
3. Resume from another CLI home is refused because the predecessor journal lives in the launching home.
4. Force-stop has no durable receipt or generation fence (kentonium3/agent-bus#119). Only the exact projection provides teardown evidence.
5. A lost mint reply loses the attach handle. Case-2 stop recovers the reservation.
6. The arm/abandon gate orders an honest agent's join. A same-UID process with the operator bearer can arm itself (C-003, D73, kentonium3/agent-bus#119).
7. Expired handles for unreleased uncertain launches stay in memory until process exit (R1-16).
8. A hosted reservation starts with the placeholder proof (R2-4). Admission is closed, so WP02 had no hosted reservation creation path on which to pin that assumption.
9. The tagged test helper seeds `predecessor_launch_id`. The writer belongs to 4e.2b when hosted admission opens.
10. Create sends the claim only in the attach-enabled lifecycle (lead ruling, 19:10Z). Create-only stays byte-identical (NFR-006). The two-homes guard goes live in 4e.2b.
11. An unreadable journal path can fail the safe-path check with `unsafe_location` and strand an uncertain seat until the path is fixed (lead ruling, 19:14Z).
12. Tagged `sendStop` applies the operation deadline and the 1 s launch-lock bound to non-hosted seats as well (lead ruling, 19:14Z).
13. `TestHostedCreateVector/hc-launch-lookup-reopen/lookup-mismatch` can fail with `join deadline swept` when run directly with fixture inputs. Run it through `vectorgate --logical-time`, as with the two WP06 provisioned cases (lead ruling, 17:22Z).
14. A lost abandon report leaves the seat starting. The unarmed handle expires without becoming redeemable.
15. The 4 s own-run bound abandons a run that T3 starts later. The seat becomes uncertain and the late run can continue. The bound increased after r8 recorded a 3,325 ms upper bound from resume wall time. Revisit if the direct maximum exceeds 3 s.
16. Resume attach uses the launching home's operator bearer to read the seat deadline (attach runs on the launching CLI home).
17. A copied CLI home (same operator credential, attempt and predecessor journal) defeats the resume claim: each copy can mint a handle, arm is keyed on the launch ID, and a copy's paused-work cleanup stop can demote a seat the other copy redeemed. Inside D73 same-UID; same-home concurrency is excluded by the launch lock held for the whole resume.

**2026-12-05 update to a1.** F1 (WP03) resolves a1 known limit 14. The durable
proof identifies a redeemed reservation across controller restarts. For a1's
recovery notes, run `agent-bus session stop --seat <seat>` in the tagged lifecycle.
An unbound reservation with the placeholder proof can be released across
controller restart. A redeemed reservation needs affirmative teardown evidence.

### Slice 4e.2a2 lean audit (2026-12-05)

- Cut the raw tagged-versus-shipped reply difference check. The test still checks whether readiness was applied.
- Collapsed `TestHostedJournalGuard` to one case for unknown evidence leaving the seat uncertain and one for an unsafe path refusing before a report.
- The post-plan CLI estimate was +163–233 lines (6,403–6,473). WP03 added 148 and WP04 added 170, for +318 (6,558). The increase came from R1-2, R1-4, R1-5, R1-7, R1-8 and R1-9, the F1 fold from WP02 review, the predecessor projection and resume-hook handoff gaps in WP04, and limiting the create claim to the attach lifecycle. With lead approval the driver raised the WP03 ceiling from +140 to +160 and the WP04 ceiling from +120 to +170. Caps rose by measured deltas.
- WP06 T030 pins a hash of `discoveryBase`; it does not share a list of discovery sources.
- WP06 T029 does not cover macOS NFD aliases.
- The double's `SeedQueuedRun` ID can collide in rare cases.
- The shared replay guard covers resume after a journaled turn. Resume has no separate replay-after-turn case.
- Other pre-claim refusals can leave a starting reservation until its join deadline. A paused-work refusal sends a case-2 stop so the operator can retry after clearing the queue.


## Slice 4e.2b known-limit reconciliation (2026-12-06)

Claude Code ships on Linux and macOS following live runs r8 + r9 (2026-12-08, 2026-12-10), accepted by Kent with the r9 Teardown B operator-step miss waived. The live pin is T3 v0.1.14 under the 2026-12-08 C-005 amendment. Codex admission remains closed. The Codex live run of 2026-12-11 recorded D1 prompted, D2 prompted with the read-only sandbox path not reached, and D3 still_prompted. Kent then chose carrier A (approve each attach). Source review showed that an approved attach still runs in T3's read-only, no-network sandbox, so A alone most likely cannot work (source review, verified by Codex; the denial-retry and escalation routes are not live-tested), and Kent parked hosted Codex.

### Slice 4e.2a1

| Limits | Disposition |
|---|---|
| KL1–KL6 | Retain the single-user boundary (kentonium3/agent-bus#119), turn visibility, first-reader residual, thread check, loss of an unredeemed handle on restart and process-local origin binding. Use `agent-bus session stop --seat <seat>` to release an unbound reservation or a redeemed seat with affirmative launcher evidence. |
| KL7 | Retain the Claude pre-allow scope confirmed by live C1–C4. The Codex probe ran on 2026-12-11. Carrier A alone most likely cannot work under T3's read-only, no-network sandbox (source review, verified by Codex; the denial-retry and escalation routes are not live-tested), so hosted Codex is parked. |
| KL8, KL9, KL12, KL25 | A handle or proof lost before the proof file is written remains unrecoverable. Case-2 stop releases an unbound placeholder. Once redeemed, release requires affirmative launcher evidence. A journaled dispatch refusal may still require reconciliation. |
| KL10 | Retire the proof-output exception under PD-8. WP03's `cli/recovery.go` strips `launch_proof` on replay. `TestHostedAttachUncertainJoinHandleOnlyInAttempt` checks the planted proof and normal attach's 0600 proof file. Retention of owner-only attempt material remains inside D73. |
| KL11, KL16–KL18 | Retain the crash window, deadline-test lower bound, one-sided D66 status plant and assignment-check fixture limits. |
| KL13 | Retain strict stdin and LF handling for the attach handle. |
| KL14 | Already retired by F1. `TestHostedShippedRefusesAfterBootstrap` applies readiness on a shipped controller restarted with the durable redeemed proof. |
| KL15 | Retire the seeded-reservation uncertainty. `TestHostedShippedRefusesAfterBootstrap` now uses a real tagged start and reads back the bound seat and durable proof digest. |
| KL19 | Retain the pre-allow file-input limit under D73 and Kent's 2026-12-05 option (a). |
| KL20 | Narrow to T3 trimming leading and trailing whitespace. `TestHostedPreallowSettingsQuoting` covers the pinned tokenizer's handling of dollar signs, backticks, newlines, backslashes and double quotes. |
| KL21, KL22, KL24 | Retain the settings-file race, first-contact comparison of `launchArgs` only and `unsafe_location` for settings write errors. |
| KL23 | Retire the wiring gap. The native command installs the hook, with selection checked in `TestHostedPreallowSelection` and effective permissions confirmed by live C1–C4. |
| KL26 | Retain the join-deadline readiness edge. |
| KL27 | Retired by a2's settled-replay control in `hosted_closeout_integration_test.go`. |
| KL28, KL29 | Readiness remains usable within its freshness window. The handle registry remains process-local and expired unreleased handles can accumulate until restart. Redeemed proof state is durable after F1. |
| KL30 | Retire launcher-side acknowledgement. `TestHostedAttachAgentWire` observes agent-visible instructions before acknowledgement of the same digest. |

### Slice 4e.2a2

| Limits | Disposition |
|---|---|
| KL1–KL7 | Retain the paused-work projection race, possible orphaned run, launching-home journal dependency, exact-evidence stop, lost mint, self-arm under D73 and Kent's 2026-12-03 option (2), and process-lifetime expiry of unredeemed handles. |
| KL8–KL10 | Retire the missing writer and create-only gaps. `TestHostedStartAdmission` covers the real placeholder, `TestHostedResumeHandleArmAndAbandonGate` checks the predecessor before dispatch and `TestHostedCreateClaimFencesSecondHome` covers the unconditional claim. |
| KL11 | Retain uncertain-seat recovery after journal path repair. |
| KL12 | The shipped stop applies the configured response deadline and the 1 s launch-lock bound, including to terminal seats. Hosted interruption writes use a 2 s bound. |
| KL13, KL14 | Retain the logical-time requirement for the lookup fixture and the starting-seat outcome after a lost abandon. |
| KL15 | Use the 4 s own-run bound after r8 recorded a 3,325 ms upper bound from resume wall time. The r9 direct O4 measurement was 26 ms. Revisit if the direct maximum from `hosted_resume_own_run_ms` exceeds 3 s. |
| KL16, KL17 | Retain the launching-home operator bearer and the copied-home claim limit under D73 and Kent's 2026-12-03 option (2). |

- 2026-12-06 V5. Non-TTY pairing stdin is refused with `interrupted`.
- 2026-12-06 V6. Ctrl-Z at the pairing prompt suspends the process with echo off until `fg`.
- 2026-12-06 V7. The `--model` slug is validated at create time. Pairing records the setting.
- 2026-12-06 X5. With the hosted feature off on Windows, the operator is told to configure the hosted backend before reaching the OS refusal. No reservation is written.
- 2026-12-06 Z6. P5 uses `filepath.Clean` for workspace matching, like `launcher.CheckWorkspace`. Symlinked roots and Darwin case aliases fail closed.
- 2026-12-06 Y1: the pairing code and the attach handle never reach the harness; they are guarded by the TestHostedTTY pair rows and the agent-side attach audit.
- 2026-12-08 J2. The live probe checks that a join lacking the attach handle and launch proof is refused at decode (`request_invalid`, `/launch_proof`, reason `missing`) and the seat is unaffected. WP01's offline `TestHostedAttachRedemption` owns the specific missing-handle diagnostic.
- 2026-12-06 Y6. W1 skips evidence reporting only for an unredeemed starting seat. An unredeemed uncertain seat still sends a report and surfaces `state_conflict`.
- 2026-12-11 item 5 B. Under the operator's default Claude configuration, global memory naming another agent-bus install steered the seat's attach to that path. The exact-path pre-allow did not match, the attach prompted and the operator declined. See README known limit 7 and kentonium3/agent-bus#164.
- 2026-12-06 Y7. The shipped scan covers captured output streams and accepts empty channels. Store and receipt contents are outside its capture set. Receipts replay reply bytes already scanned.

### Claude Code limits accepted at the flip (2026-12-10)

The supported configuration uses a private `CLAUDE_CONFIG_DIR` per seat (live runs r8 + r9).
Keep the seat workspace free of project permission rules in `.claude/settings*.json`. Claude Code merges these rules even with a private `CLAUDE_CONFIG_DIR`.
Before starting T3 for hosted seats, check that `command -v agent-bus` in the agent's login shell (the environment T3 will run with) names the intended install, as in r8 and r9.
The operator's default Claude Code configuration is pending live check (item 5 B).

1. If the keeper fails, the session goes `away` and the seat stays bound and unchanged for the away hold (72 hours; slice-1 D109). The next status read after the hold ends releases the seat when T3 supplies release evidence. `agent-bus seat stop` releases it sooner. Resume onto the same thread recovers the seat if the thread is available.
2. The attach handle is visible in the T3 thread history (kentonium3/agent-bus#161).
3. `agent-bus hosted maintain` runs as a separate command and has no service integration yet (kentonium3/agent-bus#162).
4. Account-level plugin MCP servers appear in the seat despite a private `CLAUDE_CONFIG_DIR` (kentonium3/agent-bus#163).
5. A T3 outage longer than one lease leaves the session `away` and the seat unchanged; one that outlasts the away hold (slice-1 D109) leaves the seat uncertain and bound until stop and resume.
6. A stopped seat can resume only within the project's retirement window. The test fixture uses 120 s; the live Codex suite uses 600 s (test-only).
7. The Claude pre-allow trusts the seat's PATH: a bare agent-bus runs whatever T3's environment finds first; start T3 with the intended agent-bus first on PATH. Follow-up: kentonium3/agent-bus#164 (absolute-path pre-allow).

FR-008 is covered by a2's `TestHostedResumeRetryAfterClearingPausedWork`.
Its `queueHeld` fixture verifies zero dispatch, immediate retry after clearing
the held queue, one attach turn and readiness. Live O3 records the outcome of
releasing work in T3.
The live Codex suite publishes `retirement_seconds: 600` as test-only policy so the operator can release the O3 queue without a timed step. Production uses the project's retirement policy value.

The live evidence uses O4 for NFR-002. The row records the own-run detection
observation and measured maximum in milliseconds. O5 covers NFR-005 and
records whether the redeemed new-mode seat bound after one controller restart.

### Slice 4e.2b lean audit (2026-12-06)

- 2026-12-07. The offline gates never ran a hosted attach join through the live suite. Live run r6 found the missing Base credential.
- Core rose by 29 lines for WP01's per-provider policy. The lead raised the ceiling from +20 to +30.
- Transport added 34 lines and the T3 double added 19 in WP03 for P5 project discovery and tag-selected crash hooks. The lead accepted the increases at 03:22Z.
- CLI reached 6,923 lines after WP04 (+338 from 6,585, with +165 to +300 planned). WP03 added 131, including the nine-line Z3 file header. WP04 added 208 after review (+219 then −11). WP01 removed one. The total includes A16. At 06:54Z the lead raised the slice ceiling from 6,905 to 6,955 for the promoted echo-off reader and reused wiring. WP05 W1 added four lines for the redemption flag and status guard, bringing the CLI to 6,927 (+342).
- X1 corrected P2/T008's “identical reply” wording, which had caused a still-pending same-key retry to replay `ok`. A pending retry now returns `busy` with the same owned reservation. Settled receipts still replay.
- WP03 excluded `TestScope` instead of fixing it. The driver's verification caught the incident and the brief now prohibits excluding a failing test.
- Z5 records transport +34 and T3 double +19 against the planned +10 ceiling. WP06 resolves Z7 by running the re-pair vector against the `--bin` candidate.

## Seat entry point (D110)

| Vector | What the test asserts | Behaviour owner |
|---|---|---|
| `entry-format-six` | Migrate a seated store and verify rollback. | WP02 |
| `entry-configure` | Keep authority and conversation ownership on the seat. | WP05 |
| `entry-role-grant` | Bind an ordinary approval to the admitted join. | WP05 |
| `entry-attended` | Run the provider in the invoking terminal. | WP04 |
| `entry-process` | Use provider identity for evidence. | WP04 |
| `entry-mode` | Decide start mode from conversation history. D121 turns it on and splits the removed case: `removed-confirmed` starts fresh on the server's `fresh` disposition, and `removed-unknown-history` (a `not_member`, `session_retired` refusal with no disposition, on a vacant seat whose view serves no retirement) refuses with the seat questions command. | WP04; seat-restart WP05 |
| `entry-pins` | Fence stop and resume against a newer launch. | WP04 |
| `entry-provision` | Publish a verified local Git checkout and recover it. | WP06 |
| `entry-profile` | Render the launch line for the recorded profile. | WP06 |
| `entry-policy-repos` | Publish pointers without changing acknowledgements. | WP03 (active in CI) |
| `entry-questions` | Return stable questions and exact commands. | WP10 |
| `entry-credential` | Recover the operator command with an own-seat read. | WP10 |
| `entry-list` | List phases, counts and reachable processes. | WP10 |
| `entry-unready` | Alert once for the launch and cause. | WP09 |
| `entry-consent` | Send keys only to the visible detached prompt. | WP07 |
| `entry-restart` | Restart a stopped seat on its recorded conversation, through the real membership service. D121 turns it on with the cases in [Seat restart (D121)](#seat-restart-d121). The resume of a rule-retired session whose slot was taken keeps `not_member` with reason `session_retired` (case `retired-resume-slot-taken`, D112). | seat-restart WP06 |
| `entry-repo-unknown` | Refuse an unpublished repo before recording a seat. | WP06 |
| `entry-foreign-directory` | Refuse an existing unmarked checkout. | WP06 |
| `entry-live-adoption` | Refuse a live adopted identity. | WP04 |
| `entry-adopt-attended` | Adopt a hand-joined conversation on an attended seat. Parked: D121 moved this case out of `entry-restart`. | agent-bus#338 |
| `entry-live-new` | Refuse a new start while the seat's conversation is live. | WP06 |
| `entry-attended-preflight` | Reject JSON and noninteractive starts before reservation. | WP04 |
| `entry-question-access` | Only the operator and bound session can read the seat. | WP10 |
| `entry-question-busy` | Questions respect the same authenticated lockout as status. | WP10 |
| `entry-seated-mismatch` | Refuse the wrong existing path on a bound seat. | WP06 |
| `entry-terminal-required` | Return the exact remedy when stdin or stdout is not a terminal. | WP04 |
| `entry-admission` | Count reservations and late redemptions against the role limit; a retained slot is never compared with it; a role removed from the policy is full with no holder; a role with limit 2 admits two holders and no third; the late-redemption command names the returned seat (admin settings, D112). | WP07 of the admin settings mission |

## Seat restart (D121)

`entry-restart` runs the fixed test `TestSeatRestartUsesMissionB` in
`internal/membership`, which seat-restart WP06 writes. Each case is one subtest.
The second column names the package that builds the behaviour and proves it
with its own unit test first.

| Case | What the test asserts | Behaviour owner |
|---|---|---|
| `killed-lease-live` | A provider killed while its lease is live: after two absent probes the start releases the launch, the session is away, not gone, the same delivery is still leased to the same session, and the resumed join keeps the session id with the incarnation raised by one. | WP02, WP05 |
| `away` | An away session resumes through the launch-bound join with `disposition` `resume`. | WP03 |
| `within-window` | A session retired by rule under seven days ago resumes. | WP03 |
| `past-window` | A rule retirement past the window gives `disposition` `fresh`: a new conversation on the same seat and `identity_resumed` false. | WP03 |
| `removed` | A deliberate removal gives `disposition` `fresh`. | WP03 |
| `revoked-replaced` | A revoked base with an unrevoked agent registered for the seat's machine and provider is refused `not_member` with `disposition` `fresh` and that agent in `replacement_agents`. Nothing is reserved or replaced by the server. The CLI's check of the launch account is `internal/cli` `TestStartSeatModeDecision`. | post-merge fix |
| `revoked` | A revoked base with no replacement is refused `unauthenticated` with `disposition` `recover`; `next_step.command` is the operator's identity issue command. | WP03 |
| `stale-pins` | A launch, epoch or session pin mismatch refuses `state_conflict` and releases nothing. | WP02 |
| `fresh-no-overwrite` | A `seat.configure` whose `expected_conversation` differs is refused `state_conflict`, reason `conversation_changed`, and the seat keeps the newer conversation. | WP03 |
| `retired-resume-slot-taken` | A rule-retired session whose slot was taken is refused `not_member`, reason `session_retired`, with no disposition. | WP03 |
| `release-to-away` | A `session.stop` with `release` `restart` leaves the live session away with its claims held and no stale lease deadline key. The same stop without `release` still makes it gone. | WP02 |

`release-to-away` is here, not in slice-1 `session-away.json`, because that
suite's actions cannot configure a seat or reserve a launch.

The attach half of D121 is in slice-1
[`cli-attach.json`](../slice-1-contracts/contract-tests.md): `attach-resume-launch-first`
and `attach-reconnect-current-binding`.

## Seat adoption (D122)

File `vectors/seat-adoption.json`, surface `cli`, no setup. D122 adds eight
active vectors. Each runs one fixed test through `seat_entry_check`, with one
subtest per named case. The owning work package of mission
seat-adoption-01MAHM91 writes the test and removes its "Expected red" sentence.

| Vector | What the test asserts | Driver | Behaviour owner |
|---|---|---|---|
| `adopt-session-credential` | The adopted session is authenticated by its real bearer in `Agent-Bus-Session-Authorization`: a digest, a missing or second value, and a base, operator or other session's bearer are all `unauthenticated`; no receipt is served before the subject passes; an away session is not revived; failure counters clear only after both credentials pass. | `internal/api` `TestSeatAdoptSessionCredential` | WP02. Expected red until WP02. |
| `adopt-format` | The adoption format step migrates, reopens and restores from the pre-migration snapshot; a corrupt seat stops it. The format number is provisional (lead ruling m-yx340ybl69mlptj1qt4co2ehx8) and the vector never names it. | `internal/storage/migrate` `TestFormatAdoptMigrateReopenRestore` | WP03. Expected red until WP03. |
| `adopt-server` | `seat.adopt` records the mark and moves the credential only on the exit proof: pending and moved for away and gone sessions, a live session recorded or refused with the flag, every ownership refusal, the workspace refusal over HTTP 409, checks before writes, a secret-free replay, the monotonic mark, the pinned seat, removal, the deferred form, and `seat.configure`'s `if_conversation`. | `internal/membership` `TestSeatAdoptServer` | WP04. Expected red until WP04. |
| `adopt-restart` | Starting an adopted seat: departure answers first for a marked seat and an unmarked seat keeps D121's plain `not_member` (lead ruling m-ca2lecsvexxvf86hi0odusjpbg); the `source` guard refuses `could_not_check` with reason `provider_exit_unconfirmed`, check-only too; a `seat` mark resumes the same session and the first launch-bound join clears it. | `internal/membership` `TestAdoptedSeatRestart` | WP05. Expected red until WP05. |
| `adopt-client` | The client stages before it sends, promotes only a verified `moved`, drops only on a verified `unchanged`, keeps the candidate on anything inconclusive, screens every reply for secrets, and reconciles a lost reply, a `401` and each interrupted publication state. | `internal/cli` `TestSeatAdoptClient` | WP06. Expected red until WP06. |
| `adopt-recovery-start` | `attempt replay` and `attempt discard` hand a `seat.adopt` to the seat flow, and `start --seat` finishes a pending adoption: live refused, the guard names `--provider-exited`, the deferred move and its lost reply, fresh on departure, and the flag refused on any other seat. | `internal/cli` `TestAdoptRecoveryAndStart` | WP08. Expected red until WP08. |
| `adopt-seat-add` | `seat add --conversation`: moved and pending results, the argument refusals, a clean state after an initial refusal, the same answer on a rerun, another conversation refused, a legacy checkpoint, the interleaved profile refused by `if_conversation`, and the wake file published only after acceptance. | `internal/install` `TestSeatAddAdoption` | WP07. Expected red until WP07. |
| `adopt-secret-scan` | No response, receipt, client attempt, checkpoint, log or rendered output holds the source bearer, the replacement, the post-join bearer or a SHA-256 of one; after the credential step only the seat's launch profile holds a usable credential. | `internal/api` `TestAdoptionSecretScan` | WP09. Expected red until WP09. |
| `adopt-wire-codes` | Parked. One literal reply for each `seat.adopt` code (`ok`, `session_live`, `workspace_mismatch`, `state_conflict`, `not_found`, `busy`) and `seat add`'s `workspace_missing`, so the validator's code coverage holds. It is not a behaviour test. | none | parked |

`entry-adopt-attended` stays parked: attended adoption (agent-bus#330) is
unchanged by D122.
