---
work_package_id: WP10
title: 'messaging: stalled-pending groups and StallOpenWork'
dependencies:
- WP04
requirement_refs:
- FR-010
- FR-017
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 3218197e190d8debb319bb194c3f12823cb4f342
created_at: '2026-11-29T23:10:26.061020+00:00'
subtasks:
- T041
- T042
- T043
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent:
- internal/messaging/pending.go
- internal/messaging/pending_test.go
- internal/messaging/reset.go
- internal/messaging/reset_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/messaging/pending.go
- internal/messaging/pending_test.go
- internal/messaging/reset.go
- internal/messaging/reset_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP10: messaging: stalled-pending groups and StallOpenWork

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Add two messaging owner functions: `PendingBefore`, which lists deliveries that have sat `pending` too long
for a live recipient (kentonium3/agent-bus#12 item 7, option b), and `StallOpenWork`, which a restore uses to
stall every open obligation's delivery so no work is ever offered again (principle 9.5).

## Context

**Item 7 (FR-017, research R10, R1-22).** The status read lists, per session, the deliveries whose
consumption is `pending` for more than 300 s since the delivery last became `pending`, addressed to an
`idle` or `working` session, whatever the handover facet. It is surfaced only (no re-hint). The age is the
delivery's `updated_at` while it is `pending`: every transition into `pending` (send D1, `work defer` D5,
`message reconcile` D9) rewrites the delivery, so `updated_at` is when it last became pending. R1-22 note
(kept): slice 1 writes no handover facet, so `updated_at` is exact today; slice 4, which writes handover
state on a pending delivery, must add a durable pending-since member. Say so in a code comment.

**Restore (FR-010, plan "Restore: an identity epoch reset", CR-S5-4).** Inside the restore's candidate
transaction, every open obligation's delivery is stalled through legal transitions of the delivery machine
(docs/design/state-machines.md, Consumption):

