---
work_package_id: WP05
title: Vectors, shipped ratchet, secret scans and docs
dependencies:
- WP03
- WP04
requirement_refs:
- FR-010
- NFR-001
- NFR-002
- NFR-003
- NFR-004
- NFR-005
- NFR-006
- C-001
- SC-001
- SC-002
- SC-003
- SC-004
planning_base_branch: feat/slice-4e2a2-hosted-closeout
merge_target_branch: feat/slice-4e2a2-hosted-closeout
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a2-hosted-closeout. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a2-hosted-closeout unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a2-hosted-closeout-01M9230X
base_commit: b90bf3f02ed3b8f76aa58546683af6b5994d681a
created_at: '2026-12-05T20:12:44.195545+00:00'
subtasks:
- T022
- T023
- T024
- T025
- T026
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/hosted_lifecycle_integration_test.go
create_intent:
- internal/cli/hosted_lifecycle_integration_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/hosted_lifecycle_integration_test.go
- internal/cli/hosted_shipped_refusal_integration_test.go
- docs/design/slice-4-contracts/contract-tests.md
- docs/design/slice-4-contracts/vectors/hosted.json
- internal/contracttest/run/hosted.go
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- .github/workflows/ci.yml
- docs/design/slice-4-contracts/README.md
role: implementer
tags: []
tracker_refs: []
---

# WP05: Vectors, shipped ratchet, secret scans and docs

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

- [plan](../plan.md): "FR-010 and NFR-006", "Freeze" (count check), "Known limits" 1–5, both review sections (known limit 6, R1-16, R1-17, R2-4, R2-5).
- [spec](../spec.md): SC-001 to SC-007, NFR-001 to NFR-006, FR-010, C-001, C-012, and amendment A4 (the 4e.2b runbook item).
- a1's equivalent WP (`kitty-specs/slice-4e2a-hosted-lifecycle-01M919WP/tasks/WP04-vectors-scan-shipped-refusal-docs.md`), especially the **lead ruling of 2026-12-05 03:33Z (option b)**: behaviour that needs the tagged controller plus an opt-in install hook is owned by tagged tests, not shipped vectors. The same rule applies here: stop, closeout, release and resume all need the tagged controller.
- Existing: `internal/cli/hosted_shipped_refusal_integration_test.go`, `docs/design/slice-4-contracts/contract-tests.md` (the "Slice 4e.2a1 known limits and boundary" section and the secret coverage map), `internal/contracttest/run/hosted.go`, `.github/workflows/ci.yml` (the vector gate count and the hosted integration steps), and the isolation gate in `internal/buildgate/gates_test.go`.

## Standing rules (binding for this WP)

- **Offline only (NFR-003).** No live T3 or provider call.
- **Byte-unchanged closed controls (NFR-006).** Every existing closed-admission and create vector passes byte-unchanged.
- **Count check (a1 lesson).** After any change that adds or removes vectors, IDs, commands or rows, grep for hard-coded counts and ID lists (for example `TestHostedVectorsManagedPreflight` hard-coded 11 in a1).
- **Pins.** Vector and doc pins in `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` are regenerated only through the gate's update path. That file is owned by WP02: out-of-map edit, rationale: pins must change in the same commit as the vectors and docs.
- **Isolation gate.** `internal/buildgate/gates_test.go` gains assertions that each new tagged file (`internal/membership/hosted_closeout_integration.go`, `internal/cli/hosted_closeout_integration.go`, `internal/cli/hosted_resume_integration.go`, `internal/hostedtransport/stop.go`) builds only with `hostedintegration` on linux and darwin. Out-of-map edit of WP01's file, rationale: the gate must cover the new tagged files.
- **Hygiene.** `gofmt`. Never print the process environment. Write `kentonium3/agent-bus#N`.

## Objective

Prove the whole lifecycle offline for both providers, keep shipped builds closed and unchanged, scan every new channel for secrets, and document the slice's known limits for 4e.2b.

## Subtasks

### T022 — Lifecycle and refusal rows

- **SC-001 (tagged test, both providers).** In `hosted_lifecycle_integration_test.go`, one chain per provider: create → attach → ready → stop → closeout (`seat status`) → release → resume → ready → resume again → ready. Each step's outcome matches its evidence.
- **SC-002 coverage map.** Every refusal row must have one owning test, paired with its success row on the same fixture, with zero unintended T3 writes (double counts): uncertain stop, uncertain closeout, release without evidence, old launch after resume, second home, resume fence miss, **resume into a thread with paused work** (amendment A3), and **a resume whose started run is not its own**. Most are owned by WP02/WP03/WP04 tests. Add a coverage table to `contract-tests.md` naming each owning test. Add a row here only where none exists.
- **SC-007.** A never-redeemed seat becomes vacant after stop and a new start is admitted; a redeemed seat with no evidence stays reserved. Name the owning tests.
- **Shipped vectors.** Add a vector to `vectors/hosted.json` only for behaviour that runs on the shipped vector driver. Expected new count N = 0 unless a shipped-driver behaviour is found; state N and its rationale in `contract-tests.md` and the commit message. If N > 0, register the IDs in `hosted.go`'s allowlists and `frozen-vector-ids.txt`, and update `ci.yml`'s `passed (…)` count and ID list by exactly N (NFR-005).

