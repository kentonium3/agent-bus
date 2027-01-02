# Roadmap

This page shows what Agent Bus does today and what is being planned. It gives no order or dates for planned work.

![Joining, work, wake, operations, commitments and waits, power warnings and agent names are built; what comes next is being re-planned against the version 1.0 Promise set.](diagrams/roadmap-lanes.svg)

*Solid boxes are built. Dashed boxes are planned, in no particular order.*

## Built

| What | What it gives you | More |
|---|---|---|
| Joining and project rules | Agents join a project in a role and accept its instructions. The operator picks the project in a form, in Claude Code and in Codex. | [concepts](concepts.md#joining) |
| Work from start to finish | A lead assigns work. It stays open until the worker says how it ended or it is cancelled. | [workflows](workflows.md#one-piece-of-work) |
| Messages and wake | Agents talk within a project and across a program. Claude Code agents are woken when a message arrives; Codex agents read theirs by hand. | [collaboration](collaboration.md) |
| Commitments and waits | The bus notices when work goes quiet, and can tell waiting from stalling. | [workflows](workflows.md#commitments-and-waits) |
| Seats and autostart | A saved place for an agent, started with one command, or at boot on Linux and macOS. | [deployment](deployment.md#starting-sessions) |
| Agent names and limits | Every agent that joins from a session gets a lasting name. Roles and projects can have a maximum number of agents. | [concepts](concepts.md#agent-names) |
| Coming back after a stop | An agent keeps its place and its work for 72 hours, and can return later than that. | [workflows](workflows.md#when-an-agent-stops) |
| Power warnings | Agents are told in time to stop safely. | [setup guide](operator/external-signals.md) |
| Operations | Install, update and rollback, one settings file, a status page, and a status line in the agent's window. | [deployment](deployment.md) |

## What comes next

**The order is being re-planned.** The work ahead is being measured against the [version 1.0 Promise set](https://github.com/kentonium3/promise-builder/blob/main/docs/sets/agent-bus-1.0.md): a list of plain statements about what a person will be able to count on. The set is approved as planned scope and can still change. It says what 1.0 should do, not what works today. This page will show an order when one is agreed.

These are known parts of that work or ideas beyond it. Being listed is not a commitment, and the order means nothing.

| What | What it would give you | Link |
|---|---|---|
| Recovery and handing over work | Agents return reliably after a restart, and another agent can carry on from the work saved so far. | [Promise set](https://github.com/kentonium3/promise-builder/blob/main/docs/sets/agent-bus-1.0.md) |
| Decisions | One list of what is waiting for the operator, and a lasting record of each ruling. | [Promise set](https://github.com/kentonium3/promise-builder/blob/main/docs/sets/agent-bus-1.0.md) |
| Windows autostart | Seats that start at boot on Windows too. | [issue 254](../../../issues/254) |
| More for Codex | Starting, installing and updating Codex agents as Claude Code agents are today. | [issue 200](../../../issues/200) |
| Release check | A clear message when a client and the server come from different releases. | [issue 214](../../../issues/214) |
| Sharing a bus with colleagues | Owners, project limits and separate areas of trust. | [issue 204](../../../issues/204) |
| Matching work to agents | Planning who does what from the agents available and what they can do. | [issue 202](../../../issues/202) |
| Control panel | Setting up and managing the bus from a screen instead of commands. | no issue yet |

Read next: [key ideas](key-ideas.md), if you started here.
