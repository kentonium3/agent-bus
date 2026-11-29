# Data model: Slice 1 contract-test harness

The harness holds only per-vector, in-memory state; nothing persists between vectors.

| Entity | Fields | Rules |
|---|---|---|
| Action registration | name, handler, `supported(step, mode, goos) -> pending reason or ""` | One registration per action name (and per step kind for `store`, `store_write`, CLI `relay_reply`); an unregistered action is pending with `harness:<name>`; preflight keeps fixture, vector and nested-step order. |
| Per-vector part state | key, value, cleanup list | Allocated by WP01's executor on first use; cleanups run in reverse order when the vector ends, also on failure and cancellation. |
| Waited binding | variable name, deadline | A substitution of a promised variable waits up to 10 s, then fails with a value-free reason. |
| Relay rule | mode, match (`method`, `path`, optional `idempotency_key: present`), remaining `times`, mode arguments (`response`, `release_after_seconds`, `after_bytes`) | Rules apply to the next matching requests in order; unmatched requests pass through. `after_bytes` counts from the first body byte, after the head is decoded for matching. The server certificate is loaded on the first handshake. |
| Relay counter | decoded request count since the last reset | Reset by `relay_reset_count`; compared by `relay_assert`. |
| Proxy | bound URL, connection count | One per vector. |
| Fake provider instance | actor, wake-config path, channel mode, events (configuration read, handshake done, notification received), recorded notifications, bound `conv`, `intent`, `digest`, `nonce` (secret) | `conv` bound at configuration; `intent`, `digest`, `nonce` promised and bound on the instructions notification. The configured `command` must be the binary under test. Assertions apply to the most recently started instance; every instance ends with the vector. |
| Provider double ledger | effect key, applied count, issued references, failure receipts | Dedup by key unless `dedup: false`. |
| Store step | bucket, family, `where`, `key_parts`, `count`, `records` | Read only with the server stopped and the root inside the workspace; numeric key parts normalised to `uint64` by `KeyLayout`; records compared in key order; each validates against its family schema. |
| Store write | bucket, family, key, `record` or `raw_text`, `schema_valid` | `record` written as RFC 8785; `raw_text` verbatim, never schema-checked. |
| Frozen id list | 213 vector ids, one per line, sorted | Must equal the package's ids exactly; a difference names every missing and extra id. |
