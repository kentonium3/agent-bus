# Slice 4 contract tests

Run `go run ./cmd/contract-test validate docs/design/slice-4-contracts` from
the repository root. There are 78 active cases on Linux and macOS. The 66
Slice 4c cases include 60 inherited cases. D74 adds five hosted transport cases.
D75 activates the five `ho-*` cases, `st-i` and `sr-claim-paused`.
Slice 4c amends `seat-configure` in place. `ho-guards` owns literal coverage of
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

## A seat-launched worker: readiness, hold epochs and case G

File `vectors/seat-ready.json`, surface `http`, setup `seated`.

Seated fixtures echo a single-use handle through the attach channel.
The raw challenge never leaves the bound attach.
Seat lifecycle tests cover valid-MAC fixed nonces, binding and rotation,
format-3 reopen, and the absence of the secret from status and request logs.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `sr-unchanged` | A verified ready seat is unchanged; both kinds of replay | `unchanged`, `ok` | rule-c, start-replay, SM-seat |
| `sr-negative-wake` | A fresh negative wake observation is channel_not_ready | `channel_not_ready` | rule-9, SM-seat |
| `sr-stale-wake` | Readiness that cannot be read fresh is could_not_check | `could_not_check` | rule-9, SM-seat |
| `sr-hold-epoch` | Every fresh pause or release advances the epoch; a late report of an older epoch is refused (V-h) | `ok`, `operator_stopped`, `state_conflict` | V-h, rule-6, hold-epoch, SM-seat |
| `sr-case-g` | Pause between the roster read and the assignment (case G) | `ok`, `state_conflict` | G, SEM-5, O1 |
| `sr-release-uncertain` | Releasing a hold while the seat is uncertain clears the hold only | `ok` | rule-6, SM-seat, release-while-uncertain |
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
| `seat-status-session-expired` | Seat status refuses an expired bearer |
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
| `hc-switch-disabled` | First-use and configured-off refusals for new and resume across both entry points and pairs, followed by re-enabled policy refusal without reservation | `ok`, `disabled`, `could_not_check` | D71 |
| `hc-switch-refused` | Admission and disable fence order, live-only and dispatch-only blockers, ordered operator choices, pause, repeated disable and an unchanged second suite | `ok`, `unchanged`, `busy`, `disabled`, `state_conflict`, `could_not_check` | D70 |
| `hc-switch-unsafe` | Unsafe feature record and program/home link substitutions, independent target owner and launch UID, redacted refusal and zero rejected-target calls | `ok`, `unsafe_location`, `could_not_check` | D71 |
| `hc-status-reopen` | Format-3 reopen preserves a terminal receipt and pending delivery. Verify omitted, on, off and degraded hosted status, disabled counter and log schemas, and CLI/HTTP parity | `ok`, `disabled`, `record_corrupt` | D70 |
| `hc-hosted-preflight` | Closed-policy refusal for CLI and raw HTTP start and resume on both pairs, with zero child and T3 invocations, plus replay, legacy evidence and terminal rejoin controls | `ok`, `unchanged`, `busy`, `state_conflict`, `could_not_check` | D71 |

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
| `hc-hosted-create-closed-control` | Both providers on the same safely enabled fixture. Release and `contractclock` CLI and authenticated HTTP start and resume produce zero new reservations, child launches and T3 calls. The ordinary tagged command makes zero hosted writes and the harness creates from the same seeded owned reservation. Historical receipt replay is checked separately | `could_not_check` | D71, D74 |

Before action registration, the 4d contract-first gate required 66 passes and
five pending `harness:hosted_create_check` results, with zero product failures
and OS exclusions. The combined candidate requires 78 passes and zero gaps,
failures and exclusions. CI retains the separately pinned format-3 baseline
of 60 passes and requires the `seat-http-pipeline` trace for steps 25–53 and
the D75 handover step evidence.

**Slice 4d known limit.** Separate CLI homes do not share local coordination.
For the same operator and retry key, both can pin the same epoch and each
create a hosted thread. The guard belongs to Slice 4e.2.
