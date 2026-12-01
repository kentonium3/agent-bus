# Slice 6a install surfaces

## Commands

These are local CLI operations. All five accept `--install-root` (default
`<ClientStateDir>/install`) and `--json` for the contract envelope.

| Command | Additional options and behavior |
|---|---|
| `install plan` | `--source`, `--sha256`, optional `--root`. Reads the release, active record and scoped store to present numbered choices. |
| `install apply` | `--source`, `--sha256`, optional `--root`, `--approve`, `--yes`. Uses the approved choice or resumes an identical open operation. |
| `install status` | Reports current and previous releases. While an operation is open, exits 3 with `update_incomplete`, observed effects and the original resume command. |
| `install verify` | Checks the pointer, record, manifest and binary and probes the recorded bus root when scoped. While an operation is open, returns `update_incomplete` with resume data. |
| `install rollback` | `--approve`, `--yes`. Offers one numbered rollback choice and uses its digest for approval. The recorded release supplies the scope. |

The default scope is `binary`. Providing a bus root offers `binary+store`
as well. Mutations require both an approval digest and `--yes`. The
install lock serializes operations. Tests use temporary roots (D5).

## Release layout and trust

```text
<install-root>/
  install.lock
  current -> releases/<id>
  install-pointer.json
  releases/<id>/release.json
  releases/<id>/agent-bus[.exe]
  releases/.staging-<operation>/
  releases/.failed-<operation>/
  journal/<operation>.json
  installer/<sha256[:12]>/agent-bus[.exe]
```

The install root and staging directory are owner-only. Release IDs are
`<version>-<manifest sha256[:12]>`. Reusing an ID requires a full digest
match. Published releases are retained, and a running child can continue
to use its original binary after the pointer changes. The installer copy
is always made and hash-verified before the first effect (R3-2). It is
owner-only and retained for status and resume even when `current` is absent.

The manifest is schema version 1 and records the release version, served
store format, optional 40-lowercase-hex commit and exactly one artefact
per advertised OS/architecture pair. Each artefact records its base
filename, size and lowercase SHA-256. The version grammar is
`^[0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}(-[0-9A-Za-z.]{1,32})?$`.
Compare the three numeric components first, with a final release above
its prereleases. A version cannot end in a dot. The tag uses the same grammar with an optional leading
`v`. File names match `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`. Trailing dots
or spaces and Windows device names (`CON`, `PRN`, `AUX`, `NUL`, `COM1`
through `COM9`, `LPT1` through `LPT9`, case-insensitively and with any
extension) are refused on every OS.

A source is an absolute local directory or `github:<tag>` for
`kentonium3/agent-bus` release assets. Local files are opened through
`os.Root` and checked for regular-file status on the open handle. GitHub
uses the fixed repository release base, escaped URL segments, the default
transport, HTTPS on every hop, at most five redirects and a five-minute
deadline. The manifest limit is 64 KiB and the artefact limit is 256 MiB.
Limit reads independently of Content-Length and require the exact declared
artefact size followed by EOF.

D2 requires the operator's independently obtained, 64-lowercase-hex
SHA-256 of the manifest bytes. Before any network access, a missing pin
returns `approval_required` with a numbered choice to supply it. A
malformed pin or disallowed source returns `usage_invalid`. A mismatched
manifest digest alone returns `release_untrusted`. A malformed pinned
manifest returns `release_invalid`. A missing platform returns
`unsupported` with `data.supported`. An unavailable source returns
`source_unreachable`, including a redirect to non-HTTPS with
`data.reason: "insecure_redirect"`. A release-published hash is diagnostic.
The pinned manifest binds the artefact by digest and size, which staging
verifies before publication.

## Approval and apply

The approval digest is SHA-256 of RFC 8785 canonical JSON:

```text
{operation, install_root, scope: {kind, bus_root},
 store: {format, generation, hat, bus_origin} or null,
 release: {id, version, store_format, manifest_sha256, artefact_sha256, source},
 from, target_format, steps}
```

`operation` is `install.apply`. Roots are normalized contract paths.
For binary scope, `bus_root` and `store` are null. `from` is null on a
first install, otherwise it is `{release_id, manifest_sha256}`.
Choices start at 1 and include the chosen release, scope, digest,
`approver: "operator"` and the exact command with `--approve` and `--yes`.
6a offers one release per source. A changed digest returns
`approval_stale` and the current plan. Reapplying the active release with
the same scope yields `unchanged`. An older release or a target format
below the store format yields `downgrade_refused` with `data.floor`.

