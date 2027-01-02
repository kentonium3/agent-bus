# Deployment

This document describes what runs where: the machine that runs the bus server, how a release is installed, updated and rolled back, what each agent machine holds, and how sessions are started. It describes what the code does now. The terms *control suite*, *hat*, *bus root* and *wake channel* are defined in [architecture](architecture.md#the-system-at-a-glance).

## The controller host

The **controller host** is the machine that runs a control suite: one bus server with its store, the manager inside it, and the status page it serves.

- **One control suite per hat.** `agent-bus controller configure --root <bus root> --hat <hat> --origin <url> --listen <host:port>` creates a suite. Its store is stamped with the hat and the bus origin, and every credential it issues is scoped to that origin and hat (`internal/install`, `internal/identity`). Run a separate suite, with its own bus root, for each hat. One controller host can run several suites.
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

1. `agent-bus install plan --source <release> --sha256 <manifest digest>` checks the release and prints a plan. `<manifest digest>` is the SHA-256 of the release's manifest. Without it the plan is refused with `approval_required`, and the reply shows the command to complete. Each choice in the plan has its own approval digest and the exact `install apply` command to run.
2. `agent-bus install apply`, as printed, with `--approve <digest>`, carries out that choice.

There are two kinds of update:

| Kind | Options | What it does |
|---|---|---|
| **Machine** | no `--root` | Covers every control suite registered on this machine. It stages and verifies the release, stops the running controllers, switches `current` once, then starts those controllers again and checks that each is ready. It migrates no store. For a suite whose store has another format, the plan prints the separate `agent-bus controller migrate` command. |
| **One store** | `--root <bus root>` | Also migrates that store when the new release needs a newer store format, with the server stopped and the bus-root lock held. If the migrated store is unhealthy, it rolls back. |

When the release changes the store format, read [upgrading a bus](operator/upgrading.md) first.

Each step is written to the journal before the next one starts, so an interrupted apply resumes where it stopped. `agent-bus install rollback` swaps `current` back to the previous release. Do not count on it after a store migration: a restart alone can end it, and the way back is then a snapshot ([going back](operator/upgrading.md#going-back)).

What a server checks when it starts:

- **The store format.** It refuses a store whose format differs from its own with `migration_required` (`internal/storage`), so an old program cannot run against a migrated store.
- **The settings file.** It refuses to start without a valid one (`admin_settings_missing`, `admin_settings_invalid`). `install apply` and a restart check the file before they stop a running server, so a faulty file never takes a running bus down ([the bus settings file](operator/admin-settings.md#what-a-start-checks)).
- **A damaged store.** It refuses a store file that was cut short with `record_corrupt` (`data.role` `store`) and leaves the file as it is. Restore a snapshot with `agent-bus controller restore` ([snapshots and restore](operator/admin-settings.md#snapshots-and-restore)).

Releases themselves are not compared: see [versions](architecture.md#one-binary-three-roles) and [issue 214](../../../issues/214).

## Agent machines

![Agents start from a form, a seat or a printed launch line, on Linux, macOS or Windows machines; each machine calls a control suite over HTTPS; one controller host can run a separate suite for each hat.](diagrams/f-environments-and-controller.svg)

*The bus server never starts an agent. The operator does, or the machine does for a marked seat.*

An **agent machine** is a machine where Claude Code or Codex runs. It holds the agents' conversations, their attach processes and their work folders, and it calls the controller host over HTTPS. What the bus knows about an agent is on the agent's record: the machine name, the provider (`claude_code` or `codex`), the model and up to 16 declared capabilities (`internal/membership`, `internal/core`). They are set when the agent registers with `agent-bus identity register --registration-secret-file <file> --provider <p> --model <m> [--capability <c>]`.

### Configuring a machine

`agent-bus install configure` sets a machine up once per hat. It runs locally, and calls the server only when you give it a registration secret (`internal/install`, `internal/cli`):

```sh
agent-bus install configure --origin https://bus.example.test:8443 --hat <hat> \
  --machine <machine> --trust-root-file ./trust-root.crt --agents claude
```

`--agents claude` installs the `/agent-bus` skill for Claude Code.

Then register the agent, once for each client profile. The operator makes a registration secret with `agent-bus identity issue --max-registrations <n> --expires-in-seconds <s> --secret-out <file>`, and the machine uses it:

```sh
agent-bus identity register --registration-secret-file <file> --provider claude_code --model <model>
```

Without this step Claude Code starts, but it is not connected to the bus. To do both at once, give `install configure --agents claude` the options `--registration-secret-file` and `--model`.

For Codex, run it once more for each Codex home with `--agents codex` ([Codex and the bus](operator/codex.md)).

A client that reaches the server through a relay or tunnel gives its address with `--connect HOST:PORT`; without one the client dials the origin's host and port. Running `install configure` again keeps that address when `--origin` is the same as the saved one, byte for byte, so a later run that only adds `--agents` or another option need not repeat it. `--connect none` removes the address, and a run with a different origin drops it.

The client keeps these files:

| File | What it holds | Created by |
|---|---|---|
| `<home>/.config/agent-bus/client.json` | The client configuration: origin, hat, machine, the path of the pinned trust root, and the provider program. | `install configure` |
| `<home>/.config/agent-bus/bearers.json` | The credential store: the operator, base and session credentials, plus any credential still in flight. | `install configure` when given `--operator-bearer-file`; otherwise the client, when it prepares its first credential-creating request, such as `identity register` or `session join`; the pending credential is saved before the request is sent (`internal/cli`) |
| `<home>/.local/state/agent-bus/attempts/` | One record per write attempt, so an uncertain write can be recovered with `--attempt`. | The client, on each write |

`XDG_CONFIG_HOME` and `XDG_STATE_HOME` replace `<home>/.config` and `<home>/.local/state` when set (`internal/platform`). When `AGENT_BUS_CLIENT_DIR` is set to an absolute path, that one folder holds both the configuration and the state instead; an attended `start --seat` sets it for the provider, so the provider uses the seat's own profile, which holds no operator credential, while every other tool keeps the operator's folders. The credential store is written owner-only.

### Transport and trust

Every call to the server is HTTPS, TLS 1.2 or later. `controller configure` creates a private certificate authority. The client trusts only the trust root given to `install configure`, so a certificate that does not validate against the pinned trust root for the origin's hostname is refused. Authenticated calls carry a bearer credential in `Authorization`; the health checks need none. Writes carry an `Idempotency-Key`, so a retry replays the saved result instead of acting twice. Two writes refuse the header: the wake channel's observation report and `signal emit` (`internal/api`, `internal/install`, `internal/cli`). See [transport and identity](architecture.md#transport-and-identity).

## Starting sessions

A **session** is one conversation joined to a project in one role. The bus server never starts one. Each starts from a command the operator runs, or from the autostart unit on the agent's own machine.

For trying things out, use the form. For an agent that comes back again and again, use a seat. [Workflows](workflows.md#ways-to-start-an-agent) shows both.

| Path | Command | Where it works | What happens |
|---|---|---|---|
| Form, Claude Code | `agent-bus claude` (operator), then `/agent-bus` in the conversation | Linux, macOS; built for Windows | Starts Claude Code with the bus's server attached. The operator picks the project and role in a form ([joining](concepts.md#joining)). If the bus can't be attached, Claude Code starts without it. It needs [the setup above](#configuring-a-machine). |
| Form, Codex | Codex as usual, then `$agent-bus` in the conversation | Where Codex runs | The same form. It needs the [one-time setup](operator/codex.md). |
| Added seat | `agent-bus seat add`, then the printed `agent-bus start --seat <seat>` (operator) | Linux, macOS | One command prepares a terminal seat on this machine and prints its launch line; see [adding a seat](#adding-a-seat-with-one-command). |
| Launch line | `agent-bus launch print --wake-config <file> --workspace <dir> [--resume]` | Linux, macOS, Windows | Prints the provider command for a new or resumed conversation, and writes the wake file it names. The operator pastes the line into a terminal. It starts nothing itself. For a conversation that already sits in a seat, the seat's recorded workspace wins: a different `--workspace` is refused with `workspace_mismatch`, and the reply names both paths (`internal/install`). |
| Terminal seat | `agent-bus start --seat <seat>` (operator) | Linux, macOS | Starts the seat's provider in a detached terminal session (tmux) through the hidden `launch-child` entry (`internal/launcher`, `internal/cli`). |
| Attended seat | `agent-bus start --seat <seat>` on a seat with `backend: attended`, run in a terminal on the seat's machine | Linux, macOS; built for Windows, not yet run on a real one | Runs the provider in the foreground of that terminal, and returns when the provider exits. Refused before anything is reserved with `--json` (`usage_invalid`), without a real terminal (`unsupported`, reason `terminal_required`), or on another machine. See the limits below. |
| Hosted seat | `agent-bus start --seat <seat>` on a seat with `backend: hosted` | Linux, macOS | Runs the provider in a supported local coding-agent host, reached over local HTTP (`internal/hostedtransport`). |

A **seat** is a named slot for a session, defined by the operator with `agent-bus seat configure --seat <seat> --project <p> --role <r> --machine <m> --backend terminal|hosted|attended --provider <v>` (`internal/membership`). `seat add` runs that command for you. Hosted seats are switched on per suite with `agent-bus controller configure --root <bus root> --hosted-backend on --hosted-program <path> --hosted-home <path>`. The first enable needs both paths; a later enable can omit them and reuse the saved ones, and `--hosted-backend off` switches the feature off (`internal/install`). Seats can start Claude Code only; other providers are refused as `unsupported` (`internal/launcher`).

Once the provider is running, the conversation enrolls with `agent-bus enroll advance` and its wake channel (`agent-bus attach`) confirms itself; see [concepts](concepts.md).

**Start picks the mode.** `agent-bus start --seat <seat>` needs no `--new` or `--resume`: a seat whose conversation never joined starts new, and one that has joined resumes. If the provider of the current launch is still running, the reply is `ok` with outcome `already_running` and nothing is started. `--new` on a conversation that has joined is refused with `state_conflict`. In the cases where it cannot tell whether the provider is running, start stops nothing. For a probe that reads absent while the session may still be live, and for an attended seat with a launch, it answers `could_not_check` and prints the exact `agent-bus session stop --seat <seat> --launch <id> --epoch <n>` to run once the operator has looked at the terminal. For a terminal seat with any other unknown evidence, the reply is the server's. The `--launch` and `--epoch` pins make a stop or start apply only to the launch the operator saw; a seat that has moved on answers `state_conflict` (`internal/cli`, `internal/membership`).

**Stop says when it could not end the provider.** `agent-bus session stop --seat <seat>` answers `ok` only when the bus released the launch. If the launch is still reserved after the stop, the reply is `could_not_check` (exit 3) and the provider may still be running. This happens when the stop cannot reach the provider's terminal, for example when it runs on another machine, as another user or with another `HOME` than `start` used. Run the stop again on the seat's machine, as the same user and with the `HOME` that `start` used; `agent-bus seat status --seat <seat>` shows the seat. Replaying the old attempt with `--attempt` repeats the old answer, so run a new stop. A hosted seat is not covered: its stop can still answer `ok` with the launch reserved (`internal/cli`).

### Adding a seat with one command

On the machine where the seat will run, the operator runs:

```sh
agent-bus seat add --project <project> --role <role> [--seat <seat>] [--repo <owner>/<name> | --workspace <dir>]
```

It prints one line, `agent-bus start --seat <seat>`. Running that line starts the seat, and the seat joins with no pasted prompt, no workspace choice and no approval stop. The seat is a terminal seat with the Claude Code provider.

**The default seat name.** Without `--seat`, the seat is named `<machine>-<project>-<role>-<N>`, the same pattern as an [agent's name](concepts.md#agent-names). N is one above every number the full seat list (`agent-bus seat list --all`) shows for that project and role, join seats and retired seats included, so a number is not used twice. For example, the second worker seat for project `shop` on machine `laptop` is `laptop-shop-worker-2`.

- A default name longer than 48 characters is refused with `usage_invalid` at `/seat`. Give a shorter name with `--seat`.
- `agent-bus seat list` leaves out join seats, the seats that joins from a session create. `agent-bus seat list --all` shows them, with retired seats.

Before it runs, the machine needs:

- `agent-bus install configure` done for the hat, with the operator credential and a base credential (`agent-bus identity register`) in the same profile;
- the terminal program (tmux, or the one given to `install configure --terminal-program`) and, for a clone, git with access to the repo;
- a project whose published policy lists its repos, unless `--workspace` names an existing directory.

What it does, in order (`internal/install`):

1. **Resolve, with no effect.** It checks the seat name on the bus, the project and role, the repo choice, the base credential and the terminal program. A refusal here writes no checkpoint and records nothing on the bus; the seat's state directory and its `provision.lock` already exist.
2. **Checkpoint.** It creates one conversation reference and saves the resolved inputs in `<state>/agent-bus/seats/<seat>/provision.json`, under a lock, so a second `seat add` for the same seat waits.
3. **Record the seat** on the bus, with no conversation, role approval, operator profile or workspace yet, so an add that fails later leaves none of them.
4. **Write the seat's wake config**, `wake.json`, beside the checkpoint. Nothing reads it yet: each `start` writes its own launch config.
5. **Clone.** With a repo, it clones the default branch from GitHub into a staging directory that carries this seat's marker, checks the clone, puts the seat marker `.agent-bus-seat` in it (ignored through `.git/info/exclude`) and renames it to `<home>/agent-bus-seats/<project>/<seat>`. With `--workspace`, nothing is cloned and that directory is used as it is.
6. **Approve the workspace** by recording it on the seat in one write with the conversation, the standing role approval and the operator profile, and print the launch line. When the client profile is not the default one, the line starts with the `XDG_CONFIG_HOME` and `XDG_STATE_HOME` settings of the profile that holds the operator credential.

**Running it again.** The same command resumes an interrupted add from its checkpoint: an unfinished clone is deleted and cloned again, and a clone that was already renamed into place is recognized by its marker. Once the add has finished, the same command with the seat named by `--seat` answers `unchanged` with the same launch line; without `--seat` it adds the next numbered seat, as below. A rerun that names no repo or workspace repeats the first run's choice.

A rerun without `--seat` first looks for an unfinished checkpoint with the same inputs on this machine and resumes it, so an interrupted add keeps its number. If two unfinished checkpoints match, the add is refused with `state_conflict` and lists one choice per seat, each with the command to rerun with `--seat`. A finished add is not matched: the same command without `--seat` then adds the next numbered seat.

| Refusal | When | Next step |
|---|---|---|
| `usage_invalid` | A malformed seat, project, role or repo; a default seat name longer than 48 characters (`data.pointer` `/seat`); `--repo` together with `--workspace`; an empty workspace. | `agent-bus seat add --help`; for the long name, a shorter one with `--seat`. |
| `choice_required` | The project lists several repos and `--repo` was not given. | The reply numbers the repos, each with the exact command to rerun. |
| `repo_unknown` | The project lists no repos, or `--repo` is not in its list. | Name a listed repo or use `--workspace`. |
| `workspace_exists` | The clone's directory, or its staging directory, already exists and does not carry this seat's marker. The reply names the path. Nothing there is deleted or adopted. | Move it away, or pick another seat name. |
| `unsafe_location` | A `--workspace` that fails the workspace check, or a state or workspace directory that cannot be written safely. The reply names the role. | Fix the directory. |
| `credential_missing` | The profile holds no base credential; or it has no client configuration or no operator credential. The reply names the profile searched. | The printed `agent-bus identity register` command; or the printed `agent-bus install configure` command. |
| `insecure_endpoint` | The pinned trust root is missing or does not match the profile's credentials, or the origin is not HTTPS. | Check the origin and trust root given to `install configure`. |
| `prerequisite_missing` | The terminal program or git is missing (the reply names the program), the machine is not Linux or macOS, or the clone failed (the reply names git; git's own reason is printed on stderr). With `data.path`, the terminal program is installed at that path but was not used, because someone else can write to it or to a directory along its path, as in a group-writable Homebrew prefix. `agent-bus start` gives the same reply. | Fix it and run the same command, which the reply prints. With `data.path`, run the `agent-bus install configure` command if the reply prints one, which names that path as the terminal program, and then the original command again. If it prints none, more than group write keeps the path untrusted, or the command is too long to print. With a launch account it is never printed: run `install configure` with `--terminal-program` as that account. Naming the path trusts everyone who can write along it. Removing group write from the program's directory alone isn't enough: every directory above it and a link's target count too. |
| `unsupported` | The client is configured with a launch account (role `launch_account`). | Not supported yet. |
| `state_conflict` | A rerun with different inputs than the checkpoint (the reply names the checkpoint's path); or the seat already exists on the bus with a conversation, a session, a launch or another workspace, and this machine has no checkpoint for it; or a rerun without `--seat` that matches two unfinished checkpoints (the reply lists a choice per seat). | `agent-bus seat status --seat <seat>`; use another seat name for a different recipe; for two checkpoints, the listed command with `--seat`. |
| `bus_unreachable` | The server did not answer. | Run the same command again. |

Refusals from the bus itself, such as an unknown project or role, are passed through unchanged.

**Known limits.**

- `seat add` makes terminal seats only, so it does not run on Windows. It never makes an attended seat; use `seat configure` for that.
- An attended seat's provider gets a client profile of its own, without the operator credential. But it runs as the same user of the machine, so this prevents accidents and is not a security boundary.
- The seats root (`<home>/agent-bus-seats`) and the clone source (GitHub over HTTPS, default branch) are fixed. They are constants of the seat machine, not admin settings.
- A terminal seat's channel consent screen is answered for it: after the dispatch, the launch child confirms the prompt it sees in the seat's own pane and records `confirmed` or `not_seen` in the launch journal (`internal/launcher`, `internal/cli`). When no prompt was seen and the seat does not join, start still prints, after the join deadline, the command that attaches to the seat's terminal.
- On macOS, `session stop` cannot end a live attended provider; it reports the process as unknown and answers `could_not_check` (exit 3), and the operator closes the provider's terminal ([issue 276](../../../issues/276)).
- Restart follows the bus: `agent-bus start --seat <seat>` asks the server how the seat comes back and does that. A seat whose provider died, or whose session is away or was retired by rule inside the resume window, resumes its conversation with the same session. A seat whose session the operator removed, or whose session was retired past the window, starts fresh: a new conversation on the same seat, a new session, and output saying the identity was not resumed. A seat whose agent credential is revoked is not started; the reply prints the recovery command. When a session has ended and the bus has no record of why, start changes nothing and names `agent-bus seat questions --seat <seat>`, which shows the fresh-start choice (`agent-bus start --seat <seat> --new`).
- Two machines that add a seat for the same project and role at the same moment, both without `--seat`, can take the same number. The two names still differ, because each starts with its own machine. On one machine, two such adds with the same inputs end up as one seat, because the second waits for the first and resumes its checkpoint. Two operator profiles on one machine with separate state directories, adding with no `--seat` for the same pair within the same instant, can pick the same name; the second add rewrites that never-launched seat's conversation and operator profile, and both report success. To put it right, wait for the other add to finish. Then the profile that lost its seat removes it (`agent-bus seat configure --remove`) and runs its add again with a new name (`--seat <name>`). Running it with the same name only repeats `unchanged` ([issue 444](../../../issues/444)).
- Adopting a live joined conversation into an attended seat (`agent-bus seat configure --conversation <C>` with `--backend attended`) only records the conversation on that seat. The agent keeps the name its join gave it, and the adopted seat cannot be started, while the conversation is live (`session_live`) or after it ends (`state_conflict`). See [a session's life](concepts.md#a-sessions-life) and [issue 442](../../../issues/442).
- The bus does not yet raise an alert when a seat that should be running is not.

### Starting seats at boot

Autostart starts or resumes the marked terminal seats of one client profile on one machine: at boot on Linux, at login on macOS (`internal/service`, `internal/install`, `internal/cli`).

**Turn it on**, on the machine where the seats run:

1. Mark each seat: `agent-bus seat configure --seat <seat> --project <p> --role <r> --machine <m> --backend terminal --provider <v> --autostart`. Only a terminal seat can be marked.
2. On Linux, switch lingering on for the account once: `loginctl enable-linger <user>`. A user unit does not run at boot without it.
3. Run `agent-bus autostart enable` in the profile that holds the operator credential. It registers one unit for that profile: a systemd user unit on Linux, a launchd user agent on macOS. The unit runs `<install root>/current/agent-bus autostart run` with the profile's `XDG_CONFIG_HOME` and `XDG_STATE_HOME`, so it follows every update and rollback. Enable starts nothing, and a second enable answers `unchanged`.
4. Check it: run `agent-bus autostart run --json` by hand. Without `--json` it is the command the unit runs. Its `data.seats` lists each marked seat with the action taken (`new`, `resume` or `leave`) and the reason. A seat whose provider is running is left, so the command is safe to repeat. `agent-bus seat status --seat <seat>` shows each seat afterwards.

**What a run does.** It waits for the bus for up to five minutes, trying every five seconds; if the bus is still down it answers `bus_unreachable` and has checked nothing. Then each marked seat on this machine takes the same decision as `agent-bus start --seat <seat>`: a conversation that never joined starts new, one that joined resumes, and a running provider is left. A seat is also left when it is held, when the run cannot tell whether its provider is running, and when its session was removed or its agent credential revoked. The run returns once the seats are dispatched; it does not wait for them to join.

**Turn it off.** `agent-bus autostart disable` removes the unit and its record. Running seats keep running.

**Known limitations.**

- Autostart is per profile. A machine-level uninstall and `install remove` do not disable it. Run `agent-bus autostart disable` first.
- Each autostarted seat leaves one unsettled attempt file per boot under `<state>/agent-bus/attempts/`.
- A seat that is refused appears in the answer as `leave`. The refusal's reason goes to the unit's log (stderr), not into the JSON.
- On systemd, lingering must be on (`loginctl enable-linger <user>`). Enable refuses otherwise, with `service_unavailable` and that command.
- Disable never stops a running seat. Use `agent-bus session stop` for that.
- Windows has no autostart: enable and disable answer `unsupported`, and stderr names [issue 254](../../../issues/254).

### Windows

Windows is attended only: the operator starts the provider in the foreground, usually from a `launch print` line. There is no terminal seat and no `seat add`, because the terminal backend refuses anything but Linux and macOS with `unsupported` (`internal/launcher`). Attended seats are built for Windows but have not yet run on a real machine. [Windows](operator/windows.md) gives the steps and the known limits.

## Platforms

| Part | Linux | macOS | Windows |
|---|---|---|---|
| Bus server as an OS service | systemd | launchd | Task Scheduler |
| CLI and wake channel | yes | yes | yes |
| `launch print` (attended start) | yes | yes | yes |
| Terminal seats | yes | yes | no |
| Attended seats | yes | yes | built, not yet run on a real machine |
| `seat add` | yes | yes | no |
| Hosted seats | yes | yes | no |
| Seat autostart | systemd user unit, with lingering | launchd user agent | no |

Sources: `internal/service`, `internal/launcher`, `internal/install`.

Read next: [roadmap](roadmap.md), what is built and what is planned. The operator guides cover [the bus settings file](operator/admin-settings.md), [upgrading](operator/upgrading.md), [Codex](operator/codex.md), [Windows](operator/windows.md), [power warnings](operator/external-signals.md), [an unfinished join when the bus is gone](operator/unreachable-bus.md), [duplicate sessions](operator/attach-conflicts.md) and [known limitations](operator/known-limitations.md).
