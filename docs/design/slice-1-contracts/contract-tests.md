# Slice-1 contract tests

Hand-maintained index of the vector files (it has no generator; edit it with the vectors). One
black-box test per vector: run its setup fixture, then its steps, with the rules in
[the README](README.md). `scripts/control_suite/test_validate_slice1.py` checks that every vector id
has exactly one row here. A test passes when every step's expectation holds.
`ci: false` marks a fault rehearsal that needs the fault injector named in its steps.

## HTTP rules shared by every route

File `vectors/http-common.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `hc-unknown-route` | Unknown route carrying a secret marker is 404 http.unresolved and echoes nothing | `not_found` | CS-RV3, CS-HTTP |
| `hc-method` | Known path with an unsupported method is 405 with Allow | `method_not_allowed` | CS-HTTP |
| `hc-unknown-member` | Unknown request member is request_invalid without its name | `request_invalid` | CS-DEC |
| `hc-duplicate-member` | Duplicate member is request_invalid | `request_invalid` | CS-DEC |
| `hc-case-folded` | Case-folded member name is request_invalid | `request_invalid` | CS-DEC |
| `hc-missing-member` | Missing required member names its pointer | `request_invalid` | CS-DEC |
| `hc-wrong-type-version` | Wrong-type schema_version is request_invalid | `request_invalid` | CS-DEC |
| `hc-version` | Unsupported schema_version is version_unsupported | `version_unsupported` | CS-VER |
| `hc-not-json` | Body that is not JSON | `request_invalid` | CS-DEC |
| `hc-no-key` | Write without Idempotency-Key | `request_invalid` | CS-RK |
| `hc-too-large` | Request over 262144 bytes is refused before decoding | `request_too_large` | CS-DEC |
| `hc-wrong-bearer` | Unknown bearer is 401 unauthenticated with WWW-Authenticate | `unauthenticated` | CS-HTTP, CS-SEC |
| `hc-no-bearer` | Missing Authorization is 401 unauthenticated | `unauthenticated` | CS-HTTP |
| `hc-get-params` | GET query rules: an unknown parameter and a repeated one | `request_invalid` | CS-DEC |
| `hc-bearer-kind` | A valid bearer of the wrong kind is 403 forbidden naming the kind needed | `forbidden`, `unauthenticated` | CS-HTTP |
| `hc-unknown-kind` | A kind outside the schema's list is a format error with no kind list | `request_invalid` | CS-DEC, kinds |
| `hc-health` | Health reads need no credential | `ok` | TD-API |

## Registration keys and bare-agent registration

File `vectors/identity.json`, surface `http`, setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `id-issue-forbidden` | A non-operator cannot issue a registration key | `forbidden` | TD-identity |
| `id-register-replay` | Register replay returns the original agent; changed intent is retry_key_reused | `ok`, `retry_key_reused`, `unauthenticated` | CS-RK, R4 |
| `id-wrong-secret` | Wrong registration secret is 401 unauthenticated, never forbidden (required vector 7) | `unauthenticated` | CS-RV7, rule-d |
| `id-revoke-registration-key` | A registration key is revoked by id: later registrations and receipt replays with it are refused | `ok`, `unauthenticated`, `unchanged` | TD-identity, XV-04 |

## Policy plan and publish

File `vectors/governance.json`, surface `http`, setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `gov-plan-unknown-project` | Plan for an unknown project | `not_found` | TD-governance |
| `gov-plan-forbidden` | Plan needs the operator credential | `forbidden` | TD-governance |
| `gov-forbidden-first` | Bearer kind is checked before the body is decoded | `forbidden` | TD-governance, CS-HTTP |
| `gov-duplicate-role` | Two export entries for one role | `request_invalid` | TD-governance |
| `gov-export-invalid` | Invalid export names the member | `request_invalid` | TD-governance |
| `gov-publish-stale` | Publish with a digest that is not the recompiled one | `approval_stale` | TD-governance |
| `gov-publish-revision` | Publish with a stale expected revision | `state_conflict` | TD-governance |
| `gov-publish-second` | Slice 1 publishes one revision per project | `unsupported` | SLICE-LIMIT |
| `gov-publish-unknown` | Publish for an unknown project | `not_found` | TD-governance |
| `gov-publish-forbidden` | Publish needs the operator credential | `forbidden` | TD-governance |
| `gov-publish-key-reuse` | Publish key reused with a changed intent | `unsupported`, `ok`, `retry_key_reused` | CS-RK |

## Project configuration and join approval

File `vectors/project.json`, surface `http`, setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `prj-create-unchanged` | Creating an existing project is unchanged | `unchanged` | CS-STATUS3 |
| `prj-approve-unknown` | Approving an unknown intent | `not_found` | SM-join |
| `prj-approve-wrong-state` | Approving an intent that is not awaiting approval | `ok`, `state_conflict` | SM-join |
| `prj-forbidden` | Only the operator configures projects | `forbidden` | TD-governance |
| `prj-key-reuse` | Same key, different project | `ok`, `retry_key_reused` | CS-RK |

## Controller-driven join flow, acknowledgement and mint guards

File `vectors/join.json`, surface `http`, setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `join-menu` | Join with no parameters returns the numbered menu and an available agent | `ok` | SM-join, SEM-5 |
| `join-stale-choice` | A menu choice runs verbatim, bound to its conversation and issuing intent; a choice from a superseded menu returns the current intent | `ok`, `choice_required` | SM-join, D6-L-01 |
| `join-bad-params` | Unknown role falls back to the menu with a warning, never a bare refusal | `ok` | SM-join |
| `join-role-only` | role without project is request_invalid | `request_invalid` | SM-join |
| `join-replay` | Join replay with the same key returns the original intent | `ok`, `retry_key_reused` | CS-RK |
| `join-approval-gate` | Lead role needs an operator approval bound to this intent before mint | `ok`, `choice_required`, `unchanged`, `state_conflict` | SM-join, mint-guard-2 |
| `join-ack-unknown` | Acknowledging an unknown intent | `not_found` | SM-join |
| `join-slot-full` | Mint guard: the role's limit is reached after the choice was presented | `ok`, `choice_required` | mint-guard-3, SM-join |
| `join-live-conflict` | Joining again while the conversation's session is live | `ok`, `state_conflict` | SM-session |
| `join-superseded` | A newer join from the same conversation for another scope supersedes the intent | `ok`, `state_conflict` | SM-join |
| `join-launch-and-scope` | launch_id together with project and role | `request_invalid` | SM-join, CS-DEC |
| `join-one-live-session` | A conversation holds at most one live session, in any scope | `ok`, `state_conflict` | SM-session |
| `join-unknown-launch` | Join carrying an unknown launch id | `not_found` | SM-join, launch-binding |
| `join-launch-wrong-principal` | A launch binds only the seat machine principal holding the child-private launch proof | `ok`, `state_conflict` | TD-membership, SM-join, s1 |

## Session refresh, status and removal

File `vectors/session.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `ses-refresh` | Refresh renews the lease and sets presence | `ok` | SEM-1, SM-session |
| `ses-status` | Status lists the project's live sessions in id order | `ok` | SEM-7, TD-membership |
| `ses-status-unknown` | Status of an unknown project | `not_found` | CS-STATUS4 |
| `ses-status-other` | Status of a project the caller is not a member of | `ok`, `not_member` | TD-membership |
| `ses-remove` | Destructive removal: preview then result (required vector 2) | `ok`, `unchanged`, `not_member` | CS-RV2, rule-a, SM-session |
| `ses-remove-preview-bound` | A confirmed removal is bound to its preview: a changed effect set is approval_stale and nothing changes | `ok`, `approval_stale` | CS-RV2, TD-membership, XV-18 |
| `ses-remove-forbidden` | Removal needs the remove grant | `forbidden` | TD-membership |
| `ses-remove-unknown` | Removing an unknown session | `not_found` | TD-membership |
| `ses-remove-dry-key` | A dry run carries no Idempotency-Key | `request_invalid` | CS-RK |