- `pending` -> `leased` (holder = the delivery's recipient, `claim_epoch + 1`) -> `stalled`. This is D3 then
  D6 performed by rule: the claim is taken for the addressed assignee and immediately lost because every
  session is retired by the same restore.
- `leased` -> `stalled` (D6).
- `stalled` stays `stalled` (untouched).
- Every written delivery carries `last_change {by: "rule", name: "restore", actor: null}`.
- The delivery id, message, recipient and `effect_key` never change; the obligation record is not written
  (it stays `open`, one per request and assignee).
- Each newly stalled delivery raises the `delivery_stalled` alert through the existing `StallHook`
  (`manager.Service.Stalled`), which keeps it for the next lead session when there is no live lead
  (slice-1 rule). Nothing is offered again: from `stalled` only D7 to D10 apply, each needing an explicit
  caller decision.

### What the real code looks like (read it first)

- `internal/messaging/api.go`: `deliveryRecord{RecordMeta, Message messagePointer{ID, Sequence}, Recipient,
  Consumption, Handover, EffectKey, Claim *claimRecord{Holder, ClaimEpoch}, ClaimEpoch, HandoverLease,
  HandoverEpoch, Evidence, ExternalEffect}`; `obligationRecord{RecordMeta, Request, Assignee, Requester,
  State ("open"|...), Delivery, CancelRequested, Reply}`. `Deps{Members, Policy, Eligibility, StallHook,
  Notifier}`; `Members.Session(tx, id) (core.SessionView, bool, error)`; `core.SessionView` has `ID, Project,
  Role, State`.
- `deliveries.go`: `s.loadDelivery(tx, id)`, `s.saveDelivery(tx, &d)`. `obligations.go`:
  `s.scanObligations(tx, prefix, visit)`. `stall.go`: `s.deliveryRef(tx, d)`, `s.deleteNotBegun(tx, id)`,
  `StallHeldBy` (the D6 pattern to copy: set the change, `d.Consumption = "stalled"`, save, then
  `s.deps.StallHook.Stalled(tx, ref, core.RuleDeliveryStalled, at)`), `DeliveryState` (episode for a stalled
  delivery = `ClaimEpoch`, for a pending one `ClaimEpoch + 1`).
- `work.go` begin (D3): `d.Consumption = "leased"; d.ClaimEpoch++; d.Claim = &claimRecord{Holder: id,
  ClaimEpoch: d.ClaimEpoch}`, save, then `deleteNotBegun`. Reuse exactly these field updates.
- `core` is not changed: declare `const ruleRestore = "restore"` in reset.go.
- Import rules: messaging imports only core, storage, contract, platform, api/op. It cannot import status,
  so `PendingBefore` returns a messaging-local `PendingGroup`; WP13 adapts it to `status.PendingGroup`.

### Interfaces this WP provides (exact)

```go
// internal/messaging/pending.go
const PendingStallAfter = 300 * time.Second // the item-7 threshold; callers pass now - PendingStallAfter
type PendingGroup struct {
    Session, Project, Role string
    Count                  int
    Oldest                 time.Time // the oldest updated_at among the group's pending deliveries
}
func (s *Service) PendingBefore(tx *storage.Tx, before time.Time) ([]PendingGroup, error)

// internal/messaging/reset.go
func (s *Service) StallOpenWork(tx *storage.Tx, now time.Time) (int, error) // number of deliveries newly stalled
```

Consumers: WP12/WP13 (status read via `Deps.Pending`), WP13 (`api.Reset`). Recommended `api.Reset` order
(for WP13): identity `ResetAll`, then `StallOpenWork`, then membership `RetireAll`, then `MintOperator`; with
it every delivery is stalled under `restore` before sessions retire, so `RetireAll`'s `StallHeldBy` finds no
leased claim.

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- No sanctioned out-of-map edits in this WP. `PendingBefore` exposes no message body, subject or sender.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.
Implementation command (run by the orchestrator, not the implementer):
`spec-kitty agent action implement WP10 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T041: `PendingBefore`

**Purpose**: the stalled-pending read for the status page (item 7).

**Steps**:
1. Create `internal/messaging/pending.go` with `PendingStallAfter`, `PendingGroup` and `PendingBefore`.
2. Scan `messaging/deliveries` (collect records; read-only). Select `d.Consumption == "pending"` and
   `updated_at` strictly before `before` (`contract.ParseTime(d.UpdatedAt)`; `t.Before(before)`), so a
   delivery exactly 300 s old is not listed and one 300.001 s old is. The handover facet is ignored.
3. For each selected recipient, look up `s.deps.Members.Session(tx, d.Recipient)` once (cache per
   recipient). Keep only `State == "idle" || State == "working"`. A missing session is skipped.
4. Group by recipient: `Count`, `Oldest` = minimum `updated_at`, `Project` and `Role` from the session view.
5. Return groups sorted by `Oldest` ascending, then `Session`. Empty result is an empty (non-nil) slice.
6. Read-only: works inside `store.View`. Cost: one pass over deliveries; fine at the OI-56 population (5,000
   messages).

**Files**: `internal/messaging/pending.go` (new, ~45 lines).

**Validation**: T043 threshold and state tests.

### Subtask T042: `StallOpenWork`

**Purpose**: the restore's work reset: every open obligation's delivery ends `stalled` by rule `restore`.

**Steps**:
1. Create `internal/messaging/reset.go` with `const ruleRestore = "restore"`.
2. Collect every obligation with `State == "open"` (`s.scanObligations(tx, nil, ...)`), then load each
   `o.Delivery` (missing delivery: return an error, the store is inconsistent).
3. Save the previous change; `defer tx.Change(previous)`; set `tx.Change(storage.Change{By: "rule", Name:
   ruleRestore})` before each delivery write (the StallHook writes alerts under its own rule and restores
   the change it found, so set it again per delivery as `StallHeldBy` does).
4. By consumption:
   - `pending`: `d.Consumption = "leased"; d.ClaimEpoch++; d.Claim = &claimRecord{Holder: d.Recipient,
     ClaimEpoch: d.ClaimEpoch}`; `saveDelivery`; `deleteNotBegun(tx, d.ID)`; then `d.Consumption =
     "stalled"`; `saveDelivery` (two legal transitions, D3 then D6, in one transaction).
   - `leased`: `d.Consumption = "stalled"`; `saveDelivery` (D6). The claim and epoch are kept.
   - `stalled`: unchanged, not counted, no new alert.
   - `acknowledged` or `withdrawn` with an open obligation: impossible by O2/O6; return an error naming the
     delivery id (never silently "fix" it).
5. After each newly stalled delivery: `ref, err := s.deliveryRef(tx, d)`; `s.deps.StallHook.Stalled(tx,
   ref, core.RuleDeliveryStalled, now)`. The episode is `ClaimEpoch` (DeliveryState), so the alert id is
   `delivery_stalled/<delivery>/<claim_epoch>`.
6. Never change `ID`, `Message`, `Recipient`, `EffectKey`, `Handover`, `Evidence`, `ExternalEffect`; never
   write an obligation; never create a delivery.
7. Return the number of deliveries newly stalled. Idempotent: a second call returns 0 and writes nothing.

**Files**: `internal/messaging/reset.go` (new, ~45 lines).

**Validation**: T043 restore tests.

### Subtask T043: tests

**Purpose**: prove both functions with fakes in the package's own tests.

**Steps**:
1. `internal/messaging/pending_test.go`, using the package's `helpers_test.go` store and fakes (a fake
   `Members` returning chosen session states): seed pending deliveries with `updated_at` at `before - 1 s`,
   `before`, `before + 1 s` (set `tx.SetNow` when writing; the record's `updated_at` comes from the
   transaction time). Assert only the `before - 1 s` one is listed (threshold ±1 s, FR-017).
2. Same file: recipients in `idle` and `working` are listed; `gone`, `left`, `retired` and a missing session
   are not. A delivery with handover `handing` (seed it directly) is still listed when pending. A delivery
   that went `pending -> leased -> pending` (D5) ages from the defer, not the send. Grouping: two old pending
   deliveries for one session give `Count 2` and the older `Oldest`; no body, subject or sender appears in
   the returned struct (it has no such fields).
3. `internal/messaging/reset_test.go`: seed, through the package's existing `work.assign` path or direct
   records consistent with the store schemas, an open obligation with a `pending` delivery (with a
   `not_begun` deadline), one with a `leased` delivery, one already `stalled`, and a closed obligation whose
   delivery is `acknowledged`. Run `StallOpenWork` with a recording fake `StallHook`.
4. Assert: return value 2; the pending one is `stalled` with `claim {holder: recipient, claim_epoch: old+1}`
   and `claim_epoch old+1`; the leased one `stalled` with its claim kept; the stalled and acknowledged ones
   unchanged (same revision); ids, message pointer, recipient and `effect_key` unchanged; `last_change`
   `{rule, restore}` on both written deliveries; the `not_begun` deadline row is gone; the obligation records
   are unchanged and still `open`; `StallHook.Stalled` called twice with `core.RuleDeliveryStalled`; a
   second call returns 0 with no write (generation unchanged).
5. With the real manager wired, if the existing helpers make that cheap: one alert record per stalled
   delivery, kept undelivered when there is no live lead. Otherwise leave this to WP13's `Reset` test and
   say so in a comment.
6. Every written delivery still decodes under `messaging/deliveries`'s registered shape.

**Files**: two `_test.go` files (~220 lines).

**Validation**: `GOTOOLCHAIN=go1.27.4 go test ./internal/messaging/...`.

## Acceptance

Run with only WP04 (and main) merged; no other slice-5 WP is needed:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test ./internal/messaging/...
GOTOOLCHAIN=go1.27.4 go test -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

Size: messaging 1,806 + ~90 (gate 3,200). Every existing messaging test passes unchanged.

## Definition of Done

- `PendingBefore` and `StallOpenWork` exist with the exact signatures and local types above.
- Threshold strict at 300 s; only idle or working recipients; handover facet ignored.
- Restore stall uses only legal transitions, keeps ids and effect keys, raises one alert per newly stalled
  delivery, attributes writes to `restore`, writes no obligation, is idempotent.
- Tests above pass; buildgate tests pass.
- Each subtask recorded with `spec-kitty agent tasks mark-status T041 T042 T043 --status done`.

## Risks

- **Writing during a scan**: collect obligations first, then write.
- **Attribution**: `StallHook.Stalled` writes alerts under its own rule and restores the change it saw; set
  the `restore` change before every delivery write.
- **Not-begun deadline left behind**: a stalled delivery with a live `not_begun` deadline would later raise a
  wrong alert; delete it on the pending path.
- **updated_at drift (R1-22)**: any future write to a pending delivery resets its age; documented for slice 4.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Transitions match state-machines.md D3 and D6 exactly; no other field changes.
- `stalled` deliveries untouched; closed obligations untouched; impossible states are errors.
- Alerts via the existing StallHook with `core.RuleDeliveryStalled`; episode equals `claim_epoch`.
- `PendingBefore` strict threshold, live-state filter, no content exposure, sorted output.
- No import of status or membership.
