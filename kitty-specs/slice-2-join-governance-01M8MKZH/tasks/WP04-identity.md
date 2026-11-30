---
work_package_id: WP04
title: 'Identity: per-peer lockout, renew with replay, list'
dependencies:
- WP01
requirement_refs:
- FR-014
- FR-015
- FR-015a
- FR-016
- NFR-004
- SC-007
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: 57ccb728d762871de2495e03b4034cf5aaf9cf41
created_at: '2026-11-30T00:36:58.567539+00:00'
subtasks:
- T019
- T020
- T021
- T022
- T023
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/identity/
create_intent:
- internal/identity/lockout.go
- internal/identity/lockout_test.go
- internal/identity/renew.go
- internal/identity/renew_test.go
- internal/identity/list.go
- internal/identity/list_test.go
execution_mode: code_change
owned_files:
- internal/identity/api.go
- internal/identity/credentials.go
- internal/identity/credentials_test.go
- internal/identity/helpers_test.go
- internal/identity/issuer.go
- internal/identity/issuer_test.go
- internal/identity/ops.go
- internal/identity/ops_test.go
- internal/identity/lockout.go
- internal/identity/lockout_test.go
- internal/identity/renew.go
- internal/identity/renew_test.go
- internal/identity/list.go
- internal/identity/list_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - Identity: per-peer lockout, renew with replay, list

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Add the server side of three identity hardening features to `internal/identity`: a per-peer
authentication lockout (store family, counter, and a pre-verification check API for `api`), the
`identity.renew` operation with lost-reply replay for both bearer kinds, and the operator-only
`identity.list` operation with no secret or hash member. WP09 (api and cli) wires routes and
derives the peer key; this WP supplies the owner code and its tests.

## Context

Slice 2 completes join and governance on top of the merged slice-1 product and the migration
seam (base `main` 8df45d9f). Identity is the single writer of credentials and lockouts (P3).
WP09 depends on this WP (api calls the lockout API and mounts the two new ops). This WP depends
only on WP01, which already wrote `internal/identity/shapes.go` and `shapes_test.go` (the
`identity/lockouts` family decoder shape, the `identity.renew` and `identity.list` request
shapes, and the catalogue/contract changes). Consume those; never edit them. If a shape you need
is missing or wrong, STOP and ask the orchestrator (it is a WP01 fix).

Binding design (plan.md "Engineering Alignment" items 11 and 12, D8, D16; data-model.md rows
`identity/lockouts` and `identity/credentials`):

- **Lockout (lead ruling Q1, R1-7, N2-3).** The record is keyed by a bounded, server-observed
  peer key that `api` hands in (WP09 derives it from the accepted connection so it is the same
  for one peer across fresh connections). Identity NEVER derives the key from the presented
  bearer or any header. Record fields: `failures`, `window_start`, `until`. Rule: 5
  authentication failures inside 15 minutes lock that peer key for 15 minutes. Only explicit
  authentication failures count; `session_expired` does not. A second peer key stays admitted.
  A locked check answers `busy` with `retry_after_seconds`, identical for every presented
  credential (valid, invalid or absent), and runs BEFORE credential verification. An expired
  persisted counter (written by the harness `store_write` action in vectors) is served
  normally.
- **Renew (R1-8, R1-9).** Eligible bearers: a live base credential and a live session
  credential, renewing themselves only; the target comes from authentication, never from the
  body. Grants, audience and validity rule are kept. Revocation and hash uniqueness (against
  every credential, revoked included, and against registration keys) are checked in the same
  transaction before the `credential_by_hash` index swap, so a renewal never leaves two
  credentials with one hash. The old bearer is then `unauthenticated`. Lost reply: a replay
  authenticated with the pending NEW bearer and the original retry key and body returns the
  saved result for that key, with the credential id unchanged, for both a base and a session
  credential.
- **List (FR-016, NFR-004).** Operator only; kind, subject, validity (`issued_at`,
  `expires_at`) and revocation (`revoked_at`); no secret, no hash, no hash prefix.