## Leases, gone, rejoin with continuity, retirement and freshness

File `vectors/lease-expiry.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `lx-gone` | A session whose lease is not renewed goes gone by rule | `ok`, `session_expired` | SEM-1, SM-session, E12 |
| `lx-rejoin` | Rejoin from gone with continuity returns the same session, next incarnation | `state_conflict`, `ok`, `unauthenticated` | SM-session, continuity |
| `lx-retired` | Stale-session expiry: gone longer than the retirement window gives retired; history kept | `ok`, `not_member` | SEM-7, SM-session |
| `lx-wake-stale` | Presence without fresh wake readiness is not eligible | `ok` | SEM-5, wake-health |
| `lx-begin-before-expiry` | A begin just before lease expiry renews the lease (V-g) | `ok` | V-g, E9 |
| `lx-expired-before-sweep` | A session whose lease deadline has passed is gone at authorization even before the expiry rule is applied; it cannot renew itself | `session_expired` | SM-session, session_lease, XV-15 |
| `lx-lead-reads-renew` | A lead that only reads stays live: a read and a held long poll renew its lease (no heartbeat, no write) | `ok` | SM-session, session_lease, FR-01 |

## Send, read, acknowledge, reply and kinds

File `vectors/messaging.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `msg-send-read-ack` | Send, read without consuming, acknowledge by id | `ok`, `unchanged` | SEM-2, E3, E7, E8, D1, D2 |
| `msg-read-pages` | message read pages with a non-consuming after token, so a later delivery is reachable while earlier ones stay pending | `ok` | TD-messaging, ARCH-10 |
| `msg-synonym` | blocked is accepted as blocker with a warning | `ok` | SEM-6, kinds |
| `msg-kind-request` | A request cannot be sent with message send | `request_invalid` | SEM-6, kinds |
| `msg-kind-reply` | A reply cannot be sent with message send | `request_invalid` | SEM-6, kinds |
| `msg-kind-program` | A program kind in a project conversation | `request_invalid` | SEM-6, kinds |
| `msg-recipient-unknown` | Unknown recipient session or role; a refused send writes nothing | `recipient_unknown` | TD-messaging, E2 |
| `msg-self` | Addressing oneself | `request_invalid` | TD-messaging |
| `msg-role` | Role address resolves to its live sessions; a vacant role is role_vacant | `ok`, `role_vacant` | TD-messaging |
| `msg-forbidden` | Sending needs the send grant | `forbidden` | TD-messaging |
| `msg-not-member` | A removed session's bearer is not_member | `ok`, `not_member` | SM-session, TD-identity |
| `msg-expired` | A gone session's bearer is session_expired | `session_expired` | SM-session |
| `msg-replay` | Same key and intent replays the original (A1, V-a1 on the wire) | `ok` | A1, V-a1, R1, R4 |
| `msg-key-changed` | Same key, changed content: retry_key_reused, no effect (case D, V-d) | `ok`, `retry_key_reused` | D, V-d, R4 |
| `msg-key-other-op` | A send key reused for session refresh (V-e) | `ok`, `retry_key_reused` | V-e, R4 |
| `msg-filtered-read` | A filtered read leaves earlier messages deliverable (case B, V-b) | `ok`, `unchanged` | B, V-b, R2, SEM-2 |
| `msg-wait-empty` | A bounded wait on an empty inbox returns ok and empty after the wait | `ok` | E5, CS-STREAMS |
| `msg-limit` | Limit and more | `ok` | TD-messaging |
| `msg-ack-work` | A work request is not acknowledged with message ack | `ok`, `state_conflict` | D2, SEM-3 |
| `msg-ack-other` | Acknowledging someone else's delivery | `ok`, `not_found` | D2 |
| `msg-reply` | Discussion reply goes to the original's author | `ok` | SEM-6, kinds |
| `msg-reply-work` | message reply naming a work request is refused; only work finish discharges | `ok`, `reply_target_invalid` | SEM-3, SEM-6, R3 |
| `msg-reply-not-addressed` | Replying to a message not addressed to the caller | `ok`, `reply_target_invalid` | kinds |
| `msg-reply-no-respond` | Replying needs the respond grant | `ok`, `forbidden` | TD-messaging, kinds |
| `msg-reorder` | Recipient order is not part of the intent: a reordered retry replays | `ok` | CS-RK, R4, V-d |
| `msg-delivery-other-project` | A roster grant in another project shows nothing here | `ok`, `not_found` | TD-messaging |
| `msg-held-read` | A held read is reauthorized before it releases anything | `session_expired`, `ok` | SEM-2, TD-api |
| `msg-plan` | message plan names the one kind and command per intent | `ok`, `request_invalid` | SEM-6, kinds |
| `msg-delivery-hidden` | Delivery records are visible only to parties | `ok`, `not_found` | TD-messaging |
| `msg-recipient-project-scope` | Role and session addresses resolve only inside the sender's own project | `ok`, `role_vacant`, `recipient_unknown` | TD-messaging, kinds, RF-16 |
| `msg-delivery-party-view` | message.delivery shows a non-party roster reader the receipt metadata only; the sender sees the body | `ok` | TD-messaging, XV-07, ARCH-02 |

