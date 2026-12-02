# Research: slice 6b

## R-1 Survey (read-only, at main 70f03056)

- **Sizes** (`go test ./internal/buildgate -run TestSizeGate -v`): install 4,620/5,200; cli 4,225/4,450 (shared with 4a); platform 1,429/1,500; contract 1,138/1,200; storage 3,267/3,350; api 1,691/1,750; total 27,623 (tracking only). A subdirectory of `internal/install` counts toward install's gate (the counter walks the directory tree).
- **Restart seam:** `internal/install/restart.go` `restartResult` returns `restart_required` with `restartCommand(installRoot, busRoot, windows)` from `render.go`: `<install-root>/current/agent-bus[.exe] controller run --root <bus>`, quoted for `sh` or PowerShell. Binary-only scope returns `ok`.
- **Busy paths:** a fresh scoped apply that cannot take the store lock closes its journal as `busy` (`apply.go`, `stageAndSwitch`); `install verify` returns `busy` (retry 1 s) when the health probe's child finds the store locked (`verify.go`); plan's store probe (`plan.go` `probePlanStore`, `migrate.ReadStamp`) takes the root lock and so fails while a controller runs.
- **E1 today:** `controller run` with the store held returns `busy` (refused, exit 2): `storage.ErrServerRunning` unwraps to the `busy` refusal. The slice-1 vector `cl-run` already pins it. A listen failure is a plain error, so `internal_error` (exit 3). So E1 needs no product change; it needs the freeze row, the unit policy and a vector for the exit-3 side.
- **Readiness surfaces:** `health.ready` (`GET /v1/health/ready`, no bearer) answers `{store: "ready", generation}`; the server does not listen before the store is open and the start-up rules ran (slice-1 surfaces.md, Health). `controller status` (operator bearer) answers `data.server.ready`, `data.store.format`, `binary_format` and `generation`.
- **Endpoint facts in the bus root:** `endpoint.json` (`hat`, `origin`, `listen`, `trust_root_file`), the trust root, and `operator.bearer` written by `controller configure`. The CLI already dials a bus root's `listen` address when a request names `Root` (`internal/cli/connect.go` `connectTarget`), but only when the client configuration's origin and hat equal the endpoint's.
- **Handlers:** `install.Handlers()` maps install operations; it can add `controller.start` and `controller.stop` without touching `cmd/agent-bus`. The `define(...)` rows live in `internal/cli/commands.go`.
- **Import graph:** `internal/install` may import storage, migrate, identity, cli, launcher, platform, contract. A new package needs an `allowedEdges` row and a budget row.
- **Harness:** CLI actors get only `PATH`, `HOME`, `XDG_CONFIG_HOME`, `XDG_STATE_HOME` (and `SystemRoot` on Windows); steps may add `env` (6a). The `root` fixture runs a server started by the harness, which is an unmanaged controller.
- **CI:** `vectors-slice6` builds HEAD and the format-2 pin on 3 OSes, runs the slice-6 vectorgate with zero gaps, then the rehearsals with a named PASS line each.
- **Python predecessor** (ideas only): it wrote the unit, started it, and polled a readiness read before returning; its machine apply stopped the service, flipped the pointer and started it again. 6b keeps the shape (a readiness poll; stop, step, start) and adds the journal steps it lacked.

## R-2 Decisions

Each decision with its alternative.

