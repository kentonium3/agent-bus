# Implementation Plan · Slice 4c hosted launch foundations

**Branch**: `kitty/mission-slice-4c-hosted-01M8XF22` | **Landing**: `feat/slice-4c-hosted` from `main` at `8a5cd96c` | **Date**: 2026-12-03  
**Authority**: Binding 2026-12-03 lead rulings at 08:50Z, 13:01Z, 13:08Z, 13:38Z and 14:04Z, the [WP0 result](</home/kgale/agent-notes/agent-bus-go-p5/s8/wp0-result.md>), and the earlier [mission input](</home/kgale/agent-notes/agent-bus-go-p5/s8/mission-input.md>) for retained scope. [Specification](spec.md)

## Scope and technical context

Ship the suite switch, status, closed hosted admission and off refusals for both pairs. FR-004 retains local target validation. FR-002 standing visibility, provider dispatch, attach/readiness and closeout remain deferred. The Codex queue adapter and CR-4C-1 also remain deferred.

Use the existing Go binary, format-3 bbolt, 4b attempt and dispatch journals, and one protected suite feature record. Run Linux and macOS with offline doubles. Reuse the existing import and module boundaries. Closed admission validates local metadata and refuses before any child or T3 I/O.

**Deferred to seam-flip work (lead ruling 2026-12-03).** The cut includes child T3 preflight, the WebSocket client, `launchThread` and projection decoding, lost-create recovery, the D71 journal field, and the second admission transaction and target revalidation. See [Seam-flip work](research.md#seam-flip-work).

## Decision point and flow

**`core.HostedLaunchAllowed()` in `internal/core/hosted_launch.go`** is the sole policy decision and returns false for both providers. HTTP admission enforces the closed boundary by refusing before any hosted reservation or launch effect. The CLI consults the same decision before any effect on a previously recorded hosted attempt, while receipt and status reads remain available. Guard the hosted branch before it can fall through to a terminal launch, probe or stop. Fresh start uses `could_not_check` (HTTP 503) with scoped controller status guidance. Apply the same decision before the legacy membership paths can bind a hosted join, acknowledge its launch intent, confirm its launch channel/readiness, or accept 4b report/stop evidence that can settle or release it. When ordinary authenticated continuity resolves a retained hosted seat, apply `HostedLaunchAllowed()` before any mutation, including readiness challenge rotation, credential replacement and lease restart, even when the join omits a launch ID. Use their existing `state_conflict` refusal for a closed hosted launch. Keep current authorization, ordinary inbox, status and receipt replay semantics. The switch and request input give no override. A later ruling changes this one decision after the chosen prerequisites land.

| Fresh eligible hosted start or resume | Result |
|---|---|
| No record or explicit off | `disabled`, with first-use or configured-suite guidance, before launch target checks |
| Unsafe feature record or target | `unsafe_location` with a redacted role, before using the unsafe target |
| Record unreadable/corrupt or local target check inconclusive | `could_not_check` with scoped inspection guidance |
| Safe enabled record and target paths | Closed policy refusal, before launch ID allocation and reservation commit |

1. **Admission.** Keep 4b authorization, keyed replay, hold, occupied-seat behavior, workspace approval, capacity and continuity. Preserve the saved backend and provider in the workspace-approval command and keep check-only non-reserving. An eligible hosted request leaves the transaction with the server-owned seat ID and no reservation. The CLI routes hosted start and resume through the same controller path.
2. **Fence and refusal.** Take the suite's non-waiting shared lock and read the protected record. For enabled records, validate configured program and home metadata against the selected launch UID. Apply the closed policy without spawning a child, reading T3 runtime state, or connecting to T3. Hold the fence through the refusal decision, release it on every exit and use `busy` for contention.
3. **Switch and status.** Extend the provisioned `controller configure` path. The owner verifies the physical suite root and tuple, and reads a bounded, owner-protected regular file via `platform.OpenVerifiedOwner` and descriptor checks. Reuse a stable `platform.LockWithin` file for exclusive switch and shared admission. Disable reads one coherent unfiltered 4b seat menu snapshot using `seatMenu` and `scanSeats`. Live sessions, outstanding dispatches and unresolved hosted reservations block it. Return numbered guidance in seat-ID order. Offer pause and scoped inspection, and label the managed stop step as deferred until the policy opens. A failed snapshot returns `could_not_check`. Publish via atomic replacement and rerun against the complete committed record. Status reads the protected record and reports setting, source and health without running a check or advertising launch capability.

## Contract freeze

These are future implementation amendments. The planning artifacts are the scope record for this revision. WP1 appends and pins freeze rows after the current tip, reusing source schemas for inherited contracts (Slice 4 → 4a → 1 and Slice 5 controller status/logs). Preserve closed objects and strict parser/schema parity.

| Draft row | Retained change and parity/reopen proof |
|---|---|
| D68 · Seat matrix | Widen runtime and `seat-configure` expectations to allow configuring the two existing hosted enum pairs. Retain terminal/Claude and terminal/Codex refusal. Project actual pairs in the existing seat view/menu. `hc-seat-configure-reopen` exercises both hosted pairs, an old terminal seat and receipt, and candidate replay after strict reopen. |
| D69 · Suite record, configure and status | Add closed version-1 local `hosted-feature` record with `schema_version`, `hat`, `origin`, `enabled`, `program` and `home`. Reference the closed three-field projection in the configure response and in Slice 5 HTTP and CLI controller status. Extend the configure grammar and closed result alternatives while keeping bootstrap. Widen status counters with `codes.disabled` and the log code enum with `disabled`. Existing operation and rule enums suffice. `hc-status-reopen` exercises old-to-candidate and candidate-to-candidate reopen, status parity, closed enums and degraded health. |
| D70 · Start refusals | Register `disabled` in the runtime catalogue, shared Slice 1 envelope and catalogue, and both `seat.start` response enums. WP1 updates the embedded envelope in `internal/wake/tools.go` and runs `TestToolSchemaDefinitionsMatchContracts`. Delegate literal coverage to Slice 4 `hc-switch-disabled`. **Keep CR-4C-2** because fresh authenticated raw HTTP hosted start reads the record. Add `unsafe_location` to hosted start's closed response schemas and register explicit HTTP 500. Preserve existing message and CLI exit. Expose only an existing symbolic refusal role for unsafe paths. `hc-switch-unsafe` proves the HTTP response and no backend/provider calls on unsafe input. |

**Status.** `data.hosted_backend` is `{setting: "on" | "off" | "unknown", source: "default" | "feature_record", health: "ok" | "unsafe" | "unreadable" | "corrupt"}`. Missing is `off/default/ok`. A usable record supplies on/off with `feature_record/ok`. Degraded records return `unknown/feature_record/<health>`. Omit credentials, paths and visibility/capability advertisement.

**Configure.** Use `controller configure --root ROOT --hosted-backend on|off` on a provisioned suite. Require `--hosted-program` and `--hosted-home` on first enable. These operands are mutually exclusive with bootstrap options `--hat`, `--origin` and `--listen`. Keep the trusted stored paths on disable. An absent record with no blockers is already off. Identical requested state returns unchanged. On success return `data:{hosted_backend: projection}`. On a blocked disable use `state_conflict.data.choices` with ordered guidance and the existing quoting rules. Provide executable pause and seat-status inspection commands, and label the later stop step as unavailable in this cut.

**Refusal literals.** `disabled` is refused, exit 2, HTTP 409, retry false, owner `any`, with null data, message “The feature is turned off by configuration.” and next-step literal “Enable it with the command in `next_step.command`, if the operator agrees.” First-use command template is `agent-bus controller configure --root ROOT --hosted-backend on --hosted-program <absolute-t3-program> --hosted-home <absolute-t3-home>`. For a configured suite supply `agent-bus controller configure --root ROOT --hosted-backend on`, expanding the known root locally and using a placeholder over HTTP. For malformed content use `record_corrupt` locally when configuring and `could_not_check` on admission. The on-but-refused policy uses the existing inspection code and supplies no enable command.

**Deferred contracts.** CR-4C-1, the delivery record/detail outcome, queue-result schemas, `wake.queue`, its operation/rule enums, and the standing visibility capability schema are outside this delivery. `lease_not_held` and all seven parked handover cases remain with 4d.

## Vectors

Keep all **60** active Slice 4 IDs. Amend and repin `seat-configure` in place. Add **6** active IDs for **66** total, on both Linux and macOS. Put managed fixture steps in the Slice 4 harness. Use public CLI/HTTP routes for refusal vectors.

| ID | Evidence |
|---|---|
| `hc-seat-configure-reopen` | Genuine base format-3 terminal and receipt reopen. Configure both hosted pairs and reopen them. For each pair, exercise the returned workspace-approval command and verify that approval preserves the saved backend and provider. Terminal/Codex retains its refusal. |
| `hc-switch-disabled` | Default and configured off, CLI and raw authenticated HTTP, new and resume, both pairs. Assert literal and command forms. Re-enable reaches the policy refusal with no reservation. |
| `hc-switch-refused` | Shared/exclusive lock with both acquisition orders. Admission-first holds the lock through the refusal decision, then disable can complete. Disable-first returns busy during contention and disabled on retry. Verify that neither order creates a reservation or pending start receipt. Separately seed a live-only and dispatch-only/unresolved blocker and verify choices, pause alone, repeat after fixture clears blockers, interrupted publication and suite/data preservation. |
| `hc-switch-unsafe` | Wrong owner, unsafe modes or links, post-enable executable/home link replacement, distinct owner and launch UIDs. Unsafe configure and CLI/raw HTTP start have safe controls. Verify symbolic role, no path/secret leak and zero use of the rejected target. |
| `hc-status-reopen` | Default, explicit on/off, unsafe/unreadable/corrupt status, HTTP/CLI parity, code/log closure and old-to-candidate and candidate-to-candidate reopen. |
| `hc-hosted-preflight` | For both pairs, fresh CLI and raw authenticated HTTP start and resume return the closed policy refusal with zero child and T3 calls. Keep historical/pending replay, legacy evidence refusals and the terminal rejoin control. |

The seven parked IDs stay inactive for 4d: `ho-case-f`, `ho-guards`, `ho-uncertain`, `ho-retry-same-key`, `ho-reconcile-scope`, `st-i` and `sr-claim-paused`. Keep Slice 1 attach and Slice 4a wake/inbox regressions in the integration gate.

## Charter Check

| Principles | Proof in this cut |
|---|---|
| P1 | See the agent-facing steps below. [D72](research.md#seam-flip-work) adopted T3’s same-UID boundary on 2026-12-03. Follow-up hardening is tracked in kentonium3/agent-bus#119. Opening the launch policy requires separate lead authorization after the deferred prerequisites land. |
| P2, P6, P9 | Pinned WP0 evidence, narrow versioned contracts and strict offline vectors, with strict journal schema validation. |
| P3–P5, P7 | Install owns the switch record. Membership owns reservation effects. Status projects health. Existing messaging owns inbox delivery and consumption. Atomic writes and same-target replay preserve evidence. |
| P8, P10, P12–P13 | Extend the existing Go binary, owner paths and package boundaries. Verify dependency and size gates. |
| P11, P14 | Authorize raw HTTP, separate feature owner and launch UID, validate targets before use and keep paths and credentials out of status and refusals. |
| P15–P16 | Cover strict base and candidate format-3 reopen and the two original D63 journal forms. Preserve the pending inbox and terminal/wake regressions. |

P1 estimates cover the agent-visible response and any follow-up call. Token ranges are planning estimates for a JSON response and a short command or request. Blocked disable grows with the number of seats.

| Agent-facing step | Classification | Estimated response | Estimated follow-up |
|---|---|---:|---|
| Choose the suite setting and approve the target or workspace | Judgment | No command response (0 tokens) | 1 configure call after approval (20–65 tokens) |
| Switch hosting on with `controller configure` | Mechanical | 60–120 tokens for the setting or refusal | 0 normally, or 1 identical call after interruption (25–65 tokens) |
| Switch hosting off with `controller configure` | Mechanical | 60–120 tokens plus 50–100 per blocking seat for ordered choices | 0 on success, or 1 rerun after blockers clear (25–40 tokens) |
| Decide how to handle blocked disable | Judgment | Read the ordered choices from the refusal above | 1 call per selected pause or status inspection (20–40 tokens each). Managed stop is deferred. |
| Read `controller status` via CLI or HTTP | Mechanical | 30–60 added tokens for setting, source and health | 0 |
| Configure either hosted seat pair | Mechanical | 80–160 tokens for the seat or refusal | 0 normally, or 1 returned configure call after workspace approval (30–65 tokens) |
| Request hosted start/resume and read the refusal | Mechanical | 70–160 tokens for `disabled`, `unsafe_location` or `could_not_check`, including closed-policy guidance | 0 by default, or 1 scoped status call or operator-approved configure call (20–65 tokens) |

## Work packages and size

WP0 is the completed source-only spike. The four implementation packages below have disjoint file and test ownership. Define the injected admission and read interfaces in WP1's contract cut, with code owned by the consumer WP. Compose implementation at the existing binary boundary. Each package owns unit tests alongside its production files. WP1 owns shared vector fixtures and contract gates. WP4 runs the integrated acceptance with the other packages landed.

| WP | Dependencies | Owned scope | Net production Go lines |
|---|---|---|---:|
| WP1 · Contracts and vectors | WP0 | Slice 1/4/5 contract sources, `internal/contract/`, `internal/contracttest/` and `internal/buildgate/vectorgate/` for shared fixtures, exact IDs and pins. Own the `internal/wake` embedded envelope update and its parity test. Specify ports and exact fixture checks. Run the 60-ID baseline and first candidate characterization. | 20 (15–30) |
| WP2 · Suite switch and status | WP1 | `internal/install/` and `internal/status/`. Protected read, atomic switch, process lock, derived status and status/log code checks. Consume the existing membership menu snapshot through composition. | 190 (150–225) |
| WP3 · Fenced admission and launch policy | WP1 | `internal/api/`, `internal/membership/` and `internal/core/hosted_launch.go`. Pair guard, replay-first transaction checks, shared fence lifetime, closed policy and refusal, and workspace-approval command rendering from the saved backend and provider. Exercise the returned command for both hosted pairs, test the ports with doubles, and hand off the vector IDs to WP4 for integrated acceptance. | 175 (140–215) |
| WP4 · 4b CLI and closed hosted admission | WP1–WP3 for integration | `internal/cli/`, `internal/launcher/`, `cmd/agent-bus/`, `internal/buildgate/gates_test.go` and the Slice 4 job in `.github/workflows/ci.yml`. Parse switch options, wire the protected suite reader and local target checks, route hosted attempts and run the integrated gates. | 235 (195–285) |
| **Total** | | Existing dependencies, format and owners | **620 (500–755)** |

Count net production Go lines using `internal/buildgate/gates_test.go`. The original budget includes local path validation and predates the recovery cut. It excludes provider dispatch, production write transport, attach, closeout, visibility and queue features as deferred scope. Recount before recalibrating touched ceilings and at final acceptance. [Verification commands](quickstart.md)

Follow the existing independent WP reviews and the standalone plan and integrated-diff review checkpoints. Use the 08:06Z review assignments and cap for implementation, and record the relaxed cross-vendor rule in the eventual PR.

> **Renumbered 2026-12-03 (lead, after kentonium3/agent-bus#121 took D68):** this mission's freeze rows D68, D69, D70, D71 and D72 are now D69, D70, D71, D72 and D73 in `docs/design/slice-1-contracts/freeze.md`. References below keep the original numbers as mission history.