## Assignment, begin, finish, obligations and stall detection

File `vectors/work.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `work-happy` | Assign, begin, progress, finish: the obligation closes once (E9-E11) | `ok`, `state_conflict` | SEM-3, E9, E10, E11, O1, O2, D3, D4, R3 |
| `work-two-open` | Finishing one request leaves the other open | `ok` | SEM-3, O2 |
| `work-guards` | Begin and finish guards | `ok`, `state_conflict`, `forbidden`, `unchanged`, `not_found` | O2, D3 |
| `work-assign-guards` | Assignment authority and target | `forbidden`, `recipient_unknown`, `state_conflict` | O1, SEM-5 |
| `work-assign-not-ready` | Revalidation at publish: negative wake readiness | `state_conflict`, `ok` | SEM-5, O1, wake-health |
| `work-capacity` | Capacity: open obligations against the role's capacity | `ok`, `state_conflict` | SEM-5 |
| `work-not-begun-alert` | Stall detection: work not begun raises one alert per episode | `ok` | SEM-4, stall-detection |
| `work-stalled-resume` | Holder gone during begun work: stalled, alert, resume by the same conversation (C3) | `ok`, `state_conflict` | C3, D6, D7, E12, SEM-4, SEM-1, ARCH-07 |
| `work-stalled-finish` | Finish from stalled needs the recovered result's evidence (D8) | `ok`, `state_conflict` | C3, D8, XV-16 |
| `work-remove-holder` | Removing a session that holds a claim moves the claim to stalled in the same transaction (round 3 rule 5) | `ok`, `not_found` | rule-5, D6, CS-RV2 |
| `work-force-cancel` | A forced cancel withdraws a stalled claim for good and records the effect as unknown (C3, D10, O6) | `ok`, `state_conflict`, `forbidden`, `not_found` | C3, D10, O6, rule-5 |
| `work-reconcile-destination` | A destination retry needs the delivery's own effect key, and the destination applies the effect once | `ok`, `state_conflict` | D9, R4, XV-16 |
| `work-reconcile` | Requeue a stalled claim only with evidence from the holder (D9) | `ok`, `state_conflict`, `forbidden`, `not_found` | D9, E14, R4 |
| `work-assign-lead-only` | Only the project's lead assigns, never to itself; an assign grant alone is forbidden | `ok`, `forbidden`, `request_invalid` | TD-messaging, lead, ARCH-08, XV-06 |
| `work-successor-lead` | A successor lead lists and force-cancels work orphaned by its requester and assignee, and receives the alert raised while no lead was live | `ok` | SM-obligation, lead, ARCH-09, XV-14 |
| `work-lead-rejoin-alert` | A lead returning from a lapse by continuity rejoin receives the stall alert raised while it was gone | `ok` | SM-obligation, lead, FR-01, ARCH-09, D6-L-20, XV-33 |

## The lead roster and the assignment eligibility rule

File `vectors/roster.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `roster-eligible` | One eligible worker with its facts | `ok` | SEM-5, lead-roster |
| `roster-available` | Available agents are listed separately and are not assignable | `ok` | SEM-5, available-agents |
| `roster-requirement` | A requirement the lead names excludes non-matching candidates | `ok` | SEM-5 |
| `roster-guards` | Roster authority and role | `forbidden`, `not_found` | SEM-5 |

