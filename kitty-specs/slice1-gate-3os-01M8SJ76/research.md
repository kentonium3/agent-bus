# Research: Slice-1 vector gate on three OSes

Source baseline `44e40cfc`. Findings below come from static inspection.

## Decisions

| Decision | Rationale | Alternatives considered |
|---|---|---|
| Wire discovery in WP01 under lead ruling `01M8SJ7JZ7AMKM2TRBHXTJAYMK` (2026-12-01 19:44Z). After WP01 approval, collect CI evidence on the draft PR from `discovery/89-slice1-3os`, created by the orchestrator at the finalized WP01 lane’s approved head SHA for the lead check-in. Keep Ubuntu blocking and tolerate failures on macOS and Windows until WP03. | The native runners identify actual failures before the lead scopes fixes. The existing Ubuntu gate stays effective. | A separate spike was rejected in the ruling. Assuming parity from the three-OS Go test job would leave the live vectors unproven (`.github/workflows/ci.yml:19-38,90-115`). |
| Use the managed runner and existing format-2 pin on every leg. | The Slice-4a/5/6 jobs already show both native builds, the Windows suffix and summary wiring (`.github/workflows/ci.yml:128-173,175-209,235-269`). | A second runner or a reduced vector selection would bypass existing coverage. |
| Pin the 13 active preflight OS pairs in WP01. The lead audits every existing pair at check-in and WP02 applies the dispositions to the pin. Additional exclusions need lead approval and genuinely inapplicable behavior. | The existing Slice-4a guard pins vector/OS pairs (`internal/contracttest/gates/active_ids_test.go:46-99`). The live gate keeps mixed OS and harness reasons visible (`internal/buildgate/vectorgate/main.go:109-145,200-207`). | Broad OS skips and editing expectations to pass would hide failures. |
| Prove both seeded failure classes in the WP03 blocking workflow on the draft discovery PR. | Each real CI run demonstrates a named red check and two green siblings. Unseeded runs prove recovery. | Classification and exit-status unit tests support the CI proof by verifying the underlying gate behavior (`internal/buildgate/vectorgate/main.go:72-90`). |

## Exact ID selection

The current `vectorgate` CLI exposes `--bin`, `--secondary-bin`, `--select` and `--require-zero-gaps`. Its argument validation accepts only `http-only` and `all-ci` for `--select`. The gate derives the ID list before passing it into the runner's internal `Options.Only`, and the existing modes skip `ci:false` cases. There is no caller-facing exact-ID selector. A lead ruling requiring a targeted `ci:false` run activates WP02 T005’s contract-first subtask. [Flags and runner call](../../internal/buildgate/vectorgate/main.go#L33) [Selection logic](../../internal/buildgate/vectorgate/main.go#L113)

## Current OS declarations

There are 325 vectors. The existing exact `ci:false` pin in `internal/contracttest/run/conformance_test.go:133-137` lists `lx-expired-before-sweep`, `rh-power-loss`, `rh-durable-publication` and `st-request-expiry`. With 321 selected vectors on each OS, the baseline is 963 selected OS/vector pairs, 950 expected to execute and 13 active exclusions (Linux 0, macOS 1, Windows 12).

WP01 verifies the 13 active pairs with managed `run.PendingReasons`, including effective suite setup, vector overrides, fixture parents and nested steps (`internal/contracttest/run/preflight.go:31-65,87-98,104-123`). Static inspection found no extra pairs from fixture inheritance. The lead check-in records **KEEP** with the reason the contract genuinely cannot apply, or **RUN NATIVELY** with the evidence needed, for each pair. WP02 applies the audit and updates the active pin.

