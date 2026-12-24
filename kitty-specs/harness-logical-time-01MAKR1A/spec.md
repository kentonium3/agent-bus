# Mission Specification: Cheap logical time in the contract harness

**Mission Branch**: `kitty/mission-harness-logical-time-01MAKR1A`, lands on `feat/harness-logical-time`, then one PR into `main`
**Created**: 2026-12-24
**Status**: Draft
**Input**: Order of the project lead, `m-168r00vnexfp121ectmx6ygv29`, on Kent's approval; rulings on five design choices, `m-7gevili567fkrq5pkezpsg10xx`; GitHub issue #320.

## Intent Summary *(confirmed through the order and rulings above)*

- **Who and what:** everybody who waits for CI. The contract harness runs vectors on a simulated clock, but still spends real time on it: it sleeps after the clock has already moved, and it replays every heartbeat across long jumps one at a time.
- **Outcome of this mission:** the cost of long jumps goes, on all three operating systems, for every slice-1 run. **The sleeps stay exactly as they are.** They are a second mission with its own go ([requirements and draft](research/second-delivery.md)).
- **Rule that always holds:** no vector may check less than before. This must be **proven**. "All vectors still pass" is not a proof.
- **Not decided here:** nothing is open. Windows and macOS figures are estimates until a hosted run measures them.

## Why the simple change is unsafe

*(This is why the sleeps are not part of this mission, and why a proof is.)*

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

### User Story 3 - The product stays clean (Priority: P1)

As an operator, I want the released program to contain none of this, so that no test route exists on a real installation.

**Why this priority**: Hard requirement of the project lead.

**Independent Test**: Build the release program and look for the route, its marker names and its symbols. Do the same on the test build, where they must be found.

**Acceptance Scenarios**:

1. **Given** the release program, **When** it is inspected and run with the test clock's setting, **Then** the route is unknown and nothing from this mission is in it.
2. **Given** the build tag removed from one of the test-only files, **When** the check runs, **Then** it fails.

---

### User Story 4 - It stays safe later (Priority: P2)

As a maintainer, I want the protection to survive changes by people who never read this spec.

**Why this priority**: A silent return to slow replay, or a batch that sends less, would otherwise go unnoticed.

**Independent Test**: Run a gate whose jumps all fall back, and a changed batch against the small synthetic case. Both must fail.

**Acceptance Scenarios**:

1. **Given** a slice-1 gate in which no jump used the fast path, **When** it finishes, **Then** the gate fails.
2. **Given** a PR that changes how a jump sends its heartbeats, **When** the ordinary tests run, **Then** the small comparison catches a missing, late or exchanged one.

### Edge Cases

