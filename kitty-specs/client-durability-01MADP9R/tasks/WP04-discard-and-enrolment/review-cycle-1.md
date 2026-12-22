---
affected_files: []
cycle_number: 1
mission_slug: client-durability-01MADP9R
reproduction_command:
reviewed_at: '2026-12-22T04:47:54Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

# WP04 review, round 1: changes needed

Reviewers, 2026-12-22, on a00f5a7e..1314cd2f, each without seeing the other's result:
- Codex gpt-6.2-astra (high): REJECT. Its report is below.
- reviewer-renata on Claude Opus 5.6: APPROVE, with one gap it proved by test and recommended to fix. Its report is summarised here.

The orchestrator (Claude Opus 5.6) decided what to fix, under the lean rule.

| Finding | Decision |
|---|---|
| Codex A2, Opus N1. After a menu join, a discarded poll takes the only entry that names the waiting intent, because the old menu entry has the same credential. Opus: the acknowledgement then ends with `credential_missing` | **Fix.** Another entry counts as another place only if it has the same intent as well. AD-10, the contract and D115 had the same gap and are corrected |
| Codex A1. After a store clean-up that failed, a new join can reuse a marked record's entry if the entry has an intent | **Not changed.** For a waiting join it is the entry that a finished discard keeps on purpose, with the credential the bus already holds for that intent. If another entry has the same intent and credential, both lead to the same join. An entry without an intent is swept, and if the attempts folder can't be flushed, the new join can't save its own record and sends nothing |
| Codex B7. A stale tool, and handover in a race after its scan, finish the clean-up of a marked record instead of leaving it | **Accepted.** Nothing is sent, and the clean-up is what the discard asked for |
| Codex B7. `seatWrite` doesn't check for a marked record | **Accepted.** No command can mark a seat record |
| Codex B10. The final-flush row passes even if the flush is never tried | **Fix**: check that the injected failure happened |
| Codex B10. The setup shared with PR #286's enrolment tests prints a whole reply on failure | **Fix**: print the exit code only |
| Codex B11. The recovered-receipt table crosses two failures with two codes | **Fix**: two rows, one per failure, with `ok` for one and `unchanged` for the other |
| Opus N2. Two clauses of the keep rule have no test | The fix covers the second. The stored-session clause stays untested: correct by reading, rare |
| Opus N3, Codex B6. A pinned poll can return `not_member` | **Accepted.** Both found no way to reach it in an uninterrupted join, poll or rotation, and it sends nothing |

---

# Codex report

WP04 needs changes. A fresh join can reuse a marked record’s credential after cleanup fails. Separately, a successful discard can remove the only local entry that names a waiting intent, even though an obsolete menu entry still holds the same credential. The two existing discard tests exercise those states separately and miss their combination.

### A. Findings from the plan review

