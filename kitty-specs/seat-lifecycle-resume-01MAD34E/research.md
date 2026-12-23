# Research: Seat lifecycle: resume instead of rejoin, and the away state

Phase 0 for `seat-lifecycle-resume-01MAD34E`.

**Method.** An Explore sub-agent (Claude Opus 5.5) mapped the lifecycle code on `feat/commitments` at 20b91b05. The orchestrator then rechecked each fact used here on `main` at 218db550, which includes agent-bus#243. Code citations are to `main` at 218db550 unless marked.

## R-1 Where a lapse becomes `gone` today

**Finding.** `endLease(tx, r, at, stopped)` (`internal/membership/expiry.go:49-96`) is the single place a lease lapse takes effect. It is reached from:
- the sweeper rule `session_lease` (`internal/membership/rules.go:14`, `:28`, `:47`);
- lazily, from `Authorize` in a writable transaction (`internal/membership/sessions.go:189-228`).

In one transaction it:
1. sets `gone` and the retirement deadline;
2. moves a bound seat to `uncertain` (`seat_evidence.go:169-179`);
3. stalls every leased claim with rule `delivery_stalled` (`messaging/stall.go:56-88`, D6);
4. flags pending assignments `assignee_gone` (`messaging/inactive.go:99-123`);
5. opens lead absence (`manager/absence.go:44`).

**Decision.** Split `endLease` into two steps:
- **lapse:** away, with no stall effects;
- **hold end:** today's effects, applied at the hold's end and timestamped then.

`stopped=true` (the seat-evidence release path, `seat_evidence.go:118`) keeps going straight to `gone`, because the backend confirmed the process ended: that isn't an absence.

