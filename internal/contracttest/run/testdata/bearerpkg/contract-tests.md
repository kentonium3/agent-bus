# Shared bearer-store self-tests

| Vector |
|---|
| `bearer-concurrent-rejoin` |
| `bearer-serial-rejoin` |
| `bearer-concurrent-rejoin-root` |
| `bearer-serial-rejoin-root` |

The Linux wrapper checks for overlapping observations of live target processes
and binds each recorded child to the wrapper's lifetime. Delayed reap and
unsupervised cancellation controls exercise these checks.

The grader fingerprints the worker's persisted session bearers after both
rejoins complete and before either fresh read starts. The pending-promotion
control authenticates successfully on the fresh reads and fails this store check.
