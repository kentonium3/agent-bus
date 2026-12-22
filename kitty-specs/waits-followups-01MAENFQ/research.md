# Research: Declared waits follow-ups (#301)

Source: the triage of #301 against main `063f615a` (see spec Input) and a re-read of the code during planning on 2026-12-22. Context-only reference: this mission works issue #301.

## R-1 Where a renewal is charged (item 4)

- **Finding**: `renewWait` (`internal/manager/waits.go` ~:612-637) increments `Renewals` for every session renewal whose deadline passes `waitDeadline`, including one equal to or earlier than the stored deadline.
- **Decision**: check "not extending" after the format and in-the-future checks and before the budget and cap rules; session only.
- **Rationale**: the lead ruling makes a non-extending renewal uncharged without condition; checking before the cap avoids refusing a session renewal that only restates an operator-set deadline; checking after the future test keeps D108 point (9).
- **Alternatives considered**: refuse a non-extending renewal (rejected: new refusal, contract change); charge only when the budget remains (rejected: still spends the budget on a no-op).

## R-2 What a replay rechecks today (item 5)

- **Finding**: `replayDeclare` calls `authorizeDeclare`, which runs `authorizeWaitSubject`: for a request it calls `Requests.Holder` and refuses `state_conflict` when the request is not leased; for a commitment it refuses `state_conflict` when the commitment is not `active`. The awaited-event checks already only produce `ended`, which `replayDeclare` discards. The comment at ~:256 says "a replay rechecks authority alone"; D108 point (3) says a replay "is not checked" for the ended awaited event.
- **Decision**: an authority-only check for replay: `waitCaller`, subject in the caller's project, and `waitOwnerOrLead` for a session on a commitment subject. No lease, state or awaited lookup.
- **Rationale**: matches D108 and the code comment; a replay has no new effect, so returning the saved receipt to a caller who still holds authority is safe.
- **Amended 2026-12-22 (post-plan review finding 1, lead ruling option A):** the request lease is authority (frozen step `waits.json` ~:3571, slice-1 `surfaces.md` ~:1715), so replay keeps the `Holder` lease check. Only the commitment `active` check and the awaited-ended check are skipped on replay.
- **Alternatives considered**: a `replay` flag threaded through `authorizeDeclare` (triage suggestion; rejected as the larger diff, but acceptable if the implementer finds it smaller).

## R-3 Refusal data type (item 24)

- **Finding**: `waitDeadline` returns `deadline_too_far` with `map[string]string` data; `refuseMember` refusals may also carry map data, so the type test is incidental. Today a malformed deadline avoids the command only because the parsed time is zero.
- **Decision**: compare `reason == "deadline_too_far"`.

## R-4 `membership.Service.Current` (item 27)

- **Finding**: the only caller is `internal/membership/wiring_test.go:104`; no interface declares a `Current(tx, sessionID) (bool, error)` method on main (`Policies.Current` is a different method on a different type).
- **Decision**: delete; move the test to `EffectiveStanding`.

## R-5 Docs (items 14, 15, 6, 7, 13)

- `internal/cli/help.go` has no retry-key line for wait commands; `docs/collaboration.md:65` explains retry keys and `--attempt` generally. Add one line in each.
- `docs/collaboration.md:191` shows `agent-bus event report --ref R`; add `--conversation C`.
- The limits paragraph is at `docs/collaboration.md:198`; add the three known-limit lines there.
- `wait.list` is a pure read (`PureRead: true`), which renews no session (slice-1 `surfaces.md`, lease renewal), so the item 6 line is accurate.

## R-6 Scoping test (item 21)

- `claude.md` and `codex.md` name no wait or report commands today; `docs/collaboration.md` uses `C` rather than `<C>` and names operator forms without `--conversation` on purpose (`wait list --kind operator`). The widened test needs per-file placeholders and an explicit exemption list.

## R-7 Coverage fixtures (items 17, 19, 20)

- `wait-end.json` (setup `team`) already builds an open lease and work-assign steps, so items 17 and 20's operator declare are expected to be cheap. Stale and departed sessions need a leave or stale-acknowledgement step in the same vector.
- Item 19's seated lead exists in slice-4 setup `seated` (`roster-commitments`); slice-4 vector contents are pinned by the slice-4 gate (`--require-zero-exclusions`), so this step is the one most likely to be dropped under C-006.

## R-8 Mission B

- B is `feat/seat-lifecycle-resume`, not merged on 2026-12-22. Items 18 and 23 and known limits 1, 2, 3 and 8 touch `internal/messaging/inactive.go`, lease release or `messaging/api.go`, which B may change. They go in the last WP, after B merges into `main` and the mission branch takes `main`.