- **Folded review criteria for WP04 (plan.md "WP criteria (folded findings)")**: (1) R1-7
  lockout keyed by the peer key handed in by api, and a second key stays admitted; (2) R1-8
  renew authority and uniqueness; (3) R1-9 a replay authenticated with the pending new bearer
  and the original key and body returns the saved result, for a base and a session credential;
  (4) list with no hash.
- Also bound: D8 (identity-lockouts store schema and key layout, WP01), D16 (`busy` in every
  authenticated response schema, WP01), P5 (every new write is keyed), P11 (no secret in
  output, NFR-004), lean rule (no `identity configure`, no operator route beyond `list`).

Real code anchors (read before writing; line numbers may drift, confirm at WP start):

- `internal/identity/api.go`: `Service`, `New`, `Ops()`, `Families()`, `Issuer()`.
- `internal/identity/ops.go`: `identityOps()` builds the three slice-1 ops (`identity.issue`,
  `identity.register`, `identity.revoke`) with a `keyed` policy `{HeaderRequired, KeyFromHeader,
  RenewNever}`; handlers read `c.Body`, `c.Tx`, `c.Now`, `c.Principal`.
- `internal/identity/credentials.go`: `credential`, `getRecord[T]`, `findCredential`,
  `putNewCredential` (checks `credential_by_hash`), `requireAvailableHash`, `HashTaken` (checks
  the index and registration keys), `revokeSessionCredential`, `ReplaceSession`.
- `internal/identity/issuer.go`: `Issuer.Lookup(tx, route, bearer)`, `bearerHash`,
  `unauthenticated()`; revoked or expired credentials return `unauthenticated`.
- `internal/api/op/op.go`: `Op` (note `Scope`, `Replay`), `Principal`, `Call`, `Policy`,
  `RenewRule`. `internal/api/retry.go`: `retryScope` has no default for a base principal, so
  an op for base bearers must set `Op.Scope` (see T021).
- `internal/contract/refusal.go`: `Refuse`, `Refusal.RetryAfter`, `Refusal.Committing()`;
  `contract/envelope.go` emits `retry_after_seconds` only for `CodeBusy`.
- Tests: `helpers_test.go` (`tempStore`, `fakeAgents`), `credentials_test.go` (`write`,
  `sampleTime`).

## Owned files

- `internal/identity/api.go`, `credentials.go`, `credentials_test.go`, `helpers_test.go`,
  `issuer.go`, `issuer_test.go`, `ops.go`, `ops_test.go`
- `internal/identity/lockout.go`, `lockout_test.go`, `renew.go`, `renew_test.go`, `list.go`,
  `list_test.go` (new)

