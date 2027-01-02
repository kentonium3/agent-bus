# Admin settings and the admin role

> **Built.** This is the design of the bus settings file, with later additions for agent names and the limit on a project's number of agents. Where it says "no code" or "today", it describes the time before it was built. To use the file, read [the bus settings file](../operator/admin-settings.md).

Status: design for #252, 2026-12-21. Revised after one read-only Codex review (findings and dispositions at the end), then updated with Kent's decisions (Kent, 2026-12-21, relayed by the lead in m-lpx36d546eqj8zpbdd9qim77x9), listed under "Decided 2026-12-21". No code. No question remains open: role capacity was decided by the lead.

## Why

Kent ruled on 2026-12-21 that the bus has two human roles:
- The **operator** runs agents and decides: approving joins, answering seat questions, waiting on human decisions, reassigning work.
- The **admin** installs, configures and maintains the suite: timers, thresholds, caps, notification channels, upgrades and hats.

Three rules from that ruling bind this design:
1. Admin and operator share today's operator credential. A separate admin credential must be able to arrive later without reshaping commands or stores.
2. Admin settings are never reachable from an everyday surface: no `/agent-bus` flag, no skill text, no MCP tool, no agent-facing CLI command.
3. Until there is a UI and a permission model, admin settings live in a JSON file that the admin edits and the controller reads.

Today these values live in three places:
- the project governance policy's `expiry` object, published from a charter export by `governance publish`;
- program floors, set by `program configure`;
- code constants.

