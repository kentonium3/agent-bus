# State machines

> **Current reference.** These are the exact states and transitions, kept up to date with the code. Start with [concepts](../concepts.md) for the plain version. The numbers such as "9.4" point to the project charter, which is not public; the D-numbers are decisions listed in the [slice-1 freeze table](slice-1-contracts/freeze.md). Commitments, waits and external signals are not here: see [collaboration](../collaboration.md#commitments-and-the-absence-ladder).

**Status:** approved 2026-11-28 as part of the target design package, and amended since.
**Date:** 2026-11-28; round 2 the same day (see [Round 2 dispositions](#round-2-dispositions)). Acknowledgement standing, timer refresh and channel confirmation amended 2026-12-20 for the seat-lifecycle defects mission (agent-bus#225); the amended paragraphs are marked.
**Author:** Claude Opus 5.5 (architect role).
**Inputs:** the [target design](target-design.md), which names the components
used below; the [contract standard](contract-standard.md), whose envelope,
statuses and codes every result here uses; the [research brief](research-brief.md),
areas 1 (delivery), 2 (obligations), 3 (seat start) and 6 (join credentials);
the program charter, section 9 (cited as "9.4" for principle 4) and section 10.

This document gives the six state machines the charter names (9.4): session,
seat, message, delivery, obligation and the join flow. Each has named states,
the transitions with the command or rule that triggers them, the one component
that enforces them, its terminal states and its expiry rules (9.7). It ends with
the end-to-end delivery table, which runs across the message, delivery,
obligation and session machines from `send` to discharge. Later documents cite
its rows by number (E1 to E14, cases A1 to G).

## Contents

1. [Conventions](#conventions)
2. [Summary](#summary)
3. [Session](#session)
4. [Seat](#seat)
5. [Message and send attempt](#message-and-send-attempt)
6. [Delivery](#delivery)
7. [Obligation](#obligation)
8. [Join flow](#join-flow)
9. [End-to-end delivery table](#end-to-end-delivery-table)
10. [Agreement with the contract standard](#agreement-with-the-contract-standard)
11. [Expiry defaults](#expiry-defaults)
12. [Round 2 dispositions](#round-2-dispositions)
13. [Round 3 (scoped, lead ruling)](#round-3-scoped-lead-ruling)

## Conventions

- **One enforcer.** Each machine is enforced by exactly one component, which is
  also the single writer of its records (9.3). Other components ask it through
  its interface; none writes its records.
- **Every transition is a keyed write or a rule.** A command transition carries
  a retry key (9.5). A rule transition (an expiry, a lease end) is applied by
  the enforcing component on its own clock and recorded with the rule's name,
  never applied by hand (9.7).
- **Deadlines are absolute.** A lease or expiry deadline is stored as a server
  time, so a restart neither extends nor shortens it.
- **Results use the contract standard.** Each transition's result is one
  envelope; codes come from its catalogue. Two codes marked *requested* below
  are additions this design asks for under the catalogue's change rule; they
  must land with registry entries and vectors before any vector uses them.
- **Nothing here stores mission state.** Work packages, lanes, claims and
  verdicts stay with spec-kitty. A bus work request may carry an external
  reference to a work package; the bus never interprets it.

## Summary

| Machine | Enforcing component | States | Terminal | Expiry by rule |
|---|---|---|---|---|
| Session | `membership` | `idle`, `working`, `away`, `gone`, `left`, `retired`; project acknowledgement `current` or `stale`; one program acknowledgement per program, `none`, `current` or `stale` | `left`, and `retired` except a rule retirement that can still resume | Lease deadline gives `away`; the away hold's end gives `gone`; a long `gone` gives `retired`; an eligible rule-retired session resumes within the resume window |
| Seat | `membership` | `vacant`, `starting`, `ready`, `paused`, `uncertain`, `retired` | `retired` | Join deadline after dispatch. A seat leaves `starting` or `uncertain` for `vacant` only on backend confirmation |
| Message | `messaging` (record); `cli` (send attempt) | message: `committed`; attempt: `recorded`, `sent`, `settled`, `unknown`, `pending_reconciliation`, `discarded` | `committed`; attempt `settled` or `discarded` | None |
| Delivery | `messaging` | consumption: `pending`, `leased`, `stalled`, `acknowledged`, `withdrawn`; handover: `not_handed`, `handing`, `handed`, `handover_uncertain` | `acknowledged`, `withdrawn`; handover `handed` | A work claim lasts while its holder's session lease is live or the holder is `away` before `held_until`; a handover lease has its own deadline |
| Obligation | `messaging` | `open`, `completed`, `failed`, `cancelled` | the three closed states | None: an open obligation never expires; it stalls and escalates |
| Join flow | `membership` | `available`, `offered`, `choosing_workspace`, `awaiting_approval`, `awaiting_acknowledgement`, `joined`, `cancelled`, `expired`, `superseded` | `joined`, `cancelled`, `expired`, `superseded` | Intent deadline |

## Session

A session is one provider conversation's membership in one project and role on
one bus. It is created when the join flow ends in `joined`. The charter's
leases (`working`, `idle`, `gone`) are its presence states (section 10).
`away` (D109) sits between live and `gone`: the lease lapsed, no stop is
confirmed, and the session keeps its slot, conversation, seat and claims
until `held_until`, which is `away_since` plus the away hold.

```mermaid
stateDiagram-v2
    [*] --> idle : join flow reaches joined
    idle --> working : activity with presence working
    working --> idle : refresh idle, or last work claim released
    idle --> away : lease deadline passed
    working --> away : lease deadline passed
    away --> idle : own request before held_until, or session join
    away --> gone : held_until passed
    idle --> gone : confirmed stop
    working --> gone : confirmed stop
    away --> gone : confirmed stop
    gone --> idle : rejoin from the same conversation
    gone --> retired : gone longer than the retirement window
    retired --> idle : rule-retired, session join within the resume window
    idle --> left : session leave
    working --> left : session leave
    away --> left : session leave
    idle --> retired : session remove, or base credential revoked
    working --> retired : session remove, or base credential revoked
    away --> retired : session remove, or base credential revoked
    gone --> retired : session remove, or base credential revoked
    left --> [*]
    retired --> [*]
```

| From | Trigger | To | Guard | Effects |
|---|---|---|---|---|
| none | Join flow reaches `joined` | `idle` | The mint guards of the join flow (digest, approval, slot) | Lease starts. The session secret's hash is registered with `identity`. A seat whose launch id the join carried stays `starting` until a fresh positive wake observation from this conversation, then becomes `ready`, or `paused` when the operator hold was set while it was `starting` (seat machine). A hold carried forward from an earlier launch never reaches this row: a start on a held `vacant` seat is refused with `operator_stopped`, so no launch begins under an inherited hold. |
| `idle` | Authenticated activity with presence `working` (`session refresh`, `work begin`) | `working` | Caller is the session | Lease renewed. |
| `working` | `session refresh` with presence `idle`, or the last held work claim is finished or deferred | `idle` | Caller is the session | Lease renewed. |
| `idle`, `working` | Rule `session_lease`, or lazily on any request: the lease deadline passed and the backend has not confirmed a stop | `away` | None | `away_since` is the lease deadline and `away_episode` is incremented. The `away_hold` deadline is written at `held_until`. The `session_away` alert record is created. The session's `inactive` and `not_begun` deadlines are deleted, the active `inactive` stall on each leased claim ends (its published message stays as history) and open unpublished episodes close. Claims stay `leased` (delivery D6). Lead absence opens once if no other lead is live. Owned commitments pause with source `away`. The seat and occupancy are unchanged, and the roster excludes the session. |
| `away` | Any request authenticated by the session's own bearer on a session route, other than an internal recheck (a held poll's rescan or post-wait check, or a write's rollback re-authorization) | `idle` | `now < held_until` | Authorization reruns writable and commits the return in its own step, so a business refusal of the request leaves the session returned. A lease starts, `away_hold` is removed, `away_since` is cleared and `returned_at` is set. The leased `inactive` and pending `not_begun` clocks are re-armed from the return time with a new alarm episode; no work activity is written. `state` and `presence` become `idle`, then take any presence the request supplies. A commitment pause with source `away` clears. Lead arrival runs if it is the lead. Same credential, same `incarnation`. The `session_away` alert record is kept until published. |
| `away` | `session join` with authenticated continuity | `idle` | `now < held_until`; the session's own bearer | As the row above, except that the credential rotates and `incarnation` is incremented. Omitted project, role and workspace are taken from the session. The result carries the project's current `expiry` (D103). |
| `away` | Rule `away_hold`, or lazily on any request: `now` is at or past `held_until` | `gone` | None | Dated at `held_until`. Every work claim the session holds goes to `stalled` (delivery D6) and pending work raises `assignee_gone`. Handover state is not touched. A bound seat becomes `uncertain`, or `vacant` only if the backend confirms both that the process is absent and that the dispatch ended (seat machine). An operator hold on the seat is kept. `retire_deadline` is `held_until` plus `retirement_seconds`. The `away` commitment pause clears and the ladder proceeds as for gone. Lead absence is not reopened. |
| `idle`, `working`, `away` | Confirmed stop (seat evidence, `stopped=true`) | `gone` | None | The `gone` effects of the row above, dated from the accepted stop evidence and not from the old lease deadline. From `away` it also removes `away_hold` and clears the `away` pause in the same transaction. |
| `gone` | `session join` from the same agent and conversation, for the same project and role, with authenticated continuity | `idle` | Continuity as defined in the join flow (for a native session, authenticated by the gone session's own bearer; the base bearer alone is `state_conflict`). A stale acknowledgement does not hold the rejoin (D97) | A new session secret is registered and `incarnation` is incremented. Stalled claims stay stalled until resumed or reconciled. The acknowledgement keeps its standing: a rejoin never marks a stale one current. The result carries the project's current `expiry` (D103). |
| `gone` | Rule: gone longer than the retirement window (stale-session expiry) | `retired` | None | `retirement` is `{cause: rule, at: retire_deadline}`. Live authority ends, and occupancy and the conversation index are released. History, authorship, addressed mail, stalled claims, pending assignments and open obligations are kept. |
| `retired`, cause `rule` | `session join` with authenticated continuity, by the session's own bearer and conversation | `idle` | `now` is at most `retirement.at` plus the resume window (inclusive); the role's slot is free; the conversation is held by no other live or away session of the agent in any project or role; base revocation and the identity epoch are rechecked | As a gone rejoin. `retirement` is cleared, and occupancy and the conversation index are taken again. Stalled claims and pending assignments were kept by retirement and are continued through `work begin` with evidence. |
| `retired`, cause `rule` | `session join`, or any other call, when the row above's guard fails | unchanged | Past the window, or the slot or the conversation is taken | Refused `not_member` with `data.reason` `session_retired` and `next_step.command` `agent-bus enroll advance --conversation <C> --project <P> --role <R>`; `data.fresh_conversation` is true when the old conversation is taken. There is no resume past the window and no operator approval that grants one. |
| `retired`, cause `deliberate` | `session join`, or any other call | unchanged | None | The same refusal and command. A revoked base credential or a stale identity epoch fails authentication first and goes to credential recovery, not enrolment. |
| `retired`, cause `rule` | `session remove`, or revocation of the base credential | `retired` | As for `session remove` | `retirement.cause` becomes `deliberate`. The result is an effect, not `unchanged`. |
| `idle`, `working`, `away` | `session leave` | `left` | Caller is the session. An away session returns in place first. A `gone` session cannot leave: it rejoins first, or is removed | Access is revoked. In the same transaction every work claim the session holds goes to `stalled` (delivery D6). `data.effects` lists open obligations as `kept`. |
| any non-terminal, including `away` | `session remove` by the lead or operator, or revocation of the base credential | `retired` | Caller holds the remove capability for the project | `retirement` is `{cause: deliberate, at: now}`. From `away`, `away_hold` is removed and the `away` pause clears. In the same transaction every work claim the session holds goes to `stalled` (delivery D6). `data.effects`: session record retired (kept, not deleted), access revoked, mail kept (contract standard, required vector 2). |
| any non-terminal | Offline `controller restore`, rule `restore` (CR-S5-4) | `retired` | Verified snapshot and confirmed restore under the root lock | Access is revoked and held claims are stalled as for `identity.revoke`. The restore transaction stalls open work before retiring sessions. |

A session stays live while its lease is renewed. Nothing about a delivery's
handover (a wake channel's lease on a provider handover) affects the session.

**Project acknowledgement.** Each session acknowledges the digest of its
effective project policy, including its role, grants and applicable exceptions.
At each committed republication, a live session with an acknowledgement receives
an `instruction_changed` notice when its effective digest differs from both the
acknowledged digest and the last notified digest, if present. The notice, new
`notified_digest` and stale mark commit with the policy. Equality clears the stale
mark and preserves `notified_digest`. Explicit acknowledgement clears
`notified_digest`. Gone and lapsed sessions are skipped, and expiry alone sends
no notice.

*(Amended 2026-12-20, seat-lifecycle defects, agent-bus#225.)* The acknowledged digest leaves out the project's `expiry`, so
a timer-only publish changes no effective digest and sends no notice. Since
store format 7 the timers are bus settings and no digest covers them. Store format 4
marks every project acknowledgement made under the old formula `stale` once,
keeping its digest; program acknowledgements are unchanged.

*(Amended 2026-12-20, seat-lifecycle defects, agent-bus#225.)* Project standing gates no messaging or work. *(Amended 2026-12-21, agent-bus#250: capacity proposals and the commitment operations follow the same rule and return the `acknowledgement_stale` warning instead of refusing.)* Writes (`message send`,
`message reply`, `work assign`, `work begin`, `work defer`, `work finish`)
check the effective grant from the current policy, including before releasing
a saved receipt; a missing grant is `forbidden`, but a stale acknowledgement
is not a refusal (D97). A stale session stays an eligible assignee, marked
`acknowledgement_not_current` in the roster. Instead of a gate, every
successful session-authenticated read by a session with a stale project or
program acknowledgement carries one `acknowledgement_stale` warning per stale
scope, each with its exact inspect command, and `session status` lists the
same scopes (D99, D107).

**Program acknowledgement.** Project membership and program directives are two
gates. For each program its project takes part in, `membership` keeps one
program acknowledgement per conversation: the program digest that this
conversation was shown and acknowledged, `none`, `current` or `stale`.
*(Amended 2026-12-20, seat-lifecycle defects, agent-bus#225.)* Two predicates replace the single program gate (D98). An
*admitted recipient* is live with a lease and in a project and role the program
admits, whatever its project or program acknowledgement. A direct address
resolves to that session, a qualified role to the role's other admitted holders, and
an omitted `to` to every other admitted session. A recipient lists, reads and
acknowledges its program deliveries and is woken for them. A program-change
notice goes to each admitted recipient holding an acknowledgement of another
program digest, so a newly admitted session can receive addressed mail before
it has one. A *participant* is an admitted recipient
whose program acknowledgement is `current` for the program's present digest; only
the caller of program send, reply and history must be one. A held long poll
rechecks the same predicate before it releases program content. A stale caller is refused
with `acknowledgement_required`, and `data.stale` names the session, role and
scope. `governance inspect` for the program's directives stays available, so
the session can read them and run `governance acknowledge` for the program.

**Presence is evidence, not proof of a turn.** `working` and `idle` say what
the session last declared and when. Readers always get the observation time.
A reader that cannot reach the bus reports `unknown`, never `gone` (9.6).

## Seat

A seat is a launch slot for one project and role on one machine and one
lifecycle backend. It records the launch identity before the backend is asked
to start anything, and keeps it until the backend proves that launch can no
longer produce a session, so a retry, an overlapping start or a late dispatch
can never put a second agent on the seat (research brief area 3, item 5).

**The reservation.** `agent-bus start` is a keyed write by the *launcher's*
principal (the operator, a lead or the controller with the start capability),
scoped to that principal and the seat. No provider conversation exists yet, and
none is needed: the reservation holds the project, role, launch id, the resume
or new choice and, for a resume, the conversation reference to resume. The
launched conversation binds to it later by launch id (join flow).

**Releasing a reservation needs both facts.** The backend must confirm that no
process for the launch id exists *and* that the dispatch has completed or been
abandoned (for the terminal backend: the launching process has finished or is
confirmed gone, and no detached session with the launch id's name exists).
One of the two is not enough: a probe that sees no terminal while the dispatch
may still complete keeps the seat `uncertain`. This guard applies on **every**
route to `vacant`: from `starting`, from `uncertain`, and from `ready` or
`paused` after a session stop, expiry, leave or retirement.

**The operator hold and its epoch.** `seat pause` sets an operator hold on the
seat and `seat pause` with release clears it. The hold is a field of the seat,
not only its state: it survives session expiry, the seat going `uncertain`, and
the conversation's rejoin, so a recovery never lifts it. Every pause and every
release increments the seat's **hold epoch**. A `seat report` (a backend's
stopped or cannot-stop observation) carries the hold epoch it answers; a report
older than the latest pause or release is recorded as an observation but never
changes the hold or the seat's state, and its result is `refused`,
`state_conflict`. So a late `stopped` report can never override a newer
release, or a late release report a newer pause.

*(Amended 2026-12-22, seat entry point, agent-bus#225, slice 1.)*

**Backends.** A seat's backend is `terminal`, `hosted` or `attended`. An
attended seat's provider runs in the foreground of the terminal that ran
`agent-bus start`, on the seat's machine. Its launch is identified by the
provider's own process (pid, start time and boot id), so the evidence outlives
the launcher. A probe says *absent* only on proof (another boot, no such pid,
or a pid with another start time); an unreadable fact is *unknown*, and unknown
evidence never releases a launch.

**Entry fields.** `seat configure` also records, on a `vacant` seat only: the
seat's one conversation, a standing role approval (the operator credential and
the server's time, never supplied values), the operator profile its commands
are rendered with, and `autostart`, which `agent-bus autostart run` acts on. A conversation
that another non-retired seat records or has reserved is refused with
`state_conflict`. `agent-bus seat add` drives these writes; its own steps and
refusals are in [deployment](../deployment.md#adding-a-seat-with-one-command).

**Phase.** The seat view carries a derived `phase`: `requested` for `vacant`,
`launched` for `starting`, `enrolled` for `ready`, and the state's own name
otherwise. It also carries `session_state`, the state of the newest session of
the seat's conversation, or null when the conversation never joined. Nothing
stores either.

**The start mode decision.** `agent-bus start --seat` without `--new` or
`--resume` decides from the seat view and the local evidence of the current
launch, in this order:

| Seat view and evidence | Decision |
|---|---|
| The operator hold is set | Leave; the server answers `operator_stopped` |
| A launch is outstanding and its process is alive | Leave; `ok` with outcome `already_running` |
| A launch is outstanding, its dispatch completed and its process is absent | Stop that launch with its pins, then decide again. Not when the bound session is still live and no reboot is proven: then leave, `could_not_check`, with the pinned `session stop` as the next step |
| A launch is outstanding and the evidence is unknown | Leave; never a new launch |
| No session history is served (a server before format 6) | Leave; the operator chooses `--resume` or `--new` |
| The conversation never joined | Start new |
| The seat is `vacant` and its conversation's session is live elsewhere | Leave; `session_live` |
| Otherwise | Resume |

An explicit mode is checked against the same decision. `--new` on a
conversation that has joined is `state_conflict`. A resume that the server
refuses because the session is retired past its resume window records a fresh
conversation on the same seat, starts new, and says the old identity could not
resume.

**Launch pins.** `start` and `session stop` take `--launch` and `--epoch`.
With pins, the command applies only while the seat's current launch id and hold
epoch are the pinned ones; otherwise `state_conflict`, next step `agent-bus
seat status`. An unwitnessed stop also names the session it was decided on, and
the server refuses it if the binding has changed.

Seat questions (`seat questions --seat S`), the seat list (`seat list
[--all]`) and `seat attach --seat S` are built (D126). Questions are derived
on each read and are never stored.

Autostart is built ([deployment](../deployment.md#starting-seats-at-boot)).
Adoption of an existing conversation is built only as a record on the seat: the
adopted seat cannot be started. Not built: the alert for a seat that should be
running, and the provider channel boundary.

```mermaid
stateDiagram-v2
    [*] --> vacant : seat configure
    vacant --> starting : start reserves a launch id
    starting --> ready : join verified under the launch id, wake ready
    starting --> paused : join verified under the launch id, wake ready, hold set
    starting --> vacant : backend confirms no process and dispatch ended
    starting --> uncertain : join deadline passed without both confirmations
    uncertain --> ready : probe finds the session, join verified, wake ready, no hold
    uncertain --> paused : probe finds the session and the hold is set
    uncertain --> vacant : backend confirms no process and dispatch ended
    ready --> paused : seat pause
    paused --> ready : seat pause release
    ready --> uncertain : bound session gone, left or retired, without both confirmations
    paused --> uncertain : bound session gone, left or retired, without both confirmations, hold kept
    ready --> vacant : both confirmations after a stop, expiry, leave or retirement
    paused --> vacant : both confirmations, hold kept for the next launch
    vacant --> retired : seat configure removes the seat
    retired --> [*]
```

**Join seats.** The diagram above is for seats that the operator configures. A
join from a session creates its own seat, whose id is the agent's name. No
launch is involved, so it skips `starting`:

```mermaid
stateDiagram-v2
    [*] --> ready : the join creates the session and its name
    ready --> paused : seat pause
    paused --> ready : seat pause release
    ready --> vacant : the session is gone or retired by rule
    paused --> vacant : the session is gone or retired by rule
    vacant --> ready : the same conversation rejoins or resumes
    vacant --> paused : the same conversation rejoins, hold set
    ready --> retired : the session leaves or is removed
    paused --> retired : the session leaves or is removed
    vacant --> retired : the session is removed, or the operator removes the seat
    retired --> [*]
```

| From | Trigger | To | Result to the caller | Notes |
|---|---|---|---|---|
| `vacant` | `agent-bus start` | `starting` | Waits for readiness; see below | The launch id and the retry key are committed before dispatch. The backend gets the launch id in a form it can find again (for the terminal backend, the detached session's name). |
| `starting` | `agent-bus start` again | `starting` | The reserving key: `busy`, exit 2, with `retry_after_seconds` and `own_reservation: true`. A fresh key: `busy`, exit 2, with `own_reservation: false` | Never `unchanged` and never exit 0 before the join is verified (rule (c)). Never mints a new launch id. |
| `starting` | Authenticated join carrying the recorded launch id, then fresh positive wake readiness from that conversation | `ready` | The first `start` returns `ok` once readiness is verified | A terminal title is only a label, never proof (research brief area 3). |
| `starting` | Backend confirms no process exists and the dispatch has completed or been abandoned | `vacant` | `refused` with the backend's code if nothing started; `uncertain` if the outcome was not verified | Only now may a later `start` get a new launch id. |
| `starting` | Rule: join deadline passed without both confirmations | `uncertain` | `uncertain`, `could_not_check`, exit 3; next step `agent-bus seat status` | The reservation and its launch id are kept. |
| `uncertain` | `seat status` probe finds a live session with the launch id, its join is verified and wake readiness is fresh | `ready`, or `paused` when the operator hold is set | `ok` | A probe never clears the hold. |
| `uncertain` | Backend confirms no process and the dispatch ended | `vacant` | `ok` (the status read) | A probe that sees no process while the dispatch might still complete changes nothing. |
| `uncertain` | `agent-bus start` | `uncertain` | A fresh key: `uncertain`, `could_not_check`, exit 3. The reserving key: still `busy` with `own_reservation: true`, because its reservation is still in progress | Never a new launch. |
| `ready` | `agent-bus start` | `ready` | `ok` with code `unchanged`, exit 0 | Only when all are verified at that moment: a live session under the recorded launch id, a current lease, fresh positive wake readiness and no operator hold. A fresh *negative* wake observation is `refused`, `channel_not_ready`, exit 2. `uncertain` with `could_not_check`, exit 3, is only for a fact that could not be read (no fresh observation, an unanswered probe), and the seat is re-probed. |
| `paused` | `agent-bus start` | `paused` | `refused`, `operator_stopped`, exit 2; next step `agent-bus seat pause` with release | A hold is not readiness. |
| `ready`, `uncertain` | `seat pause` | `paused`, or `uncertain` with the hold set | `ok` | Sets the hold and increments the hold epoch. Delivery to the seat is held: its wake channel is not notified and no handover is claimed. |
| `paused` | `seat pause` with release | `ready` | `ok` | Clears the hold and increments the hold epoch. |
| `uncertain`, `starting` or `vacant` with the hold set | `seat pause` with release | unchanged | `ok` | Clears the hold and increments the hold epoch; the state does not move. A later recovery or verified join then makes the seat `ready`, not `paused`, and a `vacant` seat accepts the next `start`. |
| any | `seat report` carrying an older hold epoch than the current one | unchanged | `refused`, `state_conflict`, exit 2 | Recorded as an observation only. |
| `ready`, `paused` | The bound session goes `gone`, `left` or `retired` without both backend confirmations | `uncertain` | | The terminal may still be running; the launch id and any hold are kept. |
| `ready`, `paused` | `session stop`, expiry, leave or retirement, and the backend confirms both that no process exists and that the dispatch ended | `vacant` | `ok` for `session stop` | The conversation reference is kept, so the next `start` can offer it for resume. An operator hold is kept and applies to the next launch. |
| `vacant` | `seat configure` removes the seat | `retired` | `ok` | Refused with `state_conflict` while the seat is not `vacant`. |

**Replaying a start.** A re-run of `agent-bus start` with `--attempt` after a
lost reply never dispatches again. If the original reservation's outcome is
known, it returns the historical launch receipt (launch id, reservation time,
the original result) with `replayed: true`, together with the seat's *current*
state and readiness with their observation times in `data.current`, and a
warning when the current state differs from the original result (for example a
hold set since). **The reserving key stays `busy` while its reservation is in
progress** (the seat `starting` or `uncertain` under that launch, also after a
server restart), and the attempt stays pending; a **fresh key** gets the
seat's own result (`busy` while `starting`, `could_not_check` once
`uncertain`). The reservation, and with it the reserving key, **settles only
when the seat leaves `starting` and `uncertain`**: a successful start settles
only after the join under the launch id and fresh positive wake readiness are
both verified (the seat `ready`, or `paused` under a hold).

Three contract vectors pin the seat. One holds start A's dispatch, issues start B,
releases A, and asserts exactly one backend session for the seat. The other
holds A's dispatch past the join deadline, has a probe report no terminal, then
completes A's dispatch, and asserts that the seat stayed `uncertain` and no
second launch id was minted. The third pauses a ready seat, releases it, then
delivers a `stopped` report carrying the pause's epoch, and asserts that the
report is refused and the seat stays `ready`.

## Message and send attempt

A message has one durable state. What can be uncertain is the sender's
knowledge of it, so the machine has two records with two owners: the message
record, owned by `messaging` on the server, and the send attempt, owned by
`cli` on the sender's machine. The same attempt machine applies to every keyed
write, not only sends.

```mermaid
stateDiagram-v2
    state "Write attempt (cli, local)" as A {
        [*] --> recorded : key and full intent saved before sending
        recorded --> sent : request written
        sent --> settled : ok or refused envelope for the first send
        sent --> unknown : reply lost or unusable, or an uncertain envelope
        unknown --> settled : re-run with the attempt returns ok
        unknown --> pending_reconciliation : re-run returns anything but ok, unless D117 settled the record
        pending_reconciliation --> settled : re-run with the attempt returns ok
        unknown --> settled : D117, the bus shows that the record's join is over
        pending_reconciliation --> settled : D117, the bus shows that the record's join is over
        unknown --> discarded : discard after checking the conversation
        pending_reconciliation --> discarded : discard after checking the conversation
        recorded --> discarded : discard
        sent --> discarded : discard
        settled --> [*]
        discarded --> [*]
    }
    state "Message (messaging, server)" as M {
        [*] --> committed : send transaction commits
        committed --> [*]
    }
```

| Record | From | Trigger | To | Notes |
|---|---|---|---|---|
| Attempt | none | Any write command | `recorded` | The key, the intent fingerprint (RFC 8785 over the intent fields), a short attempt reference **and the full intent**, including a body read from stdin or a file, in owner-only storage, before the request leaves the machine. A fingerprint alone cannot rebuild a body, so the intent is kept until the attempt ends. |
| Attempt | `recorded` | Request written | `sent` | |
| Attempt | `sent` | A complete `ok` or `refused` envelope for the first send of the key | `settled` | `ok` or `refused` as the server said. A refusal of a key's first send is verified: nothing was committed. |
| Attempt | `sent` | Reply lost, redirect, oversized or malformed reply, or 4xx/5xx without an envelope | `unknown` | The command returns `uncertain`, `outcome_unknown`, exit 3, with `attempt` (contract standard, transport). |
| Attempt | `sent` | A complete envelope with status `uncertain` for the first send (for example HTTP 500 `internal_error`) | `unknown` | Never settled: the commit is unverified. The record, key and full intent are kept, and the command returns the server's envelope with the same `attempt` and a next step to re-run with `--attempt`. |
| Attempt | `unknown`, `pending_reconciliation` | Re-run with `--attempt` and the server returns `ok` | `settled` | The original result (`replayed: true`), or a first commit if the original never arrived. The CLI resends the retained intent, so no input is needed again. |
| Attempt | `unknown` | Re-run with `--attempt` and the server returns anything but `ok`: a refusal for access (`not_member`, `forbidden`, `unauthenticated`, `session_expired`), `busy`, `uncertain` with `internal_error`, or another lost reply | `pending_reconciliation` | Rule (b): the original may have committed, and only `ok` verifies its outcome. The same `attempt` is returned, the next step is to re-run with `--attempt` (after restoring access where that is the cause; when the bus's reply names the command that restores access, the envelope keeps that command and the handle stays in `attempt`), and the caller is never told to send again with a fresh key. One exception (slice 1 D117): a refused replay of an unfinished acknowledgement of a first join whose reply shows that its join is over (it names that join as over, or it isn't marked as `replayed` and names another open join) removes the record with its credential copy (`settled`), and the reply has no `attempt`. No other refused replay removes a record, on `enroll advance` either. Such a record also goes without a replay once a later reply names its join as over, another record of the join saves the session, or the conversation's session is live. |
| Attempt | `pending_reconciliation` | Further re-runs that are not `ok` | `pending_reconciliation` | Unchanged; every result carries the same `attempt`. Its next step is the join or enrol command the bus's reply supplies, kept as given, or else the same `--attempt` command, except the local `membership_changed` refusal two rows below and the D117 exception in the row above. |
| Attempt | `unknown`, `pending_reconciliation` | `--attempt` with `--discard`, after the caller has read the conversation | `discarded` | A local operation: `ok`, with the discarded attempt in `data.effects`. Nothing on the server changes. One refusal (slice 1 D117): for an unfinished acknowledgement of a first join whose session isn't saved, the discard is `state_conflict` with reason `unfinished_join`, and the attempt keeps its state. |
| Attempt | `pending_reconciliation` | Access restored to the same membership (a rejoin with continuity), re-run with `--attempt` returns `ok` | `settled` | Same key, same intent, same scope (the session, not a session credential), so the replay finds the original. A new membership of the conversation is refused locally (`not_member`, reason `membership_changed`) and nothing is sent (WP17 XV-01). That refusal has a null command and `data.actor` `operator`, and the attempt stays `pending_reconciliation` for the operator (slice 1 D111). |
| Attempt | `recorded`, `sent` | `--attempt` with `--discard` | `discarded` | The same local operation, with the same D117 refusal. A record can be left in either state by a crash or a lost reply, so the request may have arrived. |
| Attempt | `discarded` | The discard continues, or `--attempt` names the record again | none | `discarded` is saved before the record is deleted. A record in this state is only cleaned up, never sent. |
| Message | none | Send transaction commits (row E3) | `committed` | Messages are immutable. Nothing in the slice edits or deletes one; retention is a later, explicit rule. |

Losing the local attempt record doesn't block restart or rejoin, which need
nothing local, with one exception
([slice 1 D117](slice-1-contracts/freeze.md)): if the acknowledgement of a
first join created the session and its reply was lost, this client reaches
that session only through the record and its credential copy, and the bus
refuses a new join while the session is live. While the record exists and isn't `discarded`, `--attempt` is
the reconciliation: its replay returns the committed result. Losing the record itself turns an unknown
write into one the sender cannot look up by attempt; slice 1 has no sent-history
read for that case (a recipient's inbox does not show the sender's message), so
it is an open item for the contracts mission rather than a stated recovery
path (WP17 ARCH-10).

## Delivery

A delivery is one recipient session's copy of one message. Deliveries are the
durable record of what still has to reach someone, independent of any history
cursor, so reading never consumes (research brief area 1, item 3).

A delivery has two facets, each with its own state, both owned by `messaging`:

- **Consumption**: whether the recipient has dealt with the message. Only the
  recipient changes it: `message ack` for a non-work message, `work begin` and
  `work finish` for a work request.
- **Handover**: whether the recipient's wake channel has passed the message to
  the provider. A wake *hint* (the slice's Claude Code channel) is idempotent,
  may repeat and records no state, only a notification observation. An
  *external handover* (a provider that starts a turn on receipt, such as a
  hosted-seat thread or the Codex adapter) is claimed under a handover lease
  first and confirmed afterwards.

**A handover never consumes.** A confirmed handover sets the handover facet to
`handed` and leaves consumption untouched, so a handed-over work request is
still `pending` for the worker's `work begin`.

### Consumption

```mermaid
stateDiagram-v2
    [*] --> pending : send commits
    pending --> acknowledged : message ack, non-work only
    pending --> leased : work begin, obligation open
    pending --> withdrawn : work cancel before begin
    leased --> acknowledged : work finish
    leased --> pending : work defer
    leased --> stalled : holder session gone, left or retired
    leased --> withdrawn : forced work cancel, holder away
    stalled --> leased : work begin by the same conversation, obligation open
    stalled --> acknowledged : work finish with recovered result and evidence
    stalled --> pending : message reconcile safe_to_retry, obligation open
    stalled --> withdrawn : forced work cancel
    acknowledged --> [*]
    withdrawn --> [*]
```

| Id | From | Trigger | To | Guard | Result |
|---|---|---|---|---|---|
| D1 | none | Send commits (E3) | `pending` | One per resolved recipient session | |
| D2 | `pending` | `message ack` naming the delivery id | `acknowledged` | Caller is the recipient session; the delivery is not a work request | `ok`. A work request is refused with `state_conflict`, next step `agent-bus work begin --conversation <C> --delivery <D>`. |
| D3 | `pending` | `work begin` | `leased` | Caller is the addressed assignee session; **obligation `open`**. A stale acknowledgement does not refuse (D97). | `ok`. The claim lasts while the holder's session lease is live, and while the holder is `away` before `held_until` (D109). Any handover state is irrelevant. |
| D4 | `leased` | `work finish` | `acknowledged` | See obligation O2 | Same transaction as the reply and the obligation's close. |
| D5 | `leased` | `work defer` | `pending` | Holder states that no external effect started | `ok`. The disposition is recorded with the delivery. |
| D6 | `leased` | The holder session went `gone` (rule `away_hold` at `held_until`, or a confirmed stop), or left, was removed or had its base credential revoked (in that transaction) | `stalled` | None | Never requeued automatically. `manager` alerts the lead. A claim may stay `leased` while its holder is `away` with `now < held_until` (D109); otherwise a claim is never left `leased` by a holder without live authority. A forced cancel (D10) finds it in either case. |
| D7 | `stalled` | `work begin` by the same agent conversation that held the claim, after rejoin with authenticated continuity, **with evidence that another submission is safe** (`holder_no_effect` from that conversation, `destination_absent` with the effect key, or `destination_idempotent` with the key and the destination's reference) | `leased` | **Obligation `open`** | `ok`; the evidence is recorded on the delivery. Without it, `state_conflict` and the delivery stays `stalled`: the first attempt's effect is uncertain, so a resumed claim never repeats it blind (WP17 ARCH-07). Finishing from the recovered result (D8) needs no new lease. |
| D8 | `stalled` | `work finish` with the recovered outcome and evidence that supports it: `completed` needs `recovered_result`; `failed` needs `holder_no_effect` (holder's conversation) or `destination_absent` with the effect key (WP17 XV-16) | `acknowledged` | As O2, except that the claim is stalled instead of held; caller is the assignee conversation with continuity; **obligation `open`** | The reply, the evidence, the obligation's close and the acknowledgement commit together. |
| D9 | `stalled` | `message reconcile` with outcome `safe_to_retry` | `pending` | **Obligation `open`**; the retry evidence rule below; caller is the assignee conversation or the project lead | Same delivery id. Without sufficient evidence, refused with `state_conflict` and the delivery stays `stalled`. |
| D10 | `stalled`, or `leased` by an `away` holder | `work cancel` with force | `withdrawn` | See obligation O6 | Terminal, and records the external effect as `unknown`, so the uncertainty stays in history. A withdrawn delivery can never be requeued or begun. |
| D11 | `pending` | `work cancel` by the lead before `work begin` | `withdrawn` | See obligation O4 | |

There is no `done` outcome for a stalled work delivery: the only way to say the
work happened is to finish it with its result (D8), and the only way to stop it
is to cancel it (D10). A requeue (D9) or a new grant of execution (D3, D7)
always needs an open obligation, so a cancelled item never revives.

**Restore (CR-S5-4).** In the offline reset transaction, an open
obligation's `pending` delivery transitions to `leased` for its assignee with
`claim_epoch` incremented, then to `stalled` with reason `holder_gone`. An
open obligation's `leased` delivery transitions directly to the same
`stalled` state. Record the change by rule `restore`, preserve the delivery
and obligation, and retain the alert for the next lead. Restore never
re-offers the delivery.

### Handover

```mermaid
stateDiagram-v2
    [*] --> not_handed : send commits
    not_handed --> handing : wake channel claims a handover
    handing --> handed : provider confirms receipt
    handing --> handover_uncertain : handover lease ends unconfirmed
    handover_uncertain --> handed : message reconcile done
    handover_uncertain --> not_handed : message reconcile safe_to_retry
    handed --> [*]
```

| Id | From | Trigger | To | Guard | Result |
|---|---|---|---|---|---|
| H1 | `not_handed` | Handover claim by the recipient's wake channel | `handing` | Caller acts for the recipient session with the wake capability; consumption not `acknowledged` or `withdrawn`; seat not paused | `ok` with the handover lease deadline. A held handover lease gives `busy`. |
| H2 | `handing` | Handover confirmation by the lease holder | `handed` | Caller holds the handover lease | `ok`. Consumption is unchanged. Any other caller gets `lease_not_held`. |
| H3 | `handing` | Rule: handover lease ends unconfirmed | `handover_uncertain` | None | `manager` alerts the lead. The session and any work claim are untouched. |
| H4 | `handover_uncertain` | `message reconcile` with outcome `done` | `handed` | Caller is the delivery's recipient session or the lead of the delivery's project, checked against that delivery; evidence that the provider received the message | Any other caller gets `forbidden`. |
| H5 | `handover_uncertain` | `message reconcile` with outcome `safe_to_retry` | `not_handed` | The same scoped caller check as H4; the retry evidence rule below | Eligible for a new handover claim. |

### The retry evidence rule

`safe_to_retry` (D9, H5) is accepted only with one of two kinds of evidence
**about the original effect**, recorded with the reconciliation:

1. **Evidence that the original effect did not happen and can no longer
   happen.** For a handover: the provider or backend reports the original
   handover rejected, cancelled or expired. For begun work: the holder
   conversation itself, with authenticated continuity, states that it started
   no external effect, or the system that would hold the effect (for example
   the destination of the job the work submits) reports the original absent
   and no longer able to arrive.
2. **Idempotency enforced at the effect's destination:** the retry carries the
   original's idempotency key, the delivery's stable effect key (never the
   per-claim handover epoch), and the destination (the provider for a
   handover, the target system for work) itself discards a duplicate.

Process exit alone is never evidence: a holder or a handover target can accept
an effect and then exit, so a confirmed-absent process, an ended launch or a
lead's decision without one of the two kinds of evidence does not authorize a
retry. Nor is an absent entry in the provider's history: the original may still
be queued. With neither kind of evidence the reconciliation is refused with
`state_conflict` and the delivery stays stalled or uncertain; the lead can still
close the work with a forced cancel (O6), which records the effect as
`unknown`.

**Filters never change state.** A filtered read returns fewer deliveries; it
acknowledges nothing. `message ack` acknowledges only the delivery ids it
names, so an unseen delivery can never be acknowledged by accident.

**The history cursor is separate.** Each session has a read cursor over the
store-wide sequence. `messaging` advances it only when the session sends
`message ack` with a cursor value. Reads never move it, and deliveries ignore
it: a delivery behind the cursor is still `pending` until it is acknowledged.

**A retired or departed recipient** keeps its pending deliveries. They stay
visible through `message delivery`, and the lead disposes of the work with
`work cancel` or a new request to another worker. **Lead succession:** the
project's current lead, not only the original requester, lists (`work read
--view requested`) and force-cancels work whose requester session is no
longer live; the obligation keeps its original requester, assignee and any
`external_effect` uncertainty. A stall alert raised while no lead is live is
kept undelivered and published to the next lead at its mint, or to a gone
lead that rejoins with continuity (WP17 ARCH-09, XV-14; WP18 FR-01).

## Obligation

An obligation is the bus's record that a work request is owed a reply. It says
nothing about how the work is going; spec-kitty owns that (section 10). It is
created only by `work assign`, in the same transaction as the request and its
delivery, and is keyed by (request, assignee): a native request has one
assignee, and an imported request that named several exact recipients keeps
one obligation for each (data model). No transition depends on the second
part. The states are `open` and three terminals, informed by the MCP Tasks
and A2A task models (research brief area 2, item 2).

There is one reply kind (`reply`, with `reply_to`). `work finish` is the
guarded command that publishes the canonical reply to a work request: a
`reply` whose `reply_to` is the request id and whose outcome is `completed`,
`failed` or `cancelled`. It closes exactly the named obligation in the same
transaction.

```mermaid
stateDiagram-v2
    [*] --> open : work assign commits
    open --> completed : work finish, outcome completed
    open --> failed : work finish, outcome failed
    open --> cancelled : work cancel before begin, finish after a cancel request, or forced cancel
    completed --> [*]
    failed --> [*]
    cancelled --> [*]
```

| Id | From | Trigger | To | Guard |
|---|---|---|---|---|
| O1 | none | `work assign` commits (E3) | `open` | `roster` revalidates the assignee in the same transaction (target design, assignment rule), including wake readiness and an unpaused seat. |
| O2 | `open` | `work finish` naming this request, outcome `completed` or `failed` | `completed` or `failed` | Caller is the assignee's current session, in the request's conversation, holding the work claim (D4) or, after a restart, the same conversation with continuity and the claim `stalled` (D8, which adds evidence). A stale acknowledgement does not refuse (D97). The reply, the obligation's close and the delivery's acknowledgement commit together. |
| O3 | `open` | `work finish` with outcome `cancelled` | `cancelled` | As O2, and a cancel was requested. |
| O4 | `open` | `work cancel` by the lead while the delivery is `pending` | `cancelled` | Caller is the requesting lead. The delivery is `withdrawn` (D11). |
| O5 | `open` | `work cancel` by the lead after `work begin` | `open` | Records a cancel request and delivers a system message to the assignee. Cooperative: the obligation may still end `completed` or `failed`, and status reports what happened, not what was asked. |
| O6 | `open` | `work cancel` with force | `cancelled` | Allowed only when the assignee session is `away`, `gone`, `left` or `retired` in its effective state at the request time, or the delivery is `stalled`. A stalled delivery, or one still `leased` by an away assignee, becomes `withdrawn` with its external effect recorded as `unknown` (D10). The cancel withdraws the named delivery only and never returns or changes the assignee's session (D109). |

**What never discharges an obligation:** a progress, question or blocker
message; a discussion `reply` (one whose `reply_to` is a discussion message);
a `message reply` naming the work request, which is refused with
`reply_target_invalid`, because only the guarded command may close work (only
the caller the work request was delivered to gets the next step `agent-bus
work finish --conversation <C> --request <M> --outcome '<outcome>' --body-file
-`; any other caller gets a null command, so no request id is confirmed to
it); a read; a `message ack`; a handover or wake
notification; a transport acknowledgement; a reply naming another request; a
`work finish` from anyone but the assignee (`forbidden`). With two open
requests to one worker in one conversation, finishing one leaves the other open.

**Serialised terminals.** Terminal states are final. A cancel and a finish on
the same obligation are serialised by `messaging`; whichever commits first
wins and the other is refused with `state_conflict`. A late cancel can never
erase a completed reply, and nothing reopens a closed obligation.

**No expiry.** An open obligation never expires on its own, because that would
lose work. Stall rules in `manager` escalate it instead (target design, stall
detection).

## Join flow

The join flow takes one provider conversation from a bare agent to a session.
It is driven entirely by the controller (`membership`): every decision point
returns numbered choices, each with its exact command and who must approve it.
The agent relays the choices and runs the chosen command; it never derives its
own options (Directive 6).

```mermaid
stateDiagram-v2
    [*] --> available : session join from a conversation on the base credential
    [*] --> choosing_workspace : session join carrying a launch id
    available --> offered : session offer by the lead or operator
    available --> choosing_workspace : project and role chosen, or valid parameters
    offered --> choosing_workspace : offer accepted
    offered --> available : offer declined
    available --> available : wait to be assigned
    choosing_workspace --> awaiting_approval : workspace approved, the role needs approval
    choosing_workspace --> awaiting_acknowledgement : workspace approved, no approval needed
    awaiting_approval --> awaiting_acknowledgement : operator approves
    awaiting_acknowledgement --> awaiting_acknowledgement : policy changed, inspect again
    awaiting_acknowledgement --> joined : acknowledge, and the mint guards hold
    awaiting_acknowledgement --> available : the role is full, choices returned
    awaiting_acknowledgement --> choosing_workspace : the workspace is no longer mapped
    awaiting_acknowledgement --> awaiting_approval : the approval is missing
    available --> cancelled : session cancel
    offered --> cancelled : session cancel
    choosing_workspace --> cancelled : session cancel
    awaiting_approval --> cancelled : session cancel
    awaiting_acknowledgement --> cancelled : session cancel
    joined --> [*]
    cancelled --> [*]
```

Two rule transitions apply to every non-terminal state and are left out of the
diagram for legibility: the intent deadline passing gives `expired`, and a newer
`session join` from the same conversation for a different scope gives
`superseded`.

| From | Trigger | To | Choices returned (each with command and approver) |
|---|---|---|---|
| none | `session join` from a conversation, authenticated by the machine's base credential, with no parameters | `available` | 1..n: projects with open roster slots, with their roles; last: wait to be assigned. The agent is visible to leads and the operator as an available agent with its machine, provider, model and declared capabilities, on no project yet. |
| none | `session join` (or `agent-bus start`) with valid `--project` and `--role` | `choosing_workspace`, `awaiting_approval` or `awaiting_acknowledgement` | Parameters skip the menus. Bad or ambiguous parameters return `available` with the menu, never a bare refusal. |
| none | `session join` carrying a launch id, from the conversation that `agent-bus start` launched | `choosing_workspace`, `awaiting_approval` or `awaiting_acknowledgement` | Project, role and workspace come from the seat reservation; see launch binding below. |
| `available` | Choice: wait to be assigned | `available` | None until an offer arrives or the ordered choices change. A role becoming selectable or full changes the menu and can wake a waiting seat; a changed holder count alone is silent (D107). |
| `available` | `session offer` by a live lead of the target project or the operator | `offered` | 1: accept (agent); 2: decline (agent). The lead selects the waiting intent from its own `project.roster` read. The agent can see the choices through `attach`. |
| `offered` | Choice: decline the offer | `available` | The current join menu. |
| `available`, `offered` | Choice of project and role, or accepting the offer | `choosing_workspace` | 1: map this clone (operator approves); 2: use the approved clone at its path (agent); 3: cancel (agent). Skipped when the workspace is already approved and unambiguous. |
| `choosing_workspace` | The operator approves the mapping of this clone | `awaiting_approval` or `awaiting_acknowledgement` | The intent stays in `choosing_workspace` until the operator approves. It then goes on to role approval only if the role needs it. |
| `choosing_workspace` | The workspace is approved, and the role's policy requires approval per conversation (the lead role by default) | `awaiting_approval` | For the operator: the exact approval command, bound to this intent. For the agent: wait. There is no decline command: the agent cancels, or the intent expires. |
| `awaiting_approval` | Operator approval recorded by `governance`, bound to this intent | `awaiting_acknowledgement` | The scoped policy for the role and project, with its digest. |
| `awaiting_acknowledgement` | `governance acknowledge` with the presented digest, and every mint guard holds | `joined` | None. The session is minted; a seat whose launch id the intent carries becomes `ready` once wake readiness is fresh. |
| `awaiting_acknowledgement` | `governance acknowledge`, and a mint guard fails | `available`, `choosing_workspace`, `awaiting_approval` or `awaiting_acknowledgement` (unchanged) | `refused`, *requested* `choice_required`, with the current choices; nothing is minted. A lost slot returns an unreserved join to `available` with the menu. A workspace that is no longer mapped gives `choosing_workspace`. A launch-bound join whose reserved seat has no slot is refused with `state_conflict` and stays `awaiting_acknowledgement`. |
| `awaiting_acknowledgement` | The effective policy changed after it was presented | `awaiting_acknowledgement` | The new policy and digest. An acknowledgement whose digest does not match the presented one is refused with `state_conflict`. One that matches the presentation after the effective policy changed is refused with `choice_required` and a choice to read the replacement; `enroll advance` rereads once and returns `acknowledgement_required` with the new instructions. |
| any non-terminal | `session cancel` | `cancelled` | None. Nothing was minted; no membership ends. |
| any non-terminal | Rule: intent deadline passed | `expired` | None. A new `session join` starts again. |
| any non-terminal | Newer `session join` from the same conversation, different scope | `superseded` | Choices for the new intent. |

Workspace approval binds the reference to the authenticated base and project.
Machine labels are self-declared. A join without a reference cannot reuse a
mapping. An unmapped intent must obtain workspace approval before it can mint,
including after a store upgrade.

**Mint guards.** The transaction that mints the session checks, at that moment
and together with the acknowledgement:

1. the acknowledged digest is the scoped policy's current digest;
2. every approval the role or workspace requires exists and is bound to *this*
   intent and conversation (an approval for another conversation, an earlier
   intent or a lead intent of another session does not count);
3. the roster slot is still available: the role's limit is not reached by
   sessions minted since the choice was presented.

Mint rechecks the effective digest. On a mismatch, the intent keeps its
approvals and returns to `awaiting_acknowledgement` with the replacement policy.
*(Amended 2026-12-20, seat-lifecycle defects, agent-bus#225.)* A continuity rejoin does not: it resumes on a stale
acknowledgement and leaves it stale (D97).

These guards apply equally to interactive joins, parameterised joins and
non-interactive starts; a seat reservation never stands in for an approval.

**Binding (M4).** A join intent is bound when it is created to the
authenticated conversation (the base principal plus the conversation
reference: the one the server minted for a launch, or the one the joining
conversation presents) and to the hat and origin of the credential; once
chosen, to the project, the role and the policy digest presented. The stored
intent carries the principal, conversation, hat, origin, chosen scope and
presented digest. It also records the offer (who made it, project and role)
and the workspace reference and mapping id when applicable. Every choice and
the acknowledgement carry the intent id. A choice for a superseded intent,
for another conversation or for a different scope is refused with
`state_conflict`, and the caller gets the current choices.

**Launch binding.** A headless `agent-bus start --new` reserves the seat under
the launcher's principal before any conversation exists (seat machine). The
server mints the new conversation's reference with the reservation, and the
launcher passes it to the provider as the conversation's identity, so nothing
has to be discovered. The launcher also generates a **launch proof**, a secret
it hands only to the launched child through an owner-only file, and registers
only its hash with the reservation. The wake channel calls `session join` with
the launch id, the minted conversation reference and the launch proof, under
the base credential of the seat's machine. Redemption needs both bindings: the
proof (private to the intended child) and the principal (an agent registered on
the seat's machine). The launch id and the conversation reference alone are not
enough, because any roster reader can see them; a join from another principal,
or without the proof, is refused with `state_conflict` and changes nothing.
`membership` creates the intent from the reservation (project, role,
workspace) and binds it to that conversation; a second conversation presenting
the same launch id is refused with `state_conflict`. The child conversation
then reads and acknowledges its own policy.

**Acknowledgement is the agent's, approval is the operator's.** An
acknowledgement is written by the session's own conversation, for the digest it
was shown. An approval (a workspace mapping, a lead intent) is written by an
operator credential. Neither substitutes for the other, and the records have
different owners (`membership` and `governance`).

**Acknowledgement is per conversation, reused only with authenticated
continuity.** A new conversation always reads and acknowledges for itself, even
on a base that acknowledged before. A rejoin or a resume reuses the prior
acknowledgement only when continuity is proven; if the digest changed, the
acknowledgement is kept as stale and the session resumes (D97, amended
2026-12-20).
Continuity means all of: the same base principal (the same machine credential);
the conversation reference the joining conversation presents equals the one
recorded for the session (for a launched conversation, the reference the server
minted with the reservation and passed to the provider), or for a resume, the
one the reservation names; for a resume, the join carries that reservation's
launch id; and **for a rejoin of a native `gone` session, the join is
authenticated by that gone session's own bearer** (its last incarnation's
secret), the conversation's proof that it is the same conversation. The base
bearer alone is refused with `state_conflict`, and the gone session keeps its
scope. **Imported sessions are scoped out of the bearer rule:** the one-time
migration imports sessions `gone` without their old session credential hashes
(data model, sessions S1), so their rejoin follows the import rule there; slice
1 has no imported sessions. Anything less is a new conversation and
acknowledges again. Program acknowledgements follow the
same rule (session machine).

**Resume or new.** `agent-bus start` asks the controller for the launch
choices before launching anything: the prior conversation for this project,
role and machine, with its provider conversation reference and last activity,
or a new conversation. `--resume` or `--new` skips the question. Nothing is
looked up locally, and the hand-assembled restart commands of the current
system are retired.

**Lost launch response.** `start` is a keyed write in the launcher's scope.
Re-running it with `--attempt` returns the existing reservation under the seat
machine's rules (see "Replaying a start"). It never launches a second agent.
**Dispatch ownership:** only the attempt whose key created the reservation may
dispatch its launch. The server says which: a `busy` replay of the reserving
key carries `own_reservation: true`, a competing start's `busy` carries
`false`. The launcher persists a dispatch marker in its attempt record before
it invokes the terminal, so a re-run never dispatches a launch that may already
have been dispatched, and a competing start whose reply was lost never
dispatches the other start's launch.

**Non-interactive start.** With every parameter supplied, including `--resume`
or `--new`, `start` asks nothing, sets the descriptive title, attaches the wake
channel from the first turn and returns only when readiness is verified. If a
decision is still needed (an unapproved workspace or lead intent, an ambiguous
role, a slot that filled), it returns `refused` with *requested*
`choice_required`, the numbered choices in `data.choices`, and exits 2; under
`--json` it never prompts (contract standard, streams). **In slice 1 the
launch is attended** (WP18 FR-07): the provider's channel consent prompt is
answered at the terminal, so a start with nobody there ends with
`choice_required`, never a silent wait; an unattended launch is claimed only
in slice 4, for a path verified to need no consent.

**Joining from a plain conversation.** A conversation that joins through the
skill without the wake channel still joins. Its result is `ok` with a warning
that wake is not attached and a next step of `agent-bus start` with
`--resume`, which relaunches the same conversation with wake attached. Missing
wake is never a refusal of a successful join; the session is simply not
eligible for wake-dependent work until wake is ready.

**Channel confirmation (one prompt per process).** *(Added 2026-12-20,
seat-lifecycle defects, agent-bus#225, D102; amends D93's launch-bound
re-prompt.)*
The wake channel's confirmation is local to one `attach` process and is
separate from the server's launch challenge. It is decided in one place, the
supervisor:

| Local confirmation | Event | Result |
|---|---|---|
| none | First check of the process | One prompt; `outstanding` with its handle. If that check accepts the outstanding enrolment nonce, `confirmed` with no separate prompt |
| `outstanding` | The matching answer | `confirmed` |
| `outstanding` | Any other answer | Discarded; stays `outstanding` (D93) |
| `outstanding` | A launch deadline passes | Unchanged; **no new prompt** |
| `outstanding` or `confirmed` | Continuity rejoin | Unchanged; no prompt |
| `confirmed` | Anything | Stays `confirmed` for the life of the process |

After every successful binding (join or continuity rejoin) the supervisor
reads the session's current server launch challenge. While the channel is
`confirmed`, it restarts the readiness reporter with the current session,
credentials and challenge, which the server checks. A challenge refresh never
prompts. A prompt lost before the operator saw it is not sent again: the
recovery is to restart the seat, and `wake status` shows readiness not fresh.
On a terminal refusal, `attach` sends one final channel notification with the
refusal's code, message and next step before it exits 2 (D100).

## End-to-end delivery table

This table runs across the message, delivery, obligation and session machines
from `send` to discharge (lead ruling on the post-plan re-review, finding B1).
Each row names the single owner of every record it changes.

### The four rules

| Rule | Statement | Owner |
|---|---|---|
| R1 Durability | A send is durable when the send transaction commits (E3). That one transaction writes the message with its store-wide sequence, one `pending` delivery per resolved recipient, the obligation for a work request, and the retry-key reservation in `storage`'s one registry (key scope, operation, intent fingerprint, owner, result); the commit advances the store-wide generation. Before the commit nothing exists and the sender can only be told `refused` or `uncertain`. After it, the message exists whatever the sender hears, and a replay with the same key returns it. | `messaging` |
| R2 Delivery and cursor ownership | `messaging` is the single writer of every recipient's delivery records, both facets, and of every read cursor. Consumption changes only by acknowledgement, begin, finish, defer, reconciliation, cancel or the holder-gone rule; handover only by claim, confirmation, reconciliation or its lease rule. A handover never changes consumption. The cursor advances only when the recipient sends `message ack` with a cursor value. Reads change none of them. | `messaging` |
| R3 Discharge | Only `work finish` by the assignee, naming the request, closes an obligation, by publishing the canonical `reply` with `reply_to` set to the request, together with the delivery's acknowledgement (O2, O3, D4, D8); or the cancel paths O4 to O6. Discussion replies, progress, reads, acknowledgements, handovers, wake notifications and replies naming other requests never do. | `messaging` |
| R4 Retry after an uncertain provider effect | An external handover that is not confirmed before its handover lease ends becomes `handover_uncertain`; a work claim whose holder goes `gone` becomes `stalled`. Neither is ever retried on its own. A retry is permitted only through `message reconcile` with `safe_to_retry` and the retry evidence rule: proof that the original can no longer take effect, or a retry under the same provider-enforced idempotency key. A requeue or a new grant of execution also needs an open obligation. Write retries follow the retry key: same key and intent replays; same key and different intent is `retry_key_reused`; same key while the first is in flight is `busy`. | `messaging`; write attempts `cli` |

### Steps

| Row | Step | Owner of the change | Records after the step | Sender sees | Recipient sees | Operator sees |
|---|---|---|---|---|---|---|
| E1 | The sender's CLI records the attempt (key, fingerprint, full intent, attempt reference) | `cli` | Local attempt `recorded` | Nothing yet | Nothing | Nothing |
| E2 | The server authenticates, authorizes from current grants, and resolves recipients and the kind. For a program send it also checks that the caller is a participant (current program acknowledgement, D98); a stale project acknowledgement is not checked (D97). A failed check writes nothing | `api`, `identity`, `membership`, `messaging` | Unchanged; attempt `settled` (refused) | `refused`, exit 2, with the code and next step | Nothing | Nothing |
| E3 | **Durable point.** The send transaction commits | `messaging` | Message `committed`; deliveries `pending` and `not_handed`, each with its stable effect key; obligation `open` for a work request, keyed by (request, assignee); retry-key reservation in `storage`'s registry | (reply in flight) | (pending, not yet notified) | The message in history and its deliveries |
| E4 | The reply reaches the CLI | `cli` | Attempt `settled` | `ok`, exit 0, message id and sequence | | |
| E5 | The recipient's wake channel, waiting on `message read --wait`, sees the pending delivery and passes the provider a wake hint | `wake` (no bus record); `status` records the notification observation | Delivery unchanged | | A wake hint; it may repeat | Last notification time |
| E6 | For an external-handover provider instead: the wake channel claims the handover and the provider confirms | `messaging` | Handover `handing` (H1) then `handed` (H2); consumption still `pending` | | The handed-over message | Handover confirmed |
| E7 | The recipient reads, with or without a filter | `messaging` (read only) | Unchanged | | The messages and their delivery ids | |
| E8 | The recipient acknowledges a non-work delivery, optionally with a cursor value | `messaging` | Consumption `acknowledged` (D2); cursor advanced if given | | `ok` | Delivery acknowledged |
| E9 | The assignee runs `work begin` | `messaging`; `membership` renews the lease | Consumption `leased` (D3); obligation `open`; session `working` | | `ok` | Work begun |
| E10 | Progress, question or blocker messages in the request's conversation | `messaging` | New messages (each through E1 to E8); obligation still `open` | | | Progress in history |
| E11 | The assignee runs `work finish` with the outcome | `messaging` | `reply` to the request `committed`; obligation closed (O2); consumption `acknowledged` (D4), one transaction | The lead gets the reply as a delivery | `ok` | Obligation closed with its outcome |
| E12 | The holder session goes `gone` | `membership` (session); `messaging` (delivery) | Session `gone`; consumption `stalled` (D6) | The lead gets a `manager` alert | On rejoin, the stalled delivery in `work read` | The stalled delivery and its age |
| E13 | A handover lease ends unconfirmed | `messaging` | Handover `handover_uncertain` (H3). The session stays live and any work claim is untouched | The lead gets a `manager` alert | | The uncertain handover |
| E14 | The recipient session or the lead of the delivery's project reconciles (H4, H5, D9) | `messaging` | Handover `handed` (H4) or `not_handed` (H5); consumption back to `pending` (D9) only with evidence and an open obligation | | The message again if requeued | The reconciliation and its evidence |

### Observable outcomes for the required cases

| Case | What happens | Sender sees | Recipient sees | Operator sees | Resulting state |
|---|---|---|---|---|---|
| **A1 Lost response to a send** (case a) | E3 commits; the reply is lost before E4 | `uncertain`, `outcome_unknown`, exit 3, with `attempt`. Re-running with `--attempt` resends the retained intent, re-authorizes and returns the original result with `replayed: true`, exit 0, same message id | The message, delivered once | One message, one delivery per recipient | Message `committed`; attempt `settled` after the replay; no second message |
| **A2 Lost response, then a replay that is not `ok`** (case a with rule (b)) | As A1, then the replay is refused because access was revoked or narrowed (`not_member`, `forbidden`, `unauthenticated`, `session_expired`), or it meets `busy` or `uncertain` with `internal_error` | The replay's envelope, with the same `attempt` and a next step to re-run with `--attempt` (after restoring access, where that is the cause; a command the bus supplies for that is kept; the local `membership_changed` refusal instead has a null command and `data.actor` `operator`). The saved result is withheld. Never a fresh-key send | The message, as in A1 | The original message, committed | Attempt `pending_reconciliation` until a replay returns `ok`, or until the caller discards it after reading the conversation |
| **A3 Lost response to an acknowledgement or a finish** (case a) | `message ack` or `work finish` commits; the reply is lost | `outcome_unknown`, exit 3. The replay returns the original result, `replayed: true` | | One acknowledgement, or one reply and one closed obligation | Delivery `acknowledged`; obligation closed once |
| **B Filtered read** (case b) | A progress note is sent (sequence 10), then a question (sequence 11), both to the recipient. The recipient reads with a kind filter for questions, handles the question and acknowledges its delivery id with cursor 11 | | The question only. The next unfiltered read still returns the progress note's delivery as `pending` | The progress note's delivery still `pending` | Question `acknowledged`; cursor 11; progress note `pending` although it lies behind the cursor. The reference system advanced its read cursor past the non-matching message and lost it; here filters and the cursor never change delivery state (R2) |
| **C1 Server restart mid-delivery** (case c) | The server stops and restarts with deliveries pending, claimed and in handover | A request whose commit had not happened returns `outcome_unknown`; the replay settles it | Its wake channel reconnects and waits again from its cursor; hints for still-pending deliveries may repeat | Readiness drops and returns; no record lost | Committed records unchanged; lease deadlines are absolute and continue to run |
| **C2 Wake channel restart mid-handover** (case c) | A wake channel holding an external handover lease stops before the provider confirms | | Possibly the message, possibly not | The handover `handover_uncertain` at lease end, with a `manager` alert; the session stays live | `message reconcile` settles it: `done` when the provider shows the message received; `safe_to_retry` only when the provider reports the original rejected, cancelled or expired, or the retry carries the delivery's effect key, the original's provider idempotency key. A missing history entry is not enough; without evidence it stays uncertain. The reference system's seat bridge already marks such a delivery uncertain; the target records the reconciliation in the bus |
| **C3 Worker conversation restarts during begun work** (case c) | The assignee's provider exits after `work begin` | The lead gets a stall alert | After resume and rejoin with continuity, `work read` shows the stalled delivery. The worker either continues it (`work begin`, D7) and finishes normally, or, if it had finished before the crash, runs `work finish` with the recovered result and evidence (D8) | Session `gone` then `idle`; delivery `stalled` then `leased` or `acknowledged` | Obligation `open` until the finish; nothing lost, nothing started twice without a decision. If the lead had force-cancelled meanwhile, the delivery is `withdrawn` and both paths are refused |
| **D Retry key reused with changed content** (case d) | A retry carries a used key with a different intent (another body, kind, destination or reply reference) | `refused`, `retry_key_reused`, HTTP 422, exit 2; next step: send the new request with a new key | Nothing new | The original message only | No second effect; the original record is not overwritten |
| **E Overlapping and late starts** | Start B arrives while start A's dispatch is outstanding; or A's dispatch completes after its join deadline, after a probe saw no terminal | B gets `busy`, or `uncertain` if A's fate is unknown | | One seat reservation, one launch id | Exactly one backend session; the seat stays `uncertain` until the backend confirms both facts (seat machine) |
| **F Handover, then work** | The lead assigns a request to a worker on an external-handover provider. The wake channel claims and confirms the handover; the worker runs `work begin`, then `work finish` | `work assign` `ok`; later the reply | The request by handover; `work begin` `ok` | Handover `handed`, consumption `leased`, then `acknowledged` | Obligation `completed`. The confirmed handover did not consume the delivery that `work begin` needed (D3, H2) |
| **G Pause between roster read and assignment** | The lead reads the roster with a worker eligible; the operator pauses the worker's seat; the lead runs `work assign` | `refused`, `state_conflict`, exit 2, with the exclusion reason `seat_paused`; nothing published | Nothing | No request, no obligation | Unchanged. The same check makes a repeated `start` on a paused seat `operator_stopped`, never `unchanged` |

## Agreement with the contract standard

The lead's ruling on the contract standard's approval made four rules
mandatory for this design. The standard states each one in the section named
below, and this document enforces it in the place named.

| Rule | Contract standard | Enforced here |
|---|---|---|
| (a) An uncertain write may report an effect as `unknown`, and repeats every preview entry as `applied`, `kept`, `not_attempted` or `unknown` | [Envelope](contract-standard.md#the-envelope), rules; [Status](contract-standard.md#status-and-honest-results), rule 7; required vector 5 | Session removal and every effect-listing write; rows A1 and C1 |
| (b) A write whose reply was lost stays pending for reconciliation with that attempt until a replay returns `ok`; the caller is never told to resend with a fresh key | [Retry keys](contract-standard.md#retry-keys-and-attempts); required vector 1 | Message and send attempt, `pending_reconciliation`; row A2 |
| (c) A repeated seat start never returns `unchanged` or exit 0 while the seat is `starting`, before its join is verified, nor while it is paused or its wake readiness is unverified | [Status](contract-standard.md#status-and-honest-results), rule 3; required vector 6 | Seat machine; cases E and G |
| (d) A wrong registration secret stays an opaque `unauthenticated` end to end; the CLI never rewraps a server 401 or 403 as `forbidden` | [HTTP](contract-standard.md#http); required vector 7 | Credential issuer seam (target design) and the client transport |

## Expiry defaults

Every expiry is a rule with a stated value (9.7). The away hold
and the resume window are fixed in the code, and the work claim follows the
session. The other times are bus settings
([the bus settings file](../operator/admin-settings.md)).

| Rule | Default | Applied by | Effect |
|---|---|---|---|
| Session lease | 90 seconds; renewed by authenticated activity, reads included (WP18 FR-01), and by the wake channel's heartbeat every 30 seconds | `membership` | `idle` or `working` to `away` |
| Away hold | 72 hours from the lapse; a constant | `membership` | `away` to `gone` at `held_until`, with the effects `gone` has always had |
| Stale-session retirement | 7 days `gone`, counted from `held_until` after a lapse | `membership` | `gone` to `retired`; history and work kept |
| Resume window | 7 days from the rule retirement, inclusive; a constant | `membership` | A rule-retired session resumes through `session join`; past it, the session enrols fresh |
| Observation freshness (component health, wake readiness, dispatcher health) | Three missed stated intervals | `status` | The fact reads as stale, then `unknown`; a departed process is never shown idle. The same rule as the session lease |
| Handover lease | 5 minutes | `messaging` | `handing` to `handover_uncertain` (H3) |
| Work claim | While the holder's session lease is live or the holder is `away` before `held_until` | `messaging` | `leased` to `stalled` (D6) |
| Join intent | 30 minutes without progress | `membership` | `expired` |
| Launch join deadline | 120 seconds after dispatch | `membership` | `starting` to `uncertain`; to `vacant` only on backend confirmation |
| Stall windows | Not begun 15 minutes after assignment; no activity from the assignee for 60 minutes on begun work; any `stalled` delivery or uncertain handover at once | `manager` | An alert to the lead; no transition |
## Round 2 dispositions

The approval review of round 1 (Codex `gpt-6.2-astra`, effort max, read-only,
2026-11-28) rejected the design with 13 blockers and 4 notes. The orchestrator
ruled all 13 blocking under the lean rule. Each scenario was traced through the
machines before and after the fix; the trace is the cited row or case.

| Finding | Disposition in this document |
|---|---|
| 1 A confirmed handover stranded the assignment | Fixed: a delivery has separate consumption and handover facets, and a handover never consumes (Delivery; R2). Case F runs assign, handover, begin and finish. |
| 2 Restart recovery stranded completed work or revived cancelled work | Fixed: from `stalled` the assignee resumes its own claim (D7) or finishes with recovered result and evidence (D8); requeue and new execution need an open obligation; a forced cancel withdraws the delivery for good (D10). Case C3. |
| 3 Absent history was taken as evidence for retry | Fixed: the retry evidence rule (Delivery); case C2. |
| 4 Seat recovery could launch a second agent; E12 ended a healthy session | Fixed: a reservation is released only on backend confirmation of both process absence and dispatch completion or abandonment; a gone session leaves the seat `uncertain` (Seat); a handover lease end leaves the session live (E13). Case E adds the late dispatch. |
| 5 The attempt machine dropped unresolved writes | Fixed: after `unknown`, only `ok` settles an attempt (one exception since slice 1 D117, in the attempt rows); every other replay result keeps it pending with the same `--attempt` (the local `membership_changed` refusal keeps it pending with a null command); the full intent is retained; an explicit discard ends it (Message and send attempt; case A2). |
| 6 A headless start needed a conversation that did not exist yet | Fixed: the reservation is keyed in the launcher's scope; the child binds by launch id with the server-minted conversation reference and a child-private launch proof; resume needs authenticated continuity (Seat; Join flow, launch binding and continuity). |
| 7 Mint without the lead approval | Fixed: mint guards for digest, intent-bound approvals and slot availability, for every kind of join (Join flow). |
| 8 No program acknowledgement gate | Fixed: per-conversation program acknowledgements in `membership`, gating program history, send and wake, rechecked on held reads, with directive inspection kept open (Session). |
| 9 Approval did not bind grants and limits | Fixed in the target design (governance): one digest over the whole scoped policy, verified at publish. Here the acknowledged digest is that same policy digest (Session). |
| 10 `result` contradicted the unified reply | Fixed: one `reply` kind; `work finish` publishes the canonical correlated reply (Obligation; R3). |
| 11 Assignment to a paused seat | Fixed: wake readiness and an unpaused seat are eligibility conditions, rechecked at publish and before `unchanged` (Seat; O1; case G). |
| 12 Missing slice-1 writes | Fixed in the target design's catalogue (handover claim and confirm, observation report, available agents, `session offer` in slice 1). |
| 13 Proxy leakage of credentials | Fixed in the target design (credential transport). |
| Note 15 Weak filtered-read vector | Folded in: case B now acknowledges a later match with its cursor and checks the earlier non-match. |
| Notes 14, 16, 17 | Folded into the target design. |

## Round 3 (scoped, lead ruling)

The round 2 review (Codex `gpt-6.2-astra`, effort max, read-only, 2026-11-28)
resolved 10 of the 13 round 1 findings. The lead authorised one scoped round
covering exactly the ten rules below; nothing else was reopened.

| Rule | Change | Where |
|---|---|---|
| 1 Two-fact release on every route to `vacant` | The guard (no process and the dispatch ended or abandoned) now governs the `starting`, `uncertain`, `ready` and `paused` routes, including session expiry, leave and retirement | Seat; session (lease expiry row) |
| 2 First-response `uncertain` keeps the attempt | A complete `uncertain` envelope for the first send (HTTP 500 `internal_error`) goes to `unknown`, never `settled` | Message and send attempt |
| 3 Launcher-and-seat key scope | Stated in the contract standard's retry keys and the target design's D-07 | Contract standard; target design |
| 4 Process exit never authorizes re-execution | The retry evidence rule needs evidence about the original effect or idempotency enforced at its destination | Delivery, retry evidence rule |
| 5 Leave, remove and revoke route claims through `stalled` | D6 covers every loss of the holder's live authority, in the same transaction | Session; delivery D6 |
| 6 The operator hold survives; hold epochs | The hold is a seat field kept through expiry, `uncertain` and rejoin; each pause and release increments the hold epoch, and an older `seat report` never overrides it; `seat pause` is in slice 1; a third seat vector | Seat; target design catalogue |
| 7 Scoped caller on H4 and H5 | The recipient session or the lead of the delivery's project, checked against that delivery | Delivery, handover; E14 |
| 8 Mint does not make a seat ready | The seat stays `starting` until a fresh positive wake observation | Session (mint row) |
| 9 Negative wake on a repeated start | `channel_not_ready`, exit 2; `could_not_check`, exit 3, only for an unreadable fact | Seat (`ready` row) |
| 10 Start replay | Historical launch receipt plus current state and readiness, no new dispatch | Seat, replaying a start |

**Traces after the change.**

- **Rule 1.** A ready seat's session lease expires while its terminal still
  runs. Before: the seat could reach `vacant` on process absence alone, and a
  new `start` could mint a second launch id while the first dispatch was still
  unconfirmed. After: the seat goes `uncertain`; a probe that sees no process
  without confirming the dispatch ended leaves it `uncertain`; a `start` gets
  `could_not_check`; only both confirmations release the reservation.
- **Rule 4.** A worker submits an external job, then crashes before `work
  finish`; its process is confirmed absent and its launch ended. Before: those
  facts plus a lead decision allowed `safe_to_retry` and a second submission.
  After: they are not evidence; without a statement from the holder
  conversation, a report from the job's destination, or the destination's own
  idempotency, `message reconcile` is refused and the delivery stays
  `stalled`. The lead can force-cancel, which records the effect as `unknown`.
- **Rule 5.** A `working` assignee runs `session leave` holding a claim.
  Before: the session went `left` with the delivery still `leased`, and a
  forced cancel closed the obligation without withdrawing it. After: the leave
  transaction moves the claim to `stalled` (D6); a forced cancel withdraws it
  with the effect recorded (D10); remove and revocation behave the same way.
- **Rule 6.** The operator pauses a ready seat; the session's heartbeat stops;
  the conversation reconnects and rejoins; a positive probe follows. Before:
  the seat went `uncertain`, then `ready`, losing the pause. After: the hold is
  kept, the probe takes the seat to `paused`, and only `seat pause` with
  release clears it. A late `stopped` report carrying the epoch of a pause the
  operator has since released is refused and changes nothing.
