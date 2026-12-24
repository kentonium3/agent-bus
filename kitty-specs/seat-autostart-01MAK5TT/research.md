# Research: Seat autostart

Read-only survey of `main` (d72f2455, then b00198d5 with PR #376), 2026-12-24. File references are to the repository root.

## R-1 Service code is controller-only

- Decision: add a closed `Kind` to `internal/service` (`Unit`, `Record`, `UnitName`, `recordName`/`valid`, `Render`, `SameCommand`); a record with no `kind` is a controller.
- Rationale: names (`name.go:19-24`), templates (`render.go:43-85`, hard-coded `controller run --root`), records (`record.go:22-110`, `RejectUnknownMembers`) and `SameCommand` (`manager.go:56`) all assume the controller. The frozen `local/service-unit.schema.json` already defines optional `kind`, with `argv` and `environment` required for autostart and the name pattern `autostart-<12hex>`.
- Alternatives: a separate autostart package duplicating managers (rejected: two writers of unit files, P3/P8); a generic plugin seam (rejected: P10, only two kinds).
- Risk: a naive autostart record would make controller listing report `record_corrupt`; controller listing must skip `kind: autostart`.

## R-2 Lingering check exists

- Decision: reuse `service.Linger()` (`internal/service/linger.go:25`), which returns `{Enabled, Command: "loginctl enable-linger <user>"}` on Linux.
- Alternatives: none needed.

## R-3 Start decision and outcomes

- Decision: autostart calls the same `planStart` → `seatWrite` chain as `start --seat` (`internal/cli/start_decision.go`, `seat_attempt.go`), after #376.
- Findings: `decideStart(view, dispatch, process, rebooted)` yields new, resume, leave or stop with reasons held, process_alive, completed_dispatch_absent, evidence_unknown, never_joined, session_resumable. #376 adds the start-side stop (`release:"restart"`, session left `away`), server-driven `disposition:"fresh"` past the 7-day window (`freshStart`, fenced by `expected_conversation`) and `refusedResume`. The autostart reasons `resume_window_expired` and `session_removed_or_revoked` map from those two outcomes.
- Alternatives: re-implementing the table inside autostart (rejected: C-002).

## R-4 Native survival evidence without a live host

- Decision: collect Linux (systemd user manager with lingering) and macOS (launchd user agent) survival observations on GitHub-hosted runners in a CI job, plus a scratch-host rehearsal if a runner cannot host a user manager.
- Rationale: C-005 forbids touching the live host; workers may not change systemd units on Office4. GitHub Ubuntu runners have systemd and passwordless sudo for `loginctl enable-linger`; macOS runners have a GUI login session for `launchctl bootstrap gui/<uid>`.
- Alternatives: unit goldens only (rejected: they cannot prove `KillMode=process`/`AbandonProcessGroup` survival).

## R-5 Enumerating this machine's seats

- Decision: `seat.status` menu mode with the operator credential (`internal/membership/seats.go:463-494`) returns every non-retired seat with `machine`, `autostart`, `session_state` and `session_retirement`; filter client-side on the profile's machine.
- Alternatives: a new `seat list` (WP10, deferred; not needed).

## R-6 Consent

- Decision: wire the existing `Terminal.Consent` (`internal/launcher/consent.go:42`) after terminal dispatch and record the journal `consent` value.
- Findings: Consent has no non-test caller on `main`, including after #376. Today the operator gets a `choice_required` naming the prompt (`seat_attempt.go`, `consentCommand` in `seat_evidence.go`). `entry-consent` is `ci:false`.

## R-7 Endpoint wait in the black-box vector

- Decision: the wait takes an injected sleeper. Under the `contractclock` build tag it advances logical time by 5 s per poll instead of sleeping, so `entry-autostart-refusals` reaches `bus_unreachable` inside the runner's 90 s CLI step limit (`internal/contracttest/run/cli.go:167`).
- Rationale (post-plan review, finding 7): the runner advances the contract clock only between steps (`run.go:503`), and `Wire.Now` only reads it (`clock.go:52`), so the existing clock cannot advance during one CLI step.
- Alternatives: a test-only environment variable for the wait (rejected: an admin constant on a surface, C-006); a 5-minute vector (rejected: over the step limit).

## R-8 CI enablement and freeze rows

- Findings: setting `ci:true` makes the `vectors-slice6` job (`.github/workflows/ci.yml`, `--select all-ci --require-zero-gaps`) run a vector. Pins in `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` regenerate with `-update-slice4b-pins`; freeze rows regenerate with `-update-freeze-rows`. The three autostart ids are already frozen. The next free freeze row is D125.

## R-9 Contracts vs main

- No disagreement that changes operator behaviour. Two gaps are implementation, not contract: consent is not automated (R-6), and before #376 a live bound session with an absent process was left rather than stopped; #376 settled that with the lead ruling m-rmfn07trkg87jtos3naq4np1sl.
