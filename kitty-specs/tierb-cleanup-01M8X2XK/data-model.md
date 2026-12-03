# Data model — Tier-B cleanup

No new persistent data, schemas, wire fields, or migration steps.

- The existing metadata envelope retains its version, ID, revision, generation, timestamps and last-change fields. Governance programs retain their ID override and v1 fixtures still use the frozen migration envelope.
- Pending alerts move to existing transaction scratch. Explicit queues publish through the existing sweep or catch-up path. Ordinary queues drain before commit. Rollback discards pending state with the transaction.
- Endpoint and release records retain their wire encoding. Rollback retains its journal lifecycle and public refusal payloads.
