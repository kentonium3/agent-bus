---
work_package_id: WP02
title: 'Membership: release, pruning, D77 fields, claim and the resume gate'
dependencies: []
requirement_refs:
- FR-004
- FR-007
- FR-014
- FR-015
- FR-016
- NFR-001
- C-002
- C-011
- SC-006
- SC-007
planning_base_branch: feat/slice-4e2a2-hosted-closeout
merge_target_branch: feat/slice-4e2a2-hosted-closeout
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a2-hosted-closeout. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a2-hosted-closeout unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a2-hosted-closeout-01M9230X
base_commit: 72970d0ab09473f4d77cd37fd662f2739f049592
created_at: '2026-12-05T16:32:03.713112+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
- T011
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/hosted_closeout_integration.go
- internal/membership/hosted_closeout_integration_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/hosted_closeout_integration.go
- internal/membership/hosted_closeout_integration_test.go
- internal/membership/hosted_attach_integration.go
- internal/membership/hosted_attach_integration_test.go
- internal/membership/seat_evidence.go
- internal/membership/seat_start.go
- internal/membership/seat_join.go
- internal/membership/join.go
- internal/membership/seats.go
- internal/storage/migrate/frozen.go
- docs/design/slice-1-contracts/schemas/store/membership-seats.schema.json
- docs/design/slice-1-contracts/freeze.md
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
role: implementer
tags: []
tracker_refs: []
---

# WP02: Membership: release, pruning, D77 fields, claim and the resume gate

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

- [plan](../plan.md): "FR-014 release and FR-015 pruning", "FR-007 two-homes guard (D77)", "FR-004 resume, and FR-016 fences" (membership parts), "Freeze", and **both** review sections: round 1 (R1-1, R1-3, R1-4, R1-6, R1-13) and round 2 (R2-1 to R2-4). Where an amendment and the earlier text differ, the amendment wins.
- [data-model](../data-model.md): reservation fields, attach-handle states, hosted seat outcomes, and the round-1 note.
- [spec](../spec.md): FR-007, FR-014, FR-015, FR-016, and amendments A1 and A2.
- Existing code:
  - `applySeatEvidence` and `releaseLaunch` (`internal/membership/seat_evidence.go:36-117`). Line 48 is the hosted hard-close this WP opens in tagged builds.
  - `reportOrMintAttach` and `redeemAttach` (`internal/membership/hosted_attach_integration.go:102-175`), the in-memory `attachHandles` / `redeemedProofDigests`, and `hostedAttachOpened`.
  - `hostedLaunchClosed()` (`internal/membership/seats.go:300-304`) and `seatLaunch` (`seats.go:59-74`).
  - `hostedPlaceholderDigest` and the hosted start branch (`internal/membership/seat_start.go`), and `resumeSeat` (`seat_join.go`).
  - The format-3 reservation schema (`docs/design/slice-1-contracts/schemas/store/membership-seats.schema.json`) and its frozen migrate copy (`internal/storage/migrate/frozen.go:58-60`).

## Standing rules (binding for this WP)

- **Build-tag gate.** All new behaviour lives in tagged files (`//go:build hostedintegration && (linux || darwin)`). Untagged files get at most a **nil-by-default hook variable** that a tagged file installs in `init`, as a1 did for `hostedAttachOpened`. The shipped `applySeatEvidence` keeps refusing hosted seats exactly as today.
- **Durable decisions (R1-1).** No release, abandon or resume-redemption decision reads `attachHandles` or `redeemedProofDigests`. Those maps are empty after a controller restart. "Redeemed" means `Reservation.Proof != hostedPlaceholderDigest`. Arm alone also needs the handle entry to exist.
- **Atomicity.** Every check and write for one step happens in one controller transaction. In-memory map changes happen only in `OnCommitted`.
- **Secrets.** No handle, proof or claim pre-image in any stored result, log, error or test failure text. Only digests are stored.
- **Freeze.** One superseding row at the **next free label** (expected **D77**; confirm it is still free at your commit). Store format 3 carries forward. Legacy records without the new fields reopen. Pins are regenerated only through the gate's own update path.
- **No new operation name, no new refusal code, no catalogue row.** Claim, arm and abandon are tagged steps of the existing `seat.report`. Resume redemption is the tagged `session.join` form a1 added.
- **Caps.** Membership: 4,978/5,119, measured 2026-12-05. Raw estimate +82–111. If the measured count exceeds 5,119, raise the `membership` budget in `internal/buildgate/gates_test.go` by the **measured** delta in the same commit, with the number in the commit message (plan PD-6, lead 2026-12-05 14:20Z). Ceiling 5,180; above it, stop and report. Storage: 3,333/3,350; the frozen schema edit must fit, otherwise raise by the measured delta (ceiling +15). Out-of-map edit of WP01's `internal/buildgate/gates_test.go`, rationale: the cap rule requires the raise in the same commit.
- **Hygiene.** `gofmt`. Never print the process environment. Write `kentonium3/agent-bus#N`, never a bare `#N`.

