# Slice 6a install surfaces

## Commands

These are local CLI operations. The five release operations below accept
`--install-root` (default `<ClientStateDir>/install`) and `--json` for the
contract envelope.

| Command | Additional options and behavior |
|---|---|
| `install plan` | `--source`, `--sha256`, optional `--root`. Reads the release, active record and scoped store to present numbered choices. |
| `install apply` | `--source`, `--sha256`, optional `--root`, `--approve`, `--yes`. Uses the approved choice or resumes an identical open operation. Reports what its migration refused or moved aside ([Admin settings](#admin-settings-slice-1-d112)). |
| `install status` | Reports current and previous releases. While an operation is open, exits 3 with `update_incomplete`, observed effects and the original resume command. |
| `install verify` | Checks the pointer, record, manifest and binary and probes the recorded bus root when scoped. While an operation is open, returns `update_incomplete` with resume data. |
| `install rollback` | `--approve`, `--yes`. Offers one numbered rollback choice and uses its digest for approval. The recorded release supplies the scope. |
| `install skill` (later release) | Previews or applies an embedded provider skill using the options below. |

The default scope is `binary`. Providing a bus root offers `binary+store`
as well. Mutations require both an approval digest and `--yes`. The
install lock serializes operations. Tests use temporary roots (D5).

### Skill installation (`install skill`)

Contract-first: this contract is published ahead of its implementation, which lands in a later release with `TestInstallSkill`.

```text
agent-bus install skill --provider claude|codex --hat <H> --target <DIR>
    [--check-roots <LIST>] [--replace <SHA256>] [--executable <PATH>] [--yes] --json
```

This operation runs locally without a bearer. `--provider` selects the
embedded variant. `--hat` names the hat in the rendered header for display
and verification. `--target` names the absolute discovery root.
`--check-roots` takes one OS path list (`:` on Unix and `;` on Windows) of
the other absolute discovery roots in the same effective context.
`--replace` approves replacement by the SHA-256 of the existing target
skill. `--executable` sets the absolute executable path in the header and
defaults to the running binary's absolute path. `--yes` applies the plan.
Without it the command previews, with the same refusal checks as apply.
`--json` emits the `install.skill` contract envelope.

The rendered `<target>/agent-bus/SKILL.md` contains the provider frontmatter,
the header naming the hat and absolute executable, `shared.md`, then the
provider section. The same binary and options render identical bytes.

Success returns `ok` with `data.provider`, `hat`, `applied`, `skill_sha256`,
`targets` and `backup`. The digest is the lowercase SHA-256 of the rendered
bytes. Each `targets` entry contains the native absolute skill `path`, a
`role` of `target` or `check`, an `action` and `existing_sha256` (a lowercase
SHA-256 or null when absent). The target action is `create`, `unchanged` or
`replace`. Each check root has action `absent`. `backup` is the backup
directory after a replacement and null otherwise. With `--yes`, a written
or confirmed target returns `applied: true`. An identical second apply
returns `ok` with the target action `unchanged`, check root actions `absent`
and `backup: null`.

| Condition | Code | `data` |
|---|---|---|
| The target skill differs and `--replace` is missing or does not match its SHA-256 | `state_conflict` | `{path, existing_sha256}` |
| A check root holds `agent-bus/SKILL.md` | `state_conflict` | `{path, existing_sha256}` |
| The root, its `agent-bus/` directory or `SKILL.md` is a symlink, or the target is not a directory | `unsafe_location` | `{path, role}`, with role `target` or `check` |
| Bad usage, such as an unknown provider, an empty hat or a relative path | `usage_invalid` | Existing usage data |
| Staged publication fails and the old tree is restored | `internal_error` | null |

Publication uses the owner-only sibling directory
`<target>/../agent-bus-skill-backups/` on the same filesystem, outside the
provider's discovery roots. Write the new tree to
`staging-<random>/agent-bus/` there. For a replacement, first rename the
existing tree to `<UTC>-<sha12>/agent-bus/` in that directory. Then rename
the staged tree to `<target>/agent-bus`. If publication fails, restore the
backup to its original location, remove staging and return `internal_error`.
Identical content leaves files and modification times untouched and creates
no staging or backup.

Skill content reads are limited to `<target>/agent-bus/` and
`<check-root>/agent-bus/SKILL.md` for each check root. The command never
reads or writes provider authentication or settings files. Its output
carries no secret, bearer or credential path.

The contract check is the Go fixture test `TestInstallSkill` in
`internal/install`. It drives local CLI dispatch and validates the response
schema alongside the on-disk effects.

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
For a registered machine, the digest input also includes the ordered
`suites` array. Each entry binds identity, controller state, store format
and any store follow-up command. The empty registry uses the original digest
input.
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
`data.restart.command` for 6a. See [Slice 6b](#slice-6b-controller-service)
for service restart.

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

## Slice 6b (controller service)

### Commands

```text
agent-bus controller start --root P [--install-root P] [--wait-seconds N] [--restart]
agent-bus controller stop --root P [--install-root P] [--wait-seconds N]
```

`--install-root` defaults to `<ClientStateDir>/install`. `--wait-seconds`
accepts integers from 1 through 300 and defaults to 30. Each invocation
has one deadline of the wait plus five seconds. Each manager call gets
the lesser of the remaining time and its cap, 60 seconds for Windows
PowerShell and 20 seconds for the other managers. Both commands hold the
install lock through mutation and confirmation. Store-lock probes release
the lock immediately on acquisition.

| Code | Status, exit | Start | Stop | Data |
|---|---|---|---|---|
| `ok` | ok, 0 | The unit started and readiness was confirmed. | The unit was disabled and stopped, and the store is free. | `unit`, `log`. Start includes `registered` (`new`, `refreshed`, `current`), `ready` and Linux `linger`. Stop includes `stop`. |
| `unchanged` | ok, 0 | The current unit is already active and ready. | The unit is quiescent or absent, and the store is free. | `unit` or null, plus `linger` on Linux start. |
| `service_unverified` | uncertain, 3 | Readiness could not be confirmed. | Quiescence or a free store lock could not be confirmed. | `unit`, `action` (`start` or `stop`), `observed`, `waited_seconds`, `log`. |
| `service_unavailable` | refused, 2 | The user's manager cannot be reached. No registration is made. | The user's manager cannot be reached. No unit is stopped. | `manager` and `reason` (`no_user_manager`, `no_gui_domain`, `scheduler_unavailable`, `manager_missing`). A failed PowerShell probe can also supply `exit_code` and a fixed `detail` category. |
| `controller_unmanaged` | refused, 2 | The store is held outside an active unit of this install, unit ownership mismatches, or a listener answered before launch. | The store is held outside an active unit of this install or unit ownership mismatches. | `root` and `reason` (`not_ours`, `other_install`, `listener_in_use`). |
| `update_incomplete` | uncertain, 3 | An install operation is open. | — | 6a resume data. |
| `release_invalid` | refused, 2 | There is no active release or it fails the pointer and digest checks. | — | null. |
| `root_not_found` | refused, 2 | The bus root lacks `endpoint.json`. | Same. | Slice-1 shape. |
| `usage_invalid` | refused, 2 | Invalid options or paths. | Same. | Slice-1 shape, with `reason: "unrepresentable_path"` for Windows paths Task Scheduler cannot represent. |
| `unsafe_location` | refused, 2 | Unsafe install root or unit location. | Same. | Slice-1 shape, role `install_root`. |
| `unsupported` | refused, 2 | Unsupported OS. | Same. | Slice-1 shape. |
| `internal_error` | uncertain, 3 | Internal failure. | Same. | Slice-1 shape. |

`data.unit` is `{name, manager, file, bus_root, install_root}`. `data.ready`
is `{generation}`. `data.observed` uses the unit states below. `data.log` is
`journalctl --user -u <unit>` on Linux, the log path on macOS and null on
Windows. `data.stop` is `graceful`, `forced` or `unclean` as defined below.

Start registers a missing unit or refreshes an owned unit whose rendered
digest changed. An active unit is stopped before refresh. `--restart`
quiesces and starts a current active unit even if the definition is unchanged.
Stopping a registered quiescent unit still disables it for future logins.

`agent-bus start` starts an agent and `controller start` starts the bus
service. The help text makes the same distinction.

### Units

The name is `<prefix>controller-<sha12>`. The default prefix is `agent-bus-`.
The suffix is the first 12 lowercase hex digits of the SHA-256 of the
bus root's contract path after symlink resolution.

A test prefix must match `^agent-bus-test-[a-z0-9]{6,16}-$`. The harness's
owner-only `.agent-bus-test-allocation` marker must hold that prefix in the
install root. Missing, unreadable, symlinked, reparse-point, wrong-owner or
mismatched markers and invalid test prefixes are refused before any manager
mutation, with no fallback to the production prefix.

The installer durably writes the owner-only [unit record](schemas/local/service-unit.schema.json)
at `<install-root>/units/<name>.json` after the manager accepts the unit.
Its `content_sha256` is the digest of the rendered unit.

| OS | Manager and location | Unit definition and restart policy |
|---|---|---|
| Linux | `systemd` user manager. `<user unit dir>/<name>.service`, under `XDG_CONFIG_HOME` or `HOME/.config` from the manager's environment, with `systemd/user` appended. | [systemd.service](units/systemd.service) uses `Type=simple`, `UMask=0077` and `default.target`. It restarts on failure after five seconds, except on exit 2, and permits five starts per 300 seconds. |
| macOS | `launchd` LaunchAgent at `~/Library/LaunchAgents/<name>.plist`. The home comes from the account database. | [launchd.plist](units/launchd.plist) runs at load with `Umask` 63 and sends stdout and stderr to `<install-root>/logs/<name>.log` in an owner-only log directory. `KeepAlive` retries unsuccessful exits, limited to one start per 30 seconds, with no exit-code filter for exit 2. |
| Windows | `task_scheduler` per-user task `\<name>`, with XML at `<install-root>\units\<name>.xml`. | [task.xml](units/task.xml) triggers at logon using the user's interactive token and least privilege. It ignores duplicate starts and has no execution time limit. It retries failures five times, one minute apart, with no exit-code filter for exit 2. When it runs from the install layout with neither a pipe nor a file attached to stderr, the controller writes its structured log to `<install-root>/logs/<name>.log` (owner-only, 8 MiB, one `.1` backup). `data.log` stays null. |

The executable and bus root are native paths in the rendered command.
Systemd double-quotes each argument, escapes backslashes and double quotes,
and doubles `%` and `$`. The plist and task escape XML strings. The task's
argument string first quotes the bus root under Windows argument rules.
Paths with control characters, newlines or NUL are refused before any
writes. Windows also refuses `%` in either root because Task Scheduler
expands environment references in the executable and arguments.

The three goldens use LF. The Windows golden is stored as UTF-8 text with
an `encoding="UTF-16"` declaration and is compared before encoding. The
task copy written by install is UTF-16LE with a BOM.

| Fixture | Executable | Bus root | Contract path used for SHA-256 | `sha12` |
|---|---|---|---|---|
| POSIX | `/example/install root/current/agent-bus` | `/example/bus root` | `/example/bus root` | `02f6032c5e2f` |
| Windows | `C:\example\install root\current\agent-bus.exe` | `C:\example\bus root` | `/C:/example/bus root` | `90896924a4f0` |

The Windows fixture uses SID `S-1-5-21-1-2-3-1001`.

### Ownership

Ownership requires this install root's unit record and a read-back from
the manager. The registered executable must equal the record's `exec` and
this install's `current` binary. The registered arguments must be
`controller run --root <bus>` for this bus root. A mismatch or a same-name
unit with no record here gives `controller_unmanaged` with
`data.reason: "other_install"`. Moving a unit between install roots is
deferred to slice 6c.

### Unit states

The normalized states are `absent`, `inactive`, `activating`, `active`,
`failed` and `unknown`. Systemd `activating` or `auto-restart` and Windows
`Queued` map to `activating`. A loaded launchd job with no running pid and
an unsuccessful last exit also maps to `activating` because a throttled
retry is pending (R3-1). An owned `activating` unit counts as `active` for
ownership and must be quiesced before an update effect. On `unknown`,
the update refuses before any effect with `service_unverified` and
`data.action: "stop"`.

### Readiness identity

On a fresh launch, a `health.ready` answer before the launch gives
`controller_unmanaged` with `data.reason: "listener_in_use"`. Readiness
requires all of the following.

- `health.ready` returns `ok` using the root's trust root and server name,
  with the reply origin matching the root's origin.
- The store lock is held.
- The [run record](schemas/local/controller-run.schema.json) at
  `<bus>/controller.run` has a new `run_id` against the baseline taken
  before starting. Its `pid` matches systemd's `MainPID` or launchd's
  `pid`. On Windows the `run_id` must be new and the task must be
  `Running`. Task Scheduler's `EnginePID` is never used.
- The manager reports `active` on a read taken after the readiness probe.

The controller writes the run record owner-only after it opens the store
and binds its listener. Recovery confirms an already-running matching
instance and skips the pre-launch listener check.

### Stop sequence

Disable first, then stop, then confirm quiescence for the manager.

- launchd: The label is unloaded (`absent` after `bootout`), the process
  has ended, and the store lock is free.
- systemd: The unit is `inactive` or `failed`, there is no pending restart
  (no `auto-restart` substate), and the store lock is free.
- Windows: The task is `Ready` or `Disabled` (`Running` and `Queued` do
  not qualify), and the store lock is free.

On Linux and macOS the manager signals the process to shut down.
On Windows, install first writes `<bus>/controller.stop`
with `{run_id}` through the verified bus-root handle. The controller acts
only on a request for its own run. Install forces `Stop-ScheduledTask`
only after the wait.

`graceful` means the run record is gone because the carry write succeeded,
the lock is free and the process ended. `forced` means the process was
forcibly terminated. `unclean` means the process ended and the run record
remained when no force was used.

### E4 journal steps

| Step | Evidence |
|---|---|
| `controller_stopping` | Intent before disable and stop. `outcome` records the prior unit state. The `controller` effect is recorded. |
| `controller_stopped` | The unit is quiescent and the store lock has been confirmed free. |
| `finalizing` | `code` holds the terminal decision and `outcome` holds its reason. |
| `controller_starting` | Intent before enabling and starting, after releasing the store lock. `outcome` holds `prior_run:<run_id>` or `prior_run:none`. Replay reuses that baseline. |
| `controller_started` | `code` holds the restart outcome (`ok` or `service_unverified`). The `controller` effect is cleared. |

The journal uses its existing members. An unmatched stop intent replays
disable, stop and confirmation. An unmatched start intent replays enable,
start and readiness confirmation using the saved baseline.

### Finalizer

Every terminal decision after `controller_stopping` records `finalizing`,
starts the controller, then closes the operation. A completed update
with a confirmed restart returns `ok`. If restart is unconfirmed, the
update stays applied and returns `service_unverified` with the start
command as the next step. A failed update keeps its terminal code and
reports the restart in `data.controller {code, command}`. Only
`interrupted`, `store_busy` and `update_incomplete` leave the operation
open with the controller stopped and the `controller` effect recorded.

### Live plan

Store-scoped apply and rollback identify an owned active unit in the plan
as `controller {unit, manager}`. They use authenticated `controller status`
to read the store stamp. If the live status cannot be read, the result is
`busy` with `data.reason: "status_unreadable"`. A store held outside an
owned active unit gives `busy` with `data.reason: "controller_running"`.

The approved generation is a floor. After stopping the unit, the locked
store must match the approved format, hat and origin, and its generation
must be at least the approved one. A mismatch returns `approval_stale`
through the finalizer.

A normal write between approval and stop is accepted by design (lead
ruling 2026-12-01 18:10Z). The approval covers the release, the scope, the
store format and the store identity, not the absence of ordinary writes.

## Machine install lifecycle

`install register --root R` registers a configured suite in place using its
unit record. A suite without an OS unit has manager `none`. Controller start
upgrades that record when it provisions a unit.

Rootless `install plan` and `install apply` cover all registered suites.
The preview binds the ordered suite list and shows separate store follow-up
commands. A foreign running controller blocks the machine choice. A rooted
preview lists the machine choice first when available and still offers the
scoped choice. An approved machine update stops running owned controllers,
switches the verified release once and checks each controller for readiness
after restart. Initially stopped controllers stay stopped. Use `--root`
for store-scoped install work.

G3 covers only `install remove --root R` in slice 6c. The preview lists what
will be removed and kept, an approval digest, and the exact command with
`--approve <digest> --yes`. Approved removal stops the owned controller and
removes its unit and registration. All bus data, other suites, and shared
install assets stay in place. Whole-install removal is tracked in
kentonium3/agent-bus#103.

`install status` reports observed effects and the original resume command for
an open update or scoped removal. Closure evidence lives in the journal record.
If the record's tail is damaged, status can still recognize closed history
from a surviving header with the schema version, matching operation ID,
`state: "closed"`, and complete `steps`. The last step supplies the close time.
A record damaged from byte 0 is treated as potentially open. Status refuses
with its usual recovery advice, and repair keeps the record.

`install repair` requires a valid install pointer record, a current pointer
to a verified release under `releases/`, or a valid journal before acquiring
the lock or changing permissions. It returns
`root_not_found` without install evidence. It corrects owner-only permissions
on the install root tree and credential store before pruning install history. It
keeps current and previous releases, the newest 20 closed journals, the journal
named by the pointer while a previous release exists, the executing installer
and open-operation dependencies. It reports changed and pruned paths. An
unfixable path yields `protected_path_unsafe` with permission changes already
made. Repair refuses and skips pruning if an install pointer record, journal
record, registration record, or executable under `releases/` or `installer/`
is group- or other-writable on Unix or lacks an owner-only DACL on Windows.
The operator inspects or reinstalls the named file before retrying. If the
pointer disagrees with its record after a permission change, the result includes
a reason for skipping pruning.

### Restart seam

Restart commands invoke
`<retained installer> controller start --root <bus> --install-root <root>`.
The unit runs `current/agent-bus controller run` (with `.exe` on Windows)
and passes `--root <bus>`.

### Live verify (E5)

Only actual store-lock contention selects the live `controller status`
read for `install verify`. The 6a pointer and digest checks and the
checks after the read still apply. The response includes
`data.live {format, binary_format, generation, version, current}`.
`current` says whether the running version equals the active release.
Matching formats give `ok`. A format mismatch gives `release_invalid`.
An unreadable authenticated status gives `busy`.

### Linger (E3)

Linux `install status` and `controller start` report
`data.linger {enabled, command}`, with `loginctl enable-linger <user>`
as the command. Install never enables linger.

### Startup exit codes (E1)

A start-up `busy` exits 2. A transient start-up failure exits 3.
The manager applies the restart limits and exit-code rules in the unit
table above.

### Documented limits

- A replacement store with a higher generation put in place mid-apply.
- Moving a unit between install roots (slice 6c).
- Rolling back to a pre-6b release while this install's unit is active.
  Run `controller stop` with the 6b installer before `install rollback`
  and run `controller start` with it afterward.

### Paths

The service response's `unit.file` and `unit.exec`, the record's `file`
and `exec`, and the macOS `log` path use `native_abs_path`. On Windows
the file path points to the Task Scheduler XML copy.

### Harness additions

The `unit_inspect` action checks the unit record, normalized manager state
and rendered file digest. Service vectors mark real-manager steps with
`service:ci-only` and receive `unit.prefix` and `service.runtime_dir`
from the harness. Real-manager steps require both `AGENT_BUS_SERVICE_SMOKE=1`
and `GITHUB_ACTIONS=true` plus the prefix injected by the harness.
Cleanup removes exactly the unit names computed from that run's allocation.

A failed prerequisite probe can produce the typed `capability_absent`
outcome before any step runs. `--select all-ci-local` excludes real-manager
vectors. In CI, `--require-opt-in` makes missing opt-in a failure. On
macOS only a verified missing `gui/<uid>` domain qualifies as a CI
capability gap. Manager output and environment values never appear in
results, logs or CI output.

### Windows owner-only audit

| Stage | Paths to check |
|---|---|
| Install and interrupted/replayed apply | Install root, install.lock, releases dir, staging/published/failed dirs and manifest/binary, pointer and pointer temp junctions, pointer record, journal dir and records, installer dir/hash copy/temp and their executable. Check representative owner-only atomic replacement temps at the platform seam while open. |
| Controller configure and install configure | Configured bus root, store lock and store.db, endpoint.json, trust-root.crt, tls-server.crt, tls-server.private, operator.bearer, client config directory/client.json/bearers.json and bearer lock, configured wake file and its private parent directories and write temps. Exercise a real bearer provisioning write. |
| Start and stop | Test allocation marker, units dir, unit JSON, Task Scheduler XML copy, controller.run and controller.stop files while present during graceful stop, plus counters carry if published by the stopped controller. Audit installer-owned service log directory/file where present (launchd); OS-owned logs and the scheduler's internal files use native manager policy. |
| Remove and repair | Scoped-removal journals and resume, repaired install-root and credential-store security descriptors, and preserved bus data, credentials and endpoint. Reparse and foreign-owner failures are negative controls. |

Strict install writes use write-through `MoveFileEx`. The nonstrict
`Root.Rename` fallback keeps shared-open replacement available, flushes the
replaced file and attempts to flush its directory. A filesystem can reject the
directory flush. Ordinary-user acceptance is a separate manual check.

## Autostart contract (D110)

A controller record with no kind denotes the existing controller unit.
An autostart record has kind `autostart` and a distinct autostart name.
Its argv runs the binary with `autostart run`. The environment supplies
`XDG_CONFIG_HOME` and `XDG_STATE_HOME`. The runner uses client calls only.
Linux uses Type=oneshot, RemainAfterExit=yes and KillMode=process. Check user
lingering before enable. macOS uses RunAtLoad and AbandonProcessGroup.
Windows enable and disable return `unsupported` and name #254.

Run waits for the endpoint at five-second intervals for up to five minutes.
Only marked seats on this machine are considered. Each result identifies
the seat, final action, reason for the matching AD-6 row and `identity_resumed`
(true only when this run resumes the existing identity). After a pinned stop,
report `completed_dispatch_absent` and the action taken on reread.
Return after dispatch without waiting for readiness.

| First matching condition | Action | Reason |
|---|---|---|
| Held, including starting or uncertain | Leave. | `held` |
| Vacant, never joined | Start new with the recorded conversation. | `never_joined` |
| Vacant, eligible away, gone or rule-retired session | Resume. | `session_resumable` |
| Vacant, past the seven-day window | Record a fresh conversation, start new and report the lost identity. | `resume_window_expired` |
| Starting, ready or uncertain with a live provider | Leave. | `process_alive` |
| Completed dispatch on an earlier boot, or completed and absent on this boot | Pin explicit stop to launch and epoch, reread and decide again. A current lease does not block this stop. | `completed_dispatch_absent` |
| Unknown probe or outstanding, missing or corrupt journal | Leave. The question names the exact inspection command. | `evidence_unknown` |
| Deliberate removal or revocation | Leave. Present the session_lost question. | `session_removed_or_revoked` |

M1 on Linux and M4 on macOS check survival after runner exit, unit stop and
disable. Rerun leaves live providers alone. The native checks also cover boot
or login and the Linux linger setting. The deterministic vectors cover unit
contents and decisions. M3 separately observes real provider consent.

## Admin settings (slice-1 D112)

`controller start` validates the settings file before it stops, replaces or
starts anything. It refuses `admin_settings_missing` or
`admin_settings_invalid` with exit 2, and a running controller keeps running.
Two checks come first: an unfinished restore (`state_conflict` with
`pending: "restore"`), then a store below format 7 (`migration_required`
with the migrate command). A repair command longer than 300
characters is carried whole in `data.command`, with a null
`next_step.command`. The schema requires that a pending restore carries its
command in one of the two places; the vectors pin the exact text.

`install apply` makes the same check of the settings file, with the same
refusals, for each running controller it would stop whose store is at format
7 or later. It refuses before it opens an operation, so nothing stops. It
checks again just before the first stop, also when an interrupted apply is
resumed, for every controller it has not stopped yet. That refusal leaves the
operation open: repair the file and run the same apply again. A
store below format 7 is left out, because its migration writes the file. A
store at format 7 or later already runs on the file, also when it is below the
target format: no later step of the migration writes one. When apply runs the migration, its reply carries `superseded[]`, every
settings file lying moved aside in the bus root, if there is one. When the
migration refuses, the update goes back as before
(`post_switch_check_failed`) and `data.migration` carries that refusal's
`code`, `data` and `command`. The journal's `migrated` step, when part of the
migration committed, and its `rolling_back` step keep it, so a resumed apply
reports it too. One interruption loses it: after a part committed and before
`migrated` is saved. A new `controller migrate` run then shows it again.
See the slice-1 [surfaces](../slice-1-contracts/surfaces.md#admin-settings-d112).
