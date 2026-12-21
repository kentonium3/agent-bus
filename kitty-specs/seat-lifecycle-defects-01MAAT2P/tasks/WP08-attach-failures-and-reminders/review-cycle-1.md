---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command:
reviewed_at: '2026-12-21T06:17:55Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP08
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-21. Round 1 of 2: REJECT.

**REJECT** — WP08 round 1, commit `b647aabe`. The terminal notification has a ten-second timeout, but attach can still hang indefinitely and retain the conversation lock.

| Rank | Location | Concrete failure |
|---|---|---|
| **Likely with stalled output** | [attach.go:128], [mcp.go:77] | If the provider leaves a full stdout pipe open, the timeout releases `peer.notify` and the refusal reaches stderr. The writer remains blocked in `encoder.Encode`, and `workers.Wait()` prevents exit 2 and lock release. This is a process hang. The regression should assert that attach returns while the writer is still blocked. |
| **Plausible** | [supervisor.go:240], [supervisor.go:370] | Saved-receipt replay sends the replacement policy using the unbounded parent context. If that write stalls, attach never prints the acknowledge command or reaches the terminal-report timeout. |
| **Plausible** | [attach.go:105] | A provider that sends `initialize`, keeps stdin open, and never sends `notifications/initialized` holds attach indefinitely. The supervisor never checks membership, so even a revoked session produces no diagnostic. The late-handshake test eventually supplies the missing notification and proves ordering only. |
| **Rare** | [mcp.go:77] | If the provider closes its stdout read end just before the terminal frame, a Unix write to fd 1 can terminate attach with `SIGPIPE` before the stderr fallback and exit 2. |

With responsive transport, the refusal path emits exactly one final notification with the three catalogue strings and the required stderr line. Ordinary stdin EOF exits 0 without a report, and recoverable `session_expired` proceeds through rejoin. The saved-receipt branch requires `Replayed`, settles the journal, and preserves the session and pending bearer. The fresh D96 wait loop is a lean-audit note.

The CLI warning checks pass by inspection. WP09’s `TextOutput` hunk is verbatim and returns immediately after printing each warning once. JSON returns before either human warning loop, and unknown codes or changed messages yield `response_invalid`. D98 looks up status only for an eligible stale wake, puts each exact `next_step` on the first notification, and still sends the wake if lookup fails. The read leaves delivery state unchanged. Both WP07 assertions retain exit 2 and change only the expected diagnostic.

Read-only review. I did not run `go test` in this sandbox.

Orchestrator disposition: fix the likely hang (attach exits 2 and releases the lock even if the stdout writer stays blocked; the test asserts return with a blocked writer), the unbounded saved-receipt policy write, and the unbounded wait for notifications/initialized (D99's handshake bound; smallest change; if this is pre-existing and fixing it reaches beyond WP08, report it instead). SIGPIPE (rare): known limitation, not fixed.
