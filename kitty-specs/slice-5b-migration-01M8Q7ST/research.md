# Research: slice 5b

## R-1 Survey (read-only, at origin/main 2ee22c97, refreshed for #32 and #25)
- **Format:** CurrentFormat is at storage/format.go:11. Strict reopen refuses other formats with migration_required (store.go:131). Apply writes the journal and the stamp per step (migration.go:221-275).
- **Migrate:** snapshot first (migrate.go:106), then the steps in order. `Families()` is the live registry (families.go:18-21; R1-24). The step2 tests' `slice1Families` uses today's shapes (R1-21).
- **Identity:** Lookup (issuer.go), lookupRegistration, renew (renew.go), register (ops.go). #32 added `knownRefusal` (issuer.go:14-21), which the api pipeline excludes from the lockout count (pipeline.go:199). Revoked, expired and retired hashes already return it.
- **Restore:** identity.ResetAll revokes credentials and keys and sets last_restore_generation; api.Reset then mints the operator.
- **Vectors:** st-newer-format-3 (store-reopen.json:231) asserts format 3 is refused, so it moves to 4. st-migrate-slice1 (store-migrate.json) runs 1 to 2 with one step, so its chain grows. The current-format sites are bound to the anchor (D33).

## R-2 Draft size figures (pre-review; to be re-estimated after the post-plan review)
- Measured at ae3866ec: storage 2,597/2,600; contract 1,099/1,100; identity 940/1,700; api 1,681/1,750; install 1,501/5,200; cli 3,978/4,000; status 1,490/1,600.
- Draft growth: storage +130 to +190; identity +40 to +60; contract 0 to +10; api 0; install 0 to +10. The lead notes estimates have run 2-4x low.

## R-3 Rulings
- D1 (a) with (i) the known-hash alignment and (ii) a format-2-binary refusal vector.
- Gates: storage 2,900, contract 1,150.
- S2: both approval forms are accepted.
- Live rehearsal: Kent's go only.

## R-4 Post-plan review (Codex gpt-6.2-astra, 2026-11-30) and lead rulings (22:11Z)
Full text: worker B's notes 5b/postplan.answer.md. Folded in:
1. **Historical metadata:** select the source definitions immediately after the format probe; use them for snapshot validation, meta encoding and final validation; then switch to the target definitions for stamping and validation. Test both explicit target 2 and the full chain.
2. **record_corrupt:** a verified row corruption surfaces as `record_corrupt` with bucket and family, not `state_conflict`. Test a corrupt row after a valid row was rewritten: the CLI error, the original bytes, the unchanged format and generation, no journal row, and an intact snapshot.
3. **Frozen definitions:** complete family names, kinds, shapes and key layouts per format (shared where identical; the differences expressed once). The pinned format-1 producer is the reference. A later-only field is rejected. The v2-policy preservation test moves to 2-to-3. The storage/migrate to identity import is allowed.
4. **Fresh configure:** epoch 1 in Store.create, beside CurrentFormat. Stamp in newCredential (operator, base, session, replacement) and on the stored registrationKey (not the public view). Renew checks the predecessor's epoch before rotating; revoke and key-use updates preserve the epoch.
5. **Stale checks run early:** the epoch decision is in lookupRegistration and credential Lookup, before the principal is yielded. Vectors use a non-zero, sub-threshold counter that must stay EXACTLY unchanged, an opaque 401 with WWW-Authenticate, unchanged key uses, and no new credential. Also stale renew and a wrong-kind route. US3 is qualified: a locked peer returns `busy` first (D32).
6. **Restore:** max(live, snapshot) + 1 (R2). The baseline survives the corrupt-join-intent retry. The lost-revocation test clears `revoked_at` on an existing indexed credential. OperatorID filters by the current epoch. Compact preserves a non-default epoch byte for byte.
7. **Snapshot and journal:** the source-format rollback rule (spec). Assert the snapshot format, the journal keys, consecutive generations, and a restart from the last committed format.
8. **Rewrite:** collect keys, then fetch, decode and rewrite (not during Scan). Verify the source and target shapes explicitly. Preserve IDs, hashes, revoked and expired rows, renewed_at, and the index bytes, including the dangling retired markers. Test a multi-page identity fixture. Time snapshot-through-strict-reopen under 5 s, and strict reopen under 1 s.
9. **Rehearsal:** R1 (a), the frozen restore contract.
10. **Two binaries:** the format-2 binary is pinned at S2 merge commit `7e40c52ca0e811e298ecc13864478b6ed42851e0` (R3). Build per OS with the .exe suffix. The runner gets an explicit secondary executable and an independent format-2 probe. Old `controller run` on a valid format-3 store gives exit 2, `migration_required` with from_version 3, and an unchanged database digest. This is a deliverable vector, not a Go fallback.
11. **S2:** legacy-only now, plus a no-ci placeholder for the scoped case (R3).
12. **New required members:** the frozen-field allowances for identity.json's key expectation, identity-lockout.json's stopped-store credential write, retention.json's two meta records, and format_test.go's synthesized meta. store-slice1.db keeps its digest. `st-newer-format-3`: keep the ID with format 4, or retire it explicitly (WP01 decides and records). Add `migrate` at 0 to the older-format coverage.
13. **Operations:** `migrate --plan` on real stores at 1, 2 and 3 gives 2, 1 and 0 steps with unchanged bytes. Document that `--journal` uses a strict current-format open (recovery from partial progress). The epoch is NOT in status (lead agreed). Update slice-1's "newer" text for format 3, the slice-5 restore runbook, and the vector inventory. Vector definitions move into WP01 (contracts first).
- **Size (review estimate):** storage +230 to +350; identity +65 to +115; contract +0 to +20; install +5 to +45; api +0 to +12; cli +0 to +6. Measure after WP02 and report before WP03 (R4).
