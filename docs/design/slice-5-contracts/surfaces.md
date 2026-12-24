# Slice-5 contract surfaces

## The envelope in slice 5

Use the [slice-1 envelope](../slice-1-contracts/surfaces.md#the-envelope-in-slice-1)
and the catalogue entries in [this package](catalogue.json). Slice-5 operation
schemas define refusal data as a superset of `common#refusal_data`, including the
snapshot roles below. A borrowed operation is checked against the shared
envelope schema and its vector's concrete body.

## Transport

| Operation | Route | Bearer kind | Keyed | `ok` status |
|---|---|---|---|---|
| `controller.status` | `GET /v1/controller/status` | operator | no | 200 |
| `controller.snapshot` | `POST /v1/controller/snapshot` | operator | no | 200 |

The operator status page is `GET /`. Its successful response is HTTP 200 with
a plain HTML body.

## The request pipeline

Follow the [slice-1 request pipeline](../slice-1-contracts/surfaces.md#the-request-pipeline)
in the same order. Status and the page read in a read transaction.
`controller.snapshot` is an `Outside` operation. Authorize it in a short read
transaction, close that transaction, then take the snapshot through the store
snapshot seam outside any write transaction. Status reads and snapshots make
no changes to the live store themselves. Authentication may commit a
lockout-counter clear, which advances the store generation. A concurrent
writer can advance generation independently.

## Controller status

`agent-bus controller status --root R [--family F] [--after ID] [--limit N]` uses the
status route. The GET has no body. The optional query fields are `family` (a
registered `bucket/family` name), `after` (an exclusive record id cursor), and
`limit` (a decimal integer 1 through 100). Both `after` and `limit` require
`family`. Pages follow storage key order (sequence order for `messaging/messages`),
with complete and stable traversal under the cursor. The default page size is 100
when `limit` is absent. Pages contain at most 100 items, and return a nullable
continuation id in `next`.

| Result section | Members and source |
|---|---|
| `server` | `version`, `started_at`, `ready` |
| `store` | `format`, `binary_format`, `generation`, `file_bytes`, `last_reopen_ms` for the last complete strict open |
| `components` | One entry per heartbeat component with `component`, `at` (nullable), `interval_ms`, `state`, `code` (nullable) |
| `counters` | Names mapped to non-negative integer counts |
| `families` | Every registered family exactly once, with `name`, `owner`, `kind` (`record` or `index`), `records` and `read` |
| `retention` | One entry per rule with `rule`, `age_seconds`, `last_run` (nullable) and `deleted` |
| `migrations` | The projected migration journal rows described under [Controller migrate](#controller-migrate) |
| `sessions` | Counts for `idle`, `working`, `away`, `gone`, `left` and `retired` |
| `stalled_pending` | Groups with `session`, `project`, `role`, `count` and `oldest` |
| `records` | Present for an accepted `family` query. `items` contains common-field record metadata and `next` is the cursor. |

The result contains no filesystem path, hash, raw key, record value or message
body. Index families and `storage/retry_keys` expose counts only. An unknown
family returns `not_found`. A malformed query returns `request_invalid`.
Requesting a listing for an index family or `storage/retry_keys` also returns
`request_invalid`, with `member` set to `family`.

### Family reads

`families[].read` is the operation in the second column. Record families also
support metadata paging with `controller.status`, subject to the exclusions
stated above. The built-in storage families are registered by the store in
addition to the families supplied by `migrate.Families()`.

| Registered family | Read | Projection |
|---|---|---|
| `governance/approvals` | `controller.status` | Metadata |
| `governance/policies` | `controller.status` | Metadata |
| `governance/policy_current` | `controller.status` | Count only |
| `governance/projects` | `controller.status` | Metadata |
| `governance/roles` | `controller.status` | Metadata |
| `identity/credential_by_hash` | `controller.status` | Count only |
| `identity/credentials` | `controller.status` | Metadata |
| `identity/registration_keys` | `controller.status` | Metadata |
| `manager/alerts` | `controller.status` | Metadata |
| `manager/commitments` | `commitment.read` | Commitments with each owner's live session |
| `manager/lead_absence` | `controller.status` | Metadata |
| `manager/operator_steps` | `controller.status` | Metadata |
| `manager/signals` | `signal.status` | External signal records, one per signal type |
| `manager/waits` | `wait.list` | Declared waits on commitments and request deliveries |
| `membership/acknowledgements` | `controller.status` | Metadata |
| `membership/agents` | `controller.status` | Metadata |
| `membership/deadlines` | `controller.status` | Count only |
| `membership/join_intents` | `controller.status` | Metadata |
| `membership/seats` | `controller.status` | Metadata |
| `membership/session_by_conversation` | `controller.status` | Count only |
| `membership/sessions` | `session.status` | Session status |
| `messaging/capacity` | `capacity.read` | Capacity proposals and effective capacity |
| `messaging/cursors` | `controller.status` | Metadata |
| `messaging/deadlines` | `controller.status` | Count only |
| `messaging/deliveries` | `message.delivery` | Delivery state |
| `messaging/inbox` | `controller.status` | Count only |
| `messaging/message_ids` | `controller.status` | Count only |
| `messaging/messages` | `message.read` | Message read |
| `messaging/obligations` | `work.read` | Open work |
| `status/counters` | `controller.status` | Counter values |
| `status/observations` | `controller.status` | Metadata |
| `storage/meta` | `controller.status` | Store summary |
| `storage/migrations` | `controller.status` | Journal projection |
| `storage/retry_keys` | `controller.status` | Count only |

### Status page

Authenticate and authorize before rendering. An invalid or missing bearer
gets opaque HTTP 401 `unauthenticated` with `WWW-Authenticate`. A valid
bearer of another kind gets HTTP 403 `forbidden`, with `capability` set to
`operator`. Success renders the same result as `controller.status` in a plain
HTML document, with the same limits on exposed data.

## Heartbeats and counters

A heartbeat records a component's last completed work and its outcome. It
lives in process memory (CR-S5-2).

| Component | Work observed | Interval |
|---|---|---|
| `api` | In-process `health.ready` read | 30 s |
| `sweeper` | Completed manager sweep | 250 ms |
| `maintenance` | Completed maintenance pass | 30 s |

A component is first observed at the end of its first unit of work; `maintenance` is first observed no earlier than the first retention pass, 5 s after ready.

State is `unknown` before the first observation, `stale` when the last
observation is older than three intervals, `failing` for a current failure,
and `fresh` for a current success.

Counters are `server.starts`, `requests.<status>` for `ok`, `refused` and
`uncertain`, `codes.<code>`, `retention.<rule>`, `snapshots.taken`, and
`beats.<component>.failures`. Counters persist in `status/counters` by
flushing during transactions that already write. A counter flush alone never
advances generation.

On graceful shutdown, publish unflushed increments durably to the owner-only
`<root>/counters.carry.json` with a random batch id. The next start loads the
batch in memory. The first write transaction adds its counts, writes marker
`carry.<batch>` with value 1 and removes any older carry marker in the same
transaction. Remove the file after commit. If a start finds the batch's
marker already committed, remove the file without applying its increments
again. An older reader keeps known counters, drops unknown counter names and
logs only their count in a `status` warning with event
`carry_unknown_counters` (CR-3, kentonium3/agent-bus#38).

## Structured logs

CR-S5-5 assigns `controller run` stderr to the structured stream. Each line
is one JSON object defined by `urn:agent-bus:contract:local.log-line:1`. Its
required members are `schema_version` (1), `at` (RFC 3339 UTC), `level`
(`info`, `warn`, `error`), `component`, and `event`. Optional members are
`operation`, `status`, `code`, `rule`, `duration_ms`, `count` and
`generation`. The last three are numeric.

Components are `api`, `sweeper`, `maintenance`, `storage` and `status`.
Events are `start`, `ready`, `request`, `rule_applied`, `retention_run`,
`snapshot`, `beat_failed`, `transport_error`, `request_panic`,
`carry_unknown_counters` and `shutdown`.
Operations, statuses, codes and rules come from their registered sets. The
logger substitutes `unregistered` for an unregistered component, event,
operation, code or rule. No secret, retry key, request value or path may
appear in a line.

Emit a `request` line and count its status and code for each request
outcome, including early refusals and panics. Emit `transport_error` and
`request_panic` on their corresponding paths. After a write commits, emit
`rule_applied` once per distinct rule recorded by the transaction. Emit a
`retention_run` line after a retention deletion commits.

## Retention

An ended session is `left` or `retired`. An `away` session is not ended
(D109), so nothing of it is eligible. The first retention pass runs 5 s
after ready, and subsequent passes run every 600 s. Age is a strict
threshold. A record exactly at its threshold survives.

| Rule | Eligible deletion | Age |
|---|---|---|
| `superseded_observation` | An ended session's observation and its exact committed receipt, deleted together | 7 days after the observation's `received_at` |
| `replay_receipt` | A committed `observation.report` receipt whose observation is no longer stored or was never stored, with an ended-session scope identified by matching its receipt hash | 24 h after `committed_at` |
| `settled_reservation` | A committed `session.refresh` receipt whose `data.session.id` names an ended session. D81 adds `seat.renew` receipts under the same rule. See [D81](../slice-1-contracts/freeze.md#phase-5-contract-changes-slice-2) for the amendment. | 7 days after `committed_at` |

For each rule, collect candidates, recheck eligibility, delete and increment
`retention.<rule>` by the number deleted in the same write transaction.
Skip the write if nothing qualifies. Retain the receipt of a stored
observation while it exists, except when the pair is deleted by
`superseded_observation`. Keep receipts belonging to `idle`, `working`, `away`
and `gone` sessions, `in_progress` receipts, and receipts with surviving effects
(sends, assignments, finishes, acknowledgements, joins, leaves, removals,
registrations and revocations). Keep `seat:` observations and receipts with
scope whose principal cannot be determined from the stored hash.

## Controller snapshot

`agent-bus controller snapshot --root R` invokes the operator-only POST with the
unkeyed body `{"schema_version":1}`. The server takes a consistent store
copy through `SnapshotStore`. Under `<root>/snapshots/`, publish the
owner-only database `store-f<format>-g<generation>-<hash12>.db` before
publishing its corresponding `<name>.manifest.json`, where `<name>` is the
full database basename. The manifest contains `format_version`, `generation`,
`last_sequence`, `sha256`, `taken_at`, `hat` and `origin`. Return the
basename and manifest in `ok` data, and count the successful snapshot under
`snapshots.taken`. Repeating the operation with identical bytes returns the
existing manifest. An unsafe snapshots directory returns HTTP 409
`state_conflict` with `role` `snapshot_directory`.

From store format 7 a snapshot is three owner-only files, because it carries
settings with the store (D112). The third file,
`admin-settings-<settings sha256>.json`, holds the settings bytes exactly. For
a running controller they are the bytes it loaded at start, never the file as
it is now on disk, so the snapshot holds the settings the store ran on. For a
stopped store they are the root's file, which must be valid; that file can
include an edit that was never loaded. The
manifest has one more member, `admin_settings`, with the `sha256` and `size`
of those bytes. The order of publication is the database, then the settings
file, then the manifest, so no manifest names bytes that are not there. The
settings file is named by its own digest: snapshots that carry equal bytes
share it, and an existing one is never replaced or removed. A crash can leave
a settings file that no snapshot uses; it does no harm.

`<hash12>` is 12 lowercase hex characters. Below format 7 they are the first
12 of the manifest's `sha256`. From format 7 they are the first 12 of the
SHA-256 of this input: the manifest's `sha256`, one newline (`0x0A`), and
`admin_settings.sha256`, both as 64 lowercase hex characters and with nothing
after the second. So the same store bytes with other settings give another
snapshot under its own name, and "identical bytes" above means the store and
the settings together. A reader verifies the settings bytes against the
manifest's digest and size; a format 7 snapshot without them is invalid, and a
manifest below format 7 with the member is invalid.

## Controller restore

`agent-bus controller restore --root P --snapshot NAME [--confirm DIGEST]`
runs locally with the server stopped. Restore holds the non-blocking
`LockRoot` through validation, confirmation and publication. A successful
command exits 0.

A restore replaces three live files as one set: `store.db`,
`admin-settings.json` and `operator.bearer`. Once confirmed, it is recorded in
the owner-only file `restore.pending.json` in the root before any of them is
replaced, and that record stays until all three are in place.

| Check, in order | Failure code | Refusal data |
|---|---|---|
| Root is not an owner-only directory | `unsafe_location` | `role` `root` |
| Root lock is held by another opener | `busy` | `retry_after_seconds` 1 |
| `restore.pending.json` exists and cannot be read as an owner-only file, or is not exactly its shape | `internal_error` | None. Nothing is removed or replaced. |
| `restore.pending.json` names another snapshot | `state_conflict` | `pending` `restore`, and the restore command with the recorded snapshot name. The pending restore stays intact. |
| Snapshot name fails the plain-basename check or is absent | `not_found` | None. The name is never echoed. |
| Snapshot or snapshots directory fails the owner-only check | `unsafe_location` | `role` `snapshot` |
| Manifest is missing or invalid | `record_corrupt` | `role` `snapshot_manifest` |
| `endpoint.json` in the root cannot be read as an owner-only file | `unsafe_location` | `role` `root` |
| Manifest hat or origin differs from the root endpoint | `state_conflict` | `member` `hat` or `origin` |
| Manifest format is newer than the binary's | `migration_required` | `from_version` |
| The snapshot's settings file is absent or differs from the manifest's digest or size | `record_corrupt` | `role` `snapshot`, `member` `sha256` |
| Staged bytes differ from the manifest hash | `record_corrupt` | `role` `snapshot`, `member` `sha256` |
| Strictly opened staged store differs from the manifest | `record_corrupt` | `role` `snapshot`, `member` `format_version`, `generation`, `last_sequence`, `hat` or `origin`, as applicable |
| Live `store.db` exists and cannot be opened as an owner-only file | `internal_error` | None |
| Live `admin-settings.json` exists and is not a readable regular file | `internal_error` | None |
| Confirmation is absent or differs | `confirmation_required` | `expected_digest` |
| The next identity epoch would exceed the maximum JSON safe integer | `internal_error` | None |

With a record that names the same snapshot, the checks from the snapshot name
onward do not run: the command finishes the recorded restore (see "Rerun"
below).

A snapshot whose manifest states an older format is restored. Its staged copy
is opened with the definitions of its own format for the comparison with the
manifest, and then brought to the binary's format in the stage with the steps
of `controller migrate`. A manifest from format 7 on carries the settings the
snapshot ran with, and those bytes are staged as they are. Below format 7 the
manifest carries none, and the migration in the stage derives the settings
from the staged store.

Compute `expected_digest` under the lock as lowercase hex SHA-256 of the
UTF-8 JSON array, with no spaces, of these four values in this order:

1. the manifest's `sha256`;
2. the manifest's `admin_settings.sha256`;
3. the SHA-256 of live `store.db`;
4. the SHA-256 of live `admin-settings.json`.

Each is a string of 64 lowercase hex characters, or JSON `null` when it is
absent: `["<1>","<2>","<3>","<4>"]`, for example `["<1>",null,"<3>",null]`.
Value 2 is `null` exactly when the manifest has no `admin_settings` member,
which is the case below format 7. Value 3 is `null` when the root has no
`store.db`; an unreadable store still has the digest of its bytes. Value 4 is
`null` when the root has no `admin-settings.json`. A refusal up to and
including the confirmation leaves live `store.db`, `admin-settings.json` and
`operator.bearer` byte-for-byte unchanged.

Restore performs an identity epoch reset in one transaction on the staged
store. The epoch and the join intents of the store being replaced are read
from its backup, so a rebuilt stage starts from the same ones. A backup at an
older format is read through a private migrated copy in the stage. Read the
live epoch from `storage/meta` even if other live records are unreadable. Set
the epoch to `max(readable live epoch, snapshot epoch) + 1` and retain that
baseline if reset retries after corrupt live join intents. If no live epoch
was read, because the backup's bytes are not a readable store or because the
root had no `store.db`, use the snapshot epoch plus one and report
`data.identity_epoch_fallback: true` in the restore result (otherwise the
member is absent). Only content that is not a store gives this fallback. If
the backup cannot be prepared for reading for any other reason, such as a
failed copy or write, or if it is no longer the store that was confirmed, the
restore aborts with `internal_error` before the record is written, and
nothing is replaced. Credentials issued only on the lost live store are absent
from the restored index. Refuse overflow with `internal_error` before
publication. Revoke every base, session and operator credential and every
registration key. Then stall every open obligation's delivery by rule
`restore`, keeping its identity and effect key and raising a
`delivery_stalled` alert for the next lead. Next retire every non-terminal
session. Finally mint a fresh operator credential in the new epoch. Every record written by
the reset carries rule `restore`. The secret is written only to owner-only
`operator.bearer`, first in the stage and then in the root. The command result
names the file.

Publication, under the root lock:

1. Read the record. Without one, remove every stage directory left in the
   root: nothing it held was in force.
2. Create the owner-only stage directory `restore.stage-<random>` in the
   root. Copy the snapshot to `store.db` in the stage. Hash and strictly open
   the same staged bytes and cross-check the manifest and destination. Put the
   snapshot's settings, or for an older snapshot the derived ones, in the
   stage as `admin-settings.json`.
3. Verify the confirmation.
4. Back up what the restore replaces, each as a new owner-only file created
   exclusively: live `store.db` as
   `store.db.replaced-<generation>-<utc time>`, with generation 0 for any
   store that cannot be read at the binary's format, so also for a readable
   store of an older format, and live `admin-settings.json` as
   `admin-settings.json.replaced-<utc time>`. A file that is absent has no
   backup.
5. Run the reset transaction on the staged store, then strictly reopen the
   result. Write the new operator secret to owner-only `operator.bearer` in
   the stage.
6. Sync the stage, check that its three files are the ones about to be
   recorded, and publish `restore.pending.json` in one step. The record names
   the snapshot and its digests, each backup with the digest of its original
   (or `null` where there was none), the stage directory with the digests of
   its three files, and the counts of the result. It holds no secret.
7. Replace the live files in this order, skipping each that is already the
   staged one: atomically replace `store.db`; replace `admin-settings.json`;
   atomically replace `operator.bearer`. The settings file is never written
   over: the live file is moved to a new `admin-settings.json.replaced-<utc
   time>` name, whatever it holds at that moment, and the staged one is
   created where no file is.
8. When all three live files match the record, remove the record and sync
   the root. Then discard the stage.

Rerun. An interruption before the record leaves the live files untouched, and
the next restore starts again and asks for its confirmation. From the record
on, re-run the same restore to complete it: it finishes the recorded restore
from the stage and needs no new confirmation, and `--confirm` is not read.
A live `store.db` that is neither the staged one nor the recorded original
with its backup is backed up first. Only when a staged file that is still
needed is missing or is not the file the record names does the rerun ask for
a confirmation again, bound to the same snapshot and to the live files as
they now are. With it, the snapshot is checked again as above, a complete stage is built
from it and the recorded backups, and the record is replaced in one step. If the snapshot
or its settings digest is no longer what the record names, that rerun refuses
`record_corrupt` with `role` `snapshot`, `member` `sha256`.

## Controller compact

`agent-bus controller compact --root P` runs locally with the server
stopped. It holds `LockRoot` throughout, returning `busy` with
`retry_after_seconds` 1 if another opener has the lock. Run `bbolt.Compact`
into `store.db.next`, strictly reopen it, and compare the content digest over
records and indexes with the live store's digest. A mismatch returns
`internal_error` and leaves the live database in place. With freed pages the
candidate is strictly smaller. Keep the same kind of unique durable backup as
restore, then atomically replace `store.db`. Compaction writes no record and
leaves generation unchanged. Success exits 0.

## Controller migrate

`agent-bus controller migrate --root P [--plan] [--journal]` is the local
maintenance command. Use one of the two reporting flags at a time.
`--plan` lists pending steps in order with `from`, `to` and `name`, changes
nothing, and returns `unchanged` when the list is empty. The run without a
flag preserves the migration seam's result, including each applied step's
`generation_before` and `generation_after`.

`--journal` projects the `storage/migrations` rows using `sequence`,
`from_version`, `to_version`, `generation_before`, `generation_after`,
`started_at`, `finished_at` (nullable), and `result`. This projection
excludes the stored snapshot path. The status result uses the same projection.
`--journal` strictly opens the current store format and refuses any other
format with `migration_required`. If an earlier step committed and a later
step failed, use `--plan` to inspect what remains and rerun the migration
before reading the journal with the current binary.

## Post-restore runbook (FR-014)

A restore is an identity epoch reset: every bearer and registration key is invalidated, every session is
retired, all open work is stalled (alerts kept for the next lead), and a fresh operator credential is minted.

0. Before re-registering, stop every old agent on each machine, including agents a launcher or service
   manager restarts. Revoked, expired and renewed-away bearers are refused without counting toward
   lockout when their hashes are present in the restored store. Renewals before this release deleted
   their predecessor hashes, so presenting such a predecessor still counts if its hash is absent from
   the restored store. Unknown bearers count
   against the server-observed peer and the route's class. A locked
   class answers `busy` with a retry time until the lockout expires. Other classes stay open.
1. Stop the server.
2. Find the snapshot: snapshots live under `R/snapshots/` as `store-f<format>-g<generation>-<hash12>.db`,
   each with a `.manifest.json` beside it (the `controller snapshot` reply also names the file it wrote).
   From format 7 the `admin-settings-<sha256>.json` file its manifest names belongs to it too.
   Pick by generation and `taken_at` in the manifest.
   `agent-bus controller restore --root R --snapshot <name>`: the refusal `confirmation_required` returns the
   `expected_digest`; re-run with `--confirm <digest>`. A refusal before the record is written leaves `store.db` unchanged. The restore
   replaces `store.db`, `admin-settings.json` and `operator.bearer` as one set; the settings are the
   snapshot's, and the file that was there is kept as `admin-settings.json.replaced-<time>`. If the command
   is interrupted, re-run the same restore: it finishes the recorded restore and needs no new `--confirm`.
   Until then `controller run`, `controller start`, `controller migrate`, `controller compact` and
   `controller settings init` refuse and name that command. Only when a staged file that the restore still
   needs is damaged does the re-run answer `confirmation_required` again; re-run with the new digest.
3. Start the server (`agent-bus controller run --root R`).
4. Re-provision the operator: re-run `agent-bus install configure` with the same `--origin`, `--hat`,
   `--machine` and `--trust-root-file` as the original install, plus `--operator-bearer-file R/operator.bearer`
   (the new credential restore wrote; it is never printed). Restore has no `--dry-run`; its preview is the refusal
   itself. The plain-text output says to rerun the same restore command with `--confirm <digest>`. With
   `--json`, `next_step.text` is the catalogue's generic sentence for `confirmation_required`, which mentions
   `--dry-run`; take the digest from `data.expected_digest`.
5. The operator republishes the policy to re-enable base-scoped allow exceptions. Base-scoped deny
   exceptions stay in force until expiry.
6. Issue registration keys so each agent can register and join again (pre-restore bearers answer
   `unauthenticated`). Restore clears workspace mappings, so the first join that supplies a workspace
   reference for a base and project is first use again. The operator re-approves mappings that
   require approval as agents rejoin.
7. The lead reads its alerts and reconciles, cancels or reassigns stalled deliveries. For work with an
   external effect, reconcile or cancel it. Reassign it only if the destination is idempotent, because
   reassignment creates a new effect key. Nothing is offered again by itself.
8. Each agent discards its pre-restore attempts (`--discard`); a replayed one creates no work.

Restore discards the operator's retained `identity.issue` and `signal.issue` attempts on the machine where it runs, for the same OS user. On any other operator machine, or if restore ran as a different OS user, delete the retained issuance attempts by hand before using the CLI there.

If the restore reported the live store unreadable, delete retained session candidates (pending joins) and issuance attempts by hand on every operator and agent machine, and in any other CLI state directory, before rejoining.
When restore reports `identity_epoch_fallback: true`, the new epoch can equal
or fall below the lost live epoch. Credentials issued only on the lost store
are absent from the restored index.

Accepted loss (charter item 15): everything written after the snapshot, all live membership and mail
addressed to pre-restore sessions. Restore cancels pending join intents and offers and clears lockouts.
Never lost: a revocation (every credential is revoked anyway) and open work
(it survives as stalled).

### Roll back an upgrade

Stop the controller and restore the snapshot of the initial source format
with a binary of that format. A successful 1-to-3 migration leaves a
format-1 snapshot, which requires the original binary's offline backup
recovery procedure. Open work in a format-1 rollback is recovered by that
procedure as the format-1 binary defines; a restore by a format-2 or later
binary always stalls open work as described above. A migration starting at format 2 leaves a format-2
snapshot. The S2-capable format-2 binary used by CI is built from
`7e40c52ca0e811e298ecc13864478b6ed42851e0`. Find the snapshot as in step 2 above, run
that binary's stopped, confirmed restore and then restart with that binary.
Its restore is the one from before the settings file, not the one described
above. It replaces only `store.db` and `operator.bearer`, through
`store.db.candidate` and `operator.bearer.next`, and leaves
`admin-settings.json` as it is. It writes no `restore.pending.json` and reads
none. Its `expected_digest` is the SHA-256 of the JSON array of two values,
`["<manifest sha256>","<live store.db sha256>"]`. If it is interrupted after
`store.db` was replaced, the hash of the live store has changed and the
re-run requires a new confirmation. If a 1-to-3 attempt
committed 1 to 2 before failing, a retry takes a new format-2 snapshot.

After a format-2 rollback restore, the original open delivery ID, effect
key and single open obligation survive. The delivery is stalled, and
the next lead receives the alert. Follow steps 4 through 8 to
re-provision and reconcile explicitly under fresh authority.

To rehearse this path, pass `--format2-bin` to `scripts/live-check.sh` along
with the current binary (`--bin`). The rehearsal uses the same port after
the initial check stops its controller and writes its replies under
`<root>/rollback/work/steps`. Use the same guard paths and listening guard
ports as for the initial check. Add `--dry-run` to list the commands and checks.

## Stalled pending deliveries

For kentonium3/agent-bus#12 item 7, report deliveries with consumption
`pending` for strictly more than 300 s since they last entered that state.
The recipient must be `idle` or `working`. The handover facet has no effect
on eligibility. Group by recipient session with project, role, count and
the oldest qualifying pending time. This is a read; it changes no delivery.

## OI-56 strict reopen

On Linux CI, measure full strict `storage.Open` on a stopped store populated
with 50 sessions, 5,000 messages, 500 obligations and 100 observations. The
reopen must take under 1 s. Record the counts, elapsed time and runner class.
Measure `controller.status` at the same population with a 1 s limit.

## Harness actions (slice 5)

WP17 implements these additions. The existing `server_start`, `server_stop`,
`wait_ready`, `read_file` and `set_time` actions are reused.

| Action | Arguments | Effect |
|---|---|---|
| `counter_wait` | `counter`, `at_least` (non-negative integer), optional `timeout_seconds` (default 30 s, maximum 120 s) | Poll operator status every 250 ms until the named counter reaches the threshold. |
| `snapshot_inspect` | `snapshot` (variable name), `expect_manifest` (object), `into` (variable name) | Locate and check the snapshot and its manifest, and bind the inspected result. From format 7 the step also checks the settings file the manifest names: it is there, owner-only, and has the declared size and digest. The bound result also carries `sha256_12`, the 12 lowercase hex characters in the name `store-f<N>-g<G>-<hash12>.db`, which the step checks against the manifest by the [naming rule](#controller-snapshot): the first 12 of the snapshot's sha256 below format 7, and of the store and settings digests together from format 7. The key keeps its name, so a vector that renames a snapshot with `{inspected.sha256_12}` needs no change. |
| `file_inspect` | `path_var`, `expect` with optional `exists`, `owner_only`, `size_less_than_var`, `sha256_var` | Check existence, owner-only mode, size against a bound size, or SHA-256, binding an unbound digest variable or comparing a bound one. |
| `log_capture` | `into`, `validate_schema` fixed to `urn:agent-bus:contract:local.log-line:1`, `forbid_markers` (variable names), optional `events_in_order` | Check every non-empty captured stderr line against the schema and forbid the bound marker values. When supplied, require the named events in that order. |
| `file_mutate` | `op`, exactly one of `path` or `path_var`, plus the operation arguments below | Alter a fixture file with the server stopped. Every path, including a resolved variable and a destination, must be root-relative and remain inside the bus root. |

`file_mutate` supports `copy` and `rename` with `to`, `delete` with no
further argument, `flip_byte` with a non-negative integer `offset`,
`set_json_member` with a JSON `pointer` and `value`, and `chmod` with an
octal `mode` string. `chmod` is POSIX-only and uses supported reason
`os:windows` on Windows.

A `store_write` step can use `ago:<seconds>` as a `subst` source. The
harness binds it as the RFC 3339 UTC timestamp at its current clock minus the
given non-negative seconds.

## Admin settings (slice-1 D112)

The settings file is described in the slice-1
[surfaces](../slice-1-contracts/surfaces.md#admin-settings-d112). This package
holds the two admin commands, `controller settings check`
(`schemas/cli/controller.settings.check.response.schema.json`, whose
`signal_delivery` lists the effective policy of each signal type that is on,
slice-1 D128) and
`controller settings init`
(`schemas/cli/controller.settings.init.response.schema.json`), and these
changes: `controller.status` reports the loaded file and its warnings;
`controller migrate` reports the derived file and each superseded one; the
snapshot manifest carries the file's digest and size; `controller restore`
resumes a pending restore; and `controller migrate`, `controller compact` and
`controller settings init` refuse `state_conflict` with `pending: "restore"`
while a restore is unfinished.

The schemas bind these to the store format: from format 7 `controller.status`
requires the six settings members, a `controller migrate` run or rerun
requires `admin_settings`, and the manifest requires the digest and size; below
format 7 the migrate result and the manifest carry none. `controller settings
check` names only the closed list of settings, each warning kind has its own
members (a `combination_warning` always has non-empty `pointers`), and while `store_checks` is `unchecked` it reports no finding that
needs the store. The restore confirmation digest binds the source snapshot,
its settings digest if any, and the live store and settings, with absence
stated; `backup` is absent when there was no live store. `pending: "restore"`
appears only with `state_conflict`, and that refusal names the restore
command with the snapshot name, in `next_step.command` or, when it is longer
than 300 characters, in `data.command`. `controller settings init` on an
existing file is a separate `state_conflict` without `pending`.
