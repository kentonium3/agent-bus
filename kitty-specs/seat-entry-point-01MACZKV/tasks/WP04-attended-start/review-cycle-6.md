---
affected_files: []
cycle_number: 6
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-22T07:07:07Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

# WP04 reopened for round 5 — lead ruling m-cdnmnexhm7cz8gz4jvxq240eui (2026-12-22)

Source: Codex gpt-6.2-astra (high), a read-only review of the lane-d → lane-e merge (6e350bfa), 2026-12-22. The findings are defects in WP04's own code that the merge with mission B's format 5 exposed.

Round 5 scope: findings 1 (WP04's side: refuse an implicit start when session history is unknown; WP05 serves the projection), 2, 3 (ci.yml vector-index pin; derive the slice-4 count from the index if small, otherwise 91), 4, 5, 6, 7, 8 and 9. Each high fix (1, 2, 4) gets a test that fails first; 4 is proven on macOS CI. One build (Fable 5.2) and one review (Codex high plus reviewer-renata on Opus 5.5); no sixth round without a ruling.

-----

VERDICT: CHANGES REQUIRED

1. **High — An implicit start can replace a previously joined conversation.** WP04 treats an empty `session_state` as `never_joined`. The staged `seat.status` handler omits that field entirely, so a released, previously joined seat looks identical to a new seat. The CLI sends `mode=new`, and the server generates a fresh conversation. Distinguish an omitted field from an explicit `null`. Until WP05 supplies the projection, refuse an implicit start when session history is unknown. Test with the actual status response for a released seat. [start_decision.go:53](./internal/cli/start_decision.go#L53) · [seats.go:113](./internal/membership/seats.go#L113) · [seat_start.go:128](./internal/membership/seat_start.go#L128)

2. **High — A settled attended attempt can reserve the seat again.** A successful dispatch retains `attempt.Dispatch`. Its presence makes `replayOnly` false on a later `start --attempt`, so a lost reply can rewrite `settled` to `unknown`. With a different operator credential, the receipt scope also changes. The retry can reserve the vacant seat, then skip dispatch because the old dispatch marker exists. Determine receipt-only replay from the attended target and settled state independently of the marker. Test a genuinely dispatched, settled attempt against both a lost reply and a missing receipt. [seat_attempt.go:144](./internal/cli/seat_attempt.go#L144) · [seat_start.go:41](./internal/membership/seat_start.go#L41)

3. **High — Two Slice 4 CI pins disagree with the staged vectors.** There are **91 active vectors** and 18 parked. The candidate gate requires `passed (86)`. Separately, B’s insertion moved `sr-claim-paused` to `/vectors/9/steps/2`, while CI still requires `/vectors/8/steps/2`; index 8 now belongs to `sr-remove-busy-seat`. Either assertion fails an otherwise green run. Update both candidate assertions and the documented count. The historical `passed (60)` pin is correct. [ci.yml:416](./.github/workflows/ci.yml#L416) · [ci.yml:433](./.github/workflows/ci.yml#L433)

4. **High — The newly active `entry-process` vector fails on macOS.** Its required `reboot` case calls `t.Skip` whenever `Rebooted("another-boot")` is false. Darwin always takes that branch, and the vector driver explicitly rejects a skipped named case. A Darwin cross-build cannot detect this. Make the named case exercise the contracted reboot evidence on macOS, or reconcile the platform-specific expectation in the vector and test together. [attended_start_test.go:371](./internal/cli/attended_start_test.go#L371) · [process_identity_darwin.go:11](./internal/launcher/process_identity_darwin.go#L11) · [hosted.go:539](./internal/contracttest/run/hosted.go#L539)

5. **Medium — Retirement matching can replace the wrong recovery command.** `sessionRetired` uses `||`, so bare `not_member`, including B’s `left` case, counts as retirement. The positive test also fabricates `seat.start/not_member`, while B defines this refusal at `session.join`. Require both `not_member` **and** `data.reason == "session_retired"`, and exercise the join refusal where it is actually observed. Preserve other refusals and their `next_step`. The matched retirement branch itself does leave the seat and return the questions command. [start_decision.go:224](./internal/cli/start_decision.go#L224) · [start_decision_test.go:125](./internal/cli/start_decision_test.go#L125)

6. **Medium — The CLI loses the live-adoption refusal.** A vacant seat with an `idle` or `working` session falls through to resume. If the server returns the contracted `session_live`, the CLI’s response-code list rejects it, and the keyed write path can report `outcome_unknown` instead of the close-provider instruction. Handle live adoption in the decision, accept `session_live` in the decoder, and test the same seat before and after it becomes `away`. [start_decision.go:56](./internal/cli/start_decision.go#L56) · [client.go:169](./internal/cli/client.go#L169) · [attempts.go:474](./internal/cli/attempts.go#L474)

7. **Medium — A correctly pinned resume can invalidate its own pin.** When an attended launch has completed and its process is absent, the decision sends a pinned stop and rereads the seat. The second pass checks the original launch pin against the now-vacant seat, returns `state_conflict`, and never resumes. Carry the successful release into a conditional restart that still refuses an intervening replacement. Cover both outcomes. [start_decision.go:121](./internal/cli/start_decision.go#L121) · [start_decision.go:143](./internal/cli/start_decision.go#L143)

8. **Medium — The local journal reader and writer disagree with the frozen schema.** The reader accepts mixed attended/terminal targets and terminal targets missing `account` or `switch_program`, then uses them as process evidence. The terminal writer can also publish a completed journal without the required `boot_id` when `BootID()` returns empty. Enforce the two closed target shapes on read and obtain a nonempty boot ID before terminal dispatch. Retain the documented legacy-journal read behavior. [seat_evidence.go:78](./internal/cli/seat_evidence.go#L78) · [seat_attempt.go:432](./internal/cli/seat_attempt.go#L432) · [launch-dispatch-journal.schema.json:198](./docs/design/slice-4-contracts/schemas/local/launch-dispatch-journal.schema.json#L198)

9. **Medium — The two newly active candidate checks can pass without exercising the candidate binary.** The driver supplies `AGENT_BUS_SEAT_CANDIDATE`, but the owning tests call the package’s `Main` or internal helpers directly. A broken `--bin` candidate can therefore receive passing results for `entry-process` and `entry-terminal-required`. Exercise the supplied executable in the candidate checks and verify that a candidate lacking the behavior fails. [seat_entry.go:56](./internal/contracttest/run/seat_entry.go#L56) · [attended_start_test.go:131](./internal/cli/attended_start_test.go#L131)

**Verified**

- A populated `away` selects resume. An ordinary `session_expired` reply retains its join command. WP04 has no switch over `away_hold` or `session_away`. The retirement-cause and `returned_at` fields introduce no additional WP04 enum mismatch.
- Journals, proofs and attempts are profile-local files. I found no additional controller-store family or format-6 migration needed for WP04 beyond the acknowledged WP05 seat-shape split.
- The affected caps equal the measured counts: CLI **8,561**, launcher **1,116**, storage **3,795**, membership **5,564**, contract **1,441**, and governance **1,420**. The WP04 increases of 507 CLI lines and 316 launcher lines match their comments. All 74 CLI command rows match in order, and the 114 pending registry IDs match the reason histogram.
- I checked the staged merge against both parents, confirmed both D110 amendments survived, and found no unmerged index entries. `git diff --cached --check` passed. This was a read-only review. The build, vet, cross-build, Go test and hygiene results are the ones you supplied.