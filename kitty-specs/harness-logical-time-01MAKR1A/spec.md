# Mission Specification: Cheap logical time in the contract harness

**Mission Branch**: `kitty/mission-harness-logical-time-01MAKR1A`, lands on `feat/harness-logical-time`, then two PRs into `main`, one per delivery
**Created**: 2026-12-24
**Status**: Draft
**Input**: Order of the project lead, `m-168r00vnexfp121ectmx6ygv29`, on Kent's approval; rulings on five design choices, `m-7gevili567fkrq5pkezpsg10xx`; GitHub issue #320.

## Intent Summary *(confirmed through the order and rulings above)*

- **Who and what:** everybody who waits for CI. The contract harness runs vectors on a simulated clock, but still spends real time on it: it sleeps after the clock has already moved, and it replays every heartbeat across long jumps one at a time.
- **Outcome:** both costs go, on all three operating systems, for every run.
- **Rule that always holds:** no vector may check less than before. This must be **proven**. "All vectors still pass" is not a proof.
- **Not decided here:** nothing is open. Windows and macOS figures are estimates until a hosted run measures them.

## Why the simple change is unsafe

This finding shapes every requirement below. Deleting the sleep leaves almost every vector green and **silently switches off checks**:

- Six vectors fail without the sleep. They are the harmless part, because somebody would notice.
- **At least 14 more stay green and stop catching a fault that they catch today.** This was measured with faults seeded into the product.
- The clearest case: `ret-protected`, `ret-away-kept`, `ret-live-replay` and `ret-idle` exist only to check the controller's clean-up of old records. It runs on a real timer, 5 seconds after start. Without the sleep the vector ends first, stays green and tests nothing.

The same holds for the heartbeats: of six seeded faults, pass/fail results caught three in part and three not at all. Comparing the server log and the stored records caught all six.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - The proof comes first (Priority: P1)

As the project lead, I want a tool that compares two runs of every vector in depth, so that I can trust a faster harness.

**Why this priority**: Without it, a weakened check looks exactly like a passing one.

**Independent Test**: Compare two runs of today's harness, then a run with a seeded fault. The first pair must match, the second must not.

**Acceptance Scenarios**:

1. **Given** two runs of the unchanged harness, **When** they are compared, **Then** every remaining difference is listed as noise with a reason, or the vector is listed as not decidable.
2. **Given** a run in which one heartbeat is missing, one is extra, all are one second late, or two are swapped, **When** it is compared, **Then** the tool reports the vector and the first difference.
3. **Given** a noise rule that matches nothing, **When** the tool runs, **Then** it fails.

---

### User Story 2 - Long clock jumps are cheap (Priority: P1)

As someone waiting for CI, I want a 72-hour simulated jump to cost seconds, so that the Windows gate no longer takes most of its time replaying heartbeats.

**Why this priority**: About 55 of 90 Windows minutes in slice 1.

**Independent Test**: Run the 20 vectors with long jumps both ways and compare them in depth.

**Acceptance Scenarios**:

1. **Given** a jump of 1,000 heartbeats or more and a controller that supports it, **When** the vector runs, **Then** the jump uses a fixed small number of requests from the harness, and every heartbeat still takes effect at its own simulated time.
2. **Given** a shorter jump, an unsupported controller, a heartbeat that needs harness state, or background work in the vector, **When** the clock moves, **Then** the harness replays the heartbeats as today.
3. **Given** a heartbeat in the jump that the server answers with an internal error, or a failed final write to disk, **When** the jump ends, **Then** the vector fails.

---

### User Story 3 - Waiting only where something real is running (Priority: P1)

As someone waiting for CI, I want a simulated wait to take real time only while something runs on real time, so that no run sleeps for nothing.

**Why this priority**: About 1,117 of 1,339 slept seconds in slice 1, per operating system.

**Independent Test**: Run the seeded faults with the old and the new waits. The same vectors must catch each fault at the same step.

**Acceptance Scenarios**:

