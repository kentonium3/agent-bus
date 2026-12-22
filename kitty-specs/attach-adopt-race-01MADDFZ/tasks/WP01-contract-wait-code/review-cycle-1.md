---
affected_files: []
cycle_number: 1
mission_slug: attach-adopt-race-01MADDFZ
reproduction_command:
reviewed_at: '2026-12-22T04:11:35Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP01
---

# WP01 review, round 1

Reviewer: Codex gpt-6.2-astra, high effort, static read-only review of `d443ae65`. Verdict: changes requested. The four lead-required points are all stated correctly.

## Orchestrator's directions (findings numbered in table order)

1. **Fix.** Add the conversation and intent match to the slice 4a conditions, on both reads (WP03 T010).
2. **Fix.** Add an `allOf` branch for `acknowledgement_unsettled` in the envelope, as `credential_missing` and most codes have: status refused, exact message, exact next-step text. Leave `command` free there; the status schema decides it. Update the embedded copies. Test a wrong status, message and text, including `status: "ok"`.
3. **Fix the text.** The cancelled current intent is handled before the wait (`internal/wake/supervisor.go`, the case before `mintConflict`) and keeps today's behaviour. Say so. Check that no other case ahead of `mintConflict` is contradicted.
4. **Fix both vectors.** Mark the notification stream before the acknowledgement is sent, after the event that shows attach is ready for it.
5. **Declined, except for wording.** The shared envelope enum already holds local-only codes (`handshake_timeout`, `conversation_held`, `channel_answer_stale`), and the generic HTTP error schema accepts them too. `refusal_data.role` is shared in the same way. A separate local enum for this one change would be new machinery. No server route or `op.*` schema changes, so C-001 holds. If the D113 row or your text claims that no HTTP validation changed at all, make it accurate.
6. **Fix.** Start each negative case from a valid control and change one thing. Add the cases Codex names.
7. **Fix the text.** After the pick-up, normal confirmation of the live session applies, including a new challenge when this process displayed no nonce.
8. **Fix the text.** State the restart interval that plan.md accepts, in the plan's terms. If the plan doesn't accept one, stop and tell me instead of inventing it.
9. **Fix.** Assert zero bus requests across the status command in the needs-action vector, with `relay_reset_count` and `relay_assert`. Do the same in the saving vector only if the held replay doesn't make the count ambiguous.
10. **Fix both.** Recovery means replaying that record, by the command or by `enroll advance`. Narrow the saving vector's title to what it shows.

Rerun the saving proof 20 times after moving the mark.

## Codex's report

CHANGES REQUESTED

All four lead-required rules are explicit. A different, already-joined intent requires both its local pending join and its unfinished acknowledgement. The deadline survives expiry and restart until the last unfinished acknowledgement for that intent is gone, subject to replacement by another intent’s wait file. A saved deadline only moves earlier. If B finishes without a session, A retains the deadline saved for their shared intent. [Intent selection](</home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-a/docs/design/slice-1-contracts/surfaces.md:2431>) · [Deadline and replacement rules](</home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-a/docs/design/slice-1-contracts/surfaces.md:2462>)

### Findings