**Alternatives.**
- Keep `gone` and add an `away` flag on it. Rejected: every `gone` consumer would need to check the flag (D6, D10, roster, alerts, mission C's guards). A separate state is enforced in one place (charter P4).
- Detect sleep on the client. Rejected by Kent's Q1 decision (option (a)).

## R-2 Retirement is irreversible today

**Finding.** Retirement is applied by `retire` (`expiry.go:98-108`), from the rule `retirement` or lazily. It keeps the record and the conversation index, and doesn't revoke the credential (`identity/credentials.go:156` has no membership caller). A retired bearer gets `not_member` (`sessions.go:227`). `session.join` admits a session bearer only for a `gone` session (`internal/api/pipeline.go:256-289`), and `joinSession` skips retired records (`join.go:274-296`), so a fresh join mints a new id.

**Finding.** Deliberate retirement (`session remove`, base-credential revocation, `restore`) and rule retirement both end in `retired`. Today they are told apart only by `last_change`.

**Decision.** Add `retirement {cause: rule|deliberate, at}` to the session record. The format-5 migration backfills it from `last_change` (`by: rule` with name `retirement` maps to `rule`; anything else maps to `deliberate`). Resume reads the field, never `last_change`. This follows Directive 6: an explicit field, not an inference from history.

## R-3 The resume entry point

**Finding.** `agent-bus session join --conversation <C>` is the continuity path (CLI define at `internal/cli/commands.go:189-197`). `expiredSession()` already names `agent-bus session join` without `--conversation` (`sessions.go:232-236`; Directive 6 review finding 7). Rejoin keeps the session id, swaps the credential and bumps `Incarnation` (`join.go:566`, `:570`).

**Decision.** No new operation. The resume entry point is `session.join` continuity, widened:
- **away:** accepted, resumes in place;
- **gone:** as today;
- **rule-retired within the window:** accepted, resumes;
- **rule-retired past the window:** refused `not_member`, with the exact enrol command (spec A-1, Kent; R-15);
- **deliberately retired:** refused `not_member`, with an exact next step to join fresh.

**Alternative.** A new `session.resume` operation. Rejected: it would duplicate join's continuity, approval and credential logic (charter P8, C-005), and mission C would then need two entry points.

**Seam (mission C).** Agreed with lab-worker-win in m-08e3j00tjzqtnjtpypbjax6glt and the correction that followed, recorded in mission C's research R-14:
- "Mission B's resume entry point" is `agent-bus session join --conversation <C>`;
- the past-window decision is that join intent, presented by C as a numbered question;
- C owns `resumeSeat` (`seat_join.go`), and B owns the session side.

## R-4 An away return in place

**Finding.** The heartbeat is `session.refresh` with no presence (`internal/wake/timers.go:101-132`), in a writable transaction.

**Finding.** Session-authenticated reads already renew the lease. `authorize(..., renewRead, writable, ...)` calls `renewRead` in the authorization transaction (`internal/api/pipeline.go:193`, `:315-316`; `internal/api/renew.go:45-50`). Writes renew on success (`renew.go:52-68`).

**Decision** (amended by the lead, m-t5tucw3mouglnis36siwiwz7hm). Any session-authenticated call with the session's own bearer, within the hold, resumes the away session in place. That covers both the renewing reads and the writes.
- `Authorize` moves the session to idle and renews the lease.
- It doesn't swap the credential or bump incarnation, so nothing about the identity changed.
- It re-arms the deadlines deleted at the lapse and clears the commitment pause.

*Superseded by R-14 finding 9: the pipeline reruns authorization writable for an away caller, so no call returns `session_expired` within the hold. The rest of this paragraph is history.* A read-only call that doesn't renew can't commit a state change. For such a call, the bus returns `session_expired` with the full `agent-bus session join --conversation <C>` next step, and that join resumes the session the same way. The implementer lists any such operation. None is expected on the agent's normal path, since the wake heartbeat, `message read`, `work read` and `session status` all renew.

**Wake client.** After sleep its first call is the heartbeat, so the normal path needs no client change. FR-011 covers the join path the supervisor already takes on `session_expired`.

**Hold-end race.** The resume and the `away_hold` rule both run under the store's write transaction. Whichever commits first wins:
- a resume that commits first deletes the hold deadline;
- a rule that commits first makes the session `gone`, and the call then takes the gone path (a join, which resumes it as `gone`).

No half-applied state is possible.

## R-5 What must not fire while away

**Finding.**
- A leased claim has an `inactive` deadline (`messaging/inactive.go:24-82`).
- A pending assignment has a `not_begun` deadline.
- `assignee_gone` is raised only by `NoteAssigneeGone`.
- `episodeOpen` treats `assignee_gone` as open while the delivery is pending and the assignee isn't live (`manager/publish.go:149-160`).

**Decision.**
- **At the lapse:** delete the session's `inactive` and `not_begun` deadlines without stalling.
- **On return:** re-arm them with fresh clocks (the `NoteAssigneeReturn` precedent, `inactive.go:125-151`).
- **At the hold's end:** `NoteAssigneeGone` and `StallHeldBy` run as today.

**Risk.** Every rule source that reads liveness must treat `away` as not live, or it would act as if the session were present. The plan lists them in IC-02.

## R-6 The away note

**Finding.**
- Alerts are `manager/alerts` records keyed `(rule, subject, episode)`, published at commit to the live lead and retained otherwise (`manager/alerts.go:15-113`, `publish.go:23-97`).
- `handover_uncertain` shows that a rule can publish without the stall machinery.

**Decision.**
- **Rule:** a new alert rule `session_away`, subject the session id, episode the session's away count (a monotonic `away_episode` on the session).
- **Text:** fixed catalogue text with "away since", "claims held until" and the `session status` command.
- **Retention and delivery:** like other alerts.
- **Episode:** it opens at the lapse and closes on return or at the hold's end. A restart republishes only open, unpublished records, so there's no second note (NFR-005).

**Alternative.** A new message kind. Rejected: it would duplicate retention and lead targeting.

## R-7 Commitments: the away seam

**Finding.**
- The seam is `manager.Service.SetAway(tx, project, id, away *Away, at)` (`internal/manager/lifecycle.go:199-215`), keyed by commitment id.
- `Away{Source, Reason}`; `pause.source` accepts only `operator` (`commitments.go:95-96`; store schema `manager-commitments.schema.json:128-132`).
- The owner is a role or seat (`commitments.go:130-133`).
- While paused, only `commitment_abandoned` can fire, at `pause.since + commitment_away_limit_seconds` (`ladder.go:56-77`; default 259200).

**Decision.** A membership→manager hook, `SessionAway(tx, session, at)` and `SessionBack(tx, session, at)`, wired like `LeadHook` (`internal/api/wire.go:121-125`).
- **Matching:** for each active commitment owned by the session's seat, or by its role with no other live holder, call `SetAway` with source `away` (reason fixed text) or nil.
- **Precedence:** an operator pause is never overwritten or cleared by the away hook. It takes precedence, and the hook skips commitments paused by the operator.

The hold (72 h) and `commitment_away_limit_seconds` (72 h default) are separate settings with the same value (lead m-m9r4uc5y04hbo87f4czfsmvd1z). Both are listed for agent-bus#252's single admin home.

## R-8 D6 and D10

**Finding.**
- **D6:** "A claim is never left `leased` by a holder without live authority, so a forced cancel (D10) always finds it" (`docs/design/state-machines.md:336`; rows D6 and D10 at `:352`, `:356`).
- **D10's forced-cancel guard** requires `stalled`, or the assignee `gone|left|retired` (`messaging/cancel.go:71-80`).

**Decision.**
- **D6:** amend the invariant to exempt a holder that is away within its hold.
- **D10:** the forced-cancel guard also accepts an away assignee.

FR-010 is proved by a vector: force-cancel a leased claim whose holder is away.

## R-9 Store format 5

**Finding.**
- `storage.CurrentFormat = 4` on `main` (mission A). Frozen shapes live in `internal/storage/migrate/frozen.go`.
- Format 3 was once widened in place (`frozen.go:19-22`).
- Mission C plans format 6 on top of this mission (m-msnu5wx0mrhzcwjutun0cn18eh, agreed).

**Decision.** One explicit 4→5 step (charter P15; contract-standard 9.15).
- **Sessions:** the state enum gains `away`, and sessions gain nullable `away_since`, `away_episode` and `retirement`.
- **Commitments:** `pause.source` gains `away`.
- **Alerts:** the alert rule enum gains `session_away`.
- **Backfill:** `retirement` for existing retired sessions (R-2), and `away_episode: 0`.
- **Rollback:** the step takes a format-4 snapshot. An older binary refuses a format-5 store with `migration_required` (`storage/format.go`).

## R-10 Testing time: logical clock

**Finding.** CI builds the candidate with `-tags contractclock` and runs every vectorgate with `--logical-time` (`.github/workflows/ci.yml:126`, `:144`, `:299`, `:308`). Vector `wait` steps advance logical time.

**Decision** (revised, R-14 finding 18). A plain `wait` pauses on the wall clock and replays fixture heartbeats, so a multi-day wait would hit the 6-minute vector timeout. Vectors cross the 72 h hold and the 7-day window with inline logical `schedule` steps (`internal/contracttest/run/harness.go:59-69`) and bounded fixture heartbeats. No test-only override of the constants, so NFR-001 holds.

## R-11 Contract impact

**Finding.** About 50 vectors across slices 1, 4, 4a and 5 mention `gone`, stalls, retirement or `session_expired`. Those whose outcome depends on a lapse becoming `gone` change. That's `lease-expiry.json` (`lx-gone`, `lx-retired`, `lx-expired-before-sweep`, `lx-restart-floor*`), `work-stall.json` (`work-assignee-gone`, `work-not-begun-return`) and the `work.json` stall vectors. Those that only count or name states gain the `away` value or are unchanged. The list is in `contracts/contract-deltas.md`.

**Decision.** One freeze row, **D109** (allocated by the lead, m-arj5nvrokje2ic6zjhktj0uluc), appended at the end of the table (m-htlle5f8cb5di5v4jfsho0lgp1).

## R-12 Directive 6 findings routed here

From the agent-bus#255 review:
- **Finding 10:** `attach` drops the reply's exact command. The fix is FR-012 (`internal/wake/supervisor.go:162-165`, `:457-468`; `attach.go:171-178`; `membership/join.go:239-242`).
- **Finding 7, the `session_expired` part (agent-bus#258):** FR-013. A grammar test parses every command this mission returns.

New warnings use agent-bus#257's command field after it merges (C-006). This mission adds no warning before then.

## R-13 Decisions recorded

| Decision Moment | Question | Answer |
|---|---|---|
| 01MAD357KCXE7EEZP1QCD8N3YA | What starts the hold | (a) every lapse makes the session away. Kent's decision, relayed by the lead, 2026-12-21 (m-1bazyotqrn5d0kuitb8zg7mtlq) |
| 01MAD358TZW3VVT1YGBDTEHWZN | Can a deliberate retirement resume | No; only rule retirement resumes. Decided by the lead (m-pcbkc4rpy7pgwptfolmr92mf4g) |

## R-14 Post-plan review round 1: dispositions

Codex gpt-6.2-astra at xhigh effort, read-only, 2026-12-21, against 7e9c4f5b. Verdict REJECT, 23 findings. The full text is kept with the orchestrator's notes. Each finding is decided below, and the artifacts above are revised to match. The lead ruled on findings 2 and 4 the same day (m-a5hc9pdgtxko9vjgbhtmk7oko6).

| # | Finding (short) | Disposition |
|---|---|---|
| 1 | `session join --conversation <C>` lacks project, role and workspace for a plain CLI caller; the pipeline gate runs before lazy expiry | Continuity resolves an omitted scope from the authenticated session id and validates any scope supplied. The pipeline gate applies due transitions first (finding 9). A vector runs the exact printed command from an ordinary saved CLI profile |
| 2 | An away join that keeps the bearer breaks CLI settlement and lost-reply replay | Decided by the lead (m-a5hc9pdgtxko9vjgbhtmk7oko6; spec A-4): an away join rotates and bumps exactly like a gone rejoin. Only the ordinary-call return stays in place. Lost-reply replay is unchanged |
| 3 | Removing an already rule-retired session is `unchanged`, so it could later resume | `session remove` and base revocation on a rule-retired session set `retirement.cause = deliberate` (an effect, not `unchanged`). Resume rechecks base revocation and epoch at redemption. CLI remove reconciliation checks the cause |
| 4 | Past-window approval can't run on the existing path | Out of scope: Kent chose (b) (spec A-1; R-15) |
| 5 | Wake can't route a retired heartbeat; the CLI can erase its binding on `not_member` and hide a deliberate refusal | A retired heartbeat within the window returns `session_expired` (resumable), so wake takes its existing continuity path. Past the window, or after deliberate retirement, the bus returns `not_member` with `next_step.command` = the exact fresh-enrol command, `agent-bus enroll advance --conversation <C> --role <R>`. The CLI drops its saved binding on that refusal, so the printed command starts fresh. An ordinary-profile vector proves it |
| 6 | A rule-retired session released its slot and conversation; an away session must keep its slot | Away keeps role occupancy and the conversation index for the whole hold (counted like gone today). A resume from rule retirement re-checks capacity and the conversation index. If either is taken, it's refused `not_member` with the exact enrol command. Enrolment then offers the free roles through the existing menu (`membership/choices.go:26-49`). No new code (C-005). Spec A-2 |
| 7 | Serialisation does not decide lateness; retirement is dated from the old lease | One deadline: in-place return needs `now < held_until`. At or after it, the hold-end effects apply first, in the same transaction, before the call is judged. Retirement deadline = `held_until + retirement_seconds`. The window counts from the recorded `retirement.at`, inclusive |
| 8 | Restart: catch-up skips `session_lease`, then `RestartFloor` extends live rows (`manager/catchup.go:11-25`, `membership/floor.go:11-32`) | Stored away rows keep their `held_until`. Catch-up applies `away_hold` and `retirement` due during downtime, in order, before readiness. Stored live rows keep today's restart grace (the floor); no change to that contract. A lapse after the floor follows the new path. Owning vector: `lx-away-restart`, crossing both deadlines |
| 9 | Pure reads (`wake.self`, `seat.status`) run read-only; poll rescans and rollback re-auth must not resume | The pipeline detects an away caller during authorization and reruns authorization in a writable transaction that applies the return. This covers every session-authenticated operation, so no read returns `session_expired` while within the hold. Poll rescans and the write-rollback re-auth go through a check-only path that never resumes. Documented: a status-line request wakes the session |
| 10 | The roster's second `!= gone` guard calls `SeatHold` on an away session; excluded rows lack detail | Exclude away before any live-only seat check. Excluded rows gain optional `away {since, held_until}`. Direct assignment to an away session refuses as an excluded candidate does today |
| 11 | Unpublished `inactive` alerts stay open while leased; return re-arms only pending | At the lapse, close the session's open absence-derived alarm episodes (`inactive`, `not_begun`). On return, re-arm both the leased `inactive` clock and the pending `not_begun` clock from the return time, without writing work activity. The positive control uses one leased and one pending item |
| 12 | Confirmed stop and deliberate departure have no away exit | `endLease(stopped)`, `session remove`, revocation and restore accept away: they remove `away_hold`, clear the pause and close the note episode in the same transaction. Launch, epoch and evidence checks are unchanged |
| 13 | The note needs a delivery id; closed episodes are skipped; lead absence is replaced | The alert record stores session, project, seat, role, since and held_until under the episode key. Publication does not depend on the episode still being open: it is retained until its message is committed. Lead absence opens once at the lapse, and hold end does not reopen it |
| 14 | Operator pause during an away pause; `SetAway(nil)` restarts the ladder; creation while away; tie at 72 h | The hook clears only a pause whose source is `away`. An operator pause set during an away pause replaces the source with `operator`. A commitment created for an away owner starts paused. Due ordering: `away_hold` sorts before `commitment_abandoned` at equal times |
| 15 | Cancel, remove, handover and readiness answer different questions | Note. SC-005 is narrowed to each command's actual effect. Handover keeps its own expiry; `handover_uncertain` may fire while away. Readiness is unchanged |
| 16 | The backfill timestamp is unspecified | `retirement.at` for an existing rule retirement = the stored `retire_deadline`. Where it is absent or unparsable, the cause is `deliberate` (no automatic resume). `away_episode = 0` (not nullable). A gone session at migration stays `gone` with its effects |
| 17 | Format pin, future-format fixture, snapshot source formats, frozen nested event | All four in K-2. Rollback proof: the pre-upgrade snapshot reopens with a format-4 reader with outstanding work intact |
| 18 | Multi-day `wait` steps run on the wall clock and send every fixture heartbeat | Use inline logical `schedule` steps (`contracttest/run/harness.go:59-69`) with bounded heartbeats, as R-10 now says |
| 19 | D109 misses consumers | Added to contract-deltas.md K-14 |
| 20 | Vectors marked unchanged assert gone after seconds | Reclassified in contract-deltas.md K-15 |
| 21 | Commands still reconstructed | Approval choices use the existing formatter (with `--project`). The note's command includes `--session <S>`. Running wake workers carry the reply's command to the channel and stderr. Skill lines that describe the pause or enrolment branching point to the returned action |
| 22 | Reader audit | Each reader's answer is recorded in IC-02. A held hosted seat blocks hosted disable while its session is away |
| 23 | Contract-first order, review effort, overlapping owners, pointers | Contracts and black-box tests land before implementation in each WP. Pointers corrected. One owning check per risk in quickstart.md |

## R-15 Past-window approval: out of scope

Kent decided (b) on 2026-12-21 (m-2gk2tvhs4937wdkq3b97idp7x0): past the 7-day window a session enrols fresh, and no approval path is planned. Review findings 4 and 5 recorded why the existing approval path couldn't have carried it.

## R-16 Post-plan review round 2: dispositions

Codex gpt-6.2-astra at xhigh effort, read-only, 2026-12-21, against 92e98445. Verdict REJECT. Round 1 stood at 6 resolved and 17 partly resolved, with 12 new blockers and 3 notes. That was the second review at this checkpoint, so the lead triaged it (m-hpzw0heg1bb7h0b66zqp8cdg02):
- Fix all of it in the plan.
- Rulings: spec A-5 and A-6.
- A scoped round 3 covers only the security-relevant deltas (items 2, 3 and 7 below, and A-6), because the widened join accepts an old bearer.

| Item | Round-2 findings | Fix in the plan |
|---|---|---|
| 1 | A1, B1 | The CLI keeps `workspace_ref` omitted on `session join` when it holds a saved session for the conversation (`cli/join.go:128-136`, `cli/grammar.go:180-187`). An explicit `--workspace` is still validated, and first enrolment keeps its default. K-7 runs the printed command from a different directory |
| 2 | A7, A9, B4, C4 | One admission rule in membership (data-model.md "Admission"). It advances every due transition (lapse, hold end, retirement) at its effective time, then judges the request. A first external request is told apart from a continuity join and from an internal recheck. A return survives a business refusal: the return commits and the rejected work doesn't. A held poll that meets an away caller ends with an empty result, and the client's next request returns it. Return sets state idle and presence idle, then applies any presence the operation supplies |
| 3 | A10, B5 | Effective state for a target. Roster, assignment and forced cancel judge the target's effective state at `now`, without advancing it, and a lead's request never counts as the target's return. The operator roster includes the away projection. The closed exclusion schema (`common.schema.json:1452-1478`) is widened |
| 4 | A11, B6 | At the lapse, the active `inactive` stall on each leased claim ends and its published message stays as history. After return, a new episode starts, with a return-time baseline that survives rule application and writes no work progress |
| 5 | A13, B7 | Note text is past tense: "Session <S> (<role>, seat <seat or none>) went away at <T>; its claims are held until <T+hold>." The command is rendered at publication for the receiving lead: `agent-bus session status --project <P> --conversation <lead's C> --session <S> --include-departed` (`cli/commands.go:211-217`). It runs from a lead-only profile in the K-5 vector |
| 6 | A17, B8 | The rollback rehearsal pins a format-4 reader built from `218db550` as its secondary executable. The format-2 check stays. The migration step array and journal counts are updated (`vectors/store-migrate.json:61-83`, `:113-119`; slice-5 `migrate-report.json:354-370`) |
| 7 | A20, B9, C6 | `rec-attach-rotation-lost` seeds gone. `msg-held-read` is extended for internal rescans, replacing the new rescan vector. `st-request-expiry`, `cli-lost-begin` and `gov-republish` are reclassified. `rec-rejoin-rotation-lost` owns the lost reply. New rejection vectors at the widened join cover a wrong session's bearer, a revoked base and a stale epoch. One owner per risk |
| 8 | A19, B10 | D109 adds the closed roster exclusion schema, slice-5 `controller.status` (`:135-140`, `:449-499`), the rule names `away_hold` and `session_away` in rule and change metadata, and the superseded rows `freeze.md:73`, `:154`, `:185`, `:351` and `surfaces.md:1613-1618`, `:1883-1903` |
| 9 | A21, C3 | A non-OK attempt replay keeps the bus's prerequisite command as `next_step.command`, with the attempt handle in `attempt` (`cli/attempts.go:500-507`, `:548-558`). Wake uses the returned acknowledgement choice instead of building one |
| 10 | A12, A14, B11, B12 | A confirmed stop during away dates its gone effects and retirement from the accepted stop evidence. A commitment starts paused only when its owner has an actual away holder, so a vacant owner keeps its owner-unreachable ladder. An explicit operator `commitment.resume` during away clears the pause, and the away hook doesn't re-pause until the next lapse |
| 11 | A22, C5 | The IC-02 reader table in plan.md takes Codex's C5 dispositions |
| A-5 | A3, A16, C2 | The migration maps every format-4 `retired` session to `{deliberate, at: retire_deadline or last change}` |
| A-6 | A5, A6, B2, B3 | `not_member` with `data.reason = "session_retired"`, as in spec A-6. Removal readback exposes `retirement.cause` to an authorized reader. Revocation and a stale epoch go to credential recovery |

Also fixed:
- the "standard library only" claim (`go.mod` has four direct modules; this mission adds none);
- the R-3 and R-8 pointers (`membership/join.go:566`, `:570`; `state-machines.md:352`, `:356`);
- the dispatch-effort wording;
- M-1's topology.

**Mission C** (C1) is told: `resumeSeat` must admit an eligible rule-retired session, since today it requires a future `retire_deadline` and its reconnect hint is gone-only. It must also consume B's same-session eligibility decision and recheck launch evidence, and `seatSlot(reclaim)` must not subtract a slot that retirement already released.

## R-17 Scoped round 3 (security deltas): dispositions

Codex gpt-6.2-astra at xhigh effort, read-only, 2026-12-21, against 8f7b0c13. The lead scoped this round to four deltas (m-hpzw0heg1bb7h0b66zqp8cdg02). Verdict REJECT, with 5 blockers and 4 notes, all fixable inside the existing test owners. Each is folded in below, and the artifacts are revised to match.

| # | Finding | Fix |
|---|---|---|
| 1 | Blocker: a quiet held poll's timeout snapshot uses `scanning=false`, like first admission (`api/longpoll.go:41`, `:62`) | Every post-wait snapshot is an internal recheck. `msg-held-read` gains a quiet-timeout case, and an independent reader asserts the caller stays away until its next external request |
| 1n | Note: the rerun is triggered only for an away caller, but a pure read can meet an unswept `gone` row whose retirement is due | The writable rerun is triggered whenever `advance` has a due transition. `lx-away-overdue-pure-read` checks the effective retirement timestamp. The return vectors assert presence idle on a plain return and `working` when supplied |
| 2 | Blocker: the operator roster has its own branch and schemas, and the CLI rejects `excluded` in operator responses (`roster/roster.go:97`; HTTP and CLI `project.roster.response.schema.json` :102, :116; `cli/shapes.go:73`) | Add an away-only projection to both operator schemas and the CLI validator. Quickstart row 21 runs through the operator CLI with one away and one live peer |
| 2n | Note: forced cancel may skip the target lookup | `work-force-cancel-away` uses a still-leased delivery and an overdue, unswept target, then asserts the delivery is withdrawn and the target's lease is unchanged |
| 3 | Blocker: conversation ownership spans `(agent, conversation)`, but the index key includes project and role (`surfaces.md:709`; `membership/sessions.go:152`; `join.go:276`) | Check conversation ownership across scopes, at resume redemption and at fresh admission. In `join-resume-conversation-taken`, the holder is in another role and the old role is free. `join-resume-away` asserts the away holder keeps its conversation |
| 3n | Note: a revoked base's session bearer still resolves; "refused" alone doesn't prove removal superseded rule retirement | `join-resume-revoked-base` presents the still-resolvable session bearer after real base revocation and asserts credential recovery. `join-resume-wrong-session` uses an otherwise eligible caller. `join-resume-after-removal` asserts the removal effect and reads back `rule → deliberate` before attempting resume. Stale epoch stays with the issuer tests, and the lost reply with `rec-rejoin-rotation-lost` |
| 4 | Blocker: `refusal_data.reason` rejects `session_retired` (`common.schema.json:1559`); in-window heartbeat with a taken slot or conversation has two answers | Admit `session_retired` in the shared enum. The fresh-conversation hint goes in `data.fresh_conversation: true` (the command itself is unchanged). The join-eligibility decision applies to every call: a heartbeat whose resume would be refused gets the `session_retired` refusal, not `session_expired`. The taken-conversation owner asserts the tag, `--project` and the hint |
| 5 | Blocker: a direct `session join` can swallow the refusal and retransmit with the base bearer (`cli/join.go:410`) | The CLI handles the tagged refusal before the ordinary join fallback. It clears only the matching binding, using the exact-entry comparison (`cli/bearers.go:166`), so a newer binding survives a delayed reply. The `join-resume-retired-past-window` owner exercises both a direct join and a heartbeat-first start |
| 5n | Note: A-5 isn't proved by strict reopen | K-2's migration fixture includes a format-4 row with a recent rule retirement and a valid deadline, and asserts `cause = deliberate` after migration |

Under the lead's ruling, these are folded in without a fourth round. Each WP review and the post-merge Codex review check them.