1. **Given** a live provider process or unfinished background work, **When** a wait ends, **Then** the harness sleeps as long as today.
2. **Given** a controller that has not finished its first clean-up pass, and an old wait that would have reached it, **When** a wait ends, **Then** the harness waits until the controller reports the pass as finished.
3. **Given** a controller that never reports it, **When** the limit is reached, **Then** the vector fails and says why.
4. **Given** a process that the harness cannot classify, **When** a wait ends, **Then** the harness sleeps as long as today.
5. **Given** only a controller that has finished its pass, or nothing at all, **When** a wait ends, **Then** the harness does not sleep.

---

### User Story 4 - The product stays clean (Priority: P1)

As an operator, I want the released program to contain none of this, so that no test route exists on a real installation.

**Why this priority**: Hard requirement of the project lead.

**Independent Test**: Build the release program and look for the route, its marker names and its symbols. Do the same on the test build, where they must be found.

**Acceptance Scenarios**:

1. **Given** the release program, **When** it is inspected and run with the test clock's setting, **Then** the route is unknown and nothing from this mission is in it.
2. **Given** the build tag removed from one of the test-only files, **When** the check runs, **Then** it fails.

---

### User Story 5 - It stays safe later (Priority: P2)

As a maintainer, I want the protection to survive changes by people who never read this spec.

**Why this priority**: A new timer or a new kind of child process would reopen the gap without anyone noticing.

**Independent Test**: Add a timer to the controller, or a new way to start a process, in a scratch copy. A test must fail in each case.

**Acceptance Scenarios**:

1. **Given** a new real timer in the controller, **When** the ordinary tests run, **Then** one fails until the timer is classified with a reason.
2. **Given** a slice-1 gate in which no jump used the fast path, **When** it finishes, **Then** the gate fails.
3. **Given** a night, **When** the scheduled run comes, **Then** slice 1 also runs once on Linux with the old sleeps.

### Edge Cases

