# Second delivery: shorter waits (not part of this mission)

Taken out of the spec on 2026-12-24, because the project lead decides on it separately after the results of the first delivery (`m-e16bqzavc3wt8wscrb68h4pfmt`, `m-stsuxade439hn417o2kfp0ao05`). It becomes a mission of its own. The numbers below are drafts, not requirements of this mission.

- [Draft contract with the open problems](../contracts/waits.md)
- [Research](sleeps.md) with [detection](sleep-detection.txt) and [savings per vector](sleep-per-vector.csv)

## Draft requirements

| No. | Title | Text | Priority | Status | Delivery | No-op passable? |
|---|---|---|---|---|---|---|
| draft FR 004 | Same checks for the waits | As the project lead, I want each of the nine seeded product faults of the research (`ready-late`, `leave-late`, `ack-late`, `mute-late`, `hold-late`, `busy-late`, `retain-live`, `retain-all`, `idle-count`) caught by the same vectors at the same step with old and new waits. | High | Open | [build] | no |
| draft FR 009 | Sleep by what is running | As someone waiting for CI, I want the length of a wait decided by which processes and work are alive, never by a list of vector names. Anything unknown keeps today's sleep. | High | Open | [build] | no |
| draft FR 010 | Wait for the clean-up pass | As the project lead, I want the harness to wait for the controller's own report that the first clean-up pass has finished, before the next step or stop, whenever today's harness would have reached it by then: through sleeps, ordinary work or a replay. A fixed margin is not allowed. A missing report fails the vector. | High | Open | [build] | no |
| draft FR 011 | Evidence per wait | As the project lead, I want a log for every wait: what was alive, how long the controller had run, how long the harness slept, and why. | High | Open | [build] | no |
| draft FR 014 | New timers are noticed | As a maintainer, I want an ordinary test to fail when a controller package gains an unclassified real timer, or the harness starts a process or background work outside the one counted place. | High | Open | [build] | no |
| draft FR 016 | Old sleeps every night | As the project lead, I want slice 1 to run every night on Linux with the old sleeps, so that a kind of fault nobody thought of can still be caught by accident. | Medium | Open | [build] | no |
| draft FR 017 | Time limit back to normal | As a maintainer, I want the limit per vector in the slice-1 and slice-5 gates back at the runner's default of 6 minutes instead of 15. | Medium | Open | [build] | no |

| No. | Title | Threshold | Category | Priority | Status |
|---|---|---|---|---|---|
| draft NFR 002 | Sleep time | Slice 1 sleeps at most 300 s in total on Linux (1,339 s today, about 222 s in the prototype). | Performance | High | Open |
| draft NFR 003 | Hosted Windows time | No slice-1 Windows shard takes longer than 15 minutes in three hosted runs, setup included, with today's four shards (32.5 minutes was the longest of eight runs on 2026-12-24). This is an estimate; the first hosted measurement may show it to be wrong, and the project lead then decides. | Performance | High | Open |
| draft NFR 004 | Headroom under the limit | On every operating system the slowest vector takes at most half of the 6-minute limit in three hosted runs. | Reliability | High | Open |

Success would mean: the longest Windows slice-1 job at most 15 minutes, and at least 1,300 seconds less vector time per operating system, both deliveries together.

It also needs: the full comparison over slices 1, 4, 4a and 5; the second test hook (first clean-up pass finished) with its isolation check; a register of live work; the nightly run with today's waits.

## User story

**Waiting only where something real is running**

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

