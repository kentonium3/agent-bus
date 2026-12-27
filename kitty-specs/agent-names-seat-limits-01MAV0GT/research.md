# Research: agent names and seat limits

Technical design by architect-alphonso (Claude Opus 5.5), 2026-12-27, read against main f187d543 plus the spec. Reviewed and adopted by the orchestrator (lab-worker-b, Claude Opus 5.5). Citations are `path:line` in this repository.

**Rulings applied after the design was drafted (2026-12-27):**
- Kent, relayed in m-kfa6xsh9v51j827c3cuy7bi8dw: the name stays with its conversation. There is no resume or takeover choice; the design's separable resume add-on (its section 11) is dropped and is not part of this mission. The gone-agent hold stays the existing configurable `retirement_seconds`.
- Lead, m-juq3hzjb67m19bmhlvsb8cs3ur:
  - **L1 = (a).** Amend the frozen vectors mechanically, by a script, so the diff provably changes only an ordinary join's `"seat": null` to a bound variable. Record this in D135. No `agent_names` setting.
  - **P1.** S3 takes store format 9; the parked seat-adoption mission renumbers if it resumes.
  - **P2.** `install seat add` numbering is accepted as designed (3.4 option c).
  - **agent-bus#338.** Comment only after S3 merges, noting that conversations joined before S3 are still not covered.
  - **Upgrade order.** Clients and attaches before the controller, in the plan and the admin docs.
- Lead, m-5wu7ma3ytqlvc5uaz46cfc0w1g: rulings B to E, as the design applies them.

Each decision below records the decision, its rationale and the alternatives considered.

---

## 0. Summary of the decisions

| # | Decision | Why |
|---|----------|-----|
| D-1 | A join's mint creates the seat in the same transaction. The seat is `attended` with no reservation, `machine` and `provider` come from the agent record, its workspace is null, and its state is `ready`, bound to the session. | One commit point (P3, P5). `bindSeat` cannot be reused because it dereferences `Reservation` (seat_join.go:366). |
| D-2 | Seat ids made by joins are recorded in a new membership index, `membership/join_seats`. There is no new member on the seat record. | The frozen seat schema and its slice-4b pin stay as they are (slice4b_pins_test.go:52). The index is the one safe way to tell a join seat from an operator attended seat once both are vacant (see 1.6). |
| D-3 | A new store family `membership/seat_numbers`, keyed `(project, role)` and holding `highest`. Membership writes it at mint, and when `seat.configure` creates a seat whose id fits the pattern. Store format 9 seeds it by suffix match. | Ruling E. Only the store's serialized writer touches it (P3). |
| D-4 | The join seat follows its session. It is `ready` while the session is live or away, `vacant` once the session is gone or retired by rule (the conversation can still come back), and **auto-retired** when the session departs by command (left, deliberate retirement, `session.remove`). | Section 3a. This is the option the design recommends. |
| D-5 | The project maximum lives inside `roleOccupancy`. Every admission site that calls it is then enforced with no change at the call site. Exceptions: `seat_join.go:264` (it sets the reason), and the two menu sites that count holders only (`choices.go:54`, `join.go:380-381`), which move to the same count. | Ruling B. There is one predicate, so the form and admission cannot disagree (NFR-004). |
| D-6 | A new data reason `project_full`. A new catalogue code `seat_name_too_long`. The `join.choices` reasons gain `project_full` and `name_too_long`. | Rulings B and C. |
| D-7 | A new operator read `project.limits`: `GET /v1/project/limits`, `agent-bus project limits`. Governance owns it, it takes `Bearers: op.Operator` and `PureRead`. | Ruling D. It follows the existing `signal.status` operator-only read. |
| D-8 | `install seat add` with no seat name computes N from the seat list (`seat list --all`) by suffix match. The server's configure bump keeps the counter at or above every pattern id. | This is the smallest surface: no new operation, and the pinned `seat.configure` request is unchanged (see 3.4). The alternative is an open point. |
| D-9 | Attach accepts a bound seat with no reservation as an **unlaunched** seat: no launch and no challenge. Clients must be updated before the controller. | An old attach would stop with `state_conflict` (poller.go:36-39). |

---

## 1. Seat creation at the join's commit point

### 1.1 Where

`mint` (acknowledge.go:207-252) is reached from three places:
- an unseated first acknowledgement (acknowledge.go:150-168);
- an accepted offer, which comes back through acknowledge;
- a launch acknowledgement, where `seat.ID != ""`.

Change: when `seat.ID == ""` (no launch), mint calls a new `s.nameSeat(c, r)` in the new file
`internal/membership/names.go` before the session is saved. `nameSeat` does the following:
1. Loads the agent record `r.Principal.Agent` with `loadMembershipRecord[agentRecord]`, the same
   way seatPrincipal does (seat_join.go:162). It needs `machine` and `provider` (api.go:157-164).
2. Allocates N (section 3).
3. Checks the conversation with `conversationUnowned(tx, name, r.ConversationRef)` (seats.go:215-223).
   A conversation that another live seat records is refused `state_conflict` with `data.seat`. This
   is rare: it only happens with an operator seat prepared by adoption. One-line known limit.
4. Builds the seat record. The fields are listed in data-model.md, E1. In short: `backend
   attended`, `provider` from the agent record, `workspace` null, `state ready`, `hold false`,
   `hold_epoch 0`, `reservation null`, `bound_session` the new id, `conversation_ref` the
   conversation, `autostart false`, `role_approval null` and `operator_profile null`. Saves it
   with `saveSeat` (seats.go:241-243).
5. Puts `membership/join_seats[name]`.
6. Sets `session.Seat = &name`. There is no readiness rotation and no `clearSeatReadiness`,
   because there is no launch.

**Workspace.** It is null. The intent's workspace is a governance mapping id (api.go:152-155,
join.go:685-702), not a native path. Membership cannot turn it into one, and only a launch reads
`seat.workspace` (seat_start.go:118-120). The answer to "from the intent's workspace mapping?" is
no.

**Binding without a launch.** `bindSeat` (seat_join.go:352-356) calls `rotateSeatReadiness`, which
writes `r.Reservation.ReadinessChallenge` (seat_join.go:366). That would panic on a nil reservation.
A join seat therefore never goes through `bindSeat`. `names.go` writes its own `bindJoinSeat`, about
6 lines, which sets `session.Seat`, `BoundSession`, `ConversationRef` and `State "ready"`. Today
every seat that is bound also has a reservation: `bindSeat` is only reached from mint with a launch
seat (acknowledge.go:217-221) and from a launch rejoin (join.go:589-592), and a release clears both
(seat_evidence.go:166-167). So `BoundSession != nil && Reservation == nil` happens **only** for a
join seat. The design uses that derived test where a seat is already bound (1.4). It uses the index
where a seat is vacant (1.6).

