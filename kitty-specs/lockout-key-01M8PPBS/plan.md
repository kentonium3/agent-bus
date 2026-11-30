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
3. **Known hashes**: `Issuer.Lookup` returns the existing `revokedRefusal` type (renamed in meaning to "known credential": `ErrKnownCredential`, keeping `ErrRevokedCredential` as an alias only if a caller needs it) for: a revoked credential; an expired credential; an index hit whose credential's current `Hash` differs from the presented hash (retired); a credential hash presented on the registration route; a registration key that is revoked, consumed, otherwise non-active, or expired. The answer body is the same `unauthenticated` (NFR-002). The `api` exemption test already keys on `errors.Is(err, identity.ErrRevokedCredential)`; it switches to the new name.
4. **Renewal** (`identity/renew.go`) no longer deletes the previous `credential_by_hash` entry; it adds the new one. `HashTaken` already treats any indexed hash as taken, so a retired hash can't be re-issued (FR-004).
5. **Persisted clear** (FR-006): in `api/pipeline.go` all lockout writes (record failure, clear) go through the deferred `lockoutWrite` (today used only by read routes), applied after the main transaction whenever it is set and the outcome is nil or any `*contract.Refusal`. The clear is scheduled only when the principal's kind is accepted by the route (`p.Kind&operation.Bearers != 0`) and the class has stored failures (`HasAuthFailures`, now checked on every route, which removes the per-write clear transaction). `lockoutWrite` is reset at the start of every attempt (writable retries included). The failure-record path keeps returning the refusal; `Committing()` remains only if something else in that transaction needs it (to be confirmed in implementation; if not, drop it).
6. **R1-18**: `cli/renew.go matchesRenewal` decodes `data` as `map[string]json.RawMessage`, then `credential` likewise, and compares exact `id` and `kind` strings.
7. **R1-19**: `renewalReplyExposesSecret` adds the sha256 hex of `run.bearer` and `run.renewalBearer` to the secret list, uses `decoder.UseNumber()`, and checks `json.Number` tokens as text as well as strings (keys and values).
8. **J-10**: `api/renew.go renewRead` returns an internal error when the gate lacks `RenewRead`; no fallback to `Renew`.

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
| WP01 | Server lockout: class key, known-hash refusals, retired index on renewal, deferred persisted clear; Go tests in identity and api (including the restated classification test, the kind-accepted clear, multiple index entries through strict reopen) | none | a |
| WP02 | Contract and vectors: surfaces paragraph, limits row, store row, known-limit sentence, freeze row, contract-tests rows, data-model row, frozen ids; vectors per FR-012 incl. the lead's shared-route vector; updated keys in `identity-lockout-expiry`, `st-lockout-record`, `snap-busy-lockout` checked; slice-5 restore vector with a renewed credential | WP01 | a |
| WP03 | Renewal hardening: R1-18, R1-19 (cli tests), J-10 (api test) | none | b |

Per-WP gate: `go test ./...`, vet 3 OS, gofmt, hygiene, size gate; WP02 also both offline validations and both managed vectorgates with zero gaps. Codex (gpt-6.2-sol, medium) implements; review by Claude (different model) per WP; Codex astra reviews post-merge.

## Size budget

| Component | Now | Gate | Expected delta |
|---|---|---|---|
| api | 1,644 | 1,650 | about 0 to +4 (key call +1, condition +1, removal of the immediate-write branch and of the writable-only HasAuthFailures guard −4, J-10 −1); report if over |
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