1. **A new `internal/service` package with its own gate row**, holding unit names, rendering, the three backends and the start/stop/readiness primitives. `internal/install` keeps the operations and the journal. *Alternative:* `internal/install/service`, which counts toward install's gate: install would then need 5,755 to 6,375 lines (see plan, Size). Needs a lead ruling (plan, Q1).
2. **One small interface for the managers:** `Available`, `Register`, `Start`, `Stop`, `Active`, `Remove`. Rendering is a pure function `Render(goos, Unit)`, so every OS renders all three goldens. *Alternative:* one type per OS with no shared interface; tests could not run the same scenario against a fake.
3. **Managers are run as programs at fixed absolute paths:** `/usr/bin/systemctl` or `/bin/systemctl`; `/bin/launchctl`; `%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe`. Never through PATH. *Alternative:* PATH lookup (shimmable by any directory earlier on PATH).
4. **Windows uses the ScheduledTasks PowerShell cmdlets**, whose `State` values are enum names that do not change with the display language. *Alternative:* `schtasks.exe`, whose `/Query` text is localized; parsing it breaks on non-English systems.
5. **Unit files live where each manager reads them at login.** Linux: the user manager's unit directory, from `systemctl --user show-environment` (`XDG_CONFIG_HOME`, else `HOME/.config`) plus `/systemd/user`. macOS: `~/Library/LaunchAgents` under the account's home from the user database, not `$HOME`. Windows: the scheduler holds the task; install keeps the rendered XML under `<install-root>/units/`. *Alternative:* unit files under the install root with `systemctl --user link`; a later `disable` removes the link, so the unit disappears after a stop.
6. **Unit name** `<prefix>controller-<sha12>`, where the default prefix is `agent-bus-` and `sha12` is the first 12 lowercase hex of the SHA-256 of the bus root's contract path after `EvalSymlinks` (the physical root that `controller configure` records). *Alternative:* a hash of the raw `--root` text; two spellings of one root would get two units.
7. **The test-only prefix** comes from `AGENT_BUS_TEST_UNIT_PREFIX`, accepted only when it matches `^agent-bus-test-[a-z0-9]{6,16}-$`, so a test name can never equal a real one; a malformed value is `usage_invalid`. *Alternatives:* a hidden CLI flag (visible in help paths, easier to pass by mistake); no product hook, with vectors that never start a real unit (then no black-box vector proves `controller start`).
8. **Readiness = `health.ready` answers `ok`**, read over HTTPS from the bus root's own `endpoint.json` listen address and trust root, with no credential. Poll every 250 ms (2 s per attempt) up to `--wait-seconds` (default 30, 1-300). The manager's state is read too, so a unit that failed or went inactive ends the poll early. *Alternative:* `controller status` with the operator bearer; it needs the client to be configured for this bus, which breaks on a machine with several buses.
9. **`controller stop` waits for the store lock**, probing it without waiting (`storage.LockRoot` then release) every 250 ms up to the wait. *Alternative:* trust the manager's `inactive`; a Windows `Stop-ScheduledTask` or a slow shutdown can report it before the process releases the store.
10. **Stop disables autostart and start enables it**, on every manager (`disable`/`enable`; `launchctl disable`/`enable`; `Disable-`/`Enable-ScheduledTask`). Install's own stop inside an update does the same, so a reboot in the middle of an update cannot start a controller against a half-updated store. *Alternative:* stop only; the unit would come back at the next login, including mid-update.
11. **Ownership = a unit record in this install root, and the manager reports the unit active.** No record means install never calls the manager to stop anything. *Alternative:* trust any unit named for the bus root; a unit written by another install root, or by hand, would be stopped.
12. **A unit record per unit** (`<install-root>/units/<unit>.json`, `local.service-unit:1`), holding the rendered content's SHA-256. It is the lookup by suite 6c needs and decides "refresh needed" uniformly (the scheduler's exported XML is not byte-stable). *Alternative:* compare the live unit file; impossible for Windows and does not list units by install root.
13. **Refresh:** `controller start` renders the unit; if the record is missing, its digest differs, or the manager does not know the unit, it registers again. An active unit whose content changed is stopped and started (`data.registered: "refreshed"`). The last `controller start` wins when two install roots name one bus root. *Alternative:* refuse with `state_conflict`; the operator would need `install remove` (6c) first.
14. **Live verify (E5) and live plan read through `controller status`** with the operator's configured client (`cli.Client.Call` with `Root`), which is the ruled operator-bearer path. *Alternative:* read `<bus>/operator.bearer` directly; it can be stale after an operator credential rotation, and it makes install read a bearer file.
15. **A plan made while our unit is active binds `controller` and leaves `store.generation` null.** A live store's generation changes with every write, so binding it would make every approval stale after the stop. The format, hat and origin stay bound and are re-checked under the store lock after the stop. Rollback safety does not depend on it: the `migrating` intent records the pre-update stamp under the lock (6a R1-1, R2-1). *Alternative:* keep binding the generation and re-plan after the stop; the operator would approve twice.
16. **The stop comes after staging and before the first store or pointer effect; the start comes after the last effect and its check.** That keeps the controller down for the switch, migration and check only (NFR-005). *Alternative:* stop before staging; longer downtime for no safety gain, since staging touches neither the store nor the pointer.
17. **Every exit path after `controller_stopping` runs the start step before closing**, except a result that leaves the operation open (it reports `controller` in `effects`, and `install status` shows it). A start that cannot be confirmed on a failure path keeps the failure code and reports `data.controller`. *Alternative:* start only on success; a failed update would leave the bus down.
18. **A successful update whose restart is not confirmed returns `service_unverified`** (uncertain, exit 3), closes the operation (the update is done) and names `controller start` as the next step. *Alternative:* keep the operation open; a re-run would repeat nothing but the start, and the journal would block the next update.
19. **Binary-only apply never stops or starts a unit.** When a unit recorded under this install root is active, the result is `restart_required` with `data.restart.units` and the `controller start --restart` command, instead of `ok`. Precedent: 6a's restart seam reports and the operator restarts; the binary-only approval binds no service effect. *Alternative:* restart every active unit automatically (the Python predecessor's machine apply); the approval would then have to bind a list of units, a further schema change.
20. **The restart seam's command becomes `controller start`**: `<install-root>/current/agent-bus controller start --root <bus> --install-root <install-root>`, used when the scoped store was not served by our unit. *Alternative:* keep `controller run`; it runs unsupervised in the operator's terminal.
21. **`controller start` refuses while an install operation is open** (`update_incomplete` with its resume command), and when the active release fails the pointer and digest checks (`release_invalid`). *Alternative:* start anyway; a controller started mid-update could write between the migration and its check.
22. **Linger is read from `/var/lib/systemd/linger/<user>`** (present means enabled); `install status` and `controller start` report `{enabled, command}` with `loginctl enable-linger <user>`. *Alternative:* run `loginctl show-user`; an extra program and its parsing for the same fact.
23. **macOS logs go to `<install-root>/logs/<unit>.log`** (owner-only directory; `StandardOutPath` and `StandardErrorPath`). Linux logs are the journal (`journalctl --user -u <unit>`). Windows captures none in 6b (a task action has no redirection without a shell, and E6 forbids one); `data.log` is null there. *Alternative:* a log under the bus root; the store directory belongs to storage.
24. **Windows file mask equivalent:** the controller creates its files through platform's owner-only helpers, which set a protected DACL, so there is no process-wide umask to set. *Alternative:* none on Windows.
25. **Three new codes**: `service_unavailable` (refused, 2), `service_unverified` (uncertain, 3), `controller_unmanaged` (refused, 2). Everything else reuses slice-1 codes (`ok`, `unchanged`, `busy`, `update_incomplete`, `release_invalid`, `root_not_found`, `usage_invalid`, `unsafe_location`, `unsupported`, `internal_error`). *Alternative:* separate `start_unverified` and `stop_unverified`; one code with `data.action` says the same with one catalogue row and one delegated vector.

