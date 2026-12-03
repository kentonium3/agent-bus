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
| Install root before evidence acceptance | The root fix and verified traversal must match the root accepted by repair. |
| Journal directory and rooted child captures | The verified directory supplies candidate names. The rooted capture supplies the child baseline and must match the owner-verified read handle before evidence is accepted. |
| Walk entry captured under a verified parent | Type drives classification and inventory. Identity must match the repair handle and any child root used for descent. Enumeration is name discovery. The first rooted capture defines the per-child boundary, pending lead review. |
| Managed file | One metadata-only handle supplies the current identity and owner-only DACL check. An identity mismatch yields unsafe refusal. |
| Registration directory | The first verified handle and opened root must match the captured directory before enumeration. Mismatch yields an untrusted report and read error. |
| Existing final release | The staging verifier carries the initial identity through the rooted open and any discard re-check. A verified corrupt release can enter recovery. An unsafe identity yields refusal without discard or publication. |

## Swap hook

A synchronous package-private callback receives a path and a caller boundary. Its zero value is nil. The package's tests install a callback for one case, swap only the selected fixture, and restore the variable on cleanup after all users finish. The hosted pre-fix fixture uses the first path observation before the legacy ID reopen. The fixed fixture uses the coherent capture at that boundary. Hook state and observations exist only in memory.
