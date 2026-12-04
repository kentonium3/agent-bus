# Data model

This mission changes no stored or wire data. Existing record owners, schemas, private snapshot JSON field spelling, result envelopes, deadline index tuple and bytes, and handover effect keys remain compatible. The snapshot refactor shares a Go type and retains nil-on-error and non-nil empty success. No migration, cutover, backfill or interface contracts are needed.
