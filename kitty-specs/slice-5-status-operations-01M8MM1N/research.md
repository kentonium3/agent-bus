# Research: Slice 5 status and operations

Each entry: the decision, the alternative considered, and why. Revised after post-plan review round 1
(2026-11-29); the finding each entry answers is named R1-n.

## R1. Contracts in a new package, split across four WPs

- **Decision.** `docs/design/slice-5-contracts/` with its own `catalogue.json` holding only the codes its
  operations list (entries copied verbatim from slice 1), shared schema snapshots and fixtures (WP01);
  disjoint surface and vector groups (WP02, WP03, retention in WP04); the full validation gate in WP04.
  `shapetest` becomes package-aware. Slice-1 files get only an appended `freeze.md` section.
- **Alternative.** Add everything to `slice-1-contracts/`, or validate with `--deferred` like slice 4.
- **Why.** The slice-1 package is frozen and shared with slice 2; the loader requires `catalogue.json` and
  full validation requires every catalogue code to have a vector (README "Coverage rules"), so a full copy
  of the 37-code catalogue cannot pass; slice 4's `--deferred` never fails the build (R1-19).
- **Addendum (mission create, 2026-11-29).** The coverage rule also applies to every RESPONSE schema in a
  package (`internal/contracttest/validate/coverage.go`), so WP01 copies no slice-1 response schema; copied
  fixtures check slice-1 responses against the envelope schema instead (plan.md, Documentation).

## R2. Heartbeats in memory; counters by piggyback flush plus a carry file

- **Decision.** Heartbeats are process state recording completed work and its outcome (`fresh`, `failing`,
  `stale`, `unknown`). Counters flush only inside transactions that already write; read-only counts survive
  a graceful restart in an owner-only carry file whose batch id is recorded as a counters row in the
  merging transaction, so each batch applies exactly once (R2-10).
- **Alternatives.** Store heartbeats as observations; flush counters on a timer or at every shutdown.
- **Why.** Every stored write advances the generation, which would close the seam's rollback window and
  the restore confirmation digest on an idle server (a health check during an update rollback would itself
  write). The carry file keeps the counts without a store write (R1-13). CR-S5-2, approved.

## R3. Online snapshot outside the request transaction

- **Decision.** `controller.snapshot` declares `Outside`: authorize in a short read transaction, then call
  `SnapshotStore`, which owns its read transaction. Only the server calls it (ruling 20:45Z).
- **Alternative.** Run it as an ordinary handler (inside `Store.Update`, api/pipeline.go) or offline only.
- **Why.** Inside the handler the single writer is held across the copy and publication (R1-10); offline
  only contradicts data-model "Durability, backup and inspection".

## R4. Compaction is a separate command (final fold, R2-8)

- **Decision.** `controller compact`, offline under `LockRoot`: `bbolt.Compact` into a new file, strict
  reopen, equal content digest, backup, atomic replace; no record changes.
- **Alternatives.** Compaction as a restore mode (round 1); a byte copy.
- **Why.** A restore now resets identity, so it cannot double as a no-op rewrite; a byte copy keeps freed
  pages.

## R5. Restore pinning, lock and publication (R1-3, R1-4, R2-7)

- **Decision.** The seam's non-blocking `LockRoot`, taken first by every opener and held through restore;
  pinned candidate hashed, strictly opened and cross-checked; backup copied with a unique name; atomic
  replace of `store.db`, then of `operator.bearer`; re-runnable after a crash.
- **Alternatives.** bbolt's file lock; the blocking `platform.Lock`; renaming the live file away.
- **Why.** bbolt's lock lapses with the replaced file; `platform.Lock` blocks; a rename can leave no live
  pathname.

## R6. Restore is an identity epoch reset (lead ruling 21:21Z; replaces D-1 and D-2)

- **Decision.** One candidate transaction by rule `restore`: revoke every base, session and operator
  credential and every registration key; retire every non-terminal session; stall all open work (alerts to
  the next lead); mint a fresh operator credential, written only to `operator.bearer`.
- **Alternatives.** Round 1's `gone` sessions plus a credential journal and selective stalling (D-1, D-2):
  round 2 found a restore marker could hide a revocation (R2-1), continuity kept an old-bearer path (R2-2),
  partial journal writes (R2-3), replenished registration uses (R2-4), work history not provable from the
  live store (R2-5) and lost-reply retries (R2-6). A stored epoch member in `storage/meta`: a format change
  (CR-S5-7, 5b). Re-provisioning the operator through `install configure`: widens the client-side store
  open (N4).
- **Why.** Each round-2 finding is closed by construction: nothing from before the restore authorizes, and
  nothing is offered again. The cost is accepted data loss (charter item 15): pre-restore membership and
  addressed mail; open work survives as stalled.

