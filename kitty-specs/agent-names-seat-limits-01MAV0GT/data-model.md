# Data model: agent names and seat limits

Citations are to the primary checkout. The base design is "the name stays with the conversation".
The resume add-on was dropped by Kent's ruling of 2026-12-27.

## E1. Join seat (existing family `membership/seats`, store schema unchanged)

A join seat is a seat record written by membership at a join's mint. It is never written through
`seat.configure`. Its fields follow the frozen shape (shapes.go:123-133, api.go:225-238):

| Field | Value at creation | Source |
|-------|-------------------|--------|
| id | `<machine>-<project>-<role>-<N>`, at most 48 characters, matching `^[a-z][a-z0-9-]{0,47}$` (rules.go:61) | allocator (E2) |
| project, role | the intent's scope | intentRecord.Scope (api.go:182) |
| machine | the agent record's machine | agentRecord.Machine (api.go:159) |
| backend | `attended` | constant |
| provider | the agent record's provider (`claude_code` or `codex`) | agentRecord.Provider (api.go:160) |
| workspace | null | an intent workspace is a mapping id, not a path |
| state | `ready` | — |
| hold, hold_epoch | false, 0 | — |
| reservation | null, always, for the seat's whole life | — |
| bound_session | the minted session id | — |
| conversation_ref | the join's conversation | — |
| autostart, role_approval, operator_profile | false, null, null | D110 defaults |

**Invariants**
- I1. A join seat never has a reservation. For any seat,
  `bound_session != null && reservation == null` holds exactly when the seat is a bound join seat.
  Today a release clears both together (seat_evidence.go:166-167), and `bindSeat` binds only seats
  that carry a launch.
- I2. Every join seat id is a key in `membership/join_seats` (E3). No operator seat ever is.
- I3. `session.seat == id` for the session it was minted for. Every later session of the same
  conversation that rebinds through continuity has it too.
- I4. A seat is never deleted. Its id is never given again (E2's skip rule).

**State transitions** (states from the store enum, shapes.go:127):

| From | Event | To | Where |
|------|-------|----|-------|
| (none) | unseated join minted | ready (bound) | mint → names.go |
| ready | seat.pause | paused | seats.go:433-436 |
| paused | seat.pause --release | ready | seats.go:433-436 |
| ready or paused | session lease lapses (away) | unchanged | expiry.go (away does not call seatSessionEnded) |
| ready or paused | session gone by rule | vacant, bound_session := null | seatSessionEnded (seat_evidence.go:212), join branch |
| vacant | continuity rejoin of the same conversation | ready (bound) | join.go rejoin, join branch (after 589) |
| any but retired | session left, retired deliberately, or removed | retired, bound_session := null | seatSessionEnded called from depart (remove.go:168) |
| vacant | session retired by rule | unchanged (vacant) | expiry.go:273 |
| vacant | seat.configure remove | retired | seats.go:339-343 (with the codex remove exemption) |
| vacant | seat.start --new or --resume | refused (state_conflict or session_live) | seat_start.go:91-108, unchanged |

## E2. Seat number counter (new family `membership/seat_numbers`, Record)

| Member | Type | Notes |
|--------|------|-------|
| id | `"<project>/<role>"` | the precedent is governance/roles (publish.go:126) |
| project | slug | key part 1 |
| role | slug | key part 2 |
| highest | integer, 1 or more | the highest N given for the pair |
| (record meta) | revision, generation, created_at, updated_at, last_change | storage.RecordShape (families.go:67-84) |

**Invariants**
- C1. Only membership writes it, inside the serialized writer (P3).
- C2. `highest` never decreases.
- C3. For every seat whose id ends in `-<P>-<R>-<n>`, `highest(P,R) >= n`. Three things keep this
  true: the format-9 seeding, allocation, and the `seat.configure` bump when a seat is created.
- C4. An allocation gives the smallest `n > highest` for which `<machine>-P-R-n` is not an existing
  seat id. It refuses `seat_name_too_long` when the name would be longer than 48. A refusal rolls
  back and counts nothing.

## E3. Join seat index (new family `membership/join_seats`, Index)

| Member | Type |
|--------|------|
| key | seat id |
| value | `{"schema_version": 1}` (versioned(), the same shape as `membership/deadlines`, shapes.go:145) |

It is written once, at the mint that creates the seat, and never removed. It is the only way to
tell a vacant join seat from a vacant operator attended seat (design 1.6). A format-9 migration
writes no rows here.

## E4. Project seat maximum (admin settings, `projects.<P>.seat_maximum`)

| Field | Type | Bounds | Default |
|-------|------|--------|---------|
| seat_maximum | integer | 1 to 64 | unset, meaning no limit |

It is read once at controller start. The accessor `Settings.SeatMaximum(project)` returns a
`(Value, bool)` pair. It reaches membership through the optional `ProjectLimits` interface on
`Policies`. It is never part of a presented policy or its digest.

## E5. Occupancy (derived, never stored)

`occupancy{Limit, Holders, Reserved, ProjectLimit, ProjectCount}` (occupancy.go:19).
- Holders: the sessions that have not departed, by effective state. Away and gone count; left and
  retired do not (occupancy.go:32-44, sessions.go:18-19).
- Reserved: unbound, unexpired seat reservations (occupancy.go:67-80). Join seats never contribute.
- ProjectCount: the sum of Holders and Reserved over every scope of the project, every role
  included.
- `open()`: `Holders+Reserved < Limit`, and also `ProjectCount < ProjectLimit` when the project has
  a limit.
- Refusal reasons, in order of precedence: `project_full`, then `lead_taken` or `role_full`, then
  `name_too_long`. The last one applies to the form, and to a command join through the
  `seat_name_too_long` code.

## E6. Join intent (`membership/join_intents`)

Unchanged in the base.
