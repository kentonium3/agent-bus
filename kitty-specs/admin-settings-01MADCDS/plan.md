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
- With no value (offline reset, unit tests), lookups give the built-in defaults. Only `Run` requires the file.
- Presented timers keep today's shape. The eight required members are always present. An optional one appears only when the file sets it.

### AD-2 Admission: who is checked against the limit
One membership function answers "does this admission add occupancy?". It is false only when the session is counted by `occupiedSlots` at that moment.
- **Not counted:** new joins, offers, mints, new seat reservations, and mission B's resume of a rule-retired session. These are checked against the effective limit.
- **Counted:** live, away and gone holders. These skip the comparison, in seat resume and in launch-bound rejoin.
- Every over-limit refusal carries `limit`, `occupancy` and `source`.
- While a role owns active commitments, additions are held at 1. The membership function gets that fact through an injected lookup, as the lead hook does.
- `commitment.create` for a role reads the unheld limit and refuses `role_owner_ambiguous`, which replaces `role_not_unique`.

### AD-3 A differing file at migration is renamed aside (lead decision 1)
Nothing reads the file before the cutover, so it has no authority there. Migration publishes the derived file. If a different one exists, it is first renamed to `admin-settings.superseded-<sha12>.json`, and the result reports both paths. It is never deleted. An identical file is adopted.
- This covers a default file from `configure`, a leftover from a rolled-back upgrade, and a crash after publishing.

### AD-4 Leases: never shorten, always renew on replay (lead decision 2)
No session field is added. These paths keep the later of the stored and the new deadline: ordinary read, successful write, refresh, work operations, `wake.configure`, hosted renewal and the restart floor. The deliberate shortening at a confirmed seat stop stays.
- A replayed `session.refresh` or continuity join renews the lease in the same transaction that presents the current timers.
- The restart floor grants the larger of the effective lease and 90 seconds.
- **Accepted rare case:** a client whose old heartbeat is above 90 seconds, after the lease is lowered, can lapse once at a restart. Under mission B it goes away and returns in place on its next call.
- **Test:** one test per path above, each failing without the guard.

### AD-5 The acknowledgement response is unchanged (lead decision 3)
A timer can change between a join and its acknowledgement only through a restart in between. The wake listener refreshes when it adopts the session and takes the current timers from that reply.
- **Accepted rare case:** a hosted seat reports readiness on the interval from its join until its next renewal.
- **Review:** the post-plan review tests this decision specifically.

### AD-6 Who writes the file
| Writer | When | Behaviour |
|---|---|---|
| `controller configure`, new root | Before `endpoint.json`, which stays the completion marker | Writes the complete defaults |
| `controller configure`, existing root | - | Never touches the file |
| `controller settings init` | File absent, store at format 7, no restore marker | Writes the complete defaults, create-only |
| `controller migrate` | Store below format 7 | AD-3 |
| `controller restore` | AD-7 | Replaces the file with the snapshot's |

All five use one encoder, so equal values give equal bytes.

### AD-7 Restore replaces two files behind a marker
Order: back up both live files; write `admin-settings.json.next` durably; replace `store.db`; replace `admin-settings.json`; replace the operator bearer; remove the marker.
- While the marker exists, start, `settings init` and `migrate` refuse `state_conflict` and name the restore command. This closes the case where a new store starts with old settings.
- An error before the store is replaced removes the marker. A rerun completes the restore.
- The confirmation binds the store and settings digests. For a pre-cutover snapshot it binds the source snapshot's hash, because converted bytes differ on each run.
- A pre-cutover snapshot is migrated in an owner-only staging directory inside the root, by the same steps as `controller migrate`. The journal rows name the source snapshot, not the staging path.

### AD-8 Migration step 6 to 7
The step gains an optional publish hook that runs inside its transaction before any change. Extraction reads the format 6 rows, publishes the file (AD-3), then the conversion runs and commits. Catalogued refusals pass through instead of becoming `state_conflict`, and `install apply` reports them.
- **Converted:** `governance/policies`, `governance/roles`, `governance/programs`, and `digest` plus `notified_digest` in `membership/acknowledgements`.
- **Preserved:** each record's revision, generation and timestamps. Bytes are written directly, as step 4 does. Restamping a policy's generation could re-enable grants that a restore disabled.
- **Digest version:** stored version 3 maps explicitly to digest version 1 or 2, so live exceptions stay in the digest.
- **Remap:** old and new effective digests are computed at the cutover and at each exception's expiry. A stored digest equal to any old one becomes the matching new one. Any other stays, and is stale as before.
- **Frozen copies:** the migration package keeps the old shapes and the old digest computation.
- **Repo list:** mission C's list is carried through and stays in the approval digest.