| # | Verdict | Failure sequence, test evidence, and smallest fix |
|---|---|---|
| 1 | **BLOCKER · plausible · partially fixed** | A poll inherits an intent, loses its reply, and is marked `discarded`. Store cleanup fails. After restart, the sweep leaves the entry because it has an intent. A fresh matching join copies its bearer and intent **before** checking whether the old record is gone. It can then send that bearer’s hash under a new retry key. Even a no-intent entry can survive selection if the sweep cannot confirm the attempts directory. `TestMarkedRecordIsNeverSent/later join` covers only a no-intent entry with a successful flush. Check the marker before adopting a candidate. If the marked entry is the only one a waiting intent can use, leave it available for acknowledgement and require the unfinished discard to complete before a fresh join adopts it. Extend the existing test with the failed-cleanup state. [secrets.go:77](internal/cli/secrets.go#L77) · [secrets.go:275](internal/cli/secrets.go#L275) · [recovery_test.go:564](internal/cli/recovery_test.go#L564) |
| 2 | **BLOCKER · likely on this discard path · partially fixed** | A menu has intent **M**. A successful scoped choice creates **S**, superseding **M** on the bus. The local menu and scoped entries can coexist with the same bearer. A poll of **S** takes over its entry and loses its reply. Discard sees the bearer on **M** and deletes the only entry naming **S**. Restart selects **M**, and acknowledgement of **S** fails locally because it requires an exact intent match. The credential bytes survive, but their association with the live join is lost. `TestDiscardKeepsWaitingJoinEntry` has no menu. `TestDiscardDropsScopedChoiceAndKeepsMenu` loses the *choice* reply, while both local entries still name **M**. Count another pending entry as a substitute only when it preserves the same conversation, intent, and bearer. Extend the waiting-poll test to start with a successful choice returning a distinct intent ID. The installed-session exception can stay. [recovery.go:229](internal/cli/recovery.go#L229) · [secrets.go:351](internal/cli/secrets.go#L351) · [bearers.go:215](internal/cli/bearers.go#L215) · [membership/join.go:342](internal/membership/join.go#L342) · [recovery_test.go:606](internal/cli/recovery_test.go#L606) · [recovery_test.go:648](internal/cli/recovery_test.go#L648) |
| 3 | **NOTE · plausible · unchanged** | Issue 285’s sequence remains possible: an older cancellation matches a bearer shared with a newer candidate, then deletes both. WP04 changes neither `dropCancelledJoin` nor its call condition. The new discard routine deletes by attempt reference. I found no new cancellation path. This verdict comes from the diff. No WP04 test proves or repairs 285, and no change to that routine is requested. [secrets.go:396](internal/cli/secrets.go#L396) · [attempts.go:508](internal/cli/attempts.go#L508) · [recovery.go:234](internal/cli/recovery.go#L234) |
| 4 | **NOTE · plausible · fixed** | When marking fails and the triggering record remains live, a fresh join skips its already-installed bearer and leaves its pending entry in place. The installed-bearer check performs no deletion. `TestRecoveredJoinKeepsReceiptWhenCleanupFails/marking the record` checks both the next outgoing hash and the survival of the entry. No further fix. [secrets.go:263](internal/cli/secrets.go#L263) · [recovery_test.go:788](internal/cli/recovery_test.go#L788) |
| 5 | **NOTE · plausible · fixed for the returned receipt and retry offer** | After an older rotation succeeds, the triggering join returns that receipt even if its own mark or store cleanup fails. The CLI offers only `--attempt <ref> --discard` when marking is unconfirmed. `TestRecoveredJoinKeepsReceiptWhenCleanupFails` checks `ok`, `unchanged`, `replayed`, the recovered session, and the absence of a plain retry offer. There is one limit to this evidence: if marking failed, the unmarked record remains eligible for a later automatic rotation replay. The test checks only the first hash of the next invocation. It proves the promised user-facing offer, not zero future transmissions of an unmarked record. [attempts.go:520](internal/cli/attempts.go#L520) · [recovery.go:345](internal/cli/recovery.go#L345) · [recovery_test.go:759](internal/cli/recovery_test.go#L759) |

### B. Additional checks

**6. NOTE · plausible with overlapping callers.** The installed-bearer check precedes every candidate match, including `from_intent` and `attach-intent`. In an ordinary serial continuity wait, the pending bearer differs from the installed predecessor. A continuity acknowledgement records standing, and the successful rejoin installs the candidate. A first-join attach poll uses `from_intent`, so it does not take the `attach-intent` refusal branch. The pinned `not_member` is reachable if another caller promotes the same bearer between the poll’s binding check and its locked candidate scan. Promotion drops its own reference and can leave a sibling entry with the intent. The pinned poll then stops locally without sending or deleting a credential. If promotion finishes before the binding check, the changed binding already causes `not_member`. I would keep the skip. [join.go:35](internal/cli/join.go#L35) · [client.go:47](internal/cli/client.go#L47) · [secrets.go:294](internal/cli/secrets.go#L294) · [secrets.go:576](internal/cli/secrets.go#L576) · [supervisor.go:318](internal/wake/supervisor.go#L318)

**7. NOTE · plausible · the four-step order is correct.** For ordinary keyed commands, the same explicit discard can finish after the underlying fault clears. It sends nothing. `TestDiscardFailsSafeAtEachStep` owns the sequence, and `TestDiscardConfirmsRenewedCredentialFirst` exercises recovery from the older and newer renewal-store images. [recovery.go:211](internal/cli/recovery.go#L211) · [durable_unix_test.go:360](internal/cli/durable_unix_test.go#L360) · [durable_unix_test.go:473](internal/cli/durable_unix_test.go#L473)

| Failure | Result after failure and power loss |
|---|---|
| Confirm store | Error. The record and pending entry are untouched. An unmarked renewal remains recoverable from either store image. |
| Save marker | Error. The entry is untouched. If rename succeeded but its directory flush failed, either record image can survive. Repeating the discard is safe with either. |
| Clean store | Error. The marker is durable. Either store image can survive a failed publication. Repeating the discard recomputes cleanup. Finding 1 concerns a *different* command arriving first. |
| Delete record | Error while the record remains. It is marked, and store cleanup is already confirmed. |
| Confirm deletion | `ok` if the path is absent. A record restored by power loss is already marked. |

The caller checks qualify that result:

- **Ordinary and tool replay.** A wrong CLI operation, wrong tool operation or reconcile facet, or mismatched recorded membership is refused before cleanup. A matching named replay cleans the marker and returns `usage_invalid` after success. **NOTE · plausible:** the tool check compares the record to the captured binding. Marked cleanup returns before `writeTarget` revalidates that binding against the *current* store. A stale tool can therefore perform local cleanup after membership replacement. I found no outbound write or receipt disclosure on that path. The smallest fix is to treat a marker as missing for a stale tool before mutating local state. [recovery.go:57](internal/cli/recovery.go#L57) · [recovery.go:95](internal/cli/recovery.go#L95) · [attempts.go:276](internal/cli/attempts.go#L276)
- **Enrolment and rotation.** Enrolment that selected a record before it was marked gets `busy` and the same `enroll advance` command under the lock. Rotation gets an empty reply and continues its scan. Both leave the marker untouched. The owning tests are `record_marked_before_the_lock` and `TestMarkedRecordIsNeverSent/rotation recovery`. [enroll_recover.go:77](internal/cli/enroll_recover.go#L77) · [recovery.go:78](internal/cli/recovery.go#L78) · [enroll_recover_test.go:455](internal/cli/enroll_recover_test.go#L455) · [recovery_test.go:578](internal/cli/recovery_test.go#L578)
- **Handover. NOTE · rare.** Its scan skips an existing marker. If the record is marked *after* the scan, ordinary replay finishes the discard. Nothing is sent, but this differs from AD-10’s instruction to leave it untouched. The smallest correction is to give this background replay the same missing-record treatment as enrolment. [client.go:89](internal/cli/client.go#L89) · [recovery.go:95](internal/cli/recovery.go#L95)
- **Seat start. NOTE · rare for a marked seat record.** Generic `ReplayAttempt` sees the marker before the hosted-seat handoff. Public `start --attempt` enters `seatWrite` directly. That routine refuses `--discard` and would transmit an already-marked record on plain replay. I found no production path in these commits that creates a marked `seat.start` record, so this is a limit on the universal claim, not a demonstrated normal-use resend. Record that limit. If marked seat records are supported input, the smallest fix is a marker check at the locked reread. [render.go:88](internal/cli/render.go#L88) · [seat_attempt.go:69](internal/cli/seat_attempt.go#L69) · [seat_attempt.go:97](internal/cli/seat_attempt.go#L97) · [recovery.go:108](internal/cli/recovery.go#L108)

**8. NOTE · plausible.** A leftover recovered-join *record* is inert on ordinary rotation and enrolment scans. Its *pending entry* needs a separate verdict. A no-intent entry is eligible for the next confirmed sweep. An intent-bearing entry survives that sweep, and the installed-bearer skip protects it only while that bearer remains current. A later rotation can make it eligible again. Finding 1’s selection fix covers this. I would not add a background record collector. [secrets.go:74](internal/cli/secrets.go#L74) · [secrets.go:267](internal/cli/secrets.go#L267) · [recovery.go:350](internal/cli/recovery.go#L350)

**9. NOTE · likely operator path · fixed.** The contract says discard can give up the only copy of a credential after a lost reply. Help names that consequence and tells the operator how to attempt recovery first. `TestDiscardWarningInCredentialHelp` checks all five credential commands and uses `message read` as its negative control. No wording change needed. [surfaces.md:2093](docs/design/slice-1-contracts/surfaces.md#L2093) · [help.go:46](internal/cli/help.go#L46) · [help_test.go:73](internal/cli/help_test.go#L73)

**10. Test sensitivity and output.**

- **NOTE · likely.** Not every new assertion was red before its WP04 fix. The commit messages explicitly report that the no-intent later-join row already passed with WP02 and the scoped-choice test already passed with unconditional deletion. Both distinguish useful regressions, but neither proves the missing cases in findings 1 and 2. The final live-entry assertion arrived after its fix. The recorded red results cover the discard failure table, renewal confirmation, direct marked replay, rotation, waiting-poll acknowledgement, recovered-receipt failures, enrolment, and positive help cases. Also, the final-flush row would pass if the flush were omitted entirely: it checks `ok` and absence without checking that the injected failure fired. Add that assertion to the existing row. [recovery_test.go:564](internal/cli/recovery_test.go#L564) · [recovery_test.go:648](internal/cli/recovery_test.go#L648) · [durable_unix_test.go:403](internal/cli/durable_unix_test.go#L403)
- **BLOCKER · plausible test-output leak.** The new enrolment case uses a shared setup that formats the entire raw response into `t.Fatalf` on an unexpected exit. If a regression puts a credential or hash in that response, CI prints it. The new production diagnostic itself prints only the attempt reference, and the redaction helper reports a fixed message. Remove `raw` from the setup failure and report the exit and parsed refusal code. This needs no new test. [enroll_recover_test.go:324](internal/cli/enroll_recover_test.go#L324) · [attempts_test.go:97](internal/cli/attempts_test.go#L97) · [attempts.go:524](internal/cli/attempts.go#L524)

**11. NOTE · likely test overlap.** The recovered-receipt test crosses two cleanup failures with both success codes. One row per failure, using `ok` for one and `unchanged` for the other, would still exercise both failure paths. The existing receipt test already checks both codes on successful cleanup. I would put the test budget into the two missing intent cases above. [recovery_test.go:236](internal/cli/recovery_test.go#L236) · [recovery_test.go:687](internal/cli/recovery_test.go#L687)

I reviewed `a00f5a7e..1314cd2f` locally in one pass. `git diff --check` passed. The failure sequences above are source traces. I did not run tests, reproduce a physical power loss, verify Windows or macOS behavior, or independently reproduce the author’s red runs. I treated the two lead-accepted limits on first directory creation and reused seat retry keys as given. I edited no files, ran no Spec Kitty command, used no network or running bus, and read no credential files.

> **Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
> 1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
> 2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
> 3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
> 4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
> 5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
> 6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
> Project charters may tighten or relax this; say so explicitly.

REJECT