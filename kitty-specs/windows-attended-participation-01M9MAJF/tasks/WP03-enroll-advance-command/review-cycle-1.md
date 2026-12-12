---
affected_files: []
cycle_number: 1
mission_slug: windows-attended-participation-01M9MAJF
reproduction_command:
reviewed_at: '2026-12-12T08:09:16Z'
reviewer_agent: claude:opus:reviewer
wp_id: WP03
---

# WP03 review, round 1 (claude:opus:reviewer, Claude Opus 5.5, 2026-12-12)

Verdict: changes requested, for one likely defect on the normal `--wait` path (R1-1). All else checks out: no lead without `--role lead`, no self-approval, exact digest only and one acknowledgement per run, scope check before any send, no secrets in output, the WP04 call site is marked, the newestIntent tie-break is a consistent lexicographic order at all 8 call sites, dropCancelledJoin drops only same-bearer pending candidates (never a session bearer). Tests, vet, gofmt, size gate (cli 7629/7629) and the three vectors are green.

## R1-1 (likely, fix): a wait that runs out during its last poll returns outcome_unknown or interrupted, not ok

Location: internal/cli/enroll.go, the wait block in EnrollAdvance (`reply, err = c.EnrollJoin(waitCtx, ...)` and `c.enrollPoll(waitCtx, ...)`).

Problem: the polls run under `waitCtx`, which expires at start + S. The loop starts a poll whenever `now + 1s <= deadline`, so the last poll can start with almost no budget left on waitCtx. When waitCtx expires mid-request, `sendWithDial`'s `context.AfterFunc` closes the connection: written > 0 gives `outcome_unknown` (transmitWithHook), written == 0 gives an interrupted refusal. So an ordinary `--wait 30` with no change can end in outcome_unknown or interrupted instead of `ok` with boundary `approval`/`workspace`, and leaves an uncertain session.join attempt in the journal. The chance per expired wait is roughly L/(1+L) for request latency L (each request dials TLS, Close=true), so about 5-25% against a remote bus. Plan row A4 runs `--wait 30` repeatedly, so this will happen in normal use. N3(c) does not catch it: its injected sleeper never lets the real 30 s waitCtx expire.

Fix: bound only the sleep with waitCtx and send the poll with the parent `ctx` (the `now + 1s <= deadline` check already stops new polls after the deadline). Folding a test is optional. If you add one, use a fake sleeper that cancels waitCtx at the last poll and assert `ok`/`approval`.

## R1-2 (plausible, fold cheaply): the restart command is built from this run's flags, not from the ended intent

Location: internal/cli/enroll.go, case "cancelled", "expired", "superseded".

Problem: the command copies `--project/--role/--digest/--wait` from the current invocation. The acknowledgement run is `--digest D` with no scope flags (they are mutually exclusive). So when a lead's intent expires at the acknowledgement boundary, the restart command is `enroll advance --conversation C --digest D`. Rerunning it takes the worker default: it answers the menu as worker (a write), then refuses `acknowledgement_required` on the worker digest. The conversation now has a scoped worker pending entry, and `--role lead` is refused with state_conflict (step 0) until that entry ends. Lead is never taken, but the agent's chosen scope is lost. Carrying `--digest` into a fresh join is also outside the contract text ("rerun enroll advance (a fresh join)").

Fix: build the restart command from `joined.Intent.Scope` when present (`--project P --role R`) plus `--wait` if given, and drop `--digest`. Row (i) then asserts the same command it asserts now.

## Rare, no change needed (known limitations, one line each)

- R1-3: a pinned read that returns a *superseded* intent gives `restart`, but the pending entry is deliberately kept (lead ruling), so a rerun returns `restart` again. The server returns the newest intent for the bearer, so this needs the newest intent itself to be superseded.
- R1-4: if the menu-answer reply is lost, the new scoped entry still carries the menu intent id, so step 4 polls the superseded menu and passes through `choice_required` instead of the scoped re-send. This is WP04 convergence and recovery territory.

## Note (not a finding)

The commit message lists render.go "resolved-path help for usage refusals" as an out-of-map edit. The render.go diff only registers the handler and dispatches renderEnroll. The resolved help command comes from `usage(cmd)` in enroll.go, and works (`agent-bus enroll advance --help`).
