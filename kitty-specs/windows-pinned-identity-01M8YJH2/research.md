# Research: Windows pinned file identity

The #125 security post-plan audit traced 21 production `os.SameFile` calls under `internal` and `cmd`, excluding `internal/contracttest`. It traced the inputs back to their original observations. The mission spec and its amendments govern where the earlier #125 design differs.

## One handle for the Windows capture

**Decision.** Use `f.Stat()` on a single no-follow metadata handle on Windows. Return its `os.FileInfo` and close the handle before returning. Use `os.Lstat` on Unix.

**Rationale.** In Go 1.27.4, ordinary Windows path stat can return attributes and a stored name for deferred identity resolution (`src/os/stat_windows.go:34–47`). `SameFile` delegates to Windows comparison (`src/os/types.go:69–75`), which attempts to load the IDs even when both arguments are the same value (`src/os/types_windows.go:353–362`). That load reopens the path, then saves the volume serial and file index and clears the path only on success (`src/os/types_windows.go:321–336`). A failed load can be retried later. Even a successful load can combine attributes of one object with the ID of another. `File.Stat` calls `statHandle` (`src/os/stat_windows.go:17–22,108–123`), and the Windows handle-derived stat sets attributes, reparse data and ID from that handle (`src/os/types_windows.go:44–80`). Unix path stat already supplies device and inode.

**Alternatives.** Keeping `lstatPinned` and checking the self-comparison boolean would reject an ID load failure but would still allow the split observation. An additional following `StatPinned` helper has no audited historical-baseline caller.

## Windows open flags and sharing

**Decision.** Reuse `openWindowsObject` with `FILE_READ_ATTRIBUTES` and `shareReplace`. That helper opens an existing entry with `FILE_FLAG_OPEN_REPARSE_POINT | FILE_FLAG_BACKUP_SEMANTICS`, and `shareReplace` includes read, write and delete sharing.