## R7. Post-restore runbook

- **Decision.** In the mission quickstart: restore, start, `install configure` with the new operator
  bearer, issue keys, agents register and join, the lead reconciles or reassigns stalled work, agents
  discard old attempts.

## R8. Retention rules (R1-6, R1-7, R1-8, R2-9)

- **Decision.** `superseded_observation` deletes an ended session's observation together with its exact
  receipt (7 days); `replay_receipt` deletes receipts of non-stored observations of ended sessions, scope
  found by testing the registry hash over the ended-session list (24 h); `settled_reservation` deletes an
  ended session's `session.refresh` receipts (7 days). `committed` only; one transaction per rule, counted in
  it.
- **Alternatives.** Expire every committed receipt by age; compare bare observation ids.
- **Why.** A receipt may go only with its effect or when its effect no longer matters and no caller can
  reach it (an ended session's bearer is refused at pipeline step 3c). `session.leave` and every
  record-creating write keep their receipts, since their effects survive. Other receipts lack a stored scope
  principal (missing datum, 5b).

## R9. Retention timing and vectors (R1-9)

- **Decision.** First pass 5 s after ready, then every 600 s; vectors seed ages with `store_write`
  timestamps and wait on the rule's counter; exact boundaries are unit tests with a fake clock.
- **Alternative.** A server clock control in the product binary.
- **Why.** No test hook in the binary; the harness clock binds timestamps only.

## R10. Item 7: surface, do not re-hint (R1-22)

- **Decision.** Option (b): pending consumption for more than 300 s since the delivery last became
  `pending`, for an `idle` or `working` recipient, whatever the handover facet.
- **Alternative.** Option (a), re-hint from the same attach.
- **Why.** Slice 5 owns status; (a) changes the frozen attach contract (slice 4).

## R11. Status page authentication (R1-12)

- **Decision.** Operator bearer; refusals exactly as JSON routes (401 opaque, 403 `capability` `operator`).
- **Alternative.** An anonymous aggregate page (rejected by the lead).

## R12. Structured logs (R1-15)

- **Decision.** A writer with registered value sets (events, components, operations, rules, codes) and
  typed numeric fields; transport errors, panics and early refusals routed through it; CR-S5-5 records the
  Streams exception for `controller run`.
- **Alternative.** `log/slog` with a key allowlist.
- **Why.** An allowlist of keys still lets arbitrary values through.

## R13. Every family has a read (R1-11)

- **Decision.** Record families: common-field metadata paged by record id; index families: counted only.
- **Alternative.** A domain read per family, or listing index keys.
- **Why.** Index keys carry hashes and composite parts; credential values must never be readable.

## R14. OI-56 (R1-21)

- **Decision.** The ruling: 50 sessions, 5,000 messages, 500 obligations, 100 observations; the complete
  `storage.Open` on the stopped store, fixture construction excluded, under 1 s on Linux CI; counts, time
  and runner class recorded; `controller.status` measured at the same population.

## R15. Migration journal read (R1-16)

- **Decision.** The stored row mirrors `store.storage.migrations:1` (common fields, nullable
  `finished_at`); the public view omits the snapshot path; the synthetic step is registered in the test
  binary.

## R16. cli size (R1-17, D-3)

- **Decision.** Recursive required-member shapes for the two HTTP results; about 42 lines; planned against
  3,700 (ruling): 3,692 before the seam's wiring in the draft; at create, measured 3,655 after the seam,
  WP16 budgeted at exactly 38 lines, projected 3,693; stop and report if exceeded.

## R17. kentonium3/agent-bus#17 N1, N4, N6

N1 declined (slice 2); N4 kept with CR-S5-1; N6 declined (contract has 13 lines). Approved by the lead.

## R18. Seam reconciliation at mission create (8df45d9f)

- **Decision.** Build against the merged seam as it is: WP15 wraps the seam's `api.Migrate` from install
  instead of editing it; WP07's `OpenPinned` is the open-under-held-lock form; WP06 adds the one
  `internal/install -> internal/storage/migrate` import edge; WP14 adds `SnapshotFiles` and `ReadManifest`
  in a new `snapshot_read.go`, repeating the seam's two name literals under a drift test.
- **Alternatives.** Edit `internal/api/migrate.go` (the approved one-time seam edit), which would spend the
  tight api budget and touch a seam file; ask worker A to export the naming constants first (recorded as
  OP-8, not blocking).
- **Why.** Nothing in the seam's exported surface changes (C-002), api keeps its room, and every WP's
  acceptance needs only its declared dependencies. The full table is plan.md "Seam reconciliation".
