# Implementation Plan: Admin settings file and admin role

**Branch**: `kitty/mission-admin-settings-01MADCDS` | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: `spec.md`, `research.md`, and the merged design `docs/design/admin-settings.md` at `080b8822`

**Branch contract**: work happens on the mission branch, lands on `feat/admin-settings`, then goes to `main` in one PR that the lead merges.

## Summary

Timers, thresholds, program floors, role limits and role capacities move from project policy and `program configure` into `<bus root>/admin-settings.json`. The controller validates the file once at start and serves every reader from one immutable value. Store format step 6 to 7 extracts the file from the current policies and converts stored policies to export version 3. Snapshots carry the settings. Every command gets a surface class, and a test keeps admin commands and setting names off everyday surfaces.

The design is the base. The decisions below complete or replace it where the code showed a gap. AD-3, AD-4, AD-5 and AD-9 are lead decisions (m-awc1jmzlhg0wshr7m8aysqhl03).

## Technical Context

**Language/Version**: Go 1.27
**Primary Dependencies**: Go standard library and the modules already linked. No dependency is added.
**Storage**: bbolt store (`store.db`), one new format step; one JSON file in the bus root
**Testing**: `go test`; contract vectors through `internal/buildgate/vectorgate`; restore, migration and install rehearsals in `internal/e2e`
**Target Platform**: Linux, macOS and Windows
**Project Type**: single Go module (`cmd/`, `internal/`, `docs/design/`)
**Performance Goals**: settings are read once at start; lookups are in memory and add no store reads
**Constraints**: owner-only file; no live reload; no new credential, bearer bit or server operation; package size budgets in `internal/buildgate`
**Scale/Scope**: 14 timers and thresholds, 2 program floors, 2 values per role; 74 registered commands plus 3 new; about 200 vectors or fixtures affected

## Charter Check

| Principle | How the plan meets it |
|---|---|
| P1 Deterministic core | See "Directive 6 split". No agent-facing step is added. |
| P2 Contracts first | IC-01 lands schemas, codes and vectors before the behaviour. |
| P3 One writer | The admin edits the file. Only configure, `settings init`, migrate and restore write it, each only in the case named in AD-6. |
| P5 Idempotent | Migration reruns converge (AD-3). Restore reruns complete (AD-7). |
| P6 Honest results | Store checks report `unchecked` while the store is locked. Every refusal has a catalogued code and an exact command. |
| P8 Small surfaces | One package, one value, three lookups. |
| P11 Least privilege | Owner-only file. No credential change. |
| P15 Fix forward | One direction, no dual reader. Old formats are read only by the migration, restore and converter. |
| P16 Deletion | The expiry, floors, limit and capacity members and the use-site defaults are removed. |

**Result**: pass, with no violations to justify.

## Architecture decisions

### AD-1 One settings value, injected into governance
`internal/adminsettings` parses, validates, encodes and resolves the file. It imports only `contract`, `core` and `platform`. `api.Run` loads the file after the service log opens and before `wire`, and passes the value to governance.
- Governance serves timers, floors, limits and capacities from it, so the interfaces of membership, messaging, manager and roster don't change.
- Values resolve at each lookup. A project created after start gets `defaults` without a restart.
- Limit and capacity are applied **after** the acknowledgement digest is computed. An admin edit must not make an acknowledgement stale.
- Governance `Role`, `Roles` and `ProjectRoles` read the policy independently, so each has its own test that it returns the configured values.
- With no value (offline reset, unit tests), lookups give the built-in defaults. Only `Run` requires the file.
- Presented timers keep today's shape. The eight required members are always present. An optional one appears only when the file sets it.

