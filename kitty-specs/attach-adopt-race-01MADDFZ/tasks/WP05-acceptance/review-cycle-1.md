---
affected_files: []
cycle_number: 1
mission_slug: attach-adopt-race-01MADDFZ
reproduction_command:
reviewed_at: '2026-12-22T10:07:52Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP05
---

# WP05 review round 1: changes requested

Reviewer: Codex (gpt-6.2-astra, high effort), on 9b3ed185. Triage: orchestrator (claude-opus-5-6). No product defect found. Full report with line numbers: /tmp/claude-1000/s/684577636742/scratchpad/revwp05-out.md. Tests only; keep each fix small.

## Fix

1. **Secrets in failure messages** (finding 1). Run the secret check on the raw bytes before any comparison that prints actual output: notice, terminal report, wait file, schema error, and the stderr dump in the shared fixture where the new cases reach it.
2. **Held save not proven** (finding 2). The barrier may be lifted before the client has even read the reply. Get evidence that the acknowledging client has reached the save before counting the 2.5 seconds. Codex suggests holding the channel-nonce lock and seeing the client hold the credential lock (`internal/cli/secrets.go:437,463,532`). If that works, drop the flush added to every fixture reply if nothing else needs it. If it can't be done simply, stop and say why.
3. **One-second pick-up** (finding 3). See an empty session before the release, so a late first look can't give a negative time. Measure from the first moment the session was seen saved, so a stalled test goroutine isn't charged to attach.
4. **Recovery by one command** (finding 4). SC-002 promises one command, but the test loses the first replay and succeeds with the second. Split it. Clean case: see `saving` while the child holds the record, kill it, see `needs_action`, run the displayed command once, same attach goes live. Uncertain case: hold the replay until its lock has been seen held, then lose the reply; back to `needs_action`, no second notification.
5. **Reply not tied to the held poll** (finding 5). Keep the request the gate returned, assert its pin, and check that request's reply. In the restart case, use the new process's poll.
6. **Slow runners** (finding 7). Give these fixtures a client response timeout longer than the test's own watchdog. A cancelled request held before the handler must not run the handler. In `role_selection_hands_off_pin`, count the eight reads from the selection, not from start-up.
7. **No bus request during the wait** (finding 8). Count from the conflict to the save, not only the middle 2.5 seconds.
8. **Reading the wait file** (finding 9). On Windows an ordinary read handle can block its deletion. Use the repository's delete-sharing reader, treat only "does not exist" as absent, and skip the read in `end()` when nothing uses it. A file kept after pick-up must still have the original intent, attempt and deadline.
9. **Point 4 in a running attach.** Add a variant where the same attach goes from B back to A when B finishes without a session, and ends at the saved deadline.

## Declined, don't build

- Tighter exit limits and catching a momentary `waiting=true` (finding 6): tighter wall-clock limits would add flakiness, and WP04 checks both exactly in virtual time.
- Handshake and notification budgets separate from the 100 ms unit (part of 7): needs a production change.
- Bounded lifetimes and extra joins for children and workers after a test has already failed (finding 10): the normal and `t.Fatal` paths already reap the child, and the test timeout covers the rest.
- An end-to-end case for a different intent replacing the file: WP04's `TestAckWaitOtherIntentReplacesFile` covers it.