- **A pinned old program** is the server or the client: it does not know the fast path and must keep working unchanged.
- **The vector's time limit** ends a jump halfway: the vector fails, and no later step runs.
- **Two sessions beat at the same simulated moment:** the order stays as today, by actor name.
- **Several short waits add up** to the controller's 5 seconds, and a restart starts the count again.
- **Faster replay makes the remaining sleeps longer**, because replay time counts towards a wait today. Measure both halves together.
- **Two alerts at the same moment** get their numbers in random order, today as well. The comparison ignores the order only for alerts that tie in class, rule and time.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Deep comparison | As the project lead, I want two runs of a vector compared on outcome and reason, every step with its full answer, every server log line, and every stored record, so that a silent difference shows. Simulated times are compared exactly. The counters the controller saves at shutdown belong to it. | High | Open | [build] | no |
| FR-002 | Honest noise | As the project lead, I want a field ignored only if two runs of the unchanged harness differ in it, with a written reason. An unused rule fails the tool. Noise excuses only the one observation in which two reference runs differ, never the whole vector. Missing evidence fails. | High | Open | [build] | no |
| FR-003 | The comparison can fail | As the project lead, I want every seeded fault caught by a named part of the comparison on a named vector. One that survives fails the proof. Faults for heartbeats: one missing, one too few, one too many, all late, two swapped, clean-up of deadlines skipped, alerts in another order, credentials of two sessions exchanged, a slow or oversized or cancelled answer. A skipped final write cannot show in a comparison; it has its own test on the real route. Each fault needs a passing control run and evidence that it fired. | High | Open | [build] | no |
| FR-004 | Same checks for the waits | As the project lead, I want each of the nine seeded product faults of the research (`ready-late`, `leave-late`, `ack-late`, `mute-late`, `hold-late`, `busy-late`, `retain-live`, `retain-all`, `idle-count`) caught by the same vectors at the same step with old and new waits. | High | Open | [build] | no |
| FR-005 | Heartbeats in one go | As someone waiting for CI, I want a jump of 1,000 or more heartbeats done with one request, in which the controller handles each heartbeat with its ordinary code at that heartbeat's simulated time, in today's order. | High | Open | [build] | no |
| FR-006 | Same effects | As the project lead, I want the same records, revisions, receipts, counters, log lines, deadlines and alerts as a replay. No deadline is processed inside a jump. The sweep stays with the caller that does it today; a jump inside an inline schedule has none. | High | Open | [ratchet] | yes — paired with the seeded faults of FR-003 on the same vectors |
| FR-007 | Safe fallback | As a maintainer, I want today's replay, with its code unchanged, used whenever a condition for the fast path is missing, and the gate's report to say how often and why. | High | Open | [build] | no |
| FR-008 | On disk before the next step | As the project lead, I want everything from a jump written to disk before the harness goes on. A failed write or an internal error fails the vector. | High | Open | [build] | no |
| FR-009 | Sleep by what is running | As someone waiting for CI, I want the length of a wait decided by which processes and work are alive, never by a list of vector names. Anything unknown keeps today's sleep. | High | Open | [build] | no |
| FR-010 | Wait for the clean-up pass | As the project lead, I want the harness to wait for the controller's own report that the first clean-up pass has finished, before the next step or stop, whenever today's harness would have reached it by then: through sleeps, ordinary work or a replay. A fixed margin is not allowed. A missing report fails the vector. | High | Open | [build] | no |
| FR-011 | Evidence per wait | As the project lead, I want a log for every wait: what was alive, how long the controller had run, how long the harness slept, and why. | High | Open | [build] | no |
| FR-012 | Nothing in the release program | As an operator, I want the release program to contain neither the route nor the two test hooks (delayed write to disk; first clean-up pass finished). The check must find all of them in the test build and nothing in the release build. | High | Open | [build] | yes — the same check must find each item in the test build |
| FR-013 | Guarded route | As an operator, I want the route in the test build to work only with the test clock switched on and a token from the owner-only clock directory. It refuses times that go backwards and lists that are too long. | High | Open | [build] | no |
| FR-014 | New timers are noticed | As a maintainer, I want an ordinary test to fail when a controller package gains an unclassified real timer, or the harness starts a process or background work outside the one counted place. | High | Open | [build] | no |
| FR-015 | The fast path stays in use | As a maintainer, I want the slice-1 gate to fail if none of its jumps used the fast path, on each operating system. | Medium | Open | [build] | no |
| FR-016 | Old sleeps every night | As the project lead, I want slice 1 to run every night on Linux with the old sleeps, so that a kind of fault nobody thought of can still be caught by accident. | Medium | Open | [build] | no |
| FR-017 | Time limit back to normal | As a maintainer, I want the limit per vector in the slice-1 and slice-5 gates back at the runner's default of 6 minutes instead of 15. | Medium | Open | [build] | no |
| FR-018 | Permanent small comparison | As a maintainer, I want every PR to compare both ways on a small synthetic case with two beating sessions, one that lapses and two alerts with a required order, including the seeded faults. | High | Open | [build] | no |
| FR-019 | Shards stay balanced | As someone waiting for CI, I want the slice-1 shards divided by the new durations. | Medium | Open | [build] | no |

### Which delivery accepts what

Each delivery has its own PR and its own receipt.

| | First: long jumps, slice 1 only | Second: shorter waits |
|---|---|---|
| Functional | FR-001, FR-002, FR-003, FR-005, FR-006, FR-007, FR-008, FR-013, FR-015, FR-018 | FR-004, FR-009, FR-010, FR-011, FR-014, FR-016, FR-017 |
| Both, each for its own part | FR-012 (first: delayed write; second: clean-up pass), FR-019 | FR-012, FR-019 |
| Non-functional | NFR-001; NFR-005 and NFR-006 for its own part | NFR-002, NFR-003, NFR-004; NFR-005 and NFR-006 for its own part |
| Success | SC-001 and SC-002 for the vectors that batch, with evidence that all others replay; SC-005, SC-006 | SC-001 and SC-002 in full; SC-003, SC-004, SC-005, SC-006 |

