# Post-merge mission review (2026-12-20)

Branch `feat/wake-confirm-stale-nonce`, consolidated at afe5a8b. Implementer: Claude Opus 5.5.

| Reviewer | Model | Role | Verdict |
| --- | --- | --- | --- |
| Codex | gpt-6.2-astra, reasoning high, read-only sandbox | Cross-vendor review that counts | Approve with changes |
| reviewer-renata brief | Claude Sonnet 5.5 (general-purpose agent; the named agent type is not installed on this host) | Extra | Approve |

Both reviewers found that S1 to S4 hold. S1: only the current handle confirms. S2: a confirmed listener is never pushed back. S3: every new attach prompts through its own first check. S4: the OS-account trust boundary is unchanged. Neither found a handle or launch challenge in diagnostics, logs or test failures, or any remaining text saying a mismatch causes a new prompt.

## Codex findings and disposition

1. D93, wake step 3 and the code comment said "at process start", but a same-process continuity rejoin also runs a fresh first check. **Fixed.** All three now say "on the first check of each live attachment (at start and after a continuity rejoin)", and the D93 pin is regenerated. The spec's edge case "The answer file cannot be read: the listener logs it and issues no prompt" means no prompt *because of* the unread answer. A first check or an expiry check still issues its scheduled prompt.
2. The skill said answering older prompts "does nothing", but an older answer can overwrite the pending correct one, because both write the same file. **Fixed.** The skill now says "Skip older prompts. An older answer can overwrite your pending answer." The skill test also asserts the retry step.
3. Two acceptance rows overstated their evidence. These corrections stand alongside the matrix and do not rewrite it:
   - **FR-002:** TestWrongNonce shows no readiness reports after five outdated answers. After the matching answer it waits for at least one report, so the matrix's "exactly once" should read "one transition into periodic readiness reporting". No further prompt follows.
   - **FR-006:** the evidence is the explicit candidate-file checks made after outdated answers and after replays in the four tests. Those tests do not check file absence after every answer.
4. An unreachable `readiness.stop()` reset remained in the re-prompt branch. **Removed.** A confirmation clears the handle, so neither a first check nor an expiry check can follow one. The deferred stop still handles shutdown.
5. C-004 was only partly evidenced. The WP02 review brief named the handshake safety property but not the fresh-attach property (S3). This whole-mission review checked S3 explicitly, and both reviewers confirm it holds, which closes that gap.

## Notes accepted without change

- renata: if the first `challenge()` returns no handle (the notification write fails, or secret generation fails), the seat gets no prompt until it restarts. This is rare, and it was not a regression, because before the fix only a stray answer could re-prompt. The skill's "stop and tell the operator" is the recovery path.
- Codex and renata: the synctest launch test uses real file I/O. A timed atomic-replace retry on Windows could stall fake time. It has not been seen; Windows CI is the check.
