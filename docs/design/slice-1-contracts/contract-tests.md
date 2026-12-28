# Slice-1 contract tests

This hand-maintained index lists one black-box test per vector. Run each
vector’s setup fixture, then its steps, following the rules in the README.
A test passes when every step’s expectation holds. A vector with `ci: false`
is a fault rehearsal that needs the fault injector named in its steps.

The index check in `go run ./cmd/contract-test validate` enforces exactly one
row per vector ID and requires every indexed ID to exist.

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
| `hc-bearer-kind-gone` | Past the away hold, a gone session's bearer is forbidden on an operator route and session_expired on a session route, with the join command naming its conversation. | `forbidden`, `session_expired` | CS-HTTP, OI-27, D109 |
| `hc-bearer-kind-left` | A left session's bearer is forbidden on session.join and not_member on a session route | `ok`, `forbidden`, `not_member` | CS-HTTP, OI-27 |
| `hc-unknown-kind` | A kind outside the schema's list is a format error with no kind list | `request_invalid` | CS-DEC, kinds |
| `hc-health` | Health reads need no credential | `ok` | TD-API |
| `hc-duplicate-item` | A duplicate array item is request_invalid at the second occurrence | `request_invalid` | CS-DEC, OI-45 |
| `hc-content-type` | A POST without Content-Type application/json is request_invalid before authentication and decoding | `request_invalid` | CS-HTTP, CS-DEC, OI-46 |

## Registration keys and bare-agent registration

File `vectors/identity.json`, surface `http`, setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `id-issue-forbidden` | A non-operator cannot issue a registration key | `forbidden` | TD-identity |
| `id-register-replay` | Register replay returns the original agent; changed intent is retry_key_reused | `ok`, `retry_key_reused`, `unauthenticated` | CS-RK, R4 |
| `id-wrong-secret` | Wrong registration secret is 401 unauthenticated, never forbidden (required vector 7) | `unauthenticated` | CS-RV7, rule-d |
| `id-register-other-bearer` | A valid operator or base bearer on identity.register is the same opaque 401 unauthenticated as a wrong secret | `unauthenticated` | CS-RV7, CS-HTTP |
| `id-revoke-registration-key` | A registration key is revoked by id: later registrations and receipt replays with it are refused | `ok`, `unauthenticated`, `unchanged` | TD-identity, XV-04 |
| `id-hash-taken` | Hash collisions leave both existing base credentials usable | `state_conflict`, `ok` | TD-identity, OI-48 |

## Policy plan and publish

File `vectors/governance.json`, surface `http`, setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `gov-plan-unknown-project` | Plan for an unknown project | `not_found` | TD-governance |
| `gov-plan-forbidden` | Plan needs the operator credential | `forbidden` | TD-governance |
| `gov-forbidden-first` | Bearer kind is checked before the body is decoded | `forbidden` | TD-governance, CS-HTTP |
| `gov-duplicate-role` | Two export entries for one role | `request_invalid` | TD-governance |
| `gov-export-invalid` | Invalid export names the member, here an unknown grant | `request_invalid` | TD-governance |
| `gov-admin-members-refused` | An export with `expiry`, a role `limit` or a role `capacity`, or of version 1 or 2, is planned or published. Both routes refuse before the shape check and name every member and the required version. | `admin_setting_in_export` | D112, FR-009 |
| `gov-publish-stale` | Publish with a digest that is not the recompiled one | `approval_stale` | TD-governance |
| `gov-publish-revision` | Publish with a stale expected revision | `state_conflict` | TD-governance |
| `gov-publish-unknown` | Publish for an unknown project | `not_found` | TD-governance |
| `gov-publish-forbidden` | Publish needs the operator credential | `forbidden` | TD-governance |

## Project configuration and join approval

File `vectors/project.json`, surface `http`, setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `prj-create-unchanged` | Creating an existing project is unchanged | `unchanged` | CS-STATUS3 |
| `prj-approve-unknown` | Approving an unknown intent | `not_found` | SM-join |
| `prj-approve-wrong-state` | Approving an intent that is not awaiting approval | `ok`, `state_conflict` | SM-join |
| `prj-forbidden` | Only the operator configures projects | `forbidden` | TD-governance |
| `prj-key-reuse` | Same key, different project | `ok`, `retry_key_reused` | CS-RK |
| `prj-approve-replaces-scope` | Approving the new scope replaces the only intent grant and mint consumes the replacement | `ok`, `choice_required` | D36, approval-scope-01M8Q5TG FR-001, approval-scope-01M8Q5TG FR-002, approval-scope-01M8Q5TG FR-003, approval-scope-01M8Q5TG FR-010 |
| `prj-approve-stale-role` | An approve command naming the former role leaves the old grant and the new waiting scope intact | `ok`, `choice_required`, `state_conflict` | D36, approval-scope-01M8Q5TG FR-002, approval-scope-01M8Q5TG FR-003, approval-scope-01M8Q5TG FR-010 |
| `prj-approve-stale-role-http` | A stale HTTP approval leaves the new role waiting and preserves the original approval | `ok`, `choice_required`, `state_conflict`, `unchanged` | D36, approval-scope-01M8Q5TG FR-002, approval-scope-01M8Q5TG FR-003, approval-scope-01M8Q5TG FR-010 |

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
| `join-lowered-limit` | The settings file lowers a role's limit below what a pending join was shown. The session that already holds the role keeps working after the restart; the acknowledgement that would add a holder is refused with `limit`, `occupancy` and `source`. The same data is on every mint-guard refusal in `join-slot-full`, the `join-approval-*` and `prj-approve-*` vectors and `roster-available`. | `ok`, `choice_required` | D112, FR-014, FR-015 |
| `join-live-conflict` | Joining again while the conversation's session is live | `ok`, `state_conflict` | SM-session |
| `join-superseded` | A newer join from the same conversation for another scope supersedes the intent | `ok`, `state_conflict` | SM-join |
| `join-launch-and-scope` | A launch id with scope is unsupported before the scope rules | `unsupported` | SM-join, F2 |
| `join-one-live-session` | A conversation holds at most one live session, in any scope | `ok`, `state_conflict` | SM-session |
| `join-unknown-launch` | A launch id alone is unsupported, with no proof required | `unsupported` | SM-join, F2 |
| `join-unknown-from-intent` | An unknown menu intent is not found | `not_found` | SM-join, D6-L-01 |
| `join-stale-awaiting-ack` | A stale menu answer directs the agent to read the policy before acknowledging | `ok`, `choice_required` | D6-L-01, R-19 |
| `join-pending-hash-conflict` | A new hash conflicts with a pending same-scope intent and the original hash still joins | `ok`, `state_conflict` | SM-join, OI-29 |
| `join-approval-kept-on-slot-failure` | An approval stays approved when the slot check fails and is consumed on a successful mint | `ok`, `choice_required` | mint-guard-2, mint-guard-3, OI-31 |
| `join-conversation-per-agent` | Different agents can mint sessions for the same conversation reference | `ok`, `state_conflict` | SM-session, OI-32 |
| `join-hash-taken` | A join with a hash already mapped to another credential is refused | `state_conflict`, `ok` | SM-join, OI-48 |
| `join-rejoin-restored-digest` | Restoring the worker's acknowledged project digest while it is gone lets it resume the same session immediately. | `ok` | SM-session, FR-004, R2-9 |
| `join-approval-reoffer-role` | Re-offering only a different role keeps the losing intent and waits for scoped approval | `ok`, `choice_required` | D36, approval-scope-01M8Q5TG FR-002, approval-scope-01M8Q5TG FR-007 |
| `join-approval-reoffer-role-http` | HTTP re-offer of an open approval-required role keeps the losing intent waiting | `ok`, `choice_required` | D36, approval-scope-01M8Q5TG FR-002, approval-scope-01M8Q5TG FR-007 |
| `join-approval-reoffer-project` | Re-offering only a different project keeps the losing intent and waits for scoped approval | `ok`, `choice_required` | D36, approval-scope-01M8Q5TG FR-002, approval-scope-01M8Q5TG FR-007 |
| `join-approval-reoffer-project-http` | HTTP re-offer of the same role in another project requires approval for the losing intent | `ok`, `choice_required` | D36, approval-scope-01M8Q5TG FR-002, approval-scope-01M8Q5TG FR-007 |
| `join-approval-legacy-ack` | Acknowledging a legacy approval returns the intent to approval wait before a scoped replacement | `choice_required`, `ok` | D36, approval-scope-01M8Q5TG FR-005, approval-scope-01M8Q5TG FR-011 |
| `join-approval-legacy-read` | Reading with an unchanged digest returns a legacy-approved intent to approval wait | `ok` | D36, approval-scope-01M8Q5TG FR-005, approval-scope-01M8Q5TG FR-011 |
| `join-approval-required-ack` | Acknowledging the old digest after approval becomes required commits approval wait | `ok`, `choice_required` | D36, approval-scope-01M8Q5TG FR-007 |
| `join-approval-required-ack-http` | HTTP acknowledgement of the old digest returns and persists approval wait | `ok`, `choice_required` | D36, approval-scope-01M8Q5TG FR-007 |
| `join-approval-required-read` | A fresh join read after approval becomes required commits approval wait | `ok` | D36, approval-scope-01M8Q5TG FR-007 |
| `join-approval-required-read-http` | A scoped read and a pinned read return operator and wait choices after approval becomes required | `ok` | D36, approval-scope-01M8Q5TG FR-007 |
| `join-approval-no-longer-required` | A fresh join read after approval becomes optional presents the current policy and saves its digest | `ok` | D36, approval-scope-01M8Q5TG FR-008 |
| `join-pinned-read-after-approval` | A pinned read presents the current policy after the operator approves the demoted intent | `ok` | D38, attach-pinned-read-01M8QGPS FR-001, attach-pinned-read-01M8QGPS FR-006 |
| `join-pinned-read-requirement-drops` | A pinned read presents the current policy when approval becomes optional | `ok` | D38, attach-pinned-read-01M8QGPS FR-001, attach-pinned-read-01M8QGPS FR-006 |
| `join-pinned-read-slot-loss` | After slot loss a pinned read returns the original menu and the roster still has one waiting entry | `ok`, `choice_required` | D38, attach-pinned-read-01M8QGPS FR-001, attach-pinned-read-01M8QGPS FR-006 |
| `join-pinned-read-other-base` | Another base sharing the conversation text gets not_found even with the target hash | `ok`, `not_found` | D38, attach-pinned-read-01M8QGPS FR-001, attach-pinned-read-01M8QGPS FR-002, attach-pinned-read-01M8QGPS FR-006 |
| `join-pinned-read-older-id` | An older pin returns only the newest intent choices while a newest pin returns policy | `ok`, `choice_required` | D38, attach-pinned-read-01M8QGPS FR-001, attach-pinned-read-01M8QGPS FR-002, attach-pinned-read-01M8QGPS FR-006 |
| `join-pinned-read-continuity` | A pinned read returns choices without policy during initial enrolment, and a continuity rejoin with only a stale acknowledgement resumes without a waiting intent. The held read that crosses the lapse ends empty and leaves the session away. | `ok` | D38, D97, attach-pinned-read-01M8QGPS FR-001, attach-pinned-read-01M8QGPS FR-002, attach-pinned-read-01M8QGPS FR-006 |
| `join-resume-away` | A continuity join from an away session rotates the credential and increments the incarnation; the away holder keeps its conversation against a base-bearer join in a free, different role, and the refusal changes nothing; the bearer from before the rotation is refused. | `ok`, `state_conflict`, `unauthenticated` | D109, SM-session, D103, continuity |
| `join-resume-gone-cli` | A gone session's CLI call prints the exact join command, and that command run as given from an ordinary saved profile in another directory resumes the same session and stores the rotated bearer. | `session_expired`, `ok` | D109, SM-session, CS-RK, continuity |
| `join-resume-retired-window` | Inside the 7-day window an eligible call from a rule-retired session gets the join command; the join resumes the same session with a rotated credential; its stalled claim and pending assignment survive and the claim continues through work begin with evidence. | `ok`, `session_expired` | D109, SM-session, D6, D103, continuity |
| `join-resume-retired-past-window` | Past the window a heartbeat-first session refresh from the stale saved profile and a direct join both answer not_member with session_retired and the enrol command naming the project; nothing is sent again with the base bearer; the CLI clears only the matching binding, a newer binding survives a delayed reply, and the printed command enrols fresh. The new lead's inbox then holds the three away notes retained while no lead was live, in the order the sessions went away. The delayed reply uses the relay's held request. | `not_member`, `ok` | D109, SM-session, CS-RK |
| `join-resume-slot-taken` | Inside the window a rule-retired session whose role slot was taken gets the tagged not_member on a call and on its join, and stays retired by rule. | `ok`, `not_member` | D109, SM-session |
| `join-resume-conversation-taken` | With its old role free, a rule-retired session whose conversation is held by the same agent in another role gets session_retired with fresh_conversation and the project in the command, on a call and on its join. | `ok`, `not_member` | D109, SM-session |
| `join-resume-wrong-session` | A continuity-eligible session's bearer that names another session's conversation is refused without rotation, once from an away caller and once from a rule-retired caller whose own resume would succeed; neither session rotates; the rightful holder's own bearer still resumes it, and so does the caller's for its own conversation. | `state_conflict`, `ok`, `session_expired` | D109, SM-session, CS-SEC |
| `join-resume-revoked-base` | After real base revocation the rule-retired session's still-resolvable bearer fails authentication on a call and on the join, and the cause reads back deliberate. | `ok`, `unauthenticated` | D109, SM-session, CS-SEC |
| `join-resume-after-removal` | Removing a rule-retired session is an effect; the cause reads back rule then deliberate; afterwards a call and the join are refused with session_retired. | `ok`, `not_member` | D109, SM-session, CS-SEC |
| `join-full-role-reason` | A join for a full role returns the menu with the role's limit, its holders, the admin-setting sentence and the command that lists the holders | `ok` | SM-join, d6-foundations-01MAD2JM FR-006, d6-foundations-01MAD2JM FR-007 |
| `join-slot-opens-same-intent` | After a holder leaves, the next read of the same waiting intent offers the freed role and lists no full role | `ok` | SM-join, d6-foundations-01MAD2JM FR-008 |
| `join-outdated-answer-current-menu` | An answer to a superseded menu returns the newest menu as it is now, including a role freed after that menu was saved | `ok`, `choice_required` | SM-join, D6-L-01, d6-foundations-01MAD2JM FR-008 |