### AD-2 Admission: one occupancy calculation
One membership function answers "does this admission add a holder, and is there room?". Every admission path uses it.
- **Occupancy** is the sessions counted by `occupiedSlots`, plus each outstanding reservation that would add a holder, counted once. That includes a reservation to resume a rule-retired session. At redemption the caller's own reservation is excluded.
- **A reservation's claim expires:** it counts only until the launch deadline. After that the seat keeps its reservation and launch evidence, as today, but no longer holds capacity. A late redemption that is still permitted is checked, in its own transaction, against current holders and unexpired claims. Without this, one launch that never binds would block the whole role. Only the slot hold lapses: the reservation still counts as outstanding for conversation uniqueness (mission C's `state_conflict` rule).
- **Late redemption with no room:** refused `state_conflict` with `reason: "role_full"`, the seat, `limit`, `occupancy` and `source`, and the command `agent-bus seat status --seat <S>`. Today it is a bare `state_conflict`. The refusal changes nothing, so the same launch can be redeemed once a slot is free.
- **Today:** only `seatSlot` counts reservations, so an ordinary join can take a reserved slot.
- **Skips the comparison:** an admission whose session is already counted (live, away or gone), once its binding is verified.
- **Is compared:** new joins, offers, mints, new seat reservations, and mission B's resume of a rule-retired session, both when it is reserved and when it is redeemed. Mission B's `not_member` / `session_retired` refusal, resume window and conversation guard are kept for that resume. A role that has left the policy counts as full.
- Every other over-limit refusal carries `limit`, `occupancy` and `source`.
- While a role owns active commitments, paused ones included, additions are held at 1. The function gets that fact through an injected lookup, as the lead hook does.
- `commitment.create` for a role reads the unheld limit and the list of actual holders, not reservations. It refuses `role_owner_ambiguous`, which replaces `role_not_unique`.

### AD-3 A differing file at migration is renamed aside (lead decision 1)
Nothing reads the file before the cutover, so it has no authority there. Migration publishes the derived file. A different one is first moved to `admin-settings.superseded-<sha12>.json`, and the result reports both paths. It is never deleted.
- **No overwrite:** the move is create-only. If that name exists with the same bytes it is reused; with other bytes, the next free suffix is used.
- **Reported on every run:** migrate lists every superseded file in the root, so a rerun after a crash still reports it. `install apply` passes the list on.
- An identical file is adopted only after its owner-only mode is checked.
- **Extraction:** each project's thresholds are taken before program floors are applied, so a floor is never baked into a project. The unscoped join deadline stays the built-in 1,800 seconds even when every project agrees on another value.
- This covers a default file from `configure`, a leftover from a rolled-back upgrade, and a crash after publishing.

### AD-4 Leases: never shorten a stored deadline (lead decision 2)
No session field is added. These paths keep the later of the stored and the new deadline: ordinary read, successful write, refresh, work operations, `wake.configure`, hosted renewal and the restart floor. The deliberate shortening at a confirmed seat stop stays, and so do departure and mission B's away rules.
- **Replays:** a replayed `session.refresh` or continuity join renews only after the receipt's session is verified as the caller's current live binding at the same incarnation. It returns the actual deadline. Otherwise it renews nothing and keeps the saved session and deadline, with the current timers shown as today (D103). An exact `seat.renew` replay stays non-extending (D81).
- **Restart floor:** the larger of the effective lease and 90 seconds.
- **Accepted gap (lead, m-l4cjphuh55osc6obhmbqwpoema):** a client that only makes ordinary calls doesn't learn new timers. If the lease is lowered below its calling pace, it lapses and can repeat until it refreshes or rejoins. Under mission B it returns in place on its next call within the 72-hour hold. Each lapse can alert the lead and pause its commitments. An attached listener learns the new timers at its next successful refresh. The warnings show the risk; they can't tell which client will lapse. `settings check` and `controller status` warn `short_lease` for an effective lease below 90 seconds (reason `ordinary_clients`) or below 45 seconds (reason `hosted_tick`: the 30-second maintenance tick plus half).
- **Test:** one test per path above, each failing without the guard, plus a replay from an old incarnation that renews nothing.

