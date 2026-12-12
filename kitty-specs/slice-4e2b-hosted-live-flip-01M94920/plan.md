# Implementation Plan: Slice 4e.2b hosted live proof and admission flip

**Branch**: `kitty/mission-slice-4e2b-hosted-live-flip-01M94920` → `feat/slice-4e2b-hosted-live-flip` | **Date**: 2026-12-05 | **Spec**: `kitty-specs/slice-4e2b-hosted-live-flip-01M94920/spec.md`
**Input**: the spec (B, `81da9c7`), worker B's 4e.2b mission brief and live-run runbook draft, the a1/a2 known limits and their 4e.2b obligations, and the lead's order of 2026-12-05 23:40Z.

Driver: Claude Opus 5.5 (office4), spec-kitty build `538f41cfc`. Code grounding: Codex gpt-6.2-astra, read-only, at HEAD `81da9c7` and T3 `59651c17` (`research.md`). Implementation: Codex gpt-6.2-sol. Reviews: worker B (Claude, cross-provider). Every reviewer, test-author and implementer prompt carries the lean-delivery@1 posture block.

## Summary

4e.2a built the whole hosted lifecycle behind closed admission, proven only against the T3 double. This slice:
1. supplies what an open admission needs;
2. proves the lifecycle once live against T3 v0.1.11;
3. opens admission **per provider, last**.

Every piece except the flip lands and is reviewed with shipped admission still **closed**. The tagged build opens admission for tests and the live harness. The flip is a small final WP per provider, landing only after that provider's green live run and Kent's explicit go (C-001).

Three grounding facts shape the work:
- **Admission success is unimplemented.** `api/longpoll.go:104-106` refuses, or reaches `"hosted admission with launch enabled is unimplemented"`. `membership/seat_start.go:103-108` hands off and returns. FR-001 is therefore a real reservation path, not a policy bit.
- **FR-008 is already met.** a2 WP05's `TestHostedResumeRetryAfterClearingPausedWork` covers it, and T3 at the pin marks an operator-Stopped queued run `queued` with `queueHeld: true`.
- **FR-010 and FR-013 need no product change.** The first-contact `launchArgs` check exists (`hostedtransport/create.go:56,88-92`), and the quoting already escapes `\` and `"`.

## Decisions

