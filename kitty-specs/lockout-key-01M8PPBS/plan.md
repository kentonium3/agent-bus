# Implementation Plan: Lockout key and renewal hardening

**Branch**: `kitty/mission-lockout-key-01M8PPBS` → target `fix/lockout-key` → PR to `main` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/lockout-key-01M8PPBS/spec.md`; agent-bus #32; lead rulings 2026-11-30 16:58Z (A, B, C, remainder, ride-alongs) and 17:01Z (`shared` class, the shared-route vector).

## Summary

Key the authentication-failure counter by (peer, route class); stop counting presentations of hashes the bus knows; keep a renewed-away hash bound to its credential; make a successful authentication's clear durable when the request is then refused; and harden renewal reply handling in the CLI plus the read-renewal fallback. Contract text and vectors in slice-1 (and one slice-5 restore vector) record the change.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`), standard library first.
**Primary Dependencies**: existing modules only (`go.etcd.io/bbolt`, `santhosh-tekuri/jsonschema/v6`, `golang.org/x/sys`); no new module.
**Storage**: bbolt `store.db`, current format unchanged. `identity/lockouts` keeps format version 1 and one string key part (now a hash of peer subject hash and route class). `identity/credential_by_hash` may hold several entries per credential (retired hashes); its schema (`{target}`) is unchanged.
**Testing**: `go test ./...`, `go vet ./...` (GOOS linux, darwin, windows), `gofmt -l`, `go run ./cmd/hygiene .`, offline `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `.../slice-5-contracts`, the managed vectorgate `go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci --require-zero-gaps <pkg>` for both packages, and `go test -count=1 -v -run TestSizeGate ./internal/buildgate`.
**Target Platform**: Linux, macOS, Windows (CI matrix); Linux runs the managed vectors.
**Project Type**: single Go module (`cmd/`, `internal/`).
**Performance Goals**: no measurable change per request; at most one extra small write transaction on a request that authenticates with stored failures present in its class (rare).
**Constraints**: C-001..C-006 of the spec; size gates api 1,650 (now 1,644), cli 4,000 (3,944), identity 1,700 (920), contract 1,100 (1,099: no contract Go changes).
**Scale/Scope**: 4 route classes; about 10 new or restated vectors; 3 WPs.

## Charter Check

| Charter rule | How this plan meets it |
|---|---|
| P2 Contracts first | Contract text, freeze row and vectors land in the same mission before the PR; vectors are the acceptance evidence (FR-012). |
| P3 One writer per piece of state | Lockouts and credentials stay `identity`'s; `api` only derives the class from the route and passes a key. |
| P6 Honest results | Answers stay opaque (NFR-002); the known limit is stated in the contract, not hidden. |
| P11 Least privilege, secrets | Guess budget bounded (NFR-001); no hash or key echoed by the CLI (FR-010); a valid agent cannot reset the operator class (FR-006). |
| P12 Few dependencies | None added. |
| P15 Fix forward | No format change; pre-mission lockout records lapse harmlessly and are cleared by the existing reset path. |
| Lean rule | No bearer-format change (#44 follow-up); retention of retired hashes deferred to slice 5. |
| Public-repo hygiene | Placeholders only; hygiene before every push. |

No violation.

## Engineering Alignment (from the rulings; no open questions)

1. **Route class** is a pure function of `op.Op.Bearers`: `registration` if the mask is exactly `Registration`; `operator` if exactly `Operator`; `shared` if it has `Operator` and `Base` or `Session`; `agent` otherwise (only `Base` and/or `Session`). Implemented in `identity` (room) as `LockoutKey(peer string, bearers op.BearerKind) string` returning hex sha256 of `peer + "/" + class`; `api` calls it once in `authorize` and uses the result wherever it used `input.peer`.
2. **Lock check stays before lookup** (C-002), now on the class key.
3. **Known hashes** (post-plan B2, B4): `Issuer.Lookup` returns the existing wrapped refusal (`revokedRefusal`, exported sentinel renamed `ErrKnownCredential`; the 401 body and `WWW-Authenticate` stay byte-identical) for: any `credential_by_hash` hit that does not resolve to a usable credential (revoked; expired by `expires_at`; target missing, which includes the retired marker; malformed session subject; a credential hash presented on the registration route); and a registration-key record that exists and is revoked or past expiry. A hash with no index entry and no registration-key record (`findRegistrationKey` returns a zero record, `ID == ""`) is unknown and counts. A spent registration key stays `active` and authenticates as today (receipt replay).
4. **Renewal** (`identity/renew.go`, B4): instead of deleting the previous `credential_by_hash` entry, overwrite its target with the fixed marker `c-retiredcredentialmarker000` (round 2: matches the frozen store schema's `^c-[0-9a-z]{26}$` id pattern, so no schema change; a generated id equals it with probability 36^-26); add the new entry. The previous binary resolves the marker to no credential and answers `unauthenticated`, so a binary rollback cannot reactivate a predecessor. `HashTaken` keeps reserving it. Prospective only. Required proofs (lead 17:19Z), one each: strict reopen, the store integrity check, slice-5 restore, compact, all with a dangling-target entry present; if any treats it as corrupt, stop and tell the lead before changing that check.
5. **Durable clear** (B1, B3; FR-006): the clear is scheduled only after the effective kind check at `pipeline.go:209` passes (on `session.join` with a session bearer: only after the gone session is accepted as continuity proof, so a non-gone session, or one retired during the request with a committing `forbidden`, clears nothing; the due-retirement test at `api/renew_test.go:291` gets a seeded counter that must stay intact) and only when the class has stored failures (`HasAuthFailures`, read in the request transaction on every route).
   - Writable routes: failures are recorded in the request transaction as today (serialized by the writer lock, `refusal.Committing()`), and the clear runs in the request transaction as today. If the request transaction then ends in a non-committing refusal, `snapshot` returns `storage.RollbackThen` whose fresh transaction (same writer lock, no gap) runs `beforeWrite`, sets now and the change, applies the conditional `ClearAuthFailures` and returns the refusal as committing. When the handler itself returns `RollbackThen` (the lease fallback), the single replacement transaction runs `beforeWrite` once, sets the time and change, re-applies the conditional clear, then runs the handler's fallback; a plain error rolls both back and a commit error propagates. Plain errors clear nothing.
   - Read-view routes (`CounterView`: `controller.status` and POST `controller.snapshot`; most authenticated GETs use the writer): unchanged deferred `lockoutWrite`, now also applied after an accepted-but-refused outcome; accounting from every stale attempt is discarded, including the third when `CounterView` synthesizes `busy`. The pre-existing check-then-write window on reads is a documented known limit (lead 17:19Z).
   - `Outside` calls: the boundary is the successful authorizing read; the clear stays before the cancellation check and the `Outside` invocation; the clear is applied with the normal write hooks; `snapshot_test.go:72` (manifest includes the clear) stays green.
6. **R1-18** (B6): `cli/renew.go matchesRenewal` decodes `data` and `credential` as `map[string]json.RawMessage` and compares the exact `id` (base) and `kind` (both) strings; a session reply stays bound by the bearer (no trusted session credential id; the contract wording is R1-26 in #34). Tests use ordered replies with the conflicting case variant after the canonical member, base `id` and session `kind`, accept and reject.
7. **R1-19** (B7): `renewalReplyExposesSecret` builds the secret list from every nonempty bearer in the CLI's store (operator, base, sessions, pending) plus `run.bearer`/`run.renewalBearer`, their sha256 hex, the submitted hash and the retry key; it checks the raw reply bytes and every decoded token (strings, keys, and numbers via `UseNumber`). An exposing reply after transmission falls through to `outcome_unknown` with the attempt and pending bearer kept (today's path, `attempts.go:458-466`). Tests: one echo each, text and JSON modes.
8. **J-10**: `api/renew.go renewRead` returns an internal error when the gate lacks `RenewRead`. Tests: a gate lacking `RenewRead` with `Renew` call count zero; read and long-poll fakes get an explicit `RenewRead`.

```mermaid
sequenceDiagram
  participant C as client
  participant A as api.authorize
  participant I as identity
  C->>A: request on route (Bearers mask)
  A->>I: key = LockoutKey(peerHash, Bearers)
  A->>I: CheckLockout(tx, key)
  alt locked
    I-->>C: busy + Retry-After
  else
    A->>I: Lookup(bearer)
    alt unknown / missing / malformed
      A->>A: lockoutWrite = RecordAuthFailure(key)
      A-->>C: unauthenticated (counter written after tx)
    else known (revoked, expired, retired, inactive key)
      A-->>C: unauthenticated (no count)
    else valid, kind accepted, failures stored
      A->>A: lockoutWrite = ClearAuthFailures(key)
      A->>A: continue pipeline (refusal or success)
      A->>I: apply lockoutWrite after tx
    end
  end