### AD-5 The acknowledgement response is unchanged (lead decision 3)
A timer can change between a join and its acknowledgement only through a restart in between.
- **Attended listeners**, terminal and attended seats included, refresh when they adopt the session and take the current timers from that reply.
- **Hosted attach** uses the timers already present in the channel confirmation reply, which it ignores today, for its readiness report. This closes the wrong-readiness window without changing the acknowledgement.
- **Accepted rare case, CLI-only:** the session can lapse if the new lease is shorter than the pace it cached at its join.
- **Accepted rare case, hosted:** a new seat can lapse if its lease is shorter than the shared maintenance scan's current interval. That is 30 seconds at first, but an existing seat with a longer heartbeat can stretch it, so a 90-second lease can be affected with no warning. The seat recovers through its own next call or a rejoin, not through the scan. This exists today and is tracked in agent-bus#271.

### AD-6 Who writes the file
| Writer | When | Behaviour |
|---|---|---|
| `controller configure`, new root | Before `endpoint.json`, which stays the completion marker | Writes the complete defaults |
| `controller configure`, existing root | - | Never touches the file |
| `controller settings init` | File absent, store at format 7, no pending restore | Writes the complete defaults, create-only |
| `controller migrate` | Store below format 7 | AD-3 |
| `controller restore` | AD-7 | Replaces the file with the snapshot's |

All but restore use one encoder, so equal values give equal bytes. Restore writes the snapshot's verified bytes exactly.

### AD-7 Restore replaces two files behind a durable record
One owner-only record with its own closed schema, `restore.pending.json`, describes a restore from the moment it is confirmed. It holds the source snapshot's hash, the digests of the original live store and settings (or that one was absent), the backup paths, and the staged store, settings and bearer with their digests. The staged files live in an owner-only directory in the root.

| Point | State | What a rerun does |
|---|---|---|
| Staging, or writing the record | The live files are untouched | Reads the record under the root lock first. If none was published, discards the stage and starts again |
| Record durable, store not replaced | The live files are untouched | Resumes from the pinned stage |
| Store replaced | New store, old settings or bearer | Finishes settings, then bearer, from the stage |
| All replaced, record present | A complete set | Verifies the three live files against the record, then clears it. Doesn't reset or rotate the bearer again |
| Stage damaged | Any of the above after the record is durable | Refuses `confirmation_required`. With the confirmation, rebuilds a complete set from the verified snapshot and the original backups, keeping the original epoch and join intents, and replaces the record in one step |

- **Resume, not restart:** a rerun continues the recorded restore and needs no new confirmation. Naming another snapshot is refused, and the pending restore stays intact.
- **Order:** backups, staged files and their directories are synced before the record is published. The record is removed and its directory synced before the stage is discarded.
- While the record exists, start (including a direct `controller run`), `settings init`, `migrate` and `controller compact` refuse `state_conflict` with the exact restore command, snapshot name included. This check runs under the root lock, before any store format, missing store or settings check.
- Cleanup reads the published state, since a rename can succeed before its directory sync reports an error.
- **Confirmation** binds the source snapshot's hash, its settings digest if any, and the live store and settings, with absence stated explicitly.
- **Pre-cutover snapshot:** its original bytes are verified by its own format, then a staged copy is migrated by the same steps as `controller migrate`. The journal rows name the source snapshot.
- **Snapshot with settings:** the verified bytes are restored exactly, not re-encoded.
- **Pre-cutover or absent live store:** the live store is inspected with its own frozen format, so its identity epoch and its prior join intents both reach the reset. Absent and unreadable are different states. Only files that exist are backed up.