Excluded (WP01's, already written): `internal/identity/shapes.go`, `shapes_test.go`. No
sanctioned out-of-map edit exists for this WP. Anything else you need (catalogue, schemas,
vectors, api, cli, a store family key layout) is NOT yours: STOP and ask the orchestrator.

## Branch Strategy

- Planning base branch: `feat/slice-2-join-governance`.
- Final merge target: `feat/slice-2-join-governance`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Never move the
  mission branch by hand. Never rebase a lane; on "rebase before review", merge the mission
  branch into the lane (spec-kitty#7927).

Implement command: `spec-kitty agent action implement WP04 --agent codex --mission slice-2-join-governance-01M8MKZH`

### Subtask T019: Identity lockouts family and counter

**Purpose**: Persist and update one counter record per server-observed peer key, following
the lead's Q1 rule (5 authentication failures in 15 minutes lock the peer for 15 minutes).

**Steps**:

1. Confirm WP01's output first: read `internal/identity/shapes.go` for the `identity/lockouts`
   family (it should be in `identityFamilies()` with a record shape holding `failures`,
   `window_start`, `until`) and `docs/design/slice-1-contracts/schemas/store/identity-lockouts.schema.json`
   plus the key layout in `internal/storage/keylayout/keylayout.go`. Use the exact field names
   and the key part type it defines. If the family is absent, STOP and report; do not add it
   here.
2. In `lockout.go` define `type lockoutRecord struct` with json tags matching the schema
   (`failures int`, `window_start` and `until` as the schema defines them, nullable timestamp
   strings or empty per the schema; confirm at WP start) and constants
   `lockoutThreshold = 5`, `lockoutWindow = 15*time.Minute`, `lockoutDuration = 15*time.Minute`.
3. Add `func (s *Service) RecordAuthFailure(tx *storage.Tx, peer string) error`. Semantics, in
   one transaction: load the record for `peer` through `s.owned.In(tx)` (use `getRecord`, which
   passes the key as `[]any{peer}`; match the key shape of the family); if absent or the window
   has elapsed (`tx.Now()` at or after `window_start + lockoutWindow`) start a new window with
   `failures = 1`; else increment. When `failures` reaches 5 set `until = tx.Now() + 15
   minutes`. A failure arriving while the peer is already locked is not reachable (the check
   runs first) but must not extend `until`. Use `contract.FormatTime` and `contract.ParseTime`
   like the rest of the package. Write with `PutRecord` so the record framing (`revision`,
   `generation`, `last_change`) is produced by the store like the other families.
4. Add `func (s *Service) ClearAuthFailures(tx *storage.Tx, peer string) error`, called by
   `api` on a successful authentication to reset a counter that has not locked (decide with the
   spec: FR-014 counts failures in a window; whether a success resets the window is NOT stated.
   Do NOT add clearing behaviour unless spec.md or plan.md says so. Confirm at WP start; the
   default is no clearing, drop this function if the spec is silent).
5. `session_expired` and every other refusal are not authentication failures: `RecordAuthFailure`
   is only for `unauthenticated` outcomes. State this in the doc comment, and make the peer key
   argument opaque to identity: reject an empty key with an error (a programming error from
   api, not a refusal), and never log or return it.
6. Persistence note for WP09 (record in the doc comment): the failing request's own response is
   `unauthenticated` and the surrounding transaction must still commit the counter;
   `Refusal.Committing()` is how a refusal keeps its writes. Identity does not call it; api
   does. Do not change `issuer.go` `unauthenticated()` semantics for existing callers.
7. Bound the table: do not add a scan or purge here. Boundedness is the peer-key's property
   (api derives a bounded key). Expired rows are left in place and overwritten on the next
   failure for that key. (An optional cheap prune is NOT in scope; if you believe one is
   needed, ask the orchestrator.)

**Files**: `internal/identity/lockout.go` (new), `internal/identity/api.go` (only if a Deps
or interface edit is genuinely needed; prefer none).

**Validation**: T023 tests below; `go vet ./internal/identity/...`.

### Subtask T020: Lockout check API for api

**Purpose**: Give `api` one call to make before credential verification, answering a refusal
that is identical for every presented credential.

**Steps**:

1. Add `func (s *Service) CheckLockout(tx *storage.Tx, peer string) error` in `lockout.go`. It
   takes no bearer or credential argument at all, so identical answers for every presented
   credential hold by construction (SC-007). Return nil when no record exists, when the record
   has no `until`, or when `until` is at or before `tx.Now()` (an expired counter written by
   `store_write` is served normally; do not treat a stale `failures` count with an elapsed
   window as locked).
2. When locked return `contract.Refuse(contract.CodeBusy)` with `RetryAfter` set to the
   remaining whole seconds, rounded up, minimum 1 (`ceil(until - now)`). `api` puts the same
   value in `retry_after_seconds` and the `Retry-After` header (WP09 criterion 2; contract text
   by WP01). Do not add data members that vary by credential. Add no `WithData` content that
   would differ between calls beyond the remaining seconds.
3. A second peer key stays admitted (R1-7): the lookup is by the exact key only; never prefix,
   range or wildcard scan.
4. The check is a read: it must be callable inside the read or write transaction `api` already
   holds before `Authenticator.Lookup`. Confirm at WP start whether `api` calls it from a
   read-only transaction (`storage.Tx` read path) and keep the function free of writes.
5. Document the call order for WP09 in the doc comment: `CheckLockout` first; verification
   via `Issuer.Lookup`; on an `unauthenticated` result `RecordAuthFailure` (committing); the
   key comes from the accepted connection, never the bearer.
6. Expose both through the `Service` type only. Do NOT add an `api` import beyond the existing
   `internal/api/op` import (identity must not import `internal/api`). If WP09 will need an
   interface, it declares it in `api`; identity just provides methods.

**Files**: `internal/identity/lockout.go`.

**Validation**: lockout tests (T023): locked answer is identical for valid, invalid and absent
credentials; a second key is admitted; expired record admitted; `RetryAfter` exact.

### Subtask T021: identity.renew

**Purpose**: Let an eligible bearer replace its own secret hash, with the safety checks and
lost-reply recovery the spec requires.

**Steps**:

1. Confirm WP01's request shape for `identity.renew` in `shapes.go` (expected body:
   `schema_version` and `bearer_sha256`; confirm at WP start) and its response schema under
   `docs/design/slice-1-contracts/schemas/http/`. The handler's `Data` must validate against
   that response schema (expected a credential view with id, kind, `renewed_at`; confirm). Use
   the exported or package shape variable WP01 defines; if its name is not `renewShape`, use
   its real name and do not redefine it.
2. In `renew.go` add `func (s *Service) renew(c *op.Call) (contract.Result, error)` and
   register `identity.renew` in `identityOps()` in `ops.go`:
   `Method: POST`, `Bearers: op.Base | op.Session`, `Owner: "identity"`, `OK: 200`, keyed
   policy `{HeaderRequired, KeyFromHeader, RenewNever}` (the same `keyed` closure), `Shape:
   renewShape`, `Handle: s.renew`. Add the route name exactly as WP01's `surfaces.md` and
   catalogue name it (`identity.renew`, POST `/v1/identity/renew`).
3. Retry scope (R1-9, important). `api/retry.go` `retryScope` has no default for a base
   principal and, for a session principal, scopes by session id. Renewal replay is authenticated
   with a DIFFERENT bearer than the original (the pending new one) but the same credential, so
   the scope must be stable across the swap. Set `Op.Scope` to a function returning
   `[]any{"credential", c.Principal.CredentialID}` (credential id is unchanged by renewal) for
   both kinds. Confirm at WP start that `Scope` is consulted for the reservation key by
   `findRetry` (it is: `operation.Scope` wins in `retryScope`) and that a session principal
   whose session credential is later replaced by `ReplaceSession` (a join rejoin, a different
   credential id) is not in scope here.
4. Handler logic, all in the one transaction `c.Tx`:
   a. Eligibility from `c.Principal` (authentication decided the target, never from the
      body): `Kind` base or session; load the credential by `c.Principal.CredentialID`; refuse
      `unauthenticated` if it is missing or `RevokedAt != nil` (the pipeline already filters
      revoked and expired, but recheck in the transaction: R1-8 "revocation ... checked in the
      transaction before the index swap"). Operator and registration bearers cannot reach the
      op (bearer mask), no extra branch.
   b. Hash uniqueness: refuse `state_conflict` (the same code `requireAvailableHash` uses) when
      the new hash equals ANY existing credential hash, revoked included, or the credential's
      own current hash, or a registration key hash. Reuse `s.requireAvailableHash` (it checks
      `credential_by_hash` and registration keys) and confirm the index still holds revoked
      credentials' hashes so revoked ones are covered; if the revoked-credential case is not
      covered by the index, add an explicit scan of `credentials` through `s.owned.In(tx).Scan`
      (as `findCredential` does). A colliding vector must be refused with no state change.
   c. The swap: `bucket.Delete("credential_by_hash", []any{old.Hash})`, set `entry.Hash =
      newHash`, `entry.RenewedAt = now` (the `renewed_at` field WP01 added to the credentials
      schema; add a `RenewedAt *string` json field to `credential` in `credentials.go` matching
      the schema exactly), `PutRecord("credentials", ...)`, then `PutIndex("credential_by_hash",
      []any{newHash}, entry.ID)`. Keep `Capabilities`, `Audience`, `IssuedAt`, `ExpiresAt`,
      `Subject`, `Kind`, `ID` unchanged (grants, audience, validity rule kept).
   d. Result: code ok, `Data` with the credential id, kind, `renewed_at`; never the hash or any
      bearer (NFR-004).
5. Replay (R1-9). Retry-key replay is generic (`api/retry.go` `replay` returns the reserved
   result, `Replayed: true`, and calls `Op.Replay` when set). After a successful renewal the
   old bearer no longer authenticates; the replay arrives authenticated with the NEW bearer
   (index now maps new hash to the same credential id), same key, same body, so `retryScope`
   resolves to the same scope and the saved result returns with the credential id unchanged.
   The handler is not invoked again, so the swap is not repeated. Prove this in tests for both
   kinds. Do not set `Op.Replay` unless a test shows the saved result needs adjusting; if a
   base replay arrives from a retired session path, confirm at WP start.
6. The session credential has a lease and `SessionGate` renewal (`RenewRule`); use `RenewNever`
   so renewal of the secret does not itself renew the lease, matching the slice-1 identity ops.
   Do not touch session state (single writer: identity does not write sessions).
7. A different request body under the same key must return `retry_key_reused` through the
   existing `findRetry` digest check; no code needed here, but test through the real
   retry-registry path only if a fake `api` is cheap; otherwise leave to WP09.

**Files**: `internal/identity/renew.go` (new), `internal/identity/ops.go`,
`internal/identity/credentials.go`.

**Validation**: renew tests (T023).

### Subtask T022: identity.list for the operator

**Purpose**: Operator inventory of credentials with no secret or hash.

**Steps**:

1. Confirm WP01's `identity.list` response schema (route GET `/v1/identity/list`, no
   idempotency key) and any query shape in `shapes.go`. The result member names must match it
   exactly (expected `credentials` array of `{id, kind, subject, issued_at, expires_at,
   revoked_at}` plus possibly `renewed_at`; confirm at WP start).
2. In `list.go` add `func (s *Service) list(c *op.Call) (contract.Result, error)`: scan the
   `credentials` family with `s.owned.In(c.Tx).Scan("credentials", nil, ...)`, project each
   record into a dedicated view struct that has NO `hash` field (do not marshal the stored
   `credential` struct; build the view explicitly), sorted by `issued_at` then `id` for a
   deterministic answer. Include revocation as `revoked_at` (null when live) and validity as
   `issued_at` and `expires_at`. Do not list registration keys (not in the contract; confirm at
   WP start from the response schema).
3. Register in `identityOps()`: `Method: GET`, `Bearers: op.Operator`, `Owner: "identity"`,
   `OK: 200`, policy `{HeaderForbidden, KeyNone, RenewNever}`, `Shape` per WP01's query shape
   (nil if none), `Handle: s.list`.
4. Pagination: do not invent it. If WP01's schema defines a limit or cursor, implement it
   exactly; if it defines none, return all rows.
5. NFR-004 check: add a negative assertion in the test that the marshalled result contains
   neither the stored hash value of any credential nor the string `hash`.

**Files**: `internal/identity/list.go` (new), `internal/identity/ops.go`.

**Validation**: list tests (T023); the contract validate command; `gofmt -l .`.

### Subtask T023: Tests

**Purpose**: Prove every behaviour above with tests that need only WP01's catalogue (`busy`,
codes), WP01's identity schemas and the base. No dependency on WP09; api behaviours are faked
or driven by calling the service methods directly.