## Seats: configure, start, report, pause, status

File `vectors/seat.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `seat-configure` | Configure, repeat, conflict, unsupported pairs and removal | `ok`, `unchanged`, `state_conflict`, `unsupported`, `not_found`, `forbidden` | SM-seat, seams |
| `seat-decisions` | A start that needs a decision first is choice_required, and nothing is reserved | `ok`, `choice_required` | SM-seat, launch-binding, workspace |
| `seat-workspace-approval` | The workspace choice is executable: approving the vacant seat's first workspace lets the next start reserve | `ok`, `choice_required`, `state_conflict` | SM-seat, workspace, D6-L-03, XV-13 |
| `seat-overlap` | Overlapping start while starting: busy, never unchanged (required vector 6 on the wire, case E) | `ok`, `busy`, `state_conflict` | CS-RV6, rule-c, E, SM-seat |
| `seat-late-dispatch` | Late dispatch after the join deadline: uncertain until one report proves both facts | `ok`, `could_not_check`, `busy` | E, rule-1, SM-seat, V-c2 |
| `seat-report-guards` | Report and pause guards | `not_found`, `ok`, `state_conflict`, `request_invalid`, `forbidden`, `unsupported` | SM-seat, CS-DEC |
| `seat-stale-launch-ack` | A delayed acknowledgement for a released launch never binds the seat's replacement launch | `ok`, `state_conflict` | SM-seat, launch-binding, ARCH-05, XV-10 |

## A seat-launched worker: readiness, hold epochs and case G

File `vectors/seat-ready.json`, surface `http`, setup `seated`.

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

File `vectors/handover.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `ho-case-f` | Assign, handover, begin, finish: a handover never consumes (case F) | `ok`, `busy`, `state_conflict` | F, H1, H2, D3, E6, R2 |
| `ho-guards` | Claim and confirm guards | `ok`, `not_found`, `lease_not_held`, `forbidden` | H1, H2 |
| `ho-uncertain` | A handover lease that ends unconfirmed: uncertain, alert, session untouched (H3, H4, E13, C2) | `ok`, `state_conflict` | H3, H4, E13, E14, C2, SEM-4 |
| `ho-retry-same-key` | Handover retried under the same effect key; the provider applies one effect (V-i, H5) | `ok`, `state_conflict`, `lease_not_held` | V-i, H5, R4, C2 |
| `ho-reconcile-scope` | Only the recipient or the lead of the delivery's project may reconcile it | `ok`, `forbidden` | H4, H5, rule-7 |

