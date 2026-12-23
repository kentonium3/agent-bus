# Deployment

This document describes what runs where: the controller host that runs one bus server per hat, how a release is installed, updated and rolled back, what each agent machine holds, and how sessions are started. It describes the code on `main`; the terms *control suite*, *hat*, *bus root* and *wake channel* are defined in [architecture](architecture.md#the-system-at-a-glance).

## The controller host

The **controller host** is the machine that runs a control suite: one bus server with its store, the manager inside it, and the status page it serves.

- **One control suite per hat.** `agent-bus controller configure --root <bus root> --hat <hat> --origin <url> --listen <host:port>` creates a suite. Its store is stamped with the hat and the bus origin, and every credential it issues is scoped to that origin and hat (`internal/install`, `internal/identity`). Run a separate suite, with its own bus root, for each hat.
- **The server.** The server is `agent-bus controller run --root <bus root>` (`internal/api`). The manager has no process of its own; it is a sweeper inside `controller run` (`internal/manager`).
- **An OS service.** The OS service manager runs that same command, from `<install root>/current/agent-bus`. The adapters are launchd on macOS, systemd on Linux and Task Scheduler on Windows (`internal/service`). `agent-bus controller start` and `agent-bus controller stop` start and stop the unit (`internal/install`).

### Files in the bus root

The **bus root** is the directory a suite lives in. `controller configure` writes it (`internal/install`, `internal/storage`, `internal/adminsettings`):

| File | What it is |
|---|---|
| `store.db` | The store: an embedded bbolt database. Only the running server writes it; offline maintenance (install apply and rollback, controller migrate, restore and compact) writes it only while the server is stopped, under the same lock. |
| `store.lock` | The lock that keeps a second process from opening the store. |
| `endpoint.json` | The suite's hat, origin and listen address, and where its certificates are. |
| `admin-settings.json` | The bus settings: timers, commitment thresholds, program floors, role limits and role capacities. Only the bus administrator edits it, and the server reads it once, at its start. See [the bus settings file](operator/admin-settings.md). |
| `trust-root.crt` | The private certificate authority that clients pin. |
| `tls-server.crt`, `tls-server.private` | The server's TLS certificate and key. |
| `operator.bearer` | The operator credential. |
| `snapshots/` | Snapshots of the store, each with its manifest and, from store format 7, the settings it ran with. |

Maintenance can leave three more kinds of file there. `restore.pending.json` records a confirmed restore until it is finished. `store.db.replaced-<generation>-<time>` and `admin-settings.json.replaced-<time>` are the files a restore replaced. `admin-settings.superseded-<12 hex>.json` is a settings file that the migration to format 7 moved aside. The bus never deletes the last three kinds.

See [record ownership](architecture.md#record-ownership) for what the store holds and who writes it.

### Status and health

`GET /` on the server is `controller status` rendered as one HTML page, "Controller status". It needs the operator credential. The health checks `health.live` and `health.ready` need no credential (`internal/status`, `internal/api`). `agent-bus controller status` returns the same data as a command.

## Install, update and rollback

Releases are installed side by side under an **install root**: `<home>/.local/state/agent-bus/install`, or `$XDG_STATE_HOME/agent-bus/install` when that is set (`internal/install`, `internal/platform`).

| Path | What it is |
|---|---|
| `releases/<id>/` | One directory per installed release. |
| `current` | A pointer to the active release: a symlink swapped by rename on Linux and macOS, a junction on Windows. |
| `journal/` | The step-by-step journal of each install operation. |
| `install-pointer.json` | The record of which release is current. |

An update is two commands, so the operator approves exactly what was planned:

1. `agent-bus install plan --source <release>` prints a plan for that release, with a digest.
2. `agent-bus install apply --source <release> --approve <digest>` carries the plan out, in this order:
   1. stage and verify the release;
   2. swap the `current` pointer to it;
   3. if the new release needs a newer store format, migrate the store, with the server stopped and the bus-root lock held; the migration to format 7 also writes the settings file from the values the store held;
   4. if the migrated store is unhealthy, roll back.

Each step is written to the journal before the next one starts, so an interrupted apply resumes where it stopped. `agent-bus install rollback` swaps `current` back to the previous release and may restore the store (`internal/install`).

A server refuses a store whose format differs from its own with `migration_required` (`internal/storage`). That check stops an old binary from running against a migrated store. A server also refuses to start without a valid settings file (`admin_settings_missing`, `admin_settings_invalid`), and `install apply` and a restart check the file before they stop a running server, so a faulty file never takes a running bus down ([the bus settings file](operator/admin-settings.md#what-a-start-checks)). Releases themselves are not compared: see [versions](architecture.md#one-binary-three-roles) and [issue 214](../../../issues/214).

## Agent machines

![One controller host per hat serves agents in several environments; sessions are started by the operator's launch line or by seat start; the resource pool is planned.](diagrams/f-environments-and-controller.svg)

*Today an environment is a machine and OS; a session's agent carries machine, provider and capabilities. The resource pool is planned, not built.*

An **environment** is a machine with an operating system where a provider's coding agent runs. It runs the provider CLI, the agents' conversations, their wake channels and their workspaces, and calls the controller host over HTTPS. Nothing else describes an environment today. The attributes that matter for routing work live on the agent record: the machine name, the provider (`claude_code` or `codex`), the model and up to 16 declared capabilities (`internal/membership`, `internal/core`). They are set when the agent registers with `agent-bus identity register --provider <p> --model <m> --capability <c>`.

### Configuring a machine

`agent-bus install configure` sets a machine up once per hat. It runs locally and does not call the server (`internal/install`, `internal/cli`):

```sh
agent-bus install configure --origin https://bus.example.test:8443 --hat <hat> \
  --machine <machine> --trust-root-file ./trust-root.crt
```

The client keeps these files:

| File | What it holds | Created by |
|---|---|---|
| `<home>/.config/agent-bus/client.json` | The client configuration: origin, hat, machine, the path of the pinned trust root, and the provider program. | `install configure` |
| `<home>/.config/agent-bus/bearers.json` | The credential store: the operator, base and session credentials, plus any credential still in flight. | `install configure` when given `--operator-bearer-file`; otherwise the client, when it prepares its first credential-creating request, such as `identity register` or `session join`; the pending credential is saved before the request is sent (`internal/cli`) |
| `<home>/.local/state/agent-bus/attempts/` | One record per write attempt, so an uncertain write can be recovered with `--attempt`. | The client, on each write |

`XDG_CONFIG_HOME` and `XDG_STATE_HOME` replace `<home>/.config` and `<home>/.local/state` when set (`internal/platform`). The credential store is written owner-only.

### Transport and trust

Every call to the server is HTTPS, TLS 1.2 or later. `controller configure` creates a private certificate authority. The client trusts only the trust root given to `install configure`, so a certificate that does not validate against the pinned trust root for the origin's hostname is refused. Authenticated calls carry a bearer credential in `Authorization`; the health checks need none. Writes carry an `Idempotency-Key`, so a retry replays the saved result instead of acting twice. The one exception is the wake channel's observation report, which refuses the header and takes its retry key from the observation's own id (`internal/api`, `internal/status`, `internal/install`, `internal/cli`). See [transport and identity](architecture.md#transport-and-identity).

## Starting sessions

A **session** is one conversation joined to a project in one role. No server-side process starts a session: each one starts from a command the operator runs.

| Path | Command | Where it works | What happens |
|---|---|---|---|
| Launch line | `agent-bus launch print --wake-config <file> --workspace <dir> [--resume]` | Linux, macOS, Windows | Prints the provider command for a new or resumed conversation, and writes the wake file it names. The operator pastes the line into a terminal. It starts nothing itself (`internal/install`). |
| Terminal seat | `agent-bus seat start` (operator) | Linux, macOS | Starts the seat's provider in a detached terminal session (tmux) through the hidden `launch-child` entry (`internal/launcher`, `internal/cli`). |
| Hosted seat | `agent-bus seat start` on a seat with `backend: hosted` | Linux, macOS | Runs the provider in a supported local coding-agent host, reached over local HTTP (`internal/hostedtransport`). |

A **seat** is a named slot for a session, defined by the operator with `agent-bus seat configure --seat <seat> --project <p> --role <r> --machine <m> --backend terminal|hosted --provider <v>` (`internal/membership`). Hosted seats are switched on per suite with `agent-bus controller configure --root <bus root> --hosted-backend on --hosted-program <path> --hosted-home <path>`. The first enable needs both paths; a later enable can omit them and reuse the saved ones, and `--hosted-backend off` switches the feature off (`internal/install`). The provider adapter supports Claude Code only; other providers are refused as `unsupported` (`internal/launcher`).

Once the provider is running, the conversation enrolls with `agent-bus enroll advance` and its wake channel (`agent-bus attach`) confirms itself; see [concepts](concepts.md).

### Windows

Windows is attended only: the operator starts the provider in the foreground from a `launch print` line. There is no managed seat, because the terminal backend refuses anything but Linux and macOS with `unsupported` (`internal/launcher`). The README's [Windows attended participation](../README.md#windows-attended-participation) section gives the steps and the known limitations.

## Platforms

| Part | Linux | macOS | Windows |
|---|---|---|---|
| Bus server as an OS service | systemd | launchd | Task Scheduler |
| CLI and wake channel | yes | yes | yes |
| `launch print` (attended start) | yes | yes | yes |
| Terminal seats and `launch-child` | yes | yes | no |
| Hosted seats | yes | yes | no |

Sources: `internal/service`, `internal/launcher`, `internal/install`. The [target design](design/target-design.md#seams) planned the first slice for Linux only; the code has all three service adapters.

## Planned: the resource pool

A resource pool, a shared description of machines and their physical resources together with agent attributes, is planned and not built. Today an environment is only a machine and its OS, and the [roadmap](roadmap.md) lists the pool under Later.

Read next: [roadmap](roadmap.md), where the project is going. For the install files in context, see [architecture](architecture.md).

---

Describes main at 267fc8d9.