**The join result.** The name is `session.seat` in mint's reply (acknowledge.go:248, built by
`sessionView`). `core.SessionView.Seat` already exists (core/types.go:19). The roster candidate
already shows `seat{id,state}` (roster/eligibility.go:69-79). No response schema changes to carry
the name.

**One warning moves.** `acknowledgementWarnings` (acknowledge.go:281-296) drops
`wake_not_observed` when `session.seat` is non-null, treating that as "a seated launch". After S3
every ordinary join is seated. The test must become `intent.launch_id == null`: the reply carries
`data.intent` (acknowledge.go:248), and `core.IntentView.LaunchID` exists (core/types.go:48). A
replay reads the same saved data.

### 1.2 The state machine of a join seat

These are the seat states in the store enum (shapes.go:127). The lifecycle uses no new state.

```
(mint)        -> ready      bound to S, conversation C
ready         -> paused     seat.pause (seats.go:433-436), unchanged
S away        :  stays ready/paused (away does not call seatSessionEnded, expiry.go:239-243)
S gone (rule) -> vacant     seatSessionEnded, join-seat branch (1.3); bound_session := null, conversation C kept
vacant        -> ready      a continuity rejoin of S in C (1.4)
S retired by rule : seat stays vacant (already vacant since gone); C may still come back within ResumeWindow
S left / retired deliberately / session.remove -> retired   (D-4, section 3a)
vacant        -> retired    seat.configure remove (seats.go:339-343), also for codex (1.5)
```

### 1.3 `seatSessionEnded`

`seatSessionEnded` (seat_evidence.go:212-222) marks a bound seat `uncertain`, because a launched
seat waits for stop evidence to be released. A join seat has no launch, so nothing would ever
release it. The change adds a branch: when `r.Reservation == nil`, do the following.
- If the session departed (`left` or `retired`), set `retired` (section 3a).
- Otherwise (the session is `gone`), set `vacant`.
- In both cases clear `BoundSession` and keep `ConversationRef`.

It is called from `gone` when there is no stop (expiry.go:239-243) and from `depart`
(remove.go:168). Both are the moments where the session stops binding the seat. Rule retirement
(`retire`, expiry.go:273-286) runs after `gone`, so the seat is already vacant then.

### 1.4 Continuity and rejoin (FR-003)

- **Away, coming back in place.** `comeBack` (expiry.go:290-323) changes no seat. The seat was
  still bound.
- **A continuity `session.join` (rejoin).** It currently **drops** the seat. In join.go:589-602,
  `retainedLaunchSeat` returns empty when there is no launch (seat_join.go:331-343 and
  seat_evidence.go:290-296), so the branch at join.go:597-601 sets `session.Seat = nil`. The change
  adds a branch ahead of that: when `session.Seat` names a seat in `join_seats` that is not
  retired, has `ConversationRef == session.ConversationRef`, and has `BoundSession` null or equal to
  the session, call `bindJoinSeat` (ready). If any of those fails, behave as today: drop the link,
  and the session goes on without a name. That case is reached only after an operator retired the
  seat. One-line known limit.
- **A rule-retired session inside the window.** `resumeDecision` (resume.go:28-78) admits it with a
  room check (resume.go:66), and the rejoin above rebinds the seat.
- **Acknowledgement continuity.** `acknowledgeContinuity` (acknowledge.go:302-328) and its
  `retainedLaunchSeat` call (acknowledge.go:106) do not change. They return empty for a join seat
  and touch no seat.
- **Pre-S3 sessions.** A session that joined before the upgrade has `Seat == nil` and stays unnamed
  through its own continuity. FR-012 ratchet; known limit.

### 1.5 Interactions

- **Seat start and restart (D121).** A join seat is refused by the existing rules, with no new code.
  `--new` is refused because its conversation has joined (seat_start.go:91-101, `state_conflict`,
  or `session_live` while it is live). `--resume` goes through `restartSeat` → `resumeSeat`, which
  needs a joined intent that carries a `launch_id` (seat_join.go:53-55). It finds none, so it
  returns `errSeatContinuity` and the start is refused `state_conflict` (seat_start.go:105-108).
  Known limit: the D121 fresh path through `seat.configure expected_conversation` (seats.go:297-301
  and 375-409) could in theory turn a vacant join seat into a launched seat. That is not normal
  operation, so there is no defence.
- **Seat questions and the seat list (D126).** Join seats appear in `seat list`, sorted by
  `menuSeats` (seats.go:551-563). They raise no questions. `late_launch` needs a reservation.
  `session_lost` needs a bound session that is gone or retired, and a join seat unbinds at gone
  (1.3). The no-cause retirement question needs a retirement with no cause, and join seats always
  have one. `seat status` from the session itself already works (seats.go:469-479 allows the bound
  session).
