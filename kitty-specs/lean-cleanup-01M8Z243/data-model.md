# Data model: Lean cleanup after the 125 sweep

No data-model change. Existing session, seat, intent, acknowledgement and index records retain their fields, keys, ownership and transitions. Session writers retain their existing transaction and commit behavior. Install manifests, journals and pointer records retain their types, encoding and trust checks. Wake reads the same embedded schema definitions and keeps the same schema contents and standalone descriptor semantics.

The size caps are test constants. There is no migration, backfill or cutover.
