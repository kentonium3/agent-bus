# Implementation Plan: Seat autostart

**Branch**: `kitty/mission-seat-autostart-01MAK5TT` → `feat/seat-autostart` → PR into `main` | **Date**: 2026-12-24 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-autostart-01MAK5TT/spec.md`

## Summary

Add `agent-bus autostart enable|disable|run` on Linux and macOS, against the frozen slice-6 contracts (`entry-autostart-unit`, `entry-autostart-run`, `entry-autostart-refusals`, and the `autostart.*` and `local/service-unit` schemas). `enable` registers a one-shot native user unit of a new service **kind** `autostart` beside the unchanged controller kind. `run` waits for the bus and then applies the existing shared start decision (`decideStart`, as changed by PR #376) to each autostart seat on this machine. The launcher's existing tmux consent function is wired after terminal dispatch, so a detached seat does not stall at the dev-channels prompt. This is mission C's deferred WP08 (plan AD-6, AD-7), re-planned against `main` b00198d5 (which includes slice 2, PR #376).

## Technical Context

**Language/Version**: Go 1.27.4, standard library only (the repository's toolchain)
**Primary Dependencies**: none new; systemd (`systemctl --user`, `loginctl`), launchd (`launchctl`) and tmux are external product tools already used by the suite
**Storage**: no store change (C-001). The seat's `autostart` field (format 6) is used as is. The autostart unit record is a local file beside the controller records, in the frozen `local/service-unit` shape with `kind`, `argv` and `environment`.
**Testing**: `go test` owner tests per package; the contract runner with the frozen vectors (managed `seat_entry_check` cases and the black-box refusal vector, using the existing `contractclock` candidate for the 5-minute wait); CI-faithful gate runs at `nice -n 19` on Office4; native survival evidence on GitHub-hosted Linux and macOS runners (research R-4)
**Target Platform**: Linux (systemd user manager with lingering) and macOS (launchd user agent). Windows refuses (agent-bus#254).
**Project Type**: single Go module (`github.com/kentonium3/agent-bus`)
**Performance Goals**: endpoint wait ≤ 5 min at 5 s intervals; with the bus up and the consent prompt shown, reconcile ≤ 60 s for 10 seats on the stub provider; at most +30 s per seat with no prompt (NFR-005)
**Constraints**: no store format change; client calls only (no controller store lock, run record or `WaitReady`); one start decision; controller unit outputs byte-for-byte unchanged; admin constants off agent surfaces; no live host install
**Scale/Scope**: about 10 seats per machine; ~630 added non-test Go lines (see size ledger)

## Engineering Alignment (decisions)

Discovery and planning questions are minimised by the lead's instruction (request m-7kb7hldrky9e00x5h8t4tjy296: "work straight through … do not wait on me unless a ruling is really needed"). Decisions below are planner's calls from the frozen contracts, mission C's AD-6/AD-7, and the research in [research.md](research.md); the lead sees them in the plan report and may overrule.

- **AD-1 Service kind.** `internal/service` gains a closed `Kind` (`controller` | `autostart`). `Unit` and `Record` carry it. A record with no `kind`, or `kind: "controller"`, is a controller (slice-6 `surfaces.md`, `service-unit.schema.json`), so every existing controller record, name, rendering and `SameCommand` result is unchanged and pinned by a byte-for-byte ratchet. `argv` and `environment` are accepted only when `kind` is `autostart`; a controller record carrying them stays `record_corrupt`. Controller listing (`List`, `RegisteredBusRoots`, `Lookup`) validates first and then skips autostart records, so `controller status` never misreads one and corrupt records are still reported.
- **AD-2 Autostart unit.** Name `<prefix>autostart-<Sha12(profile)>`, where the profile is the pair of configuration and state homes; argv `[exe, "autostart", "run"]`; environment `XDG_CONFIG_HOME`, `XDG_STATE_HOME`; no `--root`.
  - systemd user unit: `Type=oneshot`, `RemainAfterExit=yes`, `KillMode=process`, `WantedBy=default.target`, `After=network-online.target`. `enable` refuses with `service_unavailable` and `{manager:"systemd", reason:"linger"}` when lingering is off, naming `loginctl enable-linger <user>` (`service.Linger`).
  - launchd user agent: `RunAtLoad=true`, `AbandonProcessGroup=true`, no `KeepAlive`.
  - `enable` is idempotent (`unchanged` when the same unit is registered). `disable` removes only the unit and its record; it never stops a seat. Windows: both refuse `unsupported`, naming #254, before touching any file.
- **AD-3 Run.** `autostart run --json`:
  1. Load the operator profile; no credential → `credential_missing` (exit 2), `data.profile` and the frozen next step.
  2. Poll the bus every 5 s for up to 5 min. Still unreachable → `bus_unreachable` (exit 3), `data: null`. The wait uses an injected sleeper; under the `contractclock` build tag the sleeper advances logical time instead of sleeping (R-7), so the black-box refusal vector finishes inside the runner's 90 s step limit while the production constants stay 5 s and 5 min.
  3. Read seats through `seat.status` menu mode with the operator credential, keep those with `machine` equal to this profile's machine, `autostart` true and state not retired.
  4. For each seat in turn, run the same `planStart` → `seatWrite` chain as `start --seat S` (no `--new`/`--resume`) with two autostart options carried through the chain, including the recursive `freshStart`:
     - **dispatch only**: after a successful dispatch, return without `waitSeat` (manual start still waits);
     - **no fresh start after removal or revocation**: when `seat.start` answers `disposition: "fresh"` and the seat's `session_retirement.cause` is not `rule` (deliberate removal, or a revoked base with a replacement), autostart records nothing and leaves the seat with `session_removed_or_revoked`. A `rule` retirement (past the 7-day window) still starts fresh with `resume_window_expired`. This follows the frozen row (`surfaces.md:623`); manual start keeps #376's behaviour. Confirmed by lead ruling m-8w1j1ta5i5k0pf5lh0z93dm6ga, 2026-12-24.
  5. A small internal result keeps the first evidence reason across the stop and reread (so `completed_dispatch_absent` is reported with the action taken after the reread), the fresh cause and `identity_resumed`. It maps to `{seat, action, reason, identity_resumed}`. A seat's refusal is recorded and the loop continues. Exit 0 with the per-seat list.
  - **Absent process on this boot.** #376's start-side stop is a restart release: a completed launch whose process reads absent is stopped even with an idle or working session, which is left `away` with its claims, then the seat is reread and resumed. Only a bound session whose state is not served stays `evidence_unknown` unless another boot proves the process gone (`start_decision.go:52-62`). This replaces the earlier "no stop with a live session" exception, which #376 superseded.
  - **Questions.** The frozen rows name `session_lost` and `late_launch` questions; these, and `seat questions`, are not on `main` (deferred questions package). Autostart reports the reason per seat; the unit log is the operator's record. No contract edit (lead ruling m-8w1j1ta5i5k0pf5lh0z93dm6ga, 2026-12-24). Follow-up: worker B's seat-questions mission adds the questions.
- **AD-4 Consent (mission C AD-7).** The tmux backend's caller is the launch child (`internal/cli/launch_child.go:118`). After `Terminal.Start` succeeds, the child calls the existing `Terminal.Consent` (`internal/launcher/consent.go`) and returns its outcome in a new `ChildResult` field. The journal decoder (`seat_evidence.go:93`) accepts `consent` (`confirmed` | `not_seen`) and the launcher writes it. A consent failure records `not_seen` and never fails a successful dispatch; the operator-facing `choice_required` stays only for `not_seen`. The attended backend is unchanged. Consent ends as soon as the screen is confirmed (a few seconds); with no prompt it is bounded at 30 s, which NFR-005 allows per seat, so seats are handled one at a time with no concurrency. `entry-consent` moves to `ci:true` and its driver verifies a real dispatch and the persisted journal value; the native tmux CI job runs it without skips (`ci.yml:496`). A test fails if Consent is never called after terminal dispatch.
- **AD-5 Contracts and freeze row D125.** Flip `ci:false` → `true` on the three autostart vectors (and `entry-consent`), drop their "Expected red until WP08." notes and the ignored `next_step/command`, regenerate the slice-4b pins and freeze rows. D125 records exactly these edits; no schema or expected body changes. If a frozen expectation proves wrong against `main` in a way that changes operator behaviour, stop for a lead ruling (C-007).
  - *2026-12-24, lead ruling m-ux88ssooe0zm0akwasxc5gn5ny (option a):* `entry-autostart-refusals` keeps `next_step/command` ignored and also ignores `data/profile`, because the harness runs under non-default homes; a Go test asserts `data.profile: null` under the default profile. The vector's candidate is built with `-tags contractclock`. D125 records both.
- **AD-6 Base.** #376 landed on `main` as b00198d5 (lead, m-scmfafhsfznytufslxnt9ruy8v); the mission branch merged it. All work builds on it.

```mermaid
flowchart TB
  subgraph CLI [internal/cli]
    en[autostart enable/disable] --> inst
    run[autostart run] --> wait[endpoint wait 5s/5min]
    wait --> menu[seat.status menu, filter machine+autostart]
    menu --> dec[planStart / seatWrite — shared with start --seat]
  end
  subgraph Install [internal/install]
    inst[autostart service steps]
  end
  subgraph Service [internal/service]
    kind[Kind controller|autostart] --> rend[Render systemd / launchd]
    kind --> rec[Record kind/argv/env]
  end
  inst --> kind
  dec --> launch[launcher tmux backend] --> consent[Terminal.Consent → journal]
