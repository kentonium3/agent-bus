---
affected_files: []
cycle_number: 2
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-21T22:51:11Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

Reviewer: Codex gpt-6.2-astra, effort high, 2026-12-21, round 2  
VERDICT: REJECT

1. **Fixed.** An eligible heartbeat gets the join command, and that join rotates the credential. A taken slot or conversation produces tagged `not_member` on both paths before the generic conversation conflict.
2. **Fixed.** Away holders count toward role capacity and retain their conversation across projects and roles. The existing `state_conflict` is correct for a base bearer that cannot prove continuity.
3. **Fixed.** Forced cancel accepts an effectively away assignee, withdraws the named leased delivery, and preserves the target session and lease.
4. **Fixed.** The inspection command appears alone on the alert body’s last line after one line break. Publication supplies the receiving lead’s conversation, including after deferred delivery.
5. **Fixed.** Only a deliberate-retirement readback verifies `session_record` as applied and `addressed_mail` as kept. A rule-retired readback leaves every effect unknown.
6. **Fixed.** Notified and quiet-timeout rechecks both return an empty page and leave the caller away. An external `wake.self` request during the hold returns it in place.
7. **Fixed.** Base revocation stalls an away holder’s claims immediately. One applied `session_record` entry correctly accounts for changing an already retired session’s cause from `rule` to `deliberate`.
8. **Not fixed · likely.** `state-machines.md:310` still mandates `--attempt` on every subsequent non-OK replay. `contract-standard.md:754` requires it for a removed sender. Both must preserve a supplied join or enrol command and carry the handle in `attempt`.
9. **Fixed.** The slice-1 retry table assigns all three continuity joins the base/conversation scope, allowing base-bearer recovery after a lost rotation reply.

10. **Blocker · likely** — `docs/design/slice-4a-contracts/surfaces.md:96` says `wake.self` returns `session_expired` whenever the away hold has passed. A caller returning after the seven-day resume window satisfies that condition, yet `docs/design/slice-1-contracts/surfaces.md:1132` requires tagged `not_member` with the enrol command. Refer the post-hold response to the shared Sessions table so the status-line route gives the correct recovery command.
11. **Should-fix · likely** — `docs/design/state-machines.md:59` still sends lease expiry directly to `gone` and lists every retirement as terminal. Line 62 ends the claim at lease expiry. Align both summary rows with the detailed transitions that preserve leased claims through `away` and permit eligible rule-retired sessions to resume.
12. **Should-fix · plausible** — `docs/design/contract-standard.md:634` assigns session-bearer retries to membership scope and names `start` as the sole exception. Reference the continuity-join scope at `docs/design/slice-1-contracts/surfaces.md:293` so both documents identify the same receipt after rotation.

I reviewed the committed prose and pin changes. I did not rerun Go tests or contract validation.
