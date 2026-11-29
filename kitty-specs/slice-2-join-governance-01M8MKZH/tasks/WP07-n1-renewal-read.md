---
work_package_id: WP07
title: 'N1: membership-owned renewal read'
dependencies: []
requirement_refs:
- FR-024
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: f7cb440a2eff4aece12d3b8591307bfbb8974a8e
created_at: '2026-11-29T22:08:40.053470+00:00'
subtasks:
- T035
- T036
- T037
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/membership/renew.go
- internal/membership/renew_test.go
execution_mode: code_change
owned_files:
- internal/membership/renew.go
- internal/membership/renew_test.go
- internal/storage/api.go
- internal/storage/records.go
- internal/storage/records_test.go
- internal/api/renew.go
- internal/api/renew_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP07 - N1: membership-owned renewal read

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Replace the transaction-wide "preserve last change" flag, which `internal/api` sets through
`Tx.WithPreservedLastChange`, with a renewal read that `internal/membership` owns and that keeps
`last_change` on its own session write only (FR-024, agent-bus#17 item N1). Remove
`Tx.WithPreservedLastChange` from `internal/storage` and leave no other caller.

## Context

**Why.** A read that renews a session lease (for example `session.status`, a long-poll final
read) must not make the session's `last_change` say "this read changed the session": the renewal
is bookkeeping, and `last_change` should keep naming the last real command or rule. Slice 1
implemented that with a flag on the transaction. The flag is set by `internal/api`, which does
not own sessions, and it applies to every record written while it is set, whatever the owner.
The slice-1 judgment review (N1) asked for the rule to live with the owner of the record.

**The current mechanism, precisely (base `main` 8df45d9f, confirm line numbers at WP start).**

- `internal/storage/api.go:78` declares `preserveLastChange bool` on `Tx` (beside `migration`).
- `internal/storage/records.go:71-78` defines `Tx.WithPreservedLastChange(fn func() error) error`.
  It saves the previous flag value, sets the flag to true, defers restoring it, and runs `fn`.
- `internal/storage/records.go` `Bucket.PutRecord` reads the stored record, computes `meta` through
  `tx.stamp` (which sets `SchemaVersion`, `Generation`, `UpdatedAt`, `Revision++` and
  `LastChange = tx.change`), and then, at about line 126, restores the prior `LastChange` when
  `b.tx.preserveLastChange && previous != nil`. A brand-new record (previous nil) always takes
  the transaction's change. `tx.write` stamps the store `meta` record separately and is not affected.
- The flag is therefore transaction-wide for the duration of `fn`: it applies to every
  `PutRecord` of every owner issued on that `Tx` inside `fn`, not to one write.
- The only caller is `internal/api/renew.go:35`, `handler.renewRead`, which wraps
  `h.renew(call, call.Now)`. `h.renew` calls `h.app.SessionGate.Renew(call.Tx, sessionID, at)`,
  which is `membership.Service.Renew` (`internal/membership/sessions.go:115`), which calls
  `Activity(tx, id, nil, at)` (`internal/membership/presence.go:31`). `Activity` calls
  `writeLease` (`presence.go:23`), whose `saveSession` (`sessions.go:28`) is the single
  `PutRecord("sessions", ...)` of a renewal; `replaceLeaseDeadline` writes an index
  (no record meta). `renewRead` is called from `internal/api/pipeline.go` at two places:
  the authorization step when `renewRead` is true (about line 178) and the long-poll final
  read (about line 79). Write renewals (`renewWrite`, `renewSuccessfulWrite`) call `h.renew`
  directly and must keep stamping `last_change` with the write's change.

**Design (plan.md "Engineering Alignment" item 15; research R9).**

- D-N1: `membership` gets a renewal read that keeps `last_change` on its own session write only.
  `storage` offers a per-write way to keep the prior `last_change` (no transaction flag) so
  membership, as owner, decides; `internal/api` stops deciding.
- WP07 has no dependency; its tests need only the base. It must not wait for WP01.
- The `SessionGate` interface lives in `internal/api/api.go`, which WP09 owns, and the shared
  `fakeSessionGate` in `internal/api/helpers_test.go` (WP09) implements the existing `Renew`.
  WP07 must not edit either. So WP07 leaves the interface unchanged and reaches the new method
  through a small optional interface declared in `internal/api/renew.go` (see T036). WP09 may
  fold the method into `SessionGate` later; that is not required for this WP.

**Folded review criteria for this WP (plan.md "WP criteria (folded findings)").** WP07 carries
"N1 as stated" only; no R1-k or N2-k item is assigned to it. D-numbers that touch it: none
(D1-D18 do not change renewal behaviour). The binding statement is FR-024: a test renews and
changes another record in one transaction and sees that record's `last_change` advance.

**Behaviour that must not change.** Revision, generation and `updated_at` still advance on a read
renewal exactly as today (the existing test `TestReadRenewalPreservesSessionLastChange` pins
`revision == i+2` and `generation == before+i+1`); the lease deadline and the `deadlines` index
entry are replaced as today; the idle-since bookkeeping (`recordIdle`, `OnCommitted`) is unchanged.

## Owned files

- `internal/membership/renew.go` (new)
- `internal/membership/renew_test.go` (new)
- `internal/storage/api.go` (delete the dead `preserveLastChange` field only)
- `internal/storage/records.go`
- `internal/storage/records_test.go`
- `internal/api/renew.go`
- `internal/api/renew_test.go`

Sanctioned out-of-map edits: none. `internal/storage/api.go` is owned by this WP (resolved at
planning) only to delete the `preserveLastChange` field (line 78) once its method and only reader
are gone.

Anything else a step needs that is not in the list above (for example `internal/membership/presence.go`
or `sessions.go`, which WP06 owns, or `internal/api/api.go`): STOP and ask the orchestrator. The plan
below is built so that no such edit is needed: `renew.go` carries the new method, and it reuses the
existing unexported helpers of the package.

## Branch Strategy

- Planning base: `feat/slice-2-join-governance`.
- Final merge target: `feat/slice-2-join-governance`.
- Execution worktrees are allocated per computed lane from `lanes.json`.
- Never move the mission branch by hand. Never rebase a lane; on "rebase before review", merge
  the mission branch into the lane (spec-kitty#7927).

Run `spec-kitty agent action implement WP07 --agent codex --mission slice-2-join-governance-01M8MKZH`
to start.

### Subtask T035: Membership-owned renewal read (new `internal/membership/renew.go`)

**Purpose.** Give `membership` a read-renewal entry point that does what `Renew` does, except that
the one session write keeps the stored `last_change`. The decision lives with the record's owner.

**Steps.**

1. Read first, without editing: `internal/membership/presence.go` (`requireLive`, `writeLease`,
   `Activity`, `recordIdle`), `internal/membership/sessions.go` (`saveSession`, `Renew`, `sessionView`),
   `internal/storage/records.go` (`PutRecord`, `stamp` in `tx.go`), and `internal/storage/tx.go`.
   Record the exact current line numbers in your notes; confirm the description under Context.
2. Storage needs a per-write way to keep the prior value. T036 adds it to `internal/storage/records.go`
   as `(*Bucket).PutRecordKeepingLastChange(family string, key []any, rec any) error`. Do T036's
   storage step first, or do T035 and T036 together in one commit sequence, so the package builds.
3. In `internal/membership/renew.go` add, on `*Service`:
   - `func (s *Service) RenewRead(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error)`
     with a doc comment: "RenewRead renews a live session's lease for a read. The session record
     keeps its last_change; revision, generation and updated_at advance as for Renew."
   - It must reproduce `Activity(tx, id, nil, at)` exactly except for the record write. Do not edit
     `presence.go` (WP06 owns it). Duplicate the short body inside `renew.go` using the same
     unexported helpers: `requireLive`, `expiryFor`, `contract.ParseTime`, `replaceLeaseDeadline`,
     `recordIdle`, `sessionView`. `presence == nil`, so the presence-change branch is not needed;
     keep the idle branch (`wasIdle` and the `UpdatedAt` parse that preserves the mint time).
   - For the record write, call a small unexported helper in `renew.go`,
     `saveSessionKeepingLastChange(tx, record)`, that calls
     `s.owned.In(tx).PutRecordKeepingLastChange("sessions", []any{record.ID}, record)`.
   - The lease write is `r.LeaseDeadline = contract.FormatTime(next)`, the keep-last-change save,
     then `s.replaceLeaseDeadline(tx, r.ID, &old, next)`, with
     `next = at.Add(lease).Truncate(time.Millisecond)` as in `Activity`.
4. Keep `Service.Renew` unchanged: write renewals must keep stamping the write's change
   (`renewSuccessfulWrite` calls `Renew`). Do not add a flag or a parameter that a caller can
   set from outside; the two entry points are the two behaviours.
5. Duplication check: if the duplicated body is more than about 30 non-test lines, stop and
   report to the orchestrator before proceeding. Membership has room (1,845 of 3,200) but the
   plan expects N1 to cost little; a larger copy is a signal that `presence.go` should expose a
   shared step, which is WP06's file. Do not restructure `presence.go` yourself.
6. Prefer the lowest line count that stays readable. The new file's non-test size is part of the
   membership gate.

**Files.** `internal/membership/renew.go` (new).

**Validation.**

- `go build ./...` and `go vet ./internal/membership/...` pass.
- `go test ./internal/membership/...` passes with only the base plus WP07's own storage change.
- A reviewer can diff `RenewRead` against `Activity` and see that the only difference is the
  record write.

### Subtask T036: Remove `Tx.WithPreservedLastChange`; switch api to the membership read

**Purpose.** Delete the transaction-wide flag's public entry point and its only caller's use of it;
add the per-write storage method membership needs; leave no other caller.

**Steps.**

1. In `internal/storage/records.go`, refactor `(*Bucket).PutRecord` into an unexported
   `putRecord(family string, key []any, rec any, keepLastChange bool) error` holding the current
   body. Replace the flag test
   `if b.tx.preserveLastChange && previous != nil { meta.LastChange = priorChange }` with
   `if keepLastChange && previous != nil { ... }`. A new record still takes the transaction's change.
2. Define the two exported wrappers:
   - `func (b *Bucket) PutRecord(family string, key []any, rec any) error { return b.putRecord(family, key, rec, false) }`
   - `func (b *Bucket) PutRecordKeepingLastChange(family string, key []any, rec any) error { return b.putRecord(family, key, rec, true) }`
   with a doc comment on the second: "It keeps the stored record's last_change while stamping
   revision, generation and updated_at. Only the record's owner may call it, for bookkeeping
   writes (session lease renewal on a read)." Keep every other behaviour identical, including
   the corruption checks, the stamp check and `tx.write`.
3. Delete `Tx.WithPreservedLastChange` and its comment (about lines 71-78).
4. Run `grep -rn "WithPreservedLastChange\|preserveLastChange" . --include='*.go'`. The only
   remaining hit is the field declaration in `internal/storage/api.go:78`; delete it. The final
   grep must be empty.
5. In `internal/api/renew.go` add a small optional interface above `renewRead`:

   ```go
   // readRenewer is implemented by the membership service. It renews a read
   // without changing the session's last_change.
   type readRenewer interface {
   	RenewRead(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error)
   }
   ```

   (import `internal/core` as needed.) Change `renew` so that it takes the renewal function as a
   parameter, or add a second small function, so the two paths are:
   - `renewRead(call)`: if `h.app.SessionGate` implements `readRenewer`, call its `RenewRead`;
     otherwise fall back to `SessionGate.Renew` (the shared test fakes in `helpers_test.go`
     implement only `Renew`; WP09 owns that file, so do not break them). Store the view in
     `call.Renewed` exactly as `renew` does today.
   - `renewSuccessfulWrite` and `renewWrite` keep calling `SessionGate.Renew`, unchanged.
   Remove the `call.Tx.WithPreservedLastChange(...)` wrapper. Net api non-test change should be
   about -5 lines, which is what plan.md "Size budget" assumes.
6. Do not edit `internal/api/api.go` (the `SessionGate` interface) or `internal/api/wire.go`.
   `wire.go:77` asserts `SessionGate = (*membership.Service)(nil)`; add an assertion for the new
   optional interface in `internal/api/renew.go` itself:
   `var _ readRenewer = (*membership.Service)(nil)`, so a rename in membership fails to compile.
   (Importing `internal/membership` from `internal/api` already happens in `wire.go`; confirm no cycle.)
7. If the type assertion proves awkward (for example a wrapper type hides the method), STOP and
   ask the orchestrator whether WP09 should fold `RenewRead` into `SessionGate` instead.

**Files.** `internal/storage/records.go`, `internal/api/renew.go`. `internal/storage/api.go` (the field
deletion).

**Validation.**

- `go build ./...`, `go vet ./...`, `gofmt -l .` clean.
- The grep in step 4 is empty.
- `go test ./internal/storage/... ./internal/api/...` passes.
- `go test -count=1 -v -run TestSizeGate ./internal/buildgate` shows storage not above its
  starting 2,022 by more than about 10 and api lower than 1,257.

### Subtask T037: Tests

**Purpose.** Prove FR-024: a renewal read and a change to another record in one transaction leave
the renewed session's `last_change` unchanged and the other record's `last_change` advanced.

**Steps.**

1. `internal/membership/renew_test.go` (new). Reuse the existing helpers if they still exist at WP
   start (`sessionStore`, `seedSession`, `mustUpdate`, `readSession` in `sessions_test.go`; confirm
   at WP start; WP06 owns those files and may change them, so if a helper moved or its signature
   changed, add a local helper in `renew_test.go` instead of editing theirs).
   - `TestRenewReadKeepsLastChange`: seed a live session with a known `last_change` (use
     `storage.Change{By: "command", Name: "session.join", Actor: &id}` at seed time). In one
     `store.Update` set a different `tx.Change(storage.Change{By: "command", Name: "session.status", ...})`,
     call `RenewRead`, and also write a second, unrelated record in the same transaction through
     `PutRecord` in a bucket the test owns (for example a second session seeded with the same
     helper, written through `saveSession` after changing its state field, or a governance/test
     family record; pick whatever the store in the test is created with). After commit assert:
     the renewed session's `LastChange` equals the seeded change; its `Revision`, `Generation`
     and `UpdatedAt` advanced; its `LeaseDeadline` is `at + lease`; the other record's
     `LastChange` equals the transaction's change (it advanced).
   - `TestRenewKeepsWriteChange`: the same setup but call `Service.Renew` (the write path) and
     assert the session's `LastChange` now equals the transaction's change. This pins that WP07
     did not change write renewals.
   - `TestRenewReadOnNewRecordFlag`: not needed; the "previous nil" case is storage's.
   - Assert the `deadlines` index entry moved (use `s.Due` as `TestDueAndApply` does) and a
     refused renewal (`gone` or unknown session) returns `contract.CodeNotMember` and writes
     nothing.
2. `internal/storage/records_test.go`: add `TestPutRecordKeepingLastChange` using the existing
   `tempStore`, `projectFamily`, `mustOK`, `readRecordMeta` helpers (confirm names at WP start).
   Cases: (a) a new record written with `PutRecordKeepingLastChange` takes the transaction's
   change; (b) an existing record rewritten with it keeps its prior `LastChange` but gets
   `Revision+1`, the new `UpdatedAt` and the new `Generation`; (c) in one transaction, a record
   written with `PutRecordKeepingLastChange` and another with `PutRecord`: the first keeps, the
   second advances (the flag is per write, not per transaction); (d) a corrupt previous value is
   still refused for the new method (copy the existing `TestRecordRequiresStampAndRejectsCorruptPreviousValue`
   cases). Remove any test of `WithPreservedLastChange` if one exists (none found at 8df45d9f;
   grep to confirm).
3. `internal/api/renew_test.go`: keep `TestReadRenewalPreservesSessionLastChange` as the
   end-to-end pin (it passes through the real `membership.Service`, so it now exercises the
   `readRenewer` path). Add one case to `TestWriteRenewalRules` or a new small test with
   `fakeSessionGate` (which implements only `Renew`) showing that a gate without `RenewRead`
   still gets `Renew` called for a read renewal, so the fallback is pinned. Update any test that
   named the removed method. Do not touch `helpers_test.go`.
4. Run the three packages' tests with `-count=1` and with `-race` if the repo's CI uses it.

**Files.** `internal/membership/renew_test.go`, `internal/storage/records_test.go`,
`internal/api/renew_test.go`.

**Validation.**

- Each new test fails if its behaviour is broken: temporarily make `RenewRead` call `Renew`
  (the renewed session's `last_change` advances) and see `TestRenewReadKeepsLastChange` fail;
  restore it. Do not commit the broken version.
- `go test -count=1 ./internal/membership/... ./internal/storage/... ./internal/api/...` passes.

## Acceptance commands

Run from the repository root of the lane worktree.

```
go vet ./...
go test ./...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
grep -rn "WithPreservedLastChange" . --include='*.go'      # must print nothing
go run ./cmd/hygiene                                          # before push
```

`gofmt -l .` must print nothing. The `validate` command runs offline.

## Size budget

From plan.md "Size budget" (non-test `.go` lines, measured on `main` 8df45d9f with `TestSizeGate`):

| Component | Now | WP07 effect | Gate |
|---|---|---|---|
| membership | 1,845 | about +25 (`renew.go`); shared with WP06's ~650 | 3,200 |
| storage | 2,022 | about +5 net (new wrapper, minus the removed method and the field) | 2,600 |
| api | 1,257 | about -5 | 1,500 |

All three fit with room. Stop and report to the orchestrator before passing any gate. cli is a
shared budget: WP07 does not touch cli, and any cli growth needs the lead's answer first.

## Definition of Done

- [ ] `internal/membership/renew.go` exists with `Service.RenewRead`; `Renew` is unchanged.
- [ ] `Tx.WithPreservedLastChange` is gone; `PutRecordKeepingLastChange` exists and is per write.
- [ ] `grep -rn "WithPreservedLastChange\|preserveLastChange" . --include='*.go'` prints nothing.
- [ ] `internal/api/renew.go` uses the membership read for reads and `Renew` for writes; the
      `SessionGate` interface and `helpers_test.go` are untouched.
- [ ] The FR-024 test exists and fails against a `RenewRead` that advances `last_change`.
- [ ] Every command under "Acceptance commands" passes; sizes are inside every gate.
- [ ] Per-subtask completion recorded with
      `spec-kitty agent tasks mark-status T035 --status done`, and likewise `T036`, `T037`
      (event-sourced, not a checkbox).
- [ ] Commits use `spec-kitty agent safe-commit` (or the runbook's commit command) with each
      path as a separate argument. No files outside the owned list are staged.
- [ ] Public-repo hygiene: placeholders such as `bus.example.test`; no secrets, tokens, tailnet
      names or IPs; `go run ./cmd/hygiene` clean. No new Go module. No edits to
      `docs/design/contract-standard.md`, `target-design.md` or `state-machines.md`.

## Risks

- **Behaviour drift between `Activity` and `RenewRead`.** The copy can fall out of step with
  `Activity` (WP06 may change `presence.go`). Mitigation: the test compares the stored lease,
  the `deadlines` entry and the idle-since behaviour against `Renew` on identical seeds; a
  reviewer diffs the two bodies; if `Activity` changes in the mission branch, merge it into the
  lane and re-check.
- **Shared test helpers move.** `sessionStore`, `seedSession` and `mustUpdate` belong to WP06's
  files. Mitigation: local helpers in `renew_test.go` if they changed.
- **Interface route.** The optional interface hides a missing method at runtime if
  `membership.Service` is ever wrapped. Mitigation: the compile-time assertion in `renew.go`
  and the end-to-end test through the real service.
- **Migration paths.** `PutRecord` is used by the migration seam (`tx.migration`). The refactor
  must not change migration behaviour; the existing storage and migration tests must pass unchanged.

## Reviewer Guidance

The Claude Sonnet per-WP reviewer must check:

1. FR-024: there is a test that renews (read) and changes another record in one transaction and
   shows that record's `last_change` advanced while the session's was kept. Verify it would fail
   against the old behaviour class (a renewal that advances `last_change`).
2. `Tx.WithPreservedLastChange` is removed and the grep is empty; no transaction-wide flag
   remains in use; the per-write method is only called by `membership` for the session record.
3. Write renewals still stamp the write's change (`TestRenewKeepsWriteChange`,
   `TestWriteRenewalRules`).
4. `Service.RenewRead` differs from `Activity` only in the record write; revision, generation,
   updated_at, the lease, the deadline index and idle bookkeeping behave as before.
5. Owned files only; `internal/api/api.go`, `helpers_test.go`, `presence.go`, `sessions.go` are
   untouched; `internal/storage/api.go` changes only by the field deletion.
6. Sizes: storage, api and membership are inside their gates; api went down.
7. The WP's tests need only the base: run its tests in a worktree with no other WP merged.
8. No `@name` mentions, no secrets, hygiene clean.