### AD-8 Migration step 6 to 7
Migrate publishes the file once, from the format 6 view, under the root lock it already holds, immediately before the 6 to 7 transform. The transform stays a pure store step. A file published before a failed transform is adopted or superseded by the rerun (AD-3). Catalogued refusals pass through instead of becoming `state_conflict`, and `install apply` reports them.
- **Converted:** `governance/policies`, `governance/roles`, `governance/programs`, and `digest` plus `notified_digest` in `membership/acknowledgements`.
- **Preserved:** each record's revision, generation and timestamps. Bytes are written directly, as step 4 does. Restamping a policy's generation could re-enable grants that a restore disabled.
- **Digest version:** stored version 3 maps explicitly to digest version 1 or 2, so live exceptions stay in the digest.
- **Project acknowledgements:** old and new effective digests are computed per role and base at the cutover and at each exception's expiry, with the last-restore generation check. A stored digest equal to an old one becomes the matching new one.
- **Program acknowledgements:** the new program digest input carries an explicit format tag. Without it, dropping floors could recreate the digest of an earlier floorless version, and a stale acknowledgement would become current. Only acknowledgements that were current are translated. Later `program.configure` calls use the same tagged input.
- **Frozen copies:** the migration package keeps the old shapes and the old digest computations.
- **Repo list:** mission C's list is carried through, in the approval digest only.

### AD-9 Pending joins are untouched (lead decision 4)
The next read presents the current digest and command.
- **Accepted rare case:** an agent that runs the old command needs one extra read.
- Every digest-mismatch refusal gives a usable next command: the join read for a pending join, the current acknowledgement command for a joined session, and an authenticated re-read for a redeemed hosted launch. Hosted attach uses its saved launch proof to read the same pending intent again, shows the replacement instructions, acknowledges them and finishes, instead of exiting. Today some of these are a bare `state_conflict`. Saved receipts are not rewritten.

### AD-10 Start, check and restart
- Missing and invalid files refuse with exit 2, which stops `systemd` retries. The service log is opened before the store, so format and settings refusals both reach it. Windows captures no other output.
- With no restore pending (AD-7), a store below format 7 refuses `migration_required` first, as today, and now carries the exact `controller migrate` command.
- `controller start` validates the file before any path that stops a running controller. That covers `--restart` and a changed service definition. An invalid file leaves the controller running.
- `unsafe_mode` gives the exact repair command for the OS, because some editors replace a file with a wider mode. Other failures are repaired by editing the listed members, then checking again.

### AD-11 Exports and program configuration
- A check on the parsed body runs before the shape check on `governance.plan`, `governance.publish` and `program.configure`. It lists every obsolete member by pointer.
- The server's refusal carries no conversion command, since it never sees a file name. The CLI adds it from `--export-file`, shell-quoted. A command over the 300-character limit goes in `data.command`.
- The converter is `agent-bus governance convert --export-file <F> --out <G> [--root <R>]`. Operation names can't contain a hyphen.
- A publish that committed before the cutover and is retried after it is refused, not replayed. `governance status --project <P>` shows the published revision and approval digest. A retry by `--attempt` has no file name, so its refusal names the converter without a path.
- A converted export whose approval predates the cutover is refused `approval_stale` with `agent-bus governance plan --export-file <G>`. The design's `--project` option doesn't exist on that command.

### AD-12 Surface classes
- Every registry entry has a class: `everyday`, `operator` or `admin`. `controller.status` is `operator` and is also listed in the admin help.
- `agent-bus --help` lists everyday and operator commands. `agent-bus --help admin` lists admin commands.
- The test matches every admin command's full path and dotted operation, and every setting name as a whole token, against the skill text, the MCP tool list with its schemas, the default help, and the options and description of every everyday command. The names come from the registry and the settings package, and option names are normalized first, so `--heartbeat-seconds` matches `heartbeat_seconds`. There is no exemption list.
- The capacity commands' help stops pointing at project policy.
- Bare words such as "limit" and "capacity" aren't setting names, so `--limit` and "limit 1" pass.
- MCP schemas embed the whole catalogue, so new catalogue text names no admin command or setting. Commands are supplied at runtime.

### AD-13 Vector fixtures
The vector runner writes the settings file once per scratch root, before the first start, from a fixture value that defaults to the base timer set. A restart never rewrites it, so an edit or a restore under test survives. This adds no steps, so pinned step counts hold. Old binaries get no file. Vectors that change timers midway edit the file and restart. The timer-only republish vector loses its premise and is rewritten with its frozen expectation.

