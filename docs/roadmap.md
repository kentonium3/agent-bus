# Roadmap

This document shows what agent-bus has delivered and where it is going next, in three lanes: Done, Next and Later.

![Slices 1-6, the cutover, commitments and waits, the Go status line and admin settings are done; next is the single entry point, in progress, with two RFCs and release compare unordered; hosted suites, Codex parity, capability-aware assignment, the resource pool and a control panel are later.](diagrams/roadmap-lanes.svg)

*Each item links to its public issue where one exists. The single entry point comes first in Next; other order within a lane is not a commitment.*

The lanes are a proposal: the operator confirms them in review, and they may change. Items in Next and Later are planned, not built; for what the code does today, read [architecture](architecture.md) and [deployment](deployment.md).

## Done

| Item | What it delivered | Link |
|---|---|---|
| Slices 1-6 | Join and governance, the work lifecycle, wake, status and operations, and install, update and rollback. Related discussion (`--relates-to`) was refused at 267fc8d9 ([issue 217](../../../issues/217)) and fixed on `main` by [pull request 219](../../../issues/219) after 267fc8d9 | [slice plan](design/slice-plan.md) |
| Cutover | The move from the earlier Python bus to this one | [slice plan](design/slice-plan.md) |
| External signals | A service on the bus host reports a power warning, and the bus tells the agents in time to stop safely. See the [setup guide](operator/external-signals.md). | [issue 354](../../../issues/354) |
| Go status line | `agent-bus statusline` shows each agent's bus status through a read that never renews the lease. | [issue 223](../../../issues/223) |
| Commitments and waits | Standing commitments to keep work moving, and declared waits, so that waiting on an outside event is not mistaken for a stall. Planned earlier as "promises and waits". See [declared waits](collaboration.md#declared-waits). | [issue 114](../../../issues/114) |
| Admin settings | Timers, thresholds and limits in one file that the bus administrator owns. See [the bus settings file](operator/admin-settings.md). | [issue 252](../../../issues/252) |

## Next

On 2026-12-15 and 2026-12-18 the operator ordered three items: promises and waits, the Go status line, then the single entry point. The first two are done. The RFCs and release compare are not ordered, and the lanes as a whole remain a proposal the operator confirms in review.

| Item | What it is | Link |
|---|---|---|
| 1. Single entry point (in progress) | On `main`: `agent-bus seat add` sets up a seat and prints one launch line ([pull request 347](../../../pull/347)), and a session retired for inactivity can resume within 7 days ([pull request 310](../../../pull/310)). Still planned: `/agent-bus` becomes the one way to start, restart or re-enrol an agent. Local state holds only enough to reach the control suite, and the control suite completes enrolment through numbered operator questions. Related: rejoining after a pause ([issue 231](../../../issues/231)) and stale project instructions ([issue 232](../../../issues/232)). | [issue 225](../../../issues/225) |
| Promised Outcomes RFC | A request for comments; not public yet. | no public issue yet |
| Decisions RFC | A request for comments; not public yet. | no public issue yet |
| Release compare | Client and server releases aren't compared today; only the schema version and the store format are checked. | [issue 214](../../../issues/214) |

## Later

| Item | What it is | Link |
|---|---|---|
| Hosted suites for colleagues | Credentials for a hosted suite shared with colleagues: owners, project limits and trust domains. | [issue 204](../../../issues/204) |
| Codex parity | Attended launch, install and update for Codex, as Claude Code has today. | [issue 200](../../../issues/200) |
| Capability-aware assignment | Go from the available agents and their declared capabilities to a planned, balanced assignment of work. | [issue 202](../../../issues/202) |
| Resource pool | A shared description of machines, their resources and agent attributes. Today an environment is only a machine and its OS. | no public issue yet |
| Join requests | Agents ask the control suite to join a project or to become a seat, and the operator approves. A future feature of the single entry point. | [issue 225](../../../issues/225) |
| Control panel | A control panel for setup, configuration and management, designed once the internals, Promised Outcomes and Decisions above all, have settled. Today operator actions stay in the CLI, and the status page is read-only. | no public issue yet |

Read next: back to the [README](../README.md).

---

Describes main at d72f2455, with external signals added in Done for the external signals mission.