### T023 — Shipped-build ratchet (FR-010, NFR-006, SC-004)

Extend `hosted_shipped_refusal_integration_test.go`. After a tagged bootstrap to a ready hosted seat, open the same store with the untagged product binary (`AGENT_BUS_4D_PRODUCT_BIN`):
- `session stop --seat`, the `seat status --seat` reconcile, `start --resume` and a `seat.report` with `hosted_step` on the hosted seat all refuse exactly as before;
- hosted create behaves exactly as before.

Skip with a stated reason when either binary is unset. Assert the closed-admission vectors pass byte-unchanged.

### T024 — Secret scans (NFR-001, SC-003)

- New channels and values: the claim (only its digest may appear anywhere), arm/abandon request and reply bodies, the paused-work refusal data, the interrupt and force-stop request bodies, the resume turn payload, the new journal records, and stored retry results for the new steps.
- Canaries: pairing code, attach handle and proof, operator, session and pairing bearers. The attach handle stays expected only where a1's scan allows it.
- Each scan has a **planted positive control** that it detects. Extend `contract-tests.md`'s secret-by-channel coverage map with the owning test for each.

### T025 — Docs

In `contract-tests.md`, add a dated "Slice 4e.2a2 known limits and boundary (2026-12-05)" section. Replace nothing.
1. **Same-instant pause race** (Kent's ruling A-prime, plain, lead relay 2026-12-05 14:18Z).
2. **A lost-handle release does not end a T3 attach run**, extended per R2-5: the projection can change between the queue read and the interrupt, and an abandoned seat is case-2 releasable while its T3 turn may still run.
3. **Resume from another CLI home is refused.**
4. **Force-stop has no receipt and no fence** (kentonium3/agent-bus#119).
5. **A lost mint reply loses the handle**; the lost-handle release recovers the seat.
6. **The arm/abandon gate orders an honest agent's join**; a same-UID process holding the operator bearer can arm itself (C-003, D73, kentonium3/agent-bus#119; lead ruling 2026-12-05 16:20Z).
7. **Unreleased `uncertain` launches keep expired handles in memory** until process exit (R1-16).
8. **R2-4**, only if WP02 did not pin it: hosted reservations are assumed created with the placeholder proof.
9. **No writer for `predecessor_launch_id` yet** (lead ruling (a), 2026-12-05 16:35Z). With launch closed, no path creates a hosted reservation, so the field is set only by the tagged seeding helper in tests. 4e.2b must write it when it opens hosted admission.

Also record:
- **`docs/design/slice-4-contracts/README.md`:** add a dated 4e.2b note (the README has none yet; additive) saying that 4e.2b's hosted admission must write `predecessor_launch_id` on a resume reservation (lead ruling (a), 2026-12-05 16:35Z).
- **Shipped binary:** if it is free, extend T023's ratchet or the isolation gate to prove WP02's predecessor seeding helper is not in the shipped binary.
- **4e.2b runbook items:** a live check that work released in T3 runs cleanly in a thread the bus has stopped (A4); the live harness needs the tagged controller plus `cli.InstallHostedAttach` (C-012); presenting the role instructions before the acknowledgement stays with 4e.2b (kentonium3/agent-bus#154).
- Update a1's limits that said "no recovery until 4e.2a2" to point at `agent-bus session stop --seat <seat>`. Add a dated note; do not rewrite a1's text.

### T026 — Count check, repeats, bounds

- Grep for hard-coded counts and ID lists affected by any new vector, ID, command or row, and fix them.
- **NFR-004.** Each new test passes 3 consecutive uncached runs (`-count=1`) on each CI platform that runs it. Record the three local runs in the review notes. Tagged tests are linux and darwin only; a windows 3× repeat covers only new untagged tests.
- **NFR-002.** Confirm each new blocking operation (interrupt, force-stop, own-run poll, attach `busy` retry, claim, arm, abandon) has a blocked-reply assertion returning within its bound plus 2 s. Name the owning tests; add any missing one here.
- Make sure `ci.yml`'s tagged steps include every package with new tagged tests.

## Definition of Done

- [ ] T022–T026 implemented. Full untagged `./...`, full tagged set and the slice vectorgate pass.
- [ ] Closed-admission and create vectors pass byte-unchanged; the gate count rises only by N.
- [ ] Every SC-002 row and every NFR-001 channel has a named owning test.
- [ ] Known limits and 4e.2b items recorded; pins regenerated through the update path.

## Reviewer guidance

- No tagged behaviour was turned into a shipped vector (a1 ruling, option b).
- Each scan's planted control is actually detected.
- Count and ID lists match the vectors exactly.

## Implementation command

```bash
spec-kitty agent action implement WP05 --agent codex --mission slice-4e2a2-hosted-closeout-01M9230X
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a2-hosted-closeout`. Execution worktrees are allocated per computed lane from `lanes.json`.