## Directive 6 split

| Step | The bus decides and returns | A person decides |
|---|---|---|
| Edit | Every validation failure by pointer and reason; effective values with sources; warnings; `unchecked` when the store is locked | The admin chooses values |
| Start and restart | Load or refuse, with the exact command; restart validates first | Nothing |
| Apply | One value for every reader; which admissions add occupancy; the hold at 1; the never-shorten guard | Nothing |
| Migrate | Extraction, rename aside, conversion, remap | Nothing. The admin may later copy values from a renamed file |
| Restore | Record, order, resume, staging | The admin confirms the digest |
| Old exports | Every obsolete member and the exact command | Nothing. The operator runs the command |
| Authority | The class of each command | Kent decides when to split the credential |

**Agent-facing steps:** none are added. Agents see three more members in an over-limit refusal, an estimated 20 tokens. They never see the file or its commands.

## Project Structure

### Documentation (this mission)

```
kitty-specs/admin-settings-01MADCDS/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/surfaces.md
└── tasks.md            # from /spec-kitty.tasks
```

### Source Code (repository root)

```
internal/adminsettings/     new: file shape, validation, encoding, effective values
internal/governance/        settings injection, export v3, digests, obsolete-member check, floors
internal/membership/        admission rule, lease guard, replay renewal, refusal data
internal/messaging/, internal/manager/, internal/roster/   use-site defaults removed; owner check
internal/storage/migrate/   step 6 to 7, settings publish, frozen shapes and digests; snapshot
internal/install/           configure, settings init and check, restore, restart validation, apply report
internal/api/               load at start, wiring, pre-shape check, snapshot bytes
internal/status/            settings block in controller.status
internal/cli/               surface classes, help, converter command, accepted codes
internal/wake/              surface test
internal/contracttest/, internal/buildgate/, docs/design/   contracts, vectors, pins, D112
```

**Structure Decision**: one new package. Everything else changes where it lives today.

## Implementation Concern Map

### IC-01 — Contracts and decision row
- **Purpose**: land the schemas, codes, D112 and vector changes that the other concerns build against.
- **Relevant requirements**: FR-028, NFR-006, C-007
- **Affected surfaces**: `docs/design/slice-*-contracts/`, `internal/contract`, `internal/contracttest`
- **Sequencing/depends-on**: none
- **Risks**: pins, counts and size budgets are shared with missions B and C. One owner regenerates them.

### IC-02 — Settings file package
- **Purpose**: parse, validate, encode and resolve the file.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004, NFR-005
- **Affected surfaces**: `internal/adminsettings`, `internal/buildgate`
- **Sequencing/depends-on**: IC-01
- **Risks**: complete failure lists need their own walker, because `contract.Decode` stops at the first failure.

### IC-03 — One source for every reader
- **Purpose**: serve timers, floors, limits and capacities from the settings value.
- **Relevant requirements**: FR-009, FR-010, FR-011
- **Affected surfaces**: `internal/governance`, `internal/api/wire.go`, `internal/messaging`, `internal/manager`, `internal/roster`
- **Sequencing/depends-on**: IC-02
- **Risks**: overlaying a limit before hashing would make acknowledgements stale.

### IC-04 — Lease guard and replay renewal
- **Purpose**: keep sessions alive across a timer change.
- **Relevant requirements**: FR-011, FR-012
- **Affected surfaces**: `internal/membership` (renew, wake, hosted_renew, floor, sessions, join)
- **Sequencing/depends-on**: IC-03; mission B's WP04
- **Risks**: mission B rewrites the same renewal paths.

### IC-05 — Admission and role-owned commitments
- **Purpose**: apply limits to additions only, and keep role ownership unambiguous.
- **Relevant requirements**: FR-014, FR-015, FR-016
- **Affected surfaces**: `internal/membership` (join, choices, offer, acknowledge, seat_start), `internal/manager/commitments.go`
- **Sequencing/depends-on**: IC-03; missions B and C, and D6 foundations' menu function
- **Risks**: `seat_start.go` and `choices.go` change in three other missions. Counting reservations everywhere changes a rule that missions B and C rely on, so both are told at rebase.

