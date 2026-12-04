# Research · Slice 4e.1

Each entry gives the decision, the rationale, and the alternatives considered. Sources: the grounded pre-start fit check over main `327f5588`, and the lead rulings of 2026-12-04.

## R1 · Terminal echo control

- **Decision:** `exec stty -g` to save the exact mode, `stty -echo` to disable echo, and restore from the saved string.
- **Rationale:** it's cross-platform with no per-OS termios field handling, and it restores the exact prior mode rather than reconstructing it. The reader is about 24–34 lines.
- **Alternatives:** `x/sys/unix` termios get/set, which needs per-OS request constants and field handling (more lines, no benefit); a third-party term package, which adds a dependency, against P12.

## R2 · Proving echo-off and restore without a real terminal

- **Decision:** a pseudo-terminal test with test-only adapters. On Linux, `/dev/ptmx` with `TIOCSPTLCK` and `TIOCGPTN`. On macOS, `posix_openpt`-equivalent ioctls.
- **Rationale:** only a PTY proves the kernel echo state. The pinned `x/sys` lacks an `Openpt/Grantpt/Unlockpt` trio for both OSes, so small adapters (15–25 lines) are needed. The lead ruled they stay test-only.
- **Alternatives:** stubbing `stty`, which proves nothing about echo; skipping the test, which the lead rejected because FR-001 is must-cover security case #1.

## R3 · Guard design

- **Decision:** all of: the build tag, an exact `-test.run` match, an opt-in variable, not CI, a private terminal and a typed confirmation, evaluated before any discovery or setup. Plus the dedicated-instance refusals: the default T3 home, or a runtime record not created by this harness's setup.
- **Rationale:** the run touches real accounts and must never start by accident. The dedicated-instance rule protects the operator's everyday T3, which hosts real seats (lead ruling 2026-12-04).
- **Alternatives:** a separate binary, which is a new product surface, against C-003; an env var alone, which a broad test run can inherit.

## R4 · Barrier proof at the middle checkpoint

- **Decision:** reuse 4d's `AfterLaunchWrite` hook in the worker. The parent polls exact `Lookup` on an independently authenticated connection, with an attempt ceiling and a deadline shorter than the worker's hold, then kills and reaps.
- **Rationale:** the `dispatching` checkpoint fires before launch, so only the post-write hook gives the "committed, reply unread" interruption. The same code is rehearsed offline against the T3 double.
- **Alternatives:** sleeping a fixed interval, which is nondeterministic; a frozen vector, which the lead rejected in favour of a tagged test.

## R5 · Changed-payload proof

- **Decision:** expect `retry_key_reused`, with the launch-write hook armed as a tripwire, so zero writes are allowed.
- **Rationale:** a deduplicated launch can leave the thread count unchanged, so a count alone can't prove no create was attempted.

## R6 · Evidence and secrets

- **Decision:** a fixed allowed-field struct. Each capture and the serialized evidence are scanned with the existing scanner against the code and both bearer generations before the first write. It's written to a private path supplied as a parameter.
- **Rationale:** it reuses 4d's four-form scanner, and nothing secret-bearing can reach the sink.

## R7 · Teardown scope

- **Decision:** delete only the threads this run created, by recorded ID. Stop and remove only the dedicated instance this run set up, after an identity comparison.
- **Rationale:** list-and-delete could remove real threads, and the operator's everyday T3 must never be touched (lead ruling 2026-12-04).

## R8 · Post-plan revision (lead ruling 2026-12-04)

- **Decision:** the harness creates and allowlists the dedicated base and witnesses the instance. It never deletes anything; the operator revokes, stops and removes, and the harness verifies.
- **Rationale:** T3 v0.1.11 atomically replaces its runtime record and deletes it on a clean stop, so a found-record identity is unsound. A harness-side delete behind a denylist risks the operator's real instance.
- **Alternative rejected:** an exact-ID `thread.delete` with `onlyIfUnused` and `deletedAt` readback. It's available in T3, but it's a new write path, and the disposable base already carries the threads.
- **Tripwire:** it must sit before the launch write, because `AfterLaunchWrite` runs only after a successful write.