## R-3 Service managers (facts the design relies on; the CI smoke confirms each)

- **systemd `--user`:** `RestartPreventExitStatus=2` suppresses restart for exit 2; `StartLimitIntervalSec`/`StartLimitBurst` belong in `[Unit]`; `UMask=0077` in `[Service]`. A user manager runs while the user has a session, or always with linger. `systemctl --user` needs `XDG_RUNTIME_DIR` (or `DBUS_SESSION_BUS_ADDRESS`) to reach it; without it the call fails, which install maps to `service_unavailable`. `ExecStart` arguments are double-quoted; inside, `\` and `"` are escaped, `%` is doubled and `$` is doubled.
- **launchd:** `KeepAlive {SuccessfulExit = false}` restarts on any non-zero exit (it cannot exclude 2); `ThrottleInterval` spaces restarts and is the rate limit (E6). `Umask` takes a decimal integer (63 for 0077). `launchctl bootstrap gui/<uid> <plist>`, `bootout gui/<uid>/<label>`, `enable`/`disable gui/<uid>/<label>`, `print gui/<uid>/<label>` (`state = running`). Without a `gui/<uid>` domain (an SSH-only session) `print gui/<uid>` fails: `service_unavailable`.
- **Task Scheduler:** a task registered by the user for itself with `LogonType` `InteractiveToken` and `RunLevel` `LeastPrivilege` stores no password and needs no administrator. `RestartOnFailure` (`Interval` at least `PT1M`, `Count`) restarts a failed task; it cannot filter exit codes. `ExecutionTimeLimit` must be `PT0S`, or the task is stopped after 72 hours. `Stop-ScheduledTask` ends the process without a graceful signal; the store's crash-safe open covers it.
- **Runners:** ubuntu needs `sudo loginctl enable-linger runner` and `XDG_RUNTIME_DIR=/run/user/$(id -u)` in the CI job (and nowhere else); macOS uses `gui/$UID`; Windows registers as the runner user, whose administrator token means the ordinary-user acceptance stays a manual check under Kent's go (as 6a R2-3).

