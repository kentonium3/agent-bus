---
work_package_id: WP09
title: 'identity and membership: restore reset functions, operator mint, session summary, ended list, scope'
dependencies:
- WP04
requirement_refs:
- FR-003
- FR-010
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 735ddf1f9111516cd11a53a8a4343b7e767c284a
created_at: '2026-11-29T23:10:05.729677+00:00'
subtasks:
- T036
- T037
- T038
- T039
- T040
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/identity/reset.go
- internal/identity/reset_test.go
- internal/membership/reset.go
- internal/membership/reset_test.go
- internal/membership/summary.go
- internal/membership/summary_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/identity/reset.go
- internal/identity/credentials.go
- internal/identity/reset_test.go
- internal/membership/reset.go
- internal/membership/reset_test.go
- internal/membership/summary.go
- internal/membership/summary_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP09: identity and membership: restore reset functions, operator mint, session summary, ended list, scope

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Give identity and membership the owner functions a restore runs on the restored (candidate) store: revoke
every credential and registration key, mint one fresh operator credential, retire every non-terminal session,
and give the status read its session counts, the ended-session list and a per-session scope lookup.

## Context

A slice-5 restore is an **identity epoch reset** (lead ruling 21:21Z, plan "Restore: an identity epoch
reset"). It runs ONE write transaction on the candidate store (composed later by `api.Reset`, WP13). Each
record written in it is attributed to the rule `restore` (`last_change = {by: "rule", name: "restore",
actor: null}`). After it, nothing from before the restore authorizes: every pre-restore base, session and
operator bearer is refused and no registration key registers. The frozen `store.storage.meta:1` has no epoch
member, so the epoch is realized as revocation of every credential (CR-S5-7 proposes a stored epoch for 5b).

Principle 9.3 (one writer): each record is written by its owner's code. So identity revokes credentials and
keys, membership retires sessions, messaging stalls work (WP10). No package writes another's records.

The status read (WP12, via adapters in WP13) needs session counts by state including `left` (R1-22), the
ids of ended sessions (`left` or `retired`) for retention (WP11), and a session's project, role and state.

### What the real code looks like (read it first; plan sketches corrected here)

- `internal/identity/credentials.go`: record type `credential{ID, Kind ("base"|"session"|"operator"),
  Subject, Hash, Capabilities, Audience, IssuedAt, ExpiresAt, RevokedAt *string}` in family
  `identity/credentials` (key `[id]`), index `identity/credential_by_hash` (key `[hash]`, target id).
  `registrationKey{registrationView{ID, MaxRegistrations, Uses, ExpiresAt, Status ("active"|"revoked")}, Hash}`
  in `identity/registration_keys` (key `[id]`). Records are written with `s.owned.In(tx).PutRecord(family,
  key, rec)`; PutRecord overlays the common fields (revision, generation, last_change from `tx.CurrentChange()`).
- `Issuer.Lookup` (`issuer.go`) refuses any credential whose `RevokedAt != nil` with `unauthenticated`, and
  `lookupRegistration` refuses a key whose status is not active. So revocation is exactly "set RevokedAt" /
  "set Status revoked"; the hash index stays (hash uniqueness across kinds is kept).
- `CreateOperator(tx, hash, origin)` creates an operator credential from a SHA-256 hex `hash`
  (`bearerHash`: hex of sha256 of the bearer bytes). The CLI's secret format is `cli.GenerateSecret()`:
  32 random bytes, `base64.RawURLEncoding`. identity cannot import `internal/cli`; MintOperator generates the
  same format with `crypto/rand` and `encoding/base64` itself.
- `OperatorID(tx)` uses `findCredential(kind == "operator")`, which errors "multiple matching credentials"
  when two exist. After a restore there are two operator credentials (the revoked old one and the new one).
  **Sanctioned out-of-map edit (one line, reason recorded in the commit):** in
  `internal/identity/credentials.go`, `OperatorID`'s match becomes `entry.Kind == "operator" &&
  entry.RevokedAt == nil`. Before slice 5 no operator credential is ever revoked, so slice-1 behaviour is
  unchanged. No other line of that file changes.
- `internal/membership`: `sessionRecord{RecordMeta, Agent, ConversationRef, Project, Role, State, Presence,
  Restriction, LeaseDeadline, RetireDeadline, Incarnation, Seat}`; states `idle`, `working`, `gone`, `left`,
  `retired` (`live()` = idle|working; `departed()` = left|retired). `s.sessions(tx, include)` scans
  `membership/sessions`. `RetireAgentSessions` (presence.go) is the transition `identity.revoke` uses: for
  each non-departed session of the agent it calls `s.depart(tx, &r, "retired", at)` (remove.go), which sets
  the state, clears the lease or retirement deadline, clears idle tracking and calls
  `s.deps.Holds.StallHeldBy(tx, r.ID, at)` (held work claims to `stalled`). `ruleChange(tx, rule)`
  (expiry.go) sets `{by: rule, name}` and returns a restore func.
- `core` is not changed (no new constant there). Declare `const ruleRestore = "restore"` locally in each
  package's reset.go.
- Import rules (`TestImportGraph`): identity and membership may import only core, storage, contract,
  platform, api/op. So these functions return package-local types; WP13 adapts them to status types.

### Interfaces this WP provides (frozen in the plan; exact)

```go
// internal/identity/reset.go
type ResetCounts struct{ Credentials, RegistrationKeys int } // records changed by this call
func (s *Service) ResetAll(tx *storage.Tx) (ResetCounts, error)
func (s *Service) MintOperator(tx *storage.Tx) (id, secret string, err error)

// internal/membership/reset.go
func (s *Service) RetireAll(tx *storage.Tx, now time.Time) (int, error)

// internal/membership/summary.go
type Summary struct{ Idle, Working, Gone, Left, Retired int }
func (s *Service) Summary(tx *storage.Tx) (Summary, error)
func (s *Service) EndedSessions(tx *storage.Tx) ([]string, error)
func (s *Service) SessionScope(tx *storage.Tx, session string) (project, role, state string, found bool, err error)
```

Consumers: WP13 (`api.Reset` composes ResetAll, RetireAll, messaging.StallOpenWork and MintOperator; and
adapts Summary, EndedSessions to `status.Deps`). Recommended call order in `api.Reset` (for WP13; noted here
so your tests match): `ResetAll`, then messaging `StallOpenWork`, then `RetireAll`, then `MintOperator`. With
that order every open delivery is already stalled by rule `restore` when `RetireAll` runs, so its
`StallHeldBy` finds no leased claim. `RetireAll` must still be correct in any order (a leased claim it finds
is stalled through `StallHeldBy` exactly as `identity.revoke` does).

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- `internal/identity/credentials.go` is an owned existing file, changed by one line only (the `OperatorID` match above). Nothing outside the owned files.
- The minted secret is returned to the caller only. Never log it, never put it in an error, a test failure
  message, a record or a result; tests compare hashes, never print secrets.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.
Implementation command (run by the orchestrator, not the implementer):
`spec-kitty agent action implement WP09 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T036: identity `ResetAll`

**Purpose**: revoke every base, session and operator credential and every registration key in one call.

**Steps**:
1. Create `internal/identity/reset.go` with `const ruleRestore = "restore"` and `type ResetCounts`.
2. `ResetAll(tx)`: save `previous := tx.CurrentChange()`, set `tx.Change(storage.Change{By: "rule", Name:
   ruleRestore})`, `defer tx.Change(previous)`.
3. Scan `credentials` with `s.owned.In(tx).Scan("credentials", nil, ...)`, collecting records first (do not
   write while scanning a bbolt cursor), then for each with `RevokedAt == nil` set `RevokedAt =
   contract.FormatTime(tx.Now())` and `PutRecord("credentials", []any{id}, entry)`. Count only changed ones.
   Every kind is revoked: `base`, `session`, `operator`.
4. Scan `registration_keys` the same way; every key with `Status != "revoked"` becomes `"revoked"`
   (`PutRecord("registration_keys", []any{id}, key)`). Count changed ones.
5. Do not touch `credential_by_hash` (the index keeps every hash taken).
6. Idempotent: a second call on the same transaction changes nothing and returns zero counts.

**Files**: `internal/identity/reset.go` (new, ~45 lines with T037).

**Validation**: T040 tests (every kind revoked, last_change `rule`/`restore`, idempotent, Lookup refuses).

### Subtask T037: identity `MintOperator`

**Purpose**: mint the fresh operator credential the restore writes to `operator.bearer`.

**Steps**:
1. `MintOperator(tx) (id, secret string, err error)`: generate 32 bytes from `crypto/rand`; `secret =
   base64.RawURLEncoding.EncodeToString(raw)` (same format as `cli.GenerateSecret`).
2. `hash := bearerHash(secret)` (issuer.go). Origin: pass `""` to `CreateOperator` so `newCredential` uses
   `meta.BusOrigin`; the hat comes from meta too.
3. Under rule `restore` (same change handling as T036), call `s.CreateOperator(tx, hash, "")`. A hash
   collision returns `state_conflict` from `requireAvailableHash`; retry generation at most 3 times, then
   return the error (practically unreachable).
4. Return `(id, secret, nil)`. The secret leaves this function only as the return value.
5. Apply the sanctioned one-line `OperatorID` edit so `OperatorID` returns the single non-revoked operator.

**Files**: `internal/identity/reset.go` (in the ~45 above); `internal/identity/credentials.go` (one line).

**Validation**: after `ResetAll` then `MintOperator`, `Issuer().Lookup(tx, op.Operator, secret)` returns
`Kind op.Operator` with the new id; the old operator bearer is `unauthenticated`; `OperatorID` returns the new
id (one mint per reset is the only restore path; test exactly that). The returned secret matches
`^[A-Za-z0-9_-]{43}$`.

### Subtask T038: membership `RetireAll`

**Purpose**: retire every non-terminal session, with the same transition `identity.revoke` uses.

**Steps**:
1. Create `internal/membership/reset.go` with `const ruleRestore = "restore"`.
2. `RetireAll(tx, now)`: `defer ruleChange(tx, ruleRestore)()` (expiry.go helper).
3. `records, err := s.sessions(tx, func(r sessionRecord) bool { return !r.departed() })` (idle, working,
   gone; a `left` or `retired` session is terminal and untouched).
4. For each: `s.depart(tx, &r, "retired", now)` (remove.go). It clears the lease or retirement deadline,
   clears idle tracking and stalls held claims via `Holds.StallHeldBy` (which itself writes the delivery
   under `holder_gone` and restores the previous change; that is the existing D6 behaviour and is kept).
5. Return the number of sessions retired. Effects from `depart` are discarded (the restore result reports
   counts only).
6. Do not revoke credentials here (identity's `ResetAll` does). Do not touch `session_by_conversation`
   beyond what `depart` already does.

**Files**: `internal/membership/reset.go` (new, ~25 lines).

**Validation**: T040 (each of idle, working, gone becomes retired with last_change `rule`/`restore`; left and
retired untouched; a held claim is stalled through the fake `Holds`; deadlines removed).

### Subtask T039: membership `Summary`, `EndedSessions`, `SessionScope`

**Purpose**: the read side the status page and retention need.

**Steps**:
1. Create `internal/membership/summary.go`.
2. `Summary(tx)`: one scan of `sessions`; count by `State` into `Summary{Idle, Working, Gone, Left,
   Retired}`. An unknown state returns an error (never silently dropped: principle 9.6).
3. `EndedSessions(tx)`: ids (`r.ID`) of sessions whose state is `left` or `retired`, in key order.
4. `SessionScope(tx, session)`: `s.loadSession(tx, session)`; not found returns `found=false, err=nil`;
   else `(r.Project, r.Role, r.State, true, nil)`.
5. All three are read-only: they must work inside `store.View` (no writes, no hooks).

**Files**: `internal/membership/summary.go` (new, ~35 lines).

**Validation**: T040 (counts per state including `left`; ended list exact; scope found and not found; runs in
a read transaction).

### Subtask T040: tests

**Purpose**: prove every behaviour above in package tests, with no other slice-5 WP needed.

**Steps**:
1. `internal/identity/reset_test.go`: reuse the package's existing test helpers (`helpers_test.go`) to
   create a store with identity families, an operator, two agents with base credentials, two session
   credentials (`CreateSession`), and two registration keys (one already revoked). Run `ResetAll` in
   `store.Update`. Assert: every credential has `revoked_at` set and `last_change` `{by: "rule", name:
   "restore", actor: null}` (decode the stored record JSON); every key `status` `revoked`; counts equal the
   records actually changed (the pre-revoked key is not counted); a second `ResetAll` returns zero counts;
   `Issuer().Lookup` refuses each old bearer with `unauthenticated` and a registration bearer on
   `op.Registration` is refused.
2. Same file: `MintOperator` after `ResetAll`: new operator authenticates, old one does not, `OperatorID`
   returns the new id, secret format matches, and the stored record carries the hash, never the secret
   (assert the secret string does not occur in any stored value: scan both families' raw bytes).
3. `internal/membership/reset_test.go`: with the existing membership test helpers and a fake `Holds` that
   records `StallHeldBy` calls, seed sessions in idle, working, gone, left and retired. Run `RetireAll`.
   Assert states, attribution, the returned count (3), `StallHeldBy` called once per retired session, and no
   remaining lease or retirement deadline rows for them (scan `membership/deadlines`).
4. `internal/membership/summary_test.go`: Summary counts, EndedSessions order and content, SessionScope found
   and not found, all inside `store.View`.
5. Store-schema check: every record these functions write still decodes under the family's registered
   shape (reopen the store strictly with `storage.Open`, or read back through the existing family decode).

**Files**: three `_test.go` files (~250 lines total).

**Validation**: `GOTOOLCHAIN=go1.27.4 go test ./internal/identity/... ./internal/membership/...`.

## Acceptance

Run with only WP04 (and main) merged; no other slice-5 WP is needed:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test ./internal/identity/... ./internal/membership/...
GOTOOLCHAIN=go1.27.4 go test -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

Size: identity 578 + ~60 (gate 1,700); membership 1,845 + ~70 (gate 3,200). All slice-1 identity and
membership tests still pass unchanged.

## Definition of Done

- `ResetAll`, `MintOperator`, `RetireAll`, `Summary`, `EndedSessions`, `SessionScope` exist with the exact
  signatures above and package-local result types.
- Every record written carries `last_change` `{rule, restore}`; every credential kind and every key revoked.
- The `OperatorID` one-line edit is the only change outside owned files, with its reason in the commit.
- No secret appears in any log, error, record or test output.
- Tests above pass; buildgate tests pass.
- Each subtask recorded with `spec-kitty agent tasks mark-status T036 T037 T038 T039 T040 --status done`.

## Risks

- **Writing during a scan.** bbolt cursors misbehave when the bucket is mutated mid-iteration. Collect then
  write.
- **Attribution leaks.** Forgetting to restore the previous `tx.Change` would mis-attribute later writes in
  the same transaction. Always defer the restore.
- **Two operators.** Without the `OperatorID` edit, `controller configure` re-run on a restored root fails
  with "multiple matching credentials". The edit is required.
- **StallHeldBy attribution.** Claims stalled through `depart` are attributed to `holder_gone`, not
  `restore`; that is why WP13 runs messaging `StallOpenWork` before `RetireAll`.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Every credential kind (base, session, operator) and every key is revoked; nothing is deleted.
- Attribution `{rule, restore}` on every written record, previous change restored.
- MintOperator secret format equals `cli.GenerateSecret`'s; hash via `bearerHash`; secret never logged.
- Only the one `OperatorID` line changes in `credentials.go`, and nothing outside owned files.
- RetireAll uses `depart` (the revoke transition), touches only non-departed sessions.
- Read functions are write-free; types are package-local (import graph).
