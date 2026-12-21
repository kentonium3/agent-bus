# Research: Seat lifecycle: resume instead of rejoin, and the away state

Phase 0 for `seat-lifecycle-resume-01MAD34E`.

**Method.** An Explore sub-agent (Claude Opus 5.5) mapped the lifecycle code on `feat/commitments` at 20b91b05. The orchestrator then rechecked each fact used here on `main` at 218db550, which includes agent-bus#243. Code citations are to `main` at 218db550 unless marked.

## R-1 Where a lapse becomes `gone` today

**Finding.** `endLease(tx, r, at, stopped)` (`internal/membership/expiry.go:49-96`) is the single place a lease lapse takes effect. It is reached from:
- the sweeper rule `session_lease` (`internal/membership/rules.go:14`, `:28`, `:47`);
- lazily, from `Authorize` in a writable transaction (`internal/membership/sessions.go:189-212`).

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

**Finding.** `agent-bus session join --conversation <C>` is the continuity path (CLI define at `internal/cli/commands.go:189-197`). `expiredSession()` already names `agent-bus session join` without `--conversation` (`sessions.go:232-236`; Directive 6 review finding 7). Rejoin keeps the session id, swaps the credential (`ReplaceSession`, `join.go:546`) and bumps `Incarnation` (`join.go:550`).

**Decision.** No new operation. The resume entry point is `session.join` continuity, widened:
- **away:** accepted, resumes in place;
- **gone:** as today;
- **rule-retired within the window:** accepted, resumes;
- **rule-retired past the window:** an intent in `awaiting_approval`, which the operator answers with `project configure --approve-intent`;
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

A read-only call that doesn't renew can't commit a state change. For such a call, the bus returns `session_expired` with the full `agent-bus session join --conversation <C>` next step, and that join resumes the session the same way. The implementer lists any such operation. None is expected on the agent's normal path, since the wake heartbeat, `message read`, `work read` and `session status` all renew.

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
- **D6:** "A claim is never left `leased` by a holder without live authority, so a forced cancel (D10) always finds it" (`docs/design/state-machines.md:336`).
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

**Decision.** Vectors cross the 72 h hold and the 7-day window with `wait` steps. No test-only override of the constants, so NFR-001 holds.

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