## Objective

The controller decides every hosted release from durable state, prunes a launch's attach records when it is released, enforces the two-homes claim, keeps resume handles unredeemable until the CLI arms them, and redeems resume handles for the gone session.

## Subtasks

### T006 — Durable hosted evidence gate

- Add an untagged nil-by-default hook (for example `hostedEvidenceOpen func(seatRecord, *op.Call) bool`) consulted at `seat_evidence.go:48`. Without the hook, the hard-close stays byte-identical.
- The tagged hook (in `hosted_closeout_integration.go`) opens the evidence path for a hosted seat with `Reservation != nil` in exactly two cases:
  1. **Evidence release (case 1).** `Reservation.Proof != hostedPlaceholderDigest` (redeemed, durable) **and** `c.Principal.CredentialID == Reservation.Launcher` (R1-6). The existing rule then applies unchanged: `absent` plus `completed|abandoned` releases; anything else on a stop sets `uncertain`.
  2. **Lost-handle release (case 2).** A **stop** (`stop == true`) with `BoundSession == nil` and `Reservation.Proof == hostedPlaceholderDigest` releases through `releaseLaunch`, whatever evidence arrives and **whoever** the operator principal is (R2-3, R1-13). The launcher check does not apply here.
- Any other hosted report keeps today's refusal. A hosted stop that is not released sets `uncertain`.
- **Atomicity (plan).** Release and redemption are both transactions on the same seat record. Release-first makes a later redemption refuse (`Reservation == nil`); redemption-first moves the proof off the placeholder, so case 2 no longer applies.

### T007 — Prune on release (FR-015)

- In tagged builds, `releaseLaunch` registers `OnCommitted` to delete `attachHandles[launch.ID]` and `redeemedProofDigests[launch.Proof]`. It touches no other launch's entries.
- Use a nil-by-default hook from the untagged `releaseLaunch`, installed by the tagged file.
- Closeout reaches release through the same function, so it prunes the same records.

### T008 — D77 fields, schema and freeze

- `seatLaunch` gains two optional fields:
  - `HostedCreateClaim string` `json:"hosted_create_claim,omitempty"` (64 lowercase hex);
  - `PredecessorLaunchID string` `json:"predecessor_launch_id,omitempty"` (same pattern as `launch_id`).
- Add both as **optional** properties to the reservation object in `membership-seats.schema.json` and in the frozen migrate schema (`internal/storage/migrate/frozen.go`), keeping `additionalProperties: false`.
- Add the superseding freeze row (next free label, expected D77) to `docs/design/slice-1-contracts/freeze.md` and `internal/contracttest/gates/testdata/freeze-rows.txt`, in the D76 row's style: what it supersedes, the two optional fields, "store format 3 carries forward; records without the fields reopen".
- Regenerate pins through the gate's update path.
- Untagged builds never write either field.

### T009 — `hosted_step`: claim, arm and abandon