- **Adoption (seats.go:349-358, agent-bus#338).** A conversation that joined after S3 is recorded
  by its join seat. A configure that adopts it is therefore refused by `conversationUnowned`
  (seats.go:350-352) with `data.seat` naming the join seat. That is a behaviour change, and it is
  documented. In practice the join seat already does what adoption was for. agent-bus#338 should
  be told so.
- **Autostart.** It is only allowed for `terminal` seats (seats.go:47-49, shapes.go:156). Join
  seats are `attended`, so they never autostart.
- **`seat_entry` (D110).** The entry members are written with their default values (autostart
  false, approvals null). `seatEntryView` (seats.go:156-176) works unchanged.
- **`HostedSeatSnapshot`** (seats.go:565-587) lists join seats with no hosted fields. No change.
- **Roster, commitments and waits** that are keyed by seat (roster/eligibility.go:69-79,
  manager/owned.go:68, manager/waits.go:551-580) now see a seat for ordinary sessions. That is the
  point. A seat hold pauses assignment (`seat_paused`), as for launched seats.
- **Attach (client).** It treats `session.seat != null` as a launched binding. `readSeat`
  (wake/poller.go:24-42) requires `reservation.conversation_ref == conversation` and a valid
  launch id, and otherwise ends with `state_conflict`. The supervisor then reads
  `seat.Reservation.ID` (wake/supervisor.go:234-240). The change: `wakeSeat.Reservation` becomes a
  pointer. A bound seat with no reservation reads as unlaunched, so `session.launch` stays empty
  and the readiness path is the ordinary one (supervisor.go:799-805). `held` and `relayQuestions`
  work unchanged (poller.go:44-50, supervisor.go:823-825). `WithSeatedReconnect`
  (supervisor.go:159-161) only stops the client from sending `workspace_ref` on continuity
  (cli/attempts.go:397). The server accepts that for a join seat, because the rejoin then takes the
  workspace from the previous intent (join.go:614-616).

### 1.6 Telling a join seat from an operator seat: deriving it versus marking it

There are two derivations, and both are unsafe once the seat is vacant.
- **By id pattern.** `install seat add` will name operator seats `<m>-<p>-<r>-<N>` too (FR-011).
- **By shape.** An operator attended seat can also have a null workspace, null approvals and no
  reservation (seats.go:38-42 make `workspace` optional).

Treating such an operator seat as a join seat at rejoin (1.4) would bind it without a launch. That
breaks its D121 resume, because `resumeSeat` needs a launch intent. Normal operation can reach that
case, so a marker is needed.

The design uses an **index family**, `membership/join_seats`, keyed by seat id. It does not use a
new seat member. That leaves the pinned `membership-seats.schema.json`, every seat view and every
`seat_view` vector unchanged. For a seat that is bound, the derived test
`BoundSession != nil && Reservation == nil` is exact (1.1) and is used there.

### 1.7 Codex

`seat.configure` refuses `provider codex` unless the backend is hosted (seats.go:294-296). Mint
writes the seat record directly with `saveSeat`, and the store shape allows `codex` for every
backend (shapes.go:125). So a Codex agent gets a name **without** opening `seat.configure` to
attended codex seats. One narrow change is needed: an operator could not retire a vacant codex join
seat, because the provider refusal comes before `remove` (seats.go:294 before 339). The change: a
`remove` of an existing seat whose body repeats the seat's own recorded provider skips the provider
check. This is behaviour only. The request schema already allows `codex` (seats.go:38).

---

## 2. Base flow, with no resume choice

| Step | What happens |
|------|--------------|
| Form or command join in conversation C, first time | It mints a session, and seat N is created and bound. The name is in `session.seat`. |
| Same C, lease lapsed, comes back before `held_until` | It returns in place (D109). The seat stays bound. |
| Same C, session gone or retired by rule, `session join --conversation C` | Continuity rejoin. The seat is bound again (1.4). Same name. |
| New conversation C2, same machine | A fresh join. A new seat with N+1. The old seat follows its own session (D-4). |
| C left, removed or retired deliberately | Its join seat is auto-retired (section 3a). |

---

## 3. The counter

### 3.1 Family

`membership/seat_numbers` is a Record family keyed `[]any{project, role}`, with record id
`project + "/" + role`. That follows the precedent of `governance/roles` (governance/publish.go:126-127).
The members are `project`, `role` and `highest` (an integer of 1 or more). Membership alone writes
it (P3). It is declared in `membershipFamilies` (shapes.go:106-146). See data-model.md, E2.

### 3.2 Allocation (names.go, inside the mint transaction)

```
n := highest(P,R)                       // 0 when there is no row
loop: n++; name := m+"-"+P+"-"+R+"-"+itoa(n)
      if len(name) > 48 -> refuse seat_name_too_long (rolls back; nothing counted)
      if seat(name) exists (any state, retired included) -> continue
put seat_numbers(P,R).highest = n
```

The loop ends because the number of seats is finite. Only the serialized writer runs it, so two
concurrent joins cannot get the same N (NFR-002). A test drives 20 concurrent mints.

**"A refused join after N was counted."** A refusal rolls back its transaction unless it is
`Committing()`, and the allocation step itself never commits a refusal. A refused join therefore
gives no number, so nothing can be reused. Every N that is given belongs to a committed seat. Seat
records are never deleted (survey; seats.go:339-343 keeps the record). The skip rule therefore
covers every later collision. This reading of FR-002 ("never given again") is recorded in the
plan.

### 3.3 Format 9 migration step (`internal/storage/migrate/step9.go`)

This follows the step8 precedent (step8.go:13-37) and step7's direct writes (step7.go:60-97).
- Register `Step{From: 8, To: 9, Name: "format-9"}`.
- `namesFormat = widen(signalsFormat, namesChanges, seatNumbersFamily(), joinSeatsFamily())`. Add
  it to `frozenFamilies` (frozen.go:41) and set `storage.CurrentFormat = 9` (format.go:11).
- The source rows are unchanged. The step only writes rows of the new families.
- **Seeding.** The known pairs are every `(project, role)` on any seat record, plus every published
  role in `governance/roles`, read through `tx.MigrationBucket` (migration.go:205-213). For each
  pair, find every seat id that ends in `-<P>-<R>-<n>`, where `n` is a positive decimal with no
  leading zero and the prefix in front is a non-empty slug. Set `highest = max n`. Write one row
  per pair that has a match.
- **Hyphens.** The rule matches on the **suffix** for each known pair and does not parse the
  machine, so it is deterministic whatever hyphens the names hold. An id that fits two pairs, such
  as `m-a-b-c-3` for (`a`,`b-c`) and for (`a-b`,`c`), seeds both. Seeding too much only skips
  numbers, which is allowed. A seat that was reconfigured to another pair keeps its id, so its old
  pair is still seeded through the published roles or other seats. If the pair is now unknown
  everywhere, the skip rule at allocation still prevents an exact collision.
- **Rows** are canonical records with the migration change stamp. The implementer confirms how
  `PutRecord` and direct `Put` stamp a row in a migration transaction (records.go:81-100; step7
  writes validated bytes directly). Then `ValidateMigrationTarget(namesFormat)` runs.
- **Idempotent** (NFR-003). The migration runner resumes from the committed format (migrate.go:53).
  A second run at format 9 has no step and returns `unchanged` (api/migrate.go:32-35).
  `join_seats` gets no rows, because no join seat existed before format 9.

### 3.4 The numbered default for `install seat add` (FR-011)

`seat add` needs the name **before** it does anything. The name keys the client checkpoint folder
and its lock (install/seatadd.go:113-122). A server that allocated during `seat.configure` would
therefore come too late.

The options:
- (a) Make `seat` optional on `seat.configure`. That amends the pinned request (pins line 47) and
  still comes after the client's lock.
- (b) A new keyed operator operation, `seat.number`. It adds a surface, and it burns a number on
  every failed add.
- (c) **Recommended.** The client computes the name from data it can already read, and the server
  keeps the counter honest:
  - The client reads `seat list --all` (`seat.status?menu=true&all=true`, seats.go:513-548,
    operator), computes `N = 1 + max n` over every seat id ending in `-<P>-<R>-<n>`, and names the
    seat `<cfg.Machine>-<P>-<R>-<N>`. This replaces seatadd.go:92-94.
  - On the server, `configureSeat` creating a new seat (seats.go:305-306) whose id ends in
    `-<P>-<R>-<n>` for its own project and role raises `seat_numbers(P,R).highest` to at least n.
    This is behaviour only; the schema is unchanged.

  The result equals the counter in every case without a race. In the race, a join on the same
  machine takes the same N between the read and the configure. The configure then finds a seat
  whose backend differs and refuses `state_conflict` (seats.go:307-309), and a rerun takes the next
  number. Known limit.

---

## 3a. Ended join seats and the project maximum (the lead's question)

**What counts.** `occupancies` (occupancy.go:51-82) is the one count behind every admission.

- **Holders** are `holders()` (occupancy.go:32-44): every session that has not departed, judged by
  its effective state (`s.effective`). `departed()` is only `left` or `retired`
  (sessions.go:18-19). A session that is **away** or **gone** therefore **still counts as a
  holder**. A session that is **retired**, by rule or deliberately, or **left**, does not. The
  occupancy comment says this directly: "Holders are its live, away and gone sessions"
  (occupancy.go:17-19).
- **Seats** count only through an unbound, unexpired **reservation** (occupancy.go:67-80; the
  test is `launch == nil ... return nil` at line 69). A join seat never has a reservation, so a
  vacant join seat **never counts**, whatever its state. With D-5, the project maximum adds up the
  same per-role counts, so the same is true for it.

So a join seat whose session has ended affects the maximum only through **its session**, as
follows.

| Session state | Holder? | Effect on the maximum |
|---------------|---------|------------------------|
| away (up to the 72 h away hold, D109) | yes | It holds a place. |
| gone (until `retirement_seconds`, default 604800 s = 7 days; adminsettings/settings.go:42) | yes | It holds a place. |
| retired by rule (it can still come back within `ResumeWindow` = 7 days; windows.go:16) | no | None. Coming back is admitted only with room (resume.go:66). |
| left, or retired deliberately (`session.remove`, remove.go:152-170) | no | None. |

**Consequence.** An agent that crashes holds its place, in its role and now in the project, for up
to about 10 days: the away hold, then gone until retirement. This is today's role-limit behaviour
(D109), not something S3 adds. A project maximum makes it more visible, though: a project with a
maximum of 3 and 3 crashed agents is `project_full` for days. The operator's remedy already exists:
`agent-bus session remove --session S` (sessions.go:319, operator bearer) ends the session and,
under D-4, retires its seat. The admin docs (FR-013) must say this. Ranked a likely risk in
section 10.

**Does a join seat have any use once its conversation is gone?** Without a resume choice, only for
**continuity of the same conversation**: away, gone, and rule-retired inside the resume window
(1.4). Once its session has departed by command, or the resume window has closed, that
conversation can never come back (resume.go:28-31 and 72-77). From then on the seat is only a
**history record** and a **number placeholder**. It does not need to be either. "Never reused"
holds through the counter. Retired seats keep their ids, so the skip rule still works.

**The options.**

| Option | What happens | Effect on "never reused" | Effect on the maximum | Cost |
|--------|--------------|--------------------------|-----------------------|------|
| A. Leave it vacant until the operator retires it | The seat stays `vacant` forever | none (counter) | none (vacant seats do not count) | Seat list clutter: one seat per join, forever. The operator has to clean up, and a codex seat needs the 1.7 remove change. |
| B. Auto-retire it when its session departs | The seat goes to `retired` in the transaction that ends the session for good | none (counter; the id is kept) | none | Needs a trigger for every way a session ends for good. A rule-retired session ends for good only when its window closes, which has **no deadline row** today (`resumeWindowOpen` is evaluated lazily, resume.go:82-88). |
| C. Count the seat toward the maximum until it is retired | The maximum counts seats, not sessions | none | Contradicts ruling B (holders plus reservations). Room returns only after an operator retires the seat. The form would need a reason for it. | Rejected. |

**Recommendation: B for departures by command, and A after a rule retirement.**
- Retire the seat in the same transaction when its session is **left**, **retired deliberately**
  or **removed**. This is the `seatSessionEnded` branch from 1.3, called from `depart`
  (remove.go:168). These are the common ends: `/agent-bus leave`, and an operator `session remove`.
- Leave the seat `vacant` while its session is **gone** or **retired by rule**. The same
  conversation may still come back, and FR-003 needs the seat to be there when it does.
- Do **not** add a deadline to retire it when the window closes. A seat that stays vacant after its
  window has closed is a one-line known limit: the operator retires it with `seat configure
  --remove`, or a follow-up issue adds a sweep. That is a rare cost, against new deadline machinery
  for every join seat.

This changes neither "never reused" nor the maximum.

---

## 4. The project maximum

### 4.1 The setting (adminsettings)

- **Name:** `seat_maximum`, under `projects.<P>`. It is an integer, bounded **1 to 64**, with no
  default (unset means no limit).
  - The bound 64 matches the role limit (settings.go:80-81). It also keeps refusal `data.limit`
    within its frozen `maximum: 64` (common.schema.json `refusal_data.limit`, around line 2299).
    A wider bound would widen that pinned member as well.
- **`Project`** (settings.go:103-107) gains `SeatMaximum *int`. `File()` copies it
  (settings.go:145-152).
- **Bounds** (settings.go:76-90) gains `case seatMaximum: return 1, 64, true`. **Names**
  (settings.go:95-97) appends it.
- **Parse:** validate.go:279-288. The project entry's `known` list gains `seat_maximum`, and the
  `other` callback reads it with `w.integer(value, at, 1, 64)` (validate.go:209).
- **Encode:** file.go:46-61. Write it when it is set.
- **Accessor:** `func (s *Settings) SeatMaximum(project string) (Value, bool)`. Set, it returns
  `{seat_maximum, n, "projects", "/projects/P/seat_maximum"}, true`. Unset, it returns
  `{seat_maximum, 0, "built_in"}, false`.
- **Check** (findings.go:137-171): a project with the setting gets
  `CheckValue{name: "seat_maximum", value, source "projects", pointer}`. An unset one gets no row,
  because "no limit" has no number. The unmatched-project finding (findings.go:48-53) already
  covers a project the store does not know. No new warning: lowering the maximum below the current
  occupancy is allowed, and nobody is removed (spec edge case).

### 4.2 How membership sees it

`governance/settings.go` gains
`func (s *Service) SeatMaximum(_ *storage.Tx, project string) (int, bool, error)`, read from
`s.deps.Settings` like the role limit (governance/settings.go:79-83). Settings are read once at
start (governance/settings.go:12-16).

Membership reads it through an **optional** interface on `s.deps.Policies`, checked by type
assertion:
`type ProjectLimits interface { SeatMaximum(*storage.Tx, string) (int, bool, error) }`. That is the
same pattern as `RoleCommitments` on the lead hook (occupancy.go:13-15 and 101). Every test fake of
`Policies` (api.go:30-38) keeps working unchanged. `core.RoleEntry.Limit` is **not** touched,
because it is in the presented policy and its digest (core/types.go:100; withAdminValues is applied
after the digest, governance/settings.go:77-78).

### 4.3 The count and the sites

`occupancy` (occupancy.go:19-27) gains `ProjectLimit` (0 means none) and `ProjectCount`. The
methods change as follows:
- `open()` is `count() < Limit && (ProjectLimit == 0 || ProjectCount < ProjectLimit)`.
- `data()` returns `{limit, occupancy, source}` for the role, as today, when the role is full.
- When the role has room and the project is full, it returns
  `{reason: "project_full", limit: ProjectLimit, occupancy: ProjectCount, source: "admin_settings"}`.
- When **both** are full, `project_full` wins: freeing a role place would not help. This is the
  precedence for every site and for the form.
- `ProjectCount` is the sum of `count()` over the scopes of project P, in the same `occupancies`
  map (occupancy.go:51-82). That covers every role, lead included, and roles that have since left
  the policy.

`roleOccupancy` (occupancy.go:90-109) fills in both. The admission sites:

| Site | Today | After |
|------|-------|-------|
| acknowledge.go:158-167 (mint) | Seated: `state_conflict {limit,occupancy,source}`. Unseated: `returnToMenu` → `choice_required {limit,occupancy,source,choices,intent,full_roles}` | Same, plus `reason: project_full` when the project is full. No edit at the site. |
| offer.go:150-155 (offer) | `state_conflict room.data()` | Same plus the reason. No edit. |
| offer.go:178-184 (offer accept) | `returnToMenu` | Same. No edit. |
| seat_join.go:258-267 (launch redemption, new conversation) | `state_conflict {reason role_full, seat, limit, occupancy, source}` and seat status command | The reason comes from `data()`: `role_full` or `project_full`. A **one-line edit** sets `role_full` only when no reason is present. |
| seat_start.go:127-137 (new launch) | `choice_required {limit,occupancy,source,seat,choices[wait]}` | Same plus the reason. No edit. |
| resume.go:66-77 (rule-retired session coming back) | `not_member {reason session_retired}` and the enrol command | Unchanged in shape; a full project also leads here. No edit. |
| joinchoices.go:58 (join.choices) | `role_full` / `lead_taken` | `project_full` wins, then `lead_taken` / `role_full`; and `name_too_long` (4.4). An edit to the reason switch (joinchoices.go:62-69). |
| choices.go:54-55 (server menu) | Holders only | Uses `roleOccupancy(...).open()`. A full pair becomes a `full_roles` entry: `limit` is the effective limit, `holders` is the occupancy, and the message is `fullRoleMessage` or the new `"Project %s is full (%d of %d). The limit is an admin setting."`. This amends D107 (holders only). The `full_role` shape is unchanged; only its description changes. |
| join.go:372-382 (`joinRoleOpen`) | Holders only | Uses `roleOccupancy(...).open()`. A pair that is not open goes to the menu. |

**Performance.** `joinChoices` already recounts once per role (a known limit at joinchoices.go:37).
The menu calls the count once per role too. Lean fix: `occupancies` computed **once** per read and
passed to a `roomIn(counts, scope)` helper. `roleOccupancy` stays the same for single-site callers.

Spec scenario US3.4 (a maximum of 5, lead limit 1, lead held): lead shows `lead_taken` while the
project has room, and worker stays open. That falls out of the precedence above.

### 4.4 `name_too_long`

- **The form.** `join.choices` computes the next name for the asking agent: the machine from its
  agent record, then `highest+1` with the skip rule, the same function as allocation run read-only.
  If the name is longer than 48, the pair is `accepting: false, reason: name_too_long`.
  `project_full`, `lead_taken` and `role_full` come before it, because they answer "can anyone
  join".
- **By command.**
  - `newJoin` (join.go:312-368) checks the length when project and role are named. A name that
    would not fit is refused `seat_name_too_long` and commits nothing.
  - The allocation at mint checks again, because N could gain a digit in the meantime, and refuses
    the same code. At that point the intent is put back at the menu (`resetToMenu`,
    acknowledge.go:183-194), and the refusal is `Committing()`.
- **The server menu** (joinMenu) lists that pair under `full_roles`, with message "The agent name
  `<name>` would be longer than 48 characters." The schema is unchanged.

### 4.5 What `controller.settings.check` shows

A project row gains `{name: "seat_maximum", value, source: "projects", pointer}` when the setting
is there. The check response's `name` enum (slice-5 controller.settings.check.response.schema.json:65-81)
gains `seat_maximum`. Nothing else changes.

---

## 5. The read API

- **Operation** `project.limits`, `GET /v1/project/limits`, CLI `agent-bus project limits`. Class
  operator. No query members (`Shape: object()`).
- **Owner** governance, which is the one source of limits (governance/settings.go:12-16). It is
  added to `governanceOps` (governance/publish.go:40-47) as
  `{Name: "project.limits", Method: GET, Bearers: op.Operator, Policy: unkeyed, PureRead: true, Handle: s.limits}`.
- **Operator-only enforcement.** The pipeline refuses any credential whose kind is not in
  `Bearers` with `forbidden` and `data.capability: "operator"` (api/pipeline.go:328-344:
  `wrongKind` falls through to `forbidden("operator")`). That covers base, session, registration
  and producer bearers. An unknown or revoked bearer is `unauthenticated` (identity/issuer.go:35-58).
  The precedent is `signal.status` (manager/signalstatus.go:50), whose forbidden vectors are in
  slice-1 vectors/signals.json:8651-8760.
- **It can never write.** `PureRead: true` makes the domain transaction read-only
  (api/pipeline.go:62; op.go:108). The handler reads only `s.deps.Settings` and
  `governance/roles`. There is no write surface (C-001).
- **The response** (`data`), schema in contracts.md C7:
  ```
  {"projects":[{"project":"vikunja",
                "seat_maximum":{"value":3,"source":"projects"} | {"value":null,"source":"built_in"},
                "roles":[{"role":"lead","limit":1,"source":"built_in"},
                         {"role":"worker","limit":4,"source":"projects"}]}]}
  ```
  The projects are the known ones (published roles, through `s.Roles`), in the order of the policy
  read. The roles are in published order. A project or role that only the settings file names is
  left out, because `controller settings check` already reports it as unmatched. The values are
  the configured ones. The commitment clamp to 1 (occupancy.go:101-106) is not shown. Known limit:
  the read says "limit 4" for a role held at 1 by its commitments, and the settings check's
  `admin_settings_constrained` warning names it.

---

## 6. Contracts and freeze

The full list is in contracts.md. Pinned files (slice-4b pins, slice4b_pins_test.go:23-62) that
change:
- slice-1 `common.schema.json`: the `refusal_data.reason` enum, and the `full_role` description;
- `catalogue.json`: the new code;
- `coverage-delegation.json`: a new row;
- `session.join.response` (http and cli): the `role_full` const becomes an enum.

`enroll.advance.response`, `membership-seats` and `seat.configure` are **not** changed in the base.

There is one new freeze row, **D135**. It is an outline in contracts.md C10. It amends D107 (the
menu count), D112 (the new setting), D134 (the `join.choices` reasons and form words) and D110
(join seats). It declares store format 9.

---

## 7. Restart and upgrade

| Change | Takes effect after |
|--------|--------------------|
| Names, seat creation, counter, auto-retire, project maximum enforcement, the `project.limits` read, the configure bump, the codex remove | A **new controller binary**. The binary refuses a format-8 store with `migration_required` (storage/format.go:15-24; the start order in D112), so the migration comes first. |
| Store format 9 | **Offline** `agent-bus controller migrate --root P` with the controller stopped. It is refused while the server runs (`ErrServerRunning`, migrate.go:29). It takes a snapshot first (api/migrate.go:20), is safe to rerun, and its second run returns `unchanged`. Order: stop, install the binary, migrate, start. |
| A `seat_maximum` edit | A settings edit plus `agent-bus controller start --restart`. The settings are read once at start (governance/settings.go:12-16). `controller settings check` validates the edit first. |
| Attach tolerating an unlaunched seat, the form's new reason words, `join.choices` parsing | A **client reinstall on every client machine**, and every `agent-bus attach` process restarted, **before** the controller is upgraded. An old attach on a new server ends every new join's binding with `state_conflict` (wake/poller.go:36-39). An old client also fails to read `join.choices` that carries `project_full` or `name_too_long`, giving `response_invalid`, because it checks replies against its frozen copy (cli/joinchoices.go:19-23). A new client with an old server is fine. |
| Skills | They are embedded in the binary (survey), so they arrive with the client reinstall. |

---

## 8. Directive 6: every agent-facing step

The operator chooses in the form. The model never chooses, so every step is mechanical. The token
costs are estimates of the tool result that the model reads and relays.

| Step | Surface | Classification | Est. tokens |
|------|---------|----------------|-------------|
| Open the join form | `join_form` (no argument) | mechanical | about 80 in, 300 to 600 out (the result, which shows the presented instructions when a pair is accepted) |
| Acknowledge the presented instructions | `join_acknowledge {digest}` | mechanical (copy the digest from `next_command`) | about 60 in, 400 out (session view; the name is in `session.seat`) |
| Join by command | `enroll advance --conversation C --project P --role R`, then `--digest D` | mechanical | 300 to 800 per run |
| Same conversation comes back | none (attach does it in place) or `session join --conversation C` | mechanical | 0 to 300 |
| Refusal `join_not_accepting` | form | mechanical: relay `data.pairs` | 150 plus 25 per pair |
| Refusal `join_choice_stale` (the pair filled) | form | mechanical | about 120 |
| Refusal `seat_name_too_long` | command | mechanical (fixed message and next step) | about 120 |
| Refusal `choice_required` / `state_conflict` with `project_full` | command | mechanical (relay the menu) | 200 to 500 |
| Limits read | `agent-bus project limits` (operator; a model relays only if the operator asks) | mechanical | 150 plus 30 per role |

---

## 9. Work packages

There are 8 WPs (the resume add-on was dropped). Owned files are disjoint and named by
path. "Codex" marks a WP that carries a security, credential or state-release property. Its review
runs at medium effort, one level lower by the amendment.

| WP | Scope | Owned files | Depends on | Acceptance (only its own deps) | Codex |
|----|-------|-------------|------------|--------------------------------|-------|
| WP01 | Contracts and freeze | the docs/design files listed in contracts.md C1-C10; `internal/contract/codes.go`; `internal/contracttest/gates/testdata/slice4b-contract-pins.txt`; `internal/contracttest/gates/testdata/freeze-rows.txt`; the new vector files (`vectors/names.json`, `vectors/project-limits.json`) | none | `TestFreezeRows`, the slice-4b pins, catalogue and coverage gates, the schema validity checks, and the `join_pair` copy test (once the Go copy is updated in WP06, the test is red-expected for WP06) | no |
| WP02 | Store format 9 | `internal/storage/format.go`; `internal/storage/migrate/step9.go`; `internal/storage/migrate/step9_test.go`; `internal/storage/migrate/frozen.go`; `internal/membership/shapes.go` | WP01 | Migrate a format-8 fixture: every row byte-identical, counters seeded by suffix (hyphen cases included), a second run `unchanged`. The store-migrate and store-reopen vectors pass with current_format = 9. | **yes** (migration) |
| **G1** | Real-binary **vectorgate** run, slices 1, 4, 4a, 5 and 6, CI-faithful | none | WP01, WP02 | Zero product failures. This is the first contact of the frozen vectors with format 9 and with the D135 schema edits. | |
| WP03 | Admin seat maximum and the operator limits read | `internal/adminsettings/settings.go`, `validate.go`, `file.go`, `findings.go` and their `_test.go`; `internal/governance/settings.go`; `internal/governance/limits.go` (new) and `limits_test.go`; `internal/governance/publish.go` (the ops list line) | WP01 | Parse, bounds, encode and check. `project.limits` returns values and sources. **Must-cover security:** base, session, registration and producer bearers are refused `forbidden {capability: operator}`; the read runs in a read-only transaction. | **yes** (operator authentication) |
| WP04 | The admission count and the project maximum | `internal/membership/occupancy.go`; `internal/membership/choices.go`; `internal/membership/seat_join.go` | WP01 | Unit tests through a fake `Policies` with `SeatMaximum`. Every site in 4.3 refuses with `project_full`. The menu uses the same count as admission (NFR-004 table test). A lowered maximum removes nobody. | no |
| WP05 | Names: seat creation, counter, continuity, auto-retire | `internal/membership/names.go` (new) and `names_test.go`; `acknowledge.go`; `join.go`; `joinchoices.go`; `seats.go`; `seat_evidence.go`; `api.go` | WP02, WP04 | Two joins give `-1` and `-2`. A 20-way race gives 0 duplicates. A retired seat is never reused; skip works. A continuity rejoin keeps the seat (FR-003). Left or removed → seat `retired`; gone → `vacant`. `wake_not_observed` is kept for joins without a launch. `seat_name_too_long`. `join.choices` has `project_full` and `name_too_long`. A codex join is named, and a vacant codex join seat can be removed. The configure bump. The existing seat, launch and enrol tests are unchanged. | **yes** (seat binding, state release) |
| **G2** | Vectorgate again, with the WP01 names and limits vectors | none | WP03, WP04, WP05 | Zero product failures | |
| WP06 | Client surfaces | `internal/wake/poller.go`; `internal/wake/supervisor.go`; `internal/wake/joinform.go`; `internal/wake/tools.go`; `internal/cli/commands.go`; `internal/cli/joinchoices.go` | WP01 (unit), WP05 (scratch bus) | Attach stays bound on a seat with no reservation. The form words "project full" and "name too long". `agent-bus project limits` prints the read. A scratch-bus run of US1. | no |
| WP07 | Numbered default for `install seat add` | `internal/install/seatadd.go`; `internal/install/seatadd_test.go` | WP05 | With no `--seat`: the name is `<machine>-<P>-<R>-<N>` from the seat list. An explicit name is unchanged. | no |
| WP08 | Docs and lean audit | `docs/design/admin-settings.md`; `docs/concepts.md`; the operator restart and rollout section in `docs/design/slice-1-contracts/README.md` | WP03, WP05, WP06 | FR-013: restart rules, name rules and the 48-character limit; "the form prevents accidents, not a security boundary"; the `session remove` remedy for a full project; clients before the server. | no |

**Size caps** (estimated non-blank code-line deltas; every touched component is at its cap; the
caps are soft and are raised by the measured delta in the same commit):

| Component | Cap | Delta |
|-----------|-----|-------|
| contract | 1766 (**exact**) | +2: the code constant and its message (WP01) |
| adminsettings | 1201 | +30 (WP03) |
| governance | 1809 | +55 (WP03) |
| storage | 4985 | +65 (WP02) |
| membership | 7313 | +200 (WP04 about +45, WP05 about +140, shapes about +15) |
| wake | 4080 | +25 (WP06) |
| cli | 12771 | +15 (WP06) |
| install | 11521 | +25 (WP07) |
| roster, status, launcher | — | 0 |

**Test budget** (posture rule 3). There is one owning test per behaviour.
- Unit layer: membership, adminsettings, governance, migrate, wake and install.
- Vectors: new `names.json` (US1 naming, a retired seat not reused, `seat_name_too_long`) and
  `project-limits.json` (read, forbidden for each bearer kind, `project_full` at join and in the
  form). `join-choices.json` is amended for the reason enum only if a vector shows it.
- Race: one Go test with 20 goroutines through the API (NFR-002).
- Must-cover security cases: the limits read refuses every non-operator bearer kind; the read
  writes nothing; the migration is lossless and idempotent; a continuity rejoin rebinds only a
  join seat that records **its own** conversation (an operator seat is never rebound without a
  launch).

---

## 10. Risks and open points

| Rank | Risk / question | Mitigation or question for the lead |
|------|-----------------|------------------------------------|
| **likely** | **Frozen vectors expect `"seat": null`** for ordinary joins (484 occurrences in 106 vector files, measured 2026-12-27). After FR-001 every ordinary join shows a seat id. Matching is exact after ignores (contracttest/match/body.go:67-69). | **Ruled L1 = (a)** (lead m-juq3hzjb67m19bmhlvsb8cs3ur): WP01 amends them with a committed script that rewrites only an ordinary join's `session.seat: null` to a bound variable. The diff check is that every changed line is that rewrite and nothing else. Recorded in D135. No `agent_names` setting. |
| **likely** | Old attach clients break against a new server (wake/poller.go:36-39), and old clients reject the new `join.choices` reasons. | Rollout order: clients first (section 7). A rollout note in D135. WP06 is the fix. |
| **likely** | Crashed agents hold project places for up to about 10 days (section 3a). With a maximum, the project looks full. | The docs name `session remove` (WP08). No product change: this is D109's existing behaviour. |
| plausible | **Store format number collision.** Unmerged mission seat-adoption-01MAHM91 has its own "store format 8, the seat record gains pending_adoption" (commit d3624e8d on `origin/kitty/mission-seat-adoption-01MAHM91-lane-*`, not an ancestor of HEAD). | **QUESTION P1.** Is that mission dead, or will it land? If it lands first, this mission's step becomes 8→9 on top of it, or 9→10. Decide before WP02 starts. |
| plausible | The menu now counts reservations and the commitment clamp (amending D107). Some slice-1 and slice-4 vectors with a live reservation could show a role moved from `choices` to `full_roles`. | G1 and G2 catch it. Amend any such vector in D135 with its reason. |
| plausible | A same-machine race between `seat add`'s list read and a join (3.4). | Known limit; `state_conflict`, and a rerun takes N+1. **QUESTION P2:** accept option (c), or should FR-011 use a server allocation (option b)? |
| plausible | Adoption (agent-bus#338) of a conversation that joined after S3 is refused (1.5). | It is documented. Comment on #338 that join seats now do what adoption was for. |
| rare | A join seat stays vacant after its resume window closes (3a, option B). | One-line known limit; the operator retires it. |
| rare | A refusal of a name that would not fit, because N gained a digit between the menu and the mint. | `seat_name_too_long` at mint; the intent goes back to the menu. |
| rare | The D121 fresh path converts a vacant join seat into a launched seat (1.5). | Known limit, no defence. |
| rare | `project.limits` shows the configured limit, not the commitment clamp (5). | Known limit. |

---


---

## Post-plan review round 1 folds (2026-12-27)

Codex gpt-6.2-astra (high) returned CHANGES NEEDED with 14 findings (`reviews/postplan-r1.md` in the mission notes). architect-alphonso (Claude Opus 5.5) verified each against the code at 9bacc90d. Nine are folded, four are known limits (1, 4, 7, 10), and 11 is split. These amendments take precedence over the sections above where they differ.

- **1.1, "The join result":** append
  > The CLI and MCP results do not carry `session`'s view. `enrollSession` (cli/enroll.go:620-660) reads `session.status` and reports the session id only. It gains an optional `seat` from that read (r1 #2).
- **1.3:** replace the body after the first sentence with
  > A join seat has no launch, so nothing would ever release it. Add `endJoinSeat(tx, session, retire)` in names.go. It acts only on a seat that is in `join_seats`, records `ConversationRef == session.ConversationRef`, and has `BoundSession` null or equal to the session. It sets `retired` when `retire`, and otherwise `vacant`, clears `BoundSession` and keeps `ConversationRef`.
  > - `seatSessionEnded` calls it when `r.Reservation == nil`, before the `BoundSession` test, with `retire` set for left or retired.
  > - `supersedeRule` (remove.go:136-139) calls it with `retire`, because removing a rule-retired session never reaches `depart`.
- **1.4, the continuity bullet:** replace "call `bindJoinSeat` (ready)" with "call `bindJoinSeat`, which sets `BoundSession` and then `applyHold()` (ready, or paused when held)".
- **1.5, Attach bullet:** append
  > The supervisor sets `session.launch` and clears the enrolment nonce only when `Reservation != nil` (supervisor.go:234-240). `ReadinessAllowed` (seat_evidence.go:261-271) treats a session whose seat is bound to it with no reservation as unseated, so its ordinary readiness is applied (r1 #3).
  >
  > Known limit: `WithSeatedReconnect` and the saved seat (cli/attempts.go:397) also stop `workspace_ref` for a named session, so a conversation that comes back from another clone keeps its old mapping (r1 #4).
- **3.3:** add after "Register `Step{...}`":
  > Both families are `Additive: true` (precedent step8.go:86), and `keylayout.go` gains `membership/seat_numbers {PartString, PartString}` and `membership/join_seats {PartString}`. Registration refuses a family without a layout (storage/families.go:108). The step test strictly reopens the result (r1 #9).
- **3.4 (c):** add a sub-bullet
  > - Before numbering, the client looks in its seat state directories for an unfinished `provision.json` whose recipe matches. If it finds one, it resumes it with its seat, conversation and retry keys (r1 #11).
- **4.4, "By command" first sub-bullet:** replace with
  > - `newJoin` (join.go:312-368) checks the length only when `r.LaunchID == nil` and `joinRoleOpen` found the pair open. A launch keeps its configured seat id. A name that would not fit is refused `seat_name_too_long` and commits nothing.
- **5, response paragraph:** replace "The projects are the known ones (published roles, through `s.Roles`), in the order of the policy read. The roles are in published order." with
  > The projects come from `governance/projects` and the roles from `ProjectRoles`, in policy order, as settings inspection does (api/run_files.go:69-80). A project with no policy is listed with no roles.
- **5, "It can never write":** append
  > "Never writes" means no domain write. The pipeline's lockout bookkeeping on authentication (pipeline.go:224-230, 343-345) is expected.
- **9, WP table:**
  - WP02 owned files add `internal/storage/keylayout/keylayout.go`.
  - WP05 owned files add `internal/membership/remove.go`.
  - WP06 owned files add `internal/cli/enroll.go` and `internal/cli/client.go`.
  - G1 and G2 acceptance as in the plan snippet above, and add the G3 row.
- **10, risk table:** replace the first `likely` row's mitigation with
  > Ruled L1 = (a), with per-class rules and companion changes (plan D-11, review r1 #12).


## Post-plan review round 2 folds (2026-12-27)

Codex gpt-6.2-astra (high), round 2 of 2: CHANGES NEEDED, 8 findings, all confirmed and folded by architect-alphonso (Claude Opus 5.5) at b97caf66. These amendments take precedence over everything above where they differ. Extra owned files: WP02 `internal/status/controller.go`; WP06 `internal/cli/shapes.go`; WP07 `internal/install/hosted_feature.go`.

- **1.1, step 3:** replace with
  > 3. Checks the conversation against operator seats only: `operatorSeatOwns(tx, r.ConversationRef)`, the `conversationUnowned` scan (seats.go:213-223) skipping seats listed in `join_seats`. A conversation that an operator seat records or a reservation holds is refused `state_conflict` with `data.seat`. The per-agent holder rule is `conversationFree` (acknowledge.go:199-205), which the mint already applies. A raw-reference check across agents would break `join-conversation-per-agent` and the fresh enrolment past the window (r2 #1).
- **r1 fold for 1.1 "The join result":** replace "reads `session.status` and reports the session id only. It gains an optional `seat` from that read" with
  > reads `wake.status`, whose rows carry no seat (core/types.go:292). It takes `seat` from the bearer entry it has already loaded (`before`, matching conversation and session id; saved at secrets.go:754-757), and `renderEnroll` prints it (r2 #3).
- **1.5, seat list bullet:** append
  > The default seat menu leaves out join seats (seats.go:513-548, filtered by `join_seats` when `all` is false). `seat list --all` shows them. `HostedSeatSnapshot` keeps the unfiltered list, and `checkDisable` (install/hosted_feature.go:373-376) accepts `attended` (r2 #6, #7).
- **3.3:** append
  > `internal/status/controller.go` `familyReads` gains both families (`statusRead`), and the slice-5 controller.status schemas gain both inventory rows (`minItems` 38). `migrate/families_test.go` names formats 8 and 9 explicitly in place of `len(frozenFamilies)-1` (r2 #2).
- **4.4:** delete the bullet "**The server menu** (joinMenu) lists that pair under `full_roles`…", and add
  > The server menu does not check the name. `enroll advance` sends a scoped answer only for a pair the menu offers (cli/enroll.go:313-319, 398-425), so an overlength pair must be offered for `newJoin`'s refusal to be reached (r2 #4). Only `join.choices`, which the form reads, reports `name_too_long`.
- **5:** append
  > The CLI response schema's `seat_maximum.value` is `oneOf` null or integer (cli/shapes.go:173-180; a type array panics at :227).
- **7, client row:** replace the `response_invalid` sentence with
  > An old form shows an empty reason label for the new reasons (wake/joinform.go:99), and the old CLI accepts them, because enum values decode as strings (cli/shapes.go:221-225).
- **9, WP table:**
  - WP02 adds `internal/status/controller.go`.
  - WP06 adds `internal/cli/shapes.go`.
  - WP07 adds `internal/install/hosted_feature.go`.
