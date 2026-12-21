# Admin settings and the admin role

Status: design proposal for #252, 2026-12-21, revised after one read-only Codex review (findings and dispositions at the end). No code. The questions near the end are Kent's to decide; each proposal below that depends on one names it.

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
| Program floors (`commitment_unresponsive_windows`, `lead_absent_seconds`) | `program configure`, optional, 1–100 and 1–31,536,000 (`internal/governance/shapes.go:92-120`) | Controller; highest floor wins (`internal/governance/programs.go:76-88`) | This design (question 3) |
| Away hold 72 h, resume window 7 d | Mission B constants | Controller | Mission B |
| Declared-wait caps | #114 part 2 constants | Controller | #114 part 2 |
| Inbox and program long-poll cap, 60 s | Constants (`internal/messaging/read.go:15`, `program_read.go:15`) | Controller | Stay constants: a wire-contract bound, not tuning |
| Notification channels, quiet hours | Not built (#114 Q5, Q9) | Controller | Those decisions |
| Seats root, consent poll, autostart endpoint wait | Mission C constants | **Seat machine (client)** | Question 1 |
| Auth lockout (5 failures, 15 min); execution budgets (launcher 45 s, service 20 s, PowerShell 60 s) | Constants (`internal/identity/lockout.go:29-32`, `internal/platform/powershell.go:15`) | Controller and client | Stay constants: proposed, question 9 |
| Client response timeout | `client.json` | Client | Stays a client setting |
| Role limits and capacity | Project policy (`roles[].limit`, `capacity`) | Controller | Stay in project policy: team rules (#232), question 7 |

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
  "projects": { "<project-id>": { "session_lease_seconds": 120 } },
  "program_floors": { "<program-id>": { "lead_absent_seconds": 900 } }
}
```

- **Required members.** `schema_version` (exactly 1) and `hat`, which must equal `endpoint.json`'s hat.
- **Optional settings.** Every settings leaf in `defaults`, and every leaf in a `projects.<id>` or `program_floors.<id>` entry, is optional.
- **Inheritance, per leaf.** A project's effective value is its `projects` leaf if set, else the `defaults` leaf if set, else the built-in default. The built-in defaults are the values in the inventory. That includes the commitment defaults now chosen at the use site, so after the cutover there is no "0 means unset".
- **Bounds.** Each leaf has today's policy bounds. After overrides, the effective set for each project must also satisfy `heartbeat_seconds < session_lease_seconds` and `observation_interval_seconds <= heartbeat_seconds`.
- **Groups.** There are no empty reserved groups. Mission B, #114 part 2 and the notification decisions each add their group, and remove their constant, in the same release.
- **Versioning.** A new optional leaf or group keeps version 1. A rename, a removal or a unit change is version 2, converted once by `controller migrate`, with no dual reader (charter P15).

### Validation and diagnostics

The file has its own validator, `adminsettings.Validate`. It doesn't rely on `contract.Decode`, because that decoder's errors name the containing object, not the member (`internal/contract/decode.go:74`, `internal/contract/shape.go:91`).

The validator decodes with `json.Decoder` token by token. For each failure it reports the JSON pointer of the offending member, and it collects every failure rather than stopping at the first.

| Reason | Meaning |
|---|---|
| `unreadable` | Can't open or read the file (permissions, I/O). |
| `unsafe_mode` | The file is not owner-only. |
| `syntax` | Not valid JSON. |
| `duplicate_member` | The same member appears twice. |
| `case_folded_member` | A member differs from a known one only by case. |
| `unknown_member` | Not a known member. |
| `missing_member` | `schema_version` or `hat` is absent. |
| `wrong_type` | `data.expected` gives the type. |
| `out_of_bounds` | `data.bounds` gives the range. |
| `version_unsupported` | `schema_version` isn't one this build reads. |
| `hat_mismatch` | `hat` differs from `endpoint.json`. |
| `combination_invalid` | `data.rule` names the broken rule, and the pointer names the project. |

Each failure is reported under one catalogued code, `admin_settings_invalid`, which is added to the CLI's closed accepted-code list (`internal/cli/client.go:169`). The next step is `agent-bus controller settings check --root <root>`.

### File states at start

**After this release, the file is required.**
- `controller configure`, which already writes `endpoint.json` at install, also writes a complete `admin-settings.json` containing the built-in defaults.
- The migration (below) writes the file for existing buses.
- So an absent file at start is never silently read as defaults (question 6).

| Condition | Controller behaviour |
|---|---|
| Valid file | Starts. `controller status` shows `admin_settings: {path, sha256, schema_version}`. |
| Invalid file | Refuses to start with `admin_settings_invalid`, listing every failure. |
| Absent file | Refuses to start with `admin_settings_missing`. The next step is `controller migrate --root <root>` for a pre-cutover store, or `controller configure --root <root> --admin-defaults` for a store that is already cut over. |
| Override naming a project or program that doesn't exist | Starts. The override is ignored and listed under `admin_settings_unmatched` in `controller status`. There is one rule for every cause (never existed, removed, or restored from an older snapshot), because the store keeps no removal history (`internal/governance/policies.go:144`). Question 10: should this be fatal instead? |

**`controller settings check --root <root>`** is a local command with no bearer and no HTTP.
- It runs the validator and prints each project's effective values with their source (`built_in`, `defaults` or `projects`).
- Project and program ids are checked against the store only when the store's lock is free (`internal/storage/lock.go:42`).
- While the controller is running, the command reports the references as `unchecked` and says so in its result. It never reports an unchecked reference as valid or as invalid.

### Activation: when a change takes effect

The controller reads the file once at start, into one immutable `AdminSettings` value. It then serves one projection, `EffectiveExpiry(project)`, that replaces the expiry returned by governance `Current`, `Expiry` and `EffectivePolicy` (`internal/governance/policies.go:53-62`, `:149-151`, `internal/governance/exceptions.go:69-72`).

Every path that presents expiry gets it from that projection, so the wire shape and the client cache shape (`internal/cli/policycache.go:31-45`) don't change:
- join, continuity, replayed and refreshed responses (D103);
- hosted renewal (`internal/membership/hosted_renew.go:53-66`);
- hosted continuity attach (`internal/cli/hosted_attach_integration.go:157-190`).

Client policy caches are never a migration source.

A change applies after `agent-bus controller start --root <root> --restart`. What a restart changes, timer by timer:

| Timer | Effect of a change after restart |
|---|---|
| Lease, heartbeat, observation | A new value applies at each session's next refresh. The controller computes lease expiry from the old lease length or the new one, whichever is longer, until each session's first refresh after the restart. That way a shortened lease can't expire a client still on its cached heartbeat (`internal/wake/timers.go:75`). The restart floor (`internal/membership/floor.go:11`) is unchanged. |
| Retirement, join intent, launch join | Deadlines already stored keep their stored value (`internal/membership/expiry.go:67`). New deadlines use the new value. |
| Not-begun stall | Indexed deadlines keep theirs. New deliveries use the new value. |
| Inactive stall | Applies when the existing deadline next fires (`internal/messaging/inactive.go:41`). |
| Commitment ladder and floors | Recalculated from the current value at each evaluation (`internal/manager/ladder.go:56`), so it applies at once. |

Question 8 asks whether a shortened value should also cut deadlines that are already stored. The proposal is no, so a change never expires anything earlier than it was promised.

### What stays where

- **Admin file:** all 14 `expiry` leaves, and program floors (question 3).
- **Project policy:** roles, role limits and capacity, lead, grants, approvals, instructions and the repo list (#232).
- **`program configure`:** keeps `projects`, `directives` and `role_filter`.
- **Constants:** the long-poll cap, auth lockout and execution budgets (question 9).
- **Seat machine:** mission C's client-side constants (question 1).

## Surfaces and the admin role

### Everyday-surface boundary

An explicit allowlist defines everyday surfaces. A test fails if an admin setting or admin command appears on any of them:
- the `/agent-bus` skill text (`internal/install/skills/`);
- the MCP tool list (`internal/wake/tools.go`);
- the agent-facing CLI commands that the skill names.

Admin commands are registered with an `admin` group flag. Root help lists them only under `agent-bus help admin`, not in the default listing (`internal/cli/help.go:12`).

### Command classification (today)

| Admin | Operator |
|---|---|
| install, upgrade, `controller run/start/stop/configure/migrate/restore/compact/snapshot`, `controller settings check`, editing `admin-settings.json` | `governance plan/publish` (team rules), `project configure --approve-intent` |
| `identity issue/revoke/list`, `autostart enable/disable` (question 4) | `program configure` (projects, directives, role filter) |
| | `seat.*`, `session.stop`, seat questions and restart, `commitment.pause/resume` |
| `controller.status` (read; both) | `controller.status` (read; both) |

Today this is a classification only. Every admin Op keeps `Bearers: Operator`, because no Admin bearer kind exists yet.

### How a separate admin credential slots in later

These steps are additive. No existing command name, flag, store record or file format changes shape.

1. **Server.**
   - The closed credential kind enum (`internal/identity/shapes.go:48`) gains `admin`, which resolves to a new `op.Admin` bearer bit (`internal/api/op/op.go:12-18`).
   - Each admin Op's mask becomes `Admin|Operator`. That is a mask change, not a route change (`internal/api/pipeline.go:267-274`).
   - When Kent turns the separation on, a later release drops `Operator` from those masks.
2. **Client.**
   - `bearers.json` gains an optional `admin` slot beside `operator` (`internal/cli/bearers.go:13`); adding an optional member doesn't change the format's version.
   - `install` gains `--admin-credential-file` beside the operator bearer file option (`internal/cli/commands.go:149`).
   - Selection rule: a command in the `admin` group uses the `admin` slot when it's present, and the `operator` slot otherwise. Operator commands always use `operator`.
3. **Settings without a file editor.** An Admin-only Op validates with the same validator and replaces the file atomically. The controller still reads the file at start, so the file stays the one source.
4. **Built now:** only the classification, the `admin` group flag and the selection rule's documentation. No bearer bit, no credential kind and no Op (#252's interim rule).

## Migration from charter-sourced values

One release and one direction. `controller migrate` does all of it offline, under the existing store lock and journal (`internal/install/health.go:124`). This changes #243's shipped contract (D104), as the inventory comment says.

**Step 1: extract the settings.** For each project's current policy, compute the **effective** value of every leaf the way today's use sites do: absent or 0 commitment members become their defaults, and so on. Then:
- `defaults` gets a leaf's value when every project's effective value agrees. Otherwise `defaults` gets the built-in default, and each differing project gets a `projects` entry.
- Unscoped behaviour (no project) uses the built-in defaults, as today.
- Program floors are copied to `program_floors`.

New projects created after the cutover inherit `defaults` (question 2).

**Step 2: publish the file safely.**
1. Write the file to a temporary file in the root, fsync it, validate it with the validator, then rename it into place.
2. Record its SHA-256 in the migration journal.
3. A rerun that finds a file with the journalled digest continues. A file with any other content refuses with `admin_settings_conflict`. Nothing is deleted from the store until the file is in place and verified.

**Step 3: convert the store** (a store format step numbered after missions B and C):
- **Policies.** Every retained policy revision is converted to a stored export of version 3, which has no `expiry`. The old v1 and v2 decoders live only in the migration's frozen package (`internal/storage/migrate/frozen.go`), so the live reader accepts version 3 only.
- **`project_digest`.** It is recomputed without `expiry` in the same write. No stored approval field depends on it, because staleness is judged at publish time against the request's freshly compiled export (`internal/governance/publish.go:19`, `:89`). An outstanding publish **plan** made before the cutover no longer matches at publish, and is refused `approval_stale`, with the next step `governance plan`.
- **Acknowledgement digests.** Version 3's role and acknowledgement digest formulas are defined to use the semantic version value **2**, not the transport version. Version 2 conditions exceptions and programs on `Version == 2` (`internal/governance/digest.go:33`, `internal/governance/exceptions.go:62`), and this keeps every current acknowledgement current. A vector pins that a v2 policy and its v3 conversion give identical role and acknowledgement digests, with and without exceptions.
- **Programs.** Floors are dropped and each program digest is recomputed without them (`internal/governance/programs.go:25`). In the same transaction, every program acknowledgement that matched the old digest is rewritten to the new one. Only floors changed, so the instructions acknowledged are identical. An acknowledgement that was already stale stays stale (`internal/membership/standing.go:116`).

**Step 4: snapshot and restore.**
- **Before the step.** The step takes the usual pre-migration snapshot of the store.
- **New snapshots.** From this release, every snapshot also copies `admin-settings.json` and records its digest in the manifest (`internal/storage/migrate/snapshot.go:61`).
- **Restore.** `controller restore` restores the file with the store, so the bus returns to the settings it ran with at that time (question 11).
- **Older snapshots.** Restoring a pre-cutover snapshot puts the store back to its pre-cutover format. The next start then refuses with `admin_settings_missing` and names `controller migrate`, never defaults.

**Step 5: exports and configure after the cutover.**
- **Exports.** `governance plan` and `governance publish` check an export for admin members **before** the generic shape check (`internal/api/pipeline.go:104`, `internal/governance/publish.go:42`). An export containing `expiry` (any version), or a version-1 or version-2 export, is refused `admin_setting_in_export`, which is added to the catalogue and to the CLI's accepted codes. Its `data` gives:
  - every obsolete member, by JSON pointer;
  - `required_version: 3`;
  - the exact repair: delete those members and set `schema_version` to 3.
- **`program configure`** with `floors` is refused the same way.
- **The charter export generator** must emit version 3 (question 12).

**Step 6: contracts, which change together under one lead-allocated freeze row.**
- **Schemas.**
  - `common.schema.json`: `expiry` stays for the presented policy only.
  - Governance export version 3.
  - The stored policy schema, which accepts version 3 only.
  - `governance.plan` and `governance.publish` requests.
  - The `program.configure` request and program projections.
  - The new `local/admin-settings.schema.json`.
- **Catalogue and CLI.** The codes `admin_settings_invalid`, `admin_settings_missing`, `admin_settings_conflict` and `admin_setting_in_export`, each also added to the CLI's accepted codes.
- **Fixtures.** They publish shortened timers through policy today (`docs/design/slice-1-contracts/README.md:272`). They will write an admin settings file before controller start instead, and the frozen expectations of those timers (`internal/contracttest/gates/frozen_fields_test.go:1718`) move with them.
- **Vectors.** `gov-export-v1-digest`, `gov-timer-only-republish`, `program-floors`, the commitment-ladder set, `lead-absent`, the `lx-*` lease set, `attach-readiness-timing`, `hc-hosted-preflight`, and slice-5's restore and retention vectors. Old exports stay as migration and refusal inputs only.
- **Freeze rows amended.** OI-39, CR-3, D9, D89, D95, D103 and D104.

## Directive 6 split

| Step | Deterministic: the bus decides and returns it | Judgment: who decides |
|---|---|---|
| Edit | Every validation failure, by JSON pointer and reason, plus each project's effective values and their sources; references reported as `unchecked` when the store is locked | The admin chooses the values |
| Start | Load, or refuse with the exact code and next step; status shows the live file's digest and any unmatched overrides | None |
| Apply | One projection for every path; the timer-by-timer activation rules; the longer-lease grace | None |
| Migrate | Effective-value extraction; safe publishing and journalling of the file; version-3 conversion; program acknowledgement rewrite; snapshot pairing | None |
| Old exports | Refusal on plan and publish, naming every member and the exact repair | The operator edits the export once |
| Authority | Which commands are admin, and which slot each command uses | Kent decides when to split the credential |

Agents never see the file, its commands or its values, beyond the presented `expiry` they already receive.

## Open questions for Kent

1. **Client-side settings.** Should mission C's seat-machine constants (seats root, consent poll, autostart endpoint wait) stay constants, get a second client-side file, or be served by the controller?
2. **New projects.** Do new projects inherit `defaults`, as proposed? Or keep per-project overrides at all, versus bus-wide only?
3. **Program floors.** Move them to the admin file, as proposed, or keep them in `program configure` as a program decision?
4. **Admin or operator.** Are `identity issue/revoke/list` and `autostart enable/disable` admin commands, as proposed?
5. **Reload.** Is a restart to apply a change acceptable, as proposed, or is live reload needed?
6. **Missing file.** Should an absent file refuse to start, as proposed, with install writing the defaults? Or should a missing file mean built-in defaults?
7. **Role limits.** Do role limits and capacity stay in project policy, as team rules?
8. **Shortening.** Should a shortened value also cut deadlines already stored? The proposal is no.
9. **Safety limits.** Should the auth lockout and the execution budgets stay constants, outside the admin file, as proposed?
10. **Unmatched overrides.** Ignore and report them, as proposed, or refuse to start?
11. **Restore.** Should a restore bring back the settings recorded in the snapshot, as proposed, or keep the current file?
12. **Charter export.** Is the version-3 export change made upstream in spec-kitty's charter export, or in a local generator?

## Review record

Codex `gpt-6.1-sol` reviewed the first draft at xhigh effort, read-only, on 2026-12-21, cross-vendor from the author (Claude Opus 5.5). Its verdict was **REJECT**, with 14 blockers and 3 notes. All are folded in above:
- the stored digest is `project_digest`, and plan invalidation is described;
- version 3 uses the version-2 semantic digest;
- program digests and acknowledgements are migrated;
- stored policies are converted to version 3, with old decoders in the migration only;
- extraction is coordinated inside `controller migrate`;
- extraction compares effective values;
- the settings file is paired with snapshots;
- activation is given timer by timer, with a grace for shortened leases;
- `schema_version` and `hat` are required;
- there is one rule for unmatched references, and `unchecked` while the store is locked;
- the client slot and the install flag give the credential path;
- a dedicated validator lists every failure;
- refusals happen at plan and publish, with the exact repair;
- the contract closure is complete, including CLI codes and fixtures;
- one projection serves every expiry path;
- the inventory is listed leaf by leaf;
- the everyday-surface allowlist is enforced by a test and `help admin`;
- empty groups, the UI detail and the size table are cut.

New Kent questions came from this review: 8 (shortening), 9 (safety limits), 10 (unmatched overrides) and 11 (restore).