- Extend the tagged `seat.report` shape (a1's `hostedAttachOp` wrapper) with one explicit discriminator, `hosted_step`, one of `claim`, `arm`, `abandon` (R1-3).
- **Dispatch order (R2-2).** Check `hosted_step` **before** the existing `body.Thread == ""` fall-through to `reportSeat`. The shape check rejects `hosted_step` together with `thread_id`, and rejects any unknown `hosted_step` value, with `request_invalid`. a1's mint shape (`thread_id` present) is unchanged.
- **Common preconditions** for all three, as mint checks today: `Backend == "hosted"`, `State == "starting"`, `BoundSession == nil`, `Reservation != nil`, launch ID matches, `HoldEpoch` matches, `Proof == hostedPlaceholderDigest`, and `launch.Launcher == c.Principal.CredentialID`. Any mismatch refuses `state_conflict`.
- **`claim`** carries `claim` (64 hex). Empty field → set it. Equal → `ok`, no write. Different → `state_conflict`. Nothing else changes.
- **`arm`** also requires the handle entry for this launch to exist (in memory). On commit it sets `armed = true`. Arm after abandon refuses, because the seat is no longer `starting`.
- **`abandon`** decides from **durable state only** (R2-1). It does **not** check any armed flag. It sets the seat `uncertain` and, on commit, deletes the handle entry. So abandon after arm **succeeds** while the seat is still `starting`, unbound and on the placeholder proof. Once the handle is redeemed (proof off the placeholder, seat bound), abandon refuses.
- Replays: arm and abandon results are ordinary seat results, with nothing secret in them.

### T010 — Unarmed refusal, resume redemption, predecessor

- **Armed flag (fail-closed).** `attachHandle` gains `armed bool`. a1's new-mode mint sets it `true`. A resume-mode mint leaves it `false`. There is no inverse "unarmed" field.
- **Unarmed refusal (R1-4).** `redeemAttach` refuses an existing, unexpired, matching but unarmed handle with **`busy`** plus a `retry_after` hint, not `state_conflict`. Every other mismatch stays `state_conflict`.
- **Resume redemption.** `redeemAttach` accepts `launch.Mode == "resume"` when the principal is the gone session (the existing `resumeSeat` rules: gone session with matching conversation inside the retirement window, a joined intent, a matching principal), then continues into the existing resume `rejoin`. The new-mode rule (`op.Base`) is unchanged.
- **Mint for resume.** `reportOrMintAttach` accepts a resume launch on the same preconditions, minting unarmed.
- **Predecessor (amended 2026-12-05 16:35Z, lead ruling (a); see plan "Implementation-time ruling: predecessor writer").** No tagged path creates a hosted reservation while launch is closed (`seat_start.go` hands off to `c.HostedStartSeat`; `internal/api/longpoll.go` refuses with `could_not_check`), so do **not** open one. Add **one** `hostedintegration`-tagged helper that, given the seat and the gone session, returns the predecessor launch ID from `resumeSeat`'s joined intent (`LaunchID`). Tagged tests seed the resume reservation through that helper, the way a1's tests seed new-mode reservations (`hosted_attach_integration_test.go:25-33`). The field is a lookup hint only; membership decides nothing from it (R1-12). Writing it at real reservation creation is a 4e.2b obligation (WP05 records it).
- **R2-4 (only if free).** If one assertion fits in an existing hosted-start test, pin that a hosted reservation is created with `Proof == hostedPlaceholderDigest`. If not, skip it: WP05 records it as a known-limit line.

### T011 — Tests and cap

Tagged tests in `hosted_closeout_integration_test.go` (and a1's attach test file where it is the natural home). Each refusal row is paired with its success row on the same fixture:
1. **Case 1.** A redeemed seat with `absent` + `completed` from the launcher releases (vacant, records pruned). The same report from another credential refuses (R1-6). `alive` or `unknown` on a stop leaves `uncertain`.
2. **Case 2.** An unbound placeholder-proof seat releases on stop from the launcher, **and** from a non-launcher operator credential (R2-3). A redeemed unbound seat (proof off placeholder) does not.
3. **Restart vector (R1-1).** Clear both maps, then: stop with evidence on a redeemed seat releases; reconcile reaches the evidence path; resume redemption is evaluated from durable state.
4. **Pruning (SC-006).** After release, no entry for that launch remains; a second launch's entries are unchanged.
5. **Claim (FR-007).** Set, equal and different; a legacy reservation without the field reopens and is read without error.
6. **Arm/abandon.** Unarmed redeem → `busy`; arm then redeem → ok; abandon → seat `uncertain`, handle gone, later redeem refuses; abandon after arm succeeds (R2-1); arm after abandon refuses; `hosted_step` with `thread_id` and an unknown `hosted_step` → `request_invalid` (R2-2); each step from a non-launcher credential refuses.
7. **Release racing redemption.** Both orders, as in T006.
8. **Untagged.** A hosted stop and a `hosted_step` body are refused exactly as before.

Then measure membership and storage, and raise caps per Standing rules.

## Definition of Done

- [ ] T006–T011 implemented. `go test ./internal/membership/...` and `go test -tags hostedintegration ./internal/membership/...` pass. `gofmt` clean.
- [ ] Full untagged `./...`, full tagged set and the slice vectorgate pass. The contract gates pass with the new row and regenerated pins.
- [ ] No decision except arm reads the in-memory maps.
- [ ] Caps within the ceilings, measured numbers in the commit message.

## Reviewer guidance (security-relevant)

- Can any path redeem an unarmed handle? Check `redeemAttach` and the no-handle `joinLaunch` proof path (the placeholder proof keeps `hostedLaunchClosed()` true).
- Does abandon rely only on durable state, and always leave `uncertain` with the handle deleted?
- Case 1 honours only the launcher; case 2 honours any operator stop on an unbound placeholder seat.
- Legacy format-3 records reopen; the untagged build is unchanged.

## Implementation command

```bash
spec-kitty agent action implement WP02 --agent codex --mission slice-4e2a2-hosted-closeout-01M9230X
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a2-hosted-closeout`. Execution worktrees are allocated per computed lane from `lanes.json`.