| Active vector/GOOS pair | Current reason and source | Lead disposition and rationale |
|---|---|---|
| `cl-configure/windows` | Explicit `0775` mode (`docs/design/slice-1-contracts/vectors/cli-local.json:178`, `internal/contracttest/run/registry.go:136`). | Pending |
| `cl-install/windows` | `loosen_config_dir` with `0775` (`docs/design/slice-1-contracts/vectors/cli-local.json:595-598`, `internal/contracttest/run/registry.go:88`). | Pending |
| `cl-provider-floor/windows` | Explicit `0700` directory mode (`docs/design/slice-1-contracts/vectors/cli-local.json:687-691`, `internal/contracttest/run/registry.go:136`). | Pending. Candidate for RUN NATIVELY. |
| `cl-install-conversation/windows` | Explicit `0700` directory mode (`docs/design/slice-1-contracts/vectors/cli-local.json:905-909`, `internal/contracttest/run/registry.go:136`). | Pending. Candidate for RUN NATIVELY. |
| `cli-discard/windows` | Explicit `0600` file mode (`docs/design/slice-1-contracts/vectors/cli.json:2067-2071`, `internal/contracttest/run/registry.go:136`). | Pending |
| `cli-retry-key-file/windows` | Explicit `0600` file mode (`docs/design/slice-1-contracts/vectors/cli.json:2294`, `internal/contracttest/run/registry.go:136`). | Pending |
| `cli-register-wrong/windows` | Explicit `0600` file mode (`docs/design/slice-1-contracts/vectors/cli.json:3704`, `internal/contracttest/run/registry.go:136`). | Pending |
| `rec-attach-rotation-lost/windows` | Explicit `0700` directory mode (`docs/design/slice-1-contracts/vectors/cli-recovery.json:294-298`, `internal/contracttest/run/registry.go:136`). | Pending. Candidate for RUN NATIVELY. |
| `cl-run/windows` | Timed CLI signal (`docs/design/slice-1-contracts/vectors/cli-local.json:397`, `internal/contracttest/run/preflight.go:87-95`). | Pending |
| `cli-interrupted/windows` | Timed CLI signal (`docs/design/slice-1-contracts/vectors/cli.json:3782`, `internal/contracttest/run/preflight.go:87-95`). | Pending |
| `rec-ack-nonce-lost/windows` | Nonce-aware channel candidate assertion (`docs/design/slice-1-contracts/vectors/cli-recovery.json:1039-1043`, `internal/contracttest/run/provider.go:37-43`). | Pending |
| `cli-kill-after-send/darwin` | Relay-reply signal needs Linux socket ownership (`docs/design/slice-1-contracts/vectors/cli.json:4112-4114`, `internal/contracttest/run/relay.go:77-89`). | Pending |
| `cli-kill-after-send/windows` | Relay-reply signal needs Linux socket ownership (`docs/design/slice-1-contracts/vectors/cli.json:4112-4114`, `internal/contracttest/run/relay.go:77-89`). | Pending |

The package has three more declared OS pairs outside `all-ci`. Audit them at the same check-in and preserve the exact `ci:false` pin. If a RUN NATIVELY ruling requires the conditional selector, record its targeted result separately from the `all-ci` totals.

| Vector/GOOS pair outside `all-ci` | Current reason and source | Lead disposition and rationale |
|---|---|---|
| `rh-durable-publication/windows` | Timed CLI signal (`docs/design/slice-1-contracts/vectors/rehearsal.json:194`, `internal/contracttest/run/preflight.go:87-95`). | Pending |
| `rh-power-loss/darwin` | Relay-reply signal needs Linux socket ownership (`docs/design/slice-1-contracts/vectors/rehearsal.json:44-46`, `internal/contracttest/run/relay.go:77-89`). | Pending |
| `rh-power-loss/windows` | Relay-reply signal needs Linux socket ownership (`docs/design/slice-1-contracts/vectors/rehearsal.json:44-46`, `internal/contracttest/run/relay.go:77-89`). | Pending |

Windows already creates owner-only directories for `make_dir` with `0700` (`internal/contracttest/run/files.go:108-116`). Check whether narrowing the explicit-mode preflight (`internal/contracttest/run/registry.go:136`) enables those cases while preserving actual mode constraints. Mixed or nested reasons, non-OS reasons, unexpected pending and missing IDs stay visible through the existing vectorgate controls (`internal/buildgate/vectorgate/vectorgate_test.go:126`, `internal/buildgate/vectorgate/main.go:200-218`).

## Platform risks to check

