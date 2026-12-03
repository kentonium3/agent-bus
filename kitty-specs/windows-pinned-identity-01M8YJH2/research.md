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

**Decision.** Follow the 18:29Z lead ruling. Declare one unexported package-level hook variable per caller package, nil in production, set only by that package's tests. Use a nil guard and invoke synchronously in the caller immediately after capture. Use the same seam at the accepted-evidence/root-repair handoff.

**Rationale.** The test runs in the interval the caller relies on. A swap before starting the caller lets both observations see the replacement. Test cleanup restores the hook, and serial execution avoids interference. Plain `go test ./...` discovers the tests, which skip at runtime off Windows. [Lead ruling](decisions/DM-01M8YJNVADY4CN39SB3Q5XY8HE.md)

**Alternatives.** The new or reused build-tag options were superseded by the ruling that withdrew FR-009 and NFR-004. A harness-only injection would lack a seam at the caller's own capture.

## Swap fixtures and behavioral red evidence

**Decision.** Use two distinct objects in one temporary Windows filesystem. Replace a regular file by publishing a separately created file with `MoveFileEx(MOVEFILE_REPLACE_EXISTING)` through the existing strict atomic writer when its DACL matches the fixture. For a deliberately repairable DACL, prepare the twin with the original owner and DACL before replacing it. For directories, rename the original aside and rename a populated twin into the vacant name inside the same synchronous hook. Keep the original alive under the other name and finish both renames before returning from the hook.

**Rationale.** Require successful file replacement or both directory renames. Establish distinct IDs independently with handle-derived stats and verify matching bytes or directory contents, type, owner and DACL. Record the DACL bytes from the twin before repair so the refusal assertion detects any write. Use the same setup for the no-swap control, preserving the original at the observed name. The Windows lock fixture swaps before acquisition because the held lock denies delete sharing. [Strict Windows replacement](../../internal/platform/atomic_windows.go#L42) · [Lock sharing](../../internal/platform/lock_windows.go#L51)

**Hosted red case.** Start with a compatible data-read handle that allows read, write and delete sharing. Check that ordinary `Lstat` succeeds and that the legacy ID reopen with share mode zero conflicts while the reader is live. Release the fixture reader in the caller hook in both arms, and swap only in the swap arm. This exercises the legacy helper's ignored ID load failure while leaving the new metadata open compatible. Confirm the pre-fix failure is acceptance of the replacement, and the unchanged control succeeds, on Windows CI. If runner behavior prevents this diagnostic, preserve the observed result and resolve the red-evidence gap at review before counting FR-008 or NFR-001 as satisfied.

**Alternatives.** In-place writes preserve identity. The regular-file replacement call cannot stand in for replacement of a populated directory. A bare hosted post-capture swap can already be detected by the old helper if its self-comparison succeeded. A test that fails to compile, refuses due to a mismatched DACL, or skips the caller boundary supplies no behavioral red evidence.

## Endpoint identity and A-B-A

**Decision.** Compare the identity at the first observation to the identity at the later open or re-check, as accepted by the lead at 18:28Z.

**Rationale.** If A is present at both endpoints, the observations carry no evidence that B appeared between them. A successful re-check also establishes identity only through that re-check.

**Alternatives.** Holding namespace stability through the operation or binding a subsequent removal to a retained object requires a separate design. [Spec assumptions and non-goals](spec.md#assumptions)

## Rooted and already eager sites

**Decision.** Keep existing `Root.Lstat`, `Root.Stat` and handle `Stat` baselines, including the registration record at `record.go:286`, guard marker, stop request and migration snapshot.

**Rationale.** Go 1.27.4 rooted Windows stat opens relative to the root and calls `statHandle` (`src/os/root_windows.go:221–241`). The existing baselines already carry identity and preserve the verified parent anchor. A current-side lookup in `MatchOwnerPath` still answers which object occupies the name at re-check. The ordinary alias comparisons in configure and repair answer current spelling questions. [Existing re-check](../../internal/platform/verified.go#L47)

**Alternatives.** Converting rooted captures to an absolute-path helper would discard the parent anchor. Broad replacement of every `Lstat` or `SameFile` call would extend the mission past the audit's historical-baseline findings.