### IC-06 — Controller commands and status
- **Purpose**: create, check, load and report the file.
- **Relevant requirements**: FR-005, FR-006, FR-007, FR-008
- **Affected surfaces**: `internal/install`, `internal/api/run.go`, `internal/status`, `internal/cli`
- **Sequencing/depends-on**: IC-02, IC-03
- **Risks**: tests that build a root by hand need the file.

### IC-07 — Export version 3, floors and converter
- **Purpose**: remove admin settings from exports and program configuration.
- **Relevant requirements**: FR-019, FR-023, FR-024, FR-025
- **Affected surfaces**: `internal/governance`, `internal/api/pipeline.go`, `internal/cli`, `cmd/agent-bus`
- **Sequencing/depends-on**: IC-03; mission C's repo list
- **Risks**: `cli` can't import `governance`, so the converter is injected from `cmd/agent-bus`.

### IC-08 — Migration
- **Purpose**: move an existing store over with no change in behaviour.
- **Relevant requirements**: FR-017, FR-018, FR-019, FR-020, NFR-001, NFR-002, NFR-003
- **Affected surfaces**: `internal/storage`, `internal/storage/migrate`, `internal/install` apply report
- **Sequencing/depends-on**: IC-02, IC-07; formats 5 and 6
- **Risks**: this is the only one-way step. It needs crash tests at each publish state and stores with exceptions, programs and a past restore.

### IC-09 — Snapshot and restore
- **Purpose**: keep the store and its settings together.
- **Relevant requirements**: FR-021, FR-022
- **Affected surfaces**: `internal/storage/migrate/snapshot*.go`, `internal/install/restore.go`, `internal/status/snapshot.go`, `internal/cli/client.go`
- **Sequencing/depends-on**: IC-06, IC-08
- **Risks**: crash points between the replacements, each with its own rehearsal. The staged bearer is a secret and stays owner-only.

### IC-10 — Surface classes and help
- **Purpose**: enforce Kent's boundary across the whole registry.
- **Relevant requirements**: FR-026, FR-027, NFR-004, C-001
- **Affected surfaces**: `internal/cli` (commands, help, grammar), `internal/wake`
- **Sequencing/depends-on**: IC-02 for setting names. The MCP part of the test lands with IC-07, which removes the floors from `program.status`
- **Risks**: missions B and C add commands, and each needs a class at rebase.

## Sequencing with sibling missions

- **Rebase point:** after mission C merges. The lead set this order. IC-02 and the classes in IC-10 don't depend on it and can start earlier.
- **Blocked until then:** IC-04, IC-05, IC-08 and IC-09.
- **At rebase:** keep every side's entries in the closed lists, then regenerate pins, counts and budgets once.

## Review plan

- **Post-plan, round 1 (2026-12-21, at `312ca7a9`):** REJECT, 7 blockers and 8 notes. Dispositions are in research R-12.
- **Post-plan, round 2 (2026-12-21, at `0abf75bf`, fixes only):** REJECT, 2 blockers. Dispositions are in research R-13. The lead accepted the fixes without a third round (m-6iuorenwnt906z77g0hdye0wee).
- **Condition of that acceptance:** the Codex review briefs for the AD-2 and AD-7 work packages each name their round 2 blocker as the first check, and AD-7 has a crash rehearsal for every row of its recovery table.
- **Post-plan scope:** Codex `gpt-6.2-astra` at xhigh, read-only. It starts with the four round-3 fixes: AD-9 replaces the first, AD-7 covers the second, AD-5 replaces the third and gets its own test, and AD-2 covers the fourth.
- **Work packages:** Fable 5.2 implements, Opus 5.5 as fallback. Codex reviews at high.
- **Post-merge:** Codex reviews the whole diff at xhigh.
- Models used are recorded with each review.
