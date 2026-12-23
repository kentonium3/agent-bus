# Research: Mission A follow-ups

All measurements are at `d5e63b37` on Office4 (Linux), 2026-12-21.

## R-01 What a seat with a saved waiting receipt can do today

- **Method**: a throwaway test on the real membership service with test policies. The waiting continuity intent was seeded with `seedWaitingContinuity` (`internal/membership/pinned_read_test.go`), and the role digest was then changed. The test was deleted afterwards.
- **Measured**: acknowledging the saved digest is refused with `choice_required`. `session join` with the gone session's bearer returns `joined`, the same session, `policy: null` and no digest.
- **Decision**: attach continues into its ordinary refresh and rejoin (lead ruling m-a3qrkf5b0k15govxf6j6o92ueq, option A).
- **Rejected**: directing the seat to that read and then an acknowledgement (the read presents nothing to acknowledge); keeping the exit with "restart attach" as the only text (a manual step for no reason).
- **Not verified**: the path end to end through attach. The first test in WP01 covers it.

## R-02 Copies of the warning text

| Where | Copies |
|---|---|
| slice-1 `catalogue.json` | 1 |
| slice-1 `schemas/envelope.schema.json` | 1 |
| slice-1 vectors: `governance-republish` 27, `program-messaging` 10, `store-migrate` 3, `work` 3, `join-workspace` 1 | 44 |
| slice-4a `vectors/wake-notify.json` | 1 |
| `internal/wake/tools.go` (schema mirror) | 1 |
| `internal/wake/testdata/tool-schema-bundles.json` | 22 lines |
| `internal/contracttest/gates/frozen_fields_test.go` | 1 |
| `kitty-specs/seat-lifecycle-defects-01MAAT2P/` (dated record) | not changed |

- The warning is frozen in row D99 and the digest change in D95. The issues cite D98 and D94.
- `acceptReply` rejects a reply whose warning text differs from its own catalogue. `TestReplyWarnings` ("changed message") pins that. The installed Office4 build contains 0 copies of the text.

## R-03 The wake vector's margin

Method: the vector run alone from scratch copies of the contract packages, with a `-tags contractclock` binary and `--logical-time`. "+4 s" lengthens step 6 from 4 s to 8 s to stand in for a slow machine.

| Numbers (failures / step 6 / step 8) | Result | Time |
|---|---|---|
| 4 / 4 / 8 (today) | pass | 14.8 s |
| 4 / 8 / 8 (today, +4 s) | **fail** at `/vectors/4/steps/7`: `notification_deliveries_exclude found` | 10.8 s |
| 7 / 4 / 14 (new) | pass | 20.8 s |
| 7 / 8 / 14 (new, +4 s) | pass | 24.8 s |

- The failing run gives the same step and message as the CI failure in agent-bus#246.
- **Decision**: 7 failures and a 14 s final wait. **Rejected**: a shorter step 6, which weakens the "no hint while failing" half; an assertion keyed on the relay's remaining count, which is new machinery (C-002).
- **Not verified**: the behaviour on a Windows runner. CI on the PR covers it.

## R-04 Post-plan review, round 1

**Reviewer**: Codex CLI 0.171.0, `gpt-6.2-astra`, effort max, read-only sandbox, 2026-12-21, on `6d718bd1`. Source review only; it ran no tests. Verdict: changes required. No blocker. It confirmed the D-1 settlement and bearer reuse, all 71 live copies of the text, and the D-3 arithmetic.

| # | Finding | Disposition |
|---|---|---|
| 1 (major) | A replay inside the continuity poll can still show the digest it carries | **Declined under C-007.** It needs an older bus, a launch awaiting approval, a lost reply and a policy change during recovery, together. A current bus joins directly once approval is given. A pre-D97 bus omits the `expiry` today's client requires on refresh, so the pair is already unsupported. The consequence is one refused acknowledgement, not data loss or a security failure. The invariant in data-model.md now claims only what the change delivers. |
| 2 | An empty return can strand a listener that looks alive | Folded: plan D-1 and tests; SC-001 wording |
| 3 | Two tests miss their outcome | Folded: live wait after a saved one, and a real reminder delivery |
| 4 | The invariant conflicts with the restored-digest rule | Folded: FR-003 and data-model.md |
| 5 | A malformed receipt retries before the listener's check | Folded: data-model.md. Behaviour unchanged |
| 6 | The warning-command test could pass without a stale scope | Folded |
| 7 | The old `+4 s` failure is timing-dependent | Folded: SC-003, plan and quickstart |

### Round 2 (last)

Same model, effort and sandbox, 2026-12-21, on `f31fc502`. It agreed with declining finding 1 and confirmed that 2 to 6 were folded in. Four minor findings, all folded, all wording: the user story still used the timing-dependent failure; the Directive 6 table left out the acknowledge step; the plan overstated the cost of a filled-in command; this file cited a wrong revision. Its verdict was changes required; these are the changes. No blocker remains, so there is no third round (C-007).

**Note, 2026-12-21** (m-z034cd3iyiuf79fvqgpumhjeag): R-02, and the findings above on the warning text, no longer apply to this mission. agent-bus#248 moved to the "D6 foundations" mission.
