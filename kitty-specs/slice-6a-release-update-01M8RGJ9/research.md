# Research: slice 6a

## R-1 Survey (read-only, at main fa4bdf7d)

- **install** (1,481 lines): `configure.go` (client config), `controller.go` (controller configure), `restore.go` (offline restore: snapshot checks, `backupMaintenanceDB`, `copyMaintenanceFile`, `replaceMaintenanceDB`), `compact.go`, `migratereport.go` (`controller migrate --plan` and `--journal`), `wakeconfig.go`, `issuance_cleanup.go`. No pointer, release or journal code exists.
- **cli:** commands are `define(...)` rows in `internal/cli/commands.go`; local handlers are wired by `cli.LocalHandlers` (`internal/cli/render.go:179`) from `cmd/agent-bus/dispatch.go`. The harness runs each actor with its own `HOME`, `XDG_CONFIG_HOME` and `XDG_STATE_HOME`, and steps may add environment variables.
- **platform** (1,109 lines): `WriteAtomic` (`atomic.go`); on Windows `replaceFile` uses `MoveFileEx(REPLACE_EXISTING | WRITE_THROUGH)` and falls back to `Root.Rename` plus a best-effort directory flush (kentonium3/agent-bus#24). `ClientStateDir` resolves `XDG_STATE_HOME/agent-bus`. No symlink or junction code exists.
- **storage/migrate:** `ReadFormat(root)` probes the format through a shared offline open that decodes `storage/meta` with an open shape, so it reads any format. `storage/meta.generation` is the store-wide generation (every write bumps it). `Migrate` snapshots first and returns `steps[].generation_after` and the snapshot path.
- **controller migrate --plan** (in the pinned format-2 build too) reports `from_version`, `to_version` and `pending`, refuses a newer format with `migration_required`, and changes no bytes.
- **contract:** the runtime catalogue is the embedded slice-1 `catalogue.json` (`internal/contract/catalogue.go:10`); the slice-1 envelope schema closes `code` to 38 codes. 12 of the 13 install codes this slice emits are absent from it; `approval_stale` is present.
- **status:** `LoadCounters` fails start on any unregistered carry name (`internal/status/counters.go:110-113`). `local.log-line:1` closes its `event` enum.
- **CI:** `vectors-slice5` builds HEAD and the format-2 pin (`FORMAT2_PIN`), runs the slice-5 vectorgate with `--secondary-bin`, then the rehearsals, failing on a skipped migration rehearsal.
- **e2e:** `setupRehearsal`, `assign`, `delivery`, `assertRollbackObligation` and the two-binary pattern of `TestMigrationRollbackRehearsal` are reusable for XV-27.
- **Python predecessor** (read for ideas only): an `update --plan --source P --sha256 D` flow pinned the archive digest supplied independently, refused on a missing or mismatched digest, and journalled plan, flip and apply phases. 6a keeps the posture (an independent pin; a journal) and drops the shape (catalogue files, skill bindings, suite registries).

## R-2 Size (measured at fa4bdf7d)

contract 1,117/1,150; platform 1,109/1,140; storage 3,151/3,250; identity 979; governance 1,296; membership 3,364/3,400; messaging 2,064; roster 324; manager 546; status 1,490/1,600; api 1,691/1,750; cli 4,206/4,250; install 1,481/5,200; launcher 117; wake 1,064; total 23,999/30,000. Estimates and the gate verdicts are in plan.md "Size gate per component".

## R-3 Decisions

Each decision with its alternative.

1. **Pin the manifest, not the package.** One sha256 covers every OS and architecture, and the manifest binds each artefact by sha256 and size. *Alternative:* pin each package (the Python predecessor's posture): one pin per platform, and nothing describes the release's store format. D2 allows either; the manifest pin is the lean one.
2. **Sources:** an absolute local directory, or `github:<tag>` with a constant base URL for this repository. *Alternative:* a general `https://` URL source; rejected by D2 (only this repository's release).
3. **Network failures are `source_unreachable`, and `source_denied` is not emitted.** A public release needs no credential, so a 401 or 403 is not an access decision about this client. *Alternative:* map 401/403 to `source_denied`; it would need a credentialed source to mean anything and a vector that 6a cannot produce without one.
4. **The unreachable-source vector uses `HTTPS_PROXY` pointing at a closed local port.** The default transport honours it on every OS, so CI never touches the network (D5) and the product has no test hook. *Alternative:* a hidden base-URL override in the product binary; rejected as an attack-surface widening even with the pin.
5. **The approval digest covers release, scope and `from`.** A change of the active release since approval makes it stale. *Alternative:* release and scope only (D7's minimum); then an approval given for an update from A silently applies from B.
6. **Approval is `--approve <digest> --yes`.** The digest says which numbered choice; `--yes` is the non-interactive confirmation D7 names. *Alternative:* `--yes` alone approving the current plan; then the operator never binds the approval to what they read.
7. **No interactive prompt; `declined` is not emitted.** *Alternative:* a TTY prompt; more code and a second path to test, for one operator.
8. **Switch first, then migrate with the new release's binary through the pointer.** Every effect is after the switch, so "before the switch nothing moved" is exactly `staging_failed`, and the new release migrates its own store. *Alternative:* migrate with the staged binary before the switch; then a migration failure leaves a store the current release cannot serve while the result claims the current release is untouched.
9. **The health check uses only `controller migrate --plan` and `--help`.** The previous release may be older and lack `install`; the same check then verifies a rollback. *Alternative:* a new `install verify` self-check in the new binary; it cannot verify the pinned previous release.
10. **The rehearsals fail the check with a mispackaged manifest** (a `store_format` that disagrees with the binary). This is a real failure mode and needs no fault hook in the product. *Alternative:* an environment fault hook in the binary; rejected (a test path in the product).
11. **Rollback (b) puts the snapshot back without the slice-5 identity reset or stall.** The generation gate proves no write since the snapshot, so the snapshot is the current state at the old format; XV-27 requires the delivery to stay pending, which the slice-5 stall would break. *Alternative:* run the previous release's `controller restore`; it revokes every credential and stalls every open obligation's delivery (5b's rehearsal shows `stalled`), contradicting XV-27.
12. **The generation is read with a format-agnostic probe** (`migrate.ReadStamp`), so an older installer can read a newer store's generation. *Alternative:* ask the new release (`controller migrate --journal`); it opens strictly and cannot report the current generation.
13. **One open operation, under `install.lock`.** *Alternative:* concurrent operations; no real use.
14. **Journal: one JSON document per operation, rewritten with the strict durable replace after each step.** *Alternative:* append-only JSONL with fsync per line; needs torn-line handling for no gain at a handful of records.
15. **Pointer record beside the link.** The link is what executes; the record carries `previous`, `root` and the migration facts rollback needs. *Alternative:* derive everything from journals; slower and fragile once journals accumulate.
16. **One previous release; after a rollback `previous` is null.** *Alternative:* a release history; no real use yet.
17. **No release garbage collection in 6a.** *Alternative:* keep N releases; deferred until disk use matters.
18. **Install root default `<ClientStateDir>/install`, overridable with `--install-root`.** It reuses the existing directory helper (no platform growth) and is per user. *Alternative:* a new `ClientDataDir` (`XDG_DATA_HOME`); a better home for binaries, at the cost of platform lines over a full gate.
19. **One `internal/install` package; later WPs join through handler variables.** *Alternative:* subpackages; each needs an `allowedEdges` row.
20. **`unsafe_location` (role `install_root`) for an unsafe install root.** It exists, with the right meaning. *Alternative:* `protected_path_unsafe`, a new code and vector for the same refusal.
21. **The restart seam returns `agent-bus controller run --root <root>` in 6a.** It is the only start command that exists; 6b replaces it. *Alternative:* `null`; the catalogue's next step for `restart_required` names `next_step.command`.

## R-4 Windows pointer and durability

- **R-4.1 junction swap.** `FSCTL_SET_REPARSE_POINT` on an existing mount point with a new mount-point buffer replaces the target in one metadata operation; `FlushFileBuffers` on the junction handle (opened with write access and `FILE_FLAG_OPEN_REPARSE_POINT | FILE_FLAG_BACKUP_SEMANTICS`) is the barrier. x/sys v0.29.0 provides `DeviceIoControl`, `FSCTL_SET_REPARSE_POINT` and `IO_REPARSE_TAG_MOUNT_POINT`; the buffer layout is built locally.
- **R-4.2 fallback if the runner disagrees.** If in-place replacement is refused, use `current` -> `current.old-<op>` (rename), `current.next-<op>` -> `current` (rename), remove the old one; a crash between the renames leaves no `current`, and the journal's `switched` step resumes it. WP03 decides on the runner's evidence and records it.
- **R-4.3 kentonium3/agent-bus#24's three points.** (1) An equivalent barrier: yes, for files that nothing else should hold — the strict replace retries the write-through `MoveFileEx` and never falls back. (2) "Published; durability not confirmed": not needed for restore, because the store is stopped and the strict path fails closed. (3) `TestReplaceFileFallbackFlush` already runs on the Windows runner (`ci.yml`), plus a new strict-path test.
- A volume-level flush needs administrator rights; rejected.

## R-5 Change requests

CR-1 (the runtime catalogue and envelope for 13 codes), CR-2 (`rollback_unverified`'s next step for the store-written refusal) and CR-3 (a log event for dropped carry counters) are stated with options and recommendations in plan.md "Contract changes and change requests". The D6 erratum is mandated.

## R-6 Not taken from kentonium3/agent-bus#38

Items 2 (the pinned family list), 3 (the vector schema `$id` reuse), 4 (restore as rollback) and 5 (duplicated lists) are not needed by 6a. Item 3's pattern repeats in slice 6's vector (and, under CR-1 (a), envelope) extension; it stays a note on kentonium3/agent-bus#38.

## R-7 Post-plan review R1 (2026-12-01)

The dispositions are in plan.md, "Post-plan review R1 revision". The decisions it changes, each with its alternative:

1. **The rollback case comes from the observed store stamp, not the child's reply (R1-1).** `generation_after = pre_generation + (format_now − pre_format)`, because each step adds exactly one generation (`internal/storage/migration.go:315`). *Alternative:* trust the reply, or read `--journal`. A lost reply, or a store at an intermediate format, defeats both.
2. **No maintenance fence (R1-2).** Every opener refuses a store at another format, and the gate catches any write. *Alternative:* a lock handoff to the child. That is new cross-binary machinery the pinned binary cannot honour.
3. **No two-rename Windows fallback (R1-3).** It has an interval with no `current`, which FR-005 forbids. *Alternative:* keep it with journal resume. Rejected.
4. **The resume command names the retained installer executable (R1-6).** *Alternative:* resolve through `current`, which can be an older release without `install`.
5. **The carry file is moved aside on rollback (R1-8).** It loses a few counter increments, which §9 item 15 accepts. *Alternative:* filter the carry for the previous release's names. The installer cannot know an older binary's registry.
6. **The (b) failure comes from a harness-built wrapper release (R1-9).** The wrapper migrates for real through HEAD, then fails the strict-open probe. *Alternative:* a linker-set fault variable in the product. Rejected: a fault path in product code.
7. **The interruption uses a harness stall release with a ready marker (R1-12).** *Alternative:* the harness holds the store lock, which races preflight.
8. **CR-1 (b′) (R1-11):** a slice-1 catalogue entry may name the package whose vectors cover it. *Alternatives:* placeholder vectors in slice 1; or (a) with an envelope extension and a second runtime catalogue.
9. **CR-4 (newer-format advice) is deferred by lead ruling to kentonium3/agent-bus#77 (P3) (R1-13; corrected 2026-12-01 by post-plan R2-13).** The refusal is safe, and the text predates 6a.

## R-8 Post-plan review R2 (2026-12-01)

The dispositions are in plan.md, "Post-plan review R2 revision". Changed decisions, each with its alternative:

1. **Migration evidence comes from the committed rows under the lock (R2-1).** *Alternative:* the R1 formula, which breaks when the previous server writes between the intent and the migration.
2. **The store lock is held through the pointer flip (R2-2).** *Alternative:* rely on format checks. HEAD's `controller migrate` and the pinned `controller restore` would still act on a restored store.
3. **The Windows first-install junction is published under a temporary name (R2-3).** *Alternative:* create `current` in place, which can leave a plain directory behind.
4. **A retained installer copy under the install root (R2-6).** *Alternative:* the journalled path of whatever binary ran the apply, which has no retention guarantee.
5. **Delegated coverage is test metadata plus a repo-level gate (lead ruling 10:22Z).** *Alternative:* `covered_in`, which makes slice-1 validation depend on a sibling package.
6. **An insecure redirect is `source_unreachable`; a disallowed `--source` is `usage_invalid` (R2-13).** *Alternative:* `release_untrusted`, which D2 reserves for a digest mismatch.

## R-9 Post-plan review R3 (2026-12-01)

1. **One chain or refuse (R3-1, lead ruling 10:29Z).** *Alternative:* attribute rows across invocations. That is disambiguation machinery, and the lead ruled it out. Ambiguity goes to the forward fix, which §9 item 15 accepts.
2. **Always copy the installer (R3-2).** *Alternative:* record the immutable release path in the skip branch. That is two paths to test instead of one.
3. **Helper termination is confirmed by EOF on a loopback connection (R3-3).** *Alternative:* wait on the PID. The helper is the installer's child, not the harness's, so the harness cannot wait on it.
4. **A distinct evidence lock function (R3-6).** *Alternative:* change `storage.LockRoot`. That breaks callers that other WPs own.