```

## Charter Check

- **P1 Deterministic core / Directive 6:** every seat outcome is a closed action and reason with the exact next command; no readiness inference. Pass.
- **P2 Contracts first:** frozen vectors and schemas exist; this mission enables them. Pass.
- **P3 One writer:** autostart records are written only by `internal/service`; seats only by the server. Pass.
- **P6 Honest results:** unknown evidence leaves the seat; `bus_unreachable` says nothing was checked. Pass.
- **P8 / P10:** one closed kind, not a plugin seam. Pass.
- **P11:** the run uses the operator profile's credential; nothing is logged. Pass.
- **P12:** standard library only. Pass.
- **P16 / P17:** makes the host Python autostart script, its unit and the keystroke helper deletable (about 1,340 lines). Pass.
- **P18 / C-006:** the 5-minute wait, 5-second interval and 7-day window are constants, not on agent surfaces. Pass.
- **Review rule:** build with Fable 5.2; judgment reviews by a different Claude model (Opus 5.5); Codex only for the post-plan high, post-merge high and named security reviews. Pass.
- **Lean rule:** quoted verbatim in reviewer briefs. Pass.

No violations; Complexity Tracking is empty.

## Agent-facing steps and token cost

None. Autostart is operator-only; no agent-facing command, skill text or MCP tool changes.

## Project Structure

### Documentation (this mission)

```
kitty-specs/seat-autostart-01MAK5TT/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── contracts/README.md   # points at the frozen slice-6 contracts
```

### Source Code (repository root)

```
internal/service/        # Kind, names, records, rendering, managers (autostart kind)
internal/install/        # autostart service steps (new autostart*.go), kind-aware shared steps
internal/cli/            # autostart.go (enable/disable/run), autostart_test.go
internal/launcher/       # child.go: ChildResult consent field
internal/cli/launch_child.go, seat_evidence.go  # Consent after terminal dispatch, journal consent field
docs/design/slice-6-contracts/vectors/seat-entry.json, slice-4-contracts/vectors/seat-entry.json
docs/design/slice-1-contracts/freeze.md (D125), internal/contracttest/gates/testdata/*
.github/workflows/ci.yml  # native survival jobs (Linux lingering, macOS launchd)
docs/deployment.md       # rollout and retiring the host script
```

## Size ledger (NFR-004)

| Concern | Non-test Go lines (estimate) |
|---|---|
| Service kind, records, rendering | 180 |
| Install steps, enable/disable CLI | 120 |
| Run: wait, enumerate, map outcomes, dispatch-only and removal options | 220 |
| Consent wiring, child result and journal field | 70 |
| Contract driver hooks, tagged sleeper | 40 |
| **Total** | **630** (allowance 756) |

Deletable host lines: the Python autostart script and keystroke helper, about 1,340 lines, outside this repository.

## Complexity Tracking

None.

## Implementation Concern Map

### IC-01 — Service kind and native autostart unit

- **Purpose**: register, record and remove the one-shot autostart unit without changing any controller behaviour.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004, NFR-001, NFR-002
- **Affected surfaces**: `internal/service/**`, `internal/install/autostart*.go`, `internal/install/controller_service.go`, `internal/install/service_steps.go`, `internal/cli/autostart.go` (enable/disable)
- **Sequencing/depends-on**: none
- **Risks**: a record-reader change could make controller records unreadable; the byte-for-byte ratchet and the `record_corrupt` control guard it. Service-manager teardown could kill seats; `KillMode=process` and `AbandonProcessGroup` plus native survival evidence guard it.

### IC-02 — One-shot reconciliation run

- **Purpose**: wait for the bus, enumerate this machine's autostart seats and apply the shared start decision once per seat.
- **Relevant requirements**: FR-005, FR-006, FR-007, FR-008, FR-011, NFR-003, NFR-005
- **Affected surfaces**: `internal/cli/autostart*.go`; options threaded through `internal/cli/start_decision.go` and `internal/cli/seat_attempt.go` (dispatch only, no fresh start after removal), manual start unchanged
- **Sequencing/depends-on**: none (PR #376 is on `main`)
- **Risks**: a second start implementation (C-002); a stop sent for a live session. One subcase per AD-6 row guards them.

### IC-03 — Detached consent confirmation

- **Purpose**: confirm the dev-channels prompt for tmux-launched seats and record it.
- **Relevant requirements**: FR-009
- **Affected surfaces**: `internal/cli/launch_child.go`, `internal/launcher/child.go` (`ChildResult`), `internal/cli/seat_evidence.go` (journal), `internal/launcher/consent_test.go` driver
- **Sequencing/depends-on**: none (rebases with #376's edits to `seat_attempt.go`)
- **Risks**: a stale or absent screen; covered by the existing consent tests and one test that fails if Consent is never called.

### IC-04 — Contracts, CI, native evidence and rollout

- **Purpose**: enable the frozen vectors in CI, record D125, collect native survival evidence and write the rollout note.
- **Relevant requirements**: FR-010, NFR-002, NFR-003, NFR-004, SC-001, SC-002, SC-003, SC-004
- **Affected surfaces**: vector files, `freeze.md`, gate testdata, `.github/workflows/ci.yml`, `docs/deployment.md`
- **Sequencing/depends-on**: IC-01, IC-02, IC-03
- **Risks**: a GitHub runner that cannot run a user manager; then the evidence is gathered on a scratch VM and recorded, never inferred from unit goldens.

## Post-plan review (2026-12-24)

Codex (`codex exec`, read-only, reasoning high) reviewed spec, plan, research, data model and quickstart against the frozen contracts and `main` b00198d5. Eight findings, all folded:

1. Removed/revoked: #376 starts fresh on a confirmed removal; the frozen autostart row leaves. AD-3 option "no fresh start after removal or revocation"; confirmed by lead ruling m-8w1j1ta5i5k0pf5lh0z93dm6ga, 2026-12-24.
2. The live-session exception was superseded by #376's restart release; AD-3 rewritten.
3. `seatAttempt` always waits for readiness; AD-3 "dispatch only" option.
4. The stop-and-reread loses the reason; AD-3 internal result.
5. Consent path is the launch child, `ChildResult` and the strict journal decoder; AD-4 rewritten, vector driver and native job named.
6. Consent's 30 s bound against NFR-005; NFR-005 revised (per-seat allowance), no concurrency.
7. The contract clock does not advance during a CLI step; AD-3 tagged sleeper.
8. Explicit `kind: "controller"` is valid; AD-1 wording.
