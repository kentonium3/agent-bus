# Design folder

This folder holds the design that Agent Bus was built from, and the contracts that the code is still tested against. Some of it is in force and some is history. To learn how the bus works today, start with [the main documents](../../README.md#reading-order), not here.

## Which documents are live

| Document | Status | What it is for |
|---|---|---|
| [state-machines.md](state-machines.md) | **Live** | The exact states and transitions of sessions, seats, messages, deliveries, obligations and joins. |
| [contract-standard.md](contract-standard.md) | **Live** | The rules every command, route and refusal code follows. |
| `slice-1-contracts/catalogue.json` | **Live** | Every refusal and result code. |
| [slice-1-contracts](slice-1-contracts/README.md) | **Live** | The base package: joining, messages, work, wake, governance, commitments, waits and signals. It also holds what slices 2 and 3 added, which is why they have no folder. |
| [slice-4-contracts](slice-4-contracts/README.md) | **Live** | Seats, starting agents, and handover of messages to a provider. |
| [slice-4a-contracts](slice-4a-contracts/README.md) | **Live** | Wake settings and the bus tools. |
| [slice-5-contracts](slice-5-contracts/README.md) | **Live** | Status, logs, snapshots, restore and retention. |
| [slice-6-contracts](slice-6-contracts/README.md) | **Live** | Install, update, rollback and the controller service. |
| [admin-settings.md](admin-settings.md) | **Built** | The design of the bus settings file. To use the file, read [the guide](../operator/admin-settings.md). |
| [data-model.md](data-model.md) | **Partly history** | The store engine and transactions are right. The list of records is not. |
| [target-design.md](target-design.md) | **History** | The original design and its reasons. |
| [slice-plan.md](slice-plan.md) | **History** | The order in which the first version was built. |
| [research-brief.md](research-brief.md) | **History** | The research behind the design. |
| [fresh-start.md](fresh-start.md) | **History** | How one installation moved here from an earlier system. |

A *slice* is one stage in which the first version was built. Each contract package holds schemas, test cases (*vectors*) and an index, and CI runs the code against them. Inside each package, `surfaces.md` describes every command and route, and `freeze.md`, where there is one, lists the decisions that fixed them. Those decisions have D-numbers, such as D97.

Some documents cite a "charter", as in "9.4" or "charter section 9". That is the project's own charter, which is not public. Each citation stands beside the rule it supports, so you can read on without it.

## Where the code differs from the target design

[target-design.md](target-design.md) is history. These are the main places where the code went another way.

| Subject | The target design says | The code does |
|---|---|---|
| Versions | A client and a server of different releases refuse each other. | Releases are not compared. Only the schema version and the store format are checked ([issue 214](../../../../issues/214)). |
| The manager's records | The manager never changes another component's records. | The same, but the manager also owns commitments, operator steps, lead absence, waits and signals. It applies other owners' deadline rules through their own code. |
| Codex and hosted seats | Both are unimplemented and return `unsupported`. | Codex agents join from a session, through `agent-bus attach --provider codex`. A seat cannot start Codex. Hosted seats exist on Linux and macOS and are switched on for each suite. |
| Operating systems | The first slice runs on Linux. | There are service adapters for Linux, macOS and Windows. |
| Commands | Lists `review run`, `endpoint move`, `cutover`, `evidence`, `identity configure`, `pilot` and `project status`, among others. | None of these exist. `start` and `capacity request` do. |
| Status pages | Several pages in a browser. | One read-only page, which needs the operator credential, and two health checks without one. |
| Message kinds | `response` is accepted as `reply`. | `response` is refused, with a pointer to `message reply`. |
| A lapsed lease | The session is gone. | The session is *away* for 72 hours first, and keeps its place and its work. It can also come back after that ([a session's life](../concepts.md#a-sessions-life)). |
| An out-of-date acknowledgement | It excludes a worker from new work. | In a project it is only a reminder. It still blocks sending and reading history in a program. |
| Timers and limits | Part of each project's policy. | In one [bus settings file](../operator/admin-settings.md), which the bus administrator edits. |
| Moving data from the earlier system | Import tools, and a way back. | Never built. The new bus started empty. |
| Store format | Version 1. | Format 9. |

The code also has things that the target design does not: the join form, agent names, commitments and waits, power warnings, attended seats, `seat add`, autostart, and the status line.
