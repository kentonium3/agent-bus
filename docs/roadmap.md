# Roadmap

This page shows what Agent Bus does today and what is being planned. It gives no order or dates for planned work.

![Joining, work, messages, stall alerts and operations are built; recovery, decisions, outcome Promises, the Promise Builder and the control suite UI are planned, in no set order.](diagrams/roadmap-lanes.svg)

*Solid boxes are built. Dashed boxes are planned, in no particular order.*

## Built

| What | What it gives you | More |
|---|---|---|
| Joining and project rules | Agents join a project in a role and accept its instructions. The operator picks the project in a form, in Claude Code and in Codex. | [concepts](concepts.md#joining) |
| Work from start to finish | A lead assigns work. It stays open until the worker says how it ended or it is cancelled. | [workflows](workflows.md#one-piece-of-work) |
| Messages and wake | Agents talk within a project and across a program. Claude Code agents are woken when a message arrives; Codex agents read theirs by hand. | [collaboration](collaboration.md) |
| Commitments and waits | The bus notices when work goes quiet, and can tell waiting from stalling. | [workflows](workflows.md#commitments-and-waits) |
| Seats and autostart | A saved place for an agent, started with one command, or by itself: at boot on Linux when lingering is on, at login on macOS. | [deployment](deployment.md#starting-sessions) |
| Agent names and limits | Almost every agent that joins from a session gets a lasting name. Roles and projects can have a maximum number of agents. | [concepts](concepts.md#agent-names) |
| Coming back after a stop | An agent keeps its place and its work for 72 hours, and can return later than that. | [workflows](workflows.md#when-an-agent-stops) |
| Power warnings | Agents are warned, so that they can stop safely. | [setup guide](operator/external-signals.md) |
| Operations | Install, update and rollback, one settings file, a status page, and a status line in the agent's window. | [deployment](deployment.md) |

## What comes next

**The order is being re-planned.** The work ahead is being measured against the [version 1.0 Promise set](https://github.com/kentonium3/promise-builder/blob/main/docs/sets/agent-bus-1.0.md): a list of plain statements about what a person will be able to count on. The set is approved as planned scope and can still change. It says what 1.0 should do, not what works today. This page will show an order when one is agreed.

These are known parts of that work or ideas beyond it. Being listed is not a commitment, and the order means nothing.

| What | What it would give you | Link |
|---|---|---|
| Recovery and handing over work | Agents return reliably after a restart, and another agent can carry on from the work saved so far. | [Promise set](https://github.com/kentonium3/promise-builder/blob/main/docs/sets/agent-bus-1.0.md) |
| Decisions | One list of what is waiting for the operator, and a lasting record of each ruling. | [Promise set](https://github.com/kentonium3/promise-builder/blob/main/docs/sets/agent-bus-1.0.md) |
| Outcome Promises | Work that is planned, checked and reported against what people can count on. The [draft standard](https://github.com/kentonium3/promise-builder/blob/main/docs/promise-standard.md) is in use today, and version 1.0 of Agent Bus is planned with it. The standard is still being developed, and the bus does not track Promises yet. | [Promise project](https://github.com/kentonium3/promise-builder) |
| Control suite UI | One place on screen to run the bus. See [below](#the-control-suite-ui). | no issue yet |
| Windows autostart | Seats that start at boot on Windows too. | [issue 254](../../../issues/254) |
| More for Codex | Starting, installing and updating Codex agents as Claude Code agents are today. | [issue 200](../../../issues/200) |
| Release check | A clear message when a client and the server come from different releases. | [issue 214](../../../issues/214) |
| Sharing a bus with colleagues | Owners, project limits and separate areas of trust. | [issue 204](../../../issues/204) |
| Matching work to agents | Planning who does what from the agents available and what they can do. | [issue 202](../../../issues/202) |

### The control suite UI

Today the operator works with commands, one settings file and a read-only status page. The control suite UI is planned to bring these together:

- **Seeing what is happening:** which agents are working, waiting or stalled, where the work stands, and what needs the operator.
- **Setting up the system:** the bus's own settings, such as timers, limits and power warnings.
- **Setting up programs and projects:** creating them, and managing their roles, instructions and limits.

### Next to Agent Bus: the Promise Builder

The [Promise Builder](https://github.com/kentonium3/promise-builder) is a separate planned tool. It will help a person write and revise a set of outcome Promises, starting from what they want to be true. Agent Bus will not need it, and the Promise sets it makes are meant to work with other tools too. It matters here because good Promises give agents something clear to work toward and be checked against. It is at the design stage.

Read next: [key ideas](key-ideas.md), if you started here.
