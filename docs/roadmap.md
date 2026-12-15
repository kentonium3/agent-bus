# Roadmap

This document shows what agent-bus has delivered and where it is going next, in three lanes: Done, Next and Later.

![Slices 1-6 and the cutover are done; promises and waits (with stall detection), two RFCs and release compare are next; hosted suites, Codex parity, capability-aware assignment, the resource pool and a control panel are later.](diagrams/roadmap-lanes.svg)

*Each item links to its public issue where one exists. Promises and waits comes first; other order within a lane is not a commitment.*

The lanes are a proposal: the operator confirms them in review, and they may change. Items in Next and Later are planned, not built; for what the code does today, read [architecture](architecture.md) and [deployment](deployment.md).

## Done

| Item | What it delivered | Link |
|---|---|---|
| Slices 1-6 | Join and governance, the work lifecycle, wake, status and operations, and install, update and rollback. Related discussion (`--relates-to`) was refused at 267fc8d9 ([issue 217](../../../issues/217)) and fixed on `main` by [pull request 219](../../../issues/219) after 267fc8d9 | [slice plan](design/slice-plan.md) |
| Cutover | The move from the earlier Python bus to this one | [slice plan](design/slice-plan.md) |

## Next

The operator set promises and waits as the first item on 2026-12-15. The rest of the lane is not ordered, and the lanes as a whole remain a proposal the operator confirms in review.

| Item | What it is | Link |
|---|---|---|
| Promises and waits | Treat waiting as a state of its own rather than as silence, and detect stalls across all of it: stall detection becomes part of this item, so an agent waiting on an external event never stalls silently. It builds on the Desired Outcomes RFC. | [issue 114](../../../issues/114) |
| Desired Outcomes RFC | A request for comments; not public yet. | no public issue yet |
| Decisions RFC | A request for comments; not public yet. | no public issue yet |
| Release compare | Client and server releases aren't compared today; only the schema version and the store format are checked. | [issue 214](../../../issues/214) |

## Later

| Item | What it is | Link |
|---|---|---|
| Hosted suites for colleagues | Credentials for a hosted suite shared with colleagues: owners, project limits and trust domains. | [issue 204](../../../issues/204) |
| Codex parity | Attended launch, install and update for Codex, as Claude Code has today. | [issue 200](../../../issues/200) |
| Capability-aware assignment | Go from the available agents and their declared capabilities to a planned, balanced assignment of work. | [issue 202](../../../issues/202) |
| Resource pool | A shared description of machines, their resources and agent attributes. Today an environment is only a machine and its OS. | no public issue yet |
| Control panel | A control panel for setup, configuration and management, designed once the internals, Desired Outcomes and Decisions above all, have settled. Today operator actions stay in the CLI, and the status page is read-only. | no public issue yet |

Read next: back to the [README](../README.md).

---

Describes main at 267fc8d9.