## Wake readiness observations keyed by observation id

File `vectors/observation.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `obs-replay` | Replay by observation id; changed content is retry_key_reused | `ok`, `retry_key_reused` | E5, CS-RK |
| `obs-older` | A delayed older observation never overwrites a newer one (V-f) | `ok` | V-f, E5 |
| `obs-forbidden` | Observations need the observe grant | `forbidden` | TD-status |

## Leave and base-credential revocation stall held claims in the same transaction

File `vectors/departures.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `dep-leave` | session leave: left, access revoked, mail kept, held claim stalled (round 3 rule 5) | `ok`, `not_member` | rule-5, D6, SM-session |
| `dep-revoke` | identity revoke: every session of the agent retires and its claims stall | `ok`, `forbidden`, `unchanged`, `not_found`, `not_member`, `unauthenticated` | rule-5, D6, TD-identity |

## The command line: grammar, streams, attempts, transport and pass-through

File `vectors/cli.json`, surface `cli`, setup `team_cli`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `cli-unknown-command` | Unknown command carrying a secret marker (required vector 3) | `usage_invalid` | CS-RV3, CS-SEC |
| `cli-unknown-option` | An option the command does not accept is usage_invalid | `usage_invalid` | CS-FLAGS |
| `cli-option-first` | No option is accepted before the command | `usage_invalid` | CS-FLAGS |
| `cli-send-any-order` | Options in any order after the command; one envelope on stdout | `ok` | CS-FLAGS, CS-STREAMS |
| `cli-lost-reply` | Lost reply to a send, then --attempt settles it (A1, required vector 4 base) | `outcome_unknown`, `ok` | A1, CS-RV4, rule-b, E4 |
| `cli-replay-not-ok` | Replay after lost membership stays pending; a new membership of the conversation never replays the saved result (required vector 1, A2) | `outcome_unknown`, `forbidden`, `busy`, `internal_error`, `not_member`, `ok` | CS-RV1, A2, rule-b, V-a2, XV-01, ARCH-02 |
| `cli-lost-finish` | Lost reply to work finish: the replay returns the one reply (A3) | `ok`, `outcome_unknown` | A3, SEM-3, R3 |
| `cli-first-uncertain` | A first response that is uncertain keeps the attempt (round 3 rule 2) | `internal_error`, `ok` | rule-2, rule-b |
| `cli-discard` | An unknown attempt ends only by an explicit local discard | `outcome_unknown`, `usage_invalid`, `ok` | rule-b, attempt |
| `cli-retry-key-file` | Caller-supplied keys come from owner-only files | `ok`, `retry_key_reused`, `unsafe_location` | CS-RK, CS-SEC |
| `cli-unusable-reply` | Unusable replies to a sent write are outcome_unknown (required vector 4) | `outcome_unknown`, `ok` | CS-RV4, CS-TRANSPORT |
| `cli-read-transport` | A read keeps its specific transport code | `redirect_refused`, `response_too_large`, `response_invalid`, `bus_unreachable` | CS-TRANSPORT |
| `cli-proxy` | The bearer transport ignores proxy settings | `ok` | TD-cli-proxy, bearer-transport, CS-SEC |
| `cli-insecure-endpoint` | An origin that fails the pinned trust root gets no credential | `insecure_endpoint` | CS-SEC, bearer-transport |
| `cli-credential-missing` | No credential for the command | `credential_missing` | CS-CAT |
| `cli-root-not-found` | --root naming no bus root | `root_not_found` | CS-STATUS4, CS-contradiction-5 |
| `cli-remove-confirm` | Destructive removal needs --confirm without a terminal (required vector 2 on the CLI) | `confirmation_required`, `ok` | CS-RV2, CS-STREAMS |
| `cli-remove-unknown-effect` | Uncertain removal repeats every preview entry, reporting the one it cannot verify as unknown (required vector 5, rule a) | `outcome_unknown`, `ok` | CS-RV5, rule-a |
| `cli-register-wrong` | Wrong registration secret is unauthenticated end to end (required vector 7, rule d) | `unauthenticated` | CS-RV7, rule-d |
| `cli-interrupted` | Interrupted before any request is sent | `interrupted` | CS-EXIT |
| `cli-restart-in-flight` | A send held across a server restart never committed; the retry commits once (C1) | `outcome_unknown`, `ok` | C1, V-c1, R1 |
| `cli-kill-after-send` | Client killed after the server committed; the attempt file survives (V-j, CI part) | `ok` | V-j, E1, durable-publication |
| `cli-lost-begin` | A lost begin reply, then expiry: the replay returns the historical grant and the current claim; the rejoin and the replay run through the CLI | `ok`, `outcome_unknown`, `session_expired` | rule-b, D6, start-replay, D6-L-04, XV-08, XV-01 |
| `cli-root-read` | --root reads the endpoint file and reaches the restarted server when the default connection is unusable | `ok` | TD-store-1, endpoint |
| `cli-stdout-closed` | No envelope can be written: exit 1 | none | CS-EXIT |
| `cli-two-stdin` | Two options cannot both read stdin | `usage_invalid` | CS-FLAGS |
| `cli-root-mismatch` | --root to an endpoint whose origin, hat or trust root differ from the credential's refuses before sending | `ok`, `insecure_endpoint` | TD-cli, CS-SEC, s5 |
| `cli-join-lost-first-reply` | A lost first join reply is recovered: the prospective session secret was durable before the request was sent | `ok`, `outcome_unknown` | TD-cli, rule-b, ARCH-06, XV-09 |
| `cli-bearer-bound` | Changing the client configuration never redirects a stored bearer: another origin or trust root is refused before any request | `ok`, `insecure_endpoint` | TD-cli, CS-SEC, bearer-transport, XV-05 |
| `cli-invalid-success-receipt` | An ok envelope whose data fails the operation's result schema never settles a write | `outcome_unknown`, `ok` | TD-cli, rule-b, XV-17 |