- **A pinned old program** is the server or the client: it does not know the fast path and must keep working unchanged.
- **The vector's time limit** ends a jump halfway: the vector fails, and no later step runs.
- **Two sessions beat at the same simulated moment:** the order stays as today, by actor name.
- **A faster jump can make a later part of the same wait longer**, because replay time counts towards a wait today. The wait's total stays the same.
- **Two alerts at the same moment** get their numbers in random order, today as well. The comparison ignores the order only for alerts that tie in class, rule and time.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Deep comparison | As the project lead, I want two runs of a vector compared on outcome and reason, every step with its full answer, every server log line, and every stored record, so that a silent difference shows. Simulated times are compared exactly. The counters the controller saves at shutdown belong to it. | High | Open | [build] | no |
| FR-002 | Honest noise | As the project lead, I want a field ignored only if two runs of the unchanged harness differ in it, with a written reason. An unused rule fails the tool. Noise excuses only the one observation in which two reference runs differ, never the whole vector. Missing evidence fails. | High | Open | [build] | no |
| FR-003 | The comparison can fail | As the project lead, I want every seeded fault caught by a named part of the comparison on a named vector. One that survives fails the proof. Faults for heartbeats: one missing, one too few, one too many, all late, two swapped, clean-up of deadlines skipped, alerts in another order, credentials of two sessions exchanged, a slow or oversized or cancelled answer. A skipped final write cannot show in a comparison; it has its own test on the real route. Each fault needs a passing control run and evidence that it fired. | High | Open | [build] | no |
| FR-005 | Heartbeats in one go | As someone waiting for CI, I want a jump of 1,000 or more heartbeats done with one request, in which the controller handles each heartbeat with its ordinary code at that heartbeat's simulated time, in today's order. | High | Open | [build] | no |
| FR-006 | Same effects | As the project lead, I want the same records, revisions, receipts, counters, log lines, deadlines and alerts as a replay. No deadline is processed inside a jump. The sweep stays with the caller that does it today; a jump inside an inline schedule has none. | High | Open | [ratchet] | yes — paired with the seeded faults of FR-003 on the same vectors |
| FR-007 | Safe fallback | As a maintainer, I want today's replay, with its code unchanged, used whenever a condition for the fast path is missing, and the gate's report to say how often and why. | High | Open | [build] | no |
| FR-008 | On disk before the next step | As the project lead, I want everything from a jump written to disk before the harness goes on. A failed write or an internal error fails the vector. | High | Open | [build] | no |
| FR-012 | Nothing in the release program | As an operator, I want the release program to contain neither the route nor the test hook (delayed write to disk). The check must find all of them in the test build and nothing in the release build. | High | Open | [build] | yes — the same check must find each item in the test build |
| FR-013 | Guarded route | As an operator, I want the route in the test build to work only with the test clock switched on and a token from the owner-only clock directory. It refuses times that go backwards and lists that are too long. | High | Open | [build] | no |
| FR-015 | The fast path stays in use | As a maintainer, I want the slice-1 gate to fail if none of its jumps used the fast path, on each operating system. | Medium | Open | [build] | no |
| FR-018 | Permanent small comparison | As a maintainer, I want every PR to compare both ways on a small synthetic case with two beating sessions, one that lapses and two alerts with a required order, including the seeded faults. | High | Open | [build] | no |
| FR-019 | Shards stay balanced | As someone waiting for CI, I want the slice-1 shards divided by the new durations. | Medium | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Heartbeat time | All catch-up in slice 1 takes at most 100 s of vector time on Linux with 8 processes (measured: 511 s today, 67 s in the prototype). A small cost per heartbeat is accepted. | Performance | High | Open |
| NFR-005 | Cost of the permanent checks | The added checks take at most 2 minutes per operating system on each PR. | Performance | Medium | Open |
| NFR-006 | Stable results | Three full runs in a row on each operating system without a failure that needs a rerun because of this mission. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Frozen contracts | No vector, fixture, schema or other frozen contract file changes. If one proves unavoidable, stop and ask the project lead; its freeze row would be D127. | Technical | High | Open |
| C-002 | No change of meaning | The controller's own maintenance stays on real time. Heartbeats are not merged or skipped. | Technical | High | Open |
| C-003 | Proof before change | The comparison exists and is stable on today's harness before the harness changes. | Technical | High | Open |
| C-004 | Waits stay | No wait, sleep or sweep changes. Slice 5 does not use the fast path. | Technical | High | Open |
| C-005 | Scope | The fast path is used in slice 1 only. Slices 4, 4a and 5 share the harness and must behave as before. | Technical | High | Open |
| C-006 | Seeded faults stay out | Faults seeded into product code are never committed to the product. Only the harness's own test cases stay. | Technical | High | Open |
| C-007 | Runner queue | The throwaway PR that measures Windows and macOS runs only while the runner queue is quiet. | Operational | Medium | Open |
| C-008 | Start of the build | The project lead gave the go for this delivery on 2026-12-24 (`m-stsuxade439hn417o2kfp0ao05`), before the CI throughput mission has landed. | Operational | High | Open |
| C-009 | Named in the last review | The brief for the review after the merge names the test hook and the plan changes that no reviewer has seen (`2cb838f0` and later). | Process | High | Open |

### Key Entities

- **Jump:** one move of the simulated clock to a later time, with the heartbeats due on the way.
- **Beat:** one heartbeat of one actor at one simulated time. It may be a renewal, a read, or both.
- **Clean-up pass (retention):** the controller's removal of old records, on a real timer, first 5 seconds after start.
- **Receipt of equivalence:** the filed result of the full comparison: commits, noise rules, undecidable vectors and fault table.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For the 20 vectors with a long jump, on every system where they run, the comparison shows no difference beyond listed noise and no undecidable observation. For every other vector the run shows that it replayed as today — [build] · no-op passable: no (the receipt must list the vectors that batched)
- **SC-002**: Every seeded fault that today's harness catches in one of these vectors is caught by the new one at the same step — [build] · no-op passable: no
- **SC-003**: Heartbeat catch-up in slice 1 takes at least 80% less time on Linux. Windows and macOS are measured and reported without a target — [build] · no-op passable: no
- **SC-005**: The number of vectors run in each slice is the same as before — [ratchet] · no-op passable: yes (paired with SC-001 on the same runs)
- **SC-006**: The released program contains nothing from this mission — [ratchet] · no-op passable: yes (the same check finds everything in the test build)

## Assumptions

- The sharding on `main` stays. The mission does not depend on whether CI also learns to skip jobs.
- Measurements so far come from one Linux machine. The Windows gain is an estimate.
- Two alerts at the same moment being numbered at random is existing behaviour and not part of this mission.

## Evidence

Design and research with raw data were written before this spec, on `f9d9cb07`: the heartbeat design by `claude-fable-5-2`, the sleep research by `claude-opus-5-6`. The plan phase brings the parts that are needed into this directory.
