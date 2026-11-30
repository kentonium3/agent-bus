---
work_package_id: WP01
title: Server lockout per route class, known hashes, retired marker, durable clear, read-renewal fail-closed
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-011
- NFR-001
- NFR-002
- NFR-003
- NFR-004
- C-001
- C-002
- C-005
- C-006
- SC-001
- SC-002
- SC-003
planning_base_branch: fix/lockout-key
merge_target_branch: fix/lockout-key
branch_strategy: Planning artifacts for this mission were generated on fix/lockout-key. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/lockout-key unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lockout-key-01M8PPBS
base_commit: ffe64450b2fce2511005b69b79ef9f0f0483b826
created_at: '2026-11-30T17:35:15.508512+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/identity/lockout.go
- internal/identity/issuer.go
- internal/identity/renew.go
- internal/identity/lockout_test.go
- internal/identity/issuer_test.go
- internal/identity/renew_test.go
- internal/api/pipeline.go
- internal/api/lockout.go
- internal/api/renew.go
- internal/api/lockout_test.go
- internal/api/pipeline_test.go
- internal/api/renew_test.go
- internal/api/longpoll_test.go
- internal/api/snapshot_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Server lockout per route class, known hashes, retired marker, durable clear, read-renewal fail-closed

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Change the server so that (1) authentication failures are counted per peer and per route class, (2) presentations of hashes the bus already knows never count, (3) a renewal keeps the previous hash under a fixed retired marker, (4) a successful authentication that passes the route's effective kind check clears its class's counter durably even when the request is then refused, and (5) the read-renewal path fails closed. Go tests prove each point. Contract text and vectors are WP02's, not yours.

## Context

Read first: `kitty-specs/lockout-key-01M8PPBS/spec.md` and `plan.md` "Engineering Alignment" items 1-5 and 8, plus "Post-plan review disposition". These are ruled; do not redesign.

Key facts from the code at the mission base (main 2ee22c97):
- `internal/api/lockout.go` `peerKey(r)` = hex sha256 of the peer address (IPv6 masked to /64). It stays as is; it is the "peer subject hash".
- `internal/api/pipeline.go` `authorize` (line ~143) calls `service.CheckLockout(call.Tx, input.peer)` before lookup, records failures with `RecordAuthFailure` and returns `refusal.Committing()` (writable routes) or defers through `afterRead`/`lockoutWrite` (read-view routes via `status.CounterView`: `controller.status`, POST `controller.snapshot`). On success it calls `ClearAuthFailures` (which re-checks the lock first) when `HasAuthFailures` (only checked on read-view routes today).
- The effective kind check is at `pipeline.go:209`: `p.Kind&operation.Bearers == 0 || join && p.Kind == op.Session && p.SessionState != "gone"` answers `forbidden`. For `session.join` with a session bearer, `SessionGate.Authorize` then applies due retirement; `CodeSessionExpired` means continuity accepted (returns nil); `CodeNotMember` returns `forbidden("base").Committing()`.
- `internal/storage/tx.go`: `Store.Update` holds the writer lock; a callback returning `storage.RollbackThen(fn)` rolls back and runs `fn` in one fresh writable transaction before releasing the lock. A `*contract.Refusal` with `Commit` set commits the transaction.
- `internal/identity/issuer.go` `Lookup`: index miss → `lookupRegistration` (zero record when absent); revoked credential → `revokedRefusal{unauthenticated()}` (exempt via `ErrRevokedCredential`); expired → plain `unauthenticated()` (counts today).
- `internal/identity/renew.go` deletes the old `credential_by_hash` entry today.
- `internal/api/renew.go` `renewRead` falls back to `Renew` when the gate lacks `RenewRead` (J-10).

Size: api is 1,644 of 1,650 lines (gate counts production lines; run `go test -count=1 -v -run TestSizeGate ./internal/buildgate`). Put logic in `identity` (920/1,700) where you can. Do NOT golf or squeeze. If api ends over 1,650, finish correctly and report the number; the orchestrator reports it to the lead.

Go toolchain: use `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go` if `go` is not on PATH.

## Branch Strategy

- Planning base and final merge target: `fix/lockout-key`. Execution worktree: the lane worktree the orchestrator gives you (from `lanes.json`).
- Never move the mission branch by hand; never rebase.
- Implementation command (run by the orchestrator, not you): `spec-kitty agent action implement WP01 --agent codex --mission lockout-key-01M8PPBS`

## Owned files

Only the files in frontmatter `owned_files`. If another file must change, STOP and report the path and reason to the orchestrator before editing it.

### Subtask T001: Route class and the lockout key (identity)

**Purpose**: one pure function derives the class from a route's accepted-bearer mask; one function derives the stored key.