| Severity | File and line | Concrete failure and fix |
|---|---|---|
| High | `docs/design/slice-4a-contracts/surfaces.md:100` | The status predicates check the named attempt’s origin but omit the comparison between its conversation and intent and those in the wait file. A file for A pointing to B’s unfinished attempt on the same origin can therefore direct A to replay B’s command. Require the exact named record to match the requested conversation and file intent on both reads, as WP03 T010 specifies. |
| High | `docs/design/slice-1-contracts/schemas/envelope.schema.json:97` and `docs/design/slice-4a-contracts/schemas/cli/wake.status.response.schema.json:47` | Adding `acknowledgement_unsettled` only to the enum lets a `saving` answer validate with `status: "uncertain"` or incorrect catalogue text. With `status: "ok"`, the schema takes the success branch and skips the wait-data rules entirely. Bind the code to `refused`, its exact message and its next-step text. Update the embedded copies and test each invalid response. |
| High | `docs/design/slice-1-contracts/surfaces.md:2414` | The text includes a `state_conflict` for the cancelled current intent. Existing code handles that reply before `mintConflict` and can start a fresh join immediately at startup. Following D113 literally could instead wait on a retained attempt until expiry. Exempt the existing cancellation path at `internal/wake/supervisor.go:453`. |
| Medium | `docs/design/slice-4-contracts/vectors/wake-wait.json:344` and `docs/design/slice-4a-contracts/vectors/wake-cli.json:1195` | Both vectors mark the notification stream **after** the acknowledgement releases its lock. If the runner pauses there for a second, attach can send its only notice before the mark. The mark skips it and `notifications_exact` times out. First wait for the provider’s instructions binding, then mark the stream, then issue the acknowledgement. The reported 20/20 replay-barrier result covers a later event. |
| Medium | `docs/design/slice-1-contracts/schemas/common.schema.json:1676` and `docs/design/slice-1-contracts/schemas/http/error.schema.json:7` | No HTTP schema file was edited, but HTTP validation changed through shared definitions. An otherwise valid HTTP `wake.status` refusal now accepts `data.role: "attach"`, and the generic HTTP error schema accepts `acknowledgement_unsettled` with null data. Scope the added role to local refusals, keep the local code out of generic HTTP errors, and add negative wire-schema cases for both. |
| Medium | `internal/contracttest/gates/wake_wait_test.go:169` | The ordinary-refusal negative case uses `credential_missing` with the new code’s next-step text. The envelope rejects it even if the `refusal_data` rule is removed. Start from a valid `credential_missing` control and change only `data`. Also test missing `conversation_ref` in status data and invalid version, reference and deadline values in the wait file so removing those rules is observable. |
| Medium | `docs/design/slice-1-contracts/surfaces.md:2445` | “Continues at step 4” skips step 3’s nonce comparison or fresh challenge. A restarted attach that adopts a saved session can still need that challenge before reporting ready. Resume normal live-session confirmation after adoption. |
| Medium | `docs/design/slice-4a-contracts/surfaces.md:106` | “Never reported” omits the restart interval accepted in the plan. A replacement attach can hold the conversation lock before clearing its predecessor’s `waiting` flag. Document that interval so implementers and tests use the ruled guarantee. |
| Medium | `docs/design/slice-4a-contracts/vectors/wake-cli.json:1270` | The needs-action vector claims zero bus requests but ends after checking the CLI response. A status implementation that probes the bus and then returns the expected refusal passes. Reset the relay count after the wait notice and assert zero after status. |
| Low | `docs/design/slice-1-contracts/surfaces.md:2506` and `docs/design/slice-4-contracts/vectors/wake-wait.json:10` | Two claims exceed the behavior they describe. `enroll advance` can also replay the retained record, so say recovery requires replay of that record. The saving vector ends when the replay completes, so narrow its title to that outcome or assert that attach actually adopted the session. |

### Checked without a finding

- Both implementer interpretations agree with the ruled documents. A malformed wait file yields `record_corrupt` with `data.role: "attach"`. At expiry, plan §3 explicitly substitutes the replay command for the general next step in both the terminal notification and stderr. Other `state_conflict` reports keep their existing behavior.
- The exact deadline equality is justified for these fixtures. Attach presents instructions for the scoped intent whose deadline the vector captured, and joining preserves that deadline. The saving vector holds the replay request across the status read and releases it afterward. The corrupt-file vector waits for the handshake before writing the malformed file and has no competing acknowledgement.
- Under `--logical-time`, the domain clock does not advance a second during the lock checks. WP03 and WP04 must measure the **elapsed second** between observations separately from the clock used for intent expiry. The vectors need no sequencing sleep.
- The six-field wait-file shape, catalogue entry, embedded schema copies, golden definitions, delegation, vector lists and changed pins agree. The row/vector gate checks removal of D113 and each vector independently. The active counts are 85 for slice 4 and 36 for slice 4a. The sole CI edit is `passed (84)` to `passed (85)`, and the historical `passed (60)` remains intact.
- Leaving `internal/cli/client.go:300` and `internal/api/longpoll.go:118` alone is correct. They restrict server-side hosted-seat errors. No server route changed, and the contract promises visibility only on the same machine and client profile.

I reviewed `d443ae65` statically. I did not run tests, vectors, Spec Kitty, or agent-bus, contact a bus, or open credentials. The reported 20 runs were not independently reproduced. The expected WP03/WP04 behavior failures did not count against the verdict.

Model identifier available in this session: GPT-6 (Codex)