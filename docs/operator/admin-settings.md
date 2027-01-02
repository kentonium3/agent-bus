# The bus settings file

This page is for the bus administrator: the person who installs and maintains
a control suite. It covers the settings file, the commands that create and
check it, what a restart applies, old exports, the upgrade of an older store,
and restore.

Timers, commitment thresholds, program floors, role limits and role
capacities are set in one file, `<bus root>/admin-settings.json`. Nothing else
sets them: not the project policy, not a governance export, not
`program configure`. Only the administrator edits the file. The controller
reads it once, when it starts.

`agent-bus --help admin` lists the admin commands. Run them on the
controller's machine. Most of them work on the files of the bus root and need
no credential. These are the exceptions:

- `controller snapshot`, `controller status` and the `identity` commands need
  a running controller and the operator's credential.
- `controller settings init`, `controller start` and the `install` commands
  can ask a running controller for its store format. They use your client
  profile if it is this bus's operator, or else the bus root's own credential.

`<R>` below is the bus root.

## The file

`controller configure` writes the file when it creates a bus root, complete
with the built-in defaults:

```json
{
  "defaults": {
    "commitment_abandoned_seconds": 86400,
    "commitment_away_limit_seconds": 259200,
    "commitment_unresponsive_windows": 3,
    "commitment_window_seconds": 3600,
    "handover_lease_seconds": 300,
    "heartbeat_seconds": 30,
    "join_intent_seconds": 1800,
    "launch_join_seconds": 120,
    "lead_absent_seconds": 600,
    "observation_interval_seconds": 30,
    "retirement_seconds": 604800,
    "session_lease_seconds": 90,
    "stall_inactive_seconds": 3600,
    "stall_not_begun_seconds": 900
  },
  "hat": "personal",
  "program_floors": {},
  "projects": {},
  "schema_version": 1
}
```

The file must be a regular file that only the account running the controller
can read and write (mode 600 on Linux and macOS). Each hat has its own bus
root, and so its own file.

### Members

