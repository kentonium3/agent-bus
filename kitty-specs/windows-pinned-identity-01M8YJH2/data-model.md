# Data Model: Windows pinned file identity

## Captured observation

| Field | Meaning |
|---|---|
| Type and mode | The observed file, directory or link type and mode. |
| Attributes | Metadata of the observed object, including Windows reparse information. |
| Identity | Windows volume serial and file index held by Go's `os.FileInfo`, or Unix device and inode. Compare with `os.SameFile`. |

On Windows all fields come from `f.Stat()` on one no-follow handle, closed before return. A successful observation never needs to reopen its path to recover its identity. Unix `os.Lstat` captures its fields in one call. An observation error yields no trusted baseline. The hosted lock distinguishes confirmed absence (`os.ErrNotExist`) from other failures. The identity comparison assumes IDs stay distinct across the interval. A delete and recreate may reuse an ID.

| Baseline | Consumer and outcome |
|---|---|
| Repair entry | The existing DACL repair verifier compares the eager observation before writing permissions. |
| Repair evidence file | The owner-verified read handle must match the captured file before repair accepts its bytes. |
| Install root before evidence acceptance | `fix(root)` uses the identity of the root accepted by the evidence check. |
| Registration directory | The first verified handle and opened root must match the captured directory before enumeration. Mismatch yields an untrusted report and read error. |
| Staged release directory | `stageRelease` carries its existing-final identity into verification and any discard re-check. The verifier captures its own eager baseline at `stage.go:192` when needed. A verified corrupt final release can enter recovery. An unsafe existing-final identity yields refusal without discard or publication. |
| Hosted record and lock | Compare the captured record to the read handle and the captured lock to the post-acquire observation. Only confirmed absence permits the lock’s absent-entry branch. |

Enumeration supplies candidate names. The first rooted child capture is the trusted observation for its type and identity. The journal and walk bindings (FR-012) and managed-file one-handle check (FR-013) are deferred to #126. [Spec assumptions](spec.md#assumptions)

## Swap hook

Each caller owns an unexported package-level callback with a nil zero value. In `internal/install`, the variables are `repairSwapHook`, `hostedFeatureSwapHook` and `stageReleaseSwapHook`. In `internal/service`, the variable is `registrationSwapHook`. Each callback receives a path and a caller boundary and runs synchronously. The owning package’s tests set the caller’s variable for one case, swap only the selected fixture, and restore the variable on cleanup after all users finish. The hosted pre-fix fixture uses the first path observation before the legacy ID reopen. The fixed fixture uses the coherent capture at that boundary. Hook state and observations exist only in memory.
