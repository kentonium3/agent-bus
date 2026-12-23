# Architecture

This document describes how agent-bus is built: the processes that run, the packages inside the server, who owns which records, and where the seams are. It describes the code on `main`, not the design intent. Where [the target design](design/target-design.md) says otherwise, the [last section](#where-this-differs-from-the-target-design) lists the differences.

## The system at a glance

![Agents call one bus server over HTTPS and are woken by long poll; the running server alone writes its store.](diagrams/system-at-a-glance.svg)

*Agents call one bus server over HTTPS; while it runs, the server alone writes its store.*

The terms used throughout:
- **Control suite**: one bus server with its store, run for one *hat*, meaning one isolated context with its own identities and data. Its store is stamped with the hat and the bus origin (the server's address), and every credential is scoped to that origin and hat (`internal/install`, `internal/identity`).
- **Agent machine**: any machine where a provider's coding agent (for example Claude Code) runs a conversation. The conversation uses the `agent-bus` CLI to call the bus server.
- **Wake channel**: a small process that tells the conversation when something arrives.
- **Operator**: the human who runs the suite. They configure it and read its status page.

A few more terms recur:
- **Bearer**: a credential sent in the `Authorization` header.
- **Bus root**: the directory a control suite lives in, holding its store, its endpoint settings, its bus settings file and its certificates ([deployment](deployment.md#files-in-the-bus-root)).
- **Digest**: a SHA-256 hash over published governance. The operator approves the project digest, which covers the whole policy; a session acknowledges its role's digest. Timers, limits and capacities are bus settings, not governance, so no digest covers them. Acknowledgement in a project is advisory ([concepts](concepts.md#where-definitions-live)).
- **Lease**: a session's time-limited hold on its membership, renewed by refreshes and reads ([concepts](concepts.md#a-sessions-life)).
- **Obligation**: the open commitment a work request creates, closed only by a guarded finish or an authorized cancel ([concepts](concepts.md#work-obligations)).
- **Seat**: an operator-defined slot that starts a session for a project and role on a given machine ([deployment](deployment.md#starting-sessions)).

## One binary, three roles

![One agent-bus binary runs as the CLI, the wake channel and the bus server.](diagrams/one-binary-three-roles.svg)

*The same binary is the CLI, the wake channel and the server.*

`cmd/agent-bus` builds a single executable, and the command decides its role:

| Role | How it starts | What it does |
|---|---|---|
| **CLI** | `agent-bus <group> <verb> ...` | Parses the command. Runs it locally if it has no HTTP route (for example `install configure`). Otherwise calls the server over HTTPS (`internal/cli`). |
| **Wake channel** | `agent-bus attach`, started by the provider for one conversation | An MCP server on stdio (JSON-RPC 2.0). It long-polls the bus for that session and pushes a channel notification into the conversation when deliveries are pending, with a reminder when an acknowledgement is stale. It keeps the session's lease and timers fresh, prompts at most once per process to confirm the channel, and on a terminal refusal sends the code and next step as a final notification before it exits. It also exposes the bus operations as MCP tools (`internal/wake`). |
| **Bus server** | `agent-bus controller run --root <bus root>`, normally run by the OS service manager from `<install root>/current/agent-bus` | Serves the HTTPS API, owns the store, and runs the manager (`internal/api`, `internal/service`). |

The **manager** has no command of its own. It is a sweeper loop inside `controller run`, ticking every 250 ms, that raises stall alerts and drives deadlines (`internal/manager`).

A hidden `launch-child` entry starts a seat's provider process; see [deployment](deployment.md#starting-sessions).

The command groups are `attach`, `launch`, `hosted`, `controller`, `install`, `identity`, `governance`, `project`, `program`, `session`, `enroll`, `message`, `work`, `wake` and `seat` (`internal/cli/commands.go`). Run `agent-bus <group> --help` for the verbs.

**Versions.** Client and server are the same binary, but releases aren't compared:
- the server refuses a write whose request body isn't `schema_version` 1 (`version_unsupported`); reads use query parameters and carry no version;
- the client rejects a reply envelope that isn't `schema_version` 1 (`response_invalid`);
- a server refuses to open a store in a different format (`migration_required`).

So a client from another release that still speaks schema 1 is accepted. `controller status` reports the server's version without comparing it to the caller's (`internal/contract`, `internal/cli`, `internal/storage`). The gap is tracked in [issue 214](../../../issues/214).

## Components

![Inside the server, the api package routes each call to the package that owns the records.](diagrams/component-map.svg)

*Each package owns its records; others read them through its API.*

| Package | Responsibility |
|---|---|
| `internal/api` | The HTTPS server: routing (`/v1/<noun>/<verb>`), credential checks, retry keys, long polls, startup and shutdown. |
| `internal/identity` | Credentials (operator, base, session), registration keys and lockouts. Credentials are stored as hashes. |
| `internal/governance` | Compiles a project's governance source into a published policy with a digest; projects, roles, grants and programs. |
| `internal/membership` | Agents, join intents, sessions, seats, acknowledgements and wake preferences. |
| `internal/messaging` | Messages, deliveries, work obligations, inboxes, stall deadlines and replies. |
| `internal/manager` | The deadline sweeper and stall alerts. |
| `internal/status` | Observations, counters and the controller status page. |
| `internal/roster` | The eligibility view behind `project roster`. It owns no records. |
| `internal/storage` | The embedded store (bbolt), its lock, its format and its migrations. |
| `internal/contract` | The response envelope, refusal codes and the strict request decoder shared by every surface. |
| `internal/cli` | The command grammar, the HTTPS client, and the local credential and attempt files. |
| `internal/wake` | The wake channel: the MCP server, the poller and the channel handshake. |
| `internal/install` | Install, update and rollback; `controller configure`; `launch print`. |
| `internal/launcher` | Starting a seat's provider in a detached terminal session. |
| `internal/service` | Adapters for launchd (macOS), systemd (Linux) and Task Scheduler (Windows). |
| `internal/platform` | Atomic writes, locks, owner-only files, the install pointer and paths, per OS. |
| `internal/hostedtransport` | The client for hosted seats on Linux and macOS (see [deployment](deployment.md#starting-sessions)). |
| `internal/core` | Shared types and rule names. |

`internal/hygiene` backs the repository's privacy gate (`cmd/hygiene`). `internal/schemacheck`, `internal/contracttest`, `internal/buildgate` and `internal/e2e` serve tests and CI gates only.

## Record ownership

![Every record family in the store has exactly one owner package.](diagrams/record-ownership.svg)

*One writer per record family.*

Every record family in the store has exactly one owner package (charter principle P3). Other packages read it through the owner's API:

| Owner | Record families |
|---|---|
| `storage` | meta, migrations, retry keys |
| `identity` | credentials, credentials by hash, registration keys, lockouts |
| `governance` | projects, roles, policies, current policy, approvals, programs |
| `membership` | agents, join intents, acknowledgements, seats, sessions, sessions by conversation, deadlines |
| `messaging` | messages, message ids, deliveries, inbox, cursors, obligations, deadlines, capacity |
| `manager` | alerts |
| `status` | observations, counters |

**Only the running server writes the store.** Three things enforce it:
- `storage.Open` takes an exclusive, non-waiting lock on `store.lock` in the bus root. A second opener is refused with `busy`.
- Inside the server, each owner is handed its store handle exactly once.
- Offline maintenance (`install apply` and `install rollback`, and `controller migrate`, `controller restore` and `controller compact`) writes the store only while the server is stopped, under the same lock.

The manager writes only its alert records. Its sweeper drives other owners' deadline rules (session lease expiry, retirement, join-intent deadlines, not-begun and inactive work) by calling each owner's own rule code, so each record is still written by its owner.

## Transport and identity

- **HTTPS only.** TLS 1.2 or later, HTTP/1.1. `controller configure` creates a private certificate authority and server certificate, and clients pin that trust root, so a certificate error is refused as `insecure_endpoint` (`internal/api`, `internal/install`, `internal/cli`).
- **Headers.** Authenticated calls carry a bearer credential in `Authorization`; the health checks (`health.live`, `health.ready`) need none. Writes carry an `Idempotency-Key`, so a retry replays the saved result instead of acting twice. The one exception is the wake channel's observation report, which refuses the header and takes its retry key from the observation's own id (`internal/api`, `internal/status`).
- **Credentials:**
  - an *operator* credential, for the human;
  - a *base* credential, one per registered agent;
  - a *session* credential, minted when a conversation joins a project.

  Registration keys let a new agent register.

## Seams

The code keeps these as Go interfaces, with only the implementations it needs today:

| Seam | Interface | Implementations |
|---|---|---|
| Provider adapter | `launcher.Provider` | Claude Code only; other providers return `unsupported` |
| Lifecycle backend | `launcher.Backend` | A detached terminal session (Linux and macOS) |
| Governance source | `governance.Source` | The Spec Kitty charter export |
| Credential issuer | `api.Authenticator` | `identity.Issuer` |
| Store engine | `storage.Engine` | bbolt |
| OS service manager | `service.Manager` | launchd, systemd, Task Scheduler |

Hosted seats use their own path (`internal/hostedtransport`), not the `Backend` interface.

## Where this differs from the target design

[`docs/design/target-design.md`](design/target-design.md) is the design the code was built from. Its summary marks it as superseded by fix-forward work. These are the places where it and the code at the pinned commit differ:

| # | The target design says | The code does | Design reference |
|---|---|---|---|
| T1 | A version mismatch between client and server is refused, because they ship together | Releases aren't compared; only the schema version and the store format are checked ([issue 214](../../../issues/214)) | [Level 2: containers](design/target-design.md#level-2-containers) |
| T2 | The manager never changes another component's records | The manager writes only alerts, but its sweeper drives other owners' deadline rules through their own code | [Component: manager](design/target-design.md#component-manager) |
| T3 | Codex and hosted seats are unimplemented and return `unsupported` | Hosted seats exist on Linux and macOS, switched per suite; hosted Codex launch stays closed in shipped builds | [Seams](design/target-design.md#seams) |
| T4 | The first slice runs on Linux under its user service manager | launchd, systemd and Task Scheduler adapters exist | [Seams](design/target-design.md#seams) |
| T5 | Commands including `agent-bus start`, `review run`, `endpoint move`, `capacity request`, `cutover`, `evidence` and `identity configure` | None of these is in the command table; seats are launched with `seat start` | [Command catalogue](design/target-design.md#command-catalogue) |
| T6 | Status pages that a browser renders | One HTML page at `/`, which needs the operator credential, plus unauthenticated health checks | [Component: status](design/target-design.md#component-status) |
| T7 | `response` is accepted as a synonym for `reply` | `response` is refused with a pointer to `message reply`. (Program `progress` becoming `note` matches the design.) | [Unified message kinds (M5)](design/target-design.md#unified-message-kinds-m5) |
| T8 | (The document as a whole) | The design marks itself superseded; read it for intent and contracts, and this document for what runs | [Summary](design/target-design.md#summary) |

Read next: [concepts](concepts.md), the model of projects, sessions, governance and work. For what runs on which machine, see [deployment](deployment.md).

---

Describes main at 267fc8d9, with the digest and wake channel entries updated for the seat-lifecycle defects mission ([issue 225](../../../issues/225)).
