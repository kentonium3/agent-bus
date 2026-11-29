# Data model: Slice 1 contract-test harness

The harness holds only per-vector, in-memory state; nothing persists between vectors.

| Entity | Fields | Rules |
|---|---|---|
| Action registration | name, handler, `supported(mode, goos) -> pending reason or ""` | One registration per action name; an unregistered action is pending with `harness:<name>`. |
| Relay rule | mode, match (`method`, `path`, optional `idempotency_key: present`), remaining `times`, mode arguments (`response`, `release_after_seconds`, `after_bytes`) | Rules apply to the next matching requests in order; unmatched requests pass through. |
| Relay counter | decoded request count since the last reset | Reset by `relay_reset_count`; compared by `relay_assert`. |
| Proxy | bound URL, connection count | One per vector. |
| Fake provider instance | actor, wake-config path, channel mode, recorded notifications, bound `conv`, `intent`, `digest`, `nonce` | Assertions apply to the most recently started instance; every instance ends with the vector. |
| Provider double ledger | effect key, applied count, issued references, failure receipts | Dedup by key unless `dedup: false`. |
| Store step | bucket, family, `where`, `key_parts`, `count`, `records` | Read only with the server stopped; records compared in key order; each validates against its family schema. |
| Store write | bucket, family, key, `record` or `raw_text`, `schema_valid` | `record` written as RFC 8785; `raw_text` verbatim. |
| Frozen id list | 213 vector ids, one per line, sorted | Must equal the package's ids exactly. |