**Steps**:
1. In `internal/identity/lockout.go` add an exported `LockoutKey(peer string, bearers op.BearerKind) string` returning hex sha256 of `peer + "/" + class`, where class is:
   - `"registration"` if `bearers == op.Registration`;
   - `"operator"` if `bearers == op.Operator`;
   - `"shared"` if `bearers&op.Operator != 0 && bearers&(op.Base|op.Session) != 0`;
   - `"agent"` otherwise (base and/or session only).
   An empty `peer` must still be refused by `loadLockout` (keep that guard: compute the key only when peer is non-empty, or return "" for an empty peer so the existing error fires).
2. Unit test in `internal/identity/lockout_test.go`: the four masks in use today (`op.Operator`, `op.Session`, `op.Base`, `op.Base|op.Session`, `op.Session|op.Operator`, `op.Registration`) map to the expected class; four distinct keys for one peer; two peers give different keys for the same class.

**Validation**: `go test ./internal/identity/ -run Lockout`.

### Subtask T002: Pipeline: class key, effective-kind clear, durable clear on refusal

**Purpose**: FR-001, FR-002, FR-006, FR-007; plan alignment 5.

**Steps**:
1. In `authorize`, compute `key := identity.LockoutKey(input.peer, operation.Bearers)` once and use it everywhere `input.peer` was passed to `CheckLockout`, `RecordAuthFailure`, `HasAuthFailures`, `ClearAuthFailures`.
2. Failure recording is unchanged in shape: writable routes record in the request transaction and return `refusal.Committing()`; read-view routes defer through `lockoutWrite`. Known-credential refusals (T003's `ErrKnownCredential`) never record.
3. Clear scheduling: read `HasAuthFailures(call.Tx, key)` on every route (not only read-view routes). Schedule the clear only when it is true AND the effective kind check passed:
   - non-session principals: immediately after the kind check passes (where `call.Principal = p` is set);
   - session principals on non-join routes: also immediately after the kind check passes (session_expired and later refusals are "later refusals" and must not undo the clear);
   - `session.join` with a session bearer: only when continuity is accepted (the `CodeSessionExpired` → nil branch and the `err == nil` branch); NOT on `CodeNotMember` (the committing `forbidden("base")` after due retirement) and not on any other error.
4. Writable routes: apply the clear in the request transaction (as today). In `snapshot`, when the run callback is about to return a non-committing `*contract.Refusal` and a clear was applied, return instead `storage.RollbackThen(func(fresh *storage.Tx) error { ... })` that runs `h.app.beforeWrite(fresh)`, sets `fresh.SetNow(...)` and the same change, re-applies the conditional `ClearAuthFailures(fresh, key)` and returns the original refusal as `Committing()`. If the handler itself returned a `RollbackThen` (the existing lease fallback at `pipeline.go:93`), the single replacement must run `beforeWrite` once, set time and change, re-apply the clear, then run the handler's fallback. Plain (non-refusal) errors clear nothing. Keep the ordering so `ClearAuthFailures` still refuses (busy) when the class became locked in between.
5. Read-view routes: keep the deferred `lockoutWrite`; apply it after the read when the outcome is nil or any `*contract.Refusal` (today only nil or a committing refusal). Reset `lockoutWrite` at the start of every attempt so only the final attempt's accounting survives, including the case where `CounterView` gives up and synthesizes `busy` (that path must apply no accounting).
6. Outside calls: the clear stays before the cancellation check and the `Outside` invocation, so `snapshot_test.go:72` (the manifest includes the clear) stays green.

**Files**: `internal/api/pipeline.go` (net small), tests in `internal/api/lockout_test.go`, `pipeline_test.go`, `renew_test.go`, `snapshot_test.go`.

**Validation (tests to write or restate)**:
- Class isolation: five unknown bearers on an agent route lock agent routes (busy for a valid session bearer) while an operator-only route admits the valid operator bearer from the same peer; same for shared; same for operator (agent and shared stay open).
- Durable clear: four unknown bearers, then a valid accepted-kind bearer on a request refused later (invalid query or a forbidden grant), then a fifth unknown (401), then a valid same-class probe is admitted.
- Wrong kind: four unknown on operator-only routes, a valid session bearer on an operator-only route (forbidden), a fifth unknown (401), then the valid operator probe gets busy.
- Join: the join-state test (`pipeline_test.go` ~line 300, states idle/left/retired/gone) with a pre-seeded counter: only gone (continuity accepted) clears. The due-retirement test (`renew_test.go` ~line 291, `TestJoinCommitsDueRetirementBeforeDecoding`) with a seeded counter: retirement commits and the counter is intact.
- Restate `TestLockoutFailureClassification` (`lockout_test.go:~117`): its "forbidden leaves the counter intact" comment still holds for wrong kind; known (revoked) never counts.
- Restate the bare-peer-key assertion (`lockout_test.go:~97`, "lockout was not stored under the hash of the peer address") to the class key.
- Writable route refusal after accepted auth commits the clear exactly once; a plain handler error clears nothing.

### Subtask T003: Known hashes in Lookup

**Purpose**: FR-003, NFR-002; plan alignment 3.

**Steps**:
1. Rename the exported sentinel to `ErrKnownCredential` (keep the `revokedRefusal` wrapper type or rename it to `knownRefusal`; the 401 body and `WWW-Authenticate: Bearer` must stay byte-identical to the unknown case). Update the single `api` use in `authorize`.
2. Return the known refusal for: any `credential_by_hash` hit whose target credential does not exist (this includes the retired marker), is revoked, is expired by `expires_at`, has a malformed session subject or an unknown kind; a credential hash presented on the registration route; a registration-key record that exists (`ID != ""`) and is revoked or past `ExpiresAt`.
3. Keep counting: a hash with no index entry and no registration-key record; missing or malformed Authorization (handled in `api`).
4. A spent registration key stays `active` and authenticates as today (receipt replay must keep working).

**Validation**: `internal/identity/issuer_test.go`: a table over every unusable state asserting the refusal `errors.Is(err, ErrKnownCredential)` and that its rendered body/header equal the unknown case's (extend the existing byte comparison near line 91). A registration miss is NOT known. Restate the expired-count test in `internal/identity/lockout_test.go` (~line 192, scenario "expired") to expect no count.

### Subtask T004: Retired marker on renewal and store-path proofs

**Purpose**: FR-004, FR-005; plan alignment 4.

**Steps**:
1. In `internal/identity/renew.go`, replace the `Delete("credential_by_hash", oldHash)` with a `PutIndex("credential_by_hash", []any{oldHash}, retiredMarker)` where `retiredMarker = "c-retiredcredentialmarker000"` (an unexported const in identity; it matches the frozen store pattern `^c-[0-9a-z]{26}$`). Then index the new hash as today.
2. Restate the renewal test (`internal/identity/renew_test.go` ~line 169, "old hash remains indexed"): the old hash IS indexed, with target = the marker; exactly one entry targets the credential id (the new hash).
3. Re-issue refusal: after renewal, `CreateOperator`/`CreateSession`/register with the old hash fails `state_conflict` (`HashTaken`).
4. Previous-binary safety: a test that applies the pre-mission lookup rule (index hit → load target credential → if missing, unauthenticated) to a post-renewal store and asserts the predecessor resolves to no principal. Write it as a small helper in the test that mimics the old rule against the stored rows; do not keep old production code.
5. Dangling-target proofs (lead ruling): a Go test that renews, closes the store and reopens it in strict mode (`storage.Open` with the strict validation used at server start) and runs the store integrity check used by the server; both succeed with the marker row present. If either treats the missing target as corrupt, STOP and report to the orchestrator before changing any check (the lead rules first). Restore and compact proofs are WP02's vectors.

**Validation**: `go test ./internal/identity/...`.

### Subtask T005: J-10 read renewal fails closed

**Purpose**: FR-011.

**Steps**:
1. `internal/api/renew.go` `renewRead`: when `h.app.SessionGate` does not implement `readRenewer`, return an internal error (e.g. `errors.New("session gate cannot renew a read")`); no fallback to `Renew`.
2. Replace `TestReadRenewalFallsBackToRenew` (`renew_test.go` ~line 118) with a test using a gate lacking `RenewRead` whose `Renew` call count stays zero and whose request fails.
3. Give the ordinary read and long-poll fakes (`longpoll_test.go` ~line 141 and any shared fake) an explicit `RenewRead` so existing tests keep passing.

**Validation**: `go test ./internal/api/ -run 'Renew|LongPoll'`.

### Subtask T006: Whole-package gates and size

**Steps**:
1. `go test ./...`; `GOOS=linux go vet ./...`, `GOOS=darwin go vet ./...`, `GOOS=windows go vet ./...`; `gofmt -l .` empty; `go run ./cmd/hygiene .`.
2. `go test -count=1 -v -run TestSizeGate ./internal/buildgate`: record api, identity numbers in your final message.
3. Vectors will be red where WP02 has not yet updated them (the old lockout key constants in `identity-lockout-expiry`, the all-routes vector's cross-class steps). Do NOT edit vectors; list the failing vector ids in your final message for WP02.

## Definition of Done

- T001-T006 recorded done by the orchestrator via `spec-kitty agent tasks mark-status`.
- All Go tests above exist and pass; `go test ./...` green except vector-runner tests that WP02 updates (listed by id).
- api ≤ 1,650 or the number reported; identity ≤ 1,700.
- No file outside `owned_files` changed unless posted and approved first.
- Commits are scoped (`git add` of owned paths only); messages end with the attribution lines the orchestrator gives you.

## Risks

- api size: report, don't squeeze.
- RollbackThen interplay with the lease fallback: one replacement transaction only (`Store.Update` runs at most one).
- Over-broad "known" classification would exempt guesses: a registration miss and an index miss must still count.

## Reviewer Guidance

- Verify a wrong-kind valid bearer clears nothing and a non-gone or due-retired join clears nothing.
- Verify writable failures are still recorded inside the request transaction (no deferral on writable routes).
- Verify the 401 bytes are identical across unknown and every known state.
- Verify no production path treats the retired marker row as corrupt.