### AD-9 Pending joins are untouched (lead decision 4)
The next read presents the current digest and command.
- **Accepted rare case:** an agent that runs the old command is answered with the read command and needs one extra step.

### AD-10 Start, check and restart
- Missing and invalid files refuse with exit 2, which stops `systemd` retries. The refusal is also written to the service log, because Windows captures no output.
- A store below format 7 refuses `migration_required` first, as today, and now carries the exact `controller migrate` command.
- `controller start --restart` validates the file before it stops the running controller. An invalid file leaves the controller running.
- `unsafe_mode` gives the exact repair command for the OS, because some editors replace a file with a wider mode.

### AD-11 Exports and program configuration
- A check on the parsed body runs before the shape check on `governance.plan`, `governance.publish` and `program.configure`. It lists every obsolete member by pointer.
- The server's refusal carries no conversion command, since it never sees a file name. The CLI adds it from `--export-file`, shell-quoted. A command over the 300-character limit goes in `data.command`.
- The converter is `agent-bus governance convert --export-file <F> --out <G> [--root <R>]`. Operation names can't contain a hyphen.
- A publish that committed before the cutover and is retried after it is refused, not replayed. The operator reads the current policy with `governance inspect`.

### AD-12 Surface classes
- Every registry entry has a class: `everyday`, `operator` or `admin`. `controller.status` is `operator` and is also listed in the admin help.
- `agent-bus --help` lists everyday and operator commands. `agent-bus --help admin` lists admin commands.
- The test matches every admin command's full path and dotted operation, and every setting name as a whole token, against the skill text, the MCP tool list with its schemas, and the default help. The names come from the registry and the settings package. There is no exemption list.
- Bare words such as "limit" and "capacity" aren't setting names, so `--limit` and "limit 1" pass.
- MCP schemas embed the whole catalogue, so new catalogue text names no admin command or setting. Commands are supplied at runtime.

### AD-13 Vector fixtures
The vector runner writes the settings file where it starts the controller, from a fixture value that defaults to the base timer set. This adds no steps, so pinned step counts hold. Old binaries get no file. Vectors that change timers midway edit the file and restart.

## Directive 6 split

| Step | The bus decides and returns | A person decides |
|---|---|---|
| Edit | Every validation failure by pointer and reason; effective values with sources; warnings; `unchecked` when the store is locked | The admin chooses values |
| Start and restart | Load or refuse, with the exact command; restart validates first | Nothing |
| Apply | One value for every reader; which admissions add occupancy; the hold at 1; the never-shorten guard | Nothing |
| Migrate | Extraction, rename aside, conversion, remap | Nothing. The admin may later copy values from a renamed file |
| Restore | Marker, order, resume, staging | The admin confirms the digest |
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
internal/storage/migrate/   step 6 to 7, publish hook, frozen shapes and digests; snapshot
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
- **Risks**: `seat_start.go` and `choices.go` change in three other missions.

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
- **Risks**: crash points between the replacements. The live identity epoch must still be read when the live store is pre-cutover.

### IC-10 — Surface classes and help
- **Purpose**: enforce Kent's boundary across the whole registry.
- **Relevant requirements**: FR-026, FR-027, NFR-004, C-001
- **Affected surfaces**: `internal/cli` (commands, help, grammar), `internal/wake`
- **Sequencing/depends-on**: IC-02 for setting names, IC-07 for the floors removed from `program.status`
- **Risks**: missions B and C add commands, and each needs a class at rebase.

## Sequencing with sibling missions

- **Rebase point:** after mission C merges. The lead set this order. IC-02 and the classes in IC-10 don't depend on it and can start earlier.
- **Blocked until then:** IC-04, IC-05, IC-08 and IC-09.
- **At rebase:** keep every side's entries in the closed lists, then regenerate pins, counts and budgets once.

## Review plan

- **Post-plan:** Codex `gpt-6.2-astra` at xhigh, read-only. It starts with the four round-3 fixes: AD-9 replaces the first, AD-7 covers the second, AD-5 replaces the third and gets its own test, and AD-2 covers the fourth.
- **Work packages:** Fable 5.2 implements, Opus 5.5 as fallback. Codex reviews at high.
- **Post-merge:** Codex reviews the whole diff at xhigh.
- Models used are recorded with each review.