The journal records each effect's intent before publication and completion
after checking observed state. Install machine files and store replacement
require a confirmed durability barrier (kentonium3/agent-bus#24).

| Intent or step | Effect and completion check |
|---|---|
| Preflight | Validate the install root, pin and approval under the install lock. A held store lock for a migrating scope returns `busy` before any effect. |
| `approved` | Record approval digest, time, operator, plan and retained installer command. |
| `staged` | Verify and sync the staged files and directory, publish the release, sync the releases directory, and verify the published manifest and binary. A digest or size failure is `staging_failed`; an I/O failure is `staging_io_failed`. Preserve failed staging for inspection. |
| `switching` → `switched` | Record both targets; publish the pointer and its record, then verify both. Recovery checks the actual pointer, including publication followed by a durability error. |
| `migrating` → `migrated` | Record the pre-update stamp and intent generation; run the active release's `controller migrate --root R --json`. Check the observed stamp and committed migration evidence under the store lock. |
| `checked` | Check pointer, record and digests, then run the release probes. |
| `rolling_back`, `restoring_store` → `rollback_store_restored` | Record direction and case. In case (b), verify the put-back against the recorded snapshot digest before recording completion. |
| `rollback_switched`, `rollback_verified` | Check the restored pointer and record, then verify the restored release. |
| Close | Close the journal after success or a verified terminal disposition. |

On POSIX the pointer is a relative symlink published by rename and install
root fsync. Windows creates a junction at `current.new-<operation>` for a
first install and publishes it by write-through rename after flushing it.
Recovery removes an abandoned temporary junction. Subsequent Windows swaps
retarget the junction in place and require a successful flush.

The migration postcondition is the declared store format. For scoped
updates and rollback verification, the release must strictly open the
store read-only through `controller migrate --journal --root R --json`
and report `unchanged` at its declared format through
`controller migrate --plan --root R --json`. Binary-only verification
runs `agent-bus --help` and requires exit 0. Child checks are bounded to
60 seconds. These probes are available in the pinned older release.

## Resume, rollback and restart

At most one operation is open. A re-run matching the recorded operation
and arguments resumes from verified state, including an interrupted
rollback. An approved-only operation may re-fetch under its recorded
pin. A different command attempting an apply or rollback returns
`update_incomplete` with `operation_id`, observed `effects` and
`data.resume`. Effects reflect the observed pointer and store. The
resume object contains `executable`, `argv` and the full shell-quoted
`command`. The same string appears in `next_step.command` at up to 300
characters. For longer strings that member is null and the operator uses
`data.resume.command`. Use POSIX `sh` single-quote escaping or PowerShell
with the call operator and doubled embedded single quotes.

Lead delegation (2026-12-01, 10:33Z): status and verify return
`update_incomplete` for an open operation with its resume command,
because `ok` requires `next_step` to be null. Rollback treats
`store_busy` as resumable and ambiguous chain evidence as `store_written`
with forward fix (R3-1).

- **Case (a), no migration.** Verify the previous release before changing
  anything. Flip back and verify it. Store bytes and credentials are
  preserved.
- **Case (b), migration.** `storage.LockRootForEvidence` provides the
  format-agnostic stamp and committed rows. Its evidence read closes
  before returning while the root lock remains held. From the
  `migrating` intent, require exactly one chain from this invocation
  (R3-1, lead ruling 10:29Z). It starts at the pre-update format, stays
  within the target format, uses one exact snapshot path, links each
  `generation_before` to the preceding `generation_after` and accounts
  for every row in the range. The first row starts at or above the intent
  generation. Record `evidence: "chain"` or `evidence: "ambiguous"`.
  Only a chain establishes the frozen ceiling, its last
  `generation_after`. A second migration after a lost reply can make
  the evidence ambiguous even when it lands inside the original target.
- Before any put-back, verify the previous release, store identity,
  format and exact ceiling generation, and the exact snapshot named in
  the chain. Read the full snapshot hash from its manifest, check the
  name's hash prefix and verify the candidate bytes and manifest stamp.
  Hold the store lock through carry quarantine, durable put-back,
  pointer flip and pointer-record publication. Keep the replaced store
  as `store.db.replaced-<generation>-<time>`. Verify the restored bytes
  under lock, then release it before the previous release's child probe.
  The put-back preserves the snapshot's identity and pending work.
- A generation mismatch or ambiguous evidence returns
  `rollback_unverified` with `store_written` and a forward fix. That
  refusal closes the operation. Store, pointer, carry and releases are
  preserved. Only the journal records the refusal. A damaged snapshot
  gives `snapshot_unusable`. An interrupted verification gives
  `interrupted`. If a post-switch migration child reports busy, allow up
  to 30 seconds to acquire the lock and reconcile. An unreadable locked
  store gives `store_busy` and leaves the operation open for resume.
- Quarantine the carry file only for a scoped rollback that changes
  state, after refusal checks and under the lock. Preserve it as
  `counters.carry.json.rolled-back-<operation>`, adding `.<n>` for
  later files on retry.
- For failed first install, apply case (b) if a migration occurred,
  checking the restored digest, then remove `current` and the pointer
  record with separate completion checks. Close only once both are
  verified absent. An operator rollback without a previous release gives
  `no_previous_release`. A damaged previous release gives
  `previous_release_incomplete`.

Verified automatic compensation gives `post_switch_check_failed` with
“The new release failed its check; the state before the update was restored
and verified.” Successful requested rollback clears `previous`. Successful
apply and rollback that moved the pointer for a bus root return
`restart_required`. The replaceable restart function supplies
`agent-bus controller run --root <root>` to `next_step.command` and
`data.restart.command` for 6a. Slice 6b supplies the service restart.

An older counter reader drops unknown names, retains known counters and
logs only the count in the `status` warning `carry_unknown_counters`.
It marks the batch applied so the carry file can be removed
(kentonium3/agent-bus#38).

From cutover onward, any change to a strict stored record bumps the store format (ARCH-12). Until then, optional members widen the current format by ruling (as in S2, S3 and 4a).

## Vector harness

| Action | Purpose |
|---|---|
| `release_fixture` | Build a temporary primary, secondary, check-failing wrapper or stall release with manifest overrides, optional artefact corruption, or one valid platform different from the runner with `other_platform`. Binds `<into>.dir`, `<into>.manifest_sha256` and `<into>.release_id`. |
| `install_inspect` | Compare pointer, record, operation journal, and file evidence under temporary roots. Optionally bind observations for later comparison. |
| `store_stamp` | Read a stopped temporary store and bind its format and generation. |
| `run_until_marker` | Run the installer to a one-shot stall marker, terminate by recorded PID, wait for the installer and confirm helper exit by its loopback EOF. Arm the previous release's stall after setup for the rollback probe barrier. |

CLI steps can supply scoped environment overrides. The source-unreachable
vector uses the non-forwarding loopback proxy, clears `NO_PROXY` and
asserts the request reached the proxy. The insecure redirect case uses
a TLS origin in WP07's Go test.