## Local commands: controller configure and run, install configure

File `vectors/cli-local.json`, surface `cli`, setup `root`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `cl-configure` | controller configure: unchanged, conflict, unsafe root | `unchanged`, `ok`, `state_conflict`, `unsafe_location`, `usage_invalid` | CS-STATUS3 |
| `cl-run` | controller run: second opener, missing root, clean stop | `busy`, `root_not_found`, `usage_invalid`, `ok` | TD-store-1, reopen |
| `cl-install` | install configure: unchanged and unsafe configuration directory | `unchanged`, `unsafe_location`, `usage_invalid` | CS-STATUS3 |

## agent-bus start, the terminal backend and the per-conversation wake channel

File `vectors/cli-start.json`, surface `cli`, setup `team_cli`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `start-happy` | start --new launches with attach, binds by launch id and conversation, returns once ready | `ok` | SM-seat, launch-binding, controller-driven-launch, session-titles, workspace, attach |
| `start-launch-boundary` | The launched child runs in its own account: it joins as the worker and holds no operator credential | `ok`, `credential_missing` | TD-lifecycle, launch-binding, ARCH-01, XV-02 |
| `start-launch-account-required` | A start without a separate launch account is refused before any reservation or dispatch | `ok`, `unsafe_location` | TD-lifecycle, ARCH-01, XV-02 |
| `start-wake-hint` | A pending message wakes the attached conversation, is recorded, and stays pending (E5) | `ok` | E5, attach, SEM-2, R2 |
| `start-attach-restart` | Restarting only attach before the lease ends reconnects the same session and hints pending mail without minting another | `ok` | SM-seat, attach, ARCH-03, XV-12 |
| `start-attach-restart-expired` | Restarting attach after the lease ended rejoins the gone session with continuity and hints pending mail | `ok` | SM-seat, attach, ARCH-03, XV-12 |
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
| `start-channel-unconfirmed` | A launched conversation whose wake channel is not enabled and consented never makes the seat ready | `ok`, `could_not_check` | TD-launcher, TD-wake, SM-seat, s2 |
| `start-consent-pending` | A provider waiting at its channel consent prompt makes start return a typed operator choice, not a silent wait | `ok`, `choice_required` | SM-seat, channel, D6-L-13 |
| `start-ack-out-of-band` | An acknowledgement made outside the channel (no channel nonce) never certifies wake readiness | `ok`, `could_not_check` | SM-seat, channel, ARCH-04, XV-11 |
| `start-hint-held` | An operator hold suppresses the wake hint; the delivery stays pending and is hinted after release | `ok` | TD-wake, SM-seat, E5, s3 |
| `start-attempt-competing` | A competing start whose reply was lost never dispatches the other start's launch | `ok`, `outcome_unknown`, `busy` | CS-RV6, SM-seat, rule-c, s4 |

