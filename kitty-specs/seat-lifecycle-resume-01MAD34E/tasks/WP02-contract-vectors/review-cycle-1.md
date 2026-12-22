---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T00:35:17Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

Reviewer: Codex gpt-6.2-astra, effort high, 2026-12-21  
VERDICT: REJECT

### Findings

- **Blocker / likely — `vectors/join.json:19843`.** The wrong-session vector uses a live bearer. The bearer-kind check rejects it before the server decodes the conversation, so removing the ownership check from the widened join would still pass. Use a continuity-eligible caller whose own scope is free, name the other session’s conversation, and verify neither session rotates before the rightful holder resumes. `surfaces.md:215–223`; `research.md:249`.
- **Blocker / likely — `vectors/join.json:18268`.** The case labeled heartbeat-first sends `message read`. A read uses `callWithRotation`; the keyed `session.refresh` heartbeat uses write dispatch. Exercise `session refresh` from the stale profile, assert `session_retired`, and run its enrol command. Keep the direct join’s one-request assertion and delayed newer-binding readback. `WP08-resume-through-join.md:268–274`.
- **Blocker / likely — `vectors/departures.json:810`.** `dep-revoke` requires `403 not_member` after actual base revocation. A contract-correct implementation will fail this currently green vector. Change it to `401 unauthenticated`, assert `WWW-Authenticate: Bearer` and the credential-recovery response, and mark it for WP08. `surfaces.md:490–494,1141–1143`.
- **Blocker / likely — `vectors/roster.json:1550`.** The away worker has `seat: null`. The lead and operator assertions can pass while a seated away worker is misclassified. Use the seated fixture, retain the live same-role peer, and check both projections and the overdue assignment refusal. `quickstart.md:34`.
- **Blocker / plausible — `vectors/commitment-ladder.json:9021`.** At the 72-hour tie the vector ignores the entire ladder. Abandonment changes the ladder stage and raises an alert while the commitment remains `active`. Assert `stage: none`, the unchanged episode, `clock_start == held_until`, and zero abandonment alerts after the sweep. `surfaces.md:1901–1911`; `WP07-commitments-away.md:200–202`.
- **Should-fix / likely — `vectors/join.json:16799`.** The fresh base-bearer join challenges the away holder in its original role. Use a free different role so a scope-local conversation check fails. The retired-session redemption case already exercises cross-role ownership. `research.md:248`.
- **Should-fix / likely — `contract-tests.md:156,315`.** Add WP08 to `ses-remove-away` for the tagged refusal and WP09 to `cli-replay-not-ok` for preserving the supplied command. The recorded failures otherwise match the marked CI IDs exactly: 68/4/6/2 for slices 1/4a/5/4, plus nine baseline hosted failures needing CI helpers. No marked CI vector passed.
- **Should-fix / plausible — `vectors/store-migrate.json:3154`.** Capture the gone row’s original `retire_deadline` and compare it after migration. WP03 owns exhaustive working/left mapping at `WP03-store-format-5.md:269`. The recent A-5 retirement and historical rollback are directly asserted.
- **Note / plausible — `frozen_superseded_test.go:53,98`.** Ordinary edits to the 26 pinned vector bodies fail. Bulk refresh can bless an unrelated change in the same checkout, so review the vector diff before accepting refreshed pins. The format-4 checkout, build and binary selection are sound (`ci.yml:119,145,155`). Record the two slice-4a additions to `active_ids_test.go:17` explicitly in the out-of-map hand-in.

The quiet timeout has an elapsed-time assertion and independent away readback. The slot-taken, cross-role holder, revoked-base, pre-rotation bearer, and `rule → deliberate` checks exercise their stated cases. The overdue force-cancel and effective retirement timestamp have readbacks. Acknowledgement-continuity refusals belong to WP08’s membership test (`quickstart.md:24`). I found no multi-day wait. My Go rerun stopped because `/tmp` is read-only; the counts above come from the saved runs.

### Open questions

- **A1–A3.** Add `away` to slice 5’s prose counter list. Only `left` and `retired` are ended, so away receipts survive (`slice-5-contracts/surfaces.md:52,171–189`; `contract-deltas.md:24`). A2 requires credential recovery. A3’s three ordinary removal effects are supported; the single-record exception applies to revocation (`surfaces.md:502,1181–1195`). WP08 explicitly owns the negative reconciliation test (`WP08-resume-through-join.md:299–303`).
- **A4–A7.** Relative publication order is unspecified. `work-stall.json:6260,6292` nevertheless fixes it; assert one alert per rule and target in either order (`surfaces.md:1874–1879`). Clearing the away pause restarts the clock at `held_until` (`WP07-commitments-away.md:201–202`). Both roster reasons apply in order when readiness is stale (`surfaces.md:1770–1778`). Keeping the lapsed lease deadline and null retirement deadline while away matches WP04’s transition (`WP04-admission-and-hold.md:165–176`).
- **A8–A10.** WP07 chooses the fixed pause wording; the away-note body is prescribed and checked at `session-away.json:232`. Lease lapse precedes `not_begun` at equality and suppresses that alarm (`surfaces.md:384–395,1874–1877`). A10 requires own-conversation equality and refusal without rotation (`WP08-resume-through-join.md:160–163`).
- **B.** The dropped legacy scenarios have no separate quickstart owner. Delayed-entry timing remains checked at `commitment-ladder.json:2859,2965`. Both removal enrol-command forms execute at `join.json:18298,18408`; the missing heartbeat remains material.
- **F.** The receipt classes and strict 24-hour/seven-day thresholds are correct. Qualify “every”: confirmed stop can lead to rule retirement before 24 hours. Deletion requires eligible, identifiable ended-session scope at the pass; protected scopes and surviving-effect receipts remain. `data-model.md:57,64`; `slice-5-contracts/surfaces.md:171–189`.
