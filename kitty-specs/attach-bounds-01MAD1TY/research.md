# Research: attach-bounds-01MAD1TY

All citations are relative to the repository root at mission base `d5e63b37`.

## R-1 Where the handshake wait is

- **Decision**: Bound the wait in the supervisor-start select in `attachWithTiming`.
- **Rationale**: `internal/wake/attach.go:107-116` waits on `peer.ready`. That channel closes only when `notifications/initialized` arrives (`internal/wake/mcp.go:111-115`), or on `ctx.Done()`. There is no other place where attach waits for the handshake. The exit path after `result` (attach.go:121-142) already closes stdin, waits for the workers and bounds the writer, and the deferred `release()` frees the lock.
- **Alternatives considered**: a deadline in `peer.read`. Rejected: the reader blocks in `ReadSlice` and can't watch a timer without a second goroutine. The select already has the shape.

## R-2 Bound start point

- **Decision**: Start the 60 s when attach holds the conversation lock, pending the lead's confirmation (decision DM-01MAD28TF4TY0J2W4HGQBNYFXH).
- **Rationale**: One timer, no reader-to-supervisor signal. It also covers a provider that never sends `initialize`, which the spec's edge cases left out. A dated addition to the spec records the widening.
- **Alternatives considered**: start at the `initialize` answer. Rejected as extra plumbing for no practical difference: Claude Code sends `initialize` at once.

## R-3 Catalogue codes (reuse check, lead ruling (c))

The catalogue is `docs/design/slice-1-contracts/catalogue.json`.

| Outcome | Existing candidates checked | Decision |
|---|---|---|
| Not consumed | `channel_not_ready` (:658): "The agent's channel is not ready to receive." / "Start the agent session with its channel, then retry." | **Reuse.** No listener, or a listener not yet live, means the channel is not ready to receive. Its next step is the right action. It is currently delegated to slice-4 for coverage. A slice-1 vector now covers it too. |
| Stale | `approval_stale` (install plans), `acknowledgement_stale` (a governance warning) | **New `channel_answer_stale`.** Neither code means a compared, non-matching channel answer. |
| Handshake bound | No timeout or handshake code exists. `could_not_check`, `outcome_unknown` and `bus_unreachable` all concern the bus. `channel_not_ready` means a bus-recorded seat readiness (HTTP 409). | **New `handshake_timeout`.** |
| Already confirmed | – | **No code.** Exit 0 with one fixed stderr note (lead ruling (b)). |

A new code must appear in each of these places (map from commit 4aec8aed, which added `conversation_held`):
- the Go constant (`internal/contract/codes.go`);
- the startup check list (`internal/contract/catalogue.go:39-41`);
- the catalogue row;
- the envelope enum (`schemas/envelope.schema.json:32-97`);
- `TestCatalogueCodes` (`internal/contract/codes_test.go:9-20`);
- the count of 63 in `internal/schemacheck/check_test.go:415`;
- the MCP mirror `internal/wake/testdata/tool-schema-bundles.json`, which is hand-edited;
- the slice4b pins;
- the `internal/buildgate/gates_test.go` budgets;
- vector coverage (`internal/contracttest/validate/coverage.go:64-67`).

Local-only codes do not go in `internal/api/observe.go`, `internal/cli/client.go` or `internal/status/counters.go`; neither did `conversation_held`.

## R-4 Answer-result handoff

- **Decision**:
  - The listener writes `<C>.result` (outcome and SHA-256 fingerprint) under the existing channel lock.
  - The writer clears it before writing its answer, then polls for up to 2 s.
- **Rationale**:
  - The handle lives only in the listener's memory (`surfaces.md` step 3), so the listener must report.
  - A fingerprint lets the writer tell its own result from a result for another writer's answer. That covers the overwrite race without a separate outcome (C-004).
  - The listener checks every `second/4` (`supervisor.go`, ticker in `live`), so 2 s gives a live listener about 8 checks.
- **Alternatives considered**:
  - The writer waits for the answer file to disappear, with no result file. Rejected: it can't tell accepted from stale, which is the point of #234.
  - A socket to the listener. Rejected: new machinery (lean rule).

## R-5 Vector harness limits