## Persisted-record vectors (server stopped before every store assertion)

File `vectors/store.json`, surface `store`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `st-a1` | V-a1: one message, one delivery, one reservation after a replay | `ok` | V-a1, A1, E3, R1 |
| `st-b` | V-b: the filtered read changed no message, delivery or cursor, but renewed the reader's lease; the cursor moved; the earlier delivery is still pending | `ok` | V-b, B, R2, FR-01 |
| `st-a2` | V-a2: a refused replay changes no record; the replay after restored access counts once | `ok`, `not_member` | V-a2, A2, rule-b |
| `st-e` | V-e: a refused refresh under a send key leaves the lease and its deadline entry as they were | `ok`, `retry_key_reused` | V-e, R4 |
| `st-c1` | V-c1: restart applies the expired rules before ready | `ok` | V-c1, C1, C2, D6, H3 |
| `st-c2` | V-c2: restart between seat reservation and dispatch | `ok`, `busy`, `could_not_check` | V-c2, E, rule-1 |
| `st-d` | V-d: the changed-content retry wrote nothing | `ok`, `retry_key_reused` | V-d, D |
| `st-f` | V-f: the newer observation is kept; the older one is only a reservation | `ok` | V-f, E5 |
| `st-g` | V-g: begin replaced the lease deadline entry | `ok` | V-g, E9 |
| `st-i` | V-i: one effect key across both claims, retried only with effect-key evidence; the epoch-2 confirmation won | `ok`, `state_conflict`, `lease_not_held` | V-i, H5 |

