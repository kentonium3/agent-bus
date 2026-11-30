# Research: Lockout key and renewal hardening

## R-1 Key by presented credential?
- Decision: no; key by (peer, route class).
- Rationale: bearers are opaque 256-bit secrets with no public id; an unknown bearer carries no identity, so a per-credential counter never accumulates for a guesser.
- Alternatives: id.secret bearer format (follow-up agent-bus #44); per-connection keys (trivially reset by reconnecting).

## R-2 Which classes?
- Decision: operator, agent, shared, registration, from the route's accepted-bearer mask (lead 16:58Z and 17:01Z).
- Rationale: the lock must be decided before lookup (C-002) and a guess on any route can find a bearer of any kind (a valid bearer of the wrong kind answers `forbidden`), so the class can only come from the route. Seven routes accept operator and session bearers (session.offer, session.status, session.remove, governance.inspect, governance.status, program.status, message.delivery); putting them in `agent` would let agent failures lock the operator out of them, putting them in `operator` would let agent failures lock every operator route.
- Alternatives: lookup first, then check the class of the resolved kind (rejected: a locked class would no longer stop a correct guess of another kind).

## R-3 Which presentations count?
- Decision: unknown hash, missing or malformed Authorization count; every known hash does not (revoked, expired, retired, registration keys in any non-active state or expired, a credential hash on the registration route).
- Rationale: a known hash is not a guess; counting it is what made J-5 likely.

## R-4 Keep renewed-away hashes how?
- Decision (revised after post-plan B4, lead 17:19Z): keep the old `credential_by_hash` entry with its target overwritten by the fixed marker `c-retiredcredentialmarker000`, which resolves to no credential.
- Rationale: no schema or format change; the hash stays taken; a previous binary (rollback) resolves the marker to no credential and refuses, whereas pointing at the live credential would let the previous binary authenticate the predecessor. Cost: one index entry per renewal (retention: slice 5, noted in #32).
- Rejected: keep the target pointing at the credential and compare hashes in Lookup (unsafe under binary rollback).
- Checked: `internal/storage`, `internal/status`, `ResetAll` and the format steps never assume one index entry per credential (`credential_by_hash` appears only in identity's issuer, renew and credentials code, the status registry, and count-only status vectors).

## R-5 Persisting the clear (R1-16)
- Decision (revised after post-plan B1, B3): writable routes keep failure accounting in the request transaction; a clear that must survive a refused request is re-applied in a `storage.RollbackThen` replacement transaction under the same writer lock. Read routes keep the existing deferred write. The clear is scheduled only after the effective kind check passes.
- Rationale: deferring writable accounting would let concurrent guesses pass the check before any count lands; RollbackThen keeps the writer lock across rollback and replacement. Kind gating keeps a valid agent from resetting the operator class.

## R-6 Renewal reply hardening
- R1-18: Go's case-insensitive struct decoding can pick a later case variant; exact map keys avoid it.
- R1-19: the redaction scan saw only strings and only raw secrets; add the bearer hashes and `json.Number` tokens.
- J-10: production always has `RenewRead`; failing closed costs nothing and removes an untested write path.