| # | Decision | Status |
|---|---|---|
| PD-1 | Per-provider admission | `core.HostedLaunchAllowed()` becomes `HostedLaunchAllowed(provider)`. Shipped builds return false for both providers until each flip WP. The tagged build returns true for both, so tests and the live harness can exercise the real reservation path before any flip. |
| PD-2 | Pairing command name (FR-007) | **Proposed `agent-bus hosted pair`.** It matches the existing `hosted attach`, the noun-verb form `cli/commands.go:131`. Alternatives considered: `t3 pair`, `controller pair`. **For the lead's confirmation.** |
| PD-3 | Vector count | **Proposed 80 = 79 + 1** (`hc-hosted-create-open-control`). `hc-hosted-create-closed-control` stays for genuinely closed admission. The enabled tails of `hc-switch-disabled`, `hc-switch-refused`, `hc-switch-unsafe` and the `hc-hosted-preflight` provider/mode matrix are superseded, not added. The FR-013 vector is a Go test, not a vectorgate ID. **For the lead's confirmation.** |
| PD-4 | Shipped source of the T3 project ID and model | `InstallHostedCreate` captures provider, model and T3 project at install time (`cli/hosted_create_integration.go:32,170-182`). Today only the test harness supplies them. **Proposed:** the CLI home's local hosted config holds them, set by `hosted pair` (`--t3-project <id>` plus a per-provider `--model`), and the create hook reads them. There is no bus or contract change, and it stays per CLI home like the pairing itself. **Open: a decision for the lead.** |
| PD-5 | Freeze rows | **D78:** widens the public `reservation_view` with the optional `predecessor_launch_id` (slice-1 `common.schema.json`), in the writer's commit (FR-003, J1). **D79:** records the promoted hosted request and reply surfaces: mint, claim, arm, abandon and redeem variants, `re_pair_required` in the shipped catalogue, and the pairing command. Labels are confirmed free at commit. |
| PD-6 | R-PREALLOW | Nothing is designed for it (lead). Live C1–C4 decide. If the allow is shadowed, the conditional Kent gate applies. |
| PD-7 | A16 (kentonium3/agent-bus#160) | Folded into the CLI WP as cli headroom (about −7 lines). |
| PD-8 | NFR-003 versus a1 known limit 10 | a1 known limit 10's generic first-redemption replay can print the proof. Before the flip, the shipped build must not print it. Either it is fixed in WP03 (one guarded projection), or the limit is restated as the single explicit exception with Kent's note. **Plan default: fix it in WP03.** |

### Lead rulings on the plan decisions (2026-12-05 23:47Z, charter section 4)

These are additions. Where they differ from the table above, they win.
- **PD-2 confirmed:** `agent-bus hosted pair`.
- **PD-3 confirmed:** 80 vectors (79 plus `hc-hosted-create-open-control`). The enabled tails are superseded, not added.
  - *Count correction (2026-12-06, lead pre-ruling 03:22Z):* the final slice-4 count is **81**: WP03 added `hc-hosted-re-pair-required` (80) and WP05 adds `hc-hosted-create-open-control` (81). Where this plan says 80, read 81.
- **PD-4 confirmed, with conditions.**
  - The CLI home's local hosted config holds the T3 project ID and the per-provider model, set by `hosted pair --t3-project ID --model provider=M`. No bus or contract change.
  - The config file is **owner-only**, like the other CLI-home state.
  - `hosted pair` can **re-set** either value without re-pairing.
  - A **missing value refuses the create**, with a next step naming the exact `hosted pair` flag.
  - Per-seat model overrides are **out** (later, if real use asks).
- **PD-8: fix in WP03** (security; NFR-003 applies once shipped). The replay must never print the proof. One owning test. a1 known limit 10 is **retired in WP05**.
- **Review emphasis:** FR-001 is a real reservation path, so B weighs the admission transaction's recheck, replay and Windows behaviour hardest.

## Test budget first (posture rule 3)

The layers each requirement is tested at, reusing the a2 lifecycle fixture and the 4e.1 live harness (C-006). Every test names the risk it guards.

| Requirement | Layer | Owning test (reuse or extend) | Must-cover and positive control |
|---|---|---|---|
| FR-001 | api + cli against the double | extend `TestHostedStartAdmission` (`api/hosted_admission_test.go`): a real reservation when open, closed refusal with zero writes; retarget `TestHostedLifecycle` to the real start and resume entry points (no seeded reservation) | open versus closed on the same fixture |
| **FR-002 (SECURITY)** | membership | extend `TestHostedStopAndCloseoutReleaseFromDurableEvidence`: foreign evidence refused, then identical launcher evidence released; extend `TestHostedAttachRedemption`: a join without a handle but with otherwise valid proof refuses, then the handled join succeeds; keep `TestHostedStopOrdersReleaseAgainstAttachRedemption` for case 2 | **all on an open-admission (tagged) build, same fixture**; guard against a false pass from an earlier digest mismatch |
| FR-003 | membership | `TestHostedResumeHandleArmAndAbandonGate` uses the real writer and checks status before dispatch | the field present on resume, absent on new |
| FR-004 | cli | extend `TestHostedCreateClaimFencesSecondHome` to create-only; adjust `TestHostedCreateWithoutAttach` | the second home refuses with zero creates; the first proceeds |
| FR-005 | cli | `TestHostedPreallowSelection` for wiring; effective permissions are live C1–C4 | — |
| FR-006 | cli | extend `TestHostedAttachAgentWire`: role text delivered **before** the acknowledgement of the same digest | delivery observed before ACK |
| FR-007 | cmd PTY | extend `TestHostedTTY` with the shipped `hosted pair`: echo **off**, planted code, bearer and token path absent from PTY, stdout and stderr | cancellation and restoration kept |
| **FR-008 (MUST-COVER)** | cli | `TestHostedResumeRetryAfterClearingPausedWork` (a2, already present): zero dispatch, clear, immediate same-fixture retry, one turn, ready | **already paired**; 0 new lines; the reviewer confirms it is a held-queue (`queueHeld`) fixture |
| FR-009 | api | `TestHostedStartAdmission` on windows and linux with the same enabled provider | Windows refused, Linux reserves |
| FR-010 | cli | extend `TestHostedPreallowSelection`: mismatched `launchArgs` refuses with zero writes, then the matching start proceeds | same fixture |
| FR-011 | live | Phase D of `cmd/agent-bus/hosted_live_test.go` records the three probe answers | — |
| FR-012 | docs | review against the numbered a1 and a2 known-limit inventory | — |
| FR-013 | cli | one quoting vector with `$`, a backtick, an embedded newline, `\$` and `"`, against the pinned tokenizer semantics | — |
| NFR-003 | cmd + cli | shipped-build scans with planted controls, including pairing | the planted control is detected |
| NFR-001, 002, 005 | live | the run log: turn counts, maximum own-run latency, one restart trial | — |

## Sizing (from the fixture floor up; grounded in `research.md`)

The counter charges all non-test Go source regardless of build tags (`internal/buildgate/gates_test.go:74-99`). The 1,810 promoted lines are therefore **already charged**: promotion moves no lines between budgets, except where a helper leaves a `_test.go` file.

| Component | Now / cap | Net product, low–high | Tests and fixtures, low–high | Per-WP ceiling |
|---|---:|---:|---:|---|
| cli (incl. cmd) | 6,585 / 6,585 | +165 to +300 (incl. promoted TTY helpers, A16 −7) | 120–230 | +320 over the slice |
| membership | 5,094 / 5,119 | +8 to +25 | 40–90 | 5,140 |
| api (incl. op) | 2,079 / 2,125 | +25 to +60 | 30–65 | 2,140 |
| contract/core | 1,327 / 1,327 | +4 to +15 | 5–20 | +20 |
| transport / double | 702 / 560 | 0 to +8 | 0–10 | +10 |
| install | 8,256 / 8,469 | 0 to +12 | 0–15 | within cap |
| live harness, vectors, runner, buildgate | — | 0 | 260–510 | — |
| **Total** | | **+202 to +420** | **455–940** | |

Caps rise only by measured deltas, in the same commit, with the reason (C-009 carried). Past slices ran 1.5–4× over on tests, so these are recounted after the post-plan review.

## Work packages (flip last)

| WP | Scope | Depends on | Admission |
|---|---|---|---|
| WP01 | **Membership:** FR-002 re-key on `backend == hosted` (evidence gate; `joinLaunch` handle requirement; the `hostedLaunchClosed()` unredeemed distinction kept); FR-003 the real `predecessor_launch_id` writer; the D78 freeze row | — | closed |
| WP02 | **API admission path:** FR-001 per-provider `HostedLaunchAllowed(provider)`; the real hosted reservation path in `api/longpoll.go` (suite, target, OS and provider checks; feature fence; recheck in the write transaction; server-side placeholder-digest requirement; replay kept); FR-009 Windows | — | closed shipped, open tagged |
| WP03 | **CLI promotion and wiring:** untag the hosted cli, membership, transport and install files listed in `research.md`; install the Create, Attach and Preallow hooks from `cmd/agent-bus/dispatch.go`; FR-004 claim on every create; PD-4 project and model source; FR-005 wiring; FR-010 and FR-013 tests; PD-8 proof print; A16; D79 shapes; isolation gate retargeted | WP01, WP02 | closed shipped |
| WP04 | **CLI agent-facing:** FR-006 role instructions delivered before the acknowledgement; FR-007 `hosted pair` with the promoted no-echo reader and the PD-4 settings | WP03 | closed shipped |
| WP05 | **Contract, harness and docs:** `hc-hosted-create-open-control`, the superseded tails, pins and CI counts (80); NFR-003 shipped scans; the live-harness phases for FR-011 and NFR-001/002/005 (O1–O5, C1–C4 recording); FR-012 known-limit reconciliation draft | WP03, WP04 | closed shipped |
| — | **Live run** (B's runbook, Phases A–F) on the tagged candidate, with **Kent's explicit go** | WP05 | — |
| WP06 | **Flip Claude Code:** shipped `HostedLaunchAllowed("claude_code")` true; its frozen expectations and pins; its known-limit dispositions and the note to Kent | green live run + Kent | **opens Claude Code** |
| WP07 | **Flip Codex:** the same, for codex | Kent's carrier decision | **opens Codex** (may be a follow-up) |

WP06 and WP07 each change one policy line plus expectations and docs, so they are small and reviewable on their own. A red live run means that provider's flip WP does not run (C-001).

## Charter Check

- **P1 Deterministic core:** pass. The bus decides admission per provider, and release stays decided from durable state.
- **P2 Contracts first:** pass. D78 and D79 are superseding rows; one new vector; the superseded tails are recorded.
- **P3 One writer:** pass. Membership owns release and the reservation writer, api owns admission, the CLI owns T3 I/O and pairing.
- **P4 Explicit state machines:** pass. Admission is closed or open per provider; the hosted lifecycle is unchanged.
- **P5 Idempotent:** pass. The claim, the replay of an existing outcome and the pairing publication are idempotent.
- **Review rule:** pass. Codex implements; Claude (B) reviews, so the review is cross-provider.
- **Lean rule:** pass. Fixtures are reused, FR-008 adds no test, and nothing is designed for R-PREALLOW.

## Technical Context

**Language/Version**: Go 1.27.4 (local toolchain, `GOTOOLCHAIN=local GOPROXY=off GOWORK=off`)
**Primary Dependencies**: standard library and `coder/websocket` (already present). No new dependencies.
**Storage**: store format 3 (the public view is widened by D78); the CLI home's local hosted config (PD-4); the dispatch journal, unchanged
**Testing**: the full untagged `./...`, the full tagged `./...` (`hostedintegration`), the slice vectorgates and the live harness. Every WP runs the full sets (lead 2026-12-05 05:28Z).
**Target Platform**: linux and darwin; Windows refuses (FR-009)
**Project Type**: single Go module (`github.com/kentonium3/agent-bus`)
**Performance Goals**: none new. The own-run bound is measured live (NFR-002).
**Constraints**: flip last and per provider (C-001); single-user hosts (C-002); same-UID limits stay known limits (C-003); no Codex pre-allow design (C-004); T3 pinned and harness safety (C-005); lean posture (C-006); A16 folded (C-007)
**Scale/Scope**: product +202 to +420, tests 455–940

## Project Structure

```
kitty-specs/slice-4e2b-hosted-live-flip-01M94920/
├── spec.md · plan.md · research.md · data-model.md · quickstart.md
└── tasks.md (/spec-kitty.tasks)
```

No `contracts/` directory: the contract surfaces live in the frozen design tree (`meta.json` `contracts_rationale`).

```
internal/core/        HostedLaunchAllowed(provider)
internal/api/         hosted reservation path, Windows refusal
internal/membership/  FR-002 re-key, predecessor writer
internal/cli/         promoted hosted files, hooks, claim, pairing, role delivery, A16
internal/hostedtransport/, internal/install/  promoted (untagged) files
cmd/agent-bus/        native hook wiring, hosted pair, live harness phases
docs/design/          D78, D79, vectors, known limits
```

## Implementation Concern Map

### IC-01 — Hosted guarantees keyed on the backend (FR-002, FR-003)
- **Purpose**: keep release and join safe when admission opens, and write the predecessor for real.
- **Relevant requirements**: FR-002, FR-003, C-003
- **Affected surfaces**: `internal/membership/` (`seat_evidence.go`, `seat_join.go`, `seats.go`, `seat_start.go`, `hosted_closeout_integration.go`), slice-1 `common.schema.json`
- **Sequencing/depends-on**: none
- **Risks**: security. Keep the unredeemed distinction so that redeemed seats still bind.

### IC-02 — Per-provider admission path (FR-001, FR-009)
- **Purpose**: a real hosted reservation path that opens per provider.
- **Relevant requirements**: FR-001, FR-009
- **Affected surfaces**: `internal/core/hosted_launch.go`, `internal/api/longpoll.go`, `api/pipeline.go`, `api/op/op.go`, `membership/seat_start.go`
- **Sequencing/depends-on**: none
- **Risks**: replaying an existing outcome; a seat or provider changing between the check and the write.

### IC-03 — Shipped hosted CLI (FR-004, FR-005, FR-010, FR-013, PD-4, PD-8, A16)
- **Purpose**: promote the hosted code into the shipped build and wire it.
- **Relevant requirements**: FR-004, FR-005, FR-010, FR-013, NFR-003
- **Affected surfaces**: `internal/cli/hosted_*`, `cmd/agent-bus/dispatch.go`, the transport and install files, `internal/buildgate/gates_test.go` (isolation)
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: the cli cap; leaking secrets once shipped.

### IC-04 — Agent-facing delivery and pairing (FR-006, FR-007)
- **Purpose**: role text before the acknowledgement, and a no-echo shipped pairing command.
- **Relevant requirements**: FR-006, FR-007, NFR-003
- **Affected surfaces**: `internal/cli/hosted_attach_integration.go`, the TTY reader, `cmd/agent-bus`
- **Sequencing/depends-on**: IC-03
- **Risks**: proving the ordering; restoring the terminal.

### IC-05 — Contract, harness and known limits (FR-011, FR-012, NFRs)
- **Purpose**: vectors and pins, shipped scans, live-run phases, known-limit reconciliation.
- **Relevant requirements**: FR-011, FR-012, NFR-001 to NFR-005
- **Affected surfaces**: `docs/design/slice-4-contracts/`, `internal/contracttest/`, `cmd/agent-bus/hosted_live_test.go`, `.github/workflows/ci.yml`
- **Sequencing/depends-on**: IC-03, IC-04
- **Risks**: hard-coded counts.

### IC-06 — Per-provider flips (FR-001 completion, C-001)
- **Purpose**: open Claude Code, then Codex, each after its gate.
- **Relevant requirements**: FR-001, FR-012, SC-002
- **Affected surfaces**: `internal/core/hosted_launch.go`, the frozen expectations, the known-limit docs
- **Sequencing/depends-on**: IC-05 plus the live run and Kent's gates
- **Risks**: none beyond the gate.

## Post-plan review amendments (round 1, 2026-12-05)

Reviewer: reviewer-renata, Claude Opus 5.5 (`claude-opus-5-5`), read-only, cross-provider to the Codex plan inputs, at `1f23df53`, posture block `0a96fb54`. Verdict: REQUEST CHANGES; every change is a plan edit. B verified P3 and P5 in code. These are additions; where they differ from earlier sections, they win. P5 waits for the lead's ruling, and P8 is B's runbook fix.

- **P1 (likely, security): the PD-1 core split moves into WP01.**
  - WP01 now contains `HostedLaunchAllowed(provider)` (tagged returns true, shipped false) together with the FR-002 re-key, so its FR-002 tests go red then green in one commit on an open-admission tagged build.
  - **WP02 depends on WP01.** WP02 no longer owns the core policy file or the `HostedLaunchAllowed` call sites that WP01 re-keys, so there is no ownership overlap.
- **P2 (likely, correctness/data; the lead's hardest-weighted item): the admission transaction is fully specified.**
  - Under the feature lock, the success write is a **second transaction that re-runs the full invoke/`startSeat` path with an "admitted" flag**. That covers hold, slot limit, continuity, seat and provider.
  - The same transaction **re-runs `findRetry` and `retry.reserve`**, so the outcome is reserved atomically with the reservation. A lost-reply retry with the same key then finds the outcome and replays it (`pipeline.go:121-127, 355, 364, 380-384`).
  - `TestHostedStartAdmission` gains two cases, each naming its risk:
    - a same-key retry after success replays the identical reply with exactly one reservation; **Correction (2026-12-06, WP02 review X1; lead ruling 02:07Z):** a same-key retry of a still-PENDING hosted start must answer `busy` with `own_reservation: true` and the same `launch.launch_id` (frozen contract: `docs/design/state-machines.md:197`, `data-model.md:484`), never `ok` + `Replayed`. Only a SETTLED start replays its stored reply. Exactly one reservation either way.
    - a hold set between the snapshot and the write refuses with `operator_stopped`.
- **P3 (security must-cover, B-verified): hosted start requires the placeholder digest.**
  - `startSeat` stores `launch_proof_sha256` from the request (`membership/seat_start.go:45-47, :124`), and `hostedAttachOpened` treats any non-placeholder digest as redeemed. So a raw hosted start with a chosen digest could be bound by a handleless join, skipping mint, arm and abandon.
  - **Fix in WP01:** a hosted start with a non-placeholder `launch_proof_sha256` **refuses**.
  - Must-cover test on the same fixture: a non-placeholder hosted start refuses; a placeholder start reserves; a handleless join on that reservation refuses.
  - Mitigation note: the path needs the operator bearer, which is inside D73.
- **P4 (plausible, cheap): a pure policy function and CI coverage.**
  - Policy is `hostedLaunchAllowed(goos, provider)`: a switch defaulting to **false** for an unknown provider and for windows, in both builds. It is table-tested on linux, covering every goos and provider row in both the tagged and shipped variants. That is FR-009's owning test.
  - `./internal/api` is added to the tagged CI job (`ci.yml:368`), so the open-path api tests run.
- **P6 (plausible): the `cli/seat.go:63` `hostedClosed()` call is added to WP01,** re-keyed on `Backend == "hosted"`, with the `cli/seat_start_test.go:905` call site. After the flip, `consentCommand` must not return a terminal `AttachCommand` for a hosted seat. (This is an out-of-map cli edit, named in the commit.)
- **P7 (likely, docs): PD-8 gets its test row and owner.**
  - **Owning test (WP03, cli):** a `session join --attempt` replay of a handle-carrying join prints **no `launch_proof`**, checked with a planted proof. **Positive control:** the normal attach still saves the proof file.
  - **WP05 retires a1 known limit 10**, citing that test.
- **P9 (plausible): `hc-hosted-create-closed-control` gets a subject per flip.**
  - **WP06 narrows it** to "Codex closed".
  - **WP07 retargets it** to Windows-closed, or retires it with the count adjusted and the reason recorded.
  - The flip WPs own the vector-count change.
- **P10 (plausible): tests re-grounded from the fixture floor.** cli tests **250–450** (was 120–230). They carry PD-4 config, `hosted pair`, PD-8, FR-004, FR-006, FR-010 and FR-013. api tests **60–120** (was 30–65), covering replay, hold, placeholder and OS. The new test total is **615–1,225**. Product is unchanged at +202 to +420. Recount after tasks.

- **P5 (security and correctness; lead ruling 2026-12-05 23:53Z, charter section 4, REVISES PD-4).**
  - At first contact, the CLI resolves the T3 project whose `workspaceRoot` equals the seat's **operator-approved workspace**. The paths are normalised with the same comparison rules as the existing workspace checks.
  - **Exactly one match** proceeds. **None, or more than one,** refuses with a next step naming the workspace, for example "create or select a T3 project for `<workspace>`".
  - **`--t3-project` is dropped.**
  - The provider is read from the **seat**, so one CLI home serves both providers and several bus projects.
  - The per-provider `--model` stays in the owner-only local config, re-settable by `hosted pair`, validated against T3's advertised slugs **at create, not at pair** (correction 2026-12-06, WP04 review V7). A missing model refuses with the exact `hosted pair --model provider=M` flag.
  - Reason: a seat must only ever run in its approved workspace.
  - **Owning test (WP03, cli against the double):** the resolution picks the one matching project, with the refusal cases (no match, ambiguous) on the same fixture.
  - `InstallHostedCreate` loses its fixed `project` and `provider` parameters (`hosted_create_integration.go:32, :180`).
  - `data-model.md`'s CLI-home config row for `t3_project` is superseded by this ruling.

**Revised WP dependencies:** WP01 (now with the core policy split, P3 and P6) → WP02 (admission path, P2, P4 CI) → WP03 → WP04 → WP05 → live run → WP06 → WP07.

## Live-run amendments (2026-12-08, after r8)

Dated additions; earlier text stands except where named. Lead rulings 2026-12-08 04:26Z, 04:34Z and 04:40Z (discussion-bf6547c7), after live run r8 (T3 v0.1.14).
- **J2 (live) reworded.** Live J2 is now: "a join that lacks the attach handle, presented with a non-matching proof, is refused and the seat is unaffected"; the refusal reason is recorded as observed. The wire validator refuses an explicit launch join without `launch_proof` before the handle check, so WP01's offline `TestHostedAttachRedemption` stays the owner of the specific missing-handle diagnostic (known limit: the wire refuses earlier, on `launch_proof`). No join-contract change.
- **O2 observability (D82).** Individual operator `seat.status` shows the stored `reservation.hosted_create_claim`; it is absent for session callers, menu reads and unclaimed reservations. Live O2 reads it while the reservation is live.
- **NFR-002 applied.** r8 recorded a 3,325 ms upper bound (resume wall time) over 1.5 s, so the own-run detection bound at `cli/hosted_resume_integration.go:78` goes from 2 s to 4 s, and O4 records a direct monotonic measurement.
- **Live recording.** The driver writes the observation rows, each with its source (driver-measured, or operator-observed quoting the chat); the harness prints them with a digest, and the operator confirms once with echo on. The `revoked` prompt is gated on Teardown A's observed effect (the run bearer rejected).
- **2026-12-08 04:46Z (lead, discussion-7a6e1324): J2 reworded again, replacing the wording above.** Live J2 is now: "a join that lacks the attach handle and the launch proof is refused, the seat is unaffected, refusal reason recorded". The CLI cannot present a proof (`session join` has no proof option), so the earlier non-matching-proof wording was not CLI-reachable (B, post-plan r1). Run at step 15 from a home holding the suite Base with no retained session for that conversation; operator `seat.status` before and after (state, hold_epoch, launch_id, join_deadline, bound_session). Gate before r9: on the double fixture it returns `request_invalid` /launch_proof; if it returns `unauthenticated`, stop (no auth-lockout spend on a probe).
- **O4 measurement is local-only** (same ruling): an attempt-record field or a stderr line the driver reads into the O4 row; no contract change (noted on D82). NFR-002 is satisfied by the 4 s ruling; KL15 revisit threshold: a direct max over 3 s.
- These land as WP05 fold 6 (Codex implements; B reviews; B's post-plan check covers J2, D82 and the NFR-002 bound before the build).

- **2026-12-10 (live runs r9 and Kent's go; added, not rewritten).** r9 (build bd4836d, T3 v0.1.14): 24 rows pass or inapplicable, confirmed with digest 514545fe; O2 and J2 pass; O4 direct 26 ms; Teardown A verified by the harness. The harness verdict was FAIL teardown_incomplete (BaseGone false) because the operator closed the T3 tab instead of running teardown-b.zsh; the driver completed Teardown B minutes later. **Kent, in session (verbatim): "yes, skip r10. We've proven the product behavior."** The Claude Code half is accepted on r8 + r9 with that miss waived (it supersedes the lead's 17:4xZ no-override ruling; lead acknowledged). **Kent's WP06 go, in session: "Go: switch it on."** C1-C7 carry from r8 (lead 2026-12-08 05:5xZ). Evidence: the driver's evidence-r8 and evidence-r9 notes.
- **WP06 known limits (lead, 2026-12-10), all six required in the flip docs:** (1) a keeper failure releases the seat (resume recovers); (2) kentonium3/agent-bus#161: the attach handle is visible in the T3 thread history; (3) kentonium3/agent-bus#162: `hosted maintain` is not yet a service; (4) kentonium3/agent-bus#163: account-level plugin MCP servers appear despite a private CLAUDE_CONFIG_DIR; (5) a T3 outage longer than a lease leaves the seat uncertain; (6) a stopped seat is resumable only within the project's retirement window (the fixture uses 120 s). The acceptance text cites r8 + r9 together, never one run alone. Also at the switch: item 5's own check by B, as decided earlier.
- **Live-sheet rules learned (for the Codex run):** the idle goes while the seat is ready, never between stop and resume; the driver runs both teardown scripts, and the operator types only the harness tokens (Enter, revoked, removed) after the driver's message.

## Post-plan review brief (B)

- **Security:** FR-002 on an open-admission build. Can a non-launcher release a redeemed hosted seat? Can a handleless join succeed? Does the re-key keep redeemed seats bindable?
- **Normal path:** FR-008. Confirm `TestHostedResumeRetryAfterClearingPausedWork` uses a `queueHeld` queued run, matching T3's Stop at the pin.
- **Admission path:** the reservation transaction rechecks; replay of an existing outcome is kept; Windows refuses.
- **The flip-last structure and per-WP sizing.**
- **Decisions for the lead:** PD-2 (name), PD-3 (vector count), PD-4 (project and model source), PD-8 (proof-print exception or fix).