```

## Project Structure

### Documentation (this mission)

```
kitty-specs/lockout-key-01M8PPBS/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/lockout-contract.md
├── checklists/requirements.md
└── tasks.md, tasks/ (from /spec-kitty.tasks)
```

### Source Code (repository root)

```
internal/identity/lockout.go     # LockoutKey + class derivation
internal/identity/issuer.go      # known-hash refusals
internal/identity/renew.go       # keep retired index entry
internal/api/pipeline.go         # class key, deferred lockout writes, kind-accepted clear
internal/api/renew.go            # J-10 fail closed
internal/cli/renew.go            # R1-18, R1-19
tests: internal/identity/*_test.go, internal/api/lockout_test.go, internal/cli/*renew*_test.go
docs/design/slice-1-contracts/{surfaces.md,freeze.md,contract-tests.md,vectors/identity-lockout.json,vectors/store.json}
docs/design/slice-5-contracts/{contract-tests.md,vectors/restore.json}  # retired-hash restore vector
docs/design/data-model.md        # lockouts key description
internal/contracttest/gates/testdata/frozen-vector-ids.txt
```

**Structure Decision**: existing layout; no new package.

## Work package design (input for /spec-kitty.tasks)

| WP | Scope | Depends on | Lane |
|---|---|---|---|
| WP01 | Server lockout: class key, known-hash refusals, retired marker on renewal, durable clear with the effective-kind rule and the RollbackThen replacement; Go tests in identity and api. J-10 (api/renew.go fail-closed; fakes updated). Existing pins to restate: the all-route test, the bare-peer-key assertion (`api/lockout_test.go:97`), the classification test (`:125`, expectation per FR-006), the expired-count test (`identity/lockout_test.go:192`), the one-index renewal assertion (`identity/renew_test.go:169`). New: opacity byte comparison per unusable state; previous-lookup-rule test against a post-renewal store; dangling-target proofs for strict reopen and the integrity check; join-state test with a pre-seeded counter (`pipeline_test.go:309`). | none | a |
| WP02 | Contract and vectors: slice-1 surfaces paragraph (per class, known hashes, durable clear, both known limits), the expired-counts sentence, limits row, store row, renewal sentence; slice-5 runbook line on revoked agents; freeze row; contract-tests rows; data-model row; new ids pinned in `frozen-vector-ids.txt` first. Vectors per FR-012, including the restore vector (real renewal before snapshot) and the dangling-target proofs for restore and compact; both `identity-lockout-expiry` peer constants updated. | WP01 | a |
| WP03 | Renewal hardening in the CLI: R1-18, R1-19 (cli tests). J-10 moved to WP01 at tasks so all api files have one owner. | none | b |

Per-WP gate: `go test ./...`, vet 3 OS, gofmt, hygiene, size gate; WP02 also both offline validations and both managed vectorgates with zero gaps after the ids are pinned. Codex (gpt-6.2-sol, medium) implements; a different model reviews each WP; Codex astra reviews post-merge.

## Size budget

| Component | Now | Gate | Expected delta |
|---|---|---|---|
| api | 1,644 | 1,650 | about +4 to +8 (key call +1, RollbackThen replacement +5, kind-gated scheduling +1, J-10 −1); measured after WP01+WP03; any overage reported to the lead with the number |
| identity | 920 | 1,700 | +25 |
| cli | 3,944 | 4,000 | +10 |
| contract | 1,099 | 1,100 | 0 |

## Implementation Concern Map

### IC-01 — Per-class lockout key
- **Purpose**: scope the guess counter by route class so failures in one class never lock another.
- **Relevant requirements**: FR-001, FR-002, FR-007; NFR-001, NFR-003.
- **Affected surfaces**: `internal/identity/lockout.go`, `internal/api/pipeline.go`, `internal/api/lockout_test.go`.
- **Sequencing/depends-on**: none.
- **Risks**: api size; the pre-mission lockout keys in vectors change.

### IC-02 — Known-hash exemption and retired hashes
- **Purpose**: never count a presented hash the bus knows; keep renewed-away hashes known.
- **Relevant requirements**: FR-003, FR-004, FR-005; NFR-002.
- **Affected surfaces**: `internal/identity/issuer.go`, `internal/identity/renew.go`, identity tests; slice-5 restore vector.
- **Sequencing/depends-on**: none.
- **Risks**: an index-count change visible in status vectors after a renewal; any store check that assumes one index entry per credential (none found in `internal/storage`, `internal/status`; confirmed by a strict-reopen test and the restore vector).

### IC-03 — Durable clear on success
- **Purpose**: R1-16: a valid authentication of an accepted kind clears the class counter durably.
- **Relevant requirements**: FR-006.
- **Affected surfaces**: `internal/api/pipeline.go`, `internal/api/lockout_test.go` (the test at line 124 changes expectation).
- **Sequencing/depends-on**: IC-01.
- **Risks**: transaction ordering (the clear is conditional on no lock in its own transaction, as today).

### IC-04 — Contract and vectors
- **Purpose**: record the rule, the exemption, the persisted clear and the known limit.
- **Relevant requirements**: FR-008, FR-012; C-003, C-004.
- **Affected surfaces**: slice-1 and slice-5 contract docs and vectors, data-model, frozen ids.
- **Sequencing/depends-on**: IC-01, IC-02, IC-03.
- **Risks**: merge overlap with worker B's R2-4 (freeze.md table).

### IC-05 — Renewal hardening
- **Purpose**: R1-18, R1-19, J-10.
- **Relevant requirements**: FR-009, FR-010, FR-011; SC-004.
- **Affected surfaces**: `internal/cli/renew.go`, `internal/api/renew.go`, their tests.
- **Sequencing/depends-on**: none.
- **Risks**: none significant.

## Risks

- api has 6 lines of room; if the net exceeds it, the number goes to the lead (NFR-004).
- Vectors that pinned the old lockout key (`identity-lockout-expiry`, `st-lockout-record`) change their key constants: recorded in the freeze row as expectation changes, ids unchanged.
- Worker B's R2-4 PR touches the same three slice-1 docs; second to merge resolves.

## Post-plan review disposition

### Round 1 (Codex gpt-6.2-astra, max effort, read-only, 2026-11-30): NOT READY, 8 blockers
Report: `~/agent-bus-work/da71c6be/p1fix/32-postplan-codex.md` (worker notes, not in repo). Dispositions sent to the lead and approved 17:19Z:
- B1 deferred writes race: fixed (writable routes keep in-transaction accounting; the durable clear uses a RollbackThen replacement). The pre-existing read-route window is a documented known limit (lead: don't serialize GETs; note in #32, one line in surfaces.md).
- B2 registration miss vs spent key: fixed (known = record exists and is revoked or expired); spent-key clear documented.
- B3 `session.join` effective kind: fixed (clear scheduled after the effective kind check).
- B4 binary rollback reactivation: fixed with the `c-retired` marker (lead approved); dangling-target proofs per path required.
- B5 budget wording: NFR-001 and SC-003 restated.
- B6 R1-18 session id: exact-key tests; session binding stays the bearer; contract wording left to #34 (R1-26).
- B7 R1-19 scope and outcome: broadened scan; outcome stays `outcome_unknown` (spec corrected).
- B8 vector non-vacuity: all observations adopted in FR-003..FR-006, FR-012.
- Notes: all adopted.

### Round 2 (Codex gpt-6.2-astra, max, read-only; the last round): NOT READY
Report: `~/agent-bus-work/da71c6be/p1fix/32-postplan-r2-codex.md`. B1, B2, B4, B5, B6, B7 CLOSED.
- B3 OPEN → fixed: session-bearer joins clear only after continuity is accepted; due-retirement test seeded.
- B8 OPEN → fixed: FR-003 sequence is 401 known, 401 fifth counted, `busy` on the valid probe.
- New blocker (marker spelling fails the frozen index schema) → fixed: marker `c-retiredcredentialmarker000` matches the frozen id pattern; the four production paths already tolerate a missing target (reviewer, by source inspection); the per-path proofs stay required.
- Notes adopted: handler fallback ordering, stale-attempt accounting, outside-call ordering, the read-view route list.
- Spent registration key: the registration-class clear becomes durable under C (reviewer notes it; lead accepted in B2).