## Persisted seat vectors

File `vectors/store-seat.json`, surface `store`, setup `seated`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `st-h` | V-h: hold epoch after pause, release and a late report | `ok`, `state_conflict` | V-h, hold-epoch |

## Strict reopen of the store at server start

File `vectors/store-reopen.json`, surface `store`, setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `st-corrupt` | An unknown member in a record of the store's own version | `record_corrupt` | TD-store-6, reopen |
| `st-older-format` | A store at an older format | `migration_required` | TD-store-6, reopen, CS-VER |
| `st-newer-format` | A store at a newer format than the binary | `migration_required` | TD-store-6, reopen |

## Fault rehearsals that need a fault injector; not part of the per-commit CI run

File `vectors/rehearsal.json`, surface `rehearsal`, setup `team_cli`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `rh-power-loss` | V-j negative control: a send before the directory flush must fail the vector (rehearsal, not CI) | `ok` | V-j, durable-publication |
| `rh-durable-publication` | A kill between the rename and the directory flush leaves the old or the new file (rehearsal, not CI) | none | durable-publication, DM-08 |

## Fixtures

| Fixture | Extends | Establishes |
|---|---|---|
| `root` | none | A configured bus root with a running server and an operator CLI |
| `project` | `root` | Project example-project with a published policy and three registered agents |
| `team` | `project` | Lead, worker and reviewer joined; lead and worker heartbeating with fresh wake readiness |
| `team_cli` | `team` | The team fixture plus CLI state (client configuration and bearer store) for each actor |
| `seated` | `team` | The team fixture plus worker2 launched through seat example-seat, which is ready |