**Rationale.** Backup semantics permit directory handles. Opening the final reparse point itself lets caller checks reject a junction in regular paths while serving the existing explicit repair of the install-pointer junction. Read, write and delete sharing allow compatible opens while capture is active. Prompt close keeps a metadata handle out of subsequent owner verification, DACL work, lock acquisition and rename. The helper already preserves Windows extended paths. [Windows open implementation](../../internal/platform/owner_windows.go#L140)

**Alternatives.** A zero-share open can conflict with another handle, including the program's own readers. Retaining the handle across caller work would change resource lifetime and sharing behavior. Reusing `OpenVerifiedOwner` for capture would require a baseline and impose owner verification on a metadata observation.

## Swap hook

**Decision.** Follow the 18:29Z lead ruling. Declare one unexported package-level hook variable per caller, nil in production and set only by the owning package’s tests. Use `repairSwapHook`, `hostedFeatureSwapHook` and `stageReleaseSwapHook` in `internal/install`, and `registrationSwapHook` in `internal/service`. Use a nil guard and invoke synchronously in the caller immediately after capture. Use the same seam at the accepted-evidence/root-repair handoff.

**Rationale.** The test runs in the interval the caller relies on. A swap before starting the caller lets both observations see the replacement. Keep hook tests and their ancestors serial. Join all hook users before cleanup restores the variable. Reuse the existing hosted-read callback to reach the real verifier. Plain `go test ./...` discovers the swap entry points in portable `_test.go` files. They skip when `runtime.GOOS != "windows"`. Put fixture code that requires Windows APIs in helper-only `_windows_test.go` files with matching non-Windows stubs. [Lead ruling](decisions/DM-01M8YJNVADY4CN39SB3Q5XY8HE.md)

**Alternatives.** The new or reused build-tag options were superseded by the ruling that withdrew FR-009 and NFR-004. A harness-only injection would lack a seam at the caller's own capture.

## Swap fixtures and behavioral red evidence

**Decision.** Use two distinct objects in one temporary Windows filesystem. Replace a regular file by publishing a separately created file with `MoveFileEx(MOVEFILE_REPLACE_EXISTING)` through the existing strict atomic writer when its DACL matches the fixture. For a deliberately repairable DACL, prepare the twin with the original owner and DACL before replacing it. For directories, rename the original aside and rename a populated twin into the vacant name inside the same synchronous hook. Keep the original alive under the other name and finish both renames before returning from the hook.

**Rationale.** Require successful file replacement or both directory renames. Establish distinct IDs independently with handle-derived stats and verify matching bytes or directory contents, type, owner and DACL. Record the DACL bytes from the twin before repair so the refusal assertion detects any write. Use the same setup for the no-swap control, preserving the original at the observed name. The Windows lock fixture swaps before acquisition because the held lock denies delete sharing. [Strict Windows replacement](../../internal/platform/atomic_windows.go#L42) · [Lock sharing](../../internal/platform/lock_windows.go#L51)

**Hosted red case.** Go’s legacy ID reopen requests zero desired access and zero sharing (`src/os/types_windows.go:321`). A fixture reader may allow that reopen, in which case a swap after `lstatPinned` returns is too late. A fixture that forces the first reopen to fail also leaves a retry pending while the real verifier or acquired lock holds a data handle. The unchanged case can refuse there.

Use the deterministic split between the old helper’s path `Lstat` and the ignored `os.SameFile(info, info)`. In the pre-fix instrumented head, run the hook in that gap, after the successful ordinary-file path stat and before anything resolves the ID. Swap A for B there in the swap arm and keep A in the control. The lazy reopen should succeed against B in the swap arm and A in the control, with no fixture reader or verifier handle held. Use ordinary non-reparse fixture files so the successful `GetFileAttributesEx` fast path returns a lazy stat. Observe the original self-comparison’s result without changing the caller’s behavior. Require it to succeed in both arms and check the resulting cached ID against independent handle-derived IDs. Keep diagnostic comparisons off the caller’s baseline until the original self-comparison has run. Require the real hosted verifier and lock to accept B on the pre-fix swap arm (the intended red) and accept A on the pre-fix no-swap arm. On the fixed head, invoke the hook after the one-handle metadata capture closes. The same swap and acceptance assertions must then pass. Save both old-head outcomes on Windows CI for each hosted caller. A platform or filesystem that fails to exercise the intended old-head behavior leaves the evidence requirement open.

For a hosted lock capture failure other than confirmed absence, count attempts at the acquisition call boundary and require zero. A downstream lock failure can produce the same unsafe response. Test confirmed absence separately.

**Alternatives.** In-place writes preserve identity. Replacing a regular file does not exercise a populated directory swap. Compilation failures, a fixture that skips the intended boundary, and unrelated permission failures do not establish behavioral red.

## Registration directory and staging outcomes

A registration-directory mismatch at either verified open invalidates the exclusion inventory. Report the directory and return the existing read error so repair exits before traversal. An individual untrusted record can still be reported and excluded. The second-open pre-fix test must check the report because an error alone already stops the walk.

The first existing-final observation in `stageRelease` is the baseline for rooted verification. A boolean alone conflates a verified directory with corrupt contents and a directory whose identity could not be established. Propagate the unsafe result before cleanup and publication, and compare against the first identity at the discard re-check for known corrupt contents. The cleanup and publication assertions belong at `stageRelease`.

## Repair evidence and enumeration boundary

Capture each file read through `readRepairEvidence` eagerly before its owner-verified read, and carry the root accepted by the evidence check into `fix(root)`.

Go’s Windows directory enumeration can fall back from ID-bearing directory info to an info class that defers ID resolution (`src/os/dir_windows.go` and `src/os/types_windows.go`). The accepted enumeration assumption treats the listing as candidate names. The first rooted child capture supplies the trusted type and identity, and the per-child comparison starts at that capture. [Spec assumptions](spec.md#assumptions)

## Deferred to #126

The lead’s 2026-12-03 18:45Z ruling defers FR-012 (journal-directory binding and rooted walk classification and descent), FR-013 (the managed-file one-handle metadata check), and all six post-plan round 2 findings from `postplan3-review.md`.

1. Carry the identities from repair of `units` and `install.lock` into registration and lock acquisition respectively.
2. Capture managed-file walk entries with metadata-only access and exercise the corresponding unchanged-file control through full repair.
3. Propagate staging identity failures through apply and fresh staging, and exercise the cleanup re-check in its own pair.
4. Carry walk-captured IDs into pruning.
5. Verify the named final entry without following a replacement junction at the second `units` open and the journal reopen.
6. Acquire a captured hosted lock with an open-existing operation and verify disappearance leaves the path absent.

Issue #126, **install/repair identity hand-offs (same-UID class)**, is related to #119, rare and unscheduled. An intervening swap in the owner-only directories requires a same-UID process. D73 places hostile same-UID code outside the bus’s boundary. #125 focuses on failing closed when each in-scope caller detects a mismatch at its own check. [Lead ruling](spec.md#amendments)

## Endpoint identity and A-B-A

**Decision.** Compare the identity at the first observation to the identity at the later open or re-check, as accepted by the lead at 18:28Z.

**Rationale.** If A is present at both endpoints, the observations carry no evidence that B appeared between them. A successful re-check establishes identity through that re-check and assumes the filesystem did not reuse the original volume-serial and file-index pair after deletion. Fixtures verify that their own objects have distinct IDs.

**Alternatives.** Holding namespace stability through the operation or binding a subsequent removal to a retained object requires a separate design. [Spec assumptions and non-goals](spec.md#assumptions)

## Rooted and already eager sites

**Decision.** Keep existing `Root.Lstat`, `Root.Stat` and handle `Stat` baselines, including the registration record at `record.go:286`, guard marker, stop request and migration snapshot.

**Rationale.** Go 1.27.4 rooted Windows stat opens relative to the root and calls `statHandle` (`src/os/root_windows.go:221–241`). The existing baselines already carry identity and preserve the verified parent anchor. A current-side lookup in `MatchOwnerPath` still answers which object occupies the name at re-check. The ordinary alias comparisons in configure and repair answer current spelling questions. [Existing re-check](../../internal/platform/verified.go#L47)

**Alternatives.** Converting rooted captures to an absolute-path helper would discard the parent anchor. Broad replacement of every `Lstat` or `SameFile` call would extend the mission past the audit's historical-baseline findings.