| Risk | Static evidence and discovery question | Status |
|---|---|---|
| POSIX modes and owner checks | Windows mode-dependent cases already preflight out, while attach state and wake fixtures still need real owner-only ACLs. Compare `internal/contracttest/run/files.go:81-125,331-363`, `internal/install/wakeconfig.go:44-69` and `internal/platform/owner_windows.go:125-162`. On macOS check inherited permissions and exact mode/UID validation (`internal/platform/owner_unix.go:60-76`). | predicted; to confirm in discovery |
| Path separators and contract encoding | Windows workspace paths, CLI arguments and response assertions can disagree about slash-rooted versus native drive/UNC forms (`internal/contracttest/run/files.go:36-55`, `internal/contracttest/run/run.go:374`, `internal/platform/path.go:15-48`). D51 gives the wake command `native_abs_path` because the provider launches it directly. `prepareWake` publishes the native absolute executable and the harness checks file identity (`docs/design/slice-1-contracts/freeze.md:296`, `internal/install/wakeconfig.go:72-85`, `internal/contracttest/run/provider.go:162-171`). | predicted; to confirm in discovery |
| Signals, process groups and cancellation | Compare timed interruption and relay-triggered kill (`docs/design/slice-1-contracts/vectors/cli.json:3782,4112`, `internal/contracttest/run/cli.go:130-177,225`). Check remaining live attach and managed shutdown on both OSes. Unix uses process groups. Windows tries Ctrl-Break and can fall back to killing the child, reporting a graceful-stop failure (`internal/contracttest/run/server.go:112`). Group failures with the same confirmed cause and retain each affected ID. The provider closes stdin to reap attach on cancellation (`internal/contracttest/run/server_unix.go:13-43`, `internal/contracttest/run/server_windows.go:12-26`, `internal/contracttest/run/provider.go:244-266`). | predicted; to confirm in discovery |
| Executable resolution | Confirm native .exe suffixes for both CI binaries, plus absolute executable resolution under isolated actor directories. The vector runner calls `exec.CommandContext` and changes the working directory (`.github/workflows/ci.yml:147-157`, `internal/contracttest/run/cli.go:33-71`). Install vectors bind `provider.program` into `--provider-program` (`docs/design/slice-1-contracts/vectors/cli-local.json:723-733`). | predicted; to confirm in discovery |
| Symlinks and reparse points | The workspace resolves temp-directory links. Verify canonicalization and rooted access on macOS, including temp paths under symlinked directories, and Windows reparse-point refusal in owner-checked paths (`internal/contracttest/run/run.go:220-229`, `internal/platform/owner_unix.go:60-75`, `internal/platform/owner_windows.go:125-150`). | predicted; to confirm in discovery |
| Line endings | CLI stdout framing requires a JSON document followed by LF. Check generated output, checkout conversion and provider message splitting on Windows (`internal/contracttest/match/cli.go:24-26,48-55`, `.github/workflows/ci.yml:25-29,93-95`, `internal/contracttest/run/provider.go:322-325`). | predicted; to confirm in discovery |
| Temp-directory lengths | The harness nests actor homes and state under a canonical temp path, then install stages a wake file in another temp directory. Check long Windows paths and macOS path expansion when temp links resolve (`internal/contracttest/run/run.go:220-229`, `internal/contracttest/run/cli.go:33-41`, `internal/install/wakeconfig.go:124-132`). | predicted; to confirm in discovery |
| Loopback and ports | Every managed vector, including CLI cases, needs loopback. The managed target reserves and releases ephemeral ports and checks a loopback listener. The counting proxy uses IPv4 loopback. Check bind, reuse and address-family assumptions during startup and restart on both OSes (`internal/contracttest/run/target.go:40-65,109-121`, `internal/contracttest/run/proxy.go:32-36`, `internal/contracttest/run/server.go:124-145,177-189`). | predicted; to confirm in discovery |
| Windows fake provider | The attach fixture uses `fake_provider` (`docs/design/slice-1-contracts/vectors/cli-attach.json:154-167`). The harness copies its executable to `provider.exe` on Windows and launches it directly. It uses no .cmd wrapper. Confirm binding, launch, wake-config argument quoting and child cleanup (`internal/contracttest/run/provider.go:26,66-114,244-266`, `internal/buildgate/vectorgate/vectorgate_test.go:17`). | predicted; to confirm in discovery |

## Discovery results

At the lead check-in after WP01 approval, record the draft PR (base `main`), approved WP01 lane branch from the finalized lane manifest and its head SHA, `discovery/89-slice1-3os` head SHA, base SHA, tested PR merge SHA, run ID and attempt. Hold pushes to discovery during the evidence run. Use the native managed gate for SC-001. The stub conformance suite allows `managed-only` pending outside Linux (`internal/contracttest/run/conformance_test.go:182`). On each leg, record the successful format-2 build and evidence that its binary was invoked for `st-migrate-format-2` (`docs/design/slice-1-contracts/vectors/store-migrate.json:319`, `internal/contracttest/run/probe.go:39`). A pass proves invocation. A genuine failure with invocation proved and a reconciled report goes to WP02. A missing build or invocation leaves discovery incomplete. Clean reruns require a passing probe.

For each OS, record the raw outcomes of both build steps and the gate step, build and gate minutes, and a reference to the summary with both gate output streams. Reconcile the IDs with `executed + excluded + failed + gaps = 321`, counting passing executions in the executed bucket. Record every exclusion, failure and gap by ID and reason, and enter explicit zeros for empty categories. An empty, cancelled or unreconciled run, or a setup failure before vectors on any OS, is incomplete. The orchestrator reruns failed or affected jobs and records each attempt. For a WP01 wiring defect, reopen WP01 through a review-cycle rejection, obtain re-approval after the fix and repeat discovery against the new approved lane SHA. Record the original attempts, the replacement evidence and any lead waiver that permits WP02 to start with gaps in discovery evidence. Vectors execute serially within each leg (`internal/contracttest/run/run.go:50`). Hosted timing and cost remain pending the measured runs.

| OS | Build and gate outcomes and minutes | ID reconciliation, findings and summary |
|---|---|---|
| Ubuntu | Pending | Pending |
| macOS | Pending | Pending |
| Windows | Pending | Pending |

Record both hygiene results for initial publication and later discovery pushes. Record the lead’s exclusion rulings and WP02 scope at the check-in. For WP02, record all three native reruns against the final pin from the pre-approval candidate merge on discovery. Use the same lane branch and SHA, discovery head, base, tested PR merge SHA, run ID and attempt, and per-OS evidence fields as WP01. Record which candidate SHA Astra approved and repeat the run for any changed candidate. For WP03, record the approved lane head and resulting discovery merge head, then the two seeded runs and both clean recoveries with the same SHA and CI fields before closing the draft unmerged.