| Member | Rule |
|---|---|
| `schema_version` | Required. Exactly 1. |
| `hat` | Required. Equals the hat in `endpoint.json`. |
| `defaults` | Optional. Any of the 14 timers and thresholds below, for every project. |
| `projects.<project>` | Optional. Any of the 14 timers and thresholds, for that project, and its `role_limits`, `role_capacity` and `seat_maximum`. |
| `projects.<project>.seat_maximum` | Optional. The most agents across all roles, lead included: 1 to 64. Unset means no maximum. `agent-bus project limits` (operator credential) reads it back. |
| `projects.<project>.role_limits.<role>` | Optional. How many sessions may hold the role: 1 to 64. Built-in default 1. |
| `projects.<project>.role_capacity.<role>` | Optional. How much open work each session that holds the role may hold: 0 to 64. Built-in default 0. It is not a limit for the role as a whole: with two holders and capacity 1, the role can hold two open items. |
| `program_floors.<program>` | Optional. `commitment_unresponsive_windows` and `lead_absent_seconds` only: a lowest value for every project of the program. |
| `signal_delivery.<type>` | Optional. Turns a signal type on and sets who hears each level. See [Signal delivery](#signal-delivery). |

Project and role names match `^[a-z][a-z0-9-]{0,47}$`, and program names
`^[a-z0-9][a-z0-9-]{0,63}$`. Every value is an integer. A member the table
doesn't list is a failure. The values under `signal_delivery` are the
exception: `deliver` is a word.

### Timers and thresholds

| Name | Built-in default | Bounds | What it sets |
|---|---|---|---|
| `session_lease_seconds` | 90 | 1 to 31,536,000 | How long a session stays live without a renewal. |
| `heartbeat_seconds` | 30 | 1 to 3,600 | How often an attached wake channel refreshes its session. |
| `observation_interval_seconds` | 30 | 1 to 3,600 | How often a wake channel reports its readiness. |
| `handover_lease_seconds` | 300 | 1 to 31,536,000 | How long a wake handover may stay without an outcome. |
| `join_intent_seconds` | 1,800 | 1 to 31,536,000 | How long an unfinished join stays open. |
| `launch_join_seconds` | 120 | 1 to 31,536,000 | How long a launched seat has to join. |
| `retirement_seconds` | 604,800 | 1 to 31,536,000 | How long a gone session waits before it is retired. |
| `stall_not_begun_seconds` | 900 | 1 to 31,536,000 | When pending work raises `not_begun`. |
| `stall_inactive_seconds` | 3,600 | 1 to 31,536,000 | When leased work without activity raises `inactive`. |
| `commitment_window_seconds` | 3,600 | 1 to 31,536,000 | The window after which a commitment without progress is quiet. |
| `commitment_unresponsive_windows` | 3 | 1 to 100 | How many more windows make a quiet commitment unresponsive. |
| `commitment_abandoned_seconds` | 86,400 | 1 to 31,536,000 | How long an unresponsive commitment waits before it is abandoned. |
| `commitment_away_limit_seconds` | 259,200 | 1 to 31,536,000 | How long a paused commitment may be held while its owner is away. |
| `lead_absent_seconds` | 600 | 1 to 31,536,000 | How long a project that owes work may have no live lead. |

The away hold (72 hours), the resume window (7 days) and the limits on
declared waits are constants of the build. They are not in the file.

### Which value applies

For each timer and threshold of a project, the controller uses:

1. the project's own entry under `projects`, if it has one;
2. otherwise the entry under `defaults`;
3. otherwise the built-in default.

Then the floors apply. If the project belongs to programs that have a floor
for the value, the highest floor is the lowest value the project can have. A
floor raises a value and never lowers one.

A role limit or capacity is the project's entry for the role, or the built-in
default: limit 1, capacity 0. `defaults` holds no limits or capacities.

### Signal delivery

A host service can report a signal, such as a power warning, to the bus. The
[signal guide](external-signals.md) covers the service and its credential.
The settings file decides which signal types the bus accepts and who is told.

A type is off until `signal_delivery` names it. The only type is `power`.
`controller configure` and `controller settings init` write a file without
the group, so every type starts off. This is enough to turn `power` on with
the defaults:

```json
"signal_delivery": {
  "power": {}
}
```

It means the same as this:

```json
"signal_delivery": {
  "power": {
    "notice": {"deliver": "leads"},
    "urgent": {"deliver": "leads_then_seats", "lead_step_seconds": 120}
  }
}
```

Each level you list needs `deliver`. A level you leave out keeps its default.

| `deliver` | Who is told |
|---|---|
| `leads` | The lead of each project. The lead decides what to tell the seats. |
| `all` | Every session at once. |
| `leads_then_seats` | The lead first. The bus tells the seats itself if the lead hasn't acknowledged when the lead step ends. For `urgent` only: `notice` has no deadline to work a lead step back from. |

`lead_step_seconds` is how long the lead has: 30 to 300, built-in default 120.
It is allowed only beside `leads_then_seats`. The bus shortens the step when
the deadline is close.

The trade-off: `leads_then_seats` lets a lead stop the seats in an order that
suits the work, at the cost of up to one lead step of the warning time, while
`all` gives every seat the full warning and no coordination.

`clear` has no setting. The end of a signal goes to everyone who was told of it.

To tell everyone at once, make one edit and restart the controller:

```json
"signal_delivery": {
  "power": {
    "urgent": {"deliver": "all"}
  }
}
```

## Create the file: `controller settings init`

```sh
agent-bus controller settings init --root <R>
```

It writes the file with the built-in defaults and prints its `path` and
`sha256`. It never replaces a file: when one exists it refuses
`state_conflict` and prints the path.

The new file has no project entries. Every role then has limit 1 and capacity
0, and every project has the default timers. If you lost a file that had
project entries, put your own copy back instead, or take the copy that a
snapshot holds (see [Snapshots and restore](#snapshots-and-restore)).

On a store older than format 7 the command refuses `migration_required`. Run
the migration; it writes the file (see [Upgrade](#upgrade-an-older-store)).

## Check the file: `controller settings check`

```sh
agent-bus controller settings check --root <R>
```

Run it after every edit. It changes nothing. For a valid file it prints:

- `valid`: `true`;
- `projects`: every project with each effective value, its `source`
  (`built_in`, `defaults`, `projects` or `program_floors`) and the `pointer`
  of the member that set it;
- `warnings`: see below;
- `store_checks`: `checked`, or `unchecked` while the controller runs;
- `signal_delivery`: only when a signal type is on. One entry for each level
  of the type, with its `deliver` and, for `leads_then_seats`, its
  `lead_step_seconds`. Each has a `value`, a `source` (`built_in` or
  `signal_delivery`) and the `pointer` of the member that set it.

While the controller runs, it holds the store and the check reads only the
file. It then lists only the projects and roles that the file names, applies
no floor, and leaves out the warnings that need the store. Stop the controller
to get the full check.

The check reads the file as it is on disk. A running controller still uses
the values it loaded at its last start. `agent-bus controller status` shows
the `sha256` of the file it loaded, under `admin_settings`.

### Failures

A file with a failure is refused `admin_settings_invalid`, exit 2. The answer
lists every failure at once, each with the JSON `pointer` of the member and a
`reason`:

```json
{
  "failures": [
    {"pointer": "/hat", "reason": "hat_mismatch", "data": {"expected": "personal"}},
    {"pointer": "/defaults/session_lease_seconds", "reason": "out_of_bounds",
     "data": {"bounds": {"max": 31536000, "min": 1}}},
    {"pointer": "/defaults/heartbeat_secs", "reason": "unknown_member"}
  ]
}
```

| Reason | Meaning |
|---|---|
| `unreadable` | The file is missing, can't be read or is not a regular file. `data.path` names it. |
| `unsafe_mode` | Accounts other than the controller's can use the file. |
| `syntax` | Not valid JSON. `data.offset` is the byte offset of the error. Nothing else is checked. |
| `duplicate_member` | The same member appears twice. |
| `case_folded_member` | The member differs from a known one only by case. `data.expected` is the right name. |
| `unknown_member` | Not a member of the file. For `lead_step_seconds` it means the level's `deliver` is not the one in `data.expected`. |
| `missing_member` | `schema_version` or `hat` is absent, or a signal level has no `deliver`. |
| `wrong_type` | The value is not of the type in `data.expected`. |
| `out_of_bounds` | The value is outside `data.bounds`, or `deliver` is not one of the values in `data.expected`. |
| `version_unsupported` | `schema_version` is not in `data.supported`. |
| `hat_mismatch` | `hat` is not the hat of this bus root, which is in `data.expected`. |
| `invalid_id` | A project, program or role name doesn't match `data.pattern`. |

Correct each listed member, then run the command the answer gives. For
`unsafe_mode` that command narrows the file's access: `chmod 600 <file>` on
Linux and macOS, two `icacls` commands on Windows. If another account owns the
file on Linux or macOS, the command first gives the file to the account that
ran the check: `sudo chown <account number> <file> && chmod 600 <file>`. Run
the check as the account that runs the controller. The command names the file
by its full path, so you can run it from any folder. So do the `settings init`,
`settings check`, `controller migrate` and `controller restore` commands that
an answer gives: they name the bus root by its full path, also when you gave
`--root .`.

### Warnings

A warning never refuses a file or a start. `controller settings check` lists
warnings under `warnings`, each with its `kind`. `controller status` lists the
same findings for the file the controller loaded.

| In `settings check` (`kind`) | In `controller status` | Meaning |
|---|---|---|
| `combination_warning`, reason `heartbeat_not_below_lease` | `combination_warnings` | The heartbeat is not shorter than the session lease, so an attached session can lapse between two refreshes. |
| `combination_warning`, reason `observation_above_heartbeat` | `combination_warnings` | The observation interval is longer than the heartbeat. |
| `short_lease`, reason `ordinary_clients` | `short_lease` | The session lease is below 90 seconds. A session that only makes ordinary calls may lapse between them. |
| `short_lease`, reason `hosted_tick` | `short_lease` | The session lease is below 45 seconds, which is too short for hosted seats. |
| `admin_settings_unmatched` | `admin_settings_unmatched` | An entry names a project, a program or a role that the store doesn't have. The controller ignores the entry. |
| `admin_settings_constrained` | `admin_settings_constrained` | A role's limit is above 1 while the role owns commitments. New admissions to it are held at 1 until those commitments end. |
| (the value's `source` is `built_in`) | `default_limit_roles` | A role of a published policy has no `role_limits` entry and runs on the built-in limit 1. |

A combination or short-lease warning without a `project` is about `defaults`.

## Apply a change

1. Edit the file.
2. Run `agent-bus controller settings check --root <R>` until it is valid.
3. Restart the controller: `agent-bus controller start --root <R> --restart`.

The controller validates the file before it stops anything. With a faulty
file the restart is refused `admin_settings_invalid`, or
`admin_settings_missing` when there is no file, and the running controller
keeps running with the values it has. `install apply` makes the same check
before it stops a controller.

What a restart applies:

- **Every reader gets the new values.** The controller serves the timers,
  limits and capacities it loaded to every command.
- **A lowered role limit removes nobody.** A session that holds the role keeps
  it and can rejoin. Only an admission that adds a holder is compared with the
  limit. A refusal because the role is full states `limit`, `occupancy` and
  `source: "admin_settings"`.
- **A changed capacity applies to the next work that is opened.** Work that is
  already open stays.
- **A shorter lease shortens no lease that is running.** A renewal never moves
  a session's deadline earlier. At the start, every live session gets at
  least the lease, and at least 90 seconds, from that moment.
- **Clients learn the timers from the bus.** A session refresh and a rejoin
  carry the current timers, so an attached wake channel has them within one
  heartbeat. A client that only makes ordinary calls doesn't learn them; the
  `short_lease` warnings are about that case.
- **`not_begun` keeps the deadline it took when the work was assigned.**
  `inactive` uses the new threshold when it next fires.
- **Acknowledgements are untouched.** No setting is part of a policy or of any
  digest, so no session is asked to acknowledge again.

## Old exports: `governance convert`

A governance export states team rules only: roles, instructions, grants and
exceptions. `governance plan` and `governance publish` accept export
version 3. An export of version 1 or 2, or one that states `expiry`, a role
`limit` or a role `capacity`, is refused `admin_setting_in_export`. The answer
lists every such member and gives the convert command:

```json
{
  "members": ["/export/expiry", "/export/roles/0/limit", "/export/roles/0/capacity"],
  "required_version": 3
}
```

```sh
agent-bus governance convert --export-file <old export> --out <new file> [--root <R>]
```

The command is local. It writes a version 3 export to `--out` without the
listed members, and reports them under `dropped`. It never writes over an
existing `--out` file (`state_conflict`). It changes neither the bus nor the
settings file.

With `--root` it also compares the dropped values with what the settings file
gives that project. `comparison` is then `checked`, and `differs` lists each
dropped value that is not the file's value for the project. To keep such a
value, put it in the settings file yourself. Without `--root`, `comparison`
is `unchecked`.

The comparison does not know program floors. A floor can raise
`commitment_unresponsive_windows` or `lead_absent_seconds` above the project's
value, so the value in force can differ even when `differs` is empty.
`controller settings check` shows the value in force when its `store_checks`
is `checked`, which needs a stopped controller.

Then plan and publish the converted file as usual, with the digest and the
revision that the plan returns:

```sh
agent-bus governance plan --export-file <new file>
agent-bus governance publish --export-file <new file> --digest <D> --expected-revision <N>
```

`program configure` refuses an input with `floors` in the same way, with
`members` `["/floors"]`. Remove the member and set the floor under
`program_floors` in the settings file.

## Upgrade an older store

Store format 7 is the first that uses the settings file. A controller of this
release refuses an older store with `migration_required` and gives the
command:

```sh
agent-bus controller migrate --root <R> --plan
agent-bus controller migrate --root <R>
```

Run them with the controller stopped. `--plan` lists the pending steps and
changes nothing. `install apply` runs the migration itself during an update.

The migration changes no value in force:

- It writes every value the store holds into a complete settings file, with
  the store's hat: each project's timers, and each role's limit and capacity.
- It then removes those members from the stored policies, roles and programs.
- An acknowledgement that was current stays current. One that was stale stays
  stale. Nobody is asked to acknowledge again because of the upgrade. The
  project digest changes, because the policy no longer holds the settings.
- It takes a snapshot of the old store first and prints its path under
  `snapshot`.

The answer names the file it wrote:

```json
{
  "from_version": 6,
  "to_version": 7,
  "snapshot": "/example/bus-root/snapshots/store-f6-g12-91c5806343c2.db",
  "admin_settings": {
    "path": "/example/bus-root/admin-settings.json",
    "sha256": "80b42b703c5fef7b4e0505ea13825f326f1ca316dfe2e0d6d757c2eb744a9899",
    "superseded": []
  }
}
```

**A file that was already there.** Nothing read the settings file before
format 7, so the migration's file wins. An identical file is adopted. Any
other file is moved to `admin-settings.superseded-<12 hex>.json` in the bus
root, and its path is reported under `superseded`. The bus never uses, changes
or deletes that copy. Compare it with the new file and delete it yourself.

**If the file changes while the migration runs**, the migration refuses
`state_conflict` with the file's `path`, and the store stays at the old
format. Run the same command again.

**After the migration**, check the result:

```sh
agent-bus controller settings check --root <R>
```

Compare each project's values with the exports you last published. Then start
the controller. Convert each export before its next publish.

**To go back** to the older release, `agent-bus install rollback` works only
if `install apply --root <R>` ran the migration, and only while nothing has
been written to the store since. After a `controller migrate` that you ran
yourself, it cannot put the store back. When it works, it
switches to the previous release and puts back the store as it was, with its
sessions and credentials. After any later write, such as one message, it is
refused `rollback_unverified` with reason `store_written` and changes nothing.
On a bus in use, expect that soon after the controller starts.

Otherwise the only way back is to restore the migration's snapshot with
the older binary's `controller restore`. That is a reset: what happened on
the bus after the update is lost, every session is retired and every
credential is revoked, and every agent must enrol again. The older binary
ignores the settings file. So check the settings before you start the
controller.

A rerun on a migrated store changes nothing and answers `unchanged`. If the
settings file is missing or faulty by then, it refuses like a start does.

## Snapshots and restore

From format 7, `controller snapshot` saves the settings with the store. The
snapshot's manifest gains `admin_settings` with the `sha256` and `size`, and
the settings are saved in `<R>/snapshots/` as
`admin-settings-<sha256>.json`. A running controller saves the settings it
loaded at its start, not a later edit of the file.

```sh
agent-bus controller restore --root <R> --snapshot <name>
agent-bus controller restore --root <R> --snapshot <name> --confirm <digest>
```

The first run is refused `confirmation_required` and prints the digest for
`--confirm`. A restore replaces three files as one set: `store.db`,
`admin-settings.json` and `operator.bearer`.

- The settings become the snapshot's settings. The file that was there is
  kept as `admin-settings.json.replaced-<time>`, and the store as
  `store.db.replaced-<generation>-<time>`.
- A snapshot of an older format has no settings. The restore brings its store
  to format 7 and derives the settings from it, as the migration does.
- A restore retires every session and revokes every credential. Follow the
  [post-restore runbook](../design/slice-5-contracts/surfaces.md#post-restore-runbook-fr-014).

**An interrupted restore.** Once confirmed, a restore is recorded in
`<R>/restore.pending.json` until all three files are in place. While that
record exists, `controller run`, `controller start`, `controller migrate`,
`controller compact` and `controller settings init` refuse `state_conflict`
with `pending: "restore"` and give the restore command. Run that command: it
finishes the recorded restore and asks for no new confirmation. A restore of
another snapshot is refused until then.

## What a start checks

`controller run` and `controller start` check in this order and refuse at the
first that fails, with exit 2 and the command that repairs it:

| Check | Refusal | Repair |
|---|---|---|
| A restore is unfinished | `state_conflict`, `pending: "restore"` | The restore command |
| The store is older than format 7 | `migration_required` | `agent-bus controller migrate --root <R>` |
| The settings file is missing | `admin_settings_missing` | `agent-bus controller settings init --root <R>` |
| The settings file is faulty | `admin_settings_invalid` | Edit the listed members, then `agent-bus controller settings check --root <R>` |

## Known limitations

- A repair command longer than 300 characters, as with a long bus root path,
  is in `data.command`. The text still says "Run next_step.command", and
  `next_step.command` is then null.
- The Windows command that repairs the file's access (`icacls`) was not run on
  Windows.
- When `controller configure` fails on a new bus root, it removes the settings
  file it wrote. A file you save there at that moment can be lost.
- If you run `install rollback` while a restore is unfinished and then finish
  the restore, the restore replaces the rolled-back store. That store is kept
  as `store.db.replaced-<generation>-<time>` in the bus root.
- `controller settings check` on a store older than format 7 that has no
  settings file reports `unreadable` and names `settings init`. Run
  `controller migrate` instead.
- A restore deletes a saved `identity issue` retry before its own record is
  durable. If publishing that record fails, the retry is lost.
- A first join that waits for approval polls every 30 seconds, not at a
  shorter configured heartbeat.