## R-4 Lessons carried from 6a

- Spec notes are written before analyze; a later spec edit makes the analysis stale and blocks claims.
- Vector assertions match what the product can promise: rendered units are compared byte for byte (they are pure), but manager state and timing are asserted only as the product reports them.
- The store lock is held only for short phases; 6b's stop happens before the lock is taken and the start after it is released.
- One owner per shared contract file; the gate rows land in the first WP that needs them.
- The real-binary vector runner runs from the first product WP, not only at the end.

## R-5 Change requests

Listed in plan.md, "Change requests": CR-1 (6a schema widenings for E3, E4, E5), CR-2 (three new codes, E8), CR-3 (the E1 freeze row), CR-4 (the restart seam's command text).

## R-6 Post-plan R1 (2026-12-01) and the lead's rulings of 18:01Z and 18:05Z

Decisions added or changed. Each is listed with its alternative.

26. **The approval binds the live generation as a floor (R1-1).** After the stop, the check under the lock is: format, hat and origin equal, and generation ≥ the approved generation. A running bus writes between approval and stop in normal use, so requiring exact equality would make every live approval stale. A store replaced by an older copy fails the floor. *Alternatives:*
    - exact equality, which is always stale on a live bus;
    - null (the original plan), which accepted any store with the same format, hat and origin.
    Residual limit: a replacement store with the same hat and origin and a higher generation, put in place by the operator between approval and stop. That needs a deliberate operator action, so it is documented.
27. **Disable before stop, and confirm quiescence (R1-2).** On resume, `controller_stopping` without `controller_stopped` always re-runs disable, stop and confirm, whatever state is observed. `controller_starting` without `controller_started` always re-runs enable, start and readiness. *Alternative:* act on the observed state; an inactive but still enabled unit, or one with a pending restart, would be misread.
28. **One finalizer (R1-4).** Every terminal decision after `controller_stopping` goes through one function. It records `finalizing {code}`, runs the start, then closes. `refuseStoreWrite`, post-stop `approval_stale`, `post_switch_check_failed`, `previous_release_incomplete`, `snapshot_unusable` and `store_written` all return a decision instead of closing. Only results with an effect in flight (`interrupted`, `store_busy`, `update_incomplete`) leave the controller stopped. They leave the operation open, with `controller` in `effects`. *Alternative:* a wrapper around each call site; the existing closes inside the recovery path would still close first.
29. **Install lock across `controller start` and `controller stop` (R1-3, lead 18:05Z).** It is held for the whole mutation, including the readiness or stop wait. Store-lock probes are try-and-release. *Alternative:* lock only around the journal check, which leaves the race the review found.
30. **A graceful Windows stop through a stop-request file (R1-8).** The controller polls `<bus>/controller.stop` every 500 ms (all OSes; about 30 lines in `internal/api`), cancels its run context, writes the counters carry file and exits 0. Install writes the file on Windows, waits for the task to leave `Running` and the lock to free, and forces `Stop-ScheduledTask` only after the wait (`data.stop: "forced"`). *Alternatives:*
    - a new authenticated `controller.shutdown` operation (a server surface, a schema and a bearer);
    - a Windows named event (platform code, Windows only).
31. **Readiness identity (R1-9).** Before launch, a `health.ready` answer on the endpoint is refused as `controller_unmanaged` (`listener_in_use`). After launch, success needs:
    - `health.ready` `ok` with `scope.origin` equal to the endpoint origin, read with the root's trust and server name;
    - the store lock held;
    - the manager reporting `active` on a read taken after that probe.

    *Alternative:* map the listener to a process id; that is OS-specific and costs more for the same assurance.
32. **Ownership checks the registered executable (R1-5, lean).** The executable comes from systemd `show -p ExecStart`, the plist's `ProgramArguments[0]`, or the task's `Actions[0].Execute`. A mismatch, or a unit this install root has no record of, gives `controller_unmanaged` (`other_install`). There is no takeover machinery. *Alternative:* a per-bus ownership lock across install roots.
33. **Mixed versions (R1-6, lean):**
    - no new journal members, because 6a decodes with `RejectUnknownMembers`;
    - a rollback retains its own running executable (the existing `retainInstaller`) instead of the apply's;
    - restart and resume commands name the retained installer.

    A CI test builds main at 70f03056 (the last pre-6b build) and runs its `install status` and `install verify` against an install root holding a closed 6b journal. Rollback to a pre-6b release with our unit active is a documented limit. *Alternative:* a journal format version and a compatibility reader.
34. **Windows literal paths (R1-7).** The PowerShell script text is constant; the task name and paths reach it as environment variables on the child process only (`$env:...`, `-LiteralPath`). Paths containing `%` are refused, because Task Scheduler expands environment references in both `Command` and `Arguments`. The Windows smoke reads back `Execute` and `Arguments` and runs them. *Alternative:* escaping `%`; Task Scheduler has no documented escape.
35. **Test isolation fails closed, and manager output is never published (R1-10, lead 18:05Z).**
    - The product accepts `AGENT_BUS_TEST_UNIT_PREFIX` only when both roots are under the OS temporary directory.
    - The harness runs real-manager steps only with `AGENT_BUS_SERVICE_SMOKE=1` and `GITHUB_ACTIONS=true`, and only with a prefix it generated and injected into the child's environment itself. Its own filter drops inherited `AGENT_BUS_*` values.
    - The harness removes exactly the units named in its runs' results, then sweeps its own prefix.
    - Manager output is used only to parse a state or a path. It is never copied into a result, an error or a log. `show-environment` output is parsed for two variables and then discarded.
    - Tests feed a secret marker through the fake runner and assert that it appears in no envelope, stderr or log.
36. **Capability gaps (R1-12).** The harness runs a prerequisite probe (manager available) before any step of a real-manager vector, and reports a typed `capability_absent` outcome. Vectorgate gains `--allow-capability service-manager`, which accepts only that outcome. The CI job uses it on macOS only, and fails if Linux or Windows report one. Locally, without the opt-in, the outcome is `capability_absent: opt-in`. *Alternative:* treat any `SERVICE-GAP` line as a pass; that would let a registration regression through.
37. **One deadline (R1-13).** Every manager call gets `min(remaining, 20 s)` from a single invocation deadline. *Alternative:* a fixed timeout per call, which can exceed the bound.
38. **Unit-file publication (note).** A new platform helper publishes a user-owned 0600 file into an existing directory that the user owns and that is not group- or other-writable. It writes a temp file, fsyncs it, renames it and fsyncs the directory, and never changes the directory's mode. It refuses an unsafe parent. *Alternative:* the strict helper, which requires a 0700 directory and so fails on a normal 0755 `~/.config/systemd/user`.
39. **E5 (note).** The live path is taken only on actual lock contention. 6a's pointer, digest and after-read checks stay around it. `data.live.version` and `data.live.current` (version equals the active release) are reported; `ok` needs matching formats.

## R-7 Post-plan R2 (2026-12-01) and the lead's ruling of 18:10Z

40. **R2-1 is rejected by lead ruling (18:10Z).** The generation floor (item 26) stands. A live bus writes, so an ordinary write between approval and stop is accepted by design.
41. **Activation pending counts as active (R2-2).** *Alternative:* refuse while a restart is pending. That would block updates whenever a crash-looping unit needs fixing, which is exactly when an update is wanted.
42. **A run record proves identity (R2-4, R2-5).** The controller writes `controller.run` after it binds its listener and deletes it after a successful carry write. Install:
    - binds stop requests to the record's `run_id`;
    - matches the record's `pid` to the manager's main pid (systemd `MainPID`; the launchd `pid` from `print`);
    - on Windows, where the scheduler exposes no pid, accepts a record whose `run_id` is new since the launch, with the task `Running`.

    One file serves the stop binding, graceful-exit proof and readiness correlation, at about 25 api lines. *Alternatives:*
    - a pid-to-listener mapping (OS-specific);
    - a new authenticated status member (a slice-5 schema change).
43. **Recovery skips the listener pre-check (R2-5).** It is applied only to a fresh launch (the unit was not active). Recovery accepts a running instance whose run record matches the manager.
44. **Allocation marker (R2-6).** The temporary-directory test alone is replaced by a marker the harness writes in each of its roots. Harness cleanup removes only the unit names it computed from its own allocation, never names taken from a result. *Alternative:* a registry of runs (machinery).
45. **New vectors are exercised with their implementation (R2-7).**
    - Vectors still land first (P2), and each product WP runs only its own ids with `--only`.
    - The aggregate `all-ci` zero-gap gate and the CI job changes move to the last WP, after every implementation. No WP promises green CI on ids that are not yet built.
    - Coverage-bearing schemas (the two new responses, and the CR-1 code enums) land in the same WP as their vectors.

    *Alternative:* activation flags on vectors, which would mean a schema change and a second owner of the vector files.
46. **Local selection (R2-8).** Vectorgate gets `--select all-ci-local`: all-ci minus every vector with a `service:ci-only` step, reported as excluded rather than as gaps. CI passes `--require-opt-in`. With that flag, a missing opt-in is a failure, and on macOS only a verified missing `gui/<uid>` domain may be a `capability_absent` gap.
47. **Same-name check compares the arguments too (note).** The comparison covers the executable and `controller run --root <bus>`.

## R-8 Post-plan R3 (final, lead ruling 18:13Z)

48. **launchd throttle wait counts as activation pending (R3-1).** `launchctl print` reports a loaded job with no `pid` and a non-zero `last exit code`, which the adapter maps to `activating`. Anything it cannot classify is `unknown`, and an update refuses on `unknown` before any effect. *Alternative:* map it to `inactive`. Apply would then take the offline path while launchd restarts the controller mid-update.
49. **The readiness baseline is persisted (R3-2).** Before `Start`, the prior run id (or none) goes into `controller_starting.outcome`. Replay compares against that value, so a run B published before the crash is accepted when its `pid` matches the manager's (systemd, launchd), or, on Windows, when its run id differs from the baseline and the task is `Running`. Task Scheduler's `EnginePID` is not used. *Alternative:* re-observe on replay. B would then become the baseline and the healthy task would be rejected.
    - `controller start` takes the same baseline. It holds the install lock and has no journal, so a crash leaves nothing to replay, and a re-run is a fresh start. A re-run that finds a healthy, matching instance confirms it as `unchanged`.