## Join from the command line

File `vectors/cli-join.json`, surface `cli`, setup `team_cli`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `cli-join-menu-verbatim` | A fresh base runs the displayed join command verbatim with its derived first-use workspace reference and receives the policy | `ok` | D6-L-01, R-13 |
| `cli-join-launch-id-unsupported` | A CLI join with a launch id reaches the server refusal | `unsupported` | F2, FR-018 |
| `cli-enroll-keeps-requested-role` | Enrolment for a full role stays at the role choice with the full role's reason and the wait entry in `waits`, not in `choices` (D134); its next command repeats the requested role and, run verbatim, starts no other join | `ok` | SM-join, d6-foundations-01MAD2JM FR-006, d6-foundations-01MAD2JM FR-009 |
| `cli-enroll-scope-conflict` | Asking for another role while a join is pending starts no join and refuses with two numbered choices, continue the named join or cancel it, and no single command | `ok`, `state_conflict` | SM-join, d6-foundations-01MAD2JM FR-009 |

## Session refresh, status and removal

File `vectors/session.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `ses-refresh` | Refresh renews the lease, sets presence and carries the current expiry. | `ok` | SEM-1, SM-session, D103 |
| `ses-status` | Status lists the project's live sessions in id order | `ok` | SEM-7, TD-membership |
| `ses-status-unknown` | Status of an unknown project | `not_found` | CS-STATUS4 |
| `ses-status-other` | Status of a project the caller is not a member of | `ok`, `not_member` | TD-membership |
| `ses-remove` | A real removal and the already-retired retry use the digest returned by the dry run; the result and the readback show retirement.cause deliberate, and the removed session's own request gets not_member with session_retired and the enrol command. | `ok`, `unchanged`, `not_member` | CS-RV2, rule-a, SM-session, D109 |
| `ses-remove-away` | An away session is removed at once, before its hold ends: it is retired with cause deliberate, its leased claim stalls in the same transaction, the readback shows the cause, and its own next request is refused instead of returning it. | `ok`, `not_member` | D109, SM-session, D6, CS-RV2 |
| `ses-remove-preview-bound` | A confirmed removal is bound to its preview: a changed effect set is approval_stale and nothing changes | `ok`, `approval_stale` | CS-RV2, TD-membership, XV-18 |
| `ses-remove-forbidden` | A digest does not waive the remove grant check | `forbidden` | TD-membership |
| `ses-remove-unknown` | A digest does not waive the target lookup | `not_found` | TD-membership |
| `ses-remove-dry-key` | A dry run carries no Idempotency-Key | `request_invalid` | CS-RK |

## Leases, gone, rejoin with continuity, retirement and freshness

File `vectors/lease-expiry.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `lx-gone` | A session whose lease is not renewed goes away, and gone by rule at the end of the hold. | `ok`, `session_expired` | SEM-1, SM-session, E12, D109 |
| `lx-rejoin` | Rejoin from gone with continuity returns the same session, next incarnation. | `state_conflict`, `ok`, `unauthenticated` | SM-session, continuity |
| `lx-retired` | Stale-session expiry: away is listed, gone follows the hold, and retirement follows gone by the retirement window; history kept. | `ok`, `session_expired` | SEM-7, SM-session, D109 |
| `lx-wake-stale` | Presence without fresh wake readiness is not eligible | `ok` | SEM-5, wake-health |
| `lx-begin-before-expiry` | A begin just before lease expiry renews the lease (V-g) | `ok` | V-g, E9 |
| `lx-expired-before-sweep` | With the sweep held, a passed lease is away at authorization and a passed hold is gone; the gone session cannot renew itself. Rehearsal only, pending `harness:rule_sweep_hold`. | `ok`, `session_expired` | SM-session, session_lease, XV-15, D109 |
| `lx-lead-reads-renew` | A lead that only reads stays live: a read and a held long poll renew its lease (no heartbeat, no write) | `ok` | SM-session, session_lease, FR-01 |
| `lx-restart-floor` | Restart defers the lease lapse; the floored lapse gives away with no stall alert, the stall follows at the end of the hold, and a refreshed lead stays live. | `ok`, `session_expired` | K-17, FR-005, session_lease, SM-session, D109 |
| `lx-restart-floor-live` | Restart floors a lease that still has time left; the worker can refresh after its old deadline, and a session past the floor is away, then gone at the end of its hold. | `ok` | K-17, FR-005, session_lease, D109 |
| `lx-away` | A lapsed lease gives away, visible in session status and the roster with since and held_until (risk: the lapse is not away, or not visible). | `ok` | SM-session, SEM-1, D109 |
| `lx-away-return-read` | An away session's read returns it in place: same session, incarnation and credential, presence idle (risk: a read does not resume). | `ok` | SM-session, D109 |
| `lx-away-return-write` | An away session's write returns it in place and takes the presence the call supplies (risk: a write does not resume). | `ok` | SM-session, D109 |
| `lx-away-hold-boundary` | A call at exactly held_until takes the gone path (risk: the hold's end is judged inconsistently). | `ok`, `session_expired` | SM-session, D109 |
| `lx-away-restart` | Downtime that crosses the hold and the retirement window applies both at catch-up, dated from the stored lapse, with no second away note (risk: a restart shortens or extends the hold, or repeats the note). | `ok` | SM-session, K-17, D109 |
| `lx-away-business-refusal` | A refused operation still returns the away session, and the refused write commits nothing (risk: a business refusal drops the return). | `ok`, `recipient_unknown` | SM-session, D109 |

Timing for `lx-restart-floor` (R is the startup transaction time). The team
lease is 84 s, so the restart floor is R + 90: the larger of one lease and
90 seconds.

- Eighty-eight seconds stopped is at least 4 s past the old 84 s leases.
- At about R + 3, the lead refresh, operator status and alert read are about 87 s before the floor.
- At about R + 46, the second lead refresh is about 44 s before the floor.
- At about R + 92, the late checks are about 2 s past the floor, and about 38 s before the lead's renewed lease ends.

Timing for `lx-restart-floor-live` (R is the startup transaction time). This
vector shows that the floor is 90 s and not one lease.

- Forty-six seconds stopped leaves about 38 s on the freshly renewed 84 s worker lease at restart.
- The clock then moves to about R + 87. The worker status and refresh are at least 49 s after the old lease deadline, 3 s after a floor of one lease would have ended, and about 3 s before the R + 90 floor.
- At about R + 133, the reviewer check is about 43 s past the floor, and about 38 s before the worker's renewed lease ends.

## Send, read, acknowledge, reply and kinds

File `vectors/messaging.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `msg-send-read-ack` | Send, read without consuming, acknowledge by id | `ok`, `unchanged` | SEM-2, E3, E7, E8, D1, D2, R-31 |
| `msg-read-pages` | message read pages with a non-consuming after token, so a later delivery is reachable while earlier ones stay pending | `ok` | TD-messaging, ARCH-10 |
| `msg-synonym` | blocked is accepted as blocker with a warning | `ok` | SEM-6, kinds |
| `msg-kind-request` | A request cannot be sent with message send | `request_invalid` | SEM-6, kinds |
| `msg-kind-reply` | A reply cannot be sent with message send | `request_invalid` | SEM-6, kinds |
| `msg-kind-program` | A program kind in a project conversation | `request_invalid` | SEM-6, kinds |
| `msg-recipient-unknown` | Unknown recipient session or role; a refused send writes nothing | `recipient_unknown` | TD-messaging, E2 |
| `msg-self` | Addressing oneself | `request_invalid` | TD-messaging |
| `msg-role` | Role addressing reaches live sessions. After a preview-bound removal, the role is vacant. The removal view names its cause, retirement deliberate. | `ok`, `role_vacant` | TD-messaging |
| `msg-forbidden` | Sending needs the send grant | `forbidden` | TD-messaging |
| `msg-not-member` | A preview-bound removal leaves the removed bearer unable to send. The removal view names its cause, retirement deliberate. The removed session's call is refused with session_retired and the enrol command. | `ok`, `not_member` | SM-session, TD-identity |
| `msg-expired` | A gone session's bearer is session_expired, with the join command for its own conversation. | `ok`, `session_expired` | SM-session, D109 |
| `msg-replay` | Same key and intent replays the original (A1, V-a1 on the wire) | `ok` | A1, V-a1, R1, R4 |
| `msg-key-changed` | Same key, changed content: retry_key_reused, no effect (case D, V-d) | `ok`, `retry_key_reused` | D, V-d, R4 |
| `msg-key-other-op` | A send key reused for session refresh (V-e) | `ok`, `retry_key_reused` | V-e, R4 |
| `msg-filtered-read` | A filtered read leaves earlier messages deliverable (case B, V-b) | `ok`, `unchanged` | B, V-b, R2, SEM-2 |
| `msg-wait-empty` | A bounded wait on an empty inbox returns ok and empty after the wait | `ok` | E5, CS-STREAMS |
| `msg-limit` | Limit and more | `ok` | TD-messaging |
| `msg-ack-work` | A work request is not acknowledged with message ack | `ok`, `state_conflict` | D2, SEM-3 |
| `msg-ack-other` | Acknowledging someone else's delivery | `ok`, `not_found` | D2 |
| `msg-reply` | Discussion reply goes to the original's author | `ok` | SEM-6, kinds |
| `msg-reply-work` | message reply naming a work request is refused; only work finish discharges | `ok`, `reply_target_invalid` | SEM-3, SEM-6, R3, R-15, OI-54 |
| `msg-reply-not-addressed` | Replying to a message not addressed to the caller | `ok`, `reply_target_invalid` | kinds |
| `msg-reply-no-respond` | Replying needs the respond grant | `ok`, `forbidden` | TD-messaging, kinds |
| `msg-reorder` | Recipient order is not part of the intent: a reordered retry replays | `ok` | CS-RK, R4, V-d |
| `msg-delivery-other-project` | A roster grant in another project shows nothing here | `ok`, `not_found` | TD-messaging |
| `msg-held-read` | A held read is reauthorized before it releases anything, and its recheck never returns an away caller: it ends empty after a quiet timeout and after a notification. | `ok` | SEM-2, TD-api, D109 |
| `msg-plan` | message plan names the one kind and command per intent | `forbidden`, `ok`, `request_invalid` | SEM-6, kinds, D6-L-06 |
| `msg-plan-assign-denied` | A live exception denying assign removes the lead's work assign offer and names the missing grant | `ok`, `forbidden` | FR-008, #45 |
| `msg-delivery-hidden` | Delivery records are visible only to parties | `ok`, `not_found` | TD-messaging |
| `msg-recipient-project-scope` | Role and session addresses resolve only inside the sender's own project | `ok`, `role_vacant`, `recipient_unknown` | TD-messaging, kinds, RF-16 |
| `msg-delivery-party-view` | A nonparty roster reader gets receipt metadata without evidence. The sender sees the full message and evidence. | `ok` | TD-messaging, XV-07, ARCH-02, R-36 |
| `msg-send-membership-switch` | A retried send under another membership is refused before recipient resolution; nothing is delivered in the new project | `ok`, `not_member` | R-02, TD-messaging, CS-RK |
| `msg-operator-handoff` | A send to role:operator returns the explicit human handoff and writes nothing | `choice_required`, `ok` | R-17, D6-L-10, TD-messaging |
| `msg-delivery-nonparty-evidence` | Evidence and its notes reach the parties only; a nonparty sees receipt metadata. | `ok` | R-36, XV-07, ARCH-02, D9 |
| `msg-reply-after-leave` | After the worker left, message delivery on an acknowledged reply returns the full reply to the lead | `ok` | OI-58, kinds, SEM-6 |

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
| `work-stalled-resume` | Holder gone past the away hold during begun work: leased while away, then stalled, alert, resume by the same conversation (C3). | `ok`, `state_conflict` | C3, D6, D7, E12, SEM-4, SEM-1, ARCH-07, D109 |
| `work-stalled-finish` | Finish from stalled needs the recovered result's evidence (D8); the claim is leased while its holder is away and stalls at held_until. | `ok`, `state_conflict` | C3, D8, XV-16, D109 |
| `work-remove-holder` | Removing a session that holds a claim moves the claim to stalled in the same transaction (round 3 rule 5) The removal view names its cause, retirement deliberate. | `ok`, `not_found` | rule-5, D6, CS-RV2 |
| `work-force-cancel` | A forced cancel withdraws a stalled claim for good and records the effect as unknown (C3, D10, O6). | `ok`, `state_conflict`, `forbidden`, `not_found` | C3, D10, O6, rule-5 |
| `work-reconcile-destination` | A destination retry needs the delivery's own effect key, and the destination applies the effect once; the claim is leased while its holder is away and stalls at held_until. | `ok`, `state_conflict` | D9, R4, XV-16, D109 |
| `work-reconcile` | Requeue a stalled claim only with evidence from the holder (D9); the claim is leased while its holder is away and stalls at held_until. | `ok`, `state_conflict`, `forbidden`, `not_found` | D9, E14, R4, D109 |
| `work-assign-lead-only` | Only the project's lead assigns, never to itself; an assign grant alone is forbidden | `ok`, `forbidden`, `request_invalid` | TD-messaging, lead, ARCH-08, XV-06 |
| `work-successor-lead` | A successor lead lists and force-cancels work orphaned by its requester and assignee, and receives the alert raised while no lead was live | `ok` | SM-obligation, lead, ARCH-09, XV-14 |
| `work-lead-rejoin-alert` | A lead returning from a lapse by continuity rejoin receives the stall alert raised while it was away, then the note for its own lapse. | `ok` | SM-obligation, lead, FR-01, ARCH-09, D6-L-20, XV-33, D109 |
| `work-requested-current-lead` | Removing and restoring lead changes the same session's requested view | `ok` | #50, FR-002, FR-005 |
| `work-stalled-alert-lead-unpublished` | A stall alert is held through lead restoration until a new lead mints. The restored lead role has changed instructions, so the earlier lead stays stale; a second slot alone no longer changes the role digest. | `ok` | #50, FR-003, FR-006, D112 |
| `work-cancel-pending` | A pending request nobody has begun is cancelled without force: withdrawn, no external effect | `ok`, `state_conflict` | K-18, OI-62, O6 |
| `work-cancel-begun` | Begun cancellation notifies the assignee while the obligation stays open | `ok` | K-18, OI-62 |
| `work-assign-override` | A poll-only worker is refused without the override and assigned with it | `ok`, `state_conflict` | F3, K-19, FR-007 |
| `work-assign-override-ineligible` | The override waives readiness only: lead, grant, target and capacity still refuse | `ok`, `forbidden`, `recipient_unknown`, `state_conflict` | A12, OI-53, SEM-5 |
| `work-destination-no-dedup` | A destination that does not deduplicate: accepted once, finished as failed from its failure receipt, executed once; the claim is leased while its holder is away and stalls at held_until. | `ok`, `state_conflict` | R-06, R-11, XV-16, D109 |

## The lead roster and the assignment eligibility rule

File `vectors/roster.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `roster-eligible` | One eligible worker with its facts | `ok` | SEM-5, lead-roster |
| `roster-available` | Available agents are listed separately and are not assignable; waiting_since restarts when an intent returns to available | `ok`, `choice_required` | SEM-5, available-agents, OI-37 |
| `roster-requirement` | A requirement the lead names excludes non-matching candidates | `ok` | SEM-5 |
| `roster-guards` | Roster authority and role | `forbidden`, `not_found` | SEM-5 |
| `roster-operator-waiting` | The operator gets exactly the waiting selection data with a waiting agent and an observed worker in the project | `ok` | D40, FR-001 |
| `roster-operator-empty` | The operator roster has empty waiting, warning and exclusion arrays | `ok` | D40, FR-001 |
| `roster-project-guards` | A live roster-granted session supplying its own project and an operator omitting the project receive the specified project refusals | `request_invalid` | D40, FR-002 |
| `roster-away` | An away session is assignable or hidden: an overdue, unswept worker is refused as a direct assignee and excluded with `lease_expired` first and its away detail; the operator CLI sees only the away projection beside a live peer. The seated candidate is `roster-away-seated` in the slice-4 package, where the seated fixture lives. | `state_conflict`, `ok` | D109, D40, SM-session |
| `roster-waits` | A waiting worker looks like a stalled one, or its wait is hidden from the lead; an ended wait still shows, or an empty list appears as null; a wait someone else declared on a member's commitment does not show on that member; a request wait shows on a member that does not hold the lease, or a commitment wait on every row; the roster's role-owner branch (a limit-1 role that owns a commitment) is untested (agent-bus#244). A candidate with waits stays eligible with the same facts. Post-merge review (2026-12-22): a worker with no capacity left loses its waits from the roster; its excluded row carries them, with its reasons unchanged. | `ok` | FR-011, D108, agent-bus#244 |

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
| `dep-revoke` | identity revoke: every session of the agent retires and its claims stall; the retired session's bearer then fails authentication with the Bearer challenge and the credential-recovery next step, never not_member. | `ok`, `forbidden`, `unchanged`, `not_found`, `unauthenticated` | rule-5, D6, TD-identity |

## The command line: grammar, streams, attempts, transport and pass-through

File `vectors/cli.json`, surface `cli`, setup `team_cli`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `cli-unknown-command` | Unknown command carrying a secret marker (required vector 3) | `usage_invalid` | CS-RV3, CS-SEC |
| `cli-unknown-option` | An option the command does not accept is usage_invalid | `usage_invalid` | CS-FLAGS |
| `cli-option-first` | No option is accepted before the command | `usage_invalid` | CS-FLAGS |
| `cli-send-any-order` | Options in any order after the command; one envelope on stdout | `ok` | CS-FLAGS, CS-STREAMS |
| `cli-lost-reply` | A lost send reply is recovered once and the original send and replay keep the retry key out of stderr | `outcome_unknown`, `ok` | A1, CS-RV4, rule-b, E4, XV-21, R-32 |
| `cli-replay-not-ok` | An uncertain replay keeps its attempt; the refused replay clears the stored session, so the rejoin after remote removal is one base-bearer request; the new membership cannot replay the old attempt. The removal names its cause, and the refused replay keeps the bus's enrol command. | `outcome_unknown`, `forbidden`, `busy`, `could_not_check`, `ok`, `not_member` | CS-RV1, A2, rule-b, V-a2, XV-01, ARCH-02 |
| `cli-lost-finish` | Lost reply to work finish: the replay returns the one reply (A3) | `ok`, `outcome_unknown` | A3, SEM-3, R3 |
| `cli-first-uncertain` | A first response that is uncertain keeps the attempt (round 3 rule 2) | `internal_error`, `ok` | rule-2, rule-b |
| `cli-discard` | An unknown attempt ends only by an explicit local discard | `outcome_unknown`, `usage_invalid`, `ok` | rule-b, attempt |
| `cli-retry-key-file` | Caller-supplied keys come from owner-only files | `ok`, `retry_key_reused`, `unsafe_location` | CS-RK, CS-SEC |
| `cli-unusable-reply` | Unusable replies to a sent write are outcome_unknown (required vector 4) | `outcome_unknown`, `ok` | CS-RV4, CS-TRANSPORT |
| `cli-read-transport` | A read keeps its specific transport code | `redirect_refused`, `response_too_large`, `response_invalid`, `bus_unreachable` | CS-TRANSPORT |
| `cli-proxy` | The bearer transport ignores proxy settings | `ok` | TD-cli-proxy, bearer-transport, CS-SEC |
| `cli-insecure-endpoint` | An origin that fails the pinned trust root gets no credential | `insecure_endpoint` | CS-SEC, bearer-transport |
| `cli-credential-missing` | No credential for the command | `credential_missing` | CS-CAT |
| `cli-root-not-found` | An unkeyed read with a missing root keeps the supplied path out of stderr | `root_not_found` | CS-STATUS4, CS-contradiction-5, XV-21, R-32 |
| `cli-remove-confirm` | Destructive removal needs --confirm without a terminal (required vector 2 on the CLI); the confirmed result shows retirement.cause deliberate. | `confirmation_required`, `ok` | CS-RV2, CS-STREAMS, D109 |
| `cli-remove-unknown-effect` | Uncertain removal repeats every preview entry, reporting the one it cannot verify as unknown (required vector 5, rule a); the removal counts as verified only when the readback shows retirement.cause deliberate. | `outcome_unknown`, `ok` | CS-RV5, rule-a, D109 |
| `cli-register-wrong` | Wrong registration secret is unauthenticated end to end (required vector 7, rule d) | `unauthenticated` | CS-RV7, rule-d |
| `cli-interrupted` | Interrupted before any request is sent | `interrupted` | CS-EXIT |
| `cli-restart-in-flight` | A send held across a server restart never committed; the retry commits once (C1) | `outcome_unknown`, `ok` | C1, V-c1, R1 |
| `cli-kill-after-send` | A crash can leave either recorded or sent; replay returns the committed result | `ok` | V-j, E1, durable-publication, OI-20 |
| `cli-lost-begin` | A lost begin reply, then the away hold ends: the refused replay keeps the bus's join command with the handle in attempt; that command, run as given, rejoins through the CLI, and the replay then returns the historical grant and the current claim. | `ok`, `outcome_unknown`, `session_expired` | rule-b, D6, start-replay, D6-L-04, XV-08, XV-01, D109 |
| `cli-root-read` | --root reads the endpoint file and reaches the restarted server when the default connection is unusable | `ok` | TD-store-1, endpoint |
| `cli-stdout-closed` | No envelope can be written: exit 1 | none | CS-EXIT |
| `cli-two-stdin` | Two options cannot both read stdin | `usage_invalid` | CS-FLAGS |
| `cli-root-mismatch` | --root to an endpoint whose origin, hat or trust root differ from the credential's refuses before sending | `ok`, `insecure_endpoint` | TD-cli, CS-SEC, s5 |
| `cli-join-lost-first-reply` | A lost first join reply is recovered: the prospective session secret was durable before the request was sent | `ok`, `outcome_unknown` | TD-cli, rule-b, ARCH-06, XV-09 |
| `cli-bearer-bound` | Changing the client configuration never redirects a stored bearer: another origin or trust root is refused before any request | `ok`, `insecure_endpoint` | TD-cli, CS-SEC, bearer-transport, XV-05 |
| `cli-invalid-success-receipt` | An ok envelope whose data fails the operation's result schema never settles a write | `outcome_unknown`, `ok` | TD-cli, rule-b, XV-17 |
| `cli-partial-write` | Writing one byte keeps the attempt unknown; replay commits once and has one delivery | `outcome_unknown`, `ok` | OI-42, rule-b |
| `cli-response-deadline` | A held write reply times out after the default 30 seconds; replay returns the committed send | `outcome_unknown`, `ok` | OI-43, rule-b |
| `cli-long-poll-deadline` | A held long-poll reply times out after the 2-second wait plus the 30-second response deadline | `bus_unreachable` | OI-43 |

## CLI recovery: rotation, acknowledgement and issuance attempts

File `vectors/cli-recovery.json`, surface `cli`, setup `team_cli`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `rec-rejoin-rotation-lost` | A repeated join recovers the rotation receipt for the same session and can read with the promoted bearer. | `outcome_unknown`, `ok` | R-05, R-35, rule-b |
| `rec-attach-rotation-lost` | A running attach meets session_expired past the away hold and its continuity join's reply is lost; an attach restart from the same workspace recovers the lost rotation and renews the same session. | `ok` | R-05, R-35, D109 |
| `rec-ack-nonce-lost` | An acknowledgement replay uses the retained attempt; both invocations exclude the nonce and retry key from stderr | `ok`, `outcome_unknown` | R-10, R-20 |
| `rec-issue-lost` | Issuance replay writes the committed secret to the original output path, and registration succeeds with that file | `outcome_unknown`, `ok` | R-26 |
| `rec-register-lost` | Registration replay returns the saved result and the promoted bearer joins as that agent | `ok`, `outcome_unknown` | R-26 |

## Local commands: controller configure and run, install configure

File `vectors/cli-local.json`, surface `cli`, setup `root`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `cl-launch-new` | A fresh launch line uses the reference published into its wake file; below-floor provider refuses | `ok`, `unsupported` | NFR-001, NFR-002, FR-002 |
| `cl-launch-resume` | Resume preserves the wake file conversation and switches only the selector | `ok`, `unchanged` | NFR-001, FR-003 |
| `cl-launch-unsafe` | A group-readable wake configuration is refused without printing a launch line | `unsafe_location` | FR-006, NFR-002 |
| `cl-launch-workspace-source` | Launch print never uses the current directory: unknown and missing workspaces refuse without a launch line, an explicit workspace is recorded, and the recorded workspace is reused with workspace_unverified when the bus cannot be asked. | `ok`, `unchanged`, `workspace_unknown`, `workspace_missing` | FR-007, D83, D101 |
| `cl-enroll-wait-range` | Out-of-range enrollment wait refuses before sending a request | `usage_invalid` | FR-013, NFR-002 |
| `cl-enroll-boundary` | An open worker role, named with `--role worker` because the fixture's lead is vacant (D133), yields the acknowledgement shape without leaking a prospective bearer; bus refusals pass through | `ok`, `not_found`, `choice_required` | FR-005, FR-009, NFR-002 |
| `join-late-unscoped-same-hash` | A late unscoped join adopts the pending scoped intent on the same bearer hash | `ok` | FR-010, SM-join |
| `cl-configure` | controller configure: unchanged, conflict, unsafe root | `unchanged`, `ok`, `state_conflict`, `unsafe_location`, `usage_invalid` | CS-STATUS3 |
| `cl-run` | controller run: second opener, missing root, clean stop | `busy`, `root_not_found`, `usage_invalid`, `ok` | TD-store-1, reopen |
| `cl-run-settings-missing` | The controller starts on built-in values when the settings file is absent. `controller run` exits 2 with the file's path and the command that creates it. The root shares the first root's listener, so a controller that skips the check fails to bind instead of serving. Expected red until WP08. | `admin_settings_missing` | D112, FR-003 |
| `cl-run-settings-invalid` | The controller starts on a file it cannot trust, or stops at the first fault. `controller run` exits 2 and lists every failure by pointer and reason, with the check command. Expected red until WP04 (refusal) and WP08 (command). | `admin_settings_invalid` | D112, FR-002 |
| `cl-migrate-busy` | controller migrate while the server holds the store | `busy` (exit 2) | TD-store-1, reopen |
| `cl-migrate-current` | controller migrate after server stop on a current-format (format-3) store | `unchanged` (exit 0), empty steps, null snapshot | TD-store-1, reopen |
| `cl-install` | install configure: unchanged and unsafe configuration directory | `unchanged`, `unsafe_location`, `usage_invalid` | CS-STATUS3 |
| `cl-provider-floor` | below, at and above the provider floor | `prerequisite_missing`, `ok` | FR-007, OI-63, K-19 |
| `cl-install-conversation` | per-conversation wake configuration: minted reference, reused on repeat, distinct per destination | `ok`, `unchanged` | FR-017, F4, OI-32 |
| `cl-install-tuple` | an operator bearer under a different provisioning tuple is refused before any write | `state_conflict`, `unchanged` | R-08, R-25, R-33, XV-05 |
| `cl-location-not-writable` | A participant write (`message send`, setup `team_cli`) whose client state directory cannot be created, because its parent has mode 0500, refuses `location_not_writable` with `data.role` `attempts` and the catalogue's next step, not `unsafe_location`. Unix only: skipped on Windows (the directory mode is not mapped). Run as root the vector fails, because a mode does not refuse root and the runner has no root skip; CI runners are not root. | `location_not_writable` | FR-011, SC-003, D136 |

## install configure --agents (D133)

File `vectors/install-agents.json`, surface `cli`, setup `root`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `cl-install-agents` | `install configure --agents claude,codex` in the actor's scratch home creates both provider skills, claude before codex, and reports the registration as missing with the `identity register` command; with `codex` named it also creates the Codex server entry (`codex_config` case `created`, D134); the same command again changes nothing and reports both skills and the entry unchanged. Both runs get a scratch `CODEX_HOME` (and `USERPROFILE`) and a `PATH` that is one empty scratch directory, so no Codex home or `codex` program of the machine is reached and `codex_config.readback` is `could_not_check`. Paths and the alias member differ by platform and are checked by the schema only | `ok`, `unchanged` | CS-STATUS3, join-from-session-01MAMWND FR-002, join-from-session-01MAMWND FR-003, join-from-session-01MAMWND FR-010 |

## Enrolment menu with a vacant or a held lead (D133)

File `vectors/enroll-lead.json`, surface `cli`, setup `team_cli`; `cl-enroll-lead-held` uses `program_team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `cl-enroll-lead-vacant` | With two open projects, the one whose lead nobody holds is labelled `(lead vacant)` and its command names no role, while the one whose lead is held hands back the `--role worker` command. Naming the vacant-lead project stops at the role choice: `Lead P (vacant)` first, the other open roles in the server's order, the wait entry in `waits` and not in `choices` (D134), and a null next command. A first call in a new conversation stops at the same choice and joins nothing | `ok` | SM-join, join-from-session-01MAMWND FR-007, join-from-session-01MAMWND FR-008, join-from-session-01MAMWND FR-010 |
| `cl-enroll-lead-held` | With every lead held, no project label is marked and each project choice of a fresh, unscoped join carries `--role worker` | `ok` | SM-join, join-from-session-01MAMWND FR-007, join-from-session-01MAMWND FR-010 |

## The per-conversation wake channel: agent-bus attach

File `vectors/cli-attach.json`, surface `cli`, setup `team_cli`.

FR-002 renames `start-wake-hint` to `attach-wake-hint`, `start-attach-restart`
to `attach-restart`, `start-attach-restart-expired` to
`attach-restart-expired`, `start-channel-unconfirmed` to
`attach-channel-unconfirmed`, and `start-ack-out-of-band` to
`attach-ack-out-of-band`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `attach-wake-hint` | A fresh provider receives the menu, and a CLI menu read returns the same choice. The provider receives instructions and the acknowledgement command after the choice runs. Acknowledgement enables a hint and leaves the delivery pending. | `ok` | E5, attach, SEM-2, R2 |
| `attach-restart` | A restart from the same workspace within the lease keeps the session id and incarnation and hints pending mail. | `ok` | attach, ARCH-03, XV-12 |
| `attach-duplicate-refused` | A second attach for a conversation already held by a live attach in the same client profile refuses before the MCP handshake, with nothing on stdout; the holder keeps its session and incarnation and keeps receiving wakes. | `conversation_held` | attach, D92 |
| `attach-restart-expired` | A restart from the same workspace after the lease lapsed returns the same session in place (same session id, incarnation 1; D109) and hints pending mail. | `ok` | attach, ARCH-03, XV-12 |
| `attach-channel-unconfirmed` | The muted provider attaches from the pending join’s workspace and completes its MCP handshake while the conversation stays absent from the roster and session status. | `ok` | TD-wake, channel, s2 |
| `attach-ack-out-of-band` | A session joined from the attach workspace and minted without a channel acknowledgement is excluded with `wake_unknown`. | `ok` | channel, ARCH-04, XV-11 |
| `attach-wrong-nonce` | A wrong nonce for the join in the attach workspace still permits acknowledgement, leaves readiness unknown and stores zero readiness observations. | `ok` | channel, R-21, R-28 |
| `attach-handshake-timeout` | A provider holding stdin open without a handshake times out. | `handshake_timeout` | D106 |
| `attach-answer-stale` | A live unconfirmed listener reports a different answer as stale. | `channel_answer_stale` | D106 |
| `attach-answer-not-consumed` | An answer without a running listener reports no receipt. | `channel_answer_not_consumed` | D106 |
| `attach-muted-replacement` | After joining from the attach workspace, readiness becomes stale while the muted replacement keeps the same session live. | `ok` | channel, R-04, R-21 |
| `attach-readiness-timing` | After a join from the attach workspace, readiness appears before either interval elapses, a later report stores the 4 s observation interval, and the session remains live. | `ok` | attach, OI-22, OI-39 |
| `attach-last-notified` | After joining from the attach workspace and reopening the store, session status has the exact receipt time bound from the wake notification observation. | `ok` | attach, OI-1, OI-38 |
| `attach-resume-launch-first` | A resume launch whose reservation is not redeemed sends the launch-bound `session.join` before any other authenticated call; the seat binds the same session and the incarnation rises by one. Observed by the fixed test `TestAttachLaunchFirst`. | `ok` | attach, D121 |
| `attach-reconnect-current-binding` | An attach restart with the same `--launch-id`, when it is already the seat's verified binding, sends exactly one launch-bound `session.join`, which the bus refuses `forbidden` (capability `base`) before any change, then one `session.refresh` and the seat read. It keeps the session id, credential and incarnation. Observed by the fixed test `TestAttachLaunchFirst`. | `ok` | attach, D121 |

An `attach --channel-nonce` answer that is not saved because the channel lock stays busy (`busy`, D106) has no vector. It is covered by a Go test, `TestAnswerLockDeadline` in `internal/wake`, because no harness action can hold a client lock.

The wait on an unfinished acknowledgement (`acknowledgement_unsettled`, D113) has its vectors in the packages that own the `wake status` answer: `wake-status-ack-needs-action` and `wake-status-ack-record-corrupt` in [slice 4a](../slice-4a-contracts/contract-tests.md), and `wake-status-ack-saving` in [slice 4](../slice-4-contracts/contract-tests.md#attach-waits-on-an-unfinished-acknowledgement). [`coverage-delegation.json`](coverage-delegation.json) records slice 4a as the code's owner.

## Persisted-record vectors (server stopped before every store assertion)

File `vectors/store.json`, surface `store`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `st-a1` | V-a1: one message, one delivery, one reservation after a replay | `ok` | V-a1, A1, E3, R1 |
| `st-b` | V-b: the filtered read changed no message, delivery or cursor and replaced the exact lease deadline key before acknowledgement; the acknowledgement moved the cursor and the earlier delivery stayed pending | `ok` | V-b, B, R2, FR-01 |
| `st-a2` | V-a2: a refused replay stores no replay record (the first refusal commits only the session's due transitions, and a repeat writes nothing); the replay after restored access counts once. | `ok`, `session_expired` | V-a2, A2, rule-b, D109 |
| `st-e` | V-e: a refused refresh under a send key leaves the lease and its deadline entry as they were | `ok`, `retry_key_reused` | V-e, R4 |
| `st-c1` | V-c1: restart floors every live lease at ready plus one lease; nothing goes gone or stalls before it (K-17) | `ok` | V-c1, C1, C2, D6, K-17, FR-005 |
| `st-d` | V-d: the changed-content retry wrote nothing | `ok`, `retry_key_reused` | V-d, D |
| `st-f` | V-f: the newer observation is kept; the older one is only a reservation | `ok` | V-f, E5 |
| `st-g` | V-g: begin replaced the lease deadline entry | `ok` | V-g, E9 |
| `st-request-expiry` | Request-time expiry applies every due transition in the request's transaction: away at the lease deadline, then gone at held_until with the held claim stalled. Rehearsal only, pending `harness:rule_sweep_hold`. | `ok`, `session_expired` | R-38, XV-15, session_lease, away_hold, D6, D109 |

## Strict reopen of the store at server start

File `vectors/store-reopen.json`, surface `store`, setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `st-corrupt` | An unknown member in a record of the store's own version | `record_corrupt` | TD-store-6, reopen |
| `st-older-format` | Server start and migration refuse format 0 | `migration_required` | TD-store-6, reopen, CS-VER |

No vector here bounds the reopen time. A strict reopen-time bound is the pass
criterion of the phase-4 load test, not a per-commit check (OI-56).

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
| `team` | `project` | Lead, worker and reviewer joined. The lead reads to stay live, the worker refreshes and reports readiness, and the reviewer refreshes. |
| `team_cli` | `team` | The team fixture plus CLI state (client configuration and bearer store) for each actor |
| `program_team` | `team` | Three projects with seven joined sessions and a shared program. Every session except the reviewer has current program standing. |

## Program messaging

File `vectors/program-messaging.json`, surface `http`, setup `program_team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `msg-program-three-projects` | Two other projects can read a question and only its author receives the reply | `ok` | SC-001, FR-001, FR-002, FR-005, FR-007 |
| `msg-program-send-addressed` | Overlapping explicit and qualified addresses preserve the input and deliver once per session | `ok` | FR-002, D84 |
| `msg-program-room-wide` | A send without a list snapshots the six admitted recipients, including the session that never acknowledged. | `ok` | FR-003, D84, D98 |
| `msg-program-address-refused` | Malformed or unadmitted addresses refuse the whole send, including a list with a valid prefix | `ok`, `request_invalid`, `recipient_unknown`, `role_vacant` | FR-002, FR-004, NFR-003, D98 |
| `msg-program-kinds` | Program kinds and aliases publish while a work request is refused | `ok`, `request_invalid` | FR-001 |
| `msg-program-history` | History pages include unaddressed messages in sequence and leave the inbox intact | `ok` | FR-005 |
| `msg-program-listen` | Publication during a held read releases the new message and an idle hold returns empty | `ok` | FR-006, NFR-004 |
| `msg-program-held-revoked` | Revocation during a hold prevents release to the original reader, whose held read returns not_member with no warnings. The republication leaves the other lead's program acknowledgement stale, so its scheduled governance.inspect carries the reminder (D99). | `ok`, `not_member` | FR-006, FR-013, NFR-001 |
| `msg-program-reply` | A non-addressee can reply to the author, and invalid parents and authors are refused | `ok`, `reply_target_invalid` | FR-007 |
| `msg-program-replay` | Retries stay local to each program, recheck access and preserve the original deliveries. Reordered selectors replay with the same repeats, and dropping a repeat is refused | `ok`, `retry_key_reused`, `not_member` | FR-010, FR-011 |
| `msg-program-delivery-view` | Historical parties lose detailed access after filtering while the operator keeps the header view | `ok`, `not_found` | FR-012, NFR-001 |
| `msg-program-access` | Program membership and the program acknowledgement control history; stale project standing does not, and the participant refusal names the stale party in data.stale. | `ok`, `not_found`, `not_member`, `recipient_unknown`, `acknowledgement_required` | FR-013, SC-003, D98, D99 |
| `msg-program-role-filter` | Filtering gates program operations and wake eligibility and prompts admitted holders to re-acknowledge; their reads while stale carry the reminder (D99). | `ok`, `not_member`, `forbidden`, `not_found` | FR-014, D85 |
| `msg-program-isolation` | Equal program and project ids preserve isolation; the unacknowledged reviewer is refused history with data.stale. Program-delivery reconcile checks the grant first. | `ok`, `not_found`, `forbidden`, `request_invalid`, `acknowledgement_required` | FR-015, NFR-001, D98 |
| `msg-program-inbox` | Filtering and removal hide deliveries and block fresh or replayed acknowledgement; a stale program acknowledgement does not. | `ok`, `not_found` | NFR-001, D84, D98, D99 |
| `msg-program-stale-recipient` | Direct, qualified-role and broadcast messages reach admitted recipients whose program acknowledgement is stale or missing; they read them (with the reminder), resolve their own delivery with message.delivery and acknowledge them, a reply reaches a stale author, and the stale session itself is refused on send, reply and CLI history with fixed catalogue text and the party in data.stale. | `ok`, `acknowledgement_required` | FR-005, D98, D99 |
| `msg-program-notice-project-stale` | A lead whose project instructions changed (so its project acknowledgement is stale) receives both instruction_changed notices, the project notice and then the program notice, with the reminder on the read. | `ok` | FR-005, D98 |

## Slice-2 vector suites and additions

### CLI recovery: rotation, acknowledgement and issuance attempts

File `vectors/cli-recovery.json`, surface `cli`, default setup `team_cli`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `rec-non-join-keeps-entry` | A read without a matching pending rotation returns `unauthenticated` and another conversation can still replay its join. | `outcome_unknown`, `unauthenticated`, `ok` | agent-bus#12, FR-018 |

### The command line: grammar, streams, attempts, transport and pass-through

File `vectors/cli.json`, surface `cli`, default setup `team_cli`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `cli-acknowledgement-required` | A real CLI write with stale project acknowledgement succeeds with exit 0. | `ok` | D4, N2-2, D97 |
| `commitment-cli` | A commitment command drops a repeated `--tracks`, an `--evidence-ref` or the operator's `--project`, or picks the wrong bearer: each of the six commands, in its session and operator forms, reaches its operation and returns its CLI result (commitments WP03) | `ok` | FR-002, FR-008, FR-009, FR-015, D104 |
| `wait-cli` | Incorrect subject, event, bearer or deadline mapping prevents an agent from declaring, renewing, clearing, listing or reporting through the CLI. | `ok`, `request_invalid` | FR-004, FR-006, FR-007, FR-010, NFR-001, D108 |

### Policy republication and scoped standing

File `vectors/governance-republish.json`, surface `http`, default setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `gov-republish` | Republication makes the acknowledgement stale without blocking writes: the stale send succeeds and the same key replays it while the caller is still stale, reads carry the reminder (HTTP and CLI), the session inspects and acknowledges, and writes are forbidden after its role is removed. HTTP and CLI acknowledge refuse departed and expired sessions; the expired case is a session gone after its away hold, and the refusal carries the join command for its own conversation. | `ok`, `forbidden`, `not_member`, `session_expired` | D1, FR-007, R1-12, D97, D99, D109 |
| `gov-republish-key-reuse` | Changed export cannot reuse a committed publish key, and approval_stale leaves a key free | `ok`, `approval_stale`, `retry_key_reused` | D2, R1-17 |
| `gov-export-v1-digest` | A version 3 export without exceptions or programs has the independently calculated canonical project and role digests. They state digest version 1 and hold no timer, limit or capacity. | `ok` | D9, R1-6, D95, D112 |
| `gov-timer-only-republish` | A publication that changes no team rule keeps every role digest and owes no notice. The bus administrator then changes a timer in the settings file and restarts: the unchanged export plans to the approval digest it had before, no role digest changes, nothing is stale, no notice is sent, and the continuity rejoin carries the new timer; the rejoined session uses its replacement bearer. An instruction change then changes the approval and worker digests, makes the role stale and sends exactly one instruction_changed notice, read from the inbox. | `ok` | FR-001, FR-008, D95, D103, D112 |
| `gov-export-v2-exceptions` | Version 2 accepts a named scoped exception and program directives. Plan and publish refuse an invalid exception date at `/export/exceptions/0/valid_until`. | `ok`, `request_invalid` | D9, FR-013 |
| `gov-scoped-reads-missing` | Inspect and status refuse an unknown project | `not_found` | FR-010 |
| `gov-inspect-base` | Operator inspect matches the selected session's project digest and grants with a live base exception. The base-less operator view returns the unaffected peer's digest and exact grant list. Program scope retains its digest and directives alongside the base-effective grants. The affected worker's inspect after the exception publication carries the reminder (D99); the peer on the unaffected base acknowledged an unchanged effective digest and has no warning. | `ok` | D40, FR-006, D99 |
| `gov-inspect-base-unknown` | Operator inspect refuses an unknown base in a known project and role. | `not_found` | D40, FR-006 |
| `gov-inspect-base-session` | A live session supplying its own base is refused at `/base` with `not_allowed`. | `request_invalid` | D40, FR-006 |
| `gov-stale-work-begin` | A worker with stale project acknowledgement still begins an existing request; its own status names the stale scope with the reminder and the current lead sees none. | `ok` | FR-008, D97, D99 |
| `gov-stale-work-finish` | A worker with stale project acknowledgement still finishes its begun request. | `ok` | FR-008, D97 |
| `gov-stale-work-defer` | A worker with stale project acknowledgement still defers its begun request. | `ok` | FR-008, D97 |
| `gov-stale-message-reply` | A worker with stale project acknowledgement still replies to an existing question. | `ok` | FR-008, D97 |
| `gov-stale-work-assign` | A lead with stale project acknowledgement still assigns work. | `ok` | FR-008, D97 |
| `gov-stale-assignee` | A stale assignee stays eligible: the roster marks it with the note acknowledgement_not_current and assignment with the wake override succeeds. | `ok` | FR-008a, R1-13, D97 |
| `gov-exception-expiry` | A live base-scoped deny blocks fresh sends and receipt replays until expiry. A live base-scoped allow permits both only for the selected base. When it expires, both are forbidden before and after re-acknowledgement. Reads by the affected worker while its effective digest differs from its acknowledgement carry the reminder (D99); the unaffected peer's reads carry none until the later publication removes send from the worker role itself, while the allow exception still names only the affected worker's base. | `ok`, `forbidden` | FR-013, R1-14, D99 |
| `gov-exception-deny-first` | A base-scoped deny listed before a project allow blocks the selected worker's send. A worker on another base can send. | `ok`, `forbidden` | FR-013, R2-4 |
| `gov-exception-allow-first` | A project allow listed before a base-scoped deny still permits a send only from the worker on the other base. | `ok`, `forbidden` | FR-013, R2-4 |
| `gov-notice-episode-return` | The worker acknowledged A. Publishing A, B, A, then C delivers one instruction change notice at B and one at C. | `ok` | D39, R1-23 |
| `gov-notice-expiry-identical` | After acknowledging the active exception and recording the inbox baseline, expiry adds zero notices, the first identical republication adds one, and the second adds zero. Reads by the worker while its effective digest differs from its acknowledgement carry the acknowledgement_stale reminder (D99). | `ok` | D39, R1-23, R1-14, D99 |
| `gov-notice-removed-role` | Removing the worker role and publishing the same export again leaves one notice containing the removed-role digest. | `ok` | D39, R1-23 |

### Peer authentication lockout

File `vectors/identity-lockout.json`, surface `http`, default setup `root`.

“A second peer stays admitted” is not a vector assertion. WP04 covers it in a Go test in `internal/identity` because the runner cannot select a second server-observed peer.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `identity-lockout-all-routes` | Five different invalid bearers across fresh connections lock every slice-1 operator-only route | `unauthenticated`, `busy` | FR-014, R1-7, N2-3, lockout-key-01M8PPBS#FR-002, D32 |
| `identity-lockout-expiry` | A persisted operator-class lockout refuses the peer until it expires | `busy`, `ok` | FR-014, R1-7, lockout-key-01M8PPBS#FR-001, D32 |
| `identity-lockout-class-operator` | Five operator-class failures lock operator routes. Agent, shared and registration routes still admit valid bearers from the peer. | `unauthenticated`, `busy`, `ok` | lockout-key-01M8PPBS#FR-001, FR-002, FR-007, FR-012, D32 |
| `identity-lockout-class-agent` | Five agent-class failures lock agent routes. Operator, shared and registration routes still admit valid bearers from the peer. Zero-based step 26 verifies that an operator can read the shared roster. The final step covers `program.read` under the agent-class lockout. | `unauthenticated`, `busy`, `ok` | lockout-key-01M8PPBS#FR-001, FR-002, FR-007, FR-012, D32, D40 |
| `identity-lockout-class-shared` | Five agent requests with unknown bearers lock the shared class. A valid operator bearer from the same peer still reaches an operator-only route, and agent and registration routes stay open. | `unauthenticated`, `busy`, `ok` | lockout-key-01M8PPBS#FR-001, FR-002, FR-007, FR-012, D32 |
| `identity-lockout-roster-shared` | Five unknown bearers on roster cause `governance.status` and roster to return `busy` with `Retry-After`. The operator-only probe from the same peer succeeds. | `unauthenticated`, `busy`, `ok` | D40, FR-004 |
| `identity-lockout-class-registration` | Five registration failures lock registration. Operator, agent and shared routes still admit valid bearers from the peer. | `unauthenticated`, `busy`, `ok` | lockout-key-01M8PPBS#FR-001, FR-002, FR-007, FR-012, D32 |
| `identity-lockout-known-expired` | An expired bearer presented after four failures returns 401. The next unknown bearer still receives 401 and locks the class. | `unauthenticated`, `busy` | lockout-key-01M8PPBS#FR-003, FR-012, D32 |
| `id-epoch-stale-bearer` | An indexed stale base bearer is refused and the agent-class counter stays at one. | `unauthenticated` | CR-S5-7, D32 |
| `id-epoch-stale-key-replay` | A stale registration key cannot replay its prior success, change its use count, mint a base or change the registration counter. | `ok`, `unauthenticated` | CR-S5-7, D32 |
| `id-epoch-stale-renew` | A stale predecessor cannot renew or change the agent-class counter. | `unauthenticated` | CR-S5-7, D32 |
| `id-epoch-stale-wrong-kind` | A stale base bearer on an operator route leaves the operator counter unchanged. | `unauthenticated` | CR-S5-7, D32 |
| `id-epoch-stale-locked` | Lockout takes precedence over lookup of a stale bearer. | `unauthenticated`, `busy` | CR-S5-7, D32 |
| `identity-lockout-known-renewed` | A renewed-away bearer presented after four failures returns 401. The next unknown bearer still receives 401 and locks the class. | `ok`, `unauthenticated`, `busy` | lockout-key-01M8PPBS#FR-003, FR-012, D32 |
| `identity-lockout-retired-reissue` | After a real renewal, issuing a registration key with the predecessor hash is refused. | `ok`, `state_conflict` | lockout-key-01M8PPBS#FR-004, FR-012, D32 |
| `identity-lockout-durable-clear` | An accepted operator bearer with an invalid query clears four failures. Four fresh failures then leave the operator class open for the valid probe. | `unauthenticated`, `request_invalid`, `ok` | lockout-key-01M8PPBS#FR-006, FR-012, D32 |
| `identity-lockout-wrong-kind` | A valid session bearer is forbidden on an operator route and leaves four failures intact. One more failure locks the operator class, and a shared route still admits the operator. | `unauthenticated`, `forbidden`, `busy`, `ok` | lockout-key-01M8PPBS#FR-001, FR-006, FR-012, D32 |

### Credential renewal and safe listing

File `vectors/identity-renew.json`, surface `http`, default setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `identity-renew-base` | A base credential renews itself and replays through the replacement bearer | `ok`, `unauthenticated` | FR-015, R1-9 |
| `identity-renew-session` | A session credential renews and replays through the replacement bearer | `ok`, `unauthenticated` | FR-015, R1-9 |
| `identity-renew-hash-conflict` | Renewing onto another credential hash fails | `state_conflict` | FR-015, R1-8 |
| `identity-list-no-hash` | Operator credential listing contains only the public credential members | `ok` | FR-016 |
| `identity-renew-base-lost-reply` | CLI restarts after a dropped base renewal reply and recovers the saved receipt | `outcome_unknown`, `ok` | FR-015a, R1-9 |
| `identity-renew-session-lost-reply` | CLI restarts after a dropped session renewal reply and recovers the saved receipt | `outcome_unknown`, `ok` | FR-015a, R1-9 |
| `identity-renew-revoked` | A revoked base cannot renew | `ok`, `unauthenticated` | FR-015, R1-8 |

### Join workspace mappings and approval

File `vectors/join-workspace.json`, surface `http`, default setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `join-workspace-reuse` | The operator runs the displayed map command, the agent runs the displayed use command, and a second join from the same clone reuses the approved mapping | `ok` | D15, R1-10 |
| `join-workspace-different` | Same base with a different reference must choose again | `ok` | D15, R1-10 |
| `join-workspace-omitted` | Omitted reference never matches an approved mapping | `ok` | D15, R1-10 |
| `join-workspace-other-base` | A second base with the same machine label records its own first-use mapping | `ok` | D15, D21, R1-10 |
| `join-workspace-mint-digest-recheck` | A changed digest blocks mint and offers a read of the current policy while keeping the approved mapping | `ok`, `choice_required` | FR-009a, R1-10 |
| `join-workspace-rejoin-digest-recheck` | Continuity rejoin with only a stale acknowledgement resumes with the current expiry and the acknowledgement stays stale. | `ok` | FR-009a, R1-10, D97, D99, D103 |
| `join-workspace-first-use` | A first reference records an approval in the join transaction | `ok` | D15, D21, R1-10 |
| `join-workspace-first-use-different` | A second reference after first use requires a workspace choice | `ok` | D15, D21, R1-10 |
| `join-workspace-first-use-omitted` | A join without a reference requires a workspace choice even on first use | `ok` | D15, D21, R1-10 |

### Send, read, acknowledge, reply and kinds

File `vectors/messaging.json`, surface `http`, default setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `msg-operator-role-handoff` | Even a verified live operator-named role produces the human handoff and no deliveries | `ok`, `choice_required` | FR-017, R1-18 |

### Programs and independent acknowledgement standing

File `vectors/program.json`, surface `http`, default setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `program-standing` | Program project uses a distinct scope, starts at none and becomes stale on change | `ok` | FR-011, FR-012, R1-15 |
| `program-configure-unchanged` | Identical program configuration keeps the digest and revision | `ok`, `unchanged` | FR-011 |
| `program-unknown` | Unknown program and unknown member project are refused | `not_found` | FR-011 |
| `program-standing-gone` | An away worker keeps its program standing; past held_until a directive change makes the gone worker's program standing stale while its project standing stays current. | `ok` | FR-003, J2-2, D109 |
| `program-standing-readd` | A removed and re-added project's sessions follow the program digest, including when the original digest returns | `ok` | FR-005, J-8 |
| `program-floors` | Floors are set only in the settings file. After the bus administrator sets two floors for the program and restarts, the member and operator views of `program.status` show the same digest and revision and no floor, and the same configuration is `unchanged`. An empty `floors` member is refused like any other. | `ok`, `unchanged`, `admin_setting_in_export` | D104, D112 |
| `program-floors-refused` | `program.configure` with `floors` is refused with pointer `/floors` and nothing is stored. | `admin_setting_in_export` | D112, FR-009 |

### Roster selection, offers and cancellation

File `vectors/session-offer.json`, surface `http`, default setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `session-offer-lead` | A live lead offers the intent selected from its roster, and acceptance without a workspace reference reuses the waiting intent’s reference | `ok`, `forbidden` | FR-004, N2-4 |
| `session-offer-operator` | The waiting agent reads each of two offers with an ordinary CLI join and runs the command from its own reply to decline the first and accept the second | `ok` | FR-004, FR-004a |
| `session-offer-operator-no-lead` | Without a joined lead, the operator reads a waiting selection. The non-lead is refused and the operator offers successfully with the same selection. | `ok`, `forbidden` | D40, FR-003, FR-005 |
| `session-cancel-available` | After cancellation, a CLI join reusing the pending bearer returns the cancelled intent and a fresh join command. The next CLI join gets a new intent. | `ok`, `state_conflict` | FR-005 |
| `session-cancel-offered` | Cancel an offered intent | `ok` | FR-005 |
| `session-cancel-workspace` | Cancel a choosing_workspace intent | `ok` | FR-005 |
| `session-offer-guards` | Unknown selection is refused and an offered intent cannot be offered again | `not_found`, `ok`, `state_conflict` | FR-004 |
| `session-offer-role-full` | An offer for a role with no room is refused like an already offered intent, so the lead cannot tell a full role from a stale selection. The refusal states `limit`, `occupancy` and `source`. | `ok`, `state_conflict` | D112, FR-014 |
| `session-cancel-guards` | Unknown and terminal intents cannot be cancelled | `ok`, `not_found`, `state_conflict` | FR-005 |
| `session-offer-issuer-removed-accept` | The recipient can accept an outstanding offer after the issuer's lead role is removed while the target role has an open slot | `ok` | FR-004, FR-007, R2-5 |
| `session-offer-removed-lead` | A former lead is forbidden from making a fresh offer after the published role is removed | `ok`, `forbidden` | FR-007, R2-5 |
| `session-offer-removed-lead-replay` | Removing the published lead role prevents release of a successful offer receipt | `ok`, `forbidden` | FR-007, R2-5 |
| `session-offer-stale-lead` | A lead with stale project standing can offer while the lead role remains published | `ok` | FR-007, R2-5 |

### Session refresh, status and removal

File `vectors/session.json`, surface `http`, default setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `ses-status-own-readiness` | Own status includes readiness, a peer view omits it, and the lead roster shows it | `ok` | D6, N2-6 |

### Strict reopen of the store at server start

File `vectors/store-reopen.json`, surface `store`, default setup `project`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `st-format-2-unknown-member` | Strict reopen refuses a current-format record with only an unknown member (historical ID) | `record_corrupt` | D3, R1-19 |
| `st-newer-format-3` | Server start and controller migrate refuse a format-9 store, one step past the format the contract names (historical ID) | `migration_required` | D3, R1-19 |
| `st-format-2-binary-refuses-format-3` | The pinned format-2 binary refuses a valid store restamped to format 3 before changing its bytes; the restamp reads the current format, so the vector holds across format changes. | `migration_required` | CR-S5-7 |
| `st-format-4-binary-refuses-format-5` | Risk: an older binary opens the upgraded store. The pinned format-4 binary (218db550) refuses a format-8 store with migration_required and leaves its bytes unchanged; the candidate then reopens it strictly. | `migration_required` | D109, NFR-004, CS-VER |

### Persisted-record vectors (server stopped before every store assertion)

File `vectors/store.json`, surface `store`, default setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `st-program-record` | A governance/programs record survives strict reopen | none | D8, R1-1 |
| `st-lockout-record` | A identity/lockouts record survives strict reopen | none | D8, R1-1 |
| `st-approval-scope-reopen` | Strict reopen accepts mixed approval forms and refuses each half-scoped intent form | `record_corrupt` | D36, approval-scope-01M8Q5TG FR-001, approval-scope-01M8Q5TG FR-005, approval-scope-01M8Q5TG FR-006 |

### Offline migration of the slice-1 store

File `vectors/store-migrate.json`, surface `store`, default setup `root`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `st-migrate-slice1` | Migrate the checksummed slice-1 store offline through formats 1 to 8, with all seven journal rows referencing the format-1 snapshot and the 6 to 7 row holding the digest of the settings file the run published. After strict reopen, the pending delivery and open obligation are unchanged at their original keys. | `ok` | FR-021, R1-3, N2-5 |
| `st-migrate-format-2` | Migrate a genuine format-2 store through 3, 4, 5, 6, 7 and 8 and verify epoch 1, the snapshot, journal and strict reopen. | `ok` | CR-S5-7 |
| `st-migrate-format-3-unchanged` | A current store needs no migration and leaves bytes and snapshots unchanged. | `unchanged` | CR-S5-7 |
| `st-migrate-corrupt-identity-rollback` | A corrupt credential rolls back an earlier valid rewrite and preserves the original store, generation, journal and snapshot. After repair the retry starts at format 2 and ends at format 8. | `record_corrupt`, `ok` | CR-S5-7 |
| `st-migrate-legacy-approval` | A legacy intent approval survives migration from format 2 to 8 byte-for-byte. | `ok` | CR-S5-7 |
| `st-migrate-scoped-approval` | Migration refuses a half-scoped intent approval. After repair, the legacy and scoped rows survive 2 to 8 byte-for-byte, with their revisions and generations intact, and the store strictly reopens. | `record_corrupt`, `ok` | CR-S5-7, D36, D37 |
| `st-migrate-format-4-acknowledgements` | From a store written by the pinned format-4 binary and stamped back to format 3, whose project acknowledgements hold old-formula digests and with an outstanding delivery: migrate 3 to 4 to 5 to 6 to 7 to 8, keep each digest and mark it stale, keep the delivery record byte-for-byte, stamp the current format, reopen strictly; the roster keeps the stale worker eligible with the note, status names the stale project scope, inspect serves the current digest, which D112 changed, and one acknowledgement clears the staleness. | `ok` | FR-001, NFR-002, D95, D96 |
| `st-migrate-format-4-corrupt-acknowledgement` | On a store written by the pinned format-4 binary and stamped back to format 3, a corrupt project acknowledgement stops the 3 to 4 step with record_corrupt naming membership/acknowledgements; the store file bytes, format 3 and the empty journal are unchanged. | `record_corrupt` | FR-001, D96 |
| `st-migrate-format-5` | Risk: the 4 to 5 migration loses data or lets a format-4 retired session resume. From a store written by the pinned format-4 binary (a worker retired by rule with a valid deadline and a pending assignment, a gone reviewer, a live lead): migrate 4 to 5 with a format-4 snapshot holding the source records; every session row gains away_episode 0, away_since null and returned_at null; the retired row gains retirement with cause deliberate at its retirement deadline (A-5); the gone row keeps the retirement deadline captured from the format-4 server; the delivery and obligation are byte-for-byte unchanged; strict reopen, then the roster, the status readback of the cause and the open obligation. | `ok` | D109, NFR-004, A-5, CS-VER |
| `st-migrate-format-5-rollback` | Risk: the upgrade cannot be rolled back. Rollback rehearsal: after the 4 to 5 migration and a candidate reopen, migration_snapshot_restore puts the pre-upgrade snapshot back; the delivery, obligation and session records are byte-for-byte the pre-upgrade ones, and the pinned format-4 reader (server_start with secondary_executable format_4) reopens strictly and serves the outstanding assignment. Harness choice: a snapshot put-back action plus a format-4 server, not the restore command. | `ok` | D109, NFR-004, CS-VER |

**Format-4 sequence executed by WP03 (D96).** The two vectors above are the
executable part of K-2. The harness cannot yet assert an absent member, inspect
a format-3 snapshot whose generation is known only at run time, or run a
format-3 binary, so WP03 executes these stages in
`internal/storage/migrate/step4_test.go` and reports them against D96:
1. A format-3 project acknowledgement carrying `notified_digest` migrates with
   the member removed, `state` `stale` and `digest` unchanged; a program
   acknowledgement keeps its bytes.
2. The pre-migration snapshot is format 3 with the source generation; restoring
   it with the format-3 binary reopens strictly with the outstanding delivery
   intact (cutover rollback rehearsal, contract-standard 9.15).
3. Snapshot and restore of the upgraded store reopen strictly at format 4.
4. Rerunning the step on an upgraded store changes nothing (`unchanged`).
5. A corrupt acknowledgement leaves no partially upgraded store.

When WP03 raises the anchor it changes `schemas/store/storage-meta.schema.json`
`format_version` to 4, the `current_format` harness value and the
`st-newer-format-3` refusal to a format-5 store in the same commit, and widens
the vector schema's `migration_snapshot_inspect` `format_version` enum to
include 3 if it adds the snapshot check to the vector.

## Request-related discussion

File `vectors/work-related.json`, surface `http`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `msg-work-related` | Related discussion excludes third parties, preserves open work, replays once and reaches a successor lead. | `ok`, `not_found`, `request_invalid` | M5, SC-004, O1, D109 |

## Cooperative cancellation (slice 3)

File `vectors/work-cancel.json`, surface `http`, setup `team` (includes a CLI repeat).

| Vector | Risk guarded | Codes | Cites |
|---|---|---|---|
| `work-cancel-cooperative-finish` | Lost outcomes, duplicate notices, delegated authority and away-assignee notice delivery. | `ok`, `unchanged`, `forbidden`, `state_conflict` | O3, O5, FR-002, FR-003, D109 |
| `work-force-cancel-away` | A lead cannot act on an away session at once: a forced cancel withdraws a delivery still leased by an overdue, unswept assignee, as for a gone holder, and the assignee's stored session and lease are unchanged. | `ok` | D10, O6, D109, SM-delivery |

### Holder defer (slice 3, WP05)

File `vectors/work-defer.json`, surface `http`, setup `team` (includes CLI transport coverage).

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `work-defer` | Nonholders or missing declarations cannot return work; a defer re-arms exactly one alert and remains cancellable without force; after cancellation and republication an identical repeat of the first defer replays its saved pending result with replayed true. | `ok`, `state_conflict`, `request_invalid`, `not_found`, `forbidden`, `busy` | D5, FR-004, PP-4, PP-7, D97 |
| `work-defer-two-open` | Deferring one request retains its open obligation when another finishes. | `ok` | D5, SC-002 |
| `cli-work-defer` | The flag-only declaration reaches the server, and server refusals keep their shape through the CLI; a stale holder reaches the ordinary state check. | `ok`, `state_conflict`, `request_invalid`, `not_found`, `forbidden`, `busy` | D5, FR-004, D97 |

### Capacity proposals (slice 3 follow-up, WP01)

File `vectors/capacity.json`, surface `http`, setup `team` (includes CLI transport coverage).

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `capacity-proposal` | A proposal changes effective capacity or roster eligibility, accumulates instead of replacing, replays as a second record, names a role outside the policy, crosses projects, or a stale member is refused capacity, unlike every other D97 operation: its replay, a new proposal and its read succeed with `acknowledgement_stale`. | `ok`, `request_invalid`, `forbidden`, `busy` | FR-002, FR-003, NFR-002, NFR-003, C-002, D97 |
| `capacity-proposal-cli` | The CLI drops or mistypes the integer limit, or the read loses the effective capacity. | `ok` | FR-002, FR-003 |

### Commitments (commitments WP02)

File `vectors/commitments.json`, surface `http`, setup `team`. Seat ownership needs the slice-4 seat operations, so its positive cases are in slice 4 (`commitment-create-seat`).

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `commitment-create` | A member creates a commitment owned by a seat or role not its own; a role that allows several holders owns one, or the refusal shows a worker where the limit is set (it carries the limit only); an unknown owner, a session-named project, two owners or a missing operator project are accepted; a replay records a second commitment; a stale member is refused a commitment operation, unlike every other D97 operation (its replayed create, a new create and its read succeed with `acknowledgement_stale`); another project's commitment is visible; the operator's credential id reaches the record; a create or read view omits the stored revision, generation, created_at, updated_at or last_change. | `ok`, `request_invalid`, `forbidden`, `not_found`, `retry_key_reused`, `busy`, `role_owner_ambiguous` | FR-002, FR-012, NFR-001, NFR-003, NFR-004, D104, D97, D112 |

### Declared waits (declared-waits WP01)

File `vectors/waits.json`, surface `http`, setup `team`. The contract clock supplies deadlines relative to declaration and gives successive declarations distinct timestamps.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `waits` | A declaration crosses project or holder boundaries, restarts a continuous hold, accepts a deadline past its cap, or stores an operator credential id. Replay must check current authority, and a stale acknowledgement must warn. Project and operator queues must return the exact open waits in order and respect the kind filter. Coverage follow-up (2026-12-22, agent-bus#301 items 17 and 20): the assignee of an ended request is sent to the requested view, which cannot show it the request; a stale acknowledgement blocks a renewal or a clear of the caller's own wait, or either drops the warning. | `ok`, `request_invalid`, `forbidden`, `not_found`, `state_conflict`, `retry_key_reused`, `busy` | FR-002, FR-003, FR-010, FR-011, NFR-003, C-003, D108 |

File `vectors/wait-end.json`, surface `http`, setup `team`.

| Vector | Risk | Result codes | Requirements |
|---|---|---|---|
| `wait-end` | Ended and parallel waits reset the renewal budget, a session can record an operator decision, replay bypasses current authority, or an event meets a different ref or project. Commitment and request closure must finish dependent waits and clear the subject’s own waits in the same transaction. Post-merge review (2026-12-22): a replacement or parallel declaration extends the hold after the renewal is spent, or a worker that never renews extends it by re-declaring with a later deadline, uncharged; a spent-budget re-declaration past the cap loses the operator handoff; a renewal to a past deadline is offered the renewal at the cap; the read named for an ended request cannot show it to the caller; a wait opens on a commitment or request that has already ended, or that precondition is applied to a replay; a refusal leaves the caller to rebuild a command the bus knows (the renewal at the latest deadline, the operator handoff with the deadline asked for, the history view for an ended wait), or gives a session a command that is not scoped to its conversation. Follow-ups of agent-bus#301 (2026-12-22, D108 points 10 and 11): a session renewal that does not extend is charged, shortens the wait, or is refused `renewal_limit` or, at an operator-set deadline past the cap, `deadline_too_far`; that rule is applied to the operator, to an ended wait or to a past deadline; a malformed renewal deadline is offered the renewal at the cap; an owner's retry of a saved declaration is `state_conflict` after its commitment is kept or withdrawn; a retry returns the receipt to a caller that no longer holds the lease or owns the commitment, or opens a wait or a hold. | `ok`, `forbidden`, `request_invalid`, `not_found`, `state_conflict`, `retry_key_reused`, `unauthenticated`, `busy` | FR-004, FR-005, FR-006, FR-007, FR-010, NFR-003, C-002, C-003, C-004, SC-003, SC-004, D108 |

### Ending, pausing and resuming commitments (commitments WP03)

File `vectors/commitment-end.json`, surface `http`, setup `team`. The owner is the limit-1 reviewer role: the owner test for a seat is the same comparison, and seat operations have no Slice 1 schemas.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `commitment-end` | Someone other than the owner keeps a commitment, or it is kept without evidence; a member that is not the lead withdraws; a session pauses or resumes; a second pause restarts the hold, or resume leaves the clock where the pause held it; an ended commitment is kept, withdrawn, paused or resumed; a replayed keep or withdraw is applied twice; a stale member is refused a keep or a withdraw, unlike every other D97 operation (the replayed withdraw and keep, a new create and a new withdraw succeed with `acknowledgement_stale`); another project's session keeps or withdraws the commitment; an operator write records the credential id; each lifecycle route ignores the peer lockout. | `ok`, `unchanged`, `request_invalid`, `forbidden`, `not_found`, `state_conflict`, `unauthenticated`, `busy` | FR-008, FR-009, FR-015, NFR-001, NFR-003, NFR-004, D104, D97 |

### Commitment progress (commitments WP04)

File `vectors/commitment-progress.json`, surface `http`, setup `team`. One `cli` step owns the `--relates-to` prefix rule end to end.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `commitment-progress` | A commitment-tagged message is refused, lost, delivered to the lead itself or not counted; a named recipient is dropped; a read, delivery or header projection rejects the commitment relation; an untagged message, a work_ref that only contains a tracked ref, or a repeated begin (`unchanged`) counts as progress; assign or begin on a tracked ref is not counted; the CLI misroutes a `cm-` id; another project's session tags the commitment; a kind other than question, progress or blocker is tagged; an ended commitment records progress. | `ok`, `unchanged`, `request_invalid`, `not_found`, `state_conflict` | FR-003, FR-004, SC-003, NFR-001, NFR-003, C-003, D104 |

### The absence ladder (commitments WP05)

File `vectors/commitment-ladder.json`, surface `http`, setup `team`. It runs on the contract clock (`--logical-time` with a `contractclock` candidate). Each vector republishes the policy with small commitment thresholds and the worker role at limit 1, so the worker can own a commitment. Stages are entered exactly at `due_at` on the contract clock (NFR-007: within one sweep interval and 1 s). `TestOperatorChannelStep` (`internal/manager/steps_test.go`) owns the operator seam and the program floor on N.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `commitment-quiet` | Untagged activity prevents quiet; the owner is not prompted, or the lead is told twice; a lead-owned commitment alerts the lead twice; the stage is entered late or its alert ids are not recorded; tagged progress does not end the episode; an owner that is only away is treated as gone (the commitment is not paused with source `away`, or the lead gets a second quiet instead of the away note); after the 72-hour hold a prompt is held for the gone owner, or the unreachable owner is not recorded. | `ok` | FR-004, FR-005, SC-001, SC-003, NFR-002, NFR-007, D104 |
| `commitment-ladder` | A shortened window is not picked up, or erases the response window (unresponsive anchored to `due_at`); unresponsive is late or records no operator step; the lead is not told at unresponsive; abandoned is late, repeats, changes the commitment, or acts on open work; the proposal is missing; progress at abandoned does not start a new episode. | `ok` | FR-005, FR-006, FR-007, SC-002, C-002, NFR-002, NFR-007, D104 |
| `commitment-pause` | A pause does not hold quiet or unresponsive; the away limit never fires; resume keeps the old clock. | `ok` | FR-007, FR-008, NFR-007, D104 |
| `commitment-restart` | A restart re-enters a stage or repeats a prompt; an alert for an absent lead is lost, is not delivered to the next lead, or is delivered again at the next start; an unresponsive step's retained alert is lost or repeated; the lead's own away notes are missing or repeated on its returns (counted, order not asserted); a delayed sweep leaves the commitment of an owner that lapsed before it unpaused. | `ok` | FR-005, FR-006, NFR-002, SC-004, D104 |
| `commitment-away` | A lapse leaves the owner's commitment running; the owner's return leaves the away pause or keeps the old clock; a commitment created while its owner is away starts its clock; an operator pause on an away-paused commitment answers `unchanged`, or is cleared by the return; at the 72-hour instant `commitment_abandoned` runs before `away_hold` (asserted: stage none, the episode unchanged, clock_start equal to held_until, and no stored `commitment_abandoned` message for the commitment); after the hold the ladder does not proceed as for a gone owner. Runs on setup `lease-expiry-team` with default thresholds. | `ok` | D109, FR-012, FR-007, FR-008, SM-session |

### Waits hold the ladder (declared-waits WP03)

File `vectors/commitment-wait.json`, surface `http`, setup `team`. It runs on the contract clock (`--logical-time` with a `contractclock` candidate). The policy sets W 2 s, N 2 and an away limit of 8 s with a 6 s lease, so the worker can own each commitment. Each scenario's commitment is withdrawn when it ends, and every alert read after the first uses `after`, so a read asserts exactly the alerts published since the previous one. Deadlines the bus computes are bound from one response and compared with a later one, never with a harness stamp.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `commitment-wait` | An open wait does not hold the ladder, or a held commitment prompts or alerts; the read hides the hold or the next stage, or `next_due_at` is not the deadline the ladder uses; an expiry is lost, late, repeated, or enters quiet while another hold remains; a wait declared during an episode closes it, or the held time is charged at resume; a replacement wait, a pause or an extension moves the away limit; an expiry tied with the away limit enters quiet; an operator resume ends a wait's hold; a met wait is not progress; a failed wait is silent; an expiry during downtime is lost or applied twice; an alert does not say who it is for, what to run, why a commitment was abandoned, or that its owner was never told. | `ok` | FR-003, FR-005, FR-007, FR-008, FR-009, FR-011, FR-015, FR-016, NFR-002, NFR-007, SC-002, SC-005, C-002, D108 |
| `commitment-wait-tracked` | Post-merge review (2026-12-22): a commitment tracks a request's work ref and also awaits that request. A failed finish, or a terminal cancel, fails the wait and enters quiet, and the tracked progress of the same step then resets the stage: the read shows stage `none` while the owner and lead hold a quiet alert, and a second alert follows a window later. The read must show `quiet` with both alert ids and `last_progress_at` at the step's own instant, and each of the owner and the lead must have exactly one alert. It runs on the default policy and needs no clock: the stage is entered by the failing transaction. | `ok` | FR-004, FR-005, NFR-002, C-002, D104, D108 |

### Lead absence (commitments WP06)

File `vectors/lead-absent.json`, surface `http`, setup `team`. It runs on the contract clock (`--logical-time` with a `contractclock` candidate). The settings file sets a 6 s lease and `lead_absent_seconds` 4; its floor of 10 s for the program makes T 10 s. The lead's lease expiry is the departure throughout. The vector ends with the server stopped, reading the stored absence record.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `lead-absent` | A project that owes nothing is raised; a lead that is away and returns before T is raised; the lead's own away notes are missing or repeated on its returns, or the floor is ignored; no alert reaches the next lead; a second create during a raised absence opens a second step and alert; a restart delivers the alert again; an open obligation alone does not raise; an operator create with no live lead opens an absence whose record loses the `lead_absent` rule attribution or carries an actor. | `ok` | FR-010, FR-011, NFR-002, C-002, D104 |

### The away note (seat-lifecycle-resume, D109)

File `vectors/session-away.json`, surface `http`, setup `lease-expiry-team` (84 s session lease). It runs on the contract clock (`--logical-time` with a `contractclock` candidate): each lapse is an inline logical schedule followed by a sweep, with no wall-clock wait. The note's inspection command is asserted exactly on the alert body's last line and then run with the same tokens plus `--json`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `alert-session-away-note` | A lapse to away sends no note, or more than one after a later sweep; the note is worded as an alarm, loses its session subject or `away` detail, or its last line is not the inspection command for the receiving lead; that command does not run from a lead-only profile; a second lapse sends no note or reuses the first episode. | `ok` | D109, FR-002, FR-013, SM-session |
| `alert-session-away-retained` | A note raised with no live lead is dropped, closed by the session's return, or rendered with another conversation: it is published once to the next lead after the worker already returned. | `ok` | D109, FR-002, SM-session |
| `alert-session-away-lead-own` | A lead's own lapse leaves no note: it is published when the lead returns in place. | `ok` | D109, FR-002, SM-session |
| `alert-session-away-restart` | A restart publishes the away note again, or loses the away row's `since` and `held_until`. | `ok` | D109, FR-002, NFR-005, SM-session |

## Slice 3 advisory stall episodes

File `vectors/work-stall.json`, surface `http`, setup `team`. It runs on the contract clock (`--logical-time` with a `contractclock` candidate). The configured 10 s threshold is tested by the vector; `internal/governance/digest_test.go` covers the 3600 s default.

| Vector | Risk guarded | Result codes | Cites |
|---|---|---|---|
| `work-inactive` | Heartbeats and reads cannot hide inactivity; related progress resets its clock under a configured 10 s threshold (the accessor table covers the 3600 s default); a retained current episode publishes once after restart, preserving open work. | `ok` | stall-detection, SEM-4, D109 |
| `work-assignee-gone` | While the assignee is away its leased claim and pending work raise no alarm; past held_until pending work alerts without reassignment and held work uses only delivery_stalled; a return re-arms not_begun and a second departure raises one new assignee_gone episode; retirement cannot duplicate it. The alerts raised together at held_until are asserted as one stored alert per rule and target, in either order. | `ok` | stall-detection, SM-obligation, D109 |
| `work-not-begun-return` | A not_begun alert retained without a lead closes when its assignee goes away and is not published to a lead arriving after the return; after an in-place return the not_begun and inactive clocks restart from the return time with a new episode, each delivering exactly one alert (agent-bus#182, D109). | `ok` | stall-detection, FR-008, D109 |
| `work-away-no-alarm` | A lapse stalls work or raises a work alarm: with one leased and one pending item, the lead holds only the away note until held_until; delivery_stalled and assignee_gone follow it, one stored alert per rule and target, in either order. | `ok` | D109, stall-detection, D6, SM-session |

### Work-read facts (slice 3 follow-up, WP03)

File `vectors/work-read-facts.json`, surface `http`, setup `team`. It uses the same 10 s inactivity policy as `work-stall.json`.

| Vector | Risk guarded | Result codes | Cites |
|---|---|---|---|
| `work-read-facts` | Work reads omit or misstate the cancellation request, the last defer or the live stall rule; a stall survives progress or an assignee return; `since` is estimated instead of the alert's time; a successor lead sees less; a read changes state. | `ok` | FR-005, stall-detection, D109 |

### Request hold (declared-waits WP04)

File `vectors/work-wait.json`, surface `http`, setup `team`. It runs on the contract clock (`--logical-time` with a `contractclock` candidate). The policy sets a 3 s inactive window with a 6 s lease, and a not-begun threshold far beyond the vector, so every alert is an `inactive` alert. Each scenario's request is completed when it ends, and every alert read after the first uses `after`, so a read asserts exactly the alerts published since the previous one. Reads of work and waits assert the scenario's own row and ignore the rows of earlier scenarios.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `work-wait` | A held request goes inactive, or progress during the hold re-arms the rule; `work.read` hides the open waits or shows one of two; a met or cleared wait alerts at once, or restarts the window from the old activity; a met wait leaves an earlier inactive episode open, so its stall stays and the next alert is de-duplicated; a clear after an inactive alert alerts again or moves the stall's onset; an expiry raises nothing, raises late, is de-duplicated against an earlier inactive alert, or alerts again later; the holder is not told at expiry or failure, is told twice, or is sent ordinary inactive alerts; an expiry raises while another wait still holds the delivery; a defer leaves the wait attached, or its old deadline alerts on the re-begun request; completing held work leaves its wait open; a failed awaited request is silent; a send receipt does not say whether it recorded progress for the request. | `ok` | FR-002, FR-005, FR-007, FR-008, FR-009, FR-011, FR-017, NFR-002, NFR-007, SC-001, C-002, D108 |

## Seat entry point (D110)

| Vector | What the test asserts | Behaviour owner |
|---|---|---|
| `cl-launch-seat-workspace` | Compare explicit paths against the bound workspace. | WP06 |

## External signals (D128)

File `vectors/signals.json`, surface `http`, setup `team`. The vectors run on the contract clock (`--logical-time` with a `contractclock` candidate): every lead step, settling time and expiry is passed by a logical `wait`, and each report's `observed_at` is a `set_time` stamp. A `wait` in these vectors moves the contract clock and sweeps without pausing in real time, because no attach child or heartbeat runs in them. Each vector sets a 3600 s session lease and stops the fixture heartbeats, so the three sessions stay live with no background requests, and names its own `signal_delivery`. The producer is the actor `producer` with the bearer `producer.bearer`, issued by `signal.issue` in the vector. Each inbox is read with `message.read` and `kind=alert`, and a session that must not hear holds no item. Cites are requirements of the external-signals mission. The restore case and the report from another host need an offline step or a second address, so they are Go tests.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `sig-lead-acks` | The lead's message lacks the deadline, what to do or when the bus tells the seats itself; the seats are told during the lead step, or after the lead acknowledged in time; status does not show the stage or who acknowledged. | `ok` | FR-001, FR-002, FR-007, FR-008, FR-022, D128 |
| `sig-lead-silent` | A lead that never acknowledges leaves its seats untold; the seats are told before the lead step ends; the lead is sent the same level twice when its seats are told. | `ok` | FR-009, FR-023, SC-001, D128 |
| `sig-no-lead` | With no live lead, the seats wait for a lead step that nobody can end. | `ok` | FR-009, D128 |
| `sig-short-warning` | An `urgent` with less than 600 seconds is refused, or is not flagged in the answer and in status; a lead step runs although it would leave the seats under 300 seconds. | `ok` | FR-003, FR-010, SC-002, D128 |
| `sig-policy-all` | The policy `all` still tells only the lead, or gives the lead a lead step; a rise from `notice` to `urgent` waits. | `ok` | FR-006, SC-004, D128 |
| `sig-settle` | A drop is sent at once; a drop that reversed inside 120 seconds is sent anyway; a drop that held is never sent; a lead whose seats the bus did not tell is not asked to pass the clear on; a seat that was never told hears the clear. | `ok` | FR-005, FR-012, FR-013, NFR-002, D128 |
| `sig-clear-reaches-told` | A told session never hears that the episode ended; a clear that fell due while the controller was stopped is lost, repeated or replaced by `unknown`; a lead whose seats the bus told is asked to pass it on. | `ok` | FR-013, FR-015, NFR-003, SC-003, D128 |
| `sig-expired-then-clear` | A silent producer leaves sessions believing the last level; the expiry is sent more than once; the told list is dropped at expiry so the clear reaches nobody; a lead arriving after the expiry is told nothing, or does not hear the clear. | `ok` | FR-014, FR-016, FR-013, D128 |
| `sig-clear-in-lead-step` | The lead step ends while a clear is settling and the seats are told of a level about to clear; the lead is not asked to pass the clear on. | `ok` | FR-012, FR-013, NFR-002, D128 |
| `sig-out-of-date` | A report more than 120 seconds old, more than 60 seconds ahead, or older than the newest applied is applied; a repeat of the same type, level and observed time sends again; an `urgent` without a deadline or another level with one is accepted. | `ok`, `state_conflict`, `unchanged`, `request_invalid` | FR-002, FR-005, D128 |
| `sig-producer-only-emits` | A producer credential is accepted on any other route that needs a credential; an operator, base or session bearer can report a signal. | `ok`, `forbidden`, `unauthenticated` | FR-018, FR-019, SC-005, D128 |
| `sig-type-refusals` | A report for a type the settings do not turn on is applied, or its refusal does not say why. The `type_not_issued` refusal has no vector: `power` is the only type a credential can be issued for, so it is a Go test. | `ok`, `not_found` | FR-019, FR-006, D128 |
| `sig-lockout-class` | A producer's failed logins lock out agents or the operator; a locked producer class still looks up credentials; the operator's signal routes stay open when the operator class is locked. | `ok`, `unauthenticated`, `busy` | FR-021, D128 |
| `sig-revoked` | A revoked producer credential still reports; revoking one credential ends another of the same name; a registered secret can be registered again; status does not show which credentials are valid. | `ok`, `state_conflict`, `unchanged`, `not_found`, `unauthenticated` | FR-018, FR-022, D128 |

## Join choices (D134)

File `vectors/join-choices.json`, surface `http`, setup `project`; `jc-choices-busy` uses `team`. The vectors were frozen before the route was served, and the served route passes them unamended. The membership test `TestJoinChoicesWritesNothing` owns what the fixture cannot show: a role that is not accepting, a reserved last place, the reduced limit of a role with commitments, and that the read writes nothing.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `jc-choices-read` | The wire shape drifts from the frozen schema, a pair that can be joined is not accepting, or a project's lead is not listed first. | `ok` | FR-001, C-006, D134 |
| `jc-choices-busy` | The read answers a peer that is locked out of the agent class. | `unauthenticated`, `busy` | FR-001, D40, D134 |

### Join outcome codes covered by Go tests (D134)

No vector step can call an MCP tool, and the ten join outcome codes are returned only by the `join_form` and `join_acknowledge` tools. So `coverage-delegation.json` delegates each of them to slice 4a with a `go_test` member, `<package directory>.<TestName>`, in place of a vector. The delegation gate (`TestCoverageDelegation`) allows `go_test` only for these ten codes, which it holds as a list; any other code with a `go_test` fails.

| Code | Go test |
|---|---|
| `join_form_unavailable`, `join_declined`, `join_not_accepting`, `join_choice_invalid`, `join_choice_stale`, `join_choice_conflict`, `join_form_busy`, `join_already_joined` | `internal/wake.TestJoinFormOutcomes` |
| `join_cancelled` | `internal/wake.TestCodexModeCancelLeavesUnbound` |
| `join_acknowledge_unexpected` | `internal/wake.TestJoinAcknowledge` |

The named test drives a built `agent-bus attach` over stdio as a scripted MCP client and calls no internal function. The gate reads the test's source and fails when:

- the test is not a top-level function in a `_test.go` file of the named directory;
- its file has a build constraint, so the untagged CI job may not run it;
- its body calls `Skip`, `Skipf` or `SkipNow`, or reads the environment (`os.Getenv`, `os.LookupEnv`, `os.Environ`);
- its body has no string literal equal to the code;
- its body does not call the attach harness helper (`startCandidateBus`) or has no `"attach"` literal.

Limits. The gate reads source and runs nothing. A literal present in a test does not prove that the test asserts it. The gate also cannot prove that the executable was built from this tree, that the test calls no internal function, that a helper the test calls does not skip, or that a file name ending in an operating system or architecture does not keep the file out of a build. The gate fails until the named tests exist.

## Agent names (D135)

File `vectors/names.json`, surface `http`, setup `project`; `names-continuity-keeps-seat` uses `lease-expiry-team`. The vectors were frozen before the server named a join, so they fail against a binary from before D135. A name in these vectors is literal, not a bound variable: `<machine>-<project>-<role>-<N>`. Cites are to mission `agent-names-seat-limits-01MAV0GT`.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `names-first-join` | A join by command mints a session with no seat, or names it otherwise than `<machine>-<project>-<role>-1`. | `ok` | FR-001, D135 |
| `names-second-join` | The number is counted for each machine, so two agents of one project and role both get 1. | `ok` | FR-001, FR-002, D135 |
| `names-retired-not-reused` | The number of a seat whose session left is given again. | `ok` | FR-002, D135 |
| `names-too-long` | A join whose name is longer than 48 characters is presented, or `enroll advance` hides the refusal. | `ok`, `seat_name_too_long` | FR-008, NFR-001, D135 |
| `names-too-long-at-acknowledge` | The name is checked only when the join is presented, so a number that gained a digit meanwhile mints a seat id over the limit. | `ok`, `seat_name_too_long` | FR-008, FR-002, D135 |
| `names-choices-too-long` | The join form offers a pair that the join then refuses for its name. | `ok` | FR-007, D135 |
| `names-continuity-keeps-seat` | A conversation that comes back by a continuity rejoin is named as a new agent, or loses its seat. | `ok` | FR-003, D135 |

## Project limits (D135)

File `vectors/project-limits.json`, surface `http`, setup `project`; `limits-forbidden-session` uses `team`. The vectors were frozen before the route was served and before the project seat maximum was enforced. `limits-project-full-join` fixes the refusal's `reason`, `limit`, `occupancy` and `source` and leaves the menu and the full roles to the membership tests. Cites are to mission `agent-names-seat-limits-01MAV0GT`.

| Vector | Risk guarded | Results | Cites |
|---|---|---|---|
| `limits-read` | The read shows a value other than the settings file's, does not say which values are built in, or lists roles in another order than lead first. | `ok` | FR-009, FR-005, D135 |
| `limits-read-unset` | An unset seat maximum reads as a number. | `ok` | FR-009, FR-005, D135 |
| `limits-forbidden-session` | A session bearer reads the operator's view of every project. | `forbidden` | FR-009, D135 |
| `limits-forbidden-base` | A base bearer reads the operator's view of every project. | `forbidden` | FR-009, D135 |
| `limits-forbidden-producer` | A producer credential is accepted on the read. | `ok`, `forbidden` | FR-009, D128, D135 |
| `limits-busy` | The read answers a peer that is locked out of the operator class. | `unauthenticated`, `busy` | FR-009, D40, D135 |
| `limits-project-full-join` | The project maximum is checked only when a join is presented, or the refusal reads as a full role. | `ok`, `choice_required` | FR-006, NFR-001, D135 |
| `limits-project-full-choices` | The join form offers a role of a full project. | `ok` | FR-007, FR-006, D135 |
