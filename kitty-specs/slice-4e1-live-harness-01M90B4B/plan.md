# Implementation Plan · Slice 4e.1 live hosted-create harness and live run

**Branch** `feat/slice-4e1-live-harness` (planning on `kitty/mission-slice-4e1-live-harness-01M90B4B`) | **Date** 2026-12-04 | **Spec** [spec.md](spec.md)  
**Input** The confirmed spec, the lead's Engineering Alignment confirmation (2026-12-04 10:59Z, including the dedicated-instance correction), and the grounded pre-start fit check.

*The [re-scope section](#re-scope-lead-ruling-2026-12-04) records the controlling design and WP allocation under the lead re-scope ruling 2026-12-04. The earlier sections retain the planning history.*

## Summary

This slice adds test code only:
- an operator-gated live harness for hosted create, with a private no-echo code prompt, an opt-in guard, symbolic evidence, and an offline rehearsal of the live barrier;
- a frozen-title fix in the Slice 4 contracts.

The live harness runs against a dedicated, disposable T3 instance with its own base directory. Kent pairs and signs in himself, and the run starts only on his go given in the driver's session. Hosted launch stays closed.

## Technical Context

**Language/Version**: Go 1.27.4 (`GOTOOLCHAIN=local`), the module's existing toolchain  
**Primary Dependencies**: Go stdlib, `golang.org/x/sys/unix` (already pinned), and Slice 4d's `internal/hostedtransport`, `internal/install` pairing adapters, `internal/cli` `InstallHostedCreate`, and `internal/contracttest/fixture`. No new dependency.  
**Storage**: none new. It uses an isolated suite root and the dedicated T3 base supplied as parameters. Evidence goes to a private path outside the repository, supplied as a parameter.  
**Testing**:
- focused tagged tests (`hostedintegration`, Linux/macOS) for the TTY, the guard and the evidence writer;
- a tagged offline barrier rehearsal against the T3 double;
- the live test `TestHostedLive`, driver-run with Kent's go only.

**Target Platform**: Linux and macOS for TTY and live work. Windows builds are unaffected because everything new is tagged `hostedintegration && (linux || darwin)`.  
**Project Type**: single Go module  
**Performance Goals**: the live run finishes or fails within 15 minutes (NFR-003).  
**Constraints**:
- product at most 20 added Go lines;
- tests and test support at most 280; overall at most 300;
- family budgets: TTY 80, guard/evidence 40, barrier 25, live 95, glue 35;
- pseudo-terminal adapters stay test-only.

**Scale/Scope**: two providers × three checkpoints, plus the changed-payload row and the optional restore. One live run.

## Design

### Private code input · FR-001

- `stty -g` saves the exact terminal mode, `stty -echo` disables echo, and the saved mode is restored on every exit path.
- Signal handling (SIGINT, SIGTERM) and the restore are registered **before** echo is disabled. The read is bounded and cancellation-aware.
- The restore runs on a fresh context, and its result is checked. A non-terminal stdin is refused.
- Code stays in the reader process. It never goes into arguments, the environment, files or IPC.
- The PTY test uses test-only adapters:
  - Linux: `/dev/ptmx`, unlocked with `TIOCSPTLCK`, slave resolved with `TIOCGPTN`.
  - macOS: `posix_openpt`-equivalent ioctls.
- A child process reads a synthetic code on the slave. The parent observes echo-off and then compares the full slave mode after success, read error or EOF, cancellation, SIGINT and SIGTERM. The child is reaped within a deadline.

### Guard and dedicated instance · FR-002, FR-003

The live test proceeds only if all of these hold:
- the build tag;
- `-test.run` equal to `^TestHostedLive$`;
- an explicit opt-in variable;
- not CI;
- a private terminal;
- a typed confirmation.

Otherwise it skips before discovery.

Per the lead ruling of 2026-12-04, it also refuses when:
- the supplied T3 base is the default T3 home (the operator's everyday instance); or
- the runtime record found there was not created by this harness's own setup step.

Setup records the runtime record's identity (device, inode, owner and a digest of its content), and teardown compares against it.

Run parameters: the dedicated base directory; the provider set (default both); the per-provider instance and model; and the restore option.

### Former live loop and barrier design · superseded by lead re-scope ruling 2026-12-04

- **Fixture reuse:** the live test reuses the 4d tagged fixture in the same package. Its bindings (base, origin, provider/model, pairing) are factored so the live run pairs once and seeds a fresh owned reservation per row without re-exchanging a consumed code.
- **Rows:** one table over `claude_code` and `codex` × {`hosted_journal`, write-before-read (`AfterLaunchWrite`), `hosted_reply`}. Each row kills and reaps the worker, reopens from retained identity in a fresh worker, and verifies the original thread with zero messages and runs.
- **Barrier:** the 4d marker/read/kill/reap block is extracted once. At the write-before-read checkpoint, the parent polls exact `Lookup` on an independently authenticated connection, with an attempt ceiling and a deadline shorter than the worker hold, before kill/reap.
- **Offline rehearsal:** the tagged rehearsal runs the same barrier against the T3 double.
- **Changed payload:** the changed-payload row expects `retry_key_reused`, with the launch-write hook armed as a tripwire, so zero launch writes are allowed.

### Restore, teardown and evidence · FR-007–FR-009, NFR-001

- **Optional restore:**
  - snapshot and restore run through the existing path, and local invalidation is verified;
  - Kent revokes the old session and re-pairs at the harness prompt;
  - provider selection works with the new bearer, and the old bearer is refused.
- **Teardown:**
  - delete **only the threads this run created, by recorded ID**, and verify they're absent while authenticated;
  - revoke the session and any unused grant, then verify the credential is rejected while T3 is still reachable;
  - then verify the dedicated instance is stopped and its base is removed, after comparing the setup identity.
  - It never lists and deletes, and never touches another instance.
- **Evidence:** a fixed struct of allowed fields. Every capture, and the serialized evidence, are scanned with the existing scanner against every live secret (the code and both bearer generations) before the first write. Only the symbolic summary enters the mission record.

### Slice 4d records · FR-011

The frozen `hc-launch-lost-reply` title is aligned with its note, and the slice-4b pins are regenerated. The two-CLI-homes race is recorded as a known limit in `docs/design/slice-4-contracts/contract-tests.md`. There is no other contract change and no new interface (`contracts: none`).

## Charter Check

- **P2:** the only contract text change, the title, goes through the pin gates.
- **P6:** evidence uses fixed symbols.
- **P8 and P10:** no new product surface; the harness exercises the existing seams only.
- **P11:** the 4d loopback exception and credential rules hold live (C-002). Kent alone handles credentials (C-001).
- **P12 and P13:** no new dependency.
- **P16:** nothing transitional.

No charter amendment is needed.

| Agent-facing step | Classification | Estimated token cost |
|---|---|---:|
| Run the fixed offline gates and read the counts | Deterministic command | 100–250 |
| Ask for Kent's go in the driver session and read the symbolic live result | Human decision and agent interpretation | 80–160 |
| Kent starts the dedicated T3, signs in, pairs, types the code, and assists teardown | Operator-only steps | 0 agent tokens |

## Implementation Concern Map

### IC-01 — Slice 4d record fixes

- **Purpose:** align the frozen vector title and record the known limit.
- **Relevant requirements:** FR-011
- **Affected surfaces:** `docs/design/slice-4-contracts/vectors/hosted.json`, `docs/design/slice-4-contracts/contract-tests.md`, `internal/contracttest/gates/testdata/slice4b-contract-pins.txt`
- **Sequencing/depends-on:** none
- **Risks:** pin regeneration must change only the affected lines.

### IC-02 — Private input, guard and evidence

- **Purpose:** keep the live run deliberate and the code private, with a public-safe record.
- **Relevant requirements:** FR-001, FR-002, FR-003, FR-009, NFR-001
- **Affected surfaces:** new tagged `cmd/agent-bus/hosted_tty_test.go`, `hosted_tty_linux_test.go`, `hosted_tty_darwin_test.go`, `hosted_live_guard_test.go`
- **Sequencing/depends-on:** none
- **Risks:**
  - echo must be restored under signals;
  - the PTY adapters differ by OS;
  - the dedicated-instance identity check must refuse the default home.

### IC-03 — Barrier, live harness and fixture glue

- **Purpose:** run hosted create live with exact recovery and safe teardown.
- **Historical scope:** checkpoint reopen, commit proof, changed-payload refusal, teardown and boundedness. See the lead re-scope ruling 2026-12-04 for current responsibilities.
- **Affected surfaces:** `cmd/agent-bus/hosted_create_test.go` (factored fixture bindings), new `cmd/agent-bus/hosted_live_test.go` and `hosted_barrier_test.go`
- **Sequencing/depends-on:** IC-02
- **Risks:**
  - the deadline ordering at the barrier;
  - pairing once without consuming the code twice;
  - deleting only recorded threads.

## Project Structure

Planning artifacts: [research.md](research.md), [data-model.md](data-model.md), [quickstart.md](quickstart.md). There's no `contracts/` directory (`meta.json` records `contracts: none`).

### Work packages

| WP | Depends on | Exclusive files and acceptance |
|---|---|---|
| WP01 · Slice 4d record fixes | — | Owns `docs/design/slice-4-contracts/vectors/hosted.json`, `docs/design/slice-4-contracts/contract-tests.md` and `internal/contracttest/gates/testdata/slice4b-contract-pins.txt`. Acceptance: contracttest gates and validate pass, and only the intended pin lines change. |
| WP02 · Private input, guard and evidence | — | Owns `cmd/agent-bus/{hosted_tty_test.go,hosted_tty_linux_test.go,hosted_tty_darwin_test.go,hosted_live_guard_test.go}`. Acceptance: the PTY echo-restore matrix, non-TTY refusal, the guard skip under broad selection, refusal of the default T3 home and of a foreign record, and the evidence canary self-test with four forms, on Linux and macOS. |
| WP03 · Barrier, live harness and glue | WP02 | Owns `cmd/agent-bus/{hosted_create_test.go,hosted_barrier_test.go,hosted_live_test.go}`. Acceptance: the offline barrier rehearsal passes; the 4d managed vectors still pass (142/0/0); the live test is present but skipped without the guard. |

Codex implements and Sonnet reviews, with at most two rounds per WP and a lean slice-end audit (C-005).

## Component size estimates · NFR-002

| Family | Budget | Grounded estimate (fit check) |
|---|---:|---:|
| TTY and PTY tests | 80 | 69–101 |
| Guard, evidence and canary | 40 | 33–45 |
| Barrier rehearsal | 25 | 23–30 |
| Live harness, including restore and dedicated-instance teardown | 95 | 88–114 |
| Fixture glue | 35 | 29–40 |
| **Tests and test support** | **≤ 280** | **242–330** |
| **Product** | **≤ 20** | **0** |

Build to the low end. Any draft over a family budget gets a compression pass before a number goes to the lead.

## Post-plan revision (lead ruling 2026-12-04)

This follows the cross-vendor post-plan review (Codex gpt-6.2-astra) and Claude Sonnet's extra input, and supersedes the Design, Work packages and size sections above where they conflict. It matches the spec's "Post-plan amendments".

1. **Base and instance (D1):**
   - After the go and the interactive guard, the harness creates the base itself: exclusive, 0700, random name, nonce marker, recorded directory identity.
   - The operator starts T3 with `--base-dir` set to that base. The harness witnesses owner ID, PID, start time, origin and environment ID, and a loopback-only listener (the advertised origin alone is not enough).
   - The guard is an allowlist on the marker, and refuses equal, ancestor or descendant relations to `~/.t3`, `T3CODE_HOME` or a linked-worktree `.t3`, by file identity after symlink resolution, plus empty or relative bases.
   - The `userdata` or `dev` variant is pinned.
   - An unexplained record replacement fails closed.
2. **Teardown (D2):** the harness deletes nothing.
   - The operator revokes the session. The harness verifies the old credential is rejected while T3 is reachable.
   - The operator stops T3 and removes the base, and the harness verifies it is gone.
   - Session-revocation verification is armed at exchange.
3. **Inputs (F1):** run parameters add the operator's disposable T3 project ID, the actual model per provider, and the expected provider instance. The worker compares the selected instance with it before launch and refuses ambiguity or a mismatch. Both providers are needed for SC-002.
4. **Suite (F2):**
   - One isolated suite. Pairing is published once with the controller stopped.
   - Then six distinct reservation and attempt identities, each with a fresh wall-clock deadline. Workers use `AcquireHostedFeature` plus `LoadT3Pairing` on the same root. The code is never re-exchanged.
   - The quickstart documents the real-time controller executable and the tagged test executable.
   - The offline rehearsal shows one exchange, six reservations and reload in fresh workers.
5. **Tripwire (F3):**
   - A tagged pre-write hook sits immediately before the sole launch write in `internal/hostedtransport/rpc.go`. When armed, it prevents the write and reports. It's product, within the 20-line cap.
   - It needs an offline positive control, then `retry_key_reused` with zero trips on the same attempt.
   - `AfterLaunchWrite` is kept for the barrier only.
   - T3's `resumed` observation is recorded where available.
6. **Barrier (F4):**
   - The worker hold is a known parameter.
   - Marker receipt, all lookups (one absolute deadline across verify, upgrade and lookup), kill and reap are budgeted with margin.
   - The child must die from the requested signal.
   - The offline rehearsal covers delayed visibility and a late commit.
   - A poll timeout fails the row and enters cleanup verification.
7. **Ledger (F5):** each row is registered with its journal location before its worker starts. Thread identities are read from the durable journal and kept in an owner-only ledger in the harness's private directory.
8. **Lifecycle (F6):**
   - Whole-run `signal.NotifyContext` (INT, TERM, HUP, QUIT).
   - An internal run deadline reserves cleanup verification time before `-test.timeout`, which is about 25 minutes. Every prompt is bounded.
   - The suite root and pairing store live in the harness's 0700 directory.
9. **TTY (F7):**
   - `stty` from an absolute path, with the same open terminal descriptor as stdin. A missing or failing `stty` is refused.
   - Cancellation is registered before the mode change. Disable, read and restore are serialized. Partial input is discarded.
   - The operator's foreground controlling terminal and his typed confirmation that it is private and unrecorded are required. Multiplexers (`TMUX`, `STY`) are refused.
   - The operator runs `t3 pair` in his own private terminal with `--base-dir` and both scopes.
   - PTY test: wait for echo-off before injecting; keep the slave open for mode readback; one Wait owner; bounded kill/reap.
10. **Scanner and evidence (F8):**
    - A package-level scanner over explicit secrets, with synthetic four-form channel tests offline.
    - Live, it scans both codes and both bearers across controller logs and the dedicated T3 captures. An unavailable capture leaves SC-002 pending.
    - The evidence file is newly created, 0600, in a verified private directory. Existing or aliased targets are refused.
11. **Ownership (F9):**
    - WP02 owns the shared scanner and terminal helpers.
    - WP03 owns the worker protocol (in `hosted_create_test.go`, where the sole hook installer stays), the lifecycle, teardown verification, the Linux/macOS CI step selecting the new tagged tests, and a broad-selection negative test with opt-in set.
    - The tripwire hook in `internal/hostedtransport/rpc.go` belongs to WP03.
    - The driver owns the separate Kent-authorized live gate.
    - **Finalized ownership** *(analysis run 1 I1, 2026-12-04)*. WP03 owns the worker, barrier and lifecycle helpers in `hosted_create_test.go` and `hosted_barrier_test.go`, plus the tagged pre-write hook in `internal/hostedtransport/rpc.go`. WP04 owns `hosted_live_test.go` for live composition, teardown verification and the broad-selection negative test, and `.github/workflows/ci.yml` for CI. This supersedes the earlier WP03 allocation above.
12. **Accounts (F10):** the provider CLIs use the operator's real `~/.claude` and `~/.codex`, so the run takes place in his accounts. This goes in the live-run brief.

### Revised work packages

| WP | Depends on | Exclusive files |
|---|---|---|
| WP01 · Slice 4d record fixes | — | `docs/design/slice-4-contracts/vectors/hosted.json`, `docs/design/slice-4-contracts/contract-tests.md`, `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` |
| WP02 · Private input, scanner, guard and evidence | — | `cmd/agent-bus/{hosted_tty_test.go,hosted_tty_linux_test.go,hosted_tty_darwin_test.go,hosted_live_guard_test.go}`, `internal/hostedtransport/t3double/double.go` (scanner extraction only) |
| WP03 · Worker protocol, barrier, live harness and CI | WP02 | `internal/hostedtransport/rpc.go` (tagged pre-write hook only), `cmd/agent-bus/{hosted_create_test.go,hosted_barrier_test.go,hosted_live_test.go}`, `.github/workflows/ci.yml` |

**Finalized four-WP split** *(analysis run 1 I1, 2026-12-04)*. The WP01 and WP02 rows above apply. The following rows supersede the earlier WP03 row.

| WP | Depends on | Exclusive files |
|---|---|---|
| WP03 · Worker protocol, suite, tripwire and offline rehearsal | WP02 | `internal/hostedtransport/rpc.go` (tagged pre-write hook only), `cmd/agent-bus/{hosted_create_test.go,hosted_barrier_test.go}` |
| WP04 · Live rows, teardown verification and CI | WP03 | `cmd/agent-bus/hosted_live_test.go`, `.github/workflows/ci.yml` |

### Size (grounded; lead ruling 2026-12-04)

Grounded by Codex astra against this revision:
- with FR-007: tests 412–573, product 5–8;
- without it: tests 391–543, product 5–8.

The lead deferred FR-007 to Slice 4e.2 and set the caps at **product ≤ 10, tests ≤ 470, overall ≤ 480**. Every safeguard is kept.

| Family | Grounded share (lines) |
|---|---:|
| TTY and PTY | 100–136 |
| Scanner, guard, witness and evidence | 109–153 |
| Barrier and rehearsal | 50–69 |
| Live rows and teardown verification | 47–65 |
| Worker protocol, suite, ledger and lifecycle | 85–120 |
| Pre-write hook (product) | 5–8 |
| CI (YAML) | 4–7 |

Build to the low end, one table per family, with shared 4d helpers. Any draft over its share is compressed before measuring. If the compressed result is still over 470, the per-family numbers go to the lead.

### Superseded: size (pending grounding)

The lead ruled that astra grounds the size per family against this revision.
- If grounded tests ≤ 400, product ≤ 20 and overall ≤ 420, those become the caps.
- Otherwise FR-007 (the optional live restore) moves to Slice 4e.2.
- If it's still over after that, the per-family numbers go to the lead.

### D1 simplification (lead ruling 2026-12-04)

WP02 measured 510 test lines after compression (TTY 182; guard/witness/evidence 328). The lead simplified the guard to match D1, under which the harness deletes nothing. See spec.md, Post-plan amendments, "D1 simplification":
- resolved-path guard on a harness-created, marker-carrying base;
- 4d runtime-record check plus a recorded `environmentId`, with no `lsof` listener witness;
- O_EXCL evidence in a harness-created 0700 directory;
- TTY as measured, plus a partial-input-flush row.

This supersedes the size table above. Caps (final for 4e.1): product <= 10, tests <= 650, overall <= 660. WP02 is re-measured after the simplification; WP03 and WP04 are measured before commit.

### Re-scope (lead ruling 2026-12-04)

The **lead re-scope ruling 2026-12-04** followed a WP03 draft of 351 test lines. This section supersedes the earlier live design, work allocation and estimates. Slice 4d already proves reopen at all three checkpoints against the double pinned to T3 v0.1.11 source. The bus-side reopen code is the same with either server. Slice 4e.1 now verifies real T3 conformance to the double on the paths this harness uses.

- **Live sequence:** after Kent's go in the driver session, use the D1-simplified WP02 guard, base, instance witness and evidence helpers. Kent pairs once at his private TTY. For each of `claude_code` and `codex`, select the expected instance and model, create one thread in the disposable project, run exact Lookup and retry that row's attempt with only the payload changed. Require `retry_key_reused` with zero launch writes. Shape-check each real reply against the corresponding double result and projection. Canary-scan every capture and the serialized evidence before publication.
- **Teardown and lifecycle:** apply D1/D2. Kent handles grant disposition and revocation, then stops T3 and removes the base. Verify server rejection of any issued bearer while the witnessed T3 is reachable, then verify base absence. The harness deletes nothing. Keep whole-run `signal.NotifyContext`, the internal deadline before `-test.timeout` with time reserved for teardown verification, and bounded waits with every child reaped. Keep exact opt-in, CI refusal and the broad-selection negative test.
- **Moves to Slice 4e.2:** live kill/reopen at all three checkpoints, the killable-worker protocol (project/model/expected-instance arguments and hold/marker), the journal-first created-thread ledger, and the commit barrier with its offline delayed-visibility and late-commit rehearsal. Slice 4e.2 owns lost-reply closeout and builds its live checks on this harness. Project, model and expected instance remain harness run parameters used for selection and launch.

| WP | Depends on | Frozen ownership and revised acceptance |
|---|---|---|
| WP03 · Provider sequence, tripwire and lifecycle | WP02 | Owns `internal/hostedtransport/rpc.go` and `cmd/agent-bus/{hosted_create_test.go,hosted_barrier_test.go}`. Keep the tagged hook immediately before the launch write (about six product lines) and its offline positive control. Implement one provider-parametrised helper for select, create, exact Lookup, changed-payload retry with `retry_key_reused` and zero trips, and shape checks against the double's projection. Prove the same sequence offline for both providers with the 4d T3 double/managed fixture. Supply the bounded whole-run lifecycle helper. The frozen `create_intent` for `hosted_barrier_test.go` is unused and no file is created. |
| WP04 · Live composition, teardown verification and CI | WP03 | Owns `cmd/agent-bus/hosted_live_test.go` and `.github/workflows/ci.yml`. Compose `TestHostedLive` from the WP02 guard, base, witness and evidence helpers, Kent's single pairing, the WP03 sequence per provider, canary scanning and teardown verification. Add the focused CI step and the broad-selection negative test. |

Expected test/support additions are **WP03 100–150 lines** and **WP04 50–70 lines**. Mission caps remain **product ≤ 10, tests ≤ 650, overall ≤ 660**. Measure before commit. If WP03 exceeds 150 lines after compression, the driver brings the numbers to the lead.

### Final measured caps (lead pre-ruling 2026-12-04)

WP04 compressed to 109 test lines (Claude Opus 5.5, from a Codex gpt-6.2-sol draft of 166). Final caps: product <= 10, tests <= 700, overall <= 710. Measured: 8 / 699 / 707. See spec.md.

### WP04 security fixes (lead pre-ruling 2026-12-04)

WP04 is 136 test lines after four reviewer-required secrecy and safety fixes (+6, +11, +2, +8; +0 for the deadline anchor). Measured mission: 8 / 726 / 734. See spec.md.

## Change record

2026-12-04, plan created from the confirmed Engineering Alignment. It includes the lead's dedicated-instance correction (FR-002, FR-003 and FR-008 amended in the spec, commit e4bcb761).

2026-12-04, post-plan revision after the cross-vendor review (Codex astra; Sonnet extra input). Lead ruling: D1 harness-created allowlisted base and witnessed instance; D2 no harness deletion; D3 fold F1-F10, then a grounded size.

2026-12-04, lead size ruling: FR-007 deferred to Slice 4e.2; caps product 10, tests 470, overall 480; `t3double/double.go` added to WP02.

The lead re-scope ruling 2026-12-04 limited live acceptance to real T3 reply conformance and changed-payload refusal for both providers, retained operator safeguards and moved checkpoint interruption proof to Slice 4e.2.