The policy route is reachable indirectly by agents, because the charter export is a repo file that the next publish carries (#252, inventory comment).

## Inventory

Every value the admin file would hold, by leaf. "Owning change" is the release that moves it.

| Leaf | Today: source, default, bounds | Read where | Owning change |
|---|---|---|---|
| `session_lease_seconds` | Policy, required, 1–31,536,000; no-policy fallback 90 (`internal/membership/sessions.go:178`) | Controller; clients through the presented policy | This design |
| `heartbeat_seconds` | Policy, 1–3,600; wake fallback 30 (`internal/wake/timers.go:17-36`) | Clients (wake, hosted) through the presented policy | This design |
| `observation_interval_seconds` | Policy, 1–3,600; fallback 30 | Clients; seat start | This design |
| `retirement_seconds` | Policy, 1–31,536,000; fallback 7 d | Controller (`internal/membership/expiry.go:58-69`) | This design |
| `handover_lease_seconds` | Policy; fallback 300 | Controller (`internal/messaging/handover.go:119-123`) | This design |
| `join_intent_seconds` | Policy; unscoped fallback 1,800 (`internal/membership/intents.go:130-138`) | Controller | This design |
| `launch_join_seconds` | Policy; no fallback (`internal/membership/seat_start.go:132`) | Controller | This design |
| `stall_not_begun_seconds` | Policy; fallback 900 | Controller | This design |
| `stall_inactive_seconds` | Policy, optional; default 3,600 (`internal/core/types.go:220-225`) | Controller | This design |
| Five commitment thresholds | Policy, optional; 0 means unset, defaults 3,600 / 3 / 86,400 / 259,200 / 600 chosen at the use site (`internal/core/types.go:87`, `internal/manager/ladder.go:19-45`) | Controller | This design |
| Program floors (`commitment_unresponsive_windows`, `lead_absent_seconds`) | `program configure`, optional, 1–100 and 1–31,536,000 (`internal/governance/shapes.go:92-120`) | Controller; highest floor wins (`internal/governance/programs.go:76-88`) | This design (decided 3) |
| Away hold 72 h, resume window 7 d | Mission B constants | Controller | agent-bus#296 |
| Declared-wait caps | #114 part 2 constants | Controller | agent-bus#296 |
| Inbox and program long-poll cap, 60 s | Constants (`internal/messaging/read.go:15`, `program_read.go:15`) | Controller | Stay constants: a wire-contract bound, not tuning |
| Notification channels, quiet hours | Not built (#114 Q5, Q9) | Controller | Those decisions |
| Seats root, consent poll, autostart endpoint wait | Mission C constants | **Seat machine (client)** | Stay constants (decided 1) |
| Auth lockout (5 failures, 15 min); execution budgets (launcher 45 s, service 20 s, PowerShell 60 s) | Constants (`internal/identity/lockout.go:29-32`, `internal/platform/powershell.go:15`) | Controller and client | Stay constants (decided 9) |
| Client response timeout | `client.json` | Client | Stays a client setting |
| Role limits (`roles[].limit`, 1–64) | Project policy | Controller: join, menu, acknowledgement, offers, seat start (`internal/membership/choices.go:49`, `acknowledge.go:146`, `seat_start.go:95`) | **Admin file** (decided 7) |
| Role open-work capacity (`roles[].capacity`, 0–64) | Project policy | Controller (`internal/messaging/capacity.go:125`, `internal/roster/eligibility.go:47`) | **Admin file** (decided 13) |
| Project seat maximum (`projects.<P>.seat_maximum`, 1–64) | Admin file only; unset means no limit. Added on 2026-12-27 (freeze row D135) | Controller: every admission that compares a role's room (`internal/membership/occupancy.go`) | **Admin file** (D135) |

## The file

### Location

**`<bus root>/admin-settings.json`**, next to `endpoint.json`.

- **Per OS.** The controller takes an explicit `--root` on every OS and keeps all its state there (`internal/cli/commands.go:139-147`, `internal/storage/store.go:15-27`), so the rule is the same on Linux, macOS and Windows.
- **Per hat.** Each hat runs its own controller and root, so each hat has its own file.
- **Protection.** The file is owner-only, as the root is (`internal/api/run.go:47-95`). The same-UID boundary (D73) still applies: a process on the admin's OS account can edit it. The file removes the agent-editable charter route. Nothing in the current design guards against a hostile process on the admin's own account.

### Schema

```json
{
  "schema_version": 1,
  "hat": "personal",
  "defaults": {
    "session_lease_seconds": 90, "heartbeat_seconds": 30, "observation_interval_seconds": 30,
    "handover_lease_seconds": 300, "join_intent_seconds": 1800, "launch_join_seconds": 120,
    "retirement_seconds": 604800, "stall_not_begun_seconds": 900, "stall_inactive_seconds": 3600,
    "commitment_window_seconds": 3600, "commitment_unresponsive_windows": 3,
    "commitment_abandoned_seconds": 86400, "commitment_away_limit_seconds": 259200,
    "lead_absent_seconds": 600
  },
  "projects": {
    "<project-id>": {
      "session_lease_seconds": 120,
      "role_limits": { "worker": 4, "lead": 1 },
      "role_capacity": { "worker": 3 },
      "seat_maximum": 6
    }
  },
  "program_floors": { "<program-id>": { "lead_absent_seconds": 900 } }
}
```

- **Required members.** `schema_version` (exactly 1) and `hat`, which must equal `endpoint.json`'s hat.
- **Optional settings.** Every settings leaf in `defaults`, and every leaf in a `projects.<id>` or `program_floors.<id>` entry, is optional.
- **Inheritance, per leaf.** A project's effective value is its `projects` leaf if set, else the `defaults` leaf if set, else the built-in default from the inventory. That includes the commitment defaults now chosen at the use site, so after the cutover there is no "0 means unset".
- **Bounds.** Each leaf has today's policy bounds, which are hard failures.
- **Timing combinations.** `heartbeat_seconds < session_lease_seconds` and `observation_interval_seconds <= heartbeat_seconds` are **warnings**, not failures. Today's export validation doesn't enforce them (`internal/governance/shapes.go:130`), so making them fatal could refuse a bus that runs today. `settings check` and `controller status` report each violating effective set as `combination_warning`, with its project and pointers. That includes the inherited `defaults`, checked even when no project exists.
- **Role limits.** `projects.<id>.role_limits.<role>` is an integer, 1–64. A role the project's policy defines but the file doesn't list gets the built-in limit **1**. `controller status` lists each role running on that built-in default, so the fallback is visible. A `role_limits` entry for a role the policy doesn't define is reported under `admin_settings_unmatched`, like any other unmatched reference. How a changed limit takes effect is under Activation.
- **Role capacity** (decided 13). `projects.<id>.role_capacity.<role>` is an integer, 0–64. Its built-in default is 0 when absent, which is today's lowest bound. Every role is copied at migration, so no role changes, and an unmatched entry is reported like any other. A changed capacity applies at the next admission of open work. Work already open stays.
- **Project seat maximum** (D135). `projects.<id>.seat_maximum` is an integer, 1–64. It is the most agents the project admits across all its roles, the lead included. When it is unset the project has no maximum, and only the role limits apply. It is a project leaf only: `defaults` has no `seat_maximum`. The count is the one role limits use: sessions that have not left or been retired (away and gone sessions included) plus live seat reservations that no session has taken up yet. A vacant seat never counts. How a changed maximum takes effect is under Activation.
- **Groups.** There are no empty reserved groups. agent-bus#296 adds the group for the away hold, the resume window and the declared-wait caps, and the notification decisions add theirs. Each adds its group, and removes its constant, in the same release.
- **Versioning.** A new optional leaf or group keeps version 1. A rename, a removal or a unit change is version 2, converted once by `controller migrate`, with no dual reader (charter P15).

### Validation and diagnostics

The file has its own validator, `adminsettings.Validate`. It doesn't rely on `contract.Decode`, because that decoder's errors name the containing object, not the member (`internal/contract/decode.go:74`, `internal/contract/shape.go:91`).

The validator returns `failures[]`, each entry `{pointer, reason, data}`, in document order. It works in two phases:
1. **Reading and syntax.** `unreadable`, `unsafe_mode` and `syntax` are fatal. `syntax` reports its byte offset with pointer `""`, and nothing further is checked.
2. **Members.** For parseable input, every independently detectable failure is collected, not only the first.

| Reason | Meaning |
|---|---|
| `unreadable` | Can't open or read the file (permissions, I/O). |
| `unsafe_mode` | The file is not owner-only. |
| `syntax` | Not valid JSON; `data.offset`. |
| `duplicate_member` | The same member appears twice. |
| `case_folded_member` | A member differs from a known one only by case. |
| `unknown_member` | Not a known member. |
| `missing_member` | `schema_version` or `hat` is absent. |
| `wrong_type` | `data.expected` gives the type. |
| `out_of_bounds` | `data.bounds` gives the range. |
| `version_unsupported` | `schema_version` isn't one this build reads. |
| `hat_mismatch` | `hat` differs from `endpoint.json`. |

Any failure is reported under one catalogued code, `admin_settings_invalid`, which is added to the CLI's closed accepted-code list (`internal/cli/client.go:169`). The next step is `agent-bus controller settings check --root <root>`. Warnings (`combination_warning`, `admin_settings_unmatched`, `admin_settings_constrained`) never stop the controller.

### File states at start

**After this release, the file is required** (decided 6). Three commands write it:

| Command | Mode | Behaviour |
|---|---|---|
| `controller configure` (bootstrap) | Creates a new root | Writes `endpoint.json`, then a complete `admin-settings.json` holding the built-in defaults. Create-only. |
| `controller configure` (reconfigure, hosted) | Changes an existing root | Never touches an existing `admin-settings.json`. |
| `controller settings init --root <root>` | Recovery, root only | Reads `endpoint.json` for the hat and takes the store lock. Refuses `state_conflict` if the file exists. Refuses `admin_settings_missing` with next step `controller migrate` if the store is still pre-cutover. Otherwise writes the built-in defaults through a temporary file, fsync and rename. On failure, removes its temporary file. Returns `{path, sha256}`. |
| `controller migrate` | Pre-cutover store | Extracts the file (Migration, below). |

| Condition at start | Controller behaviour |
|---|---|
| Valid file | Starts. `controller status` shows `admin_settings: {path, sha256, schema_version}` and any warnings. |
| Invalid file | Refuses to start with `admin_settings_invalid`, listing every failure. |
| Absent file | Refuses to start with `admin_settings_missing`. The next step is `controller migrate --root <root>` for a pre-cutover store, or `controller settings init --root <root>` for a store that is already cut over. |
| Override naming a project, program or role that doesn't exist | Starts. The override is ignored and listed under `admin_settings_unmatched`. There is one rule for every cause (never existed, removed, or restored from an older snapshot), because the store keeps no removal history (`internal/governance/policies.go:144`) (decided 10). |

**`controller settings check --root <root>`** is a local command with no bearer and no HTTP.
- It runs the validator and prints each project's effective values with their source (`built_in`, `defaults` or `projects`), and the warnings.
- Store-dependent checks run only when the store's lock is free (`internal/storage/lock.go:42`). These are project, program and role matching, and role-limit constraints from active commitments.
- While the controller is running, each store-dependent check is reported as `unchecked`. It is never reported as passed or failed.

### Activation: when a change takes effect

The controller reads the file once at start, into one immutable `AdminSettings` value, and keeps the bytes it loaded. It serves two projections:
- **`EffectiveRoleLimit(project, role)`**, which every reader of `roles[].limit` uses;
- **`EffectiveExpiry(project)`**, which replaces the expiry returned by governance `Current`, `Expiry` and `EffectivePolicy` (`internal/governance/policies.go:53-62`, `:149-151`, `internal/governance/exceptions.go:69-72`).

Every path that presents expiry gets it from that projection, so the wire shape and the client cache shape (`internal/cli/policycache.go:31-45`) don't change:
- join, continuity, replayed and refreshed responses (D103);
- hosted renewal (`internal/membership/hosted_renew.go:53-66`);
- hosted continuity attach (`internal/cli/hosted_attach_integration.go:157-190`).

Client policy caches are never a migration source.

A change applies after `agent-bus controller start --root <root> --restart` (decided 5). What a restart changes, timer by timer:

| Timer | Effect of a change after restart |
|---|---|
| Lease | Each session record keeps the lease length it was last **presented**, `presented_lease_seconds`. The migration seeds it from the policy value in force at the cutover. Renewal by an ordinary read uses the session's own recorded length (`internal/membership/renew.go:55`). The recorded length changes only when a response presents the current expiry to that session: a join, a continuity join, `session refresh` (D103), or the **mint** that completes a pending join. The mint response gains the current `expiry` (`internal/membership/acknowledge.go:226`), every mint consumer adopts it, and the same transaction sets `presented_lease_seconds`. So a timer change between a join's presentation and its acknowledgement can't leave the client on the old heartbeat. That response also delivers the new heartbeat, so a shortened lease can't expire a client still on its cached heartbeat (`internal/wake/timers.go:75`). The restart floor (`internal/membership/floor.go:26`) uses the session's recorded length. Repeated restarts change nothing until that presentation. A deadline already stored is never shortened (decided 8). |
| Heartbeat, observation | Clients take them from the next presentation, as today. |
| Retirement, join intent, launch join | Deadlines already stored keep their stored value (`internal/membership/expiry.go:67`). New deadlines use the new value. |
| Not-begun stall | Indexed deadlines keep theirs. New deliveries use the new value. |
| Inactive stall | Applies when the existing deadline next fires (`internal/messaging/inactive.go:41`). |
| Commitment ladder and floors | Recalculated from the current value at each evaluation (`internal/manager/ladder.go:56`), so it applies at once. |

**Role limits after a change.** Admission is split by what it does:
- **Adds occupancy** (new join, offer acceptance that mints a new holder, a new seat reservation for a conversation that doesn't hold the role): checked against the new effective limit.
- **Continues a retained slot** (continuity join, seat resume, refresh, a pending join or reservation for a conversation that already holds the role): never refused for a lowered limit. Once the operation is verified to retain the conversation's existing slot, it skips the occupancy-limit comparison entirely. `seatSlot` (`internal/membership/seat_start.go:160-165`) today subtracts the reclaiming holder and still requires `count < limit`, which refuses two retained holders under a new limit of 1. That comparison is applied only to operations that add occupancy, for both seat resume and continuity join. Gone sessions still occupy slots, as today (`internal/membership/choices.go:26`).

A refusal for adding occupancy keeps today's code. It adds `data.limit`, `data.occupancy` and `data.source` (`admin_settings`), and names the admin file as the place to change the limit.

**The project seat maximum after a change** (D135). A `seat_maximum` edit takes effect like every other setting: edit the file, run `agent-bus controller settings check --root <root>`, then `agent-bus controller start --root <root> --restart`. Nothing reloads live.
- The maximum is compared wherever a role limit is: an admission that adds occupancy is checked against it, and one that continues a retained slot is not.
- A full project is refused with `data.reason` `project_full`, where `data.limit` is the project's maximum and `data.occupancy` is the project's count. It is reported in place of a full role, because a free place in the role would not help.
- Lowering the maximum below the current occupancy removes nobody. The project admits nobody new until its occupancy drops below the maximum.
- A crashed agent keeps its place in the count until its session is retired or removed; see [what a gone agent does to the maximum](../concepts.md#what-a-gone-agent-does-to-the-limits).

**Role-owned commitments.**
- **Creating one** requires the role's effective limit to be 1 **and** its current occupancy to be at most 1. Otherwise it refuses `role_owner_ambiguous`. Its `data` reports each failed predicate separately: `limit_not_one` (with the effective limit and the admin-file pointer to change) and `occupancy_above_one` (with `data.holders`, session ids). The next step names, for each predicate, what clears it: the admin sets the role's limit to 1; occupancy falls to 1. Where the role's holder sits on a known seat, it also offers creating the commitment with `--owner-seat <seat>` (`internal/manager/commitments.go:116`, `:281-288`, `internal/membership/owner.go:45`).
- **Raising a limit.** When a role owns active commitments and its effective limit rises above 1, the controller still starts. Admissions that add occupancy stay held at 1 while those commitments are active. `controller status` lists the role under `admin_settings_constrained`, with the commitment ids.

### What stays where

- **Admin file:** all 14 `expiry` leaves, program floors, role limits and role capacity (decided 3, 7 and 13).
- **Project policy:** role definitions, `needs_approval`, grants, lead, approvals, instructions and the repo list (#232).
- **`program configure`:** keeps `projects`, `directives` and `role_filter`.
- **Constants:** the long-poll cap, auth lockout and execution budgets (decided 9).
- **Seat machine:** mission C's client-side constants stay constants (decided 1).

## Surfaces and the admin role

### Everyday-surface boundary

Every registered CLI command carries a surface class in the command registry: `everyday`, `operator` or `admin` (`internal/cli/commands.go`). A test covers the whole registry, not only the commands the skill names. It fails if:
- an `admin` command or an admin setting name appears in the `/agent-bus` skill text (`internal/install/skills/`), the MCP tool list (`internal/wake/tools.go`) or the default `agent-bus help` listing (`internal/cli/help.go:12`);
- any command lacks a class.

Admin commands are listed only under `agent-bus help admin`. Everyday surfaces may show the effective values a session is already given: the presented `expiry` and the effective role limit in role views.

**Reading the limits** (D135). The seat maximum and the role limits are readable in two places:
- `agent-bus project limits`, an admin-class command that needs the operator credential. For each project it returns the seat maximum (a null value with source `built_in` when unset) and each role's limit, each with its source, `projects` or `built_in`. It is a read only. Any other credential is refused `forbidden`.
- `agent-bus controller settings check --root <root>`, which lists a project's `seat_maximum` with its other effective values when the file sets one. An unset maximum is not listed.

No agent surface changes the maximum. The join form says "project full" for a pair in a full project, and a refused join carries the limit, the occupancy and the source `admin_settings`, as a full role does.

### Command classification (today)

| Admin | Operator |
|---|---|
| install, upgrade, `controller run/start/stop/configure/migrate/restore/compact/snapshot`, `controller settings check`, editing `admin-settings.json` | `governance plan/publish` (team rules), `project configure --approve-intent` |
| `identity issue/revoke/list`, `autostart enable/disable` (decided 4) | `program configure` (projects, directives, role filter) |
| `project limits` (read; D135) | |
| | `seat.*`, `session.stop`, seat questions and restart, `commitment.pause/resume` |
| `controller.status` (read; both) | `controller.status` (read; both) |

Today this is a classification only. Every admin Op keeps `Bearers: Operator`, because no Admin bearer kind exists yet.

### How a separate admin credential slots in later

These steps are additive. No existing command name, flag, store record or file format changes shape.

1. **Server.**
   - The closed credential kind enum (`internal/identity/shapes.go:48`) gains `admin`, which resolves to a new `op.Admin` bearer bit (`internal/api/op/op.go:12-18`).
   - Each Op classed `admin` gets the mask `Admin|Operator`. That is a mask change, not a route change (`internal/api/pipeline.go:267-274`).
   - When Kent turns the separation on, a later release drops `Operator` from the masks of Ops classed `admin` only. Ops classed for both roles keep both bits, `controller.status` among them.
2. **Client.**
   - `bearers.json` gains an optional `admin` slot beside `operator` (`internal/cli/bearers.go:13`); adding an optional member doesn't change the format's version.
   - `install` gains `--admin-credential-file` beside the operator bearer file option (`internal/cli/commands.go:149`).
   - Selection follows each command's registered bearer: an `admin` command uses the `admin` slot when it's present, and `operator` otherwise; an `operator` command uses `operator`; session-bearing and local `noBearer` commands are unchanged.
3. **Built now:** only the surface class in the registry, `help admin` and the test. No bearer bit, no credential kind and no Op (#252's interim rule).

## Agent names and the 48-character limit

Added on 2026-12-27 with freeze row D135. An agent that joins from a session, through the join form or by command, gets a name. The name is the id of the seat the join creates:

```
<machine>-<project>-<role>-<N>
```

- `<machine>` is the machine of the agent's registration, `<project>` and `<role>` are the pair it joined, and `<N>` is the next number for that project and role.
- N only rises. The bus stores the highest number given for each project and role, and skips any id that already exists, so a number is never reused, also after its agent has left or been removed.
- A seat id is at most 48 characters, so the three names and the number must fit together:

  `len(machine) + len(project) + len(role) + len(N) + 3 <= 48`

  The 3 is the three hyphens. For example, `laptop-shop-worker-2` is 6 + 4 + 6 + 1 + 3 = 20 characters.
- A pair whose next name would not fit is listed in the join form as not accepting, with the words "name too long". A join by command is refused `seat_name_too_long`, and nothing is counted or joined. The bus never shortens a name: the fix is a shorter machine, project or role name. The machine name is the one the agent registered with.
- The number grows over time, so a pair that fits today can stop fitting when N gains a digit. Leave room for it when choosing names.

The name rule is not a setting. Nothing in the admin file changes it.

## Migration from charter-sourced values

One release and one direction. `controller migrate` does all of it offline, under the existing store lock (`internal/install/health.go:124`). This changes #243's shipped contract (D104), as the inventory comment says.

**Step 1: extract the settings.** The extraction is deterministic: the same source store always gives the same bytes, in canonical JSON. For each project's current policy it computes the **effective** value of every leaf the way today's use sites do: absent or 0 commitment members become their defaults, and so on.
- **Coupled leaves.** Lease, heartbeat and observation are taken as one tuple. `defaults` gets the tuple when every project has the same one, and the built-in tuple otherwise. A project whose tuple differs gets all three leaves as overrides, so no inherited combination is ever invented.
- **Other leaves.** `defaults` gets a leaf's value when every project agrees, and the built-in default otherwise. A differing project gets an override.
- **Unscoped behaviour** (no project) uses the built-in defaults, as today.
- **Program floors** are copied to `program_floors`.
- **Role limits and capacity.** Every role's current `limit` and `capacity` are copied to `projects.<id>.role_limits.<role>` and `role_capacity.<role>`, for every project and role. That includes 1s and 0s, so no project's admission changes.
- **Legacy values** are never changed. A value that only breaks a combination rule is extracted as it is and reported as `combination_warning`.

New projects created after the cutover inherit `defaults`, and their roles get the built-in limit until the admin lists them (decided 2).

**Step 2: publish the file, recoverably.** The store is still pre-cutover throughout this step.

| State found | Action |
|---|---|
| No file | Write a temporary file, fsync it, validate it, rename it into place, then fsync the root directory. |
| A file whose bytes equal the regenerated extraction | Adopt it. This covers a crash after the rename. |
| A file with any other bytes, on any attempt | Refuse `admin_settings_conflict`, with `data.path`, `data.found_sha256`, `data.expected_sha256` and `data.expected_path`. The regenerated file is written beside it as `admin-settings.expected.json`. Next step: move the found file aside, rename `admin-settings.expected.json` to `admin-settings.json`, and rerun `controller migrate`. Migration completes only with the regenerated file. Any customisation wanted from the old file is applied after the cutover, by editing the file and restarting. |

The format step's journal record gains `admin_settings_sha256`. It is committed atomically with Step 3, as the format step is today (`internal/storage/migration.go:257`). Nothing is removed from the store until the file is in place.

**Step 3: convert the store** (a store format step numbered after missions B and C; one transaction):
- **Policies.** Every retained policy revision is converted to a stored export of version 3, which has no `expiry`, `roles[].limit` or `roles[].capacity`. The old v1 and v2 decoders live only in the migration's frozen package (`internal/storage/migrate/frozen.go`), so the live reader accepts version 3 only.
- **`project_digest`** is recomputed without them. No stored approval field depends on it, because staleness is judged at publish against the request's freshly compiled export (`internal/governance/publish.go:19`, `:89`).
- **Digest semantics.**
  - Version 3 keeps today's semantic version rule: an acknowledgement digest uses version 1 when no exceptions or programs take part, and 2 when they do (`internal/governance/exceptions.go:62-72`, `internal/governance/digest.go:33`).
  - The role entry hashed in both published role digests and effective acknowledgement digests is the **published role** without `limit` and `capacity`.
  - Because `limit` and `capacity` leave the hashed entry, role digests and effective acknowledgement digests change.
- **Acknowledgement remap.**
  1. For every session and base with a stored acknowledgement, the step computes the old effective digest from the pre-cutover policy and the new one from the converted policy.
  2. An acknowledgement equal to the old digest is rewritten to the new one. Only `limit`, `capacity` and `expiry` left, so the instructions acknowledged are identical.
  3. An acknowledgement that was already stale stays stale.
  4. Pending join intents that present an old digest get the new one, and their stored acknowledgement choices, which embed the digest in a runnable command (`internal/membership/choices.go:65`), are regenerated in the same transaction. Otherwise the pending read returns the stored choices unchanged (`internal/membership/join.go:390`) and the command fails the digest check (`internal/membership/acknowledge.go:93`). Notice bodies, which are history, are still not rewritten.
- **Programs.** Floors are dropped, and each program digest is recomputed without them (`internal/governance/programs.go:25`). Program acknowledgements are remapped by the same rule (`internal/membership/standing.go:116`).
- **Outstanding notices.** Their bodies are not rewritten. A notice whose embedded acknowledgement command (`internal/messaging/instruction.go:28`) carries an old digest is refused if run, as any superseded notice is today, and the refusal returns the exact current `governance acknowledge` command.
- **Sessions.** Each live session gets `presented_lease_seconds`, from its project's lease value at the cutover.

**Step 4: snapshot and restore** (decided 11).
- **Which snapshots carry settings** depends on the store format, not the release. A snapshot of a pre-cutover store, including the migration's own safety snapshot taken before any step (`internal/storage/migrate/migrate.go:106`), has no settings and restores through staging (below). A snapshot of a cut-over store must carry the pair.
- **Manifests.** Every snapshot of a cut-over store records `admin_settings: {sha256, size}`. The snapshot's identity and retry key cover the store bytes and the settings bytes together (`internal/storage/migrate/snapshot.go:77`).
  - A snapshot taken by a running controller copies the bytes it **loaded**, not the file on disk, so it captures the settings the bus actually ran with.
  - An offline snapshot copies the file.
- **Restore.** `controller restore` checks both digests and binds its confirmation to the pair (`internal/install/restore.go:156`). It publishes the store and the settings file together, replacing the root's current file, and keeps restore's existing credential and reset guarantees.
- **Pre-cutover snapshots** have no `admin_settings` member, by the rule above. Restore accepts them through a staging path: it opens the snapshot with the frozen definitions, then runs this migration's Steps 1 to 3 in staging (`internal/install/restore.go:82` today refuses every non-current format). It then publishes the converted store and the extracted file together, replacing the root's current file. The restored bus starts on the settings derived from that snapshot's own policies, with no `admin_settings_missing`.

**Step 5: exports and configure after the cutover.** The order of checks on `governance plan` and `governance publish` (`internal/api/pipeline.go:104`, `internal/governance/publish.go:42`):
1. Authorization, then JSON syntax and duplicate members, as today.
2. **The admin-member check.** An export containing `expiry`, any `roles[].limit` or any `roles[].capacity` (any version), or an export of version 1 or 2, is refused `admin_setting_in_export`, which is added to the catalogue and to the CLI's accepted codes. Its `data` gives:
   - every obsolete member, by JSON pointer;
   - `required_version: 3`;
   - the conversion command. The server receives export bytes, not a file name (`internal/cli/grammar.go:230`), so the **CLI** completes the command from the `--export-file` path it was given: `agent-bus governance convert-export --export-file <path> --out <path minus extension>.v3.json`.
3. The version-3 shape check.
4. Approval. A repaired version-3 export whose project approval predates the cutover is refused `approval_stale`, as today, with the full next step `agent-bus governance plan --project <P> --export-file <G>`.

**`program configure`** with `floors` is refused `admin_setting_in_export`, with pointer `/floors`. The repair is to delete `/floors`. The request envelope stays version 1 (`internal/governance/shapes.go:98`).

**The local generator** (decided 12) is `agent-bus governance convert-export --export-file <F> --out <G>`, an operator command in this repository.
- **Input:** a governance export of version 1, 2 or 3, which includes the spec-kitty charter export.
- **Process:** a local command with no bearer and no HTTP. It validates the input, then drops `expiry`, `roles[].limit` and `roles[].capacity`, sets `schema_version` to 3 and writes `<G>`.
- **Output:** `{dropped: [pointers], out}`. A refusal names the input pointer.
- **Leftover values:** with `--root <root>`, it compares each dropped value with that root's admin file and prints the pointers that differ. Without `--root`, or when the file can't be read, it reports the comparison as `unchecked`. It never writes the admin file.

**Step 6: contracts**, which change together under one lead-allocated freeze row.
- **Schemas.**
  - `common.schema.json`: `expiry` stays for the presented policy only; `role_policy` and the published role entry lose `limit` and `capacity`, and the session-facing role views keep the effective values. The advisory capacity workflow (`internal/messaging/capacity.go`) names the admin as the one who changes capacity.
  - Governance export version 3, and the stored policy schema, which accepts version 3 only.
  - The `governance.plan` and `governance.publish` requests.
  - The `program.configure` request and program projections.
  - Snapshot manifest (`admin_settings`), the migration journal record (`admin_settings_sha256`), the session record (`presented_lease_seconds`) and the acknowledgement (mint) response, which gains `expiry`.
  - `controller.status` (`admin_settings`, warnings).
  - Response schemas for `controller settings check`, `controller settings init`, `controller configure` and `governance convert-export`.
  - The new `local/admin-settings.schema.json`.
- **Catalogue and CLI.** The codes `admin_settings_invalid`, `admin_settings_missing`, `admin_settings_conflict`, `admin_setting_in_export` and `role_owner_ambiguous`, each also added to the CLI's accepted codes.
- **Fixtures.** They publish shortened timers through policy today (`docs/design/slice-1-contracts/README.md:272`). They will write an admin settings file before controller start instead, and the frozen expectations of those timers (`internal/contracttest/gates/frozen_fields_test.go:1718`) move with them.
- **Vectors.**
  - Changed: `gov-export-v1-digest`, `gov-timer-only-republish`, `program-floors`, the commitment-ladder set, `lead-absent`, the `lx-*` lease set, `attach-readiness-timing`, `hc-hosted-preflight`, and slice-5's restore and retention vectors.
  - New: acknowledgement remap (current stays current, stale stays stale, pending choices regenerated); mint presenting changed timers; restoring a pre-cutover snapshot; lowered-limit continuation; `role_owner_ambiguous`; migration crash at each Step 2 state.
  - Old exports stay as migration and refusal inputs only.
- **Freeze rows amended.** OI-39, CR-3, D9, D89, D95, D103 and D104.

## Directive 6 split

| Step | Deterministic: the bus decides and returns it | Judgment: who decides |
|---|---|---|
| Edit | Every validation failure, by JSON pointer and reason, plus each project's effective values and their sources; references reported as `unchecked` when the store is locked | The admin chooses the values |
| Start | Load, or refuse with the exact code and next step; status shows the live file's digest and any unmatched overrides | None |
| Apply | One projection each for expiry and role limits, used by every path; the timer-by-timer activation rules; each session's presented lease length; occupancy-adding versus continuing admissions; the commitment-owner constraint | None |
| Migrate | Deterministic extraction, with coupled leaves as a tuple; recovery for each publish state; version-3 conversion; acknowledgement remap; pre-cutover restore through staging | The admin settles an `admin_settings_conflict` by keeping one file |
| Old exports | Refusal on plan and publish, naming every member and the exact `convert-export` command | None: the operator runs the named command |
| Authority | Which commands are admin, and which slot each command uses | Kent decides when to split the credential |

Agents never see the file or its commands. The only admin values they see are the effective ones a session is already given: the presented `expiry` and the effective role limit.

## Decided 2026-12-21

Kent decided questions 1 to 12 of the first revision, and the lead decided 13 (Kent, 2026-12-21, relayed by the lead in m-lpx36d546eqj8zpbdd9qim77x9). The numbers below are the original question numbers.

1. Seat-machine settings (mission C) stay code constants.
2. Bus-wide `defaults` with per-project overrides kept. Quality posture is project-level (2026-11-25). New projects inherit `defaults`.
3. Program floors move to the admin file.
4. `identity issue/revoke/list` and `autostart enable/disable` are admin commands.
5. A restart applies a change. There is no live reload.
6. A missing file refuses start, and install writes the defaults.
7. **Role limits become admin settings in the admin file.** Role definitions, grants and instructions stay project policy, as team rules.
8. A shortened value doesn't cut deadlines already stored.
9. Safety limits (auth lockout, execution budgets) stay constants.
10. Unmatched overrides are ignored and reported.
11. A restore brings back the snapshot's settings.
12. The version-3 export change is made in a local generator, not upstream.

13. **Role open-work capacity moves to the admin file with the limit** (the lead's decision, 2026-12-21, m-86lmm854obxokve6xbjmzxrfg6). The lead's reason: Kent ruled role limits to be admin settings because they are capacity, and `roles[].capacity` is the same kind of operating setting.

## Review record

Both rounds were run by Codex `gpt-6.1-sol` at xhigh effort, read-only, on 2026-12-21, cross-vendor from the author (Claude Opus 5.5). The lead then ordered a narrowed round 3 on the round-2 fixes. **The round-3 fixes are unreviewed.** By the lead's ruling (2026-12-21, m-720nzg8jwhv6zrxmafjxa0726c) there is no round 4: the admin-settings mission's post-plan Codex review owns them, and starts with them, reviewed against a real plan.

| Round | Verdict | Main findings | Dispositions |
|---|---|---|---|
| 1 (first draft) | REJECT: 14 blockers, 3 notes | Stored digest name; digest semantics; program digests; stored format; extraction coordination; effective values; snapshots; activation; required header; unmatched references; credential path; diagnostics; refusal path; contract closure | All folded. Round 2 rated 5 resolved and 9 partly or not resolved; those are covered in the next row. |
| 2 (after Kent's decisions) | REJECT: 10 blockers, 7 notes | B1 acknowledgement remap; B2 snapshots of settings never applied; B3 pre-cutover restore; B4 publish crash window; B5 lease grace without durable state; B6 invented inherited combinations; B7 commitment owner after limit changes; B8 lowered-limit continuation; B9 refusal precedence; B10 configure modes. N1 validator shape; N2 generator entry point; N3 credential exceptions; N4 registry-wide surface test; N6 capacity rationale; N7 lean | **B1** effective-digest remap per session and base, notices refused with the current command. **B2** loaded bytes and manifest pairing. **B3** staging restore through the migration. **B4** state table with deterministic regeneration. **B5** `presented_lease_seconds`. **B6** coupled tuple, combinations as warnings. **B7** `role_owner_ambiguous` and `admin_settings_constrained`. **B8** occupancy-adding versus continuing admissions. **B9** explicit order, `program configure` keeps version 1. **B10** three configure modes and `settings init`. **N1–N4, N6** folded. **N7**: the speculative Admin Op is cut. N5 needed no change. |
| 3 (round-2 fixes only, narrowed) | REJECT: 4 blockers, 3 notes. Rated 9 of the 16 round-2 fixes resolved and 7 partly. | 1 pending choices embed the old digest; 2 the migration's own safety snapshot has no settings; 3 the mint starts a lease without presenting new timers; 4 `seatSlot` still compares against the limit. Notes: conflict recovery, `role_owner_ambiguous` recovery, `convert-export` paths and comparison input | **1** choices regenerated with the remap. **2** settings carried by cut-over stores only. **3** the mint response presents `expiry` and records the length. **4** retained slots skip the comparison. Notes: only the regenerated file finishes migration; predicates reported separately, with `--owner-seat`; the CLI builds the command, and `--root` selects the comparison, else `unchecked`. |
