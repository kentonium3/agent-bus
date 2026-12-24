# Slice-4a contract tests

Each row freezes one vector id. See [the harness rules](../slice-1-contracts/README.md#harness-and-matching-rules).
There are 41 vectors: 40 are active in CI (two declare Windows exclusions: `wake-cli-interrupted` and `wake-prefs-cli-unsafe`), and one is parked until a later work package: `entry-channel-boundary`. D126 turned on `entry-wake-questions`.

## Wake preferences

Surface `http`, default setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `wake-prefs-declare` | Explicit defaults are recorded, identical redeclaration is unchanged, and omitted values are retained and persisted. | `ok`, `unchanged`, `retry_key_reused` | FR-004, R2 |
| `wake-prefs-invalid` | Reject missing preferences, null, unknown fields, and versions outside the contract. | `request_invalid`, `version_unsupported` | FR-004, CS-HTTP |
| `wake-prefs-pipeline` | Validate route method, request limit, bearer kind, and the required retry key. | `method_not_allowed`, `unauthenticated`, `forbidden`, `request_invalid`, `request_too_large` | FR-004, CS-HTTP |
| `wake-prefs-busy` | The session write uses its class authentication lockout. | `unauthenticated`, `busy` | CS-HTTP |

## Wake status selectors

Surface `http`, default setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `wake-status-own` | No selector and explicit self both show own defaults, presence and readiness. | `ok`, `not_member` | FR-006, B9 |
| `wake-status-worker` | Worker may read self but cannot target a same-project peer or list the project. | `forbidden`, `not_member` | FR-006, B9 |
| `wake-status-removed-lead` | Unpublishing the lead role removes peer and project lookup authority. | `ok`, `forbidden` | FR-006, B9 |
| `wake-status-project-boundary` | A session cannot distinguish an existing foreign target from a missing session. | `not_found` | FR-006, B9 |
| `wake-status-lead` | Current lead can list the project and read a same-project peer. | `ok` | FR-006, B9 |
| `wake-status-operator` | Operator can select a session or project and receives not_found for a mismatched pair. | `ok`, `not_found`, `request_invalid` | FR-006, B9 |
| `wake-status-malformed` | Invalid ids name the field in request_invalid. | `request_invalid` | FR-006, B9 |
| `wake-status-expired` | Past the away hold, a gone caller must recover its session before reading preferences; the next step is the join command naming its conversation. | `session_expired` | FR-006, CS-HTTP, D109 |
| `wake-status-busy` | The dual-bearer read uses its shared authentication lockout. | `unauthenticated`, `busy` | CS-HTTP |

## Wake self read

Surface `http`, default setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `wake-self-own` | The caller reads its own presence and wake readiness. | `ok` | status-line, B9 |
| `wake-self-selector` | No selector exists: a live peer's session id and a missing one are refused identically. | `request_invalid` | status-line, B9 |
| `wake-self-expired` | A caller past its away hold is refused and must join again with the command naming its conversation. | `session_expired` | status-line, CS-HTTP, D109 |
| `wake-self-departed` | A caller that has left the project is refused. | `not_member` | status-line, CS-HTTP |
| `wake-self-busy` | The session read uses its agent-class authentication lockout. | `unauthenticated`, `busy` | CS-HTTP |

## Away return through the wake self read

File `vectors/lease-away.json`, surface `http`, default setup `team`. These two vectors belong to the slice-1 lease family (D109); they live here because the `wake.self` schemas do.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `lx-away-return-pure-read` | The pure wake self read returns an away session in place: same session, incarnation and credential (risk: a pure read cannot resume). | `ok` | status-line, SM-session, D109 |
| `lx-away-overdue-pure-read` | A pure read that meets an overdue stored-live row applies every due transition first, each at its own time (risk: an overdue live row is misjudged, or retirement is dated from the request). | `ok`, `session_expired` | status-line, SM-session, D109 |

## Wake commands and CLI transport

Surface `cli`, default setup `team_cli`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `wake-status-cli` | The session CLI returns the same own-status envelope; a missing `--root` is refused. | `ok`, `usage_invalid`, `root_not_found` | FR-006 |
| `wake-status-cli-credential` | An unprovisioned conversation cannot read wake status. | `credential_missing` | FR-006, CS-HTTP |
| `wake-status-cli-internal-error` | The CLI renders the server internal_error as uncertain. | `internal_error` | CS-HTTP |
| `wake-status-cli-transport` | An unkeyed status read reports invalid, redirected, oversized, and unreachable replies. | `response_invalid`, `redirect_refused`, `response_too_large`, `bus_unreachable` | CS-HTTP |
| `wake-prefs-cli` | The session CLI can declare a preference using the keyed write; a missing `--root` is refused. | `ok`, `root_not_found` | FR-004 |
| `wake-prefs-cli-uncertain` | A lost keyed-write reply provides its durable attempt reference. | `outcome_unknown` | FR-004, CS-RETRY |
| `wake-status-cli-trust` | An untrusted endpoint receives no wake status request. | `insecure_endpoint` | CS-HTTP |
| `wake-prefs-cli-unsafe` | The write refuses an unsafe retry-key file through the standard CLI path. | `unsafe_location` | CS-RETRY |
| `wake-cli-interrupted` | The shared CLI cancellation path emits interrupted before any request. | `interrupted` | CS-HTTP |
| `wake-status-ack-needs-action` | While `attach` waits on an unfinished acknowledgement that nobody is working on, it sends one notification with the replay command, and the status read reports `needs_action`, the deadline and the same command. The relay counts no bus request across the read. The notification stream is marked before the acknowledgement is sent, so exactly one frame is expected. The `saving` state is `wake-status-ack-saving` in [slice 4](../slice-4-contracts/contract-tests.md#attach-waits-on-an-unfinished-acknowledgement). | `acknowledgement_unsettled`, `outcome_unknown` | D113 |
| `wake-status-ack-record-corrupt` | A malformed wait file beside a running `attach` is reported as a corrupt record with `data.role` `attach`, never as no wait. | `record_corrupt` | D113 |

## Wake notifications

Surface `cli`, default setup `wake-notify-channel`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `wake-notify-default-progress` | An unconfigured channel hints role-addressed progress. | `ok` | FR-005 |
| `wake-notify-group-policy` | Group progress is suppressed while group question, blocker and direct progress are hinted. | `ok` | FR-005 |
| `wake-notify-muted` | Muting suppresses a pending direct delivery and re-enabling hints it. | `ok` | FR-005 |
| `wake-notify-cached-on` | A transient read failure keeps cached direct and group preferences. | `ok` | FR-005, R4 |
| `wake-notify-no-cache` | A newly bound channel fails closed and later hints the same pending delivery. | `ok` | FR-005, R4 |
| `wake-notify-cached-off` | A transient read failure preserves a mute until a successful read observes re-enable. | `ok` | FR-005, R4 |
| `wake-program-event` | The exact program frames honor revocation and wake preferences, and a stale notice yields a generic hint. Uses `wake-program-channel`. | `ok` | FR-008, D86, NFR-001, NFR-002 |

## Seat entry point (D110)

| Vector | What the test asserts | Behaviour owner |
|---|---|---|
| `entry-attach-pointers` | Keep repo paths outside acknowledged text. | WP03 |
| `entry-wake-questions` | Relay decisions without an agent answer path. D126 turns it on. | seat-questions WP05 |
| `entry-channel-boundary` | Select the boundary from the recorded provider. | WP12 |
