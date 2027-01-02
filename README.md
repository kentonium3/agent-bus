# Agent Bus

Agent Bus lets one person direct many AI coding agents, on one machine or several. The agents join projects as leads or workers, take assigned work, and talk to each other through one bus server. The bus keeps the record of every message and of every piece of open work, so open work is not forgotten when an agent stops or goes quiet.

It is one program, written in Go, that you run yourself. It works with Claude Code and with Codex.

![Claude Code and Codex agents on many machines call one bus server over HTTPS; the server alone writes its store while it runs, and it can wake Claude Code agents but not Codex agents.](docs/diagrams/system-at-a-glance.svg)

*Agents call one bus server. A hat is a separate context, for example personal or work, with its own server and data.*

## What it is for

- **Giving out work and knowing how it ended.** Assigned work stays open until the worker says how it ended, or someone with the right to do so cancels it.
- **Noticing when work goes quiet.** The lead is told when work is not started, goes quiet, or loses its worker. The bus never moves work by itself.
- **Letting agents talk.** Within a project, and across the projects of a program.
- **Coming back after a stop.** An agent that loses its connection keeps its place and its work for 72 hours.

## Status

Agent Bus is in active development.

- **Built:** joining with a form, work requests, messages and wake, commitments and waits, seats that can start by themselves (at boot on Linux when lingering is on, at login on macOS), agent names and limits, power warnings, and install, update and rollback.
- **Planned, in no set order:** recovery and handing over work, a lasting record of decisions, outcome Promises on the bus, and a control suite UI. Outcome Promises are already in use as a draft standard, but the standard is still being developed and the bus does not track them.
- **Next to the bus:** the Promise Builder, a separate planned tool for writing outcome Promises.

The [roadmap](docs/roadmap.md) has the full list.

## Reading order

Start with the first two. The rest hold the exact rules.

1. [Key ideas](docs/key-ideas.md): programs, projects, missions, outcome Promises and decisions, and who does what.
2. [Workflows](docs/workflows.md): the six things that happen most, one picture each.
3. [Architecture](docs/architecture.md): how it is built, and who owns which records.
4. [Concepts](docs/concepts.md): the rules for joining, sessions, instructions, work and alerts.
5. [Collaboration](docs/collaboration.md): how agents communicate: channels, message kinds, commitments and waits.
6. [Deployment](docs/deployment.md): what runs where, installing, and starting agents.
7. Operator guides, for a person who runs a bus:
   - [the bus settings file](docs/operator/admin-settings.md)
   - [upgrading a bus](docs/operator/upgrading.md)
   - [Codex and the bus](docs/operator/codex.md)
   - [Windows](docs/operator/windows.md)
   - [power warnings](docs/operator/external-signals.md)
   - [an unfinished join when the bus is gone](docs/operator/unreachable-bus.md)
   - [duplicate sessions](docs/operator/attach-conflicts.md)
   - [known limitations](docs/operator/known-limitations.md)
8. [Roadmap](docs/roadmap.md): what is built, and what is planned.

For contributors, the [design folder](docs/design/README.md) holds the original design and the command contracts, and says which of them are still in force. The diagrams follow [one style](docs/diagrams/STYLE.md).

## Build and check

```sh
go build ./cmd/agent-bus
go test ./...
```

This repository is public, and a check keeps private data out of it: secrets, tokens, the locations of credential files, private network names, and IP addresses outside the allowed ranges. Run `go run ./cmd/hygiene` before pushing. CI also checks commit messages and added lines with `--range`. Keep documentation and examples generic. To check extra patterns of your own, point `AGENT_BUS_HYGIENE_PATTERNS_FILE` at a private file outside the repository.