**Steps** (use `tempStore(t, Families(), nil)`, `write`, `sampleTime`; keep the package's
existing table-light style; use placeholders such as `bus.example.test`, no real secrets):

1. `lockout_test.go`:
   - Four failures for one peer key do not lock (`CheckLockout` returns nil); the fifth locks;
     the refusal code is `busy` and `RetryAfter` equals 900 at the locking instant.
   - Failures spread over more than 15 minutes (advance the transaction time with
     `tx.SetNow`) do not accumulate to a lock; a new window starts.
   - A locked peer's answer is identical for every presented credential: since `CheckLockout`
     takes no credential, test the property by calling it with three different peers' worth
     of presented bearers through a small fake `api` loop that calls `CheckLockout(peer)` then
     `Issuer().Lookup(...)` and assert the refusal bytes (`contract.RefusalEnvelope`) are equal
     for a valid base bearer, an invalid bearer, and no bearer (SC-007).
   - A second peer key is admitted while the first is locked (R1-7).
   - Same key across separate transactions and a store reopen sees the same counter (fresh
     connections share the key).
   - An expired counter admitted: write a record directly through the owner bucket with
     `until` in the past and `failures` 5; `CheckLockout` returns nil, and the next
     `RecordAuthFailure` starts a fresh window at 1.
   - `RetryAfter` rounds up and is at least 1 near expiry.
   - An empty peer key is an error, not a refusal.
