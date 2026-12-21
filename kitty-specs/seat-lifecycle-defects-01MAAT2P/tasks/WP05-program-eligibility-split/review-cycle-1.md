---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command:
reviewed_at: '2026-12-21T03:05:39Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Round 1 of 2: REJECT.

**REJECT — WP05 round 1, commit `b595ef84`.** The recipient split preserves the live-lease, project-membership and role-filter checks on send and delivery. The blocking regression is in reply concealment.

| Rank | Location | Concrete failure |
|---|---|---|
| **Likely** | `internal/messaging/messages.go:547` | A directive change can both exclude the parent’s author and make the caller’s acknowledgement stale. The reply returns `acknowledgement_required` before it reaches the author check at line 561. The contract requires `reply_target_invalid` for an ineligible author. Validate the target before exposing the caller’s stale refusal. One row in `msg-program-reply`, before the remaining caller re-acknowledges, would catch this. |
| **Plausible · pre-existing** | `internal/messaging/messages.go:583`, `internal/api/retry.go:68` | A fresh reply from a non-admitted caller ordinarily conceals the parent. Retry-key conflicts are an exception. The persisted parent selects the retry scope before admission is checked, so an inaccessible program parent and a missing parent can yield different errors. This discloses existence, although neither response carries message content. The retry scope selection predates WP05 and needs separate tracking. |
| **Plausible · coverage** | `internal/messaging/messages.go:609`, `docs/design/slice-1-contracts/vectors/program-messaging.json:5430` | `msg-program-replay` checks a removed caller and a current caller. It would still pass if replay released a saved receipt to an admitted caller with a stale program acknowledgement. One replay before re-acknowledgement covers the shared send/reply handler. |
| **Plausible · coverage** | `internal/governance/programs.go:59`, `docs/design/slice-1-contracts/vectors/program.json:568` | The unchanged-configure vector checks the response code. It would pass if an identical publish also emitted a duplicate notice. Repeat the configure under a fresh key before the existing inbox assertion in `msg-program-notice-project-stale`. |

**Other checks.** Direct, qualified-role and broadcast resolution, inbox reads, `message.delivery`, and fresh and replayed delivery acknowledgement all retain admission checks. History retains the participant gate on every snapshot. The API checks the caller’s live lease before dispatch. `notifyProgramChange` drops project standing and preserves the directive digest formula. Its candidates are holders of an acknowledgement for a different digest, as the specific notice contract requires at `docs/design/slice-1-contracts/surfaces.md:1367`. Full AD-4 behavior on program send, reply and replay still depends on WP04 removing the shared project-standing gates.

**The inbox correction is consistent and complete.** Step 9 records `applied` for `d.pending.third_lead`. Step 21 binds `deliveries[2]` to that same delivery, so `acknowledged` is the only expected-value change needed in the vector (`program-messaging.json:12089`, `:12098`, `:12826`, `:12861`).

The existing vectors are the right owners for the missing checks. No new Go test file is needed. Removing `ProgramStanding.Current` is justified by the notice change. The unused `membership.Service.Current` at `internal/membership/wiring.go:27` belongs in the mission-end lean audit.

I reviewed the commit and vectors statically. I did not run `go test` or independently reproduce the reported CI results.

Orchestrator disposition: fix the likely finding (validate the target before exposing the caller's stale refusal, plus a msg-program-reply row) and both coverage rows (msg-program-replay stale-caller replay before re-ack; msg-program-notice-project-stale repeated identical configure under a fresh key). The pre-existing retry-scope existence disclosure goes to a follow-up issue, out of this WP's scope.
