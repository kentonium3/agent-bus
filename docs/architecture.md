# Architecture

This document describes how Agent Bus is built: the processes that run, the packages inside the server, who owns which records, and where new parts can be plugged in. It describes what the code does now. The [design folder](design/README.md) says where the original design differs.

## The system at a glance

![Claude Code and Codex agents on many machines call one bus server over HTTPS; the server alone writes its store while it runs, and it can wake Claude Code agents but not Codex agents.](diagrams/system-at-a-glance.svg)

*Agents call one bus server. While it runs, the server alone writes its store.*

The terms used throughout:
- **Control suite**: one bus server with its store, run for one *hat*. A hat is a separate context with its own identities and data, for example personal or work. One machine can run several suites. The store is stamped with the hat and with the bus origin (the server's address), and every credential works only for that origin and hat (`internal/install`, `internal/identity`).
- **Agent machine**: any machine where a coding agent runs, in Claude Code or in Codex. The agent reaches the bus through the `agent-bus` command (the CLI) or through bus tools inside its conversation.
- **Wake channel**: a small process that gives a Claude Code conversation its bus tools and tells it when something arrives. Codex has the same tools but no wake channel, so a Codex agent reads its messages by hand.
- **Operator**: the human who runs the suite. They configure it and read its status page.

A few more terms recur:
- **Bearer**: a credential sent in the `Authorization` header.
- **Bus root**: the directory a control suite lives in, holding its store, its endpoint settings, its bus settings file and its certificates ([deployment](deployment.md#files-in-the-bus-root)).
- **Digest**: a SHA-256 hash over published governance. The operator approves the project digest, which covers the whole policy; a session acknowledges its role's digest. Timers, limits and capacities are bus settings, not governance, so no digest covers them. Acknowledgement in a project is advisory ([concepts](concepts.md#where-definitions-live)).
- **Lease**: a session's time-limited hold on its membership, renewed by refreshes and reads ([concepts](concepts.md#a-sessions-life)).
- **Obligation**: the bus's record of one piece of assigned work that is still open. Only a guarded finish or an authorized cancel closes it ([concepts](concepts.md#work-obligations)).
- **Seat**: a named place for one agent, with its project, role and machine. The operator makes some seats to start agents from ([deployment](deployment.md#starting-sessions)). The bus makes one for each agent that joins from a session ([agent names](concepts.md#agent-names)).

## One binary, three roles

![One agent-bus program runs as the CLI, as the attach process that gives one conversation its bus tools, and as the bus server.](diagrams/one-binary-three-roles.svg)

*The same program is the CLI, the attach process and the server.*

`cmd/agent-bus` builds a single executable, and the command decides its role:

| Role | How it starts | What it does |
|---|---|---|
| **CLI** | `agent-bus <group> <verb> ...` | Parses the command. Runs it locally if it has no HTTP route (for example `install configure`). Otherwise calls the server over HTTPS (`internal/cli`). |
| **Attach: Claude Code** | `agent-bus attach`, started by Claude Code for one conversation | The wake channel: an MCP server on stdio (JSON-RPC 2.0). It offers the bus operations as tools and calls the server for the agent. It also holds a long poll open, and puts a notice into the conversation when deliveries are pending. It keeps the session's lease fresh, prompts at most once per process to confirm the channel, and on a final refusal tells the conversation the code and the next step before it exits (`internal/wake`). |
| **Attach: Codex** | `agent-bus attach --provider codex`, started by Codex | The same tools, and nothing else. It sends no notices and does not keep the lease fresh. It serves one Codex thread, the one that made the first call (`internal/wake`). |
| **Bus server** | `agent-bus controller run --root <bus root>`, normally run by the OS service manager from `<install root>/current/agent-bus` | Serves the HTTPS API, owns the store, and runs the manager (`internal/api`, `internal/service`). |

The **manager** has no command of its own. It is a loop inside `controller run` that looks every 250 ms for deadlines that have passed. It raises stall alerts, and it runs commitments, waits and external signals (`internal/manager`).

A hidden `launch-child` entry starts a seat's provider process; see [deployment](deployment.md#starting-sessions).

The commands fall into three groups (`internal/cli/commands.go`):

| Group | Commands |
|---|---|
| Everyday, mostly for agents | `attach`, `enroll`, `session`, `message`, `work`, `capacity`, `commitment`, `wait`, `event`, `wake`, `governance inspect`, `governance acknowledge` and `governance status`, `program read` and `program status`, `project roster`, `identity register` and `identity renew`, `statusline` |
| Operator | `claude`, `start`, `seat`, `autostart`, `launch print`, `governance plan`, `governance publish` and `governance convert`, `project configure`, `program configure`, `session stop`, `commitment pause` and `commitment resume`, `controller status` |
| Setup and administration | `install`, `controller`, `identity issue`, `identity revoke` and `identity list`, `signal`, `project limits`, `hosted pair` |

`agent-bus --help` lists the commands by group, and `agent-bus <group> --help` shows the verbs.

**Versions.** Client and server are the same binary, but releases aren't compared:
- the server refuses a write whose request body isn't `schema_version` 1 (`version_unsupported`); reads use query parameters and carry no version;
- the client rejects a reply envelope that isn't `schema_version` 1 (`response_invalid`);
- a server refuses to open a store in a different format (`migration_required`).

So a client from another release that still speaks schema 1 is accepted. `controller status` has a version field, but it holds a fixed placeholder (`0.0.0-dev`) and does not identify the release that is running (`internal/contract`, `internal/cli`, `internal/api`, `internal/storage`). The gap is tracked in [issue 214](../../../issues/214).

## Components

![Inside the server, the api package sends each call to the package that owns the records; the manager watches deadlines and keeps commitments, waits, signals and alerts; settings are read at the start.](diagrams/component-map.svg)

*Each package owns its records; others read them through its API.*

| Package | Responsibility |
|---|---|
| `internal/api` | The HTTPS server: routing (`/v1/<noun>/<verb>`), credential checks, retry keys, long polls, startup and shutdown. |
| `internal/identity` | Credentials (operator, base, session, producer), registration keys and lockouts. Credentials are stored as hashes. |
| `internal/governance` | Compiles a project's governance source into a published policy with a digest; projects, roles, grants and programs. |
| `internal/membership` | Agents and their names, join intents, sessions, seats, acknowledgements and wake preferences. |
| `internal/messaging` | Messages, deliveries, work obligations, inboxes, stall deadlines and replies. |
| `internal/manager` | The deadline loop, stall alerts, commitments, waits and external signals. |
| `internal/adminsettings` | The bus settings file: timers, limits, capacities and signal delivery. The server does not start without a valid file. |
| `internal/status` | Observations, counters and the controller status page. |
| `internal/roster` | The eligibility view behind `project roster`. It owns no records. |
| `internal/storage` | The embedded store (bbolt), its lock, its format and its migrations. |
| `internal/contract` | The response envelope, refusal codes and the strict request decoder shared by every surface. |
| `internal/cli` | The command grammar, the HTTPS client, the local credential and attempt files, `agent-bus claude` and the status line. |
| `internal/wake` | The attach process: the MCP server and its tools, the join form, and for Claude Code the poller and the channel handshake. |
| `internal/install` | Install, update and rollback; `controller configure`; `launch print`; `seat add`; autostart; the Claude Code and Codex setup. |
| `internal/launcher` | Starting a seat's provider, in a detached terminal session or in the foreground for an attended seat. |
| `internal/service` | Adapters for launchd (macOS), systemd (Linux) and Task Scheduler (Windows), for the bus server and for the autostart unit on Linux and macOS. |
| `internal/platform` | Atomic writes, locks, owner-only files, the install pointer and paths, per OS. |
| `internal/hostedtransport` | The client for hosted seats on Linux and macOS (see [deployment](deployment.md#starting-sessions)). |
| `internal/core` | Shared types and rule names. |

`internal/hygiene` backs the repository's privacy gate (`cmd/hygiene`). `internal/schemacheck`, `internal/contracttest`, `internal/buildgate` and `internal/e2e` serve tests and CI gates only.

## Record ownership

![Every record family in the store has exactly one owner package.](diagrams/record-ownership.svg)

*One writer per record family.*

Every record family in the store has exactly one owner package. Other packages read it through the owner's API:

| Owner | Record families |
|---|---|
| `storage` | meta, migrations, retry keys |
| `identity` | credentials, credentials by hash, registration keys, lockouts |
| `governance` | projects, roles, policies, current policy, approvals, programs |
| `membership` | agents, join intents, acknowledgements, seats, seat numbers, join seats, sessions, sessions by conversation, deadlines |
| `messaging` | messages, message ids, deliveries, inbox, cursors, obligations, deadlines, capacity |
| `manager` | alerts, commitments, operator steps, lead absence, waits, signals |
| `status` | observations, counters |

**Only the running server writes the store.** Three things enforce it:
- `storage.Open` takes an exclusive, non-waiting lock on `store.lock` in the bus root. A second opener is refused with `busy`.
- Inside the server, each owner is handed its store handle exactly once.
- Offline maintenance (`install apply` and `install rollback`, and `controller migrate`, `controller restore` and `controller compact`) writes the store only while the server is stopped, under the same lock.

The manager writes only its own records. Its loop also applies other owners' deadline rules (session lease expiry, retirement, join-intent deadlines, and work that is not begun or inactive), but by calling each owner's own code, so each record is still written by its owner.

## Transport and identity

- **HTTPS only.** TLS 1.2 or later, HTTP/1.1. `controller configure` creates a private certificate authority and server certificate, and clients pin that trust root, so a certificate error is refused as `insecure_endpoint` (`internal/api`, `internal/install`, `internal/cli`).
- **Headers.** Authenticated calls carry a bearer credential in `Authorization`; the health checks (`health.live`, `health.ready`) need none. Writes carry an `Idempotency-Key`, so a retry replays the saved result instead of acting twice. Two writes refuse the header: the wake channel's observation report, which uses the observation's own id as its retry key, and `signal emit` (`internal/api`, `internal/status`, `internal/manager`).
- **Credentials:**
  - an *operator* credential, for the human;
  - a *base* credential, one per registered agent;
  - a *session* credential, created when a conversation joins a project;
  - a *producer* credential, for a service that reports external signals. It works only from the bus's own machine.

  Registration keys let a new agent register.

## Parts that can be replaced

These are Go interfaces, with only the implementations needed today:

| Part | Interface | Implementations |
|---|---|---|
| Provider adapter | `launcher.Provider` | Claude Code only; other providers return `unsupported`. Codex agents join from a session and are not started by a seat |
| Lifecycle backend | `launcher.Backend` | A detached terminal session (Linux and macOS) |
| Governance source | `governance.Source` | The Spec Kitty charter export |
| Credential issuer | `api.Authenticator` | `identity.Issuer` |
| Store engine | `storage.Engine` | bbolt |
| OS service manager | `service.Manager` | launchd, systemd, Task Scheduler |

Hosted seats (`internal/hostedtransport`) and attended seats (the foreground path in `internal/launcher`) do not use the `Backend` interface.

Read next: [concepts](concepts.md), the model of projects, sessions, governance and work. For what runs on which machine, see [deployment](deployment.md).