2. `renew_test.go` (both kinds; build credentials through `CreateSession`, `register` or
   `newCredential` plus `putNewCredential`):
   - Success: new hash authenticates through `Issuer().Lookup`, old bearer returns
     `unauthenticated`; `credential_by_hash` has exactly one entry for the credential;
     `Capabilities`, `Audience`, `IssuedAt`, `ExpiresAt`, `Subject` unchanged; `renewed_at`
     set; the result has no hash member.
   - Collision with another live credential's hash, a REVOKED credential's hash, a registration
     key's hash, and the credential's own current hash: each refused, with no store change
     (compare scan output before and after) (R1-8).
   - Revoked credential: refused `unauthenticated` even if the handler is called directly.
   - Eligibility: handler called with operator or registration principals is not reachable by
     the bearer mask; assert the op's `Bearers` is exactly `op.Base|op.Session`.
   - Target from authentication: a body that tries to carry another credential id is rejected
     by the shape (WP01) and, in the handler, the target is `c.Principal.CredentialID`.
   - Replay (R1-9), base and session: drive a small in-test retry registry over
     `storage.Tx.Reserve` and `Reservation` exactly as `api/retry.go` does (reserve after the
     first call; second call authenticates with the NEW bearer through `Lookup`, looks up the
     reservation by the op's `Scope` and key, compares the intent digest, and returns the saved
     result). Assert the saved result's credential id is unchanged, the handler is not run
     again, and the stored hash is the new one still. Keep the harness local to the test file
     and small; if it grows beyond ~40 lines, ask whether a smaller seam exists.
   - `Op.Scope` returns `{"credential", id}` and is the same before and after renewal.