- The fake provider always sends `notifications/initialized` after a good initialize result (`internal/contracttest/fakeprovider/mcp.go:41-64`). Its modes are `""`, `consented`, `declined` and `consent_pending` (`run/provider.go:217`). The plan adds the mode `initialize_only`.
- A vector `cli` step can run bare `agent-bus attach` and assert `stderr_code`; `attach-duplicate-refused` step 8 does this.
- No slice-1 vector runs `attach --channel-nonce` as a `cli` step. The harness runs it only in `echoProviderNonce` (`run/terminal.go:966-974`), which asserts exit 0 after a matching answer. That stays true.
- Logical time (`-tags contractclock`) scales the bus clock, not attach's `second`. The handshake vector therefore waits a real 60 s.

## R-6 Skill text

- `internal/install/skills/agent-bus/claude.md:14` holds the current newest-prompt rule. It includes "check wake status … answer the newest prompt once more".
- The phrase test is `internal/cli/agent_instructions_test.go:65-75`. Skill files carry no hash pin.

## R-7 spec-kitty build used

- pipx install of the `spec-kitty-cli` wheel from the open-kitty package index, installed 2026-12-17 00:03 local time.
- The wheel carries no commit id. The displayed version (4.0.0rc9) does not identify the build.

## R-8 Post-plan review (2026-12-21) and what it supersedes

Reviewer: Codex CLI 0.179.0, gpt-6.2-astra, xhigh effort, read-only. Verdict: REVISE, with 6 blockers and 6 notes. All were accepted. Rulings are the lead's (m-fcb6wk663jb57mu3tbj25gv917).

| # | Finding | Disposition |
|---|---|---|
| 1 | A shared result file loses or misattributes results between writers | Per-submission receipt; take, compare and publish in one lock scope. **Supersedes R-4's result file and fingerprint.** The id sits in its own file, so the answer file's format, and an older running listener, are unaffected. |
| 2 | `channel_not_ready` misdiagnoses a live listener | New `channel_answer_not_consumed`. **Supersedes R-3's reuse decision** (lead ruling). |
| 3 | The timeout vector can't observe the provider-owned attach | Direct cli step with `stdin_hold`, plus a scaled Go subprocess test. **Supersedes R-5's `initialize_only` mode.** NFR-004 exempts the vector. |
| 4 | The production MCP schema `internal/wake/tools.go:568` was missing from the code checklist | Added; the code count is 66. |
| 5 | Existing tests require silence for the changed outcomes | Listed in IC-02 with what they must keep asserting. |
| 6 | "Stale means a newer prompt exists" is false and can repeat the loop | Conditional next step; "stop and report it" (lead ruling). |
| 7 | Ordering of stdin close, handshake and timeout | One arbiter; the diagnostic prints only when the timeout wins. |
| 8 | `stdin.Close()` has no bound of its own | Subprocess test with a held pipe on three platforms. |
| 9 | Checks don't run in every listener state | States added to the data model. |
| 10 | Lock waits aren't bounded | One deadline and `LockWithin`. |
| 11 | SHA-256 fingerprint acceptable | Moot: nothing derived from the handle is stored. The NFR-003 tests are kept. |
| 12 | Requirements without owners | Assigned in the concern map. |

## R-9 Post-plan review, round 2 (2026-12-21)

Same reviewer and settings, against d0294aa. Verdict: REVISE, with one blocker. Findings 2 to 9, 11 and 12 are resolved, and 10 is reduced to a note. Directive 6 and NFR-003 pass at design level.

| Finding | Disposition |
|---|---|
| BLOCKER: a writer that dies between its nonce and submission writes can leave its answer beside another writer's id, which then gets a false `accepted` | Fixed as prescribed: remove the old id first, stop if that fails, publish the new id last. Governance follows the same order. Tests cover a failure after each step. |
| NOTE: a negative remaining time makes the last lock wait block for ever | Clamped to zero, with a defined return when the lock is held. |
| NOTE: "nobody took the answer" overclaims for an older listener | Reworded to "no comparison was reported". |
| NOTE: running the printed command is execution, not judgment | Relabelled in the Directive 6 table. |
| NOTE: check listener logs in the raw-challenge test | Added to IC-02. |

Reviews are capped at two rounds per checkpoint (charter, lean rule), so this fix goes to the lead for a decision rather than to a third round.
