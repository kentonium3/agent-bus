# Data Model: Windows pinned file identity

## Captured observation

| Field | Meaning |
|---|---|
| Type and mode | The observed file, directory or link type and mode. |
| Attributes | Metadata of the observed object, including Windows reparse information. |
| Identity | Windows volume serial and file index held by Go's `os.FileInfo`, or Unix device and inode. Compare with `os.SameFile`. |

On Windows all fields come from `f.Stat()` on one no-follow handle, closed before return. A successful observation never needs to reopen its path to recover its identity. Unix `os.Lstat` captures its fields in one call. An observation error yields no trusted baseline. The hosted lock distinguishes confirmed absence (`os.ErrNotExist`) from other failures. Repair carries the accepted root observation in memory to the repair endpoint.

## Swap hook

A synchronous package-private callback receives a path and a caller boundary. Its zero value is nil. The package's tests install a callback for one case, swap only the selected fixture, and restore the variable on cleanup. Hook state and observations exist only in memory.