3. `list_test.go`: lists operator, base, session and a revoked credential; fields and
   ordering; no `hash` anywhere in the marshalled `Data` (assert the actual hash strings are
   absent too); empty-store behaviour; operator-only bearer mask; GET with no key header
   policy.
4. Existing tests (`ops_test.go`, `credentials_test.go`, `issuer_test.go`, `helpers_test.go`):
   extend only as needed (for example `identityOps` now returns five ops; update any
   count assertion). Add `fakeAgents` entries only if a new `Agents` method is needed (none
   expected).
5. Keep tests independent of WP09: no import of `internal/api` (only `internal/api/op`, which
   the package already imports).

**Files**: `lockout_test.go`, `renew_test.go`, `list_test.go` (new), and the existing test
files above as needed.

**Validation**: `go test ./internal/identity/...` passes with only WP01 merged into the lane.

## Acceptance commands

```
go vet ./...
go test ./...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go run ./cmd/hygiene
go test -count=1 ./internal/identity/...
```

`gofmt -l .` must print nothing. Run `go run ./cmd/hygiene` before every push.

## Size budget

Component: identity. Now 578 (non-test `.go` lines at 8df45d9f), estimated slice-2 addition
300, expected about 878, gate 1,700 (the target design's per-component high). The gate is far
away; stay lean. If a change would approach or pass the gate, STOP and report to the
orchestrator before passing it. Do not touch cli, api or contract sizes; this WP adds no code
there.

## Definition of Done

- Every subtask recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`
  (event-sourced, not a checkbox): T019, T020, T021, T022, T023.
- Lockout API (`RecordAuthFailure`, `CheckLockout`) present, keyed by the handed-in peer key
  only, 5 in 15 minutes / locked 15 minutes, only authentication failures counted, answer
  independent of the presented credential, second peer admitted, expired counter served.
- `identity.renew` and `identity.list` registered in `identityOps()` with the bearer masks and
  policies above; renewal swaps the index only after revocation and uniqueness checks in one
  transaction; replay with the pending new bearer returns the saved result for both bearer
  kinds; list carries no hash.
- Tests for all of the above pass with only WP01 and the base; all acceptance commands green;
  size gate passes; hygiene clean.
- Only owned files changed; `shapes.go` and `shapes_test.go` untouched.
- Commits use `spec-kitty agent safe-commit` (or the runbook's commit command) with each path
  as a separate argument.

## Risks

- **Counter must commit on a failed request.** A refused request normally rolls back. If api
  does not use `Refusal.Committing()` (or an equivalent) for the recording write, the counter
  never persists. Identity cannot fix this; document the requirement in the API doc comments
  and flag it to the orchestrator for WP09.
- **Replay scope mismatch.** If `Op.Scope` is not stable across the swap, the replay misses the
  reservation and re-runs the handler against the new bearer, which would then try to renew
  again (hash-collision refusal or a second swap). Test this explicitly for base and session.
- **Hash uniqueness gaps.** `credential_by_hash` may not index revoked credentials' hashes
  after any slice-1 revoke path. Confirm and scan if needed (R1-8).
- **Peer key assumptions.** The key shape (length, charset) is api's and WP01's schema's.
  Do not add parsing; treat it as an opaque bounded string and validate only non-empty.
- **Unknown spec text.** Whether a success clears a counter is unspecified; do not add it
  without a spec line.
- **Secrets in tests and logs.** Use clearly fake bearers; never print hashes in failure
  messages.

## Reviewer Guidance

The Claude Sonnet per-WP reviewer checks:

1. Peer key is only an argument; nothing in `internal/identity` derives it from a bearer,
   header or request. `CheckLockout` takes no credential and cannot vary by it.
2. The window and lock arithmetic (5, 15 minutes, 15 minutes), rounding of `RetryAfter`, and
   that `session_expired` and non-authentication refusals are not counted.
3. Expired persisted counters are served normally; a second key is unaffected.
4. Renewal: target from `c.Principal`; revocation, uniqueness against every credential
   (revoked included) and registration keys, and the index swap all inside one transaction,
   uniqueness before the swap; unchanged grants, audience, validity rule; old bearer
   unauthenticated.
5. Replay with the pending new bearer works for base and session through a stable `Op.Scope`;
   the saved result keeps the credential id.
6. `identity.list` is operator-only and contains no hash or secret in any member.
7. Tests need only WP01 (catalogue `busy`, codes, identity schemas) and the base; no import of
   `internal/api`; no edits to `shapes.go` or `shapes_test.go`; only owned files touched.
8. Size and gates: identity under 1,700; vet, test, gofmt, validate, hygiene all clean; public
   hygiene (placeholders only, no secrets, tokens, tailnet names or IPs).
9. Any cross-WP need (api commit-on-refusal, route registration) is reported, not worked around.