The first delivery has no target for the hosted Windows time. It is measured and reported.

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Heartbeat time | All catch-up in slice 1 takes at most 100 s of vector time on Linux with 8 processes (measured: 511 s today, 67 s in the prototype). A small cost per heartbeat is accepted. | Performance | High | Open |
| NFR-002 | Sleep time | Slice 1 sleeps at most 300 s in total on Linux (1,339 s today, about 222 s in the prototype). | Performance | High | Open |
| NFR-003 | Hosted Windows time | No slice-1 Windows shard takes longer than 15 minutes in three hosted runs, setup included, with today's four shards (32.5 minutes was the longest of eight runs on 2026-12-24). This is an estimate; the first hosted measurement may show it to be wrong, and the project lead then decides. | Performance | High | Open |
| NFR-004 | Headroom under the limit | On every operating system the slowest vector takes at most half of the 6-minute limit in three hosted runs. | Reliability | High | Open |
| NFR-005 | Cost of the permanent checks | The added checks take at most 2 minutes per operating system on each PR, and the nightly run with old sleeps at most 60 runner minutes. | Performance | Medium | Open |
| NFR-006 | Stable results | Three full runs in a row on each operating system without a failure that needs a rerun because of this mission. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Frozen contracts | No vector, fixture, schema or other frozen contract file changes. If one proves unavoidable, stop and ask the project lead; its freeze row would be D127. | Technical | High | Open |
| C-002 | No change of meaning | The controller's own maintenance stays on real time. Heartbeats are not merged or skipped. | Technical | High | Open |
| C-003 | Proof before change | The comparison exists and is stable on today's harness before the harness changes. | Technical | High | Open |
| C-004 | Two deliveries | Long jumps land first, with their own proof and PR. The waits follow as a second delivery, and only after the project lead has seen the result of the first. | Technical | High | Open |
| C-005 | Scope | Slices 1, 4, 4a and 5, on the systems where their gates run today. Slice 6 does not use the simulated clock. The attach and relay waits stay as they are. | Technical | High | Open |
| C-006 | Seeded faults stay out | Faults seeded into product code are never committed to the product. Only the harness's own test cases stay. | Technical | High | Open |
| C-007 | Runner queue | The throwaway PR that measures Windows and macOS runs only while the runner queue is quiet. | Operational | Medium | Open |
| C-008 | Start of the build | Building starts when the project lead says so, after the CI throughput mission has landed. | Operational | High | Open |
| C-009 | Named hooks | The brief for the review after the merge names both test hooks. | Process | High | Open |

### Key Entities

- **Jump:** one move of the simulated clock to a later time, with the heartbeats due on the way.
- **Beat:** one heartbeat of one actor at one simulated time. It may be a renewal, a read, or both.
- **Clean-up pass (retention):** the controller's removal of old records, on a real timer, first 5 seconds after start.
- **Receipt of equivalence:** the filed result of the full comparison: commits, noise rules, undecidable vectors and fault table.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For every vector and operating system that the gates of slices 1, 4, 4a and 5 support, the comparison shows no difference beyond listed noise, and no observation is undecidable in a vector that uses a new path. Exclusions are listed and not counted as equal — [build] · no-op passable: no (the receipt must list the vectors that used a new path)
- **SC-002**: Every seeded fault is caught at least where today's harness catches it: 100% of the pairs of vector and step — [build] · no-op passable: no
- **SC-003**: The longest Windows slice-1 job takes at most 15 minutes instead of about 30 — [build] · no-op passable: no
- **SC-004**: Slice 1 needs at least 1,300 seconds less vector time per operating system — [build] · no-op passable: no
- **SC-005**: The number of vectors run in each slice is the same as before — [ratchet] · no-op passable: yes (paired with SC-001 on the same runs)
- **SC-006**: The released program contains nothing from this mission — [ratchet] · no-op passable: yes (the same check finds everything in the test build)

## Assumptions

- The sharding on `main` stays. The mission does not depend on whether CI also learns to skip jobs.
- Measurements so far come from one Linux machine. The Windows gain is an estimate.
- A fault class that remains weaker: a future controller timer that misfires. FR-014 and FR-016 cover it. No such timer exists today.
- Two alerts at the same moment being numbered at random is existing behaviour and not part of this mission.

## Evidence

Design and research with raw data were written before this spec, on `f9d9cb07`: the heartbeat design by `claude-fable-5-2`, the sleep research by `claude-opus-5-6`. The plan phase brings the parts that are needed into this directory.
