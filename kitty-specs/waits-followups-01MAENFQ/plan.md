# Implementation Plan: Declared waits follow-ups (#301)

**Branch**: `kitty/mission-waits-followups-01MAENFQ` (target `feat/waits-followups`, PR into `main`) | **Date**: 2026-12-22 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/waits-followups-01MAENFQ/spec.md`

Planning questions were answered by the lead's rulings of 2026-12-22 (recorded in the spec); no Decision Moments were opened. Context-only reference: this mission works issue #301.

## Summary

Two small behaviour fixes in `internal/manager/waits.go`: a session renewal that does not extend the deadline returns the current wait uncharged (FR-001), and a replayed `wait.declare` rechecks authority only (FR-002). One refactor there (FR-003), one dead method removed from membership (FR-004), doc and help lines (FR-005 to FR-007), a broader scoping test (FR-011), cheap vector coverage (FR-008 to FR-010), and a dated D108 clause (FR-012) whose exact text the lead sees first. A final package, gated on mission B's merge, handles `Requests.Holder` (FR-013), the holder-is-live-lead step (FR-014) and the recheck of known limits 1, 2, 3 and 8 (FR-015). No schema, reason, message or stored-shape change.

## Technical Context

**Language/Version**: Go (module toolchain as pinned in `go.mod`; no change)
**Primary Dependencies**: none added or removed (no supply-chain change; DIRECTIVE_051 not triggered)
**Storage**: bbolt store, format unchanged; the `manager/waits` record shape is unchanged
**Testing**: `go vet ./...`; `go test ./...`; `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire`; the vector gate on a `-tags contractclock` binary: `go run ./internal/buildgate/vectorgate --logical-time --bin <bin> --secondary-bin <format2 bin> --select all-ci --require-zero-gaps docs/design/slice-1-contracts`, the slice-4a gate the same way, and the slice-4 gate with `--require-zero-exclusions --trace-steps` (exact CI lines: `.github/workflows/ci.yml` :144, :308, :404); *added 2026-12-22 (post-plan review finding 4):* the slice-5 vector gate (`--logical-time ... --select all-ci --require-zero-gaps docs/design/slice-5-contracts`, ci.yml ~:521) and the slice-6 vector gate (no `--logical-time`; `--select all-ci --require-zero-gaps --require-opt-in docs/design/slice-6-contracts`, ci.yml ~:608), each exactly as CI runs it; `go run ./cmd/contract-test validate` for each contract package; `go test -count=1 -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`
**Target Platform**: Linux, macOS and Windows (CI matrix); no platform-specific code is touched
**Project Type**: single Go module (`cmd/`, `internal/`, `docs/design/*-contracts/`)
**Performance Goals**: none; the changes add at most one comparison per renewal
**Constraints**: no new D row (C-001); lead sees the D108 clause first (C-002); `deadline_too_far` frozen (C-003); B-dependent work last (C-004); operator renew unchanged (C-005); "if cheap" rule for coverage (C-006); models per C-007
**Scale/Scope**: about 20 lines of Go in `internal/manager`, about 5 removed in `internal/membership`, about 10 doc lines, about 10 to 15 vector steps, one test widened

## Charter Check

Charter: `.kittify/charter/charter.md`.

- **Review rule**: implementer (Fable 5.2) and WP reviewer (Codex gpt-6.2-astra, high) are different models and vendors. Plan and post-merge reviews are Codex at xhigh. Mechanical checks (ID coverage, size gate) go to scripts. PASS.
- **Lean rule**: only the lead-ruled items are in scope; closed items are listed with reasons in the spec; review findings are ranked blocker or note, two rounds per checkpoint. PASS.
- **Design rules / architecture principles**: no new seam; FR-002 narrows an existing replay path; FR-013 narrows an existing interface. PASS.
- **Public-repo hygiene**: no secrets or host paths in docs or vectors. PASS.
- Post-design re-check: PASS, no violations; Complexity Tracking not needed.

## Project Structure

### Documentation (this mission)

```
kitty-specs/waits-followups-01MAENFQ/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── checklists/requirements.md
└── tasks.md             # /spec-kitty.tasks, not created here
```

No `contracts/` directory: the mission defines no interface (`meta.json` `"contracts": "none"`).

### Source Code (repository root)

```
internal/manager/waits.go                         # FR-001, FR-002, FR-003
internal/manager/*_test.go                        # unit tests and mutant checks for the above
internal/membership/wiring.go, wiring_test.go     # FR-004
internal/cli/help.go                              # FR-005
internal/cli/agent_instructions_test.go           # FR-011
internal/install/skills/agent-bus/{shared,claude,codex}.md   # read by FR-011 (edited only if the test finds a bare form)
docs/collaboration.md                             # FR-005, FR-006, FR-007, FR-015
docs/design/slice-1-contracts/vectors/wait-end.json   # FR-001, FR-002, FR-008, FR-010
docs/design/slice-1-contracts/vectors/roster.json     # FR-009 (cross-project assertion in roster-waits)
docs/design/slice-4-contracts/vectors/commitments-seat.json  # FR-009 (seated lead, setup `seated`), if cheap
docs/design/slice-1-contracts/vectors/work-wait.json  # FR-014 (after B)
docs/design/slice-1-contracts/surfaces.md         # one sentence each for FR-001 and FR-002
docs/design/slice-1-contracts/contract-tests.md   # risk text of changed vectors
docs/design/slice-4-contracts/contract-tests.md   # if FR-009's seated step lands
docs/design/slice-1-contracts/freeze.md           # FR-012, the D108 clause
internal/manager/api.go, internal/messaging/api.go, test fakes   # FR-013 (after B)
internal/buildgate/gates_test.go                  # caps, by measured delta only
```

**Structure Decision**: existing layout; no new packages or files except tests where a package has no suitable test file.

## Design decisions

### D-1 Non-extending renewal (FR-001)

In `renewWait`, for a session caller only, after the deadline parses and is in the future and before the budget and cap rules: if the requested deadline, formatted at the stored precision (`contract.FormatTime` after millisecond truncation, as `waitDeadline` does), is at or before `w.Deadline`, return 200 with `{"wait": w}` unchanged, without `saveWait`. To keep the existing order and refusals, split the "format and in the future" part of `waitDeadline` so it can run first, or compare inside `renewWait` after a cap-free `waitDeadline(..., false)` call; the implementer picks the smaller diff. Past deadlines keep `deadline_too_far` with no command (D108 point 9). Operator path unchanged.

*Amended 2026-12-22 (post-plan review finding 2, lead ruling 2).* The no-op check applies only to a fresh, authorized renewal of an open wait: it runs after `openWaitForChange`, so cleared, expired, met and failed waits keep their refusals (the cleared-wait step `wait-end.json` ~:678 guards this order). A renewal can no longer shorten a wait; `wait.clear` ends one early. Two existing steps change: of `wait-end.json` ~:519 (`example-key-wait-end-10`) and ~:887 (`example-key-wait-end-15`), which both resend the current deadline with the budget spent and expect `renewal_limit`, one becomes the 200 no-op case and the other gets a later deadline so it still checks the shared budget. Use the existing operator-set deadline to show that a session with budget left can restate it above the cap.

### D-2 Replay rechecks authority only (FR-002)

`replayDeclare` stops calling `authorizeDeclare`. It calls a new authority-only check: `waitCaller` (membership and project, D97 standing unchanged), then for a request subject `requestInProject` only (no `Holder`, no lease, no delivery check), and for a commitment subject `findCommitment` in the caller's project plus, for a session, `waitOwnerOrLead` (no `active` check). The awaited event is not looked at. Refusals keep today's codes and scoped commands (`waitReadStep`). The code comment at ~:256 is updated to match.

*Amended 2026-12-22 (post-plan review finding 1, lead ruling option A; supersedes the request-subject part above).* A replay KEEPS the lease recheck on a request subject: the lease is authority (frozen step `waits.json` ~:3571, slice-1 `surfaces.md` ~:1715), so `Holder` and its lease and delivery checks still run on replay, with today's refusal. The fix covers only a commitment subject's state (an owner or lead retrying after keep or withdraw; the `active` check is skipped on replay) and an awaited event that has ended. Steps: (a) after the request lease moves to another holder, the old holder's replay expects `state_conflict`, and the new holder's waits, hold and lease are shown untouched; (b) the commitment owner replays after keep, and after withdraw, and gets the saved receipt. The writer lock serializes a replay with an end (`internal/storage/tx.go:18`), so either order gives the historical receipt to an authorized caller.

### D-3 Command by reason (FR-003)

Replace `refusal.Data.(map[string]string)` with a read of `reason == "deadline_too_far"` from the refusal data (the data stays a `map[string]string`; take `latest_deadline` from it). Behaviour unchanged.

### D-4 Scoping test (FR-011)

Loop over `shared.md`, `claude.md`, `codex.md` and `docs/collaboration.md`; match verbs case-insensitively and tolerate spacing; accept `--conversation <C>` in skill files and `--conversation C` in the collaboration doc; exempt an explicit list of documented operator forms (for example `wait list --kind operator`, operator `--project P` forms). The total-checked floor stays (at least 10 in `shared.md`). Write the test first: on main it must fail on `docs/collaboration.md`'s bare `event report --ref R`, which FR-006 then fixes.

### D-5 D108 clause (FR-012) — lead sees it first

The orchestrator sends the exact text below to the lead (agent-bus reply on the mission thread) before the WP that contains it is committed, and waits for the go. If the implementation changes the vector or doc file list, the revised text is resent. Proposed text, appended at the end of the D108 row's last cell, after "...its content is unchanged.":

> 2026-12-22, follow-ups of agent-bus#301 (amendment, no new row). (10) A session `wait.renew` whose deadline is valid and in the future but at or before the wait's current deadline, compared at millisecond precision, returns 200 with the wait unchanged: no renewal is charged and the stored wait is not changed. This holds whether or not the budget is spent, and also when that deadline is past the session cap because the operator set the current one. A deadline that is not in the future keeps `deadline_too_far` with a null command (point 9); a later deadline follows points (1), (5) and (7) unchanged; operator renewals are unchanged. Before, every valid session renewal was charged, so a renewal that did not extend spent the only one. (11) Note on point (3): a replay of a saved `wait.declare` rechecks the caller's authority alone (membership, the subject in the caller's project, and for a session on a commitment subject its owner or the current lead). It does not recheck the subject's state or lease or the awaited event, so an authorized retry after the subject ends returns the saved receipt; before, it was `state_conflict`. No schema, reason code or message changes. Also `surfaces.md`, `vectors/wait-end.json`.

D108 stays the last row; nothing is renumbered.

*Superseded 2026-12-22.* The proposal above was replaced after the post-plan review (findings 1 and 2) by the lead's final texts below, approved verbatim (lead ruling 2 for clause (10), option A for clause (11)). The appended text is the dated lead-in, then the two clauses, then the file list:

Lead-in: `2026-12-22, follow-ups of agent-bus#301 (amendment, no new row).`

Clause (10), final:

> (10) A fresh, authorized session `wait.renew` of an open wait whose deadline is valid and in the future but at or before the wait's current deadline, compared at millisecond precision, returns 200 with the wait unchanged: no renewal is charged and nothing is stored. This qualifies point (5): before, such a renewal shortened the wait and spent the allowance, or with the budget spent was refused `renewal_limit`; a session now ends a wait early only with `wait.clear`. It holds whether or not the budget is spent, and also when the current deadline is past the session cap because the operator set it. A cleared, expired, met or failed wait keeps its refusal; a deadline not in the future keeps `deadline_too_far` with a null command (point 9); a later deadline follows point (5) unchanged; operator renewals are unchanged.

Clause (11), final:

> (11) Note on point (3): a replay of a saved `wait.declare` rechecks the caller's authority: membership, the subject in the caller's project, for a commitment subject its owner or the current lead, and for a request subject the caller's lease on it. It does not recheck the commitment's state or the awaited event, so an authorized retry after keep, withdraw or the awaited event's end returns the saved receipt; before, it was `state_conflict`. No schema, reason code or message changes.

File list: `Also surfaces.md, vectors/wait-end.json` plus any other vector file the WP changes (for example `vectors/waits.json`), in the row's existing style. The clause wording is not changed; if the file list differs from this, the orchestrator tells the lead before the commit.

### D-6 Coverage "if cheap" (FR-008 to FR-010, FR-014)

Each item is attempted with an existing setup (`team` in `wait-end.json`, `seated` in slice-4 `roster-commitments` or `commitment-create-seat`). An item is dropped, with a one-line reason in the WP's activity log, if it needs a new setup, a harness change, a change to pinned slice-4 vector contents that the gate refuses, or more than about 40 lines (C-006). Order inside FR-010: operator declare on a request first.

### D-7 Validation per behaviour fix

For FR-001 and FR-002: write the vector steps first, run them against a `contractclock` build of main `063f615a`, save the failing output, then implement. Mutants (each must be killed, run by hand and recorded):
- FR-001: `<=` to `<`; drop the session-only guard (operator shortening then returns the old wait); move the check after the budget check (spent plus non-extending then gets `renewal_limit`); move it before the "in the future" check (a past deadline then returns the wait).
- FR-002: keep the `Holder` lease check on replay; keep the commitment `active` check on replay; drop `waitOwnerOrLead` on replay; drop `waitCaller` on replay.
  - *Amended 2026-12-22 (option A):* the first FR-002 mutant is now "drop the `Holder` lease check on replay", killed by the moved-lease step; add "keep the awaited-ended check on replay", killed by an owner replay after the awaited event ends.
- FR-003: invert the reason comparison; compare `renewal_limit` instead.

*Added 2026-12-22 (post-plan review finding 4).* A fail-first run uses the whole affected vector file against a `contractclock` binary built from main `063f615a` (a scratch worktree, never `git stash`), so its fixtures and bindings exist; record the failing step names and output.

Steps needed to kill them, where not already present: renew to the same deadline; renew to an earlier future deadline; spent budget plus non-extending; operator renew to an earlier deadline (deadline changes); replay after the commitment is kept; replay after the held request closes; replay by a caller who lost owner or lead.

### D-8 Size caps

After each WP, run the size gate; raise a cap only by the measured delta with a dated comment in the existing style; report the per-package counts touched and the repo total (the `total` log line).

## Implementation Concern Map

### IC-01 — Renewal and replay behaviour

- **Purpose**: make a non-extending renewal free and a replay authority-only, and pick the renew refusal command by reason.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-012, NFR-002, NFR-003, NFR-005
- **Affected surfaces**: `internal/manager/waits.go` and tests; `vectors/wait-end.json`; slice-1 `surfaces.md`, `contract-tests.md`, `freeze.md` (D108)
- **Sequencing/depends-on**: none; the D108 clause waits for the lead's go before its commit
- **Risks**: replay must still refuse a caller who lost authority; the renewal check order decides which refusal wins

### IC-02 — Docs, help and the dead method

- **Purpose**: fix the two doc errors, add the known-limit lines, remove `membership.Service.Current`, and widen the scoping test.
- **Relevant requirements**: FR-004, FR-005, FR-006, FR-007, FR-011
- **Affected surfaces**: `internal/membership/wiring.go`, `wiring_test.go`; `internal/cli/help.go`; `internal/cli/agent_instructions_test.go`; `docs/collaboration.md`
- **Sequencing/depends-on**: none
- **Risks**: the widened test must exempt documented operator forms without exempting session examples

### IC-03 — Cheap vector coverage

- **Purpose**: pin the branches named in items 17, 19 and 20. *(2026-12-22: the operator declare on a request already exists, `waits.json` ~:829, and is credited to FR-010.)*
- **Relevant requirements**: FR-008, FR-009, FR-010
- **Affected surfaces**: `vectors/wait-end.json`, `vectors/roster.json`, slice-4 `vectors/commitments-seat.json`, both `contract-tests.md`
- **Sequencing/depends-on**: none *(amended 2026-12-22, post-plan review finding 3: was IC-01; WP03 exercises behaviour already on main, so it runs alongside; edits to `wait-end.json` are ordered by merge, see Proposed work packages)*
- **Risks**: slice-4 vector contents are pinned by the gate; drop per D-6 if that costs more than a step

### IC-04 — After mission B

- **Purpose**: drop the unused seat return of `Requests.Holder`, add the holder-is-live-lead step, and recheck then document known limits 1, 2, 3 and 8.
- **Relevant requirements**: FR-013, FR-014, FR-015
- **Affected surfaces**: `internal/manager/api.go`, `internal/messaging/api.go`, callers in `internal/manager` (`owned.go`, `waits.go`), test fakes; `vectors/work-wait.json`; `docs/collaboration.md`
- **Sequencing/depends-on**: IC-01, IC-02, IC-03, and `feat/seat-lifecycle-resume` merged into `main` (the mission branch takes `main` first)
- **Risks**: B may change `inactive.go` and lease release; the recheck may find a limit moot, which is recorded rather than documented

## Proposed work packages (input for /spec-kitty.tasks)

| WP | Concern | Requirements | Depends on |
|----|---------|--------------|------------|
| WP01 | IC-01 renewal and replay fixes, D108 clause | FR-001, FR-002, FR-003, FR-012 | none |
| WP02 | IC-02 docs, help, `Current`, scoping test | FR-004, FR-005, FR-006, FR-007, FR-011 | none |
| WP03 | IC-03 cheap vector coverage | FR-008, FR-009, FR-010 | none (amended 2026-12-22; was WP01) |
| WP04 | IC-04 after mission B | FR-013, FR-014, FR-015 | WP01, WP02, WP03, and B merged into `main` |

WP01 and WP02 can run in parallel. WP04 must be marked as blocked on B's merge.

*Amended 2026-12-22 (post-plan review finding 3, lead ruling 3).* WP01, WP02 and WP03 can all start now. WP01 and WP03 both edit `vectors/wait-end.json`: whichever lands second rebases onto the first and keeps both sets of steps; neither renumbers the other's retry keys. WP04's dependency on mission B (`feat/seat-lifecycle-resume`) is outside this mission and is stated in its WP text.

## Review checkpoints

- Post-plan review: Codex at xhigh on `spec.md`, `plan.md`, `research.md`, `data-model.md`, read-only, before `/spec-kitty.tasks`.
- Per WP: Codex gpt-6.2-astra at high; two rounds cap.
- Post-merge review: Codex at xhigh on the full mission diff before the PR to `main`.
